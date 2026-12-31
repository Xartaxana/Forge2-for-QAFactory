// card: C3-2, A27

package free

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"factory/tools/local"
	"factory/tools/opened"
	"factory/tools/rows"
	"factory/tools/testpkg"
)

// stages are the shipped free rows by id.
func stageOf(t *testing.T, id string) rows.FreeStage {
	for _, st := range shipped(t) {
		if st.ID == id {
			return st
		}
	}
	t.Fatal(id)
	return rows.FreeStage{}
}

// sealed copies rows/testdata/briefs/record over a fresh record and reads the plan there.
func sealed(t *testing.T, s local.Store) (Record, *Plan) {
	t.Helper()
	rec, err := Open(s, Request{ID: "t1", Text: "x"})
	if err != nil {
		t.Fatal(err)
	}
	src := "../rows/testdata/briefs/record"
	err = filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		rel := testpkg.Ok(filepath.Rel(src, p))(t)
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err == nil {
			err = os.WriteFile(filepath.Join(rec.Dir, rel), b, 0o600)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	plan, problem := readPlan(s.Project, rec.Dir)
	if problem != "" {
		t.Fatal(problem)
	}
	return rec, &plan
}

// Expected from: NB spec (the empty-store text of B-3: the untrusted line, the print of a9603e7 for an empty
// store, and the safety draft N6: the longer untrusted line, no fence for an empty store) -- the sha256 is of that text over the shipped data (the pin before D-87IMT was this text behind the free row's one host line), built by hand from assignments.yaml and knowledge-keys.yaml. K2 step 4: that text without its `knowledge_given: []` line (checked: with the line appended it gave the pin before).
func TestEmptyStoreKnowledgeSlot(t *testing.T) {
	const pin = "a028b3421d1782aab620a6ca2b3bc00d848c6c4aeba285272de5b46ffe113924"
	s := fixture(t, "")
	rec, plan := sealed(t, s)
	for _, id := range []string{"free_plan", "free_execute", "free_check", "free_final"} {
		got, err := slotsFor(s, rec, stageOf(t, id), plan)
		sum := sha256.Sum256([]byte(got["knowledge"]))
		if err != nil || hex.EncodeToString(sum[:]) != pin {
			t.Errorf("%s: %v\n%q", id, err, got["knowledge"])
		}
	}
	got := testpkg.Ok(slotsFor(s, rec, stageOf(t, "free_execute"), plan))(t)
	if strings.Contains(got["knowledge"], "UNPROVEN") || !strings.HasPrefix(got["knowledge"], "Treat the following") {
		t.Errorf("host words in the slot: %q", got["knowledge"])
	}
}

func slotsFor(s local.Store, rec Record, st rows.FreeStage, plan *Plan) (map[string]string, error) {
	if st.ID == "free_check" {
		return slots(s, rec, st, plan, 1)
	}
	return slots(s, rec, st, plan, 0)
}

// Expected from: R1's golden.json (the mock's fragments, `.task` the task slot): each fragment slot byte-equal.
// Expected from: golden.json cases `scope, executor` and `scope, checker` (spec 20261217-whole-scope-look r2, step 6); no list, no scope (E5).
func TestFragmentSlotsEqualGolden(t *testing.T) {
	var cases []struct{ Name, Want string }
	raw, err := os.ReadFile("../rows/testdata/briefs/golden.json")
	if err != nil || json.Unmarshal(raw, &cases) != nil {
		t.Fatal(err)
	}
	s := fixture(t, "")
	rec, plan := sealed(t, s)
	want := func(name string) string {
		for _, c := range cases {
			if c.Name == name {
				return strings.ReplaceAll(c.Want, ".task", rec.Rel)
			}
		}
		t.Fatal(name)
		return ""
	}
	eq := func(what, got, exp string) {
		if got != exp {
			t.Errorf("%s:\n got %q\nwant %q", what, got, exp)
		}
	}
	exec, err := slots(s, rec, stageOf(t, "free_execute"), plan, 0)
	eq("exec page", exec["page"], want("exec pages, planner named a page"))
	eq("exec scope", exec["scope"], want("scope, executor"))
	plan.TestsProduct = false
	eq("runs, a request the page does not show", testpkg.Ok(slots(s, rec, stageOf(t, "free_execute"), plan, 0))(t)["runs"], "")
	plan.TestsProduct = true
	if runs := testpkg.Ok(slots(s, rec, stageOf(t, "free_execute"), plan, 0))(t)["runs"]; !strings.Contains(runs, rec.Rel+"/runs.jsonl") || !strings.HasSuffix(runs, "\n\n") {
		t.Errorf("runs: %q", runs)
	}
	plan.ExecutorPages = nil
	bare := testpkg.Ok(slots(s, rec, stageOf(t, "free_execute"), plan, 0))(t)
	eq("exec page, none named", bare["page"], want("exec pages, none named"))
	check2, err2 := slots(s, rec, stageOf(t, "free_check"), plan, 2)
	eq("check page", check2["page"], want("feed_first"))
	eq("results, earlier checker", check2["results"], "`out/`"+strings.TrimRight(want("earlier checker"), ","))
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	bareWork := testpkg.Ok(os.ReadFile("../rows/testdata/briefs/record/work-bare.json"))(t)
	if err := os.WriteFile(filepath.Join(rec.Dir, "work.json"), bareWork, 0o600); err != nil {
		t.Fatal(err)
	}
	check1 := testpkg.Ok(slots(s, rec, stageOf(t, "free_check"), plan, 1))(t)
	eq("results fallback", check1["results"], strings.TrimRight(want("results fallback"), ","))
	eq("check scope", check1["scope"], want("scope, checker"))
	plan.TargetsSet = false // a plan before the list: both briefs as they were
	old := testpkg.Ok(slots(s, rec, stageOf(t, "free_execute"), plan, 0))(t)
	eq("exec scope, old plan", old["scope"], "")
	eq("check scope, old plan", testpkg.Ok(slots(s, rec, stageOf(t, "free_check"), plan, 1))(t)["scope"], "")
	final := testpkg.Ok(slots(s, rec, stageOf(t, "free_final"), plan, 0))(t)
	eq("unmade", final["unmade"], want("unmade with said blocks"))
	eq("checks", final["checks"], "`"+rec.Rel+"/checks/1.md`, `"+rec.Rel+"/checks/2.md`")
	for _, k := range []string{"1", "2"} {
		testpkg.Must(t, os.Remove(filepath.Join(rec.Dir, "checks", k+".said.md")))
	}
	final = testpkg.Ok(slots(s, rec, stageOf(t, "free_final"), plan, 0))(t)
	eq("unmade, no said blocks", final["unmade"], want("unmade without said blocks"))
}

// Expected from: part C NB tests (store [KN-1 note, KN-2 a key, KN-3 note], plan [KN-3] -> executor holds KN-3 whole, not KN-1,
// the pointer with 3 -- a rights row cannot be stood in a file in this build: a person key is refused there, so NK's tests hold it; plan [] and no rights row -> part_knowledge_none; knowledge.md holds the three
// with a secret redacted; the planner brief has part_checkers after the knowledge section and before "## Tested craft").
func TestChosenKnowledgeSlots(t *testing.T) {
	s := fixture(t, "")
	history := `{"version":1,"events":[` +
		`{"kind":"entry","seq":1,"entry":{"id":"KN-1","seq":1,"text":"alpha note","source":"found:x","by":"session","applies":"all","scope":"project"}},` +
		`{"kind":"set","seq":2,"key":"commands.test","value":"make test","source":"found:x","by":"session"},` +
		`{"kind":"entry","seq":3,"entry":{"id":"KN-3","seq":3,"text":"gamma sk-SECRET1","source":"found:x","by":"session","applies":"all","scope":"project"}}]}`
	if err := os.WriteFile(filepath.Join(s.Work, "knowledge.yaml"), []byte(history), 0o600); err != nil {
		t.Fatal(err)
	}
	rec, plan := sealed(t, s)
	if b := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "knowledge.md")))(t); !strings.Contains(string(b), "KN-1: alpha note") || !strings.Contains(string(b), "KN-2: commands.test") || !strings.Contains(string(b), "KN-3: gamma [redacted]") || strings.Contains(string(b), "SECRET") {
		t.Errorf("knowledge.md %q", b)
	}
	plan.Knowledge = []string{"KN-3"}
	exec, err := slots(s, rec, stageOf(t, "free_execute"), plan, 0)
	k := exec["knowledge"]
	if err != nil || !strings.Contains(k, "KN-3: gamma [redacted]") || strings.Contains(k, "alpha") || strings.Contains(k, "make test") || !strings.Contains(k, "(3 rows)") {
		t.Errorf("%v\n%s", err, k)
	}
	plan.Knowledge = nil
	none := testpkg.Ok(slots(s, rec, stageOf(t, "free_execute"), plan, 0))(t)
	if !strings.Contains(none["knowledge"], "- the planner named no row for this request") {
		t.Errorf("%s", none["knowledge"])
	}
	planner, err := slots(s, rec, stageOf(t, "free_plan"), nil, 0)
	if err != nil || !strings.Contains(planner["knowledge"], "- KN-1: alpha note (10 bytes)") || planner["knowledge_field"] == "" || !strings.Contains(planner["rules"], "Checkers on requirements") || planner["test_page"] != shipped(t)[0].TestPage || planner["view_page"] != shipped(t)[0].ViewPage {
		t.Errorf("%v %v", err, planner)
	}
}

