// Command datex2convert converts a DATEX II v2 XML document into DATEX II v3.7 XML or JSON.
// Inputs may be gzip-compressed; the converter recognises them by their first bytes.
//
//	datex2convert [-config feed.json] [-profile mdm-baustellen-04-00-00] [-flag source-crs=EPSG:25832]...
//	              [-on-error fail|drop-situation|drop-record] [-output xml|json] [-full] [-gzip] [-report report.json] [-v] [-o out.xml] [in.xml ... | -]
//
// With -export it converts the other way, DATEX II v3.7 XML or JSON into a national v2 profile:
//
//	datex2convert -export mdm-baustellen-04-00-00 [-confidentiality noRestriction] [-on-error ...] [-gzip] [-report report.json] [-v] [-o out.xml] [in.xml | in.json | -]
//
// With -check it converts nothing and reports what a document has outside a profile:
//
//	datex2convert -check mdm-baustellen-04-00-00|...|rtti-situation-v3.7 [-report report.json] [-v] [in ... | -]
//
// It is a thin wrapper around the packages importer and exporter and behaves exactly like them. Several input
// files are combined into one publication (importer.ImportAll); situation and record ids must be
// unique across them unless flag deduplicate-ids is set, which keeps the first. The output is
// restricted to the RTTI profile unless -full is given; -gzip compresses it. The report goes to
// stderr as text, or to the -report file as JSON.
//
// Exit codes: 0 converted, 1 the conversion failed (errors under on-error "fail"), 2 usage or
// configuration error. With -check: 0 every input conforms, 1 one does not.
package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/exporter"
	"github.com/Graphmasters/datex2-rtti-profiles/importer"
)

const (
	exitOK     = 0
	exitFailed = 1
	exitUsage  = 2
)

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// flagValues collects repeated -flag name=value arguments.
type flagValues map[string]json.RawMessage

func (f flagValues) String() string { return "" }

func (f flagValues) Set(s string) error {
	name, value, ok := strings.Cut(s, "=")
	if name == "" {
		return fmt.Errorf("want name=value, got %q", s)
	}
	if !ok {
		value = "true" // a bare name switches a boolean flag on
	}
	if json.Valid([]byte(value)) {
		f[name] = json.RawMessage(value)
		return nil
	}
	b, err := json.Marshal(value) // not JSON: a plain string
	if err != nil {
		return err
	}
	f[name] = b
	return nil
}

type options struct {
	config, profile, onError, output, report, out string
	export, confidentiality, check                string
	full, gzip, verbose                           bool
	flags                                         flagValues
	inputs                                        []string
}

// console writes messages to stderr. It keeps the first write error: there is nowhere left to
// report it, but nothing more is written after it.
type console struct {
	w   io.Writer
	err error
}

func (c *console) printf(format string, args ...any) {
	if c.err == nil {
		_, c.err = fmt.Fprintf(c.w, format, args...)
	}
}

func parseArgs(args []string, stderr io.Writer) (options, error) {
	o := options{flags: flagValues{}}
	fs := flag.NewFlagSet("datex2convert", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&o.config, "config", "", "importer configuration (JSON), the same shape a feed configuration embeds")
	fs.StringVar(&o.profile, "profile", "", "input profile, overrides the configuration: "+profileList())
	fs.StringVar(&o.onError, "on-error", "", "what an error does, overrides the configuration: fail (default), drop-situation or drop-record")
	fs.Var(o.flags, "flag", "import flag name=value, repeatable; a value that is not JSON is a string, a bare name is true")
	fs.StringVar(&o.output, "output", "xml", "output format: xml or json")
	fs.BoolVar(&o.full, "full", false, "keep the full DATEX II v3.7 model instead of the RTTI profile")
	fs.StringVar(&o.export, "export", "", "convert DATEX II v3.7, XML or JSON, into this v2 profile instead: "+exportProfileList())
	fs.StringVar(&o.confidentiality, "confidentiality", "", "with -export: the confidentiality of situations that have none, for example noRestriction")
	fs.StringVar(&o.check, "check", "", "convert nothing, report what the inputs have outside this profile: "+strings.Join(checkProfiles(), ", "))
	fs.BoolVar(&o.gzip, "gzip", false, "compress the output with gzip; the report stays uncompressed")
	fs.StringVar(&o.report, "report", "", "write the report as JSON to this file instead of text to stderr")
	fs.BoolVar(&o.verbose, "v", false, "text report: list info issues too")
	fs.StringVar(&o.out, "o", "", "output file (default stdout)")
	fs.Usage = func() {
		msg := &console{w: stderr}
		msg.printf("usage: datex2convert [options] [in.xml ... | -]\n\nConverts DATEX II v2 XML, plain or gzip-compressed, into DATEX II v3.7. Several inputs become one publication.\nWith -export: converts one DATEX II v3.7 document into DATEX II v2 XML of a national profile.\nWith -check: checks DATEX II v2 or v3.7 documents against a profile.\n\n")
		fs.PrintDefaults()
		msg.printf("\nimport flags:\n")
		for _, s := range importer.Builtin().Specs() {
			msg.printf("  %s\n    \t%s\n", s.Name, s.Usage)
		}
	}
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	o.inputs = fs.Args()
	if len(o.inputs) == 0 {
		o.inputs = []string{"-"}
	}
	stdin := 0
	for _, in := range o.inputs {
		if in == "-" {
			stdin++
		}
	}
	if stdin > 1 {
		return o, errors.New("stdin (-) can be read only once")
	}
	if o.output != "xml" && o.output != "json" {
		return o, fmt.Errorf("-output must be xml or json, not %q", o.output)
	}
	if o.check != "" {
		var set []string
		fs.Visit(func(f *flag.Flag) { set = append(set, f.Name) })
		return o, o.checkArgs(set)
	}
	return o, checkExport(fs, o)
}

