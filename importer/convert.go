package importer

import (
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/geo"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

// Target types of the conversion.
var (
	tPayloadPublication = reflect.TypeOf((*datex2v3.PayloadPublicationG)(nil)).Elem()
	tSituation          = reflect.TypeOf(datex2v3.Situation{})
	tSituationRecord    = reflect.TypeOf((*datex2v3.SituationRecordG)(nil)).Elem()
	tGmlLineString      = reflect.TypeOf((*datex2v3.GmlLineStringG)(nil)).Elem()
	tRoadInformation    = reflect.TypeOf((*datex2v3.RoadInformationG)(nil)).Elem()
	tOpenlrLinear       = reflect.TypeOf(datex2v3.OpenlrLinear{})
	tOpenlrPoint        = reflect.TypeOf((*datex2v3.OpenlrPointLocationReferenceG)(nil)).Elem()
	tLinearWithin       = reflect.TypeOf(datex2v3.LinearWithinLinearElement{})
	tPointAlong         = reflect.TypeOf(datex2v3.PointAlongLinearElement{})
)

// newMapper builds the rules of a profile. Every profile starts from the shared core rules.
func newMapper(p Profile) *d2rt.Mapper {
	m := d2rt.NewMapper(d2rt.RegistryOf(&datex2v2.D2LogicalModel{}), d2rt.RegistryOf(&datex2v3.Payload{}),
		[]string{"sit", "loc", "com", "rer", "locx", "comx"})
	coreRules(m, p)
	switch p {
	case ProfileMDM:
		mdmRules(m)
	case ProfileTrafficMessages:
		trafficMessagesRules(m)
	case ProfileBID:
		bidRules(m)
	case ProfileStrategicRouting:
		strategicRoutingRules(m)
	default:
	}
	rawPosListRules(m) // after the profile rules: a line geometry of the schema wins
	pointsLineRules(m) // any line read from the document wins
	roadNameRules(m)   // after every rule that adds linear referencing
	return m
}

// convert converts the publication of a decoded document.
func (im *Importer) convert(run *Run, doc *datex2v2.D2LogicalModel) *datex2v3.SituationPublication {
	mc := &d2rt.MapCtx{M: im.mapper, State: run}
	run.mc = mc
	defer func() {
		for _, i := range mc.Issues {
			run.Add(i)
		}
	}()
	mc.Push("d2LogicalModel")
	mc.Push("payloadPublication")
	pub, ok := doc.PayloadPublication.(*datex2v2.SituationPublication)
	if !ok {
		mc.Add(d2rt.CodeTypeMismatch, diag.Error, "only a SituationPublication can be converted, not %T", doc.PayloadPublication)
		return nil
	}
	run.lang = pub.Lang
	v := mc.Convert(reflect.ValueOf(pub), tPayloadPublication)
	if !v.IsValid() {
		return nil
	}
	out, ok := v.Interface().(*datex2v3.SituationPublication)
	if !ok {
		mc.Add(d2rt.CodeTypeMismatch, diag.Error, "the publication converted into %T, not a SituationPublication", v.Interface())
		return nil
	}
	return out
}

// runOf returns the import run of a conversion.
func runOf(c *d2rt.MapCtx) *Run {
	r, ok := c.State.(*Run)
	if !ok {
		panic("importer: the conversion state is not a *Run") // convert always sets it
	}
	return r
}

// as returns the value a rule receives. Rules are registered per type, so the type always fits.
func as[T any](v reflect.Value) T {
	t, ok := v.Interface().(T)
	if !ok {
		panic(fmt.Sprintf("importer: a rule received %s, not %T", v.Type(), t))
	}
	return t
}

// crsFlag returns the system a CRS flag names.
func crsFlag(run *Run, name string) (geo.CRS, bool) {
	f, ok := run.Flag(name)
	if !ok {
		return 0, false
	}
	cf, ok := f.(CRSFlag)
	return cf.CRS, ok
}

// round7 rounds a transformed coordinate to 7 decimals (about 1 cm).
func round7(v float64) float64 { return math.Round(v*1e7) / 1e7 }

func formatCoord(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// dropRepeatedVertices returns the vertices of a line without those equal to the vertex before
// them, and how many it dropped. Rounding to 7 decimals makes vertices less than about a
// centimetre apart equal, and a repeated vertex adds nothing to a line.
func dropRepeatedVertices(line [][2]float64) ([][2]float64, int) {
	out := make([][2]float64, 0, len(line))
	for _, pt := range line {
		if len(out) == 0 || pt != out[len(out)-1] {
			out = append(out, pt)
		}
	}
	return out, len(line) - len(out)
}

// reportRepeatedVertices reports the n vertices dropRepeatedVertices dropped from a line. label
// names the line in the finding; rounded says whether its coordinates were rounded.
func reportRepeatedVertices(c *d2rt.MapCtx, label string, n int, rounded bool) {
	if n == 0 {
		return
	}
	what, after := "repeated vertices", ""
	if n == 1 {
		what = "repeated vertex"
	}
	if rounded {
		after = " after rounding to 7 decimals"
	}
	issuef(c, CodeVertexRepeat, diag.Info, "%s: %d %s dropped, equal to the vertex before%s", label, n, what, after)
}

// writePosList writes the latitude and longitude pairs of a line as a posList.
func writePosList(line [][2]float64) string {
	f := make([]string, 0, 2*len(line))
	for _, pt := range line {
		f = append(f, formatCoord(pt[0]), formatCoord(pt[1]))
	}
	return strings.Join(f, " ")
}

// text returns a multilingual text in the publication language, or its first text.
func (r *Run) text(m *datex2v2.MultilingualString) string { return m.Text(r.lang) }

// networkLocations returns the network locations (points and lines) of a location reference,
// those inside a location group included.
func networkLocations(l any) []*datex2v3.NetworkLocation {
	switch v := l.(type) {
	case nil:
		return nil
	case datex2v3.NetworkLocationG:
		return []*datex2v3.NetworkLocation{v.NetworkLocationBase()}
	case *datex2v3.LocationGroupByList:
		var out []*datex2v3.NetworkLocation
		for _, x := range v.LocationContainedInGroup {
			out = append(out, networkLocations(x)...)
		}
		return out
	default:
		return nil
	}
}

// hasGeometry reports whether a location carries coordinates.
func hasGeometry(l any) bool {
	switch v := l.(type) {
	case nil:
		return false
	case *datex2v3.LocationGroupByList:
		for _, x := range v.LocationContainedInGroup {
			if hasGeometry(x) {
				return true
			}
		}
		return false
	case datex2v3.LinearLocationG:
		b := v.LinearLocationBase()
		return b.GmlLineString != nil || b.OpenlrLinear != nil
	case *datex2v3.PointLocation:
		return v.PointByCoordinates != nil || v.OpenlrPointLocationReference != nil
	case *datex2v3.AreaLocation:
		return v.GmlMultiPolygon != nil || v.OpenlrAreaLocationReference != nil
	default:
		return false
	}
}

// managedCause returns a cause that points to a record.
func managedCause(id, version string) *datex2v3.Cause {
	return &datex2v3.Cause{ManagedCause: &datex2v3.SituationRecordReference{
		ObjectReference: datex2v3.SitSituationRecordVersionedReference{VersionedReference: datex2v3.VersionedReference{ID: id, Version: datex2v3.Ptr(version)}},
	}}
}

func issuef(c *d2rt.MapCtx, code diag.Code, sev diag.Severity, format string, args ...any) {
	c.Add(code, sev, "%s", fmt.Sprintf(format, args...))
}
