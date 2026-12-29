package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Kinds of complex types.
const (
	kindClass     = iota // a DATEX II class (sequence and/or attributes, maybe a base class)
	kindEnumValue        // _XEnum: enum value with an _extendedValue attribute
	kindExtension        // _XExtensionType: extension slot with typed elements and xs:any
	kindText             // simple content with attributes (MultilingualStringValue)
)

type model struct {
	files   []*xsdFile
	byNS    map[string]string // namespace URI -> prefix
	nsURI   map[string]string // prefix -> namespace URI
	nsFile  map[string]string // prefix -> file stem, e.g. sit -> Situation
	types   map[qname]*ctype
	simples map[qname]*stype
	order   []qname // complex types in file order
	core    map[string]bool
	json    map[string]map[string]jsonDef // prefix -> def name -> def
	goNames map[string]int                // generated Go name -> number of XSD types that want it
}

type ctype struct {
	Name     qname
	Kind     int
	Abstract bool
	Base     *ctype
	BaseName *qname
	Doc      string
	Fields   []*field // own fields: attributes first, then elements, in XSD order
	HasAny   bool
	Subs     []*ctype
	Text     *qname // simple content type (kindEnumValue, kindText)
	GoName   string
	Skip     string   // reason the type is not generated, "" if it is
	JSONOrd  []string // JSON property order of a concrete class, from the JSON Schema
}

type field struct {
	Owner    *ctype
	XMLName  string
	Attr     bool
	Type     qname
	Min, Max int // Max -1 = unbounded
	Fixed    string
	Doc      string
	JSONName string
	Group    int  // 1 data value, 2 association, 3 extension slot (used by the diagrams)
	Wrapper  bool // JSON: written next to the class key in the wrapper object (PayloadPublication)
}

type stype struct {
	Name      qname
	Base      qname
	Enum      []enumLit
	MaxLength string
	Pattern   string
	Doc       string
	GoName    string
}

type enumLit struct {
	Value, Doc string
}

type jsonDef struct {
	Title       string                     `json:"title"`
	Description string                     `json:"description"`
	Type        string                     `json:"type"`
	Properties  map[string]json.RawMessage `json:"properties"`
	Required    []string                   `json:"required"`
	Enum        []string                   `json:"enum"`
	Order       []string                   `json:"-"`
}

func (d jsonDef) isWrapper() bool {
	return strings.HasPrefix(d.Description, "Only one of the properties")
}

type jsonProp struct {
	Ref     string          `json:"$ref"`
	Type    string          `json:"type"`
	Items   *jsonProp       `json:"items"`
	Default json.RawMessage `json:"default"`
}

func newModel(files []*xsdFile, core []string) *model {
	m := &model{files: files, byNS: map[string]string{}, nsURI: map[string]string{}, nsFile: map[string]string{},
		types: map[qname]*ctype{}, simples: map[qname]*stype{}, core: map[string]bool{}, json: map[string]map[string]jsonDef{}}
	for _, p := range core {
		m.core[p] = true
	}
	return m
}

func loadModel(dir string, core []string) (*model, error) {
	files, err := readXSDs(filepath.Join(dir, "xsd"))
	if err != nil {
		return nil, err
	}
	m := newModel(files, core)
	for _, f := range files {
		m.byNS[f.Namespace] = f.Prefix
		m.nsURI[f.Prefix] = f.Namespace
		m.nsFile[f.Prefix] = strings.TrimSuffix(strings.TrimPrefix(filepath.Base(f.Path), "DATEXII_3_"), ".xsd")
	}
	for _, f := range files {
		if err := m.addFile(f); err != nil {
			return nil, fmt.Errorf("%s: %w", f.Path, err)
		}
	}
	for _, p := range core {
		if _, ok := m.nsURI[p]; !ok {
			return nil, fmt.Errorf("core namespace %s has no schema", p)
		}
	}
	if err := m.link(); err != nil {
		return nil, err
	}
	if err := m.loadJSON(filepath.Join(dir, "json")); err != nil {
		return nil, err
	}
	m.name()
	return m, nil
}

