# Das Profil `rtti-situation-v3.7`

English: [The profile `rtti-situation-v3.7`](profile.md)

`rtti-situation-v3.7` ist ein DATEX-II-v3.7-Profil für SituationPublication mit **Baustellen (auch
Fahrstreifensperrungen), Straßensperrungen, empfohlenen Alternativrouten sowie verkehrs- und
sicherheitsrelevanten Ereignissen** wie Unfällen, Staus, Falschfahrern, Hindernissen und
schlechten Straßen- oder Wetterverhältnissen. Es ist mit dem
[DATEX II Webtool](https://webtool.datex2.eu/wizard) erzeugt und frei von Lizenzbeschränkungen. Das
Repository enthält es in `profile/rtti-situation-v3.7/`: die Auswahldateien des Webtools, das XML
Schema (`xsd/`) und das JSON Schema (`json/`).

## Warum dieses Profil

Diensteanbieter, die Verkehrsdaten von Straßenbehörden übernehmen, verlangen DATEX II v3 nach den
EU Recommended Reference Profiles (RRP) der RTTI-Verordnung, mit Polylinien oder OpenLR als
Ortsangabe, Auswirkungen je Fahrstreifen und Fahrzeugklassen (siehe
[TISA RTTI 5-Star Rating](tisa_de.md)). Das Profil fasst, was Baustellen- und
Verkehrsmeldungs-Feeds tragen, in einer SituationPublication zusammen:

- **Ein Profil für Teil 3 und Teil 8.** In v3.7 ist die erweiterte Umleitung aus Teil 8
  (`ReroutingManagementEnhanced`) keine eigene Publikation: Sie hängt an jeder Meldung zum
  Verkehrsmanagement (`_networkManagementExtension/reroutingManagementEnhanced`). Baustellen,
  Sperrungen, Alternativrouten aus Teil 3 und die Routenstrategien aus Teil 8 passen deshalb in ein
  Profil. Das deutsche v3-Profil „DATEX II Profil Strategien“ hängt die erweiterte Umleitung genauso
  an eine Meldung zum Verkehrsmanagement, enthält aber nur Routenstrategien
  ([Vergleich](strategien_de.md)).
- **Kein eigenes RRP für Alternativrouten.** Das RRP „Temporary traffic management measures“
  deckt `ReroutingManagement` mit Alternativrouten ab; „Traffic circulation plans“ ist nicht
  ausgearbeitet. Das Profil nimmt die Alternativrouten deshalb aus diesem RRP und ergänzt die
  Erweiterung aus Teil 8.
- **Verkehrs- und sicherheitsrelevante Ereignisse.** Neben den RRPs für Baustellen und Sperrungen
  enthält das Profil die RTTI-RRPs Accidents and incidents, Traffic queues, Poor road conditions
  und Weather conditions affecting road surface and visibility sowie alle acht RRPs der
  SRTI-Verordnung (Delegierte Verordnung (EU) 886/2013): Temporary slippery road; Animal, people,
  obstacles, debris on the road; Unprotected accident area; Short-term road works; Reduced
  visibility; Wrong-way driver; Unmanaged blockage of a road; Exceptional weather conditions. Ein
  Feed kann so Baustellen, Sperrungen und Verkehrsmeldungen tragen, und `safetyRelatedMessage`
  kennzeichnet eine sicherheitsrelevante Meldung. Veranstaltungen (`PublicEvent`) und Meldungen
  ohne bestimmten Typ (`GenericSituationRecord`) fehlen.
- **Verortung wie in der TISA-Bewertung.** Nur Ortsangaben ohne Location-Tabelle, mit
  geodätischen Koordinaten (ETRS89 oder WGS84): Koordinaten, OpenLR und Polylinien als
  GML-Linestrings, wie die TISA-Bewertung sie nennt, und GML-Multipolygone für die Routing-Gebiete
  von Alternativrouten. ALERT-C (TMC) fehlt: Die Bewertung nennt es für vier Sterne, es braucht
  aber die Location-Tabellen des Herausgebers. TPEG-Loc fehlt: Es braucht keine Tabelle, die
  Bewertung nennt es aber nicht. Lineare Referenzierung fehlt: Sie braucht das Straßennetz des
  Herausgebers.
- **Mehr als die TISA-Bewertung.** Die TISA-Bewertung deckt Geschwindigkeitsbeschränkungen,
  Baustellen und Straßensperrungen ab. Alternativrouten und die verkehrs- und
  sicherheitsrelevanten Ereignisse gehen darüber hinaus.

## Entstehung

1. **RRP-Auswahl** (`selection-rrp.sel`, erzeugt von `scripts/webtool.sh rrp`): Wizard-Schritt 1
   „V3.7 DATEX II“, Schritt 3 die RTTI Recommended Reference Profiles (Delegierte Verordnung (EU)
   2015/962, Situation) *Roadworks*, *Lane closures*, *Road closures*, *Bridge closures*,
   *Temporary traffic management measures*, *Accidents and incidents*, *Traffic queues*, *Poor road
   conditions* und *Weather conditions affecting road surface and visibility* sowie alle acht SRTI
   Recommended Reference Profiles (Delegierte Verordnung (EU) 886/2013, Situation), Schritt 4 die
   Ortsprofile *GML LineString*, *OpenLR Linear*, *Point by coordinates*, *OpenLR Point* und *GML
   multipolygon*.
2. **Breite Auswahl** (`selection-broad.sel`): die RRP-Auswahl plus die Klassen und Attribute aus
   `keep.txt`, angehakt in Wizard-Schritt 5. Wer eine Relation anhakt, bekommt alle Unterklassen
   ihres Ziels mit allen Attributen dazu; diese Auswahl ist deshalb viel zu groß (310 Klassen).
3. **Eingrenzen** (`selection.sel`): Das Werkzeug `internal/tools/sel` behält jedes Element der
   RRP-Auswahl, fügt nur hinzu, was `keep.txt` nennt, und schaltet alles andere ab. Es prüft
   außerdem, dass Pflichtattribute, Ziele von Relationen und Oberklassen ausgewählt bleiben, und
   bricht ab, wenn der breiten Auswahl ein Element der RRP-Auswahl fehlt.
4. **Schemas**: `selection.sel` ins Webtool hochgeladen, XML Schema und JSON Schema mit
   Definitionen erzeugt. `elements.txt` listet die ausgewählten Klassen und Attribute.
5. **Prüfungen**: `checklist.txt` nennt, was der Importer schreibt, was die TISA-Kriterien
   verlangen, die Klassen der verkehrs- und sicherheitsrelevanten Ereignisse, die erlaubten
   Namespaces und die ausgeschlossenen Klassen. `go test ./...` prüft
   `selection.sel` dagegen und hält `elements.txt` aktuell.

Neu erzeugen:

```bash
scripts/webtool.sh rrp profile/rtti-situation-v3.7   # nur wenn sich die Liste der RRPs ändert
go run ./internal/tools/sel -base profile/rtti-situation-v3.7/selection-rrp.sel \
  -in profile/rtti-situation-v3.7/selection-broad.sel -keep profile/rtti-situation-v3.7/keep.txt \
  -out profile/rtti-situation-v3.7/selection.sel
scripts/webtool.sh generate profile/rtti-situation-v3.7/selection.sel profile/rtti-situation-v3.7
```

`scripts/webtool.sh generate` erzeugt die eingecheckten Schemas Byte für Byte neu. Jeder Befehl
von `scripts/webtool.sh` arbeitet in einem temporären Workspace des Webtools und löscht ihn am
Ende.

## Inhalt

106 Klassen in den Namespaces `com`, `loc`, `sit` und `rer`. Das
[DATEX-II-v3.7-Modell](models-v3.7_de.md) zeigt sie als UML-Klassendiagramme.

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

Einige RRP-Elemente, die Baustellendaten selten brauchen (etwa `Fault`, `Emissions`), bleiben im
Profil, weil das Eingrenzen nie RRP-Inhalte entfernt.

## JSON-Form

Ein DATEX-II-v3-JSON-Schema verpackt eine Eigenschaft in `{"<Präfix><Klasse>": {…}}`, wenn ihr Typ
im Schema-Satz Unterklassen hat. Für jede Eigenschaft dieses Profils sind die Schlüssel dieselben
wie im breiten DATEX-II-v3.7-JSON-Schema; ein JSON-Dokument ist also gegen beide gültig. Nur die
Typnamen der Erweiterungsplätze unterscheiden sich (`ExtensionTypeG` hier, eigene Typen dort), bei
gleichen Schlüsseln.

Die Beispiele in `testdata/v3.7` prüfen das: Jede JSON-Datei ist gültig gegen das JSON Schema
dieses Profils, das JSON Schema des Gesamtmodells und das JSON Schema, das
[datex2-xml2json](https://github.com/datex2-tools/datex2-xml2json) mitbringt; jede XML-Datei ist
gültig gegen das XML Schema dieses Profils und des Gesamtmodells.

Zwei Kodierungsregeln, die das JSON Schema allein nicht zeigt:

- Ein Element ohne `xsi:type` hat die im XML Schema deklarierte Klasse; in JSON bekommt es trotzdem
  den Wrapper-Schlüssel dieser Klasse (`{"comDayWeekMonth": {…}}`).
- Ein mehrsprachiger Text ist in XML `<values><value lang="en">…</value></values>` und in JSON
  `"values": [{"value": "…", "lang": "en"}]`.
