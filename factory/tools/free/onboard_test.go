// card: L-360JGZ (node N3 of the project-knowledge spec 20261218)

package free

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"factory/tools/knowledge"
	"factory/tools/testpkg"
)

// onboardPlan is the plan the runner itself gives an onboarding (run.go onboardPlan): a route and the row's page, no planner's actions.
const onboardPlan = `{"route":"onboard","executor_pages":["onboarding"]}`

// Expected from: spec N3 test list (TestOnboardRouteSaves) and edges: key row first, a fact from their answer, a found fact ->
// three rows written, the marker holds the request id; an unknown stand's row is kept at project (spec of 24.12.2026 3a), the marker written.
func TestOnboardRouteSaves(t *testing.T) {
	t.Parallel()
	r, s := saver(t, onboardPlan, map[string]string{})
	answered(t, s, r, "yes, the local stand may be reset")
	doc := `{"topics":[{"id":"stands","outcome":"done","rows":["#1"]}],"knowledge":[
	 {"text":"the local stand may be reset","source":"answer:` + r.rec.ID + `/1","scope":"stand:local"},
	 {"text":"the README says how to start","source":"found:README.md","scope":"project"},
	 {"key":"stand.name","value":"local","source":"found:README.md","scope":"project"},
	 {"text":"on a stand nobody named","source":"found:README.md","scope":"stand:ghost"}]}`
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "onboard.json"), []byte(doc), 0o600))
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	w, bad := rowsOf(t, r, "knowledge_written"), rowsOf(t, r, "knowledge_not_written")
	if len(w) != 4 || str(w[0]["id"]) != "KN-1" || len(bad) != 0 || !strings.Contains(testpkg.Ok(knowledge.Rows(s))(t), "stand ghost: on a stand nobody named") {
		t.Errorf("written %v refused %v", w, bad)
	}
	if got := testpkg.Ok(knowledge.Onboarded(s))(t); got != r.rec.ID {
		t.Errorf("marker %q, want %q", got, r.rec.ID)
	}
}

// Expected from: spec N3 edge "onboarding twice": the second onboarding's brief holds every row of every scope, which the
// executor of an ordinary request (no scope in its plan) is not handed (F4).
func TestRepeatOnboardingSeesAll(t *testing.T) {
	s := fixture(t, "")
	old := func(n int, text, scope string) string {
		return fmt.Sprintf(`{"kind":"entry","seq":%d,"entry":{"id":"KN-%d","seq":%d,"text":%q,"source":"found:x","by":"session","applies":"all","scope":%q}}`, n, n, n, text, scope)
	}
	testpkg.Must(t, os.WriteFile(filepath.Join(s.Work, "knowledge.yaml"), []byte(`{"version":1,"events":[`+old(1, "admin screens need a role", "area:admin")+","+old(2, "local resets nightly", "stand:local")+`]}`), 0600))
	testpkg.Must(t, knowledge.MarkOnboarded(s, "r-first"))
	rec, plan := sealed(t, s)
	vals := testpkg.Ok(slots(s, rec, stageOf(t, "free_onboard"), plan, 0))(t)
	got := vals["knowledge"]
	if !strings.Contains(got, "admin screens need a role") || !strings.Contains(got, "local resets nightly") {
		t.Errorf("onboarding brief: %q", got)
	}
	if !strings.Contains(vals["page"], "# Onboarding: getting to know a project once") {
		t.Errorf("the onboarding stage lost its own page: %q", vals["page"])
	}
	if other := testpkg.Ok(slots(s, rec, stageOf(t, "free_execute"), plan, 0))(t)["knowledge"]; strings.Contains(other, "admin screens") {
		t.Errorf("an ordinary executor was handed another scope's row: %q", other)
	}
}

