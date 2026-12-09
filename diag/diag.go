// Package diag holds the issues that decoding, importing and profile checks report.
package diag

import (
	"fmt"
	"strings"
)

// Severity of an issue.
type Severity int

// Severities. An Error makes the record (or the conversion) fail unless a flag waives it.
const (
	Info Severity = iota
	Warning
	Error
)

func (s Severity) String() string {
	switch s {
	case Info:
		return "info"
	case Warning:
		return "warning"
	case Error:
		return "error"
	}
	return fmt.Sprintf("severity(%d)", int(s))
}

// MarshalText writes the severity name.
func (s Severity) MarshalText() ([]byte, error) {
	if s < Info || s > Error {
		return nil, fmt.Errorf("diag: unknown severity %d", int(s))
	}
	return []byte(s.String()), nil
}

// UnmarshalText reads a severity name.
func (s *Severity) UnmarshalText(b []byte) error {
	for _, v := range []Severity{Info, Warning, Error} {
		if v.String() == string(b) {
			*s = v
			return nil
		}
	}
	return fmt.Errorf("diag: unknown severity %q", b)
}

// Code identifies the kind of an issue, e.g. "xml.unknown-element". Codes are stable; messages
// are not.
type Code string

// Issue is one finding.
type Issue struct {
	Code        Code     `json:"code"`
	Severity    Severity `json:"severity"`
	Source      string   `json:"source,omitempty"` // input document, when there are several
	Path        string   `json:"path,omitempty"`
	Line        int      `json:"line,omitempty"`
	SituationID string   `json:"situationId,omitempty"`
	RecordID    string   `json:"recordId,omitempty"`
	Message     string   `json:"message"`
	WaivedBy    string   `json:"waivedBy,omitempty"` // name of the flag that waived an error
}

func (i Issue) String() string {
	var b strings.Builder
	b.WriteString(i.Severity.String())
	b.WriteString(" ")
	b.WriteString(string(i.Code))
	if i.Source != "" {
		b.WriteString(" " + i.Source)
	}
	if i.Line > 0 {
		fmt.Fprintf(&b, " line %d", i.Line)
	}
	if i.Path != "" {
		b.WriteString(" " + i.Path)
	}
	if i.RecordID != "" {
		b.WriteString(" record " + i.RecordID)
	} else if i.SituationID != "" {
		b.WriteString(" situation " + i.SituationID)
	}
	b.WriteString(": " + i.Message)
	if i.WaivedBy != "" {
		b.WriteString(" (waived by " + i.WaivedBy + ")")
	}
	return b.String()
}

// Dropped names a situation or record that was left out of the output.
type Dropped struct {
	Source      string `json:"source,omitempty"` // input document, when there are several
	SituationID string `json:"situationId"`
	RecordID    string `json:"recordId,omitempty"`
	Reason      string `json:"reason"`
}

// Report collects the issues and drops of one run.
type Report struct {
	Issues  []Issue   `json:"issues"`
	Dropped []Dropped `json:"dropped"`
}

// Add appends issues.
func (r *Report) Add(issues ...Issue) { r.Issues = append(r.Issues, issues...) }

// HasErrors reports whether an issue is an error that no flag waived.
func (r *Report) HasErrors() bool { return HasErrors(r.Issues) }

// HasErrors reports whether one of the issues is an error that no flag waived.
func HasErrors(issues []Issue) bool {
	for _, i := range issues {
		if i.Severity == Error && i.WaivedBy == "" {
			return true
		}
	}
	return false
}
