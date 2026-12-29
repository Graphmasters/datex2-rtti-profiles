# DATEX-II-v2-Schemas (Eingabe des Codegenerators)

English: [README.md](README.md)

`schemas/internal/gen` liest diese Schemas und erzeugt daraus das Go-Paket `datex2v2`: eine Vereinigung
des DATEX-II-v2.3-Grundmodells und der typisierten Erweiterungen der deutschen Profile, nur zum
Dekodieren. Die Dateien sind unveränderte Kopien der veröffentlichten Schemas, bis auf die
genannten Ausnahmen.

Die deutschen Profile bauen auf unterschiedlichen Versionen von DATEX II v2 auf, und jedes Schema
nennt seine Version im Attribut `version` von `xs:schema`. Die Dokumentation der Profile bestätigt
das für MDM Baustellen (v2.3, Dokumentation vom 2017-05-09, Anhang A), MDM Verkehrsmeldungen (v2.1,
„Datenmodell für Verkehrsmeldungen“ vom 2012-08-17) und StrategicRouting (v2.0, „Datenmodell für
strategiekonformes Routen“ vom 2012-05-23). Für BaustellenInfo digital nennt nur das Schema die
Version. Alle nutzen den Namespace `http://datex2.eu/schema/2/2_0`, ein Dokument zeigt also nicht,
welcher Version es folgt. `schemas/internal/gen` liest jedes Profil gegen das Schema von v2.3, das sie alle
abdeckt. Dieses Repository nennt seine Eingangsseite deshalb „v2“ und nur das Grundmodell von v2.3
„v2.3“ (Profil `datex2-v2.3`).

| Datei | Inhalt | Quelle | Heruntergeladen |
|---|---|---|---|
| `DATEXIISchema_2_2_3_with_definitions.xsd` | DATEX II v2.3, das Grundmodell, mit den Definitionen als Annotationen | `DATEXIISchema_2_2_3 with definitions.xsd` aus dem Archiv <https://docs.datex2.eu/_static/data/v2.3/DATEXIISchema_2_2_3_0.zip>, verlinkt als „DATEXII XML Schema 2.3“ auf <https://docs.datex2.eu/downloads/modelv23/> | 2026-12-09 |
| `MDM_Datenmodell_Baustellen_04-00-00.xsd` | Deutsches Baustellenprofil „MDM Datenmodell für Baustellen“, Version 04-00-00, auf Basis von DATEX II v2.3 | <https://mobilithek.info/mdp-api/files/aux/schemas/DATEX_2/Profile_Road_Works/MDM_Datenmodell_Baustellen_04-00-00.xsd> | 2026-12-09 |
| `MDM-Profile_TrafficMessages.xsd` | Deutsches Verkehrsmeldungsprofil „MDM Datenmodell Verkehrsmeldungen“, Version 01-00-00, auf Basis von DATEX II v2.1 | aus dem Archiv <https://mobilithek.info/cms/downloads/dataprofile-trafficinfo>, verlinkt als „Datenmodell Verkehrsmeldungen Version 01-00-00 – 08\|2012“ auf <https://mobilithek.info/help/download> | 2026-12-09 |
| `BaustellenInfoDigitalRoadworksProfile_04-03-00.xsd` | Deutsches Baustellenprofil „BaustellenInfo digital“, Version 04-03-00, auf Basis von DATEX II v2.3 | Schemadatei eines Datenangebots der Mobilithek: <https://mobilithek.info/mdp-api/files/aux/110000000002861000/BaustellenInfoDigitalRoadworksProfile_04-03-00.xsd> | 2026-12-09 |
| `StrategicRouting.xsd` | Deutsches Profil „StrategicRouting“, Version 01-00-00 (Alternativrouten mit Routenanteilen je Fahrzeugklasse), auf Basis von DATEX II v2.0 | Schemadatei eines Datenangebots der Mobilithek: <https://mobilithek.info/mdp-api/files/aux/110000000003387000/StrategicRouting.xsd> | 2026-12-09 |

