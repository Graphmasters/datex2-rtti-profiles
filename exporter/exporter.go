// Package exporter converts DATEX II v3.7 situation publications into DATEX II v2 of a national
// profile. It writes "MDM Datenmodell für Baustellen" and is limited to its subject: roadworks,
// closures and the speed limits that belong to them.
//
// The export is not lossless. Whatever the profile cannot carry is reported: a loss that leaves the
// record true is a warning, and content that would change the meaning of a record when left out (a
// closure for lorries only, a recurring period) is an error. The output always conforms to the
// profile table that datex2v2/profile generates from the MDM schema: classes, members,
// cardinalities and enumeration values.
//
// The table does not know a rule that only the profile document has: ALERT-C is mandatory wherever
// location codes exist. The importer does not convert ALERT-C, so an MDM feed that went through v3.7
// comes back without it and does not conform to the document of 04-00-00.
//
// The exporter is the counterpart of package importer. Records the importer derived from MDM content
// go back into the record they came from, and the lane code comes from the extension in which the
// importer keeps it.
package exporter

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2/profile"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

// ErrFailed is wrapped by the error Export returns when the payload has errors under the policy
// "fail".
var ErrFailed = errors.New("exporter: the payload has errors")

// Exporter converts v3.7 payloads. It is immutable and safe for concurrent use.
type Exporter struct {
	cfg    Config
	target target
	mapper *d2rt.Mapper
}

// New builds an exporter.
func New(cfg Config) (*Exporter, error) {
	cfg, err := cfg.normalize()
	if err != nil {
		return nil, err
	}
	t, err := targetOf(cfg.Profile)
	if err != nil {
		return nil, err
	}
	m := d2rt.NewMapper(d2rt.RegistryOf(&datex2v3.Payload{}), d2rt.RegistryOf(&datex2v2.D2LogicalModel{}), []string{"d2"})
	t.rules(m)
	return &Exporter{cfg: cfg, target: t, mapper: m}, nil
}

// run is the state of one export.
type run struct {
	cfg  Config
	lang string
	rep  *diag.Report
	cur  *recordPlan // the record being converted; nil for the situation summary
}

func runOf(c *d2rt.MapCtx) *run {
	r, ok := c.State.(*run)
	if !ok {
		panic("exporter: the conversion state is not a *run") // Export always sets it
	}
	return r
}

// as returns the value a rule receives. Rules are registered per type, so the type always fits.
func as[T any](v reflect.Value) T {
	t, ok := v.Interface().(T)
	if !ok {
		panic(fmt.Sprintf("exporter: a rule received %s, not %T", v.Type(), t))
	}
	return t
}

func issuef(c *d2rt.MapCtx, code diag.Code, sev diag.Severity, format string, args ...any) {
	c.Add(code, sev, "%s", fmt.Sprintf(format, args...))
}

// Export converts a payload, which it does not change. It returns the document and the report. The
// error wraps ErrFailed when the payload has errors under the policy "fail"; the document is
// returned in that case too, but it lacks the content with errors and must not be published.
func (e *Exporter) Export(p *datex2v3.Payload) (*datex2v2.D2LogicalModel, *diag.Report, error) {
	rep := &diag.Report{Issues: []diag.Issue{}, Dropped: []diag.Dropped{}}
	src, ok := p.Publication.(*datex2v3.SituationPublication)
	if !ok {
		rep.Add(diag.Issue{Code: d2rt.CodeTypeMismatch, Severity: diag.Error, Path: "payload",
			Message: fmt.Sprintf("only a SituationPublication can be exported, not %T", p.Publication)})
		return nil, rep, fmt.Errorf("%w: it holds no SituationPublication", ErrFailed)
	}
	c := &d2rt.MapCtx{M: e.mapper, State: &run{cfg: e.cfg, lang: src.Lang, rep: rep}}
	c.Push("payload")
	v := c.Convert(reflect.ValueOf(src), reflect.TypeOf(datex2v2.SituationPublication{}))
	for _, i := range c.Issues {
		rep.Add(loss(i))
	}
	if !v.IsValid() {
		return nil, rep, fmt.Errorf("%w: it could not be converted", ErrFailed)
	}
	pub := as[*datex2v2.SituationPublication](v)
	doc := &datex2v2.D2LogicalModel{
		ExtensionName: datex2v3.Ptr(e.target.extensionName), ExtensionVersion: datex2v3.Ptr(e.target.extensionVersion),
		Exchange:           datex2v2.Exchange{SupplierIdentification: datex2v2.InternationalIdentifier{Country: pub.PublicationCreator.Country, NationalIdentifier: pub.PublicationCreator.NationalIdentifier}},
		PayloadPublication: pub,
	}
	e.dropErroneous(pub, rep)
	dropEmpty(pub, rep) // before the restriction, which would report the situation as an error
	if err := e.restrict(doc, rep); err != nil {
		return nil, rep, err
	}
	positions(pub, rep)
	e.dropErroneous(pub, rep)
	danglingCauses(src, pub, rep)
	dropEmpty(pub, rep)
	issues, err := profile.Check(doc, string(e.target.profile))
	if err != nil {
		return nil, rep, err
	}
	rep.Add(issues...)
	n := 0
	for _, i := range rep.Issues {
		if i.Severity == diag.Error {
			n++
		}
	}
	// Errors of the finished document fail the export under every policy: it does not conform.
	if len(issues) > 0 || n > 0 && e.cfg.OnError == OnErrorFail {
		return doc, rep, fmt.Errorf("%w: %d errors", ErrFailed, n)
	}
	return doc, rep, nil
}

