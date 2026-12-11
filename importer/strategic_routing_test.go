package importer

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

// Builders for documents of the StrategicRouting profile 01-00-00.

type latLon [2]float64

func srCoords(p latLon) string {
	return fmt.Sprintf("<pointCoordinates><latitude>%v</latitude><longitude>%v</longitude></pointCoordinates>", p[0], p[1])
}

// srArea is an Area element named tag with one polygon; name is its sectionName, if any.
func srArea(tag, name string, pts ...latLon) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<%s xsi:type="Area"><areaExtension><areaExtended><polygonArea>`, tag)
	if name != "" {
		fmt.Fprintf(&b, `<sectionName><values><value lang="de">%s</value></values></sectionName>`, name)
	}
	for i, p := range pts {
		fmt.Fprintf(&b, `<pointCoordinates index="%d">%s</pointCoordinates>`, i, srCoords(p))
	}
	fmt.Fprintf(&b, `</polygonArea></areaExtended></areaExtension></%s>`, tag)
	return b.String()
}

// sec is a section of a linear element given by points: from and to are distances from its start.
type sec struct {
	from, to  string
	direction string // directionRelativeOnLinearSection, if any
	pts       []latLon
	referent  bool // the distances are from a referent, not from the start
}

func (s sec) String() string {
	var b strings.Builder
	b.WriteString(`<additonalLinearWithinLinearElement><methodName>ByPoints</methodName><linearWithinLinearElement>`)
	if s.direction != "" {
		fmt.Fprintf(&b, `<directionRelativeOnLinearSection>%s</directionRelativeOnLinearSection>`, s.direction)
	}
	b.WriteString(`<linearElement xsi:type="LinearElementByPoints">`)
	ref := func(tag string, i int, p latLon) string {
		if p == (latLon{}) {
			return fmt.Sprintf(`<%s><referentIdentifier>P%d</referentIdentifier><referentType>roadNode</referentType></%s>`, tag, i, tag)
		}
		return fmt.Sprintf(`<%s><referentIdentifier>P%d</referentIdentifier><referentType>roadNode</referentType>%s</%s>`, tag, i, srCoords(p), tag)
	}
	last := len(s.pts) - 1
	b.WriteString(ref("startPointOfLinearElement", 0, s.pts[0]))
	for i := 1; i < last; i++ {
		fmt.Fprintf(&b, `<intermediatePointOnLinearElement index="%d">%s</intermediatePointOnLinearElement>`, i-1, ref("referent", i, s.pts[i]))
	}
	b.WriteString(ref("endPointOfLinearElement", last, s.pts[last]))
	b.WriteString(`</linearElement>`)
	if s.referent {
		fmt.Fprintf(&b, `<fromPoint xsi:type="DistanceFromLinearElementReferent"><distanceAlong>%s</distanceAlong><fromReferent><referentIdentifier>P0</referentIdentifier><referentType>roadNode</referentType></fromReferent></fromPoint>`, s.from)
		fmt.Fprintf(&b, `<toPoint xsi:type="DistanceFromLinearElementReferent"><distanceAlong>%s</distanceAlong><fromReferent><referentIdentifier>P0</referentIdentifier><referentType>roadNode</referentType></fromReferent></toPoint>`, s.to)
	} else {
		fmt.Fprintf(&b, `<fromPoint xsi:type="DistanceFromLinearElementStart"><distanceAlong>%s</distanceAlong></fromPoint>`, s.from)
		fmt.Fprintf(&b, `<toPoint xsi:type="DistanceFromLinearElementStart"><distanceAlong>%s</distanceAlong></toPoint>`, s.to)
	}
	b.WriteString(`</linearWithinLinearElement></additonalLinearWithinLinearElement>`)
	return b.String()
}

// srLinear is a Linear element named tag located by sections.
func srLinear(tag string, sections ...sec) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<%s xsi:type="Linear"><linearExtension><extendedLinear>`, tag)
	for _, s := range sections {
		b.WriteString(s.String())
	}
	fmt.Fprintf(&b, `</extendedLinear></linearExtension></%s>`, tag)
	return b.String()
}

