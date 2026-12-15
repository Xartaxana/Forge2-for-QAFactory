// card: C3-1, C4-3, A27
package record_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"factory/tools/local"
	"factory/tools/record"
	"factory/tools/rows"
	"factory/tools/testpkg"
)

const storyFile = "stories/Fix_1/record.yaml"

type fields = map[string]any

func work(t *testing.T) local.Store {
	t.Helper()
	return local.Store{Package: "../..", Work: t.TempDir(), ApprovedDigest: strings.Repeat("a", 64), Redact: func(raw string) string {
		return strings.ReplaceAll(raw, "private-value", "masked")
	}}
}

// open starts a record through Init on a route read from the shipped routes.yaml
// or the free route of record-schema.yaml: no hand-built header.
func start(t *testing.T, mode string) local.Store { return open(t, mode, false) }

func startFree(t *testing.T, mode string) local.Store { return open(t, mode, true) }

func open(t *testing.T, mode string, free bool) local.Store {
	t.Helper()
	s := work(t)
	schema, err := rows.ReadSchema(s.Package)
	if err != nil {
		t.Fatal(err)
	}
	route := schema.FreeRoute
	if !free {
		routes, err := rows.Routes(s.Package)
		if err != nil {
			t.Fatal(err)
		}
		route = slices.Sorted(maps.Keys(routes))[0]
	}
	if err := record.Init(s, "Fix_1", route, "", mode); err != nil {
		t.Fatal(err)
	}
	return s
}

