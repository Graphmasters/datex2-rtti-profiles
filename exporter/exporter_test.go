package exporter_test

import (
	"bytes"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2/profile"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/exporter"
)

// record is a v3.7 situation record for the tests: class, id, members before and after the
// location, and what the location holds.
type record struct {
	class, id        string
	head, tail       string // members after validity, members after locationReference
	carriageway      string
	location         string // replaces the default line
	status, validity string // replace "active" and the start time
}

func or(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

func (r record) String() string {
	spd := ""
	if r.carriageway != "" {
		spd = `<loc:supplementaryPositionalDescription><loc:carriageway><loc:carriageway>mainCarriageway</loc:carriageway>` + r.carriageway + `</loc:carriageway></loc:supplementaryPositionalDescription>`
	}
	return `<sit:situationRecord xsi:type="sit:` + r.class + `" id="` + r.id + `" version="3">` +
		`<sit:situationRecordCreationTime>2026-12-01T08:00:00Z</sit:situationRecordCreationTime><sit:situationRecordVersionTime>2026-12-01T08:00:00Z</sit:situationRecordVersionTime>` +
		`<sit:probabilityOfOccurrence>certain</sit:probabilityOfOccurrence>` +
		`<sit:validity><com:validityStatus>` + or(r.status, "active") + `</com:validityStatus><com:validityTimeSpecification><com:overallStartTime>2026-12-01T08:00:00Z</com:overallStartTime>` + r.validity + `</com:validityTimeSpecification></sit:validity>` +
		r.head +
		or(r.location, `<sit:locationReference xsi:type="loc:LinearLocation">`+spd+`<loc:gmlLineString srsName="EPSG:4326"><loc:posList>52.1 9.1 52.2 9.2</loc:posList></loc:gmlLineString></sit:locationReference>`) +
		r.tail + `</sit:situationRecord>`
}

const works = `<sit:roadMaintenanceType>repairWork</sit:roadMaintenanceType>`

func management(typ, before string) string {
	return `<sit:complianceOption>mandatory</sit:complianceOption>` + before + `<sit:roadOrCarriagewayOrLaneManagementType>` + typ + `</sit:roadOrCarriagewayOrLaneManagementType>`
}

func cause(id string) string {
	return `<sit:cause><sit:managedCause><sit:objectReference id="` + id + `" version="3" targetClass="sit:SituationRecord"/></sit:managedCause></sit:cause>`
}

const confidential = `<com:confidentiality>noRestriction</com:confidentiality>`

func payload(t *testing.T, header string, records ...record) *datex2v3.Payload {
	t.Helper()
	var b strings.Builder
	b.WriteString(`<d2:payload xmlns:d2="http://datex2.eu/schema/3/d2Payload" xmlns:sit="http://datex2.eu/schema/3/situation" xmlns:com="http://datex2.eu/schema/3/common" xmlns:loc="http://datex2.eu/schema/3/locationReferencing" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:type="sit:SituationPublication" lang="de" modelBaseVersion="3">` +
		`<com:publicationTime>2026-12-01T08:00:00Z</com:publicationTime><com:publicationCreator><com:country>DE</com:country><com:nationalIdentifier>X</com:nationalIdentifier></com:publicationCreator>` +
		`<sit:situation id="s1"><sit:headerInformation>` + header + `<com:informationStatus>real</com:informationStatus></sit:headerInformation>`)
	for _, r := range records {
		b.WriteString(r.String())
	}
	b.WriteString(`</sit:situation></d2:payload>`)
	p, issues, err := datex2v3.DecodeXML(strings.NewReader(b.String()))
	if err != nil || len(issues) > 0 {
		t.Fatalf("decode: %v %v", err, issues)
	}
	return p
}

func recordsOf(t *testing.T, doc *datex2v2.D2LogicalModel) []datex2v2.SituationRecordG {
	t.Helper()
	pub, ok := doc.PayloadPublication.(*datex2v2.SituationPublication)
	if !ok {
		t.Fatalf("%T", doc.PayloadPublication)
	}
	var out []datex2v2.SituationRecordG
	for _, s := range pub.Situation {
		out = append(out, s.SituationRecord...)
	}
	return out
}

func count(rep *diag.Report, code diag.Code, sev diag.Severity) int {
	n := 0
	for _, i := range rep.Issues {
		if i.Code == code && i.Severity == sev {
			n++
		}
	}
	return n
}

// mustExport exports a payload without errors and checks the result against the profile.
func mustExport(t *testing.T, p *datex2v3.Payload) ([]datex2v2.SituationRecordG, *diag.Report) {
	t.Helper()
	doc, rep, err := export(t, exporter.Config{}, p)
	if err != nil {
		t.Fatalf("%v\n%s", err, list(rep, diag.Error))
	}
	if issues, err := profile.Check(doc, profile.MDM); err != nil || len(issues) > 0 {
		t.Errorf("profile: %v %v", err, issues)
	}
	return recordsOf(t, doc), rep
}

func extended(t *testing.T, r datex2v2.SituationRecordG) *datex2v2.ImpactExtended {
	t.Helper()
	im := r.SituationRecordBase().Impact
	if im == nil || im.ImpactExtension == nil || im.ImpactExtension.ImpactExtended == nil {
		t.Fatal("the record has no impactExtended")
	}
	return im.ImpactExtension.ImpactExtended
}

func TestConfig(t *testing.T) {
	for name, cfg := range map[string]exporter.Config{
		"no profile":      {},
		"unknown profile": {Profile: "mdm-baustellen-99"},
		"unknown policy":  {Profile: exporter.ProfileMDM, OnError: "ignore"},
		"confidentiality": {Profile: exporter.ProfileMDM, Confidentiality: "secret"},
	} {
		if _, err := exporter.New(cfg); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	cfg, err := exporter.ParseConfig([]byte(`{"profile": "mdm-baustellen-04-00-00", "on-error": "drop-record", "confidentiality": "noRestriction"}`))
	if err != nil || cfg.OnError != exporter.OnErrorDropRecord {
		t.Errorf("%+v %v", cfg, err)
	}
	if _, err := exporter.ParseConfig([]byte(`{"profil": "x"}`)); err == nil {
		t.Error("an unknown field is accepted")
	}
	if !slices.Contains(exporter.Profiles(), exporter.ProfileMDM) {
		t.Error("the MDM profile is not listed")
	}
}

func TestHeader(t *testing.T) {
	doc, _, err := export(t, exporter.Config{}, payload(t, confidential, record{class: "MaintenanceWorks", id: "r1", tail: works}))
	if err != nil {
		t.Fatal(err)
	}
	if *doc.ExtensionName != "Baustellen" || *doc.ExtensionVersion != "04-00-00" || doc.Exchange.SupplierIdentification.Country != "de" || doc.Exchange.SupplierIdentification.NationalIdentifier != "X" {
		t.Errorf("header %+v", doc)
	}
	pub, ok := doc.PayloadPublication.(*datex2v2.SituationPublication)
	if !ok || pub.Situation[0].Version != "3" {
		t.Errorf("situation version %+v, want the highest version of the records", pub)
	}
}

func TestConfidentiality(t *testing.T) {
	p := payload(t, "", record{class: "MaintenanceWorks", id: "r1", tail: works})
	if _, rep, err := export(t, exporter.Config{}, p); !errors.Is(err, exporter.ErrFailed) || count(rep, exporter.CodeConfidence, diag.Error) != 1 {
		t.Errorf("without a configured value: %v %v", err, rep.Issues)
	}
	doc, _, err := export(t, exporter.Config{Confidentiality: datex2v2.ConfidentialityValueInternalUse}, p)
	if err != nil {
		t.Fatal(err)
	}
	if pub, ok := doc.PayloadPublication.(*datex2v2.SituationPublication); !ok || pub.Situation[0].HeaderInformation.Confidentiality != datex2v2.ConfidentialityValueInternalUse {
		t.Error("the configured confidentiality is not written")
	}
}

// Records outside roadworks and closures are left out and listed.
func TestScope(t *testing.T) {
	recs, rep := mustExport(t, payload(t, confidential,
		record{class: "MaintenanceWorks", id: "r1", tail: works},
		record{class: "RoadOrCarriagewayOrLaneManagement", id: "r2", tail: management("hardShoulderRunningInOperation", "")},
		record{class: "GeneralObstruction", id: "r3", tail: `<sit:obstructionType>shedLoad</sit:obstructionType>`}))
	if len(recs) != 1 || count(rep, exporter.CodeScope, diag.Warning) != 2 || len(rep.Dropped) != 2 {
		t.Errorf("%d records, issues %v, dropped %v", len(recs), rep.Issues, rep.Dropped)
	}
	recs, rep = mustExport(t, payload(t, confidential, record{class: "GeneralObstruction", id: "r3", tail: `<sit:obstructionType>shedLoad</sit:obstructionType>`}))
	if len(recs) != 0 || count(rep, exporter.CodeEmpty, diag.Warning) != 1 {
		t.Errorf("a situation without records in scope: %v", rep.Issues)
	}
}

func TestActionPlan(t *testing.T) {
	subject := func(s string) string {
		return `<sit:subjects><sit:subjectTypeOfWorks>` + s + `</sit:subjectTypeOfWorks></sit:subjects>`
	}
	for name, tc := range map[string]struct {
		rec         record
		code        string
		infos, warn int
	}{
		"kept":      {record{class: "MaintenanceWorks", tail: `<sit:actionPlanIdentifier>B4</sit:actionPlanIdentifier>` + works}, "B4", 0, 0},
		"unique":    {record{class: "MaintenanceWorks", tail: subject("bridge") + works}, "B3", 1, 0},
		"ambiguous": {record{class: "MaintenanceWorks", tail: subject("tunnel") + works}, "B7", 0, 1},
		"no match":  {record{class: "MaintenanceWorks", tail: subject("junction") + works}, "S1", 0, 1},
		"closure":   {record{class: "RoadOrCarriagewayOrLaneManagement", tail: management("roadClosed", "")}, "SP1", 1, 0},
	} {
		t.Run(name, func(t *testing.T) {
			tc.rec.id = "r1"
			recs, rep := mustExport(t, payload(t, confidential, tc.rec))
			oa, ok := recs[0].(datex2v2.OperatorActionG)
			if !ok || *oa.OperatorActionBase().ActionPlanIdentifier != tc.code {
				t.Errorf("code %v, want %s", *oa.OperatorActionBase().ActionPlanIdentifier, tc.code)
			}
			if count(rep, exporter.CodeActionPlan, diag.Info) != tc.infos || count(rep, exporter.CodeActionPlan, diag.Warning) != tc.warn {
				t.Errorf("issues %v, want %d infos and %d warnings", rep.Issues, tc.infos, tc.warn)
			}
		})
	}
}

// Without the extension the code is built, but only from lanes that are certain.
func TestLaneCodeBuilt(t *testing.T) {
	impact := func(operational string) string {
		return `<sit:impact><sit:numberOfOperationalLanes>` + operational + `</sit:numberOfOperationalLanes></sit:impact>`
	}
	const lane1, lane3 = `<loc:lane><loc:laneNumber>1</loc:laneNumber></loc:lane>`, `<loc:lane><loc:laneNumber>3</loc:laneNumber></loc:lane>`
	const shoulder, three = `<loc:lane><loc:laneUsage>hardShoulder</loc:laneUsage></loc:lane>`, `<loc:originalNumberOfLanes>3</loc:originalNumberOfLanes>`
	works := func(head, cw string) record {
		return record{class: "MaintenanceWorks", id: "r1", head: head, carriageway: cw, tail: works}
	}
	closure := func(typ, cw, before string) record {
		return record{class: "RoadOrCarriagewayOrLaneManagement", id: "r1", carriageway: cw, tail: management(typ, before)}
	}
	for name, tc := range map[string]struct {
		rec  record
		want string
		warn int
	}{
		"left lane closed":           {works(impact("2"), three+lane3), "2xoo", 0},
		"right lane and shoulder":    {works(impact("2"), three+shoulder+lane1), "2ooxrx", 0},
		"lane closure":               {closure("laneClosures", three+lane1, ""), "2oox", 0},
		"road closed":                {closure("roadClosed", three, ""), "2xxx", 0},
		"number of lanes unknown":    {works(impact("2"), lane3), "", 1},
		"numbers do not match":       {works(impact("1"), three+lane3), "", 1},
		"affected, perhaps open":     {works("", three+lane3), "", 1},
		"closed for some traffic":    {closure("roadClosed", three, `<sit:forVehiclesWithCharacteristicsOf><com:grossWeightCharacteristic><com:comparisonOperator>greaterThan</com:comparisonOperator><com:grossVehicleWeight>7.5</com:grossVehicleWeight><com:typeOfWeight>actual</com:typeOfWeight></com:grossWeightCharacteristic></sit:forVehiclesWithCharacteristicsOf>`), "", 0},
		"nothing said about closure": {works("", ""), "", 0},
	} {
		t.Run(name, func(t *testing.T) {
			recs, rep := mustExport(t, payload(t, confidential, tc.rec))
			got := ""
			if im := recs[0].SituationRecordBase().Impact; im != nil && im.ImpactExtension != nil {
				got = im.ImpactExtension.ImpactExtended.LaneStatusCoded
			}
			if got != tc.want || count(rep, exporter.CodeLanes, diag.Warning) != tc.warn {
				t.Errorf("code %q, want %q; issues %v", got, tc.want, rep.Issues)
			}
		})
	}
}

// A lane closure without the number of lanes names the closed lanes instead of the code.
func TestClosedLanesWithoutCode(t *testing.T) {
	recs, _ := mustExport(t, payload(t, confidential, record{class: "RoadOrCarriagewayOrLaneManagement", id: "r1",
		carriageway: `<loc:lane><loc:laneNumber>2</loc:laneNumber></loc:lane>`, tail: management("laneClosures", "")}))
	e := extended(t, recs[0])
	if e.LaneStatusCoded != "" || !slices.Equal(e.ClosedLanes, []datex2v2.LaneEnum{datex2v2.LaneLane2}) || e.LanesRestricted == nil || !*e.LanesRestricted {
		t.Errorf("%+v", e)
	}
}

// The code of the extension is used only if it agrees with the record, which a third party may have
// changed.
func TestLaneCodeExtension(t *testing.T) {
	head := func(operational string) string {
		return `<sit:impact><sit:numberOfOperationalLanes>` + operational + `</sit:numberOfOperationalLanes><sit:_impactExtension>` +
			`<laneStatusCoded xmlns="https://graphmasters.github.io/datex2-rtti-profiles/extension/mdm/1">sluuu2xoors</laneStatusCoded></sit:_impactExtension></sit:impact>`
	}
	recs, _ := mustExport(t, payload(t, confidential, record{class: "MaintenanceWorks", id: "r1", head: head("2"), tail: works}))
	if got := extended(t, recs[0]).LaneStatusCoded; got != "sluuu2xoors" {
		t.Errorf("code %q", got)
	}
	recs, rep := mustExport(t, payload(t, confidential, record{class: "MaintenanceWorks", id: "r1", head: head("1"), tail: works}))
	if im := recs[0].SituationRecordBase().Impact; im != nil && im.ImpactExtension != nil || count(rep, exporter.CodeLanes, diag.Warning) == 0 {
		t.Errorf("a code that contradicts the record is used: %v", rep.Issues)
	}
}

// The lane code survives JSON, where the extension has another form.
func TestLaneCodeThroughJSON(t *testing.T) {
	p := payload(t, confidential, record{class: "MaintenanceWorks", id: "r1", tail: works,
		head: `<sit:impact><sit:_impactExtension><laneStatusCoded xmlns="https://graphmasters.github.io/datex2-rtti-profiles/extension/mdm/1">w2</laneStatusCoded></sit:_impactExtension></sit:impact>`})
	doc, _, err := export(t, exporter.Config{}, p)
	if err != nil {
		t.Fatal(err)
	}
	again := importMDM(t, encodeV2(t, doc), false, "")
	var b bytes.Buffer
	if issues, encErr := datex2v3.EncodeJSON(&b, again); encErr != nil || len(issues) > 0 {
		t.Fatalf("%v %v", encErr, issues)
	}
	decoded, issues, err := datex2v3.DecodeJSON(&b)
	if err != nil || len(issues) > 0 {
		t.Fatalf("%v %v", err, issues)
	}
	recs, _ := mustExport(t, decoded)
	if got := extended(t, recs[0]).LaneStatusCoded; got != "w2" {
		t.Errorf("code %q", got)
	}
}

const speed = `<sit:complianceOption>mandatory</sit:complianceOption><sit:temporarySpeedLimit>60</sit:temporarySpeedLimit>`

// A measure folds into its cause only if nothing is lost by it.
func TestFold(t *testing.T) {
	source := record{class: "MaintenanceWorks", id: "r1", tail: works}
	comment := `<sit:generalPublicComment><sit:comment><com:values><com:value lang="de">Achtung</com:value></com:values></sit:comment></sit:generalPublicComment>`
	for name, tc := range map[string]struct {
		rec  record
		fold bool
	}{
		"speed limit":     {record{class: "SpeedManagement", head: cause("r1"), tail: speed}, true},
		"own comment":     {record{class: "SpeedManagement", head: cause("r1") + comment, tail: speed}, false},
		"other time":      {record{class: "SpeedManagement", head: cause("r1"), tail: speed, validity: `<com:overallEndTime>2026-12-02T08:00:00Z</com:overallEndTime>`}, false},
		"advisory":        {record{class: "SpeedManagement", head: cause("r1"), tail: strings.Replace(speed, "mandatory", "advisory", 1)}, false},
		"other cause":     {record{class: "SpeedManagement", head: cause("elsewhere"), tail: speed}, false},
		"other direction": {record{class: "SpeedManagement", head: cause("r1"), tail: strings.Replace(speed, "<sit:temp", "<sit:applicableForTrafficDirection>northBound</sit:applicableForTrafficDirection><sit:temp", 1)}, false},
	} {
		t.Run(name, func(t *testing.T) {
			tc.rec.id = "r2"
			recs, rep := mustExport(t, payload(t, confidential, source, tc.rec))
			if folded := len(recs) == 1; folded != tc.fold {
				t.Fatalf("%d records; issues %v", len(recs), rep.Issues)
			}
			oa, ok := recs[0].(datex2v2.OperatorActionG)
			if !ok {
				t.Fatalf("%T", recs[0])
			}
			if x := oa.OperatorActionBase().OperatorActionExtension; tc.fold && (x == nil || x.OperatorActionExtended.MainSpeedLimit != 60) {
				t.Errorf("extension %+v", x)
			}
		})
	}
	// A record that took another one in is not folded itself.
	recs, _ := mustExport(t, payload(t, confidential, source,
		record{class: "SpeedManagement", id: "r3", head: cause("r2"), tail: speed},
		record{class: "RoadOrCarriagewayOrLaneManagement", id: "r2", head: cause("r1"), tail: management("weightRestrictionInOperation", heavy)}))
	if len(recs) != 2 {
		t.Errorf("%d records, want the works and the weight limit with the speed limit", len(recs))
	}
}

const heavy = `<sit:forVehiclesWithCharacteristicsOf><com:grossWeightCharacteristic><com:comparisonOperator>greaterThan</com:comparisonOperator><com:grossVehicleWeight>7.5</com:grossVehicleWeight><com:typeOfWeight>actual</com:typeOfWeight></com:grossWeightCharacteristic></sit:forVehiclesWithCharacteristicsOf>`

// A closure above a weight must not become a closure for all.
func TestVehicles(t *testing.T) {
	recs, _ := mustExport(t, payload(t, confidential, record{class: "RoadOrCarriagewayOrLaneManagement", id: "r1", tail: management("roadClosed", heavy)}))
	m, ok := recs[0].(*datex2v2.RoadOrCarriagewayOrLaneManagement)
	if !ok || m.RoadOrCarriagewayOrLaneManagementType != datex2v2.RoadOrCarriagewayOrLaneManagementTypeOther {
		t.Errorf("%T %+v", recs[0], m)
	}
	if w := extended(t, recs[0]).LaneRestriction; len(w) != 1 || *w[0].MaxVehicleWeight != 7.5 {
		t.Errorf("restriction %+v", w)
	}
	for name, before := range map[string]string{
		"lorries":     `<sit:forVehiclesWithCharacteristicsOf><com:vehicleType>lorry</com:vehicleType></sit:forVehiclesWithCharacteristicsOf>`,
		"traffic":     `<sit:applicableForTrafficType>transitTraffic</sit:applicableForTrafficType>`,
		"light, less": strings.Replace(heavy, "greaterThan", "lessThan", 1),
	} {
		_, rep, err := export(t, exporter.Config{}, payload(t, confidential, record{class: "RoadOrCarriagewayOrLaneManagement", id: "r1", tail: management("roadClosed", before)}))
		if !errors.Is(err, exporter.ErrFailed) || count(rep, exporter.CodeVehicles, diag.Error) != 1 {
			t.Errorf("%s: %v %v", name, err, rep.Issues)
		}
	}
}

// What would widen when a record applies is an error, never a silent loss.
func TestValidity(t *testing.T) {
	recs, rep := mustExport(t, payload(t, confidential, record{class: "MaintenanceWorks", id: "r1", status: "planned", tail: works}))
	if got := recs[0].SituationRecordBase().Validity.ValidityStatus; got != datex2v2.ValidityStatusDefinedByValidityTimeSpec || count(rep, exporter.CodePeriod, diag.Warning) != 1 {
		t.Errorf("status %q, issues %v", got, rep.Issues)
	}
	_, rep, err := export(t, exporter.Config{}, payload(t, confidential, record{class: "MaintenanceWorks", id: "r1", tail: works,
		validity: `<com:validPeriod><com:recurringSpecialDay><com:intersectWithApplicableDays>false</com:intersectWithApplicableDays><com:specialDayType>publicHoliday</com:specialDayType></com:recurringSpecialDay></com:validPeriod>`}))
	if !errors.Is(err, exporter.ErrFailed) {
		t.Errorf("a period of holidays: %v %v", err, rep.Issues)
	}
}

func TestErrorPolicies(t *testing.T) {
	bad := record{class: "RoadOrCarriagewayOrLaneManagement", id: "bad", tail: management("roadClosed", `<sit:applicableForTrafficType>transitTraffic</sit:applicableForTrafficType>`)}
	good := record{class: "MaintenanceWorks", id: "good", head: cause("bad"), tail: works}
	p := payload(t, confidential, bad, good)
	for policy, want := range map[exporter.ErrorPolicy]int{exporter.OnErrorDropRecord: 1, exporter.OnErrorDropSituation: 0} {
		doc, rep, err := export(t, exporter.Config{OnError: policy}, p)
		if err != nil {
			t.Fatalf("%s: %v %v", policy, err, rep.Issues)
		}
		recs := recordsOf(t, doc)
		if len(recs) != want || len(rep.Dropped) == 0 {
			t.Errorf("%s: %d records, dropped %v", policy, len(recs), rep.Dropped)
		}
		if want == 1 && (recs[0].SituationRecordBase().Cause != nil || count(rep, exporter.CodeReference, diag.Warning) != 1) {
			t.Error("the reference to the left-out record stays")
		}
	}
}

func TestLocations(t *testing.T) {
	line := func(attrs, pos string) string {
		return `<sit:locationReference xsi:type="loc:LinearLocation"><loc:gmlLineString ` + attrs + `><loc:posList>` + pos + `</loc:posList></loc:gmlLineString></sit:locationReference>`
	}
	recs, _ := mustExport(t, payload(t, confidential,
		record{class: "MaintenanceWorks", id: "r1", tail: works, location: line(`srsName="EPSG:25832"`, "550000 5800000 550100 5800050")},
		record{class: "MaintenanceWorks", id: "r2", tail: works, location: line(`srsDimension="3"`, "52.1 9.1 40 52.2 9.2 41")}))
	var got []string
	for _, r := range recs {
		l, ok := r.SituationRecordBase().GroupOfLocations.(*datex2v2.Linear)
		if !ok {
			t.Fatalf("%T", r.SituationRecordBase().GroupOfLocations)
		}
		got = append(got, l.LinearExtension.LinearExtended.GmlLineString.PosList)
	}
	if want := []string{"52.3480135 9.7340371 52.3484539 9.7355125", "52.1 9.1 52.2 9.2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("lines %q, want %q", got, want)
	}
	// Without its only position a record is an error.
	_, rep, err := export(t, exporter.Config{}, payload(t, confidential, record{class: "MaintenanceWorks", id: "r1", tail: works, location: line("", "52.1 9.1")}))
	if !errors.Is(err, exporter.ErrFailed) || count(rep, exporter.CodeNoPosition, diag.Error) != 1 {
		t.Errorf("%v %v", err, rep.Issues)
	}
}

func TestOnlySituations(t *testing.T) {
	if _, _, err := export(t, exporter.Config{}, &datex2v3.Payload{}); !errors.Is(err, exporter.ErrFailed) {
		t.Errorf("a payload without publication: %v", err)
	}
}

// ALERT-C is kept where the payload has it.
func TestAlertC(t *testing.T) {
	point := `<sit:locationReference xsi:type="loc:PointLocation"><loc:alertCPoint xsi:type="loc:AlertCMethod4Point">` +
		`<loc:alertCLocationCountryCode>D</loc:alertCLocationCountryCode><loc:alertCLocationTableNumber>1</loc:alertCLocationTableNumber><loc:alertCLocationTableVersion>21.0</loc:alertCLocationTableVersion>` +
		`<loc:alertCDirection><loc:alertCDirectionCoded>positive</loc:alertCDirectionCoded><loc:alertCAffectedDirection>aligned</loc:alertCAffectedDirection></loc:alertCDirection>` +
		`<loc:alertCMethod4PrimaryPointLocation><loc:alertCLocation><loc:specificLocation>12345</loc:specificLocation></loc:alertCLocation><loc:offsetDistance><loc:offsetDistance>250</loc:offsetDistance></loc:offsetDistance></loc:alertCMethod4PrimaryPointLocation>` +
		`</loc:alertCPoint></sit:locationReference>`
	recs, rep := mustExport(t, payload(t, confidential, record{class: "MaintenanceWorks", id: "r1", tail: works, location: point}))
	p, ok := recs[0].SituationRecordBase().GroupOfLocations.(*datex2v2.Point)
	if !ok {
		t.Fatalf("%T", recs[0].SituationRecordBase().GroupOfLocations)
	}
	a, ok := p.AlertCPoint.(*datex2v2.AlertCMethod4Point)
	if !ok || a.AlertCMethod4PrimaryPointLocation.OffsetDistance.OffsetDistance != 250 || a.AlertCMethod4PrimaryPointLocation.AlertCLocation.SpecificLocation != 12345 {
		t.Errorf("%+v; issues %v", p.AlertCPoint, rep.Issues)
	}
}

// The profile does not say which weight a limit means: a limit on the permitted weight loses that.
func TestTypeOfWeight(t *testing.T) {
	permitted := strings.Replace(heavy, "actual", "maximumPermitted", 1)
	source := record{class: "MaintenanceWorks", id: "r1", tail: works}
	for name, tc := range map[string]struct {
		vehicles, typ, cause string
		records, warnings    int
	}{
		"actual, folded":        {heavy, "weightRestrictionInOperation", "r1", 1, 0},
		"permitted, folded":     {permitted, "weightRestrictionInOperation", "r1", 1, 1},
		"actual, on its own":    {heavy, "roadClosed", "elsewhere", 2, 0},
		"permitted, on its own": {permitted, "roadClosed", "elsewhere", 2, 1},
	} {
		t.Run(name, func(t *testing.T) {
			recs, rep := mustExport(t, payload(t, confidential, source,
				record{class: "RoadOrCarriagewayOrLaneManagement", id: "r2", head: cause(tc.cause), tail: management(tc.typ, tc.vehicles)}))
			if len(recs) != tc.records || count(rep, exporter.CodeLimit, diag.Warning) != tc.warnings {
				t.Fatalf("%d records, issues %v", len(recs), rep.Issues)
			}
			if w := extended(t, recs[len(recs)-1]).LaneRestriction; len(w) != 1 || *w[0].MaxVehicleWeight != 7.5 {
				t.Errorf("restriction %+v", w)
			}
		})
	}
}
