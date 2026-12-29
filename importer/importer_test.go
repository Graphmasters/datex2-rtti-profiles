package importer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/mdm"
)

// Builders for small synthetic v2 documents.

type pub struct {
	time, lang, creator string
	mdm                 bool
	extension           string // attributes extensionName and extensionVersion, overriding mdm
	situations          []string
}

func (p pub) String() string {
	if p.time == "" {
		p.time = "2026-12-01T08:00:00Z"
	}
	if p.lang == "" {
		p.lang = "de"
	}
	if p.creator == "" {
		p.creator = "EXAMPLE"
	}
	ext := p.extension
	if p.mdm && ext == "" {
		ext = ` extensionName="Baustellen" extensionVersion="04-00-00"`
	}
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<d2LogicalModel xmlns="http://datex2.eu/schema/2/2_0" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" modelBaseVersion="2"%s>
  <exchange><supplierIdentification><country>de</country><nationalIdentifier>%s</nationalIdentifier></supplierIdentification></exchange>
  <payloadPublication xsi:type="SituationPublication" lang="%s">
    <publicationTime>%s</publicationTime>
    <publicationCreator><country>de</country><nationalIdentifier>%s</nationalIdentifier></publicationCreator>
    %s
  </payloadPublication>
</d2LogicalModel>`, ext, p.creator, p.lang, p.time, p.creator, strings.Join(p.situations, "\n"))
}

func situation(id string, records ...string) string {
	return situationExt(id, "", records...)
}

func situationExt(id, extension string, records ...string) string {
	return fmt.Sprintf(`<situation id="%s" version="1">
      <headerInformation><confidentiality>noRestriction</confidentiality><informationStatus>real</informationStatus></headerInformation>
      %s%s
    </situation>`, id, strings.Join(records, "\n"), extension)
}

// rec is a record; the parts are XML fragments in schema order.
type rec struct {
	typ, id  string
	impact   string // children of impact
	cause    string // a cause element
	location string // a groupOfLocations element; default: a WGS84 point
	tail     string // elements after groupOfLocations (operatorActionStatus, type member, ...)
	element  string // element name; default situationRecord
}

const point = `<groupOfLocations xsi:type="Point"><pointByCoordinates><pointCoordinates><latitude>52.1</latitude><longitude>9.9</longitude></pointCoordinates></pointByCoordinates></groupOfLocations>`

func (r rec) String() string {
	if r.location == "" {
		r.location = point
	}
	if r.element == "" {
		r.element = "situationRecord"
	}
	impact := ""
	if r.impact != "" {
		impact = "<impact>" + r.impact + "</impact>"
	}
	return fmt.Sprintf(`<%s xsi:type="%s" id="%s" version="1">
        <situationRecordCreationTime>2026-11-30T08:00:00Z</situationRecordCreationTime>
        <situationRecordVersionTime>2026-11-30T08:00:00Z</situationRecordVersionTime>
        <probabilityOfOccurrence>certain</probabilityOfOccurrence>
        <validity><validityStatus>active</validityStatus><validityTimeSpecification><overallStartTime>2026-12-01T07:00:00Z</overallStartTime></validityTimeSpecification></validity>
        %s%s%s%s
      </%s>`, r.element, r.typ, r.id, impact, r.cause, r.location, r.tail, r.element)
}

func works(id string) string {
	return rec{typ: "MaintenanceWorks", id: id, tail: `<operatorActionStatus>approved</operatorActionStatus><roadMaintenanceType>roadworks</roadMaintenanceType>`}.String()
}

func newImporter(t *testing.T, profile Profile, flags map[string]string, opts ...Option) *Importer {
	t.Helper()
	cfg := Config{Profile: profile, Flags: map[string]json.RawMessage{}}
	for k, v := range flags {
		cfg.Flags[k] = json.RawMessage(v)
	}
	im, err := New(cfg, append([]Option{WithFullModel()}, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	return im
}

func importAll(t *testing.T, im *Importer, docs ...string) (*datex2v3.Payload, *diag.Report, error) {
	t.Helper()
	var src []Source
	for i, d := range docs {
		src = append(src, Source{Name: fmt.Sprintf("in%d.xml", i+1), Reader: strings.NewReader(d)})
	}
	return im.ImportAll(context.Background(), src...)
}

// firstRecord returns the first record of the first situation.
func firstRecord(t *testing.T, p *datex2v3.Payload) datex2v3.SituationRecordG {
	t.Helper()
	pub, ok := p.Publication.(*datex2v3.SituationPublication)
	if !ok || len(pub.Situation) == 0 || len(pub.Situation[0].SituationRecord) == 0 {
		t.Fatalf("no record in %#v", p.Publication)
	}
	return pub.Situation[0].SituationRecord[0]
}

// is asserts the type of a value in a test.
func is[T any](t *testing.T, v any) T {
	t.Helper()
	x, ok := v.(T)
	if !ok {
		t.Fatalf("%T is not a %T", v, x)
	}
	return x
}

// ids lists situation ids and their record ids, "sit:rec,rec".
func ids(p *datex2v3.Payload) []string {
	var out []string
	pub, ok := p.Publication.(*datex2v3.SituationPublication)
	if !ok {
		return []string{fmt.Sprintf("%T", p.Publication)}
	}
	for _, s := range pub.Situation {
		var recs []string
		for _, r := range s.SituationRecord {
			recs = append(recs, r.SituationRecordBase().ID)
		}
		out = append(out, s.ID+":"+strings.Join(recs, ","))
	}
	return out
}

func issuesOf(rep *diag.Report, code diag.Code) []diag.Issue {
	var out []diag.Issue
	for _, i := range rep.Issues {
		if i.Code == code {
			out = append(out, i)
		}
	}
	return out
}

func TestImportAllMerges(t *testing.T) {
	im := newImporter(t, ProfileV23, nil)
	a := pub{time: "2026-12-01T08:00:00Z", situations: []string{situation("s1", works("r1"))}}
	b := pub{time: "2026-12-01T09:30:00Z", lang: "en", creator: "OTHER", situations: []string{situation("s2", works("r2")), situation("s3", works("r3"))}}
	p, rep, err := importAll(t, im, a.String(), b.String())
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	if got, want := strings.Join(ids(p), " "), "s1:r1 s2:r2 s3:r3"; got != want {
		t.Errorf("situations %q, want %q", got, want)
	}
	h := p.Publication.PayloadPublicationBase()
	if want := time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC); !h.PublicationTime.Time.Equal(want) {
		t.Errorf("publicationTime %v, want the latest %v", h.PublicationTime.Time, want)
	}
	if h.Lang != "de" || h.PublicationCreator.NationalIdentifier != "EXAMPLE" {
		t.Errorf("header %q %q, want the first input's", h.Lang, h.PublicationCreator.NationalIdentifier)
	}
	merge := issuesOf(rep, CodeMerge)
	if len(merge) != 2 {
		t.Fatalf("want a language warning and a creator info, got %v", merge)
	}
	for _, i := range merge {
		if i.Source != "in2.xml" {
			t.Errorf("merge issue names source %q, want in2.xml", i.Source)
		}
	}
}

func TestSingleImportHasNoSourceNames(t *testing.T) {
	im := newImporter(t, ProfileV23, nil)
	_, rep, err := im.Import(context.Background(), strings.NewReader(pub{situations: []string{situation("s1", works("r1"))}}.String()))
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range rep.Issues {
		if i.Source != "" {
			t.Errorf("issue of a single input names a source: %v", i)
		}
	}
}

func TestDuplicateIDs(t *testing.T) {
	summary := func(id string) string {
		return `<situationExtension><situationExtended>` +
			rec{typ: "MaintenanceWorks", id: id, element: "overallSituation", tail: `<operatorActionStatus>approved</operatorActionStatus><roadMaintenanceType>roadworks</roadMaintenanceType>`}.String() +
			`</situationExtended></situationExtension>`
	}
	cases := []struct {
		name     string
		docs     []pub
		errors   int    // ids.duplicate errors without the flag
		deduped  string // ids with deduplicate-ids
		dropped  int
		profiles Profile
	}{
		{
			name:    "situation in a later input",
			docs:    []pub{{situations: []string{situation("s1", works("r1"))}}, {situations: []string{situation("s1", works("r9")), situation("s2", works("r2"))}}},
			errors:  1,
			deduped: "s1:r1 s2:r2",
			dropped: 1,
		},
		{
			name:    "situation twice in one input",
			docs:    []pub{{situations: []string{situation("s1", works("r1")), situation("s1", works("r2"))}}},
			errors:  1,
			deduped: "s1:r1",
			dropped: 1,
		},
		{
			name:    "record in another situation",
			docs:    []pub{{situations: []string{situation("s1", works("r1"), works("r2"))}}, {situations: []string{situation("s2", works("r2"), works("r3"))}}},
			errors:  1,
			deduped: "s1:r1,r2 s2:r3",
			dropped: 1,
		},
		{
			name:    "situation left without records",
			docs:    []pub{{situations: []string{situation("s1", works("r1"))}}, {situations: []string{situation("s2", works("r1"))}}},
			errors:  1,
			deduped: "s1:r1",
			dropped: 2,
		},
		{
			name:     "summary id used by a record",
			docs:     []pub{{mdm: true, situations: []string{situation("s1", works("r1")), situationExt("s2", summary("r1"), works("r2"))}}},
			errors:   1,
			deduped:  "s1:r1 s2:r2",
			dropped:  1,
			profiles: ProfileMDM,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			profile := c.profiles
			if profile == "" {
				profile = ProfileV23
			}
			var docs []string
			for _, d := range c.docs {
				docs = append(docs, d.String())
			}
			_, rep, err := importAll(t, newImporter(t, profile, nil), docs...)
			if !errors.Is(err, ErrFailed) {
				t.Errorf("err %v, want ErrFailed", err)
			}
			if got := issuesOf(rep, CodeDuplicateID); len(got) != c.errors || got[0].Severity != diag.Error {
				t.Errorf("duplicate issues %v, want %d errors", got, c.errors)
			}

			p, rep, err := importAll(t, newImporter(t, profile, map[string]string{FlagDeduplicateIDs: "true"}), docs...)
			if err != nil {
				t.Fatalf("with %s: %v\n%v", FlagDeduplicateIDs, err, rep.Issues)
			}
			if got := strings.Join(ids(p), " "); got != c.deduped {
				t.Errorf("with %s: %q, want %q", FlagDeduplicateIDs, got, c.deduped)
			}
			if len(rep.Dropped) != c.dropped {
				t.Errorf("dropped %v, want %d entries", rep.Dropped, c.dropped)
			}
			for _, i := range issuesOf(rep, CodeDuplicateID) {
				if i.Severity != diag.Warning {
					t.Errorf("with %s the issue is not a warning: %v", FlagDeduplicateIDs, i)
				}
			}
		})
	}
}

func TestDeduplicateFlagValues(t *testing.T) {
	for _, v := range []string{"false"} {
		im := newImporter(t, ProfileV23, map[string]string{FlagDeduplicateIDs: v})
		if _, on := im.byName[FlagDeduplicateIDs]; on {
			t.Errorf("%s=%s switches the flag on", FlagDeduplicateIDs, v)
		}
	}
	if _, err := New(Config{Profile: ProfileV23, Flags: map[string]json.RawMessage{FlagDeduplicateIDs: json.RawMessage(`"yes"`)}}); err == nil {
		t.Errorf("a string value is accepted")
	}
}

// A dropped duplicate's conversion errors must not fail the import: it is removed before it is
// converted.
func TestDeduplicatedContentIsNotConverted(t *testing.T) {
	plain := rec{typ: "OperatorAction", id: "r9", tail: `<operatorActionStatus>approved</operatorActionStatus>`}.String() // an error under datex2-v2.3
	docs := []string{pub{situations: []string{situation("s1", works("r1"))}}.String(), pub{situations: []string{situation("s1", plain)}}.String()}
	_, rep, err := importAll(t, newImporter(t, ProfileV23, map[string]string{FlagDeduplicateIDs: "true"}), docs...)
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
}

func TestDerivedIDCollision(t *testing.T) {
	speed := rec{typ: "MaintenanceWorks", id: "r1", tail: `<operatorActionStatus>approved</operatorActionStatus>
		<operatorActionExtension><operatorActionExtended><mainSpeedLimit>60</mainSpeedLimit></operatorActionExtended></operatorActionExtension>
		<roadMaintenanceType>roadworks</roadMaintenanceType>`}.String()
	doc := pub{mdm: true, situations: []string{situation("s1", works("r1_speedRestrictionInOperation")), situation("s2", speed)}}.String()
	_, rep, err := importAll(t, newImporter(t, ProfileMDM, nil), doc)
	if !errors.Is(err, ErrFailed) || len(issuesOf(rep, CodeDuplicateID)) != 1 {
		t.Fatalf("err %v, duplicate issues %v", err, issuesOf(rep, CodeDuplicateID))
	}
	p, rep, err := importAll(t, newImporter(t, ProfileMDM, map[string]string{FlagDeduplicateIDs: "true"}), doc)
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	if got, want := strings.Join(ids(p), " "), "s1:r1_speedRestrictionInOperation s2:r1"; got != want {
		t.Errorf("%q, want %q", got, want)
	}
}

func TestPlainOperatorAction(t *testing.T) {
	plain := func(code string) string {
		tail := `<operatorActionStatus>approved</operatorActionStatus>`
		if code != "" {
			tail = `<actionPlanIdentifier>` + code + `</actionPlanIdentifier>` + tail
		}
		return pub{mdm: true, situations: []string{situation("s1", rec{typ: "OperatorAction", id: "r1", tail: tail}.String())}}.String()
	}
	cases := []struct {
		name    string
		profile Profile
		flags   map[string]string
		code    string
		want    string // record type, or "" for an error
		subject string
	}{
		{"mdm F2", ProfileMDM, nil, "F2", "*datex2v3.MaintenanceWorks resurfacingWork", ""},
		{"mdm B1", ProfileMDM, nil, "B1", "*datex2v3.ConstructionWorks constructionWork", "bridge"},
		{"mdm unknown code", ProfileMDM, nil, "ZZ9", "", ""},
		{"mdm unknown code with fallback", ProfileMDM, map[string]string{FlagOperatorActionFallback: `"maintenance-works"`}, "ZZ9", "*datex2v3.MaintenanceWorks roadworks", ""},
		{"vanilla ignores the table", ProfileV23, nil, "F2", "", ""},
		{"vanilla with fallback", ProfileV23, map[string]string{FlagOperatorActionFallback: `"maintenance-works"`}, "F2", "*datex2v3.MaintenanceWorks roadworks", ""},
		{"BaustellenInfo digital ignores the table", ProfileBID, nil, "F2", "", ""},
		{"BaustellenInfo digital with fallback", ProfileBID, map[string]string{FlagOperatorActionFallback: `"maintenance-works"`}, "F2", "*datex2v3.MaintenanceWorks roadworks", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, rep, err := importAll(t, newImporter(t, c.profile, c.flags), plain(c.code))
			if c.want == "" {
				if !errors.Is(err, ErrFailed) || len(issuesOf(rep, CodeActionPlan)) != 1 {
					t.Fatalf("err %v, want an %s error; issues %v", err, CodeActionPlan, rep.Issues)
				}
				return
			}
			if err != nil {
				t.Fatalf("%v\n%v", err, rep.Issues)
			}
			r := firstRecord(t, p)
			var value, subject string
			switch v := r.(type) {
			case *datex2v3.MaintenanceWorks:
				value = string(v.RoadMaintenanceType[0].Value)
			case *datex2v3.ConstructionWorks:
				value = string(v.ConstructionWorkType.Value)
			}
			if rw, ok := r.(datex2v3.RoadworksG); ok && rw.RoadworksBase().Subjects != nil {
				subject = string(rw.RoadworksBase().Subjects.SubjectTypeOfWorks.Value)
			}
			if got := fmt.Sprintf("%T %s", r, value); got != c.want || subject != c.subject {
				t.Errorf("%s subject %q, want %s subject %q", got, subject, c.want, c.subject)
			}
		})
	}
}

// Every row of Abbildung 20 must name literals that exist in v3.7.
func TestActionPlansAreValid(t *testing.T) {
	for code, p := range mdm.ActionPlans {
		var ok bool
		switch p.Class {
		case mdm.ClassConstructionWorks:
			ok = datex2v3.ConstructionWorkTypeEnum(p.Value).Valid()
		case mdm.ClassMaintenanceWorks:
			ok = datex2v3.RoadMaintenanceTypeEnum(p.Value).Valid()
		case mdm.ClassLaneManagement:
			ok = datex2v3.RoadOrCarriagewayOrLaneManagementTypeEnum(p.Value).Valid()
		}
		if !ok {
			t.Errorf("%s: %s %q is not a v3.7 literal", code, p.Class, p.Value)
		}
		if p.Subject != "" && !datex2v3.SubjectTypeOfWorksEnum(p.Subject).Valid() {
			t.Errorf("%s: subject %q is not a v3.7 literal", code, p.Subject)
		}
	}
}

func TestCoordinates(t *testing.T) {
	pointAt := func(lat, lon string) string {
		loc := fmt.Sprintf(`<groupOfLocations xsi:type="Point"><pointByCoordinates><pointCoordinates><latitude>%s</latitude><longitude>%s</longitude></pointCoordinates></pointByCoordinates></groupOfLocations>`, lat, lon)
		return pub{mdm: true, situations: []string{situation("s1", rec{typ: "MaintenanceWorks", id: "r1", location: loc,
			tail: `<operatorActionStatus>approved</operatorActionStatus><roadMaintenanceType>roadworks</roadMaintenanceType>`}.String())}}.String()
	}
	line := func(srs, posList string) string {
		srsEl := ""
		if srs != "" {
			srsEl = "<srsName>" + srs + "</srsName>"
		}
		loc := `<groupOfLocations xsi:type="Linear"><linearExtension><linearExtended><gmlLineString>` + srsEl + `<posList>` + posList + `</posList></gmlLineString></linearExtended></linearExtension></groupOfLocations>`
		return pub{mdm: true, situations: []string{situation("s1", rec{typ: "MaintenanceWorks", id: "r1", location: loc,
			tail: `<operatorActionStatus>approved</operatorActionStatus><roadMaintenanceType>roadworks</roadMaintenanceType>`}.String())}}.String()
	}
	utm := map[string]string{FlagPointCoordinatesCRS: `"EPSG:25832"`, FlagSourceCRS: `"EPSG:25832"`}
	cases := []struct {
		name  string
		doc   string
		flags map[string]string
		code  diag.Code // expected error, or ""
	}{
		{"geographic point", pointAt("52.1", "9.9"), nil, ""},
		{"swapped point", pointAt("9.9", "52.1"), nil, CodeAxisOrder},
		{"projected point without flag", pointAt("5800000", "550000"), nil, CodeCoordinates},
		{"projected point with flag", pointAt("5800000", "550000"), utm, ""},
		{"geographic point with flag", pointAt("52.1", "9.9"), utm, CodeCoordinates},
		{"projected line confirmed by flag", line("EPSG:25832", "550000 5800000 550100 5800050"), utm, ""},
		{"projected line without flag", line("EPSG:25832", "550000 5800000 550100 5800050"), nil, CodeCRS},
		{"line in another system than the flag", line("EPSG:25833", "550000 5800000 550100 5800050"), utm, CodeCRS},
		{"line without srsName uses the flag", line("", "550000 5800000 550100 5800050"), utm, ""},
		{"geographic line", line("EPSG:4326", "52.1 9.9 52.2 9.8"), nil, ""},
		{"swapped geographic line", line("EPSG:4326", "9.9 52.1 9.8 52.2"), nil, CodeAxisOrder},
		{"odd posList", line("EPSG:4326", "52.1 9.9 52.2"), nil, CodeCoordinates},
		{"line in one place", line("EPSG:4326", "52.1 9.9 52.1 9.9"), nil, CodeCoordinates},
		{"projected line in one place after rounding", line("EPSG:25832", "550000 5800000 550000.0001 5800000.0001"), utm, CodeCoordinates},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, rep, err := importAll(t, newImporter(t, ProfileMDM, c.flags), c.doc)
			if c.code == "" {
				if err != nil {
					t.Errorf("%v\n%v", err, rep.Issues)
				}
				return
			}
			if !errors.Is(err, ErrFailed) || len(issuesOf(rep, c.code)) == 0 {
				t.Errorf("err %v, want a %s error; issues %v", err, c.code, rep.Issues)
			}
		})
	}
}

func TestProjectedLineIsTransformed(t *testing.T) {
	loc := `<groupOfLocations xsi:type="Linear"><linearExtension><linearExtended><gmlLineString><srsName>EPSG:25832</srsName><posList>550000 5800000 550100 5800050</posList></gmlLineString></linearExtended></linearExtension></groupOfLocations>`
	doc := pub{mdm: true, situations: []string{situation("s1", rec{typ: "MaintenanceWorks", id: "r1", location: loc,
		tail: `<operatorActionStatus>approved</operatorActionStatus><roadMaintenanceType>roadworks</roadMaintenanceType>`}.String())}}.String()
	p, rep, err := importAll(t, newImporter(t, ProfileMDM, map[string]string{FlagSourceCRS: `"EPSG:25832"`}), doc)
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	l := is[datex2v3.LinearLocationG](t, firstRecord(t, p).SituationRecordBase().LocationReference).LinearLocationBase()
	g := is[*datex2v3.GmlLineString](t, l.GmlLineString)
	// Reference values: pyproj 3.6.1, EPSG:25832 to EPSG:4326, rounded to 7 decimals.
	if want := "52.3480135 9.7340371 52.3484539 9.7355125"; g.PosList != want || *g.SrsName != "EPSG:4326" {
		t.Errorf("%s %q, want EPSG:4326 %q", *g.SrsName, g.PosList, want)
	}
}

// A vertex equal to the vertex before it is dropped from a line, also when the two only become
// equal by rounding the transformed coordinates.
func TestRepeatedVerticesAreDropped(t *testing.T) {
	line := func(srs, posList string) string {
		loc := `<groupOfLocations xsi:type="Linear"><linearExtension><linearExtended><gmlLineString><srsName>` + srs +
			`</srsName><posList>` + posList + `</posList></gmlLineString></linearExtended></linearExtension></groupOfLocations>`
		return pub{mdm: true, situations: []string{situation("s1", rec{typ: "MaintenanceWorks", id: "r1", location: loc,
			tail: `<operatorActionStatus>approved</operatorActionStatus><roadMaintenanceType>roadworks</roadMaintenanceType>`}.String())}}.String()
	}
	utm := map[string]string{FlagSourceCRS: `"EPSG:25832"`}
	cases := []struct {
		name    string
		doc     string
		flags   map[string]string
		want    string
		message string // of the coords.repeated-vertex info; "" for none
	}{
		{"0.1 mm apart before rounding", line("EPSG:25832", "550000 5800000 550000.0001 5800000.0001 550100 5800050"), utm,
			"52.3480135 9.7340371 52.3484539 9.7355125", "posList: 1 repeated vertex dropped, equal to the vertex before after rounding to 7 decimals"},
		{"repeated in the feed", line("EPSG:4326", "52.1 9.9 52.1 9.9 52.2 9.8 52.2 9.8"), nil,
			"52.1 9.9 52.2 9.8", "posList: 2 repeated vertices dropped, equal to the vertex before"},
		{"a vertex that returns later stays", line("EPSG:4326", "52.1 9.9 52.2 9.8 52.1 9.9"), nil,
			"52.1 9.9 52.2 9.8 52.1 9.9", ""},
		{"1 cm apart stays", line("EPSG:25832", "550000 5800000 550000 5800000.02 550100 5800050"), utm,
			"52.3480135 9.7340371 52.3480137 9.7340371 52.3484539 9.7355125", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, rep, err := importAll(t, newImporter(t, ProfileMDM, c.flags), c.doc)
			if err != nil {
				t.Fatalf("%v\n%v", err, rep.Issues)
			}
			l := is[datex2v3.LinearLocationG](t, firstRecord(t, p).SituationRecordBase().LocationReference).LinearLocationBase()
			if got := is[*datex2v3.GmlLineString](t, l.GmlLineString).PosList; got != c.want {
				t.Errorf("posList %q, want %q", got, c.want)
			}
			found := issuesOf(rep, CodeVertexRepeat)
			if c.message == "" {
				if len(found) > 0 {
					t.Errorf("findings %v, want none", found)
				}
				return
			}
			if len(found) != 1 || found[0].Severity != diag.Info || found[0].Message != c.message {
				t.Errorf("findings %v, want one info %q", found, c.message)
			}
		})
	}
}

func TestErrorPolicyDropSituation(t *testing.T) {
	bad := rec{typ: "OperatorAction", id: "r2", tail: `<operatorActionStatus>approved</operatorActionStatus>`}.String()
	doc := pub{situations: []string{situation("s1", works("r1")), situation("s2", bad)}}.String()
	im, err := New(Config{Profile: ProfileV23, OnError: OnErrorDropSituation}, WithFullModel())
	if err != nil {
		t.Fatal(err)
	}
	p, rep, err := im.Import(context.Background(), strings.NewReader(doc))
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	if got := strings.Join(ids(p), " "); got != "s1:r1" {
		t.Errorf("%q, want s1:r1", got)
	}
	if len(rep.Dropped) != 1 || rep.Dropped[0].SituationID != "s2" {
		t.Errorf("dropped %v, want s2", rep.Dropped)
	}
}

func TestEndedRecordsAreLeftOut(t *testing.T) {
	ended := rec{typ: "MaintenanceWorks", id: "r2", location: point + `<management><lifeCycleManagement><cancel>true</cancel></lifeCycleManagement></management>`,
		tail: `<operatorActionStatus>beingTerminated</operatorActionStatus><roadMaintenanceType>roadworks</roadMaintenanceType>`}.String()
	p, rep, err := importAll(t, newImporter(t, ProfileV23, nil), pub{situations: []string{situation("s1", works("r1"), ended)}}.String())
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	if got := strings.Join(ids(p), " "); got != "s1:r1" || len(issuesOf(rep, CodeEnded)) != 1 {
		t.Errorf("%q, %v; want s1:r1 and one %s issue", got, rep.Issues, CodeEnded)
	}
}

func TestConvertedFlags(t *testing.T) {
	flags := map[string]string{FlagValidityStatus: `"planned"`, FlagRoadworksDuration: `"longTerm"`}
	p, rep, err := importAll(t, newImporter(t, ProfileV23, flags), pub{situations: []string{situation("s1", works("r1"))}}.String())
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	r := is[*datex2v3.MaintenanceWorks](t, firstRecord(t, p))
	if r.Validity.ValidityStatus.Value != datex2v3.ValidityStatusPlanned || r.RoadworksDurationClassification.Value != datex2v3.RoadworksDurationLongTerm {
		t.Errorf("validityStatus %q, duration %q", r.Validity.ValidityStatus.Value, r.RoadworksDurationClassification.Value)
	}
}

// Without WithFullModel the output is restricted to the RTTI profile: an accident is part of it,
// a public event is not.
func TestRestrictedByDefault(t *testing.T) {
	accident := rec{typ: "Accident", id: "r2", tail: `<accidentType>collision</accidentType>`}.String()
	event := rec{typ: "PublicEvent", id: "r3", tail: `<publicEventType>majorEvent</publicEventType>`}.String()
	im, err := New(Config{Profile: ProfileV23})
	if err != nil {
		t.Fatal(err)
	}
	p, rep, err := im.Import(context.Background(), strings.NewReader(pub{situations: []string{situation("s1", works("r1"), accident, event)}}.String()))
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	if got := strings.Join(ids(p), " "); got != "s1:r1,r2" {
		t.Errorf("%q, want the accident kept and the public event removed", got)
	}
}

func TestNewRejectsBadConfigs(t *testing.T) {
	cases := map[string]Config{
		"unknown profile":      {Profile: "nope"},
		"unknown format":       {Profile: ProfileV23, Format: "datex2-v3.7-xml"},
		"unknown flag":         {Profile: ProfileV23, Flags: map[string]json.RawMessage{"nope": json.RawMessage(`1`)}},
		"bad crs":              {Profile: ProfileMDM, Flags: map[string]json.RawMessage{FlagSourceCRS: json.RawMessage(`"EPSG:1"`)}},
		"geographic point crs": {Profile: ProfileMDM, Flags: map[string]json.RawMessage{FlagPointCoordinatesCRS: json.RawMessage(`"EPSG:4326"`)}},
		"bad fallback":         {Profile: ProfileV23, Flags: map[string]json.RawMessage{FlagOperatorActionFallback: json.RawMessage(`"accident"`)}},
		"bad validity status":  {Profile: ProfileV23, Flags: map[string]json.RawMessage{FlagValidityStatus: json.RawMessage(`"maybe"`)}},
		"bad error policy":     {Profile: ProfileV23, OnError: "ignore"},
	}
	for name, cfg := range cases {
		if _, err := New(cfg); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if _, err := ParseConfig([]byte(`{"profile": "datex2-v2.3", "flag": {}}`)); err == nil {
		t.Errorf("ParseConfig accepts an unknown field")
	}
}

type countFlag struct{ n *int }

func (countFlag) FlagName() string { return "count-records" }

func (f countFlag) Converted(_ *Run, p *datex2v3.Payload) {
	forEachRecord(p, func(*datex2v3.Situation, datex2v3.SituationRecordG) { *f.n++ })
}

func TestCustomFlag(t *testing.T) {
	n := 0
	reg, err := Builtin().With(FlagSpec{Name: "count-records", Usage: "counts", Stage: StageConverted,
		Parse: func(json.RawMessage) (Flag, error) { return countFlag{&n}, nil }})
	if err != nil {
		t.Fatal(err)
	}
	im := newImporter(t, ProfileV23, map[string]string{"count-records": "true"}, WithRegistry(reg))
	if _, rep, err := importAll(t, im, pub{situations: []string{situation("s1", works("r1"), works("r2"))}}.String()); err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	if n != 2 {
		t.Errorf("the hook saw %d records, want 2", n)
	}
	if _, err := Builtin().With(FlagSpec{Name: FlagSourceCRS, Parse: func(json.RawMessage) (Flag, error) { return nil, nil }}); err == nil {
		t.Errorf("a duplicate flag name is accepted")
	}
	if _, err := Builtin().With(FlagSpec{Name: "Bad_Name", Parse: func(json.RawMessage) (Flag, error) { return nil, nil }}); err == nil {
		t.Errorf("a name that is not kebab-case is accepted")
	}
	if _, err := New(Config{Profile: ProfileV23, Flags: map[string]json.RawMessage{"count-records": json.RawMessage(`true`)}}); err == nil {
		t.Errorf("Builtin knows a flag registered on a derived registry")
	}
}

// A v2 relatedSituation becomes a v3.7 SituationReference, which the RTTI profile keeps.
func TestRelatedSituation(t *testing.T) {
	s := strings.Replace(situation("s1", works("r1")), "<headerInformation>",
		`<relatedSituation targetClass="Situation" id="s0" version="4"/><headerInformation>`, 1)
	im, err := New(Config{Profile: ProfileV23})
	if err != nil {
		t.Fatal(err)
	}
	p, rep, err := im.Import(context.Background(), strings.NewReader(pub{situations: []string{s}}.String()))
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	got := is[*datex2v3.SituationPublication](t, p.Publication).Situation[0].RelatedSituation
	if len(got) != 1 || got[0].ObjectReference.ID != "s0" || got[0].ObjectReference.Version == nil || *got[0].ObjectReference.Version != "4" {
		t.Errorf("relatedSituation %#v, want s0 version 4", got)
	}
}
