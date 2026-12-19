# Mapping MDM Verkehrsmeldungen 01-00-00

Deutsch: [MDM Verkehrsmeldungen 01-00-00 abbilden](mapping-traffic-messages_de.md)

Profile `mdm-verkehrsmeldungen-01-00-00` is the German traffic messages profile "MDM Datenmodell
Verkehrsmeldungen", version 01-00-00, published on the [Mobilithek](https://mobilithek.info). Its
schema is `MDM-Profile_TrafficMessages.xsd`, based on DATEX II v2.1. Its feeds are DATEX II v2
with typed extensions: ISO 19148 linear referencing, an older shape of OpenLR and a TMC event. The
importer applies the
[core rules](mapping-v2.3.md) and, on top, the rules on this page. They are behaviour of the
profile, not flags. The importer never guesses the profile from the content; the feed
configuration names it.

Before the conversion, the importer checks the input against the profile: members and classes the
profile does not allow, and values outside its enumerations, are warnings (`input.*`). A document
of this profile may declare it on its root element with `extensionName="MDM_Verkehrsmeldungen"`
and `extensionVersion="01-00-00"`; a different declaration is a warning (`import.config`).

## Overview

```mermaid
classDiagram
  direction LR
  namespace Verkehrsmeldungen_v2_3 {
    class tOperatorAction["OperatorAction (empty)"]
    class tExtendedLinear["ExtendedLinear"]
    class tExtendedPoint["ExtendedPoint"]
    class tOpenlrLinear["OpenlrExtendedLinear"]
    class tOpenlrPoint["OpenlrExtendedPoint"]
  }
  namespace DATEX_II_v3_7 {
    class vGeneric["GenericSituationRecord"]
    class vSingleRoad["SingleRoadLinearLocation"]
    class vPoint["PointLocation"]
    class vOpenlrLinear["OpenlrLinear"]
    class vOpenlrPoint["OpenlrPointLocationReference"]
  }
  tOperatorAction ..> vGeneric : other message
  tExtendedLinear ..> vSingleRoad : linearWithinLinearElement
  tExtendedPoint ..> vPoint : pointAlongLinearElement
  tOpenlrLinear ..> vOpenlrLinear : first direction
  tOpenlrPoint ..> vOpenlrPoint
```

