// Command gen generates the Go package datex2v3 from the DATEX II v3.7 model exported by the
// DATEX II webtool (XML Schema and JSON Schema), the RTTI profile tables of datex2v3/rtti and the
// UML class diagrams of the documentation. Both schema sets are read and cross-checked; the
// generator fails when they disagree.
//
//	gen -model DIR -out model_gen.go                              the datex2v3 package
//	gen -model DIR -profile DIR -out profile_gen.go -pkg rtti     the profile table
//	gen -model DIR -profile DIR -views FILE -docs PAGE,PAGE       the diagrams in the pages
//	gen -v2 BASE.xsd -model DIR -out model_gen.go -pkg datex2v2   the DATEX II v2 union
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
	v2Base := flag.String("v2", "", "generate a DATEX II v2 union from -model; the name of its base schema file")
	v2Profile := flag.String("v2profile", "", "with -v2: generate the profile table of this schema file of -model instead")
	v2Name := flag.String("name", "", "with -v2profile: the profile name")
	variable := flag.String("var", "profile", "with -v2profile: the name of the table variable")
	flag.Parse()
	g := generator{modelDir: *modelDir, core: strings.Split(*core, ","), log: os.Stderr}
	if *v2Base != "" && *docs != "" {
		if err := g.writeDocs(*docs, func(pages map[string][]byte) (map[string][]byte, error) {
			return g.docsV2(*v2Base, *views, pages)
		}); err != nil {
			fmt.Fprintln(os.Stderr, "gen:", err)
			os.Exit(1)
		}
		return
	}
	if *v2Base != "" {
		var src []byte
		var err error
		if *v2Profile != "" {
			src, err = g.profileV2(*v2Base, *v2Profile, profileTable{name: *v2Name, pkg: *pkg, variable: *variable, prefix: v2Prefix})
		} else {
			src, err = g.modelV2(*v2Base, *pkg)
		}
		if err == nil {
			err = os.WriteFile(*out, src, 0o600)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "gen:", err)
			os.Exit(1)
		}
		return
	}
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
		return g.writeDocs(docs, func(pages map[string][]byte) (map[string][]byte, error) {
			return g.docs(profileDir, views, pages)
		})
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
	return emitProfile(profileTable{name: filepath.Base(filepath.Clean(profileDir)), pkg: pkg, variable: "profile", prefix: "sit"}, classes)
}

// docs returns the pages with their generated diagram blocks updated.
func (g generator) docs(profileDir, viewsPath string, pages map[string][]byte) (map[string][]byte, error) {
	p, _, err := g.loadProfile(profileDir)
	if err != nil {
		return nil, err
	}
	return docsOf(p, viewsPath, pages, nil)
}

// docsV2 returns the pages with their diagram blocks of the DATEX II v2 union and their table of
// the profiles updated. A page whose name ends in _de.md gets the table in German.
func (g generator) docsV2(base, viewsPath string, pages map[string][]byte) (map[string][]byte, error) {
	m, _, err := loadModelV2(g.modelDir, base)
	if err != nil {
		return nil, err
	}
	sums, err := summarizeV2(g.modelDir, base)
	if err != nil {
		return nil, err
	}
	return docsOf(m, viewsPath, pages, func(page string) map[string]string {
		return map[string]string{"profiles": profileOverview(sums, strings.HasSuffix(page, "_de.md"))}
	})
}

// docsOf returns the pages with the diagrams of the views of a model and the blocks that tables
// returns for each page (tables may be nil).
func docsOf(p *model, viewsPath string, pages map[string][]byte, tables func(page string) map[string]string) (map[string][]byte, error) {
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
		blocks := diagrams
		if tables != nil {
			blocks = map[string]string{}
			for k, v := range diagrams {
				blocks[k] = v
			}
			for k, v := range tables(name) {
				if blocks[k] != "" {
					return nil, fmt.Errorf("%s: table %s has the name of a view", name, k)
				}
				blocks[k] = v
			}
		}
		b, err := updateDocs(page, blocks)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		out[name] = b
	}
	return out, nil
}

// modelV2 returns the Go source of the DATEX II v2 union of the schemas in the model directory.
func (g generator) modelV2(base, pkg string) ([]byte, error) {
	m, notes, err := loadModelV2(g.modelDir, base)
	if err != nil {
		return nil, err
	}
	for _, n := range notes {
		g.logf("v2: %s", n)
	}
	m.selectTypes()
	g.logf("v2: %d complex types", len(m.types))
	e := &emitter{m: m, pkg: pkg, v2: true}
	return e.emitGo()
}

// profileV2 returns the Go source of the profile table of one DATEX II v2 schema (the base schema
// itself or a profile of it), compared with the union of all schemas in the model directory.
func (g generator) profileV2(base, file string, t profileTable) ([]byte, error) {
	m, _, err := loadModelV2(g.modelDir, base)
	if err != nil {
		return nil, err
	}
	p, _, err := loadModelV2(g.modelDir, file, file)
	if err != nil {
		return nil, err
	}
	classes, err := compareProfile(m, p, func(string, ...any) {})
	if err != nil {
		return nil, err
	}
	// The namespace is the same for every v2 version; only the schema's version attribute tells
	// which one a profile is based on.
	t.baseVersion = p.files[0].Schema.Version
	if t.baseVersion == "" {
		return nil, fmt.Errorf("%s: xs:schema has no version attribute", file)
	}
	g.logf("profile %s: %d classes, based on DATEX II %s", t.name, len(classes), t.baseVersion)
	return emitProfile(t, classes)
}

// writeDocs reads the comma-separated pages, updates them and writes them back.
func (g generator) writeDocs(docs string, update func(map[string][]byte) (map[string][]byte, error)) error {
	pages := map[string][]byte{}
	for _, p := range strings.Split(docs, ",") {
		b, err := os.ReadFile(p) // #nosec G304 -- generator input
		if err != nil {
			return err
		}
		pages[p] = b
	}
	updated, err := update(pages)
	if err != nil {
		return err
	}
	for p, b := range updated {
		if err := os.WriteFile(p, b, 0o600); err != nil {
			return err
		}
	}
	return nil
}
