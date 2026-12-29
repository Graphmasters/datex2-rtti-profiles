package importer

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/geo"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/loc"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/mdm"
)

var (
	info    = func(reason string) d2rt.Drop { return d2rt.Drop{Severity: diag.Info, Reason: reason} }
	warning = func(reason string) d2rt.Drop { return d2rt.Drop{Severity: diag.Warning, Reason: reason} }
)

// coreRules are the rules every profile shares: the DATEX II v2 to v3.7 conversion where the
// two models differ in more than names.
func coreRules(m *d2rt.Mapper, p Profile) {
	// Publication, situations and records: converted one by one, so that issues name them.
	m.Rule(datex2v2.SituationPublication{}, d2rt.MapRule{Members: map[string]string{"situation": ""}, After: situations})
	m.Rule(datex2v2.Situation{}, d2rt.MapRule{
		Members: map[string]string{"situationRecord": ""},
		Drop:    map[string]d2rt.Drop{"version": info("a v3.7 situation has no version")},
		After:   records,
	})
	// Language codes: v3.7 JSON allows only lower case.
	m.Rule(datex2v2.PayloadPublication{}, d2rt.MapRule{After: func(c *d2rt.MapCtx, src, dst reflect.Value) {
		lowerLang(c, &as[datex2v3.PayloadPublicationG](dst).PayloadPublicationBase().Lang)
	}})
	m.Rule(datex2v2.MultilingualStringValue{}, d2rt.MapRule{After: func(c *d2rt.MapCtx, src, dst reflect.Value) {
		lowerLang(c, &as[*datex2v3.MultilingualStringValue](dst).Lang)
	}})
	m.Rule(datex2v2.HeaderInformation{}, d2rt.MapRule{
		Members: map[string]string{"confidentiality": ""},
		Drop: map[string]d2rt.Drop{
			"urgency":        info("v3.7 has no urgency"),
			"areaOfInterest": info("v3.7 has no area of interest"),
		},
		After: headerConfidentiality,
	})
	m.Rule(datex2v2.SituationRecord{}, d2rt.MapRule{
		Members: map[string]string{"groupOfLocations": "locationReference", "management": ""},
		After:   recordCore,
	})
	m.Rule(datex2v2.OperatorAction{}, d2rt.MapRule{Target: func(c *d2rt.MapCtx, src reflect.Value) reflect.Type {
		return plainOperatorAction(c, src)
	}, After: plainOperatorActionAfter})
	m.Rule(datex2v2.Roadworks{}, d2rt.MapRule{Members: map[string]string{"roadworksDuration": "roadworksDurationClassification"}})
	// originalNumberOfLanes goes on the carriageway, trafficConstrictionType on the record: both by
	// recordCore.
	m.Rule(datex2v2.Impact{}, d2rt.MapRule{Members: map[string]string{"originalNumberOfLanes": "", "trafficConstrictionType": ""}})
	// Weeks of the month: see dayWeekMonth.
	m.Rule(datex2v2.DayWeekMonth{}, d2rt.MapRule{
		Target: func(_ *d2rt.MapCtx, src reflect.Value) reflect.Type {
			for _, w := range as[*datex2v2.DayWeekMonth](src).ApplicableWeek {
				if _, ok := dayInstances[w]; ok {
					return reflect.TypeOf(datex2v3.InstanceOfDayWithinMonth{})
				}
			}
			return nil
		},
		Members: map[string]string{"applicableWeek": ""},
		After:   dayWeekMonth,
	})

	// Causes: v3.7 has one Cause class for the managed and the other causes.
	causeTarget := func(*d2rt.MapCtx, reflect.Value) reflect.Type { return reflect.TypeOf(datex2v3.Cause{}) }
	m.Rule(datex2v2.ManagedCause{}, d2rt.MapRule{Target: causeTarget, Members: map[string]string{"managedCause": ""},
		After: func(_ *d2rt.MapCtx, src, dst reflect.Value) {
			if r := as[*datex2v2.ManagedCause](src).ManagedCause; r != nil {
				as[*datex2v3.Cause](dst).ManagedCause = managedCause(r.ID, r.Version).ManagedCause
			}
		}})
	m.Rule(datex2v2.NonManagedCause{}, d2rt.MapRule{Target: causeTarget, Members: map[string]string{"causeType": ""}, After: causeType})
	// Links between situations: v3.7 wraps the versioned reference in a SituationReference.
	m.Rule(datex2v2.SituationVersionedReference{}, d2rt.MapRule{Members: map[string]string{"id": "", "version": ""},
		After: func(_ *d2rt.MapCtx, src, dst reflect.Value) {
			r := as[*datex2v2.SituationVersionedReference](src)
			as[*datex2v3.SituationReference](dst).ObjectReference = datex2v3.SitSituationVersionedReference{
				VersionedReference: datex2v3.VersionedReference{ID: r.ID, Version: datex2v3.Ptr(r.Version)},
			}
		}})

	// Locations.
	m.Rule(datex2v2.Location{}, d2rt.MapRule{Members: map[string]string{"locationForDisplay": "coordinatesForDisplay"}})
	m.Rule(datex2v2.Linear{}, d2rt.MapRule{
		Target: func(_ *d2rt.MapCtx, src reflect.Value) reflect.Type {
			l := as[*datex2v2.Linear](src)
			if l.LinearWithinLinearElement != nil || iso19148Family(p) && len(additionalLinear(l)) > 0 {
				return reflect.TypeOf(datex2v3.SingleRoadLinearLocation{})
			}
			return reflect.TypeOf(datex2v3.LinearLocation{})
		},
		Drop: map[string]d2rt.Drop{
			"alertCLinear":       warning("ALERT-C locations are not converted"),
			"tpegLinearLocation": warning("TPEG locations are not converted"),
		},
	})
	m.Rule(datex2v2.Point{}, d2rt.MapRule{
		Target: func(*d2rt.MapCtx, reflect.Value) reflect.Type { return reflect.TypeOf(datex2v3.PointLocation{}) },
		Drop: map[string]d2rt.Drop{
			"alertCPoint":       warning("ALERT-C locations are not converted"),
			"tpegPointLocation": warning("TPEG locations are not converted"),
		},
	})
	m.Rule(datex2v2.Area{}, d2rt.MapRule{
		Target: func(*d2rt.MapCtx, reflect.Value) reflect.Type { return reflect.TypeOf(datex2v3.AreaLocation{}) },
		Drop: map[string]d2rt.Drop{
			"alertCArea":       warning("ALERT-C locations are not converted"),
			"tpegAreaLocation": warning("TPEG locations are not converted"),
		},
	})
	m.Rule(datex2v2.NonOrderedLocationGroupByList{}, d2rt.MapRule{
		Target:  func(*d2rt.MapCtx, reflect.Value) reflect.Type { return reflect.TypeOf(datex2v3.LocationGroupByList{}) },
		Members: map[string]string{"locationContainedInNonOrderedGroup": "locationContainedInGroup"},
	})
	m.Rule(datex2v2.PointDestination{}, d2rt.MapRule{Members: map[string]string{"point": "pointLocation"}})
	m.Rule(datex2v2.AreaDestination{}, d2rt.MapRule{Members: map[string]string{"area": "areaLocation"}})
	m.Rule(datex2v2.SupplementaryPositionalDescription{}, d2rt.MapRule{
		Members: map[string]string{"locationDescriptor": "", "affectedCarriagewayAndLanes": ""},
		After:   positionalDescription,
	})
	m.Rule(datex2v2.PointCoordinates{}, d2rt.MapRule{After: func(c *d2rt.MapCtx, src, dst reflect.Value) {
		if lat, lon, ok := pointCoordinates(c, p, as[*datex2v2.PointCoordinates](src)); ok {
			d := as[*datex2v3.PointCoordinates](dst)
			d.Latitude, d.Longitude = lat, lon
		}
	}})
	m.Rule(datex2v2.AreaExtension{}, d2rt.MapRule{Members: map[string]string{"areaExtended": ""}})
	m.Rule(datex2v2.Area{}, d2rt.MapRule{After: func(c *d2rt.MapCtx, src, dst reflect.Value) { areaExtended(c, p, src, dst) }})
	openlrRules(m)
	guideRules(m)
	extensionRules(m, p)
}

