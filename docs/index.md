# DATEX II RTTI Profiles

Deutsch: [Überblick](index_de.md)

This site documents a DATEX II v3.7 profile for **roadworks, closures, alternative routes, and
traffic and safety-related events**, and the Go module that converts DATEX II v2 data into it. It
explains the data models and how each v2 profile is mapped onto v3.7, with UML class diagrams.

## Motivation and goals

Many German traffic data feeds still use DATEX II v2 profiles, most of them from the time of the MDM
(Mobilitäts Daten Marktplatz), the predecessor of the Mobilithek. There are separate profiles for roadworks, traffic
messages and alternative routes, and they are based on different versions of v2. Service providers that
use such data ask for DATEX II v3 that follows the European Recommended Reference Profiles (RRPs). This
project helps publishers and users of the data to get from one to the other. It has five goals:

1. **Document the existing MDM profiles.** The [v2 model](models-v2.md) shows the classes and extensions
   of the German profiles as diagrams and compares their DATEX II versions. The mapping pages for
   [MDM Baustellen](mapping-mdm.md), [MDM Verkehrsmeldungen](mapping-traffic-messages.md),
   [BaustellenInfo digital](mapping-bid.md) and [StrategicRouting](mapping-strategic-routing.md) explain
   their codes and special cases. They do not replace the official documents of the profiles.
2. **Offer scripts for building v3 profiles with the webtool.** `scripts/webtool.sh` uses the interface
   of the DATEX II webtool to fetch the RRPs and to generate XML Schema and JSON Schema from a selection.
   `internal/tools/sel` narrows a selection down to the classes and members a profile needs. A profile
   can thus be reproduced and reviewed ([how it was made](profile.md#how-it-was-made)). The scripts are set
   up for DATEX II v3.7 and the RRPs of this profile; for another profile, change the lists at the top of
   `webtool.sh`. Content beyond the RRPs is still ticked in the wizard.
3. **Make the migration from v2.3 to v3.7 easier.** The [mapping rules](mapping-v2.md) follow the official
   conversion guide, with a few documented
   [differences](mapping-v2.md#differences-from-the-conversion-guide). The [converter](cli.md) applies them, reports what
   it changes or drops, and checks documents against a profile. For recipients that still need v2 there
   is a [way back](export-mdm.md) to MDM Baustellen.
4. **Offer one v3.7 profile for all existing MDM profiles.** [`rtti-situation-v3.7`](profile.md) carries
   roadworks, closures, traffic messages and alternative routes in one publication. It leaves out some
   content on purpose, such as ALERT-C, linear referencing and public events; the converter reports what
   it cannot keep.
5. **Stay compatible with the RRPs and the TISA RTTI 5-Star Rating.** The profile keeps every element of
   the RTTI and SRTI reference profiles it is built from, and the mandatory members of those for roadworks
   and closures. It has what the [TISA criteria](tisa.md) ask of the format. A rating belongs to a
   feed, so the project does not claim one.

## What is in the repository

| Part | Content |
|---|---|
| Profile `rtti-situation-v3.7` | Selection file, XML Schema and JSON Schema, generated with the [DATEX II webtool](https://webtool.datex2.eu/wizard). Free of licence restrictions. |
| `datex2v3` | Go structs for DATEX II v3.7, XML encoder with namespace prefixes, JSON encoder. |
| `datex2v2` | Go structs for DATEX II v2: the vanilla model and the German DATEX II v2 profiles MDM Baustellen 04-00-00 (roadworks, based on v2.3), MDM Verkehrsmeldungen 01-00-00 (traffic messages, v2.1), BaustellenInfo digital 04-03-00 (roadworks, v2) and StrategicRouting 01-00-00 (strategies of alternative routes, v2.0), all read with the v2.3 model. XML decoder and encoder. |
| `importer` | Strict v2 → v3.7 importer with per-feed flags. |
| `exporter` | v3.7 → MDM Baustellen 04-00-00 exporter for roadworks and closures; reports every loss. |
| `datex2convert` | Command-line converter, XML or JSON output. |

## Pages

- [The profile](profile.md): why the profile looks as it does, how it was made with the webtool,
  its classes and its JSON shape.
- [Comparison with Strategien](strategien.md): how the profile differs from the German v3 profile
  "DATEX II Profil Strategien" (DATEX II 3.4) for route strategies.
- [TISA RTTI 5-Star Rating](tisa.md): which quality criteria the profile and the importer address,
  and which stay with the publisher.
- [DATEX II v3.7 model](models-v3.7.md): the classes and members of the profile as UML class
  diagrams.
- [DATEX II v2 model](models-v2.md): the v2 classes the importer reads, and the extensions
  of the German profiles.
- [Mapping v2 to v3.7](mapping-v2.md): the core rules for every v2 input.
- [Mapping MDM Baustellen 04-00-00](mapping-mdm.md): action plan codes, lane codes, derived
  records, coordinates.
- [Mapping MDM Verkehrsmeldungen 01-00-00](mapping-traffic-messages.md): message types, linear
  referencing, OpenLR, TMC event, a known issue of the schema.
- [Mapping BaustellenInfo digital 04-03-00](mapping-bid.md): differences from MDM Baustellen,
  alternative routes, `srsName` aliases.
- [Mapping StrategicRouting 01-00-00](mapping-strategic-routing.md): route management, route shares
  per set of vehicles, causes.
- [Export to MDM Baustellen 04-00-00](export-mdm.md): the way back from v3.7, what it loses, the round
  trip.
- [Import flags](import-flags.md): per-feed switches of the importer.
- [Command-line converter](cli.md): `datex2convert`.
- [Architecture](architecture.md): packages, import pipeline, using and extending the module.

Source code: <https://github.com/Graphmasters/datex2-rtti-profiles> (Apache License 2.0).

## Generated by Claude

The code and this documentation are generated by Claude, Anthropic's AI model, with
[Claude Code](https://claude.com/claude-code). Every commit message and pull request description in
the repository says so. Material from other sources is not generated by Claude: the profile and the
full v3.7 model, which the DATEX II webtool generates, schemas that others publish, and the bundled
Mermaid library.
[ATTRIBUTION.md](https://github.com/Graphmasters/datex2-rtti-profiles/blob/main/ATTRIBUTION.md)
lists them.
