package d2rt

import (
	"encoding/json"
	"encoding/xml"
)

// RawElement is an XML element kept as written: Name is its resolved name and XML the complete
// element, with the namespace declarations it needs, ready to be written back.
type RawElement struct {
	Name xml.Name
	XML  []byte
}

// RawValue holds the content of an element whose type lies outside the generated namespaces.
// Only the form that was decoded is kept: XML from XML input, JSON from JSON input.
type RawValue struct {
	XML  *RawElement
	JSON json.RawMessage
}

// Unknown is embedded, next to the declared class, in the fallback type of a polymorphic
// interface. It keeps what a decoder could not map to the declared class.
type Unknown struct {
	XSIType  xml.Name                   `d2:",xsitype"`
	JSONKey  string                     `d2:",jsonkey"`
	Rest     []RawElement               `d2:",any"`
	RestJSON map[string]json.RawMessage `d2:",anyjson"`
}
