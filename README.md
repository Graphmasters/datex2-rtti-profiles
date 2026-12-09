# datex2-rtti-profiles

German: [README_de.md](README_de.md) · Documentation: <https://graphmasters.github.io/datex2-rtti-profiles/>

A DATEX II v3.7 profile for **roadworks, closures and alternative routes**, and a Go module that
reads DATEX II v2.3 data and writes it as v3.7 XML or JSON that follows this profile.

- **Profile** (`profile/rtti-situation-v3.7/`): built with the [DATEX II webtool](https://webtool.datex2.eu/wizard)
  from the RTTI Recommended Reference Profiles (roadworks, lane closures, road closures, bridge
  closures, temporary traffic management) and the Part 8 enhanced rerouting. Locations are
  coordinates, GML linestrings and OpenLR only. It is aimed at the TISA RTTI 5-Star Rating and is
  free of licence restrictions.
- **Go module** (`github.com/Graphmasters/datex2-rtti-profiles`):
  - `datex2v3`: DATEX II v3.7 structs with an XML encoder (namespace prefixes) and a JSON encoder;
  - `datex2v2`: DATEX II v2.3 structs for the vanilla model and the German profiles MDM Baustellen
    04-00-00, BaustellenInfo digital 04-03-00 and StrategicRouting;
  - `importer`: a strict v2.3 → v3.7 importer that rejects non-standard input unless a per-feed flag
    allows it (for example UTM coordinates instead of WGS84);
  - `cmd/datex2convert`: a command-line converter.

Status: in development. The API may change until v1.

## Licence

The source code is licensed under the [Apache License 2.0](LICENSE). The profile is free of licence
restrictions. See [ATTRIBUTION.md](ATTRIBUTION.md) for third-party material.
