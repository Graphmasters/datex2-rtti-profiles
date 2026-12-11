package importer

import (
	"errors"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/geo"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

// maxPlausibleWeight is the largest maxVehicleWeight taken as tonnes; larger values are most
// likely kilograms.
const maxPlausibleWeight = 100

// actionPlanOf returns the Abbildung 20 row of a record's action plan code under the MDM profile.
func actionPlanOf(c *d2rt.MapCtx, s *datex2v2.OperatorAction) *actionPlan {
	if runOf(c).im.cfg.Profile != ProfileMDM || s.ActionPlanIdentifier == nil {
		return nil
	}
	if p, ok := actionPlans[*s.ActionPlanIdentifier]; ok {
		return &p
	}
	return nil
}

// mdmRules are the rules of the MDM roadworks profile 04-00-00. The typed extension members are
// read by the rules of their owning classes.
func mdmRules(m *d2rt.Mapper) {
	m.Rule(datex2v2.Comment{}, d2rt.MapRule{After: commentType2})
	m.Rule(datex2v2.Roadworks{}, d2rt.MapRule{After: roadworksExtended})
	m.Rule(datex2v2.Linear{}, d2rt.MapRule{After: linearExtended})
	m.Rule(datex2v2.GmlLineString{}, d2rt.MapRule{
		Members: map[string]string{"srsName": "", "posList": "", "roadInformation": ""},
		After:   gmlLineString,
	})
	m.Rule(datex2v2.RoadInformation{}, d2rt.MapRule{
		Members: map[string]string{"roadDirection": "", "directionRelativeOnLinearSection": ""},
		After: func(c *d2rt.MapCtx, src, dst reflect.Value) {
			if s := as[*datex2v2.RoadInformation](src); s.RoadDirection != nil {
				as[*datex2v3.RoadInformation](dst).RoadDestination = datex2v3.Ptr(runOf(c).text(s.RoadDirection))
			}
		},
	})
	m.Rule(datex2v2.SituationRecord{}, d2rt.MapRule{After: mdmRecord})
	m.Rule(datex2v2.Situation{}, d2rt.MapRule{After: overallSituation})
}

// commentType2 takes the MDM comment type where v3.7 has the same literal (roadworksName).
func commentType2(c *d2rt.MapCtx, src, dst reflect.Value) {
	s, d := as[*datex2v2.Comment](src), as[*datex2v3.Comment](dst)
	if s.CommentExtension == nil || s.CommentExtension.CommentExtended == nil {
		return
	}
	t := s.CommentExtension.CommentExtended.CommentType2
	if v := datex2v3.CommentTypeEnum(t); v.Valid() && v != datex2v3.CommentTypeExtended {
		d.CommentType = datex2v3.E(v)
		return
	}
	issuef(c, d2rt.CodeDroppedMember, diag.Info, "commentType2 %s dropped: v3.7 has no such comment type", t)
}

// roadworksExtended takes the roadworks identifier and reports the RSA plan, which v3.7 cannot
// carry.
func roadworksExtended(c *d2rt.MapCtx, src, dst reflect.Value) {
	s := as[datex2v2.RoadworksG](src).RoadworksBase()
	if s.RoadworksExtension == nil || s.RoadworksExtension.RoadworksExtended == nil {
		return
	}
	e := s.RoadworksExtension.RoadworksExtended
	d := as[datex2v3.RoadworksG](dst).RoadworksBase()
	if e.RoadworksIdentifier != nil && d.RoadworksIdentifier == nil {
		d.RoadworksIdentifier = e.RoadworksIdentifier
	}
	if e.RoadworksLayout != nil {
		c.Push("roadworksExtension/roadworksExtended/roadworksLayout")
		issuef(c, d2rt.CodeDroppedMember, diag.Warning, "roadworksLayout %q (RSA plan) dropped: v3.7 has no member for it", *e.RoadworksLayout)
		c.Pop()
	}
}

// linearExtended converts the MDM line geometry and its road information.
func linearExtended(c *d2rt.MapCtx, src, dst reflect.Value) {
	l := as[*datex2v2.Linear](src)
	if l.LinearExtension == nil || l.LinearExtension.LinearExtended == nil || l.LinearExtension.LinearExtended.GmlLineString == nil {
		return
	}
	g := l.LinearExtension.LinearExtended.GmlLineString
	d := as[datex2v3.LinearLocationG](dst).LinearLocationBase()
	c.Push("linearExtension/linearExtended/gmlLineString")
	defer c.Pop()
	if v := c.Convert(reflect.ValueOf(g), tGmlLineString); v.IsValid() {
		if gl := as[*datex2v3.GmlLineString](v); gl.PosList != "" {
			d.GmlLineString = gl
		}
	}
	ri := g.RoadInformation
	if ri == nil {
		return
	}
	c.Push("roadInformation")
	defer c.Pop()
	if v := c.Convert(reflect.ValueOf(ri), tRoadInformation); v.IsValid() {
		nl := as[datex2v3.NetworkLocationG](dst).NetworkLocationBase()
		if nl.SupplementaryPositionalDescription == nil {
			nl.SupplementaryPositionalDescription = &datex2v3.SupplementaryPositionalDescription{}
		}
		spd := nl.SupplementaryPositionalDescription
		spd.RoadInformation = append(spd.RoadInformation, as[datex2v3.RoadInformationG](v))
	}
	if ri.DirectionRelativeOnLinearSection == nil {
		return
	}
	switch dir := *ri.DirectionRelativeOnLinearSection; dir {
	case "aligned":
	case "opposite":
		if gl, ok := d.GmlLineString.(*datex2v3.GmlLineString); ok {
			gl.PosList = reversePairs(gl.PosList)
			issuef(c, CodeFlagApplied, diag.Info, "the line was drawn against the direction of the event and is reversed")
		}
	default:
		issuef(c, d2rt.CodeDroppedMember, diag.Info, "directionRelativeOnLinearSection %s dropped: a v3.7 line has one direction", dir)
	}
}

// reversePairs reverses the coordinate pairs of a posList.
func reversePairs(posList string) string {
	f := strings.Fields(posList)
	out := make([]string, 0, len(f))
	for i := len(f) - 2; i >= 0; i -= 2 {
		out = append(out, f[i], f[i+1])
	}
	return strings.Join(out, " ")
}

// gmlLineString transforms the coordinates of an MDM line into latitude and longitude.
func gmlLineString(c *d2rt.MapCtx, src, dst reflect.Value) {
	g, d := as[*datex2v2.GmlLineString](src), as[*datex2v3.GmlLineString](dst)
	if posList, ok := latLonPosList(c, "posList", g.PosList, g.SrsName); ok {
		d.PosList = posList
		d.SrsName = datex2v3.Ptr(geo.WGS84.String())
	}
}

// latLonPosList transforms the coordinate pairs of a line, in the system sourceCRS gives for
// srsName, into a WGS84 posList of latitude and longitude, without vertices equal to the vertex
// before them. label names the list in findings.
func latLonPosList(c *d2rt.MapCtx, label, posList string, srsName *string) (string, bool) {
	crs, ok := sourceCRS(c, srsName)
	if !ok {
		return "", false
	}
	fields := strings.Fields(posList)
	if len(fields) < 4 || len(fields)%2 != 0 {
		issuef(c, CodeCoordinates, diag.Error, "%s has %d numbers; a line needs at least two coordinate pairs", label, len(fields))
		return "", false
	}
	line := make([][2]float64, 0, len(fields)/2)
	for i := 0; i < len(fields); i += 2 {
		a, err1 := strconv.ParseFloat(fields[i], 64)
		b, err2 := strconv.ParseFloat(fields[i+1], 64)
		if err := errors.Join(err1, err2); err != nil {
			issuef(c, CodeCoordinates, diag.Error, "%s: %v", label, err)
			return "", false
		}
		lat, lon, err := crs.ToLatLon(a, b)
		if err != nil {
			issuef(c, CodeCoordinates, diag.Error, "%s: %v", label, err)
			return "", false
		}
		if crs.Geographic() {
			if !geo.InGermanyArea(lat, lon) && geo.InGermanyArea(lon, lat) {
				issuef(c, CodeAxisOrder, diag.Error, "%s %s %s looks like longitude before latitude", label, fields[i], fields[i+1])
				return "", false
			}
		} else {
			lat, lon = round7(lat), round7(lon)
		}
		line = append(line, [2]float64{lat, lon})
	}
	line, repeated := dropRepeatedVertices(line)
	if len(line) < 2 {
		issuef(c, CodeCoordinates, diag.Error, "%s has %d different points; a line needs at least two", label, len(line))
		return "", false
	}
	reportRepeatedVertices(c, label, repeated, !crs.Geographic())
	return writePosList(line), true
}

// sourceCRS returns the system of GML coordinates: the srsName if it is geographic or confirmed by
// flag source-crs, else the flag's system, else WGS84.
func sourceCRS(c *d2rt.MapCtx, srsName *string) (geo.CRS, bool) {
	flagCRS, hasFlag := crsFlag(runOf(c), FlagSourceCRS)
	if srsName == nil || *srsName == "" {
		if hasFlag {
			return flagCRS, true
		}
		return geo.WGS84, true
	}
	crs, err := geo.ParseSRSName(*srsName)
	if a, ok := srsAlias(runOf(c), *srsName); ok {
		crs, err = a, nil
	}
	switch {
	case err != nil:
		issuef(c, CodeCRS, diag.Error, "%v", err)
		return 0, false
	case crs.Geographic():
		return crs, true
	case !hasFlag:
		issuef(c, CodeCRS, diag.Error, "srsName %s is a projected system; flag %s=%s confirms it", *srsName, FlagSourceCRS, crs)
		return 0, false
	case flagCRS != crs:
		issuef(c, CodeCRS, diag.Error, "srsName %s differs from flag %s=%s", *srsName, FlagSourceCRS, flagCRS)
		return 0, false
	default:
		return crs, true
	}
}

// mdmRecord decodes the lane code and derives records for lane closures, the vehicle limits, the
// speed limit, alternating traffic and contraflow.
func mdmRecord(c *d2rt.MapCtx, src, dst reflect.Value) {
	run := runOf(c)
	s := as[datex2v2.SituationRecordG](src).SituationRecordBase()
	d := as[datex2v3.SituationRecordG](dst).SituationRecordBase()
	var ie *datex2v2.ImpactExtended
	if s.Impact != nil && s.Impact.ImpactExtension != nil {
		ie = s.Impact.ImpactExtension.ImpactExtended
	}
	var lanes laneInfo
	known := false
	if ie != nil {
		c.Push("impact/impactExtension/impactExtended")
		lanes, known = laneCode(c, ie.LaneStatusCoded)
		if known {
			applyLanes(c, d, lanes)
			if ie.LanesRestricted != nil || len(ie.ClosedLanes) > 0 || ie.HardShoulderStatus != nil {
				issuef(c, d2rt.CodeDroppedMember, diag.Info, "lanesRestricted, closedLanes and hardShoulderStatus dropped: the lane code gives the lanes")
			}
		} else {
			lanesWithoutCode(c, d, ie)
		}
		residualLaneWidth(c, d, ie)
		c.Pop()
	}
	if run.summary {
		return
	}
	drivable := !known || lanes.drivable
	status := datex2v3.Ext[datex2v3.OperatorActionStatusEnum]{}
	if oa, ok := dst.Interface().(datex2v3.OperatorActionG); ok {
		status = oa.OperatorActionBase().OperatorActionStatus
	}
	// derive starts a derived record. Its location is the source's without the lanes, unless the
	// record is about the closed lanes: then it keeps the lanes with a number.
	derive := func(suffix string, keepLanes bool) datex2v3.SituationRecord {
		issuef(c, CodeDerived, diag.Info, "derived record %s_%s", d.ID, suffix)
		loc := withoutLanes(d.LocationReference)
		if keepLanes {
			loc = numberedLanes(d.LocationReference)
		}
		return datex2v3.SituationRecord{
			ID: d.ID + "_" + suffix, Version: d.Version,
			SituationRecordCreationTime: d.SituationRecordCreationTime, SituationRecordVersionTime: d.SituationRecordVersionTime,
			ProbabilityOfOccurrence: d.ProbabilityOfOccurrence,
			Source:                  clone(d.Source), Validity: clone(d.Validity), LocationReference: loc,
			Cause: managedCause(d.ID, d.Version),
		}
	}
	management := func(typ datex2v3.RoadOrCarriagewayOrLaneManagementTypeEnum, vc []datex2v3.VehicleCharacteristics, keepLanes bool) {
		run.derived = append(run.derived, &datex2v3.RoadOrCarriagewayOrLaneManagement{
			NetworkManagement: datex2v3.NetworkManagement{
				OperatorAction:                   datex2v3.OperatorAction{SituationRecord: derive(string(typ), keepLanes), OperatorActionStatus: status},
				ComplianceOption:                 datex2v3.E(datex2v3.ComplianceOptionMandatory),
				ForVehiclesWithCharacteristicsOf: vc,
			},
			RoadOrCarriagewayOrLaneManagementType: datex2v3.E(typ),
		})
	}
	laneManagement := func(typ datex2v3.RoadOrCarriagewayOrLaneManagementTypeEnum, vc []datex2v3.VehicleCharacteristics) {
		management(typ, vc, false)
	}
	// Closed lanes: the RTTI reference profile publishes them as a record of their own, laneClosures,
	// or roadClosed when no lane of the travel direction stays open. Publishers often have that
	// record already, naming this one as its cause; then none is derived.
	if known && len(lanes.closed) > 0 && !isClosure(dst) && !run.closureCauses[d.ID] {
		if lanes.operational == 0 {
			laneManagement(datex2v3.RoadOrCarriagewayOrLaneManagementTypeRoadClosed, nil)
		} else {
			management(datex2v3.RoadOrCarriagewayOrLaneManagementTypeLaneClosures, nil, true)
		}
	}
	if known && lanes.alternating && !isLaneManagement(dst, datex2v3.RoadOrCarriagewayOrLaneManagementTypeSingleAlternateLineTraffic) {
		laneManagement(datex2v3.RoadOrCarriagewayOrLaneManagementTypeSingleAlternateLineTraffic, nil)
	}
	if known && lanes.contraflow && !isLaneManagement(dst, datex2v3.RoadOrCarriagewayOrLaneManagementTypeContraflow) {
		laneManagement(datex2v3.RoadOrCarriagewayOrLaneManagementTypeContraflow, nil)
	}
	if ie != nil {
		c.Push("impact/impactExtension/impactExtended")
		vehicleLimits(c, ie, drivable, laneManagement)
		c.Pop()
	}
	if oa, ok := src.Interface().(datex2v2.OperatorActionG); ok {
		if x := oa.OperatorActionBase().OperatorActionExtension; x != nil && x.OperatorActionExtended != nil {
			e := x.OperatorActionExtended
			c.Push("operatorActionExtension/operatorActionExtended")
			if e.MainSpeedLimit > 0 && drivable {
				run.derived = append(run.derived, &datex2v3.SpeedManagement{
					NetworkManagement: datex2v3.NetworkManagement{
						OperatorAction:   datex2v3.OperatorAction{SituationRecord: derive("speedRestrictionInOperation", false), OperatorActionStatus: status},
						ComplianceOption: datex2v3.E(datex2v3.ComplianceOptionMandatory),
					},
					SpeedManagementType: datex2v3.E(datex2v3.SpeedManagementTypeSpeedRestrictionInOperation),
					TemporarySpeedLimit: datex2v3.Ptr(e.MainSpeedLimit),
				})
			}
			if e.MinimumSpeedLimit != nil {
				issuef(c, d2rt.CodeDroppedMember, diag.Info, "minimumSpeedLimit dropped: it is the lowest speed limit on a part of the works zone that MDM does not locate, and v3.7 has no member for it")
			}
			c.Pop()
		}
	}
}

// vehicleLimits derives weight and height restriction records from limits on the whole
// carriageway (datex2-tools/datex2-xml2json#5). A record without a drivable lane is a closure;
// it yields no limit records.
func vehicleLimits(c *d2rt.MapCtx, ie *datex2v2.ImpactExtended, drivable bool, add func(datex2v3.RoadOrCarriagewayOrLaneManagementTypeEnum, []datex2v3.VehicleCharacteristics)) {
	for _, lr := range ie.LaneRestriction {
		if lr.MaxVehicleWeight == nil {
			continue
		}
		w := *lr.MaxVehicleWeight
		switch {
		case lr.Lane != "allLanesCompleteCarriageway":
			issuef(c, CodeLimit, diag.Info, "weight limit on %s dropped: only limits on the whole carriageway become records", lr.Lane)
		case w > maxPlausibleWeight || w <= 0:
			issuef(c, CodeLimit, diag.Warning, "maxVehicleWeight %s is not a plausible weight in tonnes; no weight restriction derived", formatCoord(w))
		case !drivable:
			issuef(c, CodeLimit, diag.Info, "weight limit not derived: the record has no drivable lane")
		default:
			add(datex2v3.RoadOrCarriagewayOrLaneManagementTypeWeightRestrictionInOperation, []datex2v3.VehicleCharacteristics{{
				VehicleType: anyVehicle(),
				GrossWeightCharacteristic: []datex2v3.GrossWeightCharacteristic{{
					ComparisonOperator: datex2v3.E(datex2v3.ComparisonOperatorGreaterThan),
					GrossVehicleWeight: w,
					TypeOfWeight:       datex2v3.E(datex2v3.WeightTypeActual),
				}},
			}})
		}
	}
	if ie.ResidualHeight == nil {
		return
	}
	if !drivable {
		issuef(c, CodeLimit, diag.Info, "height limit not derived: the record has no drivable lane")
		return
	}
	add(datex2v3.RoadOrCarriagewayOrLaneManagementTypeHeightRestrictionInOperation, []datex2v3.VehicleCharacteristics{{
		VehicleType: anyVehicle(),
		HeightCharacteristic: []datex2v3.HeightCharacteristic{{
			ComparisonOperator: datex2v3.E(datex2v3.ComparisonOperatorGreaterThan),
			VehicleHeight:      *ie.ResidualHeight,
		}},
	}})
}

// anyVehicle is the vehicle type of derived limits: the RTTI profile requires one, and the limit
// itself says which vehicles it affects.
func anyVehicle() []datex2v3.Ext[datex2v3.VehicleTypeEnum] {
	return []datex2v3.Ext[datex2v3.VehicleTypeEnum]{datex2v3.E(datex2v3.VehicleTypeAnyVehicle)}
}

func isLaneManagement(dst reflect.Value, typ datex2v3.RoadOrCarriagewayOrLaneManagementTypeEnum) bool {
	r, ok := dst.Interface().(*datex2v3.RoadOrCarriagewayOrLaneManagement)
	return ok && r.RoadOrCarriagewayOrLaneManagementType.Value == typ
}

// closureTypes are the management types that close a road, a carriageway or lanes.
var closureTypes = map[string]bool{"roadClosed": true, "carriagewayClosures": true, "laneClosures": true}

// isClosure reports whether a converted record is itself a closure.
func isClosure(dst reflect.Value) bool {
	r, ok := dst.Interface().(*datex2v3.RoadOrCarriagewayOrLaneManagement)
	return ok && closureTypes[string(r.RoadOrCarriagewayOrLaneManagementType.Value)]
}

// closureCausesOf returns the ids of the records that a closure record of the situation names as
// its cause. Records the import leaves out (ended, cancelled) name none.
func closureCausesOf(s *datex2v2.Situation) map[string]bool {
	ids := map[string]bool{}
	for _, r := range s.SituationRecord {
		m, ok := r.(*datex2v2.RoadOrCarriagewayOrLaneManagement)
		if !ok || !closureTypes[string(m.RoadOrCarriagewayOrLaneManagementType)] || lifeCycle(r.SituationRecordBase()) != "" {
			continue
		}
		if mc, ok := m.Cause.(*datex2v2.ManagedCause); ok && mc.ManagedCause != nil {
			ids[mc.ManagedCause.ID] = true
		}
	}
	return ids
}

// laneCode decodes a lane code and reports why it cannot be.
func laneCode(c *d2rt.MapCtx, code string) (laneInfo, bool) {
	c.Push("laneStatusCoded")
	defer c.Pop()
	info, ok, err := decodeLanes(code)
	var se *laneSymbolError
	switch {
	case errors.As(err, &se):
		issuef(c, CodeLaneSymbol, diag.Error, "%v", err)
	case err != nil:
		issuef(c, CodeLanes, diag.Error, "%v", err)
	case ok:
		issuef(c, d2rt.CodeDroppedMember, diag.Info, "laneStatusCoded %q decoded into lane counts and lane numbers; the code itself is dropped", code)
	}
	return info, ok
}

// applyLanes writes decoded lanes into the impact and the main carriageway of a record.
func applyLanes(c *d2rt.MapCtx, d *datex2v3.SituationRecord, l laneInfo) {
	if d.Impact == nil {
		d.Impact = &datex2v3.Impact{}
	}
	if d.Impact.NumberOfLanesRestricted == nil {
		d.Impact.NumberOfLanesRestricted = datex2v3.Ptr(len(l.closed))
	}
	if d.Impact.NumberOfOperationalLanes == nil {
		d.Impact.NumberOfOperationalLanes = datex2v3.Ptr(l.operational)
	}
	if l.original == 0 && len(l.closed) == 0 && !l.shoulderClosed {
		return // nothing for the carriageway
	}
	markLanes(c, d, l, "lane numbers")
}

// markLanes writes the original number of lanes and the closed lanes of l on the main carriageway
// of each road location of a record; what names them in the issue when the record has none.
func markLanes(c *d2rt.MapCtx, d *datex2v3.SituationRecord, l laneInfo, what string) {
	locs := networkLocations(d.LocationReference)
	if len(locs) == 0 {
		issuef(c, d2rt.CodeDroppedMember, diag.Info, "%s dropped: the record has no road location", what)
		return
	}
	for _, loc := range locs {
		cw := mainCarriageway(loc)
		if cw.OriginalNumberOfLanes == nil && l.original > 0 {
			cw.OriginalNumberOfLanes = datex2v3.Ptr(l.original)
		}
		if len(cw.Lane) > 0 {
			continue
		}
		for _, n := range l.closed {
			cw.Lane = append(cw.Lane, datex2v3.Lane{LaneNumber: datex2v3.Ptr(n)})
		}
		if l.shoulderClosed {
			cw.Lane = append(cw.Lane, datex2v3.Lane{LaneUsage: datex2v3.E(datex2v3.LaneHardShoulder)})
		}
	}
}

// lanesWithoutCode converts the lane members of a record without a readable lane code: the code is
// empty, or it is reported as invalid. The numbering of closedLanes is unknown without the code,
// so they are dropped. lanesRestricted false becomes no restricted lane. A closed hard shoulder
// needs no number and becomes a lane with the usage hardShoulder, as with a code, unless other
// lanes are closed too: the hard shoulder alone would then say that only it is closed.
func lanesWithoutCode(c *d2rt.MapCtx, d *datex2v3.SituationRecord, ie *datex2v2.ImpactExtended) {
	restricted := ie.LanesRestricted != nil && *ie.LanesRestricted
	switch {
	case len(ie.ClosedLanes) > 0:
		issuef(c, d2rt.CodeDroppedMember, diag.Warning, "closedLanes dropped: without a readable lane code their lane numbering is unknown")
	case restricted:
		issuef(c, d2rt.CodeDroppedMember, diag.Warning, "lanesRestricted dropped: without a readable lane code or closedLanes the restricted lanes are unknown")
	case ie.LanesRestricted != nil:
		if d.Impact == nil {
			d.Impact = &datex2v3.Impact{}
		}
		if d.Impact.NumberOfLanesRestricted == nil {
			d.Impact.NumberOfLanesRestricted = datex2v3.Ptr(0)
		}
	}
	switch s := ie.HardShoulderStatus; {
	case s == nil:
	case *s != datex2v2.HardShoulderStatusClosed:
		issuef(c, d2rt.CodeDroppedMember, diag.Info, "hardShoulderStatus %s dropped: v3.7 names the hard shoulder as a lane only when it is closed", *s)
	case len(ie.ClosedLanes) > 0 || restricted:
		issuef(c, d2rt.CodeDroppedMember, diag.Warning, "hardShoulderStatus closed dropped: other lanes are closed too, and a hard shoulder lane alone would say that only it is closed")
	default:
		markLanes(c, d, laneInfo{shoulderClosed: true}, "hard shoulder")
	}
}

// residualLaneWidth writes the minimum lane widths of the lane restrictions as the width of the
// lanes after narrowing. v3.7 has one width per record, so it takes the smallest.
func residualLaneWidth(c *d2rt.MapCtx, d *datex2v3.SituationRecord, ie *datex2v2.ImpactExtended) {
	var widths []float64
	for _, lr := range ie.LaneRestriction {
		switch {
		case lr.MinLaneWidth == nil:
		case *lr.MinLaneWidth <= 0:
			issuef(c, d2rt.CodeDroppedMember, diag.Warning, "minLaneWidth %s of %s dropped: not a width", formatCoord(*lr.MinLaneWidth), lr.Lane)
		default:
			widths = append(widths, *lr.MinLaneWidth)
		}
	}
	if len(widths) == 0 {
		return
	}
	if d.Impact == nil {
		d.Impact = &datex2v3.Impact{}
	}
	w := slices.Min(widths)
	d.Impact.ResidualLaneWidth = datex2v3.Ptr(w)
	if slices.Max(widths) != w {
		issuef(c, d2rt.CodeDroppedMember, diag.Info, "minLaneWidth: residualLaneWidth takes the smallest of %d widths, %s m", len(widths), formatCoord(w))
	}
}

// overallSituation turns the MDM overall situation into the v3.7 situation summary. Its location
// is built from the locations of the situation's records when it has no coordinates itself.
func overallSituation(c *d2rt.MapCtx, src, dst reflect.Value) {
	run := runOf(c)
	s, d := as[*datex2v2.Situation](src), as[*datex2v3.Situation](dst)
	if s.SituationExtension == nil || s.SituationExtension.SituationExtended == nil || s.SituationExtension.SituationExtended.OverallSituation == nil {
		return
	}
	o := s.SituationExtension.SituationExtended.OverallSituation
	c.RecordID = o.SituationRecordBase().ID
	c.Push("situationExtension/situationExtended/overallSituation")
	defer func() { c.Pop(); c.RecordID = "" }()
	run.summary = true
	v := c.Convert(reflect.ValueOf(o), tSituationRecord)
	run.summary = false
	if !v.IsValid() {
		return
	}
	rec := as[datex2v3.SituationRecordG](v)
	rb := rec.SituationRecordBase()
	if !hasGeometry(rb.LocationReference) {
		var locs []datex2v3.LocationG
		var first datex2v3.LocationReferenceG
		records := 0
		for _, r := range d.SituationRecord {
			if _, ok := r.(*datex2v3.ReroutingManagement); ok || derivedFrom(r) != "" {
				continue // a derived record repeats its source's location; a rerouting record's is the route or the others'
			}
			ref := withoutLanes(r.SituationRecordBase().LocationReference)
			if l, ok := ref.(datex2v3.LocationG); ok && hasGeometry(l) {
				records++
				if first == nil {
					first = ref
				}
				locs = appendDistinct(locs, l)
			}
		}
		switch len(locs) {
		case 0:
			issuef(c, CodeSummary, diag.Warning, "the overall situation has no coordinates and neither have the records")
		case 1:
			rb.LocationReference = first
		default:
			rb.LocationReference = &datex2v3.LocationGroupByList{LocationContainedInGroup: locs}
		}
		if len(locs) > 0 {
			issuef(c, CodeSummary, diag.Info, "the location of the overall situation is built from the locations of %d records", records)
			if name, number := roadOf(run, o); name != "" || number != "" {
				for _, nl := range networkLocations(rb.LocationReference) {
					if nl.SupplementaryPositionalDescription == nil {
						nl.SupplementaryPositionalDescription = &datex2v3.SupplementaryPositionalDescription{}
					}
					spd := nl.SupplementaryPositionalDescription
					if len(spd.RoadInformation) == 0 {
						ri := &datex2v3.RoadInformation{}
						if name != "" {
							ri.RoadName = datex2v3.Ptr(name)
						}
						if number != "" {
							ri.RoadNumber = datex2v3.Ptr(number)
						}
						spd.RoadInformation = []datex2v3.RoadInformationG{ri}
					}
				}
			}
		}
	}
	d.SituationSummary = rec
}

// roadOf returns the road name and number of a record located on a linear element.
func roadOf(run *Run, r datex2v2.SituationRecordG) (name, number string) {
	l, ok := r.SituationRecordBase().GroupOfLocations.(*datex2v2.Linear)
	if !ok || l.LinearWithinLinearElement == nil || l.LinearWithinLinearElement.LinearElement == nil {
		return "", ""
	}
	le := l.LinearWithinLinearElement.LinearElement.LinearElementBase()
	if le.RoadName != nil {
		name = run.text(le.RoadName)
	}
	if le.RoadNumber != nil {
		number = *le.RoadNumber
	}
	return name, number
}

// withoutLanes returns a copy of a location without the lanes of its carriageways: a record
// derived from another one, and the situation summary, apply to the whole carriageway.
// appendDistinct appends the locations whose place locs does not hold yet: records of one
// situation often share a location. Two locations are in the same place when they differ at most
// in their supplementary positional description (carriageway, lanes, road information); the first
// is kept.
func appendDistinct(locs []datex2v3.LocationG, add ...datex2v3.LocationG) []datex2v3.LocationG {
	place := func(l datex2v3.LocationG) datex2v3.LocationG {
		l = clone(l)
		for _, nl := range networkLocations(l) {
			nl.SupplementaryPositionalDescription = nil
		}
		return l
	}
	for _, l := range add {
		p := place(l)
		if !slices.ContainsFunc(locs, func(x datex2v3.LocationG) bool { return reflect.DeepEqual(place(x), p) }) {
			locs = append(locs, l)
		}
	}
	return locs
}

func withoutLanes(l datex2v3.LocationReferenceG) datex2v3.LocationReferenceG {
	l = clone(l)
	for _, nl := range networkLocations(l) {
		if spd := nl.SupplementaryPositionalDescription; spd != nil {
			for i := range spd.Carriageway {
				spd.Carriageway[i].Lane = nil
			}
		}
	}
	return l
}

// numberedLanes returns a copy of the location that keeps only the lanes with a lane number. A lane
// closure names the closed lanes of the travel direction; a closed hard shoulder stays on the
// source record.
func numberedLanes(l datex2v3.LocationReferenceG) datex2v3.LocationReferenceG {
	l = clone(l)
	for _, nl := range networkLocations(l) {
		if spd := nl.SupplementaryPositionalDescription; spd != nil {
			for i := range spd.Carriageway {
				spd.Carriageway[i].Lane = slices.DeleteFunc(spd.Carriageway[i].Lane, func(ln datex2v3.Lane) bool { return ln.LaneNumber == nil })
			}
		}
	}
	return l
}
