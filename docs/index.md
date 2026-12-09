# DATEX II RTTI Profiles

Deutsch: [Überblick](index_de.md)

This site documents a DATEX II v3.7 profile for **roadworks, closures and alternative routes** and
the Go module that converts DATEX II v2.3 data into it. It explains the data models and how each
v2.3 model is mapped onto v3.7, with UML class diagrams.

## What is in the repository

| Part | Content |
|---|---|
| Profile `rtti-situation-v3.7` | Selection file, XML Schema and JSON Schema, generated with the [DATEX II webtool](https://webtool.datex2.eu/wizard). Free of licence restrictions. |
| `datex2v3` | Go structs for DATEX II v3.7, XML encoder with namespace prefixes, JSON encoder. |
| `datex2v2` | Go structs for DATEX II v2.3: the vanilla model and the German profiles MDM Baustellen 04-00-00, BaustellenInfo digital 04-03-00 and StrategicRouting. Decode only. |
| `importer` | Strict v2.3 → v3.7 importer with per-feed flags. |
| `datex2convert` | Command-line converter, XML or JSON output. |

Source code: <https://github.com/Graphmasters/datex2-rtti-profiles> (Apache License 2.0).
