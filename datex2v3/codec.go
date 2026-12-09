package datex2v3

import (
	"io"
	"reflect"

	"github.com/Graphmasters/datex2-rtti-profiles/diag"
)

// Payload is a DATEX II v3 payload: the d2:payload root element, or the "payload" property of a
// JSON document.
type Payload struct {
	Publication PayloadPublicationG `d2:"d2:payload,json=payload,req"`
}

func init() { registry.Bind(reflect.TypeOf(Payload{})) }

// DecodeXML reads a DATEX II v3.7 XML payload. Problems in the input (unknown or misplaced
// elements, bad values, unknown classes) are returned as issues; err is set only when the input
// is not well-formed XML or has no payload element.
func DecodeXML(r io.Reader) (*Payload, []diag.Issue, error) {
	p := &Payload{}
	issues, err := registry.DecodeXML(r, p)
	if err != nil {
		return nil, issues, err
	}
	return p, issues, nil
}

// EncodeXML writes p as a DATEX II v3.7 XML document. The issues list content that exists only
// in JSON form and was dropped.
func EncodeXML(w io.Writer, p *Payload) ([]diag.Issue, error) {
	return registry.EncodeXML(w, p)
}

// DecodeJSON reads a DATEX II v3.7 JSON payload ({"payload": {...}}).
func DecodeJSON(r io.Reader) (*Payload, []diag.Issue, error) {
	p := &Payload{}
	issues, err := registry.DecodeJSON(r, p)
	if err != nil {
		return nil, issues, err
	}
	return p, issues, nil
}

// EncodeJSON writes p as a DATEX II v3.7 JSON document. The issues list content that exists only
// in XML form and was dropped.
func EncodeJSON(w io.Writer, p *Payload) ([]diag.Issue, error) {
	return registry.EncodeJSON(w, p)
}
