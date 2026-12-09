package datex2v2

import (
	"strings"
	"testing"
)

const mdmExample = `<?xml version="1.0" encoding="UTF-8"?>
<d2LogicalModel xmlns="http://datex2.eu/schema/2/2_0" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
    modelBaseVersion="2" extensionName="Baustellen" extensionVersion="04-00-00">
  <exchange>
    <supplierIdentification><country>de</country><nationalIdentifier>EXAMPLE</nationalIdentifier></supplierIdentification>
  </exchange>
  <payloadPublication xsi:type="SituationPublication" lang="de">
    <publicationTime>2026-12-01T08:00:00+01:00</publicationTime>
    <publicationCreator><country>de</country><nationalIdentifier>EXAMPLE</nationalIdentifier></publicationCreator>
    <situation id="s1" version="1">
      <headerInformation><confidentiality>noRestriction</confidentiality><informationStatus>real</informationStatus></headerInformation>
      <situationRecord xsi:type="MaintenanceWorks" id="r1" version="1">
        <situationRecordCreationTime>2026-11-30T08:00:00+01:00</situationRecordCreationTime>
        <situationRecordVersionTime>2026-11-30T08:00:00+01:00</situationRecordVersionTime>
        <probabilityOfOccurrence>certain</probabilityOfOccurrence>
        <validity>
          <validityStatus>definedByValidityTimeSpec</validityStatus>
          <validityTimeSpecification><overallStartTime>2026-12-01T07:00:00+01:00</overallStartTime></validityTimeSpecification>
        </validity>
        <impact>
          <impactExtension>
            <impactExtended><laneStatusCoded>ro|ee</laneStatusCoded></impactExtended>
          </impactExtension>
        </impact>
        <groupOfLocations xsi:type="Linear">
          <linearExtension>
            <linearExtended>
              <gmlLineString><srsName>EPSG:25832</srsName><posList>550000 5800000 550100 5800050</posList></gmlLineString>
            </linearExtended>
          </linearExtension>
        </groupOfLocations>
        <operatorActionStatus>approved</operatorActionStatus>
        <roadMaintenanceType>resurfacingWork</roadMaintenanceType>
      </situationRecord>
    </situation>
  </payloadPublication>
</d2LogicalModel>`

func TestDecodeMDM(t *testing.T) {
	m, issues, err := DecodeXML(strings.NewReader(mdmExample))
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range issues {
		t.Errorf("%s", i)
	}
	if m.ExtensionName == nil || *m.ExtensionName != "Baustellen" {
		t.Errorf("extensionName %v", m.ExtensionName)
	}
	pub, ok := m.PayloadPublication.(*SituationPublication)
	if !ok {
		t.Fatalf("publication is %T", m.PayloadPublication)
	}
	w, ok := pub.Situation[0].SituationRecord[0].(*MaintenanceWorks)
	if !ok {
		t.Fatalf("record is %T", pub.Situation[0].SituationRecord[0])
	}
	if w.ID != "r1" || len(w.RoadMaintenanceType) != 1 || w.RoadMaintenanceType[0] != RoadMaintenanceTypeEnum("resurfacingWork") {
		t.Errorf("record %+v", w)
	}
	if lanes := w.Impact.ImpactExtension.ImpactExtended.LaneStatusCoded; lanes != "ro|ee" {
		t.Errorf("laneStatusCoded %q", lanes)
	}
	lin, ok := w.GroupOfLocations.(*Linear)
	if !ok {
		t.Fatalf("location is %T", w.GroupOfLocations)
	}
	gml := lin.LinearExtension.LinearExtended.GmlLineString
	if gml == nil || gml.PosList != "550000 5800000 550100 5800050" || gml.SrsName == nil || *gml.SrsName != "EPSG:25832" {
		t.Errorf("GML %+v", gml)
	}
}
