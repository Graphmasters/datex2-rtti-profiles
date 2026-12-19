# MDM Verkehrsmeldungen 01-00-00 abbilden

English: [Mapping MDM Verkehrsmeldungen 01-00-00](mapping-traffic-messages.md)

Das Profil `mdm-verkehrsmeldungen-01-00-00` ist das deutsche Verkehrsmeldungsprofil „MDM
Datenmodell Verkehrsmeldungen“, Version 01-00-00, veröffentlicht in der
[Mobilithek](https://mobilithek.info). Sein Schema ist `MDM-Profile_TrafficMessages.xsd` und baut
auf DATEX II v2.1 auf. Seine Feeds sind DATEX II v2 mit typisierten Erweiterungen: lineare
Referenzierung nach ISO 19148, eine ältere Form von OpenLR und ein TMC-Ereignis. Der Importer
wendet die
[Kernregeln](mapping-v2.3_de.md) an und zusätzlich die Regeln dieser Seite. Sie sind Verhalten des
Profils, keine Flags. Der Importer errät das Profil nie aus dem Inhalt; die Feed-Konfiguration
nennt es.

Vor der Umwandlung prüft der Importer die Eingabe gegen das Profil: Attribute und Klassen, die das
Profil nicht erlaubt, und Werte außerhalb seiner Aufzählungen sind Warnungen (`input.*`). Ein
Dokument dieses Profils kann es am Wurzelelement mit `extensionName="MDM_Verkehrsmeldungen"` und
`extensionVersion="01-00-00"` angeben; eine andere Angabe ist eine Warnung (`import.config`).

## Überblick

```mermaid
classDiagram
  direction LR
  namespace Verkehrsmeldungen_v2_3 {
    class tOperatorAction["OperatorAction (leer)"]
    class tExtendedLinear["ExtendedLinear"]
    class tExtendedPoint["ExtendedPoint"]
    class tOpenlrLinear["OpenlrExtendedLinear"]
    class tOpenlrPoint["OpenlrExtendedPoint"]
  }
  namespace DATEX_II_v3_7 {
    class vGeneric["GenericSituationRecord"]
    class vSingleRoad["SingleRoadLinearLocation"]
    class vPoint["PointLocation"]
    class vOpenlrLinear["OpenlrLinear"]
    class vOpenlrPoint["OpenlrPointLocationReference"]
  }
  tOperatorAction ..> vGeneric : Sonstiges
  tExtendedLinear ..> vSingleRoad : linearWithinLinearElement
  tExtendedPoint ..> vPoint : pointAlongLinearElement
  tOpenlrLinear ..> vOpenlrLinear : erste Richtung
  tOpenlrPoint ..> vOpenlrPoint
```

Das TMC-Ereignis einer Situation hat in v3.7 kein Gegenstück (siehe [TMC-Ereignis](#tmc-ereignis)).

## Meldungstypen

Das Profil kennt sechs Meldungstypen und „Sonstiges“, jeden mit genau einem Typwert. Alle werden in
das vollständige v3.7-Modell umgewandelt. Das RTTI-Profil behält alle Typen außer Veranstaltungen
und „Sonstiges“ ohne Verkehrsbezug; die Einschränkung entfernt diese beiden und meldet sie
(`profile.dropped-record`).

| Meldungstyp (Profil) | v2.3-Meldung und Typwert | v3.7-Meldung | RTTI-Profil |
|---|---|---|---|
| Stau | `AbnormalTraffic`, `abnormalTrafficType` (zum Beispiel `stationaryTraffic`) | `AbnormalTraffic` | behalten |
| Unfall | `Accident`, `accidentType` `accident` | `Accident` | behalten |
| Schlechte Fahrbedingungen | `Conditions`, `drivingConditionType` `hazardous` | `Conditions` | behalten |
| Veranstaltung | `PublicEvent`, `publicEventType` `majorEvent` | `PublicEvent` | entfernt |
| Sperrung | `RoadOrCarriagewayOrLaneManagement`, `roadClosed`, `complianceOption` `mandatory` | `RoadOrCarriagewayOrLaneManagement` | behalten |
| Baustelle | `ConstructionWorks`, `constructionWorkType` `constructionWork` | `ConstructionWorks` | behalten |
| Sonstiges, verkehrlich | `AbnormalTraffic`, `abnormalTrafficType` `other` | `AbnormalTraffic` | behalten |
| Sonstiges, alles andere | eine leere einfache `OperatorAction` | `GenericSituationRecord`, `genericSituationRecordName` `other` | entfernt |

Eine einfache `OperatorAction` ist in v3.7 abstrakt. Im MDM-Baustellenprofil gibt ihr
Maßnahmencode den Meldungstyp, sonst entscheidet das Flag `operator-action-fallback`. Dieses Profil
legt die leere einfache `OperatorAction` als Meldung „Sonstiges“ fest; sie wird daher ein
`GenericSituationRecord` mit dem Namen `other` (Info `operator-action.other`). Das Flag gilt hier
nicht.

## Ortsangaben

```mermaid
classDiagram
  direction LR
  namespace Verkehrsmeldungen_v2_3 {
    class tLinear["Linear"]
    class tAddLinear["AdditonalLinearWithinLinearElement"]
    class tPoint["Point"]
    class tAddPoint["AdditonalPointAlongLinearElement"]
    class tLineRef["OpenlrLineLocationReference"]
  }
  namespace DATEX_II_v3_7 {
    class vSingleRoad["SingleRoadLinearLocation"]
    class vLinearWithin["LinearWithinLinearElement"]
    class vPoint["PointLocation"]
    class vPointAlong["PointAlongLinearElement"]
    class vFirst["OpenlrLinear.firstDirection"]
  }
  tLinear ..> vSingleRoad : mit linearer Referenzierung
  tAddLinear ..> vLinearWithin : je eines
  tPoint ..> vPoint
  tAddPoint ..> vPointAlong : je eines
  tLineRef ..> vFirst
```

| v2.3 (Profil) | v3.7 | Regel |
|---|---|---|
| `Linear/linearExtension/extendedLinear/additonalLinearWithinLinearElement` | `SingleRoadLinearLocation/linearWithinLinearElement` | Je eines ein v3.7-`linearWithinLinearElement`, nach dem aus `Linear/linearWithinLinearElement`, falls es das gibt. Ein `Linear` mit solcher linearer Referenzierung wird eine `SingleRoadLinearLocation`. |
| `Point/pointExtension/extendedPoint/additonalPointAlongLinearElement` | `PointLocation/pointAlongLinearElement` | Je eines ein v3.7-`pointAlongLinearElement`, nach dem aus `Point/pointAlongLinearElement`, falls es das gibt. |
| `methodName` | — | Verworfen (Info): v3.7 nennt keine Methode; die Klasse des linearen Elements (zum Beispiel `LinearElementByPoints`) sagt, wie es angegeben ist. |
| `methodReference` | — | Verworfen (Warnung): v3.7 hat kein Attribut dafür. |
| `linearExtension/openlrExtendedLinear/openlrLineLocationReference` | `LinearLocation/openlrLinear/firstDirection` | Die ältere OpenLR-Form; siehe [OpenLR](mapping-v2.3_de.md#openlr). |
| `pointExtension/openlrExtendedPoint` | `PointLocation/openlrPointLocationReference` | Siehe [OpenLR](mapping-v2.3_de.md#openlr). |

Sind die linearen Elemente durch Punkte mit Koordinaten gegeben, zeichnet der Importer die GML-Linie
des Orts durch sie (siehe [Linie durch die Punkte](mapping-v2.3_de.md#linie-durch-die-punkte)). Das
RTTI-Profil enthält keine lineare Referenzierung. Es behält eine `SingleRoadLinearLocation` mit
OpenLR oder einer GML-Linie als `LinearLocation` mit derselben Linie (`profile.class-demoted`) und
entfernt das `pointAlongLinearElement` eines Punktes. Eine Meldung, die nur über lineare
Referenzierung ohne Koordinaten verortet ist, hat keine Ortsangabe des Profils; die Einschränkung
entfernt sie. Bei einer Meldung, die eine Ortsangabe des Profils behält, bleiben die Straßennamen
und -nummern der linearen Elemente: Der Importer schreibt sie auch in die Straßeninformation des
Orts (`supplementaryPositionalDescription/roadInformation`, siehe [Orte](mapping-v2.3_de.md#orte)).

Ein `Area` kann durch Polygone beschrieben sein (`areaExtension/areaExtended/polygonArea`); sie
werden ein GML-Multipolygon (siehe [Polygone](mapping-v2.3_de.md#polygone)).

## TMC-Ereignis

`situationExtension/situationExtended/tmcEvent` trägt die ALERT-C-Ereigniscodes der ganzen
Situation. Das Profil behandelt sie als Zusatzinformation: Die Meldungen müssen dasselbe Ereignis in
DATEX II abbilden. v3.7 hat kein Attribut für TMC-Codes; der Importer verwirft das Ereignis daher
und meldet es als Info.

## Bekanntes Problem: Schreibweise im Schema

Das Schema des Profils und das mit ihm veröffentlichte Datenmodell-Dokument schreiben zwei
Element- und Klassennamen ohne das zweite „i“: `additonalLinearWithinLinearElement` und
`additonalPointAlongLinearElement`, mit den Klassen `AdditonalLinearWithinLinearElement` und
`AdditonalPointAlongLinearElement`. Das ist ein bekanntes Problem der Profilversion 01-00-00. Feeds
folgen dem Schema; der Importer, das Go-Paket `datex2v2` und diese Seiten verwenden daher die
Schreibweise des Schemas. Ein Dokument, das `additionalLinearWithinLinearElement` schreibt, liegt
außerhalb des Profils: Der Decoder meldet das Element als unbekannt (Fehler
`decode.unknown-element`).
