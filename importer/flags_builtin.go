package importer

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"sort"
	"strings"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/geo"
)

// Names of the built-in flags.
const (
	FlagSourceCRS              = "source-crs"
	FlagPointCoordinatesCRS    = "point-coordinates-crs"
	FlagOperatorActionFallback = "operator-action-fallback"
	FlagValidityStatus         = "validity-status"
	FlagRoadworksDuration      = "roadworks-duration"
	FlagDeduplicateIDs         = "deduplicate-ids"
	FlagLinearExtensionPosList = "linear-extension-pos-list"
	FlagSRSNameAliases         = "srs-name-aliases"
	FlagKeepReroutingLocation  = "keep-rerouting-location"
	FlagRouteWeightScale       = "route-weight-scale"
	FlagZeroSectionWhole       = "zero-section-whole-element"
	FlagSimplifyLines          = "simplify-lines"
)

func builtinSpecs() []FlagSpec {
	return []FlagSpec{
		{
			Name:  FlagSourceCRS,
			Usage: `coordinate reference system of GML coordinates without srsName, and the projected system an srsName may name, e.g. "EPSG:25832"`,
			Parse: parseCRSFlag(FlagSourceCRS),
		},
		{
			Name:  FlagPointCoordinatesCRS,
			Usage: `projected system of pointCoordinates whose latitude holds the northing and longitude the easting, e.g. "EPSG:25832"`,
			Parse: parseCRSFlag(FlagPointCoordinatesCRS),
		},
		{
			Name:  FlagOperatorActionFallback,
			Usage: `what a plain OperatorAction without a known action plan code becomes: "fail" (default) or "maintenance-works" (MaintenanceWorks of type roadworks)`,
			Parse: parseFallback,
		},
		{
			Name:  FlagValidityStatus,
			Usage: `validityStatus to set on every record, e.g. "planned"`,
			Stage: StageConverted,
			Parse: parseValidityStatus,
		},
		{
			Name:  FlagRoadworksDuration,
			Usage: `roadworksDurationClassification for roadworks records that have none, e.g. "longTerm"`,
			Stage: StageConverted,
			Parse: parseRoadworksDuration,
		},
		{
			Name:  FlagDeduplicateIDs,
			Usage: `true: keep the first situation or record with an id (first input first) and drop later ones with the same id, instead of failing`,
			Parse: parseDeduplicate,
		},
		{
			Name:  FlagLinearExtensionPosList,
			Usage: `name of a raw element in linearExtension whose text holds the coordinate pairs of the line, read like a posList without srsName, as "{namespace}name", e.g. "{http://www.w3.org/2001/XMLSchema}any"`,
			Parse: parseRawPosList,
		},
		{
			Name:  FlagSRSNameAliases,
			Usage: `srsName values that name a coordinate reference system in a form the importer does not read, each with the system it means, e.g. {"ETRS89 EPSG 25832": "EPSG:25832"}`,
			Stage: StageConverted,
			Parse: parseSRSAliases,
		},
		{
			Name:  FlagKeepReroutingLocation,
			Usage: `true: a ReroutingManagement record of profile bid-roadworks-04-03-00 keeps its alternative route as its location instead of moving it to alternativeRoute`,
			Parse: parseBoolFlag(FlagKeepReroutingLocation, KeepReroutingLocationFlag{}),
		},
		{
			Name:  FlagRouteWeightScale,
			Usage: `scale of the route weights of profile strategic-routing-01-00-00: "percent" (default, the shares of a vehicle set add up to 100) or "fraction" (they add up to 1)`,
			Parse: parseRouteWeightScale,
		},
		{
			Name:  FlagZeroSectionWhole,
			Usage: `true: a section from 0 m to 0 m of a linear element given by points stands for the whole element`,
			Parse: parseBoolFlag(FlagZeroSectionWhole, ZeroSectionWholeFlag{}),
		},
		{
			Name:  FlagSimplifyLines,
			Usage: `simplify lines with the Douglas–Peucker algorithm: tolerance in metres and the fewest vertices a line needs to be simplified, e.g. {"tolerance": 2, "min-points": 11}`,
			Stage: StageConverted,
			Parse: parseSimplifyLines,
		},
	}
}

// SRSAliasesFlag is the value of srs-name-aliases: srsName values a publisher writes, each with
// the coordinate reference system it means. The rules read it; after the conversion it reports
// how often each alias was used.
type SRSAliasesFlag struct{ Aliases map[string]geo.CRS }

// FlagName implements Flag.
func (SRSAliasesFlag) FlagName() string { return FlagSRSNameAliases }

func parseSRSAliases(v json.RawMessage) (Flag, error) {
	var m map[string]string
	if err := json.Unmarshal(v, &m); err != nil {
		return nil, fmt.Errorf(`want an object such as {"srsName": "EPSG:25832"}: %w`, err)
	}
	if len(m) == 0 {
		return nil, fmt.Errorf("no aliases given")
	}
	f := SRSAliasesFlag{Aliases: map[string]geo.CRS{}}
	for alias, name := range m {
		if strings.TrimSpace(alias) == "" {
			return nil, fmt.Errorf("an empty srsName cannot be an alias")
		}
		crs, err := geo.ParseSRSName(name)
		if err != nil {
			return nil, fmt.Errorf("alias %q: %w", alias, err)
		}
		f.Aliases[alias] = crs
	}
	return f, nil
}

