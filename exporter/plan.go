package exporter

import (
	"reflect"
	"slices"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/loc"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/mdm"
)

// managementType shortens the name of the v3.7 enumeration.
type managementType = datex2v3.RoadOrCarriagewayOrLaneManagementTypeEnum

// mdmTypes are the management types the profile has, and what the closures and restrictions it does
// not have become. A type that is not in the map is outside the subject of the profile.
var mdmTypes = map[managementType]managementType{
	datex2v3.RoadOrCarriagewayOrLaneManagementTypeRoadClosed:                    datex2v3.RoadOrCarriagewayOrLaneManagementTypeRoadClosed,
	datex2v3.RoadOrCarriagewayOrLaneManagementTypeCarriagewayClosures:           datex2v3.RoadOrCarriagewayOrLaneManagementTypeCarriagewayClosures,
	datex2v3.RoadOrCarriagewayOrLaneManagementTypeLanesDeviated:                 datex2v3.RoadOrCarriagewayOrLaneManagementTypeLanesDeviated,
	datex2v3.RoadOrCarriagewayOrLaneManagementTypeNewRoadworksLayout:            datex2v3.RoadOrCarriagewayOrLaneManagementTypeNewRoadworksLayout,
	datex2v3.RoadOrCarriagewayOrLaneManagementTypeOther:                         datex2v3.RoadOrCarriagewayOrLaneManagementTypeOther,
	datex2v3.RoadOrCarriagewayOrLaneManagementTypeClosedPermanentlyForTheWinter: datex2v3.RoadOrCarriagewayOrLaneManagementTypeRoadClosed,
	datex2v3.RoadOrCarriagewayOrLaneManagementTypeLaneClosures:                  datex2v3.RoadOrCarriagewayOrLaneManagementTypeOther,
	datex2v3.RoadOrCarriagewayOrLaneManagementTypeOvernightClosures:             datex2v3.RoadOrCarriagewayOrLaneManagementTypeOther,
	datex2v3.RoadOrCarriagewayOrLaneManagementTypeIntermittentShortTermClosures: datex2v3.RoadOrCarriagewayOrLaneManagementTypeOther,
	datex2v3.RoadOrCarriagewayOrLaneManagementTypeNarrowLanes:                   datex2v3.RoadOrCarriagewayOrLaneManagementTypeOther,
	datex2v3.RoadOrCarriagewayOrLaneManagementTypeContraflow:                    datex2v3.RoadOrCarriagewayOrLaneManagementTypeOther,
	datex2v3.RoadOrCarriagewayOrLaneManagementTypeSingleAlternateLineTraffic:    datex2v3.RoadOrCarriagewayOrLaneManagementTypeOther,
	datex2v3.RoadOrCarriagewayOrLaneManagementTypeWeightRestrictionInOperation:  datex2v3.RoadOrCarriagewayOrLaneManagementTypeOther,
	datex2v3.RoadOrCarriagewayOrLaneManagementTypeHeightRestrictionInOperation:  datex2v3.RoadOrCarriagewayOrLaneManagementTypeOther,
}

// recordPlan says how one record is written: with which lanes, and which limits. The limits come from
// the record's own vehicle characteristics and from the records folded into it.
type recordPlan struct {
	record         datex2v3.SituationRecordG
	index          int // position in the situation, from 1
	lanes          lanePlan
	speed          *float64
	weight, height *float64
	weightType     datex2v3.WeightTypeEnum // what weight means
	absorbed       bool                    // another record is folded into this one
	folded         bool                    // this record is folded into another one
}

func operatorAction(r datex2v3.SituationRecordG) *datex2v3.OperatorAction {
	if oa, ok := r.(datex2v3.OperatorActionG); ok {
		return oa.OperatorActionBase()
	}
	return nil
}

