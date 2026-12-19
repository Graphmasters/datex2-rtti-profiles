package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

// view is a named list of classes drawn in one diagram.
type view struct {
	Name      string
	Direction string // LR or TB
	Classes   []qname
}

func readViews(path string) ([]view, error) {
	data, err := os.ReadFile(path) // #nosec G304 -- generator input
	if err != nil {
		return nil, err
	}
	var views []view
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		switch {
		case line == "" || strings.HasPrefix(line, "#"):
		case strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]"):
			name, dir, _ := strings.Cut(line[1:len(line)-1], " ")
			if dir != "LR" && dir != "TB" {
				return nil, fmt.Errorf("%s: view %s: direction %q is not LR or TB", path, name, dir)
			}
			views = append(views, view{Name: name, Direction: dir})
		case len(views) == 0:
			return nil, fmt.Errorf("%s: classes before the first view", path)
		default:
			for _, f := range strings.Fields(line) {
				p, l, ok := strings.Cut(f, ":")
				if !ok {
					return nil, fmt.Errorf("%s: %q is not prefix:Class", path, f)
				}
				views[len(views)-1].Classes = append(views[len(views)-1].Classes, qname{p, l})
			}
		}
	}
	return views, sc.Err()
}

// mermaidName returns the class name used in diagrams.
func mermaidName(q qname) string { return strings.TrimPrefix(q.Local, "_") }

func cardinality(f *field) string {
	max := fmt.Sprint(f.Max)
	if f.Max == -1 {
		max = "*"
	}
	if fmt.Sprint(f.Min) == max {
		return max
	}
	return fmt.Sprintf("%d..%s", f.Min, max)
}

// typeLabel names the type of a member for a diagram.
func typeLabel(p *model, f *field) string {
	if f.Type.Prefix == "xs" {
		return f.Type.Local
	}
	if t := p.types[f.Type]; t != nil {
		if t.Kind == kindEnumValue && t.Text != nil {
			return mermaidName(*t.Text)
		}
		return mermaidName(t.Name)
	}
	if s := p.simples[f.Type]; s != nil {
		return mermaidName(s.Name)
	}
	return mermaidName(f.Type)
}

// diagram renders a view as a Mermaid class diagram, with the members the profile p allows.
func diagram(p *model, v view) (string, error) {
	in := map[qname]bool{}
	for _, c := range v.Classes {
		if p.types[c] == nil {
			return "", fmt.Errorf("view %s: %s is not in the profile", v.Name, c)
		}
		in[c] = true
	}
	var b strings.Builder
	fmt.Fprintf(&b, "```mermaid\nclassDiagram\n  direction %s\n", v.Direction)
	var rels []string
	for _, c := range v.Classes {
		t := p.types[c]
		name := mermaidName(c)
		var members []string
		if t.Abstract {
			members = append(members, "<<abstract>>")
		}
		for _, f := range t.Fields {
			if !f.Attr && in[f.Type] {
				rels = append(rels, fmt.Sprintf("  %s --> \"%s\" %s : %s", name, cardinality(f), mermaidName(f.Type), f.XMLName))
				continue
			}
			if isExtensionSlot(f) {
				continue // extension slots are drawn only when their type is part of the view
			}
			prefix := "+"
			if f.Attr {
				prefix = "+@"
			}
			members = append(members, fmt.Sprintf("%s%s : %s [%s]", prefix, f.XMLName, typeLabel(p, f), cardinality(f)))
		}
		if len(members) == 0 {
			fmt.Fprintf(&b, "  class %s\n", name)
		} else {
			fmt.Fprintf(&b, "  class %s {\n    %s\n  }\n", name, strings.Join(members, "\n    "))
		}
		if t.Base != nil && in[t.Base.Name] {
			rels = append(rels, fmt.Sprintf("  %s <|-- %s", mermaidName(t.Base.Name), name))
		}
	}
	sort.Strings(rels)
	for _, r := range rels {
		b.WriteString(r + "\n")
	}
	b.WriteString("```\n")
	return b.String(), nil
}

var generatedBlock = regexp.MustCompile(`(?s)(<!-- BEGIN GENERATED (?:view|table) ([a-z0-9-]+) -->\n).*?(<!-- END GENERATED (?:view|table) ([a-z0-9-]+) -->)`)

// updateDocs replaces the generated blocks of a Markdown page, diagrams ("view") and tables
// ("table"), which share one set of names. Every block must appear once.
func updateDocs(page []byte, diagrams map[string]string) ([]byte, error) {
	seen := map[string]bool{}
	var err error
	out := generatedBlock.ReplaceAllFunc(page, func(block []byte) []byte {
		m := generatedBlock.FindSubmatch(block)
		begin, end := string(m[2]), string(m[4])
		d, ok := diagrams[begin]
		switch {
		case begin != end:
			err = fmt.Errorf("block %s ends with %s", begin, end)
		case !ok:
			err = fmt.Errorf("unknown view %s", begin)
		case seen[begin]:
			err = fmt.Errorf("view %s appears twice", begin)
		}
		seen[begin] = true
		return []byte(string(m[1]) + d + string(m[3]))
	})
	if err != nil {
		return nil, err
	}
	for name := range diagrams {
		if !seen[name] {
			return nil, fmt.Errorf("view %s has no block", name)
		}
	}
	return out, nil
}

// isExtensionSlot reports whether a member is an extension slot: "_impactExtension" in v3,
// "impactExtension" in v2, of a type "_…ExtensionType".
func isExtensionSlot(f *field) bool {
	return strings.HasSuffix(f.XMLName, "Extension") && strings.HasPrefix(f.Type.Local, "_") && strings.HasSuffix(f.Type.Local, "ExtensionType")
}
