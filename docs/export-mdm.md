# Export to MDM Baustellen 04-00-00

Deutsch: [Export nach MDM Baustellen 04-00-00](export-mdm_de.md)

The package `exporter` converts DATEX II v3.7 back into DATEX II v2 of the German roadworks profile
"MDM Datenmodell für Baustellen", version 04-00-00. It is the counterpart of the importer
([Mapping MDM Baustellen](mapping-mdm.md)) and is limited to the subject of the profile: roadworks,
closures and the speed limits that belong to them. On the command line it is
[`datex2convert -export`](cli.md#export).

The profile has far less room than v3.7, so the export loses content. The report names every loss:

- a **warning** is content that has no place in the profile; the record stays true without it;
- an **error** is content whose loss would change what the record says, such as a closure for lorries
  only, or content that the profile requires and v3.7 does not have;
- an **info** documents a decision.

The output always conforms to the profile table generated from the MDM schema (but see
[ALERT-C](#alert-c)): classes, members,
cardinalities and enumeration values. What does not conform is removed and reported (`profile.*`); a
record that lacks a required member is an error. The table does not hold patterns and lengths; tests
validate the output of all examples of the repository against the schema itself.

## ALERT-C

**The export of an MDM feed that went through v3.7 has no ALERT-C and therefore does not conform to the
profile document of 04-00-00**, although it is valid against the schema. The importer does not convert
ALERT-C, so there is nothing to write back.

The profile document (sections 3.1 and 5.6) requires ALERT-C for roadworks and closures wherever
location codes (LCL) exist; only roadworks on the subordinate network without such codes are exempt. The
schema makes `alertCLinear` and `alertCPoint` optional, so neither the schema nor the profile check
notices, and the report says nothing about it.

This is a deliberate gap, in the expectation that ALERT-C becomes optional in future versions of the
profile. Until then, agree with the recipient whether they accept locations without it: the output
carries coordinates, GML linestrings and OpenLR as far as the payload has them. If a v3.7 payload of
another source has ALERT-C, the exporter writes it.

## Round trip

MDM → v3.7 → MDM → v3.7 gives the same v3.7 document twice for the content the exporter covers. A test
checks this with the full model and with the RTTI profile. Exceptions:

- What the import drops does not come back: ALERT-C locations, `roadworksLayout`, `minimumSpeedLimit`,
  comment types v3.7 does not have, `closedLanes` without a lane code.
- The import adds road names and the number of lanes to the locations of the situation summary. A point
  has no place for them in MDM; the export reports it.
- Several lane widths come back as one, the smallest, for all lanes. Coordinates come back in WGS84.

## Lane code

v3.7 has no member for the lane code (`laneStatusCoded`), and the lanes it can name do not cover the
opposite direction or narrowed lanes. The importer therefore keeps the original code in the extension
of the impact, which the RTTI profile allows:

```xml
<sit:impact>
  <sit:numberOfOperationalLanes>2</sit:numberOfOperationalLanes>
  <sit:_impactExtension>
    <laneStatusCoded xmlns="https://graphmasters.github.io/datex2-rtti-profiles/extension/mdm/1">sluuu2xoors</laneStatusCoded>
  </sit:_impactExtension>
</sit:impact>
```

In JSON it is the property `mdmLaneStatusCoded` of `sitImpactExtensionG`. The code is the first of
these that applies:

1. The code of the extension, unless it contradicts `numberOfOperationalLanes` of the record: then
   somebody changed the record after the import, and the old code would be wrong (warning).
2. A code built from the lanes of the record, for example `2xoo`, if the original number of lanes is
   known and exactly the named lanes are closed. It describes the direction of travel only (info).
3. An empty code, which means "no information" in MDM. For a lane closure, `closedLanes`,
   `lanesRestricted` and `hardShoulderStatus` then name what is closed.

## Records

| v3.7 | MDM |
|---|---|
| `ConstructionWorks`, `MaintenanceWorks` | The same class. |
| `RoadOrCarriagewayOrLaneManagement` for a closure, a restriction or a roadworks layout | The same class. MDM has the types `roadClosed`, `carriagewayClosures`, `lanesDeviated`, `newRoadworksLayout` and `other`; the other types become `other`, and `closedPermanentlyForTheWinter` becomes `roadClosed` (warning `export.type`). |
| `SpeedManagement` | The same class. |
| Everything else, such as accidents, alternative routes or hard shoulder running | Left out, listed as dropped (warning `export.scope`). |

**Derived records.** The importer makes records of their own from the lane code and the limits of an MDM
record. The exporter writes such a record back into the record it names as its cause (`managedCause`),
if both have the same place, time and status, the source can express it, and it says nothing else (info
`export.folded`). This does not depend on ids, so it also works for records of other publishers.
Otherwise the record stays on its own.

| v3.7 record | Member of the source record in MDM |
|---|---|
| `speedRestrictionInOperation` | `mainSpeedLimit` |
| `weightRestrictionInOperation` | `laneRestriction/maxVehicleWeight` for `allLanesCompleteCarriageway` |
| `heightRestrictionInOperation` | `residualHeight` |
| `laneClosures`, `roadClosed`, `contraflow`, `singleAlternateLineTraffic` | Already in the lane code. |

**Vehicles.** MDM can limit a measure to vehicles above a weight or a height, but not to a type of
vehicle or traffic. A closure above 7.5 t becomes `other` with `maxVehicleWeight`, so that it does not
read as closed for all. The profile does not say whether a weight is the actual or the permitted one,
and the importer reads it as the actual one. Another `typeOfWeight`, such as `maximumPermitted`, is
therefore lost (warning `export.limit`). A measure for some vehicles only, such as lorries, is an error
(`export.vehicles`).

**Action plan code.** MDM requires `actionPlanIdentifier`. A record without one gets the code of
[Abbildung 20](mapping-mdm.md#plain-operatoraction-abbildung-20) for its class, type and subject. If
several codes fit, the first is written and the warning `export.action-plan` lists the others; if none
fits, it is S1 (Sonstiges).

## Members

| v3.7 | MDM | Rule |
|---|---|---|
| — | `situation/@version` | v3.7 has no version for a situation: the highest version of its records (info). |
| `confidentiality` missing | `headerInformation/confidentiality` | MDM requires one. An error, unless the configuration names one: the exporter does not decide who may use the content. |
| `situationSummary` | `overallSituation` | |
| `validityStatus` `planned` | `definedByValidityTimeSpec` | v2 does not have the value (warning). |
| Recurring special days | — | An error: without them the record would apply at other times. |
| `probabilityOfOccurrence` other than `certain` | — | An error: the profile has no other value. |
| `residualLaneWidth` | `laneRestriction/minLaneWidth` for `allLanesCompleteCarriageway` | |
| `gmlLineString` | `linearExtended/gmlLineString` | `EPSG:4326`, latitude and longitude. A projected line is transformed. |
| `roadInformation` | `gmlLineString/roadInformation` | `roadNumber` and `roadDestination`. A `roadName` that no linear element has is lost (warning `export.road`). |
| `openlrLinear`, `openlrPointLocationReference` | `openlrExtendedLinear`, `openlrExtendedPoint` | |
| Areas | — | An error: the profile has points, lines and groups of them. |

A record without any position left is an error (`export.no-position`).

## Versions of the profile

What differs between versions is one entry in the table of targets (`exporter/config.go`): the profile
to check against, the name and version the document declares, and the rules. A new version, such as
one in which ALERT-C is optional, needs its schema in `schemas/v2`, its profile table, and an entry.

## Using the package

```go
e, err := exporter.New(exporter.Config{
	Profile:         exporter.ProfileMDM,
	OnError:         exporter.OnErrorDropRecord, // default: fail
	Confidentiality: datex2v2.ConfidentialityValueNoRestriction,
})
if err != nil {
	return err
}
doc, report, err := e.Export(payload)
if err != nil {
	return err // errors.Is(err, exporter.ErrFailed) when the payload has errors
}
_, err = datex2v2.EncodeXML(w, doc)
```

`on-error` has the same values as in the [importer](architecture.md#errors).