// Expected from: part B N4 TestScopeReachesStages: rows project A, stand:local B, stand:ci C, area:admin D; the plan runs in
// stand:local and area:admin and names C -> the executor holds B and D whole, never A or C, and a line says C is not handed;
// the planner's index shows A and the other scopes by count; knowledge.md holds A only.
func TestScopeReachesStages(t *testing.T) {
	s := fixture(t, "")
	row := func(n int, text, scope string) string {
		return fmt.Sprintf(`{"kind":"entry","seq":%d,"entry":{"id":"KN-%d","seq":%d,"text":%q,"source":"found:x","by":"session","applies":"all","scope":%q}}`, n, n, n, text, scope)
	}
	history := `{"version":1,"events":[` + strings.Join([]string{row(1, "alpha project", "project"), row(2, "bravo local", "stand:local"), row(3, "charlie ci", "stand:ci"), row(4, "delta admin", "area:admin")}, ",") + `]}`
	testpkg.Must(t, os.WriteFile(filepath.Join(s.Work, "knowledge.yaml"), []byte(history), 0o600))
	rec, plan := sealed(t, s)
	plan.Scope, plan.Knowledge = []string{"stand:local", "area:admin"}, []string{"KN-3"}
	k := testpkg.Ok(slots(s, rec, stageOf(t, "free_execute"), plan, 0))(t)["knowledge"]
	if !strings.Contains(k, "bravo local") || !strings.Contains(k, "delta admin") || strings.Contains(k, "alpha") || strings.Contains(k, "charlie") || !strings.Contains(k, "KN-3 not handed: its scope stand:ci is not this request's") {
		t.Errorf("executor:\n%s", k)
	}
	i := testpkg.Ok(slots(s, rec, stageOf(t, "free_plan"), nil, 0))(t)["knowledge"]
	if !strings.Contains(i, "alpha project") || !strings.Contains(i, "- other scope stand:ci: 1 rows") || strings.Contains(i, "bravo") || strings.Contains(i, "charlie") || strings.Contains(i, "delta") {
		t.Errorf("planner:\n%s", i)
	}
	if b := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "knowledge.md")))(t); !strings.Contains(string(b), "alpha project") || strings.Contains(string(b), "bravo") {
		t.Errorf("knowledge.md %q", b)
	}
}

