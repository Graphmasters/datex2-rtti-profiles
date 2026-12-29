package importer

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

var (
	tMultilingual = reflect.TypeOf(datex2v3.MultilingualString{})
	tLocation     = reflect.TypeOf((*datex2v3.LocationG)(nil)).Elem()
	tItinerary    = reflect.TypeOf((*datex2v3.ItineraryG)(nil)).Elem()
	tPoint        = reflect.TypeOf((*datex2v3.PointLocationG)(nil)).Elem()
	tVehicleChars = reflect.TypeOf(datex2v3.VehicleCharacteristics{})
)

// shareTolerance is how far, in percentage points, the shares of a vehicle set may miss 100.
const shareTolerance = 0.01

// strategicRoutingRules are the rules of profile strategic-routing-01-00-00 ("StrategicRouting"
// 01-00-00). Its records are GeneralNetworkManagement records whose extension holds a
// StrategicRouteManagement: trigger areas, an original route and alternative routes with shares
// per vehicle class. v3.7 keeps the GeneralNetworkManagement record and carries the routes in the
// enhanced rerouting of DATEX II Part 8 (reroutingManagementEnhanced), as the German v3 profile
// "DATEX II Profil Strategien" 01-00-00 does. The profile's ISO 19148 linear referencing is that
// of the traffic messages profile.
func strategicRoutingRules(m *d2rt.Mapper) {
	trafficMessagesRules(m)
	m.Rule(datex2v2.GeneralNetworkManagement{}, d2rt.MapRule{After: generalNetworkManagementExtended})
	m.Rule(datex2v2.NonManagedCause{}, d2rt.MapRule{After: causeTypeExtended})
}

// generalNetworkManagementExtended converts the extension of a GeneralNetworkManagement record.
func generalNetworkManagementExtended(c *d2rt.MapCtx, src, dst reflect.Value) {
	s := as[*datex2v2.GeneralNetworkManagement](src)
	if s.GeneralNetworkManagementExtension == nil || s.GeneralNetworkManagementExtension.GeneralNetworkManagementExtended == nil {
		return
	}
	d := as[*datex2v3.GeneralNetworkManagement](dst)
	c.Push("generalNetworkManagementExtension/generalNetworkManagementExtended")
	defer c.Pop()
	switch e := s.GeneralNetworkManagementExtension.GeneralNetworkManagementExtended.(type) {
	case *datex2v2.StrategicRouteManagement:
		if d.NetworkManagementExtension == nil {
			d.NetworkManagementExtension = &datex2v3.NetworkManagementExtension{}
		}
		d.NetworkManagementExtension.ReroutingManagementEnhanced = strategicRoutes(c, e)
	case *datex2v2.TrafficSignalManagement:
		if d.NetworkManagementExtension == nil {
			d.NetworkManagementExtension = &datex2v3.NetworkManagementExtension{}
		}
		d.NetworkManagementExtension.CapacityManagement = trafficSignalManagement(c, e)
	default:
		issuef(c, d2rt.CodeDroppedExtension, diag.Warning, "%T dropped: not converted", e)
	}
}

// signalActions maps the type of a traffic signal management onto the action of a v3.7 capacity
// management measure.
var signalActions = map[datex2v2.TrafficSignalManagementTypeEnum]datex2v3.CapacityManagementActionEnum{
	datex2v2.TrafficSignalManagementTypeExtendedGreenPeriod:        datex2v3.CapacityManagementActionModifiedGreenPeriod,
	datex2v2.TrafficSignalManagementTypeSynchronizedTrafficSignals: datex2v3.CapacityManagementActionSynchronizedTrafficSignals,
	datex2v2.TrafficSignalManagementTypeOther:                      datex2v3.CapacityManagementActionOther,
}

