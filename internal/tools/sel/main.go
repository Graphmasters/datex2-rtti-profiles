// Command sel narrows a DATEX II webtool selection file (.sel).
//
// The webtool (https://webtool.datex2.eu/wizard) builds a selection from
// Recommended Reference Profiles (RRP) and location profiles, and lets the
// user tick further classes. Ticking a relation often pulls in far more than
// needed (all subclasses of a target, all their members). This tool narrows
// such a broad selection again:
//
//   - every component and member that is selected in the base selection (the
//     binding RRPs) or in the optional selection (the optional RRPs) stays
//     selected, so the result still contains everything of those RRPs;
//   - of the rest, only the classes and members on the keep-list stay;
//   - everything else gets <generate>false</generate>.
//
// The bounds of the result come from the base selection alone: a member the
// base selects gets the base's bound, every other member the bound of the
// model. The optional RRPs contribute classes and members but not their
// mandatory fields; the tool prints each of their bounds it does not take.
//
// A class or member that the base or optional selection selects but the broad
// selection lacks is an error: the result is made from the broad selection and
// would lose it.
//
// The result is checked: mandatory members of selected classes, targets of
// selected relations and supertypes of selected classes must be selected too.
//
// Usage:
//
//	go run ./internal/tools/sel -base rrp.sel -optional rrp-optional.sel -in broad.sel -keep keep.txt -out selection.sel
//	go run ./internal/tools/sel -in selection.sel -print
package main

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	base := flag.String("base", "", "selection whose selected elements and bounds are always kept (the binding RRPs)")
	optional := flag.String("optional", "", "selection whose selected elements are kept, without its bounds (the optional RRPs)")
	in := flag.String("in", "", "broad selection to narrow")
	keep := flag.String("keep", "", "keep-list file: one line per class, 'Namespace:Class member member ...'")
	out := flag.String("out", "", "narrowed selection to write")
	print := flag.Bool("print", false, "print the selected classes and members of -in and exit")
	flag.Parse()
	if err := run(*base, *optional, *in, *keep, *out, *print, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "sel:", err)
		os.Exit(1)
	}
}

func run(basePath, optionalPath, inPath, keepPath, outPath string, printOnly bool, stdout io.Writer) error {
	if inPath == "" {
		return errors.New("-in is required")
	}
	broad, err := loadSelection(inPath)
	if err != nil {
		return err
	}
	if printOnly {
		return broad.print(stdout)
	}
	if basePath == "" || keepPath == "" || outPath == "" {
		return errors.New("-base, -keep and -out are required")
	}
	baseSel, err := loadSelection(basePath)
	if err != nil {
		return err
	}
	var optSel *selection
	if optionalPath != "" {
		if optSel, err = loadSelection(optionalPath); err != nil {
			return err
		}
	}
	keepData, err := os.ReadFile(keepPath)
	if err != nil {
		return err
	}
	keepList, err := parseKeepList(bytes.NewReader(keepData))
	if err != nil {
		return err
	}
	notes, err := narrow(broad, baseSel, optSel, keepList)
	if err != nil {
		return err
	}
	for _, n := range notes {
		if _, err := fmt.Fprintln(stdout, n); err != nil {
			return err
		}
	}
	if errs := broad.check(); len(errs) > 0 {
		return fmt.Errorf("narrowed selection is inconsistent:\n  %s", strings.Join(errs, "\n  "))
	}
	return os.WriteFile(outPath, broad.root.bytes(), 0o600)
}

type selection struct {
	root   *node
	comps  []*component
	byID   map[string]*component
	byName map[string][]*component // by "Namespace:Class" and by "Class"
}

type component struct {
	n        *node
	id       string
	name     string
	ns       string
	abstract bool
	super    string
	members  []*member
}

type member struct {
	n      *node
	id     string
	name   string
	kind   string // "attribute" or "relation"
	target string // relations only
	lower  int
}

func (c *component) qualified() string { return c.ns + ":" + c.name }
func (c *component) on() bool          { return c.n.value("generate") == "true" }
func (m *member) on() bool             { return m.n.value("generate") == "true" }

// bounds is the multiplicity of a member; an upper bound of -1 is unbounded.
type bounds struct{ lo, hi int }

func (b bounds) String() string {
	if b.hi < 0 {
		return strconv.Itoa(b.lo) + "..*"
	}
	return strconv.Itoa(b.lo) + ".." + strconv.Itoa(b.hi)
}

// uml returns the bounds of the member in the model.
func (m *member) uml() bounds { return bounds{m.lower, atoi(m.n.value("upperBound"))} }