// share is a route weight; with and without hold vehicle types, at most one set each.
type share struct {
	weight        string
	with, without []string
}

func vehicles(tag string, types []string) string {
	var b strings.Builder
	for _, t := range types {
		fmt.Fprintf(&b, `<%s><vehicleType>%s</vehicleType></%s>`, tag, t, tag)
	}
	return b.String()
}

type route struct {
	name     string
	original bool
	shares   []share
	extra    string // additionalManagement elements
	line     []sec
}

func (r route) String() string {
	var b strings.Builder
	b.WriteString(`<route>`)
	if r.name != "" {
		fmt.Fprintf(&b, `<nameOfRoute><values><value lang="de">%s</value></values></nameOfRoute>`, r.name)
	}
	fmt.Fprintf(&b, `<originalRoute>%v</originalRoute>%s`, r.original, r.extra)
	for i, s := range r.shares {
		fmt.Fprintf(&b, `<weightingAndVehicleClassification index="%d"><weightingAndVehicleClassification><weight>%s</weight>%s%s</weightingAndVehicleClassification></weightingAndVehicleClassification>`,
			i, s.weight, vehicles("validForVehiclesWithCharacteristics", s.with), vehicles("validForVehiclesWithoutCharacteristics", s.without))
	}
	line := r.line
	if line == nil {
		line = []sec{{from: "0", to: "100", pts: []latLon{{54.3, 9.6}, {54.301, 9.6}}}}
	}
	fmt.Fprintf(&b, `<itinerary xsi:type="ItineraryByIndexedLocations"><locationContainedInItinerary index="0">%s</locationContainedInItinerary></itinerary></route>`, srLinear("location", line...))
	return b.String()
}

var (
	srClosure = []latLon{{54.299, 9.604}, {54.299, 9.606}, {54.301, 9.606}, {54.301, 9.604}}
	srOrigin  = []latLon{{54.299, 9.599}, {54.299, 9.601}, {54.301, 9.601}, {54.301, 9.599}}
)

// srRecord is the GeneralNetworkManagement record r1 whose extension is extended; cause, if any, is
// a cause element.
func srRecord(cause, extended string) string {
	return rec{typ: "GeneralNetworkManagement", id: "r1", location: cause + srArea("groupOfLocations", "", srClosure...),
		tail: `<complianceOption>advisory</complianceOption><generalNetworkManagementType>other</generalNetworkManagementType>` +
			`<generalNetworkManagementExtension>` + extended + `</generalNetworkManagementExtension>`}.String()
}

// srRoutes is a StrategicRouteManagement with a trigger origin and the routes.
func srRoutes(routes ...route) string {
	var b strings.Builder
	b.WriteString(`<generalNetworkManagementExtended xsi:type="StrategicRouteManagement">`)
	b.WriteString(`<nameOfRouteManagement><values><value lang="de">Strategie</value></values></nameOfRouteManagement>`)
	b.WriteString(`<triggerOrigin><triggerDescription>West</triggerDescription>` + srArea("location", "Westen", srOrigin...) + `</triggerOrigin>`)
	for _, r := range routes {
		b.WriteString(r.String())
	}
	b.WriteString(`</generalNetworkManagementExtended>`)
	return b.String()
}

func srDoc(records ...string) string {
	return pub{extension: ` extensionName="StrategicRouting" extensionVersion="01-00-00"`, situations: []string{situation("s1", records...)}}.String()
}

// enhanced returns the enhanced rerouting of the first record.
func enhanced(t *testing.T, p *datex2v3.Payload) *datex2v3.ReroutingManagementEnhanced {
	t.Helper()
	g := is[*datex2v3.GeneralNetworkManagement](t, firstRecord(t, p))
	if g.NetworkManagementExtension == nil || g.NetworkManagementExtension.ReroutingManagementEnhanced == nil {
		t.Fatal("the record has no enhanced rerouting")
	}
	return g.NetworkManagementExtension.ReroutingManagementEnhanced
}

