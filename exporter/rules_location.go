package exporter

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/geo"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

// locationRules write points, lines and groups of them. Coordinates stay WGS84 latitude and longitude
// and name their system, which the MDM schema leaves open.
func locationRules(m *d2rt.Mapper) {
	m.Rule(datex2v3.Location{}, d2rt.MapRule{Members: map[string]string{"coordinatesForDisplay": "locationForDisplay"}})
	m.Rule(datex2v3.LinearLocation{}, d2rt.MapRule{
		Target:  to[datex2v2.Linear](),
		Members: map[string]string{"gmlLineString": "", "openlrLinear": ""},
		After:   linear,
	})
	m.Rule(datex2v3.PointLocation{}, d2rt.MapRule{
		Target:  to[datex2v2.Point](),
		Members: map[string]string{"openlrPointLocationReference": ""},
		After:   point,
	})
	m.Rule(datex2v3.LocationGroupByList{}, d2rt.MapRule{Target: to[datex2v2.NonOrderedLocationGroupByList]()})
	m.Rule(datex2v3.SupplementaryPositionalDescription{}, d2rt.MapRule{
		Members: map[string]string{"carriageway": "", "lengthAffected": "", "roadInformation": ""},
		After:   carriageways,
	})

	// OpenLR: the counterpart of openlrRules of the importer.
	m.Rule(datex2v3.OpenlrPathAttributes{}, d2rt.MapRule{Members: map[string]string{"openlrLowestFrcToNextLRPoint": "openlrLowestFRCToNextLRPoint"}})
	for _, v := range []any{datex2v3.OpenlrBaseReferencePoint{}, datex2v3.OpenlrGeoCoordinate{}, datex2v3.OpenlrPoiWithAccessPoint{}} {
		m.Rule(v, d2rt.MapRule{Members: map[string]string{"openlrCoordinates": "openlrCoordinate"}})
	}
	m.Rule(datex2v3.OpenlrBasePointLocation{}, d2rt.MapRule{
		Members: map[string]string{"openlrOffsets": ""},
		After: func(c *d2rt.MapCtx, src, dst reflect.Value) {
			o := as[datex2v3.OpenlrBasePointLocationG](src).OpenlrBasePointLocationBase().OpenlrOffsets
			if o == nil {
				return
			}
			as[datex2v2.OpenlrBasePointLocationG](dst).OpenlrBasePointLocationBase().OpenlrPositiveOffset = o.OpenlrPositiveOffset
			if o.OpenlrNegativeOffset != nil {
				issuef(c, d2rt.CodeDroppedMember, diag.Warning, "openlrNegativeOffset dropped: a v2 point has a positive offset only")
			}
		},
	})
	frc := map[string]string{}
	for i := 0; i <= 7; i++ {
		frc[fmt.Sprintf("frc%d", i)] = fmt.Sprintf("FRC%d", i)
	}
	m.Literals(datex2v3.OpenlrFunctionalRoadClassEnum(""), frc)
}

// carriageways writes the carriageways with the length and the lanes affected. Lanes that the lane
// code says to be closed are not repeated.
func carriageways(c *d2rt.MapCtx, src, dst reflect.Value) {
	s, d := as[*datex2v3.SupplementaryPositionalDescription](src), as[*datex2v2.SupplementaryPositionalDescription](dst)
	p := runOf(c).cur
	for i, cw := range s.Carriageway {
		c.Push(fmt.Sprintf("carriageway[%d]", i+1))
		a := datex2v2.AffectedCarriagewayAndLanes{Carriageway: datex2v2.CarriagewayEnum(cw.Carriageway.Value)}
		if cw.CarriagewayExtension != nil {
			issuef(c, d2rt.CodeDroppedExtension, diag.Warning, "extension content dropped")
		}
		if !a.Carriageway.Valid() {
			issuef(c, d2rt.CodeConvertEnum, diag.Warning, "carriageway %s dropped: v2 does not have it", cw.Carriageway.Value)
			c.Pop()
			continue
		}
		if i > 0 && cw.OriginalNumberOfLanes != nil {
			issuef(c, d2rt.CodeDroppedMember, diag.Warning, "originalNumberOfLanes dropped: v2 has one per record, that of the first carriageway")
		}
		if i > 0 || !p.lanes.redundant() {
			for _, l := range cw.Lane {
				v := datex2v2.LaneEnum(l.LaneUsage.Value)
				if l.LaneNumber != nil {
					v = datex2v2.LaneEnum("lane" + strconv.Itoa(*l.LaneNumber))
				}
				if !v.Valid() {
					issuef(c, d2rt.CodeConvertEnum, diag.Warning, "lane %s dropped: v2 does not have it", v)
					continue
				}
				a.Lane = append(a.Lane, v)
			}
		}
		d.AffectedCarriagewayAndLanes = append(d.AffectedCarriagewayAndLanes, a)
		c.Pop()
	}
	if s.LengthAffected == nil {
		return
	}
	if len(d.AffectedCarriagewayAndLanes) == 0 {
		issuef(c, d2rt.CodeDroppedMember, diag.Warning, "lengthAffected dropped: v2 has it on a carriageway, and the location names none")
		return
	}
	d.AffectedCarriagewayAndLanes[0].LengthAffected = datex2v3.Ptr(*s.LengthAffected)
}

