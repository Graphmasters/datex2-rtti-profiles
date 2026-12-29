# Third-party material and attribution

German: [ATTRIBUTION_de.md](ATTRIBUTION_de.md)

The source code of datex2-rtti-profiles is licensed under the Apache License 2.0 (see
[LICENSE](LICENSE)). The following material is used under its own terms.

## DATEX II profile and schemas

| Material | Origin | Terms |
|---|---|---|
| `profile/rtti-situation-v3.7/` (selection, XSD, JSON Schema) | Generated with the [DATEX II webtool](https://webtool.datex2.eu/wizard) | Free of licence restrictions |
| `schemas/v3.7-model/` (full DATEX II v3.7 model, code generator input) | Generated with the DATEX II webtool | Free of licence restrictions |
| `schemas/v2/` (DATEX II v2.3 and German DATEX II v2 profiles) | See [schemas/v2/README.md](schemas/v2/README.md) for source, date and SHA-256 of each file | BaustellenInfo digital 04-03-00 and StrategicRouting: licence-free ("lizenzfrei") under the terms of the Mobilithek data offers that publish them, source credits "Verkehrsbehörden in Rheinland-Pfalz" and "Landesbetrieb Straßenbau und Verkehr Schleswig-Holstein". DATEX II v2, MDM Baustellen and MDM Verkehrsmeldungen: public downloads whose pages state no licence. Details in [schemas/v2/README.md](schemas/v2/README.md#terms). |

## Software bundled with the documentation site

| Component | Version | Licence | Use |
|---|---|---|---|
| [Mermaid](https://github.com/mermaid-js/mermaid) | 12.4.1 | MIT | Renders the UML diagrams in the browser. Bundled so that the site makes no third-party requests. |
| [highlight.js](https://github.com/highlightjs/highlight.js) | 11.12.0, with its GitHub style | BSD-3-Clause | Highlights the code examples in the browser. Bundled so that the site makes no third-party requests. |

Both come from npm, with the versions and checksums in `docs/web/package-lock.json`, and are bundled with
Vite when the site is built. Mermaid brings dependencies of its own, such as D3 (ISC), KaTeX (MIT) and
elkjs (EPL-2.0). The site lists every bundled package with its version and licence text at
[assets/web/licenses.txt](https://graphmasters.github.io/datex2-rtti-profiles/assets/web/licenses.txt).

The site also carries the CSS, fonts (Lato, Roboto Slab, Font Awesome) and scripts (jQuery) of the
"readthedocs" theme, which ship with MkDocs under their own licences. The PDFs embed subsets of
these fonts.

Build tools of the site and its PDFs (not bundled): [Vite](https://vite.dev/) (MIT),
[MkDocs](https://www.mkdocs.org/)
(BSD-2-Clause), [PyMdown Extensions](https://facelessuser.github.io/pymdown-extensions/) (MIT),
[mkdocs-exporter](https://github.com/adrienbrignon/mkdocs-exporter) (MIT),
[Playwright](https://playwright.dev/python/) (Apache-2.0) and the Chromium it installs, which prints
the PDFs.

## Go dependencies

See `go.mod`. Each dependency keeps its own licence.

## External test tool

The CI validates the JSON output with the JSON validator of
[datex2-xml2json](https://github.com/datex2-tools/datex2-xml2json) (EUPL-1.2), installed from PyPI
at test time. It is not a dependency of the Go module, and no code or schema from it is copied or
included in this repository. Its code was also read to understand how the German DATEX II profiles
are interpreted, for example the vehicle limits in `laneRestriction`.

## Specifications

The documentation summarises the TISA RTTI 5-Star Rating specification and the DATEX II
Recommended Reference Profiles in its own words and links to them. No text of these specifications
is reproduced.

## DATEX II data

The repository contains no DATEX II data from any publisher. All test inputs are hand-written.
