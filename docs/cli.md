# Command-line converter

Deutsch: [Kommandozeilen-Konverter](cli_de.md)

`datex2convert` converts DATEX II v2 XML into DATEX II v3.7, as XML or JSON. It is a thin
wrapper around the Go package `importer` and behaves exactly like it. With `-export` it converts
v3.7 back into the MDM roadworks profile, with the package `exporter`.

## Install

```bash
go install github.com/Graphmasters/datex2-rtti-profiles/cmd/datex2convert@latest
```

## Usage

```text
datex2convert [options] [in.xml ... | -]
```

| Option | Meaning |
|---|---|
| `-config file` | Importer configuration as JSON, the same shape a feed configuration embeds (see [Architecture](architecture.md#configuration)). |
| `-profile name` | Input profile, overrides the configuration: `datex2-v2.3`, `mdm-baustellen-04-00-00`, `mdm-verkehrsmeldungen-01-00-00`, `bid-roadworks-04-03-00` or `strategic-routing-01-00-00`. |
| `-flag name=value` | Import flag, overrides the configuration; repeatable. A value that is not valid JSON is taken as a string; a bare name means `true`. See [Import flags](import-flags.md). |
| `-on-error policy` | What an error does, overrides the configuration: `fail` (default), `drop-situation` or `drop-record` (see [Errors](architecture.md#errors)). |
| `-output xml\|json` | Output format, default `xml`. |
| `-full` | Keep the full DATEX II v3.7 model instead of restricting it to the RTTI profile. |
| `-gzip` | Compress the output with gzip, at the highest level. The report stays uncompressed. |
| `-o file` | Output file, default stdout. |
| `-report file` | Write the report as JSON to this file instead of as text to stderr. |
| `-v` | Text report: list info issues too. |
| `-export name` | Convert v3.7 into this v2 profile instead: `mdm-baustellen-04-00-00`. See [Export](#export). |
| `-confidentiality value` | With `-export`: the confidentiality of situations that have none, for example `noRestriction`. |

The inputs are files; `-` (once) reads stdin. Without an input, `datex2convert` reads stdin. An
input may be gzip-compressed, also on stdin: `datex2convert` recognises it by its first bytes, not
by its name, and unpacks it. A profile is required, from `-config` or `-profile`.

Convert an MDM feed with UTM coordinates into v3.7 JSON:

```bash
datex2convert -profile mdm-baustellen-04-00-00 -flag source-crs=EPSG:25832 -flag point-coordinates-crs=EPSG:25832 -output json -o roadworks.json roadworks.xml
```

The same with a configuration file:

```json
{
  "profile": "mdm-baustellen-04-00-00",
  "flags": {"source-crs": "EPSG:25832", "point-coordinates-crs": "EPSG:25832"}
}
```

```bash
datex2convert -config feed.json -output json -o roadworks.json roadworks.xml
```

Write the output gzip-compressed, for example to publish it:

```bash
datex2convert -config feed.json -gzip -o roadworks.xml.gz roadworks.xml
```

The gzip header carries no file name and no time, so the same input always gives the same bytes.

## Several inputs

Several inputs of the same profile become one publication. The publication header comes from the
first input and the publication time is the latest of all. Situation ids and record ids must be
unique across all inputs; a repeated id is an error and the conversion fails.

With flag `deduplicate-ids`, the first situation or record with an id wins, in the order of the
inputs on the command line, and later ones with the same id are left out. The report lists each of
them as a warning and under "dropped":

```bash
datex2convert -config feed.json -flag deduplicate-ids -o merged.xml today.xml update.xml
```

## Export

`-export` reads one DATEX II v3.7 document, XML or JSON, and writes DATEX II v2 XML of the MDM roadworks
profile. Only roadworks and closures are converted; the report lists everything that is lost (see
[Export to MDM Baustellen](export-mdm.md)):

```bash
datex2convert -export mdm-baustellen-04-00-00 -o roadworks-mdm.xml roadworks.json
```

`-on-error`, `-gzip`, `-o`, `-report` and `-v` work as for the import; `-config`, `-profile`, `-flag`,
`-output` and `-full` do not go with `-export`.

## Report

The report lists every issue of the conversion: errors, warnings and, with `-v`, infos. Each line
gives the severity, the code, the input (with several inputs), the path in the document, the
situation or record, and the message. A summary line ends it:

```text
warning convert.dropped-member mdm-roadworks.xml d2LogicalModel/payloadPublication/situation[1]/situationRecord[2]/roadworksExtension/roadworksExtended/roadworksLayout record 1002: roadworksLayout "B I/1" (RSA plan) dropped: v3.7 has no member for it
dropped mdm-roadworks-update.xml record 1002: record id 1002 is already used in mdm-roadworks.xml; flag deduplicate-ids keeps the first
0 errors, 10 warnings, 12 infos
```

With `-report`, the report is written as JSON: `issues` (each with `code`, `severity`, `source`,
`path`, `situationId`, `recordId`, `message`, `waivedBy`; empty fields are left out) and `dropped`.
The report is written even when the conversion fails.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | Converted. The output is written. |
| 1 | The conversion failed: the input has errors that no flag waives, and `on-error` is `fail`. No output is written; the report says why. |
| 2 | Usage or configuration error: an unknown option, profile or flag, a bad flag value, an input that cannot be read, an output or report that cannot be written. |
