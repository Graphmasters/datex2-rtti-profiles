package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// handWritten maps XSD types to Go types written by hand in the target package.
var handWritten = map[qname]string{
	{"com", "MultilingualString"}:      "MultilingualString",
	{"com", "MultilingualStringValue"}: "MultilingualStringValue",
	{"com", "_ExtensionType"}:          "Extension",
	{"d2", "MultilingualString"}:       "MultilingualString",
	{"d2", "MultilingualStringValue"}:  "MultilingualStringValue",
	{"d2", "_ExtensionType"}:           "Extension",
}

// selectTypes marks the complex types that are generated: every type of a core namespace whose
// base classes are all in core namespaces.
func (m *model) selectTypes() {
	for _, n := range m.order {
		t := m.types[n]
		switch {
		case !m.core[n.Prefix]:
			t.Skip = "namespace not generated"
		case handWritten[n] != "":
			t.Skip = "hand-written"
		}
		for b := t.Base; b != nil && t.Skip == ""; b = b.Base {
			if !m.core[b.Name.Prefix] {
				t.Skip = "base class " + b.Name.String() + " is not generated"
			}
		}
	}
}

// generated reports whether a type reference resolves to Go code in the target package.
func (m *model) generated(q qname) bool {
	if handWritten[q] != "" {
		return true
	}
	if t, ok := m.types[q]; ok {
		return t.Skip == ""
	}
	if q.Prefix == "xs" {
		return true
	}
	if !m.core[q.Prefix] {
		return false
	}
	_, ok := m.simples[q]
	return ok
}

