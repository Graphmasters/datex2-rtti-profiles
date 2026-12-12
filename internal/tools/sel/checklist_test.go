package main

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const profileDir = "../../../profile/rtti-situation-v3.7"

func TestProfileChecklist(t *testing.T) {
	sel, err := loadSelection(filepath.Join(profileDir, "selection.sel"))
	if err != nil {
		t.Fatal(err)
	}
	checklist, err := os.ReadFile(filepath.Join(profileDir, "checklist.txt"))
	if err != nil {
		t.Fatal(err)
	}

	allowedNS := map[string]bool{}
	var forbidden []string
	required := 0
	sc := bufio.NewScanner(bytes.NewReader(checklist))
	for sc.Scan() {
		line := sc.Text()
		if i := strings.Index(line, "#"); i >= 0 {
			line = line[:i]
		}
		fields := strings.Fields(line)
		switch {
		case len(fields) == 0:
		case fields[0] == "namespaces":
			for _, ns := range fields[1:] {
				allowedNS[ns] = true
			}
		case fields[0] == "-" && len(fields) == 2:
			forbidden = append(forbidden, fields[1])
		default:
			required++
			cs := sel.byName[fields[0]]
			if len(cs) != 1 || !cs[0].on() {
				t.Errorf("required class %s is not selected", fields[0])
				continue
			}
			on := map[string]bool{} // own and inherited members
			for c := cs[0]; c != nil; c = sel.byID[c.super] {
				for _, m := range c.members {
					on[m.name] = on[m.name] || m.on()
				}
			}
			for _, name := range fields[1:] {
				if !on[name] {
					t.Errorf("required member %s.%s is not selected", fields[0], name)
				}
			}
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if required == 0 || len(allowedNS) == 0 || len(forbidden) == 0 {
		t.Fatal("checklist is incomplete")
	}
	for _, c := range sel.comps {
		if !c.on() {
			continue
		}
		if !allowedNS[c.ns] {
			t.Errorf("%s is selected but namespace %s is not allowed", c.qualified(), c.ns)
		}
		for _, p := range forbidden {
			if strings.HasPrefix(c.qualified(), p) {
				t.Errorf("%s is selected but excluded by %q", c.qualified(), p)
			}
		}
	}
}

// TestElementsListIsCurrent keeps elements.txt in step with selection.sel.
func TestElementsListIsCurrent(t *testing.T) {
	var got bytes.Buffer
	if err := run("", "", filepath.Join(profileDir, "selection.sel"), "", "", true, &got); err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join(profileDir, "elements.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != string(want) {
		t.Error("elements.txt is out of date; regenerate with: go run ./internal/tools/sel -in profile/rtti-situation-v3.7/selection.sel -print > profile/rtti-situation-v3.7/elements.txt")
	}
}

// TestProfileBounds checks that the profile takes its bounds from the binding RRPs alone: a member
// that selection-rrp.sel selects has its bounds there, every other member the bounds of the model.
// The optional RRPs (selection-rrp-optional.sel) only contribute classes and members.
func TestProfileBounds(t *testing.T) {
	load := func(name string) *selection {
		s, err := loadSelection(filepath.Join(profileDir, name))
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	profile, binding, optional := load("selection.sel"), load("selection-rrp.sel"), load("selection-rrp-optional.sel")
	want := map[string]bounds{}
	for _, c := range binding.comps {
		for _, m := range c.members {
			if c.on() && m.on() {
				want[c.id+"/"+m.id] = m.effective()
			}
		}
	}
	selected := map[string]bool{}
	for _, c := range profile.comps {
		if !c.on() {
			continue
		}
		selected[c.id] = true
		for _, m := range c.members {
			if !m.on() {
				continue
			}
			selected[c.id+"/"+m.id] = true
			b, ok := want[c.id+"/"+m.id]
			if !ok {
				b = m.uml()
			}
			if got := m.effective(); got != b {
				t.Errorf("%s.%s has bounds %s, want %s", c.qualified(), m.name, got, b)
			}
		}
	}
	for _, s := range []*selection{binding, optional} {
		for _, c := range s.comps {
			if !c.on() {
				continue
			}
			if !selected[c.id] {
				t.Errorf("RRP class %s is not selected", c.qualified())
			}
			for _, m := range c.members {
				if m.on() && !selected[c.id+"/"+m.id] {
					t.Errorf("RRP member %s.%s is not selected", c.qualified(), m.name)
				}
			}
		}
	}
}
