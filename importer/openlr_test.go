package importer

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

// lrp is an OpenLR location reference point in v2.3; last leaves out the path attributes.
func lrp(lat, lon string, bearing int, last bool) string {
	path := `<openlrPathAttributes><openlrLowestFRCToNextLRPoint>FRC3</openlrLowestFRCToNextLRPoint><openlrDistanceToNextLRPoint>250</openlrDistanceToNextLRPoint></openlrPathAttributes>`
	if last {
		path = ""
	}
	return fmt.Sprintf(`<openlrCoordinate><latitude>%s</latitude><longitude>%s</longitude></openlrCoordinate>`+
		`<openlrLineAttributes><openlrFunctionalRoadClass>FRC3</openlrFunctionalRoadClass><openlrFormOfWay>singleCarriageway</openlrFormOfWay><openlrBearing>%d</openlrBearing></openlrLineAttributes>%s`,
		lat, lon, bearing, path)
}

// lineRef is the content of an OpenlrLineLocationReference.
func lineRef(bearing int) string {
	return `<openlrLocationReferencePoint>` + lrp("52.10", "9.90", bearing, false) + `</openlrLocationReferencePoint>` +
		`<openlrLastLocationReferencePoint>` + lrp("52.11", "9.90", 180, true) + `</openlrLastLocationReferencePoint>`
}

func openlrDoc(profile string, extension string) string {
	loc := `<groupOfLocations xsi:type="Linear"><linearExtension><openlrExtendedLinear>` + extension + `</openlrExtendedLinear></linearExtension></groupOfLocations>`
	tail := `<operatorActionStatus>approved</operatorActionStatus><roadMaintenanceType>roadworks</roadMaintenanceType>`
	typ := "MaintenanceWorks"
	ext := ""
	switch profile {
	case string(ProfileMDM):
		ext = ` extensionName="Baustellen"`
	case string(ProfileTrafficMessages):
		typ, tail, ext = "ConstructionWorks", `<constructionWorkType>constructionWork</constructionWorkType>`, ` extensionName="MDM_Verkehrsmeldungen" extensionVersion="01-00-00"`
	}
	return pub{extension: ext, situations: []string{situation("s1", rec{typ: typ, id: "r1", location: loc, tail: tail}.String())}}.String()
}

func TestOpenLRLinear(t *testing.T) {
	cases := []struct {
		name      string
		profile   Profile
		extension string
		bearing   int       // expected bearing of the first point
		code      diag.Code // expected issue, or ""
		sev       diag.Severity
	}{
		{"v2.3 firstDirection", ProfileV23, `<firstDirection>` + lineRef(10) + `</firstDirection>`, 10, "", 0},
		{"traffic messages openlrLineLocationReference", ProfileTrafficMessages, `<openlrLineLocationReference>` + lineRef(10) + `</openlrLineLocationReference>`, 10, "", 0},
		{"bearing 360 becomes 0", ProfileV23, `<firstDirection>` + lineRef(360) + `</firstDirection>`, 0, CodeOpenLR, diag.Warning},
		{"bearing out of range", ProfileV23, `<firstDirection>` + lineRef(400) + `</firstDirection>`, 400, CodeOpenLR, diag.Error},
		{"both shapes", ProfileV23, `<firstDirection>` + lineRef(10) + `</firstDirection><openlrLineLocationReference>` + lineRef(20) + `</openlrLineLocationReference>`, 10, d2rt.CodeDroppedMember, diag.Warning},
		{"MDM direction relative to the event", ProfileMDM, `<directionRelativeOnLinearSection>opposite</directionRelativeOnLinearSection><firstDirection>` + lineRef(10) + `</firstDirection>`, 10, d2rt.CodeDroppedMember, diag.Warning},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, rep, err := importAll(t, newImporter(t, c.profile, nil), openlrDoc(string(c.profile), c.extension))
			if c.sev == diag.Error {
				if !errors.Is(err, ErrFailed) || len(issuesOf(rep, c.code)) == 0 {
					t.Fatalf("err %v, want a %s error; issues %v", err, c.code, rep.Issues)
				}
				return
			}
			if err != nil {
				t.Fatalf("%v\n%v", err, rep.Issues)
			}
			if c.code != "" {
				var found []diag.Issue
				for _, i := range issuesOf(rep, c.code) {
					if i.Severity == c.sev && strings.Contains(i.Path, "openlrExtendedLinear") {
						found = append(found, i)
					}
				}
				if len(found) != 1 {
					t.Errorf("issues %v, want one %s %s on the OpenLR line", rep.Issues, c.sev, c.code)
				}
			}
			loc := is[datex2v3.LinearLocationG](t, firstRecord(t, p).SituationRecordBase().LocationReference).LinearLocationBase()
			if loc.OpenlrLinear == nil {
				t.Fatalf("no OpenLR line in %#v", loc)
			}
			first := loc.OpenlrLinear.FirstDirection
			if len(first.OpenlrLocationReferencePoint) != 1 {
				t.Fatalf("first direction %#v", first)
			}
			point := first.OpenlrLocationReferencePoint[0]
			if got := point.OpenlrLineAttributes.OpenlrBearing; got != c.bearing {
				t.Errorf("bearing %d, want %d", got, c.bearing)
			}
			if got := point.OpenlrCoordinates.Latitude; got != 52.10 {
				t.Errorf("latitude %v, want 52.10", got)
			}
			if got := point.OpenlrPathAttributes.OpenlrLowestFrcToNextLRPoint.Value; got != datex2v3.OpenlrFunctionalRoadClassFrc3 {
				t.Errorf("lowest FRC %q, want frc3", got)
			}
		})
	}
}

