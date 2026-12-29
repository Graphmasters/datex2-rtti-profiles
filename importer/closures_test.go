package importer

import (
	"fmt"
	"slices"
	"testing"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/loc"
)

// laneWorks is a works record with an MDM lane code.
func laneWorks(id, code string) string {
	return rec{
		typ: "MaintenanceWorks", id: id,
		impact: fmt.Sprintf("<impactExtension><impactExtended><laneStatusCoded>%s</laneStatusCoded></impactExtended></impactExtension>", code),
		tail:   `<operatorActionStatus>approved</operatorActionStatus><roadMaintenanceType>roadworks</roadMaintenanceType>`,
	}.String()
}

// closureRecord is a closure record that names cause as its cause, if not empty.
func closureRecord(id, typ, cause, code string) string {
	r := rec{
		typ: "RoadOrCarriagewayOrLaneManagement", id: id,
		tail: fmt.Sprintf(`<complianceOption>mandatory</complianceOption><roadOrCarriagewayOrLaneManagementType>%s</roadOrCarriagewayOrLaneManagementType>`, typ),
	}
	if cause != "" {
		r.cause = fmt.Sprintf(`<cause xsi:type="ManagedCause"><managedCause id="%s" version="1" targetClass="SituationRecord"/></cause>`, cause)
	}
	if code != "" {
		r.impact = fmt.Sprintf("<impactExtension><impactExtended><laneStatusCoded>%s</laneStatusCoded></impactExtended></impactExtension>", code)
	}
	return r.String()
}

// closureLanes returns the lane numbers of a record's location.
func closureLanes(r datex2v3.SituationRecordG) []int {
	var out []int
	for _, nl := range loc.NetworkLocations(r.SituationRecordBase().LocationReference) {
		if spd := nl.SupplementaryPositionalDescription; spd != nil {
			for _, cw := range spd.Carriageway {
				for _, l := range cw.Lane {
					if l.LaneNumber != nil {
						out = append(out, *l.LaneNumber)
					}
				}
			}
		}
	}
	return out
}

// laneUsages counts the lanes of a record's location that have a laneUsage.
func laneUsages(r datex2v3.SituationRecordG) int {
	n := 0
	for _, nl := range loc.NetworkLocations(r.SituationRecordBase().LocationReference) {
		if spd := nl.SupplementaryPositionalDescription; spd != nil {
			for _, cw := range spd.Carriageway {
				for _, l := range cw.Lane {
					if l.LaneUsage.Value != "" {
						n++
					}
				}
			}
		}
	}
	return n
}

func TestLaneCodeClosures(t *testing.T) {
	cases := []struct {
		name    string
		records []string
		want    []string // situation "s1" and its records
		typ     datex2v3.RoadOrCarriagewayOrLaneManagementTypeEnum
		lanes   []int // lane numbers of the derived record
		usages  int   // lanes of the derived record with a laneUsage
	}{
		{
			name:    "some lanes closed",
			records: []string{laneWorks("r1", "2xoo")},
			want:    []string{"s1:r1,r1_laneClosures"},
			typ:     datex2v3.RoadOrCarriagewayOrLaneManagementTypeLaneClosures,
			lanes:   []int{3},
		},
		{
			name:    "no lane open",
			records: []string{laneWorks("r1", "2xx")},
			want:    []string{"s1:r1,r1_roadClosed"},
			typ:     datex2v3.RoadOrCarriagewayOrLaneManagementTypeRoadClosed,
		},
		{
			name:    "closure record names the works as its cause",
			records: []string{laneWorks("r1", "2xx"), closureRecord("c1", "roadClosed", "r1", "")},
			want:    []string{"s1:r1,c1"},
		},
		{
			name:    "closure record names other works",
			records: []string{laneWorks("r1", "2xoo"), laneWorks("r2", "2xx"), closureRecord("c1", "roadClosed", "r2", "")},
			want:    []string{"s1:r1,r1_laneClosures,r2,c1"},
			typ:     datex2v3.RoadOrCarriagewayOrLaneManagementTypeLaneClosures,
			lanes:   []int{3},
		},
		{
			name:    "the record is a closure itself",
			records: []string{closureRecord("c1", "laneClosures", "", "2xoo")},
			want:    []string{"s1:c1"},
		},
		{
			name:    "lanes moved to the opposite carriageway stay open",
			records: []string{laneWorks("r1", "slu1o2xxrx")},
			want:    []string{"s1:r1,r1_laneClosures,r1_contraflow"},
			typ:     datex2v3.RoadOrCarriagewayOrLaneManagementTypeLaneClosures,
			lanes:   []int{1, 2},
		},
		{
			name:    "a closed hard shoulder stays on the source record",
			records: []string{laneWorks("r1", "2xorx")},
			want:    []string{"s1:r1,r1_laneClosures"},
			typ:     datex2v3.RoadOrCarriagewayOrLaneManagementTypeLaneClosures,
			lanes:   []int{2},
		},
		{
			name:    "only the hard shoulder closed",
			records: []string{laneWorks("r1", "2oorx")},
			want:    []string{"s1:r1"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := pub{mdm: true, situations: []string{situation("s1", tc.records...)}}.String()
			p, _, err := importAll(t, newImporter(t, ProfileMDM, nil), doc)
			if err != nil {
				t.Fatal(err)
			}
			if got := ids(p); !slices.Equal(got, tc.want) {
				t.Fatalf("records %v, want %v", got, tc.want)
			}
			if tc.typ == "" {
				return
			}
			recs := is[*datex2v3.SituationPublication](t, p.Publication).Situation[0].SituationRecord
			d := is[*datex2v3.RoadOrCarriagewayOrLaneManagement](t, recs[1])
			if d.RoadOrCarriagewayOrLaneManagementType.Value != tc.typ {
				t.Errorf("type %s, want %s", d.RoadOrCarriagewayOrLaneManagementType.Value, tc.typ)
			}
			if mc := d.Cause; mc == nil || mc.ManagedCause == nil || mc.ManagedCause.ObjectReference.ID != "r1" {
				t.Errorf("cause %+v, want r1", mc)
			}
			if got := closureLanes(d); !slices.Equal(got, tc.lanes) {
				t.Errorf("lanes %v, want %v", got, tc.lanes)
			}
			if got := laneUsages(d); got != tc.usages {
				t.Errorf("%d lanes with a laneUsage, want %d", got, tc.usages)
			}
		})
	}
}
