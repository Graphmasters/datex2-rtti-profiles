package importer

import (
	"reflect"
	"slices"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

// The tables below follow the official guide "Conversion of DATEX II version 2.3 to DATEX II
// version 3" (https://docs.datex2.eu/user-guide/Conversionv2_v3/). They list only the literals
// that v3.7 does not have; every other literal is the same in both versions.

// accidentTypes maps the v2 accident types without a v3.7 literal to the accident type and, for
// collisions, the collision type of v3.7.
var accidentTypes = map[datex2v2.AccidentTypeEnum]struct {
	accident  datex2v3.AccidentTypeEnum
	collision datex2v3.CollisionTypeEnum // empty: v3.7 has no literal for the detail
}{
	"accidentInvolvingBicycles":    {accident: "accident"},
	"accidentInvolvingBuses":       {accident: "accident"},
	"accidentInvolvingMopeds":      {accident: "accident"},
	"accidentInvolvingMotorcycles": {accident: "accident"},
	"chemicalSpillageAccident":     {accident: "accident"},
	"collisionWithAnimal":          {"collision", "collisionWithAnimal"},
	"collisionWithObstruction":     {"collision", "collisionWithObstacle"},
	"collisionWithPerson":          {"collision", "collisionWithPerson"},
	"earlierAccident":              {accident: "accident"},
	"fuelSpillageAccident":         {accident: "accident"},
	"headOnCollision":              {"collision", "headOnCollision"},
	"headOnOrSideCollision":        {"collision", "headOnOrSideCollision"},
	"jackknifedArticulatedLorry":   {accident: "accident"},
	"jackknifedCaravan":            {accident: "accident"},
	"jackknifedTrailer":            {accident: "accident"},
	"multipleVehicleCollision":     {"collision", "multipleVehicleCollision"},
	"multivehicleAccident":         {accident: "multipleVehicleAccident"},
	"oilSpillageAccident":          {accident: "accident"},
	"overturnedHeavyLorry":         {accident: "accident"},
	"overturnedTrailer":            {accident: "accident"},
	"overturnedVehicle":            {accident: "accident"},
	"rearCollision":                {"collision", "rearCollision"},
	"seriousAccident":              {accident: "accident"},
	"sideCollision":                {"collision", "sideCollision"},
	"vehicleOffRoad":               {accident: "accident"},
	"vehicleSpunAround":            {accident: "accident"},
}

// Literals that v3.7 renamed or merged into a more general one.
var (
	vehicleObstructionTypes = map[string]string{
		"brokenDownBus":                 "brokenDownVehicle",
		"brokenDownHeavyLorry":          "brokenDownVehicle",
		"prohibitedVehicleOnTheRoadway": "prohibitedVehicleOnTheRoad",
		"saltingOrGrittingVehicleInUse": "other",
		"slowMovingMaintenanceVehicle":  "slowVehicle",
		"snowplough":                    "other",
		"trackLayingVehicle":            "trackedVehicle",
		"vehicleStuckUnderBridge":       "vehicleStuck",
	}
	obstructionTypes = map[string]string{
		"highSpeedChase": "other",
		"houseFire":      "other",
		"recklessDriver": "other",
	}
	weatherConditionTypes = map[string]string{"slipperyRoad": "slippery"}
)

// renamedLiterals are the literals whose v3.7 literal says the same, so nothing is reported.
var renamedLiterals = []string{"multivehicleAccident", "prohibitedVehicleOnTheRoadway", "trackLayingVehicle", "slipperyRoad"}

// noParking are the car park states that become ServiceDisruption noParkingAvailability.
var noParking = []datex2v2.CarParkStatusEnum{"carParkClosed", "allCarParksFull", "carParkFull", "noMoreParkingSpacesAvailable"}

// guideRules are the literals and classes that the conversion guide recodes.
func guideRules(m *d2rt.Mapper) {
	m.Rule(datex2v2.Accident{}, d2rt.MapRule{Members: map[string]string{"accidentType": ""}, After: accident})

	m.Literals(datex2v2.VehicleObstructionTypeEnum(""), vehicleObstructionTypes)
	m.Rule(datex2v2.VehicleObstruction{}, d2rt.MapRule{After: func(c *d2rt.MapCtx, src, _ reflect.Value) {
		coarser(c, "vehicleObstructionType", string(as[*datex2v2.VehicleObstruction](src).VehicleObstructionType), vehicleObstructionTypes)
	}})
	m.Literals(datex2v2.ObstructionTypeEnum(""), obstructionTypes)
	m.Rule(datex2v2.GeneralObstruction{}, d2rt.MapRule{After: func(c *d2rt.MapCtx, src, _ reflect.Value) {
		for _, t := range as[*datex2v2.GeneralObstruction](src).ObstructionType {
			coarser(c, "obstructionType", string(t), obstructionTypes)
		}
	}})
	m.Literals(datex2v2.WeatherRelatedRoadConditionTypeEnum(""), weatherConditionTypes)

	m.Rule(datex2v2.RoadsideServiceDisruption{}, d2rt.MapRule{
		Target:  func(*d2rt.MapCtx, reflect.Value) reflect.Type { return reflect.TypeOf(datex2v3.ServiceDisruption{}) },
		Members: map[string]string{"roadsideServiceDisruptionType": "serviceDisruptionType"},
	})
	noMember := warning("a v3.7 ServiceDisruption has no member for it")
	m.Rule(datex2v2.CarParks{}, d2rt.MapRule{
		Target:  carParksTarget,
		Members: map[string]string{"carParkStatus": ""},
		Drop: map[string]d2rt.Drop{
			"carParkConfiguration": noMember, "carParkIdentity": noMember, "carParkOccupancy": noMember,
			"exitRate": noMember, "fillRate": noMember, "numberOfVacantParkingSpaces": noMember,
			"occupiedSpaces": noMember, "queuingTime": noMember, "totalCapacity": noMember,
		},
		After: func(_ *d2rt.MapCtx, _, dst reflect.Value) {
			as[*datex2v3.ServiceDisruption](dst).ServiceDisruptionType = []datex2v3.Ext[datex2v3.ServiceDisruptionTypeEnum]{
				datex2v3.E(datex2v3.ServiceDisruptionTypeNoParkingAvailability),
			}
		},
	})

	// v2.3 holds the marker of a safety-related message (SRTI) in an extension.
	m.Rule(datex2v2.SituationRecordExtension{}, d2rt.MapRule{Members: map[string]string{"situationRecordExtendedApproved": ""}})
	m.Rule(datex2v2.SituationRecord{}, d2rt.MapRule{After: func(_ *d2rt.MapCtx, src, dst reflect.Value) {
		s := as[datex2v2.SituationRecordG](src).SituationRecordBase()
		if e := s.SituationRecordExtension; e != nil && e.SituationRecordExtendedApproved != nil {
			as[datex2v3.SituationRecordG](dst).SituationRecordBase().SafetyRelatedMessage = e.SituationRecordExtendedApproved.SafetyRelatedMessage
		}
	}})

	// v3 states what a weight means; the weight of v2 is the actual one.
	m.Rule(datex2v2.GrossWeightCharacteristic{}, d2rt.MapRule{After: func(_ *d2rt.MapCtx, _, dst reflect.Value) {
		as[*datex2v3.GrossWeightCharacteristic](dst).TypeOfWeight = datex2v3.E(datex2v3.WeightTypeActual)
	}})
	m.Rule(datex2v2.NetworkManagement{}, d2rt.MapRule{After: func(c *d2rt.MapCtx, _, dst reflect.Value) {
		nm, ok := dst.Interface().(datex2v3.NetworkManagementG)
		if !ok {
			return
		}
		vcs := nm.NetworkManagementBase().ForVehiclesWithCharacteristicsOf
		for i := range vcs {
			c.Push("forVehiclesWithCharacteristicsOf")
			requireVehicleType(c, &vcs[i])
			c.Pop()
		}
	}})
}

// requireVehicleType names any vehicle in characteristics that have no vehicle type. The RTTI
// profile requires the type; without it the restriction to the profile would remove the
// characteristics, and a measure for some vehicles would read as one for all.
func requireVehicleType(c *d2rt.MapCtx, vc *datex2v3.VehicleCharacteristics) {
	if len(vc.VehicleType) > 0 {
		return
	}
	vc.VehicleType = anyVehicle()
	issuef(c, CodeVehicleType, diag.Info, "no vehicleType: anyVehicle written, as the other characteristics apply to vehicles of any type")
}

// coarser reports a literal that became a more general one.
func coarser(c *d2rt.MapCtx, member, v string, recoded map[string]string) {
	to, ok := recoded[v]
	if !ok || slices.Contains(renamedLiterals, v) {
		return
	}
	c.Push(member)
	issuef(c, d2rt.CodeConvertEnum, diag.Info, "%s has no v3.7 literal; written as %s", v, to)
	c.Pop()
}

// accident splits the v2 accident types into the accident types and the collision type of v3.7.
func accident(c *d2rt.MapCtx, src, dst reflect.Value) {
	d := as[*datex2v3.Accident](dst)
	c.Push("accidentType")
	defer c.Pop()
	for _, v := range as[*datex2v2.Accident](src).AccidentType {
		to, recoded := accidentTypes[v]
		switch {
		case !recoded:
			to.accident = datex2v3.AccidentTypeEnum(v)
			if !to.accident.Valid() {
				issuef(c, d2rt.CodeConvertEnum, diag.Error, "%q is not a literal of AccidentTypeEnum", string(v))
				continue
			}
		case to.collision == "":
			if !slices.Contains(renamedLiterals, string(v)) {
				issuef(c, d2rt.CodeConvertEnum, diag.Info, "%s has no v3.7 literal; written as %s", v, to.accident)
			}
		case d.CollisionType.Value == "":
			d.CollisionType = datex2v3.E(to.collision)
		case d.CollisionType.Value != to.collision:
			issuef(c, d2rt.CodeCardinality, diag.Warning, "collision type %s dropped: v3.7 takes one, %s is kept", to.collision, d.CollisionType.Value)
		}
		if t := datex2v3.E(to.accident); !slices.Contains(d.AccidentType, t) {
			d.AccidentType = append(d.AccidentType, t)
		}
	}
}

// carParksTarget converts car parks without free spaces into a service disruption. v3.7 has no
// car park records and no class for the other states, so those records are left out.
func carParksTarget(c *d2rt.MapCtx, src reflect.Value) reflect.Type {
	s := as[*datex2v2.CarParks](src).CarParkStatus
	if s != nil && slices.Contains(noParking, *s) {
		return reflect.TypeOf(datex2v3.ServiceDisruption{})
	}
	status := "without a status"
	if s != nil {
		status = "with status " + string(*s)
	}
	issuef(c, CodeCarParks, diag.Warning, "left out: v3.7 has no record for car parks %s", status)
	return d2rt.SkipTarget
}
