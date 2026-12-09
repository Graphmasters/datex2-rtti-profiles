package importer

import (
	"errors"
	"reflect"
	"testing"
)

func TestDecodeLanes(t *testing.T) {
	for _, tc := range []struct {
		code string
		want laneInfo
	}{
		// Examples from the MDM document, section 5.4 and Anhang E.
		{"sluuu2xoors", laneInfo{original: 3, operational: 2, closed: []int{3}, drivable: true}},
		{"uluuo1ooxrx", laneInfo{original: 3, operational: 3, closed: []int{1}, shoulderClosed: true, contraflow: true, drivable: true}},
		{"wx", laneInfo{original: 2, operational: 1, closed: []int{1}, alternating: true, drivable: true}},
		{"sluu2oerx", laneInfo{original: 2, operational: 2, shoulderClosed: true, drivable: true}},
		{"slu1o2xxrx", laneInfo{original: 2, operational: 1, closed: []int{1, 2}, shoulderClosed: true, contraflow: true, drivable: true}},
		{"ui1o2oxrx", laneInfo{original: 2, operational: 2, closed: []int{1}, shoulderClosed: true, contraflow: true, drivable: true}},
		// A drivable hard shoulder and a full closure.
		{"2oooro", laneInfo{original: 3, operational: 4, shoulderLane: true, drivable: true}},
		{"x2x", laneInfo{original: 1, closed: []int{1}}},
		{"w2", laneInfo{operational: 1, alternating: true, drivable: true}},
	} {
		got, ok, err := decodeLanes(tc.code)
		if err != nil || !ok {
			t.Errorf("%s: %v %v", tc.code, ok, err)
			continue
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s:\n got %+v\nwant %+v", tc.code, got, tc.want)
		}
	}
	if _, ok, err := decodeLanes(""); ok || err != nil {
		t.Errorf("empty code: %v %v", ok, err)
	}
	var se *laneSymbolError
	if _, _, err := decodeLanes("2opr"); !errors.As(err, &se) {
		t.Errorf("unknown symbol: %v", err)
	}
	for _, bad := range []string{"2o2o", "2orss", "2or2"} {
		if _, _, err := decodeLanes(bad); err == nil {
			t.Errorf("%s: no error", bad)
		}
	}
}
