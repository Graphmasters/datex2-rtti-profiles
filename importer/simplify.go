package importer

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/geo"
)

// SimplifyLinesFlag is the value of simplify-lines: every GML line of a linear location with at
// least MinPoints vertices is simplified with the Douglas–Peucker algorithm. The simplified line
// keeps the first and the last vertex and every vertex that lies more than Tolerance metres from
// it, so no vertex of the line moves further than Tolerance from the result.
type SimplifyLinesFlag struct {
	Tolerance float64 // metres
	MinPoints int
}

// FlagName implements Flag.
func (SimplifyLinesFlag) FlagName() string { return FlagSimplifyLines }

// minSimplifyPoints is the smallest line that simplification can change.
const minSimplifyPoints = 3

func parseSimplifyLines(v json.RawMessage) (Flag, error) {
	var c struct {
		Tolerance *float64 `json:"tolerance"`
		MinPoints *int     `json:"min-points"`
	}
	dec := json.NewDecoder(bytes.NewReader(v))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf(`want an object such as {"tolerance": 2, "min-points": 11}: %w`, err)
	}
	if c.Tolerance == nil {
		return nil, errors.New("tolerance is missing: want the largest distance in metres a vertex may move, e.g. 2")
	}
	if t := *c.Tolerance; !(t > 0) || math.IsInf(t, 0) {
		return nil, fmt.Errorf("tolerance %v: want a distance in metres greater than 0", t)
	}
	f := SimplifyLinesFlag{Tolerance: *c.Tolerance, MinPoints: minSimplifyPoints}
	if c.MinPoints != nil {
		if *c.MinPoints < minSimplifyPoints {
			return nil, fmt.Errorf("min-points %d: want at least %d, a shorter line cannot be simplified", *c.MinPoints, minSimplifyPoints)
		}
		f.MinPoints = *c.MinPoints
	}
	return f, nil
}

// Converted simplifies the lines and reports how many vertices they lost.
func (f SimplifyLinesFlag) Converted(r *Run, p *datex2v3.Payload) {
	lines, before, after := 0, 0, 0
	forEachLinearLocation(p, func(l *datex2v3.LinearLocation) {
		g, ok := l.GmlLineString.(*datex2v3.GmlLineString)
		if !ok || g == nil || !latLonSRS(g.SrsName) {
			return
		}
		line, ok := readPosList(g.PosList)
		if !ok || len(line) < f.MinPoints {
			return
		}
		s := douglasPeucker(line, f.Tolerance)
		if len(s) == len(line) {
			return
		}
		g.PosList = writePosList(s)
		lines++
		before += len(line)
		after += len(s)
	})
	if lines > 0 {
		r.Add(diag.Issue{Code: CodeFlagApplied, Severity: diag.Info, Message: fmt.Sprintf(
			"%s: %d lines with at least %d vertices simplified with a tolerance of %s m, from %d to %d vertices",
			FlagSimplifyLines, lines, f.MinPoints, formatCoord(f.Tolerance), before, after)})
	}
}

// latLonSRS reports whether a line's srsName gives latitude and longitude, as every line the
// importer writes does.
func latLonSRS(srsName *string) bool {
	if srsName == nil || *srsName == "" {
		return true
	}
	crs, err := geo.ParseSRSName(*srsName)
	return err == nil && crs.Geographic()
}

// readPosList reads a posList of latitude and longitude pairs.
func readPosList(posList string) ([][2]float64, bool) {
	fields := strings.Fields(posList)
	if len(fields)%2 != 0 {
		return nil, false
	}
	line := make([][2]float64, 0, len(fields)/2)
	for i := 0; i < len(fields); i += 2 {
		lat, err1 := strconv.ParseFloat(fields[i], 64)
		lon, err2 := strconv.ParseFloat(fields[i+1], 64)
		if err1 != nil || err2 != nil {
			return nil, false
		}
		line = append(line, [2]float64{lat, lon})
	}
	return line, true
}

// douglasPeucker simplifies a line of latitude and longitude pairs. It keeps the first and the
// last vertex and, between two kept vertices, the vertex furthest from the segment joining them
// as long as that distance exceeds tolerance metres. Distances are measured in a plane scaled to
// the line's mean latitude: segments straight in latitude and longitude stay straight in it, and
// for a line a few kilometres long its scale is off by less than 0.1 %, so a distance near a
// tolerance of a few metres is off by millimetres. The result is a subset of the input; no vertex
// moves.
func douglasPeucker(line [][2]float64, tolerance float64) [][2]float64 {
	if len(line) < minSimplifyPoints {
		return line
	}
	lat0 := 0.0
	for _, pt := range line {
		lat0 += pt[0]
	}
	lat0 /= float64(len(line))
	ky := earthRadius * math.Pi / 180
	kx := ky * math.Cos(lat0*math.Pi/180)
	xy := make([][2]float64, len(line))
	for i, pt := range line {
		xy[i] = [2]float64{pt[1] * kx, pt[0] * ky}
	}
	keep := make([]bool, len(line))
	keep[0], keep[len(line)-1] = true, true
	stack := [][2]int{{0, len(line) - 1}}
	for len(stack) > 0 {
		span := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		far, at := -1.0, -1
		for k := span[0] + 1; k < span[1]; k++ {
			if d := segmentDistance(xy[k], xy[span[0]], xy[span[1]]); d > far {
				far, at = d, k
			}
		}
		if at >= 0 && far > tolerance {
			keep[at] = true
			stack = append(stack, [2]int{span[0], at}, [2]int{at, span[1]})
		}
	}
	out := make([][2]float64, 0, len(line))
	for i, pt := range line {
		if keep[i] {
			out = append(out, pt)
		}
	}
	return out
}

// segmentDistance is the distance in the plane from p to the segment from a to b. Measuring to
// the segment rather than to the infinite line keeps a vertex where the line runs back beyond
// one end of the segment.
func segmentDistance(p, a, b [2]float64) float64 {
	dx, dy := b[0]-a[0], b[1]-a[1]
	t := 0.0
	if l := dx*dx + dy*dy; l > 0 {
		t = math.Max(0, math.Min(1, ((p[0]-a[0])*dx+(p[1]-a[1])*dy)/l))
	}
	return math.Hypot(p[0]-a[0]-t*dx, p[1]-a[1]-t*dy)
}

var tLinearLocationG = reflect.TypeOf((*datex2v3.LinearLocationG)(nil)).Elem()

// forEachLinearLocation calls fn once for every linear location of a payload, wherever it sits:
// in records and situation summaries, in groups of locations and in alternative routes. A GML
// ring of an area is not a linear location and is left alone.
func forEachLinearLocation(p *datex2v3.Payload, fn func(*datex2v3.LinearLocation)) {
	seen := map[*datex2v3.LinearLocation]bool{}
	var walk func(v reflect.Value)
	walk = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Interface, reflect.Pointer:
			if !v.IsNil() {
				walk(v.Elem())
			}
		case reflect.Struct:
			if v.CanAddr() && v.Addr().Type().Implements(tLinearLocationG) {
				if ll, ok := v.Addr().Interface().(datex2v3.LinearLocationG); ok && !seen[ll.LinearLocationBase()] {
					seen[ll.LinearLocationBase()] = true
					fn(ll.LinearLocationBase())
				}
			}
			for i := 0; i < v.NumField(); i++ {
				if v.Type().Field(i).IsExported() {
					walk(v.Field(i))
				}
			}
		case reflect.Slice, reflect.Array:
			for i := 0; i < v.Len(); i++ {
				walk(v.Index(i))
			}
		default:
		}
	}
	walk(reflect.ValueOf(p))
}
