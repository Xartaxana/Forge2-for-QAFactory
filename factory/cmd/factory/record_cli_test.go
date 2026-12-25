// card: C3-1, C3-3, C3-5, C4-1

package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"factory/tools/record"
)

// Seed a bare snapshot: until the leader starts a story, the library makes the record.
func seedRecord(t *testing.T, root, id, mode string) {
	t.Helper()
	s, err := openStore(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := prepare(&s, true, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := record.Init(s, id, id, "story", "sources", mode); err != nil {
		t.Fatal(err)
	}
}

// batch writes a row packet to a file and returns its path.
func batch(t *testing.T, text string) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "rows of \u044f.json")
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

const sourceRow = `{"section":"sources","fields":{"text":"synthetic source"}}`

// Expected from S1-2: the four verbs, by --task, rows from a file; nothing is written on any refusal.
func TestRecordCLI(t *testing.T) {
	root, _ := fixture(t)
	seedRecord(t, root, "QA-1", "comparison")
	add := []string{"record", "add", "--task", "QA-1", "--stage", "sources", "--file"}
	load := []string{"record", "load", "--task", "QA-1"}
	before := invoke(t, root, 0, load...)
	many := strings.Repeat(sourceRow+",", 2000)
	for name, c := range map[string]struct{ text, want string }{
		"empty file": {"", "rows list"}, "broken": {`{"rows":[`, "rows list"}, "no rows": {`{"rows":[]}`, "nonempty"},
		"one bad of three":      {`{"rows":[` + sourceRow + `,{"section":"nosuch","fields":{"text":"a"}},` + sourceRow + `]}`, "row 2:"},
		"2000 rows and one bad": {`{"rows":[` + many + `{"section":"nosuch"}]}`, "row 2001:"},
		"writer's field":        {`{"rows":[{"by":"person"}]}`, "rows list"},
		"too large":             {strings.Repeat("x", 1<<20+1), "1 MiB"},
	} {
		if got := invoke(t, root, 1, append(add, batch(t, c.text))...); !strings.Contains(got, c.want) {
			t.Error(name, got)
		}
	}
	invoke(t, root, 1, append(add, filepath.Join(t.TempDir(), "absent"))...)
	invoke(t, root, 1, append(add, batch(t, `{"rows":[`+sourceRow+`]}`), "--group", "a")...)
	// the cli-args battery: a flag given twice, a word the shell expanded, an empty and a removed flag
	for _, bad := range [][]string{{"--task", "QA-2"}, {"extra"}, {"--story", "QA-1"}} {
		invoke(t, root, 2, append(load, bad...)...)
	}
	for want, args := range map[string][]string{
		`bad or missing value near "--story"`: {"--task", "QA-1", "--story", "QA-1"}, `near "--task"`: {"--task", "QA-1", "--task", "QA-2"},
		`near "--file=x"`: {"--task", "QA-1", "--file=x"}, "a required flag is missing: --file": {"--task", "QA-1", "--stage", "sources"},
	} {
		if got := invoke(t, root, 2, append([]string{"record", "add"}, args...)...); !strings.Contains(got, want) {
			t.Error(want, got)
		}
	}
	invoke(t, root, 2, "record", "load", "--task", "")
	invoke(t, root, 1, "record", "load", "--task", `{"a": "$(b) | 'c'"}`)
	invoke(t, root, 1, "record", "load", "--task", "QA-1", "--section", "unspecified")
	if got := invoke(t, root, 0, load...); got != before {
		t.Fatal("a refused call wrote", got)
	}
	for _, removed := range []string{"start", "empty", "check", "pause", "resume"} {
		invoke(t, root, 2, "record", removed, "--task", "QA-1")
	}
	invoke(t, root, 0, append(add, batch(t, `{"rows":[`+sourceRow+`,{"section":"questions","empty":"no_questions"}]}`))...)
	invoke(t, root, 0, "record", "revise", "--task", "QA-1", "--stage", "sources", "--id", "SRC-1", "--file", batch(t, `{"rows":[`+sourceRow+`]}`))
	invoke(t, root, 0, "record", "stale", "--task", "QA-1", "--id", "SRC-2", "--reason", "withdrawn: \"no\" $x")
	if out := invoke(t, root, 0, append(load, "--section", "sources")...); strings.TrimSpace(out) != "[]" {
		t.Fatal(out)
	}
}

func TestExitCLIIsNotAnApproval(t *testing.T) {
	root, _ := fixture(t)
	invoke(t, root, 2, "exit_check", "--story", "QA", "--stage", "sources", "--when", "after_critic")
	invoke(t, root, 2, "exit_check", "--story", "QA", "--stage", "sources", "--when", "exit", "--issued", "none")
	missing := invoke(t, root, 2, "exit_check", "--story", "QA", "--stage", "sources", "--when", "exit")
	if !strings.Contains(missing, `"verdict":"unknown"`) || strings.Contains(missing, filepath.Dir(root)) {
		t.Fatal(missing)
	}
	seedRecord(t, root, "QA", "live")
	checked := invoke(t, root, 1, "exit_check", "--story", "QA", "--stage", "sources", "--when", "exit")
	if !strings.Contains(checked, `"rule":"X1"`) || !strings.Contains(checked, `"rule":"X7"`) || strings.Contains(checked, `"verdict":"met"`) {
		t.Fatal(checked)
	}
}
