package schemacheck

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

const root = "../../.."

var schemaSets = []string{
	"profile/rtti-situation-v3.7",
	"schemas/v3.7-model",
}

// fixtureDirs hold v3.7 documents: hand-written examples and the importer's golden outputs.
var fixtureDirs = []string{"testdata/v3.7", "testdata/v2/golden"}

// fullModelOnly reports whether a fixture holds the full v3.7 model (a golden output of
// datex2convert -full, named *-full.*), which only the full model's schemas accept.
func fullModelOnly(set, file string) bool {
	return set != "schemas/v3.7-model" && strings.Contains(filepath.Base(file), "-full.")
}

func fixtures(t *testing.T, ext string) []string {
	t.Helper()
	var files []string
	for _, dir := range fixtureDirs {
		found, err := filepath.Glob(filepath.Join(root, dir, "*"+ext))
		if err != nil {
			t.Fatal(err)
		}
		if len(found) == 0 {
			t.Fatalf("no %s files in %s", ext, dir)
		}
		for _, f := range found {
			if !strings.HasSuffix(f, ".report.json") {
				files = append(files, f)
			}
		}
	}
	return files
}

func TestXMLExamplesValidate(t *testing.T) {
	xmllint, err := exec.LookPath("xmllint")
	if err != nil {
		if os.Getenv("DATEX2_REQUIRE_XMLLINT") != "" {
			t.Fatal("xmllint not found and DATEX2_REQUIRE_XMLLINT is set")
		}
		t.Skip("xmllint not found")
	}
	for _, set := range schemaSets {
		xsd := filepath.Join(root, set, "xsd", "DATEXII_3_D2Payload.xsd")
		for _, f := range fixtures(t, ".xml") {
			if fullModelOnly(set, f) {
				continue
			}
			t.Run(set+"/"+filepath.Base(f), func(t *testing.T) {
				var out bytes.Buffer
				cmd := exec.Command(xmllint, "--noout", "--schema", xsd, f) // #nosec G204 -- fixed tool, repository paths
				cmd.Stdout, cmd.Stderr = &out, &out
				if err := cmd.Run(); err != nil {
					t.Errorf("xmllint: %v\n%s", err, out.String())
				}
			})
		}
	}
}

// compile loads every schema file of a set under one base URL, because the DATEX II JSON Schemas
// have no $id and refer to each other by file name.
func compile(t *testing.T, dir string) *jsonschema.Schema {
	t.Helper()
	c := jsonschema.NewCompiler()
	c.AssertFormat()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	const base = "file:///datex2/"
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		doc := load(t, filepath.Join(dir, e.Name()))
		if addErr := c.AddResource(base+e.Name(), doc); addErr != nil {
			t.Fatal(addErr)
		}
	}
	s, err := c.Compile(base + "DATEXII_3_D2Payload.json")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func load(t *testing.T, path string) any {
	t.Helper()
	data, err := os.ReadFile(path) // #nosec G304 -- repository paths
	if err != nil {
		t.Fatal(err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return doc
}

func TestJSONExamplesValidate(t *testing.T) {
	for _, set := range schemaSets {
		schema := compile(t, filepath.Join(root, set, "json"))
		for _, f := range fixtures(t, ".json") {
			if fullModelOnly(set, f) {
				continue
			}
			t.Run(set+"/"+filepath.Base(f), func(t *testing.T) {
				if err := schema.Validate(load(t, f)); err != nil {
					t.Errorf("%v", err)
				}
			})
		}
	}
}

// recordDoc returns a publication with one complete record of the class, which has the type member
// typ. Only the class and its type member vary, so a rejection is about the class.
func recordDoc(class, typ string) string {
	return `{"payload":{"modelBaseVersionG":"3","sitSituationPublication":{"lang":"en","publicationTime":"2026-12-01T08:00:00Z",` +
		`"publicationCreator":{"country":"DE","nationalIdentifier":"X"},"situation":[{"idG":"s","headerInformation":{"informationStatus":{"value":"real"}},` +
		`"situationRecord":[{"` + class + `":{"idG":"r","versionG":"1","situationRecordCreationTime":"2026-12-01T07:52:00Z",` +
		`"situationRecordVersionTime":"2026-12-01T07:52:00Z","probabilityOfOccurrence":{"value":"certain"},` + typ + `,` +
		`"validity":{"validityStatus":{"value":"active"},"validityTimeSpecification":{"overallStartTime":"2026-12-01T07:50:00Z"}},` +
		`"locationReference":{"locLinearLocation":{"gmlLineString":{"locGmlLineString":{"srsName":"EPSG:4326","posList":"52.33 9.61 52.34 9.63"}}}}}}]}]}}}`
}

// TestRecordDocIsComplete keeps the case "record not in profile" of TestInvalidJSONIsRejected
// honest: the same record is valid as a vehicle obstruction in the profile, and as a public event
// in the whole v3.7 model.
func TestRecordDocIsComplete(t *testing.T) {
	for _, c := range []struct{ set, class, typ string }{
		{"profile/rtti-situation-v3.7", "sitVehicleObstruction", `"vehicleObstructionType":{"value":"vehicleOnWrongCarriageway"}`},
		{"schemas/v3.7-model", "sitPublicEvent", `"publicEventType":{"value":"majorEvent"}`},
	} {
		schema := compile(t, filepath.Join(root, c.set, "json"))
		inst, err := jsonschema.UnmarshalJSON(strings.NewReader(recordDoc(c.class, c.typ)))
		if err != nil {
			t.Fatal(err)
		}
		if err := schema.Validate(inst); err != nil {
			t.Errorf("%s in %s: %v", c.class, c.set, err)
		}
	}
}

// TestInvalidJSONIsRejected guards against a validator setup that accepts everything.
func TestInvalidJSONIsRejected(t *testing.T) {
	schema := compile(t, filepath.Join(root, schemaSets[0], "json"))
	for name, doc := range map[string]string{
		"unknown enum value":    `{"payload":{"modelBaseVersionG":"3","sitSituationPublication":{"lang":"en","publicationTime":"2026-12-01T08:00:00Z","publicationCreator":{"country":"DE","nationalIdentifier":"X"},"situation":[{"idG":"s","headerInformation":{"informationStatus":{"value":"sure"}},"situationRecord":[]}]}}}`,
		"bad date-time":         `{"payload":{"modelBaseVersionG":"3","sitSituationPublication":{"lang":"en","publicationTime":"yesterday","publicationCreator":{"country":"DE","nationalIdentifier":"X"}}}}`,
		"record not in profile": recordDoc("sitPublicEvent", `"publicEventType":{"value":"majorEvent"}`),
	} {
		inst, err := jsonschema.UnmarshalJSON(strings.NewReader(doc))
		if err != nil {
			t.Fatal(err)
		}
		if schema.Validate(inst) == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
