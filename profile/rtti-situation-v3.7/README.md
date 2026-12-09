# Profile `rtti-situation-v3.7`

German: [README_de.md](README_de.md)

A DATEX II v3.7 SituationPublication profile for **roadworks (including lane closures), road
closures and recommended alternative routes**, generated with the
[DATEX II webtool](https://webtool.datex2.eu/wizard). It is free of licence restrictions.

## How it was made

1. **RRP selection** (`selection-rrp.sel`): wizard step 1 "V3.7 DATEX II", step 3 the RTTI
   Recommended Reference Profiles (Delegated Regulation (EU) 2015/962, Situation) *Roadworks*,
   *Lane closures*, *Road closures*, *Bridge closures* and *Temporary traffic management measures*,
   step 4 the location profiles *GML LineString*, *OpenLR Linear*, *Point by coordinates*,
   *OpenLR Point* and *GML multipolygon*.
2. **Broad selection** (`selection-broad.sel`): the RRP selection plus the classes and members
   listed in [`keep.txt`](keep.txt), ticked in wizard step 5. Ticking a relation pulls in all
   subclasses of its target with all their members, so this selection is far too large
   (310 classes).
3. **Narrowing** (`selection.sel`): [`internal/tools/sel`](../../internal/tools/sel) keeps every
   element of the RRP selection, adds only what `keep.txt` names and switches everything else off.
   It also checks that mandatory members, relation targets and supertypes stay selected.
4. **Schemas**: `selection.sel` uploaded to the webtool, XML Schema and JSON Schema generated with
   definitions (`xsd/`, `json/`). `elements.txt` lists the selected classes and members.

Rebuild:

```bash
go run ./internal/tools/sel -base profile/rtti-situation-v3.7/selection-rrp.sel \
  -in profile/rtti-situation-v3.7/selection-broad.sel -keep profile/rtti-situation-v3.7/keep.txt \
  -out profile/rtti-situation-v3.7/selection.sel
scripts/webtool.sh generate profile/rtti-situation-v3.7/selection.sel profile/rtti-situation-v3.7
```

The second command reproduces the committed schemas byte for byte (checked on 2026-12-09).

## Content

84 classes in the namespaces `com`, `loc`, `sit` and `rer`:

| Area | Classes and members |
|---|---|
| Records | `ConstructionWorks`, `MaintenanceWorks`, `RoadOrCarriagewayOrLaneManagement`, `SpeedManagement`, `ReroutingManagement`, `GeneralNetworkManagement` |
| Roadworks details | `actionPlanIdentifier`, `operatorActionStatus`, `urgentRoadworks`, `roadworksDurationClassification`, `roadworksScale`, `underTraffic`, `subjects` |
| Lane-level impact | `Impact`: `numberOfLanesRestricted`, `numberOfOperationalLanes`, `residualLaneWidth`, `residualRoadWidth`, `capacityRemaining`; `Carriageway`: `originalNumberOfLanes`, `lane` (`laneNumber`, `laneUsage`) |
| Vehicle restrictions | `forVehiclesWithCharacteristicsOf`: `vehicleType`, `loadType`, gross weight, height, width, length, heaviest axle weight, number of axles |
| Alternative routes | `ReroutingManagement` (`alternativeRoute` itineraries, `destination`, signed rerouting) and the Part 8 extension `ReroutingManagementEnhanced` (original and alternative routes, route allocation per vehicle condition, routing origin, through and destination) |
| Links between records | `cause.managedCause` (a derived record points to the record that causes it), `situationSummary` |
| Locations | `LinearLocation` with `gmlLineString` or `openlrLinear`; `PointLocation` with `pointByCoordinates` or OpenLR point; `AreaLocation` with `gmlMultiPolygon` (for routing areas); `ItineraryByIndexedLocations`, `LocationGroupByList`, `SupplementaryPositionalDescription` (`lengthAffected`, `carriageway`, `roadInformation`) |
| Time | `Validity` with overall period, valid and exception periods, recurring times of day and days of the week |

Some RRP elements that roadworks data rarely needs (for example `Fault`, `Emissions`) stay in the
profile because the narrowing never removes RRP content.

## JSON shape

A DATEX II v3 JSON Schema wraps a property in `{"<prefix><Class>": {…}}` when the property's type
has subclasses in the schema set. For every property of this profile the wrapper keys are the
same as in the broad DATEX II v3.7 JSON Schema, so one JSON document validates against both. Only
the type names of the extension slots differ (`ExtensionTypeG` here, typed slots there), with the
same property keys.
