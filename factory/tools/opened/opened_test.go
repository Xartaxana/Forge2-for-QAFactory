// card: L-343JGZ (node N2)

package opened

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"factory/tools/local"
	"factory/tools/paths"
	"factory/tools/testpkg"
)

func put(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Expected from the N2 card's test (2) and Matcher line: `**` a whole segment is zero or more, `*` never crosses `/`, `<n>` is digits
// only, `?` one rune, names fold as paths.Same folds; many wildcards on a long name end (the memo), not hang.
func TestMatch(t *testing.T) {
	long := strings.Repeat("a", 60)
	for _, c := range []struct {
		glob, rel string
		want      bool
	}{
		{"tests/**/x_test.go", "tests/x_test.go", true},
		{"tests/**/x_test.go", "tests/a/b/x_test.go", true},
		{"tests/**/x_test.go", "tests/a/y_test.go", false},
		{"src/*.go", "src/b.go", true},
		{"src/*.go", "src/a/b.go", false},
		{"checks/<n>.md", "checks/12.md", true},
		{"checks/<n>.md", "checks/1.said.md", false},
		{"checks/<n>.md", "checks/.md", false},
		{"?.go", "é.go", true},
		{"?.go", "ab.go", false},
		{"src/**", "src", true},
		{"src/Ünï/**", "src/Ünï/a.go", true},
		{"src/**", "", false},
		{"Src/**", "src/a.go", paths.Same("S", "s")},
		{strings.Repeat("a*", 12) + "b", long, false},
		{strings.Repeat("**/", 12) + "b", strings.Repeat("a/", 40) + "c", false},
	} {
		if got := Match(c.glob, c.rel); got != c.want {
			t.Errorf("Match(%q, %q) = %v", c.glob, c.rel, got)
		}
	}
}

// Expected from the card's edges: `<`, `[`, `{`, a backslash, `..`, an absolute path -> the below-the-root door; only wildcard segments
// -> the tests-pattern door (F9 a); a named pattern passes.
func TestRefuse(t *testing.T) {
	below, tests := "below the project root", "name the folder or file pattern of the tests"
	for glob, door := range map[string]string{
		"src/<n>.go": below, "src/[a]*.go": below, "src/{a,b}/**": below, `src\**`: below, "src/../x/**": below, "/etc/**": below, "src/..": below,
		"**": tests, "**/*": tests, "*/**": tests, "*": tests, "?/*": tests, "": tests,
		"src/**": "", "a..b/**": "", "tests/**/x_test.go": "", "*.go": "", "src/ünï code/$(x)|'a'*": "",
	} {
		err := Refuse(glob)
		if door == "" && err != nil || door != "" && (err == nil || !strings.Contains(err.Error(), door)) {
			t.Errorf("Refuse(%q) = %v, door %q", glob, err, door)
		}
	}
	if v := filepath.VolumeName(`C:/x`); v != "" && Refuse("C:/x/**") == nil {
		t.Error("a drive path passed")
	}
}

// Expected from the card's Branch line: folder -> HEAD, file -> gitdir (relative or absolute) -> HEAD; ref -> its name, a commit id
// itself, no repository none; a HEAD that is absent, empty, another ref kind, over 4 KiB, not UTF-8 or a bad pointer -> unknown.
func TestBranch(t *testing.T) {
	id := strings.Repeat("ab", 20)
	root := t.TempDir()
	for name, c := range map[string]struct{ head, want string }{
		"main": {"ref: refs/heads/main\n", "main"}, "crlf": {"\ufeffref: refs/heads/feat/x\r\n", "feat/x"}, "sha": {id + "\n", id},
		"absent": {"", Unknown}, "tag": {"ref: refs/tags/v1\n", Unknown}, "empty ref": {"ref: refs/heads/\n", Unknown}, "reftable": {"ref: refs/heads/.invalid\n", Unknown},
		"big": {"ref: refs/heads/" + strings.Repeat("a", 5000), Unknown}, "bytes": {"ref: refs/heads/\xff\xfe\n", Unknown},
	} {
		if c.head != "" {
			put(t, filepath.Join(root, name, ".git", "HEAD"), c.head)
		} else {
			put(t, filepath.Join(root, name, ".git", "x"), "")
		}
		if got := Branch(filepath.Join(root, name, "src", "deep")); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
	put(t, filepath.Join(root, "repo", ".git", "worktrees", "w", "HEAD"), "ref: refs/heads/other\n")
	for name, c := range map[string]struct{ file, want string }{
		"relative": {"gitdir: ../repo/.git/worktrees/w\n", "other"}, "absolute": {"gitdir: " + filepath.ToSlash(filepath.Join(root, "repo", ".git", "worktrees", "w")) + "\n", "other"},
		"no prefix": {"repo/.git/worktrees/w\n", Unknown}, "missing": {"gitdir: nowhere\n", Unknown}, "empty": {"", Unknown},
	} {
		put(t, filepath.Join(root, "wt-"+name, ".git"), c.file)
		if got := Branch(filepath.Join(root, "wt-"+name)); got != c.want {
			t.Errorf("worktree %s: %q, want %q", name, got, c.want)
		}
	}
	if got := Branch(t.TempDir()); got != None {
		t.Errorf("no repository above the temp folder: %q", got)
	}
}

// Expected from the card's test (1) and the record-file battery: a row opens its glob on its branch only; another branch, a renamed one
// and an unknown one open nothing; a store that is absent, empty, torn, mistyped, over the bound reads as no row and says what it skipped.
// opens is what a reader of the store does: a standing row on the branch checked out now whose glob matches rel; an unreadable
// store and an unknown branch open nothing.
func opens(s local.Store, rel string) bool {
	rows, _, err := Read(s)
	if err != nil {
		return false
	}
	here := Branch(s.Project)
	return Allowed(Standing(rows, here), rel)
}

func TestStore(t *testing.T) {
	proj := t.TempDir()
	s := local.Store{Work: t.TempDir(), Project: proj}
	head := filepath.Join(proj, ".git", "HEAD")
	put(t, head, "ref: refs/heads/main\n")
	allows := func() bool { return opens(s, "src/a_test.go") }
	if rows, skipped, err := Read(s); len(rows) != 0 || skipped != 0 || err != nil || allows() {
		t.Fatal("an absent store", rows, skipped, err)
	}
	if err := Add(s, Row{Glob: "src/**", Branch: "main", Option: "yes please", Question: 1}); err == nil {
		t.Error("words made a row")
	}
	for _, r := range []Row{{Glob: "tests/**", Branch: "main"}, {Glob: "src/**", Branch: Unknown}, {Glob: "src/**", Branch: "dev"}} {
		r.Option, r.Question = "allow", 1
		if err := Add(s, r); err != nil || allows() {
			t.Fatalf("%+v opens: %v", r, err)
		}
	}
	if err := Add(s, Row{Glob: "src/**", Branch: "main", Task: "t", Question: 1, Option: "allow", At: "now"}); err != nil || !allows() {
		t.Fatal("her row does not open", err)
	}
	if err := os.Remove(head); err != nil { // an unreadable HEAD with an unknown-branch row opens nothing (guard of the standing rows)
		t.Fatal(err)
	}
	put(t, filepath.Join(proj, ".git", "x"), "")
	if allows() {
		t.Error("an unknown branch opens")
	}
	put(t, head, "ref: refs/heads/main\n")
	if opens(s, "other/a_test.go") {
		t.Error("a path no glob matches opens")
	}
	lib, row := func() bool { return opens(s, "lib/a_test.go") }, func(branch, option string) {
		if err := Add(s, Row{Glob: "lib/**", Branch: branch, Question: 1, Option: option}); err != nil {
			t.Fatal(err)
		}
	}
	for i, step := range []struct {
		branch, option string
		open           bool
	}{{"main", "allow", true}, {"dev", "deny", true}, {"main", "deny", false}, {"main", "allow", true},
		// spec 20261223: a later Any row replaces the branch rows; her later keep_closed on a branch closes there
		{Any, "deny", false}, {Any, "allow", true}, {"main", "deny", false}} {
		if row(step.branch, step.option); lib() != step.open {
			t.Fatalf("step %d %+v: open is %v", i, step, !step.open)
		}
	}
	for i, step := range []struct { // two patterns over one file: the later answer decides, the rest of the wider one stands
		glob, option string
		part, rest   bool
	}{{"w/**", "allow", true, true}, {"w/e2e/**", "deny", false, true}, {"w/**", "allow", true, true}, {"w/**", "deny", false, false}, {"w/e2e/**", "allow", true, false}} {
		if err := Add(s, Row{Glob: step.glob, Branch: Any, Question: 1, Option: step.option}); err != nil || opens(s, "w/e2e/a.ts") != step.part || opens(s, "w/a.ts") != step.rest {
			t.Fatalf("overlap step %d %+v: %v", i, step, err)
		}
	}
	// spec 20261223 edges: the Any place stays open elsewhere; an unreadable HEAD opens nothing; with no repository it stands
	put(t, head, "ref: refs/heads/renamed\n")
	bare := local.Store{Work: s.Work, Project: t.TempDir()}
	if !lib() || !opens(bare, "lib/a_test.go") {
		t.Error("an Any place is closed off its closed branch")
	}
	put(t, head, "ref: refs/tags/v1\n")
	if lib() {
		t.Error("an unknown branch opens an Any place")
	}
	put(t, head, "ref: refs/heads/renamed\n")
	if allows() {
		t.Error("a renamed branch still opens")
	}
	put(t, head, "ref: refs/heads/main\n")
	// expected from the spec's edge "branch unknown": a deny stands unless an allow of its glob and branch (or of Any) lifted it
	blind := local.Store{Work: t.TempDir(), Project: proj}
	put(t, head, "ref: refs/tags/v1\n")
	for i, c := range []struct {
		deny, allow string
		denied      bool
	}{{"main", "", true}, {"", "main", false}, {"main", "main", false}, {"main", "dev", true}, {"main", Any, false}, {Any, "main", true}} {
		glob := fmt.Sprintf("u%d/**", i)
		for _, r := range []Row{{Branch: c.deny, Option: "deny"}, {Branch: c.allow, Option: "allow"}} {
			if r.Glob, r.Question = glob, 1; r.Branch != "" {
				testpkg.Must(t, Add(blind, r))
			}
		}
		rows, _, err := Read(blind)
		now, rel := Standing(rows, Branch(proj)), fmt.Sprintf("u%d/a", i)
		if err != nil || Denied(now, rel) != c.denied || Allowed(now, rel) {
			t.Errorf("unknown branch %d %+v: denied %v %v", i, c, Denied(now, rel), err)
		}
	}
	put(t, head, "ref: refs/heads/main\n")
	store := filepath.Join(s.Work, File)
	for name, c := range map[string]struct {
		text        string
		rows, skips int
	}{
		"torn":     {`{"glob":"src/**","branch":"main","option":"allow","question":1}` + "\n" + `{"glob":"src/*`, 1, 1},
		"bom crlf": {"\ufeff" + `{"glob":"src/**","branch":"main","option":"allow","question":1}` + "\r\n", 1, 0},
		"null":     {`{"glob":null,"branch":"main","option":"allow","question":1}`, 0, 1},
		"type":     {`{"glob":"src/**","branch":"main","option":"allow","question":"1"}`, 0, 1},
		"dup":      {`{"glob":"x","glob":"src/**","branch":"main","option":"allow","question":1}`, 1, 0},
		"extra":    {`{"glob":"src/**","branch":"main","option":"allow","question":1,"why":"x"}`, 1, 0},
		"range":    {`{"glob":"src/**","branch":"main","option":"allow","question":0}`, 0, 1},
		"words":    {`{"glob":"src/**","branch":"main","option":"yes please","question":1}`, 0, 1},
		"binary":   {"\xff\xfe\x00{", 0, 1},
		"empty":    {"", 0, 0},
	} {
		put(t, store, c.text)
		rows, skips, err := Read(s)
		if err != nil || len(rows) != c.rows || skips != c.skips || allows() != (c.rows == 1) {
			t.Errorf("%s: rows %d skipped %d %v allows %v", name, len(rows), skips, err, allows())
		}
	}
	put(t, store, `{"glob":"src/**","branch":"main","option":"keep_closed","question":1}`) // 1.0.0's refusal (item 7a)
	if rows, skips, err := Read(s); err != nil || skips != 0 || len(rows) != 1 || rows[0].Option != "deny" || allows() {
		t.Error("an old row does not stand as a refusal", rows, skips, err)
	}
	put(t, store, strings.Repeat(" ", Max)+"\n")
	if _, _, err := Read(s); err == nil || allows() {
		t.Error("a store over the bound opens or reads", err)
	}
}

// Expected from the card's Count line (S20): the walk stops AT the cap's next entry (10000 entries are not "more", 10001 are), the
// first 20 matches are kept with the count, `.git` is not walked, a link is one entry and never followed.
func TestCount(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < Cap-1; i++ {
		put(t, filepath.Join(root, "d", fmt.Sprintf("f%05d.go", i)), "")
	}
	put(t, filepath.Join(root, ".git", "objects", "x.go"), "")
	f, err := Count(root, "d/**")
	if err != nil || f.More || f.N != Cap-1 || len(f.First) != First || f.First[0] != "d/f00000.go" {
		t.Fatalf("at the cap: %+v %v", f, err)
	}
	put(t, filepath.Join(root, "d", "last.go"), "")
	if f, err = Count(root, "d/**"); err != nil || !f.More || f.N != Cap-1 {
		t.Fatalf("beyond the cap: %+v %v", f, err)
	}
	work := t.TempDir()
	put(t, filepath.Join(work, "src", "a_test.go"), "")
	put(t, filepath.Join(work, ".light-factory", "free", "x", "a_test.go"), "")
	if f, err = Count(work, "**/*_test.go"); err != nil || f.N != 1 || f.First[0] != "src/a_test.go" {
		t.Errorf("the work root's patches are counted: %+v %v", f, err)
	}
	t.Run("links", func(t *testing.T) {
		loop := t.TempDir()
		put(t, filepath.Join(loop, "a.go"), "")
		if !testpkg.Symlink(t, loop, filepath.Join(loop, "loop")) {
			t.Skip("no link")
		}
		if f, err := Count(loop, "**"); err != nil || f.N != 2 || f.More {
			t.Errorf("a link loop: %+v %v", f, err)
		}
	})
	if _, err = Count(filepath.Join(work, "absent"), "**"); err == nil {
		t.Error("an absent root counted")
	}
}

// Expected from: spec r4 N2 item 4 and test 13.
func TestLines(t *testing.T) {
	s := local.Store{Work: t.TempDir(), Project: t.TempDir()}
	testpkg.Must(t, os.Mkdir(filepath.Join(s.Work, "dir.jsonl"), 0o755))
	put(t, filepath.Join(s.Work, "big.jsonl"), strings.Repeat(" ", Max)+"\n")
	put(t, filepath.Join(s.Work, "crlf.jsonl"), "\ufeff{}\r\n\r\n{}\r\n")
	put(t, filepath.Join(s.Work, "torn.jsonl"), "{}\n{\"a")
	for _, c := range []struct {
		name           string
		taken, skipped int
		fails          bool
	}{{"missing.jsonl", 0, 0, false}, {"crlf.jsonl", 2, 0, false}, {"torn.jsonl", 1, 1, false}, {"dir.jsonl", 0, 0, true}, {"big.jsonl", 0, 0, true}} {
		taken := 0
		skipped, err := Lines(s, c.name, func(line []byte) bool {
			ok := string(line) == "{}"
			if ok {
				taken++
			}
			return ok
		})
		if taken != c.taken || skipped != c.skipped || (err != nil) != c.fails {
			t.Errorf("%s: taken %d skipped %d %v", c.name, taken, skipped, err)
		}
	}
}
