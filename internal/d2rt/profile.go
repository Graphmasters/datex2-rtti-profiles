package d2rt

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"sync"

	"github.com/Graphmasters/datex2-rtti-profiles/diag"
)

// Issue codes of profile checks.
const (
	CodeClassNotAllowed  diag.Code = "profile.class-not-allowed"
	CodeMemberNotAllowed diag.Code = "profile.member-not-allowed"
	CodeMemberMissing    diag.Code = "profile.member-missing"
	CodeTooMany          diag.Code = "profile.too-many"
	CodeEnumValue        diag.Code = "profile.enum-value"
	CodeExtensionContent diag.Code = "profile.extension-content"
	CodeDroppedRecord    diag.Code = "profile.dropped-record"
	CodeDroppedSituation diag.Code = "profile.dropped-situation"
	CodeClassDemoted     diag.Code = "profile.class-demoted"
)

// Profile restricts a model to a subset of its classes and members.
type Profile struct {
	Name string
	// BaseVersion is the DATEX II version a v2 profile is based on, as the version attribute of
	// its schema states it, for example "2.1". It is empty for v3 profiles.
	BaseVersion string
	// Classes maps "prefix:Class" of every concrete class and typed extension the profile allows.
	Classes map[string]*ProfileClass
	// Situation and Record name the classes ("prefix:Class") whose id identifies issues; values
	// of Record's subclasses are records too.
	Situation, Record string
}

// ProfileClass lists the members a profile allows for a class, inherited ones included.
type ProfileClass struct {
	// Members maps "prefix:element" (the prefix of the declaring schema) or "@attribute".
	Members map[string]ProfileMember
	// Any allows extension content this package does not know (extension types only).
	Any bool
}

// ProfileMember is the cardinality (Max -1 = unbounded) and, if the profile restricts the
// enumeration of the model, the allowed literals of a member.
type ProfileMember struct {
	Min, Max int
	Enum     []string
}

var registries sync.Map // root struct type -> *Registry

// Bind makes r the registry of the root struct type, for packages that only see the root type.
func (r *Registry) Bind(root reflect.Type) { registries.Store(root, r) }

// RegistryOf returns the registry bound to the type of root (a pointer to a struct).
func RegistryOf(root any) *Registry {
	r, ok := registries.Load(reflect.TypeOf(root).Elem())
	if !ok {
		panic(fmt.Sprintf("d2rt: no registry bound to %T", root))
	}
	reg, ok := r.(*Registry)
	if !ok {
		panic("d2rt: registry of the wrong type")
	}
	return reg
}

type profileWalker struct {
	r        *Registry
	p        *Profile
	restrict bool
	problems
	situation, record string
}

// CheckProfile reports every part of root that the profile does not allow.
func (r *Registry) CheckProfile(root any, p *Profile) []diag.Issue {
	w := &profileWalker{r: r, p: p}
	w.structure(reflect.ValueOf(root).Elem(), nil)
	return w.issues
}

// RestrictProfile removes from root what the profile does not allow: members, values of classes
// the profile does not know (a value whose class has an allowed concrete base class that fits the
// member is cut down to that base class instead), and then every element that lacks a member the profile requires,
// up to the nearest repeated element (a dropped situation record, a dropped situation). The
// removals are returned as warnings; what cannot be removed is returned as errors.
func (r *Registry) RestrictProfile(root any, p *Profile) []diag.Issue {
	w := &profileWalker{r: r, p: p, restrict: true}
	if !w.structure(reflect.ValueOf(root).Elem(), nil) {
		w.add(CodeMemberMissing, diag.Error, "the document lacks content the profile requires and cannot be restricted")
	}
	return w.issues
}

func (w *profileWalker) severity() diag.Severity {
	if w.restrict {
		return diag.Warning
	}
	return diag.Error
}

func (w *profileWalker) add(code diag.Code, sev diag.Severity, format string, args ...any) {
	w.problems.add(code, sev, 0, format, args...)
	w.issues[len(w.issues)-1].SituationID = w.situation
	w.issues[len(w.issues)-1].RecordID = w.record
}

func (w *profileWalker) classKey(t reflect.Type) (string, bool) {
	c := w.r.byType[t]
	if c == nil {
		return "", false
	}
	return c.Prefix + ":" + c.Name.Local, true
}

