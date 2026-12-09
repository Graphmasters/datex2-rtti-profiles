package d2rt

import (
	"fmt"
	"strings"

	"github.com/Graphmasters/datex2-rtti-profiles/diag"
)

// Issue codes of the decoders and encoders.
const (
	CodeUnknownElement   diag.Code = "decode.unknown-element"
	CodeUnknownAttribute diag.Code = "decode.unknown-attribute"
	CodeUnknownProperty  diag.Code = "decode.unknown-property"
	CodeOrder            diag.Code = "decode.element-order"
	CodeUnknownClass     diag.Code = "decode.unknown-class"
	CodeMissingType      diag.Code = "decode.missing-xsi-type"
	CodeBadValue         diag.Code = "decode.bad-value"
	CodeFixedValue       diag.Code = "decode.fixed-value"
	CodeRepeated         diag.Code = "decode.repeated-element"
	CodeWrapper          diag.Code = "decode.wrapper"
	CodeMissing          diag.Code = "decode.missing"
)

type problems struct {
	issues []diag.Issue
	path   []string
}

func (p *problems) push(s string) { p.path = append(p.path, s) }
func (p *problems) pop()          { p.path = p.path[:len(p.path)-1] }

func (p *problems) add(code diag.Code, sev diag.Severity, line int, format string, args ...any) {
	p.issues = append(p.issues, diag.Issue{Code: code, Severity: sev, Line: line,
		Path: strings.Join(p.path, "/"), Message: fmt.Sprintf(format, args...)})
}

// missing reports the required members of a class that did not occur. present tells by field
// index whether a member occurred, even empty: an empty element is there.
func (p *problems) missing(m *typeMeta, present map[int]bool, line int, json bool) {
	for i, f := range m.fields {
		if !f.req || present[i] {
			continue
		}
		switch f.kind {
		case kScalar, kStruct, kIface, kRaw:
		default:
			continue // collectors, type names and fixed values
		}
		switch {
		case json:
			p.add(CodeMissing, diag.Error, line, "property %s is required", f.json)
		case f.attr:
			p.add(CodeMissing, diag.Error, line, "attribute %s is required", f.name.Local)
		case f.text:
			continue // the text content of a simple element is always there
		default:
			p.add(CodeMissing, diag.Error, line, "element %s is required", f.name.Local)
		}
	}
}
