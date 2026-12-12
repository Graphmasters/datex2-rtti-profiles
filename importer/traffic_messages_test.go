package importer

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

// tmDoc is a document of the traffic messages profile with one situation of the records.
func tmDoc(records ...string) string {
	return pub{extension: ` extensionName="MDM_Verkehrsmeldungen" extensionVersion="01-00-00"`, situations: []string{situation("s1", records...)}}.String()
}

// The profile has six message types and "other" (Sonstiges), each with one type value.
func TestTrafficMessagesTypes(t *testing.T) {
	cases := []struct {
		name, typ, tail string
		want            string // v3.7 class
		kept            bool   // the RTTI profile keeps the record
	}{
		{"queue", "AbnormalTraffic", `<abnormalTrafficType>stationaryTraffic</abnormalTrafficType>`, "AbnormalTraffic", true},
		{"accident", "Accident", `<accidentType>accident</accidentType>`, "Accident", true},
		{"driving conditions", "Conditions", `<drivingConditionType>hazardous</drivingConditionType>`, "Conditions", true},
		{"event", "PublicEvent", `<publicEventType>majorEvent</publicEventType>`, "PublicEvent", false},
		{"closure", "RoadOrCarriagewayOrLaneManagement", `<complianceOption>mandatory</complianceOption><roadOrCarriagewayOrLaneManagementType>roadClosed</roadOrCarriagewayOrLaneManagementType>`, "RoadOrCarriagewayOrLaneManagement", true},
		{"works", "ConstructionWorks", `<constructionWorkType>constructionWork</constructionWorkType>`, "ConstructionWorks", true},
		{"other traffic", "AbnormalTraffic", `<abnormalTrafficType>other</abnormalTrafficType>`, "AbnormalTraffic", true},
		{"other message", "OperatorAction", ``, "GenericSituationRecord", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, rep, err := importAll(t, newImporter(t, ProfileTrafficMessages, nil), tmDoc(rec{typ: c.typ, id: "r1", tail: c.tail}.String()))
			if err != nil {
				t.Fatalf("%v\n%v", err, rep.Issues)
			}
			for _, i := range rep.Issues {
				if strings.HasPrefix(string(i.Code), "input.") {
					t.Errorf("the example is outside the profile: %s", i)
				}
			}
			if got := fmt.Sprintf("%T", firstRecord(t, p)); got != "*datex2v3."+c.want {
				t.Errorf("record %s, want %s", got, c.want)
			}

			// The RTTI profile keeps the record or removes it, as the mapping page says.
			im, err := New(Config{Profile: ProfileTrafficMessages})
			if err != nil {
				t.Fatal(err)
			}
			p, rep, err = importAll(t, im, tmDoc(rec{typ: c.typ, id: "r1", tail: c.tail}.String()))
			if err != nil {
				t.Fatalf("restricted: %v\n%v", err, rep.Issues)
			}
			pub, ok := p.Publication.(*datex2v3.SituationPublication)
			if !ok {
				t.Fatalf("restricted: publication is %T", p.Publication)
			}
			records := 0
			for _, s := range pub.Situation {
				records += len(s.SituationRecord)
			}
			dropped := len(issuesOf(rep, d2rt.CodeDroppedRecord))
			if c.kept && (records != 1 || dropped != 0) {
				t.Errorf("restricted: %d records, %d dropped, want the record kept\n%v", records, dropped, rep.Issues)
			}
			if !c.kept && (records != 0 || dropped != 1) {
				t.Errorf("restricted: %d records, %d dropped, want the record removed\n%v", records, dropped, rep.Issues)
			}
		})
	}
}

// The TMC event of the traffic messages profile has no place in v3.7 and is dropped as info.
func TestTrafficMessagesTMCEvent(t *testing.T) {
	tmc := `<situationExtension><situationExtended><tmcEvent><eventCode>401</eventCode><supplementaryCode>13</supplementaryCode></tmcEvent></situationExtended></situationExtension>`
	works := rec{typ: "ConstructionWorks", id: "r1", tail: `<constructionWorkType>constructionWork</constructionWorkType>`}
	doc := pub{extension: ` extensionName="MDM_Verkehrsmeldungen"`, situations: []string{situationExt("s1", tmc, works.String())}}.String()
	_, rep, err := importAll(t, newImporter(t, ProfileTrafficMessages, nil), doc)
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	var found []diag.Issue
	for _, i := range issuesOf(rep, d2rt.CodeDroppedMember) {
		if strings.Contains(i.Path, "tmcEvent") {
			found = append(found, i)
		}
	}
	if len(found) != 1 || found[0].Severity != diag.Info {
		t.Errorf("want one info on the TMC event; issues %v", rep.Issues)
	}
	if got := issuesOf(rep, CodeConfig); len(got) > 0 {
		t.Errorf("the declared extension matches the profile: %v", got)
	}
}

func TestDeclaredExtension(t *testing.T) {
	doc := pub{extension: ` extensionName="MDM_Verkehrsmeldungen" extensionVersion="01-00-00"`, situations: []string{situation("s1", works("r1"))}}.String()
	for _, p := range []Profile{ProfileV23, ProfileMDM} {
		_, rep, err := importAll(t, newImporter(t, p, nil), doc)
		if err != nil {
			t.Fatalf("%s: %v\n%v", p, err, rep.Issues)
		}
		if got := issuesOf(rep, CodeConfig); len(got) != 1 {
			t.Errorf("%s: want one configuration warning; issues %v", p, rep.Issues)
		}
	}
}

// The traffic messages profile uses an empty OperatorAction for other messages.
func TestTrafficMessagesOtherMessage(t *testing.T) {
	doc := pub{extension: ` extensionName="MDM_Verkehrsmeldungen"`, situations: []string{situation("s1", rec{typ: "OperatorAction", id: "r1"}.String())}}.String()
	p, rep, err := importAll(t, newImporter(t, ProfileTrafficMessages, nil), doc)
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	g := is[*datex2v3.GenericSituationRecord](t, firstRecord(t, p))
	if g.GenericSituationRecordName != "other" {
		t.Errorf("name %q, want other", g.GenericSituationRecordName)
	}
	if got := issuesOf(rep, CodeOperatorOther); len(got) != 1 || got[0].Severity != diag.Info {
		t.Errorf("want one info; issues %v", rep.Issues)
	}
}
