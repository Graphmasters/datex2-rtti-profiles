package d2rt

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"sort"
	"strconv"

	"github.com/Graphmasters/datex2-rtti-profiles/diag"
)

const (
	xmlExtended  = "_extended"
	jsonExtended = "extendedG"
)

// CodeJSONText reports a value whose JSON form had to be adjusted (e.g. a time without offset).
const CodeJSONText diag.Code = "encode.json-text"

// JSONTexter is implemented by scalars whose JSON text differs from their XML text. A non-empty
// note is reported as a warning.
type JSONTexter interface {
	JSONText() (text, note string, err error)
}

// ---- decoding ----

type jsonDecoder struct {
	r *Registry
	p problems
}

// DecodeJSON decodes a DATEX II JSON document into root, a pointer to a struct whose fields name
// the possible top-level properties.
func (r *Registry) DecodeJSON(in io.Reader, root any) ([]diag.Issue, error) {
	rv := reflect.ValueOf(root)
	if rv.Kind() != reflect.Pointer || rv.Elem().Kind() != reflect.Struct {
		return nil, errors.New("d2rt: root must be a pointer to a struct")
	}
	dec := json.NewDecoder(in)
	dec.UseNumber()
	var doc any
	if err := dec.Decode(&doc); err != nil {
		return nil, err
	}
	obj, ok := doc.(map[string]any)
	if !ok {
		return nil, errors.New("d2rt: the document is not a JSON object")
	}
	d := &jsonDecoder{r: r}
	if err := d.object(obj, rv.Elem(), nil); err != nil {
		return d.p.issues, err
	}
	return d.p.issues, nil
}

// object decodes the properties of obj into the struct v. skip names properties that belong to
// the enclosing wrapper.
func (d *jsonDecoder) object(obj map[string]any, v reflect.Value, skip map[string]bool) error {
	m, err := d.r.meta(v.Type())
	if err != nil {
		return err
	}
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	present := map[int]bool{}
	for _, k := range keys {
		if skip[k] {
			continue
		}
		val := obj[k]
		i, ok := m.byJSON[k]
		if !ok || m.fields[i].wrap {
			if m.anyJS >= 0 {
				raw, err := json.Marshal(val)
				if err != nil {
					return err
				}
				fv := v.FieldByIndex(m.fields[m.anyJS].index)
				if fv.IsNil() {
					fv.Set(reflect.MakeMap(fv.Type()))
				}
				fv.SetMapIndex(reflect.ValueOf(k), reflect.ValueOf(json.RawMessage(raw)))
				continue
			}
			d.p.push(k)
			d.p.add(CodeUnknownProperty, diag.Error, 0, "unknown property %s", k)
			d.p.pop()
			continue
		}
		present[i] = true
		f := m.fields[i]
		d.p.push(k)
		err := d.field(f, val, v.FieldByIndex(f.index))
		d.p.pop()
		if err != nil {
			return err
		}
	}
	d.p.missing(m, present, 0, true)
	return nil
}

func (d *jsonDecoder) field(f *fieldMeta, val any, dst reflect.Value) error {
	if f.kind == kFixed {
		if s, ok := val.(string); !ok || s != f.jfixed {
			d.p.add(CodeFixedValue, diag.Warning, 0, "value %v, the schema fixes %q", val, f.jfixed)
		}
		return nil
	}
	if f.slice {
		arr, ok := val.([]any)
		if !ok {
			d.p.add(CodeBadValue, diag.Error, 0, "want an array")
			return nil
		}
		for i, item := range arr {
			d.p.push(strconv.Itoa(i))
			nv := reflect.New(f.elem).Elem()
			ok, err := d.value(f, item, nv)
			d.p.pop()
			if err != nil {
				return err
			}
			if ok {
				dst.Set(reflect.Append(dst, nv))
			}
		}
		return nil
	}
	if f.ptr {
		nv := reflect.New(f.elem)
		ok, err := d.value(f, val, nv.Elem())
		if ok {
			dst.Set(nv)
		}
		return err
	}
	_, err := d.value(f, val, dst)
	return err
}

// value decodes one JSON value into v; ok is false if nothing usable was decoded.
func (d *jsonDecoder) value(f *fieldMeta, val any, v reflect.Value) (bool, error) {
	switch f.kind {
	case kScalar:
		var s string
		switch x := val.(type) {
		case string:
			s = x
			if f.enum && s == jsonExtended {
				s = xmlExtended
			}
		case json.Number:
			s = x.String()
		case bool:
			s = strconv.FormatBool(x)
		default:
			d.p.add(CodeBadValue, diag.Error, 0, "want a simple value, got %T", val)
			return false, nil
		}
		if err := setScalar(v, s, f.enum); err != nil {
			d.p.add(CodeBadValue, diag.Error, 0, "%v", err)
			return false, nil
		}
		return true, nil
	case kRaw:
		raw, err := json.Marshal(val)
		if err != nil {
			return false, err
		}
		v.Set(reflect.ValueOf(RawValue{JSON: raw}))
		return true, nil
	case kStruct:
		obj, ok := val.(map[string]any)
		if !ok {
			d.p.add(CodeBadValue, diag.Error, 0, "want an object")
			return false, nil
		}
		return true, d.object(obj, v, nil)
	case kIface:
		obj, ok := val.(map[string]any)
		if !ok {
			d.p.add(CodeBadValue, diag.Error, 0, "want a wrapper object")
			return false, nil
		}
		pv, err := d.polymorphic(obj, f.elem)
		if err != nil || !pv.IsValid() {
			return false, err
		}
		v.Set(pv)
		return true, nil
	}
	return false, fmt.Errorf("d2rt: field %s cannot hold a JSON value", f.goName)
}

