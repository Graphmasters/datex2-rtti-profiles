# Änderungsprotokoll

English: [CHANGELOG.md](CHANGELOG.md)

## v0.2.0 (Vorabversion)

Das Go-Modul ist weiterhin in Entwicklung: Spätere Versionen können bis v1 inkompatible Änderungen an der
API enthalten. Diese Version ändert die API nicht, aber die Profilprüfungen sind strenger.

- `datex2convert -check` prüft Dokumente in DATEX II v2 und v3.7 gegen ein Profil, ohne sie umzuwandeln.
- Die Profilprüfungen (`profile.Check`, `rtti.Check`, `input.*`) melden jetzt auch einen Wert, der gar kein
  Wert der Aufzählung ist, wenn das Profil die Aufzählung nicht einschränkt. `Restrict` entfernt ihn.
- Das veröffentlichte Go-Modul enthält Mermaid und highlight.js nicht mehr, die ein Drittel seiner Größe
  ausmachten. Vite bündelt sie aus npm, wenn die Dokumentationsseite gebaut wird (`docs/web`), und eine
  Seite lädt nur die Teile, die sie braucht.
- Die DATEX-II-Schemas, der Codegenerator und die Schematests sind ein eigenes Go-Modul, `schemas`, und
  nicht mehr Teil des veröffentlichten Moduls. `go generate ./...` wird in `schemas/` ausgeführt.

## v0.1.0 (Vorabversion)

Erste Version mit Tag. Das Go-Modul ist in Entwicklung: Spätere Versionen können bis v1 inkompatible
Änderungen an der API enthalten.

### Profil

- DATEX-II-v3.7-Profil `rtti-situation-v3.7` für Baustellen, Sperrungen, Alternativrouten sowie
  verkehrs- und sicherheitsrelevante Ereignisse. Es ist mit dem DATEX II Webtool erstellt, aus den
  Recommended Reference Profiles (RRPs) von RTTI und von sicherheitsrelevanten
  Verkehrsinformationen (SRTI) und der erweiterten Umleitung aus Teil 8. Ortsangaben sind
  Koordinaten, GML-Linestrings, OpenLR und, für Routing-Gebiete, GML-Multipolygone. Ausgerichtet
  auf das TISA RTTI 5-Star Rating; frei von Lizenzbeschränkungen.
- Das Profil hat die optionalen Attribute `Situation/relatedSituation` (ein Verweis auf eine
  verwandte Situation) und `ReroutingManagementEnhanced/preventiveMeasure`, die auch das deutsche
  Profil „DATEX II Profil Strategien“ nutzt. Der Importer übernimmt ein `relatedSituation` aus v2.
- Das Profil hat außerdem die optionalen Attribute `HeaderInformation/confidentiality`,
  `Situation/overallSeverity`, `SituationRecord/urlLink`, `Roadworks/mobility`,
  `Validity/overrunning`, `Period/periodName`, `Location/coordinatesForDisplay` und
  `SupplementaryPositionalDescription/sequentialRampNumber`, damit die Beschränkung auf das Profil
  diese Inhalte von v2-Feeds behält.
- Das Profil enthält die RTTI-RRPs Accidents and incidents, Traffic queues, Poor road conditions
  und Weather conditions affecting road surface and visibility sowie alle acht SRTI-RRPs
  (Delegierte Verordnung (EU) 886/2013). Die Beschränkung behält daher Unfälle, Staus, Hindernisse,
  Falschfahrer und schlechte Straßen- oder Wetterverhältnisse;
  `SituationRecord/safetyRelatedMessage` kennzeichnet eine sicherheitsrelevante Meldung.
  Veranstaltungen (`PublicEvent`) und `GenericSituationRecord` fehlen. Das Profil hat außerdem
  `Conditions/drivingConditionType` für die schlechten Fahrbedingungen aus MDM Verkehrsmeldungen.
- Verbindlich sind nur die fünf RTTI-RRPs für Baustellen und Sperrungen: Was sie zur Pflicht
  machen, bleibt Pflicht, etwa `vehicleType` in `VehicleCharacteristics`. Die übrigen RRPs sind
  optionaler Inhalt: Das Profil hat ihre Klassen und Attribute, aber nicht ihre Pflichtattribute.
  `safetyRelatedMessage` und `trafficConstrictionType`, die die SRTI-RRPs verlangen, bleiben daher
  optional.

### Go-Modul

- `datex2v3`: Structs für DATEX II v3.7, XML-Decoder und -Encoder mit festen Namespace-Präfixen,
  JSON-Decoder und -Encoder; `datex2v3/rtti` schränkt eine Payload auf das Profil ein und prüft sie.
  Die Einschränkung entfernt auch optionale Elemente und Listeneinträge, die sie ohne Inhalt
  zurücklässt, etwa eine Erweiterung, die nur ein entferntes Attribut enthielt.
