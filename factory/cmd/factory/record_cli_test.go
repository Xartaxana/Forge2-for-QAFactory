// card: C3-1, C3-3, C3-5, C4-1

package main

import (
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"factory/tools/record"
)

// Seed a bare snapshot: until the leader starts a story, the library makes the record.
func seedRecord(t *testing.T, root, id string) {
	t.Helper()
	s, err := openStore(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := prepare(&s, true, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := record.Init(s, id, id, "story", "sources"); err != nil {
		t.Fatal(err)
	}
}

// started is a story's request past `free start`, no step handed yet.
func started(t *testing.T, root string) string {
	t.Helper()
	onboarded(t)
	return regexp.MustCompile("r-[a-f0-9]{8}").FindString(freeStart(t, root, 0, "--flow", "story", "--new"))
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

// The targets rows a story's first three stages owe (part T, N2), in the forms their briefs show: the list at `sources`,
// an account of it at `product` and `plan`.
const (
	listRow    = `{"section":"findings","fields":{"about":"plan:targets","text":"` + "```" + `targets\n[{\"name\":\"app\",\"weight\":\"main\"}]\n` + "```" + `"}}`
	accountRow = `{"section":"findings","fields":{"about":"plan:targets","text":"` + "```" + `targets\n[{\"target\":\"app\",\"looks\":1}]\n` + "```" + `"}}`
)

// Expected from S1-2: the four verbs, by --task, rows from a file; nothing is written on any refusal.
func TestRecordCLI(t *testing.T) {
	root, _ := fixture(t)
	id := started(t, root)
	add := []string{"record", "add", "--task", id, "--file"}
	load := []string{"record", "load", "--task", id}
	before := invoke(t, root, 0, load...)
	// S1-2 step 2: with no step in flight nothing is written, and the refusal names the way on
	refused := func() {
		t.Helper()
		kept := invoke(t, root, 0, load...)
		for _, args := range [][]string{append(add, batch(t, `{"rows":[`+sourceRow+`]}`)), {"record", "stale", "--task", id, "--id", "SRC-1", "--reason", "x"},
			{"record", "revise", "--task", id, "--id", "SRC-1", "--file", batch(t, `{"rows":[`+sourceRow+`]}`)}} {
			if got := invoke(t, root, 1, args...); !strings.Contains(got, "no row is written") || !strings.Contains(got, "factory free next --task "+id) {
				t.Error(got)
			}
		}
		if got := invoke(t, root, 0, load...); got != kept {
			t.Error("a refused verb wrote", got)
		}
	}
	refused()
	invoke(t, root, 0, "free", "next", "--task", id)
	// Q36: 1 a problem left, 2 bad arguments
	invoke(t, root, 1, "exit", "check", "--task", id)
	invoke(t, root, 2, "exit", "check")
	invoke(t, root, 2, "exit", "check", "--task", id, "--stage", "sources")
	many := strings.Repeat(sourceRow+",", 2000)
	for name, c := range map[string]struct{ text, want string }{
		"empty file": {"", "rows file is empty"}, "broken": {`{"rows":[`, "rows list"}, "no rows": {`{"rows":[]}`, "nonempty"},
		"one bad of three":      {`{"rows":[` + sourceRow + `,{"section":"nosuch","fields":{"text":"a"}},` + sourceRow + `]}`, "row 2:"},
		"2000 rows and one bad": {`{"rows":[` + many + `{"section":"nosuch"}]}`, "row 2001:"},
		"writer's field":        {`{"rows":[{"by":"person"}]}`, "rows list"},
		"too large":             {strings.Repeat("x", 1<<20+1), "over 1048576 bytes"},
	} {
		if got := invoke(t, root, 1, append(add, batch(t, c.text))...); !strings.Contains(got, c.want) {
			t.Error(name, got)
		}
	}
	invoke(t, root, 1, append(add, filepath.Join(t.TempDir(), "absent"))...)
	// the step says the stage and the group: the old flags are unknown
	for _, flag := range []string{"--stage", "--group"} {
		invoke(t, root, 2, append(add, batch(t, `{"rows":[`+sourceRow+`]}`), flag, "sources")...)
	}
	// a secret is refused by record itself, which names the field (node P2's finding)
	if got := invoke(t, root, 1, append(add, batch(t, `{"rows":[{"section":"sources","fields":{"text":"`+"AKIA"+strings.Repeat("Q", 16)+`"}}]}`))...); !strings.Contains(got, "row 1: text:") {
		t.Error("a secret in a field:", got)
	}
	// the cli-args battery: a flag given twice, a word the shell expanded, an empty and a removed flag
	for _, bad := range [][]string{{"--task", "QA-2"}, {"extra"}, {"--story", "QA-1"}} {
		invoke(t, root, 2, append(load, bad...)...)
	}
	for want, args := range map[string][]string{
		`bad or missing value near "--story"`: {"--task", "QA-1", "--story", "QA-1"}, `near "--task"`: {"--task", "QA-1", "--task", "QA-2"},
		`near "--file=x"`: {"--task", "QA-1", "--file=x"}, "a required flag is missing: --file": {"--task", "QA-1"},
	} {
		if got := invoke(t, root, 2, append([]string{"record", "add"}, args...)...); !strings.Contains(got, want) {
			t.Error(want, got)
		}
	}
	invoke(t, root, 2, "record", "load", "--task", "")
	// Q36, fix round's edge 5: the siblings of `add` without --file
	for _, args := range [][]string{{"stale", "--reason", "x"}, {"stale", "--id", "SRC-1"}, {"revise", "--file", "f"}} {
		invoke(t, root, 2, append([]string{"record", args[0], "--task", id}, args[1:]...)...)
	}
	invoke(t, root, 1, "record", "load", "--task", `{"a": "$(b) | 'c'"}`)
	invoke(t, root, 1, append(load, "--section", "unspecified")...)
	if got := invoke(t, root, 0, load...); got != before {
		t.Fatal("a refused call wrote", got)
	}
	for _, removed := range []string{"start", "empty", "check", "pause", "resume"} {
		invoke(t, root, 2, "record", removed, "--task", id)
	}
	invoke(t, root, 0, append(add, batch(t, string(rune(0xFEFF))+`{"rows":[`+sourceRow+`,{"section":"questions","empty":"no_questions"}]}`))...)
	invoke(t, root, 0, "record", "revise", "--task", id, "--id", "SRC-1", "--file", batch(t, `{"rows":[`+sourceRow+`]}`))
	invoke(t, root, 0, "record", "stale", "--task", id, "--id", "SRC-2", "--reason", "withdrawn: \"no\" $x")
	if out := invoke(t, root, 0, append(load, "--section", "sources")...); strings.TrimSpace(out) != "[]" {
		t.Fatal(out)
	}
	// S1-2: at `tests` a row lands in the group of the step in flight; rows that pass the three gates before it
	for _, rows := range []string{
		`{"section":"sources","fields":{"text":"the request"}},{"section":"requirements","fields":{"text":"a login works","source":"SRC-3"}},{"section":"understanding","empty":"no_understanding"},` + listRow,
		`{"section":"runs","empty":"no_runs"},{"section":"evidence","empty":"no_evidence"},` + accountRow,
		`{"section":"expectations","empty":"no_expectations"},{"section":"diff_hunks","empty":"no_diff_hunks"},{"section":"checks","fields":{"requirement":"REQ-1","check_group":"login"}},` + accountRow,
	} {
		invoke(t, root, 0, append(add, batch(t, `{"rows":[`+rows+`]}`))...)
		invoke(t, root, 0, "free", "next", "--task", id)
	}
	// the plan's critic is in flight: it leaves its note, then `tests` is handed
	invoke(t, root, 0, append(add, batch(t, `{"rows":[{"section":"findings","fields":{"mark":"note","text":"read","method":"independent"}}]}`))...)
	invoke(t, root, 0, "free", "next", "--task", id)
	invoke(t, root, 0, append(add, batch(t, `{"rows":[{"section":"findings","fields":{"text":"seen"}}]}`))...)
	if out := invoke(t, root, 0, append(load, "--section", "findings")...); !strings.Contains(out, `"login"`) {
		t.Error("the row lacks its group:", out)
	}
	invoke(t, root, 0, "free", "next", "--task", id) // the one return, then the dead end
	invoke(t, root, 0, "free", "next", "--task", id)
	refused()
	invoke(t, root, 0, "free", "resume", "--task", id, "--choice", "stop")
	refused()
}

// Expected from the story critic's spec, 4.3: the verbs ask who writes before they write, and a refused call leaves the
// record as it was. No code hands a critic's step yet, so its stage_start row is appended here.
func TestRecordByACritic(t *testing.T) {
	root, _ := fixture(t)
	id := started(t, root)
	invoke(t, root, 0, "free", "next", "--task", id)
	add := []string{"record", "add", "--task", id, "--file"}
	load := []string{"record", "load", "--task", id}
	marked := batch(t, `{"rows":[{"section":"findings","fields":{"mark":"open","text":"x"}}]}`)
	before := invoke(t, root, 0, load...)
	if got := invoke(t, root, 1, append(add, marked)...); !strings.Contains(got, "mark: a critic's step writes it") || invoke(t, root, 0, load...) != before {
		t.Error("a performer's mark:", got)
	}
	invoke(t, root, 0, append(add, batch(t, `{"rows":[{"section":"findings","fields":{"text":"plain"}}]}`))...)
	s, err := openStore(root)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := s.Read("free/" + id + "/stages.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	last := lines[len(lines)-1]
	if !strings.Contains(last, `"stage_start"`) {
		t.Fatal("no step in flight:", last)
	}
	if err := s.Write("free/"+id+"/stages.jsonl", append(raw, `{"critic":1,`+last[1:]+"\n"...)); err != nil {
		t.Fatal(err)
	}
	if got := invoke(t, root, 1, append(add, batch(t, `{"rows":[{"section":"checks","fields":{"level":"unit"}}]}`))...); !strings.Contains(got, "a critic changes nothing") {
		t.Error("a critic's check:", got)
	}
	for _, verb := range [][]string{{"revise", "--file", marked}, {"stale", "--reason", "r"}} {
		args := append([]string{"record", verb[0], "--task", id, "--id", "FND-1"}, verb[1:]...)
		if got := invoke(t, root, 1, args...); !strings.Contains(got, "a critic changes nothing") {
			t.Error("a critic's", verb[0], "of a row with no mark:", got)
		}
	}
	invoke(t, root, 0, append(add, marked)...)
}
