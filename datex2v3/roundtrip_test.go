package datex2v3

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/Graphmasters/datex2-rtti-profiles/diag"
)

func examples(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("../testdata/v3.7/*.xml")
	if err != nil || len(files) == 0 {
		t.Fatalf("no examples: %v", err)
	}
	for i, f := range files {
		files[i] = strings.TrimSuffix(f, ".xml")
	}
	return files
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path) // #nosec G304 -- test data
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func noIssues(t *testing.T, what string, issues []diag.Issue) {
	t.Helper()
	for _, i := range issues {
		t.Errorf("%s: %s", what, i)
	}
}

// canonicalXML lists the elements, attributes and non-blank text of a document with namespace
// URIs instead of prefixes, so documents that differ only in prefixes, attribute order,
// whitespace and comments compare equal.
func canonicalXML(t *testing.T, doc []byte) []string {
	t.Helper()
	d := xml.NewDecoder(bytes.NewReader(doc))
	var out []string
	var scopes []map[string]string
	resolve := func(qn string) string {
		p, local, ok := strings.Cut(qn, ":")
		if !ok {
			return qn
		}
		for i := len(scopes) - 1; i >= 0; i-- {
			if u, ok := scopes[i][p]; ok {
				return "{" + u + "}" + local
			}
		}
		return qn
	}
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			return out
		}
		if err != nil {
			t.Fatal(err)
		}
		switch tk := tok.(type) {
		case xml.StartElement:
			scope := map[string]string{}
			var attrs []string
			for _, a := range tk.Attr {
				if a.Name.Space == "xmlns" {
					scope[a.Name.Local] = a.Value
				}
			}
			scopes = append(scopes, scope)
			for _, a := range tk.Attr {
				if a.Name.Space == "xmlns" {
					continue
				}
				v := a.Value
				if a.Name.Local == "type" || a.Name.Local == "targetClass" {
					v = resolve(v)
				}
				attrs = append(attrs, fmt.Sprintf("@{%s}%s=%s", a.Name.Space, a.Name.Local, v))
			}
			sort.Strings(attrs)
			out = append(out, fmt.Sprintf("<{%s}%s %s", tk.Name.Space, tk.Name.Local, strings.Join(attrs, " ")))
		case xml.EndElement:
			scopes = scopes[:len(scopes)-1]
			out = append(out, ">")
		case xml.CharData:
			if s := strings.TrimSpace(string(tk)); s != "" {
				out = append(out, "text "+s)
			}
		}
	}
}

func sameXML(t *testing.T, what string, got, want []byte) {
	t.Helper()
	g, w := canonicalXML(t, got), canonicalXML(t, want)
	for i := 0; i < len(g) && i < len(w); i++ {
		if g[i] != w[i] {
			t.Errorf("%s: XML differs at item %d:\n got  %s\n want %s\n%s", what, i, g[i], w[i], got)
			return
		}
	}
	if len(g) != len(w) {
		t.Errorf("%s: XML has %d items, want %d\n%s", what, len(g), len(w), got)
	}
}

func sameJSON(t *testing.T, what string, got, want []byte) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal(got, &g); err != nil {
		t.Fatalf("%s: %v\n%s", what, err, got)
	}
	if err := json.Unmarshal(want, &w); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("%s: JSON differs\n got: %s\nwant: %s", what, got, want)
	}
}

func TestRoundTrips(t *testing.T) {
	for _, base := range examples(t) {
		t.Run(filepath.Base(base), func(t *testing.T) {
			xmlIn, jsonIn := read(t, base+".xml"), read(t, base+".json")

			fromXML, issues, err := DecodeXML(bytes.NewReader(xmlIn))
			if err != nil {
				t.Fatal(err)
			}
			noIssues(t, "decode XML", issues)
			fromJSON, issues, err := DecodeJSON(bytes.NewReader(jsonIn))
			if err != nil {
				t.Fatal(err)
			}
			noIssues(t, "decode JSON", issues)

			for name, p := range map[string]*Payload{"from XML": fromXML, "from JSON": fromJSON} {
				var xb, jb bytes.Buffer
				issues, err := EncodeXML(&xb, p)
				if err != nil {
					t.Fatal(err)
				}
				noIssues(t, name+" encode XML", issues)
				sameXML(t, name+" → XML", xb.Bytes(), xmlIn)
				issues, err = EncodeJSON(&jb, p)
				if err != nil {
					t.Fatal(err)
				}
				noIssues(t, name+" encode JSON", issues)
				sameJSON(t, name+" → JSON", jb.Bytes(), jsonIn)
			}
		})
	}
}
