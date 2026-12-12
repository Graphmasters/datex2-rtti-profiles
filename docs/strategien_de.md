# Vergleich mit dem „DATEX II Profil Strategien“

English: [Comparison with "DATEX II Profil Strategien"](strategien.md)

Das „DATEX II Profil Strategien“ (Dokumentationsversion 01-00-00) ist das deutsche DATEX-II-v3-Profil
für Routenstrategien und Alternativrouten. Es beruht auf DATEX II 3.4 und der erweiterten Umleitung
aus CEN/TS 16157-8, ergänzt projektspezifische Erweiterungen und entwickelt das Strategiemodell des
MDM weiter. Profil und Schemas werden auf der Mobilithek angeboten.

Diese Seite vergleicht seine Schemas Klasse für Klasse mit `rtti-situation-v3.7` und prüft jeden
Unterschied am ganzen DATEX-II-v3.7-Modell: Fehlt ein Attribut in v3.7, oder ist es nur für dieses
Profil nicht ausgewählt?

## Auf einen Blick

| | DATEX II Profil Strategien | `rtti-situation-v3.7` |
|---|---|---|
| DATEX-II-Version | 3.4 | 3.7 |
| Inhalt | Routenstrategien und Alternativrouten, Kapazitätsmaßnahmen, ÖPNV und Parken am Ende einer Route | Baustellen, Fahrstreifensperrungen, Straßensperrungen, Geschwindigkeitsbeschränkungen, Alternativrouten, verkehrs- und sicherheitsrelevante Ereignisse |
| Meldungstypen | nur `GeneralNetworkManagement` | `ConstructionWorks`, `MaintenanceWorks`, `RoadOrCarriagewayOrLaneManagement`, `SpeedManagement`, `ReroutingManagement`, `GeneralNetworkManagement`, `GeneralInstructionOrMessageToRoadUsers` und die Meldungen verkehrs- und sicherheitsrelevanter Ereignisse, etwa `Accident`, `AbnormalTraffic`, `VehicleObstruction` und `WeatherRelatedRoadConditions` |
| Ortsangaben | Koordinaten, GML-Linestring, OpenLR (Linien, Punkte, Flächen), ALERT-C, lineare Referenzierung, benannte Gebiete, Verweise auf vordefinierte Orte | Koordinaten, GML-Linestring, GML-Multipolygon, OpenLR-Linie und -Punkt |
| Weitere Daten | Reisezeiten und Verkehrslage einer Route (Namensraum `roadTrafficData`) | — |
| Delta-Lieferungen | ein zweiter Schemasatz mit dem MessageContainer von Exchange 2020 | nur die Payload |

Beide Profile haben 37 Aufzählungen gemeinsam, mit denselben Werten.

## Die Meldung

Strategien hat einen Meldungstyp: ein `GeneralNetworkManagement` mit
`generalNetworkManagementType` `other`. Seine Erweiterung enthält die Routen. Das Schema verlangt
eine Ortsangabe für die Meldung; das Strategien-Dokument empfiehlt dafür das grobe Gebiet der
Strategie (einen Stadtteil oder ein Bundesland, als Geofence nutzbar) oder noch einmal die
Hauptroute. `complianceOption` sagt, ob die Maßnahme verpflichtend, empfohlen oder nur zur
Information ist.

`rtti-situation-v3.7` erlaubt dieselbe Meldung und denselben Platz für die Routen; der Importer bildet
StrategicRouting 01-00-00 so ab ([StrategicRouting abbilden](mapping-strategic-routing_de.md)). Es
hat außerdem die Meldungen für Baustellen, Sperrungen, Geschwindigkeitsbeschränkungen, die
Alternativrouten aus Teil 3 und verkehrs- und sicherheitsrelevante Ereignisse, die Strategien nicht
hat.

Der Pfad zu den Routen unterscheidet sich. In DATEX II 3.4 ist die erweiterte Umleitung technisch
eine Erweiterung: `_networkManagementExtension` verpackt sie in `networkManagementExtendedRerouting`,
und die deutschen Ergänzungen stehen in weiteren Erweiterungsklassen. In v3.7 enthält
`_networkManagementExtension` direkt `reroutingManagementEnhanced`, und die meisten deutschen
Ergänzungen sind reguläre Attribute.