// effective returns the bounds the member gets in the schemas: the selection's override
// (newLowerBound, newUpperBound; -1 means none), else the bounds of the model.
func (m *member) effective() bounds {
	b := m.uml()
	if v := m.n.value("newLowerBound"); v != "" && v != "-1" {
		b.lo = atoi(v)
	}
	if v := m.n.value("newUpperBound"); v != "" && v != "-1" {
		b.hi = atoi(v)
	}
	return b
}

// overridden reports whether the selection sets a bound of the member.
func (m *member) overridden() bool {
	lo, hi := m.n.value("newLowerBound"), m.n.value("newUpperBound")
	return (lo != "" && lo != "-1") || (hi != "" && hi != "-1")
}

// setBounds overrides the bounds of the member, with no override where they equal the model's.
// An RRP only narrows bounds, so an unbounded upper bound is always the model's.
func (m *member) setBounds(b bounds) bool {
	if m.n.child("newLowerBound") == nil || m.n.child("newUpperBound") == nil {
		return false
	}
	u := m.uml()
	lo, hi := "-1", "-1"
	if b.lo != u.lo {
		lo = strconv.Itoa(b.lo)
	}
	if b.hi != u.hi && b.hi >= 0 {
		hi = strconv.Itoa(b.hi)
	}
	m.n.setValue("newLowerBound", lo)
	m.n.setValue("newUpperBound", hi)
	return true
}

func setOn(n *node, on bool) { n.setValue("generate", strconv.FormatBool(on)) }

func loadSelection(path string) (*selection, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	root, err := parseTree(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return newSelection(root)
}

func newSelection(root *node) (*selection, error) {
	if root.name != "Selection" {
		return nil, fmt.Errorf("root element is %q, want Selection", root.name)
	}
	comps := root.child("d2Components")
	if comps == nil {
		return nil, errors.New("no d2Components")
	}
	s := &selection{root: root, byID: map[string]*component{}, byName: map[string][]*component{}}
	for _, cn := range comps.all("D2Component") {
		c := &component{n: cn, id: cn.value("ID"), name: cn.value("name"), ns: cn.value("NamespaceName"),
			abstract: cn.value("isAbstract") == "true", super: cn.value("SuperD2Component")}
		s.comps = append(s.comps, c)
		s.byID[c.id] = c
		s.byName[c.qualified()] = append(s.byName[c.qualified()], c)
		s.byName[c.name] = append(s.byName[c.name], c)
	}
	for _, c := range s.comps {
		for _, an := range c.n.all("attributes") {
			name := an.value("name")
			if name == "" {
				name = an.value("schemaName")
			}
			c.members = append(c.members, &member{n: an, id: an.value("ID"), name: name, kind: "attribute", lower: atoi(an.value("lowerBound"))})
		}
		for _, rn := range c.n.all("relations") {
			m := &member{n: rn, id: rn.value("ID"), name: rn.value("role"), kind: "relation", target: rn.value("target"), lower: atoi(rn.value("lowerBound"))}
			if m.name == "" {
				// Relations without a role are named after their target class, as in the schemas.
				if t := s.byID[m.target]; t != nil {
					m.name = strings.ToLower(t.name[:1]) + t.name[1:]
				}
			}
			c.members = append(c.members, m)
		}
	}
	return s, nil
}

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}

// keepList maps a class reference ("Namespace:Class" or "Class") to member names.
type keepList map[string][]string

func parseKeepList(r io.Reader) (keepList, error) {
	k := keepList{}
	sc := bufio.NewScanner(r)
	line := 0
	for sc.Scan() {
		line++
		text := sc.Text()
		if i := strings.Index(text, "#"); i >= 0 {
			text = text[:i]
		}
		fields := strings.Fields(text)
		if len(fields) == 0 {
			continue
		}
		k[fields[0]] = append(k[fields[0]], fields[1:]...)
	}
	return k, sc.Err()
}

