package importer

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/loc"
)

// extendedWorks is an MDM works record with the given children of impactExtended.
func extendedWorks(id, extended string) string {
	return rec{
		typ: "MaintenanceWorks", id: id,
		impact: "<impactExtension><impactExtended>" + extended + "</impactExtended></impactExtension>",
		tail:   `<operatorActionStatus>approved</operatorActionStatus><roadMaintenanceType>roadworks</roadMaintenanceType>`,
	}.String()
}

// droppedMessages returns the messages of the dropped-member issues whose path or message
// contains part.
func droppedMessages(rep *diag.Report, part string) []string {
	var out []string
	for _, is := range issuesOf(rep, d2rt.CodeDroppedMember) {
		if strings.Contains(is.Path, part) || strings.Contains(is.Message, part) {
			out = append(out, is.Message)
		}
	}
	return out
}

// An empty lane code means no information; laneStatusCoded is required in MDM.
func TestLanesWithoutCode(t *testing.T) {
	cases := []struct {
		name       string
		extended   string
		restricted string // impact/numberOfLanesRestricted, "-" for none
		shoulder   int    // lanes with laneUsage hardShoulder
		dropped    string // a part of the expected drop message, "" for none
	}{
		{"closed hard shoulder", "<hardShoulderStatus>closed</hardShoulderStatus>", "-", 1, ""},
		{"no lanes restricted, closed hard shoulder", "<lanesRestricted>false</lanesRestricted><hardShoulderStatus>closed</hardShoulderStatus>", "0", 1, ""},
		{"no lanes restricted", "<lanesRestricted>false</lanesRestricted>", "0", 0, ""},
		{"lanes restricted", "<lanesRestricted>true</lanesRestricted>", "-", 0, "lanesRestricted dropped"},
		{"closed lanes", "<lanesRestricted>true</lanesRestricted><closedLanes>lane1</closedLanes>", "-", 0, "closedLanes dropped"},
		{"closed lanes and hard shoulder", "<closedLanes>lane1</closedLanes><hardShoulderStatus>closed</hardShoulderStatus>", "-", 0, "hardShoulderStatus closed dropped"},
		{"hard shoulder driven on", "<hardShoulderStatus>availableForDriving</hardShoulderStatus>", "-", 0, "hardShoulderStatus availableForDriving dropped"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := pub{mdm: true, situations: []string{situation("s1", extendedWorks("r1", tc.extended+"<laneStatusCoded></laneStatusCoded>"))}}.String()
			p, rep, err := importAll(t, newImporter(t, ProfileMDM, nil), doc)
			if err != nil {
				t.Fatalf("%v\n%v", err, rep.Issues)
			}
			r := firstRecord(t, p)
			restricted := "-"
			if im := r.SituationRecordBase().Impact; im != nil && im.NumberOfLanesRestricted != nil {
				restricted = fmt.Sprint(*im.NumberOfLanesRestricted)
			}
			if restricted != tc.restricted {
				t.Errorf("numberOfLanesRestricted %s, want %s", restricted, tc.restricted)
			}
			if got := laneUsages(r); got != tc.shoulder {
				t.Errorf("%d lanes with a usage, want %d", got, tc.shoulder)
			}
			if got := closureLanes(r); len(got) > 0 {
				t.Errorf("lane numbers %v, want none", got)
			}
			msgs := droppedMessages(rep, "impactExtended")
			if tc.dropped == "" && len(msgs) > 0 || tc.dropped != "" && !slices.ContainsFunc(msgs, func(m string) bool { return strings.Contains(m, tc.dropped) }) {
				t.Errorf("dropped %q, want %q", msgs, tc.dropped)
			}
		})
	}
}

