package importer

import (
	"math"
	"strings"
	"testing"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

// The points of the lines below: A to B runs 1111.95 m north, B to C 653.6 m east.
var (
	ptA = latLon{54, 9}
	ptB = latLon{54.01, 9}
	ptC = latLon{54.01, 9.01}
)

// halfAB is half the distance from A to B in metres.
var halfAB = strings.TrimRight(strings.TrimRight(formatCoord(math.Round(earthRadius*0.005*math.Pi/180*1e4)/1e4), "0"), ".")

func TestPointsLine(t *testing.T) {
	whole := map[string]string{FlagZeroSectionWhole: "true"}
	cases := []struct {
		name     string
		flags    map[string]string
		sections []sec
		want     string        // the line; "" for none
		finding  diag.Severity // of the last location.points-line finding
		message  string        // part of its message
		fails    bool          // the conversion fails on another finding
	}{
		{"whole element", whole, []sec{{from: "0", to: "0", pts: []latLon{ptA, ptB, ptC}}},
			"54 9 54.01 9 54.01 9.01", diag.Info, "1 linear elements", false},
		{"0 to 0 without flag", nil, []sec{{from: "0", to: "0", pts: []latLon{ptA, ptB, ptC}}},
			"", diag.Warning, "runs from 0 m to 0 m", false},
		{"first half", nil, []sec{{from: "0", to: halfAB, pts: []latLon{ptA, ptB, ptC}}},
			"54 9 54.005 9", diag.Info, "1 linear elements", false},
		{"middle", nil, []sec{{from: halfAB, to: "1500", pts: []latLon{ptA, ptB, ptC}}},
			"54.005 9 54.01 9 54.01 9.0059386", diag.Info, "1 linear elements", false},
		{"beyond the end", nil, []sec{{from: "0", to: "5000", pts: []latLon{ptA, ptB}}},
			"54 9 54.01 9", diag.Info, "1 linear elements", false},
		{"backwards", nil, []sec{{from: "100", to: "50", pts: []latLon{ptA, ptB}}},
			"", diag.Warning, "runs from 100 m to 50 m", false},
		{"opposite", whole, []sec{{from: "0", to: "0", direction: "opposite", pts: []latLon{ptA, ptB, ptC}}},
			"54.01 9.01 54.01 9 54 9", diag.Info, "1 linear elements", false},
		{"joined", whole, []sec{{from: "0", to: "0", pts: []latLon{ptA, ptB}}, {from: "0", to: "0", pts: []latLon{ptB, ptC}}},
			"54 9 54.01 9 54.01 9.01", diag.Info, "2 linear elements", false},
		{"gap", whole, []sec{{from: "0", to: "0", pts: []latLon{ptA, ptB}}, {from: "0", to: "0", pts: []latLon{ptC, {54.02, 9.01}}}},
			"", diag.Warning, "sections 1 and 2 are 653 m apart", false},
		{"element in one place", whole, []sec{{from: "0", to: "0", pts: []latLon{ptA, ptB}}, {from: "0", to: "0", pts: []latLon{ptB, ptB}}},
			"54 9 54.01 9", diag.Info, "1 linear elements", false},
		{"no length", whole, []sec{{from: "0", to: "0", pts: []latLon{ptA, ptA}}},
			"", diag.Warning, "cover no length", false},
		{"distances from a referent", nil, []sec{{from: "0", to: "100", referent: true, pts: []latLon{ptA, ptB}}},
			"", diag.Warning, "not given by distances from the start", false},
		{"some points without coordinates", nil, []sec{{from: "0", to: "100", pts: []latLon{ptA, ptB}}, {from: "0", to: "100", pts: []latLon{ptB, {}}}},
			"", diag.Warning, "1 of 2 sections", false},
		{"invalid coordinates", nil, []sec{{from: "0", to: "100", pts: []latLon{ptA, {95, 9}}}},
			"", diag.Warning, "point P1 of the linear element of section 1 has no valid coordinates", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			doc := tmDoc(rec{typ: "ConstructionWorks", id: "r1", location: srLinear("groupOfLocations", c.sections...),
				tail: `<constructionWorkType>constructionWork</constructionWorkType>`}.String())
			p, rep, err := importAll(t, newImporter(t, ProfileTrafficMessages, c.flags), doc)
			if (err != nil) != c.fails {
				t.Fatalf("%v\n%v", err, rep.Issues)
			}
			if c.fails {
				if len(issuesOf(rep, CodeCoordinates)) == 0 {
					t.Errorf("no %s error; issues %v", CodeCoordinates, rep.Issues)
				}
			} else if got := lineOf(t, p); got != c.want {
				t.Errorf("line %q, want %q", got, c.want)
			}
			found := issuesOf(rep, CodePointsLine)
			if len(found) == 0 {
				t.Fatalf("no %s finding; issues %v", CodePointsLine, rep.Issues)
			}
			if last := found[len(found)-1]; last.Severity != c.finding || !strings.Contains(last.Message, c.message) {
				t.Errorf("finding %s, want %s containing %q", last, c.finding, c.message)
			}
		})
	}
}