// trafficSignalManagement converts a TrafficSignalManagement into a v3.7 capacity management with
// one signal measure. Both models give green times in seconds and speeds in km/h.
func trafficSignalManagement(c *d2rt.MapCtx, s *datex2v2.TrafficSignalManagement) *datex2v3.CapacityManagement {
	m := datex2v3.CapacityManagementMeasure{
		Measure:                    datex2v3.Ext[datex2v3.CapacityManagementMeasureEnum]{Value: datex2v3.CapacityManagementMeasureSignalMeasures},
		DefaultGreenTimeAdjustment: s.AdditionalGreenTime,
		RecommendedSpeed:           s.RecommendedSpeed,
	}
	if a, ok := signalActions[s.TrafficSignalManagementType]; ok {
		m.Action = []datex2v3.Ext[datex2v3.CapacityManagementActionEnum]{{Value: a}}
	} else {
		c.Push("trafficSignalManagementType")
		issuef(c, d2rt.CodeConvertEnum, diag.Error, "%q is not a literal of TrafficSignalManagementTypeEnum", string(s.TrafficSignalManagementType))
		c.Pop()
	}
	for i := range s.TrafficSignal {
		ts := &s.TrafficSignal[i].TrafficSignal
		c.Push(fmt.Sprintf("trafficSignal[%d]/trafficSignal", i+1))
		sig := datex2v3.TrafficSignal{Index: s.TrafficSignal[i].Index, GreenTimeAdjustmentOverride: ts.AdditionalGreenTimeOverwrite}
		if ts.MidpointOfJunction != nil {
			c.Push("midpointOfJunction")
			if v := c.Convert(reflect.ValueOf(ts.MidpointOfJunction), tPoint); v.IsValid() {
				sig.NotionalMidPoint = as[datex2v3.PointLocationG](v)
			}
			c.Pop()
		}
		extensionDropped(c, "trafficSignalExtension", ts.TrafficSignalExtension)
		m.TrafficSignal = append(m.TrafficSignal, sig)
		c.Pop()
	}
	extensionDropped(c, "trafficSignalManagementExtension", s.TrafficSignalManagementExtension)
	return &datex2v3.CapacityManagement{CapacityManagementMeasure: []datex2v3.CapacityManagementMeasure{m}}
}

// strategicRoutes converts a StrategicRouteManagement into the enhanced rerouting of v3.7.
func strategicRoutes(c *d2rt.MapCtx, s *datex2v2.StrategicRouteManagement) *datex2v3.ReroutingManagementEnhanced {
	r := &datex2v3.ReroutingManagementEnhanced{}
	if s.NameOfRouteManagement != nil {
		r.Name = convertText(c, "nameOfRouteManagement", s.NameOfRouteManagement)
	}
	r.RoutingOrigin = triggers(c, "triggerOrigin", s.TriggerOrigin)
	r.RoutingDestination = triggers(c, "triggerDestination", s.TriggerDestination)
	for i := range s.Route {
		rt := &s.Route[i]
		c.Push(fmt.Sprintf("route[%d]", i+1))
		rd := routeDescription(c, rt)
		switch {
		case rt.OriginalRoute == nil || !*rt.OriginalRoute:
			r.AlternativeRoute = append(r.AlternativeRoute, *rd)
		case r.OriginalRoute != nil:
			issuef(c, CodeRoutes, diag.Error, "a second original route: the profile allows one")
		default:
			r.OriginalRoute = rd
		}
		c.Pop()
	}
	routeShares(c, s.Route)
	extensionDropped(c, "strategicRouteManagementExtension", s.StrategicRouteManagementExtension)
	return r
}

// triggers converts the trigger areas of a route management into routing origins or destinations.
func triggers(c *d2rt.MapCtx, member string, ts []datex2v2.Trigger) []datex2v3.LocationG {
	var out []datex2v3.LocationG
	for i := range ts {
		t := &ts[i]
		c.Push(fmt.Sprintf("%s[%d]", member, i+1))
		if t.TriggerDescription != nil {
			issuef(c, d2rt.CodeDroppedMember, diag.Info, "triggerDescription %q dropped: a v3.7 routing origin or destination has no description", *t.TriggerDescription)
		}
		if t.Location != nil {
			c.Push("location")
			if v := c.Convert(reflect.ValueOf(t.Location), tLocation); v.IsValid() {
				out = append(out, as[datex2v3.LocationG](v))
			}
			c.Pop()
		}
		extensionDropped(c, "triggerExtension", t.TriggerExtension)
		c.Pop()
	}
	return out
}

