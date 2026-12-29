# Export nach MDM Baustellen 04-00-00

English: [Export to MDM Baustellen 04-00-00](export-mdm.md)

Das Paket `exporter` wandelt DATEX II v3.7 zurück in DATEX II v2 des deutschen Baustellenprofils „MDM
Datenmodell für Baustellen“, Version 04-00-00. Es ist das Gegenstück zum Importer
([MDM Baustellen abbilden](mapping-mdm_de.md)) und auf den Gegenstand des Profils begrenzt:
Baustellen, Sperrungen und die zugehörigen Geschwindigkeitsbeschränkungen. Auf der Kommandozeile ist es
[`datex2convert -export`](cli_de.md#export).

Das Profil hat viel weniger Platz als v3.7, deshalb verliert der Export Inhalte. Der Bericht nennt
jeden Verlust:

- Eine **Warnung** ist Inhalt, für den das Profil keinen Platz hat; die Meldung bleibt ohne ihn
  richtig.
- Ein **Fehler** ist Inhalt, dessen Verlust die Aussage der Meldung ändern würde, etwa eine Sperrung nur
  für Lkw, oder Inhalt, den das Profil verlangt und v3.7 nicht hat.
- Eine **Info** dokumentiert eine Entscheidung.

Die Ausgabe hält immer die Profiltabelle ein, die aus dem MDM-Schema erzeugt ist (siehe aber
[ALERT-C](#alert-c)): Klassen, Attribute,
Kardinalitäten und Aufzählungswerte. Was ihr widerspricht, wird entfernt und gemeldet (`profile.*`);
eine Meldung, der ein Pflichtattribut fehlt, ist ein Fehler. Muster und Längen stehen nicht in der
Tabelle; Tests prüfen die Ausgabe aller Beispiele des Repositorys gegen das Schema selbst.

## ALERT-C

**Der Export eines MDM-Feeds, der über v3.7 gelaufen ist, hat kein ALERT-C und entspricht deshalb nicht
dem Profildokument 04-00-00**, obwohl er gegen das Schema gültig ist. Der Importer wandelt ALERT-C nicht
um, es gibt also nichts zurückzuschreiben.

Das Profildokument (Abschnitte 3.1 und 5.6) verlangt ALERT-C für Baustellen und Sperrungen überall, wo es
Location-Codes (LCL) gibt; nur Baustellen im untergeordneten Netz ohne solche Codes sind befreit. Im
Schema sind `alertCLinear` und `alertCPoint` optional. Deshalb fällt das Fehlen weder dem Schema noch der
Profilprüfung auf, und der Bericht sagt nichts dazu.

Diese Lücke ist beabsichtigt, in der Erwartung, dass ALERT-C in künftigen Versionen des Profils optional
wird. Bis dahin ist mit dem Empfänger zu klären, ob er Orte ohne ALERT-C annimmt: Die Ausgabe enthält
Koordinaten, GML-Linienzüge und OpenLR, soweit die Eingabe sie hat. Hat eine v3.7-Eingabe aus anderer
Quelle ALERT-C, schreibt der Exporter es.

## Rundlauf

MDM → v3.7 → MDM → v3.7 ergibt für den Inhalt, den der Exporter abdeckt, zweimal dasselbe
v3.7-Dokument. Ein Test prüft das mit dem vollständigen Modell und mit dem RTTI-Profil. Ausnahmen:

- Was der Import verwirft, kommt nicht zurück: ALERT-C-Orte, `roadworksLayout`, `minimumSpeedLimit`,
  Kommentartypen, die v3.7 nicht hat, `closedLanes` ohne Fahrstreifencode.
- Der Import ergänzt an den Orten der Zusammenfassung Straßennamen und die Zahl der Fahrstreifen. Ein
  Punkt hat dafür in MDM keinen Platz; der Export meldet das.
- Mehrere Fahrstreifenbreiten kommen als eine zurück, die kleinste, für alle Fahrstreifen. Koordinaten
  kommen in WGS84 zurück.

## Fahrstreifencode

v3.7 hat kein Attribut für den Fahrstreifencode (`laneStatusCoded`), und die Fahrstreifen, die es
benennen kann, decken die Gegenrichtung und verengte Fahrstreifen nicht ab. Der Importer führt den
originalen Code deshalb in der Erweiterung des Impact mit, die das RTTI-Profil erlaubt:

```xml
<sit:impact>
  <sit:numberOfOperationalLanes>2</sit:numberOfOperationalLanes>
  <sit:_impactExtension>
    <laneStatusCoded xmlns="https://graphmasters.github.io/datex2-rtti-profiles/extension/mdm/1">sluuu2xoors</laneStatusCoded>
  </sit:_impactExtension>
</sit:impact>
```

In JSON ist es die Eigenschaft `mdmLaneStatusCoded` von `sitImpactExtensionG`. Der Code ist der erste
zutreffende aus dieser Liste:

1. Der Code der Erweiterung, außer er widerspricht `numberOfOperationalLanes` der Meldung: Dann hat
   jemand die Meldung nach dem Import geändert, und der alte Code wäre falsch (Warnung).
2. Ein Code aus den Fahrstreifen der Meldung, zum Beispiel `2xoo`, wenn die ursprüngliche Zahl der
   Fahrstreifen bekannt ist und genau die genannten Fahrstreifen gesperrt sind. Er beschreibt nur die
   Fahrtrichtung (Info).
3. Ein leerer Code, der in MDM „keine Information“ bedeutet. Bei einer Fahrstreifensperrung nennen dann
   `closedLanes`, `lanesRestricted` und `hardShoulderStatus`, was gesperrt ist.

## Meldungen

| v3.7 | MDM |
|---|---|
| `ConstructionWorks`, `MaintenanceWorks` | Dieselbe Klasse. |
| `RoadOrCarriagewayOrLaneManagement` für eine Sperrung, eine Beschränkung oder eine Verkehrsführung | Dieselbe Klasse. MDM hat die Typen `roadClosed`, `carriagewayClosures`, `lanesDeviated`, `newRoadworksLayout` und `other`; die anderen Typen werden `other`, und `closedPermanentlyForTheWinter` wird `roadClosed` (Warnung `export.type`). |
| `SpeedManagement` | Dieselbe Klasse. |
| Alles andere, etwa Unfälle, Alternativrouten oder die Freigabe des Standstreifens | Entfällt und steht unter „dropped“ (Warnung `export.scope`). |

**Abgeleitete Meldungen.** Der Importer macht aus dem Fahrstreifencode und den Beschränkungen einer
MDM-Meldung eigene Meldungen. Der Exporter schreibt eine solche Meldung zurück in die Meldung, die sie
als Ursache nennt (`managedCause`), wenn beide denselben Ort, dieselbe Zeit und denselben Status haben,
die Quelle sie ausdrücken kann und sie sonst nichts aussagt (Info `export.folded`). Das hängt nicht an
IDs und gilt deshalb auch für Meldungen anderer Herausgeber. Sonst bleibt die Meldung eigenständig.

| v3.7-Meldung | Attribut der Quellmeldung in MDM |
|---|---|
| `speedRestrictionInOperation` | `mainSpeedLimit` |
| `weightRestrictionInOperation` | `laneRestriction/maxVehicleWeight` für `allLanesCompleteCarriageway` |
| `heightRestrictionInOperation` | `residualHeight` |
| `laneClosures`, `roadClosed`, `contraflow`, `singleAlternateLineTraffic` | Steht schon im Fahrstreifencode. |

**Fahrzeuge.** MDM kann eine Maßnahme auf Fahrzeuge über einem Gewicht oder einer Höhe begrenzen, aber
nicht auf eine Fahrzeug- oder Verkehrsart. Eine Sperrung über 7,5 t wird `other` mit
`maxVehicleWeight`, damit sie nicht als Sperrung für alle gelesen wird. Das Profil sagt nicht, ob ein Gewicht das
tatsächliche oder das zulässige ist, und der Importer liest es als das tatsächliche. Ein anderer
`typeOfWeight`, etwa `maximumPermitted`, geht deshalb verloren (Warnung `export.limit`). Eine Maßnahme nur für bestimmte
Fahrzeuge, etwa Lkw, ist ein Fehler (`export.vehicles`).

**Maßnahmencode.** MDM verlangt `actionPlanIdentifier`. Eine Meldung ohne Code bekommt den Code aus
[Abbildung 20](mapping-mdm_de.md#einfache-operatoraction-abbildung-20) für ihre Klasse, ihren Typ und ihren Gegenstand. Passen mehrere
Codes, wird der erste geschrieben, und die Warnung `export.action-plan` nennt die anderen; passt
keiner, ist es S1 (Sonstiges).

## Attribute

| v3.7 | MDM | Regel |
|---|---|---|
| — | `situation/@version` | v3.7 hat keine Version der Situation: die höchste Version ihrer Meldungen (Info). |
| `confidentiality` fehlt | `headerInformation/confidentiality` | MDM verlangt einen Wert. Ein Fehler, außer die Konfiguration nennt einen: Der Exporter entscheidet nicht, wer den Inhalt nutzen darf. |
| `situationSummary` | `overallSituation` | |
| `validityStatus` `planned` | `definedByValidityTimeSpec` | v2 hat den Wert nicht (Warnung). |
| Wiederkehrende besondere Tage | — | Ein Fehler: Ohne sie würde die Meldung zu anderen Zeiten gelten. |
| `probabilityOfOccurrence` außer `certain` | — | Ein Fehler: Das Profil hat keinen anderen Wert. |
| `residualLaneWidth` | `laneRestriction/minLaneWidth` für `allLanesCompleteCarriageway` | |
| `gmlLineString` | `linearExtended/gmlLineString` | `EPSG:4326`, Breite und Länge. Eine projizierte Linie wird umgerechnet. |
| `roadInformation` | `gmlLineString/roadInformation` | `roadNumber` und `roadDestination`. Ein `roadName`, den kein lineares Element hat, geht verloren (Warnung `export.road`). |
| `openlrLinear`, `openlrPointLocationReference` | `openlrExtendedLinear`, `openlrExtendedPoint` | |
| Flächen | — | Ein Fehler: Das Profil hat Punkte, Linien und Gruppen davon. |

Eine Meldung, der kein Ort bleibt, ist ein Fehler (`export.no-position`).

## Versionen des Profils

Was sich zwischen Versionen unterscheidet, ist ein Eintrag in der Tabelle der Ziele
(`exporter/config.go`): das Profil, gegen das geprüft wird, Name und Version, die das Dokument angibt,
und die Regeln. Eine neue Version, etwa eine, in der ALERT-C optional ist, braucht ihr Schema in
`schemas/v2`, ihre Profiltabelle und einen Eintrag.

## Das Paket verwenden

```go
e, err := exporter.New(exporter.Config{
	Profile:         exporter.ProfileMDM,
	OnError:         exporter.OnErrorDropRecord, // Standard: fail
	Confidentiality: datex2v2.ConfidentialityValueNoRestriction,
})
if err != nil {
	return err
}
doc, report, err := e.Export(payload)
if err != nil {
	return err // errors.Is(err, exporter.ErrFailed), wenn die Eingabe Fehler hat
}
_, err = datex2v2.EncodeXML(w, doc)
```

`on-error` hat dieselben Werte wie im [Importer](architecture_de.md#fehler).
