package datex2v3

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/Graphmasters/datex2-rtti-profiles/diag"
)

const docTemplate = `<?xml version="1.0" encoding="UTF-8"?>
<d2:payload xmlns:d2="http://datex2.eu/schema/3/d2Payload" xmlns:com="http://datex2.eu/schema/3/common"
    xmlns:sit="http://datex2.eu/schema/3/situation" xmlns:loc="http://datex2.eu/schema/3/locationReferencing"
    xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:type="sit:SituationPublication" lang="de" modelBaseVersion="3">
  <com:publicationTime>2026-12-01T08:00:00Z</com:publicationTime>
  <com:publicationCreator>
    <com:country>DE</com:country>
    <com:nationalIdentifier>EXAMPLE</com:nationalIdentifier>
  </com:publicationCreator>
  <sit:situation id="s1">
    <sit:headerInformation>
      <com:informationStatus>real</com:informationStatus>
    </sit:headerInformation>
    %s
  </sit:situation>
</d2:payload>
`

const recordTemplate = `<sit:situationRecord %s id="r1" version="1">
      <sit:situationRecordCreationTime>2026-12-01T08:00:00Z</sit:situationRecordCreationTime>
      <sit:situationRecordVersionTime>2026-12-01T08:00:00Z</sit:situationRecordVersionTime>
      <sit:probabilityOfOccurrence>certain</sit:probabilityOfOccurrence>
      <sit:validity>
        <com:validityStatus>active</com:validityStatus>
        <com:validityTimeSpecification>
          <com:overallStartTime>2026-12-01T08:00:00Z</com:overallStartTime>
        </com:validityTimeSpecification>
      </sit:validity>
      <sit:locationReference xsi:type="loc:PointLocation">
        <loc:pointByCoordinates>
          <loc:pointCoordinates>
            <loc:latitude>52.1</loc:latitude>
            <loc:longitude>9.7</loc:longitude>
          </loc:pointCoordinates>
        </loc:pointByCoordinates>
      </sit:locationReference>
      %s
    </sit:situationRecord>`

func record(typeAttr, tail string) string {
	return fmt.Sprintf(docTemplate, fmt.Sprintf(recordTemplate, typeAttr, tail))
}

func issueCodes(issues []diag.Issue) string {
	var out []string
	for _, i := range issues {
		out = append(out, fmt.Sprintf("%s %s %s", i.Severity, i.Code, i.Path))
	}
	sort.Strings(out)
	return strings.Join(out, "; ")
}

func firstRecord(t *testing.T, p *Payload) SituationRecordG {
	t.Helper()
	pub, ok := p.Publication.(*SituationPublication)
	if !ok || len(pub.Situation) == 0 || len(pub.Situation[0].SituationRecord) == 0 {
		t.Fatalf("no record in %#v", p.Publication)
	}
	return pub.Situation[0].SituationRecord[0]
}

