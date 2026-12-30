# Changelog

German: [CHANGELOG_de.md](CHANGELOG_de.md)

## v0.2.0 (pre-release)

The Go module is still in development: later versions may introduce breaking changes to the API until v1.
This version does not change the API, but the profile checks are stricter.

- `datex2convert -check` checks DATEX II v2 and v3.7 documents against a profile without converting them.
- The profile checks (`profile.Check`, `rtti.Check`, `input.*`) now also report a value that is no literal
  of an enumeration at all where the profile does not restrict the enumeration. `Restrict` removes it.
- The published Go module no longer contains Mermaid and highlight.js, which made up a third of its size.
  Vite bundles them from npm when the documentation site is built (`docs/web`), and a page loads only the
  parts it needs.
- The DATEX II schemas, the code generator and the schema tests are a Go module of their own, `schemas`, and
  no longer part of the published module. Run `go generate ./...` in `schemas/`.

## v0.1.0 (pre-release)

First tagged version. The Go module is in development: later versions may introduce breaking changes to
the API until v1.

### Profile

- DATEX II v3.7 profile `rtti-situation-v3.7` for roadworks, closures, alternative routes, and
  traffic and safety-related events. It is built with the DATEX II webtool from the Recommended
  Reference Profiles (RRPs) of RTTI and of safety-related traffic information (SRTI), plus the
  Part 8 enhanced rerouting. Locations are coordinates, GML linestrings, OpenLR and, for routing
  areas, GML multipolygons. Aimed at the TISA RTTI 5-Star Rating; free of licence restrictions.
- The profile has the optional members `Situation/relatedSituation` (a link to a related situation)
  and `ReroutingManagementEnhanced/preventiveMeasure`, which the German profile "DATEX II Profil
  Strategien" also uses. The importer converts a v2 `relatedSituation`.
- The profile also has the optional members `HeaderInformation/confidentiality`,
  `Situation/overallSeverity`, `SituationRecord/urlLink`, `Roadworks/mobility`,
  `Validity/overrunning`, `Period/periodName`, `Location/coordinatesForDisplay` and
  `SupplementaryPositionalDescription/sequentialRampNumber`, so that the restriction to the profile
  keeps this content of v2 feeds.
- The profile includes the RTTI RRPs Accidents and incidents, Traffic queues, Poor road conditions
  and Weather conditions affecting road surface and visibility, and all eight SRTI RRPs (Delegated
  Regulation (EU) 886/2013). The restriction therefore keeps accidents, queues, obstructions,
  wrong-way drivers and poor road or weather conditions; `SituationRecord/safetyRelatedMessage`
  marks a safety-related record. Public events (`PublicEvent`) and `GenericSituationRecord` stay
  out. The profile also has `Conditions/drivingConditionType` for the poor driving conditions of
  MDM Verkehrsmeldungen.
- Only the five RTTI RRPs for roadworks and closures are binding: what they make mandatory stays
  mandatory, such as `vehicleType` in `VehicleCharacteristics`. The other RRPs are optional
  content: the profile has their classes and members, but not their mandatory members. So
  `safetyRelatedMessage` and `trafficConstrictionType`, which the SRTI RRPs require, stay optional.

### Go module

- `datex2v3`: DATEX II v3.7 structs, XML decoder and encoder with fixed namespace prefixes, JSON
  decoder and encoder; `datex2v3/rtti` restricts a payload to the profile and checks it. The
  restriction also removes optional elements and list entries that it leaves without content, such
  as an extension that held only a removed member.
- `datex2v2`: DATEX II v2 structs, XML decoder and encoder, for the vanilla model and the German profiles MDM
  Baustellen 04-00-00, MDM Verkehrsmeldungen 01-00-00, BaustellenInfo digital 04-03-00 and
  StrategicRouting 01-00-00; `datex2v2/profile` checks a document against its profile and names
  the DATEX II version each profile is based on (`BaseVersion`). The decoders
  of both packages reject the numbers `NaN` and `INF`, which `xs:float` allows but no member can use
  (`decode.bad-value`).
- `importer`: a strict v2 to v3.7 importer with a profile per feed and per-feed flags that third
  parties can extend. Flags: `source-crs`, `point-coordinates-crs`, `srs-name-aliases`,
  `operator-action-fallback`, `validity-status`, `roadworks-duration`,
  `linear-extension-pos-list`, `zero-section-whole-element`, `keep-rerouting-location`,
  `route-weight-scale`, `deduplicate-ids`, `simplify-lines` (Douglas–Peucker, opt-in). MDM lane
  codes become lane numbers and derived records for lane closures, road closures, alternate
  one-lane traffic and contraflow. A line vertex equal to the vertex before it is dropped, also
  when rounding to 7 decimals makes two vertices less than about 1 cm apart equal
  (`coords.repeated-vertex`).