Änderungen: Im Dateinamen des Grundmodells ist das Leerzeichen durch `_` ersetzt. Die
CRLF-Zeilenenden des Grundmodells, von `MDM-Profile_TrafficMessages.xsd` und von
`BaustellenInfoDigitalRoadworksProfile_04-03-00.xsd` sind in LF umgewandelt.

## Nutzungsbedingungen

Was der jeweilige Herausgeber zur Weiterverwendung angibt, geprüft am 09.12.2026:

| Datei | Bedingungen | Quellenvermerk |
|---|---|---|
| `DATEXIISchema_2_2_3_with_definitions.xsd` | Öffentlicher Download auf der Dokumentationsseite von DATEX II; die Download-Seite nennt keine Lizenz. | — |
| `MDM_Datenmodell_Baustellen_04-00-00.xsd` | Öffentlicher Download auf der Mobilithek (Hilfe, Download, Datenprofile); dort und in der Datei ist keine Lizenz genannt. | — |
| `MDM-Profile_TrafficMessages.xsd` | Öffentlicher Download auf der Mobilithek (Hilfe, Download, Datenprofile); dort und in der Datei ist keine Lizenz genannt. | — |
| `BaustellenInfoDigitalRoadworksProfile_04-03-00.xsd` | Veröffentlicht mit dem Datenangebot [110000000002861000](https://mobilithek.info/offers/110000000002861000) der Mobilithek, dessen Nutzungsbedingungen „lizenzfrei“ lauten. | Verkehrsbehörden in Rheinland-Pfalz |
| `StrategicRouting.xsd` | Veröffentlicht mit dem Datenangebot [110000000003387000](https://mobilithek.info/offers/110000000003387000) der Mobilithek, dessen Nutzungsbedingungen „lizenzfrei“ lauten. | Landesbetrieb Straßenbau und Verkehr Schleswig-Holstein |

Die Quellenvermerke sind die, um die die Datenangebote bitten.

## SHA-256


| Datei | SHA-256 |
|---|---|
| `DATEXIISchema_2_2_3_0.zip` (wie heruntergeladen) | `9ce14a4eb29a456ea82885486386c1e707e8408d14c13f442525fe4de31cba5c` |
| `DATEXIISchema_2_2_3 with definitions.xsd` (im Archiv, CRLF) | `f85ed71b7ce65564bfa6ccab1e6a43451febd5fa0869883dc5da025b08d324b7` |
| `DATEXIISchema_2_2_3_with_definitions.xsd` (eingecheckt, LF) | `3bdd242ea4d22357761cc9c91114577306d3721059c58a8b379c566cb94599e6` |
| `MDM_Datenmodell_Baustellen_04-00-00.xsd` (wie heruntergeladen und eingecheckt) | `7aceaf1f88402b9f6bca3e89347b4f71999835780b3dbc0a0369c8ac1d3eab3d` |
| Archiv von „Datenmodell Verkehrsmeldungen“ 01-00-00 (wie heruntergeladen) | `f9f8ec5ffd5ae55c8cbdfa346018899a81a48bff580c19ca82933ea48397e3f5` |
| `MDM-Profile_TrafficMessages.xsd` (im Archiv, CRLF) | `f7e88c60baf9f42d18d779456c8e84ec64847d7bccca501ee68e667c0c28508b` |
| `MDM-Profile_TrafficMessages.xsd` (eingecheckt, LF) | `44bffe1276dff13b5161d0e8cc2e9c081dd24ef8439f55985fe68ef193c0a4e3` |
| `BaustellenInfoDigitalRoadworksProfile_04-03-00.xsd` (wie heruntergeladen, CRLF) | `123844a22aaa5a4103aa7d2d909516b7ec6a58f1ee599bcc4ca61139614c6f56` |
| `BaustellenInfoDigitalRoadworksProfile_04-03-00.xsd` (eingecheckt, LF) | `867b9e880fe670a5b99c1f36f9d080350820b3709cb66630ee37189beef0c958` |
| `StrategicRouting.xsd` (wie heruntergeladen und eingecheckt) | `4c8fc5423e4ca7f7aff550be0453e0f0b4f4ddbbeb676761dc9dda24d68a56a5` |

Prüfen mit `shasum -a 256 schemas/v2/*.xsd`.