// routeMeasures maps the types of the additional management of a route onto the capacity
// management measures of a v3.7 route description; capacitiesAvailable is a member of the route
// description itself.
var routeMeasures = map[datex2v2.AdditionalManagementTypeEnum]struct {
	measure datex2v3.CapacityManagementMeasureEnum
	action  datex2v3.CapacityManagementActionEnum
}{
	datex2v2.AdditionalManagementTypeExtendedGreenPeriod:        {datex2v3.CapacityManagementMeasureSignalMeasures, datex2v3.CapacityManagementActionModifiedGreenPeriod},
	datex2v2.AdditionalManagementTypeSynchronisedTrafficSignals: {datex2v3.CapacityManagementMeasureSignalMeasures, datex2v3.CapacityManagementActionSynchronizedTrafficSignals},
	datex2v2.AdditionalManagementTypeOpenedExtraLane:            {datex2v3.CapacityManagementMeasureCapacityIncrease, datex2v3.CapacityManagementActionOpenedExtraLane},
	datex2v2.AdditionalManagementTypeOther:                      {datex2v3.CapacityManagementMeasureOther, ""},
}

// routeDescription converts a route.
func routeDescription(c *d2rt.MapCtx, rt *datex2v2.Route) *datex2v3.RouteDescription {
	rd := &datex2v3.RouteDescription{}
	if rt.NameOfRoute != nil {
		rd.NameOfRoute = convertText(c, "nameOfRoute", rt.NameOfRoute)
	}
	if rt.Itinerary != nil {
		c.Push("itinerary")
		if v := c.Convert(reflect.ValueOf(rt.Itinerary), tItinerary); v.IsValid() {
			rd.Itinerary = as[datex2v3.ItineraryG](v)
		}
		c.Pop()
	}
	for i, am := range rt.AdditionalManagement {
		c.Push(fmt.Sprintf("additionalManagement[%d]", i+1))
		if am.AdditionalManagementType == datex2v2.AdditionalManagementTypeCapacitiesAvailable {
			rd.CapacityAvailable = datex2v3.Ptr(true)
		} else if m, ok := routeMeasures[am.AdditionalManagementType]; ok {
			cm := datex2v3.CapacityManagementMeasure{Measure: datex2v3.Ext[datex2v3.CapacityManagementMeasureEnum]{Value: m.measure}}
			if m.action != "" {
				cm.Action = []datex2v3.Ext[datex2v3.CapacityManagementActionEnum]{{Value: m.action}}
			}
			rd.CapacityManagementMeasure = append(rd.CapacityManagementMeasure, cm)
		} else {
			c.Push("additionalManagementType")
			issuef(c, d2rt.CodeConvertEnum, diag.Error, "%q is not a literal of AdditionalManagementTypeEnum", string(am.AdditionalManagementType))
			c.Pop()
		}
		if am.AdditionalManagementReference != nil {
			issuef(c, d2rt.CodeDroppedMember, diag.Info, "additionalManagementReference %s dropped: a v3.7 route description has no reference to the record", am.AdditionalManagementReference.ID)
		}
		extensionDropped(c, "additionalManagementExtension", am.AdditionalManagementExtension)
		c.Pop()
	}
	for i := range rt.WeightingAndVehicleClassification {
		w := &rt.WeightingAndVehicleClassification[i].WeightingAndVehicleClassification
		c.Push(fmt.Sprintf("weightingAndVehicleClassification[%d]", i+1))
		if a := routeAllocation(c, w); a != nil {
			rd.RouteAllocation = append(rd.RouteAllocation, a)
		}
		c.Pop()
	}
	if len(rt.TravelTimeData) > 0 {
		issuef(c, d2rt.CodeDroppedMember, diag.Warning, "travelTimeData dropped: not converted")
	}
	extensionDropped(c, "routeExtension", rt.RouteExtension)
	return rd
}

