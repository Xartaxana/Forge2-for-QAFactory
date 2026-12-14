// card: C3-1, C4-3, A27
package record_test

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	exitcheck "factory/tools/exit_check"
	"factory/tools/local"
	"factory/tools/record"
)

func TestStageBatch(t *testing.T) {
	// expected from: C3-1 K1, K9 and edges; RULES Continuity between stages.
	var r record.Record
	good := []record.Entry{
		{Section: "requirements", Text: " Keep the original text. "},
		{Section: "questions", EmptyReason: "No open questions"},
		{Section: "requirements", Text: strings.Repeat("x", 70000)},
	}
	bad := append(slices.Clone(good),
		record.Entry{Section: "questions", Text: "A question"},
		record.Entry{Section: "requirements", EmptyReason: "None"},
		good[1],
		record.Entry{Section: "findings", Text: "Found", EmptyReason: "None"},
		record.Entry{Section: "sources", EmptyReason: "  "},
		record.Entry{Section: "understanding", Text: string([]byte{0xff})},
		record.Entry{Text: "No section"},
		record.Entry{Section: "assumptions"},
	)
	err := r.Commit("sources", bad)
	for i := len(good); i < len(bad); i++ {
		if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("row %d:", i+1)) {
			t.Fatalf("missing refusal for row %d: %v", i+1, err)
		}
	}
	if r.Commit(" ", good) == nil || r.Commit("sources", nil) == nil || len(r.Read(nil)) != 0 {
		t.Fatal("invalid batch accepted or partially written")
	}
	if err := r.Commit("sources", good); err != nil {
		t.Fatal(err)
	}
	want := []record.Row{{Stage: "sources", Seq: 1, Entry: good[0]}, {Stage: "sources", Seq: 3, Entry: good[2]}}
	good[0].Text = "changed"
	got := r.Read([]string{"requirements"})
	if !slices.Equal(got, want) {
		t.Fatalf("bad scoped read: %d rows", len(got))
	}
	got[0].Text = "changed"
	all := r.Read(nil)
	if len(all) != 3 || all[0] != want[0] || all[1].Entry != good[1] || len(r.Read([]string{})) != 0 {
		t.Fatal("read leaked or lost evidence")
	}
	if len(r.Read([]string{"questions"})) != 1 || len(r.Read([]string{"findings"})) != 0 {
		t.Fatal("explicit empty and absent sections must differ")
	}
}

