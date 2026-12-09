package d2rt

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"

	"github.com/Graphmasters/datex2-rtti-profiles/diag"
)

type xmlDecoder struct {
	r  *Registry
	d  *xml.Decoder
	ns []map[string]string // namespace declarations per open element, innermost last
	p  problems
}

// DecodeXML decodes an XML document into root, a pointer to a struct whose fields name the
// possible root elements. Problems in the input are returned as issues; the error is set only if
// the input cannot be read as XML at all.
func (r *Registry) DecodeXML(in io.Reader, root any) ([]diag.Issue, error) {
	rv := reflect.ValueOf(root)
	if rv.Kind() != reflect.Pointer || rv.Elem().Kind() != reflect.Struct {
		return nil, errors.New("d2rt: root must be a pointer to a struct")
	}
	meta, err := r.meta(rv.Elem().Type())
	if err != nil {
		return nil, err
	}
	d := &xmlDecoder{r: r, d: xml.NewDecoder(in)}
	for {
		tok, err := d.d.Token()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil, errors.New("d2rt: no root element")
			}
			return nil, err
		}
		start, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		i, ok := meta.byElem[start.Name]
		if !ok {
			return nil, fmt.Errorf("d2rt: unexpected root element {%s}%s", start.Name.Space, start.Name.Local)
		}
		f := meta.fields[i]
		if err := d.element(start, f, rv.Elem().FieldByIndex(f.index)); err != nil {
			return d.p.issues, err
		}
		return d.p.issues, nil
	}
}

func (d *xmlDecoder) line() int {
	l, _ := d.d.InputPos()
	return l
}

func (d *xmlDecoder) pushNS(start xml.StartElement) {
	decl := map[string]string{}
	for _, a := range start.Attr {
		switch {
		case a.Name.Space == "xmlns":
			decl[a.Name.Local] = a.Value
		case a.Name.Space == "" && a.Name.Local == "xmlns":
			decl[""] = a.Value
		}
	}
	d.ns = append(d.ns, decl)
}

func (d *xmlDecoder) popNS() { d.ns = d.ns[:len(d.ns)-1] }

func (d *xmlDecoder) lookup(prefix string) (string, bool) {
	for i := len(d.ns) - 1; i >= 0; i-- {
		if u, ok := d.ns[i][prefix]; ok {
			return u, true
		}
	}
	return "", false
}

// element decodes one element into dst, the field value of f (appending for repeated fields).
func (d *xmlDecoder) element(start xml.StartElement, f *fieldMeta, dst reflect.Value) error {
	d.pushNS(start)
	defer d.popNS()
	d.p.push(start.Name.Local)
	defer d.p.pop()
	target := dst
	if f.slice {
		target = reflect.New(f.elem).Elem()
	}
	var err error
	switch f.kind {
	case kScalar:
		var text string
		if text, err = d.text(start); err != nil {
			return err
		}
		v := target
		if f.ptr {
			v = reflect.New(f.elem).Elem()
		}
		if perr := setScalar(v, text, f.enum); perr != nil {
			d.p.add(CodeBadValue, diag.Error, d.line(), "%v", perr)
			return nil
		}
		if f.ptr {
			target.Set(v.Addr())
		}
	case kRaw:
		raw, rerr := d.capture(start)
		if rerr != nil {
			return rerr
		}
		v := RawValue{XML: &raw}
		if f.ptr {
			target.Set(reflect.ValueOf(&v))
		} else {
			target.Set(reflect.ValueOf(v))
		}
	case kStruct:
		v := target
		if f.ptr {
			v = reflect.New(f.elem).Elem()
		}
		if f.inner.Local != "" {
			err = d.innerList(start, f, dst)
			return err
		}
		if err = d.structure(start, v); err != nil {
			return err
		}
		if f.ptr {
			target.Set(v.Addr())
		}
	case kIface:
		var v reflect.Value
		if v, err = d.polymorphic(start, f.elem); err != nil {
			return err
		}
		target.Set(v)
	default:
		return fmt.Errorf("d2rt: field %s cannot hold an element", f.goName)
	}
	if f.slice {
		dst.Set(reflect.Append(dst, target))
	}
	return nil
}

