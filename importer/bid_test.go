package importer

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
)

// Builders for documents of the BaustellenInfo digital profile 04-03-00.

func bidLine(srsName, posList string) string {
	return `<groupOfLocations xsi:type="Linear"><linearExtension><linearExtended><gmlLineString><srsName>` + srsName +
		`</srsName><posList>` + posList + `</posList></gmlLineString></linearExtended></linearExtension></groupOfLocations>`
}

const (
	bidWorksLine = "50.1 7.6 50.101 7.602"
	bidRouteLine = "50.1 7.6 50.103 7.6 50.103 7.603"
)

func bidWorks(id, location string) string {
	return rec{typ: "MaintenanceWorks", id: id, location: location,
		tail: `<actionPlanIdentifier>A4</actionPlanIdentifier><operatorActionStatus>approved</operatorActionStatus><roadMaintenanceType>maintenanceWork</roadMaintenanceType>`}.String()
}

// bidRoute is the rerouting record u1.
func bidRoute(location string) string {
	return rec{typ: "ReroutingManagement", id: "u1", location: location,
		tail: `<actionPlanIdentifier>SP1</actionPlanIdentifier><complianceOption>advisory</complianceOption><reroutingManagementType>followLocalDiversion</reroutingManagementType>`}.String()
}

func bidDoc(records ...string) string {
	return pub{situations: []string{situation("s1", records...)}}.String()
}

// reroutingRecord returns the ReroutingManagement record of the first situation.
func reroutingRecord(t *testing.T, p *datex2v3.Payload) *datex2v3.ReroutingManagement {
	t.Helper()
	pub := is[*datex2v3.SituationPublication](t, p.Publication)
	for _, r := range pub.Situation[0].SituationRecord {
		if rm, ok := r.(*datex2v3.ReroutingManagement); ok {
			return rm
		}
	}
	t.Fatalf("no rerouting record in %v", ids(p))
	return nil
}

func posListOf(t *testing.T, l any) string {
	t.Helper()
	g := is[*datex2v3.GmlLineString](t, is[datex2v3.LinearLocationG](t, l).LinearLocationBase().GmlLineString)
	return g.PosList
}

// The location of a rerouting record of the profile is the alternative route. It moves to
// alternativeRoute, and the record takes the location of the situation's other records.
func TestBIDRerouting(t *testing.T) {
	doc := bidDoc(bidWorks("w1", bidLine("EPSG:4326", bidWorksLine)), bidRoute(bidLine("EPSG:4326", bidRouteLine)))
	p, rep, err := importAll(t, newImporter(t, ProfileBID, nil), doc)
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	rm := reroutingRecord(t, p)
	if got := posListOf(t, rm.LocationReference); got != bidWorksLine {
		t.Errorf("record location %q, want the works line %q", got, bidWorksLine)
	}
	if len(rm.AlternativeRoute) != 1 {
		t.Fatalf("%d alternative routes, want 1", len(rm.AlternativeRoute))
	}
	it := is[*datex2v3.ItineraryByIndexedLocations](t, rm.AlternativeRoute[0])
	if len(it.LocationContainedInItinerary) != 1 || it.LocationContainedInItinerary[0].Index != 1 {
		t.Fatalf("itinerary %+v, want one location with index 1", it.LocationContainedInItinerary)
	}
	if got := posListOf(t, it.LocationContainedInItinerary[0].Location); got != bidRouteLine {
		t.Errorf("alternative route %q, want %q", got, bidRouteLine)
	}
	if got := issuesOf(rep, CodeRerouting); len(got) != 1 || got[0].Severity != diag.Info || got[0].RecordID != "u1" {
		t.Errorf("want one info on u1; got %v", got)
	}
}

// Records of one situation that share a place give the rerouting record that place once.
func TestBIDReroutingSharedLocation(t *testing.T) {
	closure := rec{typ: "RoadOrCarriagewayOrLaneManagement", id: "c1", location: bidLine("EPSG:4326", bidWorksLine),
		tail: `<actionPlanIdentifier>SP1</actionPlanIdentifier><complianceOption>mandatory</complianceOption><roadOrCarriagewayOrLaneManagementType>roadClosed</roadOrCarriagewayOrLaneManagementType>`}.String()
	doc := bidDoc(bidWorks("w1", bidLine("EPSG:4326", bidWorksLine)), closure, bidRoute(bidLine("EPSG:4326", bidRouteLine)))
	p, rep, err := importAll(t, newImporter(t, ProfileBID, nil), doc)
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	if got := posListOf(t, reroutingRecord(t, p).LocationReference); got != bidWorksLine {
		t.Errorf("record location %q, want the shared line %q", got, bidWorksLine)
	}
}

// A rerouting record alone in its situation keeps its location.
func TestBIDReroutingAlone(t *testing.T) {
	p, rep, err := importAll(t, newImporter(t, ProfileBID, nil), bidDoc(bidRoute(bidLine("EPSG:4326", bidRouteLine))))
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	rm := reroutingRecord(t, p)
	if got := posListOf(t, rm.LocationReference); got != bidRouteLine || len(rm.AlternativeRoute) > 0 {
		t.Errorf("location %q and %d alternative routes, want the route %q and none", got, len(rm.AlternativeRoute), bidRouteLine)
	}
	if got := issuesOf(rep, CodeRerouting); len(got) != 1 || got[0].Severity != diag.Warning {
		t.Errorf("want one warning; got %v", got)
	}
}

