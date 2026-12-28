# Kommandozeilen-Konverter

English: [Command-line converter](cli.md)

`datex2convert` wandelt DATEX II v2 als XML in DATEX II v3.7 um, als XML oder JSON. Er ist eine
dünne Hülle um das Go-Paket `importer` und verhält sich genau wie dieses. Mit `-export` wandelt er
v3.7 zurück in das MDM-Baustellenprofil, mit dem Paket `exporter`.

## Installieren

```bash
go install github.com/Graphmasters/datex2-rtti-profiles/cmd/datex2convert@latest
```

## Aufruf

```text
datex2convert [Optionen] [ein.xml ... | -]
```

| Option | Bedeutung |
|---|---|
| `-config datei` | Importer-Konfiguration als JSON, dieselbe Form, die eine Feed-Konfiguration einbettet (siehe [Architektur](architecture_de.md#konfiguration)). |
| `-profile name` | Eingabeprofil, überschreibt die Konfiguration: `datex2-v2.3`, `mdm-baustellen-04-00-00`, `mdm-verkehrsmeldungen-01-00-00`, `bid-roadworks-04-03-00` oder `strategic-routing-01-00-00`. |
| `-flag name=wert` | Import-Flag, überschreibt die Konfiguration; wiederholbar. Ein Wert, der kein gültiges JSON ist, gilt als String; ein Name allein heißt `true`. Siehe [Import-Flags](import-flags_de.md). |
| `-on-error strategie` | Was ein Fehler bewirkt, überschreibt die Konfiguration: `fail` (Standard), `drop-situation` oder `drop-record` (siehe [Fehler](architecture_de.md#fehler)). |
| `-output xml\|json` | Ausgabeformat, Standard `xml`. |
| `-full` | Das vollständige DATEX-II-v3.7-Modell behalten, statt es auf das RTTI-Profil zu beschränken. |
| `-gzip` | Die Ausgabe mit gzip komprimieren, auf der höchsten Stufe. Der Bericht bleibt unkomprimiert. |
| `-o datei` | Ausgabedatei, Standard stdout. |
| `-report datei` | Den Bericht als JSON in diese Datei schreiben statt als Text nach stderr. |
| `-v` | Textbericht: auch Infos auflisten. |
| `-export name` | Stattdessen v3.7 in dieses v2-Profil umwandeln: `mdm-baustellen-04-00-00`. Siehe [Export](#export). |
| `-confidentiality wert` | Mit `-export`: die Vertraulichkeit von Situationen, die keine haben, zum Beispiel `noRestriction`. |

Die Eingaben sind Dateien; `-` (einmal) liest stdin. Ohne Eingabe liest `datex2convert` stdin. Eine
Eingabe darf gzip-komprimiert sein, auch auf stdin: `datex2convert` erkennt das an ihren ersten
Bytes, nicht am Namen, und entpackt sie. Ein Profil ist Pflicht, aus `-config` oder `-profile`.

Einen MDM-Feed mit UTM-Koordinaten in JSON nach v3.7 umwandeln:

```bash
datex2convert -profile mdm-baustellen-04-00-00 -flag source-crs=EPSG:25832 -flag point-coordinates-crs=EPSG:25832 -output json -o roadworks.json roadworks.xml
```

Dasselbe mit einer Konfigurationsdatei:

```json
{
  "profile": "mdm-baustellen-04-00-00",
  "flags": {"source-crs": "EPSG:25832", "point-coordinates-crs": "EPSG:25832"}
}
```

```bash
datex2convert -config feed.json -output json -o roadworks.json roadworks.xml
```

Die Ausgabe gzip-komprimiert schreiben, etwa um sie zu veröffentlichen:

```bash
datex2convert -config feed.json -gzip -o roadworks.xml.gz roadworks.xml
```

Der gzip-Kopf enthält weder Dateinamen noch Zeit; dieselbe Eingabe ergibt also immer dieselben Bytes.

## Mehrere Eingaben

Mehrere Eingaben desselben Profils werden zu einer Publikation. Der Kopf der Publikation kommt aus
der ersten Eingabe, die Publikationszeit ist die späteste. Situations- und Meldungs-IDs müssen über
alle Eingaben eindeutig sein; eine doppelte ID ist ein Fehler, und die Umwandlung schlägt fehl.

Mit dem Flag `deduplicate-ids` gewinnt die erste Situation oder Meldung mit einer ID, in der
Reihenfolge der Eingaben auf der Kommandozeile, und spätere mit derselben ID entfallen. Der Bericht
führt jede davon als Warnung und unter „dropped“ auf:

```bash
datex2convert -config feed.json -flag deduplicate-ids -o merged.xml today.xml update.xml
```

## Export

`-export` liest ein DATEX-II-v3.7-Dokument, XML oder JSON, und schreibt DATEX II v2 als XML im
MDM-Baustellenprofil. Nur Baustellen und Sperrungen werden umgewandelt; der Bericht führt alles auf, was
verloren geht (siehe [Export nach MDM Baustellen](export-mdm_de.md)):

```bash
datex2convert -export mdm-baustellen-04-00-00 -o roadworks-mdm.xml roadworks.json
```

`-on-error`, `-gzip`, `-o`, `-report` und `-v` wirken wie beim Import; `-config`, `-profile`, `-flag`,
`-output` und `-full` gehen nicht zusammen mit `-export`.

## Bericht

Der Bericht listet jeden Befund der Umwandlung auf: Fehler, Warnungen und mit `-v` Infos. Jede Zeile
nennt die Schwere, den Code, die Eingabe (bei mehreren Eingaben), den Pfad im Dokument, die
Situation oder Meldung und den Text. Eine Summenzeile schließt ihn ab:

```text
warning convert.dropped-member mdm-roadworks.xml d2LogicalModel/payloadPublication/situation[1]/situationRecord[2]/roadworksExtension/roadworksExtended/roadworksLayout record 1002: roadworksLayout "B I/1" (RSA plan) dropped: v3.7 has no member for it
dropped mdm-roadworks-update.xml record 1002: record id 1002 is already used in mdm-roadworks.xml; flag deduplicate-ids keeps the first
0 errors, 10 warnings, 12 infos
```

Mit `-report` wird der Bericht als JSON geschrieben: `issues` (jeweils mit `code`, `severity`,
`source`, `path`, `situationId`, `recordId`, `message`, `waivedBy`; leere Felder fehlen) und
`dropped`. Der Bericht wird auch geschrieben, wenn die Umwandlung fehlschlägt. Die Texte der
Befunde sind englisch.

## Exit-Codes

| Code | Bedeutung |
|---|---|
| 0 | Umgewandelt. Die Ausgabe ist geschrieben. |
| 1 | Die Umwandlung ist fehlgeschlagen: Die Eingabe hat Fehler, die kein Flag ausnimmt, und `on-error` ist `fail`. Es wird keine Ausgabe geschrieben; der Bericht nennt den Grund. |
| 2 | Aufruf- oder Konfigurationsfehler: eine unbekannte Option, ein unbekanntes Profil oder Flag, ein falscher Flag-Wert, eine Eingabe, die sich nicht lesen lässt, eine Ausgabe oder ein Bericht, der sich nicht schreiben lässt. |