// profileExtensions are the typed extension members of the national profiles: the extension
// type, its member and the profiles whose rules convert it. The union decoder reads all of them;
// under another profile a member is foreign extension content and dropped with a warning.
var profileExtensions = []struct {
	v        any
	member   string
	profiles []Profile
}{
	{datex2v2.ImpactExtension{}, "impactExtended", []Profile{ProfileMDM, ProfileBID}},
	{datex2v2.OperatorActionExtension{}, "operatorActionExtended", []Profile{ProfileMDM, ProfileBID}},
	{datex2v2.RoadworksExtension{}, "roadworksExtended", []Profile{ProfileMDM, ProfileBID}},
	{datex2v2.CommentExtension{}, "commentExtended", []Profile{ProfileMDM, ProfileBID}},
	{datex2v2.LinearExtension{}, "linearExtended", []Profile{ProfileMDM, ProfileBID}},
	{datex2v2.LinearExtension{}, "extendedLinear", []Profile{ProfileTrafficMessages, ProfileStrategicRouting}},
	{datex2v2.PointExtension{}, "extendedPoint", []Profile{ProfileTrafficMessages, ProfileStrategicRouting}},
	{datex2v2.GeneralNetworkManagementExtension{}, "generalNetworkManagementExtended", []Profile{ProfileStrategicRouting}},
	{datex2v2.NonManagedCauseExtension{}, "nonManagedCauseExtended", []Profile{ProfileStrategicRouting}},
	{datex2v2.AreaExtension{}, "areaExtended", []Profile{ProfileStrategicRouting}},
}