```mermaid
flowchart LR
  subgraph S34["Strategien, DATEX II 3.4"]
    a1["GeneralNetworkManagement"] -- "_networkManagementExtension" --> a2["networkManagementExtendedRerouting"]
    a2 --> a3["ReroutingManagementEnhanced"]
    a3 -- "_reroutingManagementEnhancedExtension" --> a4["ReroutingManagementEnhExt"]
  end
  subgraph S37["rtti-situation-v3.7"]
    b1["Meldung zum Verkehrsmanagement"] -- "_networkManagementExtension" --> b3["ReroutingManagementEnhanced"]
  end
```

## Alternativrouten

Die Tabelle zeigt, wo der Inhalt von Strategien in v3.7 steht und ob `rtti-situation-v3.7` ihn
enthält.
„Erweiterung“ kennzeichnet eine deutsche Erweiterungsklasse von DATEX II 3.4.

| Strategien (3.4) | v3.7 | In diesem Profil |
|---|---|---|
| `nameOfReroutingManagement`; Erweiterung `typeOfRerouting` | `name`; `type` (dieselben Werte) | ja |
| `preventiveMeasure` (Pflicht) | `preventiveMeasure` (optional) | ja |
| `routingOrigin` (Fläche, Punkt oder Linie), `routingDestination` (Fläche oder Punkt) | `routingOrigin`, `routingDestination` als `Location`; neu: `routingThrough` | ja |
| `alternativeRoute` (mindestens eine), `originalRoute` | `alternativeRoute` (optional), `originalRoute` | ja |
| Route: `nameOfRoute`, `signedRerouting`, `entry`, `exit`, `roadOrJunctionNumber`, `itinerary` (Pflicht), `routeAllocation`; Erweiterung `routeClosed` | dieselben (`itinerary` optional) | ja |
| Route: `routeLength`, `travelTimeData`, `trafficStatus` | dieselben | nein |
| Erweiterung der Route: `isPublicTransportRoute`, `priorityIndex`, `troReference`, `capacitiesAvailable`, `trafficConstriction`, `ptRouteSchedule` | dieselben, `capacityAvailable` | nein |
| Erweiterung der Route: `specificRouteDestination` (mit Parken und ÖPNV-Fahrplänen) | `specificDestinationFacility` | nein |
| `routeCapacityManagementMeasure` mit `trafficSignal`; Erweiterung `affectedLocation` und weitere Maßnahmentypen | `capacityManagementMeasure` (`measure` und `action`; die meisten deutschen Werte sind dort Standardwerte) mit `affectedLocation` und `trafficSignal` | nein |
| Zuordnung: `routeProportion`, `complianceOptionOverride` | dieselben | ja |
| Zuordnung: `reroutingAdvice` (höchstens einer; Erweiterungswert `stayOnOriginalRoute`) | `reroutingAdvice` (mehrere, `ReroutingAdviceTypeEnum`, ohne `stayOnOriginalRoute`) | ja; `stayOnOriginalRoute` nur als `_extended` |
| Zuordnung: `validForVehiclesWithCharacteristics`, `validForVehiclesWithoutCharacteristics` | `BasicAllocation` mit einer `VehicleCondition` (`negate` für „ohne“) | ja |
| Erweiterung der Zuordnung: Nutzergruppen, Verkehrsarten (jeweils zugelassen oder ausgeschlossen), Mindestbesetzung der Fahrzeuge | `UserCondition`, `TrafficTypeCondition`, `OccupantCondition`, verknüpft durch `ConditionSet` | nein |
| Erweiterung `operatorInformationExchange` (Freitext zwischen Betreibern), `reroutingItineraryDescription`, Erweiterung der Route `impact` | keine Entsprechung (eine Route hat `routeDelays` und `abnormalTraffic`) | — |

v3.7 hat in `_networkManagementExtension` außerdem `capacityManagement` neben
`reroutingManagementEnhanced`: Kapazitätsmaßnahmen ohne Route. Dieses Profil wählt es nicht aus.

## Attribute von Situation, Meldung und gemeinsamen Klassen

In beiden: `Situation/relatedSituation`. Das Strategien-Dokument verknüpft damit eine Strategie
zum Beispiel mit einer Baustellen-Situation. Ebenfalls in beiden: `SituationRecord/urlLink`,
`HeaderInformation/confidentiality`, `Validity/overrunning` und `Period/periodName`.

Nur in Strategien. Alle sind Attribute von v3.7, die dieses Profil nicht auswählt:

