package exporter

import (
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/mdm"
)

func info(reason string) d2rt.Drop { return d2rt.Drop{Severity: diag.Info, Reason: reason} }

func to[T any]() func(*d2rt.MapCtx, reflect.Value) reflect.Type {
	return func(*d2rt.MapCtx, reflect.Value) reflect.Type { return reflect.TypeFor[T]() }
}

func recordStep(index int) string { return fmt.Sprintf("situationRecord[%d]", index) }

// mdmRules are the rules of "MDM Datenmodell für Baustellen". Members and classes of the same name
// are copied by the mapper.
func mdmRules(m *d2rt.Mapper) {
	m.Rule(datex2v3.PayloadPublication{}, d2rt.MapRule{Drop: map[string]d2rt.Drop{
		"extensionName": info("the document declares its own extension"), "extensionVersion": info("the document declares its own extension"),
		"profileName": info("the document declares its own profile"), "profileVersion": info("the document declares its own profile"),
	}})
	m.Rule(datex2v3.InternationalIdentifier{}, d2rt.MapRule{Members: map[string]string{"country": ""}, After: country})
	m.Rule(datex2v3.SituationPublication{}, d2rt.MapRule{Members: map[string]string{"situation": ""}, After: situations})
	m.Rule(datex2v3.Situation{}, d2rt.MapRule{Members: map[string]string{"situationRecord": "", "situationSummary": ""}, After: records})
	m.Rule(datex2v3.HeaderInformation{}, d2rt.MapRule{After: confidentiality})
	m.Rule(datex2v3.SituationReference{}, d2rt.MapRule{
		Target: func(c *d2rt.MapCtx, src reflect.Value) reflect.Type {
			if as[*datex2v3.SituationReference](src).ObjectReference.Version == nil {
				issuef(c, CodeReference, diag.Warning, "the reference to situation %s is dropped: v2 requires a version", as[*datex2v3.SituationReference](src).ObjectReference.ID)
				return d2rt.SkipTarget
			}
			return nil
		},
		Members: map[string]string{"objectReference": ""},
		After: func(_ *d2rt.MapCtx, src, dst reflect.Value) {
			r := as[*datex2v3.SituationReference](src).ObjectReference
			as[*datex2v2.SituationVersionedReference](dst).VersionedReference = datex2v2.VersionedReference{ID: r.ID, Version: *r.Version}
		},
	})

	// Records.
	m.Rule(datex2v3.SituationRecord{}, d2rt.MapRule{Members: map[string]string{"locationReference": "groupOfLocations"}, After: impact})
	m.Rule(datex2v3.Impact{}, d2rt.MapRule{Members: map[string]string{
		"numberOfLanesRestricted": "", "numberOfOperationalLanes": "", "residualLaneWidth": "", "_impactExtension": "", // see impact
	}})
	m.Rule(datex2v3.Cause{}, d2rt.MapRule{
		Target: func(_ *d2rt.MapCtx, src reflect.Value) reflect.Type {
			if as[*datex2v3.Cause](src).ManagedCause != nil {
				return reflect.TypeFor[datex2v2.ManagedCause]()
			}
			return reflect.TypeFor[datex2v2.NonManagedCause]()
		},
		Members: map[string]string{"managedCause": ""},
		After:   managedCause,
	})
	m.Rule(datex2v3.Comment{}, d2rt.MapRule{Members: map[string]string{"commentType": ""}, After: commentType})
	m.Rule(datex2v3.OperatorAction{}, d2rt.MapRule{After: speedLimit})
	m.Rule(datex2v3.Roadworks{}, d2rt.MapRule{
		Members: map[string]string{"roadworksDurationClassification": "roadworksDuration", "roadworksIdentifier": ""},
		After: func(_ *d2rt.MapCtx, src, dst reflect.Value) {
			if id := as[datex2v3.RoadworksG](src).RoadworksBase().RoadworksIdentifier; id != nil {
				as[datex2v2.RoadworksG](dst).RoadworksBase().RoadworksExtension = &datex2v2.RoadworksExtension{RoadworksExtended: &datex2v2.RoadworksExtended{RoadworksIdentifier: datex2v3.Ptr(*id)}}
			}
		},
	})
	m.Rule(datex2v3.MaintenanceWorks{}, d2rt.MapRule{Members: map[string]string{"roadMaintenanceType": ""}, After: maintenanceWorks})
	m.Rule(datex2v3.ConstructionWorks{}, d2rt.MapRule{Members: map[string]string{"constructionWorkType": ""}, After: constructionWorks})
	m.Rule(datex2v3.NetworkManagement{}, d2rt.MapRule{Members: map[string]string{"forVehiclesWithCharacteristicsOf": "", "applicableForTrafficType": ""}})
	m.Rule(datex2v3.RoadOrCarriagewayOrLaneManagement{}, d2rt.MapRule{Members: map[string]string{"roadOrCarriagewayOrLaneManagementType": "", "minimumCarOccupancy": ""}, After: management})
	m.Rule(datex2v3.SpeedManagement{}, d2rt.MapRule{After: speedManagement})

	// Validity.
	m.Rule(datex2v3.Validity{}, d2rt.MapRule{Members: map[string]string{"validityStatus": ""}, After: validityStatus})
	m.Rule(datex2v3.TimePeriodOfDay{}, d2rt.MapRule{Target: to[datex2v2.TimePeriodByHour]()})
	m.Rule(datex2v3.InstanceOfDayWithinMonth{}, d2rt.MapRule{Members: map[string]string{"applicableInstanceOfDayWithinMonth": ""}, After: weeksOfMonth})

	locationRules(m)
}

