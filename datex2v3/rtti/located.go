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
// without one is removed from its situation.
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
