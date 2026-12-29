# Architektur

English: [Architecture](architecture.md)

Das Go-Modul `github.com/Graphmasters/datex2-rtti-profiles` liest DATEX II v2, wandelt es in
DATEX II v3.7 um und schreibt v3.7 als XML oder JSON. Für Baustellen und Sperrungen gibt es auch den
Rückweg ([Export nach MDM Baustellen](export-mdm_de.md)). Diese Seite zeigt seine Pakete und die
Schritte eines Imports.

## Pakete

```mermaid
flowchart LR
  cli["cmd/datex2convert<br/>Kommandozeilen-Konverter"]
  importer["importer<br/>Konfiguration, Flags, Regeln, Ablauf"]
  exporter["exporter<br/>v3.7 nach MDM Baustellen: Regeln, Verluste"]
  v2["datex2v2<br/>v2-Vereinigung, XML"]
  v2profile["datex2v2/profile<br/>v2-Profiltabellen, Check und Restrict"]
  v3["datex2v3<br/>v3.7-Modell, XML und JSON"]
  rtti["datex2v3/rtti<br/>RTTI-Profil, Restrict und Check"]
  geo["geo<br/>srsName, UTM nach Breite und Länge"]
  diag["diag<br/>Befunde und Bericht"]
  rt["internal/d2rt<br/>Codecs, Mapper, Profilprüfung"]
  cli --> importer
  cli --> v3
  cli --> exporter
  exporter --> v2
  exporter --> v2profile
  exporter --> v3
  exporter --> geo
  exporter --> rt
  importer --> v2
  importer --> v2profile
  importer --> v3
  importer --> rtti
  importer --> geo
  importer --> rt
  v2profile --> v2
  rtti --> v3
  v2 --> rt
  v3 --> rt
  v2profile --> rt
  rtti --> rt
  rt --> diag
```

| Paket | Inhalt |
|---|---|
| `datex2v3` | Go-Structs für das Situationsmodell von DATEX II v3.7 (Namensräume `com`, `comx`, `sit`, `loc`, `locx`, `rer`), XML-Decoder und -Encoder mit festen Namensraumpräfixen, JSON-Decoder und -Encoder. Erzeugt aus dem vollständigen v3.7-Modell, exportiert aus dem Webtool. |
| `datex2v3/rtti` | Das Profil `rtti-situation-v3.7` als Tabelle: `Restrict` entfernt, was das Profil nicht erlaubt, `Check` meldet es. |
| `datex2v2` | Go-Structs für DATEX II v2: das Vanilla-Modell plus die typisierten Erweiterungen der deutschen Profile, als eine Vereinigung. XML-Decoder und -Encoder. |
| `datex2v2/profile` | Eine Tabelle je v2-Profil (`datex2-v2.3`, `mdm-baustellen-04-00-00`, `mdm-verkehrsmeldungen-01-00-00`, `bid-roadworks-04-03-00`, `strategic-routing-01-00-00`), jede mit der DATEX-II-Version, die ihr Schema nennt: `Check` meldet, was ein Dokument über sein Profil hinaus enthält, `Restrict` entfernt es, `BaseVersion` nennt die Version. |
| `importer` | Der Import von v2 nach v3.7: Konfiguration, Flag-Registry, Umwandlungsregeln, Ablauf. |
| `exporter` | Der Export von v3.7 nach v2 für Baustellen und Sperrungen ([Export nach MDM Baustellen](export-mdm_de.md)). |
| `diag` | `Issue` (Code, Schwere, Pfad, Situations- und Meldungs-ID, Text), `Report`. |
| `geo` | Liest GML-`srsName`-Werte und rechnet UTM-Koordinaten (Zonen auf ETRS89 und WGS84) in Breite und Länge um. |
| `cmd/datex2convert` | Der [Kommandozeilen-Konverter](cli_de.md). |
| `internal/d2rt` | Die Laufzeit, die die erzeugten Pakete teilen: XML- und JSON-Codecs, gesteuert über Struct-Tags, der Mapper, der v2 über die Namen nach v3.7 kopiert, und die Prüfung, die ein Dokument gegen eine Profiltabelle prüft oder auf sie beschränkt. |
| `internal/mdm` | Was Importer und Exporter zu MDM Baustellen teilen: die Maßnahmencodes, der Fahrstreifencode und die Erweiterung, die ihn mitführt. `internal/loc` enthält die gemeinsamen Hilfen für Orte in v3.7. |
| `schemas/internal/gen` | Der Code-Generator, im eigenen Modul `schemas`, damit das veröffentlichte Modul weder ihn noch die Schemas enthält: liest XML Schema und JSON Schema, schreibt die Modellpakete, die Profiltabellen und die Diagramme der Modellseiten. |