// country writes a country code in lower case, as v2 does.
func country(c *d2rt.MapCtx, src, dst reflect.Value) {
	code := datex2v2.CountryEnum(strings.ToLower(as[*datex2v3.InternationalIdentifier](src).Country))
	if !code.Valid() {
		c.Push("country")
		issuef(c, d2rt.CodeConvertEnum, diag.Warning, "%q is not a country code of v2; written as \"other\"", string(code))
		c.Pop()
		code = datex2v2.CountryOther
	}
	as[*datex2v2.InternationalIdentifier](dst).Country = code
}

func situations(c *d2rt.MapCtx, src, dst reflect.Value) {
	s, d := as[*datex2v3.SituationPublication](src), as[*datex2v2.SituationPublication](dst)
	for i := range s.Situation {
		c.SituationID = s.Situation[i].ID
		c.Push(fmt.Sprintf("situation[%d]", i+1))
		if v := c.Convert(reflect.ValueOf(&s.Situation[i]), reflect.TypeFor[datex2v2.Situation]()); v.IsValid() {
			d.Situation = append(d.Situation, *as[*datex2v2.Situation](v))
		}
		c.Pop()
	}
	c.SituationID = ""
}

// records writes the records of a situation, its summary as the overall situation, and a version: v2
// requires one and v3.7 has none.
func records(c *d2rt.MapCtx, src, dst reflect.Value) {
	run := runOf(c)
	s, d := as[*datex2v3.Situation](src), as[*datex2v2.Situation](dst)
	tRecord := reflect.TypeFor[datex2v2.SituationRecordG]()
	for _, p := range plan(c, s) {
		run.cur = p
		at(c, p.record, p.index, func() {
			if v := c.Convert(reflect.ValueOf(p.record), tRecord); v.IsValid() {
				d.SituationRecord = append(d.SituationRecord, as[datex2v2.SituationRecordG](v))
			}
		})
		run.cur = nil
	}
	if s.SituationSummary != nil {
		c.RecordID = s.SituationSummary.SituationRecordBase().ID
		c.Push("situationSummary")
		run.cur = &recordPlan{record: s.SituationSummary, lanes: readLanes(c, s.SituationSummary)}
		if v := c.Convert(reflect.ValueOf(s.SituationSummary), tRecord); v.IsValid() {
			d.SituationExtension = &datex2v2.SituationExtension{SituationExtended: &datex2v2.SituationExtended{OverallSituation: as[datex2v2.SituationRecordG](v)}}
		}
		run.cur = nil
		c.Pop()
		c.RecordID = ""
	}
	d.Version = situationVersion(s)
	issuef(c, CodeVersion, diag.Info, "version %s given to the situation: the highest version of its records, as a v3.7 situation has none", d.Version)
}

// situationVersion returns the highest numeric version of a situation's records, so that the version
// of the situation grows with theirs; "1" if none is a number.
func situationVersion(s *datex2v3.Situation) string {
	highest := 1
	all := s.SituationRecord
	if s.SituationSummary != nil {
		all = append(slices.Clone(all), s.SituationSummary)
	}
	for _, r := range all {
		if n, err := strconv.Atoi(r.SituationRecordBase().Version); err == nil && n > highest {
			highest = n
		}
	}
	return strconv.Itoa(highest)
}

