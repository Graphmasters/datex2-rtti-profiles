package main

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// The XSD reader handles the restricted subset the DATEX II webtool writes: named complex and
// simple types, sequences, complexContent and simpleContent extensions, restrictions with
// enumerations and facets, one anonymous complex type (MultilingualString.values) and xs:any in
// extension types. Anything else is an error, so a schema change cannot be silently misread.

type xsdSchema struct {
	TargetNamespace string           `xml:"targetNamespace,attr"`
	Version         string           `xml:"version,attr"` // the DATEX II version, e.g. 2.3
	Attrs           []xml.Attr       `xml:",any,attr"`
	ComplexTypes    []xsdComplexType `xml:"complexType"`
	SimpleTypes     []xsdSimpleType  `xml:"simpleType"`
	Elements        []xsdElement     `xml:"element"`
	Imports         []struct{}       `xml:"import"`
	Unknown         []xsdAny         `xml:",any"`
}

type xsdAny struct {
	XMLName xml.Name
}

type xsdComplexType struct {
	Name           string         `xml:"name,attr"`
	Abstract       bool           `xml:"abstract,attr"`
	Doc            string         `xml:"annotation>documentation"`
	Sequence       *xsdSequence   `xml:"sequence"`
	Attributes     []xsdAttribute `xml:"attribute"`
	ComplexContent *xsdContent    `xml:"complexContent"`
	SimpleContent  *xsdContent    `xml:"simpleContent"`
	Unknown        []xsdAny       `xml:",any"`
}

type xsdContent struct {
	Extension *xsdExtension `xml:"extension"`
	Unknown   []xsdAny      `xml:",any"`
}

type xsdExtension struct {
	Base       string         `xml:"base,attr"`
	Sequence   *xsdSequence   `xml:"sequence"`
	Attributes []xsdAttribute `xml:"attribute"`
	Unknown    []xsdAny       `xml:",any"`
}

type xsdSequence struct {
	Elements []xsdElement `xml:"element"`
	Any      []struct{}   `xml:"any"`
	Unknown  []xsdAny     `xml:",any"`
}

type xsdElement struct {
	Name        string          `xml:"name,attr"`
	Type        string          `xml:"type,attr"`
	MinOccurs   string          `xml:"minOccurs,attr"`
	MaxOccurs   string          `xml:"maxOccurs,attr"`
	Doc         string          `xml:"annotation>documentation"`
	ComplexType *xsdComplexType `xml:"complexType"`
	Unique      []struct{}      `xml:"unique"`
}

type xsdAttribute struct {
	Name  string `xml:"name,attr"`
	Type  string `xml:"type,attr"`
	Use   string `xml:"use,attr"`
	Fixed string `xml:"fixed,attr"`
	Doc   string `xml:"annotation>documentation"`
}

type xsdSimpleType struct {
	Name        string `xml:"name,attr"`
	Doc         string `xml:"annotation>documentation"`
	Restriction *struct {
		Base         string `xml:"base,attr"`
		Enumerations []struct {
			Value string `xml:"value,attr"`
			Doc   string `xml:"annotation>documentation"`
		} `xml:"enumeration"`
		MaxLength *struct {
			Value string `xml:"value,attr"`
		} `xml:"maxLength"`
		MinInclusive *struct {
			Value string `xml:"value,attr"`
		} `xml:"minInclusive"`
		MaxInclusive *struct {
			Value string `xml:"value,attr"`
		} `xml:"maxInclusive"`
		Pattern *struct {
			Value string `xml:"value,attr"`
		} `xml:"pattern"`
	} `xml:"restriction"`
	Unknown []xsdAny `xml:",any"`
}

// qname is a namespace-qualified XSD name, e.g. {sit, SituationRecord}; Prefix is the prefix the
// webtool uses for the namespace in every file.
type qname struct {
	Prefix, Local string
}

func (q qname) String() string { return q.Prefix + ":" + q.Local }

type xsdFile struct {
	Path      string
	Prefix    string            // prefix of the target namespace
	Namespace string            // target namespace URI
	Prefixes  map[string]string // prefix -> URI
	Schema    xsdSchema
}