Die Modellpakete sind erzeugt und passen deshalb immer zu den Schemas. Ein Test erzeugt sie neu und
schlägt fehl, wenn eine eingecheckte Datei abweicht.

## Ablauf eines Imports

```mermaid
flowchart TD
  subgraph each["für jede Eingabe"]
    decode["v2-XML lesen"] --> declared["angegebene Erweiterung mit dem konfigurierten Profil vergleichen"]
    declared --> conformance["gegen das v2-Profil prüfen (input.*)"]
    conformance --> decoded["Flags der Stufe Decoded"]
    decoded --> ids["Situations- und Meldungs-IDs eindeutig über alle Eingaben"]
  end
  ids --> convert["jede Eingabe umwandeln: Kernregeln + Profilregeln, abgeleitete Meldungen"]
  convert --> merge["zu einer Publikation zusammenführen"]
  merge --> derivedIDs["IDs abgeleiteter Meldungen eindeutig"]
  derivedIDs --> waive1["Ausnahmen (Waiver)"]
  waive1 --> policy["on-error drop-situation oder drop-record: Situationen oder Meldungen mit Fehlern weglassen"]
  policy --> converted["Flags der Stufe Converted"]
  converted --> restrict["auf das RTTI-Profil beschränken (außer vollständiges Modell)"]
  restrict --> waive2["Ausnahmen (Waiver)"]
  waive2 --> result{"Fehler ohne Ausnahme und on-error fail?"}
  result -- ja --> failed["Fehler ErrFailed, mit Payload und Bericht"]
  result -- nein --> payload["v3.7-Payload und Bericht"]
```

