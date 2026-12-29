package mdm

import (
	"bytes"
	"encoding/json"
	"encoding/xml"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
)

// The lane code of a record travels through DATEX II v3.7 in the extension slot of its impact,
// _impactExtension: in XML as the element laneStatusCoded of the namespace LaneCodeNamespace, in
// JSON as the property LaneCodeProperty. v3.7 has no member for it, and the code says more than the
// lanes v3.7 can name (the opposite direction, narrowed lanes, the separation).
const (
	LaneCodeNamespace = "https://graphmasters.github.io/datex2-rtti-profiles/extension/mdm/1"
	LaneCodeElement   = "laneStatusCoded"
	LaneCodeProperty  = "mdmLaneStatusCoded"
)

type laneCodeXML struct {
	XMLName xml.Name
	Code    string `xml:",chardata"`
}

// LaneCodeExtension returns an impact extension that holds a lane code, in both forms.
func LaneCodeExtension(code string) *datex2v3.Extension {
	name := xml.Name{Space: LaneCodeNamespace, Local: LaneCodeElement}
	x, err := xml.Marshal(laneCodeXML{XMLName: name, Code: code})
	if err != nil {
		panic(err) // a string in an element can always be written
	}
	j, err := json.Marshal(code)
	if err != nil {
		panic(err) // a string can always be written
	}
	return &datex2v3.Extension{
		Any:     []datex2v3.RawElement{{Name: name, XML: x}},
		AnyJSON: map[string]json.RawMessage{LaneCodeProperty: j},
	}
}

// LaneCodeOf returns the lane code in an impact extension, whichever form it has. others reports
// whether the extension holds anything else.
func LaneCodeOf(e *datex2v3.Extension) (code string, others bool) {
	if e == nil {
		return "", false
	}
	for _, r := range e.Any {
		var x laneCodeXML
		if r.Name.Space != LaneCodeNamespace || r.Name.Local != LaneCodeElement || code != "" || xml.NewDecoder(bytes.NewReader(r.XML)).Decode(&x) != nil {
			others = true
			continue
		}
		code = x.Code
	}
	for k, v := range e.AnyJSON {
		var s string
		if k != LaneCodeProperty || json.Unmarshal(v, &s) != nil {
			others = true
			continue
		}
		if code == "" {
			code = s
		}
	}
	return code, others
}
