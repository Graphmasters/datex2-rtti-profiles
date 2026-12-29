package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

var testGen = generator{modelDir: "../../v3.7-model", core: strings.Split("com,comx,sit,loc,locx,rer", ","), log: io.Discard}

var testGenV2 = generator{modelDir: "../../v2", log: io.Discard}

const profileDir = "../../../profile/rtti-situation-v3.7"

func checkCurrent(t *testing.T, path string, got []byte) {
	t.Helper()
	want, err := os.ReadFile(path) // #nosec G304 -- test data
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s is not current: run go generate ./...", path)
	}
}

// The generated files must match what the generator writes from the committed schemas.
func TestGeneratedFilesAreCurrent(t *testing.T) {
	src, err := testGen.model("datex2v3")
	if err != nil {
		t.Fatal(err)
	}
	checkCurrent(t, "../../../datex2v3/model_gen.go", src)

	src, err = testGenV2.modelV2(v2Base, "datex2v2")
	if err != nil {
		t.Fatal(err)
	}
	checkCurrent(t, "../../../datex2v2/model_gen.go", src)

	src, err = testGen.profile(profileDir, "rtti")
	if err != nil {
		t.Fatal(err)
	}
	checkCurrent(t, "../../../datex2v3/rtti/profile_gen.go", src)

	for _, d := range v2Profiles {
		src, err = testGenV2.profileV2(v2Base, d.File, profileTable{name: d.Name, pkg: "profile", variable: d.Var, prefix: v2Prefix})
		if err != nil {
			t.Fatal(err)
		}
		checkCurrent(t, "../../../datex2v2/profile/"+d.Out, src)
	}

	checkDocs(t, []string{"../../../docs/models-v3.7.md", "../../../docs/models-v3.7_de.md"}, func(pages map[string][]byte) (map[string][]byte, error) {
		return testGen.docs(profileDir, "views-v3.7.txt", pages)
	})
	checkDocs(t, []string{"../../../docs/models-v2.md", "../../../docs/models-v2_de.md"}, func(pages map[string][]byte) (map[string][]byte, error) {
		return testGenV2.docsV2(v2Base, "views-v2.txt", pages)
	})
}

const v2Base = "DATEXIISchema_2_2_3_with_definitions.xsd"

// checkDocs fails when the generated diagram blocks of the pages are not current.
func checkDocs(t *testing.T, paths []string, update func(map[string][]byte) (map[string][]byte, error)) {
	t.Helper()
	pages := map[string][]byte{}
	for _, p := range paths {
		b, err := os.ReadFile(p) // #nosec G304 -- test data
		if err != nil {
			t.Fatal(err)
		}
		pages[p] = b
	}
	updated, err := update(pages)
	if err != nil {
		t.Fatal(err)
	}
	for p, b := range updated {
		if !bytes.Equal(b, pages[p]) {
			t.Errorf("%s: generated diagrams are not current: run go generate ./...", p)
		}
	}
}

func TestNames(t *testing.T) {
	for in, want := range map[string]string{"id": "ID", "_situationRecordExtension": "SituationRecordExtension", "lang": "Lang"} {
		if got := goField(in); got != want {
			t.Errorf("goField(%q) = %q, want %q", in, got, want)
		}
	}
	for _, tc := range [][3]string{
		{"SeverityEnum", "high", "SeverityHigh"},
		{"SeverityEnum", "_extended", "SeverityExtended"},
		{"VehicleTypeEnum", "carWithTrailer", "VehicleTypeCarWithTrailer"},
		{"AxleWeightEnum", "3.5t-and-more", "AxleWeight35tAndMore"},
	} {
		if got := constName(tc[0], tc[1]); got != tc[2] {
			t.Errorf("constName(%q, %q) = %q, want %q", tc[0], tc[1], got, tc[2])
		}
	}
}

func TestUpdateDocs(t *testing.T) {
	page := []byte("a\n<!-- BEGIN GENERATED view v -->\nold\n<!-- END GENERATED view v -->\nb\n")
	got, err := updateDocs(page, map[string]string{"v": "new\n"})
	if err != nil || string(got) != "a\n<!-- BEGIN GENERATED view v -->\nnew\n<!-- END GENERATED view v -->\nb\n" {
		t.Errorf("%q %v", got, err)
	}
	if _, err := updateDocs(page, map[string]string{"v": "", "w": ""}); err == nil {
		t.Error("missing block not reported")
	}
	if _, err := updateDocs(page, map[string]string{}); err == nil {
		t.Error("unknown view not reported")
	}
}

// The German profiles are based on DATEX II v2.0, v2.1 and v2.3, and datex2v2 reads them all with
// the union built on the v2.3 schema. That is sound only if they differ from the v2.3 schema in
// their extensions alone: every class a document reaches outside the extension slots is in v2.3,
// and merging a profile into v2.3 changes no such class, except for its extension slots and the
// attributes on the root that declare the extension.
func TestV2ProfilesDifferFromV23OnlyInExtensions(t *testing.T) {
	dir := testGenV2.modelDir
	vanilla, _, err := loadModelV2(dir, v2Base, v2Base)
	if err != nil {
		t.Fatal(err)
	}
	core := coreTypes(vanilla)
	declaration := map[string]bool{"extensionName": true, "extensionVersion": true}
	for _, d := range v2Profiles[1:] {
		p, _, err := loadModelV2(dir, d.File, d.File)
		if err != nil {
			t.Fatal(err)
		}
		for q := range coreTypes(p) {
			if vanilla.types[q] == nil && vanilla.simples[q] == nil {
				t.Errorf("%s: %s is reached outside the extension slots but is not in v2.3", d.File, q)
			}
		}
		_, notes, err := loadModelV2(dir, v2Base, v2Base, d.File)
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range notes {
			switch {
			case !core[n.Type], n.Slot:
			case n.Type == v2Root && declaration[n.Member]:
			default:
				t.Errorf("%s: outside the extensions: %s", d.File, n.Text)
			}
		}
	}
}

func TestProfileOverview(t *testing.T) {
	sums, err := summarizeV2(testGenV2.modelDir, v2Base)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, s := range sums {
		got[s.Def.Name] = s.Version
		if s.Def.Name == "strategic-routing-01-00-00" && (s.FewerLiterals != 0 || s.Narrower != 0) {
			t.Errorf("StrategicRouting restricts the model: %+v", s) // the v2.0 schema tool could not
		}
	}
	want := map[string]string{
		"datex2-v2.3": "2.3", "mdm-baustellen-04-00-00": "2.3", "mdm-verkehrsmeldungen-01-00-00": "2.1",
		"bid-roadworks-04-03-00": "2.3", "strategic-routing-01-00-00": "2.0",
	}
	for name, v := range want {
		if got[name] != v {
			t.Errorf("%s: version %q, want %q", name, got[name], v)
		}
	}
}