Jeder Schritt schreibt seine Befunde in einen gemeinsamen Bericht. Ein Befund hat eine Schwere: Ein
**Fehler** lässt den Import fehlschlagen (oder entfernt mit [`on-error`](#fehler) seine Situation
oder Meldung), eine **Warnung** kennzeichnet geänderte oder verworfene Inhalte, eine **Info**
dokumentiert eine Entscheidung. Bei mehreren Eingaben nennt jeder Befund seine Eingabe.

Der Importer ist streng: Was er nicht umwandeln kann, ist ein Fehler und wird nie stillschweigend
verworfen. Braucht ein Feed eine andere Behandlung, bekommt er ein Flag in seiner Konfiguration
(siehe [Import-Flags](import-flags_de.md)).

## Konfiguration

Ein Import wird je Feed mit `importer.Config` konfiguriert. Ein Programm bettet sie als JSON in
seine eigene Feed-Konfiguration ein:

```json
{
  "format": "datex2-v2-xml",
  "profile": "mdm-baustellen-04-00-00",
  "flags": {"source-crs": "EPSG:25832", "point-coordinates-crs": "EPSG:25832"},
  "on-error": "fail"
}
```

| Feld | Werte |
|---|---|
| `format` | `datex2-v2-xml` (Standard) |
| `profile` | `datex2-v2.3`, `mdm-baustellen-04-00-00`, `mdm-verkehrsmeldungen-01-00-00`, `bid-roadworks-04-03-00`, `strategic-routing-01-00-00` |
| `flags` | Flag-Name auf JSON-Wert; ein String-Flag darf als einfacher String angegeben werden |
| `on-error` | `fail` (Standard), `drop-situation` oder `drop-record` (siehe [Fehler](#fehler)) |

Der Importer wendet die Regeln des konfigurierten Profils an. Er errät das Profil nie aus dem
Inhalt; ein abweichender `extensionName` im Dokument ist nur eine Warnung (`import.config`).

### Fehler

`on-error` legt fest, was ein Fehler bewirkt, den kein Flag ausnimmt:

| Wert | Wirkung |
|---|---|
| `fail` | Der Import schlägt fehl; der Konverter schreibt keine Ausgabe. |
| `drop-situation` | Jede Situation mit einem Fehler entfällt. |
| `drop-record` | Jede Meldung mit einem Fehler entfällt, samt den aus ihr abgeleiteten Meldungen. Die übrigen Meldungen der Situation bleiben. Eine Situation entfällt, wenn der Fehler sie selbst und nicht eine Meldung betrifft oder wenn keine Meldung übrig ist. |

Der Bericht behält die Fehler und nennt unter „dropped“, was entfallen ist. Ein Fehler des
Decoders, etwa ein Wert, der sich nicht lesen lässt, gehört zu keiner Situation: Er steht im
Bericht und lässt nichts entfallen. Mit `drop-record` kann eine Meldung, die bleibt, weiterhin eine
entfallene Meldung als `managedCause` nennen.

## Das Modul verwenden

```go
cfg, err := importer.ParseConfig(feedConfigJSON)
if err != nil {
	return err
}
im, err := importer.New(cfg) // unbekannte Flags und falsche Werte scheitern hier
if err != nil {
	return err
}
payload, report, err := im.Import(ctx, body)
for _, issue := range report.Issues {
	log.Print(issue)
}
if err != nil {
	return err // errors.Is(err, importer.ErrFailed), wenn die Eingabe Fehler hat
}
_, err = datex2v3.EncodeJSON(w, payload)
```

Ein `Importer` wird einmal je Konfiguration gebaut und darf nebenläufig verwendet werden.
`ImportAll` fasst mehrere Eingaben zu einer Publikation zusammen. Optionen:

- `importer.WithFullModel()` behält das vollständige v3.7-Modell, statt es auf das RTTI-Profil zu
  beschränken;
- `importer.WithRegistry(r)` verwendet eine Flag-Registry mit eigenen Flags (siehe unten);
- `importer.WithLocationResolver(lr)` wandelt Orte ohne Koordinaten (Stationierung,
  Location-Tabellen) in Orte von v3.7 um. Das Modul liefert keinen Resolver mit.

## Eigene Flags

Der Importer hat keinen globalen Zustand. Eigene Flags kommen in eine Kopie der eingebauten
Registry:

```go
reg, err := importer.Builtin().With(importer.FlagSpec{
	Name:  "my-flag",
	Usage: "what it does",
	Stage: importer.StageConverted,
	Parse: parseMyFlag, // gibt ein unveränderliches importer.Flag zurück
})
im, err := importer.New(cfg, importer.WithRegistry(reg))
```

Ein Flag-Wert implementiert `importer.Flag` und, je nachdem, was er tut, eines oder mehrere von:

- `DecodedHook`: ändert das gelesene v2-Dokument vor der Umwandlung;
- `ConvertedHook`: ändert die vollständige v3.7-Payload vor der Profilbeschränkung;
- `Waiver`: nimmt Fehler aus, zum Beispiel einen bekannten Fehler eines Feeds. Ein ausgenommener
  Fehler lässt den Import nicht mehr fehlschlagen; er bleibt mit dem Namen des Flags im Bericht
  (`waivedBy`).
