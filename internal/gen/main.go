// Command gen generates the Go package datex2v3 from the DATEX II v3.7 model exported by the
// DATEX II webtool (XML Schema and JSON Schema), the RTTI profile tables of datex2v3/rtti and the
// UML class diagrams of the documentation. Both schema sets are read and cross-checked; the
// generator fails when they disagree.
//
//	gen -model DIR -out model_gen.go                              the datex2v3 package
//	gen -model DIR -profile DIR -out profile_gen.go -pkg rtti     the profile table
//	gen -model DIR -profile DIR -views FILE -docs PAGE,PAGE       the diagrams in the pages
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	modelDir := flag.String("model", "", "directory with xsd/ and json/ of the whole v3.7 model")
	core := flag.String("core", "com,comx,sit,loc,locx,rer", "namespaces to generate")
	out := flag.String("out", "", "Go file to write")
	pkg := flag.String("pkg", "datex2v3", "package name")
	profileDir := flag.String("profile", "", "profile directory (xsd/ and json/)")
	views := flag.String("views", "", "view list of the diagrams")
	docs := flag.String("docs", "", "comma-separated Markdown pages whose generated blocks are updated")
	flag.Parse()
	g := generator{modelDir: *modelDir, core: strings.Split(*core, ","), log: os.Stderr}
	if err := g.run(*out, *pkg, *profileDir, *views, *docs); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
}

type generator struct {
	modelDir string
	core     []string
	log      io.Writer
}

func (g generator) run(out, pkg, profileDir, views, docs string) error {
	switch {
	case docs != "":
		pages := map[string][]byte{}
		for _, p := range strings.Split(docs, ",") {
			b, err := os.ReadFile(p) // #nosec G304 -- generator input
			if err != nil {
				return err
			}
			pages[p] = b
		}
		updated, err := g.docs(profileDir, views, pages)
		if err != nil {
			return err
		}
		for p, b := range updated {
			if err := os.WriteFile(p, b, 0o600); err != nil {
				return err
			}
		}
		return nil
	case out == "":
		return fmt.Errorf("-out or -docs is required")
	}
	var src []byte
	var err error
	if profileDir != "" {
		src, err = g.profile(profileDir, pkg)
	} else {
		src, err = g.model(pkg)
	}
	if err != nil {
		return err
	}
	return os.WriteFile(out, src, 0o600)
}

// logf writes a progress line; a failing log is not worth failing the generator for.
func (g generator) logf(format string, args ...any) {
	if _, err := fmt.Fprintf(g.log, format+"\n", args...); err != nil {
		return
	}
}

func (g generator) loadModel() (*model, error) {
	m, err := loadModel(g.modelDir, g.core)
	if err != nil {
		return nil, err
	}
	m.selectTypes()
	if err := m.assignJSON(); err != nil {
		return nil, err
	}
	return m, nil
}

// model returns the Go source of the datex2v3 types.
func (g generator) model(pkg string) ([]byte, error) {
	m, err := g.loadModel()
	if err != nil {
		return nil, err
	}
	n := 0
	for _, t := range m.types {
		if t.Skip == "" {
			n++
		}
	}
	g.logf("gen: %d complex types, %d generated", len(m.types), n)
	e := &emitter{m: m, pkg: pkg}
	return e.emitGo()
}

func (g generator) loadProfile(profileDir string) (*model, []profileClass, error) {
	m, err := g.loadModel()
	if err != nil {
		return nil, nil, err
	}
	p, err := loadModel(profileDir, []string{"com", "sit", "loc", "rer"})
	if err != nil {
		return nil, nil, err
	}
	classes, err := compareProfile(m, p, g.logf)
	if err != nil {
		return nil, nil, err
	}
	return p, classes, nil
}

// profile returns the Go source of the profile table.
func (g generator) profile(profileDir, pkg string) ([]byte, error) {
	_, classes, err := g.loadProfile(profileDir)
	if err != nil {
		return nil, err
	}
	g.logf("profile: %d classes", len(classes))
	return emitProfile(filepath.Base(filepath.Clean(profileDir)), pkg, classes)
}

// docs returns the pages with their generated diagram blocks updated.
func (g generator) docs(profileDir, viewsPath string, pages map[string][]byte) (map[string][]byte, error) {
	p, _, err := g.loadProfile(profileDir)
	if err != nil {
		return nil, err
	}
	views, err := readViews(viewsPath)
	if err != nil {
		return nil, err
	}
	diagrams := map[string]string{}
	for _, v := range views {
		d, err := diagram(p, v)
		if err != nil {
			return nil, err
		}
		diagrams[v.Name] = d
	}
	out := map[string][]byte{}
	for name, page := range pages {
		b, err := updateDocs(page, diagrams)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		out[name] = b
	}
	return out, nil
}
