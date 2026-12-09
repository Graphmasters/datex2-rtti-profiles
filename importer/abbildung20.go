package importer

// Record classes that a plain OperatorAction becomes.
const (
	classConstructionWorks = "ConstructionWorks"
	classMaintenanceWorks  = "MaintenanceWorks"
	classLaneManagement    = "RoadOrCarriagewayOrLaneManagement"
)

// actionPlan is one row of Abbildung 20 of the MDM document: the record class, the literal of its
// type member (constructionWorkType, roadMaintenanceType or roadOrCarriagewayOrLaneManagementType),
// the subject of the works and the urgentRoadworks flag for an action plan code.
type actionPlan struct {
	class   string
	value   string
	subject string
	urgent  bool
	name    string // the measure as the MDM document names it
}

// actionPlans is Abbildung 20 of "MDM Datenmodell für Baustellen" 04-00-00 ("Mapping von
// verschiedenen Baustellen auf DATEX II"), keyed by actionPlanIdentifier.
var actionPlans = map[string]actionPlan{
	"A1":  {classConstructionWorks, "constructionWork", "", false, "Straßenneubau"},
	"A2":  {classConstructionWorks, "roadWideningWork", "", false, "Straßenausbau"},
	"A3":  {classConstructionWorks, "roadImprovementOrUpgrading", "", false, "Straßenumbau"},
	"A4":  {classMaintenanceWorks, "maintenanceWork", "", false, "Unterhaltungsarbeiten"},
	"F1":  {classMaintenanceWorks, "repairWork", "road", false, "Instandsetzung auf/an der Deckschicht"},
	"F2":  {classMaintenanceWorks, "resurfacingWork", "", false, "Erneuerung an der Decke"},
	"F3":  {classMaintenanceWorks, "resurfacingWork", "", false, "Erneuerung an der Tragschicht / Oberbau"},
	"F4":  {classMaintenanceWorks, "resurfacingWork", "", false, "Erneuerung der Fahrbahn"},
	"F5":  {classMaintenanceWorks, "repairWork", "road", false, "Fahrbahninstandsetzung"},
	"F6":  {classMaintenanceWorks, "maintenanceWork", "road", false, "Fahrbahninstandhaltung"},
	"V1":  {classConstructionWorks, "roadWideningWork", "", false, "Verbreiterung der Fahrbahn"},
	"V2":  {classConstructionWorks, "roadWideningWork", "", false, "Anbau von Fahrstreifen"},
	"V3":  {classConstructionWorks, "roadWideningWork", "", false, "Anbau von Seitenstreifen"},
	"AS1": {classConstructionWorks, "constructionWork", "junction", false, "Neubau einer Anschlussstelle"},
	"AS2": {classLaneManagement, "carriagewayClosures", "junction", false, "Sperrung einer Anschlussstelle"},
	"AS3": {classConstructionWorks, "roadImprovementOrUpgrading", "junction", false, "Umbau einer Anschlussstelle"},
	"SP1": {classLaneManagement, "roadClosed", "", false, "Sperrung Richtungsfahrbahn"},
	"SP2": {classLaneManagement, "carriagewayClosures", "interchange", false, "Sperrung im Knotenpunkt"},
	"B1":  {classConstructionWorks, "constructionWork", "bridge", false, "Brückenneubau"},
	"B2":  {classConstructionWorks, "constructionWork", "bridge", false, "Brückenumbau"},
	"B3":  {classMaintenanceWorks, "repairWork", "bridge", false, "Brückeninstandsetzung"},
	"B4":  {classMaintenanceWorks, "maintenanceWork", "bridge", false, "Brückenwartung"},
	"B6":  {classConstructionWorks, "constructionWork", "tunnel", false, "Tunnelneubau"},
	"B7":  {classMaintenanceWorks, "repairWork", "tunnel", false, "Tunnelnachrüstung"},
	"B8":  {classMaintenanceWorks, "repairWork", "tunnel", false, "Tunnelinstandsetzung"},
	"B9":  {classMaintenanceWorks, "maintenanceWork", "tunnel", false, "Tunnelwartung"},
	"B10": {classConstructionWorks, "constructionWork", "", false, "Bauwerksarbeiten"},
	"VF1": {classLaneManagement, "newRoadworksLayout", "", false, "Auf-/Abbau Verkehrsführung"},
	"VF2": {classLaneManagement, "lanesDeviated", "", false, "Änderung Verkehrsführung"},
	"VF3": {classLaneManagement, "newRoadworksLayout", "", false, "Baustelleneinrichtung"},
	"VF4": {classMaintenanceWorks, "roadsideWork", "", false, "Absicherung Baustellenzufahrt"},
	"G1":  {classMaintenanceWorks, "clearanceWork", "", false, "Beseitigung Unfallfolgen"},
	"G2":  {classMaintenanceWorks, "roadworks", "", true, "Akute Verkehrsgefährdung"},
	"AA1": {classMaintenanceWorks, "roadsideWork", "", false, "Arbeiten an Parkplätzen/Rastanlagen"},
	"AA2": {classMaintenanceWorks, "installationWork", "buriedServices", false, "Tiefbau-/Fundamentarbeiten neben der Fahrbahn"},
	"AA3": {classMaintenanceWorks, "installationWork", "buriedCables", false, "Leitungsarbeiten"},
	"AA4": {classMaintenanceWorks, "roadsideWork", "", false, "Arbeiten an Geh-/Radwegen"},
	"AA5": {classMaintenanceWorks, "overheadWorks", "gantry", false, "Arbeiten an Maut- oder Verkehrszeichenbrücken"},
	"AA6": {classMaintenanceWorks, "overheadWorks", "gantry", false, "Gerüstarbeiten"},
	"AA7": {classMaintenanceWorks, "installationWork", "crashBarrier", false, "Arbeiten an Schutzeinrichtungen"},
	"AA8": {classMaintenanceWorks, "installationWork", "noiseProtection", false, "Schallschutzarbeiten"},
	"AA9": {classConstructionWorks, "constructionWork", "", false, "Bauarbeiten durch DB-AG"},
	"P1":  {classMaintenanceWorks, "installationWork", "roadsideDrains", false, "Entwässerungsarbeiten"},
	"P2":  {classMaintenanceWorks, "treeAndVegetationCuttingWork", "", false, "Grünpflege"},
	"P3":  {classMaintenanceWorks, "roadMarkingWork", "", false, "Markierungsarbeiten"},
	"P4":  {classMaintenanceWorks, "sweepingOfRoad", "", false, "Reinigungsarbeiten"},
	"P5":  {classMaintenanceWorks, "installationWork", "roadSigns", false, "Beschilderungsarbeiten"},
	"U1":  {classMaintenanceWorks, "roadsideWork", "", false, "Vermessungsarbeiten"},
	"U2":  {classMaintenanceWorks, "roadsideWork", "", false, "Bodenuntersuchungen"},
	"S1":  {classMaintenanceWorks, "other", "", false, "Sonstiges"},
}
