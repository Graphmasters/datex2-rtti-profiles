package importer

import (
	"fmt"
	"strings"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
)

// idSet holds the situation and record ids seen so far, in input order, with the source each came
// from. Situation ids and record ids must each be unique across all inputs.
type idSet struct {
	dedupe     bool
	situations map[string]string
	records    map[string]string
	duplicated map[string]bool // record ids reported as duplicates (not deduplicated)
}

func newIDSet(dedupe bool) *idSet {
	return &idSet{dedupe: dedupe, situations: map[string]string{}, records: map[string]string{}, duplicated: map[string]bool{}}
}

// add registers an id; it returns where the id was seen before.
func add(seen map[string]string, id, source string) (string, bool) {
	if prev, ok := seen[id]; ok {
		return prev, true
	}
	seen[id] = source
	return "", false
}

// where names an earlier source in a message.
func where(prev, source string) string {
	switch {
	case prev == source && prev == "":
		return "earlier in the input"
	case prev == source:
		return "earlier in " + prev
	default:
		return "in " + prev
	}
}

// duplicate reports a duplicate id: dropped as a warning under deduplicate-ids, else an error.
func (s *idSet) duplicate(run *Run, i diag.Issue, kind, id, prev string) {
	i.Code = CodeDuplicateID
	if s.dedupe {
		reason := fmt.Sprintf("%s id %s is already used %s; flag %s keeps the first", kind, id, where(prev, run.source), FlagDeduplicateIDs)
		i.Severity, i.Message = diag.Warning, "dropped: "+reason
		run.Add(i)
		run.report.Dropped = append(run.report.Dropped, diag.Dropped{Source: run.source, SituationID: i.SituationID, RecordID: i.RecordID, Reason: reason})
		return
	}
	i.Severity = diag.Error
	i.Message = fmt.Sprintf("%s id %s is already used %s; ids must be unique (flag %s keeps the first)", kind, id, where(prev, run.source), FlagDeduplicateIDs)
	run.Add(i)
}

// uniqueV2 checks the ids of a decoded document against the earlier ones. Under deduplicate-ids it
// removes later situations and records with a known id before they are converted, so their
// content can raise no errors; a situation left without records is removed too.
func (s *idSet) uniqueV2(run *Run, doc *datex2v2.D2LogicalModel) {
	pub, ok := doc.PayloadPublication.(*datex2v2.SituationPublication)
	if !ok {
		return
	}
	kept := pub.Situation[:0]
	for i := range pub.Situation {
		sit := pub.Situation[i]
		path := fmt.Sprintf("d2LogicalModel/payloadPublication/situation[%d]", i+1)
		if prev, dup := add(s.situations, sit.ID, run.source); dup {
			s.duplicate(run, diag.Issue{Path: path, SituationID: sit.ID}, "situation", sit.ID, prev)
			if !s.dedupe {
				for _, r := range sit.SituationRecord {
					s.duplicated[r.SituationRecordBase().ID] = true // its derived records collide too
				}
				kept = append(kept, sit)
			}
			continue
		}
		recs := make([]datex2v2.SituationRecordG, 0, len(sit.SituationRecord))
		for j, r := range sit.SituationRecord {
			id := r.SituationRecordBase().ID
			if prev, dup := add(s.records, id, run.source); dup {
				s.duplicate(run, diag.Issue{Path: fmt.Sprintf("%s/situationRecord[%d]", path, j+1), SituationID: sit.ID, RecordID: id}, "record", id, prev)
				if s.dedupe {
					continue
				}
				s.duplicated[id] = true
			}
			recs = append(recs, r)
		}
		sit.SituationRecord = recs
		if x := sit.SituationExtension; x != nil && x.SituationExtended != nil && x.SituationExtended.OverallSituation != nil {
			id := x.SituationExtended.OverallSituation.SituationRecordBase().ID
			if prev, dup := add(s.records, id, run.source); dup {
				s.duplicate(run, diag.Issue{Path: path + "/situationExtension/situationExtended/overallSituation", SituationID: sit.ID, RecordID: id}, "record", id, prev)
				if s.dedupe {
					c := *x.SituationExtended
					c.OverallSituation = nil
					sit.SituationExtension = &datex2v2.SituationExtension{SituationExtended: &c, Any: x.Any, AnyJSON: x.AnyJSON}
				}
			}
		}
		if len(sit.SituationRecord) == 0 {
			reason := "no record is left after removing the duplicates"
			run.Add(diag.Issue{Code: CodeDuplicateID, Severity: diag.Warning, Path: path, SituationID: sit.ID, Message: "dropped: " + reason})
			run.report.Dropped = append(run.report.Dropped, diag.Dropped{Source: run.source, SituationID: sit.ID, Reason: reason})
			continue
		}
		kept = append(kept, sit)
	}
	pub.Situation = kept
}