// innerList decodes <outer><inner/>...</outer> into a slice (MultilingualString.values).
func (d *xmlDecoder) innerList(start xml.StartElement, f *fieldMeta, dst reflect.Value) error {
	for {
		tok, err := d.d.Token()
		if err != nil {
			return err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name != f.inner {
				d.p.add(CodeUnknownElement, diag.Error, d.line(), "unexpected element %s", t.Name.Local)
				if err := d.d.Skip(); err != nil {
					return err
				}
				continue
			}
			v := reflect.New(f.elem).Elem()
			d.pushNS(t)
			d.p.push(t.Name.Local)
			err := d.structure(t, v)
			d.p.pop()
			d.popNS()
			if err != nil {
				return err
			}
			dst.Set(reflect.Append(dst, v))
		case xml.EndElement:
			_ = start
			return nil
		}
	}
}

// polymorphic decodes an element of a polymorphic interface type and returns the pointer to the
// decoded struct, as the interface value.
func (d *xmlDecoder) polymorphic(start xml.StartElement, iface reflect.Type) (reflect.Value, error) {
	info := d.r.ifaces[iface]
	class := info.Declared
	var xsiName xml.Name
	var jsonKey string
	unknown := false
	if t, ok := attr(start, XSINamespace, "type"); ok {
		prefix, local, hasPrefix := strings.Cut(strings.TrimSpace(t), ":")
		if !hasPrefix {
			prefix, local = "", prefix
		}
		uri, found := d.lookup(prefix)
		if !found && !hasPrefix {
			uri = info.Declared.Name.Space // unprefixed type name without default namespace
		}
		xsiName = xml.Name{Space: uri, Local: local}
		jsonKey = prefix + local // JSON names classes by prefix and name; keep the model's prefix if known
		if p, ok := d.r.known[uri]; ok {
			jsonKey = p + local
		}
		c := d.r.byName[xsiName]
		switch {
		case c == nil || c.Abstract:
			d.p.add(CodeUnknownClass, diag.Warning, d.line(), "class %s is not known; kept as %s", t, info.Unknown.Name())
			unknown = true
		case !reflect.PointerTo(c.Type).Implements(iface):
			d.p.add(CodeUnknownClass, diag.Error, d.line(), "class %s is not a %s", t, info.Declared.Name.Local)
			unknown = true
		default:
			class = c
		}
	} else if class.Abstract {
		d.p.add(CodeMissingType, diag.Error, d.line(), "xsi:type is missing for abstract class %s", class.Name.Local)
		unknown = true
	}
	typ := class.Type
	if unknown {
		typ = info.Unknown
	}
	v := reflect.New(typ)
	if err := d.structure(start, v.Elem()); err != nil {
		return reflect.Value{}, err
	}
	if unknown {
		m, err := d.r.meta(typ)
		if err != nil {
			return reflect.Value{}, err
		}
		if m.xsi >= 0 {
			v.Elem().FieldByIndex(m.fields[m.xsi].index).Set(reflect.ValueOf(xsiName))
		}
		if m.key >= 0 {
			v.Elem().FieldByIndex(m.fields[m.key].index).SetString(jsonKey)
		}
	}
	return v.Convert(iface), nil
}

func attr(start xml.StartElement, space, local string) (string, bool) {
	for _, a := range start.Attr {
		if a.Name.Space == space && a.Name.Local == local {
			return a.Value, true
		}
	}
	return "", false
}

// text reads the character data of a simple element.
func (d *xmlDecoder) text(start xml.StartElement) (string, error) {
	var b strings.Builder
	for {
		tok, err := d.d.Token()
		if err != nil {
			return "", err
		}
		switch t := tok.(type) {
		case xml.CharData:
			b.Write(t)
		case xml.StartElement:
			d.p.add(CodeUnknownElement, diag.Error, d.line(), "unexpected element %s in simple element %s", t.Name.Local, start.Name.Local)
			if err := d.d.Skip(); err != nil {
				return "", err
			}
		case xml.EndElement:
			return b.String(), nil
		}
	}
}

