# Profil `rtti-situation-v3.7`

English: [README.md](README.md)

Ein DATEX-II-v3.7-Profil für SituationPublication mit **Baustellen (auch Fahrstreifensperrungen),
Straßensperrungen und empfohlenen Alternativrouten**, erzeugt mit dem
[DATEX II Webtool](https://webtool.datex2.eu/wizard). Es ist frei von Lizenzbeschränkungen.

## Entstehung

1. **RRP-Auswahl** (`selection-rrp.sel`): Wizard-Schritt 1 „V3.7 DATEX II“, Schritt 3 die RTTI
   Recommended Reference Profiles (Delegierte Verordnung (EU) 2015/962, Situation) *Roadworks*,
   *Lane closures*, *Road closures*, *Bridge closures* und *Temporary traffic management
   measures*, Schritt 4 die Ortsprofile *GML LineString*, *OpenLR Linear*, *Point by
   coordinates*, *OpenLR Point* und *GML multipolygon*.
2. **Breite Auswahl** (`selection-broad.sel`): die RRP-Auswahl plus die Klassen und Felder aus
   [`keep.txt`](keep.txt), angehakt in Wizard-Schritt 5. Wer eine Relation anhakt, bekommt alle
   Unterklassen ihres Ziels mit allen Feldern dazu; diese Auswahl ist deshalb viel zu groß
   (310 Klassen).
3. **Eingrenzen** (`selection.sel`): [`internal/tools/sel`](../../internal/tools/sel) behält jedes
   Element der RRP-Auswahl, fügt nur hinzu, was `keep.txt` nennt, und schaltet alles andere ab. Es
   prüft außerdem, dass Pflichtfelder, Ziele von Relationen und Oberklassen ausgewählt bleiben.
4. **Schemas**: `selection.sel` ins Webtool hochgeladen, XML Schema und JSON Schema mit
   Definitionen erzeugt (`xsd/`, `json/`). `elements.txt` listet die ausgewählten Klassen und Felder.

Neu erzeugen:

```bash
go run ./internal/tools/sel -base profile/rtti-situation-v3.7/selection-rrp.sel \
  -in profile/rtti-situation-v3.7/selection-broad.sel -keep profile/rtti-situation-v3.7/keep.txt \
  -out profile/rtti-situation-v3.7/selection.sel
scripts/webtool.sh generate profile/rtti-situation-v3.7/selection.sel profile/rtti-situation-v3.7
```

Der zweite Befehl erzeugt die eingecheckten Schemas Byte für Byte neu (geprüft am 09.12.2026).

## Inhalt

84 Klassen in den Namespaces `com`, `loc`, `sit` und `rer`:

| Bereich | Klassen und Felder |
|---|---|
| Meldungen | `ConstructionWorks`, `MaintenanceWorks`, `RoadOrCarriagewayOrLaneManagement`, `SpeedManagement`, `ReroutingManagement`, `GeneralNetworkManagement` |
| Baustellendetails | `actionPlanIdentifier`, `operatorActionStatus`, `urgentRoadworks`, `roadworksDurationClassification`, `roadworksScale`, `underTraffic`, `subjects` |
| Auswirkung je Fahrstreifen | `Impact`: `numberOfLanesRestricted`, `numberOfOperationalLanes`, `residualLaneWidth`, `residualRoadWidth`, `capacityRemaining`; `Carriageway`: `originalNumberOfLanes`, `lane` (`laneNumber`, `laneUsage`) |
| Fahrzeugbeschränkungen | `forVehiclesWithCharacteristicsOf`: `vehicleType`, `loadType`, Gesamtgewicht, Höhe, Breite, Länge, höchste Achslast, Achsanzahl |
| Alternativrouten | `ReroutingManagement` (Routen in `alternativeRoute`, `destination`, beschilderte Umleitung) und die Erweiterung `ReroutingManagementEnhanced` aus Teil 8 (ursprüngliche und alternative Routen, Aufteilung nach Fahrzeugbedingung, Herkunfts-, Durchgangs- und Zielgebiet) |
| Verknüpfung von Meldungen | `cause.managedCause` (eine abgeleitete Meldung verweist auf die auslösende Meldung), `situationSummary` |
| Ortsangaben | `LinearLocation` mit `gmlLineString` oder `openlrLinear`; `PointLocation` mit `pointByCoordinates` oder OpenLR-Punkt; `AreaLocation` mit `gmlMultiPolygon` (für Routing-Gebiete); `ItineraryByIndexedLocations`, `LocationGroupByList`, `SupplementaryPositionalDescription` (`lengthAffected`, `carriageway`, `roadInformation`) |
| Zeit | `Validity` mit Gesamtzeitraum, Gültigkeits- und Ausnahmezeiträumen, wiederkehrenden Tageszeiten und Wochentagen |

Einige RRP-Elemente, die Baustellendaten selten brauchen (etwa `Fault`, `Emissions`), bleiben im
Profil, weil das Eingrenzen nie RRP-Inhalte entfernt.

## JSON-Form

Ein DATEX-II-v3-JSON-Schema verpackt eine Eigenschaft in `{"<Präfix><Klasse>": {…}}`, wenn ihr Typ
im Schema-Satz Unterklassen hat. Für jede Eigenschaft dieses Profils sind die Schlüssel dieselben
wie im breiten DATEX-II-v3.7-JSON-Schema; ein JSON-Dokument ist also gegen beide gültig. Nur die
Typnamen der Erweiterungsplätze unterscheiden sich (`ExtensionTypeG` hier, eigene Typen dort), bei
gleichen Schlüsseln.