// shares lists the allocations of a route as "proportion condition".
func shares(t *testing.T, rd *datex2v3.RouteDescription) []string {
	t.Helper()
	var out []string
	for _, a := range rd.RouteAllocation {
		ba := is[*datex2v3.BasicAllocation](t, a)
		cond := is[*datex2v3.RerVehicleCondition](t, ba.Condition)
		var types []string
		for _, v := range cond.VehicleCharacteristics.VehicleType {
			types = append(types, string(v.Value))
		}
		s := fmt.Sprintf("%v %s", *ba.RouteProportion, strings.Join(types, ","))
		if cond.Negate != nil && *cond.Negate {
			s += " negated"
		}
		out = append(out, s)
	}
	return out
}

func TestStrategicRoutes(t *testing.T) {
	doc := srDoc(srRecord("", srRoutes(
		route{name: "Original", original: true, shares: []share{{"20", []string{"car"}, nil}, {"0", []string{"lorry"}, nil}}},
		route{name: "U1", shares: []share{{"80", []string{"car"}, nil}, {"100", []string{"lorry"}, nil}},
			extra: `<additionalManagement><additionalManagementType>capacitiesAvailable</additionalManagementType></additionalManagement>`},
	)))
	p, rep, err := importAll(t, newImporter(t, ProfileStrategicRouting, nil), doc)
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	e := enhanced(t, p)
	if e.Name == nil || e.Name.Values[0].Value != "Strategie" {
		t.Errorf("name %v, want Strategie", e.Name)
	}
	if len(e.RoutingOrigin) != 1 || len(e.RoutingDestination) != 0 {
		t.Fatalf("%d routing origins and %d destinations, want 1 and 0", len(e.RoutingOrigin), len(e.RoutingDestination))
	}
	mp := is[*datex2v3.AreaLocation](t, e.RoutingOrigin[0]).GmlMultiPolygon
	if mp == nil || len(mp.GmlPolygon) != 1 {
		t.Fatalf("routing origin %+v, want one polygon", e.RoutingOrigin[0])
	}
	if want := "54.299 9.599 54.299 9.601 54.301 9.601 54.301 9.599 54.299 9.599"; mp.GmlPolygon[0].Exterior.PosList != want {
		t.Errorf("ring %q, want %q", mp.GmlPolygon[0].Exterior.PosList, want)
	}
	if mp.GmlAreaName == nil || mp.GmlAreaName.Values[0].Value != "Westen" {
		t.Errorf("area name %v, want the section name Westen", mp.GmlAreaName)
	}
	if e.OriginalRoute == nil || len(e.AlternativeRoute) != 1 {
		t.Fatalf("original %v, %d alternative routes; want one each", e.OriginalRoute, len(e.AlternativeRoute))
	}
	if got := strings.Join(shares(t, e.OriginalRoute), "; "); got != "20 car; 0 lorry" {
		t.Errorf("original route shares %q", got)
	}
	alt := &e.AlternativeRoute[0]
	if got := strings.Join(shares(t, alt), "; "); got != "80 car; 100 lorry" {
		t.Errorf("alternative route shares %q", got)
	}
	if alt.CapacityAvailable == nil || !*alt.CapacityAvailable {
		t.Errorf("capacityAvailable %v, want true", alt.CapacityAvailable)
	}
	it := is[*datex2v3.ItineraryByIndexedLocations](t, alt.Itinerary)
	if got := posListOf(t, it.LocationContainedInItinerary[0].Location); got != "54.3 9.6 54.3008993 9.6" { // 100 m north
		t.Errorf("route line %q", got)
	}
	if got := issuesOf(rep, CodeRoutes); len(got) > 0 {
		t.Errorf("the shares add up: %v", got)
	}
	var trigger bool
	for _, i := range issuesOf(rep, d2rt.CodeDroppedMember) {
		trigger = trigger || strings.HasPrefix(i.Message, "triggerDescription")
	}
	if !trigger {
		t.Errorf("the trigger description is not reported: %v", rep.Issues)
	}
}

