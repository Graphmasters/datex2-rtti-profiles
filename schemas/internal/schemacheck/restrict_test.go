package schemacheck

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3/rtti"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
)

func decode(t *testing.T, path string) *datex2v3.Payload {
	t.Helper()
	b, err := os.ReadFile(path) // #nosec G304 -- test data
	if err != nil {
		t.Fatal(err)
	}
	p, issues, err := datex2v3.DecodeXML(bytes.NewReader(b))
	if err != nil || len(issues) > 0 {
		t.Fatalf("decode %s: %v %v", path, err, issues)
	}
	return p
}

func codes(issues []diag.Issue) []string {
	var out []string
	for _, i := range issues {
		out = append(out, string(i.Code)+" "+i.SituationID+"/"+i.RecordID+" "+i.Path)
	}
	sort.Strings(out)
	return out
}

// nonConforming adds to the closure example what the profile does not allow: a PublicEvent
// record, a record located only by a location method outside the profile, and a member outside the profile.
func nonConforming(t *testing.T) *datex2v3.Payload {
	t.Helper()
	p := decode(t, "../../../testdata/v3.7/road-closure-alternative-route.xml")
	pub, ok := p.Publication.(*datex2v3.SituationPublication)
	if !ok {
		t.Fatalf("publication is %T", p.Publication)
	}
	sit := &pub.Situation[0]
	works, ok := sit.SituationRecord[0].(*datex2v3.ConstructionWorks)
	if !ok {
		t.Fatalf("first record is %T", sit.SituationRecord[0])
	}
	works.SituationRecordFirstSupplierVersionTime = &datex2v3.DateTime{Time: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)}

	event := &datex2v3.PublicEvent{}
	event.ID, event.Version = "event-1", "1"
	event.SituationRecordCreationTime = works.SituationRecordCreationTime
	event.SituationRecordVersionTime = works.SituationRecordVersionTime
	event.ProbabilityOfOccurrence = works.ProbabilityOfOccurrence
	event.Validity = works.Validity
	event.LocationReference = works.LocationReference
	event.PublicEventType = datex2v3.E(datex2v3.PublicEventTypeMajorEvent)

	otherLoc := &datex2v3.MaintenanceWorks{}
	otherLoc.ID, otherLoc.Version = "other-location-only", "1"
	otherLoc.SituationRecordCreationTime = works.SituationRecordCreationTime
	otherLoc.SituationRecordVersionTime = works.SituationRecordVersionTime
	otherLoc.ProbabilityOfOccurrence = works.ProbabilityOfOccurrence
	otherLoc.Validity = works.Validity
	otherLoc.RoadMaintenanceType = []datex2v3.Ext[datex2v3.RoadMaintenanceTypeEnum]{datex2v3.E(datex2v3.RoadMaintenanceTypeRoadworks)}
	otherLoc.LocationReference = &datex2v3.SingleRoadLinearLocation{} // stands for a location method outside the profile

	sit.SituationRecord = append(sit.SituationRecord, event, otherLoc)
	// A second situation with only such a record: restricting drops the whole situation.
	only := datex2v3.Situation{ID: "situation-other-location", HeaderInformation: sit.HeaderInformation}
	copied := *otherLoc
	only.SituationRecord = []datex2v3.SituationRecordG{&copied}
	pub.Situation = append(pub.Situation, only)
	return p
}

func TestRestrict(t *testing.T) {
	p := nonConforming(t)
	issues := rtti.Restrict(p)
	for _, i := range issues {
		if i.Severity != diag.Warning {
			t.Errorf("not a warning: %s", i)
		}
	}
	got := codes(issues)
	want := []string{
		"profile.class-not-allowed example-2/other-location-only payload/situation/situationRecord/locationReference",
		"profile.class-not-allowed situation-other-location/other-location-only payload/situation/situationRecord/locationReference",
		"profile.dropped-record example-2/event-1 payload/situation/situationRecord",
		"profile.dropped-record example-2/other-location-only payload/situation/situationRecord",
		"profile.dropped-record situation-other-location/other-location-only payload/situation/situationRecord",
		"profile.dropped-situation situation-other-location/ payload/situation",
		"profile.member-not-allowed example-2/example-2-works payload/situation/situationRecord/situationRecordFirstSupplierVersionTime",
	}
	sort.Strings(want)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("issues:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if after := rtti.Check(p); len(after) > 0 {
		t.Errorf("restricted payload still violates the profile: %v", after)
	}
	// The restricted payload is the original example again.
	var out bytes.Buffer
	if _, err := datex2v3.EncodeXML(&out, p); err != nil {
		t.Fatal(err)
	}
	var orig bytes.Buffer
	if _, err := datex2v3.EncodeXML(&orig, decode(t, "../../../testdata/v3.7/road-closure-alternative-route.xml")); err != nil {
		t.Fatal(err)
	}
	if out.String() != orig.String() {
		t.Errorf("restricted payload differs from the example:\n%s", out.String())
	}
	validateXML(t, out.Bytes())
}