The TMC event of a situation has no counterpart in v3.7 (see [TMC event](#tmc-event)).

## Message types

The profile defines six message types and "other" (Sonstiges), each with exactly one type value. All
of them convert into the full v3.7 model. The RTTI profile keeps all types but public events
(Veranstaltung) and the "other" message that is not about traffic; the restriction removes those
two and reports them (`profile.dropped-record`).

| Message type (profile) | v2.3 record and type value | v3.7 record | RTTI profile |
|---|---|---|---|
| Stau (queue) | `AbnormalTraffic`, `abnormalTrafficType` (for example `stationaryTraffic`) | `AbnormalTraffic` | kept |
| Unfall (accident) | `Accident`, `accidentType` `accident` | `Accident` | kept |
| Schlechte Fahrbedingungen (poor driving conditions) | `Conditions`, `drivingConditionType` `hazardous` | `Conditions` | kept |
| Veranstaltung (public event) | `PublicEvent`, `publicEventType` `majorEvent` | `PublicEvent` | removed |
| Sperrung (closure) | `RoadOrCarriagewayOrLaneManagement`, `roadClosed`, `complianceOption` `mandatory` | `RoadOrCarriagewayOrLaneManagement` | kept |
| Baustelle (roadworks) | `ConstructionWorks`, `constructionWorkType` `constructionWork` | `ConstructionWorks` | kept |
| Sonstiges (other), about traffic | `AbnormalTraffic`, `abnormalTrafficType` `other` | `AbnormalTraffic` | kept |
| Sonstiges (other), anything else | an empty plain `OperatorAction` | `GenericSituationRecord`, `genericSituationRecordName` `other` | removed |

A plain `OperatorAction` is abstract in v3.7. Under the MDM roadworks profile its action plan code
gives the record type; elsewhere, flag `operator-action-fallback` decides. This profile defines the
empty plain `OperatorAction` as an "other" message, so it becomes a `GenericSituationRecord` named
`other` (info `operator-action.other`); the flag does not apply.

## Locations

```mermaid
classDiagram
  direction LR
  namespace Verkehrsmeldungen_v2_3 {
    class tLinear["Linear"]
    class tAddLinear["AdditonalLinearWithinLinearElement"]
    class tPoint["Point"]
    class tAddPoint["AdditonalPointAlongLinearElement"]
    class tLineRef["OpenlrLineLocationReference"]
  }
  namespace DATEX_II_v3_7 {
    class vSingleRoad["SingleRoadLinearLocation"]
    class vLinearWithin["LinearWithinLinearElement"]
    class vPoint["PointLocation"]
    class vPointAlong["PointAlongLinearElement"]
    class vFirst["OpenlrLinear.firstDirection"]
  }
  tLinear ..> vSingleRoad : with linear referencing
  tAddLinear ..> vLinearWithin : one each
  tPoint ..> vPoint
  tAddPoint ..> vPointAlong : one each
  tLineRef ..> vFirst
```

| v2.3 (profile) | v3.7 | Rule |
|---|---|---|
| `Linear/linearExtension/extendedLinear/additonalLinearWithinLinearElement` | `SingleRoadLinearLocation/linearWithinLinearElement` | One v3.7 `linearWithinLinearElement` for each, after the one of `Linear/linearWithinLinearElement` if there is one. A `Linear` with such linear referencing becomes a `SingleRoadLinearLocation`. |
| `Point/pointExtension/extendedPoint/additonalPointAlongLinearElement` | `PointLocation/pointAlongLinearElement` | One v3.7 `pointAlongLinearElement` for each, after the one of `Point/pointAlongLinearElement` if there is one. |
| `methodName` | — | Dropped (info): v3.7 names no method; the class of the linear element (for example `LinearElementByPoints`) says how it is given. |
| `methodReference` | — | Dropped (warning): v3.7 has no member for it. |
| `linearExtension/openlrExtendedLinear/openlrLineLocationReference` | `LinearLocation/openlrLinear/firstDirection` | The older OpenLR shape; see [OpenLR](mapping-v2.3.md#openlr). |
| `pointExtension/openlrExtendedPoint` | `PointLocation/openlrPointLocationReference` | See [OpenLR](mapping-v2.3.md#openlr). |

When the linear elements are given by points with coordinates, the importer draws the GML line of
the location through them (see [Line through the points](mapping-v2.3.md#line-through-the-points)).
The RTTI profile does not include linear referencing. It keeps a `SingleRoadLinearLocation` with
OpenLR or a GML line as a `LinearLocation` with the same line (`profile.class-demoted`) and removes
the `pointAlongLinearElement` of a point. A record located only by linear referencing without
coordinates has no location method of the profile; the restriction removes it. For a record that
keeps a location of the profile, the road names and numbers of the linear elements stay: the
importer also writes them into the road information of the location
(`supplementaryPositionalDescription/roadInformation`, see [Locations](mapping-v2.3.md#locations)).

An `Area` may be described by polygons (`areaExtension/areaExtended/polygonArea`); they become a
GML multipolygon (see [Polygons](mapping-v2.3.md#polygons)).

## TMC event

`situationExtension/situationExtended/tmcEvent` carries the ALERT-C event codes of the whole
situation. The profile treats them as additional information: the records must model the same
event in DATEX II. v3.7 has no member for TMC codes, so the importer drops the event and reports
it as info.

## Known issue: spelling in the schema

The schema of the profile, and the data model document published with it, spell two element and
class names without the second "i": `additonalLinearWithinLinearElement` and
`additonalPointAlongLinearElement`, with the classes `AdditonalLinearWithinLinearElement` and
`AdditonalPointAlongLinearElement`. This is a known issue of profile version 01-00-00. Feeds follow
the schema, so the importer, the Go package `datex2v2` and these pages use the schema's spelling.
A document that spells `additionalLinearWithinLinearElement` is outside the profile: the decoder
reports the element as unknown (error `decode.unknown-element`).
