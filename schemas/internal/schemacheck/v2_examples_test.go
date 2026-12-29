package schemacheck

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
)

// TestLocalExamples decodes every *.xml below $DATEX2_V2_EXAMPLES (real feeds are not part of
// the repository) and reports the issues by code. Errors fail the test.
func TestLocalExamples(t *testing.T) {
	dir := os.Getenv("DATEX2_V2_EXAMPLES")
	if dir == "" {
		t.Skip("DATEX2_V2_EXAMPLES is not set")
	}
	var files []string
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".xml") {
			files = append(files, p)
		}
		return err
	})
	if err != nil || len(files) == 0 {
		t.Fatalf("no examples in %s: %v", dir, err)
	}
	for _, f := range files {
		in, err := os.Open(f) // #nosec G304 -- test input
		if err != nil {
			t.Fatal(err)
		}
		_, issues, err := datex2v2.DecodeXML(in)
		if cerr := in.Close(); cerr != nil {
			t.Fatal(cerr)
		}
		rel, _ := filepath.Rel(dir, f) //nolint:errcheck // f is below dir
		if err != nil {
			t.Logf("%s: skipped, not a DATEX II v2 document: %v", rel, err)
			continue
		}
		counts := map[string]int{}
		for _, i := range issues {
			counts[i.Severity.String()+" "+string(i.Code)+" "+i.Message]++
			if i.Severity == diag.Error && counts[i.Severity.String()+" "+string(i.Code)+" "+i.Message] == 1 {
				t.Errorf("%s:%d %s", rel, i.Line, i)
			}
		}
		keys := make([]string, 0, len(counts))
		for k := range counts {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			t.Logf("%s: %dx %s", rel, counts[k], k)
		}
	}
}
