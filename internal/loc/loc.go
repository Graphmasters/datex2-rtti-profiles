// Package loc holds helpers for DATEX II v3.7 locations that the importer and the exporter share.
package loc

import (
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

// NetworkLocations returns the network locations (points and lines) of a location reference,
// those inside a location group included.
func NetworkLocations(l any) []*datex2v3.NetworkLocation {
	switch v := l.(type) {
	case nil:
		return nil
	case datex2v3.NetworkLocationG:
		return []*datex2v3.NetworkLocation{v.NetworkLocationBase()}
	case *datex2v3.LocationGroupByList:
		var out []*datex2v3.NetworkLocation
		for _, x := range v.LocationContainedInGroup {
			out = append(out, NetworkLocations(x)...)
		}
		return out
	default:
		return nil
	}
}

// WithoutLanes returns a copy of a location without the lanes of its carriageways: a record
// derived from another one, and the situation summary, apply to the whole carriageway.
func WithoutLanes(l datex2v3.LocationReferenceG) datex2v3.LocationReferenceG {
	l = d2rt.Clone(l)
	for _, nl := range NetworkLocations(l) {
		if spd := nl.SupplementaryPositionalDescription; spd != nil {
			for i := range spd.Carriageway {
				spd.Carriageway[i].Lane = nil
			}
		}
	}
	return l
}
