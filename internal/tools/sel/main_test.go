package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// comp builds a D2Component; members are "a:name:lower:on" or "r:role:target:lower:on".
func comp(id, name, ns string, on bool, super string, members ...string) string {
	var b strings.Builder
	b.WriteString("<D2Component><name>" + name + "</name><ID>" + id + "</ID><generate>" + bstr(on) + "</generate>")
	b.WriteString("<NamespaceName>" + ns + "</NamespaceName><isAbstract>false</isAbstract>")
	if super != "" {
		b.WriteString("<SuperD2Component>" + super + "</SuperD2Component>")
	}
	for i, m := range members {
		p := strings.Split(m, ":")
		mid := id + "_m" + string(rune('0'+i))
		switch p[0] {
		case "a":
			b.WriteString("<attributes><ID>" + mid + "</ID><name>" + p[1] + "</name><lowerBound>" + p[2] + "</lowerBound><generate>" + p[3] + "</generate></attributes>")
		case "r":
			role := ""
			if p[1] != "" {
				role = "<role>" + p[1] + "</role>"
			}
			b.WriteString("<relations><ID>" + mid + "</ID>" + role + "<target>" + p[2] + "</target><lowerBound>" + p[3] + "</lowerBound><generate>" + p[4] + "</generate></relations>")
		}
	}
	b.WriteString("</D2Component>")
	return b.String()
}

func bstr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func doc(comps ...string) string {
	return `<?xml version="1.0"?><Selection xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"><packages /><d2Components>` +
		strings.Join(comps, "") + `</d2Components></Selection>`
}

func write(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestNarrowKeepsBaseAndKeepList(t *testing.T) {
	dir := t.TempDir()
	// Base: Record with id (mandatory) on, note off. Broad: everything on, plus Extra and Unwanted.
	base := doc(
		comp("R", "Record", "Situation", true, "", "a:id:1:true", "a:note:0:false", "r::E:0:false"),
		comp("E", "Extra", "Situation", false, "", "a:x:0:false", "a:y:0:false"),
	)
	broad := doc(
		comp("R", "Record", "Situation", true, "", "a:id:1:true", "a:note:0:true", "r::E:0:true"),
		comp("E", "Extra", "Situation", true, "", "a:x:0:true", "a:y:0:true"),
		comp("U", "Unwanted", "Common", true, "R", "a:z:0:true"),
	)
	keep := "# additions\nSituation:Record extra\nExtra x\n"
	out := filepath.Join(dir, "out.sel")
	err := run(write(t, dir, "base.sel", base), write(t, dir, "broad.sel", broad), write(t, dir, "keep.txt", keep), out, false, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	var printed bytes.Buffer
	if err := run("", out, "", "", true, &printed); err != nil {
		t.Fatal(err)
	}
	want := "Situation:Extra: x\nSituation:Record: extra id\n"
	if printed.String() != want {
		t.Errorf("narrowed selection:\n%s\nwant:\n%s", printed.String(), want)
	}
}

func TestNarrowRejectsUnknownKeepEntries(t *testing.T) {
	dir := t.TempDir()
	sel := doc(comp("R", "Record", "Situation", true, "", "a:id:1:true"))
	err := run(write(t, dir, "base.sel", sel), write(t, dir, "broad.sel", sel), write(t, dir, "keep.txt", "Record nope\nMissing\n"), filepath.Join(dir, "o.sel"), false, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "Record.nope does not exist") || !strings.Contains(err.Error(), "Missing matches 0 classes") {
		t.Errorf("err = %v", err)
	}
}

func TestNarrowRejectsBaseElementsMissingFromBroad(t *testing.T) {
	dir := t.TempDir()
	base := doc(
		comp("R", "Record", "Situation", true, "", "a:id:1:true", "a:note:0:true"),
		comp("N", "New", "Situation", true, ""),
		comp("O", "Off", "Situation", false, ""),
	)
	broad := doc(comp("R", "Record", "Situation", true, "", "a:id:1:true"))
	err := run(write(t, dir, "base.sel", base), write(t, dir, "broad.sel", broad), write(t, dir, "keep.txt", ""), filepath.Join(dir, "o.sel"), false, &bytes.Buffer{})
	if err == nil {
		t.Fatal("want an error")
	}
	for _, want := range []string{
		"base class Situation:New is missing from the broad selection",
		"base member Situation:Record.note is missing from the broad selection",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error lacks %q:\n%v", want, err)
		}
	}
	if strings.Contains(err.Error(), "Off") {
		t.Errorf("a class the base does not select is reported:\n%v", err)
	}
}

func TestCheckFindsInconsistencies(t *testing.T) {
	dir := t.TempDir()
	base := doc(comp("R", "Record", "Situation", true, "", "a:id:1:false", "r:target:T:0:true"),
		comp("T", "Target", "Common", false, ""),
		comp("S", "Sub", "Common", true, "T"))
	err := run(write(t, dir, "base.sel", base), write(t, dir, "broad.sel", base), write(t, dir, "keep.txt", ""), filepath.Join(dir, "o.sel"), false, &bytes.Buffer{})
	if err == nil {
		t.Fatal("want an error")
	}
	for _, want := range []string{
		"Situation:Record.id is mandatory but not selected",
		"Situation:Record.target is selected but its target Common:Target is not",
		"Common:Sub is selected but its supertype Common:Target is not",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error lacks %q:\n%v", want, err)
		}
	}
}

func TestTreeRoundTrip(t *testing.T) {
	in := "<?xml version=\"1.0\"?>\n<Selection xmlns:xsi=\"http://www.w3.org/2001/XMLSchema-instance\">\n  <packages />\n  <a>x &amp; y</a>\n</Selection>\n"
	root, err := parseTree(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(root.bytes()); got != in {
		t.Errorf("round trip:\n%s\nwant:\n%s", got, in)
	}
}
