# Architecture

Deutsch: [Architektur](architecture_de.md)

The Go module `github.com/Graphmasters/datex2-rtti-profiles` reads DATEX II v2, converts it into
DATEX II v3.7 and writes v3.7 as XML or JSON. For roadworks and closures it also has the way back
([Export to MDM Baustellen](export-mdm.md)). This page shows its packages and the steps of an
import.

## Packages

```mermaid
flowchart LR
  cli["cmd/datex2convert<br/>command-line converter"]
  importer["importer<br/>configuration, flags, rules, pipeline"]
  exporter["exporter<br/>v3.7 to MDM Baustellen: rules, losses"]
  v2["datex2v2<br/>v2 union, XML"]
  v2profile["datex2v2/profile<br/>v2 profile tables, Check and Restrict"]
  v3["datex2v3<br/>v3.7 model, XML and JSON"]
  rtti["datex2v3/rtti<br/>RTTI profile, Restrict and Check"]
  geo["geo<br/>srsName, UTM to latitude and longitude"]
  diag["diag<br/>issues and report"]
  rt["internal/d2rt<br/>codecs, mapper, profile walker"]
  cli --> importer
  cli --> v3
  cli --> exporter
  exporter --> v2
  exporter --> v2profile
  exporter --> v3
  exporter --> geo
  exporter --> rt
  importer --> v2
  importer --> v2profile
  importer --> v3
  importer --> rtti
  importer --> geo
  importer --> rt
  v2profile --> v2
  rtti --> v3
  v2 --> rt
  v3 --> rt
  v2profile --> rt
  rtti --> rt
  rt --> diag
```

| Package | Content |
|---|---|
| `datex2v3` | Go structs for the DATEX II v3.7 situation model (namespaces `com`, `comx`, `sit`, `loc`, `locx`, `rer`), XML decoder and encoder with fixed namespace prefixes, JSON decoder and encoder. Generated from the full v3.7 model exported from the webtool. |
| `datex2v3/rtti` | The profile `rtti-situation-v3.7` as a table: `Restrict` removes what the profile does not allow, `Check` reports it. |
| `datex2v2` | Go structs for DATEX II v2: the vanilla model plus the typed extensions of the German profiles, as one union. XML decoder and encoder. |
| `datex2v2/profile` | One table per v2 profile (`datex2-v2.3`, `mdm-baustellen-04-00-00`, `mdm-verkehrsmeldungen-01-00-00`, `bid-roadworks-04-03-00`, `strategic-routing-01-00-00`), each with the DATEX II version its schema names: `Check` reports what a document has beyond its profile, `Restrict` removes it, `BaseVersion` names the version. |
| `importer` | The v2 to v3.7 import: configuration, flag registry, conversion rules, pipeline. |
| `exporter` | The v3.7 to v2 export for roadworks and closures ([Export to MDM Baustellen](export-mdm.md)). |
| `diag` | `Issue` (code, severity, path, situation and record id, message), `Report`. |
| `geo` | Parses GML `srsName` values and transforms UTM coordinates (ETRS89 and WGS84 zones) into latitude and longitude. |
| `cmd/datex2convert` | The [command-line converter](cli.md). |
| `internal/d2rt` | The runtime the generated packages share: XML and JSON codecs driven by struct tags, the mapper that copies v2 into v3.7 by name, and the walker that checks or restricts a document against a profile table. |
| `internal/mdm` | What importer and exporter share about MDM Baustellen: the action plan codes, the lane code and the extension that carries it. `internal/loc` has the shared helpers for v3.7 locations. |
| `schemas/internal/gen` | The code generator, in the separate module `schemas`, so that the published module has neither it nor the schemas: reads XML Schema and JSON Schema, writes the model packages, the profile tables and the diagrams of the model pages. |

The model packages are generated, so they always match the schemas. A test regenerates them and
fails when a committed file differs.

## Import pipeline