// linear writes the line and the OpenLR reference of a linear location into the extensions of the
// profile, and the road information next to the line.
func linear(c *d2rt.MapCtx, src, dst reflect.Value) {
	s, d := as[datex2v3.LinearLocationG](src).LinearLocationBase(), as[*datex2v2.Linear](dst)
	ext := &datex2v2.LinearExtension{}
	var gml *datex2v2.GmlLineString
	if g, ok := s.GmlLineString.(*datex2v3.GmlLineString); ok && g != nil {
		c.Push("gmlLineString")
		if gml = lineString(c, g); gml != nil {
			ext.LinearExtended = &datex2v2.LinearExtended{GmlLineString: gml}
		}
		c.Pop()
	} else if s.GmlLineString != nil {
		issuef(c, d2rt.CodeUnknownClassValue, diag.Warning, "a line of an unknown class dropped")
	}
	if s.OpenlrLinear != nil {
		c.Push("openlrLinear")
		if v := c.Convert(reflect.ValueOf(s.OpenlrLinear), reflect.TypeFor[datex2v2.OpenlrExtendedLinear]()); v.IsValid() {
			ext.OpenlrExtendedLinear = as[*datex2v2.OpenlrExtendedLinear](v)
		}
		c.Pop()
	}
	if ext.LinearExtended != nil || ext.OpenlrExtendedLinear != nil {
		d.LinearExtension = ext
	}
	var element datex2v2.LinearElementG
	if d.LinearWithinLinearElement != nil {
		element = d.LinearWithinLinearElement.LinearElement
	}
	roads(c, s.SupplementaryPositionalDescription, element, gml)
	d.SupplementaryPositionalDescription = withoutEmpty(d.SupplementaryPositionalDescription)
}

// withoutEmpty returns nil for a description that held only what v2 has elsewhere.
func withoutEmpty(d *datex2v2.SupplementaryPositionalDescription) *datex2v2.SupplementaryPositionalDescription {
	if d != nil && reflect.ValueOf(*d).IsZero() {
		return nil
	}
	return d
}

// point writes the OpenLR reference of a point into the extension of the profile.
func point(c *d2rt.MapCtx, src, dst reflect.Value) {
	s, d := as[*datex2v3.PointLocation](src), as[*datex2v2.Point](dst)
	if s.OpenlrPointLocationReference != nil {
		c.Push("openlrPointLocationReference")
		r := datex2v2.OpenlrPointLocationReference{}
		v := reflect.ValueOf(s.OpenlrPointLocationReference)
		switch s.OpenlrPointLocationReference.(type) {
		case *datex2v3.OpenlrPointAlongLine:
			if x := c.Convert(v, reflect.TypeFor[datex2v2.OpenlrPointAlongLine]()); x.IsValid() {
				r.OpenlrPointAlongLine = as[*datex2v2.OpenlrPointAlongLine](x)
			}
		case *datex2v3.OpenlrGeoCoordinate:
			if x := c.Convert(v, reflect.TypeFor[datex2v2.OpenlrGeoCoordinate]()); x.IsValid() {
				r.OpenlrGeoCoordinate = as[*datex2v2.OpenlrGeoCoordinate](x)
			}
		case *datex2v3.OpenlrPoiWithAccessPoint:
			if x := c.Convert(v, reflect.TypeFor[datex2v2.OpenlrPoiWithAccessPoint]()); x.IsValid() {
				r.OpenlrPoiWithAccessPoint = as[*datex2v2.OpenlrPoiWithAccessPoint](x)
			}
		default:
			issuef(c, d2rt.CodeUnknownClassValue, diag.Warning, "an OpenLR reference of an unknown class dropped")
		}
		if r != (datex2v2.OpenlrPointLocationReference{}) {
			d.PointExtension = &datex2v2.PointExtension{OpenlrExtendedPoint: &datex2v2.OpenlrExtendedPoint{OpenlrPointLocationReference: r}}
		}
		c.Pop()
	}
	var element datex2v2.LinearElementG
	if d.PointAlongLinearElement != nil {
		element = d.PointAlongLinearElement.LinearElement
	}
	roads(c, s.SupplementaryPositionalDescription, element, nil)
	d.SupplementaryPositionalDescription = withoutEmpty(d.SupplementaryPositionalDescription)
}

