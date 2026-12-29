# DATEX-II-v2-Modell

English: [DATEX II v2 model](models-v2.md)

Die Diagramme zeigen die Klassen von DATEX II v2, die der Importer liest, und die typisierten
Erweiterungen der deutschen Profile MDM Baustellen 04-00-00, MDM Verkehrsmeldungen 01-00-00 und
StrategicRouting 01-00-00. Die typisierten Erweiterungen von BaustellenInfo digital 04-03-00 sind
eine Teilmenge derer von MDM Baustellen, die MDM-Ansichten zeigen sie also mit. `schemas/internal/gen`
erzeugt sie aus den Schemas in `schemas/v2`, derselben Eingabe wie für das Go-Paket `datex2v2`.
Ein Test schlägt fehl, wenn ein Diagramm veraltet ist.

`datex2v2` ist eine Vereinigung aus dem Vanilla-Modell v2.3 und den typisierten Erweiterungen der
Profile. Es liest nur: Nichts im Modul schreibt v2. Geben Vanilla-Modell und Profil einem
Attribut verschiedene Kardinalitäten, nimmt die Vereinigung die lockerere. Das Paket
`datex2v2/profile` prüft ein Dokument dann gegen das Profil, mit dem es konfiguriert ist (siehe
[Architektur](architecture_de.md)).

## Profile und ihre DATEX-II-Versionen

