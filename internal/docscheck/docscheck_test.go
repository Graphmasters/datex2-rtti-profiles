package docscheck

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// skipDirs are not part of the documentation.
var skipDirs = map[string]bool{".git": true, "_site": true, ".venv": true, "node_modules": true, "testdata": true}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

func markdownFiles(t *testing.T, root string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && skipDirs[d.Name()] {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// twin returns the path of the other-language file.
func twin(path string) string {
	base := strings.TrimSuffix(path, ".md")
	if strings.HasSuffix(base, "_de") {
		return strings.TrimSuffix(base, "_de") + ".md"
	}
	return base + "_de.md"
}

func TestEveryMarkdownFileHasALinkedTwin(t *testing.T) {
	root := repoRoot(t)
	for _, path := range markdownFiles(t, root) {
		rel, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		other := twin(path)
		if _, statErr := os.Stat(other); statErr != nil {
			t.Errorf("%s: twin %s is missing", rel, filepath.Base(other))
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		head := strings.Join(firstLines(string(data), 5), "\n")
		if !strings.Contains(head, "("+filepath.Base(other)+")") {
			t.Errorf("%s: no link to %s in the first 5 lines", rel, filepath.Base(other))
		}
	}
}

func TestEveryDocsPageIsInTheNav(t *testing.T) {
	root := repoRoot(t)
	cfg, err := os.ReadFile(filepath.Join(root, "mkdocs.yml"))
	if err != nil {
		t.Fatal(err)
	}
	docs := filepath.Join(root, "docs")
	for _, path := range markdownFiles(t, docs) {
		rel, err := filepath.Rel(docs, path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(cfg), " "+filepath.ToSlash(rel)+"\n") {
			t.Errorf("docs/%s is not in the nav of mkdocs.yml", rel)
		}
	}
}

func firstLines(s string, n int) []string {
	lines := strings.SplitN(s, "\n", n+1)
	if len(lines) > n {
		lines = lines[:n]
	}
	return lines
}
