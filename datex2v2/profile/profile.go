// Package profile checks decoded DATEX II v2 documents against the profile their publisher
// follows: the vanilla v2.3 model or one of the German profiles: "MDM Datenmodell für Baustellen"
// 04-00-00 (based on v2.3), "MDM Datenmodell Verkehrsmeldungen" 01-00-00 (v2.1), "BaustellenInfo
// digital" 04-03-00 (v2.3) and "StrategicRouting" 01-00-00 (v2.0). The datex2v2 decoder, generated
// from the v2.3 model, accepts the union of all of them; Check reports what a document uses outside
// its profile: classes, members, cardinalities and enumeration literals.
package profile

import (
	"fmt"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

//go:generate go run ../../internal/gen -model ../../schemas/v2 -v2 DATEXIISchema_2_2_3_with_definitions.xsd -v2profile DATEXIISchema_2_2_3_with_definitions.xsd -name datex2-v2.3 -var vanilla -pkg profile -out vanilla_gen.go
//go:generate go run ../../internal/gen -model ../../schemas/v2 -v2 DATEXIISchema_2_2_3_with_definitions.xsd -v2profile MDM_Datenmodell_Baustellen_04-00-00.xsd -name mdm-baustellen-04-00-00 -var mdm -pkg profile -out mdm_gen.go
//go:generate go run ../../internal/gen -model ../../schemas/v2 -v2 DATEXIISchema_2_2_3_with_definitions.xsd -v2profile MDM-Profile_TrafficMessages.xsd -name mdm-verkehrsmeldungen-01-00-00 -var trafficMessages -pkg profile -out traffic_messages_gen.go
//go:generate go run ../../internal/gen -model ../../schemas/v2 -v2 DATEXIISchema_2_2_3_with_definitions.xsd -v2profile BaustellenInfoDigitalRoadworksProfile_04-03-00.xsd -name bid-roadworks-04-03-00 -var bid -pkg profile -out bid_gen.go
//go:generate go run ../../internal/gen -model ../../schemas/v2 -v2 DATEXIISchema_2_2_3_with_definitions.xsd -v2profile StrategicRouting.xsd -name strategic-routing-01-00-00 -var strategicRouting -pkg profile -out strategic_routing_gen.go

// Names of the profiles.
const (
	// V23 is the vanilla DATEX II v2.3 model (DATEXIISchema_2_2_3).
	V23 = "datex2-v2.3"
	// MDM is "MDM Datenmodell für Baustellen" 04-00-00.
	MDM = "mdm-baustellen-04-00-00"
	// TrafficMessages is "MDM Datenmodell Verkehrsmeldungen" 01-00-00 (schema
	// MDM-Profile_TrafficMessages.xsd).
	TrafficMessages = "mdm-verkehrsmeldungen-01-00-00"
	// BID is "BaustellenInfo digital" 04-03-00 (schema
	// BaustellenInfoDigitalRoadworksProfile_04-03-00.xsd).
	BID = "bid-roadworks-04-03-00"
	// StrategicRouting is "StrategicRouting" 01-00-00 (schema StrategicRouting.xsd).
	StrategicRouting = "strategic-routing-01-00-00"
)

var profiles = map[string]*d2rt.Profile{
	V23: vanilla, MDM: mdm, TrafficMessages: trafficMessages, BID: bid, StrategicRouting: strategicRouting,
}

// Names returns the names of the profiles.
func Names() []string { return []string{V23, MDM, TrafficMessages, BID, StrategicRouting} }

// BaseVersion returns the DATEX II version the named profile is based on, as its schema states it:
// "2.0", "2.1" or "2.3". Documents do not carry it: every v2 version has the same namespace and
// modelBaseVersion "2".
func BaseVersion(name string) (string, error) {
	p, ok := profiles[name]
	if !ok {
		return "", fmt.Errorf("profile: unknown profile %q", name)
	}
	return p.BaseVersion, nil
}

// Check reports, as errors, every part of doc that the named profile does not allow.
func Check(doc *datex2v2.D2LogicalModel, name string) ([]diag.Issue, error) {
	p, ok := profiles[name]
	if !ok {
		return nil, fmt.Errorf("profile: unknown profile %q", name)
	}
	return d2rt.RegistryOf(doc).CheckProfile(doc, p), nil
}

// Restrict changes doc in place so that it conforms to the named profile and returns what it
// removed, as warnings: classes, members and values outside the profile, and then every element
// that lacks content the profile requires, up to the record or situation around it
// (profile.dropped-record, profile.dropped-situation). If the document itself cannot be made to
// conform, an error is among the issues.
func Restrict(doc *datex2v2.D2LogicalModel, name string) ([]diag.Issue, error) {
	p, ok := profiles[name]
	if !ok {
		return nil, fmt.Errorf("profile: unknown profile %q", name)
	}
	return d2rt.RegistryOf(doc).RestrictProfile(doc, p), nil
}