func TestConcurrentBatches(t *testing.T) {
	// expected from: C3-1 K4 and add: one writer assigns each batch's seq under lock.
	var r record.Record
	var wg sync.WaitGroup
	for _, stage := range []string{"sources", "product"} {
		wg.Go(func() {
			if err := r.Commit(stage, []record.Entry{{Section: "sources", Text: "A"}, {Section: "sources", Text: "B"}}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	rows := r.Read(nil)
	if len(rows) != 4 || rows[0].Stage == rows[2].Stage {
		t.Fatal("lost batch")
	}
	for i, row := range rows {
		if row.Seq != i+1 || row.Stage != rows[i/2*2].Stage {
			t.Fatalf("split or unordered batch: %v", rows)
		}
	}
}

const storyFile = "stories/Fix_1/record.yaml"

type fields = map[string]any

func work(t *testing.T) local.Store {
	t.Helper()
	return local.Store{Package: "../..", Work: t.TempDir(), ApprovedDigest: strings.Repeat("a", 64), Redact: func(raw string) string {
		return strings.ReplaceAll(raw, "private-value", "masked")
	}}
}

func start(t *testing.T, mode string) local.Store {
	t.Helper()
	s := work(t)
	if err := record.Init(s, "Fix_1", "none", "story", mode); err != nil {
		t.Fatal(err)
	}
	return s
}

func load(t *testing.T, s local.Store) record.Story {
	t.Helper()
	d, err := record.Load(s, "fix_1")
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func snapshot(t *testing.T, s local.Store) []byte {
	t.Helper()
	got, err := s.Read(storyFile)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func data(section string, values fields) record.Draft {
	return record.Draft{Section: section, Fields: values}
}

func write(t *testing.T, s local.Store, stage string, batch ...record.Draft) []string {
	t.Helper()
	ids, err := record.Add(s, "FIX_1", stage, batch)
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

func unchanged(t *testing.T, s local.Store, before []byte, err error) {
	t.Helper()
	if err == nil || !bytes.Equal(snapshot(t, s), before) {
		t.Fatalf("expected refusal without writing, got %v", err)
	}
}

func TestTypedStory(t *testing.T) {
	// expected from: C3-1 K1, K2, K7-K9, K11, K13a, frame 2a Derived.
	s := start(t, "live")
	story := load(t, s)
	if story.Mode != "live" || story.Follows != "story" || story.ApprovedPlanSeq != nil || story.Seq != 0 || len(story.Stages) != 0 || story.Story != "Fix_1" {
		t.Fatalf("bad initial header: %+v", story)
	}
	if !story.Knows("checks") || story.Knows("absent") || !slices.Contains(story.Sections(), "cases") || story.EmptyWords("bugs", "no_bugs") != "no bug drafts" || !story.EmptyAllowed("questions", "no_questions") || story.Required("absent") != nil {
		t.Fatal("snapshot missing its package schema")
	}
	long := strings.Repeat("x", 70000)
	ids := write(t, s, "sources", data("sources", fields{"text": long}),
		record.Draft{Section: "requirements", From: []string{"SRC-1"}, Fields: fields{"source": "SRC-1", "text": "condition"}},
		data("understanding", fields{"area": "  open area  ", "checking": []string{"REQ-1"}}),
		record.Draft{Section: "questions", Empty: "no_questions"},
		data("assumptions", fields{"kind": "common_logic", "about": "plan:coverage", "reason": "known pattern"}))
	if !slices.Equal(ids, []string{"SRC-1", "REQ-1", "UND-1", "Q-1", "ASM-1"}) {
		t.Fatal(ids)
	}
	write(t, s, "plan",
		data("expectations", fields{"requirement": "REQ-1", "check_group": "A"}),
		record.Draft{Section: "checks", From: []string{"EXP-1"}, Fields: fields{"requirement": "REQ-1", "then": []any{"holds", "stays"}, "level": "local", "rung": "other: local", "variant": "new", "mode": "manual"}},
		data("findings", fields{"about": "knowledge:KN-1", "outcome": "unavailable", "attempts": []string{"looked"}}),
		data("findings", fields{"about": "sources", "text": "open"}))
	write(t, s, "tests", record.Draft{Section: "results", From: []string{"CHK-1"}, Fields: fields{"obligation": "CHK-1.2", "status": "pending"}})
	story = load(t, s)
	if story.Seq != 10 || story.Live("sources")[0].Text("text") != long || story.Live("understanding")[0].Text("area") != "  open area  " || story.Live("questions")[0].Empty != "no_questions" || story.Live("expectations")[0].From[0] != "REQ-1" || len(story.Live("checks")[0].List("then")) != 2 {
		t.Fatal("lost typed content, derivation or controlled empty")
	}
	id, err := record.Revise(s, "fix_1", "plan", "REQ-1", data("requirements", fields{"text": "changed", "source": "SRC-1"}))
	if err != nil || id != "REQ-2" {
		t.Fatal(id, err)
	}
	before := snapshot(t, s)
	_, err = record.Revise(s, "Fix_1", "sources", "REQ-1", data("requirements", fields{"text": "wrong version"}))
	unchanged(t, s, before, err)
	if err := record.Stale(s, "Fix_1", []string{"REQ-1"}, "old"); err != nil {
		t.Fatal(err)
	}
	if err := record.Stale(s, "Fix_1", []string{"REQ-1"}, "again"); err != nil {
		t.Fatal(err)
	}
	story = load(t, s)
	if len(story.Live("results")) != 0 || len(story.Live("checks")) != 0 || story.Rows[1].Why != "old" || story.Live("requirements")[0].ID != "REQ-2" || story.Rows[10].Supersedes != "REQ-1" {
		t.Fatal("stale did not follow only from")
	}
	if err := record.Stale(s, "Fix_1", []string{"REQ-2"}, "withdrawn"); err != nil {
		t.Fatal(err)
	}
	if len(load(t, s).Live("requirements")) != 0 {
		t.Fatal("a superseded row was resurrected")
	}
}

func TestProtectedBatch(t *testing.T) {
	// expected from: C3-1 K1, K3, K6, K8, K9, K11, K14, K17 and FACTORY section 6.
	s := start(t, "comparison")
	write(t, s, "sources", data("sources", fields{"text": "a"}))
	before := snapshot(t, s)
	batch := []record.Draft{
		data("requirements", fields{"source": "SRC-1", "text": "ok"}),
		data("requirements", fields{"source": "SRC-99"}),
		data("requirements", fields{"speaker": "person"}),
		data("requirements", fields{"by": "critic"}),
		data("assumptions", fields{"kind": "not-known"}),
		data("findings", fields{"about": "knowledge:KN-1", "outcome": "wrong"}),
		data("findings", fields{"about": "REQ-99"}),
		data("sources", fields{"path": "/outside"}),
		data("sources", fields{"text": "private-value"}),
		data("sources", fields{"text": string([]byte{0xff})}),
		data("sources", fields{"text": false}),
		data("understanding", fields{"checking": []any{1}}),
		data("requirements", fields{"source": "REQ-1"}),
		data("delivery", fields{"doc": "test_report", "sha256": "guessed"}),
		data("questions", fields{"text": "ask", "answer": "yes"}),
		record.Draft{Section: "sources", From: []string{"SRC-99"}, Fields: fields{"text": "a"}},
		record.Draft{Section: "questions", Empty: "no_bugs"},
		record.Draft{Section: "sources", Empty: "no_sources"},
		record.Draft{Section: "unknown"},
		record.Draft{Section: "sources"},
	}
	for _, name := range []string{"passes", "permissions", "probes", "critic_findings", "reason_verdicts", "outward_writes", "launches", "exits"} {
		batch = append(batch, data(name, fields{"text": "forged"}))
	}
	ids, err := record.Add(s, "Fix_1", "sources", batch)
	unchanged(t, s, before, err)
	if len(ids) > 0 || !strings.Contains(err.Error(), "not written in mode comparison") || strings.Contains(err.Error(), "private-value") {
		t.Fatal(ids, err)
	}
	for n := 2; n <= len(batch); n++ {
		if !strings.Contains(err.Error(), fmt.Sprintf("row %d:", n)) {
			t.Fatalf("missing row %d: %v", n, err)
		}
	}
	for _, tc := range []struct {
		stage string
		batch []record.Draft
	}{
		{"sources", nil},
		{"product", []record.Draft{data("runs", fields{"status": "green"}), data("evidence", fields{"path": "stories/Fix_1/file"})}},
		{"plan", []record.Draft{data("checks", fields{"rung": "outside"})}},
		{"tests", []record.Draft{data("results", fields{"obligation": "CHK-1.5"})}},
		{"nowhere", []record.Draft{data("sources", fields{"text": "a"})}},
		{"sources", []record.Draft{{Section: "sources", Empty: "no_sources"}}},
	} {
		_, err := record.Add(s, "Fix_1", tc.stage, tc.batch)
		unchanged(t, s, before, err)
	}
	for _, mode := range []string{"live", "night"} {
		other := start(t, mode)
		_, err := record.Add(other, "Fix_1", "sources", []record.Draft{{Section: "permissions"}})
		if err == nil || mode == "night" && !strings.Contains(err.Error(), "mode night") {
			t.Fatal(mode, err)
		}
	}
}

func TestLocalPause(t *testing.T) {
	// expected from: C4-1 stopped plus local-only boundary: no approval or dispatch.
	s := start(t, "live")
	draft := data("sources", fields{"text": "a"})
	write(t, s, "sources", draft)
	before := snapshot(t, s)
	unchanged(t, s, before, record.Pause(s, "Fix_1", "sources", "private-value"))
	unchanged(t, s, before, record.Pause(s, "Fix_1", "absent", "stop"))
	unchanged(t, s, before, record.Resume(s, "Fix_1", "sources"))
	if err := record.Pause(s, "Fix_1", "sources", "local stop"); err != nil {
		t.Fatal(err)
	}
	before = snapshot(t, s)
	d := load(t, s)
	if d.Stages["sources"].Reason != "local stop" || d.Stages["sources"].State != "stopped" || d.Seq != 1 {
		t.Fatal("missing manual pause")
	}
	_, err := record.Add(s, "Fix_1", "plan", []record.Draft{draft})
	unchanged(t, s, before, err)
	_, err = record.Revise(s, "Fix_1", "sources", "SRC-1", draft)
	unchanged(t, s, before, err)
	unchanged(t, s, before, record.Stale(s, "Fix_1", []string{"SRC-1"}, "stale"))
	unchanged(t, s, before, record.Resume(s, "Fix_1", "plan"))
	unchanged(t, s, before, record.Pause(s, "Fix_1", "plan", "other"))
	if err := record.Resume(s, "Fix_1", "sources"); err != nil {
		t.Fatal(err)
	}
	d = load(t, s)
	if len(d.Stages) != 1 || d.Stages["sources"].Reason != "" || d.Stages["sources"].State != "open" || d.Seq != 1 || d.ApprovedPlanSeq != nil {
		t.Fatal("unexpected effect from local resume")
	}
	write(t, s, "sources", draft)
	before = snapshot(t, s)
	unchanged(t, s, before, record.Stale(s, "Fix_1", []string{"SRC-1", "missing"}, "stale"))
	unchanged(t, s, before, record.Stale(s, "Fix_1", []string{"SRC-1"}, " "))
}

func TestLocalFiles(t *testing.T) {
	// expected from: C3-1 K5, K10 and K15. Case and item hashes come only from the file.
	s := start(t, "live")
	const file = "stories/Fix_1/cases/notes.txt"
	write(t, s, "plan", data("checks", fields{"then": []string{"holds"}, "rung": "unit"}))
	draft := data("cases", fields{"checks": []string{"CHK-1"}, "path": file, "form": "default"})
	before := snapshot(t, s)
	_, err := record.Add(s, "Fix_1", "tests", []record.Draft{draft})
	unchanged(t, s, before, err)
	if err := s.Write(file, []byte("body")); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []fields{
		{"path": file, "checks": []string{"CHK-2"}},
		{"path": file, "sha256": "user input"},
		{"path": file, "form": "word:Q-1"},
		{"path": file, "form": "project: "},
		{"path": storyFile},
		{"path": "stories/Fix_1/../other/file"},
		{"path": "stories/other/cases/notes.txt"},
		{"place": "no file"},
	} {
		_, err := record.Add(s, "Fix_1", "tests", []record.Draft{data("cases", bad)})
		unchanged(t, s, before, err)
	}
	write(t, s, "tests", draft)
	if draft.Fields["sha256"] != nil {
		t.Fatal("mutated caller-owned fields")
	}
	before = snapshot(t, s)
	_, err = record.Revise(s, "Fix_1", "reds", "CASE-1", draft)
	unchanged(t, s, before, err)
	const updated = "stories/Fix_1/cases/rework.txt"
	if err := s.Write(updated, []byte("other")); err != nil {
		t.Fatal(err)
	}
	draft.Fields["path"] = updated
	if id, err := record.Revise(s, "Fix_1", "reds", "CASE-1", draft); err != nil || id != "CASE-2" {
		t.Fatal(id, err)
	}
	write(t, s, "report",
		data("delivery", fields{"target": "person", "doc": "test_report", "path": file}),
		data("delivery", fields{"target": "person", "item": "CASE-2", "form": "default", "path": updated}),
		data("delivery", fields{"target": "person", "item": "CASE-2", "path": "stories/Fix_1/docs/absent"}))
	story := load(t, s)
	delivered := story.Live("delivery")
	if story.Rows[1].Text("sha256") != fmt.Sprintf("%x", sha256.Sum256([]byte("body"))) || delivered[0].Text("sha256") != "" || delivered[1].Text("sha256") != fmt.Sprintf("%x", sha256.Sum256([]byte("other"))) || delivered[2].Text("sha256") != "none" || story.Live("cases")[0].From[0] != "CHK-1" {
		t.Fatal("missing item witness or document hashed as an item")
	}
	before = snapshot(t, s)
	_, err = record.Add(s, "Fix_1", "report", []record.Draft{
		data("delivery", fields{"target": "person", "path": file}),
		data("delivery", fields{"target": "person", "doc": "test_report", "path": file, "form": "default"}),
		data("delivery", fields{"target": "person", "doc": "test_report", "path": "stories/Fix_1/RecoRd.YAML"}),
		data("delivery", fields{"target": "person", "doc": "test_report", "path": "stories/Fix_1/FACTS/test_report.yaml"}),
		data("delivery", fields{"target": "person", "doc": "test_report", "path": "stories/Fix_1/docs/unknown./report"}),
	})
	unchanged(t, s, before, err)
	for row := 1; row <= 5; row++ {
		if !strings.Contains(err.Error(), fmt.Sprintf("row %d:", row)) {
			t.Fatalf("missing delivery error %d: %v", row, err)
		}
	}
}

func TestLocalLock(t *testing.T) {
	// expected from: C3-1 K4; every spelling of one story shares the pilot lock.
	s := start(t, "live")
	draft := data("sources", fields{"text": "source"})
	var group sync.WaitGroup
	for _, id := range []string{"Fix_1", "FIX_1"} {
		group.Go(func() {
			if _, err := record.Add(s, id, "sources", []record.Draft{draft, draft}); err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
	s.Wait = time.Nanosecond
	if err := record.WithLive(s, "fix_1", func(d record.Story) error {
		if d.Seq != 4 || d.Rows[3].ID != "SRC-4" {
			return errors.New("lost update")
		}
		_, err := record.Add(s, "FIX_1", "sources", []record.Draft{draft})
		if !errors.Is(err, local.ErrBusy) {
			return errors.New("lock not held through dependent write")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(s.Work, "guided-fix_1.lock")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("story lock leaked")
	}
}

func TestLocalBoundary(t *testing.T) {
	// expected from: C3-1 K5, K13a, AR-28. Never replace or silently migrate a pilot story.
	s := work(t)
	if _, err := record.Load(s, "Fix_1"); err == nil {
		t.Fatal("missing record read as empty")
	}
	for _, tc := range [][4]string{{"nul", "story", "", "live"}, {"../dir", "story", "", "live"}, {"Fix_1", "story", "story", "live"}, {"Fix_1", "none", "unknown", "live"}, {"Fix_1", "story", "", "other"}} {
		if err := record.Init(s, tc[0], tc[1], tc[2], tc[3]); err == nil {
			t.Fatalf("invalid init: %v", tc)
		}
	}
	if err := record.Init(s, "Fix_1", "story", "", "live"); err != nil {
		t.Fatal(err)
	}
	write(t, s, "sources", data("sources", fields{"text": "entry"}))
	valid := snapshot(t, s)
	for _, bad := range []string{
		`{"schema":"story-guided/1","steps":[]}`,
		`{"schema":"story-standard-pilot/1","steps":[]}`,
		`{"schema":"record/1","schema":"record/1"}`,
		strings.Replace(string(valid), `"entry"`, `"edited"`, 1),
		strings.Replace(string(valid), `"group":"",`, ``, 1),
		strings.Replace(string(valid), `"agent_word"`, `"person"`, 1),
		strings.Replace(string(valid), `"SRC-1"`, `"SRC-2"`, 1),
		strings.Replace(string(valid), `"open"`, `"cut"`, 1),
		strings.Replace(string(valid), `"approved_plan_seq":null`, `"approved_plan_seq":1`, 1),
		strings.Replace(string(valid), `"entry"`, `"private-value"`, 1),
	} {
		if err := s.Write(storyFile, []byte(bad)); err != nil {
			t.Fatal(err)
		}
		_, err := record.Load(s, "Fix_1")
		unchanged(t, s, []byte(bad), err)
		unchanged(t, s, []byte(bad), record.Init(s, "FIX_1", "none", "", "live"))
		unchanged(t, s, []byte(bad), record.Pause(s, "Fix_1", "sources", "hold"))
		unchanged(t, s, []byte(bad), record.WithLive(s, "fix_1", func(record.Story) error { return nil }))
	}
	if err := s.Write(storyFile, valid); err != nil {
		t.Fatal(err)
	}
	s.ApprovedDigest = strings.Repeat("b", 64)
	_, err := record.Load(s, "Fix_1")
	unchanged(t, s, valid, err)
	s.Redact = nil
	unchanged(t, s, valid, record.Resume(s, "Fix_1", "sources"))
}

func TestCommitAfterUnlockFailure(t *testing.T) {
	// expected from: C3-1 all or nothing. A post-replace cleanup problem is
	// not a failed add; a retry would consume another ID.
	s := start(t, "live")
	lost := false
	s.Redact = func(value string) string {
		if value == "mark" && !lost {
			lost = true
			if err := os.Remove(filepath.Join(s.Work, "guided-fix_1.lock")); err != nil {
				t.Fatal(err)
			}
		}
		return value
	}
	ids, err := record.Add(s, "Fix_1", "sources", []record.Draft{data("sources", fields{"text": "mark"})})
	if !errors.Is(err, record.ErrSaved) || !slices.Equal(ids, []string{"SRC-1"}) || load(t, s).Seq != 1 {
		t.Fatalf("commit state ambiguous: %v %v", ids, err)
	}
}

// Expected from C3-2: default_of is metadata, not a second empty outcome.
func TestEmptyOutcomeDefault(t *testing.T) {
	s := work(t)
	s.Package = t.TempDir()
	dir := filepath.Join(s.Package, "data")
	if err := os.CopyFS(dir, os.DirFS("../../data")); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "empty-outcomes.yaml")
	src, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	updated := bytes.Replace(src, []byte(`"kind": "no_bugs"`), []byte(`"kind":"no_bugs","default_of":"entry:bug-practice"`), 1)
	if bytes.Equal(src, updated) {
		t.Fatal("missing outcome fixture")
	}
	if err := os.WriteFile(file, updated, 0600); err != nil {
		t.Fatal(err)
	}
	if err := record.Init(s, "Fix_1", "none", "story", "live"); err != nil {
		t.Fatal(err)
	}
	story := load(t, s)
	if story.EmptyWords("bugs", "no_bugs") != "no bug drafts" || story.EmptyAllowed("bugs", "entry:bug-practice") {
		t.Fatal("default changed the declared outcome")
	}
}

// Expected from C4-3 K1 and silence edge; A39/A41: local text is never
// an authenticated decision. An answer completes a note, not a stage.
func TestLocalQuestion(t *testing.T) {
	for _, mode := range []string{"comparison", "night"} {
		s := start(t, mode)
		before := snapshot(t, s)
		_, err := record.AskLocal(s, "Fix_1", "sources", "What is the total?")
		unchanged(t, s, before, err)
	}
	s := start(t, "live")
	const stage = "sources"
	const prompt = "  Which total?  "
	before := snapshot(t, s)
	for _, bad := range []string{" ", "private-value"} {
		_, err := record.AskLocal(s, "Fix_1", stage, bad)
		unchanged(t, s, before, err)
	}
	id, err := record.AskLocal(s, "FIX_1", stage, prompt)
	if err != nil || id != "local:Fix_1:sources:1" {
		t.Fatal("wrong question binding", id, err)
	}
	before = snapshot(t, s)
	unchanged(t, s, before, record.Resume(s, "Fix_1", stage))
	_, err = record.AskLocal(s, "Fix_1", stage, "a second question")
	unchanged(t, s, before, err)
	for _, tc := range [][3]string{{stage, id, " "}, {stage, id, "private-value"}, {"plan", id, "x"}, {stage, "local:other:sources:1", "x"}} {
		unchanged(t, s, before, record.AnswerLocal(s, "Fix_1", tc[0], tc[1], tc[2]))
	}
	for _, bad := range [][3]string{
		{id, "local:other:sources:1", "invalid local question"},
		{"stopped", "open", "hold a stage"},
		{`"live"`, `"night"`, "invalid local question"},
	} {
		edited := bytes.ReplaceAll(before, []byte(bad[0]), []byte(bad[1]))
		if err := s.Write(storyFile, edited); err != nil {
			t.Fatal(err)
		}
		if _, err := record.Load(s, "Fix_1"); err == nil || !strings.Contains(err.Error(), bad[2]) {
			t.Fatal("unchecked question state", err)
		}
	}
	if err := s.Write(storyFile, before); err != nil {
		t.Fatal(err)
	}
	answer := "  Include tax.\n" + strings.Repeat("x", 70000) + "  "
	if err := record.AnswerLocal(s, "fix_1", stage, id, answer); err != nil {
		t.Fatal(err)
	}
	before = snapshot(t, s)
	unchanged(t, s, before, record.AnswerLocal(s, "Fix_1", stage, id, "replace"))
	_, err = record.Add(s, "Fix_1", "plan", []record.Draft{data("findings", fields{"text": "local"})})
	unchanged(t, s, before, err)
	if err := record.Resume(s, "Fix_1", stage); err != nil {
		t.Fatal(err)
	}
	if err := record.Pause(s, "Fix_1", stage, "manual"); err != nil {
		t.Fatal(err)
	}
	unchanged(t, s, snapshot(t, s), record.AnswerLocal(s, "Fix_1", stage, id, "manual is not a question"))
	if err := record.Resume(s, "Fix_1", stage); err != nil {
		t.Fatal(err)
	}
	write(t, s, "plan", data("findings", fields{"text": "local"}))
	d := load(t, s)
	notes := d.Stages[stage].LocalQuestions
	if len(notes) != 1 || notes[0].Text != prompt || notes[0].Answer != answer || d.ApprovedPlanSeq != nil ||
		d.Seq != 1 || len(d.Live("questions")) != 0 || d.Stages[stage].State != "open" {
		t.Fatal("lost clarification or unintended authority")
	}
	next, err := record.AskLocal(s, "Fix_1", stage, prompt)
	if err != nil || next == id {
		t.Fatal("question identity reused", err)
	}
	unchanged(t, s, snapshot(t, s), record.AnswerLocal(s, "Fix_1", stage, id, "old response"))
}

// expected from: C3-3 X1/X7, C4-1. A local checkpoint is not a trusted exit.
func localCheck(d record.Story, stage string) error {
	r := exitcheck.Check("../..", stage, d, nil)
	if r.ExitCode() != 3 || len(r.Unknowns) != 1 || r.Unknowns[0].Rule != "X7" {
		return fmt.Errorf("unexpected local exit: %+v", r)
	}
	return nil
}

func TestLocalRoute(t *testing.T) {
	// expected from: routes.yaml, stages.yaml, C3-1 K4 and C4-1.
	s := work(t)
	progress, err := record.StartLocal(s, "Fix_1")
	if err != nil || progress.Next != "sources" || progress.Status != "ready" || progress.X7 != "unknown" {
		t.Fatal(progress, err)
	}
	empty := func(section string) record.Draft {
		return record.Draft{Section: section, Empty: "no_" + section}
	}
	stages := []struct {
		stage string
		batch []record.Draft
	}{
		{"sources", []record.Draft{empty("sources"), empty("understanding"), empty("requirements"), empty("questions")}},
		{"product", []record.Draft{empty("runs"), empty("evidence")}},
		{"plan", []record.Draft{empty("expectations"), empty("checks"), empty("diff_hunks")}},
		{"tests", []record.Draft{empty("cases"), {Section: "tests", Empty: "no_autotests_planned"}, {Section: "links", Empty: "no_autotests_planned"}, empty("runs"), empty("results"), empty("evidence")}},
		{"reds", []record.Draft{empty("reds"), empty("bugs")}},
		{"report", []record.Draft{empty("results")}},
	}
	for i, step := range stages {
		p, err := record.ResumeLocal(s, "FIX_1")
		if err != nil || p.Next != step.stage || p.Completed != i || p.Story != "Fix_1" || p.X7 != "unknown" {
			t.Fatal(p, err)
		}
		before := snapshot(t, s)
		_, err = record.AdvanceLocal(s, "Fix_1", step.stage, nil, localCheck)
		unchanged(t, s, before, err)
		progress, err = record.AdvanceLocal(s, "Fix_1", step.stage, step.batch, localCheck)
		if err != nil || len(progress.IDs) != len(step.batch) {
			t.Fatal(progress, err)
		}
		before = snapshot(t, s)
		_, err = record.AdvanceLocal(s, "Fix_1", step.stage, step.batch, localCheck)
		unchanged(t, s, before, err)
	}
	d := load(t, s)
	if progress.Completed != 6 || progress.Status != "complete" || progress.Next != "" || progress.X7 != "unknown" || d.Seq != 18 || d.ApprovedPlanSeq != nil || len(d.Live("exits")) != 0 {
		t.Fatal(progress, d)
	}
	if err := record.Stale(s, "Fix_1", []string{"Q-1"}, "review questions"); err != nil {
		t.Fatal(err)
	}
	for i, step := range stages {
		var batch []record.Draft
		if i == 0 {
			batch = []record.Draft{empty("questions")}
		}
		p, err := record.AdvanceLocal(s, "Fix_1", step.stage, batch, localCheck)
		if err != nil || p.Completed != i+1 || len(p.IDs) != len(batch) {
			t.Fatal(p, err)
		}
	}
}

func TestLocalRepair(t *testing.T) {
	// expected from: C3-1 K4, K9, C4-1 and C4-3. One writer; no skipped
	// stage, accidental approval, unanswered question or stale checkpoint.
	s := work(t)
	if _, err := record.StartLocal(s, "Fix_1"); err != nil {
		t.Fatal(err)
	}
	req := record.Draft{Section: "requirements", From: []string{"SRC-1"}, Fields: fields{"text": "trace", "source": "SRC-1"}}
	batch := []record.Draft{data("sources", fields{"text": "story"}), req, data("understanding", fields{"goal": "trace"}), {Section: "questions", Empty: "no_questions"}}
	before := snapshot(t, s)
	_, err := record.Add(s, "Fix_1", "sources", batch)
	unchanged(t, s, before, err)
	_, err = record.AdvanceLocal(s, "Fix_1", "sources", append(batch, record.Draft{Section: "permissions"}), localCheck)
	unchanged(t, s, before, err)
	_, err = record.AdvanceLocal(s, "Fix_1", "sources", batch, nil)
	unchanged(t, s, before, err)
	var group sync.WaitGroup
	results := make(chan error, 2)
	for _, id := range []string{"Fix_1", "FIX_1"} {
		group.Go(func() { _, err := record.AdvanceLocal(s, id, "sources", batch, localCheck); results <- err })
	}
	group.Wait()
	first, second := <-results, <-results
	if (first == nil) == (second == nil) || load(t, s).Seq != 4 {
		t.Fatal("expected a single winning batch")
	}
	q, err := record.AskLocal(s, "Fix_1", "product", "what build?")
	if err != nil {
		t.Fatal(err)
	}
	before = snapshot(t, s)
	if p, err := record.ResumeLocal(s, "Fix_1"); err != nil || p.Status != "paused" {
		t.Fatal(p, err)
	}
	_, err = record.Revise(s, "Fix_1", "sources", "SRC-1", batch[0])
	unchanged(t, s, before, err)
	unchanged(t, s, before, record.Resume(s, "Fix_1", "product"))
	if err := record.AnswerLocal(s, "Fix_1", "product", q, "latest"); err != nil {
		t.Fatal(err)
	}
	if err := record.Resume(s, "Fix_1", "product"); err != nil {
		t.Fatal(err)
	}
	product := []record.Draft{{Section: "runs", Empty: "no_runs"}, {Section: "evidence", Empty: "no_evidence"}}
	before = snapshot(t, s)
	_, err = record.AdvanceLocal(s, "Fix_1", "product", product, func(d record.Story, stage string) error {
		if stage == "sources" && d.Seq == 6 {
			return errors.New("earlier debt")
		}
		return nil
	})
	unchanged(t, s, before, err)
	if _, err := record.AdvanceLocal(s, "Fix_1", "product", product, localCheck); err != nil {
		t.Fatal(err)
	}
	if ids := write(t, s, "sources", req); !slices.Equal(ids, []string{"REQ-2"}) {
		t.Fatal(ids)
	}
	if p, err := record.ResumeLocal(s, "Fix_1"); err != nil || p.Next != "sources" || p.Completed != 0 {
		t.Fatal(p, err)
	}
	before = snapshot(t, s)
	_, err = record.Revise(s, "Fix_1", "product", "SRC-1", batch[0])
	unchanged(t, s, before, err)
	if _, err := record.Revise(s, "Fix_1", "sources", "SRC-1", batch[0]); err != nil {
		t.Fatal(err)
	}
	before = snapshot(t, s)
	_, err = record.AdvanceLocal(s, "Fix_1", "sources", nil, localCheck)
	unchanged(t, s, before, err)
	req.From, req.Fields["source"] = []string{"SRC-2"}, "SRC-2"
	if p, err := record.AdvanceLocal(s, "Fix_1", "sources", []record.Draft{req}, localCheck); err != nil || p.IDs[0] != "REQ-3" {
		t.Fatal(p, err)
	}
	if err := record.Stale(s, "Fix_1", []string{"SRC-1"}, "obsolete"); err != nil {
		t.Fatal(err)
	}
	if p, err := record.ResumeLocal(s, "Fix_1"); err != nil || p.Next != "product" {
		t.Fatal(p, err)
	}
}

// Expected from: A3, C3-1 rule 7. A late check can be named second,
// or only by a test's link. Withdraw the dependent rows, not their peers.
func TestLocalLateWithdrawal(t *testing.T) {
	s := work(t)
	if _, err := record.StartLocal(s, "Fix_1"); err != nil {
		t.Fatal(err)
	}
	advance := func(stage, next string, rows ...record.Draft) {
		t.Helper()
		p, err := record.AdvanceLocal(s, "Fix_1", stage, rows, localCheck)
		if err != nil || p.Next != next {
			t.Fatal(p, err)
		}
	}
	advance("sources", "product", data("sources", fields{"text": "source"}), data("requirements", fields{"text": "original"}),
		data("understanding", fields{"goal": "basket"}), record.Draft{Section: "questions", Empty: "no_questions"})
	advance("product", "plan", record.Draft{Section: "runs", Empty: "no_runs"}, record.Draft{Section: "evidence", Empty: "no_evidence"})
	advance("plan", "tests", data("expectations", fields{"requirement": "REQ-1", "kind": "source"}),
		data("checks", fields{"requirement": "REQ-1", "then": []string{"original"}}), record.Draft{Section: "diff_hunks", Empty: "no_diff_hunks"})
	const path = "stories/Fix_1/cases.txt"
	if err := s.Write(path, []byte("Inspect basket and receipt.")); err != nil {
		t.Fatal(err)
	}
	cases := func(ids ...string) record.Draft { return data("cases", fields{"path": path, "checks": ids}) }
	link := func(test, key string) record.Draft { return data("links", fields{"test": test, "obligation": key}) }
	advance("tests", "plan", cases("CHK-1"), data("tests", fields{"checks": []string{"CHK-1"}}), link("TST-1", "CHK-1.1"),
		record.Draft{Section: "runs", Empty: "no_runs"}, record.Draft{Section: "evidence", Empty: "no_evidence"},
		data("results", fields{"obligation": "CHK-1.1", "status": "blocked"}),
		data("requirements", fields{"text": "receipt", "source": "SRC-1", "found_while": "tests"}))
	advance("plan", "tests", data("expectations", fields{"requirement": "REQ-2", "kind": "source"}),
		data("checks", fields{"requirement": "REQ-2", "then": []string{"receipt"}}))
	advance("tests", "reds", cases("CHK-1", "CHK-2"), cases("CHK-2", "CHK-1"),
		data("tests", fields{"checks": []string{"CHK-2"}}), link("TST-2", "CHK-2.1"),
		data("tests", fields{"checks": []string{"CHK-1", "CHK-2"}}), link("TST-3", "CHK-1.1"), link("TST-3", "CHK-2.1"),
		data("tests", fields{"text": "linked by obligation only"}), link("TST-4", "CHK-2.1"))
	if err := record.Stale(s, "Fix_1", []string{"REQ-2"}, "withdrawn"); err != nil {
		t.Fatal(err)
	}
	d := load(t, s)
	for section, retained := range map[string]string{"tests": "TST-1", "cases": "CASE-1", "links": "LNK-1", "checks": "CHK-1", "results": "RES-1"} {
		if got := d.Live(section); len(got) != 1 || got[0].ID != retained {
			t.Errorf("%s: expected only %s; got %d live rows", section, retained, len(got))
		}
	}
	advance("plan", "tests")
	advance("tests", "reds")
}
