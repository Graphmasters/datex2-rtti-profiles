# Profil `rtti-situation-v3.7`

English: [README.md](README.md)

Ein DATEX-II-v3.7-Profil für SituationPublication mit **Baustellen (auch Fahrstreifensperrungen),
Straßensperrungen, empfohlenen Alternativrouten sowie verkehrs- und sicherheitsrelevanten
Ereignissen** (Unfälle, Staus, Falschfahrer, Hindernisse, schlechte Straßen- oder
Wetterverhältnisse), erzeugt mit dem [DATEX II Webtool](https://webtool.datex2.eu/wizard). Es ist
frei von Lizenzbeschränkungen.

## Verbindliche und optionale RRPs

Verbindlich: Das Profil behält die Klassen und Attribute dieser RTTI Recommended Reference
Profiles (Delegierte Verordnung (EU) 2015/962, Situation), und was sie zur Pflicht machen, bleibt
Pflicht:

- Roadworks
- Lane closures
- Road closures
- Bridge closures
- Temporary traffic management measures

Deshalb braucht jede `VehicleCharacteristics` einen `vehicleType`: Eine Sperrung muss sagen, für
welche Fahrzeuge sie gilt.

Optional: Das Profil hat die Klassen und Attribute dieser RRPs, macht ein Attribut aber nur zur
Pflicht, wo das DATEX-II-Modell oder ein verbindliches RRP es tut:

- RTTI: Accidents and incidents; Traffic queues; Poor road conditions; Weather conditions affecting
  road surface and visibility
- SRTI, sicherheitsrelevante Verkehrsinformationen (Delegierte Verordnung (EU) 886/2013):
  Temporary slippery road; Animal, people, obstacles, debris on the road; Unprotected accident
  area; Short-term road works; Reduced visibility; Wrong-way driver; Unmanaged blockage of a road;
  Exceptional weather conditions

Die SRTI-RRPs machen `safetyRelatedMessage` und `trafficConstrictionType` zur Pflicht und lassen
`vehicleType` optional. In diesem Profil bleiben die ersten beiden optional, und `vehicleType`
bleibt Pflicht.

## Entstehung

1. **RRP-Auswahlen**, erzeugt von `scripts/webtool.sh rrp`: Wizard-Schritt 1 „V3.7 DATEX II“,
   Schritt 3 die RRPs, Schritt 4 die Ortsprofile *GML LineString*, *OpenLR Linear*, *Point by
   coordinates*, *OpenLR Point* und *GML multipolygon*. `selection-rrp.sel` enthält die
   verbindlichen RRPs, `selection-rrp-optional.sel` die optionalen.
2. **Breite Auswahl** (`selection-broad.sel`): die RRP-Auswahlen plus die Klassen und Attribute aus
   [`keep.txt`](keep.txt), angehakt in Wizard-Schritt 5. Wer eine Relation anhakt, bekommt alle
   Unterklassen ihres Ziels mit allen Attributen dazu; diese Auswahl ist deshalb viel zu groß
   (310 Klassen).
3. **Eingrenzen** (`selection.sel`): [`internal/tools/sel`](../../internal/tools/sel) behält jedes
   Element beider RRP-Auswahlen, fügt nur hinzu, was `keep.txt` nennt, und schaltet alles andere
   ab. Ein Attribut bekommt die Kardinalität der verbindlichen RRPs, sonst die des Modells; das
   Werkzeug listet die Kardinalitäten der optionalen RRPs, die es nicht übernimmt. Es prüft
   außerdem, dass Pflichtattribute, Ziele von Relationen und Oberklassen ausgewählt bleiben, und
   bricht ab, wenn der breiten Auswahl ein Element einer RRP-Auswahl fehlt.
4. **Schemas**: `selection.sel` ins Webtool hochgeladen, XML Schema und JSON Schema mit
   Definitionen erzeugt (`xsd/`, `json/`). `elements.txt` listet die ausgewählten Klassen und
   Attribute.
5. **Prüfungen**: [`checklist.txt`](checklist.txt) nennt, was der Importer schreibt, was die
   TISA-RTTI-Kriterien verlangen, die Klassen der verkehrs- und sicherheitsrelevanten Ereignisse,
   die erlaubten Namespaces und die ausgeschlossenen Klassen (ALERT-C, TPEG, lineare
   Referenzierung, Veranstaltungen, Meldungen ohne bestimmten Typ, Wechselverkehrszeichen,
   Vorgaben zur Winterausrüstung). `go test ./...` prüft `selection.sel` dagegen und gegen die
   Kardinalitäten der RRP-Auswahlen und hält `elements.txt` aktuell.

Neu erzeugen:

```bash
scripts/webtool.sh rrp profile/rtti-situation-v3.7   # nur wenn sich die Liste der RRPs ändert
go run ./internal/tools/sel -base profile/rtti-situation-v3.7/selection-rrp.sel \
  -optional profile/rtti-situation-v3.7/selection-rrp-optional.sel \
  -in profile/rtti-situation-v3.7/selection-broad.sel -keep profile/rtti-situation-v3.7/keep.txt \
  -out profile/rtti-situation-v3.7/selection.sel
scripts/webtool.sh generate profile/rtti-situation-v3.7/selection.sel profile/rtti-situation-v3.7
```

`scripts/webtool.sh generate` erzeugt die eingecheckten Schemas Byte für Byte neu (geprüft am
12.12.2026). Jeder Befehl von `scripts/webtool.sh` arbeitet in einem temporären Workspace des
Webtools und löscht ihn am Ende.

## Inhalt

Das Profil hat 107 Klassen in den Namespaces `com`, `loc`, `sit` und `rer`:

| Bereich | Klassen und Attribute |
|---|---|
| Meldungen | `ConstructionWorks`, `MaintenanceWorks`, `RoadOrCarriagewayOrLaneManagement`, `SpeedManagement`, `ReroutingManagement`, `GeneralNetworkManagement`, `GeneralInstructionOrMessageToRoadUsers`; `Accident`, `AbnormalTraffic`, `VehicleObstruction`, `AnimalPresenceObstruction`, `GeneralObstruction`, `EnvironmentalObstruction`, `InfrastructureDamageObstruction`, `DisturbanceActivity`, `Conditions`, `PoorEnvironmentConditions`, `WeatherRelatedRoadConditions`, `NonWeatherRelatedRoadConditions` |
| Kopf- und Meldungsdetails | `HeaderInformation`: `confidentiality`, `informationStatus`; `Situation`: `overallSeverity`; `SituationRecord`: `severity`, `safetyRelatedMessage`, `urlLink` (`urlLinkAddress`, `urlLinkDescription`, `urlLinkType`) |
| Baustellendetails | `actionPlanIdentifier`, `operatorActionStatus`, `urgentRoadworks`, `roadworksDurationClassification`, `roadworksScale`, `underTraffic`, `subjects`, `mobility` (`mobilityType`), `maintenanceVehicles` (`maintenanceVehicleActions`) |
| Ereignisdetails | `trafficConstrictionType`; `accidentType`, `collisionType`, `vehicleInvolved`; `abnormalTrafficType`, `queueLength`; der Typ jedes Hindernisses, jeder Aktivität und jedes Zustands, etwa `vehicleObstructionType` (`vehicleOnWrongCarriageway` für einen Falschfahrer) mit `involvedVehicleType`, `obstructionType` (`unprotectedAccidentArea`), `animalPresenceType`, `drivingConditionType`, `poorEnvironmentType`, `weatherRelatedRoadConditionType`, `nonWeatherRelatedRoadConditionType` |
| Auswirkung je Fahrstreifen | `Impact`: `numberOfLanesRestricted`, `numberOfOperationalLanes`, `residualLaneWidth`, `residualRoadWidth`, `capacityRemaining`; `Carriageway`: `originalNumberOfLanes`, `lane` (`laneNumber`, `laneUsage`) |
| Fahrzeugbeschränkungen | `forVehiclesWithCharacteristicsOf`: `vehicleType`, `loadType`, Gesamtgewicht, Höhe, Breite, Länge, höchste Achslast, Achsanzahl |
| Alternativrouten | `ReroutingManagement` (Routen in `alternativeRoute`, `destination`, beschilderte Umleitung) und die Erweiterung `ReroutingManagementEnhanced` aus Teil 8 (ursprüngliche und alternative Routen, Aufteilung nach Fahrzeugbedingung, Herkunfts-, Durchgangs- und Zielgebiet, `preventiveMeasure`) |
| Verknüpfung von Meldungen | `cause.managedCause` (eine abgeleitete Meldung verweist auf die auslösende Meldung), `situationSummary`, `relatedSituation` (eine Situation verweist auf eine verwandte Situation) |
| Ortsangaben | `LinearLocation` mit `gmlLineString` oder `openlrLinear`; `PointLocation` mit `pointByCoordinates` oder OpenLR-Punkt; `AreaLocation` mit `gmlMultiPolygon` (für Routing-Gebiete); `ItineraryByIndexedLocations`, `LocationGroupByList`, `SupplementaryPositionalDescription` (`lengthAffected`, `carriageway`, `roadInformation`, `sequentialRampNumber`, `infrastructureDescriptor`); `coordinatesForDisplay` |
| Zeit | `Validity` mit `overrunning`, Gesamtzeitraum, Gültigkeits- und Ausnahmezeiträumen mit `periodName`, wiederkehrenden Tageszeiten, Wochentagen und dem n-ten Vorkommen eines Wochentags im Monat (`InstanceOfDayWithinMonth`) |

Einige RRP-Elemente, die Feeds selten brauchen (etwa `Fault`, `Emissions`), bleiben im
Profil, weil das Eingrenzen nie RRP-Inhalte entfernt.

## JSON-Form

Ein DATEX-II-v3-JSON-Schema verpackt eine Eigenschaft in `{"<Präfix><Klasse>": {…}}`, wenn ihr Typ
im Schema-Satz Unterklassen hat. Für jede Eigenschaft dieses Profils sind die Schlüssel dieselben
wie im JSON Schema des gesamten DATEX-II-v3.7-Modells; ein JSON-Dokument ist also gegen beide
gültig. Nur die Typnamen der Erweiterungsplätze unterscheiden sich (`ExtensionTypeG` hier, eigene
Typen dort), bei gleichen Schlüsseln.

Geprüft mit den Beispielen in [`testdata/v3.7`](../../testdata/v3.7): Jede JSON-Datei ist gültig
gegen das JSON Schema dieses Profils, das JSON Schema des Gesamtmodells und das JSON Schema, das
[datex2-xml2json](https://github.com/datex2-tools/datex2-xml2json) mitbringt; jede XML-Datei ist
gültig gegen das XML Schema dieses Profils und des Gesamtmodells.

Zwei Kodierungsregeln, die das JSON Schema allein nicht zeigt:

- Ein Element ohne `xsi:type` hat die im XML Schema deklarierte Klasse; in JSON bekommt es trotzdem
  den Wrapper-Schlüssel dieser Klasse (`{"comDayWeekMonth": {…}}`).
- Ein mehrsprachiger Text ist in XML `<values><value lang="en">…</value></values>` und in JSON
  `"values": [{"value": "…", "lang": "en"}]`.
