package d2rt

import (
	"encoding"
	"encoding/xml"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"

	"github.com/Graphmasters/datex2-rtti-profiles/diag"
)

// Issue codes of the mapper.
const (
	CodeUnmapped          diag.Code = "convert.unmapped-member"
	CodeDroppedMember     diag.Code = "convert.dropped-member"
	CodeDroppedExtension  diag.Code = "convert.dropped-extension"
	CodeCardinality       diag.Code = "convert.cardinality"
	CodeConvertEnum       diag.Code = "convert.enum-value"
	CodeTypeMismatch      diag.Code = "convert.type-mismatch"
	CodeUnknownClassValue diag.Code = "convert.unknown-class"
)

// MapRule changes how the mapper converts one source class. Rules of a class apply to its
// subclasses as well; a subclass rule overrides a member mapping of its base class.
type MapRule struct {
	// Target returns the target struct type for a source value (a pointer to the source struct);
	// nil, or a nil result, keeps the target class of the same local name.
	Target func(c *MapCtx, src reflect.Value) reflect.Type
	// Members maps source member names to target member names. An empty target name means the
	// member is handled by After.
	Members map[string]string
	// Drop lists source members that have no target; each dropped value is reported.
	Drop map[string]Drop
	// After runs once the members are copied, base class rules first. src and dst are pointers to
	// the source and target structs.
	After func(c *MapCtx, src, dst reflect.Value)
	// Raw, on a rule of an extension type, reports whether a rule of the owning class reads the raw
	// XML element e of the slot. Such an element is not reported as dropped; the rule that reads it
	// reports its own findings.
	Raw func(c *MapCtx, e RawElement) bool
}

// Drop describes a source member without target.
type Drop struct {
	Severity diag.Severity
	Reason   string
}

// Mapper converts values of the types of one registry (From) into the types of another (To) by
// their DATEX II names: a struct becomes the target class of the same local name, and a member is
// copied into the target member of the same local name. Rules override both. A Mapper is
// immutable once built and safe for concurrent use.
type Mapper struct {
	From, To *Registry
	rules    map[reflect.Type][]*MapRule
	literals map[reflect.Type]map[string]string
	byLocal  map[string]*Class
}

// NewMapper returns a mapper. prefer orders the target namespaces for local class names that
// several target namespaces declare.
func NewMapper(from, to *Registry, prefer []string) *Mapper {
	m := &Mapper{From: from, To: to, rules: map[reflect.Type][]*MapRule{}, literals: map[reflect.Type]map[string]string{}, byLocal: map[string]*Class{}}
	rank := func(p string) int {
		for i, x := range prefer {
			if x == p {
				return i
			}
		}
		return len(prefer)
	}
	for _, c := range to.byType {
		if prev, ok := m.byLocal[c.Name.Local]; !ok || rank(c.Prefix) < rank(prev.Prefix) {
			m.byLocal[c.Name.Local] = c
		}
	}
	return m
}

// SkipTarget, returned by MapRule.Target, leaves the value out; the rule reports why.
var SkipTarget = reflect.TypeOf(struct{ skip bool }{})

// Rule adds a rule for the source struct type of v (a struct value or a pointer to one). Several
// rules of one type apply in the order they were added.
func (m *Mapper) Rule(v any, r MapRule) {
	t := reflect.TypeOf(v)
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	m.rules[t] = append(m.rules[t], &r)
}

// Literals renames literals of the source enumeration type of v.
func (m *Mapper) Literals(v any, renames map[string]string) {
	m.literals[reflect.TypeOf(v)] = renames
}

// TargetClass returns the target struct type of the class with the local name, or nil.
func (m *Mapper) TargetClass(local string) reflect.Type {
	if c := m.byLocal[local]; c != nil {
		return c.Type
	}
	return nil
}

// MapCtx is the state of one conversion run.
type MapCtx struct {
	M                     *Mapper
	Issues                []diag.Issue
	SituationID, RecordID string
	State                 any // owned by the caller, e.g. the importer's flags
	path                  []string
}

// Push adds a step to the path of reported issues; Pop removes it.
func (c *MapCtx) Push(step string) { c.path = append(c.path, step) }

// Pop removes the last path step.
func (c *MapCtx) Pop() { c.path = c.path[:len(c.path)-1] }

