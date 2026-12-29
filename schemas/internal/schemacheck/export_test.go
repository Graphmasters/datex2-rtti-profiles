package schemacheck

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/exporter"
)

const mdmSchema = "MDM_Datenmodell_Baustellen_04-00-00.xsd"

// validateV2 validates a document against a schema of schemas/v2 with xmllint, if installed.
func validateV2(t *testing.T, schema, file string) {
	t.Helper()
	xmllint, err := exec.LookPath("xmllint")
	if err != nil {
		if os.Getenv("DATEX2_REQUIRE_XMLLINT") != "" {
			t.Fatal("xmllint is required")
		}
		t.Skip("xmllint not installed")
	}
	cmd := exec.Command(xmllint, "--noout", "--schema", filepath.Join(root, "schemas/v2", schema), file) // #nosec G204 -- fixed arguments
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Errorf("xmllint: %v\n%s", err, out)
	}
}

// TestExportValidates exports every v3.7 fixture and validates the result against the MDM schema,
// which also checks patterns and lengths that the profile table does not have. Most fixtures were
// not converted from MDM.
func TestExportValidates(t *testing.T) {
	e, err := exporter.New(exporter.Config{Profile: exporter.ProfileMDM, OnError: exporter.OnErrorDropRecord, Confidentiality: datex2v2.ConfidentialityValueNoRestriction})
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range fixtureDirs {
		files, err := filepath.Glob(filepath.Join(root, dir, "*.xml"))
		if err != nil || len(files) == 0 {
			t.Fatalf("no fixtures in %s: %v", dir, err)
		}
		for _, f := range files {
			t.Run(filepath.Base(f), func(t *testing.T) {
				b, err := os.ReadFile(f) // #nosec G304 -- repository test data
				if err != nil {
					t.Fatal(err)
				}
				p, _, err := datex2v3.DecodeXML(bytes.NewReader(b))
				if err != nil {
					t.Fatal(err)
				}
				doc, rep, err := e.Export(p)
				if err != nil {
					t.Fatalf("%v %v", err, rep.Issues)
				}
				var out bytes.Buffer
				if _, err := datex2v2.EncodeXML(&out, doc); err != nil {
					t.Fatal(err)
				}
				file := filepath.Join(t.TempDir(), "out.xml")
				if err := os.WriteFile(file, out.Bytes(), 0o600); err != nil {
					t.Fatal(err)
				}
				validateV2(t, mdmSchema, file)
			})
		}
	}
}

// The v2 examples and the export goldens are valid themselves.
func TestV2FixturesValidate(t *testing.T) {
	for pattern, schema := range map[string]string{
		"testdata/v2/mdm-roadworks*.xml":        mdmSchema,
		"testdata/v2/export/*.xml":              mdmSchema,
		"testdata/v2/datex2-v2.3-roadworks.xml": "DATEXIISchema_2_2_3_with_definitions.xsd",
		"testdata/v2/mdm-traffic-messages.xml":  "MDM-Profile_TrafficMessages.xsd",
		"testdata/v2/bid-roadworks.xml":         "BaustellenInfoDigitalRoadworksProfile_04-03-00.xsd",
		"testdata/v2/strategic-routing.xml":     "StrategicRouting.xsd",
	} {
		files, err := filepath.Glob(filepath.Join(root, pattern))
		if err != nil || len(files) == 0 {
			t.Fatalf("no files for %s: %v", pattern, err)
		}
		for _, f := range files {
			t.Run(filepath.Base(f), func(t *testing.T) { validateV2(t, schema, f) })
		}
	}
}