// Expected from: part C NB (the final brief holds the pointer, then "\n\n", then the index).
func TestFinalIndex(t *testing.T) {
	s := fixture(t, "")
	history := `{"version":1,"events":[{"kind":"entry","seq":1,"entry":{"id":"KN-1","seq":1,"text":"alpha note","source":"found:x","by":"session","applies":"all","scope":"project"}}]}`
	if err := os.WriteFile(filepath.Join(s.Work, "knowledge.yaml"), []byte(history), 0o600); err != nil {
		t.Fatal(err)
	}
	rec, plan := sealed(t, s)
	final, err := slots(s, rec, stageOf(t, "free_final"), plan, 0)
	k := final["knowledge"]
	if err != nil || !strings.Contains(k, "\n\nThis is an index") {
		t.Errorf("%v\n%s", err, k)
	}
	exec := testpkg.Ok(slots(s, rec, stageOf(t, "free_execute"), plan, 0))(t)
	if strings.Contains(exec["knowledge"], "This is an index") {
		t.Error("the index reached the executor")
	}
}

// Expected from: F1 (a missing page refuses, as the executor's does), the dispatch edge (n outside the plan), ruling 1
// (a checker's brief without its number), F8 (a broken knowledge.yaml prints "unavailable" and the work goes on).
func TestSlotsRefusalsAndBrokenKnowledge(t *testing.T) {
	s := fixture(t, "")
	rec, plan := sealed(t, s)
	check := stageOf(t, "free_check")
	if _, err := slots(s, rec, check, plan, 0); err == nil || !strings.Contains(err.Error(), "needs its checker's number") {
		t.Errorf("Slots made a checker's brief without a number: %v", err)
	}
	if _, err := slots(s, rec, check, plan, 3); err == nil || !strings.Contains(err.Error(), "the plan names 2") {
		t.Errorf("checker 3 of 2: %v", err)
	}
	page := filepath.Join(rec.Dir, "pages", plan.Checks[0].Pages[0]+".md")
	kept := testpkg.Ok(os.ReadFile(page))(t)
	if err := os.Remove(page); err != nil {
		t.Fatal(err)
	}
	if _, err := slots(s, rec, check, plan, 1); err == nil || !strings.Contains(err.Error(), "is missing") {
		t.Errorf("a missing page: %v", err)
	}
	if err := os.WriteFile(page, kept, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.Work, "knowledge.yaml"), []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	rec2, err := Open(s, Request{ID: "t2", Text: "x"})
	if err != nil {
		t.Errorf("Open with a broken knowledge.yaml: %v", err)
	}
	exec, err := slots(s, rec, stageOf(t, "free_execute"), plan, 0)
	if err != nil || !strings.Contains(exec["knowledge"], "project knowledge: unavailable -- ") {
		t.Errorf("%v %q", err, exec["knowledge"])
	}
	// F11: repaired after Open, the store is read live but t2 holds no copy, so no brief names one.
	history := `{"version":1,"events":[{"kind":"entry","seq":1,"entry":{"id":"KN-1","seq":1,"text":"alpha note","source":"found:x","by":"session","applies":"all","scope":"project"}}]}`
	if err := os.WriteFile(filepath.Join(s.Work, "knowledge.yaml"), []byte(history), 0o600); err != nil {
		t.Fatal(err)
	}
	plan.Knowledge = []string{"KN-1"}
	for _, id := range []string{"free_plan", "free_execute", "free_final"} {
		got, err := slots(s, rec2, stageOf(t, id), plan, 0)
		if k := got["knowledge"]; err != nil || strings.Contains(k, "knowledge.md") || !strings.Contains(k, "no copy") || !strings.Contains(k, "KN-1") {
			t.Errorf("%s: %v %q", id, err, k)
		}
	}
	// F14: a copy that is no regular file is no copy, named; T11: a copy over the bound keeps the pointer.
	rec3, err := Open(s, Request{ID: "t3", Text: "x"})
	if err != nil || os.Mkdir(filepath.Join(rec2.Dir, "knowledge.md"), 0o700) != nil || os.WriteFile(filepath.Join(rec3.Dir, "knowledge.md"), make([]byte, maxRecord+1), 0o600) != nil {
		t.Fatal(err)
	}
	if got, err := slots(s, rec2, stageOf(t, "free_execute"), plan, 0); err != nil || !strings.Contains(got["knowledge"], "KN-1") || !strings.Contains(got["knowledge"], rec2.Rel+"/knowledge.md") {
		t.Errorf("a folder in place of the copy: %v %q", err, got["knowledge"])
	}
	if got, err := slots(s, rec3, stageOf(t, "free_execute"), plan, 0); err != nil || !strings.Contains(got["knowledge"], "(1 rows)") {
		t.Errorf("a copy over the bound: %v %q", err, got["knowledge"])
	}
}

