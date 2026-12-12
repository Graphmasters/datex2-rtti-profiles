# BaustellenInfo digital 04-03-00 abbilden

English: [Mapping BaustellenInfo digital 04-03-00](mapping-bid.md)

Das Profil `bid-roadworks-04-03-00` ist das deutsche Baustellenprofil „BaustellenInfo digital“,
Version 04-03-00, mit dem Schema `BaustellenInfoDigitalRoadworksProfile_04-03-00.xsd`, das ein
Datenangebot der [Mobilithek](https://mobilithek.info) veröffentlicht (siehe
`schemas/v2.3/README_de.md`). Es ist ein engerer Verwandter von
[MDM Baustellen 04-00-00](mapping-mdm_de.md): dieselben typisierten Erweiterungen, mit weniger
Attributen und Werten. Der Importer wendet die [Kernregeln](mapping-v2.3_de.md) an, alle Regeln von
MDM Baustellen und darüber die Regeln auf dieser Seite. Sie sind Verhalten des Profils, keine Flags.
Der Importer rät das Profil nie aus dem Inhalt; die Feed-Konfiguration nennt es.

Vor der Umwandlung prüft der Importer die Eingabe gegen das Profil: Attribute und Klassen, die das
Profil nicht erlaubt, und Werte außerhalb seiner Aufzählungen sind Warnungen (`input.*`). Ein
Dokument dieses Profils darf es an seinem Wurzelelement mit `extensionVersion="04-03-00"` und
`extensionName="BaustellenInfo digital Raodworks"` erklären, wie das Schema es schreibt, oder mit
der berichtigten Schreibung `BaustellenInfo digital Roadworks`; eine andere Erklärung ist eine
Warnung (`import.config`).

## Überblick

```mermaid
classDiagram
  direction LR
  namespace BaustellenInfo_digital_v2_3 {
    class bRerouting["ReroutingManagement"]
    class bRoute["groupOfLocations (die Alternativroute)"]
    class bOthers["Orte der anderen Meldungen"]
    class bExtensions["MDM-Erweiterungen"]
  }
  namespace DATEX_II_v3_7 {
    class vRerouting["ReroutingManagement"]
    class vItinerary["ItineraryByIndexedLocations"]
    class vLocation["locationReference"]
    class vMDM["siehe MDM Baustellen"]
  }
  bRerouting ..> vRerouting
  bRoute ..> vItinerary : alternativeRoute
  bOthers ..> vLocation : der Umleitungsmeldung
  bExtensions ..> vMDM : MDM-Regeln
```

## Unterschiede zu MDM Baustellen

| Inhalt | MDM Baustellen 04-00-00 | BaustellenInfo digital 04-03-00 |
|---|---|---|
| Meldungen | einfache `OperatorAction`, `MaintenanceWorks`, `ConstructionWorks`, `RoadOrCarriagewayOrLaneManagement`, `SpeedManagement` | einfache `OperatorAction`, `MaintenanceWorks` (`roadMaintenanceType` nur `maintenanceWork`), `RoadOrCarriagewayOrLaneManagement` (`roadClosed`, `carriagewayClosures`), `ReroutingManagement` (`followLocalDiversion`) |
| `impactExtended/residualHeight` | ja | nein |
| `operatorActionExtended/minimumSpeedLimit` | ja | nein |
| `roadworksExtended/roadworksIdentifier` | ja | nein |
| `forVehiclesWithCharacteristicsOf/vehicleType` | nein (Fahrzeuggrenzen nur je Fahrstreifen über `laneRestriction`) | `car`, `lorry` |
| Abstände entlang eines linearen Elements | vom Anfang oder von einem Bezugspunkt | nur von einem Bezugspunkt |
| `ReroutingManagement` | nein | ja, über die Alternativroute verortet |