// extensionRules handles the typed extension members of the national profiles under profile p.
func extensionRules(m *d2rt.Mapper, p Profile) {
	for _, x := range profileExtensions {
		if slices.Contains(x.profiles, p) {
			m.Rule(x.v, d2rt.MapRule{Members: map[string]string{x.member: ""}}) // the profile's rules convert it
			continue
		}
		m.Rule(x.v, d2rt.MapRule{Drop: map[string]d2rt.Drop{x.member: foreign(x.profiles[0], p)}})
	}
	// SituationExtended holds members of two profiles: MDM's overall situation and the TMC event
	// of the traffic messages profile.
	m.Rule(datex2v2.SituationExtension{}, d2rt.MapRule{Members: map[string]string{"situationExtended": ""}})
	m.Rule(datex2v2.Situation{}, d2rt.MapRule{After: func(c *d2rt.MapCtx, src, _ reflect.Value) {
		s := as[*datex2v2.Situation](src)
		if s.SituationExtension == nil || s.SituationExtension.SituationExtended == nil {
			return
		}
		e := s.SituationExtension.SituationExtended
		c.Push("situationExtension/situationExtended")
		defer c.Pop()
		if e.OverallSituation != nil && !mdmFamily(p) {
			dropped(c, "overallSituation", foreign(ProfileMDM, p))
		}
		switch {
		case e.TmcEvent == nil:
		case p == ProfileTrafficMessages:
			dropped(c, "tmcEvent", info("v3.7 has no TMC event; the profile requires the records to carry its information"))
		default:
			dropped(c, "tmcEvent", foreign(ProfileTrafficMessages, p))
		}
	}})
}

// lowerLang writes a language code in lower case, as the JSON schema of v3.7 requires; language
// codes do not depend on case.
func lowerLang(c *d2rt.MapCtx, lang *string) {
	if l := strings.ToLower(*lang); l != *lang {
		issuef(c, CodeLanguage, diag.Info, "language %q written as %q", *lang, l)
		*lang = l
	}
}

// foreign is the drop of typed extension content of profile owner under profile p.
func foreign(owner, p Profile) d2rt.Drop {
	return warning(fmt.Sprintf("content of profile %s, ignored under %s", owner, p))
}

// dropped reports a member dropped by a rule that handles it itself.
func dropped(c *d2rt.MapCtx, member string, d d2rt.Drop) {
	c.Push(member)
	issuef(c, d2rt.CodeDroppedMember, d.Severity, "%s dropped: %s", member, d.Reason)
	c.Pop()
}

// situations converts the situations of a publication one by one.
func situations(c *d2rt.MapCtx, src, dst reflect.Value) {
	s, d := as[*datex2v2.SituationPublication](src), as[*datex2v3.SituationPublication](dst)
	for i := range s.Situation {
		c.SituationID, c.RecordID = s.Situation[i].ID, ""
		c.Push(fmt.Sprintf("situation[%d]", i+1))
		if v := c.Convert(reflect.ValueOf(&s.Situation[i]), tSituation); v.IsValid() {
			d.Situation = append(d.Situation, *as[*datex2v3.Situation](v))
		}
		c.Pop()
	}
	c.SituationID = ""
}