// plan selects the records of a situation the profile is about and folds records into the one they
// were derived from.
func plan(c *d2rt.MapCtx, s *datex2v3.Situation) []*recordPlan {
	run := runOf(c)
	var plans []*recordPlan
	byID := map[string]*recordPlan{}
	for i, r := range s.SituationRecord {
		inScope := false
		switch v := r.(type) {
		case *datex2v3.ConstructionWorks, *datex2v3.MaintenanceWorks, *datex2v3.SpeedManagement:
			inScope = true
		case *datex2v3.RoadOrCarriagewayOrLaneManagement:
			_, inScope = mdmTypes[v.RoadOrCarriagewayOrLaneManagementType.Value]
		}
		if !inScope {
			at(c, r, i+1, func() {
				reason := describe(r) + " is neither roadworks nor a closure"
				issuef(c, CodeScope, diag.Warning, "left out: %s", reason)
				run.rep.Dropped = append(run.rep.Dropped, diag.Dropped{SituationID: s.ID, RecordID: c.RecordID, Reason: reason})
			})
			continue
		}
		p := &recordPlan{record: r, index: i + 1}
		plans = append(plans, p)
		byID[r.SituationRecordBase().ID] = p
	}
	// Lanes first: folding compares with them.
	for _, p := range plans {
		at(c, p.record, p.index, func() { p.lanes = readLanes(c, p.record) })
	}
	kept := plans[:0]
	for _, p := range plans {
		if src := byID[causeOf(p.record)]; src != nil && src != p && fold(src, p) {
			at(c, p.record, p.index, func() {
				issuef(c, CodeFolded, diag.Info, "%s written into record %s, its cause", describe(p.record), src.record.SituationRecordBase().ID)
			})
			continue
		}
		kept = append(kept, p)
	}
	return kept
}

// at runs fn with the context at a record.
func at(c *d2rt.MapCtx, r datex2v3.SituationRecordG, index int, fn func()) {
	c.RecordID = r.SituationRecordBase().ID
	c.Push(recordStep(index))
	fn()
	c.Pop()
	c.RecordID = ""
}

// describe names a record by its class and, for a management, its type.
func describe(r datex2v3.SituationRecordG) string {
	name := reflect.TypeOf(r).Elem().Name()
	if m, ok := r.(*datex2v3.RoadOrCarriagewayOrLaneManagement); ok {
		name += " " + string(m.RoadOrCarriagewayOrLaneManagementType.Value)
	}
	return name
}

// causeOf returns the id of the record a record names as its cause, or "".
func causeOf(r datex2v3.SituationRecordG) string {
	b := r.SituationRecordBase()
	if b.Cause == nil || b.Cause.ManagedCause == nil {
		return ""
	}
	return b.Cause.ManagedCause.ObjectReference.ID
}

// fold writes record p into src if src can carry all that p says: p is a limit, a lane closure or a
// lane layout, at the same place and time, and says nothing else. The importer derives such records
// from MDM content; those of other publishers fold under the same conditions.
func fold(src, p *recordPlan) bool {
	if src.folded || p.absorbed || !onlyMeasure(p.record, src.record) {
		return false
	}
	ok := false
	switch v := p.record.(type) {
	case *datex2v3.SpeedManagement:
		ok = foldSpeed(src, v)
	case *datex2v3.RoadOrCarriagewayOrLaneManagement:
		ok = foldManagement(src, p, v)
	}
	if ok {
		src.absorbed, p.folded = true, true
	}
	return ok
}

// onlyMeasure reports whether a record says nothing beyond its measure that its source does not say
// too: it removes what both have in common and what describes the measure, and nothing may be left.
func onlyMeasure(r, source datex2v3.SituationRecordG) bool {
	so := operatorAction(source)
	rest := d2rt.Clone(r)
	oa := operatorAction(rest)
	if so == nil || oa == nil ||
		oa.ProbabilityOfOccurrence.Value != so.ProbabilityOfOccurrence.Value || oa.OperatorActionStatus.Value != so.OperatorActionStatus.Value ||
		oa.Source != nil && !reflect.DeepEqual(oa.Source, so.Source) ||
		!reflect.DeepEqual(oa.Validity, so.Validity) ||
		!reflect.DeepEqual(loc.WithoutLanes(oa.LocationReference), loc.WithoutLanes(so.LocationReference)) {
		return false
	}
	*oa = datex2v3.OperatorAction{
		SituationRecord: datex2v3.SituationRecord{
			SituationRecordCreationReference: oa.SituationRecordCreationReference, ConfidentialityOverride: oa.ConfidentialityOverride,
			Severity: oa.Severity, SafetyRelatedMessage: oa.SafetyRelatedMessage, Impact: oa.Impact,
			GeneralPublicComment: oa.GeneralPublicComment, NonGeneralPublicComment: oa.NonGeneralPublicComment, UrlLink: oa.UrlLink,
			InformationManagerOverride: oa.InformationManagerOverride, ImpactOnOppositeDirection: oa.ImpactOnOppositeDirection,
			SituationRecordExtension: oa.SituationRecordExtension,
		},
		ActionOrigin: oa.ActionOrigin, ActionPlanIdentifier: oa.ActionPlanIdentifier, OperatorActionExtension: oa.OperatorActionExtension,
	}
	nm, ok := rest.(datex2v3.NetworkManagementG)
	if !ok {
		return false
	}
	n := nm.NetworkManagementBase()
	if n.ComplianceOption.Value != "" && n.ComplianceOption.Value != datex2v3.ComplianceOptionMandatory {
		return false // MDM limits are mandatory
	}
	n.ComplianceOption = datex2v3.Ext[datex2v3.ComplianceOptionEnum]{}
	n.ForVehiclesWithCharacteristicsOf = nil // foldManagement and foldSpeed read them
	switch v := rest.(type) {
	case *datex2v3.SpeedManagement:
		v.SpeedManagementType, v.TemporarySpeedLimit = datex2v3.Ext[datex2v3.SpeedManagementTypeEnum]{}, nil
	case *datex2v3.RoadOrCarriagewayOrLaneManagement:
		v.RoadOrCarriagewayOrLaneManagementType = datex2v3.Ext[datex2v3.RoadOrCarriagewayOrLaneManagementTypeEnum]{}
	}
	return reflect.ValueOf(rest).Elem().IsZero()
}

