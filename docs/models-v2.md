# DATEX II v2 model

Deutsch: [DATEX-II-v2-Modell](models-v2_de.md)

These diagrams show the DATEX II v2 classes that the importer reads, and the typed extensions of
the German profiles MDM Baustellen 04-00-00 (roadworks), MDM Verkehrsmeldungen 01-00-00 (traffic
messages) and StrategicRouting 01-00-00. The typed extensions of BaustellenInfo digital 04-03-00
are a subset of those of MDM Baustellen, so the MDM views show them too. `schemas/internal/gen` generates
them from the
schemas in `schemas/v2`, the same input it uses for the Go package `datex2v2`. A test fails when
a diagram is out of date.

`datex2v2` is a union of the vanilla v2.3 model and the typed extensions of the profiles. It only
decodes: nothing in the module writes v2. Where the vanilla model and a profile give a member
different cardinalities, the union takes the looser one. The package `datex2v2/profile` then checks
a document against the profile it is configured with (see [Architecture](architecture.md)).

## Profiles and their DATEX II versions

The vanilla model and the German profiles build on different versions of DATEX II v2. The table
compares each schema with the vanilla v2.3 schema; `schemas/internal/gen` generates it from `schemas/v2`.
"Classes" counts the classes of a schema, "of them not in v2.3" those that the v2.3 schema lacks.
A test checks that the profiles differ from the v2.3 schema only in their extensions: every class
and member that a document reaches outside the extension slots is in v2.3, with the same or a
narrower cardinality and the same or fewer literals. The v2.3 model can therefore read all of them.
What differs between the versions is described under
[DATEX II v2.0, v2.1 and v2.3](mapping-v2.md#datex-ii-v20-v21-and-v23).

<!-- BEGIN GENERATED table profiles -->
| Profile | Schema | DATEX II base | Classes | of them not in v2.3 | Enumerations with fewer literals than v2.3 | Members with a narrower cardinality than v2.3 |
|---|---|---|---:|---:|---:|---:|
| DATEX II v2.3 (`datex2-v2.3`) | `DATEXIISchema_2_2_3_with_definitions.xsd` | 2.3 | 379 | 0 | 0 | 0 |
| MDM Baustellen 04-00-00 (`mdm-baustellen-04-00-00`) | `MDM_Datenmodell_Baustellen_04-00-00.xsd` | 2.3 | 93 | 9 | 15 | 4 |
| MDM Verkehrsmeldungen 01-00-00 (`mdm-verkehrsmeldungen-01-00-00`) | `MDM-Profile_TrafficMessages.xsd` | 2.1 | 108 | 6 | 12 | 4 |
| BaustellenInfo digital 04-03-00 (`bid-roadworks-04-03-00`) | `BaustellenInfoDigitalRoadworksProfile_04-03-00.xsd` | 2.3 | 77 | 9 | 16 | 5 |
| StrategicRouting 01-00-00 (`strategic-routing-01-00-00`) | `StrategicRouting.xsd` | 2.0 | 133 | 15 | 0 | 0 |
<!-- END GENERATED table profiles -->

The notation is the one of the [DATEX II v3.7 model](models-v3.7.md). Differences from v3.7:

- v2 has one namespace, so class names have no prefix.
- A class extends the model through a member `<class>Extension` of type `_<Class>ExtensionType`.
  The profile puts its typed class there, for example `impactExtension/impactExtended`. The
  diagrams show the slot type without the leading underscore, as `ImpactExtensionType`.
- Extension slots are drawn only in the views where a profile fills them.

## Situation records

A `SituationPublication` holds situations, each with one or more situation records. In v2
`OperatorAction` is a concrete class: a record can be a plain operator action without a more
specific type. In v3.7 it is abstract, so the importer has to choose a record type (see
[MDM mapping](mapping-mdm.md#plain-operatoraction-abbildung-20)).

<!-- BEGIN GENERATED view situation-records -->
```mermaid
classDiagram
  direction LR
  class SituationPublication
  class Situation {
    +@id : string [1]
    +@version : string [1]
    +overallSeverity : SeverityEnum [0..1]
    +relatedSituation : SituationVersionedReference [0..*]
    +situationVersionTime : DateTime [0..1]
    +headerInformation : HeaderInformation [1]
  }
  class SituationRecord {
    <<abstract>>
    +@id : string [1]
    +@version : string [1]
    +situationRecordCreationReference : String [0..1]
    +situationRecordCreationTime : DateTime [1]
    +situationRecordObservationTime : DateTime [0..1]
    +situationRecordVersionTime : DateTime [1]
    +situationRecordFirstSupplierVersionTime : DateTime [0..1]
    +confidentialityOverride : ConfidentialityValueEnum [0..1]
    +probabilityOfOccurrence : ProbabilityOfOccurrenceEnum [1]
    +severity : SeverityEnum [0..1]
    +source : Source [0..1]
    +validity : Validity [1]
    +impact : Impact [0..1]
    +cause : Cause [0..1]
    +generalPublicComment : Comment [0..*]
    +nonGeneralPublicComment : Comment [0..*]
    +urlLink : UrlLink [0..*]
    +groupOfLocations : GroupOfLocations [1]
    +management : Management [0..1]
  }
  class OperatorAction {
    +actionOrigin : OperatorActionOriginEnum [0..1]
    +actionPlanIdentifier : String [0..1]
    +operatorActionStatus : OperatorActionStatusEnum [0..1]
  }
  class Roadworks {
    <<abstract>>
    +roadworksDuration : RoadworksDurationEnum [0..1]
    +roadworksScale : RoadworksScaleEnum [0..1]
    +underTraffic : Boolean [0..1]
    +urgentRoadworks : Boolean [0..1]
    +mobility : Mobility [0..1]
    +subjects : Subjects [0..1]
    +maintenanceVehicles : MaintenanceVehicles [0..1]
  }
  class MaintenanceWorks {
    +roadMaintenanceType : RoadMaintenanceTypeEnum [1..*]
  }
  class ConstructionWorks {
    +constructionWorkType : ConstructionWorkTypeEnum [0..1]
  }
  class NetworkManagement {
    <<abstract>>
    +complianceOption : ComplianceOptionEnum [1]
    +applicableForTrafficDirection : DirectionEnum [0..*]
    +applicableForTrafficType : TrafficTypeEnum [0..*]
    +placesAtWhichApplicable : PlacesEnum [0..*]
    +automaticallyInitiated : Boolean [0..1]
    +forVehiclesWithCharacteristicsOf : VehicleCharacteristics [0..*]
  }
  class RoadOrCarriagewayOrLaneManagement {
    +roadOrCarriagewayOrLaneManagementType : RoadOrCarriagewayOrLaneManagementTypeEnum [1]
    +minimumCarOccupancy : NonNegativeInteger [0..1]
  }
  class SpeedManagement {
    +speedManagementType : SpeedManagementTypeEnum [0..1]
    +temporarySpeedLimit : KilometresPerHour [0..1]
  }
  class ReroutingManagement {
    +reroutingManagementType : ReroutingManagementTypeEnum [1..*]
    +reroutingItineraryDescription : MultilingualString [0..1]
    +signedRerouting : Boolean [0..1]
    +entry : String [0..1]
    +exit : String [0..1]
    +roadOrJunctionNumber : String [0..1]
    +alternativeRoute : Itinerary [0..*]
  }
  NetworkManagement <|-- ReroutingManagement
  NetworkManagement <|-- RoadOrCarriagewayOrLaneManagement
  NetworkManagement <|-- SpeedManagement
  OperatorAction <|-- NetworkManagement
  OperatorAction <|-- Roadworks
  Roadworks <|-- ConstructionWorks
  Roadworks <|-- MaintenanceWorks
  Situation --> "1..*" SituationRecord : situationRecord
  SituationPublication --> "0..*" Situation : situation
  SituationRecord <|-- OperatorAction
```
<!-- END GENERATED view situation-records -->

## Record details

Causes, impact, comments and the life cycle of a record. v2 has two cause classes,
`ManagedCause` (a reference to another record) and `NonManagedCause`; v3.7 has one `Cause`.

<!-- BEGIN GENERATED view record-details -->
```mermaid
classDiagram
  direction LR
  class SituationRecord {
    <<abstract>>
    +@id : string [1]
    +@version : string [1]
    +situationRecordCreationReference : String [0..1]
    +situationRecordCreationTime : DateTime [1]
    +situationRecordObservationTime : DateTime [0..1]
    +situationRecordVersionTime : DateTime [1]
    +situationRecordFirstSupplierVersionTime : DateTime [0..1]
    +confidentialityOverride : ConfidentialityValueEnum [0..1]
    +probabilityOfOccurrence : ProbabilityOfOccurrenceEnum [1]
    +severity : SeverityEnum [0..1]
    +source : Source [0..1]
    +validity : Validity [1]
    +urlLink : UrlLink [0..*]
    +groupOfLocations : GroupOfLocations [1]
  }
  class Cause {
    <<abstract>>
  }
  class ManagedCause {
    +managedCause : SituationRecordVersionedReference [0..1]
  }
  class NonManagedCause {
    +causeDescription : MultilingualString [0..1]
    +causeType : CauseTypeEnum [0..1]
  }
  class Impact {
    +capacityRemaining : Percentage [0..1]
    +numberOfLanesRestricted : NonNegativeInteger [0..1]
    +numberOfOperationalLanes : NonNegativeInteger [0..1]
    +originalNumberOfLanes : NonNegativeInteger [0..1]
    +residualRoadWidth : MetresAsFloat [0..1]
    +trafficConstrictionType : TrafficConstrictionTypeEnum [0..1]
    +delays : Delays [0..1]
  }
  class Comment {
    +comment : MultilingualString [1]
    +commentDateTime : DateTime [0..1]
    +commentType : CommentTypeEnum [0..1]
  }
  class Management {
    +filterExitManagement : FilterExitManagement [0..1]
  }
  class LifeCycleManagement {
    +cancel : Boolean [0..1]
    +end : Boolean [0..1]
  }
  class HeaderInformation {
    +areaOfInterest : AreaOfInterestEnum [0..1]
    +confidentiality : ConfidentialityValueEnum [1]
    +informationStatus : InformationStatusEnum [1]
    +urgency : UrgencyEnum [0..1]
  }
  Cause <|-- ManagedCause
  Cause <|-- NonManagedCause
  Management --> "0..1" LifeCycleManagement : lifeCycleManagement
  SituationRecord --> "0..*" Comment : generalPublicComment
  SituationRecord --> "0..*" Comment : nonGeneralPublicComment
  SituationRecord --> "0..1" Cause : cause
  SituationRecord --> "0..1" Impact : impact
  SituationRecord --> "0..1" Management : management
```
<!-- END GENERATED view record-details -->

## Location referencing

A record's location is a `groupOfLocations`. `Linear`, `Point` and `Area` can carry coordinates,
ALERT-C, TPEG and linear referencing at the same time. The vanilla model has no linestring; the
MDM profile adds a GML linestring in an extension (see below).

<!-- BEGIN GENERATED view location-referencing -->
```mermaid
classDiagram
  direction TB
  class GroupOfLocations {
    <<abstract>>
  }
  class Location {
    <<abstract>>
    +externalReferencing : ExternalReferencing [0..*]
  }
  class NetworkLocation {
    <<abstract>>
    +destination : Destination [0..1]
  }
  class Linear {
    +tpegLinearLocation : TpegLinearLocation [0..1]
    +alertCLinear : AlertCLinear [0..1]
    +linearWithinLinearElement : LinearWithinLinearElement [0..1]
  }
  class Point {
    +tpegPointLocation : TpegPointLocation [0..1]
    +alertCPoint : AlertCPoint [0..1]
    +pointAlongLinearElement : PointAlongLinearElement [0..1]
  }
  class Area {
    +alertCArea : AlertCArea [0..1]
    +tpegAreaLocation : TpegAreaLocation [0..1]
  }
  class NonOrderedLocations {
    <<abstract>>
  }
  class NonOrderedLocationGroupByList
  class PointByCoordinates {
    +bearing : NonNegativeInteger [0..1]
  }
  class PointCoordinates {
    +latitude : Float [1]
    +longitude : Float [1]
  }
  class SupplementaryPositionalDescription {
    +@locationPrecision : MetresAsNonNegativeInteger [0..1]
    +locationDescriptor : LocationDescriptorEnum [0..*]
    +sequentialRampNumber : NonNegativeInteger [0..1]
  }
  class AffectedCarriagewayAndLanes {
    +carriageway : CarriagewayEnum [1]
    +lane : LaneEnum [0..*]
    +footpath : Boolean [0..1]
    +lengthAffected : MetresAsFloat [0..1]
  }
  GroupOfLocations <|-- Location
  GroupOfLocations <|-- NonOrderedLocations
  Location --> "0..1" PointCoordinates : locationForDisplay
  Location <|-- Area
  Location <|-- NetworkLocation
  NetworkLocation --> "0..1" SupplementaryPositionalDescription : supplementaryPositionalDescription
  NetworkLocation <|-- Linear
  NetworkLocation <|-- Point
  NonOrderedLocationGroupByList --> "2..*" Location : locationContainedInGroup
  NonOrderedLocations <|-- NonOrderedLocationGroupByList
  Point --> "0..1" PointByCoordinates : pointByCoordinates
  PointByCoordinates --> "1" PointCoordinates : pointCoordinates
  SupplementaryPositionalDescription --> "0..*" AffectedCarriagewayAndLanes : affectedCarriagewayAndLanes
```
<!-- END GENERATED view location-referencing -->

## MDM: impact, operator actions, roadworks, comments

The MDM profile adds the lane code `laneStatusCoded`, the residual height, weight limits per lane,
the speed limit of the works, a roadworks identifier, the RSA plan and a second comment type.

<!-- BEGIN GENERATED view mdm-impact-and-actions -->
```mermaid
classDiagram
  direction LR
  class Impact {
    +capacityRemaining : Percentage [0..1]
    +numberOfLanesRestricted : NonNegativeInteger [0..1]
    +numberOfOperationalLanes : NonNegativeInteger [0..1]
    +originalNumberOfLanes : NonNegativeInteger [0..1]
    +residualRoadWidth : MetresAsFloat [0..1]
    +trafficConstrictionType : TrafficConstrictionTypeEnum [0..1]
    +delays : Delays [0..1]
  }
  class ImpactExtensionType
  class ImpactExtended {
    +lanesRestricted : Boolean [0..1]
    +closedLanes : LaneEnum [0..*]
    +hardShoulderStatus : HardShoulderStatusEnum [0..1]
    +laneStatusCoded : String [1]
    +residualHeight : MetresAsFloat [0..1]
  }
  class LaneRestriction {
    +lane : LaneEnum [1]
    +maxVehicleWeight : Tonnes [0..1]
    +minLaneWidth : MetresAsFloat [0..1]
  }
  class OperatorAction {
    +actionOrigin : OperatorActionOriginEnum [0..1]
    +actionPlanIdentifier : String [0..1]
    +operatorActionStatus : OperatorActionStatusEnum [0..1]
  }
  class OperatorActionExtensionType
  class OperatorActionExtended {
    +mainSpeedLimit : KilometresPerHour [1]
    +minimumSpeedLimit : KilometresPerHour [0..1]
  }
  class Roadworks {
    <<abstract>>
    +roadworksDuration : RoadworksDurationEnum [0..1]
    +roadworksScale : RoadworksScaleEnum [0..1]
    +underTraffic : Boolean [0..1]
    +urgentRoadworks : Boolean [0..1]
    +mobility : Mobility [0..1]
    +subjects : Subjects [0..1]
    +maintenanceVehicles : MaintenanceVehicles [0..1]
  }
  class RoadworksExtensionType
  class RoadworksExtended {
    +roadworksIdentifier : String [0..1]
    +roadworksLayout : String [0..1]
  }
  class Comment {
    +comment : MultilingualString [1]
    +commentDateTime : DateTime [0..1]
    +commentType : CommentTypeEnum [0..1]
  }
  class CommentExtensionType
  class CommentExtended {
    +commentType2 : CommentType2Enum [1]
  }
  Comment --> "0..1" CommentExtensionType : commentExtension
  CommentExtensionType --> "0..1" CommentExtended : commentExtended
  Impact --> "0..1" ImpactExtensionType : impactExtension
  ImpactExtended --> "0..*" LaneRestriction : laneRestriction
  ImpactExtensionType --> "0..1" ImpactExtended : impactExtended
  OperatorAction --> "0..1" OperatorActionExtensionType : operatorActionExtension
  OperatorAction <|-- Roadworks
  OperatorActionExtensionType --> "0..1" OperatorActionExtended : operatorActionExtended
  Roadworks --> "0..1" RoadworksExtensionType : roadworksExtension
  RoadworksExtensionType --> "0..1" RoadworksExtended : roadworksExtended
```
<!-- END GENERATED view mdm-impact-and-actions -->

## MDM: linear locations and overall situation

The MDM profile adds a GML linestring with road information to `Linear`, and an overall situation
to `Situation`: one record that describes the whole roadworks, next to the records of its phases.

<!-- BEGIN GENERATED view mdm-locations-and-summary -->
```mermaid
classDiagram
  direction TB
  class Situation {
    +@id : string [1]
    +@version : string [1]
    +overallSeverity : SeverityEnum [0..1]
    +relatedSituation : SituationVersionedReference [0..*]
    +situationVersionTime : DateTime [0..1]
    +headerInformation : HeaderInformation [1]
  }
  class SituationExtensionType
  class SituationExtended {
    +tmcEvent : TMCEvent [0..1]
  }
  class SituationRecord {
    <<abstract>>
    +@id : string [1]
    +@version : string [1]
    +situationRecordCreationReference : String [0..1]
    +situationRecordCreationTime : DateTime [1]
    +situationRecordObservationTime : DateTime [0..1]
    +situationRecordVersionTime : DateTime [1]
    +situationRecordFirstSupplierVersionTime : DateTime [0..1]
    +confidentialityOverride : ConfidentialityValueEnum [0..1]
    +probabilityOfOccurrence : ProbabilityOfOccurrenceEnum [1]
    +severity : SeverityEnum [0..1]
    +source : Source [0..1]
    +validity : Validity [1]
    +impact : Impact [0..1]
    +cause : Cause [0..1]
    +generalPublicComment : Comment [0..*]
    +nonGeneralPublicComment : Comment [0..*]
    +urlLink : UrlLink [0..*]
    +groupOfLocations : GroupOfLocations [1]
    +management : Management [0..1]
  }
  class Linear {
    +tpegLinearLocation : TpegLinearLocation [0..1]
    +alertCLinear : AlertCLinear [0..1]
    +linearWithinLinearElement : LinearWithinLinearElement [0..1]
  }
  class LinearExtensionType {
    +extendedLinear : ExtendedLinear [0..1]
    +openlrExtendedLinear : OpenlrExtendedLinear [0..1]
  }
  class LinearExtended
  class GmlLineString {
    +srsName : String [0..1]
    +posList : GmlPosList [1]
  }
  class RoadInformation {
    +directionRelativeOnLinearSection : LinearReferencingDirectionEnum [0..1]
    +roadDirection : MultilingualString [0..1]
    +roadNumber : String [0..1]
  }
  GmlLineString --> "0..1" RoadInformation : roadInformation
  Linear --> "0..1" LinearExtensionType : linearExtension
  LinearExtended --> "0..1" GmlLineString : gmlLineString
  LinearExtensionType --> "0..1" LinearExtended : linearExtended
  Situation --> "0..1" SituationExtensionType : situationExtension
  Situation --> "1..*" SituationRecord : situationRecord
  SituationExtended --> "0..1" SituationRecord : overallSituation
  SituationExtensionType --> "0..1" SituationExtended : situationExtended
```
<!-- END GENERATED view mdm-locations-and-summary -->

## OpenLR

v2 places OpenLR in the extension slots of `Linear` and `Point`. A line comes in two shapes:
`firstDirection` and `oppositeDirection`, as in v3.7, or the older `openlrLineLocationReference`,
which the traffic messages profile uses. The MDM roadworks profile adds
`directionRelativeOnLinearSection`. See [Mapping v2 to v3.7](mapping-v2.md#openlr) for the
conversion.

<!-- BEGIN GENERATED view openlr -->
```mermaid
classDiagram
  direction TB
  class Linear {
    +tpegLinearLocation : TpegLinearLocation [0..1]
    +alertCLinear : AlertCLinear [0..1]
    +linearWithinLinearElement : LinearWithinLinearElement [0..1]
  }
  class LinearExtensionType {
    +extendedLinear : ExtendedLinear [0..1]
    +linearExtended : LinearExtended [0..1]
  }
  class OpenlrExtendedLinear {
    +directionRelativeOnLinearSection : LinearReferencingDirectionEnum [0..1]
  }
  class OpenlrLineLocationReference
  class OpenlrLocationReferencePoint
  class OpenlrLastLocationReferencePoint
  class OpenlrBaseLocationReferencePoint {
    <<abstract>>
    +openlrCoordinate : PointCoordinates [1]
  }
  class OpenlrLineAttributes {
    +openlrFunctionalRoadClass : OpenlrFunctionalRoadClassEnum [1]
    +openlrFormOfWay : OpenlrFormOfWayEnum [1]
    +openlrBearing : AngleInDegrees [1]
  }
  class OpenlrPathAttributes {
    +openlrLowestFRCToNextLRPoint : OpenlrFunctionalRoadClassEnum [1]
    +openlrDistanceToNextLRPoint : NonNegativeInteger [1]
  }
  class OpenlrOffsets {
    +openlrPositiveOffset : MetresAsNonNegativeInteger [0..1]
    +openlrNegativeOffset : MetresAsNonNegativeInteger [0..1]
  }
  class Point {
    +tpegPointLocation : TpegPointLocation [0..1]
    +alertCPoint : AlertCPoint [0..1]
    +pointAlongLinearElement : PointAlongLinearElement [0..1]
    +pointByCoordinates : PointByCoordinates [0..1]
  }
  class PointExtensionType {
    +pointExtended : PointExtended [0..1]
    +extendedPoint : ExtendedPoint [0..1]
  }
  class OpenlrExtendedPoint
  class OpenlrPointLocationReference {
    +openlrPoiWithAccessPoint : OpenlrPoiWithAccessPoint [0..1]
  }
  class OpenlrPointAlongLine
  class OpenlrBasePointLocation {
    <<abstract>>
    +openlrSideOfRoad : OpenlrSideOfRoadEnum [1]
    +openlrOrientation : OpenlrOrientationEnum [1]
    +openlrPositiveOffset : MetresAsNonNegativeInteger [0..1]
  }
  class OpenlrGeoCoordinate {
    +openlrCoordinate : PointCoordinates [1]
  }
  Linear --> "0..1" LinearExtensionType : linearExtension
  LinearExtensionType --> "0..1" OpenlrExtendedLinear : openlrExtendedLinear
  OpenlrBaseLocationReferencePoint --> "1" OpenlrLineAttributes : openlrLineAttributes
  OpenlrBaseLocationReferencePoint <|-- OpenlrLastLocationReferencePoint
  OpenlrBaseLocationReferencePoint <|-- OpenlrLocationReferencePoint
  OpenlrBasePointLocation --> "1" OpenlrLastLocationReferencePoint : openlrLastLocationReferencePoint
  OpenlrBasePointLocation --> "1" OpenlrLocationReferencePoint : openlrLocationReferencePoint
  OpenlrBasePointLocation <|-- OpenlrPointAlongLine
  OpenlrExtendedLinear --> "0..1" OpenlrLineLocationReference : firstDirection
  OpenlrExtendedLinear --> "0..1" OpenlrLineLocationReference : openlrLineLocationReference
  OpenlrExtendedLinear --> "0..1" OpenlrLineLocationReference : oppositeDirection
  OpenlrExtendedPoint --> "1" OpenlrPointLocationReference : openlrPointLocationReference
  OpenlrLineLocationReference --> "0..1" OpenlrOffsets : openlrOffsets
  OpenlrLineLocationReference --> "1" OpenlrLastLocationReferencePoint : openlrLastLocationReferencePoint
  OpenlrLineLocationReference --> "1..*" OpenlrLocationReferencePoint : openlrLocationReferencePoint
  OpenlrLocationReferencePoint --> "1" OpenlrPathAttributes : openlrPathAttributes
  OpenlrPointLocationReference --> "0..1" OpenlrGeoCoordinate : openlrGeoCoordinate
  OpenlrPointLocationReference --> "0..1" OpenlrPointAlongLine : openlrPointAlongLine
  Point --> "0..1" PointExtensionType : pointExtension
  PointExtensionType --> "0..1" OpenlrExtendedPoint : openlrExtendedPoint
```
<!-- END GENERATED view openlr -->

## MDM Verkehrsmeldungen: extensions

The traffic messages profile adds ISO 19148 linear referencing to `Linear` and `Point`, beside the
member the vanilla model already has, and a TMC event to `Situation`. The schema spells
`AdditonalLinearWithinLinearElement` and `AdditonalPointAlongLinearElement` without the second
"i", see the [known issue](mapping-traffic-messages.md#known-issue-spelling-in-the-schema).

<!-- BEGIN GENERATED view traffic-messages-extensions -->
```mermaid
classDiagram
  direction LR
  class Situation {
    +@id : string [1]
    +@version : string [1]
    +overallSeverity : SeverityEnum [0..1]
    +relatedSituation : SituationVersionedReference [0..*]
    +situationVersionTime : DateTime [0..1]
    +headerInformation : HeaderInformation [1]
    +situationRecord : SituationRecord [1..*]
  }
  class SituationExtensionType
  class SituationExtended {
    +overallSituation : SituationRecord [0..1]
  }
  class TMCEvent {
    +eventCode : NonNegativeInteger [1..*]
    +supplementaryCode : NonNegativeInteger [0..*]
  }
  class Linear {
    +tpegLinearLocation : TpegLinearLocation [0..1]
    +alertCLinear : AlertCLinear [0..1]
  }
  class LinearExtensionType {
    +openlrExtendedLinear : OpenlrExtendedLinear [0..1]
    +linearExtended : LinearExtended [0..1]
  }
  class ExtendedLinear
  class AdditonalLinearWithinLinearElement {
    +methodName : String [1]
    +methodReference : String [0..1]
  }
  class LinearWithinLinearElement {
    +administrativeAreaOfLinearSection : MultilingualString [0..1]
    +directionBoundOnLinearSection : DirectionEnum [0..1]
    +directionRelativeOnLinearSection : LinearReferencingDirectionEnum [0..1]
    +heightGradeOfLinearSection : HeightGradeEnum [0..1]
    +linearElement : LinearElement [1]
    +fromPoint : DistanceAlongLinearElement [1]
    +toPoint : DistanceAlongLinearElement [1]
  }
  class Point {
    +tpegPointLocation : TpegPointLocation [0..1]
    +alertCPoint : AlertCPoint [0..1]
    +pointByCoordinates : PointByCoordinates [0..1]
  }
  class PointExtensionType {
    +openlrExtendedPoint : OpenlrExtendedPoint [0..1]
    +pointExtended : PointExtended [0..1]
  }
  class ExtendedPoint
  class AdditonalPointAlongLinearElement {
    +methodName : String [1]
    +methodReference : String [0..1]
  }
  class PointAlongLinearElement {
    +administrativeAreaOfPoint : MultilingualString [0..1]
    +directionBoundAtPoint : DirectionEnum [0..1]
    +directionRelativeAtPoint : LinearReferencingDirectionEnum [0..1]
    +heightGradeOfPoint : HeightGradeEnum [0..1]
    +linearElement : LinearElement [1]
    +distanceAlongLinearElement : DistanceAlongLinearElement [1]
  }
  AdditonalLinearWithinLinearElement --> "1" LinearWithinLinearElement : linearWithinLinearElement
  AdditonalPointAlongLinearElement --> "1" PointAlongLinearElement : pointAlongLinearElement
  ExtendedLinear --> "0..*" AdditonalLinearWithinLinearElement : additonalLinearWithinLinearElement
  ExtendedPoint --> "0..*" AdditonalPointAlongLinearElement : additonalPointAlongLinearElement
  Linear --> "0..1" LinearExtensionType : linearExtension
  Linear --> "0..1" LinearWithinLinearElement : linearWithinLinearElement
  LinearExtensionType --> "0..1" ExtendedLinear : extendedLinear
  Point --> "0..1" PointAlongLinearElement : pointAlongLinearElement
  Point --> "0..1" PointExtensionType : pointExtension
  PointExtensionType --> "0..1" ExtendedPoint : extendedPoint
  Situation --> "0..1" SituationExtensionType : situationExtension
  SituationExtended --> "0..1" TMCEvent : tmcEvent
  SituationExtensionType --> "0..1" SituationExtended : situationExtended
```
<!-- END GENERATED view traffic-messages-extensions -->

## Areas and polygons

The vanilla model already describes an area by polygons in `areaExtension/areaExtended`; the
traffic messages profile and StrategicRouting use them for the area of a record and for trigger
areas. Each polygon lists its points by index.

<!-- BEGIN GENERATED view areas-and-polygons -->
```mermaid
classDiagram
  direction LR
  class Area {
    +alertCArea : AlertCArea [0..1]
    +tpegAreaLocation : TpegAreaLocation [0..1]
  }
  class AreaExtensionType {
    +openlrExtendedArea : OpenlrExtendedArea [0..1]
  }
  class AreaExtended {
    +namedArea : NamedArea [0..1]
  }
  class PolygonArea {
    +sectionName : MultilingualString [0..1]
  }
  class PolygonAreaIndexPointCoordinates {
    +@index : int [1]
  }
  class PointCoordinates {
    +latitude : Float [1]
    +longitude : Float [1]
  }
  Area --> "0..1" AreaExtensionType : areaExtension
  AreaExtended --> "0..*" PolygonArea : polygonArea
  AreaExtensionType --> "0..1" AreaExtended : areaExtended
  PolygonArea --> "0..*" PolygonAreaIndexPointCoordinates : pointCoordinates
  PolygonAreaIndexPointCoordinates --> "1" PointCoordinates : pointCoordinates
```
<!-- END GENERATED view areas-and-polygons -->

## StrategicRouting: extensions

StrategicRouting puts a `StrategicRouteManagement` into the extension of a
`GeneralNetworkManagement` record: trigger areas, an original route and alternative routes, each
with shares per set of vehicles. The other class it allows there, `TrafficSignalManagement`, becomes
a v3.7 capacity management (see [Traffic signals](mapping-strategic-routing.md#traffic-signals)).
`NonManagedCause` gets further cause types. The profile's linear referencing is that of the traffic
messages profile.

<!-- BEGIN GENERATED view strategic-routing-extensions -->
```mermaid
classDiagram
  direction TB
  class GeneralNetworkManagement {
    +generalNetworkManagementType : GeneralNetworkManagementTypeEnum [1]
    +trafficManuallyDirectedBy : PersonCategoryEnum [0..1]
  }
  class GeneralNetworkManagementExtensionType
  class GeneralNetworkManagementExtended
  class StrategicRouteManagement {
    +nameOfRouteManagement : MultilingualString [0..1]
  }
  class TrafficSignalManagement {
    +additionalGreenTime : Seconds [0..1]
    +recommendedSpeed : KilometresPerHour [0..1]
    +trafficSignalManagementType : TrafficSignalManagementTypeEnum [1]
    +trafficSignal : TrafficSignalManagementIndexTrafficSignal [0..*]
  }
  class Trigger {
    +triggerDescription : String [0..1]
    +location : Location [1]
  }
  class Route {
    +nameOfRoute : MultilingualString [0..1]
    +originalRoute : Boolean [0..1]
    +itinerary : Itinerary [1]
    +travelTimeData : TravelTimeData [0..*]
  }
  class RouteIndexWeightingAndVehicleClassification {
    +@index : int [1]
  }
  class WeightingAndVehicleClassification {
    +weight : Percentage [1]
    +validForVehiclesWithCharacteristics : VehicleCharacteristics [0..*]
    +validForVehiclesWithoutCharacteristics : VehicleCharacteristics [0..*]
  }
  class AdditionalManagement {
    +additionalManagementReference : SituationRecordVersionedReference [0..1]
    +additionalManagementType : AdditionalManagementTypeEnum [1]
  }
  class NonManagedCause {
    +causeDescription : MultilingualString [0..1]
    +causeType : CauseTypeEnum [0..1]
  }
  class NonManagedCauseExtensionType
  class NonManagedCauseExtended {
    +causeTypeExtended : CauseTypeExtendedEnum [1]
  }
  GeneralNetworkManagement --> "0..1" GeneralNetworkManagementExtensionType : generalNetworkManagementExtension
  GeneralNetworkManagementExtended <|-- StrategicRouteManagement
  GeneralNetworkManagementExtended <|-- TrafficSignalManagement
  GeneralNetworkManagementExtensionType --> "0..1" GeneralNetworkManagementExtended : generalNetworkManagementExtended
  NonManagedCause --> "0..1" NonManagedCauseExtensionType : nonManagedCauseExtension
  NonManagedCauseExtensionType --> "0..1" NonManagedCauseExtended : nonManagedCauseExtended
  Route --> "0..*" AdditionalManagement : additionalManagement
  Route --> "0..*" RouteIndexWeightingAndVehicleClassification : weightingAndVehicleClassification
  RouteIndexWeightingAndVehicleClassification --> "1" WeightingAndVehicleClassification : weightingAndVehicleClassification
  StrategicRouteManagement --> "0..*" Trigger : triggerDestination
  StrategicRouteManagement --> "1..*" Route : route
  StrategicRouteManagement --> "1..*" Trigger : triggerOrigin
```
<!-- END GENERATED view strategic-routing-extensions -->
