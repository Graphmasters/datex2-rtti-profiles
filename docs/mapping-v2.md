# Mapping DATEX II v2 to v3.7

Deutsch: [DATEX II v2 auf v3.7 abbilden](mapping-v2_de.md)

This page describes the core rules: they apply to every v2 input, whatever its profile. Profile
`datex2-v2.3` (the vanilla model) runs only these rules. The rules of the MDM roadworks profile
come on top and are described in [Mapping MDM Baustellen 04-00-00](mapping-mdm.md).

## How the conversion works

Most v2 classes and members have a v3.7 counterpart of the same name. The importer copies these
by name, through a generic mapper. Rules handle everything else: a class that becomes another
class, a member that is renamed, moved, derived or dropped. The importer never drops content
silently:

- a member that it drops on purpose is reported (`convert.dropped-member`, as info or warning);
- a member that it neither copies nor handles is an error (`convert.unmapped-member`);
- a value without a v3.7 counterpart is an error (`convert.enum-value`).

The importer converts into the full v3.7 model first. The profile restriction then removes what the
RTTI profile does not allow, and reports it (`profile.*`). The command-line option `-full` and the
Go option `importer.WithFullModel` skip the restriction.

In the diagrams, the classes on the left are v2 and those on the right v3.7. A dashed arrow is a
rule, labelled with what it does.

## DATEX II v2.0, v2.1 and v2.3