// checkExport reports options that do not go together with -export, or not without it.
func checkExport(fs *flag.FlagSet, o options) error {
	if o.export == "" {
		if o.confidentiality != "" {
			return errors.New("-confidentiality goes with -export")
		}
		return nil
	}
	var err error
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "config", "profile", "flag", "output", "full":
			err = fmt.Errorf("-%s does not go with -export", f.Name)
		}
	})
	if err == nil && len(o.inputs) > 1 {
		err = errors.New("-export converts one input")
	}
	return err
}

func exportProfileList() string {
	var s []string
	for _, p := range exporter.Profiles() {
		s = append(s, string(p))
	}
	return strings.Join(s, ", ")
}

func profileList() string {
	var s []string
	for _, p := range importer.Profiles() {
		s = append(s, string(p))
	}
	return strings.Join(s, ", ")
}

func (o options) importerConfig() (importer.Config, error) {
	var cfg importer.Config
	if o.config != "" {
		b, err := os.ReadFile(o.config)
		if err != nil {
			return cfg, err
		}
		if cfg, err = importer.ParseConfig(b); err != nil {
			return cfg, err
		}
	}
	if o.profile != "" {
		cfg.Profile = importer.Profile(o.profile)
	}
	if o.onError != "" {
		cfg.OnError = importer.ErrorPolicy(o.onError)
	}
	if len(o.flags) > 0 && cfg.Flags == nil {
		cfg.Flags = map[string]json.RawMessage{}
	}
	for k, v := range o.flags {
		cfg.Flags[k] = v
	}
	return cfg, nil
}

func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	msg := &console{w: stderr}
	o, err := parseArgs(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return exitOK
	}
	if err != nil {
		msg.printf("datex2convert: %v\n", err)
		return exitUsage
	}
	if o.check != "" {
		return runCheck(o, stdin, stderr)
	}
	if o.export != "" {
		return runExport(o, stdin, stdout, stderr)
	}
	cfg, err := o.importerConfig()
	if err != nil {
		msg.printf("datex2convert: %v\n", err)
		return exitUsage
	}
	var imOpts []importer.Option
	if o.full {
		imOpts = append(imOpts, importer.WithFullModel())
	}
	im, err := importer.New(cfg, imOpts...)
	if err != nil {
		msg.printf("datex2convert: %v\n", err)
		return exitUsage
	}

	sources := make([]importer.Source, 0, len(o.inputs))
	var files []*os.File
	defer func() {
		for _, f := range files {
			if cerr := f.Close(); cerr != nil {
				msg.printf("datex2convert: %v\n", cerr)
			}
		}
	}()
	for _, name := range o.inputs {
		in := stdin
		if name == "-" {
			name = "stdin"
		} else {
			f, openErr := os.Open(name) // #nosec G304 -- a file the user names
			if openErr != nil {
				msg.printf("datex2convert: %v\n", openErr)
				return exitUsage
			}
			files = append(files, f)
			in = f
		}
		r, gzErr := decompressed(name, in)
		if gzErr != nil {
			msg.printf("datex2convert: %s: %v\n", name, gzErr)
			return exitFailed
		}
		sources = append(sources, importer.Source{Name: name, Reader: r})
	}

	payload, rep, importErr := im.ImportAll(ctx, sources...)
	return finish(o, rep, importErr, func(w io.Writer) ([]diag.Issue, error) {
		if o.output == "json" {
			return datex2v3.EncodeJSON(w, payload)
		}
		return datex2v3.EncodeXML(w, payload)
	}, stdout, stderr)
}