func confidentiality(c *d2rt.MapCtx, src, dst reflect.Value) {
	if as[*datex2v3.HeaderInformation](src).Confidentiality.Value != "" {
		return
	}
	c.Push("confidentiality")
	defer c.Pop()
	v := runOf(c).cfg.Confidentiality
	if v == "" {
		issuef(c, CodeConfidence, diag.Error, "the situation has no confidentiality, which v2 requires; the configuration can name one")
		return
	}
	as[*datex2v2.HeaderInformation](dst).Confidentiality = v
	issuef(c, CodeConfidence, diag.Info, "confidentiality %s written, as configured: the situation has none", v)
}

func managedCause(c *d2rt.MapCtx, src, dst reflect.Value) {
	r := as[*datex2v3.Cause](src).ManagedCause
	d, ok := dst.Interface().(*datex2v2.ManagedCause)
	if r == nil || !ok {
		return
	}
	if r.ObjectReference.Version == nil {
		c.Push("managedCause")
		issuef(c, CodeReference, diag.Warning, "the reference to record %s is dropped: v2 requires a version", r.ObjectReference.ID)
		c.Pop()
		return
	}
	d.ManagedCause = &datex2v2.SituationRecordVersionedReference{VersionedReference: datex2v2.VersionedReference{ID: r.ObjectReference.ID, Version: *r.ObjectReference.Version}}
}

// validityStatus writes the status; v2 has no "planned". The time specification, which is always
// there, says when the record applies.
func validityStatus(c *d2rt.MapCtx, src, dst reflect.Value) {
	st := as[*datex2v3.Validity](src).ValidityStatus.Value
	v := datex2v2.ValidityStatusEnum(st)
	c.Push("validityStatus")
	defer c.Pop()
	switch {
	case st == datex2v3.ValidityStatusPlanned:
		v = datex2v2.ValidityStatusDefinedByValidityTimeSpec
		issuef(c, CodePeriod, diag.Warning, "planned written as %s: v2 does not have the value", v)
	case st != "" && !v.Valid():
		issuef(c, CodePeriod, diag.Error, "v2 does not have the validity status %s", st)
		return
	}
	as[*datex2v2.Validity](dst).ValidityStatus = v
}

// commentType writes the comment types MDM adds (roadworksName) into its extension.
func commentType(c *d2rt.MapCtx, src, dst reflect.Value) {
	t := as[*datex2v3.Comment](src).CommentType
	if t.Value == "" {
		return
	}
	if v := datex2v2.CommentType2Enum(t.Value); v.Valid() {
		as[*datex2v2.Comment](dst).CommentExtension = &datex2v2.CommentExtension{CommentExtended: &datex2v2.CommentExtended{CommentType2: v}}
		return
	}
	c.Push("commentType")
	issuef(c, d2rt.CodeDroppedMember, diag.Warning, "commentType %s dropped: the profile has no such comment type", t.Value)
	c.Pop()
}

// speedLimit writes the speed limit of a folded SpeedManagement.
func speedLimit(c *d2rt.MapCtx, _, dst reflect.Value) {
	if p := runOf(c).cur; p != nil && p.speed != nil {
		as[datex2v2.OperatorActionG](dst).OperatorActionBase().OperatorActionExtension = &datex2v2.OperatorActionExtension{
			OperatorActionExtended: &datex2v2.OperatorActionExtended{MainSpeedLimit: *p.speed}}
	}
}