// structure decodes the attributes and content of start into the struct v.
func (d *xmlDecoder) structure(start xml.StartElement, v reflect.Value) error {
	m, err := d.r.meta(v.Type())
	if err != nil {
		return err
	}
	present := map[int]bool{} // members that occurred, by field index
	for _, a := range start.Attr {
		if a.Name.Space == "xmlns" || (a.Name.Space == "" && a.Name.Local == "xmlns") || a.Name.Space == XSINamespace {
			continue
		}
		i, ok := m.byAttr[a.Name.Local]
		if !ok || a.Name.Space != "" {
			d.p.add(CodeUnknownAttribute, diag.Warning, d.line(), "unknown attribute %s", a.Name.Local)
			continue
		}
		present[i] = true
		f := m.fields[i]
		if f.kind == kFixed {
			if a.Value != f.fixed && localPart(a.Value) != localPart(f.fixed) {
				d.p.add(CodeFixedValue, diag.Warning, d.line(), "attribute %s is %q, the schema fixes %q", a.Name.Local, a.Value, f.fixed)
			}
			continue
		}
		fv := v.FieldByIndex(f.index)
		if f.ptr {
			nv := reflect.New(f.elem)
			if err := setScalar(nv.Elem(), a.Value, f.enum); err != nil {
				d.p.add(CodeBadValue, diag.Error, d.line(), "attribute %s: %v", a.Name.Local, err)
				continue
			}
			fv.Set(nv)
		} else if err := setScalar(fv, a.Value, f.enum); err != nil {
			d.p.add(CodeBadValue, diag.Error, d.line(), "attribute %s: %v", a.Name.Local, err)
		}
	}
	var text strings.Builder
	last := -1
	for {
		tok, err := d.d.Token()
		if err != nil {
			return err
		}
		switch t := tok.(type) {
		case xml.CharData:
			text.Write(t)
		case xml.StartElement:
			i, ok := m.byElem[t.Name]
			if !ok {
				if m.any >= 0 {
					raw, err := d.capture(t)
					if err != nil {
						return err
					}
					fv := v.FieldByIndex(m.fields[m.any].index)
					fv.Set(reflect.Append(fv, reflect.ValueOf(raw)))
					continue
				}
				d.p.add(CodeUnknownElement, diag.Error, d.line(), "unknown element %s", t.Name.Local)
				if err := d.d.Skip(); err != nil {
					return err
				}
				continue
			}
			f := m.fields[i]
			if i < last {
				d.p.add(CodeOrder, diag.Warning, d.line(), "element %s is out of order", t.Name.Local)
			}
			if present[i] && !f.slice && f.inner.Local == "" {
				d.p.add(CodeRepeated, diag.Error, d.line(), "element %s may occur once", t.Name.Local)
			}
			present[i] = true
			last = i
			if err := d.element(t, f, v.FieldByIndex(f.index)); err != nil {
				return err
			}
		case xml.EndElement:
			d.p.missing(m, present, d.line(), false)
			s := text.String()
			if m.text >= 0 {
				f := m.fields[m.text]
				if err := setScalar(v.FieldByIndex(f.index), s, f.enum); err != nil {
					d.p.add(CodeBadValue, diag.Error, d.line(), "%v", err)
				}
			} else if strings.TrimSpace(s) != "" {
				d.p.add(CodeBadValue, diag.Error, d.line(), "unexpected text in %s", start.Name.Local)
			}
			return nil
		}
	}
}

func localPart(s string) string {
	if i := strings.LastIndex(s, ":"); i >= 0 {
		return s[i+1:]
	}
	return s
}

