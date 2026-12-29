package datex2v2

import (
	"io"
	"reflect"

	"github.com/Graphmasters/datex2-rtti-profiles/diag"
)

type document struct {
	Model *D2LogicalModel `d2:"d2:d2LogicalModel,req"`
}

func init() {
	registry.Bind(reflect.TypeOf(document{}))
	registry.Bind(reflect.TypeOf(D2LogicalModel{}))
}

// DecodeXML reads a DATEX II v2 document (the d2LogicalModel element). Problems in the input
// (unknown or misplaced elements, bad values, unknown classes) are returned as issues; err is set
// only when the input is not well-formed XML or has no d2LogicalModel element.
func DecodeXML(r io.Reader) (*D2LogicalModel, []diag.Issue, error) {
	var d document
	issues, err := registry.DecodeXML(r, &d)
	if err != nil {
		return nil, issues, err
	}
	return d.Model, issues, nil
}

// EncodeXML writes doc as a DATEX II v2 XML document. The issues list content that exists only in
// JSON form and was dropped.
func EncodeXML(w io.Writer, doc *D2LogicalModel) ([]diag.Issue, error) {
	return registry.EncodeXML(w, &document{Model: doc})
}
