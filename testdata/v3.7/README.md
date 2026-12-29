# DATEX II v3.7 examples

German: [README_de.md](README_de.md)

Synthetic examples made for this repository. Names, identifiers and coordinates are
made up; no publisher's data is included.

| Example | Content |
|---|---|
| `roadworks-lane-closure` | Overnight resurfacing (`MaintenanceWorks`) on recurring weekdays, one of two lanes closed, with a derived lane closure and a derived 60 km/h speed limit linked by `cause.managedCause`; GML linestring |
| `road-closure-alternative-route` | Bridge works (`ConstructionWorks`) with a road closure, a 7.5 t weight limit for lorries and a signed alternative route (`ReroutingManagement` with itinerary and destination); the Part 8 extension adds the original route, the route share per vehicle class and the routing origin as a GML polygon |
| `openlr-situation-summary` | Roadworks located by OpenLR and a GML linestring, temporary traffic lights at a point (coordinates and OpenLR), and a `situationSummary` that groups both locations |
| `safety-related-events` | Traffic and safety-related events: a collision (`Accident`) with blocked lanes, its unprotected accident area (`GeneralObstruction`) and the queue behind it (`AbnormalTraffic` with `queueLength`, linked by `cause.managedCause`); a wrong-way driver (`VehicleObstruction` `vehicleOnWrongCarriageway`); black ice (`WeatherRelatedRoadConditions`) and dense fog at a point (`PoorEnvironmentConditions`); the safety-related records carry `safetyRelatedMessage`; GML linestrings and coordinates |

Each example exists as XML and JSON with the same content. `schemas/internal/schemacheck` validates them
against the profile and the whole-model schemas; CI also runs the
[datex2-xml2json](https://github.com/datex2-tools/datex2-xml2json) validator on the JSON files
(`scripts/validate-json-xml2json.sh testdata/v3.7`).

The tests of `datex2v3` decode each example from XML and from JSON and write it back in both
formats; all four results must match the files. Numbers are therefore written the way the encoder
writes them, without trailing zeros (`3`, not `3.0`).