func TestResidualLaneWidth(t *testing.T) {
	cases := []struct {
		name         string
		restrictions string
		want         string // impact/residualLaneWidth, "-" for none
		issue        string // a part of an expected drop message, "" for none
	}{
		{"one lane", "<laneRestriction><lane>lane1</lane><minLaneWidth>3.25</minLaneWidth></laneRestriction>", "3.25", ""},
		{"the smallest of several", "<laneRestriction><lane>lane2</lane><minLaneWidth>3.25</minLaneWidth></laneRestriction><laneRestriction><lane>lane1</lane><minLaneWidth>2.75</minLaneWidth></laneRestriction>", "2.75", "takes the smallest of 2 widths"},
		{"no width", "<laneRestriction><lane>lane1</lane><maxVehicleWeight>7.5</maxVehicleWeight></laneRestriction>", "-", ""},
		{"zero is not a width", "<laneRestriction><lane>lane1</lane><minLaneWidth>0</minLaneWidth></laneRestriction>", "-", "not a width"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := pub{mdm: true, situations: []string{situation("s1", extendedWorks("r1", "<laneStatusCoded>2xoo</laneStatusCoded>"+tc.restrictions))}}.String()
			p, rep, err := importAll(t, newImporter(t, ProfileMDM, nil), doc)
			if err != nil {
				t.Fatalf("%v\n%v", err, rep.Issues)
			}
			got := "-"
			if im := firstRecord(t, p).SituationRecordBase().Impact; im != nil && im.ResidualLaneWidth != nil {
				got = fmt.Sprint(*im.ResidualLaneWidth)
			}
			if got != tc.want {
				t.Errorf("residualLaneWidth %s, want %s", got, tc.want)
			}
			msgs := droppedMessages(rep, "minLaneWidth")
			if tc.issue == "" && len(msgs) > 0 || tc.issue != "" && !slices.ContainsFunc(msgs, func(m string) bool { return strings.Contains(m, tc.issue) }) {
				t.Errorf("issues %q, want %q", msgs, tc.issue)
			}
		})
	}
}

func TestWeekOfMonth(t *testing.T) {
	period := func(dwm string) string {
		r := rec{typ: "MaintenanceWorks", id: "r1", tail: `<operatorActionStatus>approved</operatorActionStatus><roadMaintenanceType>roadworks</roadMaintenanceType>`}.String()
		return strings.Replace(r, "</overallStartTime>", "</overallStartTime><validPeriod><recurringDayWeekMonthPeriod>"+dwm+"</recurringDayWeekMonthPeriod></validPeriod>", 1)
	}
	cases := []struct {
		name string
		dwm  string
		want string // class, instances and days of the converted period
	}{
		{"first and third Saturday", "<applicableDay>saturday</applicableDay><applicableWeek>firstWeekOfMonth</applicableWeek><applicableWeek>thirdWeekOfMonth</applicableWeek>",
			"*datex2v3.InstanceOfDayWithinMonth [firstInstance thirdInstance] [saturday]"},
		{"fifth week without days", "<applicableWeek>fifthWeekOfMonth</applicableWeek><applicableMonth>may</applicableMonth>",
			"*datex2v3.InstanceOfDayWithinMonth [fifthInstance] [monday tuesday wednesday thursday friday saturday sunday]"},
		{"days only", "<applicableDay>monday</applicableDay>", "*datex2v3.DayWeekMonth [] [monday]"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, rep, err := importAll(t, newImporter(t, ProfileV23, nil), pub{situations: []string{situation("s1", period(tc.dwm))}}.String())
			if err != nil {
				t.Fatalf("%v\n%v", err, rep.Issues)
			}
			vts := firstRecord(t, p).SituationRecordBase().Validity.ValidityTimeSpecification
			if len(vts.ValidPeriod) != 1 || len(vts.ValidPeriod[0].RecurringDayWeekMonthPeriod) != 1 {
				t.Fatalf("periods %#v", vts.ValidPeriod)
			}
			g := vts.ValidPeriod[0].RecurringDayWeekMonthPeriod[0]
			var instances, days []string
			if i, ok := g.(*datex2v3.InstanceOfDayWithinMonth); ok {
				for _, v := range i.ApplicableInstanceOfDayWithinMonth {
					instances = append(instances, string(v.Value))
				}
			}
			for _, v := range g.DayWeekMonthBase().ApplicableDay {
				days = append(days, string(v.Value))
			}
			if got := fmt.Sprintf("%T %v %v", g, instances, days); got != tc.want {
				t.Errorf("%s, want %s", got, tc.want)
			}
			if n := len(issuesOf(rep, d2rt.CodeUnmapped)); n > 0 {
				t.Errorf("%d unmapped members: %v", n, rep.Issues)
			}
		})
	}
}

