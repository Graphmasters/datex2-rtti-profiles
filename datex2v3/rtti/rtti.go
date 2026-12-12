// Package rtti checks and restricts DATEX II v3.7 payloads to the profile rtti-situation-v3.7
// (profile/rtti-situation-v3.7): situation publications with roadworks, lane, road and bridge
// closures, temporary traffic management, alternative routes, and the traffic and safety-related
// events of the RTTI and SRTI reference profiles (accidents, queues, obstructions, wrong-way
// drivers, poor road and weather conditions), located by GML line strings, OpenLR or points by
// coordinates.
//
// The profile allows a subset of the classes and members of the v3.7 model. It adds two
// constraints to the model. VehicleCharacteristics.vehicleType is required, as in the RTTI
// reference profiles for closures: it names the vehicles a closure applies to. The location of
// every situation record and situation summary must have a location method of the profile (a GML
// line string or OpenLR line, coordinates or an OpenLR point, a GML multipolygon).
package rtti

import (
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

//go:generate go run ../../internal/gen -model ../../schemas/v3.7-model -profile ../../profile/rtti-situation-v3.7 -out profile_gen.go -pkg rtti

// ProfileName is the name of the profile.
const ProfileName = "rtti-situation-v3.7"

// Check reports every part of p that the profile does not allow, as errors.
func Check(p *datex2v3.Payload) []diag.Issue {
	return append(d2rt.RegistryOf(p).CheckProfile(p, profile), located(p, false)...)
}

// Restrict changes p in place so that it conforms to the profile and returns what it removed:
//
//   - members the profile does not include (e.g. ALERT-C locations, a source) are removed;
//   - values of classes the profile does not include (e.g. a PublicEvent record) are removed;
//   - an element that then lacks a member the profile requires is removed as well, up to the
//     nearest repeated element: a situation record without a location the profile allows is
//     dropped (profile.dropped-record), a situation without records is dropped
//     (profile.dropped-situation);
//   - an optional element left without content (e.g. an extension that held only a removed
//     member) is removed without a further issue;
//   - a record whose location has no location method of the profile is dropped as well, and a
//     situation summary without one is removed.
//
// The removals are warnings. If the payload itself cannot be made to conform, an error is
// returned among the issues.
func Restrict(p *datex2v3.Payload) []diag.Issue {
	issues := d2rt.RegistryOf(p).RestrictProfile(p, profile)
	for _, i := range issues {
		if i.Severity == diag.Error {
			return issues // the payload itself does not conform
		}
	}
	return append(issues, located(p, true)...)
}
