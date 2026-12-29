# DATEX II v2 schemas (code generator input)

German: [README_de.md](README_de.md)

`schemas/internal/gen` reads these schemas to generate the Go package `datex2v2`, a decode-only union of
the vanilla DATEX II v2.3 model and the typed extensions of the German profiles. The files are
unchanged copies of the published schemas, except where noted.

The German profiles build on different DATEX II v2 versions, and each schema names its version in
the `version` attribute of `xs:schema`. The profiles' documentation confirms it for MDM Baustellen
(v2.3, documentation of 2017-05-09, annex A), MDM Verkehrsmeldungen (v2.1, "Datenmodell für
Verkehrsmeldungen" of 2012-08-17) and StrategicRouting (v2.0, "Datenmodell für strategiekonformes
Routen" of 2012-05-23). For BaustellenInfo digital only the schema states it. All of them use the
namespace `http://datex2.eu/schema/2/2_0`, so a document does not show which of them it follows.
`schemas/internal/gen` reads every profile against the v2.3 schema, which covers them all. This repository
therefore calls its input side "v2", and "v2.3" only the vanilla v2.3 model (profile
`datex2-v2.3`).

| File | Content | Source | Downloaded |
|---|---|---|---|
| `DATEXIISchema_2_2_3_with_definitions.xsd` | DATEX II v2.3, the vanilla model, with the definitions as annotations | `DATEXIISchema_2_2_3 with definitions.xsd` from the archive <https://docs.datex2.eu/_static/data/v2.3/DATEXIISchema_2_2_3_0.zip>, linked as "DATEXII XML Schema 2.3" on <https://docs.datex2.eu/downloads/modelv23/> | 2026-12-09 |
| `MDM_Datenmodell_Baustellen_04-00-00.xsd` | German roadworks profile "MDM Datenmodell für Baustellen", version 04-00-00, based on DATEX II v2.3 | <https://mobilithek.info/mdp-api/files/aux/schemas/DATEX_2/Profile_Road_Works/MDM_Datenmodell_Baustellen_04-00-00.xsd> | 2026-12-09 |
| `MDM-Profile_TrafficMessages.xsd` | German traffic messages profile "MDM Datenmodell Verkehrsmeldungen", version 01-00-00, based on DATEX II v2.1 | from the archive <https://mobilithek.info/cms/downloads/dataprofile-trafficinfo>, linked as "Datenmodell Verkehrsmeldungen Version 01-00-00 – 08\|2012" on <https://mobilithek.info/help/download> | 2026-12-09 |
| `BaustellenInfoDigitalRoadworksProfile_04-03-00.xsd` | German roadworks profile "BaustellenInfo digital", version 04-03-00, based on DATEX II v2.3 | schema file of a Mobilithek data offer: <https://mobilithek.info/mdp-api/files/aux/110000000002861000/BaustellenInfoDigitalRoadworksProfile_04-03-00.xsd> | 2026-12-09 |
| `StrategicRouting.xsd` | German profile "StrategicRouting", version 01-00-00 (alternative routes with route shares per vehicle class), based on DATEX II v2.0 | schema file of a Mobilithek data offer: <https://mobilithek.info/mdp-api/files/aux/110000000003387000/StrategicRouting.xsd> | 2026-12-09 |

Changes: the space in the vanilla schema's file name is replaced by `_`. The CRLF line endings of
the vanilla schema, of `MDM-Profile_TrafficMessages.xsd` and of
`BaustellenInfoDigitalRoadworksProfile_04-03-00.xsd` are converted to LF.

## Terms

What each publisher states about reuse, checked on 2026-12-09:

| File | Terms | Source credit |
|---|---|---|
| `DATEXIISchema_2_2_3_with_definitions.xsd` | Public download on the DATEX II documentation site; the download page states no licence. | — |
| `MDM_Datenmodell_Baustellen_04-00-00.xsd` | Public download on the Mobilithek (help, downloads, data profiles); no licence is stated there or in the file. | — |
| `MDM-Profile_TrafficMessages.xsd` | Public download on the Mobilithek (help, downloads, data profiles); no licence is stated there or in the file. | — |
| `BaustellenInfoDigitalRoadworksProfile_04-03-00.xsd` | Published with the Mobilithek data offer [110000000002861000](https://mobilithek.info/offers/110000000002861000), whose terms of use say "lizenzfrei" (licence-free). | Verkehrsbehörden in Rheinland-Pfalz |
| `StrategicRouting.xsd` | Published with the Mobilithek data offer [110000000003387000](https://mobilithek.info/offers/110000000003387000), whose terms of use say "lizenzfrei" (licence-free). | Landesbetrieb Straßenbau und Verkehr Schleswig-Holstein |

The source credits are the ones the data offers ask for ("Quellenvermerk").

## SHA-256


| File | SHA-256 |
|---|---|
| `DATEXIISchema_2_2_3_0.zip` (as downloaded) | `9ce14a4eb29a456ea82885486386c1e707e8408d14c13f442525fe4de31cba5c` |
| `DATEXIISchema_2_2_3 with definitions.xsd` (in the archive, CRLF) | `f85ed71b7ce65564bfa6ccab1e6a43451febd5fa0869883dc5da025b08d324b7` |
| `DATEXIISchema_2_2_3_with_definitions.xsd` (committed, LF) | `3bdd242ea4d22357761cc9c91114577306d3721059c58a8b379c566cb94599e6` |
| `MDM_Datenmodell_Baustellen_04-00-00.xsd` (as downloaded and committed) | `7aceaf1f88402b9f6bca3e89347b4f71999835780b3dbc0a0369c8ac1d3eab3d` |
| archive of "Datenmodell Verkehrsmeldungen" 01-00-00 (as downloaded) | `f9f8ec5ffd5ae55c8cbdfa346018899a81a48bff580c19ca82933ea48397e3f5` |
| `MDM-Profile_TrafficMessages.xsd` (in the archive, CRLF) | `f7e88c60baf9f42d18d779456c8e84ec64847d7bccca501ee68e667c0c28508b` |
| `MDM-Profile_TrafficMessages.xsd` (committed, LF) | `44bffe1276dff13b5161d0e8cc2e9c081dd24ef8439f55985fe68ef193c0a4e3` |
| `BaustellenInfoDigitalRoadworksProfile_04-03-00.xsd` (as downloaded, CRLF) | `123844a22aaa5a4103aa7d2d909516b7ec6a58f1ee599bcc4ca61139614c6f56` |
| `BaustellenInfoDigitalRoadworksProfile_04-03-00.xsd` (committed, LF) | `867b9e880fe670a5b99c1f36f9d080350820b3709cb66630ee37189beef0c958` |
| `StrategicRouting.xsd` (as downloaded and committed) | `4c8fc5423e4ca7f7aff550be0453e0f0b4f4ddbbeb676761dc9dda24d68a56a5` |

Check the committed files with `shasum -a 256 schemas/v2/*.xsd`.
