package importer

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

const xsdAny = `{http://www.w3.org/2001/XMLSchema}any`

// rawLineDoc is a traffic message whose line is a coordinate list in a raw element of
// linearExtension; extra is further content of the extension.
func rawLineDoc(list, extra string) string {
	loc := `<groupOfLocations xsi:type="Linear"><linearExtension>` +
		`<xs:any xmlns:xs="http://www.w3.org/2001/XMLSchema">` + list + `</xs:any>` + extra +
		`</linearExtension></groupOfLocations>`
	return tmDoc(rec{typ: "ConstructionWorks", id: "r1", location: loc, tail: `<constructionWorkType>constructionWork</constructionWorkType>`}.String())
}

func rawPosListFlags(extra map[string]string) map[string]string {
	f := map[string]string{FlagLinearExtensionPosList: `"` + xsdAny + `"`}
	for k, v := range extra {
		f[k] = v
	}
	return f
}

// lineOf returns the posList of the first record's line, or "" if it has none.
func lineOf(t *testing.T, p *datex2v3.Payload) string {
	t.Helper()
	l := is[datex2v3.LinearLocationG](t, firstRecord(t, p).SituationRecordBase().LocationReference).LinearLocationBase()
	if l.GmlLineString == nil {
		return ""
	}
	g := is[*datex2v3.GmlLineString](t, l.GmlLineString)
	if g.SrsName == nil || *g.SrsName != "EPSG:4326" {
		t.Errorf("srsName %v, want EPSG:4326", g.SrsName)
	}
	return g.PosList
}

func TestLinearExtensionPosList(t *testing.T) {
	const list = "53.6259 10.0314 53.62607 10.03158 53.62615 10.03173"
	p, rep, err := importAll(t, newImporter(t, ProfileTrafficMessages, rawPosListFlags(nil)), rawLineDoc(list, ""))
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	if got := lineOf(t, p); got != list {
		t.Errorf("posList %q, want %q", got, list)
	}
	if got := issuesOf(rep, d2rt.CodeDroppedExtension); len(got) > 0 {
		t.Errorf("the coordinate list is read, not dropped: %v", got)
	}
	if got := issuesOf(rep, CodeFlagApplied); len(got) != 1 || got[0].Severity != diag.Info || !strings.HasSuffix(got[0].Path, "linearExtension/any") {
		t.Errorf("want one info at linearExtension/any; got %v", got)
	}
}

// Without the flag the coordinate list is dropped extension content, as before.
func TestLinearExtensionPosListOff(t *testing.T) {
	p, rep, err := importAll(t, newImporter(t, ProfileTrafficMessages, nil), rawLineDoc("53.6259 10.0314 53.62607 10.03158", ""))
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	if got := lineOf(t, p); got != "" {
		t.Errorf("posList %q without the flag", got)
	}
	if got := issuesOf(rep, d2rt.CodeDroppedExtension); len(got) != 1 {
		t.Errorf("want the raw element reported as dropped; got %v", got)
	}
}

// Under the RTTI profile the line keeps the record that would otherwise have no geometry.
func TestLinearExtensionPosListRestricted(t *testing.T) {
	doc := rawLineDoc("53.6259 10.0314 53.62607 10.03158", "")
	for _, flags := range []map[string]string{nil, rawPosListFlags(nil)} {
		cfg := Config{Profile: ProfileTrafficMessages, Flags: map[string]json.RawMessage{}}
		for k, v := range flags {
			cfg.Flags[k] = json.RawMessage(v)
		}
		im, err := New(cfg)
		if err != nil {
			t.Fatal(err)
		}
		p, rep, err := importAll(t, im, doc)
		if err != nil {
			t.Fatalf("%v\n%v", err, rep.Issues)
		}
		if got, want := len(ids(p)), map[bool]int{false: 0, true: 1}[flags != nil]; got != want {
			t.Errorf("flags %v: %d ids %v, want %d", flags, got, ids(p), want)
		}
	}
}

