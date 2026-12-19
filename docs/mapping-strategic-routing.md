# Mapping StrategicRouting 01-00-00

Deutsch: [StrategicRouting 01-00-00 abbilden](mapping-strategic-routing_de.md)

Profile `strategic-routing-01-00-00` is the German profile "StrategicRouting", version 01-00-00,
with the schema `StrategicRouting.xsd` that a data offer on the
[Mobilithek](https://mobilithek.info) publishes (see `schemas/v2/README.md`). The profile is
based on DATEX II v2.0. It describes strategies of alternative routes: for a closure or an event,
the areas where traffic is steered,
the original route and the alternative routes, each with the share of the traffic per set of
vehicles. The importer applies the [core rules](mapping-v2.md), the linear referencing of
[MDM Verkehrsmeldungen](mapping-traffic-messages.md#locations), and on top the rules on this page.
They are behaviour of the profile, not flags. The importer never guesses the profile from the
content; the feed configuration names it.

Before the conversion, the importer checks the input against the profile: members and classes the
profile does not allow, and values outside its enumerations, are warnings (`input.*`). A document
of this profile may declare it on its root element with `extensionName="StrategicRouting"` and
`extensionVersion="01-00-00"`; a different declaration is a warning (`import.config`).

The schema is based on DATEX II v2.0, whose schema tool could not leave out literals or narrow
cardinalities. It therefore restricts neither: the check reports classes and members outside the
profile, but every literal and cardinality of the v2.3 model passes it (see
[DATEX II v2.0, v2.1 and v2.3](mapping-v2.md#datex-ii-v20-v21-and-v23)).

## Overview

```mermaid
classDiagram
  direction LR
  namespace StrategicRouting_v2_0 {
    class sGeneral["GeneralNetworkManagement"]
    class sStrategy["StrategicRouteManagement"]
    class sTrigger["Trigger"]
    class sRoute["Route"]
    class sWeight["WeightingAndVehicleClassification"]
    class sCause["NonManagedCauseExtended"]
    class sSignals["TrafficSignalManagement"]
  }
  namespace DATEX_II_v3_7 {
    class vGeneral["GeneralNetworkManagement"]
    class vEnhanced["ReroutingManagementEnhanced"]
    class vArea["AreaLocation"]
    class vRoute["RouteDescription"]
    class vAllocation["BasicAllocation + VehicleCondition"]
    class vCause["Cause"]
    class vCapacity["CapacityManagement"]
  }
  sGeneral ..> vGeneral : same record type
  sStrategy ..> vEnhanced : _networkManagementExtension
  sTrigger ..> vArea : routingOrigin, routingDestination
  sRoute ..> vRoute : originalRoute, alternativeRoute
  sWeight ..> vAllocation : routeAllocation
  sCause ..> vCause : causeType
  sSignals ..> vCapacity : _networkManagementExtension
```

## Route management

A StrategicRouting record is a `GeneralNetworkManagement` whose extension holds a
`StrategicRouteManagement`. v3.7 has a place for such routes in every network management record:
the enhanced rerouting of DATEX II Part 8, `_networkManagementExtension/reroutingManagementEnhanced`.
The importer keeps the record type and puts the routes there, as the German v3 profile
"DATEX II Profil Strategien" 01-00-00 does. It does not turn the record into a
`ReroutingManagement`: a strategy names no rerouting type, and its routes are not the signed
alternative routes that `ReroutingManagement/alternativeRoute` describes.

| StrategicRouting | v3.7 | Rule |
|---|---|---|
| `generalNetworkManagementExtended` (`StrategicRouteManagement`) | `_networkManagementExtension/reroutingManagementEnhanced` | |
| `nameOfRouteManagement` | `name` | |
| `triggerOrigin/location` | `routingOrigin` | An area with polygons becomes an `AreaLocation` with a GML multipolygon (see [Polygons](mapping-v2.md#polygons)). |
| `triggerDestination/location` | `routingDestination` | As above. |
| `triggerDescription` | — | Dropped (info): a v3.7 routing origin or destination has no description. |
| `route` with `originalRoute` `true` | `originalRoute` | A second original route is an error (`routes.allocation`). |
| any other `route` | `alternativeRoute` | In the order of the document. |
| `route/nameOfRoute` | `nameOfRoute` | |
| `route/itinerary` | `itinerary` | Its locations convert by the core rules; a line is drawn through the points of the linear elements (see [Line through the points](mapping-v2.md#line-through-the-points)). |
| `route/additionalManagement` `capacitiesAvailable` | `capacityAvailable` `true` | |
| `route/additionalManagement` `extendedGreenPeriod` | `capacityManagementMeasure`: `measure` `signalMeasures`, `action` `modifiedGreenPeriod` | One measure per entry. |
| `route/additionalManagement` `synchronisedTrafficSignals` | `capacityManagementMeasure`: `measure` `signalMeasures`, `action` `synchronizedTrafficSignals` | As above. |
| `route/additionalManagement` `openedExtraLane` | `capacityManagementMeasure`: `measure` `capacityIncrease`, `action` `openedExtraLane` | As above. |
| `route/additionalManagement` `other` | `capacityManagementMeasure`: `measure` `other`, no `action` | As above. |
| `route/additionalManagement` with any other type | — | An error (`convert.enum-value`). |
| `route/additionalManagement/additionalManagementReference` | — | Dropped (info): a route description has no reference to the record. |
| `route/travelTimeData` | — | Dropped (warning): not converted. |

The RTTI profile keeps routes and routing areas only with a location method of the profile: the
restriction removes a routing area or a location of an itinerary that has none, and an itinerary
left without locations (`profile.no-geometry`). The profile selects neither `capacityAvailable` nor
`capacityManagementMeasure` of a route: the restriction removes them (warning
`profile.member-not-allowed`); `datex2convert -full` keeps them.

## Traffic signals

A record whose extension holds a `TrafficSignalManagement` (longer green periods or a green wave
along a route) gets a v3.7 `CapacityManagement` with one `CapacityManagementMeasure`. The importer
puts it into `_networkManagementExtension/capacityManagement` of the same record. Both models give
green times in seconds and speeds in km/h.

| StrategicRouting | v3.7 | Rule |
|---|---|---|
| `generalNetworkManagementExtended` (`TrafficSignalManagement`) | `_networkManagementExtension/capacityManagement/capacityManagementMeasure` | `measure` is `signalMeasures`. |
| `trafficSignalManagementType` `extendedGreenPeriod` | `action` `modifiedGreenPeriod` | |
| `trafficSignalManagementType` `synchronizedTrafficSignals`, `other` | `action` with the same value | |
| `trafficSignalManagementType` with any other value | — | An error (`convert.enum-value`). |
| `additionalGreenTime` | `defaultGreenTimeAdjustment` | |
| `recommendedSpeed` | `recommendedSpeed` | |
| `trafficSignal` | `trafficSignal` | Same `index`. |
| `trafficSignal/additionalGreenTimeOverwrite` | `greenTimeAdjustmentOverride` | |
| `trafficSignal/midpointOfJunction` | `notionalMidPoint` | Converts by the core rules. |

The RTTI profile has no capacity management: the restriction removes `capacityManagement` (warning
`profile.member-not-allowed`) and the `_networkManagementExtension` it leaves empty;
`datex2convert -full` keeps both.

## Route shares

Each route gives the share of the traffic it takes for sets of vehicles. Over the routes of one
route management, the shares of a set of vehicles add up to 100 %.

| StrategicRouting | v3.7 | Rule |
|---|---|---|
| `weightingAndVehicleClassification` | `routeAllocation` (`BasicAllocation`) | One each. |
| `weight` | `routeProportion` | In percent; with flag [`route-weight-scale`](import-flags.md#route-weight-scale) `fraction` multiplied by 100. |
| `validForVehiclesWithCharacteristics` | `condition` (`VehicleCondition`) `vehicleCharacteristics` | The vehicles the share is for. |
| `validForVehiclesWithoutCharacteristics` | the same, with `negate` `true` | All vehicles but those. |
| neither | `vehicleCharacteristics/vehicleType` `anyVehicle` | The RTTI profile requires a vehicle type. |
| more than one set of characteristics | — | The share is dropped (warning `routes.allocation`): a v3.7 vehicle condition takes one set. |

The importer checks the sums. Shares belong to the same set of vehicles when they have the same
characteristics and the same negation. A set whose shares do not add up to 100 (within 0.01) is a
warning (`routes.allocation`). Shares that add up to 1 are an error unless flag
`route-weight-scale` is set: they look like fractions, and the flag says so.

## Causes

The profile adds cause types in `nonManagedCauseExtension/nonManagedCauseExtended/causeTypeExtended`.
The importer reads them as the v3.7 cause type:

| `causeTypeExtended` | v3.7 `causeType` |
|---|---|
| `completeClosure` | `roadOrCarriagewayOrLaneManagement` |
| `event` | `publicEvent` |
| `poorEnvironmentConditions` | `poorEnvironment` |
| `roadWorks` | `roadMaintenance` |

Each is an info (`convert.dropped-member`). If the cause has a `causeType` of its own, that one
stays and the extended type is dropped (info).

## Locations

The profile locates by the linear referencing of the traffic messages profile and by areas with
polygons:

- linear elements given by points with coordinates draw the GML line of the location (see
  [Line through the points](mapping-v2.md#line-through-the-points)). Feeds that write every
  section from 0 m to 0 m need flag
  [`zero-section-whole-element`](import-flags.md#zero-section-whole-element);
- an `Area` with `polygonArea` becomes an `AreaLocation` with a GML multipolygon (see
  [Polygons](mapping-v2.md#polygons)).

A feed that writes route weights as fractions and every section from 0 m to 0 m converts with:

```json
{
  "profile": "strategic-routing-01-00-00",
  "flags": {
    "route-weight-scale": "fraction",
    "zero-section-whole-element": true
  }
}
```

The synthetic example `testdata/v2/strategic-routing.xml` converts with this configuration
(`testdata/v2/strategic-routing.config.json`); `testdata/v2/golden` holds the result.