func (w *profileWalker) memberKey(f *fieldMeta) string {
	if f.attr {
		return "@" + f.name.Local
	}
	return w.r.prefix[f.name.Space] + ":" + f.name.Local
}

// id returns the id attribute of a struct, if it has one.
func (w *profileWalker) id(v reflect.Value) string {
	m, err := w.r.meta(v.Type())
	if err != nil {
		return ""
	}
	if i, ok := m.byAttr["id"]; ok {
		if s, ok := v.FieldByIndex(m.fields[i].index).Interface().(string); ok {
			return s
		}
	}
	return ""
}

// structure checks (and restricts) a struct value. pc is nil for the root and for values that
// are not classes. It returns false if the struct lacks a member the profile requires.
func (w *profileWalker) structure(v reflect.Value, pc *ProfileClass) bool {
	m, err := w.r.meta(v.Type())
	if err != nil {
		panic(err) // the generated types are checked by the tests
	}
	if pc != nil {
		switch w.context(v.Type()) {
		case "situation":
			defer func(s, r string) { w.situation, w.record = s, r }(w.situation, w.record)
			w.situation, w.record = w.id(v), ""
		case "record":
			defer func(r string) { w.record = r }(w.record)
			w.record = w.id(v)
		}
	}
	valid := true
	for _, f := range m.fields {
		fv := v.FieldByIndex(f.index)
		switch f.kind {
		case kFixed, kXSIType, kJSONKey:
			continue
		case kAny, kAnyJSON:
			if pc != nil && !pc.Any && fv.Len() > 0 {
				w.add(CodeExtensionContent, w.severity(), "extension content is not allowed")
				if w.restrict {
					fv.Set(reflect.Zero(fv.Type()))
				}
			}
			continue
		}
		key := w.memberKey(f)
		w.push(f.name.Local)
		var member ProfileMember
		allowed := true
		if pc != nil {
			member, allowed = pc.Members[key]
		} else {
			member = ProfileMember{Min: boolInt(f.req), Max: -1}
		}
		if !allowed {
			if !empty(fv) {
				w.add(CodeMemberNotAllowed, w.severity(), "%s is not allowed", key)
				if w.restrict {
					fv.Set(reflect.Zero(fv.Type()))
				}
			}
			w.pop()
			continue
		}
		w.values(f, fv, member)
		n := w.count(fv)
		if member.Max >= 0 && n > member.Max {
			w.add(CodeTooMany, w.severity(), "%s occurs %d times, at most %d allowed", key, n, member.Max)
			if w.restrict {
				fv.Set(fv.Slice(0, member.Max))
			}
		}
		if n < member.Min {
			valid = false
			if !w.restrict {
				w.add(CodeMemberMissing, diag.Error, "%s is required", key)
			}
		}
		w.pop()
	}
	return valid
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// count returns how many values a field holds. A scalar that is not a pointer is a required value
// and always counts: zero and the empty string are valid values, and the decoders report a
// required member that does not occur (CodeMissing). For the same reason a structure counts if it
// holds such a value.
func (w *profileWalker) count(v reflect.Value) int {
	switch v.Kind() {
	case reflect.Slice:
		return v.Len()
	case reflect.Struct:
		if !v.IsZero() || w.holdsScalar(v.Type()) {
			return 1
		}
		return 0
	case reflect.String:
		// The empty string is no literal of any enumeration: it is a value that is missing or that
		// restricting removed.
		if _, ok := v.Interface().(validator); ok && v.Len() == 0 {
			return 0
		}
	default:
	}
	if isScalarKind(v.Kind()) || !empty(v) {
		return 1
	}
	return 0
}

func isScalarKind(k reflect.Kind) bool {
	switch k {
	case reflect.String, reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}

// holdsScalar reports whether a class has a required scalar of its own.
func (w *profileWalker) holdsScalar(t reflect.Type) bool {
	m, err := w.r.meta(t)
	if err != nil {
		return false // not a class (e.g. DateTime)
	}
	for _, f := range m.fields {
		if f.kind == kScalar && !f.ptr && !f.slice && isScalarKind(f.elem.Kind()) {
			return true
		}
	}
	return false
}

// values checks the values of a member; in restrict mode it removes those that are not allowed.
func (w *profileWalker) values(f *fieldMeta, fv reflect.Value, member ProfileMember) {
	if f.slice {
		// An element of an all-optional class that restricting leaves without content is removed,
		// as below for a single element.
		prunable := w.restrict && member.Min == 0 && f.elem.Kind() == reflect.Struct && w.allOptional(f.elem)
		kept := reflect.MakeSlice(fv.Type(), 0, fv.Len())
		for i := 0; i < fv.Len(); i++ {
			ev := reflect.Indirect(fv.Index(i)) // invalid for a nil pointer
			hadContent := prunable && ev.IsValid() && !ev.IsZero()
			ok := w.value(f, fv.Index(i), member)
			if hadContent && ev.IsZero() {
				ok = false
			}
			if ok || !w.restrict {
				kept = reflect.Append(kept, fv.Index(i))
			}
		}
		if w.restrict && kept.Len() != fv.Len() {
			if kept.Len() == 0 {
				kept = reflect.Zero(fv.Type())
			}
			fv.Set(kept)
		}
		return
	}
	if empty(fv) {
		return
	}
	// An optional element whose whole content restricting removes (e.g. an extension that held
	// only a member the profile leaves out) would be written as an empty element: it is removed
	// too. Only a class whose members are all optional qualifies: a zero value of a required
	// member, such as a latitude of 0, is content.
	prunable := w.restrict && member.Min == 0 && fv.Kind() == reflect.Pointer && fv.Elem().Kind() == reflect.Struct &&
		!fv.Elem().IsZero() && w.allOptional(fv.Elem().Type())
	if !w.value(f, fv, member) && w.restrict {
		fv.Set(reflect.Zero(fv.Type()))
		return
	}
	if prunable && fv.Elem().IsZero() {
		fv.Set(reflect.Zero(fv.Type()))
	}
}

// allOptional reports whether every member of a class is optional, so that a value without any
// member set carries nothing. It is false for a type that is not a class.
func (w *profileWalker) allOptional(t reflect.Type) bool {
	m, err := w.r.meta(t)
	if err != nil {
		return false
	}
	for _, f := range m.fields {
		if f.req {
			return false
		}
	}
	return true
}

// value checks one value; false means it is not allowed (or lacks required content).
func (w *profileWalker) value(f *fieldMeta, v reflect.Value, member ProfileMember) bool {
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return true
		}
		v = v.Elem()
	}
	switch f.kind {
	case kIface:
		if v.IsNil() {
			return true
		}
		st := v.Elem().Elem()
		key, known := w.classKey(st.Type())
		pc := w.p.Classes[key]
		if known && pc == nil && w.restrict {
			if b, bpc := w.demote(st, f.elem); bpc != nil {
				v.Set(b)
				return w.checked(b.Elem(), bpc)
			}
		}
		if !known || pc == nil {
			if !known {
				key = st.Type().Name()
			}
			w.dropped(st, "class %s is not allowed", key)
			return false
		}
		return w.checked(st, pc)
	case kStruct:
		if key, ok := w.classKey(v.Type()); ok {
			pc := w.p.Classes[key]
			if pc == nil {
				w.add(CodeClassNotAllowed, w.severity(), "class %s is not allowed", key)
				return false
			}
			return w.checked(v, pc)
		}
		if pc := w.p.Classes[w.extensionKey(v.Type())]; pc != nil {
			return w.checked(v, pc)
		}
		return w.leaf(v, member)
	case kScalar:
		return w.enum(v, member)
	}
	return true
}

