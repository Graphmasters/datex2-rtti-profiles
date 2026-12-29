package exporter

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2/profile"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

// Profile names the DATEX II v2 profile an export writes.
type Profile string

// ProfileMDM is "MDM Datenmodell für Baustellen" 04-00-00.
const ProfileMDM Profile = profile.MDM

// target is one version of a v2 profile the exporter can write. Everything that differs between
// versions is in here: a new version of the profile is a schema for datex2v2/profile and an entry in
// targets. Rules that a version changes are added to its rules function.
type target struct {
	profile          Profile // the table of datex2v2/profile the output is checked against
	extensionName    string  // declared on the d2LogicalModel element
	extensionVersion string
	rules            func(*d2rt.Mapper)
}

var targets = []target{
	{profile: ProfileMDM, extensionName: "Baustellen", extensionVersion: "04-00-00", rules: mdmRules},
}

// Profiles returns the profiles the exporter writes.
func Profiles() []Profile {
	out := make([]Profile, 0, len(targets))
	for _, t := range targets {
		out = append(out, t.profile)
	}
	return out
}

func targetOf(p Profile) (target, error) {
	for _, t := range targets {
		if t.profile == p {
			return t, nil
		}
	}
	return target{}, fmt.Errorf("exporter: unknown profile %q", p)
}

// ErrorPolicy says what an error does.
type ErrorPolicy string

// Error policies, as in the importer.
const (
	// OnErrorFail makes the export fail (the default).
	OnErrorFail ErrorPolicy = "fail"
	// OnErrorDropSituation leaves out every situation with an error and keeps the others.
	OnErrorDropSituation ErrorPolicy = "drop-situation"
	// OnErrorDropRecord leaves out every record with an error and keeps the others.
	OnErrorDropRecord ErrorPolicy = "drop-record"
)

// Config configures an export:
//
//	{"profile": "mdm-baustellen-04-00-00", "on-error": "drop-record", "confidentiality": "noRestriction"}
type Config struct {
	Profile Profile     `json:"profile"`
	OnError ErrorPolicy `json:"on-error,omitempty"` // default fail
	// Confidentiality is written for situations that have none: v2 requires one, v3.7 does not.
	// Without it such a situation is an error, because the exporter does not decide who may use the
	// content.
	Confidentiality datex2v2.ConfidentialityValueEnum `json:"confidentiality,omitempty"`
}

// ParseConfig reads a configuration from JSON; unknown fields are an error.
func ParseConfig(data []byte) (Config, error) {
	var c Config
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&c); err != nil {
		return Config{}, fmt.Errorf("exporter: config: %w", err)
	}
	return c, nil
}

func (c Config) normalize() (Config, error) {
	switch c.OnError {
	case "":
		c.OnError = OnErrorFail
	case OnErrorFail, OnErrorDropSituation, OnErrorDropRecord:
	default:
		return c, fmt.Errorf("exporter: unknown on-error policy %q", c.OnError)
	}
	if c.Confidentiality != "" && !c.Confidentiality.Valid() {
		return c, fmt.Errorf("exporter: %q is not a confidentiality of DATEX II v2", c.Confidentiality)
	}
	return c, nil
}
