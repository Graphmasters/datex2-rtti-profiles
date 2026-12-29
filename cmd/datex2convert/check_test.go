package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Graphmasters/datex2-rtti-profiles/diag"
)

const mdm = "mdm-baustellen-04-00-00"

// check runs -check in testdata/v2 and returns the exit code and stderr. Nothing goes to stdout.
func check(t *testing.T, stdin string, args ...string) (int, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(context.Background(), append([]string{"-check"}, args...), strings.NewReader(stdin), &stdout, &stderr)
	if stdout.Len() > 0 {
		t.Errorf("-check writes to stdout: %.100s", stdout.String())
	}
	return code, stderr.String()
}

// The examples conform to their profiles, and so do the outputs of the converter.
func TestCheckConforms(t *testing.T) {
	t.Chdir(testdata)
	for prof, files := range map[string][]string{
		mdm:                              {"mdm-roadworks.xml", "mdm-roadworks-update.xml", "mdm-roadworks-details.xml", "export/*.xml"},
		"datex2-v2.3":                    {"datex2-v2.3-roadworks.xml"},
		"mdm-verkehrsmeldungen-01-00-00": {"mdm-traffic-messages.xml"},
		"bid-roadworks-04-03-00":         {"bid-roadworks.xml"},
		"strategic-routing-01-00-00":     {"strategic-routing.xml"},
		"rtti-situation-v3.7":            {"../v3.7/*.xml", "../v3.7/*.json", "golden/mdm-roadworks.xml", "golden/mdm-roadworks.json"},
	} {
		t.Run(prof, func(t *testing.T) {
			args := []string{prof}
			for _, pattern := range files {
				found, err := filepath.Glob(pattern)
				if err != nil || len(found) == 0 {
					t.Fatalf("no files for %s: %v", pattern, err)
				}
				args = append(args, found...)
			}
			code, out := check(t, "", args...)
			if n := strings.Count(out, " conforms to "+prof+"\n"); code != exitOK || n != len(args)-1 {
				t.Errorf("exit %d, %d of %d inputs conform:\n%s", code, n, len(args)-1, out)
			}
		})
	}
}

func TestCheckReports(t *testing.T) {
	t.Chdir(testdata)
	b, err := os.ReadFile("mdm-roadworks.xml")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	replace := func(old, repl string) string {
		if !strings.Contains(doc, old) {
			t.Fatalf("the example has no %s", old)
		}
		return strings.Replace(doc, old, repl, 1)
	}
	const certain = "<probabilityOfOccurrence>certain</probabilityOfOccurrence>"
	for name, tc := range map[string]struct{ profile, in, want string }{
		"a class outside the profile": {"datex2-v2.3", doc, "profile.member-not-allowed d2LogicalModel/payloadPublication"},
		"an unknown literal":          {mdm, replace(certain, strings.Replace(certain, "certain", "bogus", 1)), "profile.enum-value"},
		"an unknown element":          {mdm, replace(certain, certain+"<nonsense/>"), "decode.unknown-element"},
		// The decoder only warns about these two.
		"an unknown attribute": {mdm, replace(`<situation `, `<situation foo="1" `), "error decode.unknown-attribute"},
		"a wrong order":        {mdm, replace("<situationRecordCreationTime>", certain+"<situationRecordCreationTime>"), "error decode.element-order"},
		"a missing element":    {mdm, replace(certain, ""), "decode.missing"},
		"the other version":    {"rtti-situation-v3.7", doc, "error check.unreadable"},
		"no XML":               {mdm, "hello", "error check.unreadable"},
		"an empty input":       {"rtti-situation-v3.7", "", "error check.unreadable"},
	} {
		t.Run(name, func(t *testing.T) {
			code, out := check(t, tc.in, tc.profile, "-")
			if code != exitFailed || !strings.Contains(out, tc.want) || !strings.HasSuffix(out, "stdin does not conform to "+tc.profile+"\n") {
				t.Errorf("exit %d, want %q:\n%s", code, tc.want, out)
			}
		})
	}
}

// Every input is checked, also after one that does not conform, and the JSON report names the inputs.
func TestCheckSeveralInputs(t *testing.T) {
	t.Chdir(testdata)
	report := filepath.Join(t.TempDir(), "report.json")
	gz := filepath.Join(t.TempDir(), "in.gz")
	b, err := os.ReadFile("mdm-roadworks.xml")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(gz, gzipped(t, b), 0o600); err != nil {
		t.Fatal(err)
	}
	args := []string{"-report", report, "-check", mdm, "../v3.7/roadworks-lane-closure.xml", "bid-roadworks.xml", gz}
	var stdout, stderr bytes.Buffer
	if code := run(context.Background(), args, strings.NewReader(""), &stdout, &stderr); code != exitFailed {
		t.Errorf("exit %d", code)
	}
	want := "../v3.7/roadworks-lane-closure.xml does not conform to " + mdm + "\nbid-roadworks.xml does not conform to " + mdm + "\n" + gz + " conforms to " + mdm + "\n"
	if stderr.String() != want {
		t.Errorf("stderr:\n%s\nwant:\n%s", stderr.String(), want)
	}
	data, err := os.ReadFile(report) // #nosec G304 -- test temp file
	if err != nil {
		t.Fatal(err)
	}
	var rep diag.Report
	if err := json.Unmarshal(data, &rep); err != nil {
		t.Fatal(err)
	}
	sources := map[string]int{}
	for _, i := range rep.Issues {
		sources[i.Source]++
	}
	if len(sources) != 2 || sources["../v3.7/roadworks-lane-closure.xml"] != 1 || sources["bid-roadworks.xml"] == 0 {
		t.Errorf("issues by input: %v", sources)
	}
}

func TestCheckUsage(t *testing.T) {
	t.Chdir(testdata)
	for name, args := range map[string][]string{
		"unknown profile": {"nope", "mdm-roadworks.xml"},
		"missing file":    {mdm, "no-such-file.xml"},
		"with -export":    {mdm, "-export", mdm, "mdm-roadworks.xml"},
		"with -o":         {mdm, "-o", "out.xml", "mdm-roadworks.xml"},
		"with -on-error":  {mdm, "-on-error", "drop-record", "mdm-roadworks.xml"},
		"stdin twice":     {mdm, "-", "-"},
	} {
		if code, out := check(t, "", args...); code != exitUsage || out == "" {
			t.Errorf("%s: exit %d: %s", name, code, out)
		}
	}
}
