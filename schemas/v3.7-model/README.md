# DATEX II v3.7 model (code generator input)

German: [README_de.md](README_de.md)

The whole DATEX II v3.7 model as XML Schema (`xsd/`) and JSON Schema (`json/`), generated with the
[DATEX II webtool](https://webtool.datex2.eu/wizard) on 2026-12-09 (model "V3.7 DATEX II", option
"whole model", with definitions). Free of licence restrictions.

`schemas/internal/gen` reads these files to generate the Go package `datex2v3`. Rebuild with
`scripts/webtool.sh whole-model schemas/v3.7-model`.