func TestTrafficConstrictionType(t *testing.T) {
	accident := rec{typ: "Accident", id: "a1", impact: "<trafficConstrictionType>lanesBlocked</trafficConstrictionType>", tail: "<accidentType>collision</accidentType>"}.String()
	roadworks := rec{typ: "MaintenanceWorks", id: "w1", impact: "<trafficConstrictionType>lanesBlocked</trafficConstrictionType>",
		tail: `<operatorActionStatus>approved</operatorActionStatus><roadMaintenanceType>roadworks</roadMaintenanceType>`}.String()
	p, rep, err := importAll(t, newImporter(t, ProfileV23, nil), pub{situations: []string{situation("s1", accident, roadworks)}}.String())
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	a := is[*datex2v3.Accident](t, firstRecord(t, p))
	if a.TrafficConstrictionType.Value != datex2v3.TrafficConstrictionTypeLanesBlocked {
		t.Errorf("accident trafficConstrictionType %q, want lanesBlocked", a.TrafficConstrictionType.Value)
	}
	var recs []string
	for _, is := range issuesOf(rep, d2rt.CodeDroppedMember) {
		if strings.HasSuffix(is.Path, "/trafficConstrictionType") {
			recs = append(recs, is.RecordID)
		}
	}
	if !slices.Equal(recs, []string{"w1"}) {
		t.Errorf("trafficConstrictionType dropped on %v, want [w1]", recs)
	}
}

func TestLinearRoadNames(t *testing.T) {
	const section = `<fromPoint xsi:type="DistanceFromLinearElementStart"><distanceAlong>0</distanceAlong></fromPoint><toPoint xsi:type="DistanceFromLinearElementStart"><distanceAlong>100</distanceAlong></toPoint>`
	cases := []struct {
		name     string
		location string
		want     string // road name and number of each roadInformation
	}{
		{"line with name and number", `<groupOfLocations xsi:type="Linear"><linearWithinLinearElement><linearElement><roadName><values><value lang="de">Musterweg</value></values></roadName><roadNumber>B999</roadNumber></linearElement>` + section + `</linearWithinLinearElement></groupOfLocations>`,
			"[Musterweg/B999]"},
		{"point with a number", `<groupOfLocations xsi:type="Point"><pointAlongLinearElement><linearElement><roadNumber>B999</roadNumber></linearElement><distanceAlongLinearElement xsi:type="DistanceFromLinearElementStart"><distanceAlong>50</distanceAlong></distanceAlongLinearElement></pointAlongLinearElement></groupOfLocations>`,
			"[/B999]"},
		{"line without a name", `<groupOfLocations xsi:type="Linear"><linearWithinLinearElement><linearElement/>` + section + `</linearWithinLinearElement></groupOfLocations>`,
			"[]"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := rec{typ: "MaintenanceWorks", id: "r1", location: tc.location, tail: `<operatorActionStatus>approved</operatorActionStatus><roadMaintenanceType>roadworks</roadMaintenanceType>`}.String()
			p, rep, err := importAll(t, newImporter(t, ProfileV23, nil), pub{situations: []string{situation("s1", r)}}.String())
			if err != nil {
				t.Fatalf("%v\n%v", err, rep.Issues)
			}
			roads := []string{}
			for _, nl := range loc.NetworkLocations(firstRecord(t, p).SituationRecordBase().LocationReference) {
				if spd := nl.SupplementaryPositionalDescription; spd != nil {
					for _, g := range spd.RoadInformation {
						ri := is[*datex2v3.RoadInformation](t, g)
						var name, number string
						if ri.RoadName != nil {
							name = *ri.RoadName
						}
						if ri.RoadNumber != nil {
							number = *ri.RoadNumber
						}
						roads = append(roads, name+"/"+number)
					}
				}
			}
			if got := fmt.Sprint(roads); got != tc.want {
				t.Errorf("roads %s, want %s", got, tc.want)
			}
		})
	}
}