func TestDecodeXMLIssues(t *testing.T) {
	const works = `xsi:type="sit:MaintenanceWorks"`
	const tail = `<sit:roadMaintenanceType>roadworks</sit:roadMaintenanceType>`
	for _, tc := range []struct {
		name, doc, want string
	}{
		{"valid", record(works, tail), ""},
		{"unknown element", record(works, tail+`<sit:bogus>1</sit:bogus>`),
			"error decode.unknown-element payload/situation/situationRecord"},
		{"element out of order", record(works, `<sit:roadMaintenanceType>roadworks</sit:roadMaintenanceType><sit:severity>low</sit:severity>`),
			"warning decode.element-order payload/situation/situationRecord"},
		{"element repeated", strings.Replace(record(works, tail), "<sit:probabilityOfOccurrence>certain</sit:probabilityOfOccurrence>",
			"<sit:probabilityOfOccurrence>certain</sit:probabilityOfOccurrence><sit:probabilityOfOccurrence>certain</sit:probabilityOfOccurrence>", 1),
			"error decode.repeated-element payload/situation/situationRecord"},
		{"bad date-time", strings.Replace(record(works, tail), "<sit:situationRecordCreationTime>2026-12-01T08:00:00Z", "<sit:situationRecordCreationTime>yesterday", 1),
			"error decode.bad-value payload/situation/situationRecord/situationRecordCreationTime"},
		{"bad number", strings.Replace(record(works, tail), "52.1", "north", 1),
			"error decode.bad-value payload/situation/situationRecord/locationReference/pointByCoordinates/pointCoordinates/latitude"},
		{"unknown attribute", record(works+` color="red"`, tail),
			"warning decode.unknown-attribute payload/situation/situationRecord"},
		{"missing xsi:type", record(``, tail),
			"error decode.missing-xsi-type payload/situation/situationRecord"},
		{"class of another hierarchy", record(`xsi:type="loc:PointLocation"`, tail),
			"error decode.unknown-class payload/situation/situationRecord"},
		{"unprefixed xsi:type", record(`xsi:type="MaintenanceWorks"`, tail), ""},
		{"wrong fixed value", strings.Replace(record(works, tail), `modelBaseVersion="3"`, `modelBaseVersion="2"`, 1),
			"warning decode.fixed-value payload"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, issues, err := DecodeXML(strings.NewReader(tc.doc))
			if err != nil {
				t.Fatal(err)
			}
			if got := issueCodes(issues); got != tc.want {
				t.Errorf("issues %q, want %q", got, tc.want)
			}
			for _, i := range issues {
				if i.Line == 0 {
					t.Errorf("issue without line: %s", i)
				}
			}
			if tc.want == "" {
				if _, ok := firstRecord(t, p).(*MaintenanceWorks); !ok {
					t.Errorf("record is %T", firstRecord(t, p))
				}
			}
		})
	}
}

func TestDecodeXMLErrors(t *testing.T) {
	for _, doc := range []string{
		``,
		`<d2:payload xmlns:d2="http://datex2.eu/schema/3/d2Payload">`,
		`<other/>`,
	} {
		if _, _, err := DecodeXML(strings.NewReader(doc)); err == nil {
			t.Errorf("%q: no error", doc)
		}
	}
}

// An unknown Level B record keeps the fields of SituationRecord and the rest as written.
func TestUnknownClass(t *testing.T) {
	doc := record(`xmlns:ext="urn:example:ext" xsi:type="ext:TruckBan"`, `<ext:banStart>2026-12-24T12:00:00+01:00</ext:banStart>`)
	p, issues, err := DecodeXML(strings.NewReader(doc))
	if err != nil {
		t.Fatal(err)
	}
	if got := issueCodes(issues); got != "warning decode.unknown-class payload/situation/situationRecord" {
		t.Errorf("issues %q", got)
	}
	u, ok := firstRecord(t, p).(*UnknownSituationRecord)
	if !ok {
		t.Fatalf("record is %T", firstRecord(t, p))
	}
	if u.ID != "r1" || u.XSIType.Space != "urn:example:ext" || u.XSIType.Local != "TruckBan" || u.JSONKey != "extTruckBan" || len(u.Rest) != 1 {
		t.Errorf("unknown record: %+v", u)
	}
	if _, ok := u.LocationReference.(*PointLocation); !ok {
		t.Errorf("location is %T", u.LocationReference)
	}

	var out bytes.Buffer
	if issues, err = EncodeXML(&out, p); err != nil || len(issues) > 0 {
		t.Fatal(err, issues)
	}
	sameXML(t, "unknown class", out.Bytes(), []byte(doc))

	// JSON keeps the record with the base fields; the extension elements only exist in XML.
	out.Reset()
	issues, err = EncodeJSON(&out, p)
	if err != nil {
		t.Fatal(err)
	}
	if got := issueCodes(issues); got != "warning encode.dropped-raw " {
		t.Errorf("issues %q", got)
	}
	if !strings.Contains(out.String(), `"extTruckBan": {`) {
		t.Errorf("JSON has no extTruckBan wrapper:\n%s", out.String())
	}
	back, issues, err := DecodeJSON(&out)
	if err != nil {
		t.Fatal(err)
	}
	if got := issueCodes(issues); got != "warning decode.unknown-class payload/sitSituationPublication/situation/0/situationRecord/0" {
		t.Errorf("issues %q", got)
	}
	if u, ok := firstRecord(t, back).(*UnknownSituationRecord); !ok || u.ID != "r1" || u.JSONKey != "extTruckBan" {
		t.Errorf("record from JSON: %#v", firstRecord(t, back))
	}
}