- `datex2v2`: Structs für DATEX II v2, XML-Decoder und -Encoder, für das Grundmodell und die deutschen
  Profile MDM Baustellen 04-00-00, MDM Verkehrsmeldungen 01-00-00, BaustellenInfo digital 04-03-00
  und StrategicRouting 01-00-00; `datex2v2/profile` prüft ein Dokument gegen sein Profil und nennt
  die DATEX-II-Version, auf der jedes Profil aufbaut (`BaseVersion`). Die
  Decoder beider Pakete lehnen die Zahlen `NaN` und `INF` ab, die `xs:float` erlaubt, die aber kein
  Attribut verwenden kann (`decode.bad-value`).
- `importer`: ein strenger Importer von v2 nach v3.7 mit einem Profil je Feed und Flags je Feed,
  die Dritte erweitern können. Flags: `source-crs`, `point-coordinates-crs`, `srs-name-aliases`,
  `operator-action-fallback`, `validity-status`, `roadworks-duration`,
  `linear-extension-pos-list`, `zero-section-whole-element`, `keep-rerouting-location`,
  `route-weight-scale`, `deduplicate-ids`, `simplify-lines` (Douglas-Peucker, nur auf Wunsch).
  MDM-Fahrstreifencodes werden Fahrstreifennummern und abgeleitete Meldungen für
  Fahrstreifensperrungen, Straßensperrungen, Wechselverkehr und Gegenverkehr auf der
  Gegenfahrbahn. Ein Stützpunkt einer Linie, der dem Stützpunkt davor gleicht, entfällt, auch wenn
  erst das Runden auf 7 Nachkommastellen zwei Stützpunkte, die weniger als etwa 1 cm
  auseinanderliegen, gleich macht (`coords.repeated-vertex`).
- Der Importer macht aus einer Woche des Monats in v2 das n-te Vorkommen eines Wochentags
  (`InstanceOfDayWithinMonth`) und behält `trafficConstrictionType` bei Verkehrselement-Meldungen.
  Aus dem MDM-Attribut `minLaneWidth` macht er `residualLaneWidth`. Ohne lesbaren
  MDM-Fahrstreifencode wird ein gesperrter Standstreifen zu einer `lane` mit `laneUsage`
  `hardShoulder`, und `lanesRestricted` `false` wird zu `numberOfLanesRestricted` 0. Der Importer
  meldet die Fahrstreifen-Attribute, die er nicht umwandeln kann, und `minimumSpeedLimit` mit dem
  Grund, warum er sie verwirft. Im Profil BaustellenInfo digital sagt der Fehler zu einer einfachen
  `OperatorAction`, dass das Profil keine Maßnahmencodes hat. Die Straßennamen und -nummern der
  linearen Referenzierung schreibt der Importer auch in die Straßeninformation des Orts, damit die
  auf das Profil beschränkte Ausgabe sie behält, zum Beispiel bei MDM Verkehrsmeldungen. Die
  Vertraulichkeitswerte `restrictedToAuthoritiesTrafficOperatorsAndPublishers` und
  `restrictedToAuthoritiesTrafficOperatorsAndVms` aus v2, die v3.7 nicht hat, werden zu
  `_extended` mit dem Wert aus v2. Ein `TrafficSignalManagement` aus StrategicRouting wird ein
  `CapacityManagement` von v3.7 mit einer Signalmaßnahme, und das `additionalManagement` einer Route
  wird zu Kapazitätsmaßnahmen der Route. Das RTTI-Profil lässt beides weg.