// capture reads the element started by start, up to its end, into a RawElement that declares
// every namespace in scope, so it can be written back anywhere.
func (d *xmlDecoder) capture(start xml.StartElement) (RawElement, error) {
	var b bytes.Buffer
	scope := map[string]string{}
	for _, decl := range d.ns {
		for p, u := range decl {
			scope[p] = u
		}
	}
	w := rawWriter{b: &b, stack: []map[string]string{scope}}
	if err := w.start(start, true); err != nil {
		return RawElement{}, err
	}
	depth := 1
	for depth > 0 {
		tok, err := d.d.Token()
		if err != nil {
			return RawElement{}, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			if err := w.start(t, false); err != nil {
				return RawElement{}, err
			}
		case xml.EndElement:
			depth--
			w.end(t)
		case xml.CharData:
			if err := xml.EscapeText(&b, t); err != nil {
				return RawElement{}, err
			}
		}
	}
	return RawElement{Name: start.Name, XML: b.Bytes()}, nil
}

// rawWriter re-serialises tokens from xml.Decoder.Token, whose names carry namespace URIs, with
// the prefixes in scope.
type rawWriter struct {
	b     *bytes.Buffer
	stack []map[string]string // prefix -> URI
	names []string
}

func (w *rawWriter) prefixOf(uri string) (string, bool) {
	for i := len(w.stack) - 1; i >= 0; i-- {
		for p, u := range w.stack[i] {
			if u == uri {
				// the prefix must not be shadowed by an inner declaration
				shadowed := false
				for j := len(w.stack) - 1; j > i; j-- {
					if _, ok := w.stack[j][p]; ok {
						shadowed = true
					}
				}
				if !shadowed {
					return p, true
				}
			}
		}
	}
	return "", false
}

func (w *rawWriter) start(t xml.StartElement, root bool) error {
	decl := map[string]string{}
	for _, a := range t.Attr {
		if a.Name.Space == "xmlns" {
			decl[a.Name.Local] = a.Value
		} else if a.Name.Space == "" && a.Name.Local == "xmlns" {
			decl[""] = a.Value
		}
	}
	w.stack = append(w.stack, decl)
	name := t.Name.Local
	if t.Name.Space != "" {
		p, ok := w.prefixOf(t.Name.Space)
		if !ok {
			return fmt.Errorf("d2rt: no prefix for namespace %s", t.Name.Space)
		}
		if p != "" {
			name = p + ":" + name
		}
	}
	w.names = append(w.names, name)
	w.b.WriteString("<" + name)
	if root {
		// declare everything in scope that the element does not declare itself
		for _, p := range sortedKeys(w.stack[0]) {
			if _, own := decl[p]; own {
				continue
			}
			if p == "" {
				w.b.WriteString(` xmlns="`)
			} else {
				w.b.WriteString(" xmlns:" + p + `="`)
			}
			escapeAttr(w.b, w.stack[0][p])
			w.b.WriteString(`"`)
		}
	}
	for _, a := range t.Attr {
		var n string
		switch a.Name.Space {
		case "xmlns":
			n = "xmlns:" + a.Name.Local
		case "":
			n = a.Name.Local
		default:
			p, ok := w.prefixOf(a.Name.Space)
			if !ok || p == "" {
				return fmt.Errorf("d2rt: no prefix for attribute namespace %s", a.Name.Space)
			}
			n = p + ":" + a.Name.Local
		}
		w.b.WriteString(" " + n + `="`)
		escapeAttr(w.b, a.Value)
		w.b.WriteString(`"`)
	}
	w.b.WriteString(">")
	return nil
}

func (w *rawWriter) end(xml.EndElement) {
	w.b.WriteString("</" + w.names[len(w.names)-1] + ">")
	w.names = w.names[:len(w.names)-1]
	w.stack = w.stack[:len(w.stack)-1]
}

// escapeAttr writes s escaped for an attribute value; writing to a bytes.Buffer cannot fail.
func escapeAttr(b *bytes.Buffer, s string) {
	if err := xml.EscapeText(b, []byte(s)); err != nil {
		panic(err)
	}
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	return keys
}