// part is the converted publication of one source.
type part struct {
	run *Run
	pub *datex2v3.SituationPublication
}

// merge combines the publications of all sources into the first one: the situations in input
// order and the latest publication time. The header of the first publication is kept.
func merge(parts []part) (*datex2v3.Payload, *datex2v3.SituationPublication) {
	first := parts[0].pub
	fb := first.PayloadPublicationBase()
	for _, p := range parts[1:] {
		b := p.pub.PayloadPublicationBase()
		if b.PublicationTime.Time.After(fb.PublicationTime.Time) {
			fb.PublicationTime = b.PublicationTime
		}
		if b.Lang != fb.Lang {
			p.run.Add(diag.Issue{Code: CodeMerge, Severity: diag.Warning, Path: "payload/lang",
				Message: fmt.Sprintf("language %q differs from %q of the first input; texts without a language of their own are read as %q", b.Lang, fb.Lang, fb.Lang)})
		}
		if b.PublicationCreator.Country != fb.PublicationCreator.Country || b.PublicationCreator.NationalIdentifier != fb.PublicationCreator.NationalIdentifier {
			p.run.Add(diag.Issue{Code: CodeMerge, Severity: diag.Info, Path: "payload/publicationCreator",
				Message: fmt.Sprintf("publication creator %s %s differs; the output names %s %s of the first input",
					b.PublicationCreator.Country, b.PublicationCreator.NationalIdentifier, fb.PublicationCreator.Country, fb.PublicationCreator.NationalIdentifier)})
		}
		first.Situation = append(first.Situation, p.pub.Situation...)
	}
	return &datex2v3.Payload{Publication: first}, first
}

// derivedFrom returns the id of the record a derived record was made from, or "".
func derivedFrom(r datex2v3.SituationRecordG) string {
	b := r.SituationRecordBase()
	if b.Cause == nil || b.Cause.ManagedCause == nil {
		return ""
	}
	src := b.Cause.ManagedCause.ObjectReference.ID
	if !strings.HasPrefix(b.ID, src+"_") {
		return ""
	}
	return src
}

// uniqueDerived checks the ids of derived records, which exist only after the conversion, against
// all other record ids. The ids of the other records were checked before the conversion.
func (s *idSet) uniqueDerived(run *Run, pub *datex2v3.SituationPublication) {
	seen := map[string]string{}
	for _, sit := range pub.Situation {
		for _, r := range sit.SituationRecord {
			if derivedFrom(r) == "" {
				seen[r.SituationRecordBase().ID] = s.records[r.SituationRecordBase().ID]
			}
		}
		if sit.SituationSummary != nil {
			seen[sit.SituationSummary.SituationRecordBase().ID] = s.records[sit.SituationSummary.SituationRecordBase().ID]
		}
	}
	for i := range pub.Situation {
		sit := &pub.Situation[i]
		kept := sit.SituationRecord[:0]
		for j, r := range sit.SituationRecord {
			from := derivedFrom(r)
			if from == "" || s.duplicated[from] {
				kept = append(kept, r)
				continue
			}
			id := r.SituationRecordBase().ID
			if prev, dup := add(seen, id, ""); dup {
				s.duplicate(run, diag.Issue{Path: fmt.Sprintf("payload/situation[%d]/situationRecord[%d]", i+1, j+1), SituationID: sit.ID, RecordID: id},
					"derived record", id, prev)
				if s.dedupe {
					continue
				}
			}
			kept = append(kept, r)
		}
		sit.SituationRecord = kept
	}
}
