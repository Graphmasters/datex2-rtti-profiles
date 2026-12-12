// Command sel narrows a DATEX II webtool selection file (.sel).
//
// The webtool (https://webtool.datex2.eu/wizard) builds a selection from
// Recommended Reference Profiles (RRP) and location profiles, and lets the
// user tick further classes. Ticking a relation often pulls in far more than
// needed (all subclasses of a target, all their members). This tool narrows
// such a broad selection again:
//
//   - every component and member that is selected in the base selection stays
//     selected, so the result still contains everything of the RRPs the base
//     was made from;
//   - of the rest, only the classes and members on the keep-list stay;
//   - everything else gets <generate>false</generate>.
//
// A class or member that the base selects but the broad selection lacks is an
// error: the result is made from the broad selection and would lose it.
//
// The result is checked: mandatory members of selected classes, targets of
// selected relations and supertypes of selected classes must be selected too.
//
// Usage:
//
//	go run ./internal/tools/sel -base rrp.sel -in broad.sel -keep keep.txt -out selection.sel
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
	base := flag.String("base", "", "selection whose selected elements are always kept (e.g. the RRP selection)")
	in := flag.String("in", "", "broad selection to narrow")
	keep := flag.String("keep", "", "keep-list file: one line per class, 'Namespace:Class member member ...'")
	out := flag.String("out", "", "narrowed selection to write")
	print := flag.Bool("print", false, "print the selected classes and members of -in and exit")
	flag.Parse()
	if err := run(*base, *in, *keep, *out, *print, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "sel:", err)
		os.Exit(1)
	}
}

func run(basePath, inPath, keepPath, outPath string, printOnly bool, stdout io.Writer) error {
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
	keepData, err := os.ReadFile(keepPath)
	if err != nil {
		return err
	}
	keepList, err := parseKeepList(bytes.NewReader(keepData))
	if err != nil {
		return err
	}
	if err := narrow(broad, baseSel, keepList); err != nil {
		return err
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

func narrow(broad, base *selection, keep keepList) error {
	baseOn := map[string]bool{} // component ID, or component ID + "/" + member ID
	for _, c := range base.comps {
		if !c.on() {
			continue
		}
		baseOn[c.id] = true
		for _, m := range c.members {
			if m.on() {
				baseOn[c.id+"/"+m.id] = true
			}
		}
	}
	// The result is the broad selection with switches changed, so an element that only the base
	// has would be lost without notice. Such an element has to be ticked in the broad selection.
	var errs []string
	for _, c := range base.comps {
		if !c.on() {
			continue
		}
		bc := broad.byID[c.id]
		if bc == nil {
			errs = append(errs, fmt.Sprintf("base class %s is missing from the broad selection", c.qualified()))
			continue
		}
		has := map[string]bool{}
		for _, m := range bc.members {
			has[m.id] = true
		}
		for _, m := range c.members {
			if m.on() && !has[m.id] {
				errs = append(errs, fmt.Sprintf("base member %s.%s is missing from the broad selection", c.qualified(), m.name))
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
		sort.Strings(errs)
		return errors.New(strings.Join(errs, "\n"))
	}
	for _, c := range broad.comps {
		keptMembers, kept := keepComp[c.id]
		compOn := baseOn[c.id] || kept
		setOn(c.n, compOn)
		for _, m := range c.members {
			setOn(m.n, compOn && (baseOn[c.id+"/"+m.id] || keptMembers[m.name]))
		}
	}
	return nil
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
