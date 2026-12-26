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
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"factory/tools/local"
	"factory/tools/record"
	"factory/tools/rows"
	"factory/tools/testpkg"
)

const storyFile = "free/Fix_1/record.yaml"

// own is the printed form of a file of the request's folder, from the project's root.
const own = ".light-factory/free/Fix_1/"

type fields = map[string]any

func work(t *testing.T) local.Store {
	t.Helper()
	project := t.TempDir()
	if err := os.Mkdir(filepath.Join(project, ".light-factory"), 0o700); err != nil {
		t.Fatal(err)
	}
	return local.Store{Package: "../..", Project: project, Work: filepath.Join(project, ".light-factory"), ApprovedDigest: strings.Repeat("a", 64), Redact: func(raw string) string {
		return strings.ReplaceAll(raw, "private-value", "masked")
	}}
}

// start opens a record through Init on a route read from the shipped stages.yaml: no hand-built header.
func start(t *testing.T) local.Store {
	t.Helper()
	s := work(t)
	routes, err := rows.Routes(s.Package)
	if err != nil {
		t.Fatal(err)
	}
	route := slices.Sorted(maps.Keys(routes))[0]
	if err := record.Init(s, "Fix_1", "QA-1", route, "sources"); err != nil {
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
	d, err := record.Load(s, "Fix_1")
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
	ids, err := record.Add(s, "Fix_1", stage, groupOf(stage), batch)
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

// groupOf is the group a fixture row of the stage needs: tests is the one grouped stage.
func groupOf(stage string) string {
	if stage == "tests" {
		return "g1"
	}
	return ""
}

func unchanged(t *testing.T, s local.Store, before []byte, err error) {
	t.Helper()
	if err == nil || !bytes.Equal(snapshot(t, s), before) {
		t.Fatalf("expected refusal without writing, got %v", err)
	}
}

func TestTypedStory(t *testing.T) {
	// expected from: C3-1 K1, K2, K7-K9, K11, K13a, frame 2a Derived.
	s := start(t)
	story := load(t, s)
	if story.ApprovedPlanSeq != nil || story.Seq != 0 || story.Request != "Fix_1" || story.Ticket != "QA-1" || story.Entry != "sources" || story.Schema != "record/2" {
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
		data("expectations", fields{"requirement": "REQ-1"}),
		record.Draft{Section: "checks", From: []string{"EXP-1"}, Fields: fields{"requirement": "REQ-1", "then": []any{"holds", "stays"}, "level": "local", "scale": "contract", "variant": "new", "mode": "pairing", "check_group": "A"}},
		data("findings", fields{"about": "knowledge:KN-1", "outcome": "unavailable", "attempts": []string{"looked"}}),
		data("findings", fields{"about": "sources", "text": "open"}))
	write(t, s, "tests", record.Draft{Section: "results", From: []string{"CHK-1"}, Fields: fields{"obligation": "CHK-1.2", "result": "unknown", "why": "not run yet"}})
	story = load(t, s)
	if story.Seq != 10 || story.Live("sources")[0].Text("text") != long || story.Live("understanding")[0].Text("area") != "  open area  " || story.Live("questions")[0].Empty != "no_questions" || story.Live("expectations")[0].From[0] != "REQ-1" || len(story.Live("checks")[0].List("then")) != 2 || story.Live("checks")[0].Text("scale") != "contract" || story.Live("checks")[0].Text("mode") != "pairing" {
		t.Fatal("lost typed content, derivation or controlled empty")
	}
}

func TestReviseAndStale(t *testing.T) {
	s := start(t)
	write(t, s, "sources", data("sources", fields{"text": "a"}),
		record.Draft{Section: "requirements", From: []string{"SRC-1"}, Fields: fields{"source": "SRC-1", "text": "condition"}})
	write(t, s, "plan", record.Draft{Section: "checks", From: []string{"REQ-1"}, Fields: fields{"requirement": "REQ-1", "then": []any{"holds"}, "level": "local", "scale": "unit", "variant": "new", "mode": "manual"}})
	write(t, s, "tests", record.Draft{Section: "results", From: []string{"CHK-1"}, Fields: fields{"obligation": "CHK-1.1", "result": "unknown", "why": "not run yet"}})
	id, err := record.Revise(s, "Fix_1", "plan", "", "REQ-1", data("requirements", fields{"text": "changed", "source": "SRC-1"}))
	if err != nil || id != "REQ-2" {
		t.Fatal(id, err)
	}
	before := snapshot(t, s)
	_, err = record.Revise(s, "Fix_1", "sources", "", "REQ-1", data("requirements", fields{"text": "wrong version"}))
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
	s := start(t)
	write(t, s, "sources", data("sources", fields{"text": "a"}))
	before := snapshot(t, s)
	batch := []record.Draft{
		data("requirements", fields{"source": "SRC-1", "text": "ok"}),
		data("requirements", fields{"source": "SRC-99"}),
		data("requirements", fields{"speaker": "person"}),
		data("requirements", fields{"by": "critic"}),
		data("findings", fields{"about": "REQ-99"}),
		data("findings", fields{"about": "bogus:KN-1"}),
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
	ids, err := record.Add(s, "Fix_1", "sources", "", batch)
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
	s := start(t)
	write(t, s, "sources", data("sources", fields{"text": "a"}))
	before := snapshot(t, s)
	for _, tc := range []struct {
		stage string
		batch []record.Draft
	}{
		{"sources", nil},
		{"product", []record.Draft{data("runs", fields{"status": "green"}), data("evidence", fields{"path": own + "evidence/file"})}},
		{"plan", []record.Draft{data("checks", fields{"requirement": "REQ-99"})}},
		{"tests", []record.Draft{data("results", fields{"obligation": "CHK-1.5"})}},
		{"nowhere", []record.Draft{data("sources", fields{"text": "a"})}},
		{"sources", []record.Draft{{Section: "sources", Empty: "no_sources"}}},
	} {
		_, err := record.Add(s, "Fix_1", tc.stage, groupOf(tc.stage), tc.batch)
		unchanged(t, s, before, err)
	}
}

func TestLocalFiles(t *testing.T) {
	// expected from: C3-1 K5, K10 and K15; S1-2 and Q29. The case hash comes only from the file.
	s := start(t)
	const file = own + "cases/notes.txt"
	write(t, s, "plan", data("checks", fields{"then": []string{"holds"}, "scale": "unit"}))
	draft := data("cases", fields{"checks": []string{"CHK-1"}, "path": file, "form": "gherkin"})
	before := snapshot(t, s)
	_, err := record.Add(s, "Fix_1", "tests", "g1", []record.Draft{draft})
	unchanged(t, s, before, err)
	save(t, s, file, "body")
	// the record under another name of the same file
	if err := os.Link(filepath.Join(s.Project, own+"record.yaml"), filepath.Join(s.Project, "alias.yaml")); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	link(t, s, "out", outside)
	for _, row := range []fields{{"path": file, "checks": []string{"CHK-2"}}, {"path": file, "sha256": "user input"}, {"place": "no file"}} {
		_, err := record.Add(s, "Fix_1", "tests", "g1", []record.Draft{data("cases", row)})
		unchanged(t, s, before, err)
	}
	// each path names a file that exists where the system can make one, so only the path check can refuse it
	for _, path := range []string{"../x", "out/x", "docs/x", "docs./x", "a", "factory/factory.log"} {
		save(t, s, path, "body")
	}
	project := filepath.Join(s.Project, "a")
	rooted := filepath.ToSlash(strings.TrimPrefix(project, filepath.VolumeName(project)))
	for _, path := range []string{"", "../x", "docs/../x", rooted, strings.ReplaceAll(rooted, "/", `\`), project, "out/x", "docs/x/", "docs./x", "CON.txt",
		own + "record.yaml", own + "Record.YAML", own + "record.yaml::$DATA", "alias.yaml", "factory/factory.log"} {
		_, err := record.Add(s, "Fix_1", "tests", "g1", []record.Draft{data("cases", fields{"path": path})})
		unchanged(t, s, before, err)
		if !strings.Contains(err.Error(), "path: name one ordinary file inside the project") {
			t.Error(path, err)
		}
	}
	taken := []string{file, "docs/case.md", "factory/case.md", "factory.log", "run", "run#1.txt", own + "record.yaml#x"}
	for n, path := range taken {
		body := fmt.Sprint("body ", n)
		save(t, s, path, body)
		draft.Fields["path"] = path
		id := write(t, s, "tests", draft)[0]
		row := load(t, s).Live("cases")[n]
		if row.ID != id || row.Text("sha256") != fmt.Sprintf("%x", sha256.Sum256([]byte(body))) || row.Text("form") != "gherkin" || draft.Fields["sha256"] != nil {
			t.Fatal(path, row)
		}
	}
	rework(t, s, draft)
}

// link makes name, under the project, a link to a folder.
func link(t *testing.T, s local.Store, name, target string) {
	t.Helper()
	at := filepath.Join(s.Project, name)
	if os.Symlink(target, at) == nil {
		return
	}
	if runtime.GOOS != "windows" || exec.Command("cmd", "/c", "mklink", "/J", at, target).Run() != nil { // a junction needs no privilege
		t.Fatal("no link to try")
	}
}

// Expected from S1 section 7 and P2: a lost or moved file never makes the record unreadable.
func TestProjectMovesOn(t *testing.T) {
	const file = "docs/spec.md"
	remove := func(t *testing.T, s local.Store, path string) {
		if err := os.RemoveAll(filepath.Join(s.Project, path)); err != nil {
			t.Fatal(err)
		}
	}
	for name, change := range map[string]func(*testing.T, local.Store){
		"file becomes folder": func(t *testing.T, s local.Store) { remove(t, s, file); save(t, s, file+"/x", "") },
		"parent becomes file": func(t *testing.T, s local.Store) { remove(t, s, "docs"); save(t, s, "docs", "") },
		"parent becomes link": func(t *testing.T, s local.Store) { remove(t, s, "docs"); link(t, s, "docs", t.TempDir()) },
		"backslash path": func(t *testing.T, s local.Store) {
			reseal(t, s, func(d *record.Story) { d.Rows[0].Fields["path"] = `docs\spec.md` })
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := start(t)
			save(t, s, file, "body")
			write(t, s, "sources", data("sources", fields{"path": file}))
			change(t, s)
			load(t, s)
			write(t, s, "sources", data("sources", fields{"text": "a"}))
			if err := record.Stale(s, "Fix_1", []string{"SRC-1"}, "moved"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// save writes a project file by its path from the project's root.
func save(t *testing.T, s local.Store, path, body string) {
	t.Helper()
	full := filepath.Join(s.Project, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func rework(t *testing.T, s local.Store, draft record.Draft) {
	t.Helper()
	before := snapshot(t, s)
	kept := draft.Fields["path"].(string)
	for _, spelling := range []string{kept, "./" + kept, strings.Replace(kept, "/", "//", 1), strings.ReplaceAll(kept, "/", `\`)} {
		draft.Fields["path"] = spelling
		_, err := record.Revise(s, "Fix_1", "reds", "", "CASE-7", draft)
		unchanged(t, s, before, err)
		if !strings.Contains(err.Error(), "factory record stale") {
			t.Fatal("no way out named:", err)
		}
	}
	draft.Fields["path"] = own + "cases/rework.txt"
	save(t, s, own+"cases/rework.txt", "other")
	if id, err := record.Revise(s, "Fix_1", "reds", "", "CASE-7", draft); err != nil || id != "CASE-8" {
		t.Fatal(id, err)
	}
}

func TestCommitAfterUnlockFailure(t *testing.T) {
	// expected from: C3-1 all or nothing. A post-replace cleanup problem is
	// not a failed add; a retry would consume another ID.
	s := start(t)
	lost := false
	s.Redact = func(value string) string {
		if value == "mark" && !lost {
			lost = true
			if err := os.Remove(filepath.Join(s.Work, "free-Fix_1-record.lock")); err != nil {
				t.Fatal(err)
			}
		}
		return value
	}
	ids, err := record.Add(s, "Fix_1", "sources", "", []record.Draft{data("sources", fields{"text": "mark"})})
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
	if err := record.Init(s, "Fix_1", "QA-1", "story", "sources"); err != nil {
		t.Fatal(err)
	}
	story := load(t, s)
	if story.EmptyWords("bugs", "no_bugs") != "no bug drafts" || story.EmptyAllowed("bugs", "entry:bug-practice") {
		t.Fatal("default changed the declared outcome")
	}
}

// Expected from the schema's writer column: a tool-only section takes an empty
// outcome from a caller, never a row (P13).
func TestWriterColumn(t *testing.T) {
	s := start(t)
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
		field := section.Fields[slices.Sorted(maps.Keys(section.Fields))[0]]
		_, err := record.Add(s, "Fix_1", field.FromStage, "", []record.Draft{data(name, fields{slices.Sorted(maps.Keys(section.Fields))[0]: "x"})})
		unchanged(t, s, before, err)
		if err == nil || !strings.Contains(err.Error(), "a tool writer is required") {
			t.Fatal("the writer door is not named:", err)
		}
		for kind := range schema.Empty[name] {
			write(t, s, field.FromStage, record.Draft{Section: name, Empty: kind})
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
	above, at := 2, 1
	asked := func(d *record.Story) {
		d.Rows[0].Section, d.Rows[0].ID, d.Rows[0].By, d.Rows[0].ObtainedBy = "questions", "Q-1", "factory", "tool"
	}
	for _, tc := range []struct {
		name, want string
		edit       func(*record.Story)
	}{
		{"control", "", func(*record.Story) {}},
		{"approval above seq", "inconsistent", func(d *record.Story) { d.ApprovedPlanSeq = &above }},
		{"approval at seq", "", func(d *record.Story) { d.ApprovedPlanSeq = &at }},
		{"by", "unverified writer", func(d *record.Story) { d.Rows[0].By = "person" }},
		{"obtained_by", "unverified writer", func(d *record.Story) { d.Rows[0].ObtainedBy = "person_confirmed" }},
		{"half of a tool's pair", "unverified writer", func(d *record.Story) { d.Rows[0].By = "factory" }},
		{"a tool's pair outside its section", "a tool writes only", func(d *record.Story) { d.Rows[0].By, d.Rows[0].ObtainedBy = "factory", "tool" }},
		{"a performer's row in a tool's section", "a tool writer is required", func(d *record.Story) { d.Rows[0].Section, d.Rows[0].ID = "questions", "Q-1" }},
		{"a stale factory row", "record row 1: a row the factory wrote stays as written; record a finding instead; nothing can be recorded until the original record.yaml is restored", func(d *record.Story) { asked(d); d.Rows[0].State, d.Rows[0].Why = "stale", "x" }},
		{"two empty markers live", "Q-2: revise the empty outcome or stale the existing rows first; if the factory wrote them, leave the empty outcome out for this stage and group; nothing can be recorded until the original record.yaml is restored", func(d *record.Story) {
			for n, id := range []string{"Q-1", "Q-2"} {
				d.Rows = append(d.Rows, record.Item{ID: id, Seq: n + 2, Stage: "sources", State: "live", By: "local:performer", ObtainedBy: "agent_word", Draft: record.Draft{Section: "questions", Empty: "no_questions"}})
			}
			d.Seq = 3
		}},
		{"a factory row superseded", "row the factory wrote", func(d *record.Story) {
			asked(d)
			d.Rows, d.Seq = append(d.Rows, record.Item{ID: "Q-2", Seq: 2, Stage: "sources", State: "live", By: "local:performer", ObtainedBy: "agent_word", Supersedes: "Q-1", Draft: record.Draft{Section: "questions", Empty: "no_questions"}}), 2
		}},
		{"row without a stage", "unknown row stage", func(d *record.Story) { d.Rows[0].Stage = "" }},
		{"group on an ungrouped stage", "grouped stage", func(d *record.Story) { d.Rows[0].Group = "a" }},
		{"another request", "wrong record", func(d *record.Story) { d.Request = "Fix_2" }},
		{"the old schema", "wrong record", func(d *record.Story) { d.Schema = "record/1" }},
		{"no ticket", "ticket", func(d *record.Story) { d.Ticket = "" }},
		{"entry off the route", "entry", func(d *record.Story) { d.Entry = "nowhere" }},
		{"route none", ".light-factory/free/Fix_1 names no route", func(d *record.Story) { d.Route = "none" }},
		{"route none door", "start the request again with factory free start", func(d *record.Story) { d.Route = "none" }},
	} {
		s := start(t)
		write(t, s, "sources", data("sources", fields{"text": "a"}))
		reseal(t, s, tc.edit)
		_, err := record.Load(s, "Fix_1")
		if (tc.want == "") != (err == nil) || err != nil && !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: want %q, got %v", tc.name, tc.want, err)
		}
	}
	// expected from R6 and F2: a field code writes is refused from a caller.
	s := start(t)
	before := snapshot(t, s)
	for _, key := range []string{"sha256", "bytes"} {
		_, err := record.Add(s, "Fix_1", "product", "", []record.Draft{data("runs", fields{"command": "make", key: "1"})})
		unchanged(t, s, before, err)
	}
	s = start(t)
	if _, err := record.Add(s, "Fix_1", "sources", "", []record.Draft{data("questions", fields{"text": "a"})}); err == nil || strings.Contains(err.Error(), "original record.yaml") {
		t.Errorf("a write refusal: %v", err)
	}
}

// Expected from the piece 3 review F3: a record is admitted only at stages of
// its own route; a second route (quick: sources, report) has no plan stage.
func TestStageOffTheRoute(t *testing.T) {
	s := work(t)
	s.Package = testpkg.Package(t)
	file := filepath.Join(s.Package, "data", "stages.yaml")
	src, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	updated := regexp.MustCompile(`("id": "(sources|report)",\s+"label": "[^"]+",\s+"runs_on": \["story")\]`).ReplaceAll(src, []byte(`${1},"quick"]`))
	if bytes.Equal(src, updated) {
		t.Fatal("missing stages fixture")
	}
	if err := os.WriteFile(file, updated, 0600); err != nil {
		t.Fatal(err)
	}
	if err := record.Init(s, "Fix_1", "QA-1", "quick", "sources"); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, s)
	_, err = record.Add(s, "Fix_1", "plan", "", []record.Draft{data("expectations", fields{"requirement": "REQ-1"})})
	unchanged(t, s, before, err)
	if !strings.Contains(err.Error(), "unknown stage") {
		t.Errorf("refused for another reason: %v", err)
	}
	if got := load(t, s).Required("plan"); got != nil {
		t.Errorf("a stage off the route requires %v", got)
	}
	_, err = record.Add(s, "Fix_1", "sources", "", []record.Draft{data("findings", fields{"about": "plan", "text": "open"})})
	unchanged(t, s, before, err)
	reseal(t, s, func(d *record.Story) { d.Entry = "plan" })
	if _, err := record.Load(s, "Fix_1"); err == nil || !strings.Contains(err.Error(), "unknown stage") {
		t.Errorf("a resealed off-route entry loads: %v", err)
	}
}

// Expected from S1-2: one record per request, whatever the ticket; a begun record outlives a package update;
// an absent one is refused with the start command and a read creates nothing.
func TestOneRecordPerRequest(t *testing.T) {
	s := start(t)
	_, err := record.Load(s, "r-2")
	if _, statErr := os.Stat(filepath.Join(s.Work, "free", "r-2")); err == nil || !strings.Contains(err.Error(), "factory free start --flow <route> --request-file <file>") || statErr == nil {
		t.Fatal(err, statErr)
	}
	if err := record.Init(s, "r-2", "QA-1", "bogus", "plan"); err == nil || !strings.Contains(err.Error(), "name one of story") {
		t.Fatal(err)
	}
	if err := record.Init(s, "r-2", "QA-1", "story", "plan"); err != nil {
		t.Fatal(err)
	}
	first := snapshot(t, s)
	s.ApprovedDigest = strings.Repeat("b", 64)
	if _, err := record.Add(s, "r-2", "sources", "", []record.Draft{data("sources", fields{"text": "a"})}); err != nil {
		t.Fatal(err)
	}
	second, err := record.Load(s, "r-2")
	if err != nil || second.Ticket != "QA-1" || load(t, s).Ticket != "QA-1" || len(second.Rows) != 1 || !bytes.Equal(first, snapshot(t, s)) {
		t.Fatal(err, second)
	}
}

func TestOneBadRowAndGroups(t *testing.T) {
	s := start(t)
	before := snapshot(t, s)
	batch := []record.Draft{data("sources", fields{"text": "a"}), data("nosuch", fields{"text": "b"}), data("sources", fields{"text": "c"})}
	_, err := record.Add(s, "Fix_1", "sources", "", batch)
	unchanged(t, s, before, err)
	if !strings.Contains(err.Error(), "row 2:") || strings.Contains(err.Error(), "row 1:") {
		t.Fatal(err)
	}
	batch[1] = data("sources", fields{"text": "b"})
	if ids := write(t, s, "sources", batch...); len(ids) != 3 {
		t.Fatal(ids)
	}
	before = snapshot(t, s)
	_, err = record.Add(s, "Fix_1", "plan", "x", []record.Draft{data("assumptions", fields{"text": "a"})})
	if err == nil { // assumptions is no leave of plan's grouping: the stage is ungrouped
		t.Fatal("a group on an ungrouped stage")
	}
	unchanged(t, s, before, err)
	// S1-2, step 2: a grouped stage needs the group.
	_, err = record.Add(s, "Fix_1", "tests", "", []record.Draft{data("assumptions", fields{"text": "a"})})
	unchanged(t, s, before, err)
	const group = "a \"b\"/c\nd"
	if _, err := record.Add(s, "Fix_1", "tests", group, []record.Draft{data("assumptions", fields{"text": "a"})}); err != nil {
		t.Fatal(err)
	}
	if got := load(t, s).Live("assumptions"); len(got) != 1 || got[0].Group != group {
		t.Fatal(got)
	}
}

// The fields of seams R9, parts S1-6, C1, P1, S2 N2 and D section 4, written out from the drafts.
var specFields = map[string]string{
	"sources": "kind outcome path text tried where", "understanding": "affected area checking depth goal text title",
	"requirements": "found_while placement source text why_not",
	"findings":     "about attempts gate kind lower_layer mark method outcome probe question returns text why",
	"assumptions":  "about kind reason text", "unknowns": "reason text", "delivery": "doc path",
	"questions": "answers blocks form holds n option options reply text why", "exits": "critic problems returns rounds text verdict",
	"runs":         "build build_from bytes checks command ended exit_said purpose run sha256 stand why",
	"evidence":     "absent answers_from build build_from bytes path real run sha256 shows stand substituted",
	"expectations": "kind readiness requirement source",
	"checks":       "breaks check_group executable_where impact level mode requirement scale technique then variant why",
	"diff_hunks":   "out_of_scope path requirement text",
	"cases":        "action checks form how lost origin original path place sha256 supplied_by where",
	"tests":        "absent action answers_from checks files how lost origin real requirement substituted test what where",
	"links":        "check evidence obligation test", "results": "attempts evidence obligation question quote reason result run variant where why",
	"reds": "acts bug cause change evidence ground how root_cause run tests text",
	"bugs": "build confirmed duplicates evidence expectation fact file found_by impact linked looked_around manifestations origin red_test repro scale severity severity_why source steps title",
}

// Expected from S1-6 and C1: every field a performer may write is taken and returned; old names are unknown.
func TestEveryFieldIsKept(t *testing.T) {
	s := start(t)
	save(t, s, own+"evidence/out.txt", "1 passed")
	schema, err := rows.ReadSchema(s.Package)
	if err != nil || len(schema.Sections) != len(specFields) {
		t.Fatal(err, len(schema.Sections))
	}
	ref := map[string]string{}
	for _, at := range []struct{ stage, sections string }{
		{"sources", "sources understanding requirements findings assumptions unknowns"}, {"product", "runs evidence"},
		{"plan", "expectations checks diff_hunks"}, {"tests", "cases tests links results"}, {"reds", "bugs reds"},
	} {
		for _, name := range strings.Fields(at.sections) {
			section := schema.Sections[name]
			if got := strings.Join(slices.Sorted(maps.Keys(section.Fields)), " "); got != specFields[name] {
				t.Fatalf("%s: %s", name, got)
			}
			row := fields{}
			for key, def := range section.Fields {
				kind, target, _ := strings.Cut(def.Type, ":")
				value := map[string]string{"path": own + "evidence/out.txt", "obligation": "CHK-1.1", "about": "file:a_test.go", "ref": ref[target], "refs": ref[target]}[kind]
				if target == "*" {
					value = ref["sources"]
				} else if len(def.Enum) > 0 {
					value = def.Enum[0]
				} else if value == "" && (kind == "text" || kind == "list") {
					value = "aborted by the lab " + key
				}
				if key == "quote" {
					value = "1 passed" // the words of the run's own file
				}
				switch {
				case value == "": // a reference to a section with no row yet
				case kind == "list" || kind == "refs":
					row[key] = []string{value}
				case key != "sha256" && key != "bytes": // measured by code
					row[key] = value
				}
			}
			ref[name] = write(t, s, at.stage, data(name, row))[0]
			kept := load(t, s).Live(name)[0]
			for key := range row {
				if fmt.Sprint(kept.Fields[key]) != fmt.Sprint(row[key]) {
					t.Fatal(name, key, kept.Fields[key])
				}
			}
		}
	}
	before := snapshot(t, s)
	for _, old := range []record.Draft{data("results", fields{"status": "green"}), data("checks", fields{"rung": "unit"}), data("knowledge_writes", fields{"text": "a"}),
		data("bugs", fields{"text": "a"}), data("tests", fields{"path": "a"}), data("expectations", fields{"check_group": "a"})} {
		_, err := record.Add(s, "Fix_1", "tests", "g1", []record.Draft{old})
		unchanged(t, s, before, err)
		if !strings.Contains(err.Error(), "record-schema.yaml") && !strings.Contains(err.Error(), "stages.yaml") {
			t.Fatal(old, err)
		}
	}
}

// The record-file battery: a record the factory did not write is refused and left as it is.
func TestRecordFileBattery(t *testing.T) {
	s := start(t)
	good := string(snapshot(t, s))
	for name, text := range map[string]string{
		"empty": "", "broken": good[:len(good)/2], "key absent": strings.Replace(good, `"entry":"sources",`, "", 1),
		"key null": strings.Replace(good, `"QA-1"`, "null", 1), "wrong type": strings.Replace(good, `"seq":0`, `"seq":"0"`, 1),
		"duplicate key": strings.Replace(good, `"seq":0`, `"seq":0,"seq":0`, 1), "extra key": strings.Replace(good, `"seq":0`, `"follows":"x","seq":0`, 1),
		"out of range": strings.Replace(good, `"seq":0`, `"seq":-1`, 1), "edited by hand": strings.Replace(good, "QA-1", "QA-2", 1),
		"very large": good + strings.Repeat(" ", 8<<20),
	} {
		if err := s.Write(storyFile, []byte(text)); err != nil {
			t.Fatal(err)
		}
		if _, err := record.Add(s, "Fix_1", "sources", "", []record.Draft{data("sources", fields{"text": "a"})}); err == nil || string(snapshot(t, s)) != text {
			t.Error(name, err)
		}
	}
}

// Expected from S2 N3: the empty row of a change nobody could read is taken, an unknown kind is refused.
func TestUnreadableChange(t *testing.T) {
	s := start(t)
	before := snapshot(t, s)
	_, err := record.Add(s, "Fix_1", "plan", "", []record.Draft{{Section: "diff_hunks", Empty: "change_unknown"}})
	unchanged(t, s, before, err)
	write(t, s, "plan", record.Draft{Section: "diff_hunks", Empty: "change_unreadable"})
}

// Expected from the story critic's spec, 4.3 (its table) and E3: a critic writes marked findings alone, and nobody else
// writes or settles a mark.
func TestMayWrite(t *testing.T) {
	s := start(t)
	finding := func(f fields) []record.Draft { return []record.Draft{data("findings", f)} }
	mark := func(word string) []record.Draft { return finding(fields{"mark": word, "text": "x"}) }
	ids := write(t, s, "sources", mark("open")[0], finding(fields{"text": "plain"})[0])
	marked, plain := ids[0], ids[1]
	from := mark("open")
	from[0].From = []string{plain}
	check := []record.Draft{data("checks", fields{"level": "unit"})}
	rests := []record.Draft{data("checks", fields{"level": "unit"})}
	rests[0].From = []string{marked}
	const performers, settles, critics = "a critic's step writes it", "a critic settles it", "a critic changes nothing"
	for _, tc := range []struct {
		name   string
		critic bool
		id     string
		draft  []record.Draft
		want   string
	}{
		{"a performer's mark", false, "", mark("fixed"), performers},
		{"a performer's revise of a marked row", false, marked, finding(fields{"text": "y"}), settles},
		{"a performer's stale of a marked row", false, marked, nil, settles},
		{"a performer's answer about a finding", false, "", finding(fields{"about": marked, "why": "w"}), ""},
		{"a performer's row resting on a finding", false, "", rests, "from: " + marked},
		{"a critic's check", true, "", check, critics},
		{"a critic's unmarked finding", true, "", finding(fields{"text": "x"}), critics},
		{"a critic's own word as mark", true, "", mark("critical"), critics},
		{"a critic's finding with from", true, "", from, critics},
		{"a critic's revise of an unmarked row", true, plain, mark("open"), critics},
		{"a critic's stale of an unmarked row", true, plain, nil, critics},
		{"a critic's stale of a marked row", true, marked, nil, critics},
		{"a critic's revise to fixed", true, marked, mark("fixed"), ""},
		{"a row the record lacks", true, "FND-99", nil, ""},
	} {
		err := record.MayWrite(s, "Fix_1", tc.id, tc.draft, tc.critic)
		if (err == nil) != (tc.want == "") || err != nil && !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: want %q, got %v", tc.name, tc.want, err)
		}
	}
}
