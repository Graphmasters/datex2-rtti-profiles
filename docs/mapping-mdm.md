# Mapping MDM Baustellen 04-00-00

Deutsch: [MDM Baustellen 04-00-00 abbilden](mapping-mdm_de.md)

Profile `mdm-baustellen-04-00-00` is the German roadworks profile "MDM Datenmodell für Baustellen",
version 04-00-00, published on the [Mobilithek](https://mobilithek.info). Its feeds are DATEX II
v2 with typed extensions. The importer applies the [core rules](mapping-v2.md) and, on top, the
rules on this page. These rules are behaviour of the profile, not flags: every MDM feed gets them.
The importer never guesses the profile from the content; the feed configuration names it.

Before the conversion, the importer checks the input against the profile: members and classes the
profile does not allow, and values outside its enumerations, are warnings (`input.*`).

## Overview

```mermaid
classDiagram
  direction LR
  namespace MDM_v2_3 {
    class mOperatorAction["OperatorAction"]
    class mImpactExtended["ImpactExtended"]
    class mOperatorActionExtended["OperatorActionExtended"]
    class mGml["GmlLineString"]
    class mRoadInformation["RoadInformation"]
    class mSituationExtended["SituationExtended"]
    class mCommentExtended["CommentExtended"]
  }
  namespace DATEX_II_v3_7 {
    class vRecord["MaintenanceWorks / ConstructionWorks / RoadOrCarriagewayOrLaneManagement"]
    class vLaneManagement["RoadOrCarriagewayOrLaneManagement"]
    class vSpeed["SpeedManagement"]
    class vCarriageway["Carriageway"]
    class vGml["GmlLineString"]
    class vRoadInformation["RoadInformation"]
    class vSummary["Situation.situationSummary"]
    class vComment["Comment"]
  }
  mOperatorAction ..> vRecord : Abbildung 20
  mImpactExtended ..> vCarriageway : laneStatusCoded
  mImpactExtended ..> vLaneManagement : derived, managedCause
  mOperatorActionExtended ..> vSpeed : derived, managedCause
  mGml ..> vGml : UTM 32N to WGS84
  mRoadInformation ..> vRoadInformation : supplementaryPositionalDescription
  mSituationExtended ..> vSummary : overallSituation
  mCommentExtended ..> vComment : commentType2
```

## Plain OperatorAction (Abbildung 20)

MDM feeds often send a record as a plain `OperatorAction`, typed only by its
`actionPlanIdentifier`. v3.7 has no plain operator action, so the importer takes the record type
from Abbildung 20 of the MDM document ("Mapping von verschiedenen Baustellen auf DATEX II"). The
code also gives the value of the type member (`constructionWorkType`, `roadMaintenanceType` or
`roadOrCarriagewayOrLaneManagementType`) and, for some codes, the subject of the works. A
`RoadOrCarriagewayOrLaneManagement` gets `complianceOption` `mandatory` if it has none.

A record that is already typed (for example `ConstructionWorks`) keeps its type. A plain operator
action without a code, or with a code that is not in the table, is an error (`mdm.action-plan`),
unless flag `operator-action-fallback` is `maintenance-works`: then it becomes `MaintenanceWorks`
with `roadMaintenanceType` `roadworks`.

| Code | Measure (MDM) | v3.7 record | Type value | Also |
|---|---|---|---|---|
| A1 | Straßenneubau | `ConstructionWorks` | `constructionWork` |  |
| A2 | Straßenausbau | `ConstructionWorks` | `roadWideningWork` |  |
| A3 | Straßenumbau | `ConstructionWorks` | `roadImprovementOrUpgrading` |  |
| A4 | Unterhaltungsarbeiten | `MaintenanceWorks` | `maintenanceWork` |  |
| F1 | Instandsetzung auf/an der Deckschicht | `MaintenanceWorks` | `repairWork` | subject `road` |
| F2 | Erneuerung an der Decke | `MaintenanceWorks` | `resurfacingWork` |  |
| F3 | Erneuerung an der Tragschicht / Oberbau | `MaintenanceWorks` | `resurfacingWork` |  |
| F4 | Erneuerung der Fahrbahn | `MaintenanceWorks` | `resurfacingWork` |  |
| F5 | Fahrbahninstandsetzung | `MaintenanceWorks` | `repairWork` | subject `road` |
| F6 | Fahrbahninstandhaltung | `MaintenanceWorks` | `maintenanceWork` | subject `road` |
| V1 | Verbreiterung der Fahrbahn | `ConstructionWorks` | `roadWideningWork` |  |
| V2 | Anbau von Fahrstreifen | `ConstructionWorks` | `roadWideningWork` |  |
| V3 | Anbau von Seitenstreifen | `ConstructionWorks` | `roadWideningWork` |  |
| AS1 | Neubau einer Anschlussstelle | `ConstructionWorks` | `constructionWork` | subject `junction` |
| AS2 | Sperrung einer Anschlussstelle | `RoadOrCarriagewayOrLaneManagement` | `carriagewayClosures` | (subject `junction` dropped) |
| AS3 | Umbau einer Anschlussstelle | `ConstructionWorks` | `roadImprovementOrUpgrading` | subject `junction` |
| SP1 | Sperrung Richtungsfahrbahn | `RoadOrCarriagewayOrLaneManagement` | `roadClosed` |  |
| SP2 | Sperrung im Knotenpunkt | `RoadOrCarriagewayOrLaneManagement` | `carriagewayClosures` | (subject `interchange` dropped) |
| B1 | Brückenneubau | `ConstructionWorks` | `constructionWork` | subject `bridge` |
| B2 | Brückenumbau | `ConstructionWorks` | `constructionWork` | subject `bridge` |
| B3 | Brückeninstandsetzung | `MaintenanceWorks` | `repairWork` | subject `bridge` |
| B4 | Brückenwartung | `MaintenanceWorks` | `maintenanceWork` | subject `bridge` |
| B6 | Tunnelneubau | `ConstructionWorks` | `constructionWork` | subject `tunnel` |
| B7 | Tunnelnachrüstung | `MaintenanceWorks` | `repairWork` | subject `tunnel` |
| B8 | Tunnelinstandsetzung | `MaintenanceWorks` | `repairWork` | subject `tunnel` |
| B9 | Tunnelwartung | `MaintenanceWorks` | `maintenanceWork` | subject `tunnel` |
| B10 | Bauwerksarbeiten | `ConstructionWorks` | `constructionWork` |  |
| VF1 | Auf-/Abbau Verkehrsführung | `RoadOrCarriagewayOrLaneManagement` | `newRoadworksLayout` |  |
| VF2 | Änderung Verkehrsführung | `RoadOrCarriagewayOrLaneManagement` | `lanesDeviated` |  |
| VF3 | Baustelleneinrichtung | `RoadOrCarriagewayOrLaneManagement` | `newRoadworksLayout` |  |
| VF4 | Absicherung Baustellenzufahrt | `MaintenanceWorks` | `roadsideWork` |  |
| G1 | Beseitigung Unfallfolgen | `MaintenanceWorks` | `clearanceWork` |  |
| G2 | Akute Verkehrsgefährdung | `MaintenanceWorks` | `roadworks` | `urgentRoadworks` true |
| AA1 | Arbeiten an Parkplätzen/Rastanlagen | `MaintenanceWorks` | `roadsideWork` |  |
| AA2 | Tiefbau-/Fundamentarbeiten neben der Fahrbahn | `MaintenanceWorks` | `installationWork` | subject `buriedServices` |
| AA3 | Leitungsarbeiten | `MaintenanceWorks` | `installationWork` | subject `buriedCables` |
| AA4 | Arbeiten an Geh-/Radwegen | `MaintenanceWorks` | `roadsideWork` |  |
| AA5 | Arbeiten an Maut- oder Verkehrszeichenbrücken | `MaintenanceWorks` | `overheadWorks` | subject `gantry` |
| AA6 | Gerüstarbeiten | `MaintenanceWorks` | `overheadWorks` | subject `gantry` |
| AA7 | Arbeiten an Schutzeinrichtungen | `MaintenanceWorks` | `installationWork` | subject `crashBarrier` |
| AA8 | Schallschutzarbeiten | `MaintenanceWorks` | `installationWork` | subject `noiseProtection` |
| AA9 | Bauarbeiten durch DB-AG | `ConstructionWorks` | `constructionWork` |  |
| P1 | Entwässerungsarbeiten | `MaintenanceWorks` | `installationWork` | subject `roadsideDrains` |
| P2 | Grünpflege | `MaintenanceWorks` | `treeAndVegetationCuttingWork` |  |
| P3 | Markierungsarbeiten | `MaintenanceWorks` | `roadMarkingWork` |  |
| P4 | Reinigungsarbeiten | `MaintenanceWorks` | `sweepingOfRoad` |  |
| P5 | Beschilderungsarbeiten | `MaintenanceWorks` | `installationWork` | subject `roadSigns` |
| U1 | Vermessungsarbeiten | `MaintenanceWorks` | `roadsideWork` |  |
| U2 | Bodenuntersuchungen | `MaintenanceWorks` | `roadsideWork` |  |
| S1 | Sonstiges | `MaintenanceWorks` | `other` |  |

## Lane code (laneStatusCoded)

`impactExtended/laneStatusCoded` describes the cross-section of the road during the works as a
string, left to right in the direction of travel (MDM document, section 5.4, Abbildung 25):

| Symbol | Meaning |
|---|---|
| `o` | open lane of the direction of travel |
| `e` | narrowed lane of the direction of travel |
| `u` | open lane of the opposite direction |
| `i` | narrowed lane of the opposite direction |
| `w` | lane used alternately in both directions |
| `x` | closed lane, or closed hard shoulder |
| `s` | hard shoulder in its normal use |
| `r` | hard shoulder line, direction of travel |
| `l` | hard shoulder line, opposite direction |
| `1` | temporary separation from the opposite direction (single carriageway) |
| `2` | central reserve of a dual carriageway, at its original position |

The direction of travel lies to the right of the central reserve `2` or, without one, of the
separation `1`. Lanes of the direction of travel are counted from the verge: lane 1 is next to the
hard shoulder, as v3.7 defines `laneNumber`. The hard shoulder itself is not a numbered lane and is not
counted as a driving lane (RTTI reference profile,
[number of lanes](https://docs.datex2.eu/v3.7/recommended-profiles/rrp/rtti/rtti-670/1-i-a3-number-of-lanes/)). A closed hard shoulder is therefore a `lane` with `laneUsage`
`hardShoulder` and no `laneNumber`. Examples from the MDM document:

| Code | Meaning | v3.7 |
|---|---|---|
| `sluuu2xoors` | three lanes, the left one closed | 3 original lanes, 2 operational, 1 restricted; lane 3 closed |
| `uluuo1ooxrx` | one lane moved onto the opposite carriageway, right lane and hard shoulder closed | 3 original lanes, 3 operational, 1 restricted; lane 1 and the hard shoulder closed; contraflow |
| `wx` | one lane used alternately, one closed | 2 original lanes, 1 operational; lane 1 closed; single alternate line traffic |

The importer writes:

- `impact/numberOfLanesRestricted` (closed lanes) and `impact/numberOfOperationalLanes` (drivable
  lanes of the direction of travel, on either carriageway, including a drivable hard shoulder);
- on the main carriageway of each road location: `originalNumberOfLanes`, one `lane` with
  `laneNumber` per closed lane, and a `lane` with `laneUsage` `hardShoulder` if the hard shoulder is
  closed.

v3.7 has no member for the raw string. The importer keeps it in the extension
`impact/_impactExtension`, so that the [export](export-mdm.md#lane-code) can write it back unchanged
(info `lanes.decoded`). When a code is given, `lanesRestricted`, `closedLanes` and
`hardShoulderStatus` are dropped (info): the code describes the lanes completely.
An empty code means "no information"; the MDM document allows it when nothing is known. A symbol the
MDM document does not define is an error (`lanes.unknown-symbol`), as is a code that cannot be read
(`lanes.invalid`).

With an empty code, or one that cannot be read, the importer converts what the other members say:

| MDM | v3.7 |
|---|---|
| `lanesRestricted` `false` | `impact/numberOfLanesRestricted` 0 |
| `lanesRestricted` `true` | Dropped (warning): which lanes are restricted is unknown. |
| `closedLanes` | Dropped (warning): without the code their numbering is unknown. |
| `hardShoulderStatus` `closed` | A `lane` with `laneUsage` `hardShoulder` on the main carriageway of each road location, as with a code. Dropped (warning) when other lanes are closed too: the hard shoulder alone would say that only it is closed. |
| `hardShoulderStatus` `availableForDriving`, `availableForStopping` | Dropped (info): v3.7 names the hard shoulder as a lane only when it is closed. |

`laneRestriction/minLaneWidth` becomes `impact/residualLaneWidth`, the width of the lanes after the
narrowing. v3.7 has one width per record, so with several widths the importer takes the smallest
(info).

## Derived records

Some MDM content is a measure of its own in v3.7. The importer derives a record from the source
record for each of them. A derived record:

- has the id `<source id>_<type>`, for example `1001_speedRestrictionInOperation`, and the version
  of the source;
- points to the source through `cause/managedCause`;
- takes the times, the probability, the source, the validity and the operator action status of the
  source, and its location; only a lane closure keeps the lanes that have a number, the others leave
  the lanes out;
- follows directly after its source record in the situation.

| MDM content | Derived v3.7 record | Condition |
|---|---|---|
| `x` on a lane of the direction of travel, and a lane of that direction drivable | `RoadOrCarriagewayOrLaneManagement` `laneClosures`, with the closed lanes | unless the source record is a closure, or a closure record of the situation names it as its cause |
| `x` on lanes of the direction of travel, and no lane of that direction drivable on either carriageway | `RoadOrCarriagewayOrLaneManagement` `roadClosed` | as for `laneClosures` |
| `w` in the lane code | `RoadOrCarriagewayOrLaneManagement` `singleAlternateLineTraffic` | unless the source record has that type already |
| `o` or `e` left of the separator (a lane of the direction of travel on the opposite carriageway) | `RoadOrCarriagewayOrLaneManagement` `contraflow` | unless the source record has that type already |
| `laneRestriction` with `lane` `allLanesCompleteCarriageway` and `maxVehicleWeight` | `RoadOrCarriagewayOrLaneManagement` `weightRestrictionInOperation`, gross weight greater than the limit | a drivable lane; a weight above 100 t or not above 0 is a warning and derives nothing |
| `residualHeight` | `RoadOrCarriagewayOrLaneManagement` `heightRestrictionInOperation`, vehicle height greater than the limit | a drivable lane |
| `mainSpeedLimit` above 0 | `SpeedManagement` `speedRestrictionInOperation` with `temporarySpeedLimit` | a drivable lane; MDM closures write `0.0` |

The RTTI reference profile publishes lane and road closures as `RoadOrCarriagewayOrLaneManagement`
records; in MDM they are often only in the lane code of a works record. A closure record is a
`RoadOrCarriagewayOrLaneManagement` with the type `roadClosed`, `carriagewayClosures` or
`laneClosures`. MDM feeds usually publish a `roadClosed` record with the works record as its
`managedCause` when no lane stays open, so a derived `roadClosed` is rare; closures of single lanes
usually have no record of their own. A closed hard shoulder stays on the source record and alone
derives no record.

When the travel direction keeps a lane on the opposite carriageway (contraflow) or in alternate
one-lane traffic, the road stays open in that direction, so the closure is `laneClosures`, not
`roadClosed`, next to the derived `contraflow` or `singleAlternateLineTraffic` record.

The vehicle characteristics of a derived limit carry `vehicleType` `anyVehicle`, because the RTTI
profile requires a vehicle type. A weight limit on a single lane is not derived (info).
`minimumSpeedLimit` is dropped (info). The MDM document defines it as the lowest speed limit in the
roadworks zone; other segments of the zone may have a higher limit, and the document does not say
where the lowest one applies. v3.7 has no member for such a value. A record is drivable if its lane
code has at least one drivable lane, or if it has no lane code.

## Coordinates

MDM feeds often give coordinates in UTM zone 32N on ETRS89 (EPSG:25832). v3.7 uses latitude and
longitude. The importer transforms them, rounded to 7 decimals (about 1 cm):

- **GML linestrings** (`linearExtension/linearExtended/gmlLineString`): an `srsName` with a
  geographic system is used as it is. A projected `srsName` must be confirmed by flag `source-crs`
  naming the same system; otherwise the record fails (`coords.crs`). Without an `srsName`, the
  system of flag `source-crs` applies, and without the flag WGS84.
- **Point coordinates** (`pointCoordinates`): some feeds put the northing into `latitude` and the
  easting into `longitude`. Flag `point-coordinates-crs` says so and names the system. Without the
  flag, values outside the range of latitude and longitude are an error (`coords.invalid`); with
  it, values that look geographic are.
- Coordinates whose latitude looks like a longitude and the other way round are an error
  (`coords.axis-order`), in points and in `posList`.
- A vertex of a line that equals the vertex before it is dropped (info `coords.repeated-vertex`,
  one per line with the count). Rounding makes vertices less than about 1 cm apart equal, so a feed
  whose lines hold such near-duplicates loses them here; a repeated vertex adds nothing to the line,
  and the TISA RTTI 5-Star Rating counts it as a polyline defect. A line left with fewer than two
  different points is an error (`coords.invalid`).

See [Import flags](import-flags.md) for the values.

## Road information, comments, roadworks

| MDM | v3.7 | Rule |
|---|---|---|
| `gmlLineString/roadInformation` | `supplementaryPositionalDescription/roadInformation` | `roadName`, `roadNumber`; `roadDirection` becomes `roadDestination`. |
| `roadInformation/directionRelativeOnLinearSection` | — | `opposite`: the line is reversed, so that it runs in the direction of the event. `both` is dropped (info): a v3.7 line has one direction. |
| `commentExtended/commentType2` | `Comment/commentType` | If v3.7 has the value (for example `roadworksName`); otherwise dropped (info). |
| `roadworksExtended/roadworksIdentifier` | `Roadworks/roadworksIdentifier` | Copied. |
| `roadworksExtended/roadworksLayout` | — | The RSA plan; dropped (warning). |

## Overall situation

An MDM situation can carry an overall situation
(`situationExtension/situationExtended/overallSituation`): one record that describes the whole
roadworks, next to the records of its phases. It becomes the v3.7 `situationSummary` of the
situation. If it has no coordinates of its own, the importer builds its location from the locations
of the situation's records (not the derived ones, and not alternative routes), without lanes, and
adds the road name and number. Records in the same place count once: locations that differ only in
their supplementary positional description (carriageway, lanes, road information) are one place. If
no record has coordinates either, that is a warning (`mdm.overall-situation`).
