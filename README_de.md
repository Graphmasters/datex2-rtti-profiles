# datex2-rtti-profiles

English: [README.md](README.md) · Dokumentation: <https://graphmasters.github.io/datex2-rtti-profiles/>
· PDF: [Deutsch](https://graphmasters.github.io/datex2-rtti-profiles/pdf/datex2-rtti-profiles-de.pdf),
[Englisch](https://graphmasters.github.io/datex2-rtti-profiles/pdf/datex2-rtti-profiles-en.pdf)

Ein DATEX-II-v3.7-Profil für **Baustellen, Sperrungen, Alternativrouten sowie verkehrs- und
sicherheitsrelevante Ereignisse** und ein Go-Modul, das DATEX-II-v2-Daten liest und sie als
v3.7-XML oder -JSON nach diesem Profil schreibt.

- **Profil** (`profile/rtti-situation-v3.7/`): erstellt mit dem [DATEX II Webtool](https://webtool.datex2.eu/wizard)
  aus den RTTI Recommended Reference Profiles für Baustellen, Fahrstreifensperrungen,
  Straßensperrungen, Brückensperrungen und temporäres Verkehrsmanagement, die verbindlich sind, und
  dem erweiterten Rerouting aus Teil 8. Als optionalen Inhalt, ohne ihre Pflichtattribute, hat es
  die RTTI Recommended Reference Profiles für Unfälle und Vorfälle, Staus, schlechte
  Straßenverhältnisse und Wetterverhältnisse sowie die Recommended Reference Profiles für
  sicherheitsrelevante Verkehrsinformationen (SRTI). Ortsangaben brauchen keine Location-Tabelle:
  Koordinaten, GML-Linestrings, OpenLR und GML-Multipolygone. Es zielt auf das TISA RTTI 5-Star
  Rating und ist frei von Lizenzbeschränkungen.
- **Go-Modul** (`github.com/Graphmasters/datex2-rtti-profiles`):
  - `datex2v3`: Structs für DATEX II v3.7 mit XML-Encoder (Namespace-Präfixe) und JSON-Encoder;
  - `datex2v2`: Structs für DATEX II v2, für das Grundmodell und die deutschen DATEX-II-v2-Profile
    MDM Baustellen 04-00-00 (auf Basis von v2.3), MDM Verkehrsmeldungen 01-00-00 (v2.1),
    BaustellenInfo digital 04-03-00 (v2.3) und StrategicRouting 01-00-00 (v2.0), alle mit dem
    v2.3-Modell gelesen;
  - `importer`: ein strenger Importer von v2 nach v3.7, der nicht standardkonforme Eingaben
    ablehnt, solange kein Flag pro Feed sie erlaubt (zum Beispiel UTM- statt WGS84-Koordinaten);
  - `exporter`: der Rückweg für Baustellen und Sperrungen, v3.7 → MDM Baustellen 04-00-00; er meldet
    jeden Verlust und prüft die Ausgabe gegen das Profil;
  - `cmd/datex2convert`: ein Kommandozeilen-Konverter für beide Richtungen.

**Stand: in Entwicklung.** Das Go-Modul ist eine Vorabversion (v0.x): Neue Commits und Versionen können
bis v1 inkompatible Änderungen an der API enthalten. Eine feste Version verwenden und vor einem Update das
[Änderungsprotokoll](CHANGELOG_de.md) lesen.

## Schnellstart

Den Konverter installieren (Go 1.26.12 oder neuer):

```bash
go install github.com/Graphmasters/datex2-rtti-profiles/cmd/datex2convert@latest
```

Das synthetische MDM-Baustellen-Beispiel dieses Repositorys in v3.7-JSON umwandeln:

```bash
datex2convert -config testdata/v2/mdm-roadworks.config.json -output json testdata/v2/mdm-roadworks.xml
```

Die Konfiguration nennt das Eingabeprofil und die Flags, die der Feed braucht, hier für die
UTM-Koordinaten des Beispiels. Das v3.7-Dokument geht nach stdout, der Bericht darüber, was
umgewandelt, geändert oder verworfen wurde, nach stderr. Ohne `-output json` ist die Ausgabe XML.
Alle Optionen beschreibt der
[Kommandozeilen-Konverter](https://graphmasters.github.io/datex2-rtti-profiles/cli_de/); wie man
die Go-Pakete direkt nutzt, beschreibt die
[Architektur](https://graphmasters.github.io/datex2-rtti-profiles/architecture_de/#das-modul-verwenden).

## Dokumentation

Die Dokumentationsseite, auf Englisch und Deutsch, erklärt:

- das [Profil](https://graphmasters.github.io/datex2-rtti-profiles/profile_de/) und wie es die
  [TISA-RTTI-Kriterien](https://graphmasters.github.io/datex2-rtti-profiles/tisa_de/) erfüllt;
- die Modelle von DATEX II v3.7 und v2 als UML-Klassendiagramme;
- wie jedes v2-Profil auf v3.7 abgebildet wird, Regel für Regel;
- die [Import-Flags](https://graphmasters.github.io/datex2-rtti-profiles/import-flags_de/), eines je
  Abweichung vom Standard, die ein Feed brauchen kann.

## Von Claude erzeugt

Der Code in diesem Repository ist von Claude erzeugt, dem KI-Modell von Anthropic, mit
[Claude Code](https://claude.com/claude-code): das Go-Modul, sein Codegenerator und seine Tests, die
Skripte, die CI-Workflows und die Dokumentation. Jede Commit-Nachricht und jede
Pull-Request-Beschreibung sagt das. Nicht von Claude erzeugt ist Material aus anderen Quellen: das
Profil und das vollständige v3.7-Modell, die das DATEX II Webtool erzeugt, Schemas, die andere
veröffentlichen, und die mitgelieferte Mermaid-Bibliothek. [ATTRIBUTION_de.md](ATTRIBUTION_de.md)
führt sie auf.

## Lizenz

Der Quellcode steht unter der [Apache License 2.0](LICENSE). Das Profil ist frei von
Lizenzbeschränkungen. Material Dritter ist in [ATTRIBUTION_de.md](ATTRIBUTION_de.md) aufgeführt.