// Extension content survives a round trip within one format and is reported across formats.
func TestExtensionContent(t *testing.T) {
	ext := `<sit:_situationRecordExtension><x:note xmlns:x="urn:example:x" x:kind="a">kept &amp; written</x:note></sit:_situationRecordExtension>`
	doc := strings.Replace(record(`xsi:type="sit:MaintenanceWorks"`, `<sit:roadMaintenanceType>roadworks</sit:roadMaintenanceType>`),
		`<sit:situationRecordCreationTime>`, ext+`<sit:situationRecordCreationTime>`, 1)
	// The extension slot comes after the SituationRecord members.
	doc = strings.Replace(doc, ext+`<sit:situationRecordCreationTime>`, `<sit:situationRecordCreationTime>`, 1)
	doc = strings.Replace(doc, `</sit:locationReference>`, `</sit:locationReference>`+ext, 1)
	p, issues, err := DecodeXML(strings.NewReader(doc))
	if err != nil || len(issues) > 0 {
		t.Fatal(err, issues)
	}
	var out bytes.Buffer
	if _, err = EncodeXML(&out, p); err != nil {
		t.Fatal(err)
	}
	sameXML(t, "extension", out.Bytes(), []byte(doc))

	out.Reset()
	issues, err = EncodeJSON(&out, p)
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 1 || issues[0].Code != "encode.dropped-raw" {
		t.Errorf("issues %v", issues)
	}
}

func TestDecodeJSONIssues(t *testing.T) {
	base := `{"payload":{"sitSituationPublication":{"lang":"de","publicationTime":"2026-12-01T08:00:00Z",
	  "publicationCreator":{"country":"DE","nationalIdentifier":"EXAMPLE"},
	  "situation":[{"idG":"s1","headerInformation":{"informationStatus":{"value":"real"}},
	    "situationRecord":[%s]}]},"modelBaseVersionG":"3"}}`
	rec := `{"sitMaintenanceWorks":{"idG":"r1","versionG":"1",
	  "situationRecordCreationTime":"2026-12-01T08:00:00Z","situationRecordVersionTime":"2026-12-01T08:00:00Z",
	  "probabilityOfOccurrence":{"value":"certain"},
	  "validity":{"validityStatus":{"value":"active"},"validityTimeSpecification":{"overallStartTime":"2026-12-01T08:00:00Z"}},
	  "locationReference":{"locPointLocation":{"pointByCoordinates":{"pointCoordinates":{"latitude":52.1,"longitude":9.7}}}},
	  "roadMaintenanceType":[{"value":"roadworks"}]%s}}`
	for _, tc := range []struct{ name, rec, want string }{
		{"valid", fmt.Sprintf(rec, ""), ""},
		{"unknown property", fmt.Sprintf(rec, `,"bogus":1`), "error decode.unknown-property payload/sitSituationPublication/situation/0/situationRecord/0/sitMaintenanceWorks/bogus"},
		{"two wrapper keys", strings.Replace(fmt.Sprintf(rec, ""), `"roadMaintenanceType":[{"value":"roadworks"}]}}`, `"roadMaintenanceType":[{"value":"roadworks"}]},"sitSpeedManagement":{}}`, 1), "error decode.wrapper payload/sitSituationPublication/situation/0/situationRecord/0"},
		{"missing member", strings.Replace(fmt.Sprintf(rec, ""), `"probabilityOfOccurrence":{"value":"certain"},`, "", 1), "error decode.missing payload/sitSituationPublication/situation/0/situationRecord/0/sitMaintenanceWorks"},
		{"no wrapper key", `{}`, "error decode.wrapper payload/sitSituationPublication/situation/0/situationRecord/0"},
		{"not an array", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := fmt.Sprintf(base, tc.rec)
			if tc.name == "not an array" {
				doc = strings.Replace(fmt.Sprintf(base, fmt.Sprintf(rec, "")), `"roadMaintenanceType":[{"value":"roadworks"}]`, `"roadMaintenanceType":{"value":"roadworks"}`, 1)
				tc.want = "error decode.bad-value payload/sitSituationPublication/situation/0/situationRecord/0/sitMaintenanceWorks/roadMaintenanceType"
			}
			_, issues, err := DecodeJSON(strings.NewReader(doc))
			if err != nil {
				t.Fatal(err)
			}
			if got := issueCodes(issues); got != tc.want {
				t.Errorf("issues %q, want %q", got, tc.want)
			}
		})
	}
}