func (m *model) addFile(f *xsdFile) error {
	for i := range f.Schema.SimpleTypes {
		st := &f.Schema.SimpleTypes[i]
		s := &stype{Name: qname{f.Prefix, st.Name}, Doc: clean(st.Doc)}
		base, err := f.resolve(st.Restriction.Base, m.byNS)
		if err != nil {
			return err
		}
		s.Base = base
		for _, e := range st.Restriction.Enumerations {
			s.Enum = append(s.Enum, enumLit{e.Value, clean(e.Doc)})
		}
		if st.Restriction.MaxLength != nil {
			s.MaxLength = st.Restriction.MaxLength.Value
		}
		if st.Restriction.Pattern != nil {
			s.Pattern = st.Restriction.Pattern.Value
		}
		m.simples[s.Name] = s
	}
	for i := range f.Schema.ComplexTypes {
		ct := &f.Schema.ComplexTypes[i]
		t := &ctype{Name: qname{f.Prefix, ct.Name}, Abstract: ct.Abstract, Doc: clean(ct.Doc)}
		attrs, seq := ct.Attributes, ct.Sequence
		switch {
		case ct.SimpleContent != nil:
			ext := ct.SimpleContent.Extension
			base, err := f.resolve(ext.Base, m.byNS)
			if err != nil {
				return err
			}
			t.Text = &base
			t.Kind = kindText
			attrs = ext.Attributes
			if len(attrs) == 1 && attrs[0].Name == "_extendedValue" {
				t.Kind = kindEnumValue
			}
		case ct.ComplexContent != nil:
			ext := ct.ComplexContent.Extension
			base, err := f.resolve(ext.Base, m.byNS)
			if err != nil {
				return err
			}
			t.BaseName = &base
			attrs, seq = ext.Attributes, ext.Sequence
		}
		if strings.HasPrefix(ct.Name, "_") && strings.HasSuffix(ct.Name, "ExtensionType") {
			t.Kind = kindExtension
		}
		for _, a := range attrs {
			if t.Kind == kindEnumValue {
				break
			}
			// An attribute without type is a string (XSD: anySimpleType); v2 schemas declare
			// targetClass and the profile's extensionName that way.
			typ := qname{"xs", "string"}
			if a.Type != "" {
				var err error
				if typ, err = f.resolve(a.Type, m.byNS); err != nil {
					return err
				}
			}
			min := 0
			if a.Use == "required" {
				min = 1
			}
			t.Fields = append(t.Fields, &field{Owner: t, XMLName: a.Name, Attr: true, Type: typ, Min: min, Max: 1, Fixed: a.Fixed, Doc: clean(a.Doc)})
		}
		if seq != nil {
			t.HasAny = len(seq.Any) > 0
			for _, e := range seq.Elements {
				min, err := occurs(e.MinOccurs, 1)
				if err != nil {
					return err
				}
				max, err := occurs(e.MaxOccurs, 1)
				if err != nil {
					return err
				}
				fd := &field{Owner: t, XMLName: e.Name, Min: min, Max: max, Doc: clean(e.Doc)}
				if e.ComplexType != nil {
					// Only MultilingualString.values has an anonymous type; it maps to a
					// hand-written Go type, so the inner structure is not modelled.
					if t.Name.Local != "MultilingualString" {
						return fmt.Errorf("anonymous complex type in %s.%s", t.Name, e.Name)
					}
					fd.Type = qname{t.Name.Prefix, "MultilingualStringValue"}
				} else {
					typ, err := f.resolve(e.Type, m.byNS)
					if err != nil {
						return err
					}
					fd.Type = typ
				}
				t.Fields = append(t.Fields, fd)
			}
		}
		m.types[t.Name] = t
		m.order = append(m.order, t.Name)
	}
	return nil
}

func (m *model) link() error {
	for _, n := range m.order {
		t := m.types[n]
		if t.BaseName != nil {
			b, ok := m.types[*t.BaseName]
			if !ok {
				return fmt.Errorf("%s: unknown base %s", n, t.BaseName)
			}
			t.Base = b
			b.Subs = append(b.Subs, t)
		}
		for _, f := range t.Fields {
			if f.Type.Prefix == "xs" {
				continue
			}
			if _, ok := m.types[f.Type]; ok {
				continue
			}
			if _, ok := m.simples[f.Type]; ok {
				continue
			}
			return fmt.Errorf("%s.%s: unknown type %s", n, f.XMLName, f.Type)
		}
	}
	return nil
}

// polymorphic reports whether a class has subclasses anywhere in the model. The typed reference
// types (_XReference, _XVersionedReference) specialise com:Reference only to fix the target
// class; they do not make Reference polymorphic.
func (t *ctype) polymorphic() bool {
	for _, s := range t.Subs {
		if !strings.HasPrefix(s.Name.Local, "_") {
			return true
		}
	}
	return false
}

// all returns the fields of t and its bases, base first.
func (t *ctype) all() []*field {
	if t.Base == nil {
		return t.Fields
	}
	return append(append([]*field(nil), t.Base.all()...), t.Fields...)
}

// concrete returns t and all its non-abstract descendants.
func (t *ctype) concrete() []*ctype {
	var out []*ctype
	if !t.Abstract {
		out = append(out, t)
	}
	for _, s := range t.Subs {
		out = append(out, s.concrete()...)
	}
	return out
}

