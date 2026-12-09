# Import flags

Deutsch: [Import-Flags](import-flags_de.md)

The importer is strict. When a feed needs a different treatment, its configuration sets a flag.
Flags are per feed: they go into `flags` of the importer configuration, or on the command line as
`-flag name=value`.

```json
{
  "profile": "mdm-baustellen-04-00-00",
  "flags": {
    "source-crs": "EPSG:25832",
    "point-coordinates-crs": "EPSG:25832",
    "validity-status": "planned"
  }
}
```

The importer checks the flags when it is built: an unknown flag or a bad value is an error, before
any input is read. A string flag may be given as a bare string. Programs that use the Go module can
add their own flags (see [Architecture](architecture.md#custom-flags)).

| Flag | Value | Effect |
|---|---|---|
| [`source-crs`](#source-crs) | coordinate system, e.g. `"EPSG:25832"` | System of GML coordinates |
| [`point-coordinates-crs`](#point-coordinates-crs) | projected system, e.g. `"EPSG:25832"` | Point coordinates hold northing and easting |
| [`linear-extension-pos-list`](#linear-extension-pos-list) | element name, e.g. `"{http://www.w3.org/2001/XMLSchema}any"` | Reads a line from a raw coordinate list in `linearExtension` |
| [`operator-action-fallback`](#operator-action-fallback) | `"fail"` or `"maintenance-works"` | Type of a plain OperatorAction without a known code |
| [`validity-status`](#validity-status) | a v3.7 `validityStatus`, e.g. `"planned"` | Sets the validity status of every record |
| [`roadworks-duration`](#roadworks-duration) | a v3.7 roadworks duration, e.g. `"longTerm"` | Duration of roadworks that have none |
| [`deduplicate-ids`](#deduplicate-ids) | `true` or `false` | Keeps the first of several situations or records with the same id |

## Coordinate systems

The flags `source-crs` and `point-coordinates-crs` take an EPSG code in one of the forms GML uses:
`EPSG:25832`, `urn:ogc:def:crs:EPSG::25832` or `http://www.opengis.net/def/crs/EPSG/0/25832`.
Supported are the geographic systems EPSG:4258 (ETRS89) and EPSG:4326 (WGS84), and the UTM north
zones 28 to 38 on ETRS89 (EPSG:25828 to 25838) and on WGS84 (EPSG:32628 to 32638). The importer
treats ETRS89 and WGS84 as equal: they differ by less than a metre in Europe.

### source-crs

The coordinate system of GML coordinates (`gmlLineString/posList`):

- without an `srsName`, the coordinates are in this system;
- an `srsName` that names a projected system is accepted only if this flag names the same system.
  Coordinates in a projected system are transformed into latitude and longitude, so this flag
  confirms that the feed means what its `srsName` says.

Without the flag, GML coordinates without an `srsName` are taken as WGS84, and a projected
`srsName` is an error (`coords.crs`).

### point-coordinates-crs

Some feeds write projected coordinates into `pointCoordinates`: the northing into `latitude` and
the easting into `longitude`. This flag says so and names the projected system; the importer
transforms the values into latitude and longitude. Values that look geographic are then an error,
so a feed that mixes both is noticed. A geographic system is not accepted as value.

## linear-extension-pos-list

Some feeds put the line of a location outside the schema: an element they add to `linearExtension`
holds the coordinate pairs as text, like a GML `posList`. The schema accepts any element from
another namespace there but gives it no meaning, so without this flag the importer drops it as
extension content (`convert.dropped-extension`). The location then has no coordinates, and the
RTTI profile removes the record (`profile.dropped-record`).

The flag names that element, as `"{namespace}name"`, or as `"name"` for an element without a
namespace:

```json
{
  "profile": "mdm-verkehrsmeldungen-01-00-00",
  "flags": {
    "linear-extension-pos-list": "{http://www.w3.org/2001/XMLSchema}any"
  }
}
```

The importer reads the text like a `posList` without `srsName` and writes it as the
`gmlLineString` of the v3.7 location, with the same checks:

- the pairs are WGS84, latitude before longitude, unless [`source-crs`](#source-crs) names another
  system;
- fewer than two pairs, an odd count of numbers or a value that is not a number is an error
  (`coords.invalid`), and so is a child element inside the element;
- pairs that look like longitude before latitude are an error (`coords.axis-order`).

Each line read this way is an info (`flag.applied`). If the location already has a `gmlLineString`
of the schema (MDM Baustellen), that line wins and the list is dropped with a warning. If one
extension holds several such elements, the first is read (warning `convert.cardinality`). Other raw
content of the extension is still reported as dropped.

## operator-action-fallback

In v2.3 a record can be a plain `OperatorAction`; in v3.7 that class is abstract. Under the MDM
profile, the action plan code gives the record type (see
[MDM mapping](mapping-mdm.md#plain-operatoraction-abbildung-20)); under the traffic messages
profile, an empty one is an "other" message (see
[MDM Verkehrsmeldungen](mapping-traffic-messages.md#message-types)) and the flag does not apply.
This flag decides what happens with a plain operator action without a known code under MDM, and
with every plain operator action under the vanilla profile:

- `"fail"` (the default): the record is an error (`mdm.action-plan`);
- `"maintenance-works"`: it becomes `MaintenanceWorks` with `roadMaintenanceType` `roadworks`
  (info `operator-action.fallback`).

## validity-status

Sets `validity/validityStatus` of every record and situation summary to the given value, for
example `"planned"` for a feed of planned roadworks that sends them as `active`. Values are those
of the v3.7 `ValidityStatusEnum`: `active`, `suspended`, `definedByValidityTimeSpec`, `planned`.
The report says how many records changed (`flag.applied`).

## roadworks-duration

Sets `roadworksDurationClassification` of every roadworks record that has none, for example
`"longTerm"` for a feed that only sends long-term roadworks. Values are those of the v3.7
`RoadworksDurationEnum`: `longTerm`, `mediumTerm`, `shortTerm`.
Records that have a duration keep it.

## deduplicate-ids

Situation ids and record ids must be unique, within one input and across several inputs that are
combined into one publication. Without this flag a repeated id is an error (`ids.duplicate`).

With `true`, the first situation or record with an id wins, in the order of the inputs, and later
ones with the same id are left out before the conversion. The report lists each of them as a
warning and under "dropped". `false` is the same as not setting the flag.
