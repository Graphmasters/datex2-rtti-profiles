# The profile `rtti-situation-v3.7`

Deutsch: [Das Profil `rtti-situation-v3.7`](profile_de.md)

`rtti-situation-v3.7` is a DATEX II v3.7 SituationPublication profile for **roadworks (including
lane closures), road closures and recommended alternative routes**. It is generated with the
[DATEX II webtool](https://webtool.datex2.eu/wizard) and is free of licence restrictions. The
repository holds it in `profile/rtti-situation-v3.7/`: the webtool selection files, the XML Schema
(`xsd/`) and the JSON Schema (`json/`).

## Why this profile

Service providers that ingest traffic data from road authorities ask for DATEX II v3 that follows
the EU Recommended Reference Profiles (RRP) of the RTTI regulation, with polylines or OpenLR as
locations, lane-level impact and vehicle classes (see [TISA RTTI 5-Star Rating](tisa.md)). The
profile combines what roadworks feeds carry into one SituationPublication:

- **One profile for Part 3 and Part 8.** In v3.7 the enhanced rerouting of Part 8
  (`ReroutingManagementEnhanced`) is not a publication of its own: it hangs off every network
  management record (`_networkManagementExtension/reroutingManagementEnhanced`). So roadworks,
  closures, Part 3 alternative routes and the Part 8 route strategies fit in one profile. The
  German v3 profile "DATEX II Profil Strategien" attaches the enhanced rerouting to a network
  management record in the same way, but carries route strategies only
  ([comparison](strategien.md)).
- **No dedicated RRP for alternative routes.** The RRP "Temporary traffic management measures"
  covers `ReroutingManagement` with alternative routes; "Traffic circulation plans" is not worked
  out. The profile therefore starts from the RRPs Roadworks, Lane closures, Road closures, Bridge
  closures and Temporary traffic management measures, and adds the Part 8 extension.
- **Location methods of the TISA rating.** The TISA rating names coordinates, OpenLR and
  polylines; the profile has them as coordinates, OpenLR and GML linestrings. It adds GML
  multipolygons for the routing areas of alternative routes; the rating does not cover alternative
  routes. TPEG-Loc is left out because the rating does not name it. The rating names ALERT-C (TMC)
  for four stars; it is left out all the same, because service providers cannot use it without the
  publisher's location tables. Linear referencing is left out because it needs the publisher's road
  network.

## How it was made

1. **RRP selection** (`selection-rrp.sel`): wizard step 1 "V3.7 DATEX II", step 3 the RTTI
   Recommended Reference Profiles (Delegated Regulation (EU) 2015/962, Situation) *Roadworks*,
   *Lane closures*, *Road closures*, *Bridge closures* and *Temporary traffic management measures*,
   step 4 the location profiles *GML LineString*, *OpenLR Linear*, *Point by coordinates*,
   *OpenLR Point* and *GML multipolygon*.
2. **Broad selection** (`selection-broad.sel`): the RRP selection plus the classes and members
   listed in `keep.txt`, ticked in wizard step 5. Ticking a relation pulls in all subclasses of its
   target with all their members, so this selection is far too large (310 classes).
3. **Narrowing** (`selection.sel`): the tool `internal/tools/sel` keeps every element of the RRP
   selection, adds only what `keep.txt` names and switches everything else off. It also checks
   that mandatory members, relation targets and supertypes stay selected.
4. **Schemas**: `selection.sel` uploaded to the webtool, XML Schema and JSON Schema generated with
   definitions. `elements.txt` lists the selected classes and members.
5. **Checks**: `checklist.txt` names what the importer writes and what the TISA criteria ask for,
   the allowed namespaces and the excluded classes. `go test ./...` checks `selection.sel` against
   it and keeps `elements.txt` current.

Rebuild:

```bash
go run ./internal/tools/sel -base profile/rtti-situation-v3.7/selection-rrp.sel \
  -in profile/rtti-situation-v3.7/selection-broad.sel -keep profile/rtti-situation-v3.7/keep.txt \
  -out profile/rtti-situation-v3.7/selection.sel
scripts/webtool.sh generate profile/rtti-situation-v3.7/selection.sel profile/rtti-situation-v3.7
```

The second command reproduces the committed schemas byte for byte.

## Content

87 classes in the namespaces `com`, `loc`, `sit` and `rer`. The
[DATEX II v3.7 model](models-v3.7.md) shows them as UML class diagrams.

| Area | Classes and members |
|---|---|
| Records | `ConstructionWorks`, `MaintenanceWorks`, `RoadOrCarriagewayOrLaneManagement`, `SpeedManagement`, `ReroutingManagement`, `GeneralNetworkManagement` |
| Header and record details | `HeaderInformation`: `confidentiality`, `informationStatus`; `Situation`: `overallSeverity`; `SituationRecord`: `severity`, `urlLink` (`urlLinkAddress`, `urlLinkDescription`, `urlLinkType`) |
| Roadworks details | `actionPlanIdentifier`, `operatorActionStatus`, `urgentRoadworks`, `roadworksDurationClassification`, `roadworksScale`, `underTraffic`, `subjects`, `mobility` (`mobilityType`) |
| Lane-level impact | `Impact`: `numberOfLanesRestricted`, `numberOfOperationalLanes`, `residualLaneWidth`, `residualRoadWidth`, `capacityRemaining`; `Carriageway`: `originalNumberOfLanes`, `lane` (`laneNumber`, `laneUsage`) |
| Vehicle restrictions | `forVehiclesWithCharacteristicsOf`: `vehicleType`, `loadType`, gross weight, height, width, length, heaviest axle weight, number of axles |
| Alternative routes | `ReroutingManagement` (`alternativeRoute` itineraries, `destination`, signed rerouting) and the Part 8 extension `ReroutingManagementEnhanced` (original and alternative routes, route allocation per vehicle condition, routing origin, through and destination, `preventiveMeasure`) |
| Links between records | `cause.managedCause` (a derived record points to the record that causes it), `situationSummary`, `relatedSituation` (a situation points to a related situation) |
| Locations | `LinearLocation` with `gmlLineString` or `openlrLinear`; `PointLocation` with `pointByCoordinates` or OpenLR point; `AreaLocation` with `gmlMultiPolygon` (for routing areas); `ItineraryByIndexedLocations`, `LocationGroupByList`, `SupplementaryPositionalDescription` (`lengthAffected`, `carriageway`, `roadInformation`, `sequentialRampNumber`); `coordinatesForDisplay` |
| Time | `Validity` with `overrunning`, overall period, valid and exception periods with `periodName`, recurring times of day, days of the week and the n-th instance of a weekday in a month (`InstanceOfDayWithinMonth`) |

Some RRP elements that roadworks data rarely needs (for example `Fault`, `Emissions`) stay in the
profile because the narrowing never removes RRP content.

## JSON shape

A DATEX II v3 JSON Schema wraps a property in `{"<prefix><Class>": {…}}` when the property's type
has subclasses in the schema set. For every property of this profile the wrapper keys are the same
as in the broad DATEX II v3.7 JSON Schema, so one JSON document validates against both. Only the
type names of the extension slots differ (`ExtensionTypeG` here, typed slots there), with the same
property keys.

The examples in `testdata/v3.7` check this: each JSON file validates against this profile's JSON
Schema, the whole-model JSON Schema and the JSON Schema bundled with
[datex2-xml2json](https://github.com/datex2-tools/datex2-xml2json); each XML file validates against
this profile's and the whole-model XML Schema.

Two encoding rules that the JSON Schema alone does not show:

- An element without `xsi:type` has the class declared in the XML Schema; in JSON it still gets the
  wrapper key of that class (`{"comDayWeekMonth": {…}}`).
- A multilingual string is `<values><value lang="en">…</value></values>` in XML and
  `"values": [{"value": "…", "lang": "en"}]` in JSON.
