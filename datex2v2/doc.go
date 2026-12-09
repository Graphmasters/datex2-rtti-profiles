// Package datex2v2 decodes DATEX II v2.3 documents: the vanilla v2.3 model and the typed
// extensions of the German profiles (MDM Datenmodell für Baustellen 04-00-00, MDM Datenmodell
// Verkehrsmeldungen 01-00-00, BaustellenInfo digital 04-03-00, StrategicRouting 01-00-00).
//
// The types are generated from the schemas in schemas/v2.3 as one union: every class and member
// of the vanilla model, plus the classes and members the profiles add. Where a profile gives an
// extension slot a type, the slot has that type; content of other extensions is kept in the Any
// fields. Which profile a document follows is not decided by this package: the importer takes
// it from the feed configuration.
//
// The package only decodes. Use the importer to convert v2.3 into DATEX II v3.7 (datex2v3).
//
// Conventions as in datex2v3: type names are the DATEX II class names, a class with subclasses
// has an interface <Class>G and an Unknown<Class> fallback, optional values are pointers,
// repeated values are slices. An indexed helper class whose name clashes with a class (v2.3:
// _GroupOfParkingSpaces) is named <Class>Indexed.
package datex2v2

//go:generate go run ../internal/gen -v2 DATEXIISchema_2_2_3_with_definitions.xsd -model ../schemas/v2.3 -out model_gen.go -pkg datex2v2

// SchemaVersion is the DATEX II schema version of this package.
const SchemaVersion = "2.3"