// loss turns the errors of the mapper into warnings: it reports what has no place in v2, which for an
// export is a loss, not a failure. If v2 requires the member, the restriction to the profile reports
// the record. The validity is the exception: a period left out would widen when a record applies.
func loss(i diag.Issue) diag.Issue {
	if i.Severity == diag.Error && strings.HasPrefix(string(i.Code), "convert.") && !inValidity(i.Path) {
		i.Severity = diag.Warning
	}
	return i
}

func inValidity(path string) bool { return strings.Contains(path+"/", "/validityTimeSpecification/") }

// restrict removes what the profile does not allow. A record or situation removed as a whole is an
// error that names what it lacks, except the situation summary, which only repeats the records.
func (e *Exporter) restrict(doc *datex2v2.D2LogicalModel, rep *diag.Report) error {
	name := string(e.target.profile)
	before, err := profile.Check(doc, name)
	if err != nil {
		return err
	}
	type key struct{ situation, record string }
	why := map[key][]string{}
	for _, i := range before {
		if i.Code != d2rt.CodeMemberNotAllowed && i.Code != d2rt.CodeTooMany {
			k := key{i.SituationID, i.RecordID}
			why[k] = append(why[k], i.Path[strings.LastIndex(i.Path, "/")+1:]+": "+i.Message)
		}
	}
	summaries := map[key]bool{}
	if pub, ok := doc.PayloadPublication.(*datex2v2.SituationPublication); ok {
		for _, s := range pub.Situation {
			if o := overallSituation(&s); o != nil {
				summaries[key{s.ID, o.SituationRecordBase().ID}] = true
			}
		}
	}
	issues, err := profile.Restrict(doc, name)
	if err != nil {
		return err
	}
	for _, i := range issues {
		k := key{i.SituationID, i.RecordID}
		whole := i.Code == d2rt.CodeDroppedRecord || i.Code == d2rt.CodeDroppedSituation
		if whole && len(why[k]) > 0 {
			i.Message += " (" + strings.Join(why[k], "; ") + ")"
		}
		if whole && !summaries[k] || inValidity(i.Path) {
			i.Severity = diag.Error
		}
		rep.Add(i)
	}
	return nil
}

func overallSituation(s *datex2v2.Situation) datex2v2.SituationRecordG {
	if s.SituationExtension == nil || s.SituationExtension.SituationExtended == nil {
		return nil
	}
	return s.SituationExtension.SituationExtended.OverallSituation
}