// v3.7 has no literals for two v2 confidentiality values; they become _extended with the v2
// literal, so that the conversion neither widens nor narrows who may use the content.
func TestConfidentiality(t *testing.T) {
	works := rec{typ: "MaintenanceWorks", id: "r1", tail: `<operatorActionStatus>approved</operatorActionStatus><roadMaintenanceType>roadworks</roadMaintenanceType>`}.String()
	cases := []struct {
		v2, want, extended string // want "" for an error
	}{
		{"noRestriction", "noRestriction", ""},
		{"restrictedToAuthoritiesAndTrafficOperators", "restrictedToAuthoritiesAndTrafficOperators", ""},
		{"restrictedToAuthoritiesTrafficOperatorsAndPublishers", "_extended", "restrictedToAuthoritiesTrafficOperatorsAndPublishers"},
		{"restrictedToAuthoritiesTrafficOperatorsAndVms", "_extended", "restrictedToAuthoritiesTrafficOperatorsAndVms"},
		{"public", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.v2, func(t *testing.T) {
			doc := strings.Replace(pub{situations: []string{situation("s1", works)}}.String(), "<confidentiality>noRestriction<", "<confidentiality>"+tc.v2+"<", 1)
			p, rep, err := importAll(t, newImporter(t, ProfileV23, nil), doc)
			if tc.want == "" {
				if err == nil || len(issuesOf(rep, d2rt.CodeConvertEnum)) == 0 {
					t.Fatalf("err %v, want a %s error; issues %v", err, d2rt.CodeConvertEnum, rep.Issues)
				}
				return
			}
			if err != nil {
				t.Fatalf("%v\n%v", err, rep.Issues)
			}
			got := is[*datex2v3.SituationPublication](t, p.Publication).Situation[0].HeaderInformation.Confidentiality
			if string(got.Value) != tc.want || got.Extended != tc.extended {
				t.Errorf("confidentiality %q (extended %q), want %q (extended %q)", got.Value, got.Extended, tc.want, tc.extended)
			}
		})
	}
}

// A value that is no literal of the enumeration fails like any other enumeration value.
func TestTrafficConstrictionTypeInvalid(t *testing.T) {
	accident := rec{typ: "Accident", id: "a1", impact: "<trafficConstrictionType>lanesClosed</trafficConstrictionType>", tail: "<accidentType>collision</accidentType>"}.String()
	_, rep, err := importAll(t, newImporter(t, ProfileV23, nil, WithFullModel()), pub{situations: []string{situation("s1", accident)}}.String())
	if err == nil || !slices.ContainsFunc(issuesOf(rep, d2rt.CodeConvertEnum), func(is diag.Issue) bool { return strings.HasSuffix(is.Path, "/impact/trafficConstrictionType") }) {
		t.Fatalf("err %v, want a %s error on impact/trafficConstrictionType; issues %v", err, d2rt.CodeConvertEnum, rep.Issues)
	}
}

