package importer

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
)

// lineEast is a line along latitude 52 with n vertices about 6.9 m apart going east. Every
// vertex with an odd index lies offset metres north of the line.
func lineEast(n int, offset float64) [][2]float64 {
	line := make([][2]float64, n)
	for i := range line {
		lat := 52.0
		if i%2 == 1 {
			lat += offset / (earthRadius * math.Pi / 180)
		}
		line[i] = [2]float64{lat, 9 + float64(i)*0.0001}
	}
	return line
}

// mdmLineDoc is an MDM roadworks record located by a GML line in WGS84.
func mdmLineDoc(line [][2]float64) string {
	loc := `<groupOfLocations xsi:type="Linear"><linearExtension><linearExtended><gmlLineString><srsName>EPSG:4326</srsName><posList>` +
		writePosList(line) + `</posList></gmlLineString></linearExtended></linearExtension></groupOfLocations>`
	return pub{mdm: true, situations: []string{situation("s1", rec{typ: "MaintenanceWorks", id: "r1", location: loc,
		tail: `<operatorActionStatus>approved</operatorActionStatus><roadMaintenanceType>roadworks</roadMaintenanceType>`}.String())}}.String()
}

func TestParseSimplifyLines(t *testing.T) {
	cases := []struct {
		value string
		want  SimplifyLinesFlag
		err   string // part of the error; "" for none
	}{
		{`{"tolerance": 2, "min-points": 11}`, SimplifyLinesFlag{Tolerance: 2, MinPoints: 11}, ""},
		{`{"tolerance": 0.5}`, SimplifyLinesFlag{Tolerance: 0.5, MinPoints: 3}, ""},
		{`{"min-points": 11}`, SimplifyLinesFlag{}, "tolerance is missing"},
		{`{"tolerance": 0}`, SimplifyLinesFlag{}, "greater than 0"},
		{`{"tolerance": -1}`, SimplifyLinesFlag{}, "greater than 0"},
		{`{"tolerance": 2, "min-points": 2}`, SimplifyLinesFlag{}, "at least 3"},
		{`{"tolerance": 2, "points": 11}`, SimplifyLinesFlag{}, "unknown field"},
		{`2`, SimplifyLinesFlag{}, "want an object"},
	}
	for _, c := range cases {
		t.Run(c.value, func(t *testing.T) {
			f, err := parseSimplifyLines(json.RawMessage(c.value))
			if c.err != "" {
				if err == nil || !strings.Contains(err.Error(), c.err) {
					t.Errorf("err %v, want one containing %q", err, c.err)
				}
				return
			}
			if err != nil || f != c.want {
				t.Errorf("%v, %v; want %v", f, err, c.want)
			}
		})
	}
	// A bad value fails when the importer is built, before any input is read.
	if _, err := New(Config{Profile: ProfileMDM, Flags: map[string]json.RawMessage{FlagSimplifyLines: json.RawMessage(`{"tolerance": 0}`)}}); err == nil {
		t.Error("New accepted tolerance 0")
	}
}

func TestDouglasPeucker(t *testing.T) {
	corner := lineEast(10, 0)
	for i := 1; i <= 10; i++ {
		corner = append(corner, [2]float64{52 + float64(i)*0.0001, corner[9][1]})
	}
	spike := lineEast(11, 0)
	spike[5][0] += 0.0005 // about 56 m north
	bump := lineEast(5, 0)
	bump[2][0] += 3 / (earthRadius * math.Pi / 180) // 3 m north
	zigzag := lineEast(11, 0)
	zigzag = append(zigzag[:6], append([][2]float64{{52, zigzag[5][1] - 0.000001}}, zigzag[6:]...)...) // runs back 7 cm
	cases := []struct {
		name string
		line [][2]float64
		want [][2]float64
	}{
		{"jitter within the tolerance", lineEast(13, 1), [][2]float64{{52, 9}, {52, 9.0012}}},
		{"bump beyond the tolerance stays", bump, [][2]float64{bump[0], bump[2], bump[4]}},
		{"corner", corner, [][2]float64{corner[0], corner[9], corner[19]}},
		{"far spike stays", spike, [][2]float64{spike[0], spike[4], spike[5], spike[6], spike[10]}},
		{"short turn-back goes", zigzag, [][2]float64{zigzag[0], zigzag[len(zigzag)-1]}},
		{"two vertices", lineEast(2, 0), lineEast(2, 0)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := douglasPeucker(c.line, 2); writePosList(got) != writePosList(c.want) {
				t.Errorf("%s,\nwant %s", writePosList(got), writePosList(c.want))
			}
		})
	}
}

func TestSimplifyLinesFlag(t *testing.T) {
	line := lineEast(13, 1)
	cases := []struct {
		name  string
		flags map[string]string
		want  string
		info  string // the flag.applied info of the flag; "" for none
	}{
		{"simplified", map[string]string{FlagSimplifyLines: `{"tolerance": 2, "min-points": 11}`}, "52 9 52 9.0012",
			"simplify-lines: 1 lines with at least 11 vertices simplified with a tolerance of 2 m, from 13 to 2 vertices"},
		{"too few vertices", map[string]string{FlagSimplifyLines: `{"tolerance": 2, "min-points": 14}`}, writePosList(line), ""},
		{"without the flag", nil, writePosList(line), ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, rep, err := importAll(t, newImporter(t, ProfileMDM, c.flags), mdmLineDoc(line))
			if err != nil {
				t.Fatalf("%v\n%v", err, rep.Issues)
			}
			l := is[datex2v3.LinearLocationG](t, firstRecord(t, p).SituationRecordBase().LocationReference).LinearLocationBase()
			if got := is[*datex2v3.GmlLineString](t, l.GmlLineString).PosList; got != c.want {
				t.Errorf("posList %q, want %q", got, c.want)
			}
			var found []diag.Issue
			for _, i := range issuesOf(rep, CodeFlagApplied) {
				if strings.HasPrefix(i.Message, FlagSimplifyLines) {
					found = append(found, i)
				}
			}
			if c.info == "" {
				if len(found) > 0 {
					t.Errorf("findings %v, want none", found)
				}
				return
			}
			if len(found) != 1 || found[0].Severity != diag.Info || found[0].Message != c.info {
				t.Errorf("findings %v, want one info %q", found, c.info)
			}
		})
	}
}

// Every linear location is simplified, also one in a group of locations; an area is not.
func TestForEachLinearLocation(t *testing.T) {
	a, b := &datex2v3.LinearLocation{}, &datex2v3.SingleRoadLinearLocation{}
	area := &datex2v3.AreaLocation{GmlMultiPolygon: &datex2v3.GmlMultiPolygon{GmlPolygon: []datex2v3.GmlPolygon{{}}}}
	rec := &datex2v3.MaintenanceWorks{}
	rec.SituationRecordBase().LocationReference = &datex2v3.LocationGroupByList{LocationContainedInGroup: []datex2v3.LocationG{a, b, area}}
	p := &datex2v3.Payload{Publication: &datex2v3.SituationPublication{Situation: []datex2v3.Situation{{
		SituationRecord: []datex2v3.SituationRecordG{rec},
	}}}}
	var got []*datex2v3.LinearLocation
	forEachLinearLocation(p, func(l *datex2v3.LinearLocation) { got = append(got, l) })
	if len(got) != 2 || got[0] != a || got[1] != b.LinearLocationBase() {
		t.Errorf("visited %d linear locations, want the two of the group once each", len(got))
	}
}
