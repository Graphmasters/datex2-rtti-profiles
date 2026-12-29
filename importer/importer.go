package importer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2/profile"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3/rtti"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

// ErrFailed is returned (wrapped) by Import when the input has errors that no flag waived and the
// error policy is "fail".
var ErrFailed = errors.New("importer: the input has errors")

// LocationResolver turns v2 locations that carry no coordinates (reference markers, location
// tables) into v3.7 locations. The importer calls it for records whose converted location has no
// coordinates. A nil result keeps the converted location.
type LocationResolver interface {
	ResolveLocation(ctx context.Context, src datex2v2.GroupOfLocationsG) (datex2v3.LocationReferenceG, error)
}

type options struct {
	registry *Registry
	full     bool
	resolver LocationResolver
}

// Option configures New.
type Option func(*options)

// WithRegistry uses a flag registry other than Builtin, e.g. Builtin().With(myFlags...).
func WithRegistry(r *Registry) Option { return func(o *options) { o.registry = r } }

// WithFullModel keeps the full DATEX II v3.7 model; by default the output is restricted to the
// RTTI profile (datex2v3/rtti).
func WithFullModel() Option { return func(o *options) { o.full = true } }

// WithLocationResolver sets a resolver for locations without coordinates.
func WithLocationResolver(lr LocationResolver) Option { return func(o *options) { o.resolver = lr } }

// Importer converts DATEX II v2 documents of one feed into DATEX II v3.7. It is built once per
// configuration and is safe for concurrent use.
type Importer struct {
	cfg      Config
	flags    []Flag
	byName   map[string]Flag
	mapper   *d2rt.Mapper
	full     bool
	resolver LocationResolver
}

// New checks the configuration and builds an importer. An unknown profile, flag or flag value is
// an error.
func New(cfg Config, opts ...Option) (*Importer, error) {
	o := options{registry: Builtin()}
	for _, opt := range opts {
		opt(&o)
	}
	cfg, err := cfg.normalize()
	if err != nil {
		return nil, err
	}
	flags, err := o.registry.parse(cfg.Flags)
	if err != nil {
		return nil, err
	}
	im := &Importer{cfg: cfg, flags: flags, byName: map[string]Flag{}, full: o.full, resolver: o.resolver}
	for _, f := range flags {
		im.byName[f.FlagName()] = f
	}
	im.mapper = newMapper(cfg.Profile)
	return im, nil
}

// Config returns the normalized configuration.
func (im *Importer) Config() Config { return im.cfg }

// Run is the state of one import. Flag hooks receive it.
type Run struct {
	ctx     context.Context
	im      *Importer
	report  *diag.Report
	mc      *d2rt.MapCtx
	derived []datex2v3.SituationRecordG // records derived while converting the current record
	lang    string
	source  string         // name of the input document when there are several
	summary bool           // converting an overall situation: no derived records
	aliased map[string]int // uses of each alias of flag srs-name-aliases

	// derivedOf holds the id of the source record of every derived record.
	derivedOf map[datex2v3.SituationRecordG]string

	// closureCauses holds the ids of the current situation's records that one of its closure
	// records names as its cause.
	closureCauses map[string]bool
}

// Config returns the importer's configuration.
func (r *Run) Config() Config { return r.im.cfg }

// Flag returns the configured flag of that name.
func (r *Run) Flag(name string) (Flag, bool) {
	f, ok := r.im.byName[name]
	return f, ok
}

// Add reports an issue. Issues of one input document carry its source name when an import has
// several.
func (r *Run) Add(i diag.Issue) {
	if i.Source == "" {
		i.Source = r.source
	}
	r.report.Add(i)
}

// Source is one input document of ImportAll. Name identifies it in the report (e.g. a file name).
type Source struct {
	Name   string
	Reader io.Reader
}

// Import reads one v2 document and returns the v3.7 payload and the report. The error is set
// when the input is not a readable v2 document, and (wrapping ErrFailed) when it has unwaived
// errors under the "fail" policy; the payload and the report are returned in that case too.
// Under "drop-situation" and "drop-record", the situations or records with errors are left out and
// listed in the report.
func (im *Importer) Import(ctx context.Context, in io.Reader) (*datex2v3.Payload, *diag.Report, error) {
	return im.ImportAll(ctx, Source{Reader: in})
}

