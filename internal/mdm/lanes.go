package mdm

import (
	"fmt"
	"strings"
)

// LaneInfo is a decoded MDM lane code (laneStatusCoded, MDM Datenmodell für Baustellen 04-00-00,
// section 5.4, Abbildung 25).
//
// The code is a cross-section from left to right in the direction of travel. The main separator
// is the central reserve "2" or, without one, the boundary "1"; the travel direction lies to its
// right. Lanes of the travel direction are counted from the verge: lane 1 is next to the hard
// shoulder, as DATEX II v3 defines laneNumber.
type LaneInfo struct {
	Original       int   // lanes of the travel direction without the works
	Operational    int   // drivable lanes of the travel direction, on either carriageway
	Closed         []int // closed lanes of the travel direction, by lane number
	ShoulderClosed bool  // the hard shoulder is closed
	ShoulderLane   bool  // the hard shoulder is driven on as a lane
	Alternating    bool  // a lane is used alternately in both directions ("w")
	Contraflow     bool  // a lane of the travel direction lies on the opposite carriageway
	Drivable       bool  // the code has at least one drivable lane (o, e, u, i, w)
}

const laneSymbols = "roeluiw12xs"

// DecodeLanes decodes a lane code. An empty code means no information (ok false).
func DecodeLanes(code string) (info LaneInfo, ok bool, err error) {
	if code == "" {
		return LaneInfo{}, false, nil
	}
	var unknown []string
	for _, r := range code {
		if !strings.ContainsRune(laneSymbols, r) {
			unknown = append(unknown, fmt.Sprintf("%q", r))
		}
	}
	if len(unknown) > 0 {
		return LaneInfo{}, false, &LaneSymbolError{code, unknown}
	}
	if strings.Count(code, "2") > 1 {
		return LaneInfo{}, false, fmt.Errorf("lane code %q has more than one central reserve", code)
	}
	sep := strings.IndexByte(code, '2')
	if sep < 0 {
		sep = strings.IndexByte(code, '1')
	}
	opposite, travel := "", code
	if sep >= 0 {
		opposite, travel = code[:sep], code[sep+1:]
	}
	info.Drivable = strings.ContainsAny(code, "oeuiw")
	info.Alternating = strings.ContainsRune(code, 'w')
	info.Contraflow = strings.ContainsAny(opposite, "oe")
	lanes, shoulder := travel, ""
	if i := strings.IndexByte(travel, 'r'); i >= 0 {
		lanes, shoulder = travel[:i], travel[i+1:]
	}
	if len(shoulder) > 1 {
		return LaneInfo{}, false, fmt.Errorf("lane code %q has more than one symbol after the shoulder line", code)
	}
	switch shoulder {
	case "x":
		info.ShoulderClosed = true
	case "o", "e":
		info.ShoulderLane = true
		info.Operational++
	case "", "s":
	default:
		return LaneInfo{}, false, fmt.Errorf("lane code %q has %q as hard shoulder", code, shoulder)
	}
	var travelLanes []rune
	for _, r := range lanes {
		switch r {
		case 'o', 'e', 'x', 'w', 'u', 'i':
			travelLanes = append(travelLanes, r)
		case '1':
		default:
			return LaneInfo{}, false, fmt.Errorf("lane code %q has %q among the lanes of the travel direction", code, r)
		}
	}
	info.Original = len(travelLanes)
	for i, r := range travelLanes {
		switch r {
		case 'x':
			info.Closed = append(info.Closed, len(travelLanes)-i)
		case 'o', 'e', 'w':
			info.Operational++
		default:
		}
	}
	for _, r := range opposite {
		if r == 'o' || r == 'e' || r == 'w' {
			info.Operational++ // a lane on the opposite carriageway used by the travel direction
		}
	}
	// Lane numbers ascending, from the verge.
	for i, j := 0, len(info.Closed)-1; i < j; i, j = i+1, j-1 {
		info.Closed[i], info.Closed[j] = info.Closed[j], info.Closed[i]
	}
	return info, true, nil
}

type LaneSymbolError struct {
	code    string
	symbols []string
}

func (e *LaneSymbolError) Error() string {
	return fmt.Sprintf("lane code %q has symbols the MDM profile does not define: %s", e.code, strings.Join(e.symbols, ", "))
}