- `Situation`: `informationManager`;
- `Cause`: `detailedCauseType`, die lange Liste der Ursachen; `Impact`: `delays`;
- `SituationRecord`: `nonGeneralPublicComment`; `NetworkManagement`:
  `automaticallyInitiated`, `placesAtWhichApplicable`; `OperatorAction`: `actionOrigin`;
- `HeaderInformation`: `allowedDeliveryChannel`; `Source`: `sourceType`,
  `sourceCountry`, `reliable`;
- `Period`: besondere Tage und Feiertage.

Nur in `rtti-situation-v3.7`: `Situation/situationSummary`, `situationVersionTime` und
`overallSeverity`, `SituationRecord/severity` und `impact` mit den Auswirkungen je Fahrstreifen, und
die Angaben zur Baustelle.

Strenger in `rtti-situation-v3.7`: Jede `VehicleCharacteristics` braucht einen `vehicleType`. Das
stammt aus den RTTI-Referenzprofilen für Baustellen und Sperrungen: Eine Sperrung sagt, für welche
Fahrzeuge sie gilt. Strategien erlaubt auch eine Bedingung allein über die Ladung oder das Gewicht.

## Ortsangaben

Strategien erlaubt zusätzlich zu den Ortsangaben dieses Profils:

- ALERT-C, Methoden 2 und 4;
- lineare Referenzierung (`PointAlongLinearElement`, `LinearWithinLinearElement`, lineare Elemente
  über Code, Punkte oder Linestring) und `SingleRoadLinearLocation`;
- benannte Gebiete (`NamedArea`, `NutsNamedArea`, `IsoNamedArea`) und OpenLR-Flächen (Kreis,
  Rechteck, Raster, Polygon, geschlossene Linie);
- Verweise auf vordefinierte Orte (`LocationByReference`, `ItineraryByReference`,
  `LocationGroupByReference`) und `ExternalReferencing`;
- die Genauigkeit von Koordinaten und weitere Lagebeschreibungen (zum Beispiel
  `positionOnCarriageway`).

Beide Profile haben `coordinatesForDisplay` und `sequentialRampNumber`.

Das Strategien-Dokument empfiehlt GML-Linestrings oder OpenLR. Dieses Profil lässt die übrigen
Ortsangaben weg, weil Diensteanbieter sie ohne die Location-Tabellen oder das Straßennetz des
Herausgebers nicht nutzen können ([Das Profil](profile_de.md)).

## Regeln des Strategien-Dokuments

Das Strategien-Dokument legt Regeln fest, die seine Schemas nicht ausdrücken können:

- Gibt es nur eine Route, steht sie als Alternativroute da, ohne Hauptroute.
- Routennamen folgen einem Schema aus Land, Region, Nummer der Strategie und einem optionalen Zusatz
  für Hauptroute, Alternativroute oder Sonstiges wie ein zu meidendes Gebiet (zum Beispiel
  `DE-BY-005H`; auf Autobahnen ist die Region die Verkehrszentrale oder eine Niederlassung der
  Autobahn GmbH, zum Beispiel `DE-05056A5`).
- Der `nationalIdentifier` eines Datengebers ist `DE-NAP-<Organisation>`; das ältere `DE-MDM-…`
  bleibt gültig.
- Länder sind Codes nach ISO 3166-1 Alpha-2 in Großbuchstaben, Sprachen Codes nach ISO 639-1 in
  Kleinbuchstaben.
- Freitext-Kommentare werden sparsam verwendet.

## Folgen

- **Umwandeln.** `datex2convert` liest nur DATEX II v2.3, nicht Strategien. Eine Umwandlung von 3.4
  nach v3.7 würde vor allem Attribute umbenennen und aus den Erweiterungsklassen herausholen
  (Tabelle oben). Nach `rtti-situation-v3.7` gingen dabei verloren: Kapazitätsmaßnahmen,
  ÖPNV-Fahrpläne, besondere Ziele und Parken, die Bedingungen für Nutzergruppen, Verkehrsarten und
  Besetzung, Reisezeiten, Verkehrslage und die oben genannten Ortsangaben.
- **Das Profil erweitern.** Die Bedingungen der Zuordnung und die Kapazitätsmaßnahmen sind je
  einige Klassen. Reisezeiten und Verkehrslage brauchen den Namensraum `roadTrafficData`.
