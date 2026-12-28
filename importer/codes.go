package importer

import "github.com/Graphmasters/datex2-rtti-profiles/diag"

// Issue codes of the importer. Codes of the decoder ("decode.*"), the converter ("convert.*")
// and the profile check of the output ("profile.*") come from the packages that report them.
// The conformance check of the input against the configured profile reports the codes of
// datex2v2/profile with "input." in place of "profile." (e.g. "input.member-not-allowed").
const (
	CodeConfig        diag.Code = "import.config"            // the document contradicts the configuration
	CodeCRS           diag.Code = "coords.crs"               // a coordinate reference system that is not accepted
	CodeCoordinates   diag.Code = "coords.invalid"           // coordinates that cannot be read or are out of range
	CodeAxisOrder     diag.Code = "coords.axis-order"        // latitude and longitude look swapped
	CodeVertexRepeat  diag.Code = "coords.repeated-vertex"   // line vertices equal to the vertex before them, dropped
	CodeLaneSymbol    diag.Code = "lanes.unknown-symbol"     // a symbol the MDM lane code does not define
	CodeLanes         diag.Code = "lanes.invalid"            // a lane code that cannot be decoded
	CodeLaneCode      diag.Code = "lanes.decoded"            // a lane code decoded and kept in an extension
	CodeActionPlan    diag.Code = "mdm.action-plan"          // a plain OperatorAction without a known action plan code
	CodeSummary       diag.Code = "mdm.overall-situation"    // how the overall situation became the summary
	CodeLimit         diag.Code = "mdm.vehicle-limit"        // a vehicle limit that yields no derived record
	CodeDerived       diag.Code = "derived.record"           // a record derived from another one
	CodeEnded         diag.Code = "record.ended"             // a record ended or cancelled by its life cycle
	CodeNoGeometry    diag.Code = "location.no-geometry"     // a location without coordinates
	CodeOpenLR        diag.Code = "location.openlr"          // an OpenLR value v3.7 does not allow
	CodeFlagApplied   diag.Code = "flag.applied"             // a flag changed a value
	CodeOperatorTyped diag.Code = "operator-action.fallback" // a plain OperatorAction typed by the fallback flag
	CodeOperatorOther diag.Code = "operator-action.other"    // an empty plain OperatorAction of the traffic messages profile
	CodeDuplicateID   diag.Code = "ids.duplicate"            // a situation or record id that is used twice
	CodeMerge         diag.Code = "merge.publication"        // publication headers of several inputs that differ
	CodeRerouting     diag.Code = "rerouting.location"       // how the location of a rerouting record and its alternative route were placed
	CodeRoutes        diag.Code = "routes.allocation"        // route shares that do not add up or cannot be expressed
	CodeLanguage      diag.Code = "text.language"            // a language code written in lower case
	CodeVehicleType   diag.Code = "vehicles.any-type"        // vehicle characteristics without a type, given the type anyVehicle
	CodeCarParks      diag.Code = "record.car-parks"         // a car park record v3.7 cannot express
	CodePeriod        diag.Code = "validity.period"          // how a recurring period was converted
)