// An element of a list that restricting leaves without content is removed too: a vehicle that holds
// only its status, which the profile leaves out, is not written as an empty vehicleInvolved.
func TestRestrictRemovesEmptiedListElement(t *testing.T) {
	p := decode(t, "../../../testdata/v3.7/safety-related-events.xml")
	pub, ok := p.Publication.(*datex2v3.SituationPublication)
	if !ok {
		t.Fatalf("publication is %T", p.Publication)
	}
	var acc *datex2v3.Accident
	for _, s := range pub.Situation {
		for _, r := range s.SituationRecord {
			if a, ok := r.(*datex2v3.Accident); ok && acc == nil {
				acc = a
			}
		}
	}
	if acc == nil {
		t.Fatal("the example has no accident")
	}
	acc.VehicleInvolved = []datex2v3.Vehicle{
		{VehicleStatus: datex2v3.E(datex2v3.VehicleStatusAbandoned)},
		{VehicleCharacteristics: &datex2v3.VehicleCharacteristics{VehicleType: []datex2v3.Ext[datex2v3.VehicleTypeEnum]{datex2v3.E(datex2v3.VehicleTypeCar)}}},
	}
	rtti.Restrict(p)
	if len(acc.VehicleInvolved) != 1 || acc.VehicleInvolved[0].VehicleCharacteristics == nil {
		t.Fatalf("vehicles %+v, want only the one with characteristics", acc.VehicleInvolved)
	}
	var out bytes.Buffer
	if _, err := datex2v3.EncodeXML(&out, p); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "<sit:vehicleInvolved />") {
		t.Errorf("empty vehicle written:\n%s", out.String())
	}
	validateXML(t, out.Bytes())
}

// An optional element that restricting leaves without content is removed: an extension that holds
// only a capacity management, which the profile leaves out, is not written as an empty element.
func TestRestrictRemovesEmptiedElement(t *testing.T) {
	p := decode(t, "../../../testdata/v3.7/road-closure-alternative-route.xml")
	pub, ok := p.Publication.(*datex2v3.SituationPublication)
	if !ok {
		t.Fatalf("publication is %T", p.Publication)
	}
	var nm *datex2v3.NetworkManagement
	for _, r := range pub.Situation[0].SituationRecord {
		if g, ok := r.(datex2v3.NetworkManagementG); ok {
			nm = g.NetworkManagementBase()
			break
		}
	}
	if nm == nil {
		t.Fatal("the example has no network management record")
	}
	nm.NetworkManagementExtension = &datex2v3.NetworkManagementExtension{CapacityManagement: &datex2v3.CapacityManagement{
		CapacityManagementMeasure: []datex2v3.CapacityManagementMeasure{{Measure: datex2v3.Ext[datex2v3.CapacityManagementMeasureEnum]{Value: datex2v3.CapacityManagementMeasureSignalMeasures}}},
	}}
	issues := rtti.Restrict(p)
	if nm.NetworkManagementExtension != nil {
		t.Errorf("extension %+v kept, want it removed", nm.NetworkManagementExtension)
	}
	want := "profile.member-not-allowed example-2/example-2-works_roadClosed payload/situation/situationRecord/_networkManagementExtension/capacityManagement"
	if got := strings.Join(codes(issues), "\n"); got != want {
		t.Errorf("issues:\n%s\nwant:\n%s", got, want)
	}
	var out bytes.Buffer
	if _, err := datex2v3.EncodeXML(&out, p); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "<sit:_networkManagementExtension />") {
		t.Errorf("empty extension written:\n%s", out.String())
	}
	validateXML(t, out.Bytes())
}

// Coordinates of 0 are content: restricting keeps a point at latitude 0 and longitude 0, although
// its coordinates are zero values.
func TestRestrictKeepsZeroCoordinates(t *testing.T) {
	b, err := os.ReadFile("../../../testdata/v3.7/road-closure-alternative-route.xml")
	if err != nil {
		t.Fatal(err)
	}
	doc := strings.Replace(string(b), "<loc:latitude>52.2551</loc:latitude>", "<loc:latitude>0</loc:latitude>", 1)
	doc = strings.Replace(doc, "<loc:longitude>10.529</loc:longitude>", "<loc:longitude>0</loc:longitude>", 1)
	if doc == string(b) {
		t.Fatal("the example has no point to change")
	}
	p, issues, err := datex2v3.DecodeXML(strings.NewReader(doc))
	if err != nil || len(issues) > 0 {
		t.Fatalf("decode: %v %v", err, issues)
	}
	if issues := rtti.Restrict(p); len(issues) > 0 {
		t.Errorf("issues: %v", issues)
	}
	var out bytes.Buffer
	if _, err := datex2v3.EncodeXML(&out, p); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "<loc:latitude>0</loc:latitude>") || !strings.Contains(out.String(), "<loc:longitude>0</loc:longitude>") {
		t.Errorf("point at 0, 0 removed:\n%s", out.String())
	}
	validateXML(t, out.Bytes())
}

// validateXML validates against the profile XSD with xmllint, if installed.
func validateXML(t *testing.T, doc []byte) {
	t.Helper()
	xmllint, err := exec.LookPath("xmllint")
	if err != nil {
		if os.Getenv("DATEX2_REQUIRE_XMLLINT") != "" {
			t.Fatal("xmllint is required")
		}
		t.Log("xmllint not installed; skipping schema validation")
		return
	}
	f := filepath.Join(t.TempDir(), "out.xml")
	if err := os.WriteFile(f, doc, 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(xmllint, "--noout", "--schema", "../../../profile/rtti-situation-v3.7/xsd/DATEXII_3_D2Payload.xsd", f) // #nosec G204 -- fixed arguments
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Errorf("xmllint: %v\n%s", err, out)
	}
}