// ImportAll reads several v2 documents of the same profile and returns one v3.7 payload with
// the situations of all of them, in input order. The payload keeps the header of the first
// document and the latest publication time.
//
// Situation ids and record ids must be unique across all documents (and within each); a
// duplicate is an error. Flag deduplicate-ids keeps the first situation or record with an id and
// drops the later ones before they are converted. Errors are handled as by Import.
func (im *Importer) ImportAll(ctx context.Context, sources ...Source) (*datex2v3.Payload, *diag.Report, error) {
	rep := &diag.Report{Issues: []diag.Issue{}, Dropped: []diag.Dropped{}}
	if len(sources) == 0 {
		return nil, rep, errors.New("importer: no input")
	}
	_, dedupe := im.byName[FlagDeduplicateIDs]
	ids := newIDSet(dedupe)
	runs := make([]*Run, len(sources))
	docs := make([]*datex2v2.D2LogicalModel, len(sources))
	names := map[string]bool{}
	for i, src := range sources {
		run := &Run{ctx: ctx, im: im, report: rep}
		if len(sources) > 1 {
			run.source = nameOr(src.Name, "input")
			if names[run.source] {
				run.source = fmt.Sprintf("%s#%d", run.source, i+1) // the same document given twice
			}
			names[run.source] = true
		}
		doc, issues, err := datex2v2.DecodeXML(src.Reader)
		for _, is := range issues {
			run.Add(is)
		}
		if err != nil {
			if run.source != "" {
				return nil, rep, fmt.Errorf("importer: %s: %w", run.source, err)
			}
			return nil, rep, fmt.Errorf("importer: %w", err)
		}
		im.checkDeclared(run, doc)
		im.checkConformance(run, doc)
		for _, f := range im.flags {
			if h, ok := f.(DecodedHook); ok {
				h.Decoded(run, doc)
			}
		}
		ids.uniqueV2(run, doc)
		runs[i], docs[i] = run, doc
	}
	parts := make([]part, 0, len(sources))
	for i, doc := range docs {
		payload := im.convert(runs[i], doc)
		if payload == nil {
			im.waive(rep)
			return nil, rep, fmt.Errorf("%w: %s", ErrFailed, nameOr(runs[i].source, "the input")+" could not be converted")
		}
		parts = append(parts, part{run: runs[i], pub: payload})
	}
	payload, pub := merge(parts)
	run := &Run{ctx: ctx, im: im, report: rep}
	for _, r := range runs {
		for alias, n := range r.aliased {
			if run.aliased == nil {
				run.aliased = map[string]int{}
			}
			run.aliased[alias] += n
		}
	}
	ids.uniqueDerived(run, pub)
	im.waive(rep)
	switch im.cfg.OnError {
	case OnErrorDropSituation:
		dropErroneous(payload, rep)
	case OnErrorDropRecord:
		dropErroneousRecords(payload, rep, runs)
	default:
	}
	for _, f := range im.flags {
		if h, ok := f.(ConvertedHook); ok {
			h.Converted(run, payload)
		}
	}
	if !im.full {
		rep.Add(rtti.Restrict(payload)...)
	}
	im.waive(rep)
	if im.cfg.OnError == OnErrorFail && rep.HasErrors() {
		return payload, rep, fmt.Errorf("%w: %d errors", ErrFailed, countErrors(rep.Issues))
	}
	return payload, rep, nil
}

func nameOr(name, fallback string) string {
	if name == "" {
		return fallback
	}
	return name
}

// checkDeclared compares the profile a document declares with the configured one.
func (im *Importer) checkDeclared(run *Run, doc *datex2v2.D2LogicalModel) {
	name, version := "", ""
	if doc.ExtensionName != nil {
		name = *doc.ExtensionName
	}
	if doc.ExtensionVersion != nil {
		version = *doc.ExtensionVersion
	}
	if name == "" {
		return // the profiles make the declaration optional
	}
	want, ok := declaredExtension[im.cfg.Profile]
	if !ok || !slices.Contains(want.names, name) || version != "" && version != want.version {
		run.Add(diag.Issue{Code: CodeConfig, Severity: diag.Warning, Path: "d2LogicalModel",
			Message: fmt.Sprintf("the document declares extension %q %q, the configuration says %s", name, version, im.cfg.Profile)})
	}
}

