# Comparison with "DATEX II Profil Strategien"

Deutsch: [Vergleich mit dem „DATEX II Profil Strategien“](strategien_de.md)

"DATEX II Profil Strategien" (documentation version 01-00-00) is the German DATEX II v3 profile for
route strategies and alternative routes. It is based on DATEX II 3.4 and the enhanced rerouting of
CEN/TS 16157-8, adds project-specific extensions and develops the MDM strategy model further. The
profile and its schemas are offered on the Mobilithek.

This page compares its schemas with `rtti-situation-v3.7` class by class, and checks every
difference against the whole DATEX II v3.7 model: is a member missing from v3.7, or only not
selected for this profile?

## At a glance

| | DATEX II Profil Strategien | `rtti-situation-v3.7` |
|---|---|---|
| DATEX II version | 3.4 | 3.7 |
| Content | Route strategies and alternative routes, capacity measures, public transport and parking at the end of a route | Roadworks, lane closures, road closures, speed limits, alternative routes, and traffic and safety-related events |
| Record types | `GeneralNetworkManagement` only | `ConstructionWorks`, `MaintenanceWorks`, `RoadOrCarriagewayOrLaneManagement`, `SpeedManagement`, `ReroutingManagement`, `GeneralNetworkManagement`, `GeneralInstructionOrMessageToRoadUsers` and the records of traffic and safety-related events, such as `Accident`, `AbnormalTraffic`, `VehicleObstruction` and `WeatherRelatedRoadConditions` |
| Location methods | Coordinates, GML linestring, OpenLR (lines, points, areas), ALERT-C, linear referencing, named areas, references to predefined locations | Coordinates, GML linestring, GML multipolygon, OpenLR line and point |
| Further data | Travel times and traffic status of a route (namespace `roadTrafficData`) | — |
| Delta deliveries | A second schema set with the Exchange 2020 message container | Payload only |

Both profiles have 37 enumerations in common, with the same values.

## The record

Strategien has one record type: a `GeneralNetworkManagement` with `generalNetworkManagementType`
`other`. Its extension holds the routes. The schema requires a location for the record; the
Strategien document asks for the rough area of the strategy (a city district or a state, usable as
a geofence) or the main route once more. `complianceOption` says whether the measure is mandatory,
recommended or for information.

`rtti-situation-v3.7` allows the same record and the same place for the routes; the importer maps
StrategicRouting 01-00-00 this way ([Mapping StrategicRouting](mapping-strategic-routing.md)). It
also has the records for roadworks, closures, speed limits, the Part 3 alternative routes, and
traffic and safety-related events, which Strategien does not have.

The path to the routes differs. In DATEX II 3.4 the enhanced rerouting is technically an extension,
so `_networkManagementExtension` wraps it in `networkManagementExtendedRerouting`, and the German
additions sit in further extension classes. In v3.7 `_networkManagementExtension` holds
`reroutingManagementEnhanced` directly, and most of the German additions are regular members.

```mermaid
flowchart LR
  subgraph S34["Strategien, DATEX II 3.4"]
    a1["GeneralNetworkManagement"] -- "_networkManagementExtension" --> a2["networkManagementExtendedRerouting"]
    a2 --> a3["ReroutingManagementEnhanced"]
    a3 -- "_reroutingManagementEnhancedExtension" --> a4["ReroutingManagementEnhExt"]
  end
  subgraph S37["rtti-situation-v3.7"]
    b1["NetworkManagement record"] -- "_networkManagementExtension" --> b3["ReroutingManagementEnhanced"]
  end
```

## Alternative routes

The table shows where the content of Strategien goes in v3.7, and whether `rtti-situation-v3.7`
has it.
"Extension" marks a German extension class of DATEX II 3.4.