// Path returns the current path.
func (c *MapCtx) Path() string { return strings.Join(c.path, "/") }

// Add reports an issue at the current path.
func (c *MapCtx) Add(code diag.Code, sev diag.Severity, format string, args ...any) {
	c.Issues = append(c.Issues, diag.Issue{Code: code, Severity: sev, Path: c.Path(),
		SituationID: c.SituationID, RecordID: c.RecordID, Message: fmt.Sprintf(format, args...)})
}

// Convert converts a source struct (or a pointer to one, or a polymorphic interface value) into
// a target value of type to: a struct type or a polymorphic interface type. It returns a pointer
// to the new target struct, or an invalid value when nothing could be converted.
func (c *MapCtx) Convert(src reflect.Value, to reflect.Type) reflect.Value {
	sv, ok := c.concrete(src)
	if !ok {
		return reflect.Value{}
	}
	sv = addressable(sv)
	var dt reflect.Type
	if to.Kind() == reflect.Interface {
		dt = c.target(sv)
		if dt == SkipTarget {
			return reflect.Value{}
		}
		if dt == nil {
			c.Add(CodeTypeMismatch, diag.Error, "no target class for %s", sv.Type().Name())
			return reflect.Value{}
		}
		if cl := c.M.To.byType[dt]; cl != nil && cl.Abstract {
			c.Add(CodeTypeMismatch, diag.Error, "%s would become the abstract class %s", sv.Type().Name(), dt.Name())
			return reflect.Value{}
		}
		if !reflect.PointerTo(dt).Implements(to) {
			c.Add(CodeTypeMismatch, diag.Error, "%s does not fit %s", dt.Name(), strings.TrimSuffix(to.Name(), "G"))
			return reflect.Value{}
		}
	} else {
		dt = to
		r := c.ruleTarget(sv)
		if r == SkipTarget {
			return reflect.Value{}
		}
		if r != nil && r != dt {
			c.Add(CodeTypeMismatch, diag.Error, "%s must become %s here, not %s", sv.Type().Name(), dt.Name(), r.Name())
			return reflect.Value{}
		}
	}
	return c.structure(sv, dt)
}

// concrete returns the source struct behind pointers and interfaces.
func (c *MapCtx) concrete(src reflect.Value) (reflect.Value, bool) {
	for src.IsValid() && (src.Kind() == reflect.Interface || src.Kind() == reflect.Pointer) {
		if src.IsNil() {
			return reflect.Value{}, false
		}
		src = src.Elem()
	}
	if !src.IsValid() || src.Kind() != reflect.Struct {
		return reflect.Value{}, false
	}
	if i, ok := c.M.From.unknownOf[src.Type()]; ok {
		xsi, _ := src.FieldByName("Unknown").FieldByName("XSIType").Interface().(xml.Name) //nolint:errcheck // always an xml.Name
		c.Add(CodeUnknownClassValue, diag.Error, "unknown class %s in place of %s", xsi.Local, i.Declared.Name.Local)
		return reflect.Value{}, false
	}
	return src, true
}

// chain returns the struct type and its base classes, the type itself first.
func chain(t reflect.Type) []reflect.Type {
	var out []reflect.Type
	for {
		out = append(out, t)
		if t.NumField() == 0 {
			return out
		}
		f := t.Field(0)
		if !f.Anonymous || f.Type.Kind() != reflect.Struct {
			return out
		}
		if _, tagged := f.Tag.Lookup("d2"); tagged {
			return out
		}
		t = f.Type
	}
}

// rules returns the rules of a type and its base classes: the type's own first, each type's in
// the order they were added.
func (c *MapCtx) rules(t reflect.Type) []*MapRule {
	var out []*MapRule
	for _, x := range chain(t) {
		out = append(out, c.M.rules[x]...)
	}
	return out
}

// afterOrder returns the rules of a type and its base classes for running After: base classes
// first, each type's in the order they were added.
func (c *MapCtx) afterOrder(t reflect.Type) []*MapRule {
	ch := chain(t)
	var out []*MapRule
	for i := len(ch) - 1; i >= 0; i-- {
		out = append(out, c.M.rules[ch[i]]...)
	}
	return out
}

