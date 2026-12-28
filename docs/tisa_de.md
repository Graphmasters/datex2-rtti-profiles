# TISA RTTI 5-Star Rating

English: [TISA RTTI 5-Star Rating](tisa.md)

Die [RTTI 5-Star Rating Specification](https://tisa.org/rtti-5-star-rating-specification/) von TISA
(Version 1.0, Oktober 2025) bewertet die Qualität der Daten, die Straßenbetreiber und Behörden an
Diensteanbieter für Echtzeit-Verkehrsinformationen liefern. Sie deckt drei Anwendungsfälle ab:
Geschwindigkeitsbeschränkungen, Baustellen und Straßensperrungen. Jedes Kriterium wird mit einem
bis fünf Sternen bewertet, und Diensteanbieter verpflichten sich, Daten ab drei Sternen zu nutzen.
Diese Seite fasst die Kriterien für Baustellen und Straßensperrungen mit eigenen Worten zusammen;
maßgeblich ist die Spezifikation.

Eine Bewertung gehört zu einem Feed, nicht zu einem Format. Die meisten Kriterien messen, wie ein
Herausgeber seine Daten erhebt und liefert, und kein Profil und kein Konverter kann sie für ihn
erfüllen. Dieses Repository beansprucht keine Bewertung. Es liefert, was die Formatseite der
Kriterien braucht:

- das Profil `rtti-situation-v3.7` (DATEX II v3.7, erstellt aus den Recommended Reference Profiles
  von RTTI und von sicherheitsrelevanten Verkehrsinformationen (SRTI), siehe
  [Das Profil](profile_de.md));
- den Importer, der DATEX-II-v2-Feeds in dieses Profil umwandelt und die Details behält, nach
  denen die Kriterien fragen, etwa Fahrstreifen, Fahrzeugbeschränkungen und Polylinien.

## Kriterien, die Profil und Importer abdecken

| Kriterium | Worauf die Bewertung achtet | In diesem Repository |
|---|---|---|
| Datenformat | DATEX II; für die höchste Stufe v3 nach dem Referenzprofil der Datenkategorie | Das Profil ist DATEX II v3.7 und behält jedes Element der RTTI- und SRTI-Referenzprofile, von denen es ausgeht, und die Pflichtattribute der RTTI-Referenzprofile für Baustellen und Sperrungen. Die Ausgabe des Konverters ist gültig gegen das XML Schema und das JSON Schema des Profils. |
| Nutzung der Spezifikation | Die Referenzprofile durchgängig angewendet, nicht nur als grobe Richtschnur | Der Importer wandelt nach den Regeln des offiziellen Leitfadens für die Umstellung von v2 auf v3 und der nationalen Profile um, mit wenigen [Unterschieden](mapping-v2_de.md#unterschiede-zum-konvertierungsleitfaden), und meldet, was er nicht übernehmen kann (siehe [v2 auf v3.7 abbilden](mapping-v2_de.md)). Eingaben, die sich nach dem Standard nicht sicher lesen lassen, etwa projizierte Koordinaten ohne bestätigtes System, scheitern, außer ein [Flag](import-flags_de.md) benennt die Abweichung. |
| Ortsreferenzierung | Koordinaten auf den unteren Stufen, OpenLR auf der höchsten | Punkte über Koordinaten, OpenLR-Linien und -Punkte. OpenLR aus v2 wird umgewandelt, mit einer Prüfung der Richtungswinkel (siehe [OpenLR](mapping-v2_de.md#openlr)). |
| Lineare Referenzierung | Polylinien | GML-Linestrings in WGS84. UTM-Koordinaten werden umgerechnet, und durch die Punkte linearer Elemente wird eine Linie gezeichnet (siehe [Linie durch die Punkte](mapping-v2_de.md#linie-durch-die-punkte)). Die Einschränkung auf das Profil entfernt eine Meldung ohne Ortsangabe des Profils und meldet sie. |
| Richtung | Die betroffene Fahrtrichtung, ab drei Sternen | Eine Linie verläuft in Richtung des Ereignisses; eine Linie gegen sie wird umgedreht. „Beide Richtungen“ aus v2 wird gemeldet, da eine Linie in v3.7 eine Richtung hat. |
| Meldungs-ID | Dieselbe Kennung für dasselbe Ereignis über alle Aktualisierungen | Kennungen von Situationen und Meldungen und die Versionen der Meldungen werden übernommen. Meldungen, die der Importer ableitet, bekommen stabile Kennungen der Form `<Quell-ID>_<Typ>`. |
| Gültigkeit | Anfangs- und Endzeiten; ab drei Sternen Zeitpläne wie nächtliche Arbeiten | `Validity` mit Gesamtzeitraum, Gültigkeits- und Ausnahmezeiträumen, wiederkehrenden Tageszeiten und Wochentagen. |
| Straßentyp (Baustellen) | Von allgemeinen Baustellen bis zu gesperrtem Fahrstreifen, verengten Fahrstreifen und Geschwindigkeitsbeschränkungen je Fahrstreifen | MDM-Fahrstreifencodes werden die Zahl der eingeschränkten und befahrbaren Fahrstreifen, die gesperrten Fahrstreifen nach Nummer und ein gesperrter Standstreifen (siehe [Fahrstreifencode](mapping-mdm_de.md#fahrstreifencode-lanestatuscoded)). Gesperrte Fahrstreifen werden eine `laneClosures`-Meldung (`roadClosed`, wenn kein Fahrstreifen frei bleibt), sofern der Feed keine hat; Wechselverkehr auf einem Fahrstreifen und Gegenverkehr auf der Gegenfahrbahn werden eigene Meldungen, eine vorübergehende Geschwindigkeitsbeschränkung eine `SpeedManagement`-Meldung (siehe [Abgeleitete Meldungen](mapping-mdm_de.md#abgeleitete-meldungen)). |
| Fahrzeugklassen | Die Fahrzeugklassen, für die eine Baustellenmeldung gilt; bei Sperrungen solche, die nur für bestimmte Fahrzeuge gelten, etwa für schwere Lkw | `forVehiclesWithCharacteristicsOf` mit Fahrzeugtyp, Gesamtgewicht, Höhe, Breite, Länge und Achslast, wie die Quelle sie angibt. Gewichts- und Höhenbeschränkungen aus MDM werden Beschränkungsmeldungen. Routenanteile aus StrategicRouting bleiben je Fahrzeugmenge erhalten. |
| Ursache | Bei Sperrungen der Grund der Sperrung | Die Ursache einer Meldung bleibt erhalten; eine abgeleitete Meldung verweist über `managedCause` auf ihre Quelle. Die erweiterten Ursachentypen von StrategicRouting werden abgebildet (siehe [Ursachen](mapping-strategic-routing_de.md#ursachen)). |

Das Profil hat ein Attribut für jeden Bestandteil einer gut beschriebenen Baustellenmeldung, den die
Spezifikation in einem Anhang aufzählt: OpenLR oder Polylinien, Anfangs- und Endzeiten, die
Auswirkung, die betroffenen Fahrstreifen, eine verringerte Breite (`residualLaneWidth`,
`residualRoadWidth`), Gegenverkehr auf der Gegenfahrbahn, Wechselverkehr mit Baustellenampel
(`singleAlternateLineTraffic`), Geschwindigkeitsbeschränkungen und die Richtung. Der Importer füllt
sie, soweit die Quelle sie hat; v2 kennt die verbleibende Breite der Straße, nicht die eines
einzelnen Fahrstreifens.

## Kriterien, die beim Herausgeber bleiben

Diese Kriterien messen die Daten und die Lieferung des Herausgebers. Der Importer gibt weiter, was
der Feed enthält, und ergänzt nichts:

- Aktualisierungszyklus und Aktualität: wie oft sich der Feed ändert und wie schnell ein Ereignis
  darin erscheint;
- Vorankündigung geplanter Arbeiten und Sperrungen;
- Genauigkeit, Richtigkeit und Vollständigkeit der Ereignisse je Straßenklasse;
- Entfernen veralteter Meldungen aus dem Feed;
- Verfügbarkeit kurzfristiger Ereignisse;
- gesicherter Zugang zum Feed über HTTPS.

Der Importbericht zeigt, was einem Feed für das Profil fehlt: verworfene Inhalte, Orte ohne
Ortsangabe des Profils und Werte, die der Importer ändern musste. Er hilft einem Herausgeber,
Lücken zu finden; eine Bewertung nach der Spezifikation ist er nicht.
