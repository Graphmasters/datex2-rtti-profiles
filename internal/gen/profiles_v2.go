package main

import (
	"fmt"
	"strings"
)

// v2ProfileDef names a profile of the package datex2v2/profile and its schema in schemas/v2.
type v2ProfileDef struct {
	Name  string // the profile name in the importer and the command line
	Title string // the publisher's name of the profile and its version
	File  string // the schema file
	Var   string // the variable of the generated table
	Out   string // the generated file
}

// v2Profiles are the profiles of datex2v2/profile, the vanilla model first. The go:generate lines
// in datex2v2/profile/profile.go generate their tables; TestGeneratedFilesAreCurrent checks each
// one against this list.
var v2Profiles = []v2ProfileDef{
	{"datex2-v2.3", "DATEX II v2.3", "DATEXIISchema_2_2_3_with_definitions.xsd", "vanilla", "vanilla_gen.go"},
	{"mdm-baustellen-04-00-00", "MDM Baustellen 04-00-00", "MDM_Datenmodell_Baustellen_04-00-00.xsd", "mdm", "mdm_gen.go"},
	{"mdm-verkehrsmeldungen-01-00-00", "MDM Verkehrsmeldungen 01-00-00", "MDM-Profile_TrafficMessages.xsd", "trafficMessages", "traffic_messages_gen.go"},
	{"bid-roadworks-04-03-00", "BaustellenInfo digital 04-03-00", "BaustellenInfoDigitalRoadworksProfile_04-03-00.xsd", "bid", "bid_gen.go"},
	{"strategic-routing-01-00-00", "StrategicRouting 01-00-00", "StrategicRouting.xsd", "strategicRouting", "strategic_routing_gen.go"},
}

// v2Root is the root class of every DATEX II v2 document.
var v2Root = qname{v2Prefix, "D2LogicalModel"}

// coreTypes returns the types of a v2 model that a document reaches outside the extension slots:
// from the root class through members, base classes and subclasses, without entering a type
// _…ExtensionType. They are the part of the model that DATEX II v2 calls level A; what lies
// behind the slots are extensions.
func coreTypes(m *model) map[qname]bool {
	subs := map[qname][]qname{}
	for n, t := range m.types {
		if t.BaseName != nil {
			subs[*t.BaseName] = append(subs[*t.BaseName], n)
		}
	}
	seen := map[qname]bool{}
	var visit func(q qname)
	visit = func(q qname) {
		if seen[q] {
			return
		}
		t := m.types[q]
		if t == nil {
			if m.simples[q] != nil {
				seen[q] = true
			}
			return
		}
		if t.Kind == kindExtension {
			return
		}
		seen[q] = true
		if t.BaseName != nil {
			visit(*t.BaseName)
		}
		for _, s := range subs[q] {
			visit(s)
		}
		for _, f := range t.Fields {
			visit(f.Type)
		}
		if t.Text != nil {
			visit(*t.Text)
		}
	}
	visit(v2Root)
	return seen
}

// v2ProfileSummary describes how a profile schema relates to the vanilla v2.3 schema.
type v2ProfileSummary struct {
	Def           v2ProfileDef
	Version       string // the DATEX II version the schema names
	Classes       int    // classes of the profile
	ExtraClasses  int    // classes the vanilla schema does not have
	FewerLiterals int    // enumerations with fewer literals than in the vanilla schema
	Narrower      int    // members with a narrower cardinality than in the vanilla schema
}

// summarizeV2 compares every profile of v2Profiles with the vanilla schema base.
func summarizeV2(dir, base string) ([]v2ProfileSummary, error) {
	v, _, err := loadModelV2(dir, base, base)
	if err != nil {
		return nil, err
	}
	var out []v2ProfileSummary
	for _, d := range v2Profiles {
		p, _, err := loadModelV2(dir, d.File, d.File)
		if err != nil {
			return nil, err
		}
		s := v2ProfileSummary{Def: d, Version: p.files[0].Schema.Version}
		for _, n := range p.order {
			pt := p.types[n]
			if pt.Kind != kindClass {
				continue
			}
			s.Classes++
			vt := v.types[n]
			if vt == nil {
				s.ExtraClasses++
				continue
			}
			for _, pf := range pt.Fields {
				for _, vf := range vt.Fields {
					if vf.XMLName == pf.XMLName && vf.Attr == pf.Attr && narrower(pf, vf) {
						s.Narrower++
					}
				}
			}
		}
		for n, ps := range p.simples {
			if vs := v.simples[n]; vs != nil && len(ps.Enum) > 0 && len(ps.Enum) < len(vs.Enum) {
				s.FewerLiterals++
			}
		}
		out = append(out, s)
	}
	return out, nil
}

// narrower reports whether the cardinality of f is narrower than that of g.
func narrower(f, g *field) bool {
	return f.Min > g.Min || (f.Max != -1 && (g.Max == -1 || f.Max < g.Max))
}

// profileOverview renders the summaries as a Markdown table, in German if de is set.
func profileOverview(sums []v2ProfileSummary, de bool) string {
	var b strings.Builder
	if de {
		b.WriteString("| Profil | Schema | DATEX-II-Basis | Klassen | davon nicht in v2.3 | Aufzählungen mit weniger Werten als v2.3 | Attribute mit engerer Kardinalität als v2.3 |\n")
	} else {
		b.WriteString("| Profile | Schema | DATEX II base | Classes | of them not in v2.3 | Enumerations with fewer literals than v2.3 | Members with a narrower cardinality than v2.3 |\n")
	}
	b.WriteString("|---|---|---|---:|---:|---:|---:|\n")
	for _, s := range sums {
		fmt.Fprintf(&b, "| %s (`%s`) | `%s` | %s | %d | %d | %d | %d |\n",
			s.Def.Title, s.Def.Name, s.Def.File, s.Version, s.Classes, s.ExtraClasses, s.FewerLiterals, s.Narrower)
	}
	return b.String()
}
