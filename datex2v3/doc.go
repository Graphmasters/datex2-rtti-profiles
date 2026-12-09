// Package datex2v3 is the DATEX II v3.7 data model for situation publications, with XML and JSON
// codecs.
//
// The types are generated from the whole DATEX II v3.7 model, as exported by the DATEX II webtool
// (schemas/v3.7-model), for the namespaces common (com), commonExtension (comx), situation (sit),
// locationReferencing (loc), locationExtension (locx) and reroutingManagementEnhanced (rer).
// Elements of other namespaces are kept as RawValue or in the Any fields of extension slots.
//
// Conventions:
//
//   - Type names are the DATEX II class names. A name that more than one namespace of the model
//     uses gets the namespace prefix (RerVehicleCondition).
//   - A class with subclasses has an interface <Class>G, implemented by the class and all its
//     subclasses through the method <Class>Base. Fields of such a type hold a pointer to the
//     concrete class. Subclasses this package does not know decode into Unknown<Class>.
//   - Optional values are pointers, repeated values slices. Enumerations use Ext, whose zero
//     value means "absent".
//   - Each inheritance level has its own extension slot (SituationRecordExtension, ...).
//
// DecodeXML, EncodeXML, DecodeJSON and EncodeJSON read and write whole payloads. XML is written
// with the fixed prefixes d2, com, comx, sit, loc, locx, rer and xsi; JSON follows the DATEX II
// JSON encoding (wrapper objects for polymorphic properties, "value" objects for enumerations).
package datex2v3

//go:generate go run ../internal/gen -model ../schemas/v3.7-model -out model_gen.go

// SchemaVersion is the DATEX II schema version of this package.
const SchemaVersion = "3.7"