// routeAllocation converts the share of a route for a set of vehicles: the weight becomes the
// route proportion, the vehicle characteristics the condition; characteristics the vehicles must
// not have make a negated condition.
func routeAllocation(c *d2rt.MapCtx, w *datex2v2.WeightingAndVehicleClassification) *datex2v3.BasicAllocation {
	with, without := w.ValidForVehiclesWithCharacteristics, w.ValidForVehiclesWithoutCharacteristics
	cond := &datex2v3.RerVehicleCondition{}
	switch {
	case len(with)+len(without) > 1:
		issuef(c, CodeRoutes, diag.Warning, "share dropped: it names %d sets of vehicle characteristics; a v3.7 vehicle condition takes one", len(with)+len(without))
		return nil
	case len(with) == 1:
		c.Push("validForVehiclesWithCharacteristics")
		v := c.Convert(reflect.ValueOf(&with[0]), tVehicleChars)
		c.Pop()
		if !v.IsValid() {
			return nil
		}
		cond.VehicleCharacteristics = *as[*datex2v3.VehicleCharacteristics](v)
		requireVehicleType(c, &cond.VehicleCharacteristics)
	case len(without) == 1:
		c.Push("validForVehiclesWithoutCharacteristics")
		v := c.Convert(reflect.ValueOf(&without[0]), tVehicleChars)
		c.Pop()
		if !v.IsValid() {
			return nil
		}
		cond.VehicleCharacteristics = *as[*datex2v3.VehicleCharacteristics](v)
		requireVehicleType(c, &cond.VehicleCharacteristics)
		cond.Negate = datex2v3.Ptr(true)
	default:
		cond.VehicleCharacteristics = datex2v3.VehicleCharacteristics{VehicleType: anyVehicle()}
	}
	extensionDropped(c, "weightingAndVehicleClassificationExtension", w.WeightingAndVehicleClassificationExtension)
	return &datex2v3.BasicAllocation{
		RouteAllocation: datex2v3.RouteAllocation{RouteProportion: datex2v3.Ptr(routeShare(runOf(c), w.Weight))},
		Condition:       cond,
	}
}

// routeShare returns a route weight in percent, scaled by flag route-weight-scale.
func routeShare(run *Run, weight float64) float64 {
	if f, ok := run.Flag(FlagRouteWeightScale); ok && f == (RouteWeightScaleFlag{Fraction: true}) {
		return math.Round(weight*100*1e6) / 1e6
	}
	return weight
}

// routeShares checks that the shares of every set of vehicles add up to 100 % over the routes of
// a route management, as the profile requires.
func routeShares(c *d2rt.MapCtx, routes []datex2v2.Route) {
	run := runOf(c)
	type set struct {
		negate bool
		vc     *datex2v2.VehicleCharacteristics // nil: all vehicles
		sum    float64
	}
	var sets []*set
	for _, rt := range routes {
		for _, x := range rt.WeightingAndVehicleClassification {
			w := x.WeightingAndVehicleClassification
			k := &set{}
			switch {
			case len(w.ValidForVehiclesWithCharacteristics)+len(w.ValidForVehiclesWithoutCharacteristics) > 1:
				continue // dropped, reported by routeAllocation
			case len(w.ValidForVehiclesWithCharacteristics) == 1:
				k.vc = &w.ValidForVehiclesWithCharacteristics[0]
			case len(w.ValidForVehiclesWithoutCharacteristics) == 1:
				k.vc, k.negate = &w.ValidForVehiclesWithoutCharacteristics[0], true
			}
			i := slices.IndexFunc(sets, func(s *set) bool { return s.negate == k.negate && reflect.DeepEqual(s.vc, k.vc) })
			if i < 0 {
				sets, i = append(sets, k), len(sets)
			}
			sets[i].sum += routeShare(run, w.Weight)
		}
	}
	_, scaled := run.Flag(FlagRouteWeightScale)
	for _, s := range sets {
		name := vehicleSet(s.vc, s.negate)
		switch {
		case math.Abs(s.sum-100) <= shareTolerance:
		case !scaled && math.Abs(s.sum-1) <= shareTolerance/100:
			issuef(c, CodeRoutes, diag.Error, "the route weights for %s add up to 1, not 100: they look like fractions; flag %s=fraction reads them as such", name, FlagRouteWeightScale)
		default:
			issuef(c, CodeRoutes, diag.Warning, "the route shares for %s add up to %s %%, not 100 %%", name, formatCoord(math.Round(s.sum*1e4)/1e4))
		}
	}
}

