package exporter_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2/profile"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/exporter"
	"github.com/Graphmasters/datex2-rtti-profiles/importer"
)

func importMDM(t *testing.T, doc []byte, full bool, flags string) *datex2v3.Payload {
	t.Helper()
	var opts []importer.Option
	if full {
		opts = append(opts, importer.WithFullModel())
	}
	cfg := importer.Config{Profile: importer.ProfileMDM}
	if flags != "" {
		if err := json.Unmarshal([]byte(flags), &cfg.Flags); err != nil {
			t.Fatal(err)
		}
	}
	im, err := importer.New(cfg, opts...)
	if err != nil {
		t.Fatal(err)
	}
	p, rep, err := im.Import(context.Background(), bytes.NewReader(doc))
	if err != nil {
		t.Fatalf("import: %v\n%s", err, list(rep, diag.Error))
	}
	return p
}

func list(rep *diag.Report, sev diag.Severity) string {
	var b strings.Builder
	for _, i := range rep.Issues {
		if i.Severity == sev {
			b.WriteString(i.String() + "\n")
		}
	}
	return b.String()
}

func export(t *testing.T, cfg exporter.Config, p *datex2v3.Payload) (*datex2v2.D2LogicalModel, *diag.Report, error) {
	t.Helper()
	if cfg.Profile == "" {
		cfg.Profile = exporter.ProfileMDM
	}
	e, err := exporter.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return e.Export(p)
}

func encodeV2(t *testing.T, doc *datex2v2.D2LogicalModel) []byte {
	t.Helper()
	var b bytes.Buffer
	issues, err := datex2v2.EncodeXML(&b, doc)
	if err != nil || len(issues) > 0 {
		t.Fatalf("encode: %v %v", err, issues)
	}
	return b.Bytes()
}

func encodeV3(t *testing.T, p *datex2v3.Payload) string {
	t.Helper()
	var b bytes.Buffer
	if _, err := datex2v3.EncodeXML(&b, p); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

var laneCode = regexp.MustCompile(`<(?:\w+:)?laneStatusCoded[^>]*>([^<]*)<`)

func laneCodes(doc string) []string {
	var out []string
	for _, m := range laneCode.FindAllStringSubmatch(doc, -1) {
		out = append(out, m[1])
	}
	return out
}

// MDM to v3.7 to MDM to v3.7: the second v3.7 payload equals the first, so the export loses nothing
// the import kept. The lane codes are those of the original document.
func TestRoundTrip(t *testing.T) {
	const utm = `{"source-crs": "EPSG:25832", "point-coordinates-crs": "EPSG:25832"}`
	for _, tc := range []struct {
		file, flags string
		// lost is what the second v3.7 payload lacks: only content the importer adds to the situation
		// summary (the road at a point without a linear element, the number of lanes of one of several
		// locations). The export reports it.
		lost string
	}{
		{"mdm-roadworks.xml", utm, `
-               <loc:originalNumberOfLanes>3</loc:originalNumberOfLanes>
-           <loc:supplementaryPositionalDescription>
-             <loc:roadInformation>
-               <loc:roadName>Musterautobahn</loc:roadName>
-               <loc:roadNumber>A99</loc:roadNumber>
-             </loc:roadInformation>
-           </loc:supplementaryPositionalDescription>
`},
		{"mdm-roadworks-update.xml", utm, "\n"},
		{"mdm-roadworks-details.xml", "", "\n"},
	} {
		file := tc.file
		in, err := os.ReadFile(filepath.Join("..", "testdata", "v2", file)) // #nosec G304 -- repository test data
		if err != nil {
			t.Fatal(err)
		}
		for _, full := range []bool{true, false} {
			name := file + " profile"
			if full {
				name = file + " full"
			}
			t.Run(name, func(t *testing.T) {
				first := importMDM(t, in, full, tc.flags)
				before := encodeV3(t, first)
				doc, rep, err := export(t, exporter.Config{}, first)
				if err != nil {
					t.Fatalf("%v\n%s", err, list(rep, diag.Error))
				}
				if after := encodeV3(t, first); after != before {
					t.Error("the export changed its input")
				}
				t.Logf("losses:\n%s", list(rep, diag.Warning))
				out := encodeV2(t, doc)
				if got, want := laneCodes(string(out)), laneCodes(string(in)); !slices.Equal(got, want) {
					t.Errorf("lane codes %q, want %q", got, want)
				}
				decoded, issues, err := datex2v2.DecodeXML(bytes.NewReader(out))
				if err != nil || len(issues) > 0 {
					t.Fatalf("decode: %v %v", err, issues)
				}
				if checked, err := profile.Check(decoded, profile.MDM); err != nil || len(checked) > 0 {
					t.Errorf("profile: %v %v", err, checked)
				}
				again := encodeV3(t, importMDM(t, out, full, ""))
				if got := "\n" + diffLines(before, again); got != tc.lost {
					t.Errorf("the second v3.7 payload differs:\n%s", got)
				}
			})
		}
	}
}

// diffLines lists the lines one of two documents has more often than the other.
func diffLines(a, b string) string {
	count := map[string]int{}
	for _, l := range strings.Split(b, "\n") {
		count[l]++
	}
	var out strings.Builder
	for _, l := range strings.Split(a, "\n") {
		if count[l]--; count[l] < 0 {
			out.WriteString("- " + l + "\n")
		}
	}
	for _, l := range strings.Split(b, "\n") {
		if count[l] > 0 {
			out.WriteString("+ " + l + "\n")
			count[l]--
		}
	}
	return out.String()
}