// polymorphic decodes a wrapper object {"<prefix><Class>": {...}} (plus wrapper attributes).
func (d *jsonDecoder) polymorphic(obj map[string]any, iface reflect.Type) (reflect.Value, error) {
	info := d.r.ifaces[iface]
	declared, err := d.r.meta(info.Declared.Type)
	if err != nil {
		return reflect.Value{}, err
	}
	wrapAttrs := map[string]bool{}
	for _, f := range declared.fields {
		if f.wrap {
			wrapAttrs[f.json] = true
		}
	}
	var key string
	var body map[string]any
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys) // the first class key in sort order wins, every time
	for _, k := range keys {
		val := obj[k]
		if wrapAttrs[k] || (k == "versionG" && len(wrapAttrs) > 0) {
			continue
		}
		if key != "" {
			d.p.add(CodeWrapper, diag.Error, 0, "wrapper has more than one class key (%s, %s)", key, k)
			continue
		}
		b, ok := val.(map[string]any)
		if !ok {
			d.p.add(CodeWrapper, diag.Error, 0, "wrapper key %s does not hold an object", k)
			continue
		}
		key, body = k, b
	}
	if key == "" {
		d.p.add(CodeWrapper, diag.Error, 0, "wrapper has no class key")
		return reflect.Value{}, nil
	}
	typ, unknown := info.Unknown, true
	if c := d.r.byKey[key]; c != nil && reflect.PointerTo(c.Type).Implements(iface) {
		typ, unknown = c.Type, false
	} else {
		d.p.add(CodeUnknownClass, diag.Warning, 0, "class %s is not known; kept as %s", key, info.Unknown.Name())
	}
	pv := reflect.New(typ)
	d.p.push(key)
	err = d.object(body, pv.Elem(), nil)
	d.p.pop()
	if err != nil {
		return reflect.Value{}, err
	}
	m, err := d.r.meta(typ)
	if err != nil {
		return reflect.Value{}, err
	}
	for _, f := range m.fields {
		if !f.wrap {
			continue
		}
		val, ok := obj[f.json]
		if !ok {
			continue
		}
		d.p.push(f.json)
		err := d.field(f, val, pv.Elem().FieldByIndex(f.index))
		d.p.pop()
		if err != nil {
			return reflect.Value{}, err
		}
	}
	if unknown && m.key >= 0 {
		pv.Elem().FieldByIndex(m.fields[m.key].index).SetString(key)
	}
	return pv.Convert(iface), nil
}

// ---- encoding ----

type jsonEncoder struct {
	r *Registry
	b bytes.Buffer
	p problems
}

// EncodeJSON writes root as an indented DATEX II JSON document. Content that only exists in XML
// form (raw XML of unknown extensions) is dropped and reported.
func (r *Registry) EncodeJSON(out io.Writer, root any) ([]diag.Issue, error) {
	rv := reflect.ValueOf(root)
	if rv.Kind() != reflect.Pointer || rv.Elem().Kind() != reflect.Struct {
		return nil, errors.New("d2rt: root must be a pointer to a struct")
	}
	e := &jsonEncoder{r: r}
	if err := e.object(rv.Elem()); err != nil {
		return nil, err
	}
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, e.b.Bytes(), "", "  "); err != nil {
		return nil, fmt.Errorf("d2rt: invalid JSON written: %w", err)
	}
	pretty.WriteByte('\n')
	_, err := out.Write(pretty.Bytes())
	return e.p.issues, err
}