// roads writes the first road information next to the line and reports what neither it nor the linear
// element carries: the profile has no road name outside a linear element.
func roads(c *d2rt.MapCtx, spd *datex2v3.SupplementaryPositionalDescription, element datex2v2.LinearElementG, gml *datex2v2.GmlLineString) {
	if spd == nil {
		return
	}
	lang := runOf(c).lang
	var name, number string
	if element != nil {
		e := element.LinearElementBase()
		name = e.RoadName.Text(lang)
		if e.RoadNumber != nil {
			number = *e.RoadNumber
		}
	}
	c.Push("supplementaryPositionalDescription/roadInformation")
	defer c.Pop()
	for i, g := range spd.RoadInformation {
		ri := g.RoadInformationBase()
		var lost []string
		written := i == 0 && gml != nil
		if written {
			gml.RoadInformation = &datex2v2.RoadInformation{DirectionRelativeOnLinearSection: datex2v3.Ptr(datex2v2.LinearReferencingDirectionAligned), RoadNumber: ri.RoadNumber}
			if ri.RoadDestination != nil {
				gml.RoadInformation.RoadDirection = &datex2v2.MultilingualString{Values: []datex2v2.MultilingualStringValue{{Value: *ri.RoadDestination, Lang: lang}}}
			}
		}
		if ri.RoadName != nil && *ri.RoadName != name {
			lost = append(lost, fmt.Sprintf("roadName %q", *ri.RoadName))
		}
		if ri.RoadNumber != nil && !written && *ri.RoadNumber != number {
			lost = append(lost, fmt.Sprintf("roadNumber %q", *ri.RoadNumber))
		}
		if ri.RoadDestination != nil && !written {
			lost = append(lost, fmt.Sprintf("roadDestination %q", *ri.RoadDestination))
		}
		if len(lost) > 0 {
			issuef(c, CodeRoad, diag.Warning, "%s dropped: the profile has no place for it here", strings.Join(lost, ", "))
		}
	}
}

// lineString writes a line of latitude and longitude; a projected one is transformed.
func lineString(c *d2rt.MapCtx, g *datex2v3.GmlLineString) *datex2v2.GmlLineString {
	crs := geo.WGS84
	if g.SrsName != nil && *g.SrsName != "" {
		var err error
		if crs, err = geo.ParseSRSName(*g.SrsName); err != nil {
			issuef(c, CodeCoordinates, diag.Warning, "the line is dropped: %v", err)
			return nil
		}
	}
	f := strings.Fields(g.PosList)
	dim := 2
	if g.SrsDimension != nil {
		dim = *g.SrsDimension
	}
	if dim < 2 || len(f) < 2*dim || len(f)%dim != 0 {
		issuef(c, CodeCoordinates, diag.Warning, "the line is dropped: %d numbers are no line of %d dimensions", len(f), dim)
		return nil
	}
	if dim > 2 {
		issuef(c, CodeCoordinates, diag.Info, "the heights of the line are dropped: the profile has lines of two dimensions")
	}
	out := make([]string, 0, 2*len(f)/dim)
	for i := 0; i < len(f); i += dim {
		if crs.Geographic() {
			out = append(out, f[i], f[i+1])
			continue
		}
		a, err1 := strconv.ParseFloat(f[i], 64)
		b, err2 := strconv.ParseFloat(f[i+1], 64)
		if err1 != nil || err2 != nil {
			issuef(c, CodeCoordinates, diag.Warning, "the line is dropped: %s %s are no coordinates", f[i], f[i+1])
			return nil
		}
		lat, lon, err := crs.ToLatLon(a, b)
		if err != nil {
			issuef(c, CodeCoordinates, diag.Warning, "the line is dropped: %v", err)
			return nil
		}
		out = append(out, strconv.FormatFloat(lat, 'f', 7, 64), strconv.FormatFloat(lon, 'f', 7, 64))
	}
	if !crs.Geographic() {
		crs = geo.WGS84
	}
	return &datex2v2.GmlLineString{SrsName: datex2v3.Ptr(crs.String()), PosList: strings.Join(out, " ")}
}
