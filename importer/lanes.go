package importer

import (
	"fmt"
	"strings"
)

// laneInfo is a decoded MDM lane code (laneStatusCoded, MDM Datenmodell für Baustellen 04-00-00,
// section 5.4, Abbildung 25).
//
// The code is a cross-section from left to right in the direction of travel. The main separator
// is the central reserve "2" or, without one, the boundary "1"; the travel direction lies to its
// right. Lanes of the travel direction are counted from the verge: lane 1 is next to the hard
// shoulder, as DATEX II v3 defines laneNumber.
type laneInfo struct {
	original       int   // lanes of the travel direction without the works
	operational    int   // drivable lanes of the travel direction, on either carriageway
	closed         []int // closed lanes of the travel direction, by lane number
	shoulderClosed bool  // the hard shoulder is closed
	shoulderLane   bool  // the hard shoulder is driven on as a lane
	alternating    bool  // a lane is used alternately in both directions ("w")
	contraflow     bool  // a lane of the travel direction lies on the opposite carriageway
	drivable       bool  // the code has at least one drivable lane (o, e, u, i, w)
}

const laneSymbols = "roeluiw12xs"

// decodeLanes decodes a lane code. An empty code means no information (ok false).
func decodeLanes(code string) (info laneInfo, ok bool, err error) {
	if code == "" {
		return laneInfo{}, false, nil
	}
	var unknown []string
	for _, r := range code {
		if !strings.ContainsRune(laneSymbols, r) {
			unknown = append(unknown, fmt.Sprintf("%q", r))
		}
	}
	if len(unknown) > 0 {
		return laneInfo{}, false, &laneSymbolError{code, unknown}
	}
	if strings.Count(code, "2") > 1 {
		return laneInfo{}, false, fmt.Errorf("lane code %q has more than one central reserve", code)
	}
	sep := strings.IndexByte(code, '2')
	if sep < 0 {
		sep = strings.IndexByte(code, '1')
	}
	opposite, travel := "", code
	if sep >= 0 {
		opposite, travel = code[:sep], code[sep+1:]
	}
	info.drivable = strings.ContainsAny(code, "oeuiw")
	info.alternating = strings.ContainsRune(code, 'w')
	info.contraflow = strings.ContainsAny(opposite, "oe")
	lanes, shoulder := travel, ""
	if i := strings.IndexByte(travel, 'r'); i >= 0 {
		lanes, shoulder = travel[:i], travel[i+1:]
	}
	if len(shoulder) > 1 {
		return laneInfo{}, false, fmt.Errorf("lane code %q has more than one symbol after the shoulder line", code)
	}
	switch shoulder {
	case "x":
		info.shoulderClosed = true
	case "o", "e":
		info.shoulderLane = true
		info.operational++
	case "", "s":
	default:
		return laneInfo{}, false, fmt.Errorf("lane code %q has %q as hard shoulder", code, shoulder)
	}
	var travelLanes []rune
	for _, r := range lanes {
		switch r {
		case 'o', 'e', 'x', 'w', 'u', 'i':
			travelLanes = append(travelLanes, r)
		case '1':
		default:
			return laneInfo{}, false, fmt.Errorf("lane code %q has %q among the lanes of the travel direction", code, r)
		}
	}
	info.original = len(travelLanes)
	for i, r := range travelLanes {
		switch r {
		case 'x':
			info.closed = append(info.closed, len(travelLanes)-i)
		case 'o', 'e', 'w':
			info.operational++
		default:
		}
	}
	for _, r := range opposite {
		if r == 'o' || r == 'e' || r == 'w' {
			info.operational++ // a lane on the opposite carriageway used by the travel direction
		}
	}
	// Lane numbers ascending, from the verge.
	for i, j := 0, len(info.closed)-1; i < j; i, j = i+1, j-1 {
		info.closed[i], info.closed[j] = info.closed[j], info.closed[i]
	}
	return info, true, nil
}

type laneSymbolError struct {
	code    string
	symbols []string
}

func (e *laneSymbolError) Error() string {
	return fmt.Sprintf("lane code %q has symbols the MDM profile does not define: %s", e.code, strings.Join(e.symbols, ", "))
}
