package d2rt

import (
	"bufio"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"

	"github.com/Graphmasters/datex2-rtti-profiles/diag"
)

// Issue codes of the encoders.
const (
	CodeDroppedRaw diag.Code = "encode.dropped-raw"
)

type xmlEncoder struct {
	r   *Registry
	w   *bufio.Writer
	p   problems
	err error
}

// EncodeXML writes root, a pointer to a struct with exactly one set root field, as an XML
// document with the registry's namespace prefixes declared on the root element. Content that
// only exists in JSON form (raw JSON of unknown extensions) is dropped and reported.
func (r *Registry) EncodeXML(out io.Writer, root any) ([]diag.Issue, error) {
	rv := reflect.ValueOf(root)
	if rv.Kind() != reflect.Pointer || rv.Elem().Kind() != reflect.Struct {
		return nil, errors.New("d2rt: root must be a pointer to a struct")
	}
	m, err := r.meta(rv.Elem().Type())
	if err != nil {
		return nil, err
	}
	e := &xmlEncoder{r: r, w: bufio.NewWriter(out)}
	e.write(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	written := false
	for _, f := range m.fields {
		v := rv.Elem().FieldByIndex(f.index)
		if empty(v) {
			continue
		}
		if written {
			return nil, errors.New("d2rt: more than one root element set")
		}
		written = true
		if err := e.field(f, v, 0, true); err != nil {
			return nil, err
		}
	}
	if !written {
		return nil, errors.New("d2rt: no root element set")
	}
	if e.err != nil {
		return nil, e.err
	}
	return e.p.issues, e.w.Flush()
}

func (e *xmlEncoder) write(s string) {
	if e.err == nil {
		_, e.err = e.w.WriteString(s)
	}
}

func (e *xmlEncoder) escape(s string) {
	if e.err == nil {
		e.err = xml.EscapeText(e.w, []byte(s))
	}
}

func (e *xmlEncoder) qname(n xml.Name) (string, error) {
	if n.Space == "" {
		return n.Local, nil
	}
	p, ok := e.r.prefix[n.Space]
	if !ok {
		return "", fmt.Errorf("d2rt: no prefix for namespace %s", n.Space)
	}
	return p + ":" + n.Local, nil
}

// field writes all values of an element field.
func (e *xmlEncoder) field(f *fieldMeta, v reflect.Value, depth int, root bool) error {
	if f.inner.Local != "" {
		if v.Len() == 0 {
			return nil
		}
		name, err := e.qname(f.name)
		if err != nil {
			return err
		}
		return e.innerList(name, f, v, depth)
	}
	if f.slice {
		for i := 0; i < v.Len(); i++ {
			if err := e.value(f, v.Index(i), depth, root); err != nil {
				return err
			}
		}
		return nil
	}
	if !f.req && empty(v) {
		return nil
	}
	return e.value(f, v, depth, root)
}

func indent(depth int) string { return strings.Repeat("  ", depth) }

func (e *xmlEncoder) value(f *fieldMeta, v reflect.Value, depth int, root bool) error {
	name, err := e.qname(f.name)
	if err != nil {
		return err
	}
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}
	switch f.kind {
	case kScalar:
		s, err := formatScalar(v)
		if err != nil {
			return fmt.Errorf("d2rt: %s: %w", f.goName, err)
		}
		e.write(indent(depth) + "<" + name + ">")
		e.escape(s)
		e.write("</" + name + ">\n")
	case kRaw:
		raw, _ := v.Interface().(RawValue) //nolint:errcheck // kRaw fields have this type
		if raw.XML == nil {
			if len(raw.JSON) > 0 {
				e.p.add(CodeDroppedRaw, diag.Warning, 0, "%s: JSON content cannot be written as XML", f.name.Local)
			}
			return nil
		}
		e.write(indent(depth))
		e.write(string(raw.XML.XML))
		e.write("\n")
	case kStruct:
		return e.structure(name, v, depth, "", nil, root)
	case kIface:
		if v.IsNil() {
			return nil
		}
		ptr := v.Elem()
		if ptr.Kind() != reflect.Pointer || ptr.IsNil() {
			return fmt.Errorf("d2rt: %s: interface holds %s, want a non-nil pointer", f.goName, ptr.Type())
		}
		info := e.r.ifaces[f.elem]
		st := ptr.Elem()
		var xsiType string
		var extra []Prefix
		if c := e.r.byType[st.Type()]; c != nil {
			if c.Abstract {
				return fmt.Errorf("d2rt: %s: class %s is abstract", f.goName, c.Name.Local)
			}
			if c != info.Declared || info.Declared.Abstract {
				xsiType = c.Prefix + ":" + c.Name.Local
			}
		} else if _, ok := e.r.unknownOf[st.Type()]; ok {
			m, err := e.r.meta(st.Type())
			if err != nil {
				return err
			}
			n, _ := st.FieldByIndex(m.fields[m.xsi].index).Interface().(xml.Name) //nolint:errcheck // kXSIType fields have this type
			if n.Local == "" {
				e.p.add(CodeDroppedRaw, diag.Warning, 0, "%s: class known only from JSON cannot be written as XML", f.name.Local)
				return nil
			}
			p, ok := e.r.prefix[n.Space]
			if !ok {
				if p, ok = e.r.known[n.Space]; !ok {
					p = "ns1"
				}
				extra = append(extra, Prefix{p, n.Space})
			}
			xsiType = p + ":" + n.Local
		} else {
			return fmt.Errorf("d2rt: %s: %s is not a registered class", f.goName, st.Type())
		}
		return e.structure(name, st, depth, xsiType, extra, root)
	}
	return nil
}

