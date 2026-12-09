# DATEX-II-v2.3-Modell

English: [DATEX II v2.3 model](models-v2.3.md)

Die Diagramme zeigen die Klassen von DATEX II v2.3, die der Importer liest, und die typisierten
Erweiterungen des deutschen Baustellenprofils MDM Baustellen 04-00-00. `internal/gen` erzeugt sie
aus den Schemas in `schemas/v2.3`, derselben Eingabe wie für das Go-Paket `datex2v2`. Ein Test
schlägt fehl, wenn ein Diagramm veraltet ist.

`datex2v2` ist eine Vereinigung aus dem Vanilla-Modell v2.3 und den typisierten Erweiterungen der
Profile. Es liest nur: Nichts im Modul schreibt v2.3. Geben Vanilla-Modell und Profil einem
Attribut verschiedene Kardinalitäten, nimmt die Vereinigung die lockerere. Das Paket
`datex2v2/profile` prüft ein Dokument dann gegen das Profil, mit dem es konfiguriert ist (siehe
[Architektur](architecture_de.md)).

Die Schreibweise ist die des [DATEX-II-v3.7-Modells](models-v3.7_de.md). Unterschiede zu v3.7:

- v2.3 hat einen Namensraum, Klassennamen haben daher kein Präfix.
- Eine Klasse wird über ein Attribut `<klasse>Extension` vom Typ `_<Klasse>ExtensionType`
  erweitert. Dort legt das Profil seine typisierte Klasse ab, zum Beispiel
  `impactExtension/impactExtended`. Die Diagramme zeigen den Typ ohne den führenden Unterstrich,
  als `ImpactExtensionType`.
- Erweiterungsplätze erscheinen nur in den Ansichten, in denen ein Profil sie füllt.

## Situationsmeldungen

Eine `SituationPublication` enthält Situationen, jede mit einer oder mehreren Situationsmeldungen.
In v2.3 ist `OperatorAction` eine konkrete Klasse: Eine Meldung kann eine einfache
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

Ursachen, Auswirkungen, Kommentare und der Lebenszyklus einer Meldung. v2.3 hat zwei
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
  class SituationExtended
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
  SituationExtended --> "1" SituationRecord : overallSituation
  SituationExtensionType --> "0..1" SituationExtended : situationExtended
```
<!-- END GENERATED view mdm-locations-and-summary -->
