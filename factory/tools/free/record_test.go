// card: C3-2, A27

package free

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
	"factory/tools/testpkg"
)

// fixture makes a project (in a subfolder app/ of its repo, B-11) with its work root; pkg "" is the shipped package.
func fixture(t *testing.T, pkg string) local.Store {
	t.Helper()
	app := filepath.Join(t.TempDir(), "app")
	work := filepath.Join(app, ".light-factory")
	if err := os.MkdirAll(work, 0o700); err != nil {
		t.Fatal(err)
	}
	if pkg == "" {
		pkg = pkgRoot
	}
	return local.Store{Package: pkg, Project: app, Work: work, Redact: func(x string) string { return strings.ReplaceAll(x, "sk-SECRET1", "[redacted]") }}
}

// miniPackage is a craft index of three pages: p1 with an Outcome, p2 without, p3 CRLF; actions a1 (read for p1) and a2 (no page).
func miniPackage(t *testing.T) string {
	t.Helper()
	pkg := t.TempDir()
	for name, text := range map[string]string{
		"data/craft-pages.yaml": `{"schema":"craft-pages/1","common":{},"pages":[
			{"id":"p1","file":"factory/craft/p1.md","title":"Pone","read_when":["a1"]},
			{"id":"p2","file":"factory/craft/p2.md","title":"Ptwo","read_when":[]},
			{"id":"p3","file":"factory/craft/p3.md","title":"Pthree","read_when":[]}],
			"actions":[{"id":"a1","text":"Look"},{"id":"a2","text":"Other"}]}`,
		"craft/p1.md": "# P1\n\n## Outcome\nFirst para\njoined.\n\nSecond.\n\n## Craft\nx\n",
		"craft/p2.md": "# P2\n\n## Craft\nx\n",
		"craft/p3.md": "# P3\r\n\r\n## Outcome\r\nA\r\nB\r\n### Sub\r\nno\r\n", // CRLF; no blank line: ends at the next heading
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(pkg, name)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(pkg, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return pkg
}

// Expected from: NB spec (index.md = the mock's two lists with the Outcome's first paragraph, title only without
// one; request.md verbatim; task = the folder relative to the project root, never absolute; one writer per file).
func TestOpenWritesRecord(t *testing.T) {
	s := fixture(t, miniPackage(t))
	text := "```\nfenced\n```\n" + strings.Repeat("0123456789", 1024)
	rec, err := Open(s, Request{ID: "r1", Text: text})
	if err != nil || rec.Rel != ".light-factory/free/r1" {
		t.Fatalf("%+v %v", rec, err)
	}
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(rec.Dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if read("request.md") != text || read("pages/p2.md") != "# P2\n\n## Craft\nx\n" {
		t.Error("request or page not verbatim")
	}
	want := "# Actions a tester takes, and the craft pages for each\n\n- a1: Look. Pages: p1\n- a2: Other. Pages: none\n\n" +
		"# Pages (`.light-factory/free/r1/pages/<id>.md`): what each gives\n\n- p1: Pone\n  Gives: First para joined.\n- p2: Ptwo\n- p3: Pthree\n  Gives: A B\n"
	if got := read("index.md"); got != want {
		t.Errorf("index.md %q", got)
	}
	if _, err := os.Stat(filepath.Join(rec.Dir, "knowledge.md")); err == nil {
		t.Error("knowledge.md written for an empty store")
	}
	if _, err := Open(s, Request{ID: "r1", Text: "again"}); err == nil {
		t.Error("a second Open overwrote the record")
	}
}

// Expected from: the card's row "index of the shipped craft pages" (each action lists its pages, each page its Outcome
// paragraph); T10: ids and counts come from the shipped index itself, so craft growth keeps it green.
func TestShippedIndex(t *testing.T) {
	s := fixture(t, "")
	rec, err := Open(s, Request{ID: "r1", Text: "x"})
	ix, ixErr := pagescheck.ReadIndex(pkgRoot)
	if err != nil || ixErr != nil {
		t.Fatal(err, ixErr)
	}
	b := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "index.md")))(t)
	actions, pages, _ := strings.Cut(string(b), "\n# Pages")
	gives := 0
	for _, a := range ix.Actions {
		if !strings.Contains(actions, "\n- "+a.ID+": ") {
			t.Errorf("index.md lacks action %s", a.ID)
		}
	}
	for _, p := range ix.Pages {
		name, _ := pagescheck.PagePath(p.File)
		if src := testpkg.Ok(os.ReadFile(filepath.Join(pkgRoot, name)))(t); pagescheck.OutcomeParagraph(string(src)) != "" {
			gives++
		}
		if !strings.Contains(pages, "\n- "+p.ID+": ") {
			t.Errorf("index.md lacks page %s", p.ID)
		}
	}
	if a, g := strings.Count(actions, ". Pages: "), strings.Count(pages, "\n  Gives: "); a != len(ix.Actions) || g != gives || gives == 0 {
		t.Errorf("%d action lines, %d Gives lines\n%s", a, g, b)
	}
}

// Expected from: NB spec N8 (a work root outside the project: refused naming both, nothing written under either).
func TestOpenRefusesWorkOutsideProject(t *testing.T) {
	s := fixture(t, miniPackage(t))
	s.Work = t.TempDir()
	_, err := Open(s, Request{ID: "r1", Text: "x"})
	if err == nil || !strings.Contains(err.Error(), s.Work) || !strings.Contains(err.Error(), s.Project) || !strings.Contains(err.Error(), "factory free start") {
		t.Fatalf("%v", err)
	}
	for _, dir := range []string{s.Work, filepath.Join(s.Project, ".light-factory")} {
		if entries := testpkg.Ok(os.ReadDir(dir))(t); len(entries) != 0 {
			t.Errorf("%s written: %v", dir, entries)
		}
	}
}

// Expected from: Lead ruling 2 and F6/F7 (an id is one folder name by the store's own rule; a request over the read
// bound is refused before any write; one refusal "is not a request id"), edge "id ..", F9 (`:` and a newline refused by
// the factory's one name rule).
func TestOpenRefusesBadRequests(t *testing.T) {
	s := fixture(t, miniPackage(t))
	for _, id := range []string{"", ".", "..", "a/b", `a\b`, "CON", "x.", "a:b", "a\nb"} {
		if _, err := Open(s, Request{ID: id, Text: "x"}); err == nil || !strings.Contains(err.Error(), "is not a request id") {
			t.Errorf("%q: %v", id, err)
		}
	}
	if _, err := Open(s, Request{ID: "big", Text: strings.Repeat("x", maxRecord+1)}); err == nil || !strings.Contains(err.Error(), "shorten") {
		t.Errorf("oversize: %v", err)
	}
	if entries := testpkg.Ok(os.ReadDir(s.Work))(t); len(entries) != 0 {
		t.Errorf("written: %v", entries)
	}
	if _, err := Open(s, Request{ID: "edge", Text: strings.Repeat("x", maxRecord)}); err != nil {
		t.Errorf("a request of exactly the bound: %v", err)
	}
}