// jsonEnum maps an XML enum literal to its JSON form: the extension marker "_extended" is
// "extendedG" in JSON.
func jsonEnum(v string) string {
	if v == "_extended" {
		return "extendedG"
	}
	return v
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func lowerFirst(s string) string { return strings.ToLower(s[:1]) + s[1:] }
func upperFirst(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

// assignJSON derives the JSON property name and order group of every field and cross-checks them
// against the JSON Schema: property sets, required properties, wrapper keys and enum values.
func (m *model) assignJSON() error {
	var errs []string
	fail := func(format string, args ...any) { errs = append(errs, fmt.Sprintf(format, args...)) }
	for _, n := range m.order {
		t := m.types[n]
		for _, f := range t.Fields {
			switch {
			case t.Kind == kindEnumValue:
				f.JSONName = "extendedValueG"
			case t.Kind == kindExtension:
				f.JSONName = upperFirst(f.XMLName)
				f.Group = 1
			case f.Attr:
				f.JSONName = f.XMLName // corrected below from the JSON Schema
			case strings.HasPrefix(f.XMLName, "_") && strings.HasSuffix(f.XMLName, "Extension"):
				f.JSONName = t.Name.Prefix + upperFirst(strings.TrimPrefix(f.XMLName, "_")) + "G"
				f.Group = 3
			default:
				f.JSONName = f.XMLName
				f.Group = 1
				if ft, ok := m.types[f.Type]; ok && ft.Kind == kindClass && handWritten[f.Type] == "" {
					f.Group = 2
				}
			}
		}
	}
	// Attributes: the JSON name is either the XML name or the XML name with "G" appended.
	for _, n := range m.order {
		t := m.types[n]
		if t.Kind != kindClass || t.Abstract {
			continue
		}
		def, ok := m.json[n.Prefix][jsonDefName(t)]
		if !ok {
			continue
		}
		for _, f := range t.all() {
			if !f.Attr {
				continue
			}
			if _, ok := def.Properties[f.XMLName+"G"]; ok {
				f.JSONName = f.XMLName + "G"
				continue
			}
			if _, ok := def.Properties[f.XMLName]; ok {
				continue
			}
			// Not in the class itself: an attribute the JSON encoding puts into the wrapper
			// object of the polymorphic root class (PayloadPublication).
			for b := t; b != nil; b = b.Base {
				if w, ok := m.json[b.Name.Prefix][b.Name.Local+"G"]; ok && w.isWrapper() {
					if _, ok := w.Properties[f.XMLName+"G"]; ok {
						f.JSONName, f.Wrapper = f.XMLName+"G", true
					}
				}
			}
		}
	}
	for _, n := range m.order {
		t := m.types[n]
		if t.Skip != "" || t.Kind != kindClass || t.Abstract {
			continue
		}
		def, ok := m.json[n.Prefix][jsonDefName(t)]
		if !ok {
			fail("%s: no JSON Schema definition %s", n, jsonDefName(t))
			continue
		}
		want := map[string]*field{}
		for _, f := range t.all() {
			if f.Wrapper {
				continue
			}
			if _, dup := want[f.JSONName]; dup {
				fail("%s: JSON name %s used twice", n, f.JSONName)
			}
			want[f.JSONName] = f
		}
		for _, p := range def.Order {
			if _, ok := want[p]; !ok {
				fail("%s: JSON property %s has no XSD field", n, p)
			}
		}
		for name, f := range want {
			raw, ok := def.Properties[name]
			if !ok {
				fail("%s: XSD field %s has no JSON property %s", n, f.XMLName, name)
				continue
			}
			if err := m.checkProp(t, f, raw); err != nil {
				fail("%s.%s: %v", n, f.XMLName, err)
			}
		}
		required := map[string]bool{}
		for _, r := range def.Required {
			required[r] = true
		}
		for name, f := range want {
			if (f.Min > 0) != required[name] && f.Fixed == "" {
				fail("%s.%s: minOccurs %d but JSON required=%v", n, f.XMLName, f.Min, required[name])
			}
		}
		t.JSONOrd = def.Order
	}
	for _, s := range m.simples {
		if len(s.Enum) == 0 || !m.core[s.Name.Prefix] || strings.HasPrefix(s.Name.Local, "_") {
			continue // _XEnumExtensionType lists the literals of Level B extensions
		}
		def, ok := m.json[s.Name.Prefix][s.Name.Local]
		if !ok {
			fail("enum %s: no JSON Schema definition", s.Name)
			continue
		}
		var lits []string
		for _, e := range s.Enum {
			lits = append(lits, jsonEnum(e.Value))
		}
		if !contains(lits, "extendedG") {
			lits = append(lits, "extendedG") // JSON allows the extension marker on every enum
		}
		jl := append([]string(nil), def.Enum...)
		sort.Strings(lits)
		sort.Strings(jl)
		if strings.Join(lits, " ") != strings.Join(jl, " ") {
			fail("enum %s: literals differ from the JSON Schema", s.Name)
		}
	}
	if len(errs) > 0 {
		sort.Strings(errs)
		return fmt.Errorf("XSD and JSON Schema disagree:\n  %s", strings.Join(errs, "\n  "))
	}
	return nil
}

// checkProp compares one field with its JSON property definition.
func (m *model) checkProp(owner *ctype, f *field, raw json.RawMessage) error {
	var p jsonProp
	if err := json.Unmarshal(raw, &p); err != nil {
		return err
	}
	repeated := f.Max != 1
	if repeated != (p.Type == "array") {
		return fmt.Errorf("maxOccurs %d but JSON type %q", f.Max, p.Type)
	}
	if repeated {
		if p.Items == nil {
			return fmt.Errorf("array without items")
		}
		p = *p.Items
	}
	ft, isComplex := m.types[f.Type]
	if !isComplex || f.Attr {
		return nil
	}
	ref := p.Ref[strings.LastIndex(p.Ref, "/")+1:]
	switch {
	case ft.Kind == kindEnumValue:
		if ref != strings.TrimPrefix(ft.Name.Local, "_")+"G" {
			return fmt.Errorf("enum value refers to %s", ref)
		}
	case ft.Kind == kindClass && ft.polymorphic():
		if ref != ft.Name.Local+"G" {
			return fmt.Errorf("polymorphic type %s refers to %s, want the wrapper %sG", ft.Name, ref, ft.Name.Local)
		}
		file := p.Ref[:strings.Index(p.Ref, "#")]
		prefix := ""
		for pr, stem := range m.nsFile {
			if file == "DATEXII_3_"+stem+".json" {
				prefix = pr
			}
		}
		def, ok := m.json[prefix][ref]
		if !ok || !def.isWrapper() {
			return fmt.Errorf("%s is not a wrapper", ref)
		}
		want := map[string]bool{}
		for _, c := range ft.concrete() {
			want[c.Name.Prefix+c.Name.Local] = true
		}
		for _, k := range def.Order {
			if !want[k] && ft.Name != (qname{"com", "PayloadPublication"}) {
				return fmt.Errorf("wrapper %s has unexpected key %s", ref, k)
			}
			delete(want, k)
		}
		if len(want) > 0 {
			return fmt.Errorf("wrapper %s lacks keys %v", ref, sortedKeys(want))
		}
	case ft.Kind == kindClass:
		if ref != jsonDefName(ft) && handWritten[f.Type] == "" {
			return fmt.Errorf("refers to %s, want %s", ref, jsonDefName(ft))
		}
	}
	_ = owner
	return nil
}
