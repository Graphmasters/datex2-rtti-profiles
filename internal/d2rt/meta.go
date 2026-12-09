// Package d2rt is the reflection-based XML and JSON codec shared by the generated DATEX II
// packages. The generated structs carry a `d2` struct tag per field; a Registry maps classes to
// their xsi:type names and JSON wrapper keys and polymorphic interfaces to their declared class.
//
// Tag syntax: `d2:"[prefix:]name[>prefix:inner],option,..."`. Options:
//
//	attr          XML attribute (name unqualified)
//	text          simple content of the element
//	json=NAME     JSON property name
//	req           required
//	fixed=V       fixed XML value; the field is a blank struct{} and is written automatically
//	jfixed=V      fixed JSON value (default: the XML value)
//	wrap          JSON: written into the wrapper object next to the class key
//	enum          text is an enum literal; "_extended" is "extendedG" in JSON
//	any           []RawElement receiving unknown XML elements
//	anyjson       map[string]json.RawMessage receiving unknown JSON properties
//	xsitype       xml.Name receiving the xsi:type of an unknown class
//	jsonkey       string receiving the JSON wrapper key of an unknown class
package d2rt

import (
	"encoding"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"reflect"
	"strings"
	"sync"
)

// XSINamespace is the XML Schema instance namespace.
const XSINamespace = "http://www.w3.org/2001/XMLSchema-instance"

// Class describes a generated class.
type Class struct {
	Type      reflect.Type // struct type
	Name      xml.Name     // xsi:type name, Space = namespace URI
	Prefix    string       // canonical prefix of the namespace
	Abstract  bool
	JSONOrder []string // property order of a concrete class
	// Extension marks a typed extension type: it is never an xsi:type or a JSON wrapper key.
	Extension bool
}

// JSONKey is the wrapper key of the class in polymorphic JSON properties.
func (c *Class) JSONKey() string { return c.Prefix + c.Name.Local }

// Iface describes a polymorphic interface: the class the schema declares and the fallback type
// for subclasses the registry does not know.
type Iface struct {
	Type     reflect.Type // interface type
	Declared *Class
	Unknown  reflect.Type // struct type embedding the declared class and Unknown
}

// Registry holds the classes of one generated package.
type Registry struct {
	Prefixes []Prefix // namespace declarations of a written root element, in order

	uri       map[string]string // prefix -> URI
	prefix    map[string]string // URI -> prefix
	known     map[string]string // URI -> prefix, all namespaces of the model (JSON keys of unknown classes)
	byType    map[reflect.Type]*Class
	byName    map[xml.Name]*Class
	byKey     map[string]*Class
	ifaces    map[reflect.Type]*Iface
	unknownOf map[reflect.Type]*Iface // Unknown struct type -> interface
	exts      map[reflect.Type]*Class // typed extension types
	byKeyName map[string]*Class       // "prefix:Class" -> class
	ifacesOf  map[reflect.Type][]reflect.Type
	metas     sync.Map // reflect.Type -> *typeMeta
}

// Prefix is a namespace prefix and its URI.
type Prefix struct {
	Prefix, URI string
}

// NewRegistry builds a registry. ifaces maps an interface type (as reflect.TypeOf((*I)(nil)))
// to the Go type of its declared class and its Unknown type.
func NewRegistry(prefixes, known []Prefix, classes []*Class, ifaces []*Iface) *Registry {
	r := &Registry{Prefixes: prefixes, uri: map[string]string{}, prefix: map[string]string{}, known: map[string]string{},
		byType: map[reflect.Type]*Class{}, byName: map[xml.Name]*Class{}, byKey: map[string]*Class{},
		ifaces: map[reflect.Type]*Iface{}, unknownOf: map[reflect.Type]*Iface{},
		exts: map[reflect.Type]*Class{}, byKeyName: map[string]*Class{}, ifacesOf: map[reflect.Type][]reflect.Type{}}
	for _, p := range prefixes {
		r.uri[p.Prefix] = p.URI
		r.prefix[p.URI] = p.Prefix
	}
	for _, p := range known {
		r.known[p.URI] = p.Prefix
	}
	for _, c := range classes {
		c.Name.Space = r.uri[c.Prefix]
		if c.Extension {
			r.exts[c.Type] = c
			continue
		}
		r.byType[c.Type] = c
		r.byName[c.Name] = c
		r.byKeyName[c.Prefix+":"+c.Name.Local] = c
		if !c.Abstract {
			r.byKey[c.JSONKey()] = c
		}
	}
	for _, i := range ifaces {
		if i.Type.Kind() == reflect.Pointer {
			i.Type = i.Type.Elem()
		}
		r.ifaces[i.Type] = i
		r.unknownOf[i.Unknown] = i
		r.ifacesOf[i.Declared.Type] = append(r.ifacesOf[i.Declared.Type], i.Type)
	}
	return r
}

