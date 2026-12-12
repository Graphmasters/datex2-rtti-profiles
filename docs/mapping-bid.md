# Mapping BaustellenInfo digital 04-03-00

Deutsch: [BaustellenInfo digital 04-03-00 abbilden](mapping-bid_de.md)

Profile `bid-roadworks-04-03-00` is the German roadworks profile "BaustellenInfo digital", version
04-03-00, with the schema `BaustellenInfoDigitalRoadworksProfile_04-03-00.xsd` that a data offer on
the [Mobilithek](https://mobilithek.info) publishes (see `schemas/v2.3/README.md`). It is a narrower
relative of [MDM Baustellen 04-00-00](mapping-mdm.md): the same typed extensions, with fewer members
and values. The importer applies the [core rules](mapping-v2.3.md), all rules of MDM Baustellen, and
on top the rules on this page. They are behaviour of the profile, not flags. The importer never
guesses the profile from the content; the feed configuration names it.

Before the conversion, the importer checks the input against the profile: members and classes the
profile does not allow, and values outside its enumerations, are warnings (`input.*`). A document
of this profile may declare it on its root element with `extensionVersion="04-03-00"` and
`extensionName="BaustellenInfo digital Raodworks"`, as the schema spells it, or with the corrected
spelling `BaustellenInfo digital Roadworks`; a different declaration is a warning (`import.config`).

## Overview

```mermaid
classDiagram
  direction LR
  namespace BaustellenInfo_digital_v2_3 {
    class bRerouting["ReroutingManagement"]
    class bRoute["groupOfLocations (the alternative route)"]
    class bOthers["locations of the other records"]
    class bExtensions["MDM extensions"]
  }
  namespace DATEX_II_v3_7 {
    class vRerouting["ReroutingManagement"]
    class vItinerary["ItineraryByIndexedLocations"]
    class vLocation["locationReference"]
    class vMDM["see MDM Baustellen"]
  }
  bRerouting ..> vRerouting
  bRoute ..> vItinerary : alternativeRoute
  bOthers ..> vLocation : of the rerouting record
  bExtensions ..> vMDM : MDM rules
```

## Differences from MDM Baustellen

| Content | MDM Baustellen 04-00-00 | BaustellenInfo digital 04-03-00 |
|---|---|---|
| Records | plain `OperatorAction`, `MaintenanceWorks`, `ConstructionWorks`, `RoadOrCarriagewayOrLaneManagement`, `SpeedManagement` | plain `OperatorAction`, `MaintenanceWorks` (`roadMaintenanceType` `maintenanceWork` only), `RoadOrCarriagewayOrLaneManagement` (`roadClosed`, `carriagewayClosures`), `ReroutingManagement` (`followLocalDiversion`) |
| `impactExtended/residualHeight` | yes | no |
| `operatorActionExtended/minimumSpeedLimit` | yes | no |
| `roadworksExtended/roadworksIdentifier` | yes | no |
| `forVehiclesWithCharacteristicsOf/vehicleType` | no (vehicle limits only per lane via `laneRestriction`) | `car`, `lorry` |
| Distances along a linear element | from the start or from a referent | from a referent only |
| `ReroutingManagement` | no | yes, located by the alternative route |

The vehicle types `car` and `lorry` keep their names in v3.7. MDM Baustellen has no
`forVehiclesWithCharacteristicsOf`, so a `roadClosed` from an MDM feed always applies to all
vehicles. Everything the two profiles share converts by the [MDM rules](mapping-mdm.md): lane codes,
derived records, speed limits, comments, coordinates and the overall situation. The one exception is
the action plan table ([Abbildung 20](mapping-mdm.md#plain-operatoraction-abbildung-20)):
BaustellenInfo digital does not define the action plan codes, so a plain `OperatorAction` gets its
type only from flag [`operator-action-fallback`](import-flags.md#operator-action-fallback); without
it the record fails (`mdm.action-plan`).

## Alternative routes

In this profile, a `ReroutingManagement` record is located by the alternative route itself: its
`groupOfLocations` holds the lines of the route, as one `Linear` or as a
`NonOrderedLocationGroupByList` of lines. In v3.7 the location of a record is where the measure
applies, and the route is the record's `alternativeRoute`. The importer therefore:

1. moves the location into `alternativeRoute`, as one `ItineraryByIndexedLocations` whose
   locations are the lines of the route, numbered from 1;
2. locates the record by the locations of the situation's other records, without lanes: not the
   derived records and not other rerouting records. Records in the same place count once, as for
   the [overall situation](mapping-mdm.md#overall-situation);
3. reports the move as info (`rerouting.location`).

A `NonOrderedLocationGroupByList` has no order, so the itinerary takes the lines in the order of the
document (info `rerouting.location`). A rerouting record whose situation has no other record with
a location keeps the route as its location (warning `rerouting.location`). Flag
[`keep-rerouting-location`](import-flags.md#keep-rerouting-location) turns the move off, for a
feed that already locates its rerouting records by the closure.

| BaustellenInfo digital | v3.7 | Rule |
|---|---|---|
| `ReroutingManagement/groupOfLocations` | `alternativeRoute` (`ItineraryByIndexedLocations`) | See above. |
| the other records' locations | `ReroutingManagement/locationReference` | See above. |
| `reroutingManagementType`, `signedRerouting`, `reroutingItineraryDescription` | the same | Core rules. |
| `forVehiclesWithCharacteristicsOf/vehicleType` `lorry` | `forVehiclesWithCharacteristicsOf/vehicleType` `lorry` | Copied: the alternative route is for lorries. |
| `commentExtended/commentType2` `routeRecommendation` | — | Dropped (info): v3.7 has no such comment type. |

The overall situation of a situation leaves alternative routes out when it builds its location from
the records.

The RTTI profile keeps an alternative route only with a location method of the profile: the
restriction removes a location of the itinerary that has none, and an itinerary left without
locations (`profile.no-geometry`).

## Coordinates

Feeds of this profile give coordinates in UTM zone 32N, as MDM feeds do, and may name the system in
`srsName` in words of their own, for example `ETRS89 EPSG 25832`. Flag
[`srs-name-aliases`](import-flags.md#srs-name-aliases) reads such a value as the system it means;
flag `source-crs` confirms the projected system:

```json
{
  "profile": "bid-roadworks-04-03-00",
  "flags": {
    "source-crs": "EPSG:25832",
    "srs-name-aliases": {"ETRS89 EPSG 25832": "EPSG:25832"}
  }
}
```

The synthetic example `testdata/v2.3/bid-roadworks.xml` converts with this configuration
(`testdata/v2.3/bid-roadworks.config.json`); `testdata/v2.3/golden` holds the result.