func TestRouteShares(t *testing.T) {
	car := []string{"car"}
	cases := []struct {
		name    string
		flags   map[string]string
		routes  []route
		want    []string      // shares of the routes, "|" between routes
		finding diag.Severity // of the routes.allocation finding
		none    bool          // no finding
	}{
		{"percent", nil,
			[]route{{original: true, shares: []share{{"30", car, nil}}}, {shares: []share{{"70", car, nil}}}},
			[]string{"30 car", "70 car"}, 0, true},
		{"fractions without flag", nil,
			[]route{{original: true, shares: []share{{"0.3", car, nil}}}, {shares: []share{{"0.7", car, nil}}}},
			[]string{"0.3 car", "0.7 car"}, diag.Error, false},
		{"fractions with flag", map[string]string{FlagRouteWeightScale: `"fraction"`},
			[]route{{original: true, shares: []share{{"0.3", car, nil}}}, {shares: []share{{"0.7", car, nil}}}},
			[]string{"30 car", "70 car"}, 0, true},
		{"percent flag", map[string]string{FlagRouteWeightScale: `"percent"`},
			[]route{{original: true, shares: []share{{"0.3", car, nil}}}, {shares: []share{{"0.7", car, nil}}}},
			[]string{"0.3 car", "0.7 car"}, diag.Warning, false},
		{"missing share", nil,
			[]route{{original: true, shares: []share{{"30", car, nil}}}, {shares: []share{{"60", car, nil}}}},
			[]string{"30 car", "60 car"}, diag.Warning, false},
		{"all but lorries", nil,
			[]route{{original: true, shares: []share{{"0", nil, []string{"lorry"}}}}, {shares: []share{{"100", nil, []string{"lorry"}}}}},
			[]string{"0 lorry negated", "100 lorry negated"}, 0, true},
		{"all vehicles", nil,
			[]route{{original: true, shares: []share{{"50", nil, nil}}}, {shares: []share{{"50", nil, nil}}}},
			[]string{"50 anyVehicle", "50 anyVehicle"}, 0, true},
		{"two vehicle sets", nil,
			[]route{{original: true, shares: []share{{"100", car, []string{"lorry"}}}}, {shares: []share{{"0", car, nil}, {"100", nil, nil}}}},
			[]string{"", "0 car; 100 anyVehicle"}, diag.Warning, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, rep, err := importAll(t, newImporter(t, ProfileStrategicRouting, c.flags), srDoc(srRecord("", srRoutes(c.routes...))))
			if (err != nil) != (!c.none && c.finding == diag.Error) {
				t.Fatalf("err %v\n%v", err, rep.Issues)
			}
			found := issuesOf(rep, CodeRoutes)
			if c.none && len(found) > 0 || !c.none && (len(found) == 0 || found[0].Severity != c.finding) {
				t.Errorf("findings %v, want none %v or severity %s", found, c.none, c.finding)
			}
			e := enhanced(t, p)
			got := []string{strings.Join(shares(t, e.OriginalRoute), "; ")}
			for i := range e.AlternativeRoute {
				got = append(got, strings.Join(shares(t, &e.AlternativeRoute[i]), "; "))
			}
			if strings.Join(got, "|") != strings.Join(c.want, "|") {
				t.Errorf("shares %q, want %q", got, c.want)
			}
		})
	}
}

func TestSecondOriginalRoute(t *testing.T) {
	doc := srDoc(srRecord("", srRoutes(
		route{original: true, shares: []share{{"50", nil, nil}}},
		route{original: true, shares: []share{{"50", nil, nil}}},
	)))
	_, rep, err := importAll(t, newImporter(t, ProfileStrategicRouting, nil), doc)
	if err == nil {
		t.Fatal("no error")
	}
	if got := issuesOf(rep, CodeRoutes); len(got) != 1 || !strings.Contains(got[0].Message, "second original route") {
		t.Errorf("want one finding on the second original route; got %v", got)
	}
}

