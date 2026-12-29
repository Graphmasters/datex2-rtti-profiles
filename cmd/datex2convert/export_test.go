package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The export goldens are in a directory of their own: testdata/v2/golden holds v3.7 documents, which
// schemas/internal/schemacheck validates as such.
var exportGoldens = []struct {
	name string
	args []string
}{
	{"mdm-roadworks", []string{"golden/mdm-roadworks.xml"}},
	{"mdm-roadworks-details", []string{"golden/mdm-roadworks-details.json"}},
	{"roadworks-lane-closure", []string{"-confidentiality", "noRestriction", "../v3.7/roadworks-lane-closure.xml"}},
	{"road-closure-alternative-route", []string{"-confidentiality", "noRestriction", "-on-error", "drop-record", "../v3.7/road-closure-alternative-route.json"}},
}

func TestExportGolden(t *testing.T) {
	t.Chdir(testdata)
	tmp := t.TempDir()
	for _, g := range exportGoldens {
		t.Run(g.name, func(t *testing.T) {
			report := filepath.Join(tmp, g.name+".report.json")
			args := append([]string{"-export", "mdm-baustellen-04-00-00", "-report", report}, g.args...)
			var stdout, stderr bytes.Buffer
			if code := run(context.Background(), args, strings.NewReader(""), &stdout, &stderr); code != exitOK {
				t.Fatalf("exit %d: %s", code, stderr.String())
			}
			compare(t, filepath.Join("export", g.name+".xml"), stdout.Bytes())
			rep, err := os.ReadFile(report) // #nosec G304 -- test temp file
			if err != nil {
				t.Fatal(err)
			}
			compare(t, filepath.Join("export", g.name+".report.json"), rep)
		})
	}
}

func TestExportFromStdin(t *testing.T) {
	doc, err := os.ReadFile(filepath.Join(testdata, "golden", "mdm-roadworks.json")) // #nosec G304 -- repository test data
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"-export", "mdm-baustellen-04-00-00"}
	for name, in := range map[string]string{"plain": string(doc), "leading white space": "\n  " + string(doc)} {
		var stdout, stderr bytes.Buffer
		if code := run(context.Background(), args, strings.NewReader(in), &stdout, &stderr); code != exitOK || !strings.Contains(stdout.String(), "sluuu2xoors") {
			t.Errorf("%s: exit %d: %s", name, code, stderr.String())
		}
	}
	var stdout, stderr bytes.Buffer
	if code := run(context.Background(), args, strings.NewReader(""), &stdout, &stderr); code != exitFailed || !strings.Contains(stderr.String(), "empty") {
		t.Errorf("an empty input: exit %d: %s", code, stderr.String())
	}
}
