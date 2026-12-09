package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

var testGen = generator{modelDir: "../../schemas/v3.7-model", core: strings.Split("com,comx,sit,loc,locx,rer", ","), log: io.Discard}

var testGenV2 = generator{modelDir: "../../schemas/v2.3", log: io.Discard}

const profileDir = "../../profile/rtti-situation-v3.7"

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
	checkCurrent(t, "../../datex2v3/model_gen.go", src)

	src, err = testGenV2.modelV2("DATEXIISchema_2_2_3_with_definitions.xsd", "datex2v2")
	if err != nil {
		t.Fatal(err)
	}
	checkCurrent(t, "../../datex2v2/model_gen.go", src)

	src, err = testGen.profile(profileDir, "rtti")
	if err != nil {
		t.Fatal(err)
	}
	checkCurrent(t, "../../datex2v3/rtti/profile_gen.go", src)

	pages := map[string][]byte{}
	for _, p := range []string{"../../docs/models-v3.7.md", "../../docs/models-v3.7_de.md"} {
		b, readErr := os.ReadFile(p) // #nosec G304 -- test data
		if readErr != nil {
			t.Fatal(readErr)
		}
		pages[p] = b
	}
	updated, err := testGen.docs(profileDir, "views-v3.7.txt", pages)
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
