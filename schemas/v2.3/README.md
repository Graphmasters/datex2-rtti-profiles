# DATEX II v2.3 schemas (code generator input)

German: [README_de.md](README_de.md)

`internal/gen` reads these schemas to generate the Go package `datex2v2`, a decode-only union of
the vanilla DATEX II v2.3 model and the typed extensions of the German profiles. The files are
unchanged copies of the published schemas, except where noted.

| File | Content | Source | Downloaded |
|---|---|---|---|
| `DATEXIISchema_2_2_3_with_definitions.xsd` | DATEX II v2.3, the vanilla model, with the definitions as annotations | `DATEXIISchema_2_2_3 with definitions.xsd` from the archive <https://docs.datex2.eu/_static/data/v2.3/DATEXIISchema_2_2_3_0.zip>, linked as "DATEXII XML Schema 2.3" on <https://docs.datex2.eu/downloads/modelv23/> | 2026-12-09 |
| `MDM_Datenmodell_Baustellen_04-00-00.xsd` | German roadworks profile "MDM Datenmodell für Baustellen", version 04-00-00 | <https://mobilithek.info/mdp-api/files/aux/schemas/DATEX_2/Profile_Road_Works/MDM_Datenmodell_Baustellen_04-00-00.xsd> | 2026-12-09 |
| `MDM-Profile_TrafficMessages.xsd` | German traffic messages profile "MDM Datenmodell Verkehrsmeldungen", version 01-00-00 | from the archive <https://mobilithek.info/cms/downloads/dataprofile-trafficinfo>, linked as "Datenmodell Verkehrsmeldungen Version 01-00-00 – 08\|2012" on <https://mobilithek.info/help/download> | 2026-12-09 |

Changes: the space in the vanilla schema's file name is replaced by `_`. The CRLF line endings of
the vanilla schema and of `MDM-Profile_TrafficMessages.xsd` are converted to LF.

SHA-256:

| File | SHA-256 |
|---|---|
| `DATEXIISchema_2_2_3_0.zip` (as downloaded) | `9ce14a4eb29a456ea82885486386c1e707e8408d14c13f442525fe4de31cba5c` |
| `DATEXIISchema_2_2_3 with definitions.xsd` (in the archive, CRLF) | `f85ed71b7ce65564bfa6ccab1e6a43451febd5fa0869883dc5da025b08d324b7` |
| `DATEXIISchema_2_2_3_with_definitions.xsd` (committed, LF) | `3bdd242ea4d22357761cc9c91114577306d3721059c58a8b379c566cb94599e6` |
| `MDM_Datenmodell_Baustellen_04-00-00.xsd` (as downloaded and committed) | `7aceaf1f88402b9f6bca3e89347b4f71999835780b3dbc0a0369c8ac1d3eab3d` |
| archive of "Datenmodell Verkehrsmeldungen" 01-00-00 (as downloaded) | `f9f8ec5ffd5ae55c8cbdfa346018899a81a48bff580c19ca82933ea48397e3f5` |
| `MDM-Profile_TrafficMessages.xsd` (in the archive, CRLF) | `f7e88c60baf9f42d18d779456c8e84ec64847d7bccca501ee68e667c0c28508b` |
| `MDM-Profile_TrafficMessages.xsd` (committed, LF) | `44bffe1276dff13b5161d0e8cc2e9c081dd24ef8439f55985fe68ef193c0a4e3` |

Check the committed files with `shasum -a 256 schemas/v2.3/*.xsd`.