// ClassOf returns the class of a struct type.
func (r *Registry) ClassOf(t reflect.Type) *Class { return r.byType[t] }

// Ifaces returns the polymorphic interfaces.
func (r *Registry) Ifaces() map[reflect.Type]*Iface { return r.ifaces }

// Field kinds.
const (
	kScalar  = iota // string, bool, int, float or encoding.TextMarshaler, maybe behind a pointer
	kStruct         // struct, maybe behind a pointer
	kIface          // polymorphic interface
	kRaw            // RawValue: content of a type outside the generated namespaces
	kAny            // []RawElement collector
	kAnyJSON        // map[string]json.RawMessage collector
	kXSIType        // xml.Name of an unknown class
	kJSONKey        // JSON key of an unknown class
	kFixed          // blank field: fixed attribute value
)

type fieldMeta struct {
	index  []int
	name   xml.Name // element or attribute name, Space = namespace URI ("" for attributes)
	inner  xml.Name // second step of a "a>b" path
	json   string
	kind   int
	ptr    bool // optional single value behind a pointer
	slice  bool // repeated
	attr   bool
	text   bool
	req    bool
	wrap   bool
	enum   bool
	fixed  string
	jfixed string
	elem   reflect.Type // element type (after slice and pointer)
	goName string
}

type typeMeta struct {
	fields []*fieldMeta
	byElem map[xml.Name]int
	byAttr map[string]int
	byJSON map[string]int
	text   int // index of the text field or -1
	any    int // -1 if none
	anyJS  int
	xsi    int
	key    int
	order  []int // JSON property order (field indices)
}

var (
	textMarshaler   = reflect.TypeOf((*encoding.TextMarshaler)(nil)).Elem()
	textUnmarshaler = reflect.TypeOf((*encoding.TextUnmarshaler)(nil)).Elem()
	rawElementsType = reflect.TypeOf([]RawElement(nil))
	rawJSONMapType  = reflect.TypeOf(map[string]json.RawMessage(nil))
	rawValueType    = reflect.TypeOf(RawValue{})
	xmlNameType     = reflect.TypeOf(xml.Name{})
)

func isScalar(t reflect.Type) bool {
	if reflect.PointerTo(t).Implements(textUnmarshaler) && t.Implements(textMarshaler) {
		return true
	}
	switch t.Kind() {
	case reflect.String, reflect.Bool, reflect.Int, reflect.Int64, reflect.Int32, reflect.Float64, reflect.Float32:
		return true
	default:
		return false
	}
}

func (r *Registry) meta(t reflect.Type) (*typeMeta, error) {
	if cached, ok := r.metas.Load(t); ok {
		if m, ok := cached.(*typeMeta); ok {
			return m, nil
		}
	}
	m := &typeMeta{byElem: map[xml.Name]int{}, byAttr: map[string]int{}, byJSON: map[string]int{}, text: -1, any: -1, anyJS: -1, xsi: -1, key: -1}
	if err := r.collect(t, nil, m); err != nil {
		return nil, err
	}
	if c := r.byType[t]; c != nil && len(c.JSONOrder) > 0 {
		seen := map[int]bool{}
		for _, name := range c.JSONOrder {
			i, ok := m.byJSON[name]
			if !ok {
				return nil, fmt.Errorf("d2rt: %s: JSON order names unknown property %s", t, name)
			}
			m.order = append(m.order, i)
			seen[i] = true
		}
		for i, f := range m.fields {
			if !seen[i] && f.json != "" && !f.wrap {
				m.order = append(m.order, i)
			}
		}
	} else {
		for i, f := range m.fields {
			if f.json != "" && !f.wrap {
				m.order = append(m.order, i)
			}
		}
	}
	r.metas.Store(t, m)
	return m, nil
}

