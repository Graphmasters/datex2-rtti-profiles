# StrategicRouting 01-00-00 abbilden

English: [Mapping StrategicRouting 01-00-00](mapping-strategic-routing.md)

Das Profil `strategic-routing-01-00-00` ist das deutsche Profil „StrategicRouting“, Version
01-00-00, mit dem Schema `StrategicRouting.xsd`, das ein Datenangebot der
[Mobilithek](https://mobilithek.info) veröffentlicht (siehe `schemas/v2/README_de.md`). Das
Profil baut auf DATEX II v2.0 auf. Es beschreibt Strategien für Alternativrouten: zu einer Sperrung
oder einer Veranstaltung die Gebiete,
in denen der Verkehr gelenkt wird, die ursprüngliche Route und die Alternativrouten, jede mit dem
Anteil des Verkehrs je Fahrzeugmenge. Der Importer wendet die [Kernregeln](mapping-v2_de.md) an,
die lineare Referenzierung von [MDM Verkehrsmeldungen](mapping-traffic-messages_de.md#ortsangaben)
und darüber die Regeln auf dieser Seite. Sie sind Verhalten des Profils, keine Flags. Der Importer
rät das Profil nie aus dem Inhalt; die Feed-Konfiguration nennt es.

Vor der Umwandlung prüft der Importer die Eingabe gegen das Profil: Attribute und Klassen, die das
Profil nicht erlaubt, und Werte außerhalb seiner Aufzählungen sind Warnungen (`input.*`). Ein
Dokument dieses Profils darf es an seinem Wurzelelement mit `extensionName="StrategicRouting"` und
`extensionVersion="01-00-00"` erklären; eine andere Erklärung ist eine Warnung (`import.config`).

Das Schema baut auf DATEX II v2.0 auf, dessen Schemawerkzeug keine Werte weglassen und keine
Kardinalitäten verengen konnte. Es schränkt deshalb beides nicht ein: Die Prüfung meldet Klassen
und Attribute außerhalb des Profils, aber jeder Wert und jede Kardinalität des v2.3-Modells
besteht sie (siehe [DATEX II v2.0, v2.1 und v2.3](mapping-v2_de.md#datex-ii-v20-v21-und-v23)).

## Überblick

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
  sGeneral ..> vGeneral : derselbe Meldungstyp
  sStrategy ..> vEnhanced : _networkManagementExtension
  sTrigger ..> vArea : routingOrigin, routingDestination
  sRoute ..> vRoute : originalRoute, alternativeRoute
  sWeight ..> vAllocation : routeAllocation
  sCause ..> vCause : causeType
  sSignals ..> vCapacity : _networkManagementExtension
```

## Routenstrategie

Eine StrategicRouting-Meldung ist ein `GeneralNetworkManagement`, dessen Erweiterung ein
`StrategicRouteManagement` enthält. v3.7 hat für solche Routen einen Platz in jeder Meldung zum
Verkehrsmanagement: die erweiterte Umleitung aus DATEX II Teil 8,
`_networkManagementExtension/reroutingManagementEnhanced`. Der Importer behält den Meldungstyp und
legt die Routen dorthin, wie es das deutsche v3-Profil „DATEX II Profil Strategien“ 01-00-00 tut. Er
macht aus der Meldung kein `ReroutingManagement`: Eine Strategie nennt keinen Umleitungstyp, und
ihre Routen sind nicht die ausgeschilderten Alternativrouten, die
`ReroutingManagement/alternativeRoute` beschreibt.

| StrategicRouting | v3.7 | Regel |
|---|---|---|
| `generalNetworkManagementExtended` (`StrategicRouteManagement`) | `_networkManagementExtension/reroutingManagementEnhanced` | |
| `nameOfRouteManagement` | `name` | |
| `triggerOrigin/location` | `routingOrigin` | Ein Gebiet mit Polygonen wird eine `AreaLocation` mit einem GML-Multipolygon (siehe [Polygone](mapping-v2_de.md#polygone)). |
| `triggerDestination/location` | `routingDestination` | Wie oben. |
| `triggerDescription` | — | Verworfen (Info): Ein Ausgangs- oder Zielgebiet in v3.7 hat keine Beschreibung. |
| `route` mit `originalRoute` `true` | `originalRoute` | Eine zweite ursprüngliche Route ist ein Fehler (`routes.allocation`). |
| jede andere `route` | `alternativeRoute` | In der Reihenfolge des Dokuments. |
| `route/nameOfRoute` | `nameOfRoute` | |
| `route/itinerary` | `itinerary` | Seine Orte werden nach den Kernregeln umgewandelt; durch die Punkte der linearen Elemente wird eine Linie gezeichnet (siehe [Linie durch die Punkte](mapping-v2_de.md#linie-durch-die-punkte)). |
| `route/additionalManagement` `capacitiesAvailable` | `capacityAvailable` `true` | |
| `route/additionalManagement` `extendedGreenPeriod` | `capacityManagementMeasure`: `measure` `signalMeasures`, `action` `modifiedGreenPeriod` | Eine Maßnahme je Eintrag. |
| `route/additionalManagement` `synchronisedTrafficSignals` | `capacityManagementMeasure`: `measure` `signalMeasures`, `action` `synchronizedTrafficSignals` | Wie oben. |
| `route/additionalManagement` `openedExtraLane` | `capacityManagementMeasure`: `measure` `capacityIncrease`, `action` `openedExtraLane` | Wie oben. |
| `route/additionalManagement` `other` | `capacityManagementMeasure`: `measure` `other`, ohne `action` | Wie oben. |
| `route/additionalManagement` mit jedem anderen Typ | — | Ein Fehler (`convert.enum-value`). |
| `route/additionalManagement/additionalManagementReference` | — | Verworfen (Info): Eine Routenbeschreibung hat keinen Verweis auf die Meldung. |
| `route/travelTimeData` | — | Verworfen (Warnung): wird nicht umgewandelt. |

Das RTTI-Profil behält Routen und Gebiete nur mit einer Ortsangabe des Profils: Die Einschränkung
entfernt ein Gebiet oder einen Ort eines `itinerary` ohne eine solche und ein `itinerary`, das ohne
Orte bleibt (`profile.no-geometry`). Das Profil wählt weder `capacityAvailable` noch
`capacityManagementMeasure` einer Route aus: Die Einschränkung entfernt sie (Warnung
`profile.member-not-allowed`); `datex2convert -full` behält sie.

## Lichtsignalanlagen

Eine Meldung, deren Erweiterung ein `TrafficSignalManagement` enthält (längere Grünphasen oder eine
grüne Welle entlang einer Route), erhält ein `CapacityManagement` von v3.7 mit einer
`CapacityManagementMeasure`. Der Importer legt es in
`_networkManagementExtension/capacityManagement` derselben Meldung ab. Beide Modelle geben
Grünzeiten in Sekunden und Geschwindigkeiten in km/h an.

| StrategicRouting | v3.7 | Regel |
|---|---|---|
| `generalNetworkManagementExtended` (`TrafficSignalManagement`) | `_networkManagementExtension/capacityManagement/capacityManagementMeasure` | `measure` ist `signalMeasures`. |
| `trafficSignalManagementType` `extendedGreenPeriod` | `action` `modifiedGreenPeriod` | |
| `trafficSignalManagementType` `synchronizedTrafficSignals`, `other` | `action` mit demselben Wert | |
| `trafficSignalManagementType` mit jedem anderen Wert | — | Ein Fehler (`convert.enum-value`). |
| `additionalGreenTime` | `defaultGreenTimeAdjustment` | |
| `recommendedSpeed` | `recommendedSpeed` | |
| `trafficSignal` | `trafficSignal` | Derselbe `index`. |
| `trafficSignal/additionalGreenTimeOverwrite` | `greenTimeAdjustmentOverride` | |
| `trafficSignal/midpointOfJunction` | `notionalMidPoint` | Nach den Kernregeln. |

Das RTTI-Profil enthält keine Kapazitätssteuerung: Die Einschränkung entfernt `capacityManagement`
(Warnung `profile.member-not-allowed`) und die dann leere `_networkManagementExtension`;
`datex2convert -full` behält beide.

## Routenanteile

Jede Route nennt den Anteil des Verkehrs, den sie für Mengen von Fahrzeugen übernimmt. Über die
Routen einer Routenstrategie ergeben die Anteile einer Fahrzeugmenge zusammen 100 %.

| StrategicRouting | v3.7 | Regel |
|---|---|---|
| `weightingAndVehicleClassification` | `routeAllocation` (`BasicAllocation`) | Je eine. |
| `weight` | `routeProportion` | In Prozent; mit dem Flag [`route-weight-scale`](import-flags_de.md#route-weight-scale) `fraction` mit 100 multipliziert. |
| `validForVehiclesWithCharacteristics` | `condition` (`VehicleCondition`) `vehicleCharacteristics` | Die Fahrzeuge, für die der Anteil gilt. |
| `validForVehiclesWithoutCharacteristics` | dasselbe, mit `negate` `true` | Alle Fahrzeuge außer diesen. |
| keins von beiden | `vehicleCharacteristics/vehicleType` `anyVehicle` | Das RTTI-Profil verlangt einen Fahrzeugtyp. |
| mehr als eine Menge von Merkmalen | — | Der Anteil wird verworfen (Warnung `routes.allocation`): Eine Fahrzeugbedingung in v3.7 nimmt eine Menge. |

Der Importer prüft die Summen. Anteile gehören zur selben Fahrzeugmenge, wenn sie dieselben Merkmale
und dieselbe Verneinung haben. Eine Menge, deren Anteile nicht 100 ergeben (auf 0,01 genau), ist
eine Warnung (`routes.allocation`). Anteile, die zusammen 1 ergeben, sind ein Fehler, außer das Flag
`route-weight-scale` ist gesetzt: Sie sehen nach Bruchteilen aus, und das Flag sagt das.

## Ursachen

Das Profil ergänzt Ursachentypen in
`nonManagedCauseExtension/nonManagedCauseExtended/causeTypeExtended`. Der Importer liest sie als
Ursachentyp von v3.7:

| `causeTypeExtended` | `causeType` in v3.7 |
|---|---|
| `completeClosure` | `roadOrCarriagewayOrLaneManagement` |
| `event` | `publicEvent` |
| `poorEnvironmentConditions` | `poorEnvironment` |
| `roadWorks` | `roadMaintenance` |

Jeder ist eine Info (`convert.dropped-member`). Hat die Ursache einen eigenen `causeType`, bleibt
dieser, und der erweiterte Typ wird verworfen (Info).

## Ortsangaben

Das Profil verortet über die lineare Referenzierung des Verkehrsmeldungsprofils und über Gebiete mit
Polygonen:

- lineare Elemente, die durch Punkte mit Koordinaten gegeben sind, zeichnen die GML-Linie des Orts
  (siehe [Linie durch die Punkte](mapping-v2_de.md#linie-durch-die-punkte)). Feeds, die jeden
  Abschnitt von 0 m bis 0 m schreiben, brauchen das Flag
  [`zero-section-whole-element`](import-flags_de.md#zero-section-whole-element);
- ein `Area` mit `polygonArea` wird eine `AreaLocation` mit einem GML-Multipolygon (siehe
  [Polygone](mapping-v2_de.md#polygone)).

Ein Feed, der Routengewichte als Bruchteile und jeden Abschnitt von 0 m bis 0 m schreibt, wird so
umgewandelt:

```json
{
  "profile": "strategic-routing-01-00-00",
  "flags": {
    "route-weight-scale": "fraction",
    "zero-section-whole-element": true
  }
}
```

Das synthetische Beispiel `testdata/v2/strategic-routing.xml` wird mit dieser Konfiguration
umgewandelt (`testdata/v2/strategic-routing.config.json`); `testdata/v2/golden` enthält das
Ergebnis.