// records converts the records of a situation one by one, each followed by the records derived
// from it. Records that their life cycle ended or cancelled are left out.
func records(c *d2rt.MapCtx, src, dst reflect.Value) {
	run := runOf(c)
	s, d := as[*datex2v2.Situation](src), as[*datex2v3.Situation](dst)
	run.closureCauses = closureCausesOf(s)
	defer func() { run.closureCauses = nil }()
	for i, rec := range s.SituationRecord {
		base := rec.SituationRecordBase()
		c.RecordID = base.ID
		c.Push(fmt.Sprintf("situationRecord[%d]", i+1))
		if lc := lifeCycle(base); lc != "" {
			issuef(c, CodeEnded, diag.Info, "left out: the record is %s", lc)
			c.Pop()
			continue
		}
		run.derived = nil
		if v := c.Convert(reflect.ValueOf(rec), tSituationRecord); v.IsValid() {
			d.SituationRecord = append(d.SituationRecord, as[datex2v3.SituationRecordG](v))
			d.SituationRecord = append(d.SituationRecord, run.derived...)
			for _, r := range run.derived {
				if run.derivedOf == nil {
					run.derivedOf = map[datex2v3.SituationRecordG]string{}
				}
				run.derivedOf[r] = base.ID
			}
		}
		run.derived = nil
		c.Pop()
	}
	c.RecordID = ""
}

func lifeCycle(r *datex2v2.SituationRecord) string {
	if r.Management == nil || r.Management.LifeCycleManagement == nil {
		return ""
	}
	lc := r.Management.LifeCycleManagement
	switch {
	case lc.Cancel != nil && *lc.Cancel:
		return "cancelled"
	case lc.End != nil && *lc.End:
		return "ended"
	default:
		return ""
	}
}

// recordCore places the original number of lanes and resolves locations without coordinates.
func recordCore(c *d2rt.MapCtx, src, dst reflect.Value) {
	run := runOf(c)
	s := as[datex2v2.SituationRecordG](src).SituationRecordBase()
	d := as[datex2v3.SituationRecordG](dst).SituationRecordBase()
	if s.Impact != nil && s.Impact.OriginalNumberOfLanes != nil {
		setOriginalLanes(c, d, *s.Impact.OriginalNumberOfLanes)
		if d.Impact != nil && reflect.ValueOf(d.Impact).Elem().IsZero() {
			d.Impact = nil // the impact held only the number of lanes, which is on the carriageway now
		}
	}
	if s.Impact != nil && s.Impact.TrafficConstrictionType != nil {
		v := *s.Impact.TrafficConstrictionType
		if te, ok := dst.Interface().(datex2v3.TrafficElementG); ok {
			if v.Valid() { // every v2 literal is a v3.7 literal
				te.TrafficElementBase().TrafficConstrictionType = datex2v3.E(datex2v3.TrafficConstrictionTypeEnum(v))
			} else {
				c.Push("impact/trafficConstrictionType")
				issuef(c, d2rt.CodeConvertEnum, diag.Error, "%q is not a literal of TrafficConstrictionTypeEnum", string(v))
				c.Pop()
			}
		} else {
			c.Push("impact")
			dropped(c, "trafficConstrictionType", warning("in v3.7 only traffic element records, such as accidents, obstructions and conditions, have a traffic constriction type"))
			c.Pop()
		}
	}
	if run.im.resolver != nil && s.GroupOfLocations != nil && !hasGeometry(d.LocationReference) {
		ctx := run.ctx
		if ctx == nil {
			ctx = context.Background()
		}
		loc, err := run.im.resolver.ResolveLocation(ctx, s.GroupOfLocations)
		switch {
		case err != nil:
			issuef(c, CodeNoGeometry, diag.Error, "the location resolver failed: %v", err)
		case loc != nil:
			d.LocationReference = loc
		}
	}
}

// setOriginalLanes records the number of lanes without the event on the main carriageway of every
// network location of a record.
func setOriginalLanes(c *d2rt.MapCtx, d *datex2v3.SituationRecord, n int) {
	locs := loc.NetworkLocations(d.LocationReference)
	if len(locs) == 0 {
		issuef(c, d2rt.CodeDroppedMember, diag.Info, "originalNumberOfLanes dropped: the record has no road location to carry it")
		return
	}
	for _, l := range locs {
		cw := mainCarriageway(l)
		if cw.OriginalNumberOfLanes == nil {
			cw.OriginalNumberOfLanes = datex2v3.Ptr(n)
		} else if *cw.OriginalNumberOfLanes != n {
			issuef(c, CodeLanes, diag.Warning, "original number of lanes %d differs from %d; kept %d", n, *cw.OriginalNumberOfLanes, *cw.OriginalNumberOfLanes)
		}
	}
}