// Converted reports how often each alias was read.
func (f SRSAliasesFlag) Converted(r *Run, _ *datex2v3.Payload) {
	aliases := make([]string, 0, len(r.aliased))
	for a := range r.aliased {
		aliases = append(aliases, a)
	}
	sort.Strings(aliases)
	for _, a := range aliases {
		times := "once"
		if n := r.aliased[a]; n > 1 {
			times = fmt.Sprintf("%d times", n)
		}
		r.Add(diag.Issue{Code: CodeFlagApplied, Severity: diag.Info,
			Message: fmt.Sprintf("%s: srsName %q read as %s %s", FlagSRSNameAliases, a, f.Aliases[a], times)})
	}
}

// srsAlias returns the system flag srs-name-aliases gives for an srsName, and counts its use.
func srsAlias(r *Run, srsName string) (geo.CRS, bool) {
	f, ok := r.Flag(FlagSRSNameAliases)
	if !ok {
		return 0, false
	}
	af, ok := f.(SRSAliasesFlag)
	if !ok {
		return 0, false
	}
	crs, ok := af.Aliases[srsName]
	if ok {
		if r.aliased == nil {
			r.aliased = map[string]int{}
		}
		r.aliased[srsName]++
	}
	return crs, ok
}

// KeepReroutingLocationFlag is the value of keep-rerouting-location. The rules read it.
type KeepReroutingLocationFlag struct{}

// FlagName implements Flag.
func (KeepReroutingLocationFlag) FlagName() string { return FlagKeepReroutingLocation }

// ZeroSectionWholeFlag is the value of zero-section-whole-element. The rules read it.
type ZeroSectionWholeFlag struct{}

// FlagName implements Flag.
func (ZeroSectionWholeFlag) FlagName() string { return FlagZeroSectionWhole }

// parseBoolFlag reads a flag that true switches on and false off.
func parseBoolFlag(name string, on Flag) func(json.RawMessage) (Flag, error) {
	return func(v json.RawMessage) (Flag, error) {
		var b bool
		if err := json.Unmarshal(v, &b); err != nil {
			return nil, fmt.Errorf("%s: want true or false: %w", name, err)
		}
		if !b {
			return nil, nil
		}
		return on, nil
	}
}

// RouteWeightScaleFlag is the value of route-weight-scale. The rules read it.
type RouteWeightScaleFlag struct{ Fraction bool }

// FlagName implements Flag.
func (RouteWeightScaleFlag) FlagName() string { return FlagRouteWeightScale }

func parseRouteWeightScale(v json.RawMessage) (Flag, error) {
	s, err := StringValue(v)
	if err != nil {
		return nil, err
	}
	switch s {
	case "percent":
		return RouteWeightScaleFlag{}, nil
	case "fraction":
		return RouteWeightScaleFlag{Fraction: true}, nil
	default:
		return nil, fmt.Errorf(`want "percent" or "fraction", got %q`, s)
	}
}

// RawPosListFlag is the value of linear-extension-pos-list: the raw element whose text holds the
// coordinate pairs of a line. The rules of the importer read it.
type RawPosListFlag struct{ Element xml.Name }

// FlagName implements Flag.
func (RawPosListFlag) FlagName() string { return FlagLinearExtensionPosList }

func parseRawPosList(v json.RawMessage) (Flag, error) {
	s, err := StringValue(v)
	if err != nil {
		return nil, err
	}
	name, err := parseElementName(s)
	if err != nil {
		return nil, err
	}
	return RawPosListFlag{Element: name}, nil
}

// parseElementName reads an element name in Clark notation: "{namespace}name", or "name" for an
// element without namespace.
func parseElementName(s string) (xml.Name, error) {
	var n xml.Name
	local := s
	if strings.HasPrefix(s, "{") {
		end := strings.IndexByte(s, '}')
		if end < 0 {
			return n, fmt.Errorf(`%q: the namespace has no closing "}"`, s)
		}
		n.Space, local = s[1:end], s[end+1:]
		if n.Space == "" {
			return n, fmt.Errorf(`%q: empty namespace; write "name" for an element without namespace`, s)
		}
	}
	if local == "" || strings.ContainsAny(local, ":{} \t\n") {
		return n, fmt.Errorf(`%q is not an element name; want "{namespace}name" or "name"`, s)
	}
	n.Local = local
	return n, nil
}

// DeduplicateFlag is the value of deduplicate-ids. The importer reads it while checking ids.
type DeduplicateFlag struct{}

// FlagName implements Flag.
func (DeduplicateFlag) FlagName() string { return FlagDeduplicateIDs }

