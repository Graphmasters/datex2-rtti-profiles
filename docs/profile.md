# The profile `rtti-situation-v3.7`

Deutsch: [Das Profil `rtti-situation-v3.7`](profile_de.md)

`rtti-situation-v3.7` is a DATEX II v3.7 SituationPublication profile for **roadworks (including
lane closures), road closures, recommended alternative routes, and traffic and safety-related
events** such as accidents, queues, wrong-way drivers, obstructions and poor road or weather
conditions. It is generated with the [DATEX II webtool](https://webtool.datex2.eu/wizard) and is
free of licence restrictions. The repository holds it in `profile/rtti-situation-v3.7/`: the
webtool selection files, the XML Schema (`xsd/`) and the JSON Schema (`json/`).

## Why this profile

Service providers that ingest traffic data from road authorities ask for DATEX II v3 that follows
the EU Recommended Reference Profiles (RRP) of the RTTI regulation, with polylines or OpenLR as
locations, lane-level impact and vehicle classes (see [TISA RTTI 5-Star Rating](tisa.md)). The
profile combines what roadworks and traffic message feeds carry into one SituationPublication:

- **One profile for Part 3 and Part 8.** In v3.7 the enhanced rerouting of Part 8
  (`ReroutingManagementEnhanced`) is not a publication of its own: it hangs off every network
  management record (`_networkManagementExtension/reroutingManagementEnhanced`). So roadworks,
  closures, Part 3 alternative routes and the Part 8 route strategies fit in one profile. The
  German v3 profile "DATEX II Profil Strategien" attaches the enhanced rerouting to a network
  management record in the same way, but carries route strategies only
  ([comparison](strategien.md)).
- **No dedicated RRP for alternative routes.** The RRP "Temporary traffic management measures"
  covers `ReroutingManagement` with alternative routes; "Traffic circulation plans" is not worked
  out. The profile therefore takes alternative routes from that RRP and adds the Part 8 extension.
- **Traffic and safety-related events.** The profile also includes the RRPs for accidents, queues
  and poor road or weather conditions, and the RRPs for safety-related traffic information
  (SRTI), as optional content (see [Binding and optional RRPs](#binding-and-optional-rrps)). So one
  feed can carry roadworks, closures, and traffic and safety-related events, and
  `safetyRelatedMessage` marks a safety-related record. Public events (`PublicEvent`) and records
  of no particular type (`GenericSituationRecord`) stay out.
- **Location as in the TISA rating.** The profile has only location methods that need no location
  table and use geodetic coordinates (ETRS89 or WGS84). These are the methods that the TISA rating
  names (coordinates, OpenLR, and polylines as GML linestrings), plus GML multipolygons for the
  routing areas of alternative routes. ALERT-C (TMC) is left out: the rating names it for four
  stars, but it needs the publisher's location tables. TPEG-Loc is left out: it needs no table, but
  the rating does not name it. Linear referencing is left out: it needs the publisher's road
  network.
- **More than the TISA rating.** The TISA rating covers speed limits, roadworks and road closures.
  Alternative routes and the traffic and safety-related events go beyond it.

## Binding and optional RRPs

The profile includes these RTTI Recommended Reference Profiles (Delegated Regulation (EU)
2015/962, Situation) as binding. It has their classes and members, and what they make mandatory
stays mandatory:

- Roadworks
- Lane closures
- Road closures
- Bridge closures
- Temporary traffic management measures

So every `VehicleCharacteristics` needs a `vehicleType`: a closure has to say which vehicles it
applies to.

The profile includes these RRPs as optional content. It has their classes and members, but a
member is mandatory only where the DATEX II model or a binding RRP makes it mandatory:

- RTTI: Accidents and incidents; Traffic queues; Poor road conditions; Weather conditions affecting
  road surface and visibility
- SRTI, safety-related traffic information (Delegated Regulation (EU) 886/2013): Temporary
  slippery road; Animal, people, obstacles, debris on the road; Unprotected accident area;
  Short-term road works; Reduced visibility; Wrong-way driver; Unmanaged blockage of a road;
  Exceptional weather conditions

The SRTI RRPs make `safetyRelatedMessage` and `trafficConstrictionType` mandatory and leave
`vehicleType` optional. The profile takes the bounds of the binding RRPs, else those of the
DATEX II model: the first two stay optional, and `vehicleType` stays mandatory.

## How it was made

1. **RRP selections**, made by `scripts/webtool.sh rrp`: wizard step 1 "V3.7 DATEX II", step 3
   the RRPs, step 4 the location profiles *GML LineString*, *OpenLR Linear*, *Point by
   coordinates*, *OpenLR Point* and *GML multipolygon*. `selection-rrp.sel` holds the binding RRPs,
   `selection-rrp-optional.sel` the optional ones.
2. **Broad selection** (`selection-broad.sel`): the RRP selections plus the classes and members
   listed in `keep.txt`, ticked in wizard step 5. Ticking a relation pulls in all subclasses of its
   target with all their members, so this selection is far too large (310 classes).
3. **Narrowing** (`selection.sel`): the tool `internal/tools/sel` keeps every element of both RRP
   selections, adds only what `keep.txt` names and switches everything else off. A member gets the
   bounds of the binding RRPs, else those of the model; the tool lists the bounds of the optional
   RRPs it does not take. It also checks that mandatory members, relation targets and supertypes
   stay selected, and fails if the broad selection lacks an element of an RRP selection.
4. **Schemas**: `selection.sel` uploaded to the webtool, XML Schema and JSON Schema generated with
   definitions. `elements.txt` lists the selected classes and members.
5. **Checks**: `checklist.txt` names what the importer writes, what the TISA criteria ask for,
   the classes of the traffic and safety-related events, the allowed namespaces and the excluded
   classes. `go test ./...` checks `selection.sel` against it and against the bounds of the RRP
   selections, and keeps `elements.txt` current.

Rebuild:

```bash
scripts/webtool.sh rrp profile/rtti-situation-v3.7   # only when the list of RRPs changes
go run ./internal/tools/sel -base profile/rtti-situation-v3.7/selection-rrp.sel \
  -optional profile/rtti-situation-v3.7/selection-rrp-optional.sel \
  -in profile/rtti-situation-v3.7/selection-broad.sel -keep profile/rtti-situation-v3.7/keep.txt \
  -out profile/rtti-situation-v3.7/selection.sel
scripts/webtool.sh generate profile/rtti-situation-v3.7/selection.sel profile/rtti-situation-v3.7
```

`scripts/webtool.sh generate` reproduces the committed schemas byte for byte. Each
`scripts/webtool.sh` command works in a temporary webtool workspace and deletes it at the end.

## Content

The profile has 107 classes in the namespaces `com`, `loc`, `sit` and `rer`. The
[DATEX II v3.7 model](models-v3.7.md) shows them as UML class diagrams.

| Area | Classes and members |
|---|---|
| Records | `ConstructionWorks`, `MaintenanceWorks`, `RoadOrCarriagewayOrLaneManagement`, `SpeedManagement`, `ReroutingManagement`, `GeneralNetworkManagement`, `GeneralInstructionOrMessageToRoadUsers`; `Accident`, `AbnormalTraffic`, `VehicleObstruction`, `AnimalPresenceObstruction`, `GeneralObstruction`, `EnvironmentalObstruction`, `InfrastructureDamageObstruction`, `DisturbanceActivity`, `Conditions`, `PoorEnvironmentConditions`, `WeatherRelatedRoadConditions`, `NonWeatherRelatedRoadConditions` |
| Header and record details | `HeaderInformation`: `confidentiality`, `informationStatus`; `Situation`: `overallSeverity`; `SituationRecord`: `severity`, `safetyRelatedMessage`, `urlLink` (`urlLinkAddress`, `urlLinkDescription`, `urlLinkType`) |
| Roadworks details | `actionPlanIdentifier`, `operatorActionStatus`, `urgentRoadworks`, `roadworksDurationClassification`, `roadworksScale`, `underTraffic`, `subjects`, `mobility` (`mobilityType`), `maintenanceVehicles` (`maintenanceVehicleActions`) |
| Event details | `trafficConstrictionType`; `accidentType`, `collisionType`, `vehicleInvolved`; `abnormalTrafficType`, `queueLength`; the type of each obstruction, activity and condition, such as `vehicleObstructionType` (`vehicleOnWrongCarriageway` for a wrong-way driver) with `involvedVehicleType`, `obstructionType` (`unprotectedAccidentArea`), `animalPresenceType`, `drivingConditionType`, `poorEnvironmentType`, `weatherRelatedRoadConditionType`, `nonWeatherRelatedRoadConditionType` |
| Lane-level impact | `Impact`: `numberOfLanesRestricted`, `numberOfOperationalLanes`, `residualLaneWidth`, `residualRoadWidth`, `capacityRemaining`; `Carriageway`: `originalNumberOfLanes`, `lane` (`laneNumber`, `laneUsage`) |
| Vehicle restrictions | `forVehiclesWithCharacteristicsOf`: `vehicleType`, `loadType`, gross weight, height, width, length, heaviest axle weight, number of axles |
| Alternative routes | `ReroutingManagement` (`alternativeRoute` itineraries, `destination`, signed rerouting) and the Part 8 extension `ReroutingManagementEnhanced` (original and alternative routes, route allocation per vehicle condition, routing origin, through and destination, `preventiveMeasure`) |
| Links between records | `cause.managedCause` (a derived record points to the record that causes it), `situationSummary`, `relatedSituation` (a situation points to a related situation) |
| Locations | `LinearLocation` with `gmlLineString` or `openlrLinear`; `PointLocation` with `pointByCoordinates` or OpenLR point; `AreaLocation` with `gmlMultiPolygon` (for routing areas); `ItineraryByIndexedLocations`, `LocationGroupByList`, `SupplementaryPositionalDescription` (`lengthAffected`, `carriageway`, `roadInformation`, `sequentialRampNumber`, `infrastructureDescriptor`); `coordinatesForDisplay` |
| Time | `Validity` with `overrunning`, overall period, valid and exception periods with `periodName`, recurring times of day, days of the week and the n-th instance of a weekday in a month (`InstanceOfDayWithinMonth`) |

Some RRP elements that feeds rarely need (for example `Fault`, `Emissions`) stay in the
profile because the narrowing never removes RRP content.

## JSON shape

A DATEX II v3 JSON Schema wraps a property in `{"<prefix><Class>": {…}}` when the property's type
has subclasses in the schema set. For every property of this profile the wrapper keys are the same
as in the whole-model DATEX II v3.7 JSON Schema, so one JSON document validates against both. Only
the type names of the extension slots differ (`ExtensionTypeG` here, typed slots there), with the
same property keys.

The examples in `testdata/v3.7` check this: each JSON file validates against this profile's JSON
Schema, the whole-model JSON Schema and the JSON Schema bundled with
[datex2-xml2json](https://github.com/datex2-tools/datex2-xml2json); each XML file validates against
this profile's and the whole-model XML Schema.

Two encoding rules that the JSON Schema alone does not show:

- An element without `xsi:type` has the class declared in the XML Schema; in JSON it still gets the
  wrapper key of that class (`{"comDayWeekMonth": {…}}`).
- A multilingual string is `<values><value lang="en">…</value></values>` in XML and
  `"values": [{"value": "…", "lang": "en"}]` in JSON.
