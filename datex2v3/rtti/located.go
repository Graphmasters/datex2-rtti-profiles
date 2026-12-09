package rtti

import (
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

// CodeNoGeometry marks a location without a location method of the profile: a linear location
// without a GML line string or OpenLR line, a point location without coordinates or OpenLR
// point, an area location without a GML multipolygon.
const CodeNoGeometry diag.Code = "profile.no-geometry"

const recordPath = "payload/situation/situationRecord"

// located checks that the location of every situation record and situation summary has a
// location method of the profile. The schemas cannot say this: every location method of a
// location class is optional. When restricting, it removes the members of a location group that
// have none (a group left with one member becomes that location), then every record whose
// location is left without one and every situation left without records; a situation summary
// without one is removed from its situation. The locations of routes and routing areas are
// checked the same way (routes).
func located(p *datex2v3.Payload, restrict bool) []diag.Issue {
	pub, ok := p.Publication.(*datex2v3.SituationPublication)
	if !ok {
		return nil
	}
	l := &locator{restrict: restrict}
	kept := pub.Situation[:0]
	for i := range pub.Situation {
		s := &pub.Situation[i]
		l.situation = s.ID
		records := s.SituationRecord[:0]
		for _, r := range s.SituationRecord {
			if l.record(r, recordPath) {
				l.routes(r, recordPath)
				records = append(records, r)
			}
		}
		if s.SituationSummary != nil && !l.record(s.SituationSummary, "payload/situation/situationSummary") && restrict {
			s.SituationSummary = nil
		}
		if !restrict {
			kept = append(kept, *s)
			continue
		}
		s.SituationRecord = records
		if len(records) == 0 {
			l.add(d2rt.CodeDroppedSituation, "payload/situation", "", "removed: it has no record with a location of the profile")
			continue
		}
		kept = append(kept, *s)
	}
	if restrict {
		pub.Situation = kept
	}
	return l.issues
}

type locator struct {
	restrict  bool
	situation string
	issues    []diag.Issue
}

func (l *locator) add(code diag.Code, path, record, msg string) {
	sev := diag.Error
	if l.restrict {
		sev = diag.Warning
	}
	l.issues = append(l.issues, diag.Issue{Code: code, Severity: sev, Path: path, SituationID: l.situation, RecordID: record, Message: msg})
}

// record reports whether a record is located, or, when restricting, could be kept located.
func (l *locator) record(r datex2v3.SituationRecordG, path string) bool {
	b := r.SituationRecordBase()
	switch loc := b.LocationReference.(type) {
	case nil:
		return true // a missing location is a missing required member, reported by the profile check
	case *datex2v3.LocationGroupByList:
		members := loc.LocationContainedInGroup[:0]
		for _, m := range loc.LocationContainedInGroup {
			if hasMethod(m) {
				members = append(members, m)
				continue
			}
			msg := "a location of the group has no location method of the profile"
			if l.restrict {
				msg = "removed: " + msg
			}
			l.add(CodeNoGeometry, path+"/locationReference/locationContainedInGroup", b.ID, msg)
		}
		if l.restrict {
			loc.LocationContainedInGroup = members
			if len(members) == 1 { // a group needs two members; one is the location itself
				if single, ok := members[0].(datex2v3.LocationReferenceG); ok {
					b.LocationReference = single
				}
			}
		}
		if len(members) > 0 {
			return true
		}
	case datex2v3.LocationG:
		if hasMethod(loc) {
			return true
		}
	default:
		return true // other location references are judged by the profile check
	}
	if l.restrict {
		l.add(d2rt.CodeDroppedRecord, path, b.ID, "removed: its location has no location method of the profile")
	} else {
		l.add(CodeNoGeometry, path+"/locationReference", b.ID, "the location has no location method of the profile")
	}
	return false
}

// routes checks the locations of the routes of a rerouting record: the alternative routes of a
// ReroutingManagement, and the routing areas and routes of the enhanced rerouting of any network
// management record. When restricting, it removes a location without a location method, and a
// route's itinerary left without locations.
func (l *locator) routes(r datex2v3.SituationRecordG, path string) {
	id := r.SituationRecordBase().ID
	if rm, ok := r.(*datex2v3.ReroutingManagement); ok {
		kept := rm.AlternativeRoute[:0:0]
		for _, it := range rm.AlternativeRoute {
			if l.itinerary(it, path+"/alternativeRoute", id) {
				kept = append(kept, it)
			}
		}
		if l.restrict {
			rm.AlternativeRoute = kept
		}
	}
	nm, ok := r.(datex2v3.NetworkManagementG)
	if !ok || nm.NetworkManagementBase().NetworkManagementExtension == nil {
		return
	}
	e := nm.NetworkManagementBase().NetworkManagementExtension.ReroutingManagementEnhanced
	if e == nil {
		return
	}
	path += "/_networkManagementExtension/reroutingManagementEnhanced"
	e.RoutingOrigin = l.areas(e.RoutingOrigin, path+"/routingOrigin", id)
	e.RoutingThrough = l.areas(e.RoutingThrough, path+"/routingThrough", id)
	e.RoutingDestination = l.areas(e.RoutingDestination, path+"/routingDestination", id)
	route := func(rd *datex2v3.RouteDescription, path string) {
		if rd.Itinerary != nil && !l.itinerary(rd.Itinerary, path+"/itinerary", id) && l.restrict {
			rd.Itinerary = nil
		}
	}
	if e.OriginalRoute != nil {
		route(e.OriginalRoute, path+"/originalRoute")
	}
	for i := range e.AlternativeRoute {
		route(&e.AlternativeRoute[i], path+"/alternativeRoute")
	}
}

// areas checks routing origins, destinations or through areas; when restricting it returns those
// with a location method.
func (l *locator) areas(locs []datex2v3.LocationG, path, record string) []datex2v3.LocationG {
	kept := locs[:0:0]
	for _, loc := range locs {
		if hasMethod(loc) {
			kept = append(kept, loc)
			continue
		}
		l.add(CodeNoGeometry, path, record, l.removed("a routing location has no location method of the profile"))
	}
	if !l.restrict {
		return locs
	}
	return kept
}

// itinerary checks the locations of an itinerary and reports whether any is left with a location
// method. When restricting, it removes the others.
func (l *locator) itinerary(it datex2v3.ItineraryG, path, record string) bool {
	ix, ok := it.(*datex2v3.ItineraryByIndexedLocations)
	if !ok {
		return true // other itineraries are judged by the profile check
	}
	kept := ix.LocationContainedInItinerary[:0:0]
	for _, x := range ix.LocationContainedInItinerary {
		if hasMethod(x.Location) {
			kept = append(kept, x)
			continue
		}
		l.add(CodeNoGeometry, path+"/locationContainedInItinerary", record, l.removed("a location of the itinerary has no location method of the profile"))
	}
	if l.restrict {
		ix.LocationContainedInItinerary = kept
		if len(kept) == 0 {
			l.add(CodeNoGeometry, path, record, "removed: the itinerary has no location left")
		}
	}
	return len(kept) > 0
}

// removed prefixes a message with "removed: " when restricting.
func (l *locator) removed(msg string) string {
	if l.restrict {
		return "removed: " + msg
	}
	return msg
}

// hasMethod reports whether a location has a location method of the profile.
func hasMethod(l datex2v3.LocationG) bool {
	switch v := l.(type) {
	case datex2v3.LinearLocationG:
		b := v.LinearLocationBase()
		return b.GmlLineString != nil || b.OpenlrLinear != nil
	case *datex2v3.PointLocation:
		return v.PointByCoordinates != nil || v.OpenlrPointLocationReference != nil
	case *datex2v3.AreaLocation:
		return v.GmlMultiPolygon != nil
	default:
		return true // other location classes are judged by the profile check
	}
}