// Points less than a centimetre apart become one vertex of the drawn line.
func TestPointsLineDropsRepeatedVertices(t *testing.T) {
	doc := tmDoc(rec{typ: "ConstructionWorks", id: "r1",
		location: srLinear("groupOfLocations", sec{from: "0", to: "0", pts: []latLon{ptA, {54.00000001, 9}, ptB}}),
		tail:     `<constructionWorkType>constructionWork</constructionWorkType>`}.String())
	p, rep, err := importAll(t, newImporter(t, ProfileTrafficMessages, map[string]string{FlagZeroSectionWhole: "true"}), doc)
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	if got, want := lineOf(t, p), "54 9 54.01 9"; got != want {
		t.Errorf("line %q, want %q", got, want)
	}
	const want = "the line: 1 repeated vertex dropped, equal to the vertex before after rounding to 7 decimals"
	if got := issuesOf(rep, CodeVertexRepeat); len(got) != 1 || got[0].Severity != diag.Info || got[0].Message != want {
		t.Errorf("findings %v, want one info %q", got, want)
	}
}

// Linear elements given by referents alone have no coordinates to draw a line through.
func TestPointsLineWithoutCoordinates(t *testing.T) {
	doc := tmDoc(rec{typ: "ConstructionWorks", id: "r1",
		location: srLinear("groupOfLocations", sec{from: "0", to: "100", pts: []latLon{{}, {}}}),
		tail:     `<constructionWorkType>constructionWork</constructionWorkType>`}.String())
	_, rep, err := importAll(t, newImporter(t, ProfileTrafficMessages, nil, WithFullModel()), doc)
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	if got := issuesOf(rep, CodePointsLine); len(got) > 0 {
		t.Errorf("findings %v, want none", got)
	}
}