func (c *MapCtx) ruleTarget(sv reflect.Value) reflect.Type {
	for _, r := range c.rules(sv.Type()) {
		if r.Target != nil {
			if t := r.Target(c, sv.Addr()); t != nil {
				return t
			}
		}
	}
	return nil
}

// addressable returns v or an addressable copy of it.
func addressable(v reflect.Value) reflect.Value {
	if v.CanAddr() {
		return v
	}
	p := reflect.New(v.Type())
	p.Elem().Set(v)
	return p.Elem()
}

func (c *MapCtx) target(sv reflect.Value) reflect.Type {
	if t := c.ruleTarget(sv); t != nil {
		return t
	}
	if cl := c.M.From.byType[sv.Type()]; cl != nil {
		return c.M.TargetClass(cl.Name.Local)
	}
	return nil
}

// structure copies the members of the source struct sv into a new target struct of type dt.
func (c *MapCtx) structure(sv reflect.Value, dt reflect.Type) reflect.Value {
	sv = addressable(sv)
	sm, err := c.M.From.meta(sv.Type())
	if err != nil {
		c.Add(CodeTypeMismatch, diag.Error, "%v", err)
		return reflect.Value{}
	}
	dm, err := c.M.To.meta(dt)
	if err != nil {
		c.Add(CodeTypeMismatch, diag.Error, "%v", err)
		return reflect.Value{}
	}
	rules := c.rules(sv.Type())
	dst := reflect.New(dt)
	for _, f := range sm.fields {
		switch f.kind {
		case kFixed, kXSIType, kJSONKey:
			continue
		}
		fv := sv.FieldByIndex(f.index)
		if skipEmpty(f, fv) {
			continue
		}
		name := f.name.Local
		if f.kind == kAny || f.kind == kAnyJSON || f.kind == kRaw {
			c.Push(f.goName)
			c.Add(CodeDroppedExtension, diag.Warning, "content outside the model dropped")
			c.Pop()
			continue
		}
		target, handled := name, false
		var drop *Drop
		for _, r := range rules {
			if t, ok := r.Members[name]; ok {
				target, handled = t, true
				break
			}
			if d, ok := r.Drop[name]; ok {
				drop, handled = &d, true
				break
			}
		}
		c.Push(name)
		switch {
		case drop != nil:
			c.Add(CodeDroppedMember, drop.Severity, "%s dropped: %s", name, drop.Reason)
		case handled && target == "":
		case f.text:
			if dm.text < 0 {
				c.Add(CodeUnmapped, diag.Error, "no target for the text of %s", sv.Type().Name())
			} else {
				c.assign(dm.fields[dm.text], dst.Elem().FieldByIndex(dm.fields[dm.text].index), f, fv)
			}
		case isExtensionField(c.M.From, f):
			c.extension(fv)
		default:
			df := findMember(dm, target, f.attr)
			if df == nil {
				c.Add(CodeUnmapped, diag.Error, "%s.%s has no counterpart in %s", sv.Type().Name(), name, dt.Name())
			} else {
				c.assign(df, dst.Elem().FieldByIndex(df.index), f, fv)
			}
		}
		c.Pop()
	}
	for _, r := range c.afterOrder(sv.Type()) {
		if r.After != nil {
			r.After(c, sv.Addr(), dst)
		}
	}
	return dst
}

// skipEmpty reports whether a source member is absent. Required numbers and booleans are never
// absent: their zero value was written.
func skipEmpty(f *fieldMeta, v reflect.Value) bool {
	if !empty(v) {
		return false
	}
	if f.kind == kScalar && !f.ptr && !f.slice {
		switch v.Kind() {
		case reflect.Bool, reflect.Int, reflect.Int32, reflect.Int64, reflect.Float32, reflect.Float64:
			return false
		default:
		}
	}
	return true
}

// unread counts the raw elements of an extension slot that no rule reads (MapRule.Raw).
func (c *MapCtx) unread(rules []*MapRule, raw reflect.Value) int {
	els, ok := raw.Interface().([]RawElement)
	if !ok {
		return raw.Len()
	}
	n := 0
	for _, e := range els {
		read := false
		for _, r := range rules {
			if r.Raw != nil && r.Raw(c, e) {
				read = true
				break
			}
		}
		if !read {
			n++
		}
	}
	return n
}