Die Fahrzeugtypen `car` und `lorry` behalten in v3.7 ihre Namen. MDM Baustellen kennt
`forVehiclesWithCharacteristicsOf` nicht; ein `roadClosed` aus einem MDM-Feed gilt daher immer für
alle Fahrzeuge. Alles, was beide Profile teilen, wird nach den [MDM-Regeln](mapping-mdm_de.md)
umgewandelt: Fahrstreifencodes, abgeleitete Meldungen, Geschwindigkeitsbeschränkungen, Kommentare,
Koordinaten und die Gesamtsituation. Die einzige Ausnahme ist die Tabelle der Maßnahmencodes
([Abbildung 20](mapping-mdm_de.md#einfache-operatoraction-abbildung-20)): BaustellenInfo digital
legt die Maßnahmencodes nicht fest, daher erhält eine einfache `OperatorAction` ihren Typ nur über
das Flag [`operator-action-fallback`](import-flags_de.md#operator-action-fallback); ohne das Flag
schlägt die Meldung fehl (`mdm.action-plan`).

## Alternativrouten

In diesem Profil ist eine `ReroutingManagement`-Meldung über die Alternativroute selbst verortet:
Ihr `groupOfLocations` enthält die Linien der Route, als ein `Linear` oder als
`NonOrderedLocationGroupByList` von Linien. In v3.7 ist der Ort einer Meldung der Ort, an dem die
Maßnahme gilt, und die Route ist die `alternativeRoute` der Meldung. Der Importer

1. verschiebt den Ort nach `alternativeRoute`, als ein `ItineraryByIndexedLocations`, dessen Orte
   die Linien der Route sind, von 1 an nummeriert;
2. verortet die Meldung über die Orte der anderen Meldungen der Situation, ohne Fahrstreifen: nicht
   die abgeleiteten Meldungen und nicht andere Umleitungsmeldungen. Meldungen am selben Ort zählen
   einmal, wie bei der [Gesamtsituation](mapping-mdm_de.md#gesamtsituation);
3. meldet die Verschiebung als Info (`rerouting.location`).

Eine `NonOrderedLocationGroupByList` hat keine Reihenfolge; die Route nimmt die Linien deshalb in
der Reihenfolge des Dokuments (Info `rerouting.location`). Eine Umleitungsmeldung, deren Situation
keine andere Meldung mit einem Ort hat, behält die Route als ihren Ort (Warnung
`rerouting.location`). Das Flag [`keep-rerouting-location`](import-flags_de.md#keep-rerouting-location)
schaltet die Verschiebung ab, für einen Feed, der seine Umleitungsmeldungen schon über die Sperrung
verortet.

| BaustellenInfo digital | v3.7 | Regel |
|---|---|---|
| `ReroutingManagement/groupOfLocations` | `alternativeRoute` (`ItineraryByIndexedLocations`) | Siehe oben. |
| die Orte der anderen Meldungen | `ReroutingManagement/locationReference` | Siehe oben. |
| `reroutingManagementType`, `signedRerouting`, `reroutingItineraryDescription` | dieselben | Kernregeln. |
| `forVehiclesWithCharacteristicsOf/vehicleType` `lorry` | `forVehiclesWithCharacteristicsOf/vehicleType` `lorry` | Kopiert: Die Alternativroute gilt für Lkw. |
| `commentExtended/commentType2` `routeRecommendation` | — | Verworfen (Info): v3.7 hat keinen solchen Kommentartyp. |

Die Gesamtsituation einer Situation lässt Alternativrouten aus, wenn sie ihren Ort aus den Meldungen
bildet.

Das RTTI-Profil behält eine Alternativroute nur mit einer Ortsangabe des Profils: Die Einschränkung
entfernt einen Ort der Route ohne eine solche und eine Route, die ohne Orte bleibt
(`profile.no-geometry`).

## Koordinaten

Feeds dieses Profils geben Koordinaten wie MDM-Feeds in UTM-Zone 32N an und nennen das System in
`srsName` womöglich mit eigenen Worten, zum Beispiel `ETRS89 EPSG 25832`. Das Flag
[`srs-name-aliases`](import-flags_de.md#srs-name-aliases) liest einen solchen Wert als das System,
das er meint; das Flag `source-crs` bestätigt das projizierte System:

```json
{
  "profile": "bid-roadworks-04-03-00",
  "flags": {
    "source-crs": "EPSG:25832",
    "srs-name-aliases": {"ETRS89 EPSG 25832": "EPSG:25832"}
  }
}
```

Das synthetische Beispiel `testdata/v2.3/bid-roadworks.xml` wird mit dieser Konfiguration
umgewandelt (`testdata/v2.3/bid-roadworks.config.json`); `testdata/v2.3/golden` enthält das
Ergebnis.
