# DATEX II RTTI Profiles

English: [Overview](index.md)

Diese Seite dokumentiert ein DATEX-II-v3.7-Profil für **Baustellen, Sperrungen, Alternativrouten
sowie verkehrs- und sicherheitsrelevante Ereignisse** und das Go-Modul, das DATEX-II-v2-Daten
dorthin umwandelt. Sie erklärt die Datenmodelle und wie jedes v2-Profil auf v3.7 abgebildet wird,
mit UML-Klassendiagrammen.

## Inhalt des Repositorys

| Teil | Inhalt |
|---|---|
| Profil `rtti-situation-v3.7` | Auswahldatei, XML Schema und JSON Schema, erzeugt mit dem [DATEX II Webtool](https://webtool.datex2.eu/wizard). Frei von Lizenzbeschränkungen. |
| `datex2v3` | Go-Structs für DATEX II v3.7, XML-Encoder mit Namespace-Präfixen, JSON-Encoder. |
| `datex2v2` | Go-Structs für DATEX II v2: das Grundmodell und die deutschen DATEX-II-v2-Profile MDM Baustellen 04-00-00 (Baustellen, auf Basis von v2.3), MDM Verkehrsmeldungen 01-00-00 (v2.1), BaustellenInfo digital 04-03-00 (Baustellen, v2) und StrategicRouting 01-00-00 (Strategien für Alternativrouten, v2.0), alle mit dem v2.3-Modell gelesen. XML-Decoder und -Encoder. |
| `importer` | Strenger Importer von v2 nach v3.7 mit Flags pro Feed. |
| `exporter` | Exporter von v3.7 nach MDM Baustellen 04-00-00 für Baustellen und Sperrungen; meldet jeden Verlust. |
| `datex2convert` | Kommandozeilen-Konverter, Ausgabe als XML oder JSON. |

## Seiten

- [Das Profil](profile_de.md): warum das Profil so aussieht, wie es mit dem Webtool entstand, seine
  Klassen und seine JSON-Form.
- [Vergleich mit Strategien](strategien_de.md): wie sich das Profil vom deutschen v3-Profil
  „DATEX II Profil Strategien“ (DATEX II 3.4) für Routenstrategien unterscheidet.
- [TISA RTTI 5-Star Rating](tisa_de.md): welche Qualitätskriterien Profil und Importer abdecken und
  welche beim Herausgeber bleiben.
- [DATEX-II-v3.7-Modell](models-v3.7_de.md): Klassen und Attribute des Profils als
  UML-Klassendiagramme.
- [DATEX-II-v2-Modell](models-v2_de.md): die Klassen von v2, die der Importer liest, und die
  Erweiterungen der deutschen Profile.
- [v2 auf v3.7 abbilden](mapping-v2_de.md): die Kernregeln für jede v2-Eingabe.
- [MDM Baustellen 04-00-00 abbilden](mapping-mdm_de.md): Maßnahmencodes, Fahrstreifencodes,
  abgeleitete Meldungen, Koordinaten.
- [MDM Verkehrsmeldungen 01-00-00 abbilden](mapping-traffic-messages_de.md): Meldungstypen, lineare
  Referenzierung, OpenLR, TMC-Ereignis, ein bekanntes Problem des Schemas.
- [BaustellenInfo digital 04-03-00 abbilden](mapping-bid_de.md): Unterschiede zu MDM Baustellen,
  Alternativrouten, Aliasse für `srsName`.
- [StrategicRouting 01-00-00 abbilden](mapping-strategic-routing_de.md): Routenstrategie,
  Routenanteile je Fahrzeugmenge, Ursachen.
- [Export nach MDM Baustellen 04-00-00](export-mdm_de.md): der Rückweg von v3.7, was er verliert, der
  Rundlauf.
- [Import-Flags](import-flags_de.md): Schalter des Importers je Feed.
- [Kommandozeilen-Konverter](cli_de.md): `datex2convert`.
- [Architektur](architecture_de.md): Pakete, Ablauf eines Imports, das Modul nutzen und erweitern.

Quellcode: <https://github.com/Graphmasters/datex2-rtti-profiles> (Apache License 2.0).

## Von Claude erzeugt

Der Code und diese Dokumentation sind von Claude erzeugt, dem KI-Modell von Anthropic, mit
[Claude Code](https://claude.com/claude-code). Jede Commit-Nachricht und jede
Pull-Request-Beschreibung im Repository sagt das. Nicht von Claude erzeugt ist Material aus anderen
Quellen: das Profil und das vollständige v3.7-Modell, die das DATEX II Webtool erzeugt, Schemas, die
andere veröffentlichen, und die mitgelieferte Mermaid-Bibliothek.
[ATTRIBUTION_de.md](https://github.com/Graphmasters/datex2-rtti-profiles/blob/main/ATTRIBUTION_de.md)
führt sie auf.