The German profiles are based on different versions of DATEX II v2: MDM Baustellen and
BaustellenInfo digital on v2.3, MDM Verkehrsmeldungen on v2.1 and StrategicRouting on v2.0 (see
the [table of the profiles](models-v2.md#profiles-and-their-datex-ii-versions)). A document does not
show which version it follows: every v2 version has the namespace `http://datex2.eu/schema/2/2_0`,
and the root element carries only `modelBaseVersion="2"`. The configured profile therefore decides
how the importer reads a feed.

The importer reads every v2 input with the rules of this page. Between v2.0 and v2.3, the classes
outside the extensions changed only in their definitions, and a test checks that no profile uses a
class or member outside its extensions that v2.3 lacks. What differs lies in the extensions and in
how far a profile can restrict the model:

| Topic | v2.0 and v2.1 | v2.3 | Importer |
|---|---|---|---|
| OpenLR | Each profile brings its own extension: a line in the older shape `openlrExtendedLinear/openlrLineLocationReference`, bearings 0 to 359 degrees (MDM Verkehrsmeldungen, StrategicRouting). | OpenLR is an approved extension: a line has `firstDirection` and `oppositeDirection`, a bearing any value from 0. | Reads both shapes (see [OpenLR](#openlr)). |
| Extension slots | A profile defines and types the slots it fills; the others are generic (`_ExtensionType`). | The slots of the extensions approved with v2.3 are typed: OpenLR, parking and the safety-related messages (SRTI, `situationRecordExtension/situationRecordExtendedApproved`). | Reads both. The importer converts the marker `safetyRelatedMessage`. |
| Restrictions | The schema tool of v2.0 could not leave out literals or narrow cardinalities; the one of v2.1 can. | As in v2.1. | The profile check (`input.*`) reports classes and members outside the profile for every profile, literals and cardinalities only where the schema restricts them. The StrategicRouting schema (v2.0) restricts neither. |
| Bearings | The definitions do not say which direction 0 degrees is. | The definitions of `bearing` and `directionBearing` say that 0 degrees is north (release notes of v2.3, bugfix 155). | Copies the values unchanged, with 0 degrees as north. |

## Publication, situations and records

```mermaid
classDiagram
  direction LR
  namespace DATEX_II_v2 {
    class v2Publication["SituationPublication"]
    class v2Situation["Situation"]
    class v2Record["SituationRecord"]
    class v2OperatorAction["OperatorAction"]
    class v2ManagedCause["ManagedCause"]
    class v2NonManagedCause["NonManagedCause"]
  }
  namespace DATEX_II_v3_7 {
    class v3Publication["SituationPublication"]
    class v3Situation["Situation"]
    class v3Record["SituationRecord"]
    class v3MaintenanceWorks["MaintenanceWorks"]
    class v3Cause["Cause"]
  }
  v2Publication ..> v3Publication : by name
  v2Situation ..> v3Situation : by name, version dropped
  v2Record ..> v3Record : groupOfLocations to locationReference
  v2OperatorAction ..> v3MaintenanceWorks : flag operator-action-fallback
  v2ManagedCause ..> v3Cause : managedCause reference
  v2NonManagedCause ..> v3Cause : by name
```

| v2 | v3.7 | Rule |
|---|---|---|
| `d2LogicalModel/exchange` | — | Not converted: a v3.7 payload has no exchange header. |
| `SituationPublication` `lang`, `publicationTime`, `publicationCreator` | the same | Copied. |
| `lang` of the publication and of each text value | the same | Written in lower case (info `text.language`): the v3.7 JSON schema allows only lower-case language codes, and language codes do not depend on case. |
| `Situation/@version` | — | Dropped (info): a v3.7 situation has no version. |
| `Situation/relatedSituation` | `relatedSituation/objectReference` | v3.7 wraps the reference to the other situation, with its `id` and `version`, in a `SituationReference`. |
| `headerInformation/urgency`, `areaOfInterest` | — | Dropped (info): v3.7 has neither. |
| `headerInformation/confidentiality` `restrictedToAuthoritiesTrafficOperatorsAndPublishers`, `restrictedToAuthoritiesTrafficOperatorsAndVms` | `confidentiality` `_extended`, with the v2 value as the extended value | v3.7 has neither value. `_extended` keeps the v2 value, so the conversion neither widens nor narrows who may use the content (info `convert.enum-value`). |
| `SituationRecord/groupOfLocations` | `locationReference` | Renamed; the location classes are mapped below. |
| `SituationRecord/management/lifeCycleManagement` | — | A record with `end` or `cancel` set to true is left out (`record.ended`). |
| plain `OperatorAction` | a record type | v3.7 has no plain operator action. MDM Baustellen types it by its action plan code, MDM Verkehrsmeldungen as an "other" message ([GenericSituationRecord](mapping-traffic-messages.md#message-types)). Otherwise flag `operator-action-fallback` decides; without it the record fails (`mdm.action-plan`). |
| `Roadworks/roadworksDuration` | `roadworksDurationClassification` | Renamed. |
| `DayWeekMonth` with `applicableWeek` | `InstanceOfDayWithinMonth` with `applicableInstanceOfDayWithinMonth` | v2 counts the weeks of a month from its first day: week 1 is days 1 to 7, week 5 has at most three days. Week n therefore holds the n-th instance of each weekday, so `firstWeekOfMonth` becomes `firstInstance`, and so on. Without `applicableDay` all seven days are written (info `validity.period`), because an instance names a weekday. `CalendarWeekWithinMonth` of v3.7 counts calendar weeks from Monday and does not match. |
| `ManagedCause`, `NonManagedCause` | `Cause` | One v3.7 class. A managed cause keeps its reference to the record. |
| `causeType` `congestion`, `earlierAccident`, `equipmentFailure`, `excessiveHeat`, `frost`, `infrastructureFailure`, `largeNumbersOfVisitors`, `pollutionAlert`, `poorWeather`, `radioactiveLeakAlert`, `securityIncident`, `shearWeightOfTraffic`, `terrorism`, `toxicCloudAlert` | `causeType` `_extended`, with the v2 value as the extended value | v3.7 does not have these values (info `convert.enum-value`). |
| `Impact/originalNumberOfLanes` | `carriageway/originalNumberOfLanes` | Moved to the main carriageway of each road location. |
| `Impact/trafficConstrictionType` | `trafficConstrictionType` of the record | v3.7 has it only on traffic element records (`TrafficElement`, for example `Accident`, `Obstruction`, `AbnormalTraffic`, `Conditions`); the importer copies it there. On other records it is dropped (warning). |
| `situationRecordExtension/situationRecordExtendedApproved/safetyRelatedMessage` | `SituationRecord/safetyRelatedMessage` | Copied: the SRTI extension of v2.3 is a member in v3.7. |
| `grossWeightCharacteristic` | the same, with `typeOfWeight` `actual` | v3.7 requires `typeOfWeight`; the conversion guide gives the value. |
| `forVehiclesWithCharacteristicsOf` without `vehicleType` | the same, with `vehicleType` `anyVehicle` | The RTTI profile requires a vehicle type (info `vehicles.any-type`). Without it the restriction would remove the characteristics, and a closure for vehicles above a weight would read as a closure for all. The same applies to the vehicles of a StrategicRouting route share. |
| `Accident`, `VehicleObstruction`, `GeneralObstruction`, `WeatherRelatedRoadConditions` types | the same, some recoded | See [Recoded types](#recoded-types). |
| `RoadsideServiceDisruption/roadsideServiceDisruptionType` | `ServiceDisruption/serviceDisruptionType` | Renamed. |
| `CarParks` with `carParkStatus` `carParkClosed`, `allCarParksFull`, `carParkFull` or `noMoreParkingSpacesAvailable` | `ServiceDisruption` `noParkingAvailability` | The other car park members are dropped (warning). A record with another status, or without one, is left out (warning `record.car-parks`): v3.7 has no class for it. |
| record types outside the RTTI profile (for example `PublicEvent`) | the same | Converted into the full model; the profile restriction removes them. |

### Recoded types

v3.7 dropped or renamed some types. The importer recodes them as the official guide
[Conversion of DATEX II version 2.3 to DATEX II version 3](https://docs.datex2.eu/user-guide/Conversionv2_v3/)
does. A value that becomes a more general one is an info (`convert.enum-value`).

| v2 | v3.7 |
|---|---|
| `accidentType` `rearCollision`, `sideCollision`, `headOnCollision`, `headOnOrSideCollision`, `multipleVehicleCollision`, `collisionWithAnimal`, `collisionWithPerson` | `accidentType` `collision`, `collisionType` with the same value |
| `accidentType` `collisionWithObstruction` | `accidentType` `collision`, `collisionType` `collisionWithObstacle` |
| `accidentType` `multivehicleAccident` | `multipleVehicleAccident` |
| `accidentType` `accidentInvolvingBicycles`, `accidentInvolvingBuses`, `accidentInvolvingMopeds`, `accidentInvolvingMotorcycles`, `chemicalSpillageAccident`, `earlierAccident`, `fuelSpillageAccident`, `jackknifedArticulatedLorry`, `jackknifedCaravan`, `jackknifedTrailer`, `oilSpillageAccident`, `overturnedHeavyLorry`, `overturnedTrailer`, `overturnedVehicle`, `seriousAccident`, `vehicleOffRoad`, `vehicleSpunAround` | `accident` (info) |
| `vehicleObstructionType` `brokenDownBus`, `brokenDownHeavyLorry` | `brokenDownVehicle` (info) |
| `vehicleObstructionType` `prohibitedVehicleOnTheRoadway` | `prohibitedVehicleOnTheRoad` |
| `vehicleObstructionType` `slowMovingMaintenanceVehicle` | `slowVehicle` (info) |
| `vehicleObstructionType` `trackLayingVehicle` | `trackedVehicle` |
| `vehicleObstructionType` `vehicleStuckUnderBridge` | `vehicleStuck` (info) |
| `vehicleObstructionType` `saltingOrGrittingVehicleInUse`, `snowplough` | `other` (info) |
| `obstructionType` `highSpeedChase`, `houseFire`, `recklessDriver` | `other` (info) |
| `weatherRelatedRoadConditionType` `slipperyRoad` | `slippery` |

A type that several values become is written once. v3.7 takes one collision type: of several, the
first is kept (warning `convert.cardinality`).

### Differences from the conversion guide

The guide converts to v3.6 and covers more publications. For situations the importer differs in
these points:

- ALERT-C is dropped (warning); the guide copies it.
- The version of a `relatedSituation` is kept, since v3.7 has a place for it; the guide drops it.
- `applicableWeek` becomes the instance of a weekday; the guide drops it.
- A `causeType` that v3.7 does not have, for example `congestion` or `poorWeather`, becomes
  `_extended` with the v2 value; the guide copies all cause types and names no replacement.
- The lane `opposingLanes`, which the guide cannot map either, is an error, because leaving it out
  would change which lanes the record affects. With [`on-error`](architecture.md#errors)
  `drop-record` only this record is left out, not the whole document.

## Locations

```mermaid
classDiagram
  direction LR
  namespace DATEX_II_v2 {
    class v2Linear["Linear"]
    class v2Point["Point"]
    class v2Area["Area"]
    class v2Group["NonOrderedLocationGroupByList"]
    class v2Spd["SupplementaryPositionalDescription"]
  }
  namespace DATEX_II_v3_7 {
    class v3Linear["LinearLocation"]
    class v3SingleRoad["SingleRoadLinearLocation"]
    class v3Point["PointLocation"]
    class v3Area["AreaLocation"]
    class v3Group["LocationGroupByList"]
    class v3Spd["SupplementaryPositionalDescription"]
  }
  v2Linear ..> v3Linear : coordinates only
  v2Linear ..> v3SingleRoad : with linearWithinLinearElement
  v2Point ..> v3Point
  v2Area ..> v3Area
  v2Group ..> v3Group
  v2Spd ..> v3Spd : carriageways and lanes
```

| v2 | v3.7 | Rule |
|---|---|---|
| `Linear` | `LinearLocation` | With `linearWithinLinearElement` it becomes `SingleRoadLinearLocation`; the RTTI profile keeps it as `LinearLocation` without the linear referencing. |
| `linearElement/roadName`, `roadNumber` | `supplementaryPositionalDescription/roadInformation` | Copied in addition to the linear referencing, one `roadInformation` per distinct road, unless the location has road information already. A name or a number alone is left out when another linear element gives it together with a number or a name. The RTTI profile removes the linear referencing but keeps the road information, so the road names and numbers stay. |
| `Point`, `Area` | `PointLocation`, `AreaLocation` | |
| `NonOrderedLocationGroupByList` | `LocationGroupByList` | `locationContainedInNonOrderedGroup` becomes `locationContainedInGroup`. |
| `Location/locationForDisplay` | `coordinatesForDisplay` | Renamed. |
| `PointDestination/point`, `AreaDestination/area` | `pointLocation`, `areaLocation` | Renamed. |
| `pointCoordinates` | `pointCoordinates` | Checked: latitude and longitude must be in range. Projected coordinates need flag `point-coordinates-crs` (see [Import flags](import-flags.md)). |
| `alertCLinear`, `alertCPoint`, `alertCArea` | — | Dropped (warning): ALERT-C is not converted. |
| `tpegLinearLocation`, `tpegPointLocation`, `tpegAreaLocation` | — | Dropped (warning): TPEG is not converted. |
| `linearExtension/openlrExtendedLinear`, `pointExtension/openlrExtendedPoint` | `openlrLinear`, `openlrPointLocationReference` | See [OpenLR](#openlr). |
| `areaExtension/openlrExtendedArea` | — | Dropped (warning): OpenLR areas are not converted. |
| `areaExtension/areaExtended/polygonArea` | `AreaLocation/gmlMultiPolygon` | See [Polygons](#polygons). |
| `areaExtension/areaExtended/namedArea` | — | Dropped (warning): named areas are not converted. |
| linear elements given by points with coordinates | `gmlLineString` | See [Line through the points](#line-through-the-points). |
| `supplementaryPositionalDescription/locationDescriptor` | `infrastructureDescriptor`, `positionOnCarriageway` or `geographicDescriptor` | `onTheLeft`, `onTheRight` and `inTheCentre` are the position on the carriageway. The first value that fits each v3.7 member; other values are dropped (warning). |
| `affectedCarriagewayAndLanes` | `carriageway` | One carriageway each. `lane1`…`lane9` become lane numbers, other lane values a lane usage; `allLanesCompleteCarriageway` is the carriageway without lanes. `lengthAffected` moves to the positional description; `footpath` is dropped (info). |

A record whose location has no coordinates (for example only ALERT-C or reference markers) stays in
the full model. The RTTI profile requires a location method of the profile (a GML linestring or
OpenLR line, coordinates or an OpenLR point, a GML multipolygon), so the restriction removes the
record and reports it (`profile.dropped-record`). A feed that writes its lines as a raw coordinate
list into `linearExtension` needs flag
[`linear-extension-pos-list`](import-flags.md#linear-extension-pos-list).
A program that uses the Go module can turn such locations into coordinates with a location resolver
(`importer.WithLocationResolver`); the module itself ships none.

### Line through the points

Linear referencing names a linear element and a section of it (`linearWithinLinearElement`, and in
the traffic messages profile and StrategicRouting further sections in `linearExtension`). When
every linear element of a location is given by points with coordinates (`LinearElementByPoints`,
each point with `pointCoordinates`), the importer also draws the GML line of the v3.7 location,
which the RTTI profile keeps:

1. The line of a linear element runs through its points: the start point, the intermediate points
   in index order, the end point.
2. The section cuts it at its distances from the start of the element
   (`DistanceFromLinearElementStart`), in metres along the line. A section that ends beyond the line
   ends at its last point (info). With `directionRelativeOnLinearSection` `opposite` the piece runs
   backwards.
3. The pieces join in the order of the sections, the one of `linearWithinLinearElement` first. A
   gap of up to 10 m between two pieces is bridged.
4. A linear element whose points all lie in one place adds nothing (info).

The line is written in WGS84 (`srsName` `EPSG:4326`), rounded to 7 decimals (about 1 cm); a vertex
that equals the vertex before it after rounding is dropped (info `coords.repeated-vertex`). Each
line drawn is an info (`location.points-line`). No line is drawn, with a warning, when only some sections have
coordinates on their points, when a section is given by distances from a referent, runs backwards,
or runs from 0 m to 0 m (see flag
[`zero-section-whole-element`](import-flags.md#zero-section-whole-element)), when two pieces are
more than 10 m apart, or when the sections cover no length. A line of the schema, or one read by
flag `linear-extension-pos-list`, wins. Linear elements given by referents alone have no
coordinates: they draw no line and add no finding.

### Polygons

`areaExtension/areaExtended/polygonArea` describes an area by polygons; the traffic messages
profile and StrategicRouting use it. Each polygon becomes a `gmlPolygon` of the area's
`gmlMultiPolygon`, in WGS84:

- the points are taken in index order; a point that repeats the one before it is left out;
- the ring is closed: it ends with its first point, which a polygon that already repeats it does not
  get twice;
- a polygon with fewer than three different points is an error (`coords.invalid`);
- the `sectionName` of a single polygon becomes the `gmlAreaName`; with several polygons the names
  are dropped (info), since a polygon of a v3.7 multipolygon has no name.

### OpenLR

```mermaid
classDiagram
  direction LR
  namespace DATEX_II_v2 {
    class v2Ext["OpenlrExtendedLinear"]
    class v2Ref["OpenlrLineLocationReference"]
    class v2Point["OpenlrPointLocationReference"]
    class v2Along["OpenlrPointAlongLine"]
  }
  namespace DATEX_II_v3_7 {
    class v3Linear["OpenlrLinear"]
    class v3Ref["OpenlrLineLocationReference"]
    class v3Along["OpenlrPointAlongLine"]
    class v3Geo["OpenlrGeoCoordinate"]
  }
  v2Ext ..> v3Linear
  v2Ref ..> v3Ref : firstDirection, oppositeDirection
  v2Point ..> v3Along : the class it holds
  v2Point ..> v3Geo : the class it holds
  v2Along ..> v3Along : offset into openlrOffsets
```

v2 holds OpenLR in the extension slots `linearExtension/openlrExtendedLinear` and
`pointExtension/openlrExtendedPoint`; v3.7 has it in the location itself.

| v2 | v3.7 | Rule |
|---|---|---|
| `openlrExtendedLinear` | `LinearLocation/openlrLinear` | |
| `firstDirection`, `oppositeDirection` | `firstDirection`, `oppositeDirection` | |
| `openlrLineLocationReference` | `firstDirection` | The shape from before v2.3, used by [MDM Verkehrsmeldungen](mapping-traffic-messages.md) and [StrategicRouting](mapping-strategic-routing.md). If the extension has a `firstDirection` too, it is dropped (warning). |
| `directionRelativeOnLinearSection` (MDM Baustellen) | — | `aligned` is dropped silently; any other value is dropped with a warning: an OpenLR reference in v3.7 has no direction relative to the event. |
| `openlrCoordinate` | `openlrCoordinates` | Renamed, in every class that has it. |
| `openlrLowestFRCToNextLRPoint` | `openlrLowestFrcToNextLRPoint` | Renamed. |
| `FRC0` … `FRC7` | `frc0` … `frc7` | Functional road classes are lower case in v3.7. |
| `openlrBearing` | `openlrBearing` | v3.7 and the profiles based on v2.0 and v2.1 allow 0 to 359 degrees, the v2.3 schema any value from 0. 360 is the direction of 0 and becomes 0 (warning `location.openlr`); a larger value is an error. |
| `openlrPointLocationReference` | `PointLocation/openlrPointLocationReference` | v2 holds a container with one of `openlrPointAlongLine`, `openlrGeoCoordinate` and `openlrPoiWithAccessPoint`; v3.7 holds that class itself. If the container holds more than one, the first is kept (warning). |
| `OpenlrBasePointLocation/openlrPositiveOffset` | `openlrOffsets/openlrPositiveOffset` | Moved. |

The RTTI profile allows OpenLR lines and all three OpenLR point classes.

## Several inputs

The importer can combine several inputs into one publication (`importer.ImportAll`, or several
files on the command line). It converts each input on its own and then merges them:

- the publication header comes from the first input, the publication time is the latest of all;
- a different `lang` is a warning and a different `publicationCreator` an info (`merge.publication`);
- situation ids and record ids must be unique across all inputs. A repeated id is an error
  (`ids.duplicate`), unless flag `deduplicate-ids` is set: then the first situation or record wins,
  in the order of the inputs, and later ones with the same id are left out and reported.
