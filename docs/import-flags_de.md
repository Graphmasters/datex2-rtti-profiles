# Import-Flags

English: [Import flags](import-flags.md)

Der Importer ist streng. Braucht ein Feed eine andere Behandlung, setzt seine Konfiguration ein
Flag. Flags gelten je Feed: Sie stehen unter `flags` in der Importer-Konfiguration oder auf der
Kommandozeile als `-flag name=wert`.

```json
{
  "profile": "mdm-baustellen-04-00-00",
  "flags": {
    "source-crs": "EPSG:25832",
    "point-coordinates-crs": "EPSG:25832",
    "validity-status": "planned"
  }
}
```

Der Importer prüft die Flags, wenn er gebaut wird: Ein unbekanntes Flag oder ein falscher Wert ist
ein Fehler, bevor eine Eingabe gelesen wird. Ein String-Flag darf als einfacher String angegeben
werden. Programme, die das Go-Modul nutzen, können eigene Flags ergänzen (siehe
[Architektur](architecture_de.md#eigene-flags)).

| Flag | Wert | Wirkung |
|---|---|---|
| [`source-crs`](#source-crs) | Koordinatensystem, z. B. `"EPSG:25832"` | System der GML-Koordinaten |
| [`point-coordinates-crs`](#point-coordinates-crs) | projiziertes System, z. B. `"EPSG:25832"` | Punktkoordinaten enthalten Hoch- und Rechtswert |
| [`srs-name-aliases`](#srs-name-aliases) | Objekt, z. B. `{"ETRS89 EPSG 25832": "EPSG:25832"}` | Liest `srsName`-Werte, die keine EPSG-Namen sind |
| [`linear-extension-pos-list`](#linear-extension-pos-list) | Elementname, z. B. `"{http://www.w3.org/2001/XMLSchema}any"` | Liest eine Linie aus einer rohen Koordinatenliste in `linearExtension` |
| [`zero-section-whole-element`](#zero-section-whole-element) | `true` oder `false` | Ein Abschnitt von 0 m bis 0 m umfasst sein ganzes lineares Element |
| [`operator-action-fallback`](#operator-action-fallback) | `"fail"` oder `"maintenance-works"` | Typ einer einfachen OperatorAction ohne bekannten Code |
| [`keep-rerouting-location`](#keep-rerouting-location) | `true` oder `false` | BaustellenInfo digital: Die Alternativroute bleibt der Ort ihrer Meldung |
| [`route-weight-scale`](#route-weight-scale) | `"percent"` oder `"fraction"` | StrategicRouting: Skala der Routengewichte |
| [`validity-status`](#validity-status) | ein `validityStatus` von v3.7, z. B. `"planned"` | Setzt den Gültigkeitsstatus jeder Meldung |
| [`roadworks-duration`](#roadworks-duration) | eine Baustellendauer von v3.7, z. B. `"longTerm"` | Dauer von Baustellen, die keine haben |
| [`deduplicate-ids`](#deduplicate-ids) | `true` oder `false` | Behält die erste von mehreren Situationen oder Meldungen mit derselben ID |
| [`simplify-lines`](#simplify-lines) | Objekt, z. B. `{"tolerance": 2, "min-points": 11}` | Vereinfacht lange Linien mit dem Douglas-Peucker-Algorithmus |

## Koordinatensysteme

Die Flags `source-crs` und `point-coordinates-crs` nehmen einen EPSG-Code in einer der Formen, die
GML verwendet: `EPSG:25832`, `urn:ogc:def:crs:EPSG::25832` oder
`http://www.opengis.net/def/crs/EPSG/0/25832`. Unterstützt sind die geografischen Systeme EPSG:4258
(ETRS89) und EPSG:4326 (WGS84) sowie die UTM-Nordzonen 28 bis 38 auf ETRS89 (EPSG:25828 bis 25838)
und auf WGS84 (EPSG:32628 bis 32638). Der Importer behandelt ETRS89 und WGS84 als gleich: In Europa
unterscheiden sie sich um weniger als einen Meter.

### source-crs

Das Koordinatensystem von GML-Koordinaten (`gmlLineString/posList`):

- ohne `srsName` sind die Koordinaten in diesem System;
- ein `srsName`, der ein projiziertes System nennt, wird nur angenommen, wenn dieses Flag dasselbe
  System nennt. Koordinaten in einem projizierten System werden in Breite und Länge umgerechnet;
  das Flag bestätigt also, dass der Feed meint, was sein `srsName` sagt.

Ohne das Flag gelten GML-Koordinaten ohne `srsName` als WGS84, und ein projizierter `srsName` ist
ein Fehler (`coords.crs`).

### point-coordinates-crs

Manche Feeds schreiben projizierte Koordinaten in `pointCoordinates`: den Hochwert in `latitude`
und den Rechtswert in `longitude`. Dieses Flag sagt das und nennt das projizierte System; der
Importer rechnet die Werte in Breite und Länge um. Werte, die geografisch aussehen, sind dann ein
Fehler, damit ein Feed auffällt, der beides mischt. Ein geografisches System ist als Wert nicht
erlaubt.


### srs-name-aliases

Manche Feeds schreiben einen `srsName`, der das System mit eigenen Worten nennt statt in einer der
Formen oben, zum Beispiel `ETRS89 EPSG 25832`. Ohne dieses Flag ist ein solcher `srsName` ein
Fehler (`coords.crs`). Das Flag ordnet jedem solchen Wert, genau so geschrieben wie im Feed, das
System zu, das er meint:

```json
{
  "profile": "bid-roadworks-04-03-00",
  "flags": {
    "source-crs": "EPSG:25832",
    "srs-name-aliases": {"ETRS89 EPSG 25832": "EPSG:25832"}
  }
}
```

Ein Alias zählt, als nennte der `srsName` das System selbst; ein projiziertes System braucht also
weiterhin [`source-crs`](#source-crs) als Bestätigung. Nach der Umwandlung nennt der Bericht, wie oft
jeder Alias gelesen wurde (Info `flag.applied`). Ein leeres Objekt, ein leerer Alias oder ein nicht
unterstütztes System ist ein Fehler, wenn der Importer gebaut wird.

## linear-extension-pos-list

Manche Feeds legen die Linie einer Ortsangabe außerhalb des Schemas ab: Ein Element, das sie in
`linearExtension` ergänzen, enthält die Koordinatenpaare als Text, wie eine GML-`posList`. Das
Schema nimmt dort jedes Element aus einem anderen Namespace an, gibt ihm aber keine Bedeutung.
Ohne dieses Flag verwirft der Importer es deshalb als Erweiterungsinhalt
(`convert.dropped-extension`). Die Ortsangabe hat dann keine Koordinaten, und das RTTI-Profil
entfernt die Meldung (`profile.dropped-record`).

Das Flag nennt dieses Element, als `"{namespace}name"`, oder als `"name"` für ein Element ohne
Namespace:

```json
{
  "profile": "mdm-verkehrsmeldungen-01-00-00",
  "flags": {
    "linear-extension-pos-list": "{http://www.w3.org/2001/XMLSchema}any"
  }
}
```

Der Importer liest den Text wie eine `posList` ohne `srsName` und schreibt ihn als `gmlLineString`
der v3.7-Ortsangabe, mit denselben Prüfungen:

- die Paare sind WGS84, Breite vor Länge, außer [`source-crs`](#source-crs) nennt ein anderes
  System;
- weniger als zwei Paare, eine ungerade Anzahl Zahlen oder ein Wert, der keine Zahl ist, ist ein
  Fehler (`coords.invalid`), ebenso ein Kindelement in dem Element;
- Paare, die nach Länge vor Breite aussehen, sind ein Fehler (`coords.axis-order`);
- ein Paar, das dem Paar davor gleicht, auch nach dem Runden projizierter Koordinaten auf
  7 Nachkommastellen, entfällt (Info `coords.repeated-vertex`), und eine Liste, die danach weniger
  als zwei verschiedene Paare hat, ist ein Fehler (`coords.invalid`).

Jede so gelesene Linie ist eine Info (`flag.applied`). Hat die Ortsangabe schon einen
`gmlLineString` des Schemas (MDM Baustellen), gewinnt diese Linie, und die Liste wird mit einer
Warnung verworfen. Enthält eine Erweiterung mehrere solche Elemente, wird das erste gelesen
(Warnung `convert.cardinality`). Anderer roher Inhalt der Erweiterung wird weiter als verworfen
gemeldet.

## zero-section-whole-element

Das Verkehrsmeldungsprofil und StrategicRouting verorten über Abschnitte linearer Elemente. Ein
lineares Element, das durch Punkte mit Koordinaten gegeben ist (`LinearElementByPoints`), ist eine
Linie durch diese Punkte, und ein Abschnitt reicht von einem Abstand vom Anfang seines Elements bis
zu einem anderen (`DistanceFromLinearElementStart`). Der Importer zeichnet die GML-Linie des Orts
durch die Punkte und schneidet sie auf die Abschnitte zu (siehe
[Linie durch die Punkte](mapping-v2.3_de.md#linie-durch-die-punkte)).

Manche Feeds schreiben jeden Abschnitt von 0 m bis 0 m und meinen das ganze lineare Element.
Wörtlich gelesen hat ein solcher Abschnitt keine Länge: Ohne dieses Flag zeichnet der Importer keine
Linie und warnt (`location.points-line`). Mit `true` liest er einen solchen Abschnitt als das ganze
lineare Element. `false` wirkt wie ein nicht gesetztes Flag.

## operator-action-fallback

In v2.3 kann eine Meldung eine einfache `OperatorAction` sein; in v3.7 ist diese Klasse abstrakt.
Im MDM-Profil gibt der Maßnahmencode den Meldungstyp vor (siehe
[MDM-Abbildung](mapping-mdm_de.md#einfache-operatoraction-abbildung-20)); im
Verkehrsmeldungsprofil ist eine leere eine Meldung „Sonstiges“ (siehe
[MDM Verkehrsmeldungen](mapping-traffic-messages_de.md#meldungstypen)), und das Flag gilt nicht.
Dieses Flag entscheidet, was mit einer einfachen Betreibermaßnahme ohne bekannten Code im
MDM-Profil geschieht, und mit jeder einfachen Betreibermaßnahme in den anderen Profilen (Vanilla
v2.3, BaustellenInfo digital und StrategicRouting), die keine Tabelle der Maßnahmencodes haben:

- `"fail"` (Standard): Die Meldung ist ein Fehler (`mdm.action-plan`);
- `"maintenance-works"`: Sie wird `MaintenanceWorks` mit `roadMaintenanceType` `roadworks`
  (Info `operator-action.fallback`).

## keep-rerouting-location

Im Profil BaustellenInfo digital ist der Ort einer `ReroutingManagement`-Meldung die
Alternativroute selbst. Der Importer verschiebt sie nach `alternativeRoute` und verortet die Meldung
über die anderen Meldungen ihrer Situation (siehe
[BaustellenInfo digital](mapping-bid_de.md#alternativrouten)). Mit `true` lässt der Importer den Ort,
wie er ist, und ergänzt keine `alternativeRoute`, für einen Feed, der seine Umleitungsmeldungen über
die Sperrung verortet. `false` wirkt wie ein nicht gesetztes Flag.

## route-weight-scale

StrategicRouting gibt den Anteil einer Route für eine Menge von Fahrzeugen als `weight` an, als
Prozentwert: Über die Routen einer Routenstrategie ergeben die Anteile einer Fahrzeugmenge zusammen
100. Manche Feeds schreiben Bruchteile, die zusammen 1 ergeben. Das Flag nennt die Skala:

- `"percent"`, wie ein nicht gesetztes Flag: Die Gewichte sind Anteile in Prozent;
- `"fraction"`: Die Gewichte sind Bruchteile, und der Importer multipliziert sie mit 100.

Ohne das Flag sind Anteile, die zusammen 1 statt 100 ergeben, ein Fehler (`routes.allocation`); ein
Feed mit Bruchteilen fällt also auf (siehe
[StrategicRouting](mapping-strategic-routing_de.md#routenanteile)).

## validity-status

Setzt `validity/validityStatus` jeder Meldung und jeder Gesamtsituation auf den angegebenen Wert,
zum Beispiel `"planned"` für einen Feed geplanter Baustellen, der sie als `active` sendet. Die
Werte sind die von `ValidityStatusEnum` in v3.7: `active`, `suspended`,
`definedByValidityTimeSpec`, `planned`. Der Bericht nennt, wie viele Meldungen sich geändert haben
(`flag.applied`).

## roadworks-duration

Setzt `roadworksDurationClassification` jeder Baustellenmeldung, die keine hat, zum Beispiel
`"longTerm"` für einen Feed, der nur Langzeitbaustellen sendet. Die Werte sind die von
`RoadworksDurationEnum` in v3.7: `longTerm`, `mediumTerm`, `shortTerm`. Meldungen mit einer Dauer
behalten sie.

## deduplicate-ids

Situations- und Meldungs-IDs müssen eindeutig sein, innerhalb einer Eingabe und über mehrere
Eingaben, die zu einer Publikation zusammengefasst werden. Ohne dieses Flag ist eine doppelte ID
ein Fehler (`ids.duplicate`).

Mit `true` gewinnt die erste Situation oder Meldung mit einer ID, in der Reihenfolge der Eingaben,
und spätere mit derselben ID entfallen vor der Umwandlung. Der Bericht führt jede davon als Warnung
und unter „dropped“ auf. `false` wirkt wie ein nicht gesetztes Flag.

## simplify-lines

Manche Feeds zeichnen ihre Linien mit viel mehr Stützpunkten, als ein Router oder eine Karte
braucht, und mit Zickzacks von wenigen Zentimetern, an denen die Linie auf sich selbst zurückläuft;
Prüfungen von Polylinien zählen das als Fehler. Dieses Flag vereinfacht die GML-Linien linearer
Ortsangaben mit dem Douglas-Peucker-Algorithmus:

```json
{
  "profile": "mdm-baustellen-04-00-00",
  "flags": {
    "source-crs": "EPSG:25832",
    "simplify-lines": {"tolerance": 2, "min-points": 11}
  }
}
```

- `tolerance` (Pflicht): ein Abstand in Metern größer als 0. Die vereinfachte Linie behält den
  ersten und den letzten Stützpunkt und jeden Stützpunkt, der weiter als dieser Abstand von ihr
  entfernt liegt; kein Stützpunkt der ursprünglichen Linie liegt also weiter als `tolerance` vom
  Ergebnis entfernt. Die behaltenen Stützpunkte sind Stützpunkte der ursprünglichen Linie; keiner
  wird verschoben.
- `min-points` (optional, mindestens 3, Vorgabe 3): Nur Linien mit mindestens so vielen
  Stützpunkten werden vereinfacht; `11` vereinfacht Linien mit mehr als 10 Stützpunkten.

Der Importer vereinfacht nach der Umwandlung, vor der Beschränkung auf das RTTI-Profil, jede Linie
einer linearen Ortsangabe: in Meldungen, in der Zusammenfassung der Situation, in Gruppen von
Ortsangaben und in Alternativrouten. Polygone bleiben, wie sie sind. Abstände werden in einer Ebene
um die mittlere Breite jeder Linie gemessen. Der Bericht hat eine Info (`flag.applied`) mit der
Anzahl der vereinfachten Linien und ihren Stützpunkten vorher und nachher.

Der Algorithmus entfernt Kehren, die kürzer als die Toleranz sind, behält aber eine, die weiter
hinausläuft: Eine Linie, die Dutzende Meter über eine Kreuzung hinausschießt und zurückkommt, tut
das auch danach. Die Vereinfachung ändert die meisten Linien eines Feeds um bis zur Toleranz;
sie passt nur dort, wo diese Genauigkeit nicht gebraucht wird.