// mainCarriageway returns the first carriageway of a location's positional description, creating
// a main carriageway if there is none.
func mainCarriageway(l *datex2v3.NetworkLocation) *datex2v3.Carriageway {
	if l.SupplementaryPositionalDescription == nil {
		l.SupplementaryPositionalDescription = &datex2v3.SupplementaryPositionalDescription{}
	}
	spd := l.SupplementaryPositionalDescription
	if len(spd.Carriageway) == 0 {
		spd.Carriageway = []datex2v3.Carriageway{{Carriageway: datex2v3.E(datex2v3.CarriagewayMainCarriageway)}}
	}
	return &spd.Carriageway[0]
}

// positionalDescription converts the location descriptors and affected lanes, which v3.7 splits
// differently.
func positionalDescription(c *d2rt.MapCtx, src, dst reflect.Value) {
	s := as[*datex2v2.SupplementaryPositionalDescription](src)
	d := as[*datex2v3.SupplementaryPositionalDescription](dst)
	for _, ld := range s.LocationDescriptor {
		if v := datex2v3.InfrastructureDescriptorEnum(ld); v.Valid() && d.InfrastructureDescriptor.Value == "" {
			d.InfrastructureDescriptor = datex2v3.E(v)
			continue
		}
		if v := datex2v3.RelativePositionOnCarriagewayEnum(ld); v.Valid() && d.PositionOnCarriageway.Value == "" {
			d.PositionOnCarriageway = datex2v3.E(v)
			continue
		}
		if v := datex2v3.GeographicCharacteristicEnum(ld); v.Valid() && d.GeographicDescriptor.Value == "" {
			d.GeographicDescriptor = datex2v3.E(v)
			continue
		}
		issuef(c, d2rt.CodeDroppedMember, diag.Warning, "locationDescriptor %s dropped: no free v3.7 descriptor takes it", ld)
	}
	for i, a := range s.AffectedCarriagewayAndLanes {
		c.Push(fmt.Sprintf("affectedCarriagewayAndLanes[%d]", i+1))
		cw := datex2v3.Carriageway{Carriageway: datex2v3.E(datex2v3.CarriagewayEnum(a.Carriageway))}
		if !cw.Carriageway.Value.Valid() {
			issuef(c, d2rt.CodeConvertEnum, diag.Error, "carriageway %s has no v3.7 counterpart", a.Carriageway)
		}
		for _, l := range a.Lane {
			if n, ok := laneNumber(string(l)); ok {
				cw.Lane = append(cw.Lane, datex2v3.Lane{LaneNumber: datex2v3.Ptr(n)})
				continue
			}
			if l == "allLanesCompleteCarriageway" {
				continue // the carriageway without lanes is the whole carriageway
			}
			if u := datex2v3.LaneEnum(l); u.Valid() {
				cw.Lane = append(cw.Lane, datex2v3.Lane{LaneUsage: datex2v3.E(u)})
				continue
			}
			issuef(c, d2rt.CodeConvertEnum, diag.Error, "lane %s has no v3.7 counterpart", l)
		}
		if a.LengthAffected != nil && d.LengthAffected == nil {
			d.LengthAffected = a.LengthAffected
		}
		if a.Footpath != nil {
			issuef(c, d2rt.CodeDroppedMember, diag.Info, "footpath dropped: v3.7 has no footpath flag")
		}
		d.Carriageway = append(d.Carriageway, cw)
		c.Pop()
	}
}

// laneNumber reads "lane1" to "lane9".
func laneNumber(s string) (int, bool) {
	if len(s) == 5 && s[:4] == "lane" && s[4] >= '1' && s[4] <= '9' {
		return int(s[4] - '0'), true
	}
	return 0, false
}

// pointCoordinates checks coordinates and returns their latitude and longitude. With flag
// point-coordinates-crs it reads latitude as northing and longitude as easting of a projected
// system.
func pointCoordinates(c *d2rt.MapCtx, p Profile, s *datex2v2.PointCoordinates) (lat, lon float64, ok bool) {
	if crs, ok := crsFlag(runOf(c), FlagPointCoordinatesCRS); ok {
		if s.Latitude >= -90 && s.Latitude <= 90 && s.Longitude >= -180 && s.Longitude <= 180 {
			issuef(c, CodeCoordinates, diag.Error, "%s %s look geographic, but flag %s says %s", formatCoord(s.Latitude), formatCoord(s.Longitude), FlagPointCoordinatesCRS, crs)
			return 0, 0, false
		}
		lat, lon, err := crs.ToLatLon(s.Longitude, s.Latitude)
		if err != nil {
			issuef(c, CodeCoordinates, diag.Error, "%v", err)
			return 0, 0, false
		}
		return round7(lat), round7(lon), true
	}
	if s.Latitude < -90 || s.Latitude > 90 || s.Longitude < -180 || s.Longitude > 180 {
		issuef(c, CodeCoordinates, diag.Error, "latitude %s, longitude %s are out of range; projected coordinates need flag %s", formatCoord(s.Latitude), formatCoord(s.Longitude), FlagPointCoordinatesCRS)
		return 0, 0, false
	}
	if german(p) && !geo.InGermanyArea(s.Latitude, s.Longitude) && geo.InGermanyArea(s.Longitude, s.Latitude) {
		issuef(c, CodeAxisOrder, diag.Error, "latitude %s and longitude %s look swapped", formatCoord(s.Latitude), formatCoord(s.Longitude))
		return 0, 0, false
	}
	return s.Latitude, s.Longitude, true
}