func TestOpenLRPointAlongLine(t *testing.T) {
	loc := `<groupOfLocations xsi:type="Point"><pointExtension><openlrExtendedPoint><openlrPointLocationReference><openlrPointAlongLine>` +
		`<openlrSideOfRoad>right</openlrSideOfRoad><openlrOrientation>withLineDirection</openlrOrientation><openlrPositiveOffset>75</openlrPositiveOffset>` +
		lineRef(10) + `</openlrPointAlongLine></openlrPointLocationReference></openlrExtendedPoint></pointExtension></groupOfLocations>`
	doc := pub{situations: []string{situation("s1", rec{typ: "MaintenanceWorks", id: "r1", location: loc,
		tail: `<operatorActionStatus>approved</operatorActionStatus><roadMaintenanceType>roadworks</roadMaintenanceType>`}.String())}}.String()
	p, rep, err := importAll(t, newImporter(t, ProfileV23, nil), doc)
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	pt := is[*datex2v3.PointLocation](t, firstRecord(t, p).SituationRecordBase().LocationReference)
	along := is[*datex2v3.OpenlrPointAlongLine](t, pt.OpenlrPointLocationReference)
	if along.OpenlrOffsets == nil || along.OpenlrOffsets.OpenlrPositiveOffset == nil || *along.OpenlrOffsets.OpenlrPositiveOffset != 75 {
		t.Errorf("offsets %#v, want a positive offset of 75", along.OpenlrOffsets)
	}
	if along.OpenlrSideOfRoad.Value != datex2v3.OpenlrSideOfRoadRight {
		t.Errorf("side of road %q", along.OpenlrSideOfRoad.Value)
	}
}

// Typed extensions of a national profile are foreign content under another profile.
func TestForeignProfileExtensions(t *testing.T) {
	tmc := `<situationExtension><situationExtended><tmcEvent><eventCode>401</eventCode></tmcEvent></situationExtended></situationExtension>`
	linear := `<groupOfLocations xsi:type="Linear"><linearExtension><extendedLinear><additonalLinearWithinLinearElement><methodName>ByPoints</methodName>` +
		`<linearWithinLinearElement><linearElement xsi:type="LinearElementByPoints"><startPointOfLinearElement><referentIdentifier>A</referentIdentifier><referentType>referenceMarker</referentType></startPointOfLinearElement>` +
		`<endPointOfLinearElement><referentIdentifier>B</referentIdentifier><referentType>referenceMarker</referentType></endPointOfLinearElement></linearElement>` +
		`<fromPoint xsi:type="DistanceFromLinearElementStart"><distanceAlong>0</distanceAlong></fromPoint><toPoint xsi:type="DistanceFromLinearElementStart"><distanceAlong>50</distanceAlong></toPoint>` +
		`</linearWithinLinearElement></additonalLinearWithinLinearElement></extendedLinear></linearExtension></groupOfLocations>`
	works := rec{typ: "MaintenanceWorks", id: "r1", tail: `<operatorActionStatus>approved</operatorActionStatus><roadMaintenanceType>roadworks</roadMaintenanceType>`}
	cases := []struct {
		name    string
		profile Profile
		doc     string
		path    string
	}{
		{"TMC event under MDM", ProfileMDM, pub{mdm: true, situations: []string{situationExt("s1", tmc, works.String())}}.String(), "situationExtension/situationExtended/tmcEvent"},
		{"TMC event under v2.3", ProfileV23, pub{situations: []string{situationExt("s1", tmc, works.String())}}.String(), "situationExtension/situationExtended/tmcEvent"},
		{"linear referencing extension under v2.3", ProfileV23, pub{situations: []string{situation("s1", rec{typ: works.typ, id: "r1", tail: works.tail, location: linear}.String())}}.String(), "linearExtension/extendedLinear"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, rep, err := importAll(t, newImporter(t, c.profile, nil), c.doc)
			if err != nil {
				t.Fatalf("%v\n%v", err, rep.Issues)
			}
			var found []diag.Issue
			for _, i := range issuesOf(rep, d2rt.CodeDroppedMember) {
				if i.Severity == diag.Warning && strings.Contains(i.Path, c.path) && strings.Contains(i.Message, "content of profile "+string(ProfileTrafficMessages)) {
					found = append(found, i)
				}
			}
			if len(found) != 1 {
				t.Errorf("want one warning on %s; issues %v", c.path, rep.Issues)
			}
		})
	}
}
