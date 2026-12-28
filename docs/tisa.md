# TISA RTTI 5-Star Rating

Deutsch: [TISA RTTI 5-Star Rating](tisa_de.md)

The [RTTI 5-Star Rating Specification](https://tisa.org/rtti-5-star-rating-specification/) of TISA
(version 1.0, October 2025) rates the quality of the data that road operators and public authorities
deliver to service providers for real-time traffic information. It covers three use cases: speed
limits, roadworks and road closures. Each criterion is rated from one to five stars, and service
providers commit to using data that reaches three stars. This page summarises the criteria for
roadworks and road closures in our own words; the specification is the reference.

A rating belongs to a feed, not to a format. Most criteria measure how a publisher collects and
delivers its data, and no profile or converter can meet them on the publisher's behalf. This
repository makes no claim of a rating. It provides what the format side of the criteria needs:

- the profile `rtti-situation-v3.7` (DATEX II v3.7, built from the Recommended Reference Profiles
  of RTTI and of safety-related traffic information (SRTI), see [The profile](profile.md));
- the importer, which converts DATEX II v2 feeds into that profile and keeps the details the
  criteria ask for, such as lanes, vehicle limits and polylines.

## Criteria the profile and the importer address

| Criterion | What the rating looks for | In this repository |
|---|---|---|
| Data format | DATEX II; for the top rating v3 that complies with the reference profile of the data category | The profile is DATEX II v3.7 and keeps every element of the RTTI and SRTI reference profiles it starts from, and the mandatory members of the RTTI reference profiles for roadworks and closures. The output of the converter validates against the profile's XML Schema and JSON Schema. |
| Use of the specification | The reference profiles used consistently, not as loose guidance | The importer converts by the rules of the official v2 to v3 conversion guide and the national profiles, with a few [differences](mapping-v2.md#differences-from-the-conversion-guide), and reports what it cannot carry over (see [Mapping v2 to v3.7](mapping-v2.md)). Input that cannot be read safely by the standard, such as projected coordinates without a confirmed system, fails unless a [flag](import-flags.md) names the deviation. |
| Location referencing | Coordinates at the lower levels, OpenLR at the top | Points by coordinates, OpenLR lines and points. v2 OpenLR is converted, with a check of the bearings (see [OpenLR](mapping-v2.md#openlr)). |
| Linear referencing | Polylines | GML linestrings in WGS84. UTM coordinates are transformed, and a line is drawn through the points of linear elements (see [Line through the points](mapping-v2.md#line-through-the-points)). The profile restriction removes a record without a location method of the profile and reports it. |
| Direction | The direction of travel affected, from three stars on | A line runs in the direction of the event; a line given against it is reversed. A v2 "both directions" is reported, since a v3.7 line has one direction. |
| Event message ID | The same identifier for the same event across updates | Situation and record identifiers and record versions are copied. Records the importer derives get stable identifiers of the form `<source id>_<type>`. |
| Validity | Start and end times; for three stars and more, schedules such as nightly works | `Validity` with overall period, valid and exception periods, recurring times of day and days of the week. |
| Road type (roadworks) | From generic roadworks up to which lane is closed, narrowed lanes and lane-level speed limits | MDM lane codes become the number of restricted and operational lanes, the closed lanes by number and a closed hard shoulder (see [Lane code](mapping-mdm.md#lane-code-lanestatuscoded)). Closed lanes become a `laneClosures` record (`roadClosed` when no lane stays open) unless the feed has one already; alternate one-lane traffic and contraflow become records of their own, and a temporary speed limit a `SpeedManagement` record (see [Derived records](mapping-mdm.md#derived-records)). |
| Vehicle classification | The vehicle classes a roadworks message applies to; for closures, closures that apply to certain vehicles only, such as heavy goods vehicles | `forVehiclesWithCharacteristicsOf` with vehicle type, gross weight, height, width, length and axle weight, as the source gives them. MDM weight and height limits become restriction records. StrategicRouting route shares are kept per set of vehicles. |
| Cause | For closures, the reason for the closure | The cause of a record is kept; a derived record points to its source through `managedCause`. The extended cause types of StrategicRouting are mapped (see [Causes](mapping-strategic-routing.md#causes)). |

The profile has a member for each part of a well-defined roadworks message that the specification
lists in an annex: OpenLR or polylines, start and end times, the impact, the lanes affected, a
reduced width (`residualLaneWidth`, `residualRoadWidth`), contraflow, alternate traffic under a
temporary traffic light (`singleAlternateLineTraffic`), speed limits and the direction. The
importer fills them as far as the source has them; v2 has the residual width of the road, not
of a single lane.

## Criteria that stay with the publisher

These criteria measure the publisher's data and delivery. The importer passes on what the feed
contains and adds nothing:

- update cycle and timeliness: how often the feed changes, and how soon an event appears in it;
- pre-announcement of planned works and closures;
- accuracy, correctness and completeness of the events per road class;
- removal of outdated messages from the feed;
- availability of short-term events;
- secure access to the feed over HTTPS.

The import report shows what a feed lacks for the profile: dropped content, locations without a
location method of the profile, and values the importer had to change. It helps a publisher find
gaps; it is not an assessment under the specification.