// plainOperatorAction types a plain OperatorAction, which is abstract in v3.7, by an action plan
// or, without one, by flag operator-action-fallback. The traffic messages profile uses an empty
// OperatorAction for messages of type "other" (Sonstiges) that are not about traffic; it becomes
// a GenericSituationRecord named other.
func plainOperatorAction(c *d2rt.MapCtx, src reflect.Value) reflect.Type {
	if src.Type().Elem() != reflect.TypeOf(datex2v2.OperatorAction{}) {
		return nil
	}
	if runOf(c).im.cfg.Profile == ProfileTrafficMessages {
		issuef(c, CodeOperatorOther, diag.Info, "plain OperatorAction typed as GenericSituationRecord other: the profile uses it for other messages")
		return reflect.TypeOf(datex2v3.GenericSituationRecord{})
	}
	if plan := actionPlanOf(c, as[*datex2v2.OperatorAction](src)); plan != nil {
		switch plan.Class {
		case mdm.ClassConstructionWorks:
			return reflect.TypeOf(datex2v3.ConstructionWorks{})
		case mdm.ClassLaneManagement:
			return reflect.TypeOf(datex2v3.RoadOrCarriagewayOrLaneManagement{})
		default:
			return reflect.TypeOf(datex2v3.MaintenanceWorks{})
		}
	}
	if f, ok := runOf(c).Flag(FlagOperatorActionFallback); ok && f == (FallbackFlag{MaintenanceWorks: true}) {
		issuef(c, CodeOperatorTyped, diag.Info, "plain OperatorAction typed as MaintenanceWorks roadworks by flag %s", FlagOperatorActionFallback)
		return reflect.TypeOf(datex2v3.MaintenanceWorks{})
	}
	switch code := as[*datex2v2.OperatorAction](src).ActionPlanIdentifier; {
	case runOf(c).im.cfg.Profile != ProfileMDM:
		issuef(c, CodeActionPlan, diag.Error, "a plain OperatorAction is abstract in v3.7, and only MDM Baustellen types it by its action plan code, not %s; flag %s can type it", runOf(c).im.cfg.Profile, FlagOperatorActionFallback)
	case code == nil:
		issuef(c, CodeActionPlan, diag.Error, "a plain OperatorAction is abstract in v3.7 and has no action plan code to type it by; flag %s can type it", FlagOperatorActionFallback)
	default:
		issuef(c, CodeActionPlan, diag.Error, "a plain OperatorAction is abstract in v3.7 and its action plan code %q is not in the MDM table; flag %s can type it", *code, FlagOperatorActionFallback)
	}
	return d2rt.SkipTarget
}