// xs:float allows NaN and INF, which no DATEX II member can use and the encoders cannot write.
func TestNonFiniteNumbers(t *testing.T) {
	for _, v := range []string{"NaN", "INF", "-INF"} {
		t.Run(v, func(t *testing.T) {
			doc := pub{mdm: true, situations: []string{situation("s1", extendedWorks("r1", "<laneStatusCoded>2xoo</laneStatusCoded><laneRestriction><lane>lane1</lane><minLaneWidth>"+v+"</minLaneWidth></laneRestriction>"))}}.String()
			_, rep, err := importAll(t, newImporter(t, ProfileMDM, nil), doc)
			if err == nil || !slices.ContainsFunc(issuesOf(rep, d2rt.CodeBadValue), func(is diag.Issue) bool { return strings.Contains(is.Message, "not a finite number") }) {
				t.Fatalf("err %v, want a %s error; issues %v", err, d2rt.CodeBadValue, rep.Issues)
			}
		})
	}
}

// Under MDM the error for a plain OperatorAction says whether its action plan code is missing or
// not in the table.
func TestActionPlanMessages(t *testing.T) {
	cases := []struct{ code, want string }{
		{"", "has no action plan code"},
		{"ZZ9", `action plan code "ZZ9" is not in the MDM table`},
	}
	for _, tc := range cases {
		t.Run(tc.want, func(t *testing.T) {
			tail := `<operatorActionStatus>approved</operatorActionStatus>`
			if tc.code != "" {
				tail = `<actionPlanIdentifier>` + tc.code + `</actionPlanIdentifier>` + tail
			}
			doc := pub{mdm: true, situations: []string{situation("s1", rec{typ: "OperatorAction", id: "r1", tail: tail}.String())}}.String()
			_, rep, err := importAll(t, newImporter(t, ProfileMDM, nil), doc)
			if err == nil {
				t.Fatalf("no error; issues %v", rep.Issues)
			}
			msgs := issuesOf(rep, CodeActionPlan)
			if len(msgs) != 1 || !strings.Contains(msgs[0].Message, tc.want) {
				t.Errorf("issues %v, want one containing %q", msgs, tc.want)
			}
		})
	}
}

// Linear elements that name one road with and without its number give one roadInformation.
func TestLinearRoadNamesMerged(t *testing.T) {
	section := func(name, number string) string {
		el := `<linearElement>`
		if name != "" {
			el += `<roadName><values><value lang="de">` + name + `</value></values></roadName>`
		}
		if number != "" {
			el += `<roadNumber>` + number + `</roadNumber>`
		}
		return `<additonalLinearWithinLinearElement><methodName>ByPoints</methodName><linearWithinLinearElement>` + el + `</linearElement>` +
			`<fromPoint xsi:type="DistanceFromLinearElementStart"><distanceAlong>0</distanceAlong></fromPoint><toPoint xsi:type="DistanceFromLinearElementStart"><distanceAlong>100</distanceAlong></toPoint>` +
			`</linearWithinLinearElement></additonalLinearWithinLinearElement>`
	}
	location := `<groupOfLocations xsi:type="Linear"><linearExtension><extendedLinear>` +
		section("Musterweg", "") + section("Musterweg", "K999") + section("", "K999") + section("Beispielstraße", "") +
		`</extendedLinear></linearExtension></groupOfLocations>`
	doc := tmDoc(rec{typ: "ConstructionWorks", id: "r1", location: location, tail: `<constructionWorkType>constructionWork</constructionWorkType>`}.String())
	p, rep, err := importAll(t, newImporter(t, ProfileTrafficMessages, nil), doc)
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	var roads []string
	for _, nl := range loc.NetworkLocations(firstRecord(t, p).SituationRecordBase().LocationReference) {
		if spd := nl.SupplementaryPositionalDescription; spd != nil {
			for _, g := range spd.RoadInformation {
				ri := is[*datex2v3.RoadInformation](t, g)
				var name, number string
				if ri.RoadName != nil {
					name = *ri.RoadName
				}
				if ri.RoadNumber != nil {
					number = *ri.RoadNumber
				}
				roads = append(roads, name+"/"+number)
			}
		}
	}
	if got, want := fmt.Sprint(roads), "[Musterweg/K999 Beispielstraße/]"; got != want {
		t.Errorf("roads %s, want %s", got, want)
	}
}