Das Grundmodell und die deutschen Profile bauen auf unterschiedlichen Versionen von DATEX II v2
auf. Die Tabelle vergleicht jedes Schema mit dem Schema des Grundmodells v2.3; `schemas/internal/gen`
erzeugt sie aus `schemas/v2`. „Klassen“ zählt die Klassen eines Schemas, „davon nicht in v2.3“
die, die das Schema von v2.3 nicht hat. Ein Test prüft, dass die Profile nur in ihren Erweiterungen
vom Schema von v2.3 abweichen: Jede Klasse und jedes Attribut, das ein Dokument außerhalb der
Erweiterungsplätze erreicht, gibt es in v2.3, mit derselben oder einer engeren Kardinalität und
denselben oder weniger Werten. Das v2.3-Modell kann sie deshalb alle lesen. Was sich zwischen den
Versionen unterscheidet, steht unter
[DATEX II v2.0, v2.1 und v2.3](mapping-v2_de.md#datex-ii-v20-v21-und-v23).

<!-- BEGIN GENERATED table profiles -->
| Profil | Schema | DATEX-II-Basis | Klassen | davon nicht in v2.3 | Aufzählungen mit weniger Werten als v2.3 | Attribute mit engerer Kardinalität als v2.3 |
|---|---|---|---:|---:|---:|---:|
| DATEX II v2.3 (`datex2-v2.3`) | `DATEXIISchema_2_2_3_with_definitions.xsd` | 2.3 | 379 | 0 | 0 | 0 |
| MDM Baustellen 04-00-00 (`mdm-baustellen-04-00-00`) | `MDM_Datenmodell_Baustellen_04-00-00.xsd` | 2.3 | 93 | 9 | 15 | 4 |
| MDM Verkehrsmeldungen 01-00-00 (`mdm-verkehrsmeldungen-01-00-00`) | `MDM-Profile_TrafficMessages.xsd` | 2.1 | 108 | 6 | 12 | 4 |
| BaustellenInfo digital 04-03-00 (`bid-roadworks-04-03-00`) | `BaustellenInfoDigitalRoadworksProfile_04-03-00.xsd` | 2.3 | 77 | 9 | 16 | 5 |
| StrategicRouting 01-00-00 (`strategic-routing-01-00-00`) | `StrategicRouting.xsd` | 2.0 | 133 | 15 | 0 | 0 |
<!-- END GENERATED table profiles -->

Die Schreibweise ist die des [DATEX-II-v3.7-Modells](models-v3.7_de.md). Unterschiede zu v3.7:

- v2 hat einen Namensraum, Klassennamen haben daher kein Präfix.
- Eine Klasse wird über ein Attribut `<klasse>Extension` vom Typ `_<Klasse>ExtensionType`
  erweitert. Dort legt das Profil seine typisierte Klasse ab, zum Beispiel
  `impactExtension/impactExtended`. Die Diagramme zeigen den Typ ohne den führenden Unterstrich,
  als `ImpactExtensionType`.
- Erweiterungsplätze erscheinen nur in den Ansichten, in denen ein Profil sie füllt.

## Situationsmeldungen

Eine `SituationPublication` enthält Situationen, jede mit einer oder mehreren Situationsmeldungen.
In v2 ist `OperatorAction` eine konkrete Klasse: Eine Meldung kann eine einfache
Betreibermaßnahme ohne genaueren Typ sein. In v3.7 ist die Klasse abstrakt, der Importer muss also
einen Meldungstyp wählen (siehe
[MDM-Abbildung](mapping-mdm_de.md#einfache-operatoraction-abbildung-20)).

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

## Details einer Meldung

Ursachen, Auswirkungen, Kommentare und der Lebenszyklus einer Meldung. v2 hat zwei
Ursachenklassen, `ManagedCause` (ein Verweis auf eine andere Meldung) und `NonManagedCause`; v3.7
hat eine Klasse `Cause`.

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

## Ortsreferenzierung

Der Ort einer Meldung ist eine `groupOfLocations`. `Linear`, `Point` und `Area` können zugleich
Koordinaten, ALERT-C, TPEG und lineare Referenzierung tragen. Das Vanilla-Modell hat keinen
Linienzug; das MDM-Profil ergänzt einen GML-Linienzug in einer Erweiterung (siehe unten).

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

## MDM: Auswirkungen, Betreibermaßnahmen, Baustellen, Kommentare

Das MDM-Profil ergänzt den Fahrstreifencode `laneStatusCoded`, die Restdurchfahrtshöhe,
Gewichtsbeschränkungen je Fahrstreifen, die Höchstgeschwindigkeit der Baustelle, eine
Baustellenkennung, den RSA-Regelplan und einen zweiten Kommentartyp.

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

## MDM: lineare Orte und Gesamtsituation

Das MDM-Profil ergänzt `Linear` um einen GML-Linienzug mit Straßeninformation und `Situation` um
eine Gesamtsituation: eine Meldung, die die ganze Baustelle beschreibt, neben den Meldungen ihrer
Bauabschnitte.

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

v2 legt OpenLR in den Erweiterungsplätzen von `Linear` und `Point` ab. Eine Linie gibt es in zwei
Formen: `firstDirection` und `oppositeDirection` wie in v3.7, oder das ältere
`openlrLineLocationReference`, das das Verkehrsmeldungsprofil nutzt. Das MDM-Baustellenprofil
ergänzt `directionRelativeOnLinearSection`. Die Umwandlung beschreibt
[v2 auf v3.7 abbilden](mapping-v2_de.md#openlr).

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

## MDM Verkehrsmeldungen: Erweiterungen

Das Verkehrsmeldungsprofil ergänzt `Linear` und `Point` um lineare Referenzierung nach ISO 19148,
neben dem Attribut, das das Vanilla-Modell schon hat, und `Situation` um ein TMC-Ereignis. Das
Schema schreibt `AdditonalLinearWithinLinearElement` und `AdditonalPointAlongLinearElement` ohne
das zweite „i“, siehe das [bekannte Problem](mapping-traffic-messages_de.md#bekanntes-problem-schreibweise-im-schema).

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

## Gebiete und Polygone

Schon das Vanilla-Modell beschreibt ein Gebiet durch Polygone in `areaExtension/areaExtended`; das
Verkehrsmeldungsprofil und StrategicRouting nutzen sie für das Gebiet einer Meldung und für
Auslösegebiete. Jedes Polygon zählt seine Punkte über einen Index auf.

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

## StrategicRouting: Erweiterungen

StrategicRouting legt ein `StrategicRouteManagement` in die Erweiterung einer
`GeneralNetworkManagement`-Meldung: Auslösegebiete, eine ursprüngliche Route und Alternativrouten,
jede mit Anteilen je Fahrzeugmenge. Die andere Klasse, die es dort erlaubt,
`TrafficSignalManagement`, wird eine Kapazitätssteuerung von v3.7 (siehe
[Lichtsignalanlagen](mapping-strategic-routing_de.md#lichtsignalanlagen)). `NonManagedCause` bekommt
weitere Ursachentypen. Die lineare Referenzierung des Profils ist die des Verkehrsmeldungsprofils.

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
