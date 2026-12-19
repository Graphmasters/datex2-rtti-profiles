# Material Dritter und Quellenangaben

English: [ATTRIBUTION.md](ATTRIBUTION.md)

Der Quellcode von datex2-rtti-profiles steht unter der Apache License 2.0 (siehe
[LICENSE](LICENSE)). Das folgende Material wird zu seinen eigenen Bedingungen verwendet.

## DATEX-II-Profil und Schemas

| Material | Herkunft | Bedingungen |
|---|---|---|
| `profile/rtti-situation-v3.7/` (Auswahl, XSD, JSON Schema) | Erzeugt mit dem [DATEX II Webtool](https://webtool.datex2.eu/wizard) | Frei von Lizenzbeschränkungen |
| `schemas/v3.7-model/` (vollständiges DATEX-II-v3.7-Modell, Eingabe des Codegenerators) | Erzeugt mit dem DATEX II Webtool | Frei von Lizenzbeschränkungen |
| `schemas/v2.3/` (DATEX II v2.3 und deutsche DATEX-II-v2-Profile) | Quelle, Datum und SHA-256 jeder Datei stehen in [schemas/v2.3/README_de.md](schemas/v2.3/README_de.md) | BaustellenInfo digital 04-03-00 und StrategicRouting: lizenzfrei nach den Nutzungsbedingungen der Datenangebote der Mobilithek, die sie veröffentlichen, mit den Quellenvermerken „Verkehrsbehörden in Rheinland-Pfalz“ und „Landesbetrieb Straßenbau und Verkehr Schleswig-Holstein“. DATEX II v2.3, MDM Baustellen und MDM Verkehrsmeldungen: öffentliche Downloads, deren Seiten keine Lizenz nennen. Einzelheiten in [schemas/v2.3/README_de.md](schemas/v2.3/README_de.md#nutzungsbedingungen). |

## Mit der Dokumentationsseite ausgelieferte Software

| Komponente | Version | Lizenz | Zweck |
|---|---|---|---|
| [Mermaid](https://github.com/mermaid-js/mermaid) | 12.4.1, `docs/assets/js/mermaid.min.js`, SHA-256 `9b5293fd4b93ee841010d1089147c585d2a29a7f9605070d2a0d8d3c32f90820` | MIT | Zeichnet die UML-Diagramme im Browser. Mitgeliefert, damit die Seite keine Anfragen an Dritte stellt. |
| [highlight.js](https://github.com/highlightjs/highlight.js) | 11.12.0, `docs/assets/js/highlight.min.js`, SHA-256 `8ab71eb09c51f501e5e25157d9cff100e46cc29bcbfc744d0b746d451fca7f53`, und sein GitHub-Stil `docs/assets/css/highlight-github.min.css`, SHA-256 `3a9a5def8b9c311e5ae43abde85c63133185eed4f0d9f67fea4b00a8308cf066` (aus dem npm-Paket `@highlightjs/cdn-assets`) | BSD-3-Clause | Hebt die Codebeispiele im Browser hervor. Mitgeliefert, damit die Seite keine Anfragen an Dritte stellt. |

Die Seite enthält außerdem CSS, Schriften (Lato, Roboto Slab, Font Awesome) und Skripte (jQuery)
des Themes „readthedocs“, die mit MkDocs unter ihren eigenen Lizenzen ausgeliefert werden. Die PDFs
betten Teilmengen dieser Schriften ein.

Werkzeuge zum Bauen der Seite und ihrer PDFs (nicht ausgeliefert): [MkDocs](https://www.mkdocs.org/)
(BSD-2-Clause), [PyMdown Extensions](https://facelessuser.github.io/pymdown-extensions/) (MIT),
[mkdocs-exporter](https://github.com/adrienbrignon/mkdocs-exporter) (MIT),
[Playwright](https://playwright.dev/python/) (Apache-2.0) und das damit installierte Chromium, das
die PDFs druckt.

## Go-Abhängigkeiten

Siehe `go.mod`. Jede Abhängigkeit behält ihre eigene Lizenz.

## Externes Testwerkzeug

Die CI prüft die JSON-Ausgabe mit dem JSON-Validator von
[datex2-xml2json](https://github.com/datex2-tools/datex2-xml2json) (EUPL-1.2), der zur Testzeit von
PyPI installiert wird. Er ist keine Abhängigkeit des Go-Moduls; kein Code und kein Schema daraus
wird in dieses Repository kopiert oder aufgenommen. Sein Code wurde außerdem gelesen, um zu
verstehen, wie die deutschen DATEX-II-Profile ausgelegt werden, etwa die Fahrzeuggrenzen in
`laneRestriction`.

## Spezifikationen

Die Dokumentation fasst die TISA-Spezifikation „RTTI 5-Star Rating“ und die DATEX II Recommended
Reference Profiles mit eigenen Worten zusammen und verlinkt sie. Kein Text dieser Spezifikationen
wird wiedergegeben.

## DATEX-II-Daten

Das Repository enthält keine DATEX-II-Daten von Herausgebern. Alle Testeingaben sind von Hand
geschrieben.