// reseal rewrites the record with a recomputed digest, so only the semantic
// validators can refuse it (probe M1).
func reseal(t *testing.T, s local.Store, edit func(*record.Story)) {
	t.Helper()
	var d record.Story
	if err := json.Unmarshal(snapshot(t, s), &d); err != nil {
		t.Fatal(err)
	}
	edit(&d)
	body, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(struct {
		record.Story
		ContentSHA256 string `json:"content_sha256"`
	}{d, record.Digest(body)})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Write(storyFile, out); err != nil {
		t.Fatal(err)
	}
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
	if story.Mode != "live" || story.Follows != "" || story.ApprovedPlanSeq != nil || story.Seq != 0 || len(story.Stages) != 0 || story.Story != "Fix_1" {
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
}

func TestReviseAndStale(t *testing.T) {
	s := start(t, "live")
	write(t, s, "sources", data("sources", fields{"text": "a"}),
		record.Draft{Section: "requirements", From: []string{"SRC-1"}, Fields: fields{"source": "SRC-1", "text": "condition"}})
	write(t, s, "plan", record.Draft{Section: "checks", From: []string{"REQ-1"}, Fields: fields{"requirement": "REQ-1", "then": []any{"holds"}, "level": "local", "rung": "unit", "variant": "new", "mode": "manual"}})
	write(t, s, "tests", record.Draft{Section: "results", From: []string{"CHK-1"}, Fields: fields{"obligation": "CHK-1.1", "status": "pending"}})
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
	story := load(t, s)
	if len(story.Live("results")) != 0 || len(story.Live("checks")) != 0 || story.Rows[1].Why != "old" || story.Live("requirements")[0].ID != "REQ-2" || story.Rows[4].Supersedes != "REQ-1" {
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
	for _, name := range []string{"passes", "permissions", "probes", "launches", "exits"} {
		batch = append(batch, data(name, fields{"text": "forged"}))
	}
	ids, err := record.Add(s, "Fix_1", "sources", batch)
	unchanged(t, s, before, err)
	if len(ids) > 0 || strings.Contains(err.Error(), "private-value") {
		t.Fatal(ids, err)
	}
	for n := 2; n <= len(batch); n++ {
		if !strings.Contains(err.Error(), fmt.Sprintf("row %d:", n)) {
			t.Fatalf("missing row %d: %v", n, err)
		}
	}
}

func TestRefusedStages(t *testing.T) {
	s := start(t, "comparison")
	write(t, s, "sources", data("sources", fields{"text": "a"}))
	before := snapshot(t, s)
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
	rework(t, s, draft, file)
}

func rework(t *testing.T, s local.Store, draft record.Draft, file string) {
	t.Helper()
	if draft.Fields["sha256"] != nil {
		t.Fatal("mutated caller-owned fields")
	}
	before := snapshot(t, s)
	_, err := record.Revise(s, "Fix_1", "reds", "CASE-1", draft)
	unchanged(t, s, before, err)
	const updated = "stories/Fix_1/cases/rework.txt"
	if err := s.Write(updated, []byte("other")); err != nil {
		t.Fatal(err)
	}
	draft.Fields["path"] = updated
	if id, err := record.Revise(s, "Fix_1", "reds", "CASE-1", draft); err != nil || id != "CASE-2" {
		t.Fatal(id, err)
	}
	delivery(t, s, file, updated)
}

func delivery(t *testing.T, s local.Store, file, updated string) {
	t.Helper()
	write(t, s, "report",
		data("delivery", fields{"target": "person", "doc": "test_report", "path": file}),
		data("delivery", fields{"target": "person", "item": "CASE-2", "form": "default", "path": updated}),
		data("delivery", fields{"target": "person", "item": "CASE-2", "path": "stories/Fix_1/docs/absent"}))
	story := load(t, s)
	delivered := story.Live("delivery")
	if story.Rows[1].Text("sha256") != fmt.Sprintf("%x", sha256.Sum256([]byte("body"))) || delivered[0].Text("sha256") != "" || delivered[1].Text("sha256") != fmt.Sprintf("%x", sha256.Sum256([]byte("other"))) || delivered[2].Text("sha256") != "none" || story.Live("cases")[0].From[0] != "CHK-1" {
		t.Fatal("missing item witness or document hashed as an item")
	}
	before := snapshot(t, s)
	_, err := record.Add(s, "Fix_1", "report", []record.Draft{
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

func TestCommitAfterUnlockFailure(t *testing.T) {
	// expected from: C3-1 all or nothing. A post-replace cleanup problem is
	// not a failed add; a retry would consume another ID.
	s := start(t, "live")
	lost := false
	s.Redact = func(value string) string {
		if value == "mark" && !lost {
			lost = true
			if err := os.Remove(filepath.Join(s.Work, "story-fix_1.lock")); err != nil {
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
	s.Package = testpkg.Package(t)
	file := filepath.Join(s.Package, "data", "empty-outcomes.yaml")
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
	if err := record.Init(s, "Fix_1", "story", "", "live"); err != nil {
		t.Fatal(err)
	}
	story := load(t, s)
	if story.EmptyWords("bugs", "no_bugs") != "no bug drafts" || story.EmptyAllowed("bugs", "entry:bug-practice") {
		t.Fatal("default changed the declared outcome")
	}
}

// Expected from W-564PGG: a free request keeps its evidence and resumes the
// next day; from the owner's line, a free record names no stage.
func TestFreeRecord(t *testing.T) {
	s := startFree(t, "live")
	note := func(kind string) record.Draft { return data("notes", fields{"kind": kind, "text": "t"}) }
	evidence := data("notes", fields{"kind": "evidence", "text": "seen", "path": "stories/Fix_1/evidence/run.txt"})
	ids := write(t, s, "", note("plan"), evidence, note("change"), note("question"), note("next_step"))
	if !slices.Equal(ids, []string{"NOTE-1", "NOTE-2", "NOTE-3", "NOTE-4", "NOTE-5"}) {
		t.Fatal(ids)
	}
	before := snapshot(t, s)
	_, err := record.Add(s, "Fix_1", "sources", []record.Draft{note("plan")})
	unchanged(t, s, before, err)
	if !strings.Contains(err.Error(), "names no stage") {
		t.Fatal("the stage door is missing:", err)
	}
	if err := record.Pause(s, "Fix_1", "", "wait"); err == nil || !strings.Contains(err.Error(), "kind next_step") {
		t.Fatal("pause must name the door:", err)
	}
	unchanged(t, s, before, record.Resume(s, "Fix_1", ""))
	if id, err := record.Revise(s, "Fix_1", "", "NOTE-1", note("plan")); err != nil || id != "NOTE-6" {
		t.Fatal(id, err)
	}
	next := work(t)
	next.Work = s.Work
	d, err := record.Load(next, "Fix_1")
	if err != nil || !d.Free() || d.Routed() || len(d.Live("notes")) != 5 || len(d.Stages) != 0 {
		t.Fatal("next-day load lost the rows:", err)
	}
}

// Expected from the schema's writer column: a tool-only section takes an empty
// outcome from a caller, never a row (P13).
func TestWriterColumn(t *testing.T) {
	s := startFree(t, "live")
	schema, err := rows.ReadSchema(s.Package)
	if err != nil {
		t.Fatal(err)
	}
	accepted := 0
	for name, section := range schema.Sections {
		if section.Writer != "tool" {
			continue
		}
		before := snapshot(t, s)
		_, err := record.Add(s, "Fix_1", "", []record.Draft{data(name, fields{slices.Sorted(maps.Keys(section.Fields))[0]: "x"})})
		unchanged(t, s, before, err)
		for kind := range schema.Empty[name] {
			write(t, s, "", record.Draft{Section: name, Empty: kind})
			accepted++
		}
	}
	if accepted == 0 || len(load(t, s).Rows) != accepted {
		t.Fatal("no tool section with an empty outcome", accepted)
	}
}

// Expected from probe M1: each tamper below is resealed with a fresh digest, so
// only the semantic validator can refuse it.
func TestRecordValidators(t *testing.T) {
	one := 1
	for _, tc := range []struct {
		name, want string
		free       bool
		edit       func(*record.Story)
	}{
		{"control", "", false, func(*record.Story) {}},
		{"approval", "no approval", false, func(d *record.Story) { d.ApprovedPlanSeq = &one }},
		{"by", "unverified writer", false, func(d *record.Story) { d.Rows[0].By = "person" }},
		{"obtained_by", "unverified writer", false, func(d *record.Story) { d.Rows[0].ObtainedBy = "person_confirmed" }},
		{"state done", "only local open", false, func(d *record.Story) {
			d.Stages["sources"] = record.StageState{State: "done", Since: d.Stages["sources"].Since}
		}},
		{"free row names a stage", "unknown row stage", true, func(d *record.Story) { d.Rows[0].Stage = "sources" }},
		{"routed row without a stage", "unknown row stage", false, func(d *record.Story) { d.Rows[0].Stage = "" }},
		{"follows", "follows and local", true, func(d *record.Story) { d.Follows = "story" }},
		{"local checkpoints", "follows and local", false, func(d *record.Story) { d.LocalCheckpoints = &one }},
		{"free stage map", "no stage states", true, func(d *record.Story) {
			d.Stages["sources"] = record.StageState{State: "open", Since: "2026-01-01T00:00:00Z"}
		}},
	} {
		s := open(t, "live", tc.free)
		if tc.free {
			write(t, s, "", data("notes", fields{"kind": "plan", "text": "t"}))
		} else {
			write(t, s, "sources", data("sources", fields{"text": "a"}))
		}
		reseal(t, s, tc.edit)
		_, err := record.Load(s, "Fix_1")
		if (tc.want == "") != (err == nil) || err != nil && !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: want %q, got %v", tc.name, tc.want, err)
		}
	}
}

// Expected from the piece 3 review F3: a record is admitted only at stages of
// its own route; a second route (quick: sources, report) has no plan stage.
func TestStageOffTheRoute(t *testing.T) {
	s := work(t)
	s.Package = testpkg.Package(t)
	file := filepath.Join(s.Package, "data", "routes.yaml")
	src, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	updated := bytes.Replace(src, []byte(`"rows": [`), []byte(`"rows": [
    {"id": "quick", "stages": ["sources", "report"]},`), 1)
	if bytes.Equal(src, updated) {
		t.Fatal("missing routes fixture")
	}
	if err := os.WriteFile(file, updated, 0600); err != nil {
		t.Fatal(err)
	}
	if err := record.Init(s, "Fix_1", "quick", "", "live"); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, s)
	_, err = record.Add(s, "Fix_1", "plan", []record.Draft{data("expectations", fields{"requirement": "REQ-1", "check_group": "A"})})
	unchanged(t, s, before, err)
	if !strings.Contains(err.Error(), "unknown stage") {
		t.Errorf("refused for another reason: %v", err)
	}
	if got := load(t, s).Required("plan"); got != nil {
		t.Errorf("a stage off the route requires %v", got)
	}
	_, err = record.Add(s, "Fix_1", "sources", []record.Draft{data("findings", fields{"about": "plan", "text": "open"})})
	unchanged(t, s, before, err)
	reseal(t, s, func(d *record.Story) {
		d.Stages["plan"] = record.StageState{State: "open", Since: "2026-01-01T00:00:00Z"}
	})
	if _, err := record.Load(s, "fix_1"); err == nil || !strings.Contains(err.Error(), "unknown stage") {
		t.Errorf("a resealed off-route stage loads: %v", err)
	}
}