```mermaid
flowchart TD
  subgraph each["for each input"]
    decode["decode v2 XML"] --> declared["compare the declared extension with the configured profile"]
    declared --> conformance["check against the v2 profile (input.*)"]
    conformance --> decoded["flags of stage Decoded"]
    decoded --> ids["situation and record ids unique across inputs"]
  end
  ids --> convert["convert each input: core rules + profile rules, derived records"]
  convert --> merge["merge into one publication"]
  merge --> derivedIDs["ids of derived records unique"]
  derivedIDs --> waive1["waivers"]
  waive1 --> policy["on-error drop-situation or drop-record: leave out situations or records with errors"]
  policy --> converted["flags of stage Converted"]
  converted --> restrict["restrict to the RTTI profile (unless full model)"]
  restrict --> waive2["waivers"]
  waive2 --> result{"unwaived errors and on-error fail?"}
  result -- yes --> failed["error ErrFailed, with payload and report"]
  result -- no --> payload["v3.7 payload and report"]
```

Every step adds issues to one report. An issue has a severity: an **error** makes the import fail
(or, with [`on-error`](#errors), removes its situation or record), a **warning** marks content that was
changed or dropped, an **info** documents a decision. With several inputs, each issue names its
input.

The importer is strict: content it cannot convert is an error, never silently dropped. A feed that
needs a different treatment gets a flag in its configuration (see [Import flags](import-flags.md)).

## Configuration

An import is configured per feed with `importer.Config`. A program embeds it as JSON in its own
feed configuration:

```json
{
  "format": "datex2-v2-xml",
  "profile": "mdm-baustellen-04-00-00",
  "flags": {"source-crs": "EPSG:25832", "point-coordinates-crs": "EPSG:25832"},
  "on-error": "fail"
}
```

| Field | Values |
|---|---|
| `format` | `datex2-v2-xml` (default) |
| `profile` | `datex2-v2.3`, `mdm-baustellen-04-00-00`, `mdm-verkehrsmeldungen-01-00-00`, `bid-roadworks-04-03-00`, `strategic-routing-01-00-00` |
| `flags` | flag name to JSON value; a string flag may be given as a bare string |
| `on-error` | `fail` (default), `drop-situation` or `drop-record` (see [Errors](#errors)) |

The importer applies the rules of the configured profile. It never guesses the profile from the
content; a declared `extensionName` that disagrees is only a warning (`import.config`).

### Errors

`on-error` says what an error does that no flag waives:

| Value | Effect |
|---|---|
| `fail` | The import fails; the converter writes no output. |
| `drop-situation` | Every situation with an error is left out. |
| `drop-record` | Every record with an error is left out, with the records derived from it. The other records of the situation stay. A situation is left out when the error is its own, not a record's, or when no record is left. |

The report keeps the errors and lists what was left out under "dropped". An error that the decoder
reports, such as a value that cannot be read, belongs to no situation: it stays in the report and
leaves nothing out. With `drop-record`, a record that stays may still name a left-out record as its
`managedCause`.

## Using the module

```go
cfg, err := importer.ParseConfig(feedConfigJSON)
if err != nil {
	return err
}
im, err := importer.New(cfg) // unknown flags and bad values fail here
if err != nil {
	return err
}
payload, report, err := im.Import(ctx, body)
for _, issue := range report.Issues {
	log.Print(issue)
}
if err != nil {
	return err // errors.Is(err, importer.ErrFailed) when the input has errors
}
_, err = datex2v3.EncodeJSON(w, payload)
```

An `Importer` is built once per configuration and is safe for concurrent use. `ImportAll` combines
several inputs into one publication. Options:

- `importer.WithFullModel()` keeps the full v3.7 model instead of restricting it to the RTTI
  profile;
- `importer.WithRegistry(r)` uses a flag registry with custom flags (see below);
- `importer.WithLocationResolver(lr)` turns locations without coordinates (reference markers,
  location tables) into v3.7 locations. The module ships no resolver.

## Custom flags

The importer has no global state. Custom flags are added to a copy of the built-in registry:

```go
reg, err := importer.Builtin().With(importer.FlagSpec{
	Name:  "my-flag",
	Usage: "what it does",
	Stage: importer.StageConverted,
	Parse: parseMyFlag, // returns an immutable importer.Flag
})
im, err := importer.New(cfg, importer.WithRegistry(reg))
```

A flag value implements `importer.Flag` and, depending on what it does, one or more of:

- `DecodedHook`: changes the decoded v2 document before the conversion;
- `ConvertedHook`: changes the full v3.7 payload before the profile restriction;
- `Waiver`: waives errors, for example a known error of one feed. A waived error no longer fails
  the import; it stays in the report with the name of the flag (`waivedBy`).
