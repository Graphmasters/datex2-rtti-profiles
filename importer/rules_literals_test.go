package importer

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3/rtti"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

// importRecord imports one record under the vanilla profile and returns it with the report.
func importRecord(t *testing.T, r rec) (datex2v3.SituationRecordG, *diag.Report) {
	t.Helper()
	p, rep, err := importAll(t, newImporter(t, ProfileV23, nil), pub{situations: []string{situation("s1", r.String())}}.String())
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	return firstRecord(t, p), rep
}

func TestAccidentTypes(t *testing.T) {
	cases := []struct {
		types, want string // v2 accident types; v3.7 accident types / collision type
		code        diag.Code
	}{
		{"collision", "collision/", ""},
		{"other", "other/", ""},
		{"rearCollision", "collision/rearCollision", ""},
		{"collisionWithObstruction", "collision/collisionWithObstacle", ""},
		{"multivehicleAccident", "multipleVehicleAccident/", ""},
		{"overturnedHeavyLorry", "accident/", d2rt.CodeConvertEnum},
		{"accident,overturnedVehicle,rearCollision,collision", "accident,collision/rearCollision", d2rt.CodeConvertEnum},
		{"rearCollision,sideCollision", "collision/rearCollision", d2rt.CodeCardinality},
	}
	for _, tc := range cases {
		t.Run(tc.types, func(t *testing.T) {
			tail := ""
			for _, v := range strings.Split(tc.types, ",") {
				tail += "<accidentType>" + v + "</accidentType>"
			}
			g, rep := importRecord(t, rec{typ: "Accident", id: "r1", tail: tail})
			a := is[*datex2v3.Accident](t, g)
			var types []string
			for _, v := range a.AccidentType {
				types = append(types, string(v.Value))
			}
			if got := strings.Join(types, ",") + "/" + string(a.CollisionType.Value); got != tc.want {
				t.Errorf("%s, want %s", got, tc.want)
			}
			for _, code := range []diag.Code{d2rt.CodeConvertEnum, d2rt.CodeCardinality} {
				want := 0
				if code == tc.code {
					want = 1
				}
				if n := len(issuesOf(rep, code)); n != want {
					t.Errorf("%d issues %s, want %d: %v", n, code, want, rep.Issues)
				}
			}
		})
	}
}

// Every recoded literal is one v2 has and v3.7 lacks, and its target is one v3.7 has.
func TestRecodedLiterals(t *testing.T) {
	if len(accidentTypes) != 26 {
		t.Errorf("%d accident types, want 26", len(accidentTypes))
	}
	for v, to := range accidentTypes {
		if !v.Valid() || datex2v3.AccidentTypeEnum(v).Valid() || !to.accident.Valid() || to.collision != "" && !to.collision.Valid() {
			t.Errorf("accident type %s to %v", v, to)
		}
	}
	for v, to := range vehicleObstructionTypes {
		if !datex2v2.VehicleObstructionTypeEnum(v).Valid() || datex2v3.VehicleObstructionTypeEnum(v).Valid() || !datex2v3.VehicleObstructionTypeEnum(to).Valid() {
			t.Errorf("vehicle obstruction type %s to %s", v, to)
		}
	}
	for v, to := range obstructionTypes {
		if !datex2v2.ObstructionTypeEnum(v).Valid() || datex2v3.ObstructionTypeEnum(v).Valid() || !datex2v3.ObstructionTypeEnum(to).Valid() {
			t.Errorf("obstruction type %s to %s", v, to)
		}
	}
	for v, to := range weatherConditionTypes {
		if !datex2v2.WeatherRelatedRoadConditionTypeEnum(v).Valid() || !datex2v3.WeatherRelatedRoadConditionTypeEnum(to).Valid() {
			t.Errorf("road condition type %s to %s", v, to)
		}
	}
	for _, v := range noParking {
		if !v.Valid() {
			t.Errorf("car park status %s", v)
		}
	}
}

func TestRecodedRecordTypes(t *testing.T) {
	cases := []struct {
		typ, tail, want string
		infos           int // recodings that lose detail
	}{
		{"VehicleObstruction", "<vehicleObstructionType>brokenDownHeavyLorry</vehicleObstructionType>", "brokenDownVehicle", 1},
		{"VehicleObstruction", "<vehicleObstructionType>trackLayingVehicle</vehicleObstructionType>", "trackedVehicle", 0},
		{"VehicleObstruction", "<vehicleObstructionType>abandonedVehicle</vehicleObstructionType>", "abandonedVehicle", 0},
		{"GeneralObstruction", "<obstructionType>houseFire</obstructionType>", "other", 1},
		{"WeatherRelatedRoadConditions", "<weatherRelatedRoadConditionType>slipperyRoad</weatherRelatedRoadConditionType>", "slippery", 0},
		{"RoadsideServiceDisruption", "<roadsideServiceDisruptionType>fuelShortage</roadsideServiceDisruptionType>", "fuelShortage", 0},
		{"CarParks", "<carParkIdentity>P1</carParkIdentity><carParkStatus>carParkFull</carParkStatus>", "noParkingAvailability", 0},
	}
	for _, tc := range cases {
		t.Run(tc.typ+" "+tc.want, func(t *testing.T) {
			g, rep := importRecord(t, rec{typ: tc.typ, id: "r1", tail: tc.tail})
			var got string
			switch r := g.(type) {
			case *datex2v3.VehicleObstruction:
				got = string(r.VehicleObstructionType.Value)
			case *datex2v3.GeneralObstruction:
				got = string(r.ObstructionType[0].Value)
			case *datex2v3.WeatherRelatedRoadConditions:
				got = string(r.WeatherRelatedRoadConditionType[0].Value)
			case *datex2v3.ServiceDisruption:
				got = string(r.ServiceDisruptionType[0].Value)
			default:
				t.Fatalf("unexpected %T", g)
			}
			if got != tc.want {
				t.Errorf("%s, want %s", got, tc.want)
			}
			if n := len(issuesOf(rep, d2rt.CodeConvertEnum)); n != tc.infos {
				t.Errorf("%d recodings reported, want %d: %v", n, tc.infos, rep.Issues)
			}
		})
	}
}

