// Package profile checks decoded DATEX II v2.3 documents against the profile their publisher
// follows: the vanilla v2.3 model, the German roadworks profile "MDM Datenmodell für Baustellen"
// 04-00-00 or the German traffic messages profile "MDM Datenmodell Verkehrsmeldungen" 01-00-00.
// The datex2v2 decoder accepts the union of all of them; Check reports
// what a document uses outside its profile: classes, members, cardinalities and enumeration
// literals.
package profile

import (
	"fmt"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

//go:generate go run ../../internal/gen -model ../../schemas/v2.3 -v2 DATEXIISchema_2_2_3_with_definitions.xsd -v2profile DATEXIISchema_2_2_3_with_definitions.xsd -name datex2-v2.3 -var vanilla -pkg profile -out vanilla_gen.go
//go:generate go run ../../internal/gen -model ../../schemas/v2.3 -v2 DATEXIISchema_2_2_3_with_definitions.xsd -v2profile MDM_Datenmodell_Baustellen_04-00-00.xsd -name mdm-baustellen-04-00-00 -var mdm -pkg profile -out mdm_gen.go
//go:generate go run ../../internal/gen -model ../../schemas/v2.3 -v2 DATEXIISchema_2_2_3_with_definitions.xsd -v2profile MDM-Profile_TrafficMessages.xsd -name mdm-verkehrsmeldungen-01-00-00 -var trafficMessages -pkg profile -out traffic_messages_gen.go

// Names of the profiles.
const (
	// V23 is the vanilla DATEX II v2.3 model (DATEXIISchema_2_2_3).
	V23 = "datex2-v2.3"
	// MDM is "MDM Datenmodell für Baustellen" 04-00-00.
	MDM = "mdm-baustellen-04-00-00"
	// TrafficMessages is "MDM Datenmodell Verkehrsmeldungen" 01-00-00 (schema
	// MDM-Profile_TrafficMessages.xsd).
	TrafficMessages = "mdm-verkehrsmeldungen-01-00-00"
)

var profiles = map[string]*d2rt.Profile{V23: vanilla, MDM: mdm, TrafficMessages: trafficMessages}

// Names returns the names of the profiles.
func Names() []string { return []string{V23, MDM, TrafficMessages} }

// Check reports, as errors, every part of doc that the named profile does not allow.
func Check(doc *datex2v2.D2LogicalModel, name string) ([]diag.Issue, error) {
	p, ok := profiles[name]
	if !ok {
		return nil, fmt.Errorf("profile: unknown profile %q", name)
	}
	return d2rt.RegistryOf(doc).CheckProfile(doc, p), nil
}
