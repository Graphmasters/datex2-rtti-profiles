package importer

import (
	"fmt"
	"reflect"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

// trafficMessagesRules adds the rules of profile mdm-verkehrsmeldungen-01-00-00 ("MDM
// Datenmodell Verkehrsmeldungen" 01-00-00): its ISO 19148 linear referencing in the extensions
// extendedLinear and extendedPoint becomes the linear referencing of v3.7. Its OpenLR shape is
// handled by the core rules, its TMC event with the other profile extensions.
//
// The profile's schema spells two elements additonalLinearWithinLinearElement and
// additonalPointAlongLinearElement. Feeds follow the schema, and so does the importer.
func trafficMessagesRules(m *d2rt.Mapper) {
	m.Rule(datex2v2.Linear{}, d2rt.MapRule{After: extendedLinear})
	m.Rule(datex2v2.Point{}, d2rt.MapRule{After: extendedPoint})
}

// additionalLinear returns the linear referencing in linearExtension/extendedLinear.
func additionalLinear(l *datex2v2.Linear) []datex2v2.AdditonalLinearWithinLinearElement {
	if l.LinearExtension == nil || l.LinearExtension.ExtendedLinear == nil {
		return nil
	}
	return l.LinearExtension.ExtendedLinear.AdditonalLinearWithinLinearElement
}

// extendedLinear adds the linear referencing of the extension to the single-road location the
// core rules chose for it.
func extendedLinear(c *d2rt.MapCtx, src, dst reflect.Value) {
	add := additionalLinear(as[*datex2v2.Linear](src))
	d, ok := dst.Interface().(*datex2v3.SingleRoadLinearLocation)
	if len(add) == 0 || !ok {
		return
	}
	c.Push("linearExtension/extendedLinear")
	defer c.Pop()
	for i := range add {
		a := &add[i]
		c.Push(fmt.Sprintf("additonalLinearWithinLinearElement[%d]", i+1))
		if v := c.Convert(reflect.ValueOf(&a.LinearWithinLinearElement), tLinearWithin); v.IsValid() {
			d.LinearWithinLinearElement = append(d.LinearWithinLinearElement, *as[*datex2v3.LinearWithinLinearElement](v))
		}
		referencingMethod(c, a.MethodName, a.MethodReference, a.AdditonalLinearWithinLinearElementExtension)
		c.Pop()
	}
}

// extendedPoint adds the linear referencing of the extension to the point location.
func extendedPoint(c *d2rt.MapCtx, src, dst reflect.Value) {
	p := as[*datex2v2.Point](src)
	d, ok := dst.Interface().(*datex2v3.PointLocation)
	if !ok || p.PointExtension == nil || p.PointExtension.ExtendedPoint == nil {
		return
	}
	c.Push("pointExtension/extendedPoint")
	defer c.Pop()
	for i := range p.PointExtension.ExtendedPoint.AdditonalPointAlongLinearElement {
		a := &p.PointExtension.ExtendedPoint.AdditonalPointAlongLinearElement[i]
		c.Push(fmt.Sprintf("additonalPointAlongLinearElement[%d]", i+1))
		if v := c.Convert(reflect.ValueOf(&a.PointAlongLinearElement), tPointAlong); v.IsValid() {
			d.PointAlongLinearElement = append(d.PointAlongLinearElement, *as[*datex2v3.PointAlongLinearElement](v))
		}
		referencingMethod(c, a.MethodName, a.MethodReference, a.AdditonalPointAlongLinearElementExtension)
		c.Pop()
	}
}

// referencingMethod reports the members of the extension that v3.7 has no place for.
func referencingMethod(c *d2rt.MapCtx, name string, reference *string, ext *datex2v2.Extension) {
	issuef(c, d2rt.CodeDroppedMember, diag.Info, "methodName %s dropped: v3.7 names no method; the class of the linear element gives it", name)
	if reference != nil {
		issuef(c, d2rt.CodeDroppedMember, diag.Warning, "methodReference %s dropped: v3.7 has no member for it", *reference)
	}
	if ext != nil && len(ext.Any) > 0 {
		issuef(c, d2rt.CodeDroppedExtension, diag.Warning, "extension content dropped: %d elements", len(ext.Any))
	}
}
