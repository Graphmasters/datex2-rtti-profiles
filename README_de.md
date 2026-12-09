# datex2-rtti-profiles

English: [README.md](README.md) · Dokumentation: <https://graphmasters.github.io/datex2-rtti-profiles/>

Ein DATEX-II-v3.7-Profil für **Baustellen, Sperrungen und Alternativrouten** und ein Go-Modul, das
DATEX-II-v2.3-Daten liest und sie als v3.7-XML oder -JSON nach diesem Profil schreibt.

- **Profil** (`profile/rtti-situation-v3.7/`): erstellt mit dem [DATEX II Webtool](https://webtool.datex2.eu/wizard)
  aus den RTTI Recommended Reference Profiles (Baustellen, Fahrstreifensperrungen, Straßensperrungen,
  Brückensperrungen, temporäres Verkehrsmanagement) und dem erweiterten Rerouting aus Teil 8.
  Ortsangaben sind nur Koordinaten, GML-Linestrings und OpenLR. Es zielt auf das TISA RTTI 5-Star
  Rating und ist frei von Lizenzbeschränkungen.
- **Go-Modul** (`github.com/Graphmasters/datex2-rtti-profiles`):
  - `datex2v3`: Structs für DATEX II v3.7 mit XML-Encoder (Namespace-Präfixe) und JSON-Encoder;
  - `datex2v2`: Structs für DATEX II v2.3, für das Grundmodell und die deutschen Profile MDM
    Baustellen 04-00-00, MDM Verkehrsmeldungen 01-00-00, BaustellenInfo digital 04-03-00 und
    StrategicRouting 01-00-00;
  - `importer`: ein strenger Importer von v2.3 nach v3.7, der nicht standardkonforme Eingaben
    ablehnt, solange kein Flag pro Feed sie erlaubt (zum Beispiel UTM- statt WGS84-Koordinaten);
  - `cmd/datex2convert`: ein Kommandozeilen-Konverter.

Stand: in Entwicklung. Die API kann sich bis v1 ändern.

## Von Claude erzeugt

Der Code in diesem Repository ist von Claude erzeugt, dem KI-Modell von Anthropic, mit
[Claude Code](https://claude.com/claude-code): das Go-Modul, sein Codegenerator und seine Tests, die
Skripte, die CI-Workflows und die Dokumentation. Jede Commit-Nachricht und jede
Pull-Request-Beschreibung sagt das. Nicht von Claude erzeugt ist Material aus anderen Quellen: das
Profil und das vollständige v3.7-Modell, die das DATEX-II-Webtool erzeugt, Schemas, die andere
veröffentlichen, und die mitgelieferte Mermaid-Bibliothek. [ATTRIBUTION_de.md](ATTRIBUTION_de.md)
führt sie auf.

## Lizenz

Der Quellcode steht unter der [Apache License 2.0](LICENSE). Das Profil ist frei von
Lizenzbeschränkungen. Material Dritter ist in [ATTRIBUTION_de.md](ATTRIBUTION_de.md) aufgeführt.