// Flag keep-rerouting-location leaves the location where the profile puts it; false is the default.
func TestBIDKeepReroutingLocation(t *testing.T) {
	doc := bidDoc(bidWorks("w1", bidLine("EPSG:4326", bidWorksLine)), bidRoute(bidLine("EPSG:4326", bidRouteLine)))
	for _, c := range []struct {
		value string
		keep  bool
	}{{"true", true}, {"false", false}} {
		p, rep, err := importAll(t, newImporter(t, ProfileBID, map[string]string{FlagKeepReroutingLocation: c.value}), doc)
		if err != nil {
			t.Fatalf("%s: %v\n%v", c.value, err, rep.Issues)
		}
		rm := reroutingRecord(t, p)
		kept := posListOf(t, rm.LocationReference) == bidRouteLine && len(rm.AlternativeRoute) == 0
		if kept != c.keep {
			t.Errorf("%s: location kept %v, want %v", c.value, kept, c.keep)
		}
		if got := len(issuesOf(rep, CodeRerouting)) == 0; got != c.keep {
			t.Errorf("%s: no rerouting findings %v, want %v", c.value, got, c.keep)
		}
	}
}

// The profile's schema declares its extension as "BaustellenInfo digital Raodworks"; the corrected
// spelling is accepted too.
func TestBIDDeclaredExtension(t *testing.T) {
	cases := map[string]int{
		`extensionName="BaustellenInfo digital Raodworks" extensionVersion="04-03-00"`: 0,
		`extensionName="BaustellenInfo digital Roadworks" extensionVersion="04-03-00"`: 0,
		`extensionName="BaustellenInfo digital Roadworks" extensionVersion="04-00-00"`: 1,
		`extensionName="Baustellen" extensionVersion="04-00-00"`:                       1,
	}
	for ext, want := range cases {
		doc := pub{extension: " " + ext, situations: []string{situation("s1", bidWorks("w1", bidLine("EPSG:4326", bidWorksLine)))}}.String()
		_, rep, err := importAll(t, newImporter(t, ProfileBID, nil), doc)
		if err != nil {
			t.Fatalf("%s: %v\n%v", ext, err, rep.Issues)
		}
		if got := issuesOf(rep, CodeConfig); len(got) != want {
			t.Errorf("%s: %d configuration warnings, want %d: %v", ext, len(got), want, got)
		}
	}
}

// Flag srs-name-aliases reads an srsName that is no EPSG name; a projected system still needs
// source-crs.
func TestSRSNameAliases(t *testing.T) {
	const alias = "ETRS89 EPSG 25832"
	doc := bidDoc(bidWorks("w1", bidLine(alias, "550000 5800000 550100 5800050")),
		bidWorks("w2", bidLine(alias, "550100 5800050 550140 5800120")))
	aliases := map[string]string{FlagSRSNameAliases: `{"` + alias + `": "EPSG:25832"}`}

	t.Run("with source-crs", func(t *testing.T) {
		flags := map[string]string{FlagSourceCRS: `"EPSG:25832"`}
		for k, v := range aliases {
			flags[k] = v
		}
		p, rep, err := importAll(t, newImporter(t, ProfileBID, flags), doc)
		if err != nil {
			t.Fatalf("%v\n%v", err, rep.Issues)
		}
		// Reference values: pyproj 3.6.1, EPSG:25832 to EPSG:4326, rounded to 7 decimals.
		if got, want := posListOf(t, firstRecord(t, p).SituationRecordBase().LocationReference), "52.3480135 9.7340371 52.3484539 9.7355125"; got != want {
			t.Errorf("line %q, want %q", got, want)
		}
		var found bool
		for _, i := range issuesOf(rep, CodeFlagApplied) {
			found = found || i.Message == `srs-name-aliases: srsName "`+alias+`" read as EPSG:25832 2 times`
		}
		if !found {
			t.Errorf("no count of the alias's uses: %v", rep.Issues)
		}
	})
	t.Run("without source-crs", func(t *testing.T) {
		_, rep, err := importAll(t, newImporter(t, ProfileBID, aliases), doc)
		if err == nil || len(issuesOf(rep, CodeCRS)) == 0 {
			t.Errorf("err %v, want a %s error; issues %v", err, CodeCRS, rep.Issues)
		}
	})
	t.Run("without alias", func(t *testing.T) {
		_, rep, err := importAll(t, newImporter(t, ProfileBID, map[string]string{FlagSourceCRS: `"EPSG:25832"`}), doc)
		if err == nil || len(issuesOf(rep, CodeCRS)) == 0 {
			t.Errorf("err %v, want a %s error; issues %v", err, CodeCRS, rep.Issues)
		}
	})
}

func TestNewFlagsRejectBadValues(t *testing.T) {
	cases := map[string]string{
		FlagSRSNameAliases:        `["EPSG:25832"]`,
		FlagRouteWeightScale:      `"per mille"`,
		FlagZeroSectionWhole:      `"yes"`,
		FlagKeepReroutingLocation: `1`,
	}
	bad := map[string][]string{FlagSRSNameAliases: {`{}`, `{" ": "EPSG:25832"}`, `{"x": "EPSG:1"}`}}
	for name, v := range cases {
		bad[name] = append(bad[name], v)
	}
	for name, values := range bad {
		for _, v := range values {
			cfg := Config{Profile: ProfileBID, Flags: map[string]json.RawMessage{name: json.RawMessage(v)}}
			if _, err := New(cfg); err == nil || !strings.Contains(err.Error(), name) {
				t.Errorf("%s=%s: error %v, want one naming the flag", name, v, err)
			}
		}
	}
}