func findMember(dm *typeMeta, name string, attr bool) *fieldMeta {
	for _, f := range dm.fields {
		if f.name.Local == name && f.attr == attr && f.kind != kFixed {
			return f
		}
	}
	return nil
}

// isExtensionField reports whether a member is an extension slot: a typed extension type or a
// struct that only collects raw content.
func isExtensionField(r *Registry, f *fieldMeta) bool {
	if f.kind != kStruct {
		return false
	}
	if _, ok := r.exts[f.elem]; ok {
		return true
	}
	m, err := r.meta(f.elem)
	if err != nil {
		return false
	}
	for _, x := range m.fields {
		if x.kind != kAny && x.kind != kAnyJSON {
			return false
		}
	}
	return len(m.fields) > 0
}

// extension reports the content of an extension slot. Rules of the extension type mark typed
// members as handled (Members with an empty target, read by a rule of the owning class) or
// dropped.
func (c *MapCtx) extension(v reflect.Value) {
	sv, ok := c.concrete(v)
	if !ok {
		return
	}
	m, err := c.M.From.meta(sv.Type())
	if err != nil {
		return
	}
	rules := c.rules(sv.Type())
	for _, f := range m.fields {
		fv := sv.FieldByIndex(f.index)
		if empty(fv) {
			continue
		}
		if f.kind == kAny {
			if n := c.unread(rules, fv); n > 0 {
				c.Add(CodeDroppedExtension, diag.Warning, "extension content outside the model dropped: %d elements", n)
			}
			continue
		}
		if f.kind == kAnyJSON {
			c.Add(CodeDroppedExtension, diag.Warning, "extension content outside the model dropped")
			continue
		}
		name := f.name.Local
		c.Push(name)
		handled := false
		for _, r := range rules {
			if t, ok := r.Members[name]; ok && t == "" {
				handled = true
				break
			}
			if d, ok := r.Drop[name]; ok {
				c.Add(CodeDroppedMember, d.Severity, "%s dropped: %s", name, d.Reason)
				handled = true
				break
			}
		}
		if !handled {
			c.Add(CodeUnmapped, diag.Error, "extension %s has no counterpart", name)
		}
		c.Pop()
	}
}

// assign converts the source member value sv (described by sf) into the target member dv.
func (c *MapCtx) assign(df *fieldMeta, dv reflect.Value, sf *fieldMeta, sv reflect.Value) {
	var items []reflect.Value
	switch {
	case sf.slice:
		for i := 0; i < sv.Len(); i++ {
			items = append(items, sv.Index(i))
		}
	case sf.ptr:
		items = append(items, sv.Elem())
	default:
		items = append(items, sv)
	}
	if !df.slice && len(items) > 1 {
		c.Add(CodeCardinality, diag.Error, "%d values, the target allows one; kept the first", len(items))
		items = items[:1]
	}
	for i, it := range items {
		if sf.slice && len(items) > 1 {
			c.path[len(c.path)-1] = fmt.Sprintf("%s[%d]", sf.name.Local, i+1)
		}
		v, ok := c.value(df, sf, it)
		if !ok {
			continue
		}
		switch {
		case df.slice:
			dv.Set(reflect.Append(dv, v))
		case df.ptr:
			p := reflect.New(df.elem)
			p.Elem().Set(v)
			dv.Set(p)
		default:
			dv.Set(v)
		}
	}
	if sf.slice && len(items) > 1 {
		c.path[len(c.path)-1] = sf.name.Local
	}
}

// value converts one source item into a value of the target member's element type: for
// polymorphic members a pointer to the target struct, otherwise the element value itself.
func (c *MapCtx) value(df, sf *fieldMeta, sv reflect.Value) (reflect.Value, bool) {
	switch df.kind {
	case kIface:
		if sf.kind != kIface && sf.kind != kStruct {
			c.Add(CodeTypeMismatch, diag.Error, "a value cannot become class %s", df.elem.Name())
			return reflect.Value{}, false
		}
		p := c.Convert(sv, df.elem)
		return p, p.IsValid()
	case kStruct:
		if sf.kind == kScalar {
			return c.textStruct(df.elem, sv)
		}
		p := c.Convert(sv, df.elem)
		if !p.IsValid() {
			return reflect.Value{}, false
		}
		return p.Elem(), true
	case kScalar:
		if tv, ok := c.textOf(sf, sv); ok {
			return c.Scalar(tv, df.elem)
		}
		if sf.kind != kScalar {
			c.Add(CodeTypeMismatch, diag.Error, "a structure cannot become a value of type %s", df.elem.Name())
			return reflect.Value{}, false
		}
		return c.Scalar(sv, df.elem)
	default:
		c.Add(CodeTypeMismatch, diag.Error, "unsupported target member")
		return reflect.Value{}, false
	}
}

