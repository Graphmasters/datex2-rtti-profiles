package importer

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"strings"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/geo"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

// maxSectionGap is the largest distance, in metres, between the end of one section of a line and
// the start of the next that still joins them into one line.
const maxSectionGap = 10

// earthRadius is the mean earth radius in metres, for distances along lines.
const earthRadius = 6371008.8

// CodePointsLine marks a GML line drawn through the points of linear elements.
const CodePointsLine diag.Code = "location.points-line"

// areaExtended converts the polygons of the area extension, a part of the vanilla v2.3 model that
// the traffic messages profile and StrategicRouting use, into a GML multipolygon in latitude and
// longitude.
func areaExtended(c *d2rt.MapCtx, p Profile, src, dst reflect.Value) {
	a := as[*datex2v2.Area](src)
	if a.AreaExtension == nil || a.AreaExtension.AreaExtended == nil {
		return
	}
	e := a.AreaExtension.AreaExtended
	d := as[*datex2v3.AreaLocation](dst)
	c.Push("areaExtension/areaExtended")
	defer c.Pop()
	if e.NamedArea != nil {
		dropped(c, "namedArea", warning("named areas are not converted"))
	}
	if len(e.PolygonArea) == 0 {
		return
	}
	mp := &datex2v3.GmlMultiPolygon{}
	for i := range e.PolygonArea {
		pa := &e.PolygonArea[i]
		c.Push(fmt.Sprintf("polygonArea[%d]", i+1))
		if ring, ok := polygonRing(c, p, pa); ok {
			mp.GmlPolygon = append(mp.GmlPolygon, datex2v3.GmlPolygon{Exterior: datex2v3.GmlLinearRing{
				GmlLineString: datex2v3.GmlLineString{PosList: ring, SrsName: datex2v3.Ptr(geo.WGS84.String())},
			}})
		}
		switch {
		case pa.SectionName == nil:
		case len(e.PolygonArea) == 1:
			if v := c.Convert(reflect.ValueOf(pa.SectionName), tMultilingual); v.IsValid() {
				mp.GmlAreaName = as[*datex2v3.MultilingualString](v)
			}
		default:
			dropped(c, "sectionName", info("a polygon of a v3.7 multipolygon has no name"))
		}
		extensionDropped(c, "polygonAreaExtension", pa.PolygonAreaExtension)
		c.Pop()
	}
	if len(mp.GmlPolygon) > 0 {
		d.GmlMultiPolygon = mp
	}
}

// polygonRing returns the closed ring of a polygon as a posList, its points in index order.
func polygonRing(c *d2rt.MapCtx, p Profile, pa *datex2v2.PolygonArea) (string, bool) {
	pts := slicesSortedByIndex(pa.PointCoordinates)
	var ring [][2]float64
	for _, x := range pts {
		c.Push(fmt.Sprintf("pointCoordinates[index=%d]", x.Index))
		lat, lon, ok := pointCoordinates(c, p, &x.PointCoordinates)
		c.Pop()
		if !ok {
			return "", false
		}
		if pc := [2]float64{lat, lon}; len(ring) == 0 || pc != ring[len(ring)-1] {
			ring = append(ring, pc)
		}
	}
	if len(ring) > 1 && ring[0] == ring[len(ring)-1] {
		ring = ring[:len(ring)-1]
	}
	if len(ring) < 3 {
		issuef(c, CodeCoordinates, diag.Error, "a polygon needs at least three different points, it has %d", len(ring))
		return "", false
	}
	ring = append(ring, ring[0]) // a GML ring ends where it starts
	f := make([]string, 0, 2*len(ring))
	for _, pc := range ring {
		f = append(f, formatCoord(pc[0]), formatCoord(pc[1]))
	}
	return strings.Join(f, " "), true
}

func slicesSortedByIndex(pts []datex2v2.PolygonAreaIndexPointCoordinates) []datex2v2.PolygonAreaIndexPointCoordinates {
	out := append([]datex2v2.PolygonAreaIndexPointCoordinates(nil), pts...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Index < out[j].Index })
	return out
}