// primitive follows a simple type to its XSD built-in type.
func (m *model) primitive(q qname) (string, *stype) {
	var first *stype
	for q.Prefix != "xs" {
		s, ok := m.simples[q]
		if !ok {
			return "", nil
		}
		if first == nil {
			first = s
		}
		q = s.Base
	}
	return q.Local, first
}

func (m *model) loadJSON(dir string) error {
	for prefix, stem := range m.nsFile {
		path := filepath.Join(dir, "DATEXII_3_"+stem+".json")
		data, err := os.ReadFile(path) // #nosec G304 -- generator input
		if err != nil {
			return err
		}
		var doc struct {
			Defs map[string]json.RawMessage `json:"$defs"`
		}
		if err = json.Unmarshal(data, &doc); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		defs := map[string]jsonDef{}
		for name, raw := range doc.Defs {
			var d jsonDef
			if err = json.Unmarshal(raw, &d); err != nil {
				return fmt.Errorf("%s %s: %w", path, name, err)
			}
			d.Order, err = propertyOrder(raw)
			if err != nil {
				return fmt.Errorf("%s %s: %w", path, name, err)
			}
			defs[name] = d
		}
		m.json[prefix] = defs
	}
	return nil
}

// propertyOrder returns the keys of the "properties" object in document order.
func propertyOrder(raw json.RawMessage) ([]string, error) {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil {
		return nil, err
	}
	props, ok := top["properties"]
	if !ok {
		return nil, nil
	}
	dec := json.NewDecoder(strings.NewReader(string(props)))
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	var keys []string
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, ok := tok.(string)
		if !ok {
			return nil, fmt.Errorf("property name %v is not a string", tok)
		}
		keys = append(keys, key)
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			return nil, err
		}
	}
	return keys, nil
}

// jsonDefName is the JSON Schema definition name of a complex type. Implementation types
// (_X) are XG; the indexed wrappers (_LocationContainedInItinerary) are named after their
// property, with a lower-case first letter.
func jsonDefName(t *ctype) string {
	if !strings.HasPrefix(t.Name.Local, "_") {
		return t.Name.Local
	}
	n := strings.TrimPrefix(t.Name.Local, "_")
	for _, f := range t.Fields {
		if f.Attr && f.XMLName == "index" {
			return lowerFirst(n) + "G"
		}
	}
	return n + "G"
}

// goBase is the Go name of a type before collision handling.
func goBase(q qname, complex bool) string {
	n := q.Local
	if complex && strings.HasPrefix(n, "_") {
		n = strings.TrimPrefix(n, "_")
		n = strings.TrimSuffix(n, "Type") // _XExtensionType -> XExtension
	}
	return n
}

// name assigns Go names. A name wanted by types of more than one namespace gets the namespace
// prefix on every type, computed over all namespaces, so adding a namespace to the generated set
// never renames an existing type.
func (m *model) name() {
	m.goNames = map[string]int{}
	owners := map[string]map[string]bool{}
	add := func(n, prefix string) {
		if owners[n] == nil {
			owners[n] = map[string]bool{}
		}
		owners[n][prefix] = true
	}
	for _, t := range m.types {
		add(goBase(t.Name, true), t.Name.Prefix)
	}
	for _, s := range m.simples {
		if len(s.Enum) > 0 {
			add(goBase(s.Name, false), s.Name.Prefix)
		}
	}
	pick := func(q qname, complex bool) string {
		n := goBase(q, complex)
		if len(owners[n]) > 1 {
			n = strings.ToUpper(q.Prefix[:1]) + q.Prefix[1:] + n
		}
		return n
	}
	for _, t := range m.types {
		t.GoName = pick(t.Name, true)
		// An indexed helper type _X next to a class X (v2: _GroupOfParkingSpaces) is XIndexed.
		if strings.HasPrefix(t.Name.Local, "_") && !strings.HasSuffix(t.Name.Local, "Type") {
			if _, ok := m.types[qname{t.Name.Prefix, t.Name.Local[1:]}]; ok {
				t.GoName += "Indexed"
			}
		}
	}
	for _, s := range m.simples {
		if len(s.Enum) > 0 {
			s.GoName = pick(s.Name, false)
		}
	}
}

// defaultOf returns the JSON "default" of a property, as a string.
func defaultOf(d jsonDef, prop string) string {
	raw, ok := d.Properties[prop]
	if !ok {
		return ""
	}
	var p jsonProp
	if json.Unmarshal(raw, &p) != nil || len(p.Default) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(p.Default, &s) != nil {
		return ""
	}
	return s
}

func sortedKeys[V any](mp map[string]V) []string {
	keys := make([]string, 0, len(mp))
	for k := range mp {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
