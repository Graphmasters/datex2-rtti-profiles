package mdm

// Record classes that a plain OperatorAction becomes.
const (
	ClassConstructionWorks = "ConstructionWorks"
	ClassMaintenanceWorks  = "MaintenanceWorks"
	ClassLaneManagement    = "RoadOrCarriagewayOrLaneManagement"
)

// ActionPlan is one row of Abbildung 20 of the MDM document: the record class, the literal of its
// type member (constructionWorkType, roadMaintenanceType or roadOrCarriagewayOrLaneManagementType),
// the subject of the works and the urgentRoadworks flag for an action plan code.
type ActionPlan struct {
	Class   string
	Value   string
	Subject string
	Urgent  bool
	Name    string // the measure as the MDM document names it
}

// ActionPlans is Abbildung 20 of "MDM Datenmodell für Baustellen" 04-00-00 ("Mapping von
// verschiedenen Baustellen auf DATEX II"), keyed by actionPlanIdentifier.
var ActionPlans = map[string]ActionPlan{
	"A1":  {ClassConstructionWorks, "constructionWork", "", false, "Straßenneubau"},
	"A2":  {ClassConstructionWorks, "roadWideningWork", "", false, "Straßenausbau"},
	"A3":  {ClassConstructionWorks, "roadImprovementOrUpgrading", "", false, "Straßenumbau"},
	"A4":  {ClassMaintenanceWorks, "maintenanceWork", "", false, "Unterhaltungsarbeiten"},
	"F1":  {ClassMaintenanceWorks, "repairWork", "road", false, "Instandsetzung auf/an der Deckschicht"},
	"F2":  {ClassMaintenanceWorks, "resurfacingWork", "", false, "Erneuerung an der Decke"},
	"F3":  {ClassMaintenanceWorks, "resurfacingWork", "", false, "Erneuerung an der Tragschicht / Oberbau"},
	"F4":  {ClassMaintenanceWorks, "resurfacingWork", "", false, "Erneuerung der Fahrbahn"},
	"F5":  {ClassMaintenanceWorks, "repairWork", "road", false, "Fahrbahninstandsetzung"},
	"F6":  {ClassMaintenanceWorks, "maintenanceWork", "road", false, "Fahrbahninstandhaltung"},
	"V1":  {ClassConstructionWorks, "roadWideningWork", "", false, "Verbreiterung der Fahrbahn"},
	"V2":  {ClassConstructionWorks, "roadWideningWork", "", false, "Anbau von Fahrstreifen"},
	"V3":  {ClassConstructionWorks, "roadWideningWork", "", false, "Anbau von Seitenstreifen"},
	"AS1": {ClassConstructionWorks, "constructionWork", "junction", false, "Neubau einer Anschlussstelle"},
	"AS2": {ClassLaneManagement, "carriagewayClosures", "junction", false, "Sperrung einer Anschlussstelle"},
	"AS3": {ClassConstructionWorks, "roadImprovementOrUpgrading", "junction", false, "Umbau einer Anschlussstelle"},
	"SP1": {ClassLaneManagement, "roadClosed", "", false, "Sperrung Richtungsfahrbahn"},
	"SP2": {ClassLaneManagement, "carriagewayClosures", "interchange", false, "Sperrung im Knotenpunkt"},
	"B1":  {ClassConstructionWorks, "constructionWork", "bridge", false, "Brückenneubau"},
	"B2":  {ClassConstructionWorks, "constructionWork", "bridge", false, "Brückenumbau"},
	"B3":  {ClassMaintenanceWorks, "repairWork", "bridge", false, "Brückeninstandsetzung"},
	"B4":  {ClassMaintenanceWorks, "maintenanceWork", "bridge", false, "Brückenwartung"},
	"B6":  {ClassConstructionWorks, "constructionWork", "tunnel", false, "Tunnelneubau"},
	"B7":  {ClassMaintenanceWorks, "repairWork", "tunnel", false, "Tunnelnachrüstung"},
	"B8":  {ClassMaintenanceWorks, "repairWork", "tunnel", false, "Tunnelinstandsetzung"},
	"B9":  {ClassMaintenanceWorks, "maintenanceWork", "tunnel", false, "Tunnelwartung"},
	"B10": {ClassConstructionWorks, "constructionWork", "", false, "Bauwerksarbeiten"},
	"VF1": {ClassLaneManagement, "newRoadworksLayout", "", false, "Auf-/Abbau Verkehrsführung"},
	"VF2": {ClassLaneManagement, "lanesDeviated", "", false, "Änderung Verkehrsführung"},
	"VF3": {ClassLaneManagement, "newRoadworksLayout", "", false, "Baustelleneinrichtung"},
	"VF4": {ClassMaintenanceWorks, "roadsideWork", "", false, "Absicherung Baustellenzufahrt"},
	"G1":  {ClassMaintenanceWorks, "clearanceWork", "", false, "Beseitigung Unfallfolgen"},
	"G2":  {ClassMaintenanceWorks, "roadworks", "", true, "Akute Verkehrsgefährdung"},
	"AA1": {ClassMaintenanceWorks, "roadsideWork", "", false, "Arbeiten an Parkplätzen/Rastanlagen"},
	"AA2": {ClassMaintenanceWorks, "installationWork", "buriedServices", false, "Tiefbau-/Fundamentarbeiten neben der Fahrbahn"},
	"AA3": {ClassMaintenanceWorks, "installationWork", "buriedCables", false, "Leitungsarbeiten"},
	"AA4": {ClassMaintenanceWorks, "roadsideWork", "", false, "Arbeiten an Geh-/Radwegen"},
	"AA5": {ClassMaintenanceWorks, "overheadWorks", "gantry", false, "Arbeiten an Maut- oder Verkehrszeichenbrücken"},
	"AA6": {ClassMaintenanceWorks, "overheadWorks", "gantry", false, "Gerüstarbeiten"},
	"AA7": {ClassMaintenanceWorks, "installationWork", "crashBarrier", false, "Arbeiten an Schutzeinrichtungen"},
	"AA8": {ClassMaintenanceWorks, "installationWork", "noiseProtection", false, "Schallschutzarbeiten"},
	"AA9": {ClassConstructionWorks, "constructionWork", "", false, "Bauarbeiten durch DB-AG"},
	"P1":  {ClassMaintenanceWorks, "installationWork", "roadsideDrains", false, "Entwässerungsarbeiten"},
	"P2":  {ClassMaintenanceWorks, "treeAndVegetationCuttingWork", "", false, "Grünpflege"},
	"P3":  {ClassMaintenanceWorks, "roadMarkingWork", "", false, "Markierungsarbeiten"},
	"P4":  {ClassMaintenanceWorks, "sweepingOfRoad", "", false, "Reinigungsarbeiten"},
	"P5":  {ClassMaintenanceWorks, "installationWork", "roadSigns", false, "Beschilderungsarbeiten"},
	"U1":  {ClassMaintenanceWorks, "roadsideWork", "", false, "Vermessungsarbeiten"},
	"U2":  {ClassMaintenanceWorks, "roadsideWork", "", false, "Bodenuntersuchungen"},
	"S1":  {ClassMaintenanceWorks, "other", "", false, "Sonstiges"},
}