func parseDeduplicate(v json.RawMessage) (Flag, error) {
	var on bool
	if err := json.Unmarshal(v, &on); err != nil {
		return nil, fmt.Errorf("want true or false: %w", err)
	}
	if !on {
		return nil, nil
	}
	return DeduplicateFlag{}, nil
}

// CRSFlag is the value of source-crs and point-coordinates-crs.
type CRSFlag struct {
	Name string
	CRS  geo.CRS
}

// FlagName implements Flag.
func (f CRSFlag) FlagName() string { return f.Name }

func parseCRSFlag(name string) func(json.RawMessage) (Flag, error) {
	return func(v json.RawMessage) (Flag, error) {
		s, err := StringValue(v)
		if err != nil {
			return nil, err
		}
		c, err := geo.ParseSRSName(s)
		if err != nil {
			return nil, err
		}
		if name == FlagPointCoordinatesCRS && c.Geographic() {
			return nil, fmt.Errorf("%s is geographic; the flag is for projected systems", c)
		}
		return CRSFlag{Name: name, CRS: c}, nil
	}
}

// FallbackFlag is the value of operator-action-fallback.
type FallbackFlag struct{ MaintenanceWorks bool }

// FlagName implements Flag.
func (FallbackFlag) FlagName() string { return FlagOperatorActionFallback }

func parseFallback(v json.RawMessage) (Flag, error) {
	s, err := StringValue(v)
	if err != nil {
		return nil, err
	}
	switch s {
	case "fail":
		return FallbackFlag{}, nil
	case "maintenance-works":
		return FallbackFlag{MaintenanceWorks: true}, nil
	default:
		return nil, fmt.Errorf(`want "fail" or "maintenance-works", got %q`, s)
	}
}

// ValidityStatusFlag is the value of validity-status.
type ValidityStatusFlag struct{ Status datex2v3.ValidityStatusEnum }

// FlagName implements Flag.
func (ValidityStatusFlag) FlagName() string { return FlagValidityStatus }

func parseValidityStatus(v json.RawMessage) (Flag, error) {
	s, err := StringValue(v)
	if err != nil {
		return nil, err
	}
	st := datex2v3.ValidityStatusEnum(s)
	if !st.Valid() || st == datex2v3.ValidityStatusExtended {
		return nil, fmt.Errorf("%q is not a validity status", s)
	}
	return ValidityStatusFlag{st}, nil
}

// Converted sets the validity status of every record.
func (f ValidityStatusFlag) Converted(r *Run, p *datex2v3.Payload) {
	n := 0
	forEachRecord(p, func(_ *datex2v3.Situation, rec datex2v3.SituationRecordG) {
		base := rec.SituationRecordBase()
		if base.Validity.ValidityStatus.Value != f.Status {
			base.Validity.ValidityStatus = datex2v3.E(f.Status)
			n++
		}
	})
	if n > 0 {
		r.Add(diag.Issue{Code: CodeFlagApplied, Severity: diag.Info, Message: fmt.Sprintf("%s: set validityStatus %s on %d records", FlagValidityStatus, f.Status, n)})
	}
}

// RoadworksDurationFlag is the value of roadworks-duration.
type RoadworksDurationFlag struct {
	Duration datex2v3.RoadworksDurationEnum
}

// FlagName implements Flag.
func (RoadworksDurationFlag) FlagName() string { return FlagRoadworksDuration }

func parseRoadworksDuration(v json.RawMessage) (Flag, error) {
	s, err := StringValue(v)
	if err != nil {
		return nil, err
	}
	d := datex2v3.RoadworksDurationEnum(s)
	if !d.Valid() || d == datex2v3.RoadworksDurationExtended {
		return nil, fmt.Errorf("%q is not a roadworks duration", s)
	}
	return RoadworksDurationFlag{d}, nil
}

// Converted sets the duration of every roadworks record that has none.
func (f RoadworksDurationFlag) Converted(r *Run, p *datex2v3.Payload) {
	n := 0
	forEachRecord(p, func(_ *datex2v3.Situation, rec datex2v3.SituationRecordG) {
		rw, ok := rec.(datex2v3.RoadworksG)
		if !ok {
			return
		}
		if b := rw.RoadworksBase(); b.RoadworksDurationClassification.Value == "" {
			b.RoadworksDurationClassification = datex2v3.E(f.Duration)
			n++
		}
	})
	if n > 0 {
		r.Add(diag.Issue{Code: CodeFlagApplied, Severity: diag.Info, Message: fmt.Sprintf("%s: set roadworksDurationClassification %s on %d records", FlagRoadworksDuration, f.Duration, n)})
	}
}

// forEachRecord calls fn for every record and situation summary of a situation publication.
func forEachRecord(p *datex2v3.Payload, fn func(*datex2v3.Situation, datex2v3.SituationRecordG)) {
	pub, ok := p.Publication.(*datex2v3.SituationPublication)
	if !ok {
		return
	}
	for i := range pub.Situation {
		s := &pub.Situation[i]
		for _, rec := range s.SituationRecord {
			fn(s, rec)
		}
		if s.SituationSummary != nil {
			fn(s, s.SituationSummary)
		}
	}
}
