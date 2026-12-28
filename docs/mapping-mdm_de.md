# MDM Baustellen 04-00-00 abbilden

English: [Mapping MDM Baustellen 04-00-00](mapping-mdm.md)

Das Profil `mdm-baustellen-04-00-00` ist das deutsche Baustellenprofil „MDM Datenmodell für
Baustellen“, Version 04-00-00, veröffentlicht in der [Mobilithek](https://mobilithek.info). Seine
Feeds sind DATEX II v2 mit typisierten Erweiterungen. Der Importer wendet die
[Kernregeln](mapping-v2_de.md) an und zusätzlich die Regeln dieser Seite. Diese Regeln sind
Verhalten des Profils, keine Flags: Jeder MDM-Feed bekommt sie. Der Importer errät das Profil nie
aus dem Inhalt; die Feed-Konfiguration nennt es.

Vor der Umwandlung prüft der Importer die Eingabe gegen das Profil: Attribute und Klassen, die das
Profil nicht erlaubt, und Werte außerhalb seiner Aufzählungen sind Warnungen (`input.*`).

## Überblick

```mermaid
classDiagram
  direction LR
  namespace MDM_v2_3 {
    class mOperatorAction["OperatorAction"]
    class mImpactExtended["ImpactExtended"]
    class mOperatorActionExtended["OperatorActionExtended"]
    class mGml["GmlLineString"]
    class mRoadInformation["RoadInformation"]
    class mSituationExtended["SituationExtended"]
    class mCommentExtended["CommentExtended"]
  }
  namespace DATEX_II_v3_7 {
    class vRecord["MaintenanceWorks / ConstructionWorks / RoadOrCarriagewayOrLaneManagement"]
    class vLaneManagement["RoadOrCarriagewayOrLaneManagement"]
    class vSpeed["SpeedManagement"]
    class vCarriageway["Carriageway"]
    class vGml["GmlLineString"]
    class vRoadInformation["RoadInformation"]
    class vSummary["Situation.situationSummary"]
    class vComment["Comment"]
  }
  mOperatorAction ..> vRecord : Abbildung 20
  mImpactExtended ..> vCarriageway : laneStatusCoded
  mImpactExtended ..> vLaneManagement : abgeleitet, managedCause
  mOperatorActionExtended ..> vSpeed : abgeleitet, managedCause
  mGml ..> vGml : UTM 32N nach WGS84
  mRoadInformation ..> vRoadInformation : supplementaryPositionalDescription
  mSituationExtended ..> vSummary : overallSituation
  mCommentExtended ..> vComment : commentType2
```

## Einfache OperatorAction (Abbildung 20)

MDM-Feeds senden eine Meldung oft als einfache `OperatorAction`, typisiert nur über ihren
`actionPlanIdentifier`. v3.7 hat keine einfache Betreibermaßnahme, der Importer nimmt den
Meldungstyp daher aus Abbildung 20 des MDM-Dokuments („Mapping von verschiedenen Baustellen auf
DATEX II“). Der Code gibt auch den Wert des Typattributs vor (`constructionWorkType`,
`roadMaintenanceType` oder `roadOrCarriagewayOrLaneManagementType`) und bei manchen Codes den
Gegenstand der Arbeiten. Eine `RoadOrCarriagewayOrLaneManagement` bekommt `complianceOption`
`mandatory`, wenn sie keine hat.

Eine Meldung, die schon einen Typ hat (zum Beispiel `ConstructionWorks`), behält ihn. Eine
einfache Betreibermaßnahme ohne Code oder mit einem Code, der nicht in der Tabelle steht, ist ein
Fehler (`mdm.action-plan`), außer das Flag `operator-action-fallback` ist `maintenance-works`: Dann
wird sie `MaintenanceWorks` mit `roadMaintenanceType` `roadworks`.

| Code | Maßnahme (MDM) | Meldung in v3.7 | Typwert | Außerdem |
|---|---|---|---|---|
| A1 | Straßenneubau | `ConstructionWorks` | `constructionWork` |  |
| A2 | Straßenausbau | `ConstructionWorks` | `roadWideningWork` |  |
| A3 | Straßenumbau | `ConstructionWorks` | `roadImprovementOrUpgrading` |  |
| A4 | Unterhaltungsarbeiten | `MaintenanceWorks` | `maintenanceWork` |  |
| F1 | Instandsetzung auf/an der Deckschicht | `MaintenanceWorks` | `repairWork` | Subject `road` |
| F2 | Erneuerung an der Decke | `MaintenanceWorks` | `resurfacingWork` |  |
| F3 | Erneuerung an der Tragschicht / Oberbau | `MaintenanceWorks` | `resurfacingWork` |  |
| F4 | Erneuerung der Fahrbahn | `MaintenanceWorks` | `resurfacingWork` |  |
| F5 | Fahrbahninstandsetzung | `MaintenanceWorks` | `repairWork` | Subject `road` |
| F6 | Fahrbahninstandhaltung | `MaintenanceWorks` | `maintenanceWork` | Subject `road` |
| V1 | Verbreiterung der Fahrbahn | `ConstructionWorks` | `roadWideningWork` |  |
| V2 | Anbau von Fahrstreifen | `ConstructionWorks` | `roadWideningWork` |  |
| V3 | Anbau von Seitenstreifen | `ConstructionWorks` | `roadWideningWork` |  |
| AS1 | Neubau einer Anschlussstelle | `ConstructionWorks` | `constructionWork` | Subject `junction` |
| AS2 | Sperrung einer Anschlussstelle | `RoadOrCarriagewayOrLaneManagement` | `carriagewayClosures` | (Subject `junction` verworfen) |
| AS3 | Umbau einer Anschlussstelle | `ConstructionWorks` | `roadImprovementOrUpgrading` | Subject `junction` |
| SP1 | Sperrung Richtungsfahrbahn | `RoadOrCarriagewayOrLaneManagement` | `roadClosed` |  |
| SP2 | Sperrung im Knotenpunkt | `RoadOrCarriagewayOrLaneManagement` | `carriagewayClosures` | (Subject `interchange` verworfen) |
| B1 | Brückenneubau | `ConstructionWorks` | `constructionWork` | Subject `bridge` |
| B2 | Brückenumbau | `ConstructionWorks` | `constructionWork` | Subject `bridge` |
| B3 | Brückeninstandsetzung | `MaintenanceWorks` | `repairWork` | Subject `bridge` |
| B4 | Brückenwartung | `MaintenanceWorks` | `maintenanceWork` | Subject `bridge` |
| B6 | Tunnelneubau | `ConstructionWorks` | `constructionWork` | Subject `tunnel` |
| B7 | Tunnelnachrüstung | `MaintenanceWorks` | `repairWork` | Subject `tunnel` |
| B8 | Tunnelinstandsetzung | `MaintenanceWorks` | `repairWork` | Subject `tunnel` |
| B9 | Tunnelwartung | `MaintenanceWorks` | `maintenanceWork` | Subject `tunnel` |
| B10 | Bauwerksarbeiten | `ConstructionWorks` | `constructionWork` |  |
| VF1 | Auf-/Abbau Verkehrsführung | `RoadOrCarriagewayOrLaneManagement` | `newRoadworksLayout` |  |
| VF2 | Änderung Verkehrsführung | `RoadOrCarriagewayOrLaneManagement` | `lanesDeviated` |  |
| VF3 | Baustelleneinrichtung | `RoadOrCarriagewayOrLaneManagement` | `newRoadworksLayout` |  |
| VF4 | Absicherung Baustellenzufahrt | `MaintenanceWorks` | `roadsideWork` |  |
| G1 | Beseitigung Unfallfolgen | `MaintenanceWorks` | `clearanceWork` |  |
| G2 | Akute Verkehrsgefährdung | `MaintenanceWorks` | `roadworks` | `urgentRoadworks` true |
| AA1 | Arbeiten an Parkplätzen/Rastanlagen | `MaintenanceWorks` | `roadsideWork` |  |
| AA2 | Tiefbau-/Fundamentarbeiten neben der Fahrbahn | `MaintenanceWorks` | `installationWork` | Subject `buriedServices` |
| AA3 | Leitungsarbeiten | `MaintenanceWorks` | `installationWork` | Subject `buriedCables` |
| AA4 | Arbeiten an Geh-/Radwegen | `MaintenanceWorks` | `roadsideWork` |  |
| AA5 | Arbeiten an Maut- oder Verkehrszeichenbrücken | `MaintenanceWorks` | `overheadWorks` | Subject `gantry` |
| AA6 | Gerüstarbeiten | `MaintenanceWorks` | `overheadWorks` | Subject `gantry` |
| AA7 | Arbeiten an Schutzeinrichtungen | `MaintenanceWorks` | `installationWork` | Subject `crashBarrier` |
| AA8 | Schallschutzarbeiten | `MaintenanceWorks` | `installationWork` | Subject `noiseProtection` |
| AA9 | Bauarbeiten durch DB-AG | `ConstructionWorks` | `constructionWork` |  |
| P1 | Entwässerungsarbeiten | `MaintenanceWorks` | `installationWork` | Subject `roadsideDrains` |
| P2 | Grünpflege | `MaintenanceWorks` | `treeAndVegetationCuttingWork` |  |
| P3 | Markierungsarbeiten | `MaintenanceWorks` | `roadMarkingWork` |  |
| P4 | Reinigungsarbeiten | `MaintenanceWorks` | `sweepingOfRoad` |  |
| P5 | Beschilderungsarbeiten | `MaintenanceWorks` | `installationWork` | Subject `roadSigns` |
| U1 | Vermessungsarbeiten | `MaintenanceWorks` | `roadsideWork` |  |
| U2 | Bodenuntersuchungen | `MaintenanceWorks` | `roadsideWork` |  |
| S1 | Sonstiges | `MaintenanceWorks` | `other` |  |

## Fahrstreifencode (laneStatusCoded)

`impactExtended/laneStatusCoded` beschreibt den Fahrbahnquerschnitt während der Baustelle als
Zeichenfolge, von links nach rechts in Fahrtrichtung (MDM-Dokument, Abschnitt 5.4, Abbildung 25):

| Symbol | Bedeutung |
|---|---|
| `o` | offener Fahrstreifen der Fahrtrichtung |
| `e` | verengter Fahrstreifen der Fahrtrichtung |
| `u` | offener Fahrstreifen der Gegenrichtung |
| `i` | verengter Fahrstreifen der Gegenrichtung |
| `w` | Fahrstreifen, der wechselseitig in beiden Richtungen benutzt wird |
| `x` | gesperrter Fahrstreifen oder gesperrter Standstreifen |
| `s` | Standstreifen in normaler Nutzung |
| `r` | Standstreifentrennung, Fahrtrichtung |
| `l` | Standstreifentrennung, Gegenrichtung |
| `1` | vorübergehende Abgrenzung zur Gegenrichtung (einbahnig) |
| `2` | Mittelstreifen einer zweibahnigen Straße, an seiner ursprünglichen Lage |

Die Fahrtrichtung liegt rechts vom Mittelstreifen `2` oder, ohne ihn, von der Abgrenzung `1`.
Fahrstreifen der Fahrtrichtung werden vom Fahrbahnrand aus gezählt: Fahrstreifen 1 liegt am
Standstreifen, so wie v3.7 `laneNumber` festlegt. Der Standstreifen selbst ist kein nummerierter
Fahrstreifen und zählt nicht als Fahrstreifen (RTTI-Referenzprofil,
[Anzahl der Fahrstreifen](https://docs.datex2.eu/v3.7/recommended-profiles/rrp/rtti/rtti-670/1-i-a3-number-of-lanes/)). Ein gesperrter Standstreifen ist deshalb eine `lane` mit
`laneUsage` `hardShoulder` ohne `laneNumber`. Beispiele aus dem MDM-Dokument:

| Code | Bedeutung | v3.7 |
|---|---|---|
| `sluuu2xoors` | drei Fahrstreifen, der linke gesperrt | 3 ursprüngliche Fahrstreifen, 2 befahrbar, 1 eingeschränkt; Fahrstreifen 3 gesperrt |
| `uluuo1ooxrx` | ein Fahrstreifen auf die Gegenfahrbahn verschwenkt, rechter Fahrstreifen und Standstreifen gesperrt | 3 ursprüngliche Fahrstreifen, 3 befahrbar, 1 eingeschränkt; Fahrstreifen 1 und Standstreifen gesperrt; contraflow |
| `wx` | ein Fahrstreifen wechselseitig befahren, einer gesperrt | 2 ursprüngliche Fahrstreifen, 1 befahrbar; Fahrstreifen 1 gesperrt; single alternate line traffic |

Der Importer schreibt:

- `impact/numberOfLanesRestricted` (gesperrte Fahrstreifen) und `impact/numberOfOperationalLanes`
  (befahrbare Fahrstreifen der Fahrtrichtung auf beiden Fahrbahnen, ein befahrbarer Standstreifen
  eingeschlossen);
- auf die Hauptfahrbahn jedes Straßenorts: `originalNumberOfLanes`, je gesperrtem Fahrstreifen eine
  `lane` mit `laneNumber` und eine `lane` mit `laneUsage` `hardShoulder`, wenn der Standstreifen
  gesperrt ist.

Für die Zeichenfolge selbst hat v3.7 kein Attribut. Der Importer führt sie in der Erweiterung
`impact/_impactExtension` mit, damit der [Export](export-mdm_de.md#fahrstreifencode) sie unverändert
zurückschreiben kann (Info `lanes.decoded`). Gibt es einen Code, werden
`lanesRestricted`, `closedLanes` und `hardShoulderStatus` verworfen (Info): Der Code beschreibt die
Fahrstreifen vollständig. Ein leerer Code heißt „keine Angabe“; das MDM-Dokument erlaubt ihn, wenn
nichts bekannt ist. Ein Symbol, das das MDM-Dokument nicht festlegt, ist ein Fehler
(`lanes.unknown-symbol`), ebenso ein Code, der sich nicht lesen lässt (`lanes.invalid`).

Bei leerem oder nicht lesbarem Code wandelt der Importer um, was die anderen Attribute angeben:

| MDM | v3.7 |
|---|---|
| `lanesRestricted` `false` | `impact/numberOfLanesRestricted` 0 |
| `lanesRestricted` `true` | Verworfen (Warnung): Welche Fahrstreifen eingeschränkt sind, ist unbekannt. |
| `closedLanes` | Verworfen (Warnung): Ohne den Code ist ihre Nummerierung unbekannt. |
| `hardShoulderStatus` `closed` | Eine `lane` mit `laneUsage` `hardShoulder` auf der Hauptfahrbahn jedes Straßenorts, wie mit Code. Verworfen (Warnung), wenn auch andere Fahrstreifen gesperrt sind: Der Standstreifen allein würde sagen, dass nur er gesperrt ist. |
| `hardShoulderStatus` `availableForDriving`, `availableForStopping` | Verworfen (Info): v3.7 nennt den Standstreifen nur dann als Fahrstreifen, wenn er gesperrt ist. |

`laneRestriction/minLaneWidth` wird zu `impact/residualLaneWidth`, der Breite der Fahrstreifen nach
der Verengung. v3.7 hat eine Breite je Meldung; bei mehreren Breiten nimmt der Importer die kleinste
(Info).

## Abgeleitete Meldungen

Manche MDM-Inhalte sind in v3.7 eine eigene Maßnahme. Der Importer leitet für jeden davon eine
Meldung aus der Quellmeldung ab. Eine abgeleitete Meldung:

- hat die ID `<Quell-ID>_<Typ>`, zum Beispiel `1001_speedRestrictionInOperation`, und die Version
  der Quelle;
- verweist über `cause/managedCause` auf die Quelle;
- übernimmt die Zeiten, die Wahrscheinlichkeit, die Quelle, die Gültigkeit und den Status der
  Betreibermaßnahme der Quelle, und ihren Ort; nur eine Fahrstreifensperrung behält die
  Fahrstreifen mit Nummer, die anderen lassen die Fahrstreifen weg;
- folgt in der Situation direkt auf ihre Quellmeldung.

| MDM-Inhalt | Abgeleitete Meldung in v3.7 | Bedingung |
|---|---|---|
| `x` auf einem Fahrstreifen der Fahrtrichtung, und ein Fahrstreifen dieser Richtung befahrbar | `RoadOrCarriagewayOrLaneManagement` `laneClosures`, mit den gesperrten Fahrstreifen | außer die Quellmeldung ist eine Sperrung, oder eine Sperrungsmeldung der Situation nennt sie als Ursache |
| `x` auf Fahrstreifen der Fahrtrichtung, und kein Fahrstreifen dieser Richtung auf einer der beiden Fahrbahnen befahrbar | `RoadOrCarriagewayOrLaneManagement` `roadClosed` | wie bei `laneClosures` |
| `w` im Fahrstreifencode | `RoadOrCarriagewayOrLaneManagement` `singleAlternateLineTraffic` | außer die Quellmeldung hat diesen Typ schon |
| `o` oder `e` links der Trennung (ein Fahrstreifen der Fahrtrichtung auf der Gegenfahrbahn) | `RoadOrCarriagewayOrLaneManagement` `contraflow` | außer die Quellmeldung hat diesen Typ schon |
| `laneRestriction` mit `lane` `allLanesCompleteCarriageway` und `maxVehicleWeight` | `RoadOrCarriagewayOrLaneManagement` `weightRestrictionInOperation`, Gesamtgewicht größer als die Grenze | ein befahrbarer Fahrstreifen; ein Gewicht über 100 t oder nicht über 0 ist eine Warnung und ergibt nichts |
| `residualHeight` | `RoadOrCarriagewayOrLaneManagement` `heightRestrictionInOperation`, Fahrzeughöhe größer als die Grenze | ein befahrbarer Fahrstreifen |
| `mainSpeedLimit` über 0 | `SpeedManagement` `speedRestrictionInOperation` mit `temporarySpeedLimit` | ein befahrbarer Fahrstreifen; MDM-Sperrungen schreiben `0.0` |

Das RTTI-Referenzprofil veröffentlicht Fahrstreifen- und Straßensperrungen als
`RoadOrCarriagewayOrLaneManagement`-Meldungen; in MDM stehen sie oft nur im Fahrstreifencode einer
Baustellenmeldung. Eine Sperrungsmeldung ist ein `RoadOrCarriagewayOrLaneManagement` mit dem Typ
`roadClosed`, `carriagewayClosures` oder `laneClosures`. MDM-Feeds veröffentlichen meist eine
`roadClosed`-Meldung mit der Baustellenmeldung als `managedCause`, wenn kein Fahrstreifen frei
bleibt; ein abgeleitetes `roadClosed` ist daher selten. Sperrungen einzelner Fahrstreifen haben meist
keine eigene Meldung. Ein gesperrter Standstreifen bleibt an der Quellmeldung und ergibt allein
keine Meldung.

Behält die Fahrtrichtung einen Fahrstreifen auf der Gegenfahrbahn (Gegenverkehr) oder im
Wechselverkehr, bleibt die Straße in dieser Richtung offen. Die Sperrung ist dann `laneClosures`,
nicht `roadClosed`, neben der abgeleiteten Meldung `contraflow` oder `singleAlternateLineTraffic`.

Die Fahrzeugmerkmale einer abgeleiteten Beschränkung tragen `vehicleType` `anyVehicle`, weil das
RTTI-Profil einen Fahrzeugtyp verlangt. Eine Gewichtsbeschränkung auf einem einzelnen Fahrstreifen
wird nicht abgeleitet (Info). `minimumSpeedLimit` wird verworfen (Info). Das MDM-Dokument versteht
darunter die niedrigste Geschwindigkeitsbeschränkung im Baustellenbereich; andere Abschnitte können
eine höhere haben, und das Dokument sagt nicht, wo die niedrigste gilt. v3.7 hat für einen solchen
Wert kein Attribut. Eine Meldung gilt als befahrbar, wenn ihr Fahrstreifencode mindestens einen
befahrbaren Fahrstreifen hat oder wenn sie keinen Fahrstreifencode hat.

## Koordinaten

MDM-Feeds geben Koordinaten oft in UTM-Zone 32N auf ETRS89 an (EPSG:25832). v3.7 verwendet Breite
und Länge. Der Importer rechnet sie um, gerundet auf 7 Nachkommastellen (etwa 1 cm):

- **GML-Linienzüge** (`linearExtension/linearExtended/gmlLineString`): Ein `srsName` mit einem
  geografischen System gilt so, wie er ist. Ein projizierter `srsName` muss durch das Flag
  `source-crs` mit demselben System bestätigt sein, sonst schlägt die Meldung fehl (`coords.crs`).
  Ohne `srsName` gilt das System des Flags `source-crs`, ohne das Flag WGS84.
- **Punktkoordinaten** (`pointCoordinates`): Manche Feeds schreiben den Hochwert in `latitude` und
  den Rechtswert in `longitude`. Das Flag `point-coordinates-crs` sagt das und nennt das System.
  Ohne das Flag sind Werte außerhalb des Wertebereichs von Breite und Länge ein Fehler
  (`coords.invalid`); mit ihm sind es Werte, die geografisch aussehen.
- Koordinaten, deren Breite wie eine Länge aussieht und umgekehrt, sind ein Fehler
  (`coords.axis-order`), in Punkten und in `posList`.
- Ein Stützpunkt einer Linie, der dem Stützpunkt davor gleicht, entfällt (Info
  `coords.repeated-vertex`, eine je Linie mit der Anzahl). Das Runden macht Stützpunkte, die weniger
  als etwa 1 cm auseinanderliegen, gleich; ein Feed, dessen Linien solche Beinahe-Dubletten
  enthalten, verliert sie hier. Ein wiederholter Stützpunkt trägt nichts zur Linie bei, und das
  TISA RTTI 5-Star Rating zählt ihn als Fehler der Polylinie. Eine Linie, die danach weniger als
  zwei verschiedene Punkte hat, ist ein Fehler (`coords.invalid`).

Die Werte stehen unter [Import-Flags](import-flags_de.md).

## Straßeninformation, Kommentare, Baustellen

| MDM | v3.7 | Regel |
|---|---|---|
| `gmlLineString/roadInformation` | `supplementaryPositionalDescription/roadInformation` | `roadName`, `roadNumber`; aus `roadDirection` wird `roadDestination`. |
| `roadInformation/directionRelativeOnLinearSection` | — | `opposite`: Der Linienzug wird umgedreht, damit er in Richtung des Ereignisses verläuft. `both` wird verworfen (Info): Ein Linienzug in v3.7 hat eine Richtung. |
| `commentExtended/commentType2` | `Comment/commentType` | Wenn v3.7 den Wert hat (zum Beispiel `roadworksName`); sonst verworfen (Info). |
| `roadworksExtended/roadworksIdentifier` | `Roadworks/roadworksIdentifier` | Kopiert. |
| `roadworksExtended/roadworksLayout` | — | Der RSA-Regelplan; verworfen (Warnung). |

## Gesamtsituation

Eine MDM-Situation kann eine Gesamtsituation tragen
(`situationExtension/situationExtended/overallSituation`): eine Meldung, die die ganze Baustelle
beschreibt, neben den Meldungen ihrer Bauabschnitte. Sie wird zur `situationSummary` der Situation
in v3.7. Hat sie keine eigenen Koordinaten, bildet der Importer ihren Ort aus den Orten der
Meldungen der Situation (ohne die abgeleiteten und ohne Alternativrouten), ohne Fahrstreifen, und
ergänzt Straßenname und -nummer. Meldungen am selben Ort zählen einmal: Orte, die sich nur in ihrer
Lagebeschreibung (Fahrbahn, Fahrstreifen, Straßeninformation) unterscheiden, sind ein Ort. Haben
auch die Meldungen keine Koordinaten, ist das eine Warnung (`mdm.overall-situation`).