// checkConformance reports, as warnings, what a document uses outside the configured profile.
// The content is still converted where the union model allows it.
func (im *Importer) checkConformance(run *Run, doc *datex2v2.D2LogicalModel) {
	issues, err := profile.Check(doc, string(im.cfg.Profile))
	if err != nil {
		run.Add(diag.Issue{Code: CodeConfig, Severity: diag.Warning, Message: err.Error()})
		return
	}
	for _, i := range issues {
		i.Code = diag.Code("input." + strings.TrimPrefix(string(i.Code), "profile."))
		i.Severity = diag.Warning
		i.Path = "d2LogicalModel/" + i.Path
		i.Message += " in " + string(im.cfg.Profile)
		run.Add(i)
	}
}

// waive marks the errors a waiver flag accepts.
func (im *Importer) waive(rep *diag.Report) {
	for i := range rep.Issues {
		is := &rep.Issues[i]
		if is.Severity != diag.Error || is.WaivedBy != "" {
			continue
		}
		for _, f := range im.flags {
			if w, ok := f.(Waiver); ok && w.Waive(*is) {
				is.WaivedBy = f.FlagName()
				break
			}
		}
	}
}

// dropErroneous removes the situations with unwaived errors from the payload. Errors outside any
// situation (from the decoder) stay in the report and drop nothing.
func dropErroneous(p *datex2v3.Payload, rep *diag.Report) {
	bad := map[string]string{}
	for _, i := range rep.Issues {
		if i.Severity == diag.Error && i.WaivedBy == "" && i.SituationID != "" {
			if _, seen := bad[i.SituationID]; !seen {
				bad[i.SituationID] = string(i.Code) + ": " + i.Message
			}
		}
	}
	pub, ok := p.Publication.(*datex2v3.SituationPublication)
	if !ok || len(bad) == 0 {
		return
	}
	kept := pub.Situation[:0]
	for _, s := range pub.Situation {
		if reason, drop := bad[s.ID]; drop {
			rep.Dropped = append(rep.Dropped, diag.Dropped{SituationID: s.ID, Reason: reason})
			continue
		}
		kept = append(kept, s)
	}
	pub.Situation = kept
}

// dropErroneousRecords removes the records with unwaived errors from the payload, with the records
// derived from them, and the situations left without a record. An error of a situation outside its
// records removes the situation. Errors outside any situation (from the decoder) stay in the
// report and drop nothing.
func dropErroneousRecords(p *datex2v3.Payload, rep *diag.Report, runs []*Run) {
	type key struct{ situation, record string } // no record: the situation itself
	bad, touched := map[key]bool{}, map[string]bool{}
	for _, i := range rep.Issues {
		k := key{i.SituationID, i.RecordID}
		if i.Severity != diag.Error || i.WaivedBy != "" || i.SituationID == "" || bad[k] {
			continue
		}
		bad[k], touched[i.SituationID] = true, true
		rep.Dropped = append(rep.Dropped, diag.Dropped{Source: i.Source, SituationID: i.SituationID, RecordID: i.RecordID, Reason: string(i.Code) + ": " + i.Message})
	}
	pub, ok := p.Publication.(*datex2v3.SituationPublication)
	if !ok || len(bad) == 0 {
		return
	}
	derivedOf := func(r datex2v3.SituationRecordG) string {
		for _, run := range runs {
			if id, ok := run.derivedOf[r]; ok {
				return id
			}
		}
		return ""
	}
	kept := pub.Situation[:0]
	for _, s := range pub.Situation {
		if bad[key{s.ID, ""}] {
			continue
		}
		s.SituationRecord = slices.DeleteFunc(s.SituationRecord, func(r datex2v3.SituationRecordG) bool {
			id := r.SituationRecordBase().ID
			if bad[key{s.ID, id}] {
				return true
			}
			from := derivedOf(r)
			if from == "" || !bad[key{s.ID, from}] {
				return false
			}
			rep.Dropped = append(rep.Dropped, diag.Dropped{SituationID: s.ID, RecordID: id, Reason: "derived from record " + from + ", which has errors"})
			return true
		})
		if s.SituationSummary != nil && bad[key{s.ID, s.SituationSummary.SituationRecordBase().ID}] {
			s.SituationSummary = nil
		}
		if touched[s.ID] && len(s.SituationRecord) == 0 {
			rep.Dropped = append(rep.Dropped, diag.Dropped{SituationID: s.ID, Reason: "no record is left without errors"})
			continue
		}
		kept = append(kept, s)
	}
	pub.Situation = kept
}

func countErrors(issues []diag.Issue) int {
	n := 0
	for _, i := range issues {
		if i.Severity == diag.Error && i.WaivedBy == "" {
			n++
		}
	}
	return n
}
