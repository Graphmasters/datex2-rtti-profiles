package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata/v2/golden")

// testdata is where the tests run, so that the report names inputs by their file names.
const testdata = "../../testdata/v2"

type golden struct {
	name string   // golden file base name
	args []string // without -output, -report and -o
}

var goldens = []golden{
	{"mdm-roadworks", []string{"-config", "mdm-roadworks.config.json", "mdm-roadworks.xml"}},
	{"datex2-v2.3-roadworks", []string{"-config", "datex2-v2.3-roadworks.config.json", "datex2-v2.3-roadworks.xml"}},
	{"merged", []string{"-config", "mdm-roadworks.config.json", "-flag", "deduplicate-ids", "mdm-roadworks.xml", "mdm-roadworks-update.xml"}},
	{"mdm-traffic-messages", []string{"-config", "mdm-traffic-messages.config.json", "mdm-traffic-messages.xml"}},
	{"mdm-roadworks-details", []string{"-profile", "mdm-baustellen-04-00-00", "mdm-roadworks-details.xml"}},
	{"mdm-traffic-messages-full", []string{"-config", "mdm-traffic-messages.config.json", "-full", "mdm-traffic-messages.xml"}},
	{"bid-roadworks", []string{"-config", "bid-roadworks.config.json", "bid-roadworks.xml"}},
	{"strategic-routing", []string{"-config", "strategic-routing.config.json", "strategic-routing.xml"}},
	{"strategic-routing-full", []string{"-config", "strategic-routing.config.json", "-full", "strategic-routing.xml"}},
}

// TestGolden converts the synthetic inputs and compares output and report with the golden files.
// Run "go test ./cmd/datex2convert -update" after an intended change and review the diff.
func TestGolden(t *testing.T) {
	t.Chdir(testdata)
	tmp := t.TempDir()
	for _, g := range goldens {
		for _, format := range []string{"xml", "json"} {
			t.Run(g.name+"."+format, func(t *testing.T) {
				report := filepath.Join(tmp, g.name+"."+format+".report.json")
				args := append([]string{"-output", format, "-report", report}, g.args...)
				var stdout, stderr bytes.Buffer
				if code := run(context.Background(), args, strings.NewReader(""), &stdout, &stderr); code != exitOK {
					t.Fatalf("exit %d: %s", code, stderr.String())
				}
				compare(t, filepath.Join("golden", g.name+"."+format), stdout.Bytes())
				rep, err := os.ReadFile(report) // #nosec G304 -- test temp file
				if err != nil {
					t.Fatal(err)
				}
				if format == "xml" { // the report does not depend on the output format
					compare(t, filepath.Join("golden", g.name+".report.json"), rep)
				}
			})
		}
	}
}