- Der Importer codiert die Typen um, die v3.7 nicht hat, wie der offizielle
  [Leitfaden zur Konvertierung von v2.3 nach v3](https://docs.datex2.eu/user-guide/Conversionv2_v3/):
  Unfall- und Kollisionstypen, Fahrzeug- und allgemeine Hindernisse, `slipperyRoad`,
  `RoadsideServiceDisruption` und `CarParks`. Ein solcher Wert war bisher ein Fehler und verhinderte
  die Ausgabe des ganzen Dokuments. Er übernimmt außerdem die SRTI-Kennzeichnung
  `safetyRelatedMessage` und die Lage auf der Fahrbahn.
- Ein Gesamtgewicht bekommt das Pflichtattribut `typeOfWeight` `actual`; bisher wurde es leer
  geschrieben, und die Ausgabe war ungültig. Fahrzeugmerkmale einer Maßnahme ohne Fahrzeugtyp
  bekommen `anyVehicle`, damit das RTTI-Profil eine Beschränkung wie „gesperrt über 7,5 t“ behält.
- Ein `causeType`, den v3.7 nicht hat, etwa `congestion`, wird `_extended` mit dem Wert aus v2 statt
  eines Fehlers.
- Neue `on-error`-Strategie `drop-record`: Sie lässt nur die Meldungen mit einem Fehler weg, samt den
  aus ihnen abgeleiteten. `datex2convert -on-error` setzt die Strategie auf der Kommandozeile.
- `exporter`: wandelt v3.7 zurück in DATEX II v2 von MDM Baustellen 04-00-00, begrenzt auf Baustellen und
  Sperrungen. Ein MDM-Feed, der über v3.7 gelaufen ist, kommt ohne ALERT-C zurück, das das
  Profildokument verlangt, das Schema aber nicht; in einer künftigen Version des Profils wird es
  voraussichtlich optional. Der Exporter meldet, was die Eingabe verliert, behandelt einen Verlust, der die Aussage einer Meldung ändern
  würde, als Fehler, schreibt abgeleitete Meldungen in ihre Quelle zurück und gibt nur Dokumente aus,
  die das Profil einhalten. Eine weitere Version des Profils ist ein weiterer Eintrag in seiner Tabelle
  der Ziele. `datex2convert -export` führt ihn auf der Kommandozeile aus.
- Der Importer führt den originalen MDM-Fahrstreifencode in `impact/_impactExtension` mit, im
  vollständigen Modell und im RTTI-Profil, für MDM Baustellen und BaustellenInfo digital. Die Info zum
  gelesenen Code hat jetzt den Code `lanes.decoded` statt `convert.dropped-member`.
- `datex2v2.EncodeXML` schreibt v2-Dokumente, und `profile.Restrict` beschränkt sie auf ein Profil.
- Die Prüfung von v2-Dokumenten gegen ein Profil (`input.*`) meldet jetzt auch Aufzählungswerte, die das
  Profil nicht erlaubt. Das war dokumentiert, geschah aber nie.
- Der Importer schreibt keinen leeren `impact` mehr, wenn der `impact` in v2 nur
  `originalNumberOfLanes` enthielt.
- `geo`: Lesen von `srsName` und Umrechnung von UTM-Koordinaten in Breite und Länge.
- `diag`: der Importbericht.
- `cmd/datex2convert`: Kommandozeilen-Konverter von v2-XML nach v3.7-XML oder -JSON. Eingaben
  dürfen gzip-komprimiert sein, erkannt an ihren ersten Bytes; `-gzip` komprimiert die Ausgabe.

### Dokumentation

- Dokumentationsseite auf Englisch und Deutsch: das Profil, die TISA-Kriterien, die es abdeckt,
  UML-Klassendiagramme beider Modelle, die Abbildung jedes v2-Profils auf v3.7, die Import-Flags,
  der Kommandozeilen-Konverter und die Architektur des Moduls.
- Ein Vergleich des Profils mit dem deutschen v3-Profil „DATEX II Profil Strategien“ (DATEX II
  3.4) für Routenstrategien.
- Die deutschen Profile nennen ihre DATEX-II-Basisversion: v2.3 für MDM Baustellen 04-00-00 und
  BaustellenInfo digital 04-03-00, v2.1 für MDM Verkehrsmeldungen 01-00-00 und v2.0 für
  StrategicRouting 01-00-00. Das Modul liest sie alle mit dem v2.3-Modell. Eine erzeugte Tabelle
  auf der Seite zum DATEX-II-v2-Modell vergleicht jedes Profil mit dem Schema von v2.3, und ein Test
  prüft, dass sie nur in ihren Erweiterungen davon abweichen.
- Die Kernregeln beschreiben, was sich zwischen DATEX II v2.0, v2.1 und v2.3 unterscheidet (OpenLR,
  Erweiterungsplätze, Einschränkungen, Richtungswinkel) und wie der Importer damit umgeht.
- Die Seite nutzt das Theme „readthedocs“; Codebeispiele hebt ein mitgeliefertes highlight.js
  hervor.
- Die ganze Dokumentation als eine PDF je Sprache, im Docs-Workflow mit Chromium gedruckt und von
  jeder Seite verlinkt.

### Abhängigkeiten

- `golang.org/x/text` v0.14.0 → v0.41.0 (GO-2026-5970 / CVE-2026-56852, GO-2026-6629 /
  CVE-2026-56851) und `golang.org/x/mod` → v0.40.0 (GO-2026-6179 / CVE-2026-56865, GO-2026-6180 /
  CVE-2026-56864). Die Schematests wurden in ein eigenes Go-Modul verschoben,
  `internal/schemacheck`. Das Modul selbst benötigt `santhosh-tekuri/jsonschema/v6`,
  `golang.org/x/text` und `golang.org/x/mod` nicht mehr. Das Schema-Modul hält `x/mod` über
  `tools.go` auf der korrigierten Version.
- Das Modul verlangt Go 1.26.12 oder neuer. Diese Version behebt die Lücken der Standardbibliothek,
  die govulncheck für Go 1.25.13 meldete, darunter GO-2026-6088 (CVE-2026-56859) in `encoding/xml`,
  das der Code des Moduls nutzt.