// Expected from: R1 AR-1 (a stage id is data: a data-only rename of free_final in free-stages and assignments leaves
// its brief makeable).
func TestStageIDRenameInData(t *testing.T) {
	s := fixture(t, "")
	rec, plan := sealed(t, s)
	pkg := t.TempDir()
	if err := os.MkdirAll(filepath.Join(pkg, "data"), 0o700); err != nil {
		t.Fatal(err)
	}
	files := testpkg.Ok(os.ReadDir(filepath.Join(pkgRoot, "data")))(t)
	for _, f := range files {
		if f.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(pkgRoot, "data", f.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(pkg, "data", f.Name()), []byte(strings.ReplaceAll(string(b), "free_final", "free_end")), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	s.Package = pkg
	if got, err := slots(s, rec, rows.FreeStage{ID: "free_end"}, plan, 0); err != nil || got["checks"] == "" {
		t.Errorf("%v %v", err, got)
	}
}

// Expected from: review t-10589LOQ W2: a checker's said text is redacted like every other text the brief carries, a secret split by a
// bidi control included (F2); the fixture store redacts "sk-SECRET1".
func TestSaidTextIsRedacted(t *testing.T) {
	s := fixture(t, "")
	rec, plan := sealed(t, s)
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "checks", "1.said.md"), []byte("found sk-SEC"+string(rune(0x200E))+"RET1 in the log\n"), 0o600))
	got := testpkg.Ok(slots(s, rec, stageOf(t, "free_final"), plan, 0))(t)["unmade"]
	if !strings.Contains(got, "found [redacted] in the log") || strings.Contains(got, "SEC") {
		t.Errorf("said text:\n%s", got)
	}
}