// plainOperatorActionAfter fills the type member of a typed plain OperatorAction.
func plainOperatorActionAfter(c *d2rt.MapCtx, src, dst reflect.Value) {
	if src.Type().Elem() != reflect.TypeOf(datex2v2.OperatorAction{}) {
		return
	}
	plan := actionPlanOf(c, as[*datex2v2.OperatorAction](src))
	if plan == nil {
		plan = &mdm.ActionPlan{Class: mdm.ClassMaintenanceWorks, Value: "roadworks"} // the fallback
	}
	switch d := dst.Interface().(type) {
	case *datex2v3.GenericSituationRecord:
		d.GenericSituationRecordName = "other"
		return
	case *datex2v3.ConstructionWorks:
		d.ConstructionWorkType = datex2v3.E(datex2v3.ConstructionWorkTypeEnum(plan.Value))
	case *datex2v3.MaintenanceWorks:
		d.RoadMaintenanceType = []datex2v3.Ext[datex2v3.RoadMaintenanceTypeEnum]{datex2v3.E(datex2v3.RoadMaintenanceTypeEnum(plan.Value))}
	case *datex2v3.RoadOrCarriagewayOrLaneManagement:
		d.RoadOrCarriagewayOrLaneManagementType = datex2v3.E(datex2v3.RoadOrCarriagewayOrLaneManagementTypeEnum(plan.Value))
		if d.ComplianceOption.Value == "" {
			d.ComplianceOption = datex2v3.E(datex2v3.ComplianceOptionMandatory)
		}
		if plan.Subject != "" {
			issuef(c, d2rt.CodeDroppedMember, diag.Info, "subject %s of action plan %s dropped: a RoadOrCarriagewayOrLaneManagement has no subjects", plan.Subject, plan.Name)
		}
	}
	if rw, ok := dst.Interface().(datex2v3.RoadworksG); ok {
		b := rw.RoadworksBase()
		if plan.Subject != "" && b.Subjects == nil {
			b.Subjects = &datex2v3.Subjects{SubjectTypeOfWorks: datex2v3.E(datex2v3.SubjectTypeOfWorksEnum(plan.Subject))}
		}
		if plan.Urgent {
			b.UrgentRoadworks = datex2v3.Ptr(true)
		}
	}
}

// dayInstances maps the v2 weeks of the month to v3.7 instances of a weekday within the month.
// v2 counts the weeks from the first of the month: its first week is days 1 to 7, and its fifth
// week has at most three days. The n-th instance of a weekday falls into exactly that week, so the
// n-th week on given weekdays is the n-th instance of each of them. v3.7 CalendarWeekWithinMonth
// counts calendar weeks from Monday instead, which do not match.
var dayInstances = map[datex2v2.WeekOfMonthEnum]datex2v3.InstanceOfDayEnum{
	datex2v2.WeekOfMonthFirstWeekOfMonth:  datex2v3.InstanceOfDayFirstInstance,
	datex2v2.WeekOfMonthSecondWeekOfMonth: datex2v3.InstanceOfDaySecondInstance,
	datex2v2.WeekOfMonthThirdWeekOfMonth:  datex2v3.InstanceOfDayThirdInstance,
	datex2v2.WeekOfMonthFourthWeekOfMonth: datex2v3.InstanceOfDayFourthInstance,
	datex2v2.WeekOfMonthFifthWeekOfMonth:  datex2v3.InstanceOfDayFifthInstance,
}

// weekdays are the days of the week, in the order of the schemas.
var weekdays = []datex2v3.DayEnum{
	datex2v3.DayMonday, datex2v3.DayTuesday, datex2v3.DayWednesday, datex2v3.DayThursday,
	datex2v3.DayFriday, datex2v3.DaySaturday, datex2v3.DaySunday,
}

// dayWeekMonth turns the weeks of the month of a v2 DayWeekMonth into the instances of an
// InstanceOfDayWithinMonth (see dayInstances). An instance needs a weekday, so a period without
// days gets all seven: the first instance of every weekday is the first week of the month.
func dayWeekMonth(c *d2rt.MapCtx, src, dst reflect.Value) {
	s := as[*datex2v2.DayWeekMonth](src)
	if len(s.ApplicableWeek) == 0 {
		return
	}
	d, typed := dst.Interface().(*datex2v3.InstanceOfDayWithinMonth)
	for _, w := range s.ApplicableWeek {
		i, ok := dayInstances[w]
		if !ok || !typed {
			dropped(c, "applicableWeek", warning(fmt.Sprintf("%q is not a week of the month", w)))
			continue
		}
		d.ApplicableInstanceOfDayWithinMonth = append(d.ApplicableInstanceOfDayWithinMonth, datex2v3.E(i))
	}
	if typed && len(d.ApplicableDay) == 0 {
		for _, w := range weekdays {
			d.ApplicableDay = append(d.ApplicableDay, datex2v3.E(w))
		}
		issuef(c, CodePeriod, diag.Info, "applicableWeek without applicableDay: all seven days written, as each instance names a weekday")
	}
}

// roadNameRules copy the road names and numbers of the linear referencing into the road
// information of the location. The RTTI profile has no linear referencing, so without the copy
// its output would have no road names where only the linear elements name the road.
func roadNameRules(m *d2rt.Mapper) {
	m.Rule(datex2v2.Linear{}, d2rt.MapRule{After: linearRoadNames})
	m.Rule(datex2v2.Point{}, d2rt.MapRule{After: linearRoadNames})
}