// demote returns a pointer to a copy of the nearest base class part of st that the profile allows,
// is concrete, implements iface and has content of its own, and reports the members it leaves out. bpc is nil if there is
// no such base class.
func (w *profileWalker) demote(st reflect.Value, iface reflect.Type) (b reflect.Value, bpc *ProfileClass) {
	cur, depth := st, 0
	for _, t := range chain(st.Type())[1:] {
		cur, depth = cur.Field(0), depth+1
		c := w.r.byType[t]
		if c == nil || c.Abstract || !reflect.PointerTo(t).Implements(iface) {
			continue
		}
		pc := w.p.Classes[c.Prefix+":"+c.Name.Local]
		if pc == nil || !w.ownContent(cur) {
			continue
		}
		var lost []string
		if m, err := w.r.meta(st.Type()); err == nil {
			for _, f := range m.fields {
				if !inBase(f.index, depth) && !empty(st.FieldByIndex(f.index)) {
					lost = append(lost, f.name.Local)
				}
			}
		}
		from, _ := w.classKey(st.Type())
		w.add(CodeClassDemoted, diag.Warning, "class %s is not allowed, kept as %s:%s without %s", from, c.Prefix, c.Name.Local, strings.Join(lost, ", "))
		p := reflect.New(t)
		p.Elem().Set(cur)
		return p, pc
	}
	return reflect.Value{}, nil
}

