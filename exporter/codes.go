package exporter

import "github.com/Graphmasters/datex2-rtti-profiles/diag"

// Issue codes of the exporter. The mapper reports what v2 cannot carry with the codes "convert.*",
// the restriction to the output profile with "profile.*".
const (
	CodeScope       diag.Code = "export.scope"           // a record that is neither roadworks nor a closure, left out
	CodeFolded      diag.Code = "export.folded"          // a record written into the record it was derived from
	CodeActionPlan  diag.Code = "export.action-plan"     // an action plan code chosen by the exporter
	CodeType        diag.Code = "export.type"            // a type the profile does not have, written as another one
	CodeVehicles    diag.Code = "export.vehicles"        // a measure for some vehicles or traffic only
	CodeLanes       diag.Code = "export.lanes"           // how the lane code was found or built
	CodeLimit       diag.Code = "export.limit"           // a width or limit that the profile expresses differently
	CodeVersion     diag.Code = "export.version"         // the version given to a situation
	CodeRoad        diag.Code = "export.road"            // road information the profile has no place for
	CodeCoordinates diag.Code = "export.coordinates"     // a line that cannot be read or was transformed
	CodeNoPosition  diag.Code = "export.no-position"     // a record left without any position
	CodeConfidence  diag.Code = "export.confidentiality" // a situation without confidentiality
	CodeReference   diag.Code = "export.reference"       // a reference to a record or situation that cannot be kept
	CodePeriod      diag.Code = "export.period"          // a validity period v2 cannot express
	CodeEmpty       diag.Code = "export.empty"           // a situation left without records
)
