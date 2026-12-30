# datex2-rtti-profiles

German: [README_de.md](README_de.md) · Documentation: <https://graphmasters.github.io/datex2-rtti-profiles/>
· PDF: [English](https://graphmasters.github.io/datex2-rtti-profiles/pdf/datex2-rtti-profiles-en.pdf),
[German](https://graphmasters.github.io/datex2-rtti-profiles/pdf/datex2-rtti-profiles-de.pdf)

A DATEX II v3.7 profile for **roadworks, closures, alternative routes, and traffic and
safety-related events**, and a Go module that reads DATEX II v2 data and writes it as v3.7 XML or
JSON that follows this profile.

## Motivation and goals

Many German traffic data feeds still use DATEX II v2 profiles, most of them from the time of the MDM
(Mobilitäts Daten Marktplatz), the predecessor of the Mobilithek: separate profiles for roadworks, traffic messages and
alternative routes. Service providers ask for DATEX II v3 that follows the European reference profiles.
This project helps to get from one to the other:

1. **Document the existing MDM profiles.** [Class diagrams](https://graphmasters.github.io/datex2-rtti-profiles/models-v2/)
   and one mapping page per profile show what each contains and which DATEX II version it is based on.
2. **Offer scripts for building v3 profiles with the webtool.** `scripts/webtool.sh` and
   `internal/tools/sel` turn a selection of the wizard into schemas
   [reproducibly](https://graphmasters.github.io/datex2-rtti-profiles/profile/#how-it-was-made).
3. **Make the migration from v2.3 to v3.7 easier.** Every
   [mapping rule](https://graphmasters.github.io/datex2-rtti-profiles/mapping-v2/) is documented and implemented in the
   converter, which reports what it changes or drops.
4. **Offer one v3.7 profile for all existing MDM profiles.** `rtti-situation-v3.7` holds the content of
   the separate v2 profiles in [one profile](https://graphmasters.github.io/datex2-rtti-profiles/profile/).
5. **Stay compatible with the RRPs and the TISA RTTI 5-Star Rating.** The profile is built from the
   Recommended Reference Profiles (RRPs) and has what the
   [TISA criteria](https://graphmasters.github.io/datex2-rtti-profiles/tisa/) ask of the format.

The [overview](https://graphmasters.github.io/datex2-rtti-profiles/#motivation-and-goals) of the documentation says more
about each goal and its limits.

## What is in the repository

- **Profile** (`profile/rtti-situation-v3.7/`): built with the [DATEX II webtool](https://webtool.datex2.eu/wizard)
  from the RTTI Recommended Reference Profiles for roadworks, lane closures, road closures, bridge
  closures and temporary traffic management, which are binding, and the Part 8 enhanced rerouting.
  As optional content, without their mandatory members, it has the RTTI Recommended Reference
  Profiles for accidents and incidents, traffic queues, poor road conditions and weather
  conditions, and the Recommended Reference Profiles for safety-related traffic information
  (SRTI). Locations need no location table: coordinates, GML linestrings, OpenLR and GML
  multipolygons. It is aimed at the TISA RTTI 5-Star Rating and is free of licence restrictions.
- **Go module** (`github.com/Graphmasters/datex2-rtti-profiles`):
  - `datex2v3`: DATEX II v3.7 structs with an XML encoder (namespace prefixes) and a JSON encoder;
  - `datex2v2`: DATEX II v2 structs for the vanilla model and the German DATEX II v2 profiles MDM
    Baustellen 04-00-00 (based on v2.3), MDM Verkehrsmeldungen 01-00-00 (v2.1), BaustellenInfo
    digital 04-03-00 (v2.3) and StrategicRouting 01-00-00 (v2.0), all read with the v2.3 model;
  - `importer`: a strict v2 → v3.7 importer that rejects non-standard input unless a per-feed flag
    allows it (for example UTM coordinates instead of WGS84);
  - `exporter`: the way back for roadworks and closures, v3.7 → MDM Baustellen 04-00-00; it reports
    every loss and checks the output against the profile;
  - `cmd/datex2convert`: a command-line converter for both directions.

**Status: in development.** The Go module is a pre-release (v0.x): new commits and versions may introduce
breaking changes to the API until v1. Pin a version, and read the [changelog](CHANGELOG.md) before you
update.

## Quick start

Install the converter (Go 1.26.12 or later):

```bash
go install github.com/Graphmasters/datex2-rtti-profiles/cmd/datex2convert@latest
```

Convert the synthetic MDM Baustellen example of this repository into v3.7 JSON:

```bash
datex2convert -config testdata/v2/mdm-roadworks.config.json -output json testdata/v2/mdm-roadworks.xml
```

The configuration names the input profile and the flags the feed needs, here the UTM coordinates
of the example. The v3.7 document goes to stdout, the report of what was converted, changed or
dropped to stderr. Without `-output json` the output is XML. See the
[command-line converter](https://graphmasters.github.io/datex2-rtti-profiles/cli/) for all options
and [Architecture](https://graphmasters.github.io/datex2-rtti-profiles/architecture/#using-the-module)
for using the Go packages directly.

## Documentation

The documentation site, in English and German, explains:

- the [profile](https://graphmasters.github.io/datex2-rtti-profiles/profile/) and how it meets the
  [TISA RTTI criteria](https://graphmasters.github.io/datex2-rtti-profiles/tisa/);
- the DATEX II v3.7 and v2 models as UML class diagrams;
- how each v2 profile is mapped onto v3.7, rule by rule;
- the [import flags](https://graphmasters.github.io/datex2-rtti-profiles/import-flags/), one per
  deviation from the standard that a feed may need.

## Generated by Claude

The code in this repository is generated by Claude, Anthropic's AI model, with
[Claude Code](https://claude.com/claude-code): the Go module, its code generator and tests, the
scripts, the CI workflows and the documentation. Every commit message and pull request description
says so. Material from other sources is not generated by Claude: the profile and the full v3.7
model, which the DATEX II webtool generates, schemas that others publish, and the bundled Mermaid
library. [ATTRIBUTION.md](ATTRIBUTION.md) lists them.

## Licence

The source code is licensed under the [Apache License 2.0](LICENSE). The profile is free of licence
restrictions. See [ATTRIBUTION.md](ATTRIBUTION.md) for third-party material.
