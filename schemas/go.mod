// The DATEX II schemas with the code generator and the schema tests, in a module of its own: a program
// that uses the main module needs none of them, nor the dependencies of the tests.
module github.com/Graphmasters/datex2-rtti-profiles/schemas

go 1.26.12

require (
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3
	golang.org/x/mod v0.40.0
)

require (
	github.com/Graphmasters/datex2-rtti-profiles v0.0.0-00010101000000-000000000000
	golang.org/x/text v0.41.0 // indirect
)

replace github.com/Graphmasters/datex2-rtti-profiles => ..
