# DATEX-II-v3.7-Beispiele

English: [README.md](README.md)

Synthetische Beispiele, für dieses Repository erstellt. Namen, Kennungen und
Koordinaten sind erfunden; Daten eines Datengebers sind nicht enthalten.

| Beispiel | Inhalt |
|---|---|
| `roadworks-lane-closure` | Nächtliche Deckenerneuerung (`MaintenanceWorks`) an wiederkehrenden Wochentagen, einer von zwei Fahrstreifen gesperrt, mit abgeleiteter Fahrstreifensperrung und abgeleiteter Geschwindigkeitsbeschränkung auf 60 km/h, verknüpft über `cause.managedCause`; GML-Linienzug |
| `road-closure-alternative-route` | Brückenbau (`ConstructionWorks`) mit Vollsperrung, 7,5-t-Gewichtsbeschränkung für Lkw und beschilderter Alternativroute (`ReroutingManagement` mit Route und Ziel); die Erweiterung aus Teil 8 ergänzt die ursprüngliche Route, den Routenanteil je Fahrzeugklasse und das Herkunftsgebiet als GML-Polygon |
| `openlr-situation-summary` | Baustelle mit OpenLR und GML-Linienzug, Baustellenampel an einem Punkt (Koordinaten und OpenLR) und eine `situationSummary`, die beide Orte zusammenfasst |
| `safety-related-events` | Verkehrs- und sicherheitsrelevante Ereignisse: ein Zusammenstoß (`Accident`) mit blockierten Fahrstreifen, die ungesicherte Unfallstelle (`GeneralObstruction`) und der Stau dahinter (`AbnormalTraffic` mit `queueLength`, verknüpft über `cause.managedCause`); ein Falschfahrer (`VehicleObstruction` `vehicleOnWrongCarriageway`); Glatteis (`WeatherRelatedRoadConditions`) und dichter Nebel an einem Punkt (`PoorEnvironmentConditions`); die sicherheitsrelevanten Meldungen tragen `safetyRelatedMessage`; GML-Linienzüge und Koordinaten |

Jedes Beispiel gibt es als XML und als JSON mit gleichem Inhalt. `schemas/internal/schemacheck` prüft sie
gegen die Schemas des Profils und des Gesamtmodells; die CI prüft die JSON-Dateien zusätzlich mit
dem Validator von [datex2-xml2json](https://github.com/datex2-tools/datex2-xml2json)
(`scripts/validate-json-xml2json.sh testdata/v3.7`).

Die Tests von `datex2v3` lesen jedes Beispiel aus XML und aus JSON und schreiben es in beiden
Formaten zurück; alle vier Ergebnisse müssen den Dateien entsprechen. Zahlen stehen deshalb so da,
wie der Encoder sie schreibt, ohne Nullen am Ende (`3`, nicht `3.0`).
