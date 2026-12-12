# Profile `rtti-situation-v3.7`

German: [README_de.md](README_de.md)

A DATEX II v3.7 SituationPublication profile for **roadworks (including lane closures), road
closures, recommended alternative routes, and traffic and safety-related events** (accidents,
queues, wrong-way drivers, obstructions, poor road or weather conditions), generated with the
[DATEX II webtool](https://webtool.datex2.eu/wizard). It is free of licence restrictions.

## Binding and optional RRPs

Binding: the profile keeps the classes and members of these RTTI Recommended Reference Profiles
(Delegated Regulation (EU) 2015/962, Situation), and what they make mandatory stays mandatory:

- Roadworks
- Lane closures
- Road closures
- Bridge closures
- Temporary traffic management measures

So every `VehicleCharacteristics` needs a `vehicleType`: a closure has to say which vehicles it
applies to.

Optional: the profile has the classes and members of these RRPs, but makes a member mandatory only
where the DATEX II model or a binding RRP does:

- RTTI: Accidents and incidents; Traffic queues; Poor road conditions; Weather conditions affecting
  road surface and visibility
- SRTI, safety-related traffic information (Delegated Regulation (EU) 886/2013): Temporary
  slippery road; Animal, people, obstacles, debris on the road; Unprotected accident area;
  Short-term road works; Reduced visibility; Wrong-way driver; Unmanaged blockage of a road;
  Exceptional weather conditions

The SRTI RRPs make `safetyRelatedMessage` and `trafficConstrictionType` mandatory and leave
`vehicleType` optional. In this profile the first two stay optional, and `vehicleType` stays
mandatory.

## How it was made

1. **RRP selections**, made by `scripts/webtool.sh rrp`: wizard step 1 "V3.7 DATEX II", step 3
   the RRPs, step 4 the location profiles *GML LineString*, *OpenLR Linear*, *Point by
   coordinates*, *OpenLR Point* and *GML multipolygon*. `selection-rrp.sel` holds the binding RRPs,
   `selection-rrp-optional.sel` the optional ones.
2. **Broad selection** (`selection-broad.sel`): the RRP selections plus the classes and members
   listed in [`keep.txt`](keep.txt), ticked in wizard step 5. Ticking a relation pulls in all
   subclasses of its target with all their members, so this selection is far too large
   (310 classes).
3. **Narrowing** (`selection.sel`): [`internal/tools/sel`](../../internal/tools/sel) keeps every
   element of both RRP selections, adds only what `keep.txt` names and switches everything else
   off. A member gets the bounds of the binding RRPs, else those of the model; the tool lists the
   bounds of the optional RRPs it does not take. It also checks that mandatory members, relation
   targets and supertypes stay selected, and fails if the broad selection lacks an element of an
   RRP selection.
4. **Schemas**: `selection.sel` uploaded to the webtool, XML Schema and JSON Schema generated with
   definitions (`xsd/`, `json/`). `elements.txt` lists the selected classes and members.
5. **Checks**: [`checklist.txt`](checklist.txt) names what the importer writes, what the TISA
   RTTI criteria ask for, the classes of the traffic and safety-related events, the allowed
   namespaces and the excluded classes (ALERT-C, TPEG, linear referencing, public events, records
   of no particular type, variable message signs, winter driving management). `go test ./...`
   checks `selection.sel` against it and against the bounds of the RRP selections, and keeps
   `elements.txt` current.

Rebuild:

```bash
scripts/webtool.sh rrp profile/rtti-situation-v3.7   # only when the list of RRPs changes
go run ./internal/tools/sel -base profile/rtti-situation-v3.7/selection-rrp.sel \
  -optional profile/rtti-situation-v3.7/selection-rrp-optional.sel \
  -in profile/rtti-situation-v3.7/selection-broad.sel -keep profile/rtti-situation-v3.7/keep.txt \
  -out profile/rtti-situation-v3.7/selection.sel
scripts/webtool.sh generate profile/rtti-situation-v3.7/selection.sel profile/rtti-situation-v3.7
```

`scripts/webtool.sh generate` reproduces the committed schemas byte for byte (checked on
2026-12-12). Each `scripts/webtool.sh` command works in a temporary webtool workspace and deletes
it at the end.

## Content

The profile has 107 classes in the namespaces `com`, `loc`, `sit` and `rer`:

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

Checked with the examples in [`testdata/v3.7`](../../testdata/v3.7): each JSON file validates
against this profile's JSON Schema, the whole-model JSON Schema and the JSON Schema bundled with
[datex2-xml2json](https://github.com/datex2-tools/datex2-xml2json); each XML file validates against
this profile's and the whole-model XML Schema.

Two encoding rules that the JSON Schema alone does not show:

- An element without `xsi:type` has the class declared in the XML Schema; in JSON it still gets
  the wrapper key of that class (`{"comDayWeekMonth": {…}}`).
- A multilingual string is `<values><value lang="en">…</value></values>` in XML and
  `"values": [{"value": "…", "lang": "en"}]` in JSON.