// pointsLineRules draw the GML line of a linear location whose linear referencing names linear
// elements by points with coordinates, in the core member linearWithinLinearElement or the
// extension of the traffic messages profile and StrategicRouting. A line of the schema, or one
// read by another rule, wins.
func pointsLineRules(m *d2rt.Mapper) {
	m.Rule(datex2v2.Linear{}, d2rt.MapRule{After: pointsLine})
}

// pointsLine draws the line through the points of the sections' linear elements, cut to the
// sections.
func pointsLine(c *d2rt.MapCtx, src, dst reflect.Value) {
	l := as[*datex2v2.Linear](src)
	d, ok := dst.Interface().(datex2v3.LinearLocationG)
	if !ok || d.LinearLocationBase().GmlLineString != nil {
		return
	}
	var sections []*datex2v2.LinearWithinLinearElement
	if l.LinearWithinLinearElement != nil {
		sections = append(sections, l.LinearWithinLinearElement)
	}
	add := additionalLinear(l)
	for i := range add {
		sections = append(sections, &add[i].LinearWithinLinearElement)
	}
	withCoords := 0
	for _, s := range sections {
		if hasPointCoordinates(s.LinearElement) {
			withCoords++
		}
	}
	if withCoords == 0 {
		return // no linear element with coordinates
	}
	c.Push("linearWithinLinearElement")
	defer c.Pop()
	if withCoords < len(sections) {
		issuef(c, CodePointsLine, diag.Warning, "no line drawn: %d of %d sections have a linear element without coordinates on its points", len(sections)-withCoords, len(sections))
		return
	}
	var line [][2]float64
	used, last := 0, 0 // last: the number of the last section in the line
	for i, s := range sections {
		piece, ok := sectionLine(c, i+1, s)
		if !ok {
			return
		}
		if piece == nil {
			continue // a section without length
		}
		used++
		if len(line) > 0 {
			if gap := distance(line[len(line)-1], piece[0]); gap > maxSectionGap {
				issuef(c, CodePointsLine, diag.Warning, "no line drawn: sections %d and %d are %s m apart", last, i+1, formatCoord(math.Round(gap)))
				return
			}
			if line[len(line)-1] == piece[0] {
				piece = piece[1:]
			}
		}
		line = append(line, piece...)
		last = i + 1
	}
	for i, pt := range line {
		line[i] = [2]float64{round7(pt[0]), round7(pt[1])}
	}
	line, repeated := dropRepeatedVertices(line)
	if len(line) < 2 {
		issuef(c, CodePointsLine, diag.Warning, "no line drawn: the sections cover no length")
		return
	}
	reportRepeatedVertices(c, "the line", repeated, true)
	d.LinearLocationBase().GmlLineString = &datex2v3.GmlLineString{PosList: writePosList(line), SrsName: datex2v3.Ptr(geo.WGS84.String())}
	issuef(c, CodePointsLine, diag.Info, "the line is drawn through the points of %d linear elements", used)
}

// hasPointCoordinates reports whether a linear element is given by points that all have
// coordinates.
func hasPointCoordinates(le datex2v2.LinearElementG) bool {
	p, ok := le.(*datex2v2.LinearElementByPoints)
	if !ok || p.StartPointOfLinearElement.PointCoordinates == nil || p.EndPointOfLinearElement.PointCoordinates == nil {
		return false
	}
	for _, m := range p.IntermediatePointOnLinearElement {
		if m.Referent.PointCoordinates == nil {
			return false
		}
	}
	return true
}

