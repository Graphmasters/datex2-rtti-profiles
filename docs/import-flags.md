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
| [`srs-name-aliases`](#srs-name-aliases) | object, e.g. `{"ETRS89 EPSG 25832": "EPSG:25832"}` | Reads `srsName` values that are not EPSG names |
| [`linear-extension-pos-list`](#linear-extension-pos-list) | element name, e.g. `"{http://www.w3.org/2001/XMLSchema}any"` | Reads a line from a raw coordinate list in `linearExtension` |
| [`zero-section-whole-element`](#zero-section-whole-element) | `true` or `false` | A section from 0 m to 0 m covers its whole linear element |
| [`operator-action-fallback`](#operator-action-fallback) | `"fail"` or `"maintenance-works"` | Type of a plain OperatorAction without a known code |
| [`keep-rerouting-location`](#keep-rerouting-location) | `true` or `false` | BaustellenInfo digital: the alternative route stays the location of its record |
| [`route-weight-scale`](#route-weight-scale) | `"percent"` or `"fraction"` | StrategicRouting: scale of the route weights |
| [`validity-status`](#validity-status) | a v3.7 `validityStatus`, e.g. `"planned"` | Sets the validity status of every record |
| [`roadworks-duration`](#roadworks-duration) | a v3.7 roadworks duration, e.g. `"longTerm"` | Duration of roadworks that have none |
| [`deduplicate-ids`](#deduplicate-ids) | `true` or `false` | Keeps the first of several situations or records with the same id |
| [`simplify-lines`](#simplify-lines) | object, e.g. `{"tolerance": 2, "min-points": 11}` | Simplifies long lines with the Douglas–Peucker algorithm |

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

### srs-name-aliases

Some feeds write an `srsName` that names the system in words of their own instead of one of the
forms above, for example `ETRS89 EPSG 25832`. Without this flag such an `srsName` is an error
(`coords.crs`). The flag maps each such value, exactly as the feed writes it, to the system it
means:

```json
{
  "profile": "bid-roadworks-04-03-00",
  "flags": {
    "source-crs": "EPSG:25832",
    "srs-name-aliases": {"ETRS89 EPSG 25832": "EPSG:25832"}
  }
}
```

An alias counts as if the `srsName` named the system itself, so a projected system still needs
[`source-crs`](#source-crs) to confirm it. After the conversion the report says how often each
alias was read (info `flag.applied`). An empty object, an empty alias or a system that is not
supported is an error when the importer is built.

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
- pairs that look like longitude before latitude are an error (`coords.axis-order`);
- a pair equal to the pair before it, also after rounding projected coordinates to 7 decimals, is
  dropped (info `coords.repeated-vertex`), and a list left with fewer than two different pairs is
  an error (`coords.invalid`).

Each line read this way is an info (`flag.applied`). If the location already has a `gmlLineString`
of the schema (MDM Baustellen), that line wins and the list is dropped with a warning. If one
extension holds several such elements, the first is read (warning `convert.cardinality`). Other raw
content of the extension is still reported as dropped.

## zero-section-whole-element

The traffic messages profile and StrategicRouting locate by sections of linear elements. A linear
element given by points with coordinates (`LinearElementByPoints`) is a line through those points,
and a section runs from one distance from the start of its element to another
(`DistanceFromLinearElementStart`). The importer draws the GML line of the location through the
points and cuts it to the sections (see
[Line through the points](mapping-v2.3.md#line-through-the-points)).

Some feeds write every section from 0 m to 0 m and mean the whole linear element. Read as written,
such a section has no length: without this flag the importer draws no line and warns
(`location.points-line`). With `true`, it reads such a section as the whole linear element. `false`
is the same as not setting the flag.

## operator-action-fallback

In v2.3 a record can be a plain `OperatorAction`; in v3.7 that class is abstract. Under the MDM
profile, the action plan code gives the record type (see
[MDM mapping](mapping-mdm.md#plain-operatoraction-abbildung-20)); under the traffic messages
profile, an empty one is an "other" message (see
[MDM Verkehrsmeldungen](mapping-traffic-messages.md#message-types)) and the flag does not apply.
This flag decides what happens with a plain operator action without a known code under MDM, and
with every plain operator action under the other profiles (vanilla v2.3, BaustellenInfo digital and
StrategicRouting), which have no action plan table:

- `"fail"` (the default): the record is an error (`mdm.action-plan`);
- `"maintenance-works"`: it becomes `MaintenanceWorks` with `roadMaintenanceType` `roadworks`
  (info `operator-action.fallback`).

## keep-rerouting-location

Under the BaustellenInfo digital profile, the location of a `ReroutingManagement` record is the
alternative route itself. The importer moves it to `alternativeRoute` and locates the record by the
other records of its situation (see
[BaustellenInfo digital](mapping-bid.md#alternative-routes)). With `true`, the importer leaves the
location as it is and adds no `alternativeRoute`, for a feed that locates its rerouting records by
the closure. `false` is the same as not setting the flag.

## route-weight-scale

StrategicRouting gives the share of a route for a set of vehicles as `weight`, a percentage: over
the routes of one route management, the shares of a set of vehicles add up to 100. Some feeds write
fractions that add up to 1. The flag names the scale:

- `"percent"`, the same as not setting the flag: the weights are shares in percent;
- `"fraction"`: the weights are fractions, and the importer multiplies them by 100.

Without the flag, shares that add up to 1 instead of 100 are an error (`routes.allocation`), so a
feed that writes fractions is noticed (see
[StrategicRouting](mapping-strategic-routing.md#route-shares)).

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

## simplify-lines

Some feeds draw their lines with many more vertices than a router or a map needs, and with zigzags
of a few centimetres where the line turns back on itself, which polyline checks count as a defect.
This flag simplifies the GML lines of linear locations with the Douglas–Peucker algorithm:

```json
{
  "profile": "mdm-baustellen-04-00-00",
  "flags": {
    "source-crs": "EPSG:25832",
    "simplify-lines": {"tolerance": 2, "min-points": 11}
  }
}
```

- `tolerance` (required): a distance in metres greater than 0. The simplified line keeps the first
  and the last vertex and every vertex that lies more than this distance from it, so no vertex of
  the original line is further than `tolerance` from the result. The kept vertices are vertices of
  the original line; none moves.
- `min-points` (optional, at least 3, default 3): only lines with at least this many vertices are
  simplified; `11` simplifies lines with more than 10 vertices.

The importer simplifies after the conversion, before the RTTI profile restriction, every line of a
linear location: in records, in the situation summary, in groups of locations and in alternative
routes. Polygons are left as they are. Distances are measured in a plane around the mean latitude
of each line. The report has one info (`flag.applied`) with the number of simplified lines and
their vertices before and after.

The algorithm removes turn-backs shorter than the tolerance, but keeps one that runs further out:
a line that overshoots a junction by tens of metres and comes back still does so afterwards.
Simplification changes most lines of a feed by up to the tolerance; use it only where that
precision is not needed.