// dropErroneous leaves out the records or situations with errors. Under the policy "fail" it does so
// too, since the document is then only returned for inspection, but lists nothing as dropped.
func (e *Exporter) dropErroneous(pub *datex2v2.SituationPublication, rep *diag.Report) {
	type key struct{ situation, record string }
	bad := map[key]bool{}
	listed := map[key]bool{}
	for _, d := range rep.Dropped {
		listed[key{d.SituationID, d.RecordID}] = true
	}
	for _, i := range rep.Issues {
		k := key{i.SituationID, i.RecordID}
		if e.cfg.OnError == OnErrorDropSituation {
			k.record = ""
		}
		if i.Severity != diag.Error || k.situation == "" || bad[k] {
			continue
		}
		bad[k] = true
		if e.cfg.OnError != OnErrorFail && !listed[k] {
			rep.Dropped = append(rep.Dropped, diag.Dropped{SituationID: k.situation, RecordID: k.record, Reason: string(i.Code) + ": " + i.Message})
		}
	}
	kept := pub.Situation[:0]
	for _, s := range pub.Situation {
		if bad[key{s.ID, ""}] {
			continue
		}
		records := s.SituationRecord[:0]
		for _, r := range s.SituationRecord {
			if !bad[key{s.ID, r.SituationRecordBase().ID}] {
				records = append(records, r)
			}
		}
		s.SituationRecord = records
		if o := overallSituation(&s); o != nil && bad[key{s.ID, o.SituationRecordBase().ID}] {
			s.SituationExtension = nil
		}
		kept = append(kept, s)
	}
	pub.Situation = kept
}

// positions reports records without any position: the schema allows a point or line that is empty.
func positions(pub *datex2v2.SituationPublication, rep *diag.Report) {
	for _, s := range pub.Situation {
		for _, r := range s.SituationRecord {
			b := r.SituationRecordBase()
			if !hasPosition(b.GroupOfLocations) {
				rep.Add(diag.Issue{Code: CodeNoPosition, Severity: diag.Error, SituationID: s.ID, RecordID: b.ID,
					Message: "the record has no position that the profile can carry"})
			}
		}
	}
}

func hasPosition(l any) bool {
	switch v := l.(type) {
	case *datex2v2.Point:
		return v.AlertCPoint != nil || v.PointAlongLinearElement != nil || v.PointByCoordinates != nil || v.PointExtension != nil
	case *datex2v2.Linear:
		return v.AlertCLinear != nil || v.LinearWithinLinearElement != nil || v.LinearExtension != nil
	case *datex2v2.NonOrderedLocationGroupByList:
		for _, m := range v.LocationContainedInGroup {
			if hasPosition(m) {
				return true
			}
		}
	}
	return false
}

// danglingCauses removes references to records of the payload that are not in the document. A
// reference to a record that the payload does not have either stays: it may be in another feed.
func danglingCauses(src *datex2v3.SituationPublication, pub *datex2v2.SituationPublication, rep *diag.Report) {
	gone := map[string]bool{}
	for _, s := range src.Situation {
		for _, r := range s.SituationRecord {
			gone[r.SituationRecordBase().ID] = true
		}
	}
	for _, s := range pub.Situation {
		for _, r := range s.SituationRecord {
			delete(gone, r.SituationRecordBase().ID)
		}
	}
	for i := range pub.Situation {
		s := &pub.Situation[i]
		for _, r := range s.SituationRecord {
			b := r.SituationRecordBase()
			if mc, ok := b.Cause.(*datex2v2.ManagedCause); ok && mc.ManagedCause != nil && gone[mc.ManagedCause.ID] {
				rep.Add(diag.Issue{Code: CodeReference, Severity: diag.Warning, SituationID: s.ID, RecordID: b.ID,
					Message: fmt.Sprintf("the cause, record %s, is not in the output; the reference is dropped", mc.ManagedCause.ID)})
				b.Cause = nil
			}
		}
	}
}

// dropEmpty removes situations without records; the profile requires one.
func dropEmpty(pub *datex2v2.SituationPublication, rep *diag.Report) {
	kept := pub.Situation[:0]
	for _, s := range pub.Situation {
		if len(s.SituationRecord) == 0 {
			reason := "no record is left that the profile can carry"
			rep.Add(diag.Issue{Code: CodeEmpty, Severity: diag.Warning, SituationID: s.ID, Message: "dropped: " + reason})
			rep.Dropped = append(rep.Dropped, diag.Dropped{SituationID: s.ID, Reason: reason})
			continue
		}
		kept = append(kept, s)
	}
	pub.Situation = kept
}
