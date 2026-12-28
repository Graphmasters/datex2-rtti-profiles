package importer

import (
	"slices"
	"strings"
	"testing"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3/rtti"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

// opposing is a works record on opposingLanes, which v3.7 cannot express.
func opposing(id string) string {
	return rec{typ: "MaintenanceWorks", id: id, tail: `<operatorActionStatus>approved</operatorActionStatus><roadMaintenanceType>roadworks</roadMaintenanceType>`,
		location: strings.Replace(point, "<pointByCoordinates>", "<supplementaryPositionalDescription><affectedCarriagewayAndLanes><carriageway>mainCarriageway</carriageway><lane>opposingLanes</lane></affectedCarriagewayAndLanes></supplementaryPositionalDescription><pointByCoordinates>", 1)}.String()
}

func droppedIDs(rep *diag.Report) []string {
	var out []string
	for _, d := range rep.Dropped {
		out = append(out, d.SituationID+"/"+d.RecordID)
	}
	return out
}

func TestOpposingLanesFailByDefault(t *testing.T) {
	_, rep, err := importAll(t, newImporter(t, ProfileV23, nil), pub{situations: []string{situation("s1", works("r1"), opposing("r2"))}}.String())
	if err == nil {
		t.Errorf("no error: %v", rep.Issues)
	}
}

func TestErrorPolicyDropRecord(t *testing.T) {
	badHeader := strings.Replace(situation("s2", works("r2")), "noRestriction", "nope", 1)
	if !strings.Contains(badHeader, "nope") {
		t.Fatal("the situation has no confidentiality to replace")
	}
	cases := []struct {
		name          string
		situations    []string
		want, dropped []string
	}{
		{"only the record", []string{situation("s1", works("r1"), opposing("r2")), situation("s2", works("r3"))},
			[]string{"s1:r1", "s2:r3"}, []string{"s1/r2"}},
		{"the last record of a situation", []string{situation("s1", works("r1")), situation("s2", opposing("r2"))},
			[]string{"s1:r1"}, []string{"s2/r2", "s2/"}},
		{"nothing wrong", []string{situation("s1", works("r1"))}, []string{"s1:r1"}, nil},
		{"an error of the situation itself", []string{situation("s1", works("r1")), badHeader}, []string{"s1:r1"}, []string{"s2/"}},
	}
	im, err := New(Config{Profile: ProfileV23, OnError: OnErrorDropRecord}, WithFullModel())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, rep, err := importAll(t, im, pub{situations: tc.situations}.String())
			if err != nil {
				t.Fatalf("%v\n%v", err, rep.Issues)
			}
			if got := ids(p); !slices.Equal(got, tc.want) {
				t.Errorf("records %v, want %v", got, tc.want)
			}
			if got := droppedIDs(rep); !slices.Equal(got, tc.dropped) {
				t.Errorf("dropped %v, want %v", got, tc.dropped)
			}
		})
	}
}

// The records derived from a record with an error go with it.
func TestDropRecordWithDerived(t *testing.T) {
	bad := strings.Replace(extendedWorks("r1", "<laneStatusCoded>2xoo</laneStatusCoded>"), "<latitude>52.1</latitude>", "<latitude>5800000</latitude>", 1) // projected, without the flag
	good := extendedWorks("r2", "<laneStatusCoded>2xoo</laneStatusCoded>")
	im, err := New(Config{Profile: ProfileMDM, OnError: OnErrorDropRecord}, WithFullModel())
	if err != nil {
		t.Fatal(err)
	}
	p, rep, err := importAll(t, im, pub{mdm: true, situations: []string{situation("s1", bad, good)}}.String())
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	if got := ids(p); !slices.Equal(got, []string{"s1:r2,r2_laneClosures"}) {
		t.Errorf("records %v", got)
	}
	if got := droppedIDs(rep); !slices.Equal(got, []string{"s1/r1", "s1/r1_laneClosures"}) {
		t.Errorf("dropped %v", got)
	}
}

// A cause type v3.7 does not have keeps its v2 value, also in the RTTI profile.
func TestCauseTypeWithoutLiteral(t *testing.T) {
	lost := 0
	for _, v := range []datex2v2.CauseTypeEnum{"accident", "congestion", "earlierAccident", "equipmentFailure", "excessiveHeat", "frost",
		"infrastructureFailure", "largeNumbersOfVisitors", "pollutionAlert", "poorWeather", "radioactiveLeakAlert", "securityIncident",
		"shearWeightOfTraffic", "terrorism", "toxicCloudAlert"} {
		if !v.Valid() {
			t.Fatalf("%s is not a v2 cause type", v)
		}
		r := rec{typ: "MaintenanceWorks", id: "r1", cause: `<cause xsi:type="NonManagedCause"><causeType>` + string(v) + `</causeType></cause>`,
			tail: `<operatorActionStatus>approved</operatorActionStatus><roadMaintenanceType>roadworks</roadMaintenanceType>`}
		im, err := New(Config{Profile: ProfileV23})
		if err != nil {
			t.Fatal(err)
		}
		p, rep, err := importAll(t, im, pub{situations: []string{situation("s1", r.String())}}.String())
		if err != nil {
			t.Fatalf("%s: %v\n%v", v, err, rep.Issues)
		}
		want := datex2v3.Ext[datex2v3.CauseTypeEnum]{Value: datex2v3.CauseTypeEnum(v)}
		if v != "accident" {
			want = datex2v3.Ext[datex2v3.CauseTypeEnum]{Value: datex2v3.CauseTypeExtended, Extended: string(v)}
			lost++
		}
		if got := firstRecord(t, p).SituationRecordBase().Cause.CauseType; got != want {
			t.Errorf("%s: %+v, want %+v", v, got, want)
		}
		if got := len(issuesOf(rep, d2rt.CodeConvertEnum)) > 0; got != (want.Extended != "") {
			t.Errorf("%s: an info for a changed literal: %v", v, got)
		}
		if issues := rtti.Check(p); len(issues) > 0 {
			t.Errorf("%s: not in the profile: %v", v, issues)
		}
	}
	if lost != 14 {
		t.Errorf("%d cause types, want 14", lost)
	}
}
