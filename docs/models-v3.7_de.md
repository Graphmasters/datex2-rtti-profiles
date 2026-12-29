# DATEX-II-v3.7-Modell des Profils

English: [DATEX II v3.7 model of the profile](models-v3.7.md)

Die Diagramme zeigen die Klassen des Profils `rtti-situation-v3.7` und die Attribute, die das
Profil erlaubt. `schemas/internal/gen` erzeugt sie aus dem XML Schema des Profils. Sie passen deshalb immer
zu den Go-Typen in `datex2v3` und zur Profiltabelle in `datex2v3/rtti`. Ein Test schlägt fehl, wenn
ein Diagramm veraltet ist.

So liest man sie:

- Klassennamen sind die Namen aus DATEX II. Beginnt ein Name im Schema mit `_` (Hilfsklassen wie
  `_LocationContainedInItinerary`), steht er ohne Unterstrich da.
- `+name : Typ [1]` ist ein Attribut mit seiner Kardinalität: `[1]` Pflicht, `[0..1]` optional,
  `[0..*]` wiederholbar. `+@name` ist ein XML-Attribut.
- Ein Pfeil `A --> B : rolle` ist ein Attribut von `A` vom Typ `B`. Das offene Dreieck
  (`B <|-- A`) heißt: `A` ist eine Unterklasse von `B` und erbt deren Attribute.
- Die Erweiterungsplätze, die jede Klasse hat (`_…Extension`), fehlen. Ausnahme ist die eine, die
  das Profil nutzt: die Umleitungserweiterung von `NetworkManagement`.

In Go ist jede Klasse ein Struct mit demselben Namen. Eine Klasse mit Unterklassen hat zusätzlich
ein Interface `<Klasse>G`; ein Attribut dieses Typs nimmt jede ihrer Unterklassen auf. Die
Namensregeln stehen in der Paketdokumentation von `datex2v3`.

## Situationsmeldungen