// linearRoadNames writes the distinct road names and numbers of the linear elements of a
// location as its roadInformation, unless the location has road information already. A name or a
// number alone is left out when another element gives it together with a number or a name.
func linearRoadNames(c *d2rt.MapCtx, _, dst reflect.Value) {
	var elements []datex2v3.LinearElementG
	switch d := dst.Interface().(type) {
	case *datex2v3.SingleRoadLinearLocation:
		for _, l := range d.LinearWithinLinearElement {
			elements = append(elements, l.LinearElement)
		}
	case *datex2v3.PointLocation:
		for _, p := range d.PointAlongLinearElement {
			elements = append(elements, p.LinearElement)
		}
	}
	nl := as[datex2v3.NetworkLocationG](dst).NetworkLocationBase()
	if len(elements) == 0 || nl.SupplementaryPositionalDescription != nil && len(nl.SupplementaryPositionalDescription.RoadInformation) > 0 {
		return
	}
	lang := strings.ToLower(runOf(c).lang)
	var roads [][2]string // name, number
	for _, e := range elements {
		if e == nil {
			continue
		}
		le := e.LinearElementBase()
		road := [2]string{le.RoadName.Text(lang), ""}
		if le.RoadNumber != nil {
			road[1] = *le.RoadNumber
		}
		if road != [2]string{} && !slices.Contains(roads, road) {
			roads = append(roads, road)
		}
	}
	var infos []datex2v3.RoadInformationG
	for _, road := range roads {
		if slices.ContainsFunc(roads, func(o [2]string) bool {
			return o != road && (road[0] == "" || road[0] == o[0]) && (road[1] == "" || road[1] == o[1])
		}) {
			continue
		}
		ri := &datex2v3.RoadInformation{}
		if road[0] != "" {
			ri.RoadName = datex2v3.Ptr(road[0])
		}
		if road[1] != "" {
			ri.RoadNumber = datex2v3.Ptr(road[1])
		}
		infos = append(infos, ri)
	}
	if len(infos) == 0 {
		return
	}
	if nl.SupplementaryPositionalDescription == nil {
		nl.SupplementaryPositionalDescription = &datex2v3.SupplementaryPositionalDescription{}
	}
	nl.SupplementaryPositionalDescription.RoadInformation = infos
}

// causeType converts the type of a cause. A v2 type that v3.7 does not have, such as congestion,
// becomes _extended with the v2 literal as the extended value: the conversion guide copies all
// types and names no replacement.
func causeType(c *d2rt.MapCtx, src, dst reflect.Value) {
	v := as[*datex2v2.NonManagedCause](src).CauseType
	if v == nil {
		return
	}
	c.Push("causeType")
	defer c.Pop()
	d := as[*datex2v3.Cause](dst)
	switch t := datex2v3.CauseTypeEnum(*v); {
	case !v.Valid():
		issuef(c, d2rt.CodeConvertEnum, diag.Error, "%q is not a literal of CauseTypeEnum", string(*v))
	case t.Valid():
		d.CauseType = datex2v3.E(t)
	default:
		d.CauseType = datex2v3.Ext[datex2v3.CauseTypeEnum]{Value: datex2v3.CauseTypeExtended, Extended: string(*v)}
		issuef(c, d2rt.CodeConvertEnum, diag.Info, "causeType %s has no v3.7 literal; written as _extended with that value", *v)
	}
}

// headerConfidentiality converts the confidentiality of a header. v3.7 has no literals
// restrictedToAuthoritiesTrafficOperatorsAndPublishers and
// restrictedToAuthoritiesTrafficOperatorsAndVms; they become _extended with the v2 literal as
// the extended value, so that the conversion neither widens nor narrows who may use the content.
func headerConfidentiality(c *d2rt.MapCtx, src, dst reflect.Value) {
	v := as[*datex2v2.HeaderInformation](src).Confidentiality
	if v == "" {
		return
	}
	c.Push("confidentiality")
	defer c.Pop()
	d := as[*datex2v3.HeaderInformation](dst)
	switch t := datex2v3.ConfidentialityValueEnum(v); {
	case !v.Valid():
		issuef(c, d2rt.CodeConvertEnum, diag.Error, "%q is not a literal of ConfidentialityValueEnum", string(v))
	case t.Valid():
		d.Confidentiality = datex2v3.E(t)
	default:
		d.Confidentiality = datex2v3.Ext[datex2v3.ConfidentialityValueEnum]{Value: datex2v3.ConfidentialityValueExtended, Extended: string(v)}
		issuef(c, d2rt.CodeConvertEnum, diag.Info, "confidentiality %s has no v3.7 literal; written as _extended with that value", v)
	}
}
