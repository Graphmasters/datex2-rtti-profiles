# Mapping DATEX II v2.3 to v3.7

Deutsch: [DATEX II v2.3 auf v3.7 abbilden](mapping-v2.3_de.md)

This page describes the core rules: they apply to every v2.3 input, whatever its profile. Profile
`datex2-v2.3` (the vanilla model) runs only these rules. The rules of the MDM roadworks profile
come on top and are described in [Mapping MDM Baustellen 04-00-00](mapping-mdm.md).

## How the conversion works

Most v2.3 classes and members have a v3.7 counterpart of the same name. The importer copies these
by name, through a generic mapper. Rules handle everything else: a class that becomes another
class, a member that is renamed, moved, derived or dropped. The importer never drops content
silently:

- a member that it drops on purpose is reported (`convert.dropped-member`, as info or warning);
- a member that it neither copies nor handles is an error (`convert.unmapped-member`);
- a value without a v3.7 counterpart is an error (`convert.enum-value`).

The importer converts into the full v3.7 model first. The profile restriction then removes what the
RTTI profile does not allow, and reports it (`profile.*`). The command-line option `-full` and the
Go option `importer.WithFullModel` skip the restriction.

In the diagrams, the classes on the left are v2.3 and those on the right v3.7. A dashed arrow is a
rule, labelled with what it does.

## Publication, situations and records

```mermaid
classDiagram
  direction LR
  namespace DATEX_II_v2_3 {
    class v2Publication["SituationPublication"]
    class v2Situation["Situation"]
    class v2Record["SituationRecord"]
    class v2OperatorAction["OperatorAction"]
    class v2ManagedCause["ManagedCause"]
    class v2NonManagedCause["NonManagedCause"]
  }
  namespace DATEX_II_v3_7 {
    class v3Publication["SituationPublication"]
    class v3Situation["Situation"]
    class v3Record["SituationRecord"]
    class v3MaintenanceWorks["MaintenanceWorks"]
    class v3Cause["Cause"]
  }
  v2Publication ..> v3Publication : by name
  v2Situation ..> v3Situation : by name, version dropped
  v2Record ..> v3Record : groupOfLocations to locationReference
  v2OperatorAction ..> v3MaintenanceWorks : flag operator-action-fallback
  v2ManagedCause ..> v3Cause : managedCause reference
  v2NonManagedCause ..> v3Cause : by name
```

| v2.3 | v3.7 | Rule |
|---|---|---|
| `d2LogicalModel/exchange` | — | Not converted: a v3.7 payload has no exchange header. |
| `SituationPublication` `lang`, `publicationTime`, `publicationCreator` | the same | Copied. |
| `Situation/@version` | — | Dropped (info): a v3.7 situation has no version. |
| `headerInformation/urgency`, `areaOfInterest` | — | Dropped (info): v3.7 has neither. |
| `SituationRecord/groupOfLocations` | `locationReference` | Renamed; the location classes are mapped below. |
| `SituationRecord/management/lifeCycleManagement` | — | A record with `end` or `cancel` set to true is left out (`record.ended`). |
| plain `OperatorAction` | a record type | v3.7 has no plain operator action. Outside MDM, flag `operator-action-fallback` decides; without it the record fails (`mdm.action-plan`). |
| `Roadworks/roadworksDuration` | `roadworksDurationClassification` | Renamed. |
| `ManagedCause`, `NonManagedCause` | `Cause` | One v3.7 class. A managed cause keeps its reference to the record. |
| `Impact/originalNumberOfLanes` | `carriageway/originalNumberOfLanes` | Moved to the main carriageway of each road location. |
| `Impact/trafficConstrictionType` | — | Dropped (warning): v3.7 has no member for it. |
| record types outside the RTTI profile (for example `Accident`) | the same | Converted into the full model; the profile restriction removes them. |

## Locations

```mermaid
classDiagram
  direction LR
  namespace DATEX_II_v2_3 {
    class v2Linear["Linear"]
    class v2Point["Point"]
    class v2Area["Area"]
    class v2Group["NonOrderedLocationGroupByList"]
    class v2Spd["SupplementaryPositionalDescription"]
  }
  namespace DATEX_II_v3_7 {
    class v3Linear["LinearLocation"]
    class v3SingleRoad["SingleRoadLinearLocation"]
    class v3Point["PointLocation"]
    class v3Area["AreaLocation"]
    class v3Group["LocationGroupByList"]
    class v3Spd["SupplementaryPositionalDescription"]
  }
  v2Linear ..> v3Linear : coordinates only
  v2Linear ..> v3SingleRoad : with linearWithinLinearElement
  v2Point ..> v3Point
  v2Area ..> v3Area
  v2Group ..> v3Group
  v2Spd ..> v3Spd : carriageways and lanes
```

| v2.3 | v3.7 | Rule |
|---|---|---|
| `Linear` | `LinearLocation` | With `linearWithinLinearElement` it becomes `SingleRoadLinearLocation`; the RTTI profile keeps it as `LinearLocation` without the linear referencing. |
| `Point`, `Area` | `PointLocation`, `AreaLocation` | |
| `NonOrderedLocationGroupByList` | `LocationGroupByList` | `locationContainedInNonOrderedGroup` becomes `locationContainedInGroup`. |
| `Location/locationForDisplay` | `coordinatesForDisplay` | Renamed. |
| `PointDestination/point`, `AreaDestination/area` | `pointLocation`, `areaLocation` | Renamed. |
| `pointCoordinates` | `pointCoordinates` | Checked: latitude and longitude must be in range. Projected coordinates need flag `point-coordinates-crs` (see [Import flags](import-flags.md)). |
| `alertCLinear`, `alertCPoint`, `alertCArea` | — | Dropped (warning): ALERT-C is not converted. |
| `tpegLinearLocation`, `tpegPointLocation`, `tpegAreaLocation` | — | Dropped (warning): TPEG is not converted. |
| `openlrExtendedLinear`, `openlrExtendedPoint` | — | Dropped (warning): OpenLR is not converted yet. |
| `supplementaryPositionalDescription/locationDescriptor` | `infrastructureDescriptor` or `geographicDescriptor` | The first value that fits each v3.7 member; other values are dropped (warning). |
| `affectedCarriagewayAndLanes` | `carriageway` | One carriageway each. `lane1`…`lane9` become lane numbers, other lane values a lane usage; `allLanesCompleteCarriageway` is the carriageway without lanes. `lengthAffected` moves to the positional description; `footpath` is dropped (info). |

A record whose location has no coordinates (for example only ALERT-C or reference markers) stays in
the full model. The RTTI profile requires coordinates, so the restriction removes it and reports it.
A program that uses the Go module can turn such locations into coordinates with a location resolver
(`importer.WithLocationResolver`); the module itself ships none.

## Several inputs

The importer can combine several inputs into one publication (`importer.ImportAll`, or several
files on the command line). It converts each input on its own and then merges them:

- the publication header comes from the first input, the publication time is the latest of all;
- a different `lang` is a warning and a different `publicationCreator` an info (`merge.publication`);
- situation ids and record ids must be unique across all inputs. A repeated id is an error
  (`ids.duplicate`), unless flag `deduplicate-ids` is set: then the first situation or record wins,
  in the order of the inputs, and later ones with the same id are left out and reported.
