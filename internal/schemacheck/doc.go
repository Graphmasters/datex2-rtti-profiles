// Package schemacheck holds tests that validate the hand-written DATEX II v3.7 examples in
// testdata/v3.7 against the committed schemas: the XML files with xmllint against the profile
// and the full-model XML Schema, the JSON files with a JSON Schema validator against the profile
// and the full-model JSON Schema. It also validates the XML that rtti.Restrict writes against the
// profile with xmllint, so that restricted output stays valid.
package schemacheck