// The additional management of a route becomes capacity measures of the route description, except
// capacitiesAvailable, which is a member of its own.
func TestRouteAdditionalManagement(t *testing.T) {
	var extra strings.Builder
	for _, typ := range []string{"capacitiesAvailable", "extendedGreenPeriod", "synchronisedTrafficSignals", "openedExtraLane", "other"} {
		fmt.Fprintf(&extra, `<additionalManagement><additionalManagementType>%s</additionalManagementType></additionalManagement>`, typ)
	}
	doc := srDoc(srRecord("", srRoutes(
		route{name: "Original", original: true, shares: []share{{"0", []string{"car"}, nil}}},
		route{name: "U1", shares: []share{{"100", []string{"car"}, nil}}, extra: extra.String()},
	)))
	p, rep, err := importAll(t, newImporter(t, ProfileStrategicRouting, nil), doc)
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	e := enhanced(t, p)
	if len(e.AlternativeRoute) != 1 {
		t.Fatalf("%d alternative routes, want 1", len(e.AlternativeRoute))
	}
	rd := e.AlternativeRoute[0]
	if rd.CapacityAvailable == nil || !*rd.CapacityAvailable {
		t.Errorf("capacityAvailable %v, want true", rd.CapacityAvailable)
	}
	var got []string
	for _, m := range rd.CapacityManagementMeasure {
		s := string(m.Measure.Value)
		for _, a := range m.Action {
			s += "/" + string(a.Value)
		}
		got = append(got, s)
	}
	want := "signalMeasures/modifiedGreenPeriod signalMeasures/synchronizedTrafficSignals capacityIncrease/openedExtraLane other"
	if strings.Join(got, " ") != want {
		t.Errorf("measures %q, want %q", strings.Join(got, " "), want)
	}
	for _, i := range issuesOf(rep, d2rt.CodeDroppedMember) {
		if strings.Contains(i.Path, "/additionalManagement") {
			t.Errorf("dropped: %v", i)
		}
	}
}

// Each type of traffic signal management becomes the action of the signal measure.
func TestTrafficSignalActions(t *testing.T) {
	for typ, want := range map[string]datex2v3.CapacityManagementActionEnum{
		"extendedGreenPeriod":        datex2v3.CapacityManagementActionModifiedGreenPeriod,
		"synchronizedTrafficSignals": datex2v3.CapacityManagementActionSynchronizedTrafficSignals,
		"other":                      datex2v3.CapacityManagementActionOther,
	} {
		ext := `<generalNetworkManagementExtended xsi:type="TrafficSignalManagement"><trafficSignalManagementType>` + typ +
			`</trafficSignalManagementType></generalNetworkManagementExtended>`
		p, rep, err := importAll(t, newImporter(t, ProfileStrategicRouting, nil), srDoc(srRecord("", ext)))
		if err != nil {
			t.Fatalf("%s: %v\n%v", typ, err, rep.Issues)
		}
		g := is[*datex2v3.GeneralNetworkManagement](t, firstRecord(t, p))
		if g.NetworkManagementExtension == nil || g.NetworkManagementExtension.CapacityManagement == nil {
			t.Fatalf("%s: no capacity management", typ)
		}
		ms := g.NetworkManagementExtension.CapacityManagement.CapacityManagementMeasure
		if len(ms) != 1 {
			t.Fatalf("%s: %d measures, want 1", typ, len(ms))
		}
		m := ms[0]
		if m.Measure.Value != datex2v3.CapacityManagementMeasureSignalMeasures || len(m.Action) != 1 || m.Action[0].Value != want {
			t.Errorf("%s: measure %q, actions %v; want signalMeasures/%s", typ, m.Measure.Value, m.Action, want)
		}
	}
}