func readXSDs(dir string) ([]*xsdFile, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.xsd"))
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	var files []*xsdFile
	for _, p := range paths {
		data, err := os.ReadFile(p) // #nosec G304 -- generator input
		if err != nil {
			return nil, err
		}
		f := &xsdFile{Path: p, Prefixes: map[string]string{}}
		if err := xml.Unmarshal(data, &f.Schema); err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		f.Namespace = f.Schema.TargetNamespace
		for _, a := range f.Schema.Attrs {
			if a.Name.Space == "xmlns" {
				f.Prefixes[a.Name.Local] = a.Value
				if a.Value == f.Namespace {
					f.Prefix = a.Name.Local
				}
			}
		}
		if f.Prefix == "" {
			return nil, fmt.Errorf("%s: no prefix for the target namespace", p)
		}
		if err := f.checkSubset(); err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		files = append(files, f)
	}
	return files, nil
}

// checkSubset rejects XSD constructs the generator does not understand.
func (f *xsdFile) checkSubset() error {
	bad := func(where string, u []xsdAny) error {
		if len(u) == 0 {
			return nil
		}
		return fmt.Errorf("%s: unsupported XSD construct <%s>", where, u[0].XMLName.Local)
	}
	if err := bad("schema", f.Schema.Unknown); err != nil {
		return err
	}
	var checkCT func(ct *xsdComplexType) error
	checkSeq := func(where string, s *xsdSequence) error {
		if s == nil {
			return nil
		}
		if err := bad(where, s.Unknown); err != nil {
			return err
		}
		for i := range s.Elements {
			if s.Elements[i].ComplexType != nil {
				if err := checkCT(s.Elements[i].ComplexType); err != nil {
					return err
				}
			}
		}
		return nil
	}
	checkCT = func(ct *xsdComplexType) error {
		where := "complexType " + ct.Name
		if err := bad(where, ct.Unknown); err != nil {
			return err
		}
		if err := checkSeq(where, ct.Sequence); err != nil {
			return err
		}
		for _, c := range []*xsdContent{ct.ComplexContent, ct.SimpleContent} {
			if c == nil {
				continue
			}
			if err := bad(where, c.Unknown); err != nil {
				return err
			}
			if c.Extension == nil {
				return fmt.Errorf("%s: content without extension", where)
			}
			if err := bad(where, c.Extension.Unknown); err != nil {
				return err
			}
			if err := checkSeq(where, c.Extension.Sequence); err != nil {
				return err
			}
		}
		return nil
	}
	for i := range f.Schema.ComplexTypes {
		if err := checkCT(&f.Schema.ComplexTypes[i]); err != nil {
			return err
		}
	}
	for _, st := range f.Schema.SimpleTypes {
		if err := bad("simpleType "+st.Name, st.Unknown); err != nil {
			return err
		}
		if st.Restriction == nil {
			return fmt.Errorf("simpleType %s: not a restriction", st.Name)
		}
	}
	return nil
}

// resolve turns "sit:SituationRecord" in this file into a qname with the canonical prefix.
func (f *xsdFile) resolve(ref string, byNS map[string]string) (qname, error) {
	p, local, ok := strings.Cut(ref, ":")
	if !ok {
		return qname{}, fmt.Errorf("unqualified type reference %q", ref)
	}
	uri, ok := f.Prefixes[p]
	if !ok {
		return qname{}, fmt.Errorf("unknown prefix in %q", ref)
	}
	if uri == "http://www.w3.org/2001/XMLSchema" {
		return qname{"xs", local}, nil
	}
	canon, ok := byNS[uri]
	if !ok {
		return qname{}, fmt.Errorf("namespace of %q has no schema file", ref)
	}
	return qname{canon, local}, nil
}

func occurs(s string, def int) (int, error) {
	switch s {
	case "":
		return def, nil
	case "unbounded":
		return -1, nil
	}
	return strconv.Atoi(s)
}

func clean(doc string) string {
	return strings.Join(strings.Fields(doc), " ")
}
