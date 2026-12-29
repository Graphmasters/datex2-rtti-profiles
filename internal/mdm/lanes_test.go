package mdm

import (
	"errors"
	"reflect"
	"testing"
)

func TestDecodeLanes(t *testing.T) {
	for _, tc := range []struct {
		code string
		want LaneInfo
	}{
		// Examples from the MDM document, section 5.4 and Anhang E.
		{"sluuu2xoors", LaneInfo{Original: 3, Operational: 2, Closed: []int{3}, Drivable: true}},
		{"uluuo1ooxrx", LaneInfo{Original: 3, Operational: 3, Closed: []int{1}, ShoulderClosed: true, Contraflow: true, Drivable: true}},
		{"wx", LaneInfo{Original: 2, Operational: 1, Closed: []int{1}, Alternating: true, Drivable: true}},
		{"sluu2oerx", LaneInfo{Original: 2, Operational: 2, ShoulderClosed: true, Drivable: true}},
		{"slu1o2xxrx", LaneInfo{Original: 2, Operational: 1, Closed: []int{1, 2}, ShoulderClosed: true, Contraflow: true, Drivable: true}},
		{"ui1o2oxrx", LaneInfo{Original: 2, Operational: 2, Closed: []int{1}, ShoulderClosed: true, Contraflow: true, Drivable: true}},
		// A drivable hard shoulder and a full closure.
		{"2oooro", LaneInfo{Original: 3, Operational: 4, ShoulderLane: true, Drivable: true}},
		{"x2x", LaneInfo{Original: 1, Closed: []int{1}}},
		{"w2", LaneInfo{Operational: 1, Alternating: true, Drivable: true}},
	} {
		got, ok, err := DecodeLanes(tc.code)
		if err != nil || !ok {
			t.Errorf("%s: %v %v", tc.code, ok, err)
			continue
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s:\n got %+v\nwant %+v", tc.code, got, tc.want)
		}
	}
	if _, ok, err := DecodeLanes(""); ok || err != nil {
		t.Errorf("empty code: %v %v", ok, err)
	}
	var se *LaneSymbolError
	if _, _, err := DecodeLanes("2opr"); !errors.As(err, &se) {
		t.Errorf("unknown symbol: %v", err)
	}
	for _, bad := range []string{"2o2o", "2orss", "2or2"} {
		if _, _, err := DecodeLanes(bad); err == nil {
			t.Errorf("%s: no error", bad)
		}
	}
}