// textStruct converts a scalar into a struct with a text field, e.g. an extensible enumeration.
func (c *MapCtx) textStruct(t reflect.Type, sv reflect.Value) (reflect.Value, bool) {
	m, err := c.M.To.meta(t)
	if err != nil || m.text < 0 {
		c.Add(CodeTypeMismatch, diag.Error, "a value cannot become a %s", t.Name())
		return reflect.Value{}, false
	}
	tf := m.fields[m.text]
	v, ok := c.Scalar(sv, tf.elem)
	if !ok {
		return reflect.Value{}, false
	}
	out := reflect.New(t).Elem()
	out.FieldByIndex(tf.index).Set(v)
	return out, true
}

// extendedLiteral marks a v3 enumeration value whose real value is in the attribute _extendedValue.
const extendedLiteral = "_extended"

// textOf returns the text of a struct that holds one, e.g. an extensible enumeration: for an
// extended value its extended text, as the target has no extension marker.
func (c *MapCtx) textOf(sf *fieldMeta, sv reflect.Value) (reflect.Value, bool) {
	if sf.kind != kStruct {
		return reflect.Value{}, false
	}
	m, err := c.M.From.meta(sf.elem)
	if err != nil || m.text < 0 {
		return reflect.Value{}, false
	}
	sv = reflect.Indirect(sv)
	v := sv.FieldByIndex(m.fields[m.text].index)
	if v.Kind() == reflect.String && v.String() == extendedLiteral {
		if i, ok := m.byAttr["_extendedValue"]; ok {
			return sv.FieldByIndex(m.fields[i].index), true
		}
	}
	return v, true
}

type validator interface{ Valid() bool }

// Scalar converts a scalar source value into the scalar type t. Enumeration literals are renamed
// as configured and checked against the target enumeration.
func (c *MapCtx) Scalar(sv reflect.Value, t reflect.Type) (reflect.Value, bool) {
	if sv.Type() == t {
		return sv, true
	}
	out := reflect.New(t).Elem()
	switch {
	case sv.Kind() == reflect.String && t.Kind() == reflect.String:
		s := sv.String()
		if r, ok := c.M.literals[sv.Type()][s]; ok {
			s = r
		}
		out.SetString(s)
		if v, ok := out.Interface().(validator); ok && !v.Valid() {
			c.Add(CodeConvertEnum, diag.Error, "%q is not a literal of %s", s, t.Name())
			return reflect.Value{}, false
		}
		return out, true
	case isInt(sv.Kind()) && isInt(t.Kind()), isFloat(sv.Kind()) && isFloat(t.Kind()), isInt(sv.Kind()) && isFloat(t.Kind()):
		return sv.Convert(t), true
	case isFloat(sv.Kind()) && isInt(t.Kind()):
		f := sv.Float()
		if f != math.Trunc(f) {
			c.Add(CodeTypeMismatch, diag.Error, "%s is not a whole number", strconv.FormatFloat(f, 'f', -1, 64))
			return reflect.Value{}, false
		}
		return reflect.ValueOf(int64(f)).Convert(t), true
	case sv.Kind() == reflect.Bool && t.Kind() == reflect.Bool:
		return sv.Convert(t), true
	case t.Kind() == reflect.String:
		if m, ok := sv.Interface().(encoding.TextMarshaler); ok {
			b, err := m.MarshalText()
			if err == nil {
				out.SetString(string(b))
				return out, true
			}
		}
	default:
	}
	c.Add(CodeTypeMismatch, diag.Error, "a %s cannot become a %s", sv.Type().Name(), t.Name())
	return reflect.Value{}, false
}

func isInt(k reflect.Kind) bool {
	return k == reflect.Int || k == reflect.Int32 || k == reflect.Int64
}

func isFloat(k reflect.Kind) bool { return k == reflect.Float32 || k == reflect.Float64 }
