# DATEX II v2 auf v3.7 abbilden

English: [Mapping DATEX II v2 to v3.7](mapping-v2.md)

Diese Seite beschreibt die Kernregeln: Sie gelten für jede v2-Eingabe, gleich welches Profil sie
hat. Das Profil `datex2-v2.3` (das Vanilla-Modell) wendet nur diese Regeln an. Die Regeln des
MDM-Baustellenprofils kommen hinzu und stehen unter
[MDM Baustellen 04-00-00 abbilden](mapping-mdm_de.md).

## So funktioniert die Umwandlung

Die meisten Klassen und Attribute von v2 haben in v3.7 ein Gegenstück mit demselben Namen. Der
Importer kopiert sie über den Namen, mit einem allgemeinen Mapper. Für alles andere gibt es Regeln:
eine Klasse, die zu einer anderen wird, ein Attribut, das umbenannt, verschoben, abgeleitet oder
verworfen wird. Der Importer verwirft nie stillschweigend:

- ein Attribut, das er absichtlich verwirft, steht im Bericht (`convert.dropped-member`, als Info
  oder Warnung);
- ein Attribut, das er weder kopiert noch per Regel behandelt, ist ein Fehler
  (`convert.unmapped-member`);
- ein Wert ohne Gegenstück in v3.7 ist ein Fehler (`convert.enum-value`).

Der Importer wandelt zuerst in das vollständige v3.7-Modell um. Die Profilbeschränkung entfernt
danach, was das RTTI-Profil nicht erlaubt, und meldet es (`profile.*`). Die Kommandozeilenoption
`-full` und die Go-Option `importer.WithFullModel` lassen die Beschränkung weg.

In den Diagrammen stehen links die Klassen von v2, rechts die von v3.7. Ein gestrichelter Pfeil
ist eine Regel, beschriftet mit dem, was sie tut.

## DATEX II v2.0, v2.1 und v2.3