// ownContent reports whether a struct has a value in a member its class declares itself, not
// inherited: a base class part without one would be an empty shell.
func (w *profileWalker) ownContent(v reflect.Value) bool {
	m, err := w.r.meta(v.Type())
	if err != nil {
		return false
	}
	for _, f := range m.fields {
		if len(f.index) == 1 && f.kind != kFixed && f.kind != kAny && f.kind != kAnyJSON && !empty(v.FieldByIndex(f.index)) {
			return true
		}
	}
	return false
}

// inBase reports whether a field index path lies inside the base class embedded depth levels
// down the first-field chain.
func inBase(index []int, depth int) bool {
	if len(index) <= depth {
		return false
	}
	for _, i := range index[:depth] {
		if i != 0 {
			return false
		}
	}
	return true
}

func (w *profileWalker) extensionKey(t reflect.Type) string {
	if c := w.r.exts[t]; c != nil {
		return c.Prefix + ":" + c.Name.Local
	}
	return ""
}

// checked walks a value of an allowed class and reports when restricting drops it.
func (w *profileWalker) checked(v reflect.Value, pc *ProfileClass) bool {
	if w.structure(v, pc) {
		return true
	}
	if w.restrict {
		w.dropped(v, "it lacks content the profile requires")
	}
	return false
}

// dropped reports a value that is not allowed or that restricting removes.
func (w *profileWalker) dropped(v reflect.Value, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	code := CodeClassNotAllowed
	situation, record := w.situation, w.record
	switch w.context(v.Type()) {
	case "record":
		record = w.id(v)
		if w.restrict {
			code = CodeDroppedRecord
		}
	case "situation":
		situation, record = w.id(v), ""
		if w.restrict {
			code = CodeDroppedSituation
		}
	}
	if w.restrict {
		msg = "removed: " + msg
	}
	w.problems.add(code, w.severity(), 0, "%s", msg)
	w.issues[len(w.issues)-1].SituationID = situation
	w.issues[len(w.issues)-1].RecordID = record
}

// context returns "situation" or "record" if values of t identify issues.
func (w *profileWalker) context(t reflect.Type) string {
	key, ok := w.classKey(t)
	if ok && key == w.p.Situation {
		return "situation"
	}
	if c := w.r.byKeyName[w.p.Record]; c != nil {
		if c.Type == t {
			return "record"
		}
		for _, i := range w.r.ifacesOf[c.Type] {
			if reflect.PointerTo(t).Implements(i) {
				return "record"
			}
		}
	}
	return ""
}

// leaf checks the enumeration value of an Ext-like struct.
func (w *profileWalker) leaf(v reflect.Value, member ProfileMember) bool {
	m, err := w.r.meta(v.Type())
	if err != nil || m.text < 0 || !m.fields[m.text].enum {
		return true
	}
	return w.enum(v.FieldByIndex(m.fields[m.text].index), member)
}

// enum checks a scalar: a literal of an enumeration must be in the model, and in the profile if that
// restricts the enumeration. Any other scalar is allowed.
func (w *profileWalker) enum(v reflect.Value, member ProfileMember) bool {
	value := fmt.Sprint(v.Interface())
	if member.Enum != nil {
		if i := sort.SearchStrings(member.Enum, value); i < len(member.Enum) && member.Enum[i] == value {
			return true
		}
	} else if e, ok := v.Interface().(validator); !ok || e.Valid() {
		return true
	}
	w.add(CodeEnumValue, w.severity(), "value %q is not allowed", value)
	return false
}