func (e *xmlEncoder) innerList(name string, f *fieldMeta, v reflect.Value, depth int) error {
	inner, err := e.qname(f.inner)
	if err != nil {
		return err
	}
	e.write(indent(depth) + "<" + name + ">\n")
	for i := 0; i < v.Len(); i++ {
		if err := e.structure(inner, v.Index(i), depth+1, "", nil, false); err != nil {
			return err
		}
	}
	e.write(indent(depth) + "</" + name + ">\n")
	return nil
}

// hasContent reports whether a struct has element or text content.
func (e *xmlEncoder) hasContent(m *typeMeta, v reflect.Value) bool {
	for i, f := range m.fields {
		if f.attr || f.kind == kFixed || f.kind == kXSIType || f.kind == kJSONKey || f.kind == kAnyJSON {
			continue
		}
		fv := v.FieldByIndex(f.index)
		if i == m.text {
			if !fv.IsZero() {
				return true
			}
			continue
		}
		if f.req || !empty(fv) {
			return true
		}
	}
	return false
}

func (e *xmlEncoder) structure(name string, v reflect.Value, depth int, xsiType string, extra []Prefix, root bool) error {
	m, err := e.r.meta(v.Type())
	if err != nil {
		return err
	}
	e.write(indent(depth) + "<" + name)
	if root {
		for _, p := range e.r.Prefixes {
			e.write(" xmlns:" + p.Prefix + `="`)
			e.escape(p.URI)
			e.write(`"`)
		}
	}
	for _, p := range extra {
		e.write(" xmlns:" + p.Prefix + `="`)
		e.escape(p.URI)
		e.write(`"`)
	}
	if xsiType != "" {
		e.write(` xsi:type="` + xsiType + `"`)
	}
	for _, f := range m.fields {
		if !f.attr {
			continue
		}
		if f.kind == kFixed {
			e.write(" " + f.name.Local + `="`)
			e.escape(f.fixed)
			e.write(`"`)
			continue
		}
		fv := v.FieldByIndex(f.index)
		if fv.Kind() == reflect.Pointer {
			if fv.IsNil() {
				continue
			}
			fv = fv.Elem()
		} else if !f.req && fv.IsZero() {
			continue
		}
		s, err := formatScalar(fv)
		if err != nil {
			return fmt.Errorf("d2rt: %s: %w", f.goName, err)
		}
		e.write(" " + f.name.Local + `="`)
		e.escape(s)
		e.write(`"`)
	}
	if !e.hasContent(m, v) {
		e.write(" />\n")
		return nil
	}
	if m.text >= 0 {
		s, err := formatScalar(v.FieldByIndex(m.fields[m.text].index))
		if err != nil {
			return err
		}
		e.write(">")
		e.escape(s)
		e.write("</" + name + ">\n")
		return nil
	}
	e.write(">\n")
	for _, f := range m.fields {
		if f.attr || f.text || f.kind == kFixed || f.kind == kXSIType || f.kind == kJSONKey {
			continue
		}
		fv := v.FieldByIndex(f.index)
		switch f.kind {
		case kAny:
			for i := 0; i < fv.Len(); i++ {
				raw, _ := fv.Index(i).Interface().(RawElement) //nolint:errcheck // kAny fields are []RawElement
				e.write(indent(depth+1) + string(raw.XML) + "\n")
			}
		case kAnyJSON:
			// Content that is there in XML form too is not lost: see Extension in datex2v3.
			if fv.Len() > 0 && (m.any < 0 || v.FieldByIndex(m.fields[m.any].index).Len() == 0) {
				e.p.add(CodeDroppedRaw, diag.Warning, 0, "%s: %d JSON properties cannot be written as XML", name, fv.Len())
			}
		default:
			if err := e.field(f, fv, depth+1, false); err != nil {
				return err
			}
		}
	}
	e.write(indent(depth) + "</" + name + ">\n")
	return nil
}
