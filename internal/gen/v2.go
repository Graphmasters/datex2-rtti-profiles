package main

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// v2Prefix is the canonical prefix of the single DATEX II v2 namespace.
const v2Prefix = "d2"

// loadModelV2 reads a DATEX II v2 schema and profile schemas of the same namespace and merges
// them into one model: the union of their types, members and literals. The file named base is
// read first; the others are merged into it. If only names files, the other files of the
// directory are ignored. It returns the model and a description of every place where a profile
// differs from the base other than by leaving things out.
func loadModelV2(dir, base string, only ...string) (*model, []string, error) {
	files, err := readXSDs(dir)
	if err != nil {
		return nil, nil, err
	}
	if len(only) > 0 {
		kept := files[:0]
		for _, f := range files {
			if contains(only, filepath.Base(f.Path)) {
				kept = append(kept, f)
			}
		}
		files = kept
	}
	sort.SliceStable(files, func(i, j int) bool {
		return filepath.Base(files[i].Path) == base && filepath.Base(files[j].Path) != base
	})
	if len(files) == 0 || filepath.Base(files[0].Path) != base {
		return nil, nil, fmt.Errorf("%s: base schema %s not found", dir, base)
	}
	ns := files[0].Namespace
	m := newModel(files, []string{v2Prefix})
	m.byNS[ns] = v2Prefix
	m.nsURI[v2Prefix] = ns
	m.nsFile[v2Prefix] = ""
	var notes []string
	for i, f := range files {
		if f.Namespace != ns {
			return nil, nil, fmt.Errorf("%s: namespace %s, want %s", f.Path, f.Namespace, ns)
		}
		f.Prefix = v2Prefix
		if i == 0 {
			if err := m.addFile(f); err != nil {
				return nil, nil, fmt.Errorf("%s: %w", f.Path, err)
			}
			continue
		}
		p := newModel(nil, []string{v2Prefix})
		p.byNS[ns] = v2Prefix
		if err := p.addFile(f); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", f.Path, err)
		}
		notes = append(notes, m.merge(p, filepath.Base(f.Path))...)
	}
	if err := m.link(); err != nil {
		return nil, nil, err
	}
	for _, t := range m.types {
		for _, f := range t.Fields {
			f.JSONName = f.XMLName
		}
	}
	m.name()
	return m, notes, nil
}

// merge adds the types of a profile model p to m.
func (m *model) merge(p *model, source string) []string {
	var notes []string
	note := func(format string, args ...any) {
		notes = append(notes, source+": "+fmt.Sprintf(format, args...))
	}
	for _, n := range sortedKeys(qnameKeys(p.simples)) {
		ps := p.simples[qnameOf(n)]
		ms := m.simples[ps.Name]
		if ms == nil {
			m.simples[ps.Name] = ps
			note("adds simple type %s", ps.Name.Local)
			continue
		}
		for _, l := range ps.Enum {
			if !hasLiteral(ms.Enum, l.Value) {
				ms.Enum = append(ms.Enum, l)
				note("adds literal %s.%s", ps.Name.Local, l.Value)
			}
		}
		if ps.Base != ms.Base {
			note("simple type %s: base %s, kept %s", ps.Name.Local, ps.Base.Local, ms.Base.Local)
		}
	}
	for _, n := range p.order {
		pt := p.types[n]
		mt := m.types[n]
		if mt == nil {
			pt.Fields = append([]*field(nil), pt.Fields...)
			m.types[n] = pt
			m.order = append(m.order, n)
			note("adds type %s", n.Local)
			continue
		}
		if (pt.BaseName == nil) != (mt.BaseName == nil) || (pt.BaseName != nil && *pt.BaseName != *mt.BaseName) {
			note("type %s: different base class, kept the base schema's", n.Local)
		}
		mt.HasAny = mt.HasAny || pt.HasAny
		for _, mf := range mt.Fields {
			if mf.Min > 0 && !hasField(pt, mf) {
				mf.Min = 0 // the profile's class has no such member, so the union cannot require it
				note("makes %s.%s optional: the profile's %s has no such member", n.Local, mf.XMLName, n.Local)
			}
		}
		for k, pf := range pt.Fields {
			var mf *field
			for _, f := range mt.Fields {
				if f.XMLName == pf.XMLName && f.Attr == pf.Attr {
					mf = f
				}
			}
			if mf == nil {
				c := *pf
				c.Owner = mt
				if c.Min > 0 {
					c.Min = 0 // the class as known so far has no such member
					note("adds %s.%s, optional: the class as known so far has no such member", n.Local, pf.XMLName)
				} else {
					note("adds %s.%s", n.Local, pf.XMLName)
				}
				mt.Fields = insertField(mt.Fields, &c, pt.Fields[k+1:])
				continue
			}
			if pf.Min < mf.Min {
				mf.Min = pf.Min
			}
			if mf.Max != -1 && (pf.Max == -1 || pf.Max > mf.Max) {
				mf.Max = pf.Max
				note("widens %s.%s to at most %d", n.Local, pf.XMLName, pf.Max)
			}
			if pf.Type != mf.Type {
				if mf.Type.Local == "_ExtensionType" {
					note("types the extension slot %s.%s as %s", n.Local, pf.XMLName, pf.Type.Local)
					mf.Type = pf.Type
				} else {
					note("%s.%s: type %s, kept %s", n.Local, pf.XMLName, pf.Type.Local, mf.Type.Local)
				}
			}
		}
	}
	return notes
}

// insertField inserts f into fields before the first of the members that follow it in a
// profile's class (next) that fields already has, so the union keeps the element order of every
// schema it merges as long as they do not contradict each other; without such a member f is
// appended.
func insertField(fields []*field, f *field, next []*field) []*field {
	for _, nf := range next {
		for i, g := range fields {
			if g.XMLName == nf.XMLName && g.Attr == nf.Attr {
				return append(fields[:i], append([]*field{f}, fields[i:]...)...)
			}
		}
	}
	return append(fields, f)
}

// hasField reports whether a type has a member of the same name and kind as f.
func hasField(t *ctype, f *field) bool {
	for _, g := range t.Fields {
		if g.XMLName == f.XMLName && g.Attr == f.Attr {
			return true
		}
	}
	return false
}

func hasLiteral(l []enumLit, v string) bool {
	for _, x := range l {
		if x.Value == v {
			return true
		}
	}
	return false
}

func qnameKeys[V any](mp map[qname]V) map[string]bool {
	out := map[string]bool{}
	for q := range mp {
		out[q.String()] = true
	}
	return out
}

func qnameOf(s string) qname {
	p, l, _ := strings.Cut(s, ":")
	return qname{p, l}
}
