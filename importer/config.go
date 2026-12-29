package importer

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Format is the format of the input.
type Format string

// Formats.
const (
	// FormatV2XML is a DATEX II v2 XML document (root element d2LogicalModel), of any profile.
	FormatV2XML Format = "datex2-v2-xml"
)

// Profile is the profile the input follows. The importer applies the rules of the configured
// profile; it never guesses the profile from the content.
type Profile string

// Profiles.
const (
	// ProfileV23 is the vanilla DATEX II v2.3 model: only the shared core rules apply.
	ProfileV23 Profile = "datex2-v2.3"
	// ProfileMDM is the German roadworks profile "MDM Datenmodell für Baustellen" 04-00-00.
	ProfileMDM Profile = "mdm-baustellen-04-00-00"
	// ProfileTrafficMessages is the German traffic messages profile "MDM Datenmodell
	// Verkehrsmeldungen" 01-00-00 (schema MDM-Profile_TrafficMessages.xsd).
	ProfileTrafficMessages Profile = "mdm-verkehrsmeldungen-01-00-00"
	// ProfileBID is the German roadworks profile "BaustellenInfo digital" 04-03-00 (schema
	// BaustellenInfoDigitalRoadworksProfile_04-03-00.xsd).
	ProfileBID Profile = "bid-roadworks-04-03-00"
	// ProfileStrategicRouting is the German profile "StrategicRouting" 01-00-00: alternative
	// routes with route shares per vehicle class (schema StrategicRouting.xsd).
	ProfileStrategicRouting Profile = "strategic-routing-01-00-00"
)

// Profiles returns the supported profiles.
func Profiles() []Profile {
	return []Profile{ProfileV23, ProfileMDM, ProfileTrafficMessages, ProfileBID, ProfileStrategicRouting}
}

// declaration is the extensionName and extensionVersion a document of a profile declares on its
// root element.
type declaration struct {
	names   []string // the schema's default first; others are accepted spellings
	version string
}

// declaredExtension holds the declarations of the national profiles, as their schemas give them.
// The schema of BaustellenInfo digital spells its name "Raodworks"; the corrected spelling is
// accepted too.
var declaredExtension = map[Profile]declaration{
	ProfileMDM:              {[]string{"Baustellen"}, "04-00-00"},
	ProfileTrafficMessages:  {[]string{"MDM_Verkehrsmeldungen"}, "01-00-00"},
	ProfileBID:              {[]string{"BaustellenInfo digital Raodworks", "BaustellenInfo digital Roadworks"}, "04-03-00"},
	ProfileStrategicRouting: {[]string{"StrategicRouting"}, "01-00-00"},
}

// german reports whether a profile is one of the German national profiles, whose coordinates lie
// in and around Germany.
func german(p Profile) bool { return p != ProfileV23 }

// mdmFamily reports whether a profile is the MDM roadworks profile or BaustellenInfo digital,
// which shares its typed extensions.
func mdmFamily(p Profile) bool { return p == ProfileMDM || p == ProfileBID }

// iso19148Family reports whether a profile carries ISO 19148 linear referencing in the extensions
// extendedLinear and extendedPoint: the traffic messages profile and StrategicRouting.
func iso19148Family(p Profile) bool {
	return p == ProfileTrafficMessages || p == ProfileStrategicRouting
}

// ErrorPolicy says what an unwaived error does.
type ErrorPolicy string

// Error policies.
const (
	// OnErrorFail makes the import fail (the default).
	OnErrorFail ErrorPolicy = "fail"
	// OnErrorDropSituation leaves out every situation with an error and keeps the others.
	OnErrorDropSituation ErrorPolicy = "drop-situation"
	// OnErrorDropRecord leaves out every record with an error, with the records derived from it, and
	// keeps the others. An error of the situation itself leaves out the situation.
	OnErrorDropRecord ErrorPolicy = "drop-record"
)

// Config configures an import, typically one per feed. It is meant to be embedded as JSON in a
// feed configuration:
//
//	{"format": "datex2-v2-xml", "profile": "mdm-baustellen-04-00-00",
//	 "flags": {"source-crs": "EPSG:25832"}, "on-error": "fail"}
type Config struct {
	Format  Format                     `json:"format,omitempty"` // default datex2-v2-xml
	Profile Profile                    `json:"profile"`
	Flags   map[string]json.RawMessage `json:"flags,omitempty"`
	OnError ErrorPolicy                `json:"on-error,omitempty"` // default fail
}

// ParseConfig reads a configuration from JSON; unknown fields are an error.
func ParseConfig(data []byte) (Config, error) {
	var c Config
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&c); err != nil {
		return Config{}, fmt.Errorf("importer: config: %w", err)
	}
	return c, nil
}

// normalize fills defaults and checks the fixed fields.
func (c Config) normalize() (Config, error) {
	if c.Format == "" {
		c.Format = FormatV2XML
	}
	if c.Format != FormatV2XML {
		return c, fmt.Errorf("importer: unsupported format %q", c.Format)
	}
	known := false
	for _, p := range Profiles() {
		known = known || p == c.Profile
	}
	if !known {
		return c, fmt.Errorf("importer: unknown profile %q", c.Profile)
	}
	switch c.OnError {
	case "":
		c.OnError = OnErrorFail
	case OnErrorFail, OnErrorDropSituation, OnErrorDropRecord:
	default:
		return c, fmt.Errorf("importer: unknown on-error policy %q", c.OnError)
	}
	return c, nil
}
