package importer

import (
	"fmt"
	"reflect"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

// openlrRules converts the OpenLR extension of DATEX II v2 into the OpenLR location references
// of v3.7: linearExtension/openlrExtendedLinear becomes LinearLocation/openlrLinear, and
// pointExtension/openlrExtendedPoint becomes PointLocation/openlrPointLocationReference.
//
// v2 has two shapes of the linear extension: firstDirection and oppositeDirection, as in v3.7
// and in the v2.3 schema, and the older openlrLineLocationReference of the profiles based on v2.0
// and v2.1 (traffic messages, StrategicRouting). The latter is the first direction.
func openlrRules(m *d2rt.Mapper) {
	m.Rule(datex2v2.LinearExtension{}, d2rt.MapRule{Members: map[string]string{"openlrExtendedLinear": ""}})
	m.Rule(datex2v2.PointExtension{}, d2rt.MapRule{Members: map[string]string{"openlrExtendedPoint": ""}})
	m.Rule(datex2v2.Linear{}, d2rt.MapRule{After: linearOpenLR})
	m.Rule(datex2v2.Point{}, d2rt.MapRule{After: pointOpenLR})
	m.Rule(datex2v2.OpenlrExtendedLinear{}, d2rt.MapRule{
		Target:  func(*d2rt.MapCtx, reflect.Value) reflect.Type { return tOpenlrLinear },
		Members: map[string]string{"openlrLineLocationReference": "", "directionRelativeOnLinearSection": ""},
		After:   openlrLinear,
	})
	// Renamed members.
	m.Rule(datex2v2.OpenlrPathAttributes{}, d2rt.MapRule{Members: map[string]string{"openlrLowestFRCToNextLRPoint": "openlrLowestFrcToNextLRPoint"}})
	for _, v := range []any{datex2v2.OpenlrBaseLocationReferencePoint{}, datex2v2.OpenlrGeoCoordinate{}, datex2v2.OpenlrPoiWithAccessPoint{}} {
		m.Rule(v, d2rt.MapRule{Members: map[string]string{"openlrCoordinate": "openlrCoordinates"}})
	}
	// v2 has a positive offset on a point along a line; v3.7 holds it in OpenlrOffsets.
	m.Rule(datex2v2.OpenlrBasePointLocation{}, d2rt.MapRule{
		Members: map[string]string{"openlrPositiveOffset": ""},
		After: func(_ *d2rt.MapCtx, src, dst reflect.Value) {
			if o := as[datex2v2.OpenlrBasePointLocationG](src).OpenlrBasePointLocationBase().OpenlrPositiveOffset; o != nil {
				as[datex2v3.OpenlrBasePointLocationG](dst).OpenlrBasePointLocationBase().OpenlrOffsets = &datex2v3.OpenlrOffsets{OpenlrPositiveOffset: datex2v3.Ptr(*o)}
			}
		},
	})
	m.Rule(datex2v2.OpenlrLineAttributes{}, d2rt.MapRule{After: bearing})
	// The functional road classes are upper case in v2 and lower case in v3.7.
	frc := map[string]string{}
	for i := 0; i <= 7; i++ {
		frc[fmt.Sprintf("FRC%d", i)] = fmt.Sprintf("frc%d", i)
	}
	m.Literals(datex2v2.OpenlrFunctionalRoadClassEnum(""), frc)
	m.Rule(datex2v2.AreaExtension{}, d2rt.MapRule{Drop: map[string]d2rt.Drop{
		"openlrExtendedArea": warning("OpenLR area locations are not converted"),
	}})
}

// bearing checks the range of an OpenLR bearing. The v2.3 schema bounds it below only; v3.7 and the
// profiles based on v2.0 and v2.1 allow 0 to 359 degrees. 360 is the direction of 0 and becomes 0.
func bearing(c *d2rt.MapCtx, src, dst reflect.Value) {
	b := as[*datex2v2.OpenlrLineAttributes](src).OpenlrBearing
	switch {
	case b == 360:
		as[*datex2v3.OpenlrLineAttributes](dst).OpenlrBearing = 0
		c.Push("openlrBearing")
		issuef(c, CodeOpenLR, diag.Warning, "bearing 360 is out of range 0 to 359; written as 0, the same direction")
		c.Pop()
	case b < 0 || b > 360:
		c.Push("openlrBearing")
		issuef(c, CodeOpenLR, diag.Error, "bearing %d is out of range 0 to 359", b)
		c.Pop()
	default:
	}
}

// linearOpenLR converts the OpenLR reference of a linear location.
func linearOpenLR(c *d2rt.MapCtx, src, dst reflect.Value) {
	l := as[*datex2v2.Linear](src)
	if l.LinearExtension == nil || l.LinearExtension.OpenlrExtendedLinear == nil {
		return
	}
	d, ok := dst.Interface().(datex2v3.LinearLocationG)
	if !ok {
		return
	}
	c.Push("linearExtension/openlrExtendedLinear")
	defer c.Pop()
	if v := c.Convert(reflect.ValueOf(l.LinearExtension.OpenlrExtendedLinear), tOpenlrLinear); v.IsValid() {
		d.LinearLocationBase().OpenlrLinear = as[*datex2v3.OpenlrLinear](v)
	}
}

// openlrLinear takes the older openlrLineLocationReference as the first direction.
func openlrLinear(c *d2rt.MapCtx, src, dst reflect.Value) {
	s, d := as[*datex2v2.OpenlrExtendedLinear](src), as[*datex2v3.OpenlrLinear](dst)
	if r := s.OpenlrLineLocationReference; r != nil {
		c.Push("openlrLineLocationReference")
		switch {
		case s.FirstDirection != nil:
			issuef(c, d2rt.CodeDroppedMember, diag.Warning, "openlrLineLocationReference dropped: the extension has a firstDirection too")
		default:
			if v := c.Convert(reflect.ValueOf(r), reflect.TypeOf(datex2v3.OpenlrLineLocationReference{})); v.IsValid() {
				d.FirstDirection = *as[*datex2v3.OpenlrLineLocationReference](v)
			}
		}
		c.Pop()
	}
	if s.FirstDirection == nil && s.OpenlrLineLocationReference == nil {
		issuef(c, CodeNoGeometry, diag.Error, "openlrExtendedLinear has neither firstDirection nor openlrLineLocationReference")
	}
	if dir := s.DirectionRelativeOnLinearSection; dir != nil && *dir != "aligned" {
		c.Push("directionRelativeOnLinearSection")
		issuef(c, d2rt.CodeDroppedMember, diag.Warning, "directionRelativeOnLinearSection %s dropped: an OpenLR reference in v3.7 has no direction relative to the event", *dir)
		c.Pop()
	}
}

// pointOpenLR converts the OpenLR reference of a point location. v2 holds it in a container
// with one of three classes; v3.7 holds the class itself.
func pointOpenLR(c *d2rt.MapCtx, src, dst reflect.Value) {
	p := as[*datex2v2.Point](src)
	if p.PointExtension == nil || p.PointExtension.OpenlrExtendedPoint == nil {
		return
	}
	d, ok := dst.Interface().(*datex2v3.PointLocation)
	if !ok {
		return
	}
	r := &p.PointExtension.OpenlrExtendedPoint.OpenlrPointLocationReference
	c.Push("pointExtension/openlrExtendedPoint/openlrPointLocationReference")
	defer c.Pop()
	var refs []reflect.Value
	for _, v := range []any{r.OpenlrPointAlongLine, r.OpenlrGeoCoordinate, r.OpenlrPoiWithAccessPoint} {
		if rv := reflect.ValueOf(v); !rv.IsNil() {
			refs = append(refs, rv)
		}
	}
	switch len(refs) {
	case 0:
		issuef(c, CodeNoGeometry, diag.Error, "openlrPointLocationReference holds no location reference")
		return
	case 1:
	default:
		issuef(c, d2rt.CodeCardinality, diag.Warning, "openlrPointLocationReference holds %d location references; v3.7 takes one, the first is kept", len(refs))
	}
	if v := c.Convert(refs[0], tOpenlrPoint); v.IsValid() {
		d.OpenlrPointLocationReference = as[datex2v3.OpenlrPointLocationReferenceG](v)
	}
}
