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

const onboardPlan = `{"goal":"g","route":"onboard","route_why":"w","actions":[{"id":"learn-project"}],"targets":[{"name":"about","weight":"main"}]}`

// Expected from: spec N3 test list (TestOnboardRouteSaves) and edges: key row first, a fact from her answer, a found fact ->
// three rows written, the marker holds the request id; an unknown stand is the store's refusal, the marker still written.
func TestOnboardRouteSaves(t *testing.T) {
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
	if len(w) != 3 || str(w[0]["id"]) != "KN-1" || len(bad) != 1 || !strings.Contains(str(bad[0]["reason"]), "stand:ghost") {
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
	slots := testpkg.Ok(Slots(s, rec, stageOf(t, "free_onboard"), plan))(t)
	got := slots["knowledge"]
	if !strings.Contains(got, "admin screens need a role") || !strings.Contains(got, "local resets nightly") {
		t.Errorf("onboarding brief: %q", got)
	}
	if !strings.Contains(slots["page"], "# Onboarding: getting to know a project once") {
		t.Errorf("the onboarding stage lost its own page: %q", slots["page"])
	}
	if other := testpkg.Ok(Slots(s, rec, stageOf(t, "free_execute"), plan))(t)["knowledge"]; strings.Contains(other, "admin screens") {
		t.Errorf("an ordinary executor was handed another scope's row: %q", other)
	}
}

// Expected from: spec N3 item 5 (the 10 is the owner's limit, W-641LOQ): the 11th question of the onboarding stage is refused
// with its door; a stage with no questions_max (free_execute) asks 11.
func TestOnboardCap(t *testing.T) {
	s, _ := host(t, "happy")
	rec, _ := setup(t, s, "live")
	file := filepath.Join(rec.Dir, "q.md")
	testpkg.Must(t, os.WriteFile(file, []byte("May the tests read the logs?"), 0o600))
	ask := func() error {
		_, err := say(t, s, "ask", "--task", rec.ID, "--blocks", "x", "--file", file)
		return err
	}
	// one world: the questions of a stage with no cap count for nothing against the onboarding's own 10
	testpkg.Must(t, appendRow(s, rec, Row{"kind": "stage_start", "stage": "free_execute", "group": 0, "attempt": 1}, ""))
	for n := 1; n <= 11; n++ {
		if err := ask(); err != nil {
			t.Fatalf("free_execute: question %d refused: %v", n, err)
		}
	}
	testpkg.Must(t, appendRow(s, rec, Row{"kind": "stage_start", "stage": "free_onboard", "group": 0, "attempt": 1}, ""))
	for n := 1; n <= 10; n++ {
		if err := ask(); err != nil {
			t.Fatalf("free_onboard: question %d refused: %v", n, err)
		}
	}
	if err := ask(); err == nil || !strings.Contains(err.Error(), "asks at most 10 questions") || !strings.Contains(err.Error(), "not_applicable") {
		t.Errorf("the 11th onboarding question: %v", err)
	}
}

// Expected from: spec N3 item 6 and r5 F4 (each outcome's own rule, #k within `knowledge`, empty topics, a row without scope, a key
// row; a `KN-<n>` that is no live row of the store and a `question` n with no questions/<n>.json are each refused with the door;
// `valid` cites a live KN-1 of the store the test writes and the question 2 it wrote).
func TestGateOnboard(t *testing.T) {
	s, _ := host(t, "happy")
	rec, id := setup(t, s, "live")
	testpkg.Must(t, os.WriteFile(filepath.Join(s.Project, "README.md"), []byte("x"), 0o600))
	testpkg.Must(t, os.Mkdir(filepath.Join(rec.Dir, "questions"), 0o700))
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "questions", "2.json"), []byte(`{"id":2}`), 0o600))
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "questions", "1.json"), []byte(`{"id":1}`), 0o600))
	testpkg.Ok(knowledge.Add(s, knowledge.Entry{Text: "row one", Source: "found:README.md", By: "session", Applies: "all", Scope: "project"}))(t)
	r := testpkg.Ok(newRunner(s, rec, id))(t)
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
		{"unknown outcome", `{"topics":[{"id":"a","outcome":"skipped"}],"knowledge":[]}`, "`outcome` is done, asked"},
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