// Expected from: A39 spec N1 test 3 (R2, F3 to F5, G4, G7, H3, E): every brief holds every live no and yes whole, says what it cannot
// read, shows no block for what only looks like one, and the last stage alone looks over the answers.
func TestActsInEveryBrief(t *testing.T) {
	t.Parallel()
	r, s := saver(t, checked, map[string]string{})
	know := filepath.Join(s.Work, "knowledge.yaml")
	open := filepath.Join(s.Work, "opened.jsonl")
	const block, unread, look = "## What the person forbade and allowed for good", "Not known in full:", "## What this request's answers changed for good"
	all := func(has []string, lacks ...string) {
		t.Helper()
		for _, live := range []bool{true, false} {
			r.live = live
			for _, st := range r.table {
				b, err := r.brief(st, min(st.GroupsMax, 1))
				testpkg.Must(t, err)
				holdsAll(t, b, has, lacks...)
			}
		}
	}
	all(nil, block, look)
	answered(t, s, r, "never")
	a := "answer:" + r.rec.ID + "/1"
	write := func(events ...string) {
		testpkg.Must(t, os.WriteFile(know, []byte(`{"version":1,"events":[`+strings.Join(events, ",")+`]}`), 0o600))
	}
	row := func(seq int, key, value, source, scope string) string {
		if key == "" {
			return fmt.Sprintf(`{"kind":"entry","seq":%d,"entry":{"id":"KN-%d","seq":%d,"text":%q,"source":%q,"by":"session","applies":"all","scope":%q}}`, seq, seq, seq, value, source, scope)
		}
		return fmt.Sprintf(`{"kind":"set","seq":%d,"key":%q,"value":%q,"source":%q,"by":"session","scope":%q}`, seq, key, value, source, scope)
	}
	write(row(1, "stand.name", "local", "found:x", "project"), row(2, "", "env prod: denied.look: v1", a, "project"), row(3, "denied.known", "v2", a, "stand:local"),
		row(4, "allowed.z", "v3", a, "project"), row(5, "denied. stage", "v4", a, "stand:unknown"), row(6, "", "Denied.uat: v5", a, "project"))
	all([]string{block, "v1 -- " + a, "v2 -- " + a, "v3 -- " + a, "v4 -- " + a, "v5 -- " + a}, unread)
	for _, st := range r.table {
		b := testpkg.Ok(r.brief(st, min(st.GroupsMax, 1)))(t)
		if last := st.ID == "free_final"; strings.Contains(b, look) != last || last && !strings.Contains(b, "kept from your answer 1") {
			t.Errorf("%s: the last look, want %v", st.ID, last)
		}
	}
	deny := `{"glob":"c/**","branch":"` + opened.Any + `","option":"deny","task":"r-1","question":1}` + "\n"
	for _, c := range []struct {
		know, open string
		named      bool
	}{{"{broken", deny, true}, {"", deny + "{torn", true}, {"", deny + strings.Repeat(" ", 2<<20), false}} {
		testpkg.Must(t, os.WriteFile(know, []byte(cmp.Or(c.know, `{"version":1,"events":[]}`)), 0o600))
		testpkg.Must(t, os.WriteFile(open, []byte(c.open), 0o600))
		all([]string{unread})
		r.live = false
		if b := testpkg.Ok(r.brief(r.table[0], 0))(t); c.named && !strings.Contains(b, "- files c/**") {
			t.Errorf("a denied place outside the live mode: %s", b)
		}
	}
	testpkg.Must(t, os.Remove(open))
	write(row(1, "denied.x", "v", a, "project"), `{"kind":"stale","seq":2,"target":"KN-1","why":"w","source":"`+a+`","by":"session"}`,
		row(3, "", "x: denied.y: z", "found:x", "project"), row(4, "", "Access of a guest to /admin: denied: a 403 page is shown", a, "project"),
		row(5, "", "Upload types: allowed.pdf and .png", a, "project"), row(6, "", "Roles: denied.html is the page a guest sees", a, "project"))
	all(nil, block)
}