- The importer turns a v2 week of the month into the n-th instance of a weekday
  (`InstanceOfDayWithinMonth`) and keeps `trafficConstrictionType` on traffic element records. It
  turns the MDM `minLaneWidth` into `residualLaneWidth`. Without a readable MDM lane code, a closed
  hard shoulder becomes a `lane` with `laneUsage` `hardShoulder`, and `lanesRestricted` `false`
  becomes `numberOfLanesRestricted` 0. The importer reports the lane members it cannot convert, and
  `minimumSpeedLimit`, with the reason why it drops them. With the profile BaustellenInfo digital,
  the error for a plain `OperatorAction` says that the profile has no action plan codes. The road
  names and numbers of linear referencing are also written into the road information of the
  location, so that the output restricted to the profile keeps them, for example for MDM
  Verkehrsmeldungen. The v2 confidentiality values
  `restrictedToAuthoritiesTrafficOperatorsAndPublishers` and
  `restrictedToAuthoritiesTrafficOperatorsAndVms`, which v3.7 does not have, become `_extended` with
  the v2 value. A StrategicRouting `TrafficSignalManagement` becomes a v3.7 `CapacityManagement`
  with a signal measure, and the `additionalManagement` of a route becomes capacity measures of the
  route. The RTTI profile leaves both out.
- The importer recodes the types v3.7 does not have as the official
  [v2.3 to v3 conversion guide](https://docs.datex2.eu/user-guide/Conversionv2_v3/) does: accident and
  collision types, vehicle and general obstructions, `slipperyRoad`, `RoadsideServiceDisruption` and
  `CarParks`. Such a value was an error before and stopped the whole document. It also converts
  the SRTI marker `safetyRelatedMessage` and the position on the carriageway.
- A gross weight gets the mandatory `typeOfWeight` `actual`; it was written empty before, which made
  the output invalid. Vehicle characteristics of a measure without a vehicle type get `anyVehicle`,
  so that the RTTI profile keeps a limit such as "closed above 7.5 t".
- A `causeType` that v3.7 does not have, such as `congestion`, becomes `_extended` with the v2 value
  instead of an error.
- New `on-error` policy `drop-record`: it leaves out only the records with an error, with the
  records derived from them. `datex2convert -on-error` sets the policy on the command line.
- `exporter`: converts v3.7 back into DATEX II v2 of MDM Baustellen 04-00-00, limited to roadworks and
  closures. An MDM feed that went through v3.7 comes back without ALERT-C, which the profile document
  requires but the schema does not; this is expected to become optional in a future version of the
  profile. The exporter reports what the payload loses, treats a loss that would change the meaning of a record as an error,
  writes derived records back into their source and only returns documents that conform to the
  profile. Another version of the profile is one more entry in its table of targets.
  `datex2convert -export` runs it on the command line.
- The importer keeps the original MDM lane code in `impact/_impactExtension`, in the full model and in
  the RTTI profile, for MDM Baustellen and BaustellenInfo digital. The info about the decoded code has
  the code `lanes.decoded` now instead of `convert.dropped-member`.
- `datex2v2.EncodeXML` writes v2 documents and `profile.Restrict` cuts them down to a profile.
- The check of v2 documents against a profile (`input.*`) now also reports enumeration values the
  profile does not allow. It was documented, but never happened.
- The importer no longer writes an empty `impact` for a v2 impact that held only
  `originalNumberOfLanes`.
- `geo`: `srsName` parsing and the transformation of UTM coordinates into latitude and longitude.
- `diag`: the import report.
- `cmd/datex2convert`: command-line converter from v2 XML to v3.7 XML or JSON. Inputs may be
  gzip-compressed, recognised by their first bytes; `-gzip` compresses the output.

### Documentation

- Documentation site in English and German: the profile, the TISA criteria it addresses, UML class
  diagrams of both models, the mapping of each v2 profile onto v3.7, the import flags, the
  command-line converter and the architecture of the module.
- A comparison of the profile with the German v3 profile "DATEX II Profil Strategien" (DATEX II
  3.4) for route strategies.
- The German profiles name their DATEX II base version: v2.3 for MDM Baustellen 04-00-00 and
  BaustellenInfo digital 04-03-00, v2.1 for MDM Verkehrsmeldungen 01-00-00 and v2.0 for
  StrategicRouting 01-00-00. The module reads all of them with the v2.3 model. A generated table on
  the DATEX II v2 model page compares each profile with the v2.3 schema, and a test checks that
  they differ from it only in their extensions.
- The core rules describe what differs between DATEX II v2.0, v2.1 and v2.3 (OpenLR, extension
  slots, restrictions, bearings) and how the importer handles it.
- The site uses the "readthedocs" theme; code examples are highlighted with a bundled highlight.js.
- The whole documentation as one PDF per language, printed with Chromium in the docs workflow and
  linked from every page.

### Dependencies

- `golang.org/x/text` v0.14.0 → v0.41.0 (GO-2026-5970 / CVE-2026-56852, GO-2026-6629 /
  CVE-2026-56851) and `golang.org/x/mod` → v0.40.0 (GO-2026-6179 / CVE-2026-56865, GO-2026-6180 /
  CVE-2026-56864). The schema tests moved into their own Go module, `internal/schemacheck`, so the
  module itself no longer requires `santhosh-tekuri/jsonschema/v6`, `golang.org/x/text` or
  `golang.org/x/mod`. That module keeps `x/mod` at the fixed version through `tools.go`.
- The module requires Go 1.26.12 or newer. That release fixes the standard library advisories that
  govulncheck reported for Go 1.25.13, among them GO-2026-6088 (CVE-2026-56859) in `encoding/xml`,
  which the module's code reaches.
