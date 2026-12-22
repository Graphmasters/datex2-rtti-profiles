package schemacheck

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/importer"
)

// TestLocalMDMCoverage converts every *.xml below $DATEX2_MDM_EXAMPLES (real MDM feeds, not part
// of the repository) with the flags their UTM coordinates need, and reports the issues by code.
// Unwaived errors fail the test. $DATEX2_MDM_FLAGS may replace the flags (JSON object).
func TestLocalMDMCoverage(t *testing.T) {
	dir := os.Getenv("DATEX2_MDM_EXAMPLES")
	if dir == "" {
		t.Skip("DATEX2_MDM_EXAMPLES is not set")
	}
	flags := map[string]json.RawMessage{importer.FlagSourceCRS: json.RawMessage(`"EPSG:25832"`), importer.FlagPointCoordinatesCRS: json.RawMessage(`"EPSG:25832"`)}
	if s := os.Getenv("DATEX2_MDM_FLAGS"); s != "" {
		flags = nil
		if err := json.Unmarshal([]byte(s), &flags); err != nil {
			t.Fatal(err)
		}
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.xml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no examples in %s: %v", dir, err)
	}
	for _, full := range []bool{true, false} {
		var opts []importer.Option
		if full {
			opts = append(opts, importer.WithFullModel())
		}
		im, err := importer.New(importer.Config{Profile: importer.ProfileMDM, Flags: flags}, opts...)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			in, err := os.Open(f) // #nosec G304 -- test input
			if err != nil {
				t.Fatal(err)
			}
			p, rep, err := im.Import(context.Background(), in)
			if cerr := in.Close(); cerr != nil {
				t.Fatal(cerr)
			}
			name := fmt.Sprintf("%s (full %v)", filepath.Base(f), full)
			t.Logf("%s: %s; error: %v", name, counts(p), err)
			summarize(t, name, rep.Issues)
		}
	}
}

func counts(p *datex2v3.Payload) string {
	if p == nil {
		return "no payload"
	}
	pub, ok := p.Publication.(*datex2v3.SituationPublication)
	if !ok {
		return "no situation publication"
	}
	recs, summaries := 0, 0
	types := map[string]int{}
	for _, s := range pub.Situation {
		recs += len(s.SituationRecord)
		for _, r := range s.SituationRecord {
			types[fmt.Sprintf("%T", r)[len("*datex2v3."):]]++
		}
		if s.SituationSummary != nil {
			summaries++
		}
	}
	return fmt.Sprintf("%d situations, %d records %v, %d summaries", len(pub.Situation), recs, types, summaries)
}

var digits = regexp.MustCompile(`[0-9][0-9.]*`)

func summarize(t *testing.T, name string, issues []diag.Issue) {
	t.Helper()
	byKey := map[string]int{}
	example := map[string]diag.Issue{}
	for _, i := range issues {
		k := fmt.Sprintf("%-7s %s %s: %s", i.Severity, i.Code, digits.ReplaceAllString(i.Path, "#"), digits.ReplaceAllString(i.Message, "#"))
		byKey[k]++
		if _, ok := example[k]; !ok {
			example[k] = i
		}
	}
	keys := make([]string, 0, len(byKey))
	for k := range byKey {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "\n  %5dx %s   [e.g. %s/%s]", byKey[k], k, example[k].SituationID, example[k].RecordID)
		if example[k].Severity == diag.Error && example[k].WaivedBy == "" {
			t.Fail()
		}
	}
	t.Logf("%s issues:%s", name, b.String())
}