// maintenanceTypes gives the type of the profile for v3.7 types it does not have; "other" if none is
// near.
var maintenanceTypes = map[datex2v3.RoadMaintenanceTypeEnum]datex2v2.RoadMaintenanceTypeEnum{
	datex2v3.RoadMaintenanceTypeAccidentRepairWork:              datex2v2.RoadMaintenanceTypeRepairWork,
	datex2v3.RoadMaintenanceTypeGrassCuttingWork:                datex2v2.RoadMaintenanceTypeTreeAndVegetationCuttingWork,
	datex2v3.RoadMaintenanceTypeLitterClearance:                 datex2v2.RoadMaintenanceTypeClearanceWork,
	datex2v3.RoadMaintenanceTypeRoadworksClearance:              datex2v2.RoadMaintenanceTypeClearanceWork,
	datex2v3.RoadMaintenanceTypeMaintenancePeopleOnRoad:         datex2v2.RoadMaintenanceTypeMaintenanceWork,
	datex2v3.RoadMaintenanceTypeControlledAvalanche:             datex2v2.RoadMaintenanceTypeOther,
	datex2v3.RoadMaintenanceTypeRockFallPreventativeMaintenance: datex2v2.RoadMaintenanceTypeOther,
	datex2v3.RoadMaintenanceTypeSaltingInProgress:               datex2v2.RoadMaintenanceTypeOther,
	datex2v3.RoadMaintenanceTypeSnowploughsInUse:                datex2v2.RoadMaintenanceTypeOther,
	datex2v3.RoadMaintenanceTypeExtended:                        datex2v2.RoadMaintenanceTypeOther,
}

func maintenanceWorks(c *d2rt.MapCtx, src, dst reflect.Value) {
	s, d := as[*datex2v3.MaintenanceWorks](src), as[*datex2v2.MaintenanceWorks](dst)
	if len(s.RoadMaintenanceType) == 0 {
		return // required: the restriction reports it
	}
	c.Push("roadMaintenanceType")
	first := s.RoadMaintenanceType[0].Value
	if len(s.RoadMaintenanceType) > 1 {
		issuef(c, d2rt.CodeCardinality, diag.Warning, "%d types, the profile allows one; kept %s", len(s.RoadMaintenanceType), first)
	}
	t, replaced := maintenanceTypes[first]
	if !replaced {
		t = datex2v2.RoadMaintenanceTypeEnum(first)
	} else {
		issuef(c, CodeType, diag.Warning, "%s written as %s: the profile does not have the type", first, t)
	}
	c.Pop()
	d.RoadMaintenanceType = []datex2v2.RoadMaintenanceTypeEnum{t}
	actionPlan(c, &d.OperatorAction, mdm.ClassMaintenanceWorks, string(t), &s.Roadworks)
}

func constructionWorks(c *d2rt.MapCtx, src, dst reflect.Value) {
	s, d := as[*datex2v3.ConstructionWorks](src), as[*datex2v2.ConstructionWorks](dst)
	t := datex2v2.ConstructionWorkTypeEnum(s.ConstructionWorkType.Value)
	switch s.ConstructionWorkType.Value {
	case "":
		return // required: the restriction reports it
	case datex2v3.ConstructionWorkTypeBlastingWork, datex2v3.ConstructionWorkTypeDemolitionWork, datex2v3.ConstructionWorkTypeExtended:
		c.Push("constructionWorkType")
		issuef(c, CodeType, diag.Warning, "%s written as constructionWork: the profile does not have the type", t)
		c.Pop()
		t = datex2v2.ConstructionWorkTypeConstructionWork
	default:
	}
	d.ConstructionWorkType = &t
	actionPlan(c, &d.OperatorAction, mdm.ClassConstructionWorks, string(t), &s.Roadworks)
}

// management writes the type of a closure or restriction. The profile cannot say which vehicles a
// measure applies to, except above a weight or a height; a closure for others would read as a closure
// for all, so it is an error.
func management(c *d2rt.MapCtx, src, dst reflect.Value) {
	s, d := as[*datex2v3.RoadOrCarriagewayOrLaneManagement](src), as[*datex2v2.RoadOrCarriagewayOrLaneManagement](dst)
	from := s.RoadOrCarriagewayOrLaneManagementType.Value
	t, ok := mdmTypes[from]
	if !ok {
		t = datex2v3.RoadOrCarriagewayOrLaneManagementTypeOther // only a situation summary gets here
	}
	if lim, readable := limitsOf(s.ForVehiclesWithCharacteristicsOf); !readable || len(s.ApplicableForTrafficType) > 0 || s.MinimumCarOccupancy != nil {
		issuef(c, CodeVehicles, diag.Error, "%s applies to some vehicles only, which the profile cannot express", from)
	} else if lim != (limits{}) {
		t = datex2v3.RoadOrCarriagewayOrLaneManagementTypeOther
	}
	if t != from {
		c.Push("roadOrCarriagewayOrLaneManagementType")
		issuef(c, CodeType, diag.Warning, "%s written as %s: the profile does not have the type or cannot limit it to vehicles", from, t)
		c.Pop()
	}
	d.RoadOrCarriagewayOrLaneManagementType = datex2v2.RoadOrCarriagewayOrLaneManagementTypeEnum(t)
	actionPlan(c, &d.OperatorAction, mdm.ClassLaneManagement, string(t), nil)
}

