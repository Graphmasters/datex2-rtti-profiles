package schemacheck

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/importer"
)

const congestionDoc = `<d2LogicalModel xmlns="http://datex2.eu/schema/2/2_0" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" modelBaseVersion="2">
<exchange><supplierIdentification><country>de</country><nationalIdentifier>X</nationalIdentifier></supplierIdentification></exchange>
<payloadPublication xsi:type="SituationPublication" lang="de"><publicationTime>2026-01-01T00:00:00Z</publicationTime>
<publicationCreator><country>de</country><nationalIdentifier>X</nationalIdentifier></publicationCreator>
<situation id="s1" version="1"><headerInformation><confidentiality>noRestriction</confidentiality><informationStatus>real</informationStatus></headerInformation>
<situationRecord xsi:type="VehicleObstruction" id="r1" version="1"><situationRecordCreationTime>2026-01-01T00:00:00Z</situationRecordCreationTime>
<situationRecordVersionTime>2026-01-01T00:00:00Z</situationRecordVersionTime><probabilityOfOccurrence>certain</probabilityOfOccurrence>
<cause xsi:type="NonManagedCause"><causeType>congestion</causeType></cause>
<validity><validityStatus>active</validityStatus><validityTimeSpecification><overallStartTime>2026-01-01T00:00:00Z</overallStartTime></validityTimeSpecification></validity>
<groupOfLocations xsi:type="Point"><pointByCoordinates><pointCoordinates><latitude>52.1</latitude><longitude>9.1</longitude></pointCoordinates></pointByCoordinates></groupOfLocations>
<vehicleObstructionType>brokenDownVehicle</vehicleObstructionType></situationRecord></situation></payloadPublication></d2LogicalModel>`

// TestExtendedCauseTypeValidates checks that a cause type v3.7 does not have is valid as _extended
// in the XML and the JSON of the RTTI profile.
func TestExtendedCauseTypeValidates(t *testing.T) {
	im, err := importer.New(importer.Config{Profile: importer.ProfileV23})
	if err != nil {
		t.Fatal(err)
	}
	p, rep, err := im.Import(context.Background(), strings.NewReader(congestionDoc))
	if err != nil {
		t.Fatalf("%v\n%v", err, rep.Issues)
	}
	var x, j bytes.Buffer
	if _, err = datex2v3.EncodeXML(&x, p); err != nil {
		t.Fatal(err)
	}
	if _, err = datex2v3.EncodeJSON(&j, p); err != nil {
		t.Fatal(err)
	}
	for format, out := range map[string]string{"XML": x.String(), "JSON": j.String()} {
		if !strings.Contains(out, "congestion") {
			t.Errorf("the %s lacks the cause type:\n%s", format, out)
		}
	}
	validateXML(t, x.Bytes())
	inst, err := jsonschema.UnmarshalJSON(&j)
	if err != nil {
		t.Fatal(err)
	}
	if err := compile(t, filepath.Join(root, "profile/rtti-situation-v3.7/json")).Validate(inst); err != nil {
		t.Error(err)
	}
}