func (r *Registry) collect(t reflect.Type, index []int, m *typeMeta) error {
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		idx := append(append([]int(nil), index...), i)
		tag, hasTag := sf.Tag.Lookup("d2")
		if sf.Anonymous && !hasTag {
			if sf.Type.Kind() != reflect.Struct {
				return fmt.Errorf("d2rt: %s.%s: embedded non-struct", t, sf.Name)
			}
			if err := r.collect(sf.Type, idx, m); err != nil {
				return err
			}
			continue
		}
		if !hasTag {
			continue
		}
		f, err := r.parseField(t, sf, idx, tag)
		if err != nil {
			return err
		}
		n := len(m.fields)
		m.fields = append(m.fields, f)
		switch {
		case f.kind == kAny:
			m.any = n
		case f.kind == kAnyJSON:
			m.anyJS = n
		case f.kind == kXSIType:
			m.xsi = n
		case f.kind == kJSONKey:
			m.key = n
		case f.text:
			m.text = n
		case f.attr:
			m.byAttr[f.name.Local] = n
		default:
			if _, dup := m.byElem[f.name]; dup {
				return fmt.Errorf("d2rt: %s: element %s declared twice", t, f.name.Local)
			}
			m.byElem[f.name] = n
		}
		if f.json != "" {
			if _, dup := m.byJSON[f.json]; dup {
				return fmt.Errorf("d2rt: %s: JSON property %s declared twice", t, f.json)
			}
			m.byJSON[f.json] = n
		}
	}
	return nil
}

func (r *Registry) qualify(t reflect.Type, s string) (xml.Name, error) {
	p, local, ok := strings.Cut(s, ":")
	if !ok {
		return xml.Name{Local: s}, nil
	}
	uri, ok := r.uri[p]
	if !ok {
		return xml.Name{}, fmt.Errorf("d2rt: %s: unknown prefix %q", t, p)
	}
	return xml.Name{Space: uri, Local: local}, nil
}

func (r *Registry) parseField(t reflect.Type, sf reflect.StructField, idx []int, tag string) (*fieldMeta, error) {
	parts := strings.Split(tag, ",")
	f := &fieldMeta{index: idx, goName: sf.Name}
	path := parts[0]
	outer, inner, hasInner := strings.Cut(path, ">")
	var err error
	if f.name, err = r.qualify(t, outer); err != nil {
		return nil, err
	}
	if hasInner {
		if f.inner, err = r.qualify(t, inner); err != nil {
			return nil, err
		}
	}
	f.json = f.name.Local
	for _, p := range parts[1:] {
		k, v, _ := strings.Cut(p, "=")
		switch k {
		case "attr":
			f.attr = true
		case "text":
			f.text = true
		case "json":
			f.json = v
		case "req":
			f.req = true
		case "fixed":
			f.fixed, f.kind = v, kFixed
		case "jfixed":
			f.jfixed = v
		case "wrap":
			f.wrap = true
		case "enum":
			f.enum = true
		case "any":
			f.kind = kAny
		case "anyjson":
			f.kind = kAnyJSON
		case "xsitype":
			f.kind = kXSIType
		case "jsonkey":
			f.kind = kJSONKey
		default:
			return nil, fmt.Errorf("d2rt: %s.%s: unknown tag option %q", t, sf.Name, k)
		}
	}
	if f.kind == kFixed && f.jfixed == "" {
		f.jfixed = f.fixed
	}
	ft := sf.Type
	switch f.kind {
	case kAny:
		if ft != rawElementsType {
			return nil, fmt.Errorf("d2rt: %s.%s: any needs []RawElement", t, sf.Name)
		}
		f.json = ""
		return f, nil
	case kAnyJSON:
		if ft != rawJSONMapType {
			return nil, fmt.Errorf("d2rt: %s.%s: anyjson needs map[string]json.RawMessage", t, sf.Name)
		}
		f.json = ""
		return f, nil
	case kXSIType:
		if ft != xmlNameType {
			return nil, fmt.Errorf("d2rt: %s.%s: xsitype needs xml.Name", t, sf.Name)
		}
		f.json = ""
		return f, nil
	case kJSONKey:
		f.json = ""
		return f, nil
	case kFixed:
		return f, nil
	}
	if ft.Kind() == reflect.Slice {
		f.slice = true
		ft = ft.Elem()
	} else if ft.Kind() == reflect.Pointer {
		f.ptr = true
		ft = ft.Elem()
	}
	f.elem = ft
	switch {
	case ft == rawValueType:
		f.kind = kRaw
	case isScalar(ft):
		f.kind = kScalar
	case ft.Kind() == reflect.Interface:
		if _, ok := r.ifaces[ft]; !ok {
			return nil, fmt.Errorf("d2rt: %s.%s: interface %s is not registered", t, sf.Name, ft)
		}
		f.kind = kIface
	case ft.Kind() == reflect.Struct:
		f.kind = kStruct
	default:
		return nil, fmt.Errorf("d2rt: %s.%s: unsupported type %s", t, sf.Name, sf.Type)
	}
	return f, nil
}