// finish encodes the result of a conversion that did not fail and writes the report and the output.
func finish(o options, rep *diag.Report, failure error, encode func(io.Writer) ([]diag.Issue, error), stdout, stderr io.Writer) int {
	msg := &console{w: stderr}
	var data []byte
	if failure == nil {
		var out bytes.Buffer
		issues, err := encode(&out)
		rep.Add(issues...)
		data = out.Bytes()
		switch {
		case err != nil:
			failure = fmt.Errorf("encode: %w", err)
		case o.gzip:
			if data, err = gzipBytes(data); err != nil {
				failure = fmt.Errorf("gzip: %w", err)
			}
		}
	}
	if err := writeReport(o, rep, stderr); err != nil {
		msg.printf("datex2convert: report: %v\n", err)
		return exitUsage
	}
	if failure != nil {
		msg.printf("datex2convert: %v\n", failure)
		return exitFailed
	}
	if err := writeOutput(o.out, data, stdout); err != nil {
		msg.printf("datex2convert: %v\n", err)
		return exitUsage
	}
	return exitOK
}

// decompressed returns a reader of the content of r: unpacked if r starts with the gzip magic
// bytes 1f 8b, as it is otherwise. An XML document cannot start with these bytes, so the check
// does not depend on a file name. Several gzip members one after the other are read as one. A
// read error of a compressed input names the input, as the importer names it only when it reads
// several.
func decompressed(name string, r io.Reader) (io.Reader, error) {
	br := bufio.NewReader(r)
	magic, err := br.Peek(2)
	if err != nil || magic[0] != 0x1f || magic[1] != 0x8b {
		return br, nil // also a short or empty input: the decoder reports it
	}
	zr, err := gzip.NewReader(br)
	if err != nil {
		return nil, fmt.Errorf("gzip: %w", err)
	}
	return gzipInput{name: name, r: zr}, nil
}

// gzipInput reads a compressed input and names it in read errors.
type gzipInput struct {
	name string
	r    io.Reader
}

func (g gzipInput) Read(p []byte) (int, error) {
	n, err := g.r.Read(p)
	if err != nil && !errors.Is(err, io.EOF) {
		err = fmt.Errorf("%s: gzip: %w", g.name, err)
	}
	return n, err
}

// gzipBytes compresses b with gzip at the highest level. The gzip header carries no name and no
// time, so the same output always compresses to the same bytes.
func gzipBytes(b []byte) ([]byte, error) {
	var z bytes.Buffer
	w, err := gzip.NewWriterLevel(&z, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(b); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return z.Bytes(), nil
}

func writeOutput(path string, b []byte, stdout io.Writer) error {
	if path == "" {
		_, err := stdout.Write(b)
		return err
	}
	return os.WriteFile(path, b, 0o644) // #nosec G306 -- an output document, not a secret
}

func writeReport(o options, rep *diag.Report, stderr io.Writer) error {
	if o.report != "" {
		b, err := json.MarshalIndent(rep, "", "  ")
		if err != nil {
			return err
		}
		return os.WriteFile(o.report, append(b, '\n'), 0o644) // #nosec G306 -- a report, not a secret
	}
	counts := map[diag.Severity]int{}
	for _, i := range rep.Issues {
		counts[i.Severity]++
		if i.Severity == diag.Info && !o.verbose {
			continue
		}
		if _, err := fmt.Fprintln(stderr, i.String()); err != nil {
			return err
		}
	}
	dropped := append([]diag.Dropped(nil), rep.Dropped...)
	sort.SliceStable(dropped, func(i, j int) bool { return dropped[i].SituationID < dropped[j].SituationID })
	for _, d := range dropped {
		what := "situation " + d.SituationID
		if d.RecordID != "" {
			what = "record " + d.RecordID
		}
		if d.Source != "" {
			what = d.Source + " " + what
		}
		if _, err := fmt.Fprintf(stderr, "dropped %s: %s\n", what, d.Reason); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(stderr, "%d errors, %d warnings, %d infos\n", counts[diag.Error], counts[diag.Warning], counts[diag.Info])
	return err
}