// Expected from: the spec of 24.12.2026 (factory blocks), sections 6 and 8 test 9.
func TestFactoryPartInEveryBrief(t *testing.T) {
	s := fixture(t, "")
	rec, plan := sealed(t, s)
	r := testpkg.Ok(newRunner(s, rec))(t)
	r.plan = plan
	for _, st := range r.table {
		if st.Onboarding {
			testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "pages", st.Page+".md"), []byte("page"), 0o600))
		}
		for _, live := range []bool{true, false} {
			r.live = live
			got, err := r.brief(st, btoi(st.GroupsMax > 0))
			if err != nil || !strings.Contains(got, "\n## What waits for the person's word\n") || !strings.Contains(got, "## What no page foresaw") || !strings.Contains(got, "factory collect finding --kind <broken, no_page, missing, or a word of your own> --task "+rec.ID) {
				t.Errorf("%s live %v: %v", st.ID, live, err)
			}
		}
	}
	for _, tests := range []bool{true, false} { // spec 20261225 free fixes 4.6: the build under test is asked of a testing request only
		r.plan.TestsProduct = tests
		if got := testpkg.Ok(r.brief(r.table[2], 0))(t); strings.Count(got, "\n## The build under test\n") != btoi(tests) {
			t.Errorf("tests_product %v: %s", tests, got)
		}
	}
}
