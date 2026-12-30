# DATEX II RTTI Profiles

English: [Overview](index.md)

Diese Seite dokumentiert ein DATEX-II-v3.7-Profil für **Baustellen, Sperrungen, Alternativrouten
sowie verkehrs- und sicherheitsrelevante Ereignisse** und das Go-Modul, das DATEX-II-v2-Daten
dorthin umwandelt. Sie erklärt die Datenmodelle und wie jedes v2-Profil auf v3.7 abgebildet wird,
mit UML-Klassendiagrammen.

## Motivation und Ziele

Viele deutsche Verkehrsdaten-Feeds nutzen noch DATEX-II-v2-Profile, die meisten aus der Zeit des MDM
(Mobilitäts Daten Marktplatz), des Vorgängers der Mobilithek. Für Baustellen, Verkehrsmeldungen und Alternativrouten gibt es
je eigene Profile, und sie beruhen auf verschiedenen Versionen von v2. Diensteanbieter, die solche Daten
nutzen, bevorzugen DATEX II v3 nach den europäischen Recommended Reference Profiles (RRPs). Dieses Projekt
hilft Herausgebern und Nutzern der Daten beim Weg vom einen zum anderen. Es hat fünf Ziele:

1. **Die bisherigen MDM-Profile dokumentieren.** Das [v2-Modell](models-v2_de.md) zeigt die Klassen und
   Erweiterungen der deutschen Profile als Diagramme und vergleicht ihre DATEX-II-Versionen. Die
   Abbildungsseiten zu [MDM Baustellen](mapping-mdm_de.md),
   [MDM Verkehrsmeldungen](mapping-traffic-messages_de.md), [BaustellenInfo digital](mapping-bid_de.md) und
   [StrategicRouting](mapping-strategic-routing_de.md) erklären ihre Codes und Sonderfälle. Die offiziellen
   Dokumente der Profile ersetzen sie nicht.
2. **Skripte bereitstellen, um v3-Profile mit dem Webtool zu bauen.** `scripts/webtool.sh` holt über die
   Schnittstelle des DATEX II Webtools die RRPs und erzeugt aus einer Auswahl XML Schema und JSON Schema.
   `internal/tools/sel` grenzt eine Auswahl auf die Klassen und Attribute ein, die ein Profil braucht. Ein
   Profil lässt sich so reproduzieren und prüfen ([Entstehung](profile_de.md#entstehung)). Die Skripte
   sind auf DATEX II v3.7 und die RRPs dieses Profils eingestellt; für ein anderes Profil sind die Listen
   am Anfang von `webtool.sh` zu ändern. Inhalte über die RRPs hinaus werden weiterhin im Wizard angehakt.
3. **Die Migration von v2.3 zu v3.7 erleichtern.** Die [Abbildungsregeln](mapping-v2_de.md) folgen dem
   offiziellen Konvertierungsleitfaden, mit wenigen dokumentierten
   [Unterschieden](mapping-v2_de.md#unterschiede-zum-konvertierungsleitfaden). Der [Konverter](cli_de.md)
   wendet sie an, meldet, was er ändert oder verwirft, und prüft Dokumente gegen ein Profil. Für Empfänger,
   die noch v2 brauchen, gibt es einen [Rückweg](export-mdm_de.md) nach MDM Baustellen.
4. **Ein v3.7-Sammelprofil für die bisherigen MDM-Profile anbieten.** [`rtti-situation-v3.7`](profile_de.md)
   trägt Baustellen, Sperrungen, Verkehrsmeldungen und Alternativrouten in einer Publikation. Manches lässt
   es absichtlich aus, etwa ALERT-C, lineare Referenzierung und Veranstaltungen; der Konverter meldet, was
   er nicht behalten kann.
5. **Mit den RRPs und dem TISA RTTI 5-Star Rating kompatibel bleiben.** Das Profil behält jedes Element der
   RTTI- und SRTI-Referenzprofile, aus denen es gebaut ist, und die Pflichtattribute derer für Baustellen
   und Sperrungen. Es hat, was die [TISA-Kriterien](tisa_de.md) vom Format verlangen. Eine Bewertung
   gehört zu einem Feed, das Projekt beansprucht deshalb keine.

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