func compare(t *testing.T, path string, got []byte) {
	t.Helper()
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil { // #nosec G306 -- test data
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path) // #nosec G304 -- repository test data
	if err != nil {
		t.Fatalf("%v (run with -update to create it)", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s differs from the output; run with -update and review the diff", path)
	}
}

func TestStdinAndOutputFile(t *testing.T) {
	t.Chdir(testdata)
	in, err := os.ReadFile("mdm-roadworks.xml")
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "out.xml")
	var stdout, stderr bytes.Buffer
	code := run(context.Background(), []string{"-config", "mdm-roadworks.config.json", "-o", out, "-"}, bytes.NewReader(in), &stdout, &stderr)
	if code != exitOK {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	got, err := os.ReadFile(out) // #nosec G304 -- test temp file
	if err != nil {
		t.Fatal(err)
	}
	compare(t, filepath.Join("golden", "mdm-roadworks.xml"), got)
	if stdout.Len() != 0 {
		t.Errorf("stdout is not empty with -o")
	}
	if !strings.Contains(stderr.String(), "0 errors") {
		t.Errorf("text report has no summary line:\n%s", stderr.String())
	}
}

// With -gzip the output is the golden output compressed with gzip, to a file and to stdout, and
// the same input compresses to the same bytes. The report stays uncompressed.
func TestGzip(t *testing.T) {
	t.Chdir(testdata)
	tmp := t.TempDir()
	for _, format := range []string{"xml", "json"} {
		t.Run(format, func(t *testing.T) {
			file := filepath.Join(tmp, "out."+format+".gz")
			args := []string{"-gzip", "-output", format, "-config", "mdm-roadworks.config.json", "mdm-roadworks.xml"}
			var stdout, stderr bytes.Buffer
			if code := run(context.Background(), append([]string{"-o", file}, args...), strings.NewReader(""), &stdout, &stderr); code != exitOK {
				t.Fatalf("exit %d: %s", code, stderr.String())
			}
			if !strings.Contains(stderr.String(), "0 errors") {
				t.Errorf("the text report is missing or compressed:\n%s", stderr.String())
			}
			toFile, err := os.ReadFile(file) // #nosec G304 -- test temp file
			if err != nil {
				t.Fatal(err)
			}
			stdout.Reset()
			if code := run(context.Background(), args, strings.NewReader(""), &stdout, io.Discard); code != exitOK {
				t.Fatalf("exit %d to stdout", code)
			}
			if !bytes.Equal(stdout.Bytes(), toFile) {
				t.Errorf("stdout and -o differ with -gzip")
			}
			zr, err := gzip.NewReader(bytes.NewReader(toFile))
			if err != nil {
				t.Fatalf("not gzip: %v", err)
			}
			if zr.Name != "" || !zr.ModTime.IsZero() {
				t.Errorf("gzip header carries name %q and time %v, want neither", zr.Name, zr.ModTime)
			}
			got, err := io.ReadAll(zr)
			if err != nil {
				t.Fatal(err)
			}
			compare(t, filepath.Join("golden", "mdm-roadworks."+format), got)
		})
	}
}

// gzipped compresses each part as its own gzip member and joins the members.
func gzipped(t *testing.T, parts ...[]byte) []byte {
	t.Helper()
	var b bytes.Buffer
	for _, p := range parts {
		w := gzip.NewWriter(&b)
		if _, err := w.Write(p); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
	}
	return b.Bytes()
}

// A gzip-compressed input is recognised by its first bytes, whatever its name, from a file and
// from stdin, also next to a plain input and when it has several gzip members.
func TestGzipInput(t *testing.T) {
	t.Chdir(testdata)
	plain, err := os.ReadFile("mdm-roadworks.xml")
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	write := func(name string, b []byte) string {
		path := filepath.Join(tmp, name)
		if err := os.WriteFile(path, b, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	gz := write("mdm-roadworks.xml.gz", gzipped(t, plain))
	noSuffix := write("mdm-roadworks-compressed.xml", gzipped(t, plain))
	members := write("members.gz", gzipped(t, plain[:len(plain)/2], plain[len(plain)/2:]))
	cfg := []string{"-config", "mdm-roadworks.config.json"}
	cases := []struct {
		name   string
		args   []string
		stdin  []byte
		golden string
	}{
		{"file", append(cfg, gz), nil, "mdm-roadworks.xml"},
		{"file without .gz", append(cfg, noSuffix), nil, "mdm-roadworks.xml"},
		{"stdin", append(cfg, "-"), gzipped(t, plain), "mdm-roadworks.xml"},
		{"several members", append(cfg, members), nil, "mdm-roadworks.xml"},
		{"next to a plain input", append(cfg, "-flag", "deduplicate-ids", gz, "mdm-roadworks-update.xml"), nil, "merged.xml"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(context.Background(), c.args, bytes.NewReader(c.stdin), &stdout, &stderr); code != exitOK {
				t.Fatalf("exit %d: %s", code, stderr.String())
			}
			compare(t, filepath.Join("golden", c.golden), stdout.Bytes())
		})
	}

	broken := []struct {
		name, file string
		stderr     string
	}{
		{"bad header", write("bad-header.gz", []byte{0x1f, 0x8b, 0, 0, 0}), "gzip"},
		{"cut off", write("cut.gz", gzipped(t, plain)[:200]), "cut.gz"},
	}
	for _, c := range broken {
		t.Run(c.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(context.Background(), append(cfg, c.file), strings.NewReader(""), &stdout, &stderr); code != exitFailed {
				t.Errorf("exit %d, want %d; stderr:\n%s", code, exitFailed, stderr.String())
			}
			if !strings.Contains(stderr.String(), c.stderr) {
				t.Errorf("stderr does not mention %q:\n%s", c.stderr, stderr.String())
			}
			if stdout.Len() != 0 {
				t.Errorf("a broken input wrote output")
			}
		})
	}
}

func TestExitCodes(t *testing.T) {
	t.Chdir(testdata)
	cfg := []string{"-config", "mdm-roadworks.config.json"}
	cases := []struct {
		name   string
		args   []string
		code   int
		stderr string
	}{
		{"duplicate ids", append(cfg, "mdm-roadworks.xml", "mdm-roadworks-update.xml"), exitFailed, "ids.duplicate"},
		{"same file twice", append(cfg, "mdm-roadworks.xml", "mdm-roadworks.xml"), exitFailed, "already used in mdm-roadworks.xml"},
		{"deduplicate switched off", append(cfg, "-flag", "deduplicate-ids=false", "mdm-roadworks.xml", "mdm-roadworks-update.xml"), exitFailed, "ids.duplicate"},
		{"conversion error", []string{"-profile", "datex2-v2.3", "datex2-v2.3-roadworks.xml"}, exitFailed, "mdm.action-plan"},
		{"records with errors left out", []string{"-profile", "datex2-v2.3", "-on-error", "drop-record", "datex2-v2.3-roadworks.xml"}, exitOK, "dropped record"},
		{"unknown error policy", []string{"-profile", "datex2-v2.3", "-on-error", "ignore", "datex2-v2.3-roadworks.xml"}, exitUsage, "on-error"},
		{"unknown export profile", []string{"-export", "nope", "golden/mdm-roadworks.xml"}, exitUsage, "unknown profile"},
		{"export with an import option", []string{"-export", "mdm-baustellen-04-00-00", "-full", "golden/mdm-roadworks.xml"}, exitUsage, "-full"},
		{"export of two inputs", []string{"-export", "mdm-baustellen-04-00-00", "golden/mdm-roadworks.xml", "golden/merged.xml"}, exitUsage, "one input"},
		{"confidentiality without export", append(cfg, "-confidentiality", "noRestriction", "mdm-roadworks.xml"), exitUsage, "-confidentiality"},
		{"export of a missing file", []string{"-export", "mdm-baustellen-04-00-00", "no-such-file.xml"}, exitUsage, "no-such-file.xml"},
		{"export without confidentiality", []string{"-export", "mdm-baustellen-04-00-00", "../v3.7/roadworks-lane-closure.xml"}, exitFailed, "confidentiality"},
		{"export of a v2 document", []string{"-export", "mdm-baustellen-04-00-00", "mdm-roadworks.xml"}, exitFailed, "mdm-roadworks.xml"},
		{"bad output", append(cfg, "-output", "yaml", "mdm-roadworks.xml"), exitUsage, "-output"},
		{"unknown flag", append(cfg, "-flag", "no-such-flag=1", "mdm-roadworks.xml"), exitUsage, "unknown flag"},
		{"bad flag value", append(cfg, "-flag", "source-crs=EPSG:1", "mdm-roadworks.xml"), exitUsage, "source-crs"},
		{"unknown profile", []string{"-profile", "nope", "mdm-roadworks.xml"}, exitUsage, "unknown profile"},
		{"stdin twice", append(cfg, "-", "-"), exitUsage, "stdin"},
		{"missing file", append(cfg, "no-such-file.xml"), exitUsage, "no-such-file.xml"},
		{"missing config", []string{"-config", "no-such-config.json", "mdm-roadworks.xml"}, exitUsage, "no-such-config.json"},
		{"help", []string{"-h"}, exitOK, "deduplicate-ids"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(context.Background(), c.args, strings.NewReader(""), &stdout, &stderr)
			if code != c.code {
				t.Errorf("exit %d, want %d; stderr:\n%s", code, c.code, stderr.String())
			}
			if !strings.Contains(stderr.String(), c.stderr) {
				t.Errorf("stderr does not mention %q:\n%s", c.stderr, stderr.String())
			}
			if c.code == exitFailed && stdout.Len() != 0 {
				t.Errorf("a failed conversion wrote output")
			}
		})
	}
}