// The extension marker of enumerations is "_extended" in XML and "extendedG" in JSON.
func TestExtendedEnum(t *testing.T) {
	doc := record(`xsi:type="sit:MaintenanceWorks"`, `<sit:roadMaintenanceType _extendedValue="snowClearing">_extended</sit:roadMaintenanceType>`)
	p, issues, err := DecodeXML(strings.NewReader(doc))
	if err != nil || len(issues) > 0 {
		t.Fatal(err, issues)
	}
	w, ok := firstRecord(t, p).(*MaintenanceWorks)
	if !ok {
		t.Fatalf("record is %T", firstRecord(t, p))
	}
	want := []Ext[RoadMaintenanceTypeEnum]{{Value: RoadMaintenanceTypeExtended, Extended: "snowClearing"}}
	if !reflect.DeepEqual(w.RoadMaintenanceType, want) {
		t.Errorf("roadMaintenanceType %+v", w.RoadMaintenanceType)
	}
	var out bytes.Buffer
	if _, err = EncodeJSON(&out, p); err != nil {
		t.Fatal(err)
	}
	var doc2 struct {
		Payload struct {
			Pub struct {
				Situation []struct {
					SituationRecord []map[string]struct {
						RoadMaintenanceType []map[string]string `json:"roadMaintenanceType"`
					} `json:"situationRecord"`
				} `json:"situation"`
			} `json:"sitSituationPublication"`
		} `json:"payload"`
	}
	if err = json.Unmarshal(out.Bytes(), &doc2); err != nil {
		t.Fatal(err)
	}
	got := doc2.Payload.Pub.Situation[0].SituationRecord[0]["sitMaintenanceWorks"].RoadMaintenanceType[0]
	if got["value"] != "extendedG" || got["extendedValueG"] != "snowClearing" {
		t.Errorf("JSON enum %v", got)
	}
	back, _, err := DecodeJSON(&out)
	if err != nil {
		t.Fatal(err)
	}
	if w2, ok := firstRecord(t, back).(*MaintenanceWorks); !ok || !reflect.DeepEqual(w2.RoadMaintenanceType, want) {
		t.Errorf("from JSON: %#v", firstRecord(t, back))
	}
}

func TestEncodeErrors(t *testing.T) {
	var out bytes.Buffer
	if _, err := EncodeXML(&out, &Payload{}); err == nil {
		t.Error("XML without publication")
	}
	if _, err := EncodeXML(&out, &Payload{Publication: &PayloadPublication{}}); err == nil {
		t.Error("abstract publication written")
	}
}
