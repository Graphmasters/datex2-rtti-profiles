package profile_test

import (
	"bytes"
	"os"
	"path/filepath"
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