// narrow switches the broad selection to the elements of base, optional and the keep-list, and
// gives every selected member the bounds of base (or of the model). It returns one note for each
// bound the optional selection sets that the result does not take.
func narrow(broad, base, optional *selection, keep keepList) ([]string, error) {
	sources := []struct {
		label string
		s     *selection
	}{{"base", base}, {"optional", optional}}
	selected := map[string]bool{} // component ID, or component ID + "/" + member ID
	// The result is the broad selection with switches changed, so an element that only the base or
	// the optional selection has would be lost without notice. It has to be ticked in the broad one.
	var errs []string
	for _, src := range sources {
		if src.s == nil {
			continue
		}
		for _, c := range src.s.comps {
			if !c.on() {
				continue
			}
			selected[c.id] = true
			bc := broad.byID[c.id]
			if bc == nil {
				errs = append(errs, fmt.Sprintf("%s class %s is missing from the broad selection", src.label, c.qualified()))
				continue
			}
			has := map[string]bool{}
			for _, m := range bc.members {
				has[m.id] = true
			}
			for _, m := range c.members {
				if !m.on() {
					continue
				}
				selected[c.id+"/"+m.id] = true
				if !has[m.id] {
					errs = append(errs, fmt.Sprintf("%s member %s.%s is missing from the broad selection", src.label, c.qualified(), m.name))
				}
			}
		}
	}
	keepComp := map[string]map[string]bool{}
	for ref, members := range keep {
		cs := broad.byName[ref]
		if len(cs) != 1 {
			errs = append(errs, fmt.Sprintf("keep-list class %s matches %d classes", ref, len(cs)))
			continue
		}
		c := cs[0]
		names := map[string]bool{}
		for _, name := range members {
			found := false
			for _, m := range c.members {
				if m.name == name {
					found = true
				}
			}
			if !found {
				errs = append(errs, fmt.Sprintf("keep-list member %s.%s does not exist", ref, name))
			}
			names[name] = true
		}
		keepComp[c.id] = names
	}
	if len(errs) > 0 {
		return nil, sortedError(errs)
	}

	want := map[string]bounds{} // bounds of the members the base selects
	for _, c := range base.comps {
		for _, m := range c.members {
			if c.on() && m.on() {
				want[c.id+"/"+m.id] = m.effective()
			}
		}
	}
	for _, c := range broad.comps {
		keptMembers, kept := keepComp[c.id]
		compOn := selected[c.id] || kept
		setOn(c.n, compOn)
		for _, m := range c.members {
			key := c.id + "/" + m.id
			on := compOn && (selected[key] || keptMembers[m.name])
			setOn(m.n, on)
			if !on {
				continue
			}
			b, ok := want[key]
			if !ok {
				b = m.uml()
			}
			if m.effective() != b && !m.setBounds(b) {
				errs = append(errs, fmt.Sprintf("%s.%s has no bound override to set %s", c.qualified(), m.name, b))
			}
		}
	}
	if len(errs) > 0 {
		return nil, sortedError(errs)
	}

	var notes []string
	if optional != nil {
		for _, c := range optional.comps {
			bc := broad.byID[c.id]
			for _, m := range c.members {
				if !c.on() || !m.on() || bc == nil {
					continue
				}
				for _, bm := range bc.members {
					if bm.id == m.id && m.overridden() && bm.effective() != m.effective() {
						notes = append(notes, fmt.Sprintf("optional RRP bound not applied: %s.%s %s (profile %s)", c.qualified(), m.name, m.effective(), bm.effective()))
					}
				}
			}
		}
	}
	sort.Strings(notes)
	return notes, nil
}

func sortedError(errs []string) error {
	sort.Strings(errs)
	return errors.New(strings.Join(errs, "\n"))
}

// check reports selected elements that cannot be generated consistently.
func (s *selection) check() []string {
	var errs []string
	for _, c := range s.comps {
		if !c.on() {
			continue
		}
		if c.super != "" {
			if sup := s.byID[c.super]; sup != nil && !sup.on() {
				errs = append(errs, fmt.Sprintf("%s is selected but its supertype %s is not", c.qualified(), sup.qualified()))
			}
		}
		for _, m := range c.members {
			if m.lower > 0 && !m.on() {
				errs = append(errs, fmt.Sprintf("%s.%s is mandatory but not selected", c.qualified(), m.name))
			}
			if m.kind == "relation" && m.on() {
				if t := s.byID[m.target]; t != nil && !t.on() {
					errs = append(errs, fmt.Sprintf("%s.%s is selected but its target %s is not", c.qualified(), m.name, t.qualified()))
				}
			}
		}
	}
	sort.Strings(errs)
	return errs
}

// print lists the selected classes with their selected members, sorted.
func (s *selection) print(w io.Writer) error {
	var lines []string
	for _, c := range s.comps {
		if !c.on() {
			continue
		}
		var members []string
		for _, m := range c.members {
			if m.on() {
				members = append(members, m.name)
			}
		}
		sort.Strings(members)
		abstract := ""
		if c.abstract {
			abstract = " (abstract)"
		}
		lines = append(lines, fmt.Sprintf("%s%s: %s", c.qualified(), abstract, strings.Join(members, " ")))
	}
	sort.Strings(lines)
	_, err := io.WriteString(w, strings.Join(lines, "\n")+"\n")
	return err
}
