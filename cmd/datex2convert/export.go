package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/exporter"
)

// runExport converts one v3.7 document into the v2 profile of -export.
func runExport(o options, stdin io.Reader, stdout, stderr io.Writer) int {
	msg := &console{w: stderr}
	ex, err := exporter.New(exporter.Config{
		Profile: exporter.Profile(o.export), OnError: exporter.ErrorPolicy(o.onError),
		Confidentiality: datex2v2.ConfidentialityValueEnum(o.confidentiality),
	})
	if err != nil {
		msg.printf("datex2convert: %v\n", err)
		return exitUsage
	}
	name, in := o.inputs[0], stdin
	if name == "-" {
		name = "stdin"
	} else {
		f, openErr := os.Open(name) // #nosec G304 -- a file the user names
		if openErr != nil {
			msg.printf("datex2convert: %v\n", openErr)
			return exitUsage
		}
		defer func() {
			if cerr := f.Close(); cerr != nil {
				msg.printf("datex2convert: %v\n", cerr)
			}
		}()
		in = f
	}
	payload, issues, err := readV3(name, in)
	if err != nil {
		msg.printf("datex2convert: %s: %v\n", name, err)
		return exitFailed
	}
	doc, rep, failure := ex.Export(payload)
	rep.Issues = append(issues, rep.Issues...)
	if failure == nil && o.onError != string(exporter.OnErrorDropRecord) && o.onError != string(exporter.OnErrorDropSituation) {
		for _, i := range issues {
			if i.Severity == diag.Error {
				failure = errors.New("the input has errors")
				break
			}
		}
	}
	return finish(o, rep, failure, func(w io.Writer) ([]diag.Issue, error) { return datex2v2.EncodeXML(w, doc) }, stdout, stderr)
}

// readV3 reads v3.7 XML or JSON, plain or gzip-compressed. A JSON document starts with a brace, which
// an XML document cannot.
func readV3(name string, in io.Reader) (*datex2v3.Payload, []diag.Issue, error) {
	r, err := decompressed(name, in)
	if err != nil {
		return nil, nil, err
	}
	br := bufio.NewReader(r)
	for {
		b, err := br.ReadByte()
		if err != nil {
			if errors.Is(err, io.EOF) {
				err = errors.New("the input is empty")
			}
			return nil, nil, err
		}
		switch b {
		case ' ', '\t', '\r', '\n', 0xEF, 0xBB, 0xBF: // white space and the UTF-8 byte order mark
			continue
		}
		if err := br.UnreadByte(); err != nil {
			return nil, nil, fmt.Errorf("read: %w", err)
		}
		if b == '{' {
			return datex2v3.DecodeJSON(br)
		}
		return datex2v3.DecodeXML(br)
	}
}