func foldSpeed(src *recordPlan, v *datex2v3.SpeedManagement) bool {
	if v.TemporarySpeedLimit == nil || src.speed != nil || !forAll(&v.NetworkManagement) || src.speedRecord() ||
		v.SpeedManagementType.Value != "" && v.SpeedManagementType.Value != datex2v3.SpeedManagementTypeSpeedRestrictionInOperation {
		return false
	}
	src.speed = v.TemporarySpeedLimit
	return true
}

func foldManagement(src, p *recordPlan, m *datex2v3.RoadOrCarriagewayOrLaneManagement) bool {
	lim, readable := limitsOf(m.ForVehiclesWithCharacteristicsOf)
	if !readable {
		return false
	}
	lanes := src.lanes
	switch m.RoadOrCarriagewayOrLaneManagementType.Value {
	case datex2v3.RoadOrCarriagewayOrLaneManagementTypeWeightRestrictionInOperation:
		if lim.weight == nil || lim.height != nil || src.weight != nil {
			return false
		}
		src.weight, src.weightType = lim.weight, lim.weightType
		return true
	case datex2v3.RoadOrCarriagewayOrLaneManagementTypeHeightRestrictionInOperation:
		if lim.height == nil || lim.weight != nil || src.height != nil {
			return false
		}
		src.height = lim.height
		return true
	default:
	}
	if lim != (limits{}) || !lanes.known() {
		return false
	}
	switch m.RoadOrCarriagewayOrLaneManagementType.Value {
	case datex2v3.RoadOrCarriagewayOrLaneManagementTypeLaneClosures:
		return len(p.lanes.listed) > 0 && slices.Equal(p.lanes.listed, lanes.info.Closed)
	case datex2v3.RoadOrCarriagewayOrLaneManagementTypeRoadClosed:
		return len(lanes.info.Closed) > 0 && lanes.info.Operational == 0
	case datex2v3.RoadOrCarriagewayOrLaneManagementTypeSingleAlternateLineTraffic:
		return lanes.info.Alternating
	case datex2v3.RoadOrCarriagewayOrLaneManagementTypeContraflow:
		return lanes.info.Contraflow
	default:
		return false
	}
}

func (p *recordPlan) speedRecord() bool {
	_, ok := p.record.(*datex2v3.SpeedManagement)
	return ok
}

type limits struct {
	weight, height *float64
	weightType     datex2v3.WeightTypeEnum
}

