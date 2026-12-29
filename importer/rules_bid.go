package importer

import (
	"fmt"
	"reflect"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/loc"
)

// bidRules are the rules of profile bid-roadworks-04-03-00 ("BaustellenInfo digital" 04-03-00).
// Its typed extensions are a subset of those of the MDM roadworks profile, so the MDM rules
// convert them. The profile locates a ReroutingManagement record on its alternative route; in
// v3.7 the route moves to alternativeRoute and the record takes the location of the situation's
// other records (bidRerouting).
func bidRules(m *d2rt.Mapper) {
	m.Rule(datex2v2.Situation{}, d2rt.MapRule{After: bidRerouting})
	mdmRules(m)
}

// bidRerouting moves the location of every ReroutingManagement record of a situation, the
// alternative route, into the record's alternativeRoute, and locates the record where the
// situation's other records are: on the closure or the roadworks the route leads around. Flag
// keep-rerouting-location turns this off.
func bidRerouting(c *d2rt.MapCtx, src, dst reflect.Value) {
	if _, ok := runOf(c).Flag(FlagKeepReroutingLocation); ok {
		return
	}
	s, d := as[*datex2v2.Situation](src), as[*datex2v3.Situation](dst)
	var others []datex2v3.LocationG
	for _, r := range d.SituationRecord {
		if _, ok := r.(*datex2v3.ReroutingManagement); ok || derivedFrom(r) != "" {
			continue // a derived record repeats its source's location
		}
		others = appendDistinct(others, locationsOf(loc.WithoutLanes(r.SituationRecordBase().LocationReference))...)
	}
	for _, r := range d.SituationRecord {
		rm, ok := r.(*datex2v3.ReroutingManagement)
		if !ok || derivedFrom(r) != "" {
			continue
		}
		route := locationsOf(rm.LocationReference)
		if len(route) == 0 {
			continue
		}
		c.RecordID = rm.ID
		c.Push(fmt.Sprintf("situationRecord[%d]/groupOfLocations", sourceIndex(s, rm.ID)))
		if len(others) == 0 {
			issuef(c, CodeRerouting, diag.Warning, "the location stays the alternative route: the situation has no other record with a location")
			c.Pop()
			continue
		}
		it := &datex2v3.ItineraryByIndexedLocations{}
		for i, l := range route {
			it.LocationContainedInItinerary = append(it.LocationContainedInItinerary, datex2v3.LocationContainedInItinerary{Index: i + 1, Location: l})
		}
		rm.AlternativeRoute = append(rm.AlternativeRoute, it)
		rm.LocationReference = locationOf(d2rt.Clone(others))
		issuef(c, CodeRerouting, diag.Info, "the location, the alternative route of %d lines, moves to alternativeRoute; the record takes the location of the situation's other records", len(route))
		if len(route) > 1 {
			issuef(c, CodeRerouting, diag.Info, "the lines of the unordered location group are indexed in document order")
		}
		c.Pop()
	}
	c.RecordID = ""
}

// locationsOf returns the locations of a location reference: the members of a location group, or
// the location itself.
func locationsOf(l datex2v3.LocationReferenceG) []datex2v3.LocationG {
	switch v := l.(type) {
	case *datex2v3.LocationGroupByList:
		return v.LocationContainedInGroup
	case datex2v3.LocationG:
		return []datex2v3.LocationG{v}
	default:
		return nil
	}
}

// locationOf returns one location reference for locations: the location itself, or a group of
// them.
func locationOf(locs []datex2v3.LocationG) datex2v3.LocationReferenceG {
	if len(locs) == 1 {
		if l, ok := locs[0].(datex2v3.LocationReferenceG); ok {
			return l
		}
	}
	return &datex2v3.LocationGroupByList{LocationContainedInGroup: locs}
}

// sourceIndex returns the 1-based position of a record in a v2 situation, for issue paths.
func sourceIndex(s *datex2v2.Situation, id string) int {
	for i, r := range s.SituationRecord {
		if r.SituationRecordBase().ID == id {
			return i + 1
		}
	}
	return 0
}