// A management type that is not a literal of its enumeration fails the import, as other invalid
// literals do.
func TestInvalidManagementTypes(t *testing.T) {
	signals := `<generalNetworkManagementExtended xsi:type="TrafficSignalManagement">` +
		`<trafficSignalManagementType>bogus</trafficSignalManagementType></generalNetworkManagementExtended>`
	route := srRoutes(
		route{name: "Original", original: true, shares: []share{{"0", []string{"car"}, nil}}},
		route{name: "U1", shares: []share{{"100", []string{"car"}, nil}},
			extra: `<additionalManagement><additionalManagementType>bogus</additionalManagementType></additionalManagement>`},
	)
	for _, tc := range []struct{ name, ext, path string }{
		{"signals", signals, "/trafficSignalManagementType"},
		{"route", route, "/additionalManagementType"},
	} {
		_, rep, err := importAll(t, newImporter(t, ProfileStrategicRouting, nil), srDoc(srRecord("", tc.ext)))
		if err == nil {
			t.Errorf("%s: imported without error", tc.name)
		}
		n := 0
		for _, i := range issuesOf(rep, d2rt.CodeConvertEnum) {
			if i.Severity == diag.Error && strings.HasSuffix(i.Path, tc.path) && strings.Contains(i.Message, `"bogus"`) {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%s: want one error on %s; got %v", tc.name, tc.path, rep.Issues)
		}
	}
}

// A traffic signal management becomes a v3.7 capacity management with one signal measure, which
// the RTTI profile leaves out.
func TestTrafficSignalManagement(t *testing.T) {
	ext := `<generalNetworkManagementExtended xsi:type="TrafficSignalManagement">` +
		`<additionalGreenTime>10</additionalGreenTime><recommendedSpeed>50</recommendedSpeed>` +
		`<trafficSignalManagementType>extendedGreenPeriod</trafficSignalManagementType>` +
		`<trafficSignal index="0"><trafficSignal><additionalGreenTimeOverwrite>15</additionalGreenTimeOverwrite>` +
		`<midpointOfJunction><pointByCoordinates><pointCoordinates><latitude>54.3</latitude><longitude>9.6</longitude></pointCoordinates></pointByCoordinates></midpointOfJunction>` +
		`</trafficSignal></trafficSignal></generalNetworkManagementExtended>`
	p, rep, err := importAll(t, newImporter(t, ProfileStrategicRouting, nil), srDoc(srRecord("", ext)))
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	g := is[*datex2v3.GeneralNetworkManagement](t, firstRecord(t, p))
	if g.NetworkManagementExtension == nil || g.NetworkManagementExtension.CapacityManagement == nil {
		t.Fatalf("extension %+v, want a capacity management", g.NetworkManagementExtension)
	}
	ms := g.NetworkManagementExtension.CapacityManagement.CapacityManagementMeasure
	if len(ms) != 1 {
		t.Fatalf("%d measures, want 1", len(ms))
	}
	m := ms[0]
	if m.Measure.Value != datex2v3.CapacityManagementMeasureSignalMeasures || len(m.Action) != 1 || m.Action[0].Value != datex2v3.CapacityManagementActionModifiedGreenPeriod {
		t.Errorf("measure %q, actions %v", m.Measure.Value, m.Action)
	}
	if m.DefaultGreenTimeAdjustment == nil || *m.DefaultGreenTimeAdjustment != 10 || m.RecommendedSpeed == nil || *m.RecommendedSpeed != 50 {
		t.Errorf("green time %v, speed %v; want 10 s and 50 km/h", m.DefaultGreenTimeAdjustment, m.RecommendedSpeed)
	}
	if len(m.TrafficSignal) != 1 {
		t.Fatalf("%d traffic signals, want 1", len(m.TrafficSignal))
	}
	sig := m.TrafficSignal[0]
	pt := is[*datex2v3.PointLocation](t, sig.NotionalMidPoint)
	if sig.GreenTimeAdjustmentOverride == nil || *sig.GreenTimeAdjustmentOverride != 15 || pt.PointByCoordinates == nil ||
		pt.PointByCoordinates.PointCoordinates.Latitude != 54.3 {
		t.Errorf("traffic signal %+v, midpoint %+v", sig, pt)
	}
	if got := issuesOf(rep, d2rt.CodeDroppedExtension); len(got) != 0 {
		t.Errorf("want no dropped extension; got %v", got)
	}

	// The RTTI profile has no capacity management.
	im, err := New(Config{Profile: ProfileStrategicRouting})
	if err != nil {
		t.Fatal(err)
	}
	p, rep, err = im.Import(context.Background(), strings.NewReader(srDoc(srRecord("", ext))))
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	if g := is[*datex2v3.GeneralNetworkManagement](t, firstRecord(t, p)); g.NetworkManagementExtension != nil {
		t.Errorf("extension %+v kept under the RTTI profile, want none", g.NetworkManagementExtension)
	}
	n := 0
	for _, i := range issuesOf(rep, d2rt.CodeMemberNotAllowed) {
		if strings.HasSuffix(i.Path, "/capacityManagement") && i.Severity == diag.Warning {
			n++
		}
	}
	if n != 1 {
		t.Errorf("want one warning on the removed capacity management; got %v", rep.Issues)
	}
}

func TestCauseTypeExtended(t *testing.T) {
	cases := map[string]datex2v3.CauseTypeEnum{
		"completeClosure":           datex2v3.CauseTypeRoadOrCarriagewayOrLaneManagement,
		"event":                     datex2v3.CauseTypePublicEvent,
		"poorEnvironmentConditions": datex2v3.CauseTypePoorEnvironment,
		"roadWorks":                 datex2v3.CauseTypeRoadMaintenance,
	}
	cause := func(causeType, extended string) string {
		return `<cause xsi:type="NonManagedCause">` + causeType +
			`<nonManagedCauseExtension><nonManagedCauseExtended><causeTypeExtended>` + extended + `</causeTypeExtended></nonManagedCauseExtended></nonManagedCauseExtension></cause>`
	}
	for ext, want := range cases {
		p, rep, err := importAll(t, newImporter(t, ProfileStrategicRouting, nil), srDoc(srRecord(cause("", ext), srRoutes(route{original: true, shares: []share{{"100", nil, nil}}}))))
		if err != nil {
			t.Fatalf("%s: %v\n%v", ext, err, rep.Issues)
		}
		c := is[*datex2v3.Cause](t, firstRecord(t, p).SituationRecordBase().Cause)
		if c.CauseType.Value != want {
			t.Errorf("%s: cause type %q, want %q", ext, c.CauseType.Value, want)
		}
	}
	// A cause type of the schema wins.
	p, rep, err := importAll(t, newImporter(t, ProfileStrategicRouting, nil),
		srDoc(srRecord(cause("<causeType>accident</causeType>", "roadWorks"), srRoutes(route{original: true, shares: []share{{"100", nil, nil}}}))))
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	if c := is[*datex2v3.Cause](t, firstRecord(t, p).SituationRecordBase().Cause); c.CauseType.Value != datex2v3.CauseTypeAccident {
		t.Errorf("cause type %q, want accident", c.CauseType.Value)
	}
}

// v3.7 JSON allows language codes in lower case only.
func TestLanguageLowerCase(t *testing.T) {
	works := rec{typ: "MaintenanceWorks", id: "r1", tail: `<operatorActionStatus>approved</operatorActionStatus><roadMaintenanceType>roadworks</roadMaintenanceType>`}.String()
	works = strings.Replace(works, "<groupOfLocations", `<generalPublicComment><comment><values><value lang="EN">Works</value></values></comment></generalPublicComment><groupOfLocations`, 1)
	p, rep, err := importAll(t, newImporter(t, ProfileV23, nil), pub{lang: "DE", situations: []string{situation("s1", works)}}.String())
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	if lang := is[*datex2v3.SituationPublication](t, p.Publication).Lang; lang != "de" {
		t.Errorf("publication language %q, want de", lang)
	}
	c := firstRecord(t, p).SituationRecordBase().GeneralPublicComment
	if len(c) != 1 || c[0].Comment.Values[0].Lang != "en" {
		t.Errorf("comment %+v, want language en", c)
	}
	if got := issuesOf(rep, CodeLanguage); len(got) != 2 {
		t.Errorf("want two infos; got %v", got)
	}
}