func TestPolygonArea(t *testing.T) {
	area := func(polygons ...string) string {
		return rec{typ: "GeneralNetworkManagement", id: "r1",
			location: `<groupOfLocations xsi:type="Area"><areaExtension><areaExtended>` + strings.Join(polygons, "") + `</areaExtended></areaExtension></groupOfLocations>`,
			tail:     `<complianceOption>advisory</complianceOption><generalNetworkManagementType>other</generalNetworkManagementType>`}.String()
	}
	polygon := func(name string, idx []string, pts ...latLon) string {
		var b strings.Builder
		b.WriteString("<polygonArea>")
		if name != "" {
			b.WriteString(`<sectionName><values><value lang="de">` + name + `</value></values></sectionName>`)
		}
		for i, p := range pts {
			b.WriteString(`<pointCoordinates index="` + idx[i] + `">` + srCoords(p) + `</pointCoordinates>`)
		}
		b.WriteString("</polygonArea>")
		return b.String()
	}
	square := []latLon{{54, 9}, {54, 9.01}, {54.01, 9.01}, {54.01, 9}}
	const ring = "54 9 54 9.01 54.01 9.01 54.01 9 54 9"
	multi := func(t *testing.T, p *datex2v3.Payload) *datex2v3.GmlMultiPolygon {
		t.Helper()
		mp := is[*datex2v3.AreaLocation](t, firstRecord(t, p).SituationRecordBase().LocationReference).GmlMultiPolygon
		if mp == nil {
			t.Fatal("no multipolygon")
		}
		return mp
	}

	t.Run("index order and closed ring", func(t *testing.T) {
		// The points are written out of index order, and the last repeats the first.
		doc := srDoc(area(polygon("Mitte", []string{"1", "0", "3", "2", "4"}, square[1], square[0], square[3], square[2], square[0])))
		p, rep, err := importAll(t, newImporter(t, ProfileStrategicRouting, nil), doc)
		if err != nil {
			t.Fatalf("%v\n%v", err, rep.Issues)
		}
		mp := multi(t, p)
		if len(mp.GmlPolygon) != 1 || mp.GmlPolygon[0].Exterior.PosList != ring {
			t.Errorf("polygons %+v, want one ring %q", mp.GmlPolygon, ring)
		}
		if mp.GmlAreaName == nil || mp.GmlAreaName.Values[0].Value != "Mitte" {
			t.Errorf("area name %v, want Mitte", mp.GmlAreaName)
		}
	})
	t.Run("two polygons", func(t *testing.T) {
		idx := []string{"0", "1", "2", "3"}
		doc := srDoc(area(polygon("Nord", idx, square...), polygon("Süd", idx, square...)))
		p, rep, err := importAll(t, newImporter(t, ProfileStrategicRouting, nil), doc)
		if err != nil {
			t.Fatalf("%v\n%v", err, rep.Issues)
		}
		if mp := multi(t, p); len(mp.GmlPolygon) != 2 || mp.GmlAreaName != nil {
			t.Errorf("%d polygons named %v, want 2 without a name", len(mp.GmlPolygon), mp.GmlAreaName)
		}
		var names int
		for _, i := range issuesOf(rep, d2rt.CodeDroppedMember) {
			if strings.HasSuffix(i.Path, "sectionName") {
				names++
			}
		}
		if names != 2 {
			t.Errorf("%d section names reported, want 2: %v", names, rep.Issues)
		}
	})
	t.Run("too few points", func(t *testing.T) {
		doc := srDoc(area(polygon("", []string{"0", "1", "2"}, square[0], square[1], square[0])))
		_, rep, err := importAll(t, newImporter(t, ProfileStrategicRouting, nil), doc)
		if err == nil {
			t.Fatal("no error")
		}
		if got := issuesOf(rep, CodeCoordinates); len(got) != 1 || !strings.Contains(got[0].Message, "at least three different points") {
			t.Errorf("want one finding on the points; got %v", got)
		}
	})
}

func TestDistanceAndCutLine(t *testing.T) {
	if got, want := distance(ptA, ptB), earthRadius*0.01*math.Pi/180; math.Abs(got-want) > 1e-6 {
		t.Errorf("distance %v, want %v", got, want)
	}
	line := [][2]float64{ptA, ptB, ptC}
	ab := distance(ptA, ptB)
	cases := []struct {
		a, b float64
		want [][2]float64
	}{
		{0, ab, [][2]float64{ptA, ptB}},
		{ab, lineLength(line), [][2]float64{ptB, ptC}},
		{ab / 4, ab / 2, [][2]float64{{54.0025, 9}, {54.005, 9}}},
	}
	for _, c := range cases {
		got := cutLine(line, c.a, c.b)
		if len(got) != len(c.want) {
			t.Errorf("cut %v..%v: %v, want %v", c.a, c.b, got, c.want)
			continue
		}
		for i := range got {
			if math.Abs(got[i][0]-c.want[i][0]) > 1e-9 || math.Abs(got[i][1]-c.want[i][1]) > 1e-9 {
				t.Errorf("cut %v..%v: %v, want %v", c.a, c.b, got, c.want)
				break
			}
		}
	}
}