// sectionLine returns the part of a section's linear element, a line through its points, that the
// section covers, in the section's direction. A linear element whose points all lie in one place
// yields no part and no error: it adds nothing to the line.
func sectionLine(c *d2rt.MapCtx, n int, s *datex2v2.LinearWithinLinearElement) ([][2]float64, bool) {
	le := as[*datex2v2.LinearElementByPoints](reflect.ValueOf(s.LinearElement))
	refs := []*datex2v2.Referent{&le.StartPointOfLinearElement}
	mid := append([]datex2v2.IntermediatePointOnLinearElement(nil), le.IntermediatePointOnLinearElement...)
	sort.SliceStable(mid, func(i, j int) bool { return mid[i].Index < mid[j].Index })
	for i := range mid {
		refs = append(refs, &mid[i].Referent)
	}
	refs = append(refs, &le.EndPointOfLinearElement)
	pts := make([][2]float64, 0, len(refs))
	for _, r := range refs {
		pc := r.PointCoordinates
		if pc.Latitude < -90 || pc.Latitude > 90 || pc.Longitude < -180 || pc.Longitude > 180 {
			issuef(c, CodePointsLine, diag.Warning, "no line drawn: point %s of the linear element of section %d has no valid coordinates", r.ReferentIdentifier, n)
			return nil, false
		}
		pts = append(pts, [2]float64{pc.Latitude, pc.Longitude})
	}
	from, okFrom := s.FromPoint.(*datex2v2.DistanceFromLinearElementStart)
	to, okTo := s.ToPoint.(*datex2v2.DistanceFromLinearElementStart)
	if !okFrom || !okTo {
		issuef(c, CodePointsLine, diag.Warning, "no line drawn: section %d is not given by distances from the start of its linear element", n)
		return nil, false
	}
	a, b := from.DistanceAlong, to.DistanceAlong
	length := lineLength(pts)
	if length == 0 {
		issuef(c, CodePointsLine, diag.Info, "section %d is skipped: all points of its linear element lie in one place", n)
		return nil, true
	}
	switch {
	case a == 0 && b == 0:
		if _, ok := runOf(c).Flag(FlagZeroSectionWhole); !ok {
			issuef(c, CodePointsLine, diag.Warning, "no line drawn: section %d runs from 0 m to 0 m; flag %s reads it as the whole linear element", n, FlagZeroSectionWhole)
			return nil, false
		}
		b = length
	case b <= a:
		issuef(c, CodePointsLine, diag.Warning, "no line drawn: section %d runs from %s m to %s m", n, formatCoord(a), formatCoord(b))
		return nil, false
	case b > length:
		issuef(c, CodePointsLine, diag.Info, "section %d ends at %s m, beyond the %s m of the line through its points; the line ends at the last point", n, formatCoord(b), formatCoord(math.Round(length)))
		b = length
	}
	piece := cutLine(pts, a, b)
	if len(piece) < 2 || lineLength(piece) == 0 {
		issuef(c, CodePointsLine, diag.Warning, "no line drawn: section %d covers no length of its linear element", n)
		return nil, false
	}
	if s.DirectionRelativeOnLinearSection != nil && *s.DirectionRelativeOnLinearSection == datex2v2.LinearReferencingDirectionOpposite {
		for i, j := 0, len(piece)-1; i < j; i, j = i+1, j-1 {
			piece[i], piece[j] = piece[j], piece[i]
		}
	}
	return piece, true
}

// cutLine returns the part of a line from distance a to distance b along it, in metres, without
// repeated points.
func cutLine(pts [][2]float64, a, b float64) [][2]float64 {
	var out [][2]float64
	add := func(p [2]float64) {
		if len(out) == 0 || out[len(out)-1] != p {
			out = append(out, p)
		}
	}
	pos := 0.0
	for i := 0; i+1 < len(pts) && pos <= b; i++ {
		seg := distance(pts[i], pts[i+1])
		end := pos + seg
		if seg > 0 && end >= a {
			add(along(pts[i], pts[i+1], (math.Max(a, pos)-pos)/seg))
			add(along(pts[i], pts[i+1], (math.Min(b, end)-pos)/seg))
		}
		pos = end
	}
	return out
}

// along returns the point a fraction t of the way from p to q.
func along(p, q [2]float64, t float64) [2]float64 {
	if t <= 0 {
		return p
	}
	if t >= 1 {
		return q
	}
	return [2]float64{p[0] + t*(q[0]-p[0]), p[1] + t*(q[1]-p[1])}
}

func lineLength(pts [][2]float64) float64 {
	sum := 0.0
	for i := 0; i+1 < len(pts); i++ {
		sum += distance(pts[i], pts[i+1])
	}
	return sum
}

// distance returns the great-circle distance in metres between two points of latitude and
// longitude.
func distance(p, q [2]float64) float64 {
	rad := math.Pi / 180
	dLat, dLon := (q[0]-p[0])*rad, (q[1]-p[1])*rad
	h := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(p[0]*rad)*math.Cos(q[0]*rad)*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * earthRadius * math.Asin(math.Sqrt(h))
}
