package exporter

import (
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/mdm"
)

// buildLanes builds the lane code of a record that carries none, from the lanes v3.7 names. It does
// so only when the record says how many lanes there are and that exactly the named ones are closed; a
// lane named on a carriageway is only affected otherwise. The code describes the direction of travel
// and leaves out what v3.7 does not say.
func buildLanes(c *d2rt.MapCtx, r datex2v3.SituationRecordG, l lanePlan, operational *int) lanePlan {
	var typ managementType
	if m, ok := r.(*datex2v3.RoadOrCarriagewayOrLaneManagement); ok {
		if !forAll(&m.NetworkManagement) {
			return l // the lanes stay open to other vehicles
		}
		typ = m.RoadOrCarriagewayOrLaneManagementType.Value
	}
	hint := operational != nil || len(l.listed) > 0 || typ == datex2v3.RoadOrCarriagewayOrLaneManagementTypeLaneClosures
	if l.mixed || l.original == nil || *l.original < 1 || l.other {
		if hint {
			issuef(c, CodeLanes, diag.Warning, "no lane code written: the record does not say which of how many lanes are closed")
		}
		return l
	}
	n := *l.original
	closed := slices.Clone(l.listed)
	if typ == datex2v3.RoadOrCarriagewayOrLaneManagementTypeRoadClosed && len(closed) == 0 {
		for i := 1; i <= n; i++ {
			closed = append(closed, i)
		}
	}
	isClosure := typ == datex2v3.RoadOrCarriagewayOrLaneManagementTypeLaneClosures || typ == datex2v3.RoadOrCarriagewayOrLaneManagementTypeRoadClosed
	fits := isClosure && operational == nil && len(closed) > 0 || operational != nil && *operational == n-len(closed)
	if !fits || slices.ContainsFunc(closed, func(i int) bool { return i < 1 || i > n }) || len(slices.Compact(slices.Clone(closed))) != len(closed) {
		if hint {
			issuef(c, CodeLanes, diag.Warning, "no lane code written: the closed lanes and the number of operational lanes of the record do not match")
		}
		return l
	}
	var b strings.Builder
	b.WriteByte('2')
	for i := n; i >= 1; i-- { // from the left: the highest number
		if slices.Contains(closed, i) {
			b.WriteByte('x')
		} else {
			b.WriteByte('o')
		}
	}
	if l.shoulder {
		b.WriteString("rx")
	}
	info, _, err := mdm.DecodeLanes(b.String())
	if err != nil {
		panic(err) // the code is built from its own symbols
	}
	l.code, l.info = b.String(), info
	issuef(c, CodeLanes, diag.Info, "lane code %q built from the lanes of the record; it does not describe the opposite direction", l.code)
	return l
}

// impact writes the lane code, the widths and the limits of a record. Lane numbers that the code
// already says are not repeated.
func impact(c *d2rt.MapCtx, src, dst reflect.Value) {
	p := runOf(c).cur
	s := as[datex2v3.SituationRecordG](src).SituationRecordBase()
	d := as[datex2v2.SituationRecordG](dst).SituationRecordBase()
	im := &datex2v2.Impact{}
	if d.Impact != nil {
		im = d.Impact
	}
	c.Push("impact")
	defer c.Pop()
	all := datex2v2.LaneRestriction{Lane: datex2v2.LaneAllLanesCompleteCarriageway}
	l := p.lanes
	switch {
	case l.mixed && !l.known():
		issuef(c, CodeLanes, diag.Warning, "the locations of the record differ in their lanes; v2 has one number of lanes per record, so none is written")
	case !l.mixed && l.original != nil && (!l.known() || l.info.Original != *l.original):
		im.OriginalNumberOfLanes = datex2v3.Ptr(*l.original)
	}
	if s.Impact != nil {
		if n := s.Impact.NumberOfLanesRestricted; n != nil && (!l.known() || len(l.info.Closed) != *n) {
			im.NumberOfLanesRestricted = datex2v3.Ptr(*n)
		}
		if n := s.Impact.NumberOfOperationalLanes; n != nil && !l.known() {
			im.NumberOfOperationalLanes = datex2v3.Ptr(*n) // not in the profile: the restriction reports it
		}
		if w := s.Impact.ResidualLaneWidth; w != nil {
			all.MinLaneWidth = datex2v3.Ptr(*w)
			issuef(c, CodeLimit, diag.Info, "residualLaneWidth %s written as the minimum width of all lanes", formatNumber(*w))
		}
	}
	weight, weightType, height := p.weight, p.weightType, p.height
	if m, ok := p.record.(*datex2v3.RoadOrCarriagewayOrLaneManagement); ok {
		if lim, readable := limitsOf(m.ForVehiclesWithCharacteristicsOf); readable && lim != (limits{}) {
			if lim.weight != nil {
				weight, weightType = lim.weight, lim.weightType
			}
			if lim.height != nil {
				height = lim.height
			}
		}
	}
	if weight != nil {
		all.MaxVehicleWeight = datex2v3.Ptr(*weight)
		if weightType != datex2v3.WeightTypeActual {
			issuef(c, CodeLimit, diag.Warning, "typeOfWeight %s of the weight limit %s dropped: the profile does not say which weight maxVehicleWeight means, and the importer reads it as the actual one", weightType, formatNumber(*weight))
		}
	}
	e := &datex2v2.ImpactExtended{LaneStatusCoded: l.code, ResidualHeight: height}
	if all.MinLaneWidth != nil || all.MaxVehicleWeight != nil {
		e.LaneRestriction = []datex2v2.LaneRestriction{all}
	}
	if m, ok := p.record.(*datex2v3.RoadOrCarriagewayOrLaneManagement); ok && !l.known() && !l.mixed && forAll(&m.NetworkManagement) &&
		m.RoadOrCarriagewayOrLaneManagementType.Value == datex2v3.RoadOrCarriagewayOrLaneManagementTypeLaneClosures {
		closedLanes(e, l)
	}
	if !reflect.ValueOf(*e).IsZero() {
		im.ImpactExtension = &datex2v2.ImpactExtension{ImpactExtended: e}
	}
	d.Impact = nil
	if !reflect.ValueOf(*im).IsZero() {
		d.Impact = im
	}
}

// closedLanes names the closed lanes of a lane closure for which there is no lane code. Both versions
// count lanes from the hard shoulder.
func closedLanes(e *datex2v2.ImpactExtended, l lanePlan) {
	for _, n := range l.listed {
		if v := datex2v2.LaneEnum("lane" + strconv.Itoa(n)); v.Valid() {
			e.ClosedLanes = append(e.ClosedLanes, v)
		}
	}
	if l.shoulder {
		e.HardShoulderStatus = datex2v3.Ptr(datex2v2.HardShoulderStatusClosed)
	}
	if len(e.ClosedLanes) > 0 {
		e.LanesRestricted = datex2v3.Ptr(true)
	}
}

func formatNumber(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