// Expected from: spec N3 item 6 and r5 F4 (each outcome's own rule, #k within `knowledge`, empty topics, a row without scope, a key
// row; a `KN-<n>` that is no live row of the store and a `question` n with no questions/<n>.json are each refused with the door;
// `valid` cites a live KN-1 of the store the test writes and the question 2 it wrote).
func TestGateOnboard(t *testing.T) {
	t.Parallel()
	s, _ := host(t, "happy")
	rec := setup(t, s, "live")
	testpkg.Must(t, os.WriteFile(filepath.Join(s.Project, "README.md"), []byte("x"), 0o600))
	testpkg.Must(t, os.Mkdir(filepath.Join(rec.Dir, "questions"), 0o700))
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "questions", "2.json"), []byte(`{"id":2,"stage":"free_onboard"}`), 0o600))
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "questions", "1.json"), []byte(`{"id":1,"stage":"free_onboard"}`), 0o600))
	testpkg.Ok(knowledge.Add(s, knowledge.Entry{Text: "row one", Source: "found:README.md", By: "session", Applies: "all", Scope: "project"}))(t)
	r := testpkg.Ok(newRunner(s, rec))(t)
	fact := `{"text":"t","source":"found:README.md","scope":"project"}`
	door := "name a row of your brief, or write it in your knowledge list and name it #k"
	for _, c := range []struct{ name, doc, want string }{
		{"valid", `{"topics":[{"id":"a","outcome":"done","rows":["#2","KN-1"]},{"id":"b","outcome":"asked","question":2},{"id":"c","outcome":"unavailable","tried":"x"},{"id":"d","outcome":"not_applicable","why":"none"}],"knowledge":[` + fact + `,{"key":"stand.name","value":"l","source":"found:README.md","scope":"project"}]}`, ""},
		{"KN absent", `{"topics":[{"id":"a","outcome":"done","rows":["KN-3"]}],"knowledge":[]}`, "row 'KN-3' is no live row of the store: " + door},
		{"question absent", `{"topics":[{"id":"a","outcome":"asked","question":7}],"knowledge":[]}`, "question 7 is no question of this request: " + door},
		{"empty topics", `{"topics":[],"knowledge":[]}`, "non-empty list"},
		{"no knowledge list", `{"topics":[{"id":"d","outcome":"not_applicable","why":"w"}]}`, "`knowledge` of `"},
		{"done without rows", `{"topics":[{"id":"a","outcome":"done"}],"knowledge":[]}`, "needs `rows`"},
		{"#k out of range", `{"topics":[{"id":"a","outcome":"done","rows":["#2"]}],"knowledge":[` + fact + `]}`, "outside your `knowledge` list of 1 rows"},
		{"#k beyond int", `{"topics":[{"id":"a","outcome":"done","rows":["#99999999999999999999"]}],"knowledge":[` + fact + `]}`, "outside your `knowledge` list of 1 rows"},
		{"asked, question 0", `{"topics":[{"id":"a","outcome":"asked","question":0}],"knowledge":[]}`, "needs `question`"},
		{"unavailable, no tried", `{"topics":[{"id":"a","outcome":"unavailable"}],"knowledge":[]}`, "needs `tried`"},
		{"not_applicable, no why", `{"topics":[{"id":"a","outcome":"not_applicable"}],"knowledge":[]}`, "needs `why`"},
		{"unfamiliar outcome", `{"topics":[{"id":"a","outcome":"skipped","why":"w"}],"knowledge":[]}`, ""},
		{"unfamiliar, no why", `{"topics":[{"id":"a","outcome":"skipped"}],"knowledge":[]}`, "needs `why`"},
		{"no outcome", `{"topics":[{"id":"a"}],"knowledge":[]}`, "`outcome` is done, asked"},
		{"a row without scope", `{"topics":[{"id":"a","outcome":"not_applicable","why":"w"}],"knowledge":[{"text":"t","source":"found:README.md"}]}`, "scope"},
		{"a key row without value", `{"topics":[{"id":"a","outcome":"not_applicable","why":"w"}],"knowledge":[{"key":"stand.name","source":"found:README.md","scope":"project"}]}`, "needs `key` and `value`"},
	} {
		testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "onboard.json"), []byte(c.doc), 0o600))
		got, _, err := r.problems(stageOf(t, "free_onboard"), 0)
		if err != nil || (c.want == "") != (len(got) == 0) || c.want != "" && !has(got, c.want) {
			t.Errorf("%s: %v %v, want %q", c.name, got, err, c.want)
		}
	}
}

// Expected from: owner word W-652LOQ and edges 2-3 of t-10484LOQ: --onboard on a marked store refuses at version 1 with the door; the
// table at version 2 starts it, the start row records version 2 and the cap counts only version-2 asks; a marker whose request record
// is gone reads version 1 and opens nothing.
func TestReonboardingOnlyOnANewVersion(t *testing.T) {
	t.Parallel()
	s, _ := host(t, "happy")
	old := newReq(t, s, true, 0, "free_plan") // a version-1 onboarding that asked 9
	testpkg.Must(t, old.ask(9))
	testpkg.Must(t, knowledge.MarkOnboarded(s, old.rec.ID))
	file := filepath.Join(t.TempDir(), "r.md")
	testpkg.Must(t, os.WriteFile(file, []byte("again"), 0o600))
	before := folders(t, s)
	if _, err := say(t, s, "start", "--onboard", "--request-file", file, "--ticket", "QA-1"); err == nil || !strings.Contains(err.Error(), "only when a new factory version asks for it") || !strings.Contains(err.Error(), "factory free start --request-file "+file) || folders(t, s) != before {
		t.Fatalf("version 1: %v, folders %d -> %d", err, before, folders(t, s))
	}
	f := filepath.Join(s.Package, "data/free-stages.yaml")
	b := testpkg.Ok(os.ReadFile(f))(t)
	testpkg.Must(t, os.WriteFile(f, []byte(strings.Replace(string(b), `"onboarding_version":1`, `"onboarding_version":2`, 1)), 0o600))
	out, err := say(t, s, "start", "--onboard", "--request-file", file, "--ticket", "QA-1", "--new")
	if err != nil {
		t.Fatalf("version 2: %v", err)
	}
	rec := testpkg.Ok(lookup(s, strings.Fields(out[strings.Index(out, "request r-"):])[1]))(t)
	rs := testpkg.Ok(readRows(s, rec))(t)
	if rs[0]["onboard_version"] != float64(2) {
		t.Errorf("start row %v", rs[0])
	}
	if err := newReq(t, s, true, 2, "free_onboard").ask(10); err != nil {
		t.Errorf("10 under version 2 beside 9 under version 1: %v", err)
	}
	// a marker whose request is gone reads version 1, so version 1 of the table refuses and nothing opens by itself
	if markerVersion(s, "r-gone") != 1 {
		t.Errorf("a missing marker request does not read 1")
	}
	testpkg.Must(t, os.WriteFile(f, b, 0o600))
	testpkg.Must(t, knowledge.MarkOnboarded(s, "r-gone"))
	if _, err := say(t, s, "start", "--onboard", "--request-file", file, "--ticket", "QA-1"); err == nil || !strings.Contains(err.Error(), "onboarding version 1") {
		t.Errorf("marker with no record: %v", err)
	}
}