func TestLinearExtensionPosListFindings(t *testing.T) {
	other := `<x:note xmlns:x="urn:example">free text</x:note>`
	second := `<xs:any xmlns:xs="http://www.w3.org/2001/XMLSchema">50.1 8.1 50.2 8.2</xs:any>`
	utm := map[string]string{FlagSourceCRS: `"EPSG:25832"`}
	cases := []struct {
		name, list, extra string
		flags             map[string]string
		code              diag.Code // expected issue
		sev               diag.Severity
		want              string // posList, or "" for none
	}{
		{"swapped", "10.0314 53.6259 10.03158 53.62607", "", nil, CodeAxisOrder, diag.Error, ""},
		{"odd count", "53.6259 10.0314 53.62607", "", nil, CodeCoordinates, diag.Error, ""},
		{"one pair", "53.6259 10.0314", "", nil, CodeCoordinates, diag.Error, ""},
		{"not a number", "53.6259 10.0314 north 10.03158", "", nil, CodeCoordinates, diag.Error, ""},
		{"child element", "53.6259 10.0314 <b>53.62607 10.03158</b>", "", nil, CodeCoordinates, diag.Error, ""},
		{"other raw content", "53.6259 10.0314 53.62607 10.03158", other, nil, d2rt.CodeDroppedExtension, diag.Warning, "53.6259 10.0314 53.62607 10.03158"},
		{"two lists", "53.6259 10.0314 53.62607 10.03158", second, nil, d2rt.CodeCardinality, diag.Warning, "53.6259 10.0314 53.62607 10.03158"},
		// Reference values: see TestProjectedLineIsTransformed.
		{"source-crs", "550000 5800000 550100 5800050", "", utm, CodeFlagApplied, diag.Info, "52.3480135 9.7340371 52.3484539 9.7355125"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, rep, err := importAll(t, newImporter(t, ProfileTrafficMessages, rawPosListFlags(c.flags)), rawLineDoc(c.list, c.extra))
			found := false
			for _, i := range issuesOf(rep, c.code) {
				found = found || i.Severity == c.sev
			}
			if !found {
				t.Errorf("want a %s %s; issues %v", c.sev, c.code, rep.Issues)
			}
			if c.sev == diag.Error {
				if !errors.Is(err, ErrFailed) {
					t.Errorf("err %v, want ErrFailed", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("%v\n%v", err, rep.Issues)
			}
			if got := lineOf(t, p); got != c.want {
				t.Errorf("posList %q, want %q", got, c.want)
			}
		})
	}
}

// A line of the schema wins over the coordinate list.
func TestLinearExtensionPosListSchemaLineWins(t *testing.T) {
	loc := `<groupOfLocations xsi:type="Linear"><linearExtension>` +
		`<linearExtended><gmlLineString><srsName>EPSG:4326</srsName><posList>52.1 9.9 52.2 9.8</posList></gmlLineString></linearExtended>` +
		`<xs:any xmlns:xs="http://www.w3.org/2001/XMLSchema">53.6259 10.0314 53.62607 10.03158</xs:any>` +
		`</linearExtension></groupOfLocations>`
	doc := pub{mdm: true, situations: []string{situation("s1", rec{typ: "MaintenanceWorks", id: "r1", location: loc,
		tail: `<operatorActionStatus>approved</operatorActionStatus><roadMaintenanceType>roadworks</roadMaintenanceType>`}.String())}}.String()
	p, rep, err := importAll(t, newImporter(t, ProfileMDM, rawPosListFlags(nil)), doc)
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	if got := lineOf(t, p); got != "52.1 9.9 52.2 9.8" {
		t.Errorf("posList %q, want the schema's line", got)
	}
	if got := issuesOf(rep, d2rt.CodeDroppedExtension); len(got) != 1 || !strings.Contains(got[0].Message, "gmlLineString of the schema") {
		t.Errorf("want the coordinate list reported as dropped; got %v", got)
	}
}

func TestLinearExtensionPosListValues(t *testing.T) {
	for v, ok := range map[string]bool{
		`"` + xsdAny + `"`: true,
		`"coordinates"`:    true,
		`""`:               false,
		`"{urn:x"`:         false,
		`"{}any"`:          false,
		`"{urn:x}"`:        false,
		`"xs:any"`:         false,
		`"two words"`:      false,
		`true`:             false,
	} {
		_, err := New(Config{Profile: ProfileTrafficMessages, Flags: map[string]json.RawMessage{FlagLinearExtensionPosList: json.RawMessage(v)}})
		if (err == nil) != ok {
			t.Errorf("%s: err %v, want ok=%v", v, err, ok)
		}
	}
}