// vehicleSet names the vehicles of a route weight in findings.
func vehicleSet(vc *datex2v2.VehicleCharacteristics, negate bool) string {
	if vc == nil {
		return "all vehicles"
	}
	types := make([]string, 0, len(vc.VehicleType))
	for _, t := range vc.VehicleType {
		types = append(types, string(t))
	}
	name := "vehicles"
	if len(types) > 0 {
		name = "vehicle type " + strings.Join(types, ", ")
	}
	rest := *vc
	rest.VehicleType = nil
	if !reflect.ValueOf(rest).IsZero() {
		name += " with further characteristics"
	}
	if negate {
		name = "all but " + name
	}
	return name
}

// causeTypeExtended reads the additional cause types of the profile as v3.7 cause types.
func causeTypeExtended(c *d2rt.MapCtx, src, dst reflect.Value) {
	s := as[*datex2v2.NonManagedCause](src)
	if s.NonManagedCauseExtension == nil || s.NonManagedCauseExtension.NonManagedCauseExtended == nil {
		return
	}
	d := as[*datex2v3.Cause](dst)
	t := s.NonManagedCauseExtension.NonManagedCauseExtended.CauseTypeExtended
	c.Push("nonManagedCauseExtension/nonManagedCauseExtended/causeTypeExtended")
	defer c.Pop()
	v3, ok := map[datex2v2.CauseTypeExtendedEnum]datex2v3.CauseTypeEnum{
		datex2v2.CauseTypeExtendedCompleteClosure:           datex2v3.CauseTypeRoadOrCarriagewayOrLaneManagement,
		datex2v2.CauseTypeExtendedEvent:                     datex2v3.CauseTypePublicEvent,
		datex2v2.CauseTypeExtendedPoorEnvironmentConditions: datex2v3.CauseTypePoorEnvironment,
		datex2v2.CauseTypeExtendedRoadWorks:                 datex2v3.CauseTypeRoadMaintenance,
	}[t]
	switch {
	case !ok:
		issuef(c, d2rt.CodeConvertEnum, diag.Error, "causeTypeExtended %s has no v3.7 counterpart", t)
	case d.CauseType.Value != "":
		issuef(c, d2rt.CodeDroppedMember, diag.Info, "causeTypeExtended %s dropped: the cause has the type %s", t, d.CauseType.Value)
	default:
		d.CauseType = datex2v3.E(v3)
		issuef(c, d2rt.CodeDroppedMember, diag.Info, "causeTypeExtended %s read as causeType %s", t, v3)
	}
}

// convertText converts a multilingual text.
func convertText(c *d2rt.MapCtx, member string, m *datex2v2.MultilingualString) *datex2v3.MultilingualString {
	c.Push(member)
	defer c.Pop()
	if v := c.Convert(reflect.ValueOf(m), tMultilingual); v.IsValid() {
		return as[*datex2v3.MultilingualString](v)
	}
	return nil
}

// extensionDropped reports the content of an extension slot that a rule converts by hand.
func extensionDropped(c *d2rt.MapCtx, member string, e *datex2v2.Extension) {
	if e == nil || len(e.Any)+len(e.AnyJSON) == 0 {
		return
	}
	c.Push(member)
	issuef(c, d2rt.CodeDroppedExtension, diag.Warning, "extension content dropped: %d elements", len(e.Any)+len(e.AnyJSON))
	c.Pop()
}