| Strategien (3.4) | v3.7 | In this profile |
|---|---|---|
| `nameOfReroutingManagement`; extension `typeOfRerouting` | `name`; `type` (same values) | yes |
| `preventiveMeasure` (required) | `preventiveMeasure` (optional) | yes |
| `routingOrigin` (area, point or line), `routingDestination` (area or point) | `routingOrigin`, `routingDestination` as `Location`; new: `routingThrough` | yes |
| `alternativeRoute` (at least one), `originalRoute` | `alternativeRoute` (optional), `originalRoute` | yes |
| Route: `nameOfRoute`, `signedRerouting`, `entry`, `exit`, `roadOrJunctionNumber`, `itinerary` (required), `routeAllocation`; extension `routeClosed` | same (`itinerary` optional) | yes |
| Route: `routeLength`, `travelTimeData`, `trafficStatus` | same | no |
| Route extension: `isPublicTransportRoute`, `priorityIndex`, `troReference`, `capacitiesAvailable`, `trafficConstriction`, `ptRouteSchedule` | same, `capacityAvailable` | no |
| Route extension: `specificRouteDestination` (with parking and public transport schedules) | `specificDestinationFacility` | no |
| `routeCapacityManagementMeasure` with `trafficSignal`; extension `affectedLocation` and further measure types | `capacityManagementMeasure` (`measure` and `action`; most German values are standard values there) with `affectedLocation` and `trafficSignal` | no |
| Allocation: `routeProportion`, `complianceOptionOverride` | same | yes |
| Allocation: `reroutingAdvice` (at most one; extension value `stayOnOriginalRoute`) | `reroutingAdvice` (several, `ReroutingAdviceTypeEnum`, without `stayOnOriginalRoute`) | yes; `stayOnOriginalRoute` only as `_extended` |
| Allocation: `validForVehiclesWithCharacteristics`, `validForVehiclesWithoutCharacteristics` | `BasicAllocation` with a `VehicleCondition` (`negate` for "without") | yes |
| Allocation extension: users, traffic types (each valid or excluded), minimum car occupancy | `UserCondition`, `TrafficTypeCondition`, `OccupantCondition`, combined by `ConditionSet` | no |
| Extension `operatorInformationExchange` (free text between operators), `reroutingItineraryDescription`, route extension `impact` | no equivalent (a route has `routeDelays` and `abnormalTraffic`) | — |

v3.7 also has `capacityManagement` next to `reroutingManagementEnhanced` in
`_networkManagementExtension`: capacity measures without a route. This profile does not select it.

## Situation, record and common members

In both: `Situation/relatedSituation`. The Strategien document uses it to link a strategy to, for
example, a roadworks situation. Also in both: `SituationRecord/urlLink`,
`HeaderInformation/confidentiality`, `Validity/overrunning` and `Period/periodName`.

Only in Strategien. All of them are members of v3.7 that this profile does not select:

- `Situation`: `informationManager`;
- `Cause`: `detailedCauseType`, the long list of cause types; `Impact`: `delays`;
- `SituationRecord`: `nonGeneralPublicComment`; `NetworkManagement`:
  `automaticallyInitiated`, `placesAtWhichApplicable`; `OperatorAction`: `actionOrigin`;
- `HeaderInformation`: `allowedDeliveryChannel`; `Source`: `sourceType`,
  `sourceCountry`, `reliable`;
- `Period`: special days and public holidays.

Only in `rtti-situation-v3.7`: `Situation/situationSummary`, `situationVersionTime` and
`overallSeverity`, `SituationRecord/severity` and `impact` with the lane-level impact, and the
roadworks details.

Stricter in `rtti-situation-v3.7`: every `VehicleCharacteristics` needs a `vehicleType`. This comes
from the RTTI reference profiles for roadworks and closures: a closure says which vehicles it
applies to. Strategien also allows a condition given by load type or weight alone.

## Locations

Strategien allows, in addition to the methods of this profile:

- ALERT-C methods 2 and 4;
- linear referencing (`PointAlongLinearElement`, `LinearWithinLinearElement`, linear elements by
  code, points or linestring) and `SingleRoadLinearLocation`;
- named areas (`NamedArea`, `NutsNamedArea`, `IsoNamedArea`) and OpenLR areas (circle, rectangle,
  grid, polygon, closed line);
- references to predefined locations (`LocationByReference`, `ItineraryByReference`,
  `LocationGroupByReference`) and `ExternalReferencing`;
- the accuracy of coordinates and further positional descriptions (for example
  `positionOnCarriageway`).

Both profiles have `coordinatesForDisplay` and `sequentialRampNumber`.

The Strategien document recommends GML linestrings or OpenLR. This profile leaves the other methods
out, because a service provider cannot use them without the publisher's location tables or road
network ([The profile](profile.md)).

## Rules of the Strategien document

The Strategien document sets rules that its schemas cannot express:

- If there is only one route, it goes in as an alternative route, without an original route.
- Route names follow a scheme of country, region, strategy number and an optional suffix for the
  main route, an alternative route or something else, such as an area to avoid (for example
  `DE-BY-005H`; on motorways the region is the traffic centre or an office of the Autobahn GmbH, for
  example `DE-05056A5`).
- The `nationalIdentifier` of a publisher is `DE-NAP-<organisation>`; the older `DE-MDM-…` stays
  valid.
- Countries are ISO 3166-1 alpha-2 codes in upper case, languages ISO 639-1 codes in lower case.
- Free-text comments are used sparingly.

## Consequences

- **Converting.** `datex2convert` reads DATEX II v2.3 only, not Strategien. A conversion from 3.4
  to v3.7 would mostly rename members and move them out of the extension classes (table above).
  Into `rtti-situation-v3.7` it would lose capacity measures, public transport schedules, specific
  destinations and parking, the user, traffic type and occupancy conditions, travel times, traffic
  status, and the location methods listed above.
- **Extending the profile.** The allocation conditions and the capacity measures are a few classes
  each. Travel times and traffic status need the namespace `roadTrafficData`.