// limitsOf reads vehicle characteristics that MDM can express: none, any vehicle, or vehicles above a
// weight or a height. ok is false for everything else.
func limitsOf(vcs []datex2v3.VehicleCharacteristics) (l limits, ok bool) {
	for i := range vcs {
		vc := vcs[i] // a copy, from which the characteristics that were read are removed
		for _, t := range vc.VehicleType {
			if t.Value != datex2v3.VehicleTypeAnyVehicle {
				return limits{}, false
			}
		}
		if len(vc.GrossWeightCharacteristic) > 1 || len(vc.HeightCharacteristic) > 1 || len(vc.GrossWeightCharacteristic) > 0 && len(vc.HeightCharacteristic) > 0 {
			return limits{}, false // several characteristics of one entry hold together
		}
		for _, w := range vc.GrossWeightCharacteristic {
			if w.ComparisonOperator.Value != datex2v3.ComparisonOperatorGreaterThan || l.weight != nil {
				return limits{}, false
			}
			l.weight, l.weightType = datex2v3.Ptr(w.GrossVehicleWeight), w.TypeOfWeight.Value
		}
		for _, h := range vc.HeightCharacteristic {
			if h.ComparisonOperator.Value != datex2v3.ComparisonOperatorGreaterThan || l.height != nil {
				return limits{}, false
			}
			l.height = datex2v3.Ptr(h.VehicleHeight)
		}
		if len(vcs) > 1 && len(vc.GrossWeightCharacteristic)+len(vc.HeightCharacteristic) == 0 {
			return limits{}, false
		}
		vc.VehicleType, vc.GrossWeightCharacteristic, vc.HeightCharacteristic = nil, nil, nil
		if !reflect.ValueOf(vc).IsZero() {
			return limits{}, false
		}
	}
	return l, true
}

// forAll reports whether a measure applies to all vehicles and all traffic.
func forAll(n *datex2v3.NetworkManagement) bool {
	l, ok := limitsOf(n.ForVehiclesWithCharacteristicsOf)
	return ok && l == limits{} && len(n.ApplicableForTrafficType) == 0
}

// lanePlan holds the lanes of a record: the lane code to write and its meaning.
type lanePlan struct {
	code string
	info mdm.LaneInfo
	namedLanes
	mixed bool // the locations of the record differ in their lanes; namedLanes are those of the first
}

// namedLanes are the lanes a location names on its first carriageway.
type namedLanes struct {
	listed   []int // the lane numbers, ascending
	shoulder bool  // the hard shoulder
	other    bool  // something else, such as a lane by its usage
	original *int  // the original number of lanes
}

func (l lanePlan) known() bool { return l.code != "" }

func lanesOf(nl *datex2v3.NetworkLocation) namedLanes {
	var l namedLanes
	if nl.SupplementaryPositionalDescription == nil || len(nl.SupplementaryPositionalDescription.Carriageway) == 0 {
		return l
	}
	cw := nl.SupplementaryPositionalDescription.Carriageway[0]
	l.original = cw.OriginalNumberOfLanes
	for _, ln := range cw.Lane {
		switch {
		case ln.LaneNumber != nil:
			l.listed = append(l.listed, *ln.LaneNumber)
		case ln.LaneUsage.Value == datex2v3.LaneHardShoulder:
			l.shoulder = true
		default:
			l.other = true
		}
	}
	slices.Sort(l.listed)
	return l
}

// readLanes takes the lane code from the extension the importer keeps it in, or builds one.
func readLanes(c *d2rt.MapCtx, r datex2v3.SituationRecordG) lanePlan {
	b := r.SituationRecordBase()
	var l lanePlan
	for i, nl := range loc.NetworkLocations(b.LocationReference) {
		if n := lanesOf(nl); i == 0 {
			l.namedLanes = n
		} else if !reflect.DeepEqual(n, l.namedLanes) {
			l.mixed = true
		}
	}
	var operational *int
	if b.Impact != nil {
		operational = b.Impact.NumberOfOperationalLanes
		c.Push("impact")
		defer c.Pop()
		code, others := mdm.LaneCodeOf(b.Impact.ImpactExtension)
		if others {
			issuef(c, d2rt.CodeDroppedExtension, diag.Warning, "extension content other than the lane code dropped")
		}
		if code != "" {
			info, _, err := mdm.DecodeLanes(code)
			switch {
			case err != nil:
				issuef(c, CodeLanes, diag.Warning, "the lane code of the extension is not used: %v", err)
			case operational != nil && *operational != info.Operational:
				issuef(c, CodeLanes, diag.Warning, "the lane code %q of the extension is not used: it has %d operational lanes, the record says %d", code, info.Operational, *operational)
			default:
				l.code, l.info = code, info
				if (len(l.listed) > 0 || l.shoulder) && !l.redundant() {
					issuef(c, CodeLanes, diag.Warning, "the lanes on the carriageway differ from the lane code %q; both are written", code)
				}
				return l
			}
		}
	}
	return buildLanes(c, r, l, operational)
}

// redundant reports whether the lane code says the same as the lanes named on the carriageway.
func (l lanePlan) redundant() bool {
	return l.known() && !l.other && !l.mixed && slices.Equal(l.listed, l.info.Closed) && l.shoulder == l.info.ShoulderClosed
}