Eine `SituationPublication` enthält Situationen, jede Situation eine oder mehrere
Situationsmeldungen (`SituationRecord`). Das Profil erlaubt Baustellen (`MaintenanceWorks`,
`ConstructionWorks`), Verkehrsmaßnahmen (Sperrungen und Fahrstreifeneinschränkungen,
Geschwindigkeitsbeschränkungen, Alternativrouten, Hinweise an Verkehrsteilnehmer und allgemeine
Maßnahmen wie Baustellenampeln) und die Meldungen verkehrs- und sicherheitsrelevanter Ereignisse
(Unfälle, Staus, Hindernisse, schlechte Straßen- oder Wetterverhältnisse). Das Diagramm zeigt die
Meldungen für Baustellen und vier Meldungen für Verkehrsmaßnahmen
(`RoadOrCarriagewayOrLaneManagement`, `SpeedManagement`, `ReroutingManagement`,
`GeneralNetworkManagement`). [Das Profil](profile_de.md#inhalt) listet alle Meldungen.

<!-- BEGIN GENERATED view situation-records -->
```mermaid
classDiagram
  direction LR
  class SituationPublication
  class Situation {
    +@id : string [1]
    +overallSeverity : SeverityEnum [0..1]
    +situationVersionTime : DateTime [0..1]
    +headerInformation : HeaderInformation [1]
    +relatedSituation : SituationReference [0..*]
  }
  class SituationRecord {
    <<abstract>>
    +@id : string [1]
    +@version : string [1]
    +situationRecordCreationTime : DateTime [1]
    +situationRecordVersionTime : DateTime [1]
    +probabilityOfOccurrence : ProbabilityOfOccurrenceEnum [1]
    +severity : SeverityEnum [0..1]
    +safetyRelatedMessage : Boolean [0..1]
    +source : Source [0..1]
    +validity : Validity [1]
    +impact : Impact [0..1]
    +cause : Cause [0..1]
    +generalPublicComment : Comment [0..*]
    +urlLink : UrlLink [0..*]
    +locationReference : LocationReference [1]
  }
  class OperatorAction {
    <<abstract>>
    +actionPlanIdentifier : String [0..1]
    +operatorActionStatus : OperatorActionStatusEnum [0..1]
  }
  class Roadworks {
    <<abstract>>
    +roadworksDurationClassification : RoadworksDurationEnum [0..1]
    +roadworksIdentifier : String [0..1]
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
    +constructionWorkType : ConstructionWorkTypeEnum [1]
  }
  class NetworkManagement {
    <<abstract>>
    +complianceOption : ComplianceOptionEnum [1]
    +applicableForTrafficDirection : DirectionEnum [0..*]
    +applicableForTrafficType : TrafficTypeEnum [0..*]
    +forVehiclesWithCharacteristicsOf : VehicleCharacteristics [0..*]
  }
  class RoadOrCarriagewayOrLaneManagement {
    +roadOrCarriagewayOrLaneManagementType : RoadOrCarriagewayOrLaneManagementTypeEnum [1]
  }
  class SpeedManagement {
    +speedManagementType : SpeedManagementTypeEnum [0..1]
    +temporarySpeedLimit : KilometresPerHour [0..1]
  }
  class GeneralNetworkManagement {
    +generalNetworkManagementType : GeneralNetworkManagementTypeEnum [1]
  }
  class ReroutingManagement {
    +reroutingManagementType : ReroutingManagementTypeEnum [1..*]
    +reroutingItineraryDescription : MultilingualString [0..1]
    +signedRerouting : Boolean [0..1]
    +alternativeRouteIdentifier : String [0..1]
    +entry : String [0..1]
    +exit : String [0..1]
    +roadOrJunctionNumber : String [0..1]
    +alternativeRoute : Itinerary [0..*]
    +destination : Destination [0..1]
  }
  NetworkManagement <|-- GeneralNetworkManagement
  NetworkManagement <|-- ReroutingManagement
  NetworkManagement <|-- RoadOrCarriagewayOrLaneManagement
  NetworkManagement <|-- SpeedManagement
  OperatorAction <|-- NetworkManagement
  OperatorAction <|-- Roadworks
  Roadworks <|-- ConstructionWorks
  Roadworks <|-- MaintenanceWorks
  Situation --> "0..1" SituationRecord : situationSummary
  Situation --> "1..*" SituationRecord : situationRecord
  SituationPublication --> "0..*" Situation : situation
  SituationRecord <|-- OperatorAction
```
<!-- END GENERATED view situation-records -->

## Einzelheiten einer Meldung

Jede Meldung hat eine Gültigkeit, eine Eintrittswahrscheinlichkeit und einen Ort.
`Cause.managedCause` verbindet eine Verkehrsmaßnahme (etwa eine Geschwindigkeitsbeschränkung) mit
der Baustelle, die sie verursacht.

<!-- BEGIN GENERATED view record-details -->
```mermaid
classDiagram
  direction LR
  class SituationRecord {
    <<abstract>>
    +@id : string [1]
    +@version : string [1]
    +situationRecordCreationTime : DateTime [1]
    +situationRecordVersionTime : DateTime [1]
    +probabilityOfOccurrence : ProbabilityOfOccurrenceEnum [1]
    +severity : SeverityEnum [0..1]
    +safetyRelatedMessage : Boolean [0..1]
    +urlLink : UrlLink [0..*]
    +locationReference : LocationReference [1]
  }
  class Cause {
    +causeDescription : MultilingualString [0..1]
    +causeType : CauseTypeEnum [0..1]
    +managedCause : SituationRecordReference [0..1]
  }
  class Impact {
    +capacityRemaining : Percentage [0..1]
    +numberOfLanesRestricted : NonNegativeInteger [0..1]
    +numberOfOperationalLanes : NonNegativeInteger [0..1]
    +residualLaneWidth : MetresAsFloat [0..1]
    +residualRoadWidth : MetresAsFloat [0..1]
  }
  class Comment {
    +comment : MultilingualString [1]
    +commentDateTime : DateTime [0..1]
    +commentType : CommentTypeEnum [0..1]
  }
  class Subjects {
    +subjectTypeOfWorks : SubjectTypeOfWorksEnum [1]
    +numberOfSubjects : NonNegativeInteger [0..1]
  }
  class Validity {
    +validityStatus : ValidityStatusEnum [1]
    +overrunning : Boolean [0..1]
    +validityTimeSpecification : OverallPeriod [1]
  }
  class Source {
    +sourceIdentification : String [0..1]
    +sourceName : MultilingualString [0..1]
  }
  class HeaderInformation {
    +confidentiality : ConfidentialityValueEnum [0..1]
    +informationStatus : InformationStatusEnum [1]
  }
  class SituationRecordVersionedReference {
    +@targetClass : string [1]
  }
  SituationRecord --> "0..*" Comment : generalPublicComment
  SituationRecord --> "0..1" Cause : cause
  SituationRecord --> "0..1" Impact : impact
  SituationRecord --> "0..1" Source : source
  SituationRecord --> "1" Validity : validity
```
<!-- END GENERATED view record-details -->

## Gültigkeit

`overallStartTime` und `overallEndTime` umfassen den ganzen Zeitraum. `validPeriod` und
`exceptionPeriod` grenzen ihn ein, etwa auf Nächte oder Werktage.

<!-- BEGIN GENERATED view validity -->
```mermaid
classDiagram
  direction TB
  class Validity {
    +validityStatus : ValidityStatusEnum [1]
    +overrunning : Boolean [0..1]
  }
  class OverallPeriod {
    +overallStartTime : DateTime [1]
    +overallEndTime : DateTime [0..1]
  }
  class Period {
    +startOfPeriod : DateTime [0..1]
    +endOfPeriod : DateTime [0..1]
    +periodName : MultilingualString [0..1]
  }
  class DayWeekMonth {
    +applicableDay : DayEnum [0..7]
    +applicableMonth : MonthOfYearEnum [0..12]
  }
  class TimePeriodOfDay {
    +startTimeOfPeriod : Time [1]
    +endTimeOfPeriod : Time [1]
  }
  OverallPeriod --> "0..*" Period : exceptionPeriod
  OverallPeriod --> "0..*" Period : validPeriod
  Period --> "0..*" DayWeekMonth : recurringDayWeekMonthPeriod
  Period --> "0..*" TimePeriodOfDay : recurringTimePeriodOfDay
  Validity --> "1" OverallPeriod : validityTimeSpecification
```
<!-- END GENERATED view validity -->

## Ortsreferenzierung

Das Profil erlaubt vier Verfahren: GML-Linestrings und OpenLR für Strecken, Koordinaten und
OpenLR für Punkte sowie GML-Multipolygone, die nur die Gebiete von Alternativrouten beschreiben
(siehe unten). `supplementaryPositionalDescription` ergänzt Straße, Fahrbahn und Fahrstreifen.

<!-- BEGIN GENERATED view location-referencing -->
```mermaid
classDiagram
  direction TB
  class LocationReference {
    <<abstract>>
  }
  class Location {
    <<abstract>>
  }
  class LinearLocation
  class PointLocation {
    +openlrPointLocationReference : OpenlrPointLocationReference [0..1]
  }
  class AreaLocation
  class LocationGroup {
    <<abstract>>
  }
  class LocationGroupByList
  class GmlLineString {
    +@srsDimension : NonNegativeInteger [0..1]
    +@srsName : String [0..1]
    +posList : GmlPosList [1]
  }
  class PointByCoordinates {
    +bearing : AngleInDegrees [0..1]
  }
  class PointCoordinates {
    +latitude : Float [1]
    +longitude : Float [1]
    +heightCoordinate : HeightCoordinate [0..3]
  }
  class OpenlrLinear {
    +firstDirection : OpenlrLineLocationReference [1]
    +oppositeDirection : OpenlrLineLocationReference [0..1]
  }
  class OpenlrPointAlongLine
  class GmlMultiPolygon {
    +gmlAreaName : MultilingualString [0..1]
    +gmlPolygon : GmlPolygon [1..*]
  }
  class SupplementaryPositionalDescription {
    +infrastructureDescriptor : InfrastructureDescriptorEnum [0..1]
    +lengthAffected : MetresAsFloat [0..1]
    +locationDescription : MultilingualString [0..1]
    +sequentialRampNumber : NonNegativeInteger [0..1]
    +carriageway : Carriageway [0..*]
    +roadInformation : RoadInformation [0..*]
  }
  AreaLocation --> "0..1" GmlMultiPolygon : gmlMultiPolygon
  LinearLocation --> "0..1" GmlLineString : gmlLineString
  LinearLocation --> "0..1" OpenlrLinear : openlrLinear
  Location --> "0..1" PointCoordinates : coordinatesForDisplay
  Location <|-- AreaLocation
  LocationGroup <|-- LocationGroupByList
  LocationGroupByList --> "2..*" Location : locationContainedInGroup
  LocationReference <|-- Location
  LocationReference <|-- LocationGroup
  PointByCoordinates --> "1" PointCoordinates : pointCoordinates
  PointLocation --> "0..1" PointByCoordinates : pointByCoordinates
```
<!-- END GENERATED view location-referencing -->

## Fahrbahnen und Fahrstreifen

Angaben auf Fahrstreifenebene: welche Fahrbahn betroffen ist, wie viele Fahrstreifen sie hat und
welche gesperrt sind. `laneNumber` zählt vom Fahrbahnrand aus, wie DATEX II v3 es festlegt:
Fahrstreifen 1 liegt am Standstreifen. Das RTTI-Referenzprofil zählt die Fahrstreifen ohne den
Standstreifen ([Anzahl der Fahrstreifen](https://docs.datex2.eu/v3.7/recommended-profiles/rrp/rtti/rtti-670/1-i-a3-number-of-lanes/)), deshalb hat der Standstreifen keine `laneNumber`:
Eine `lane` für ihn trägt nur `laneUsage` `hardShoulder`.

<!-- BEGIN GENERATED view carriageways-and-lanes -->
```mermaid
classDiagram
  direction TB
  class SupplementaryPositionalDescription {
    +infrastructureDescriptor : InfrastructureDescriptorEnum [0..1]
    +lengthAffected : MetresAsFloat [0..1]
    +locationDescription : MultilingualString [0..1]
    +sequentialRampNumber : NonNegativeInteger [0..1]
  }
  class Carriageway {
    +carriageway : CarriagewayEnum [1]
    +originalNumberOfLanes : Integer [0..1]
  }
  class Lane {
    +laneNumber : Integer [0..1]
    +laneUsage : LaneEnum [0..1]
  }
  class RoadInformation {
    +roadDestination : String [0..1]
    +roadName : String [0..1]
    +roadNumber : String [0..1]
  }
  class Impact {
    +capacityRemaining : Percentage [0..1]
    +numberOfLanesRestricted : NonNegativeInteger [0..1]
    +numberOfOperationalLanes : NonNegativeInteger [0..1]
    +residualLaneWidth : MetresAsFloat [0..1]
    +residualRoadWidth : MetresAsFloat [0..1]
  }
  Carriageway --> "0..*" Lane : lane
  SupplementaryPositionalDescription --> "0..*" Carriageway : carriageway
  SupplementaryPositionalDescription --> "0..*" RoadInformation : roadInformation
```
<!-- END GENERATED view carriageways-and-lanes -->

## Fahrzeugmerkmale

Einschränkungen, die nur für manche Fahrzeuge gelten (etwa Lkw über 7,5 t), stehen in
`forVehiclesWithCharacteristicsOf` der Verkehrsmaßnahme. Das Profil verlangt einen `vehicleType`.

<!-- BEGIN GENERATED view vehicle-characteristics -->
```mermaid
classDiagram
  direction LR
  class VehicleCharacteristics {
    +fuelType : FuelTypeEnum [0..*]
    +loadType : LoadTypeEnum [0..1]
    +vehicleEquipment : VehicleEquipmentEnum [0..1]
    +vehicleType : VehicleTypeEnum [1..*]
    +vehicleUsage : VehicleUsageEnum [0..1]
    +yearOfFirstRegistration : Year [0..1]
  }
  class GrossWeightCharacteristic {
    +comparisonOperator : ComparisonOperatorEnum [1]
    +grossVehicleWeight : Tonnes [1]
    +typeOfWeight : WeightTypeEnum [1]
  }
  class HeightCharacteristic {
    +comparisonOperator : ComparisonOperatorEnum [1]
    +vehicleHeight : MetresAsFloat [1]
  }
  class WidthCharacteristic {
    +comparisonOperator : ComparisonOperatorEnum [1]
    +vehicleWidth : MetresAsFloat [1]
  }
  class LengthCharacteristic {
    +comparisonOperator : ComparisonOperatorEnum [1]
    +vehicleLength : MetresAsFloat [1]
  }
  class HeaviestAxleWeightCharacteristic {
    +comparisonOperator : ComparisonOperatorEnum [1]
    +heaviestAxleWeight : Tonnes [1]
  }
  class NumberOfAxlesCharacteristic {
    +comparisonOperator : ComparisonOperatorEnum [1]
    +numberOfAxles : NonNegativeInteger [1]
  }
  class Emissions {
    +emissionClassificationEuro : EmissionClassificationEuroEnum [0..1]
    +emissionClassificationOther : String [0..*]
    +emissionLevel : LowEmissionLevelEnum [0..1]
  }
  VehicleCharacteristics --> "0..1" Emissions : emissions
  VehicleCharacteristics --> "0..2" GrossWeightCharacteristic : grossWeightCharacteristic
  VehicleCharacteristics --> "0..2" HeaviestAxleWeightCharacteristic : heaviestAxleWeightCharacteristic
  VehicleCharacteristics --> "0..2" HeightCharacteristic : heightCharacteristic
  VehicleCharacteristics --> "0..2" LengthCharacteristic : lengthCharacteristic
  VehicleCharacteristics --> "0..2" NumberOfAxlesCharacteristic : numberOfAxlesCharacteristic
  VehicleCharacteristics --> "0..2" WidthCharacteristic : widthCharacteristic
```
<!-- END GENERATED view vehicle-characteristics -->

## Alternativrouten

`ReroutingManagement` enthält die empfohlene Alternativroute als Reiseweg und ihr Ziel. Die
Erweiterung `ReroutingManagementEnhanced` (DATEX II Teil 8) ergänzt die ursprüngliche Route,
mehrere Alternativrouten mit ihrem Anteil am Verkehr je Fahrzeugklasse und die Gebiete, in denen
die Umleitung beginnt, die sie durchläuft und in denen sie endet.

<!-- BEGIN GENERATED view alternative-routes -->
```mermaid
classDiagram
  direction TB
  class NetworkManagement {
    <<abstract>>
    +complianceOption : ComplianceOptionEnum [1]
    +applicableForTrafficDirection : DirectionEnum [0..*]
    +applicableForTrafficType : TrafficTypeEnum [0..*]
    +forVehiclesWithCharacteristicsOf : VehicleCharacteristics [0..*]
  }
  class ReroutingManagement {
    +reroutingManagementType : ReroutingManagementTypeEnum [1..*]
    +reroutingItineraryDescription : MultilingualString [0..1]
    +signedRerouting : Boolean [0..1]
    +alternativeRouteIdentifier : String [0..1]
    +entry : String [0..1]
    +exit : String [0..1]
    +roadOrJunctionNumber : String [0..1]
  }
  class NetworkManagementExtensionType
  class ReroutingManagementEnhanced {
    +name : MultilingualString [0..1]
    +type : ReroutingTypeEnum [0..1]
    +preventiveMeasure : Boolean [0..1]
    +routingOrigin : Location [0..*]
    +routingThrough : Location [0..*]
    +routingDestination : Location [0..*]
  }
  class RouteDescription {
    +nameOfRoute : MultilingualString [0..1]
    +routeClosed : Boolean [0..1]
    +signedRerouting : Boolean [0..1]
    +entry : String [0..1]
    +exit : String [0..1]
    +roadOrJunctionNumber : String [0..1]
    +supplementaryPositionalDescription : SupplementaryPositionalDescription [0..1]
  }
  class RouteAllocation {
    +routeProportion : Percentage [0..1]
    +reroutingAdvice : ReroutingAdviceTypeEnum [0..*]
    +complianceOptionOverride : ComplianceOptionEnum [0..1]
  }
  class BasicAllocation
  class Condition {
    <<abstract>>
    +negate : Boolean [0..1]
  }
  class VehicleCondition {
    +vehicleCharacteristics : VehicleCharacteristics [1]
  }
  class Itinerary {
    <<abstract>>
  }
  class ItineraryByIndexedLocations
  class LocationContainedInItinerary {
    +@index : int [1]
    +location : Location [1]
  }
  class Destination {
    <<abstract>>
  }
  class PointDestination {
    +pointLocation : PointLocation [1]
  }
  class AreaDestination {
    +areaLocation : AreaLocation [1]
  }
  BasicAllocation --> "1" Condition : condition
  Condition <|-- VehicleCondition
  Destination <|-- AreaDestination
  Destination <|-- PointDestination
  Itinerary --> "0..*" Destination : routeDestination
  Itinerary <|-- ItineraryByIndexedLocations
  ItineraryByIndexedLocations --> "0..*" LocationContainedInItinerary : locationContainedInItinerary
  NetworkManagement --> "0..1" NetworkManagementExtensionType : _networkManagementExtension
  NetworkManagement <|-- ReroutingManagement
  NetworkManagementExtensionType --> "0..1" ReroutingManagementEnhanced : reroutingManagementEnhanced
  ReroutingManagement --> "0..*" Itinerary : alternativeRoute
  ReroutingManagement --> "0..1" Destination : destination
  ReroutingManagementEnhanced --> "0..*" RouteDescription : alternativeRoute
  ReroutingManagementEnhanced --> "0..1" RouteDescription : originalRoute
  RouteAllocation <|-- BasicAllocation
  RouteDescription --> "0..*" RouteAllocation : routeAllocation
  RouteDescription --> "0..1" Itinerary : itinerary
```
<!-- END GENERATED view alternative-routes -->