// Car parks that v3.7 cannot express are left out; the other records of the feed stay.
func TestCarParksLeftOut(t *testing.T) {
	for _, status := range []string{"", "<carParkStatus>enoughSpacesAvailable</carParkStatus>"} {
		parks := rec{typ: "CarParks", id: "p1", tail: "<carParkIdentity>P1</carParkIdentity>" + status}.String()
		p, rep, err := importAll(t, newImporter(t, ProfileV23, nil), pub{situations: []string{situation("s1", parks, works("w1"))}}.String())
		if err != nil {
			t.Fatalf("%v\n%v", err, rep.Issues)
		}
		if got := ids(p); !slices.Equal(got, []string{"s1:w1"}) {
			t.Errorf("records %v, want [s1:w1]", got)
		}
		if n := len(issuesOf(rep, CodeCarParks)); n != 1 {
			t.Errorf("%d car park issues, want 1: %v", n, rep.Issues)
		}
	}
}

func TestSafetyRelatedMessage(t *testing.T) {
	for _, want := range []bool{true, false} {
		g, _ := importRecord(t, rec{typ: "Accident", id: "r1", tail: fmt.Sprintf("<situationRecordExtension><situationRecordExtendedApproved><safetyRelatedMessage>%t</safetyRelatedMessage></situationRecordExtendedApproved></situationRecordExtension><accidentType>accident</accidentType>", want)})
		if got := g.SituationRecordBase().SafetyRelatedMessage; got == nil || *got != want {
			t.Errorf("safetyRelatedMessage %v, want %t", got, want)
		}
	}
}

func TestPositionOnCarriageway(t *testing.T) {
	g, rep := importRecord(t, rec{typ: "Accident", id: "r1", tail: "<accidentType>accident</accidentType>",
		location: strings.Replace(point, "<pointByCoordinates>", "<supplementaryPositionalDescription><locationDescriptor>onTheLeft</locationDescriptor><locationDescriptor>onBridge</locationDescriptor><locationDescriptor>onPass</locationDescriptor></supplementaryPositionalDescription><pointByCoordinates>", 1)})
	d := is[*datex2v3.PointLocation](t, g.SituationRecordBase().LocationReference).SupplementaryPositionalDescription
	if got := fmt.Sprint(d.PositionOnCarriageway.Value, d.InfrastructureDescriptor.Value, d.GeographicDescriptor.Value); got != fmt.Sprint("onTheLeft", "onBridge", "onPass") {
		t.Errorf("descriptors %s", got)
	}
	if n := len(issuesOf(rep, d2rt.CodeDroppedMember)); n != 1 { // the version of the situation
		t.Errorf("dropped members: %v", rep.Issues)
	}
}

// A weight limit keeps its vehicles in the RTTI profile, whether or not the feed names a vehicle
// type: without them a closure for heavy vehicles would read as a closure for all.
func TestWeightLimitInProfile(t *testing.T) {
	for typ, want := range map[string]datex2v3.VehicleTypeEnum{
		"":                                 datex2v3.VehicleTypeAnyVehicle,
		"<vehicleType>lorry</vehicleType>": datex2v3.VehicleTypeLorry,
	} {
		closure := rec{typ: "RoadOrCarriagewayOrLaneManagement", id: "r1", tail: `<operatorActionStatus>approved</operatorActionStatus><complianceOption>mandatory</complianceOption>` +
			`<forVehiclesWithCharacteristicsOf>` + typ + `<grossWeightCharacteristic><comparisonOperator>greaterThan</comparisonOperator><grossVehicleWeight>7.5</grossVehicleWeight></grossWeightCharacteristic></forVehiclesWithCharacteristicsOf>` +
			`<roadOrCarriagewayOrLaneManagementType>roadClosed</roadOrCarriagewayOrLaneManagementType>`}
		im, err := New(Config{Profile: ProfileV23}) // restricted to the RTTI profile
		if err != nil {
			t.Fatal(err)
		}
		p, rep, err := importAll(t, im, pub{situations: []string{situation("s1", closure.String())}}.String())
		if err != nil {
			t.Fatalf("%v\n%v", err, rep.Issues)
		}
		vcs := is[*datex2v3.RoadOrCarriagewayOrLaneManagement](t, firstRecord(t, p)).ForVehiclesWithCharacteristicsOf
		if len(vcs) != 1 || len(vcs[0].VehicleType) != 1 || len(vcs[0].GrossWeightCharacteristic) != 1 {
			t.Fatalf("type %q: vehicles %+v\n%v", typ, vcs, rep.Issues)
		}
		if got := vcs[0].VehicleType[0].Value; got != want {
			t.Errorf("vehicle type %s, want %s", got, want)
		}
		if got := vcs[0].GrossWeightCharacteristic[0].TypeOfWeight.Value; got != datex2v3.WeightTypeActual {
			t.Errorf("type of weight %q, want actual", got)
		}
		if issues := rtti.Check(p); len(issues) > 0 {
			t.Errorf("not in the profile: %v", issues)
		}
	}
}
