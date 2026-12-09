package importer

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"sort"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
)

// Stage says when the hook of a flag runs.
type Stage int

// Stages, in run order.
const (
	// StageDecoded runs DecodedHook on the decoded v2.3 document, before the conversion.
	StageDecoded Stage = iota + 1
	// StageConverted runs ConvertedHook on the full v3.7 payload, before the profile restriction.
	StageConverted
)

// FlagSpec declares a flag: a per-feed switch that changes how the importer treats a feed.
type FlagSpec struct {
	Name  string // kebab-case, unique in a registry
	Usage string // one line for help texts
	Stage Stage  // when the flag's hook runs; flags whose effect is built into the rules have no hook
	Order int    // run order within the stage; flags of the same order run by name
	// Parse reads the flag's JSON value and returns an immutable flag. A configuration may give a
	// string flag as a bare string. A nil flag without error means the value switches the flag off.
	Parse func(value json.RawMessage) (Flag, error)
}

// Flag is a parsed flag value. A flag may implement DecodedHook, ConvertedHook and Waiver.
type Flag interface{ FlagName() string }

// DecodedHook changes the decoded v2.3 document.
type DecodedHook interface {
	Decoded(r *Run, doc *datex2v2.D2LogicalModel)
}

// ConvertedHook changes the converted v3.7 payload.
type ConvertedHook interface {
	Converted(r *Run, p *datex2v3.Payload)
}

// Waiver turns errors into accepted findings: a waived error stays in the report, marked with
// the flag's name, and no longer fails the import.
type Waiver interface {
	Waive(i diag.Issue) bool
}

// Registry is an immutable set of flag specifications.
type Registry struct {
	specs map[string]FlagSpec
}

var flagNamePattern = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

// Builtin returns the flags this module defines.
func Builtin() *Registry {
	r, err := (&Registry{}).With(builtinSpecs()...)
	if err != nil {
		panic(err) // the built-in specifications are checked by the tests
	}
	return r
}

// With returns a new registry with the specifications added. A duplicate or malformed name is an
// error; r itself does not change.
func (r *Registry) With(specs ...FlagSpec) (*Registry, error) {
	out := &Registry{specs: maps.Clone(r.specs)}
	if out.specs == nil {
		out.specs = map[string]FlagSpec{}
	}
	for _, s := range specs {
		if !flagNamePattern.MatchString(s.Name) {
			return nil, fmt.Errorf("importer: flag name %q is not kebab-case", s.Name)
		}
		if _, dup := out.specs[s.Name]; dup {
			return nil, fmt.Errorf("importer: flag %q is declared twice", s.Name)
		}
		if s.Parse == nil {
			return nil, fmt.Errorf("importer: flag %q has no Parse function", s.Name)
		}
		out.specs[s.Name] = s
	}
	return out, nil
}

// Specs returns the specifications, sorted by name.
func (r *Registry) Specs() []FlagSpec {
	out := make([]FlagSpec, 0, len(r.specs))
	for _, s := range r.specs {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// parse reads the configured flag values, in run order.
func (r *Registry) parse(values map[string]json.RawMessage) ([]Flag, error) {
	type entry struct {
		spec FlagSpec
		flag Flag
	}
	var entries []entry
	for name, v := range values {
		s, ok := r.specs[name]
		if !ok {
			return nil, fmt.Errorf("importer: unknown flag %q", name)
		}
		f, err := s.Parse(v)
		if err != nil {
			return nil, fmt.Errorf("importer: flag %s: %w", name, err)
		}
		if f == nil {
			continue // the value switches the flag off
		}
		if f.FlagName() != name {
			return nil, fmt.Errorf("importer: flag %s parses into a flag named %q", name, f.FlagName())
		}
		entries = append(entries, entry{s, f})
	}
	sort.Slice(entries, func(i, j int) bool {
		a, b := entries[i].spec, entries[j].spec
		if a.Stage != b.Stage {
			return a.Stage < b.Stage
		}
		if a.Order != b.Order {
			return a.Order < b.Order
		}
		return a.Name < b.Name
	})
	out := make([]Flag, len(entries))
	for i, e := range entries {
		out[i] = e.flag
	}
	return out, nil
}

// StringValue reads a flag value that is a JSON string.
func StringValue(v json.RawMessage) (string, error) {
	var s string
	if err := json.Unmarshal(v, &s); err != nil {
		return "", fmt.Errorf("want a string: %w", err)
	}
	return s, nil
}