func speedManagement(c *d2rt.MapCtx, src, dst reflect.Value) {
	if s := as[*datex2v3.SpeedManagement](src); !forAll(&s.NetworkManagement) {
		issuef(c, CodeVehicles, diag.Error, "the speed limit applies to some vehicles only, which the profile cannot express")
	}
	actionPlan(c, &as[*datex2v2.SpeedManagement](dst).OperatorAction, "", "", nil)
}

// actionPlan gives a record without an action plan code, which the profile requires, the code of
// Abbildung 20 that stands for its class, type and subject.
func actionPlan(c *d2rt.MapCtx, d *datex2v2.OperatorAction, class, value string, works *datex2v3.Roadworks) {
	if d.ActionPlanIdentifier != nil {
		return
	}
	subject, urgent := "", false
	if works != nil {
		if works.Subjects != nil {
			subject = string(works.Subjects.SubjectTypeOfWorks.Value)
		}
		urgent = works.UrgentRoadworks != nil && *works.UrgentRoadworks
	}
	var exact, near []string
	for code, p := range mdm.ActionPlans {
		if p.Class != class || p.Value != value || p.Urgent && !urgent {
			continue
		}
		near = append(near, code)
		if p.Subject == subject {
			exact = append(exact, code)
		}
	}
	if len(exact) == 0 && (subject == "" || class == mdm.ClassLaneManagement) {
		exact = near
	}
	c.Push("actionPlanIdentifier")
	defer c.Pop()
	sort.Slice(exact, func(i, j int) bool {
		if len(exact[i]) != len(exact[j]) {
			return len(exact[i]) < len(exact[j])
		}
		return exact[i] < exact[j]
	})
	switch len(exact) {
	case 0:
		d.ActionPlanIdentifier = datex2v3.Ptr("S1")
		issuef(c, CodeActionPlan, diag.Warning, "the record has no action plan code; S1 (%s) written, as no other code fits", mdm.ActionPlans["S1"].Name)
	case 1:
		d.ActionPlanIdentifier = datex2v3.Ptr(exact[0])
		issuef(c, CodeActionPlan, diag.Info, "the record has no action plan code; %s (%s) written for its type", exact[0], mdm.ActionPlans[exact[0]].Name)
	default:
		d.ActionPlanIdentifier = datex2v3.Ptr(exact[0])
		issuef(c, CodeActionPlan, diag.Warning, "the record has no action plan code; %s (%s) written, but %s fit its type too", exact[0], mdm.ActionPlans[exact[0]].Name, strings.Join(exact[1:], ", "))
	}
}

// weeksOfMonth turns the instances of a weekday within a month back into v2 weeks of the month, which
// count from the first of the month (see dayInstances of the importer).
func weeksOfMonth(c *d2rt.MapCtx, src, dst reflect.Value) {
	weeks := map[datex2v3.InstanceOfDayEnum]datex2v2.WeekOfMonthEnum{
		datex2v3.InstanceOfDayFirstInstance:  datex2v2.WeekOfMonthFirstWeekOfMonth,
		datex2v3.InstanceOfDaySecondInstance: datex2v2.WeekOfMonthSecondWeekOfMonth,
		datex2v3.InstanceOfDayThirdInstance:  datex2v2.WeekOfMonthThirdWeekOfMonth,
		datex2v3.InstanceOfDayFourthInstance: datex2v2.WeekOfMonthFourthWeekOfMonth,
		datex2v3.InstanceOfDayFifthInstance:  datex2v2.WeekOfMonthFifthWeekOfMonth,
	}
	d := as[*datex2v2.DayWeekMonth](dst)
	for _, i := range as[*datex2v3.InstanceOfDayWithinMonth](src).ApplicableInstanceOfDayWithinMonth {
		w, ok := weeks[i.Value]
		if !ok {
			issuef(c, CodePeriod, diag.Error, "v2 has no week of the month for %s", i.Value)
			continue
		}
		d.ApplicableWeek = append(d.ApplicableWeek, w)
	}
}
