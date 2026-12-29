package profile_test

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2/profile"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
)

func decode(t *testing.T, name string) *datex2v2.D2LogicalModel {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("../../testdata/v2", name)) // #nosec G304 -- test data
	if err != nil {
		t.Fatal(err)
	}
	doc, issues, err := datex2v2.DecodeXML(bytes.NewReader(b))
	if err != nil || len(issues) > 0 {
		t.Fatalf("decode %s: %v %v", name, err, issues)
	}
	return doc
}

func check(t *testing.T, doc *datex2v2.D2LogicalModel, name string) []diag.Issue {
	t.Helper()
	issues, err := profile.Check(doc, name)
	if err != nil {
		t.Fatal(err)
	}
	return issues
}

func TestExamplesConform(t *testing.T) {
	for file, p := range map[string]string{
		"mdm-roadworks.xml":         profile.MDM,
		"mdm-roadworks-update.xml":  profile.MDM,
		"mdm-roadworks-details.xml": profile.MDM,
		"datex2-v2.3-roadworks.xml": profile.V23,
	} {
		for _, i := range check(t, decode(t, file), p) {
			t.Errorf("%s: %s", file, i)
		}
	}
}

func TestCheckReportsContentOutsideTheProfile(t *testing.T) {
	// The vanilla example uses classes the MDM profile leaves out (ReroutingManagement, Accident).
	issues := check(t, decode(t, "datex2-v2.3-roadworks.xml"), profile.MDM)
	var text []string
	for _, i := range issues {
		text = append(text, i.String())
	}
	all := strings.Join(text, "\n")
	for _, want := range []string{"ReroutingManagement", "Accident"} {
		if !strings.Contains(all, want) {
			t.Errorf("no issue names %s:\n%s", want, all)
		}
	}
	// The MDM example uses typed extensions, which the vanilla model does not define.
	if len(check(t, decode(t, "mdm-roadworks.xml"), profile.V23)) == 0 {
		t.Errorf("the MDM extensions conform to the vanilla model")
	}
	if _, err := profile.Check(decode(t, "mdm-roadworks.xml"), "nope"); err == nil {
		t.Errorf("an unknown profile is accepted")
	}
}

// The base versions come from the version attribute of each schema; the profiles' documentation
// confirms them (schemas/v2/README.md).
func TestBaseVersion(t *testing.T) {
	want := map[string]string{
		profile.V23:              "2.3",
		profile.MDM:              "2.3",
		profile.TrafficMessages:  "2.1",
		profile.BID:              "2.3",
		profile.StrategicRouting: "2.0",
	}
	for _, name := range profile.Names() {
		got, err := profile.BaseVersion(name)
		if err != nil || got != want[name] {
			t.Errorf("BaseVersion(%s) = %q, %v; want %q", name, got, err, want[name])
		}
	}
	if _, err := profile.BaseVersion("datex2-v2.2"); err == nil {
		t.Error("an unknown profile has a base version")
	}
}

// An enumeration value outside the profile is reported; restricting removes the record, because the
// profile requires the member.
func TestEnumerationValues(t *testing.T) {
	doc := decode(t, "mdm-roadworks.xml")
	pub, ok := doc.PayloadPublication.(*datex2v2.SituationPublication)
	if !ok {
		t.Fatalf("%T", doc.PayloadPublication)
	}
	n := len(pub.Situation[0].SituationRecord)
	pub.Situation[0].SituationRecord[0].SituationRecordBase().ProbabilityOfOccurrence = datex2v2.ProbabilityOfOccurrenceProbable
	if issues := check(t, doc, profile.MDM); len(issues) != 1 || issues[0].Code != "profile.enum-value" || issues[0].RecordID != "1001" {
		t.Errorf("issues %v", issues)
	}
	issues, err := profile.Restrict(doc, profile.MDM)
	if err != nil || len(issues) != 2 {
		t.Errorf("restrict: %v %v", err, issues)
	}
	if got := len(pub.Situation[0].SituationRecord); got != n-1 {
		t.Errorf("%d records left, want %d", got, n-1)
	}
	if left := check(t, doc, profile.MDM); len(left) > 0 {
		t.Errorf("after restricting: %v", left)
	}
	if _, err := profile.Restrict(doc, "nope"); err == nil {
		t.Error("an unknown profile is accepted")
	}
}

// A value that is no literal at all is reported although the profile does not restrict the enumeration.
func TestUnknownLiteral(t *testing.T) {
	doc := decode(t, "mdm-roadworks.xml")
	pub, ok := doc.PayloadPublication.(*datex2v2.SituationPublication)
	if !ok {
		t.Fatalf("%T", doc.PayloadPublication)
	}
	pub.Situation[0].SituationRecord[0].SituationRecordBase().Validity.ValidityStatus = "bogus"
	if issues := check(t, doc, profile.MDM); len(issues) != 1 || issues[0].Code != "profile.enum-value" || issues[0].RecordID != "1001" {
		t.Errorf("issues %v", issues)
	}
}

// Encoding keeps a document as it is.
func TestEncodeRoundTrip(t *testing.T) {
	for _, file := range []string{"mdm-roadworks.xml", "mdm-roadworks-details.xml", "bid-roadworks.xml", "datex2-v2.3-roadworks.xml", "strategic-routing.xml", "mdm-traffic-messages.xml"} {
		doc := decode(t, file)
		var b bytes.Buffer
		if issues, err := datex2v2.EncodeXML(&b, doc); err != nil || len(issues) > 0 {
			t.Fatalf("%s: encode: %v %v", file, err, issues)
		}
		again, issues, err := datex2v2.DecodeXML(&b)
		if err != nil || len(issues) > 0 {
			t.Fatalf("%s: decode: %v %v", file, err, issues)
		}
		if !reflect.DeepEqual(again, doc) {
			t.Errorf("%s: the document changed", file)
		}
	}
}