func (e *jsonEncoder) str(s string) {
	enc := json.NewEncoder(&e.b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil { // cannot fail for a string
		panic(err)
	}
	e.b.Truncate(e.b.Len() - 1) // Encode appends a newline
}

// object writes the struct v as a JSON object. Wrapper attributes are written by polymorphic.
func (e *jsonEncoder) object(v reflect.Value) error {
	m, err := e.r.meta(v.Type())
	if err != nil {
		return err
	}
	e.b.WriteByte('{')
	first := true
	sep := func() {
		if !first {
			e.b.WriteByte(',')
		}
		first = false
	}
	for _, i := range m.order {
		f := m.fields[i]
		if f.kind == kFixed {
			sep()
			e.str(f.json)
			e.b.WriteByte(':')
			e.str(f.jfixed)
			continue
		}
		fv := v.FieldByIndex(f.index)
		alwaysWrite := f.req && !f.slice && fv.Kind() != reflect.Pointer && fv.Kind() != reflect.Interface
		if empty(fv) && !alwaysWrite {
			continue
		}
		sep()
		e.str(f.json)
		e.b.WriteByte(':')
		if err := e.field(f, fv); err != nil {
			return err
		}
	}
	if m.anyJS >= 0 {
		fv := v.FieldByIndex(m.fields[m.anyJS].index)
		keys := make([]string, 0, fv.Len())
		for _, k := range fv.MapKeys() {
			keys = append(keys, k.String())
		}
		sort.Strings(keys)
		for _, k := range keys {
			sep()
			e.str(k)
			e.b.WriteByte(':')
			raw, _ := fv.MapIndex(reflect.ValueOf(k)).Interface().(json.RawMessage) //nolint:errcheck // the field type is checked in parseField
			e.b.Write(raw)
		}
	}
	if m.any >= 0 {
		if n := v.FieldByIndex(m.fields[m.any].index).Len(); n > 0 && (m.anyJS < 0 || v.FieldByIndex(m.fields[m.anyJS].index).Len() == 0) {
			// Content that is there in JSON form too is not lost.
			e.p.add(CodeDroppedRaw, diag.Warning, 0, "%s: %d XML elements cannot be written as JSON", v.Type().Name(), n)
		}
	}
	e.b.WriteByte('}')
	return nil
}

func (e *jsonEncoder) field(f *fieldMeta, v reflect.Value) error {
	if f.slice {
		e.b.WriteByte('[')
		for i := 0; i < v.Len(); i++ {
			if i > 0 {
				e.b.WriteByte(',')
			}
			if err := e.value(f, v.Index(i)); err != nil {
				return err
			}
		}
		e.b.WriteByte(']')
		return nil
	}
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	return e.value(f, v)
}

func (e *jsonEncoder) value(f *fieldMeta, v reflect.Value) error {
	switch f.kind {
	case kScalar:
		s, err := formatScalar(v)
		if err != nil {
			return fmt.Errorf("d2rt: %s: %w", f.goName, err)
		}
		if jt, ok := v.Interface().(JSONTexter); ok {
			text, note, err := jt.JSONText()
			if err != nil {
				return fmt.Errorf("d2rt: %s: %w", f.goName, err)
			}
			if note != "" {
				e.p.add(CodeJSONText, diag.Warning, 0, "%s: %s", f.name.Local, note)
			}
			e.str(text)
			return nil
		}
		switch v.Kind() { //nolint:exhaustive // numbers and booleans are written bare, everything else as a string
		case reflect.Bool, reflect.Int, reflect.Int32, reflect.Int64, reflect.Float32, reflect.Float64:
			e.b.WriteString(s)
		default:
			if f.enum && s == xmlExtended {
				s = jsonExtended
			}
			e.str(s)
		}
	case kRaw:
		raw, _ := v.Interface().(RawValue) //nolint:errcheck // kRaw fields have this type
		if len(raw.JSON) == 0 {
			e.p.add(CodeDroppedRaw, diag.Warning, 0, "%s: XML content cannot be written as JSON", f.name.Local)
			e.b.WriteString("null")
			return nil
		}
		e.b.Write(raw.JSON)
	case kStruct:
		return e.object(v)
	case kIface:
		return e.polymorphic(f, v)
	}
	return nil
}

func (e *jsonEncoder) polymorphic(f *fieldMeta, v reflect.Value) error {
	ptr := v.Elem()
	if ptr.Kind() != reflect.Pointer || ptr.IsNil() {
		return fmt.Errorf("d2rt: %s: interface holds %s, want a non-nil pointer", f.goName, ptr.Type())
	}
	st := ptr.Elem()
	m, err := e.r.meta(st.Type())
	if err != nil {
		return err
	}
	var key string
	if c := e.r.byType[st.Type()]; c != nil {
		if c.Abstract {
			return fmt.Errorf("d2rt: %s: class %s is abstract", f.goName, c.Name.Local)
		}
		key = c.JSONKey()
	} else if _, ok := e.r.unknownOf[st.Type()]; ok {
		key = st.FieldByIndex(m.fields[m.key].index).String()
		if key == "" {
			return fmt.Errorf("d2rt: %s: unknown class without a JSON key", f.goName)
		}
	} else {
		return fmt.Errorf("d2rt: %s: %s is not a registered class", f.goName, st.Type())
	}
	e.b.WriteByte('{')
	for _, wf := range m.fields {
		if !wf.wrap {
			continue
		}
		if wf.kind == kFixed {
			e.str(wf.json)
			e.b.WriteByte(':')
			e.str(wf.jfixed)
			e.b.WriteByte(',')
			continue
		}
		fv := st.FieldByIndex(wf.index)
		if empty(fv) {
			continue
		}
		e.str(wf.json)
		e.b.WriteByte(':')
		if err := e.field(wf, fv); err != nil {
			return err
		}
		e.b.WriteByte(',')
	}
	e.str(key)
	e.b.WriteByte(':')
	if err := e.object(st); err != nil {
		return err
	}
	e.b.WriteByte('}')
	return nil
}
