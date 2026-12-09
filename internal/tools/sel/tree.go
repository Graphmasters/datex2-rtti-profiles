package main

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
)

// node is a minimal XML element tree that keeps element order, so a selection
// file can be read, changed and written back without losing anything the
// webtool needs.
type node struct {
	name     string
	attrs    []xml.Attr
	children []*node
	text     string
}

func parseTree(r io.Reader) (*node, error) {
	dec := xml.NewDecoder(r)
	var stack []*node
	var root *node
	for {
		tok, err := dec.RawToken()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			n := &node{name: qname(t.Name), attrs: append([]xml.Attr(nil), t.Attr...)}
			if len(stack) > 0 {
				parent := stack[len(stack)-1]
				parent.children = append(parent.children, n)
			} else if root == nil {
				root = n
			}
			stack = append(stack, n)
		case xml.EndElement:
			if len(stack) == 0 {
				return nil, fmt.Errorf("unexpected end element %s", qname(t.Name))
			}
			stack = stack[:len(stack)-1]
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].text += string(t)
			}
		}
	}
	if root == nil {
		return nil, errors.New("empty document")
	}
	return root, nil
}

func qname(n xml.Name) string {
	if n.Space == "" {
		return n.Local
	}
	return n.Space + ":" + n.Local
}

// child returns the first child element with the given name, or nil.
func (n *node) child(name string) *node {
	for _, c := range n.children {
		if c.name == name {
			return c
		}
	}
	return nil
}

// all returns the child elements with the given name.
func (n *node) all(name string) []*node {
	var out []*node
	for _, c := range n.children {
		if c.name == name {
			out = append(out, c)
		}
	}
	return out
}

// value returns the trimmed text of the named child element, or "".
func (n *node) value(name string) string {
	if c := n.child(name); c != nil {
		return strings.TrimSpace(c.text)
	}
	return ""
}

func (n *node) setValue(name, v string) {
	if c := n.child(name); c != nil {
		c.text = v
	}
}

var escape = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")

// write serialises the tree with two-space indentation, as the webtool does.
func (n *node) write(w *bytes.Buffer, depth int) {
	indent := strings.Repeat("  ", depth)
	w.WriteString(indent + "<" + n.name)
	for _, a := range n.attrs {
		w.WriteString(" " + qname(a.Name) + `="`)
		w.WriteString(escape.Replace(a.Value))
		w.WriteString(`"`)
	}
	text := strings.TrimSpace(n.text)
	switch {
	case len(n.children) == 0 && text == "":
		w.WriteString(" />\n")
	case len(n.children) == 0:
		w.WriteString(">")
		w.WriteString(escape.Replace(text))
		w.WriteString("</" + n.name + ">\n")
	default:
		w.WriteString(">\n")
		for _, c := range n.children {
			c.write(w, depth+1)
		}
		w.WriteString(indent + "</" + n.name + ">\n")
	}
}

func (n *node) bytes() []byte {
	var b bytes.Buffer
	b.WriteString("<?xml version=\"1.0\"?>\n")
	n.write(&b, 0)
	return b.Bytes()
}