Die deutschen Profile bauen auf unterschiedlichen Versionen von DATEX II v2 auf: MDM Baustellen und
BaustellenInfo digital auf v2.3, MDM Verkehrsmeldungen auf v2.1 und StrategicRouting auf v2.0
(siehe die [Tabelle der Profile](models-v2_de.md#profile-und-ihre-datex-ii-versionen)). Ein Dokument
zeigt nicht, welcher Version es folgt: Jede Version von v2 hat den Namespace
`http://datex2.eu/schema/2/2_0`, und das Wurzelelement trägt nur `modelBaseVersion="2"`. Wie der
Importer einen Feed liest, entscheidet deshalb das konfigurierte Profil.

Der Importer liest jede v2-Eingabe mit den Regeln dieser Seite. Zwischen v2.0 und v2.3 haben sich
die Klassen außerhalb der Erweiterungen nur in ihren Definitionen geändert, und ein Test prüft,
dass kein Profil außerhalb seiner Erweiterungen eine Klasse oder ein Attribut nutzt, das v2.3
nicht hat. Was sich unterscheidet, liegt in den Erweiterungen und darin, wie weit ein Profil das
Modell einschränken kann:

| Thema | v2.0 und v2.1 | v2.3 | Importer |
|---|---|---|---|
| OpenLR | Jedes Profil bringt eine eigene Erweiterung mit: eine Linie in der älteren Form `openlrExtendedLinear/openlrLineLocationReference`, Richtungswinkel von 0 bis 359 Grad (MDM Verkehrsmeldungen, StrategicRouting). | OpenLR ist eine anerkannte Erweiterung: Eine Linie hat `firstDirection` und `oppositeDirection`, ein Richtungswinkel jeden Wert ab 0. | Liest beide Formen (siehe [OpenLR](#openlr)). |
| Erweiterungsplätze | Ein Profil legt die Plätze, die es füllt, selbst an und typisiert sie; die anderen sind allgemein (`_ExtensionType`). | Die Plätze der mit v2.3 anerkannten Erweiterungen sind typisiert: OpenLR, Parken und die sicherheitsrelevanten Meldungen (SRTI, `situationRecordExtension/situationRecordExtendedApproved`). | Liest beides. Der Importer übernimmt die Kennzeichnung `safetyRelatedMessage`. |
| Einschränkungen | Das Schemawerkzeug von v2.0 konnte keine Werte weglassen und keine Kardinalitäten verengen; das von v2.1 kann es. | Wie in v2.1. | Die Profilprüfung (`input.*`) meldet für jedes Profil Klassen und Attribute außerhalb des Profils, Werte und Kardinalitäten nur, wo das Schema sie einschränkt. Das Schema von StrategicRouting (v2.0) schränkt beides nicht ein. |
| Richtungswinkel | Die Definitionen sagen nicht, welche Richtung 0 Grad ist. | Die Definitionen von `bearing` und `directionBearing` sagen, dass 0 Grad Norden ist (Release Notes von v2.3, Bugfix 155). | Übernimmt die Werte unverändert, mit 0 Grad als Norden. |

## Publikation, Situationen und Meldungen

```mermaid
classDiagram
  direction LR
  namespace DATEX_II_v2 {
    class v2Publication["SituationPublication"]
    class v2Situation["Situation"]
    class v2Record["SituationRecord"]
    class v2OperatorAction["OperatorAction"]
    class v2ManagedCause["ManagedCause"]
    class v2NonManagedCause["NonManagedCause"]
  }
  namespace DATEX_II_v3_7 {
    class v3Publication["SituationPublication"]
    class v3Situation["Situation"]
    class v3Record["SituationRecord"]
    class v3MaintenanceWorks["MaintenanceWorks"]
    class v3Cause["Cause"]
  }
  v2Publication ..> v3Publication : über den Namen
  v2Situation ..> v3Situation : über den Namen, ohne version
  v2Record ..> v3Record : groupOfLocations wird locationReference
  v2OperatorAction ..> v3MaintenanceWorks : Flag operator-action-fallback
  v2ManagedCause ..> v3Cause : Verweis managedCause
  v2NonManagedCause ..> v3Cause : über den Namen
```

| v2 | v3.7 | Regel |
|---|---|---|
| `d2LogicalModel/exchange` | — | Nicht umgewandelt: Eine v3.7-Payload hat keinen Exchange-Kopf. |
| `SituationPublication` `lang`, `publicationTime`, `publicationCreator` | dieselben | Kopiert. |
| `lang` der Publikation und jedes Textwerts | dasselbe | In Kleinbuchstaben geschrieben (Info `text.language`): Das JSON Schema von v3.7 erlaubt nur Sprachcodes in Kleinbuchstaben, und Sprachcodes hängen nicht von der Schreibung ab. |
| `Situation/@version` | — | Verworfen (Info): Eine Situation in v3.7 hat keine Version. |
| `Situation/relatedSituation` | `relatedSituation/objectReference` | v3.7 verpackt den Verweis auf die andere Situation mit `id` und `version` in eine `SituationReference`. |
| `headerInformation/urgency`, `areaOfInterest` | — | Verworfen (Info): v3.7 hat beides nicht. |
| `headerInformation/confidentiality` `restrictedToAuthoritiesTrafficOperatorsAndPublishers`, `restrictedToAuthoritiesTrafficOperatorsAndVms` | `confidentiality` `_extended`, mit dem Wert aus v2 als erweitertem Wert | v3.7 hat beide Werte nicht. `_extended` behält den Wert aus v2, sodass die Umwandlung den Kreis derer, die den Inhalt nutzen dürfen, weder erweitert noch verengt (Info `convert.enum-value`). |
| `SituationRecord/groupOfLocations` | `locationReference` | Umbenannt; die Ortsklassen werden unten abgebildet. |
| `SituationRecord/management/lifeCycleManagement` | — | Eine Meldung mit `end` oder `cancel` gleich true entfällt (`record.ended`). |
| einfache `OperatorAction` | ein Meldungstyp | v3.7 hat keine einfache Betreibermaßnahme. MDM Baustellen bestimmt den Typ über den Maßnahmencode, MDM Verkehrsmeldungen als Meldung „Sonstiges“ ([GenericSituationRecord](mapping-traffic-messages_de.md#meldungstypen)). Sonst entscheidet das Flag `operator-action-fallback`; ohne es schlägt die Meldung fehl (`mdm.action-plan`). |
| `Roadworks/roadworksDuration` | `roadworksDurationClassification` | Umbenannt. |
| `DayWeekMonth` mit `applicableWeek` | `InstanceOfDayWithinMonth` mit `applicableInstanceOfDayWithinMonth` | v2 zählt die Wochen eines Monats ab seinem ersten Tag: Woche 1 sind die Tage 1 bis 7, Woche 5 hat höchstens drei Tage. Woche n enthält daher das n-te Vorkommen jedes Wochentags, aus `firstWeekOfMonth` wird also `firstInstance` und so weiter. Ohne `applicableDay` werden alle sieben Tage geschrieben (Info `validity.period`), weil jedes Vorkommen einen Wochentag nennt. `CalendarWeekWithinMonth` aus v3.7 zählt Kalenderwochen ab Montag und passt nicht. |
| `ManagedCause`, `NonManagedCause` | `Cause` | Eine Klasse in v3.7. Eine `ManagedCause` behält ihren Verweis auf die Meldung. |
| `causeType` `congestion`, `earlierAccident`, `equipmentFailure`, `excessiveHeat`, `frost`, `infrastructureFailure`, `largeNumbersOfVisitors`, `pollutionAlert`, `poorWeather`, `radioactiveLeakAlert`, `securityIncident`, `shearWeightOfTraffic`, `terrorism`, `toxicCloudAlert` | `causeType` `_extended`, mit dem Wert aus v2 als erweitertem Wert | v3.7 hat diese Werte nicht (Info `convert.enum-value`). |
| `Impact/originalNumberOfLanes` | `carriageway/originalNumberOfLanes` | Verschoben auf die Hauptfahrbahn jedes Straßenorts. |
| `Impact/trafficConstrictionType` | `trafficConstrictionType` der Meldung | v3.7 hat es nur bei Verkehrselement-Meldungen (`TrafficElement`, zum Beispiel `Accident`, `Obstruction`, `AbnormalTraffic`, `Conditions`); der Importer übernimmt es dort. Bei anderen Meldungen wird es verworfen (Warnung). |
| `situationRecordExtension/situationRecordExtendedApproved/safetyRelatedMessage` | `SituationRecord/safetyRelatedMessage` | Kopiert: Die SRTI-Erweiterung von v2.3 ist in v3.7 ein Attribut. |
| `grossWeightCharacteristic` | dasselbe, mit `typeOfWeight` `actual` | v3.7 verlangt `typeOfWeight`; den Wert gibt der Konvertierungsleitfaden vor. |
| `forVehiclesWithCharacteristicsOf` ohne `vehicleType` | dasselbe, mit `vehicleType` `anyVehicle` | Das RTTI-Profil verlangt einen Fahrzeugtyp (Info `vehicles.any-type`). Ohne ihn würde die Beschränkung die Fahrzeugmerkmale entfernen, und eine Sperrung ab einem Gewicht läse sich als Sperrung für alle. Dasselbe gilt für die Fahrzeuge eines Routenanteils in StrategicRouting. |
| Typen von `Accident`, `VehicleObstruction`, `GeneralObstruction`, `WeatherRelatedRoadConditions` | dieselben, einige umcodiert | Siehe [Umcodierte Typen](#umcodierte-typen). |
| `RoadsideServiceDisruption/roadsideServiceDisruptionType` | `ServiceDisruption/serviceDisruptionType` | Umbenannt. |
| `CarParks` mit `carParkStatus` `carParkClosed`, `allCarParksFull`, `carParkFull` oder `noMoreParkingSpacesAvailable` | `ServiceDisruption` `noParkingAvailability` | Die übrigen Parkplatzattribute werden verworfen (Warnung). Eine Meldung mit einem anderen oder ohne Status entfällt (Warnung `record.car-parks`): v3.7 hat keine Klasse dafür. |
| Meldungstypen außerhalb des RTTI-Profils (zum Beispiel `PublicEvent`) | dieselben | Ins vollständige Modell umgewandelt; die Profilbeschränkung entfernt sie. |

### Umcodierte Typen

v3.7 hat einige Typen gestrichen oder umbenannt. Der Importer codiert sie um wie der offizielle
Leitfaden
[Conversion of DATEX II version 2.3 to DATEX II version 3](https://docs.datex2.eu/user-guide/Conversionv2_v3/).
Ein Wert, der zu einem allgemeineren wird, ist eine Info (`convert.enum-value`).

| v2 | v3.7 |
|---|---|
| `accidentType` `rearCollision`, `sideCollision`, `headOnCollision`, `headOnOrSideCollision`, `multipleVehicleCollision`, `collisionWithAnimal`, `collisionWithPerson` | `accidentType` `collision`, `collisionType` mit demselben Wert |
| `accidentType` `collisionWithObstruction` | `accidentType` `collision`, `collisionType` `collisionWithObstacle` |
| `accidentType` `multivehicleAccident` | `multipleVehicleAccident` |
| `accidentType` `accidentInvolvingBicycles`, `accidentInvolvingBuses`, `accidentInvolvingMopeds`, `accidentInvolvingMotorcycles`, `chemicalSpillageAccident`, `earlierAccident`, `fuelSpillageAccident`, `jackknifedArticulatedLorry`, `jackknifedCaravan`, `jackknifedTrailer`, `oilSpillageAccident`, `overturnedHeavyLorry`, `overturnedTrailer`, `overturnedVehicle`, `seriousAccident`, `vehicleOffRoad`, `vehicleSpunAround` | `accident` (Info) |
| `vehicleObstructionType` `brokenDownBus`, `brokenDownHeavyLorry` | `brokenDownVehicle` (Info) |
| `vehicleObstructionType` `prohibitedVehicleOnTheRoadway` | `prohibitedVehicleOnTheRoad` |
| `vehicleObstructionType` `slowMovingMaintenanceVehicle` | `slowVehicle` (Info) |
| `vehicleObstructionType` `trackLayingVehicle` | `trackedVehicle` |
| `vehicleObstructionType` `vehicleStuckUnderBridge` | `vehicleStuck` (Info) |
| `vehicleObstructionType` `saltingOrGrittingVehicleInUse`, `snowplough` | `other` (Info) |
| `obstructionType` `highSpeedChase`, `houseFire`, `recklessDriver` | `other` (Info) |
| `weatherRelatedRoadConditionType` `slipperyRoad` | `slippery` |

Ein Typ, zu dem mehrere Werte werden, wird einmal geschrieben. v3.7 hat nur einen Kollisionstyp:
Von mehreren bleibt der erste (Warnung `convert.cardinality`).

### Unterschiede zum Konvertierungsleitfaden

Der Leitfaden konvertiert nach v3.6 und behandelt weitere Publikationen. Bei Situationen weicht der
Importer in diesen Punkten ab:

- ALERT-C wird verworfen (Warnung); der Leitfaden übernimmt es.
- Die Version einer `relatedSituation` bleibt erhalten, da v3.7 einen Platz dafür hat; der
  Leitfaden verwirft sie.
- `applicableWeek` wird zum Vorkommen eines Wochentags; der Leitfaden verwirft es.
- Ein `causeType`, den v3.7 nicht hat, zum Beispiel `congestion` oder `poorWeather`, wird
  `_extended` mit dem Wert aus v2; der Leitfaden übernimmt alle Ursachentypen und nennt keinen
  Ersatz.
- Der Fahrstreifen `opposingLanes`, den auch der Leitfaden nicht abbilden kann, ist ein Fehler, weil
  sein Weglassen ändern würde, welche Fahrstreifen die Meldung betrifft. Mit
  [`on-error`](architecture_de.md#fehler) `drop-record` entfällt nur diese Meldung, nicht das ganze
  Dokument.

## Orte

```mermaid
classDiagram
  direction LR
  namespace DATEX_II_v2 {
    class v2Linear["Linear"]
    class v2Point["Point"]
    class v2Area["Area"]
    class v2Group["NonOrderedLocationGroupByList"]
    class v2Spd["SupplementaryPositionalDescription"]
  }
  namespace DATEX_II_v3_7 {
    class v3Linear["LinearLocation"]
    class v3SingleRoad["SingleRoadLinearLocation"]
    class v3Point["PointLocation"]
    class v3Area["AreaLocation"]
    class v3Group["LocationGroupByList"]
    class v3Spd["SupplementaryPositionalDescription"]
  }
  v2Linear ..> v3Linear : nur Koordinaten
  v2Linear ..> v3SingleRoad : mit linearWithinLinearElement
  v2Point ..> v3Point
  v2Area ..> v3Area
  v2Group ..> v3Group
  v2Spd ..> v3Spd : Fahrbahnen und Fahrstreifen
```

| v2 | v3.7 | Regel |
|---|---|---|
| `Linear` | `LinearLocation` | Mit `linearWithinLinearElement` wird daraus `SingleRoadLinearLocation`; das RTTI-Profil behält sie als `LinearLocation` ohne die lineare Referenzierung. |
| `linearElement/roadName`, `roadNumber` | `supplementaryPositionalDescription/roadInformation` | Zusätzlich zur linearen Referenzierung kopiert, für jede Straße nur eine `roadInformation`, außer der Ort hat schon eine Straßeninformation. Ein Name oder eine Nummer allein entfällt, wenn ein anderes lineares Element sie zusammen mit einer Nummer oder einem Namen angibt. Das RTTI-Profil entfernt die lineare Referenzierung, behält aber die Straßeninformation, sodass Straßennamen und -nummern bleiben. |
| `Point`, `Area` | `PointLocation`, `AreaLocation` | |
| `NonOrderedLocationGroupByList` | `LocationGroupByList` | Aus `locationContainedInNonOrderedGroup` wird `locationContainedInGroup`. |
| `Location/locationForDisplay` | `coordinatesForDisplay` | Umbenannt. |
| `PointDestination/point`, `AreaDestination/area` | `pointLocation`, `areaLocation` | Umbenannt. |
| `pointCoordinates` | `pointCoordinates` | Geprüft: Breite und Länge müssen im Wertebereich liegen. Projizierte Koordinaten brauchen das Flag `point-coordinates-crs` (siehe [Import-Flags](import-flags_de.md)). |
| `alertCLinear`, `alertCPoint`, `alertCArea` | — | Verworfen (Warnung): ALERT-C wird nicht umgewandelt. |
| `tpegLinearLocation`, `tpegPointLocation`, `tpegAreaLocation` | — | Verworfen (Warnung): TPEG wird nicht umgewandelt. |
| `linearExtension/openlrExtendedLinear`, `pointExtension/openlrExtendedPoint` | `openlrLinear`, `openlrPointLocationReference` | Siehe [OpenLR](#openlr). |
| `areaExtension/openlrExtendedArea` | — | Verworfen (Warnung): OpenLR-Flächen werden nicht umgewandelt. |
| `areaExtension/areaExtended/polygonArea` | `AreaLocation/gmlMultiPolygon` | Siehe [Polygone](#polygone). |
| `areaExtension/areaExtended/namedArea` | — | Verworfen (Warnung): Benannte Gebiete werden nicht umgewandelt. |
| lineare Elemente aus Punkten mit Koordinaten | `gmlLineString` | Siehe [Linie durch die Punkte](#linie-durch-die-punkte). |
| `supplementaryPositionalDescription/locationDescriptor` | `infrastructureDescriptor`, `positionOnCarriageway` oder `geographicDescriptor` | `onTheLeft`, `onTheRight` und `inTheCentre` sind die Lage auf der Fahrbahn. Der erste Wert, der in das jeweilige Attribut passt; andere Werte werden verworfen (Warnung). |
| `affectedCarriagewayAndLanes` | `carriageway` | Je eine Fahrbahn. `lane1`…`lane9` werden Fahrstreifennummern, andere Werte eine Fahrstreifennutzung; `allLanesCompleteCarriageway` ist die Fahrbahn ohne Fahrstreifen. `lengthAffected` wandert in die Lagebeschreibung; `footpath` wird verworfen (Info). |

Eine Meldung, deren Ort keine Koordinaten hat (zum Beispiel nur ALERT-C oder Stationierung),
bleibt im vollständigen Modell. Das RTTI-Profil verlangt eine Ortsangabe des Profils (einen
GML-Linienzug oder eine OpenLR-Linie, Koordinaten oder einen OpenLR-Punkt, ein GML-Multipolygon);
die Beschränkung entfernt die Meldung deshalb und meldet es (`profile.dropped-record`). Ein Feed,
der seine Linien als rohe Koordinatenliste in `linearExtension` schreibt, braucht das Flag
[`linear-extension-pos-list`](import-flags_de.md#linear-extension-pos-list). Ein Programm, das das
Go-Modul nutzt, kann solche Orte mit einem
Location-Resolver in Koordinaten umwandeln (`importer.WithLocationResolver`); das Modul selbst
liefert keinen mit.

### Linie durch die Punkte

Lineare Referenzierung nennt ein lineares Element und einen Abschnitt davon
(`linearWithinLinearElement`, im Verkehrsmeldungsprofil und in StrategicRouting weitere Abschnitte
in `linearExtension`). Ist jedes lineare Element eines Orts durch Punkte mit Koordinaten gegeben
(`LinearElementByPoints`, jeder Punkt mit `pointCoordinates`), zeichnet der Importer zusätzlich die
GML-Linie des v3.7-Orts, die das RTTI-Profil behält:

1. Die Linie eines linearen Elements führt durch seine Punkte: den Anfangspunkt, die
   Zwischenpunkte in Index-Reihenfolge, den Endpunkt.
2. Der Abschnitt schneidet sie bei seinen Abständen vom Anfang des Elements
   (`DistanceFromLinearElementStart`), in Metern entlang der Linie. Ein Abschnitt, der hinter der
   Linie endet, endet an ihrem letzten Punkt (Info). Mit `directionRelativeOnLinearSection`
   `opposite` läuft das Stück rückwärts.
3. Die Stücke werden in der Reihenfolge der Abschnitte verbunden, das von
   `linearWithinLinearElement` zuerst. Eine Lücke von bis zu 10 m zwischen zwei Stücken wird
   überbrückt.
4. Ein lineares Element, dessen Punkte alle an einer Stelle liegen, trägt nichts bei (Info).

Die Linie wird in WGS84 geschrieben (`srsName` `EPSG:4326`), gerundet auf 7 Nachkommastellen (etwa
1 cm); ein Stützpunkt, der nach dem Runden dem Stützpunkt davor gleicht, entfällt (Info
`coords.repeated-vertex`). Jede gezeichnete Linie ist eine Info (`location.points-line`). Keine Linie wird gezeichnet, mit einer Warnung, wenn nur manche Abschnitte
Koordinaten an ihren Punkten haben, wenn ein Abschnitt über Abstände von einem Bezugspunkt gegeben
ist, rückwärts läuft oder von 0 m bis 0 m reicht (siehe das Flag
[`zero-section-whole-element`](import-flags_de.md#zero-section-whole-element)), wenn zwei Stücke
mehr als 10 m auseinanderliegen oder wenn die Abschnitte keine Länge abdecken. Eine Linie des Schemas
oder eine, die das Flag `linear-extension-pos-list` liest, gewinnt. Lineare Elemente, die nur über
Bezugspunkte gegeben sind, haben keine Koordinaten: Sie zeichnen keine Linie und ergeben keinen
Befund.

### Polygone

`areaExtension/areaExtended/polygonArea` beschreibt ein Gebiet durch Polygone; das
Verkehrsmeldungsprofil und StrategicRouting nutzen es. Jedes Polygon wird ein `gmlPolygon` des
`gmlMultiPolygon` des Gebiets, in WGS84:

- die Punkte werden in Index-Reihenfolge genommen; ein Punkt, der den vorigen wiederholt, entfällt;
- der Ring wird geschlossen: Er endet mit seinem ersten Punkt, den ein Polygon, das ihn schon
  wiederholt, nicht doppelt bekommt;
- ein Polygon mit weniger als drei verschiedenen Punkten ist ein Fehler (`coords.invalid`);
- der `sectionName` eines einzelnen Polygons wird der `gmlAreaName`; bei mehreren Polygonen werden
  die Namen verworfen (Info), da ein Polygon eines v3.7-Multipolygons keinen Namen hat.

### OpenLR

```mermaid
classDiagram
  direction LR
  namespace DATEX_II_v2 {
    class v2Ext["OpenlrExtendedLinear"]
    class v2Ref["OpenlrLineLocationReference"]
    class v2Point["OpenlrPointLocationReference"]
    class v2Along["OpenlrPointAlongLine"]
  }
  namespace DATEX_II_v3_7 {
    class v3Linear["OpenlrLinear"]
    class v3Ref["OpenlrLineLocationReference"]
    class v3Along["OpenlrPointAlongLine"]
    class v3Geo["OpenlrGeoCoordinate"]
  }
  v2Ext ..> v3Linear
  v2Ref ..> v3Ref : firstDirection, oppositeDirection
  v2Point ..> v3Along : die enthaltene Klasse
  v2Point ..> v3Geo : die enthaltene Klasse
  v2Along ..> v3Along : Versatz in openlrOffsets
```

v2 legt OpenLR in den Erweiterungsplätzen `linearExtension/openlrExtendedLinear` und
`pointExtension/openlrExtendedPoint` ab; in v3.7 steht es im Ort selbst.

| v2 | v3.7 | Regel |
|---|---|---|
| `openlrExtendedLinear` | `LinearLocation/openlrLinear` | |
| `firstDirection`, `oppositeDirection` | `firstDirection`, `oppositeDirection` | |
| `openlrLineLocationReference` | `firstDirection` | Die Form aus der Zeit vor v2.3, die [MDM Verkehrsmeldungen](mapping-traffic-messages_de.md) und [StrategicRouting](mapping-strategic-routing_de.md) nutzen. Hat die Erweiterung auch eine `firstDirection`, wird sie verworfen (Warnung). |
| `directionRelativeOnLinearSection` (MDM Baustellen) | — | `aligned` wird still verworfen, jeder andere Wert mit Warnung: Eine OpenLR-Referenz hat in v3.7 keine Richtung relativ zum Ereignis. |
| `openlrCoordinate` | `openlrCoordinates` | Umbenannt, in jeder Klasse, die es hat. |
| `openlrLowestFRCToNextLRPoint` | `openlrLowestFrcToNextLRPoint` | Umbenannt. |
| `FRC0` … `FRC7` | `frc0` … `frc7` | Straßenklassen sind in v3.7 kleingeschrieben. |
| `openlrBearing` | `openlrBearing` | v3.7 und die Profile auf Basis von v2.0 und v2.1 erlauben 0 bis 359 Grad, das Schema von v2.3 jeden Wert ab 0. 360 ist die Richtung von 0 und wird 0 (Warnung `location.openlr`); ein größerer Wert ist ein Fehler. |
| `openlrPointLocationReference` | `PointLocation/openlrPointLocationReference` | v2 hat einen Behälter mit einer von `openlrPointAlongLine`, `openlrGeoCoordinate` und `openlrPoiWithAccessPoint`; v3.7 hat die Klasse selbst. Enthält der Behälter mehr als eine, bleibt die erste (Warnung). |
| `OpenlrBasePointLocation/openlrPositiveOffset` | `openlrOffsets/openlrPositiveOffset` | Verschoben. |

Das RTTI-Profil erlaubt OpenLR-Linien und alle drei OpenLR-Punktklassen.

## Mehrere Eingaben

Der Importer kann mehrere Eingaben zu einer Publikation zusammenfassen (`importer.ImportAll` oder
mehrere Dateien auf der Kommandozeile). Er wandelt jede Eingabe für sich um und führt sie dann
zusammen:

- der Kopf der Publikation kommt aus der ersten Eingabe, die Publikationszeit ist die späteste;
- ein abweichendes `lang` ist eine Warnung, ein abweichender `publicationCreator` eine Info
  (`merge.publication`);
- Situations- und Meldungs-IDs müssen über alle Eingaben eindeutig sein. Eine doppelte ID ist ein
  Fehler (`ids.duplicate`), außer das Flag `deduplicate-ids` ist gesetzt: Dann gewinnt die erste
  Situation oder Meldung in der Reihenfolge der Eingaben, spätere mit derselben ID entfallen und
  stehen im Bericht.
