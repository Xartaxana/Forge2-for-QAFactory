// card: C3-2, A27

package free

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"factory/tools/dashboard"
	"factory/tools/knowledge"
	pagescheck "factory/tools/pages_check"
	"factory/tools/rows"
	"factory/tools/testpkg"
)

var index = []string{"deep-look", "forms", "p3", "p4"}

// pkgRoot is absolute: project() changes the cwd.
var pkgRoot = testpkg.Ok(filepath.Abs("../.."))(testpkg.Panics)

func shipped(t *testing.T) []rows.FreeStage {
	r, err := os.OpenRoot(pkgRoot)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := r.Close(); err != nil {
			t.Error(err)
		}
	}()
	tbl, err := rows.FreeStages(r)
	if err != nil {
		t.Fatal(err)
	}
	return tbl
}

func has(problems []string, want string) bool {
	for _, p := range problems {
		if strings.Contains(p, want) {
			return true
		}
	}
	return false
}

// Expected from: T1 (18), the plan's knowledge ids against the store's live rows; the table of the removed TestCheckKnowledge,
// kept on droppedKnowledge (review L-489LOQ F2): its row 4, an empty index, leaves nothing, is checked nowhere else.
func TestDroppedKnowledge(t *testing.T) {
	for _, c := range []struct {
		name  string
		p     Plan
		empty bool
		want  string
	}{
		{"live", Plan{Knowledge: []string{"KN-1"}, KnowledgeOK: true}, false, ""},
		{"unknown id", Plan{Knowledge: []string{"KN-999"}, KnowledgeOK: true}, false, "names 'KN-999', which is not a row"},
		{"absent, index not empty", Plan{}, false, "must be a list"},
		{"absent, index empty", Plan{}, true, ""},
	} {
		if got := texts(nil, droppedKnowledge(c.p, []string{"KN-1"}, c.empty)); (c.want == "") != (len(got) == 0) || (c.want != "" && !has(got, c.want)) {
			t.Errorf("%s: want %q, got %q", c.name, c.want, got)
		}
	}
}

// Expected from: A 2 `gate_plan` checks (2)-(17) and their texts in
// `git show fd35e9c:measure/free-path/road/stages.py` (gate_plan); A 3a shipped rows
// (route words by place); NG tests row 1 (one row per check; one-page and four-page group pass).
// Expected from: (19)-(21) and the test_page column: W-630LOQ, spec 20261217-plan-test-field r2 (E1, E2, F6).
// Expected from: (27)-(28): W-637LOQ, spec 20261218-visual-elements r2 (8.5, 8.6).
// Expected from: (22)-(26): W-631LOQ and W-632LOQ, spec 20261217-whole-scope-look r2 (1.5, F5, F10).
func TestCheckPlan(t *testing.T) {
	base := func() Plan {
		return Plan{Goal: "g", Route: "work_checked", RouteWhy: "w", Risks: true, TestsProductOK: true, PersonSeesOK: true, Targets: []Target{{"t", "main"}}, TargetsSet: true, ExecutorPages: []string{"deep-look"},
			Actions: []Action{{ID: "a1", Pages: []string{"deep-look"}}}, Checks: []Check{{Pages: []string{"deep-look"}}, {Pages: []string{"forms"}}}}
	}
	tbl := shipped(t)
	for _, c := range []struct {
		name   string
		edit   func(*Plan)
		answer string
		want   string
	}{
		{"valid", func(*Plan) {}, "", ""},
		{"one-page group", func(p *Plan) { p.Checks = []Check{{Pages: []string{"forms"}}} }, "", ""},
		{"four-page group is advice only", func(p *Plan) { p.Checks = []Check{{Pages: index}} }, "", ""},
		{"2 goal", func(p *Plan) { p.Goal = " " }, "", "`goal` is empty"},
		{"3 route", func(p *Plan) { p.Route = "x" }, "", "`route` must be one of answer, work, work_checked"},
		{"4 route_why", func(p *Plan) { p.RouteWhy = "" }, "", "`route_why` is empty"},
		{"5 plan-only route, no answer", func(p *Plan) { p.Route = "answer" }, "", "route answer needs the answer itself in `answer.md`"},
		{"5 plan-only route, answer", func(p *Plan) { p.Route, p.Checks = "answer", nil }, "text", ""},
		{"6 actions", func(p *Plan) { p.Actions = nil }, "", "route work_checked needs `actions`"},
		{"7 risks", func(p *Plan) { p.Risks = false }, "", "`risks` is empty"},
		{"8 checks on an ungrouped route", func(p *Plan) { p.Route = "work" }, "", "route work has no checker stage, so its plan takes no `checks`: remove them; a result that needs a checker is route work_checked"},
		{"9 no checks on a grouped route", func(p *Plan) { p.Checks = nil }, "", "route work_checked needs `checks`"},
		{"10 action page", func(p *Plan) { p.Actions[0].Pages = []string{"zz"} }, "", "action a1 names page 'zz', which is not in the index"},
		{"11 groups_max", func(p *Plan) { p.Checks = append(p.Checks, Check{Pages: []string{"p3"}}) }, "", "`checks` holds 3 checkers, at most 2"},
		{"12 group without pages", func(p *Plan) { p.Checks[1].Pages = nil }, "", "checker 2 needs `pages`"},
		{"13 group of unknown pages", func(p *Plan) { p.Checks[0].Pages = []string{"x", "y"} }, "", "checker 1: page 'y' is not in the index"},
		{"14 page in two groups", func(p *Plan) { p.Checks[1].Pages = []string{"deep-look"} }, "", "page 'deep-look' is given to two checkers"},
		{"15 between", func(p *Plan) { p.Doubt = &Doubt{Between: []string{"work", "x"}, BetweenOK: true, RequestMasked: "r"} }, "", "`route_doubt.between`"},
		{"16 request_masked", func(p *Plan) { p.Doubt = &Doubt{Between: []string{"work", "answer"}, BetweenOK: true} }, "", "`route_doubt.request_masked`"},
		{"15-16 doubt whole", func(p *Plan) {
			p.Doubt = &Doubt{Between: []string{"work", "answer"}, BetweenOK: true, RequestMasked: "r"}
		}, "", ""},
		{"17 executor_pages", func(p *Plan) { p.ExecutorPages = []string{"nope"} }, "", "`executor_pages` names page 'nope'"},
		{"19 absent, work_checked", func(p *Plan) { p.TestsProductOK = false }, "", "`tests_product` must be true or false"},
		{"19 absent, work", func(p *Plan) { p.Route, p.Checks, p.TestsProductOK = "work", nil, false }, "", ""},
		{"19 absent, answer", func(p *Plan) { p.Route, p.Checks, p.TestsProductOK = "answer", nil, false }, "text", ""},
		{"true valid", func(p *Plan) { p.TestsProduct = true }, "", ""},
		{"20 true, page not with the executor", func(p *Plan) { p.TestsProduct, p.ExecutorPages = true, []string{"forms"} }, "", "page 'deep-look' goes in `executor_pages`"},
		{"21 true, page in no group", func(p *Plan) { p.TestsProduct, p.Checks = true, []Check{{Pages: []string{"forms"}}} }, "", "goes among the pages of one checker"},
		{"27 true, person_sees absent", func(p *Plan) { p.TestsProduct, p.PersonSeesOK = true, false }, "", "`person_sees` must be true or false when `tests_product` is true"},
		{"27 false, person_sees absent", func(p *Plan) { p.PersonSeesOK = false }, "", ""},
		{"22 empty, work_checked", func(p *Plan) { p.Targets = nil }, "", "route work_checked needs `targets`"},
		{"22 empty, work", func(p *Plan) { p.Route, p.Checks, p.Targets = "work", nil, nil }, "", "route work needs `targets`"},
		{"22 not read on answer", func(p *Plan) { p.Route, p.Checks, p.Targets = "answer", nil, nil }, "text", ""},
		{"23 blank name", func(p *Plan) { p.Targets = []Target{{"", "main"}} }, "", "target 1 needs `name`"},
		{"24 an unfamiliar weight is ordinary", func(p *Plan) { p.Targets = []Target{{"t", "main"}, {"u", "huge"}} }, "", ""},
		{"25 twice", func(p *Plan) { p.Targets = []Target{{"t", "main"}, {"T", "ordinary"}} }, "", "is named twice"},
		{"26 none main", func(p *Plan) { p.Targets = []Target{{"t", "ordinary"}} }, "", "has 0 main"},
		{"26 two main", func(p *Plan) { p.Targets = []Target{{"t", "main"}, {"u", "main"}} }, "", ""},
		{"true on work, no page", func(p *Plan) { p.Route, p.Checks, p.ExecutorPages, p.TestsProduct = "work", nil, nil, true }, "", ""},
	} {
		p := base()
		c.edit(&p)
		got := checkPlan(p, []byte(c.answer), "", index, tbl)
		if (c.want == "") != (len(got) == 0) || (c.want != "" && !has(got, c.want)) {
			t.Errorf("%s: want %q, got %q", c.name, c.want, got)
		}
	}
	alt := slices.Clone(tbl) // the page is the table's, not a literal
	alt[0].TestPage = "forms"
	p := base()
	p.TestsProduct = true
	if got := checkPlan(p, nil, "", index, alt); !has(got, "page 'forms' goes in `executor_pages`") {
		t.Errorf("page from data: %q", got)
	}
	alt[0].TestPage, alt[0].ViewPage = "deep-look", "p3" // the view page is the table's too; the index holds p3
	for _, c := range []struct {
		name string
		edit func(*Plan)
		want string
	}{
		{"28 no view page with the executor", func(p *Plan) { p.Checks = []Check{{Pages: []string{"deep-look"}}, {Pages: []string{"p3"}}} }, "page 'p3' goes in `executor_pages`"},
		{"28 no view page in a group", func(p *Plan) { p.ExecutorPages = append(p.ExecutorPages, "p3") }, "page 'p3' goes among the pages of one checker"},
		{"28 held in both", func(p *Plan) {
			p.ExecutorPages, p.Checks = append(p.ExecutorPages, "p3"), []Check{{Pages: []string{"deep-look"}}, {Pages: []string{"p3"}}}
		}, ""},
		{"28 person_sees false", func(p *Plan) { p.PersonSees = false }, ""},
		{"28 ungrouped route", func(p *Plan) { p.Route, p.Checks = "work", nil }, ""},
	} {
		p := base()
		p.TestsProduct, p.PersonSees = true, true
		c.edit(&p)
		got := checkPlan(p, nil, "", index, alt)
		if (c.want == "") != (len(got) == 0) || (c.want != "" && !has(got, c.want)) {
			t.Errorf("%s: want %q, got %q", c.name, c.want, got)
		}
	}
	alt[0].TypePages = []string{"p4"} // (29), W-1033MOB: a type's page an action names is with one checker too
	for name, c := range map[string]struct {
		edit func(*Plan)
		want string
	}{
		"29 with the action alone":  {func(p *Plan) {}, "page p4 of a non-functional type"},
		"29 with the executor":      {func(p *Plan) { p.ExecutorPages = append(p.ExecutorPages, "p4") }, "page p4 of a non-functional type"},
		"29 with a checker":         {func(p *Plan) { p.Checks[1].Pages = append(p.Checks[1].Pages, "p4") }, ""},
		"29 no action names it":     {func(p *Plan) { p.Actions = p.Actions[:1] }, ""},
		"29 the product not tested": {func(p *Plan) { p.TestsProduct = false }, ""},
		"29 ungrouped route":        {func(p *Plan) { p.Route, p.Checks = "work", nil }, ""},
	} {
		p := base()
		p.TestsProduct, p.Actions = true, append(p.Actions, Action{ID: "a2", Pages: []string{"p4"}})
		c.edit(&p)
		if got := checkPlan(p, nil, "", index, alt); (c.want == "") != (len(got) == 0) || c.want != "" && !has(got, strings.Replace(c.want, "p4", "'p4'", 1)) {
			t.Errorf("%s: want %q, got %q", name, c.want, got)
		}
	}
}

// project copies testdata/gates/ok into <repo>/app (a project in a subfolder of
// its repo), applies edits ("\x00" deletes) and makes the repo root the cwd.
func project(t *testing.T, edits map[string]string) string {
	repo, fixture := t.TempDir(), filepath.Join(pkgRoot, "tools/free/testdata/gates/ok")
	root := filepath.Join(repo, "app")
	err := filepath.WalkDir(fixture, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p) // N4's class: an unread fixture file would be written empty
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(fixture, p)
		if err == nil {
			err = os.MkdirAll(filepath.Dir(filepath.Join(root, rel)), 0o755)
		}
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(root, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	for f, v := range edits {
		p := filepath.Join(repo, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if v == "\x00" {
			if err := os.Remove(p); err != nil {
				t.Fatal(err) // a delete that misses its file tests nothing
			}
		} else if err := os.WriteFile(p, []byte(v), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(repo)
	return root
}

// Expected from: verdict t-10428LOQ (T2 list of blank names), NG tests rows 2-3 (T2, T3, T4 cases; each gate on missing, not JSON, empty object, empty,
// > 1 MiB input -> a problem, never a pass; B-11 project in `app/`, cwd the repo root); A 2 gate_work, gate_check, gate_final.
// Expected from: T2-b, T3-b and the T1 list rows: W-631LOQ and W-632LOQ, spec 20261217-whole-scope-look r2 (1.6, F6, F10); a reason passes whatever it says (W-598LOQ).
// Expected from: the T1 tests_product rows: W-630LOQ, spec 20261217-plan-test-field r2 (E1, E2, F6); the null-lists row carries E7's readPlan half.
func planWith(targets string) string {
	return `{"goal":"g","route":"work_checked","route_why":"w","tests_product":true,"person_sees":false,"targets":` + targets + `,"actions":[{"id":"open","pages":["deep-look"]}],"risks":["r"],"checks":[{"pages":["deep-look"]},{"pages":["forms"]}],"executor_pages":["deep-look"]}`
}

func workWith(targets string) string {
	return `{"done":[{"action":"open","evidence":["out/a.png#x"]}],"not_done":[],"targets":` + targets + `}`
}

// planDoubt is a whole plan holding this `route_doubt`.
func planDoubt(v string) string {
	return strings.Replace(planWith(`[{"name":"t","weight":"main"}]`), `{"goal"`, `{"route_doubt":`+v+`,"goal"`, 1)
}

// planScope is planWith's plan naming the scopes the request runs in; kn is a save.json holding one knowledge row.
func planScope(scope string) string {
	return strings.Replace(planWith(`[{"name":"the login page","weight":"main"}]`), `{"goal"`, `{"scope":`+scope+`,"goal"`, 1)
}

func kn(row string) string { return `{"answer":"final message","path":[],"knowledge":[` + row + `]}` }

// goodRow is a valid closing-file row; checkWith is a checker's file holding the targets block and then the extra text.
const goodRow = `{"text":"t","source":"found:out/answer.md","scope":"project"}`

func checkWith(targets, extra string) string { return "f\n```targets\n" + targets + "\n```\n" + extra }

// pg is a save.json holding the given fields of the Testing page (spec 20261223-testing-page N2).
func pg(fields string) map[string]string {
	return map[string]string{"app/rec/save.json": `{"answer":"final message","path":[],` + fields + `}`}
}

func TestGates(t *testing.T) {
	big := strings.Repeat(" ", 1<<20+1)
	del := "\x00"
	for _, c := range []struct {
		name, pred string
		edits      map[string]string
		want       string
	}{
		{"T1 valid", pagescheck.PlanForm, nil, ""},
		{"T2 valid, evidence with #x cut", pagescheck.WorkForm, nil, ""},
		{"T3 valid", pagescheck.CheckForm, nil, ""},
		{"T4 valid, a record of the earlier brief: no field of the page", pagescheck.SaveForm, nil, ""},
		{"T4 page fields at their limits", pagescheck.SaveForm, pg(`"verdict":{"word":"not decided"},"tests":[{"level":"x","passed":0,"failed":null}],"not_checked":[{"waits_for":"z"}],"defects":[{"file":"out/a.png","severity":null}]`), ""},
		{"T4 verdict word unknown", pagescheck.SaveForm, pg(`"verdict":{"word":"fine"}`), "`word` one of: ready, ready after your checks, not ready, not decided"},
		{"T4 verdict a string", pagescheck.SaveForm, pg(`"verdict":"ready"`), "`verdict` of"},
		{"T4 count below 0", pagescheck.SaveForm, pg(`"tests":[{"level":"api","passed":-1}]`), "`passed` of `tests` level api"},
		{"T4 count a fraction", pagescheck.SaveForm, pg(`"tests":[{"failed":1.5}]`), "`failed` of `tests` row 1"},
		{"T4 count a text", pagescheck.SaveForm, pg(`"tests":[{"not_run":"2"}]`), "whole number from 0 to 1000000000, or null"},
		{"T4 count at the limit", pagescheck.SaveForm, pg(`"tests":[{"passed":1000000000}]`), ""},
		{"T4 count beyond the limit", pagescheck.SaveForm, pg(`"tests":[{"passed":1000000001}]`), "`passed` of `tests` row 1"},
		{"T4 tests not a list", pagescheck.SaveForm, pg(`"tests":{}`), "`tests` of `rec/save.json` must be a list"},
		{"T4 not_checked of an earlier record is not read", pagescheck.SaveForm, pg(`"not_checked":"x"`), ""},
		{"T4 tests row a number", pagescheck.SaveForm, pg(`"tests":[3]`), "`tests` row 1 of `rec/save.json` must be an object {level,"},
		{"T4 severity a number", pagescheck.SaveForm, pg(`"defects":[{"file":"out/a.png","severity":1}]`), "`severity` of defect 1"},
		{"T1 missing", pagescheck.PlanForm, map[string]string{"app/rec/plan.json": del}, "is missing"},
		{"T1 not JSON", pagescheck.PlanForm, map[string]string{"app/rec/plan.json": "{x"}, "is not JSON"},
		{"T1 empty", pagescheck.PlanForm, map[string]string{"app/rec/plan.json": ""}, "is empty"},
		{"T1 empty object", pagescheck.PlanForm, map[string]string{"app/rec/plan.json": "{}"}, "`goal` is empty"},
		{"T1 oversized", pagescheck.PlanForm, map[string]string{"app/rec/plan.json": big}, "larger than 1 MiB"},
		{"T1 answer route, oversized answer", pagescheck.PlanForm, map[string]string{"app/rec/plan.json": `{"goal":"g","route":"answer","route_why":"w"}`, "app/rec/answer.md": big}, "`rec/answer.md` is larger"},
		{"T1 answer route, answer present", pagescheck.PlanForm, map[string]string{"app/rec/plan.json": `{"goal":"g","route":"answer","route_why":"w"}`, "app/rec/answer.md": "the answer"}, ""},
		{"T1 stray oversized answer.md on a work route", pagescheck.PlanForm, map[string]string{"app/rec/answer.md": big}, ""},
		{"T1 action pages not a list", pagescheck.PlanForm, map[string]string{"app/rec/plan.json": `{"goal":"g","route":"work","route_why":"w","risks":["r"],"actions":[{"id":"a1","pages":"zz"}]}`}, "action a1 `pages` must be a list"},
		{"T1 executor_pages not a list", pagescheck.PlanForm, map[string]string{"app/rec/plan.json": `{"goal":"g","route":"work","route_why":"w","risks":["r"],"actions":[{"id":"a1"}],"executor_pages":"nope"}`}, "`executor_pages` must be a list"},
		{"T1 checks not a list on an ungrouped route", pagescheck.PlanForm, map[string]string{"app/rec/plan.json": `{"goal":"g","route":"work","route_why":"w","risks":["r"],"actions":[{"id":"a1"}],"checks":"x"}`}, "`checks` must be a list"},
		{"T1 null lists read as absent (the mock's 'or []')", pagescheck.PlanForm, map[string]string{"app/rec/plan.json": `{"goal":"g","route":"work","route_why":"w","risks":["r"],"actions":[{"id":"a1","pages":null}],"checks":null,"executor_pages":null,"targets":[{"name":"t","weight":"main"}]}`}, ""},
		{"T1 tests_product a string", pagescheck.PlanForm, map[string]string{"app/rec/plan.json": `{"goal":"g","route":"work_checked","route_why":"w","risks":["r"],"actions":[{"id":"a1"}],"checks":[{"pages":["deep-look"]}],"executor_pages":["deep-look"],"tests_product":"true"}`}, "`tests_product` must be true or false"},
		{"T1 person_sees a string", pagescheck.PlanForm, map[string]string{"app/rec/plan.json": `{"goal":"g","route":"work_checked","route_why":"w","risks":["r"],"actions":[{"id":"a1"}],"checks":[{"pages":["deep-look"]}],"executor_pages":["deep-look"],"tests_product":true,"person_sees":"false"}`}, "`person_sees` must be true or false"},
		{"T1 tests_product null", pagescheck.PlanForm, map[string]string{"app/rec/plan.json": `{"goal":"g","route":"work_checked","route_why":"w","risks":["r"],"actions":[{"id":"a1"}],"checks":[{"pages":["deep-look"]}],"executor_pages":["deep-look"],"tests_product":null}`}, "`tests_product` must be true or false"},
		{"T1 targets a string", pagescheck.PlanForm, map[string]string{"app/rec/plan.json": planWith(`"x"`)}, "`targets` must be a list"},
		{"T1 targets null on work", pagescheck.PlanForm, map[string]string{"app/rec/plan.json": `{"goal":"g","route":"work","route_why":"w","risks":["r"],"actions":[{"id":"a1"}],"targets":null}`}, "needs `targets`"},
		{"T3 plan names no checker", pagescheck.CheckForm, map[string]string{"app/rec/plan.json": "{}"}, "names no checker"},
		{"T2 missing", pagescheck.WorkForm, map[string]string{"app/rec/work.json": del}, "is missing"},
		{"T2 not JSON", pagescheck.WorkForm, map[string]string{"app/rec/work.json": "{x"}, "is not JSON"},
		{"T2 empty", pagescheck.WorkForm, map[string]string{"app/rec/work.json": " \n"}, "is empty"},
		{"T2 empty object", pagescheck.WorkForm, map[string]string{"app/rec/work.json": "{}"}, "both empty"},
		{"T2 oversized", pagescheck.WorkForm, map[string]string{"app/rec/work.json": big}, "larger than 1 MiB"},
		{"T2 both lists empty", pagescheck.WorkForm, map[string]string{"app/rec/work.json": `{"done":[],"not_done":[]}`}, "both empty"},
		{"T2 evidence missing", pagescheck.WorkForm, map[string]string{"app/out/a.png": del}, "evidence 'out/a.png#x' of action open"},
		{"T2 evidence only under the repo root", pagescheck.WorkForm, map[string]string{"app/out/a.png": del, "out/a.png": "x"}, "is not a file here"},
		{"T2 evidence outside the project", pagescheck.WorkForm, map[string]string{"app/rec/work.json": `{"done":[{"action":"a","evidence":["../out/a.png"]}]}`, "out/a.png": "x"}, "not a path inside the project"},
		{"T2 not_done only", pagescheck.WorkForm, map[string]string{"app/rec/work.json": `{"not_done":[{"what":"w","why":"y"}],"targets":[{"target":"the login page","looks":1}]}`}, ""},
		{"T2 target missing", pagescheck.WorkForm, map[string]string{"app/rec/plan.json": planWith(`[{"name":"the login page","weight":"main"},{"name":"the sign-up page","weight":"ordinary"}]`)}, "target 'the sign-up page' of the plan has no entry in"},
		{"T2 case and spaces", pagescheck.WorkForm, map[string]string{"app/rec/work.json": workWith(`[{"target":" The Login Page ","looks":1}]`)}, ""},
		{"T2 any reason passes", pagescheck.WorkForm, map[string]string{"app/rec/work.json": workWith(`[{"target":"the login page","looks":0,"not_looked":"x"}]`)}, ""},
		{"T2 looks 0, no reason", pagescheck.WorkForm, map[string]string{"app/rec/work.json": workWith(`[{"target":"the login page","looks":0,"not_looked":" "}]`)}, "has no entry in"},
		{"T2 looks a string", pagescheck.WorkForm, map[string]string{"app/rec/work.json": workWith(`[{"target":"the login page","looks":"1"}]`)}, "has no entry in"},
		{"T2 added target only", pagescheck.WorkForm, map[string]string{"app/rec/work.json": workWith(`[{"target":"other","looks":3}]`)}, "target 'the login page' of the plan has no entry in"},
		{"T2 no account", pagescheck.WorkForm, map[string]string{"app/rec/work.json": `{"done":[],"not_done":[{"what":"w"}]}`}, "has no `targets` list"},
		{"T2 plan before the update", pagescheck.WorkForm, map[string]string{"app/rec/plan.json": planWith(`null`), "app/rec/work.json": `{"done":[],"not_done":[{"what":"w","why":"y"}]}`}, ""},
		{"T2 plan list not a list", pagescheck.WorkForm, map[string]string{"app/rec/plan.json": planWith(`"x"`)}, "no list of targets"},
		{"T2 plan list of blank names", pagescheck.WorkForm, map[string]string{"app/rec/plan.json": planWith(`[{"name":" ","weight":"main"}]`)}, "no list of targets"},
		{"T3 no block", pagescheck.CheckForm, map[string]string{"app/rec/checks/1.md": "findings\n"}, "no closing"},
		{"T3 unclosed block", pagescheck.CheckForm, map[string]string{"app/rec/checks/1.md": "findings\n```targets\n[]\n"}, "no closing"},
		{"T3 last block counts", pagescheck.CheckForm, map[string]string{"app/rec/checks/1.md": "f\n```targets\n[]\n```\n```targets\n[{\"target\":\"the login page\",\"looks\":2}]\n```\n"}, ""},
		{"T3 plan before the update", pagescheck.CheckForm, map[string]string{"app/rec/plan.json": planWith(`null`), "app/rec/checks/1.md": "findings\n"}, ""},
		{"T3 missing", pagescheck.CheckForm, map[string]string{"app/rec/checks/2.md": del}, "checks/2.md` is missing"},
		{"T3 empty", pagescheck.CheckForm, map[string]string{"app/rec/checks/1.md": ""}, "checks/1.md` is empty"},
		{"T3 blank", pagescheck.CheckForm, map[string]string{"app/rec/checks/1.md": " \n"}, "is empty"},
		{"T3 oversized", pagescheck.CheckForm, map[string]string{"app/rec/checks/1.md": big}, "larger than 1 MiB"},
		{"T3 no plan", pagescheck.CheckForm, map[string]string{"app/rec/plan.json": del}, "plan.json` is missing"},
		{"T4 missing", pagescheck.SaveForm, map[string]string{"app/rec/save.json": del}, "is missing"},
		{"T4 not JSON", pagescheck.SaveForm, map[string]string{"app/rec/save.json": "{x"}, "is not JSON"},
		{"T4 empty", pagescheck.SaveForm, map[string]string{"app/rec/save.json": ""}, "is empty"},
		{"T4 empty object", pagescheck.SaveForm, map[string]string{"app/rec/save.json": "{}"}, "`answer` of"},
		{"T4 oversized", pagescheck.SaveForm, map[string]string{"app/rec/save.json": big}, "larger than 1 MiB"},
		{"T4 final message", pagescheck.SaveForm, map[string]string{"app/rec/save.json": `{"answer":"final message","path":[]}`}, ""},
		{"T4 answer not a file", pagescheck.SaveForm, map[string]string{"app/out/answer.md": del}, "`answer` 'out/answer.md'"},
		{"T4 defect file missing", pagescheck.SaveForm, map[string]string{"app/out/a.png": del}, "defect file 'out/a.png'"},
		{"T4 path a string", pagescheck.SaveForm, map[string]string{"app/rec/save.json": `{"answer":"final message","path":"x"}`}, "`path` of"},
		{"T4 knowledge fact accepted", pagescheck.SaveForm, map[string]string{"app/rec/save.json": kn(`{"text":"t","source":"found:out/answer.md#top","scope":"stand:local"}`)}, ""},
		{"T4 knowledge key row accepted", pagescheck.SaveForm, map[string]string{"app/rec/save.json": kn(`{"key":"stand.name","value":"local","source":"answer:r-1/2","scope":"project"}`)}, ""},
		{"T4 knowledge without scope", pagescheck.SaveForm, map[string]string{"app/rec/save.json": kn(`{"text":"t","source":"found:out/answer.md"}`)}, "`scope`"},
		{"T4 scope request", pagescheck.SaveForm, map[string]string{"app/rec/save.json": kn(`{"text":"t","source":"found:out/answer.md","scope":"request"}`)}, "this request only"},
		{"T4 text over the bound", pagescheck.SaveForm, map[string]string{"app/rec/save.json": kn(`{"text":"` + strings.Repeat("a", 2001) + `","source":"found:out/answer.md","scope":"project"}`)}, "over 2000 bytes"},
		{"T4 stale row, no scope (review t-10794IMT finding 5)", pagescheck.SaveForm, map[string]string{"app/rec/save.json": kn(`{"stale":"KN-1","why":"w","source":"found:out/answer.md"}`)}, ""},
		{"T4 stale with a key", pagescheck.SaveForm, map[string]string{"app/rec/save.json": kn(`{"stale":"KN-1","why":"w","key":"k","source":"found:out/answer.md"}`)}, "holds both"},
		{"T4 source over the bound", pagescheck.SaveForm, map[string]string{"app/rec/save.json": kn(`{"text":"t","source":"found:out/answer.md#` + strings.Repeat("a", 2001) + `","scope":"project"}`)}, "over 2000 bytes"},
		{"T4 stale why over the bound", pagescheck.SaveForm, map[string]string{"app/rec/save.json": kn(`{"stale":"KN-1","why":"` + strings.Repeat("a", 2001) + `","source":"found:out/answer.md"}`)}, "over 2000 bytes"},
		{"T4 both forms", pagescheck.SaveForm, map[string]string{"app/rec/save.json": kn(`{"text":"t","key":"k","value":"v","source":"found:out/answer.md","scope":"project"}`)}, "holds both"},
		{"T4 key without value", pagescheck.SaveForm, map[string]string{"app/rec/save.json": kn(`{"key":"stand.name","source":"found:out/answer.md","scope":"project"}`)}, "needs `key` and `value`"},
		{"T4 source without a form", pagescheck.SaveForm, map[string]string{"app/rec/save.json": kn(`{"text":"t","source":"README.md","scope":"project"}`)}, "a source is a place"},
		{"T4 source is the agent's own report", pagescheck.SaveForm, map[string]string{"app/rec/save.json": kn(`{"text":"t","source":"found:.light-factory/x","scope":"project"}`)}, "factory's records"},
		{"T2 learned fact accepted", pagescheck.WorkForm, map[string]string{"app/rec/work.json": `{"done":[{"action":"a","evidence":["a_test.go::TestX"]}],"learned":[{"text":"t","source":"found:a_test.go:12","scope":"area:web"}],"targets":[{"target":"the login page","looks":1}]}`, "app/a_test.go": "x"}, ""},
		{"T2 learned string row", pagescheck.WorkForm, map[string]string{"app/rec/work.json": `{"not_done":[{"what":"w"}],"learned":["a fact"],"targets":[{"target":"the login page","looks":1}]}`}, "each row is {text, source, scope}"},
		{"T1 scope one name", pagescheck.PlanForm, map[string]string{"app/rec/plan.json": planScope(`["stand"]`)}, "`scope` entry 'stand'"},
		{"T1 two stands", pagescheck.PlanForm, map[string]string{"app/rec/plan.json": planScope(`["stand:a","stand:b"]`)}, "more than one stand"},
		{"T1 scope fine", pagescheck.PlanForm, map[string]string{"app/rec/plan.json": planScope(`["stand:a","area:b"]`)}, ""},
		{"T4 overflowed answer number refused (R2)", pagescheck.SaveForm, map[string]string{"app/rec/save.json": kn(`{"text":"t","source":"answer:r-1/99999999999999999999999","scope":"project"}`)}, "a source is a place"},
		{"T3 learned block valid, after targets", pagescheck.CheckForm, map[string]string{"app/rec/checks/1.md": checkWith(`[{"target":"the login page","looks":2}]`, "```learned\n["+goodRow+"]\n```\n")}, ""},
		{"T3 learned block unclosed", pagescheck.CheckForm, map[string]string{"app/rec/checks/1.md": checkWith(`[{"target":"the login page","looks":2}]`, "```learned\n[]\n")}, "ends with a ``` line"},
		{"T3 learned block not a list", pagescheck.CheckForm, map[string]string{"app/rec/checks/1.md": checkWith(`[{"target":"the login page","looks":2}]`, "```learned\n{}\n```\n")}, "ends with a ``` line"},
		{"T3 learned block with a bad row", pagescheck.CheckForm, map[string]string{"app/rec/checks/1.md": checkWith(`[{"target":"the login page","looks":2}]`, "```learned\n[\"x\"]\n```\n")}, "learned row 1"},
		{"T2 done with no evidence", pagescheck.WorkForm, map[string]string{"app/rec/work.json": `{"done":[{"action":"a"}]}`}, "action a in `done`"},
		{"T2 done row no object", pagescheck.WorkForm, map[string]string{"app/rec/work.json": `{"done":["x"]}`}, "row 1 in `done`"},
		{"T2 a numeric action id", pagescheck.WorkForm, map[string]string{"app/rec/work.json": `{"done":[{"action":2,"evidence":[]}]}`}, "action 2 in `done`"},
		{"T2 evidence a string", pagescheck.WorkForm, map[string]string{"app/rec/work.json": `{"done":[{"action":"a","evidence":"a_test.go"}]}`}, "needs `evidence`"},
		{"T2 evidence item a number", pagescheck.WorkForm, map[string]string{"app/rec/work.json": `{"done":[{"action":"a","evidence":[5]}]}`}, "evidence '5' of action a"},
		{"T2 evidence item of spaces", pagescheck.WorkForm, map[string]string{"app/rec/work.json": `{"done":[{"action":"a","evidence":["  "]}]}`}, "is not the name of a file"},
		{"T2 evidence a folder", pagescheck.WorkForm, map[string]string{"app/rec/work.json": `{"done":[{"action":"a","evidence":["out"]}]}`}, "evidence 'out' of action a in `rec/work.json` is not a file here"},
		{"T2 skipped with no why", pagescheck.WorkForm, map[string]string{"app/rec/work.json": `{"not_done":[{"what":"w","why":" "}]}`}, "`not_done` row w of `rec/work.json` needs `why`"},
		{"T2 skipped with no what", pagescheck.WorkForm, map[string]string{"app/rec/work.json": `{"not_done":[{"why":"y"}]}`}, "`not_done` row 1 of `rec/work.json` needs `what`"},
		{"T2 skipped, `what` a number", pagescheck.WorkForm, map[string]string{"app/rec/work.json": `{"not_done":[{"what":2,"why":"y"}]}`}, "`not_done` row 1 of `rec/work.json` needs `what`"},
		{"T2 done not a list", pagescheck.WorkForm, map[string]string{"app/rec/work.json": `{"done":"x"}`}, "`done` of `rec/work.json` must be a list"},
		{"T2 learned not a list", pagescheck.WorkForm, map[string]string{"app/rec/work.json": `{"not_done":[{"what":"w","why":"y"}],"learned":"a fact"}`}, "`learned` of `rec/work.json` must be a list"},
		{"T1 route_doubt a sentence", pagescheck.PlanForm, map[string]string{"app/rec/plan.json": planDoubt(`"none"`)}, "`route_doubt` is null, or an object"},
		{"T1 route_doubt a list", pagescheck.PlanForm, map[string]string{"app/rec/plan.json": planDoubt(`["work","answer"]`)}, "`route_doubt` is null, or an object"},
		{"T1 route_doubt the quoted null", pagescheck.PlanForm, map[string]string{"app/rec/plan.json": planDoubt(`" NULL "`)}, ""},
		{"T4 defect with no file", pagescheck.SaveForm, map[string]string{"app/rec/save.json": `{"answer":"final message","path":[],"defects":[{"title":"t"}]}`}, "defect 1 of `rec/save.json` has no `file`; way out: name the file"},
		{"T4 path pages a string", pagescheck.SaveForm, map[string]string{"app/rec/save.json": `{"answer":"final message","path":[{"action":"a","pages":"x"}]}`}, "`pages` of `path` action a of"},
	} {
		root := project(t, c.edits)
		got := Gates[c.pred](root, filepath.Join(root, "rec"), 0, index, shipped(t))
		if (c.want == "") != (len(got) == 0) || (c.want != "" && !has(got, c.want)) {
			t.Errorf("%s: want %q, got %q", c.name, c.want, got)
		}
		if has(got, filepath.Dir(root)) {
			t.Errorf("%s: a problem names an absolute path: %q", c.name, got) // B-11
		}
		if has(got, "must be a list") && has(got, "both empty") {
			t.Errorf("%s: a list of a wrong type is called empty too: %q", c.name, got)
		}
	}
}

// Expected from: spec 20261223-review-fixes G1 items 2 and 3 and its edges: only the bad item is named; the refusal's door
// (a file under the record's evidence/) is one the stage can open.
func TestEvidenceDoor(t *testing.T) {
	done := func(ev string) string {
		return `{"done":[{"action":"a","evidence":[` + ev + `]}],"targets":[{"target":"the login page","looks":1}]}`
	}
	root := project(t, map[string]string{"app/rec/work.json": done(`"a_test.go","../out/a.png"`), "app/a_test.go": "x", "out/a.png": "x"})
	gate := func() []string {
		return Gates[pagescheck.WorkForm](root, filepath.Join(root, "rec"), 0, index, shipped(t))
	}
	if got := gate(); len(got) != 1 || !has(got, "'../out/a.png' of action a in `rec/work.json` is not a path inside the project; way out: look once") || !has(got, "under `rec/evidence/`") {
		t.Errorf("outside the project: %q", got)
	}
	testpkg.Must(t, os.MkdirAll(filepath.Join(root, "rec/evidence"), 0o700))
	testpkg.Must(t, os.WriteFile(filepath.Join(root, "rec/evidence/a.txt"), []byte("seen"), 0o600))
	testpkg.Must(t, os.WriteFile(filepath.Join(root, "rec/work.json"), []byte(done(`"rec/evidence/a.txt"`)), 0o600))
	if got := gate(); len(got) != 0 {
		t.Errorf("through the door: %q", got)
	}
	// a file nobody can read is no evidence, answer or defect file
	locked := filepath.Join(root, "rec/evidence/a.txt")
	testpkg.Must(t, os.Chmod(locked, 0))
	if runtime.GOOS == "windows" { // chmod keeps a file readable here
		testpkg.Ok(exec.Command("icacls", locked, "/deny", "*S-1-1-0:(RD)").CombinedOutput())(t)
	}
	if f, err := os.Open(locked); err == nil {
		testpkg.Must(t, f.Close())
		t.Skip("this user reads any file")
	}
	testpkg.Must(t, os.WriteFile(filepath.Join(root, "rec/save.json"), []byte(`{"answer":"rec/evidence/a.txt","path":[],"defects":[{"file":"rec/evidence/a.txt"}]}`), 0o600))
	if got := append(gate(), Gates[pagescheck.SaveForm](root, filepath.Join(root, "rec"), 0, index, shipped(t))...); len(got) != 3 || strings.Count(strings.Join(got, "\n"), "cannot be opened") != 3 {
		t.Errorf("an unreadable file: %q", got)
	}
}

// Expected from: review t-10844IMT F3: the person's debt line holds what is wrong, not the stage's instructions; the row keeps both.
func TestDebtLineEndsBeforeTheWayOut(t *testing.T) {
	t.Parallel()
	r, _ := saver(t, checked, map[string]string{})
	const what = "evidence 'x; way out: y.png' is not a file here" // the project's own name holds the same words
	testpkg.Must(t, r.debt(stageOf(t, "free_execute"), 0, what+defectDoor))
	d := rowsOf(t, r, "debt")
	if len(d) != 1 || d[0]["line"] != stageOf(t, "free_execute").Label+": "+what || d[0]["problem"] != what+defectDoor {
		t.Errorf("%v", d)
	}
}

// Expected from: F1 of the review (a record path may be absolute); F3 (Why is read); F5/F10a (T3 takes n:
// 0 = every checker, k = checks/k.md); re-review N1 (n < 0 or above the count is a problem naming n).
func TestGateNumberAbsoluteWhy(t *testing.T) {
	root := project(t, map[string]string{"app/rec/checks/2.md": "\x00"})
	rec, tbl := filepath.Join(root, "rec"), shipped(t)
	for n, want := range map[int]string{-1: "names 2 checkers, not -1", 0: "checks/2.md` is missing", 1: "", 2: "checks/2.md` is missing", 3: "names 2 checkers, not 3"} {
		if got := Gates[pagescheck.CheckForm](root, rec, n, index, tbl); (want == "") != (len(got) == 0) || (want != "" && !has(got, want)) {
			t.Errorf("n=%d with 2.md missing: want %q, got %q", n, want, got)
		}
	}
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(rec, name), []byte(body), 0o644); err != nil {
			t.Fatal(err) // N4: a failed write would leave the relative fixture and test nothing
		}
	}
	abs := filepath.Join(root, "out", "a.png")
	write("work.json", `{"done":[{"action":"a","evidence":["`+filepath.ToSlash(abs)+`"]}],"targets":[{"target":"the login page","looks":1}]}`)
	write("save.json", `{"answer":"`+filepath.ToSlash(filepath.Join(root, "out", "answer.md"))+`","path":[]}`)
	for _, pred := range []string{pagescheck.WorkForm, pagescheck.SaveForm} {
		if got := Gates[pred](root, rec, 0, index, tbl); len(got) != 0 {
			t.Errorf("%s with absolute paths: %q", pred, got)
		}
	}
	write("plan.json", `{"route_doubt":{"why":"two readings"}}`)
	if pl, p := readPlan(root, rec); p != "" || pl.Doubt == nil || pl.Doubt.Why != "two readings" {
		t.Errorf("doubt why: %+v %q", pl.Doubt, p)
	}
}

// Expected from: B-11 and the verdict's N3 (t-10557LOQ): a record folder under a regular file fails os.Lstat with a PathError
// whose path is absolute ("not a directory", not ErrNotExist); the problem keeps the cause (local.Cause) and never that path.
// Red under `fmt.Sprint(err)` in fault. Skipped on Windows, where the same Lstat is not-exist (the W1 row skips it alike).
func TestReadRecordCauseNotPath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a path under a file is not-exist on Windows")
	}
	root := project(t, map[string]string{"app/plain.txt": "x"})
	_, problem, _ := readRecord(root, filepath.Join(root, "plain.txt", "rec"), "a.md")
	if !strings.Contains(problem, "cannot be read (not a directory)") || strings.Contains(problem, filepath.Dir(root)) {
		t.Fatalf("a record folder under a file: %q", problem)
	}
}

// Expected from: spec N3 test 4: plan.json `learned` that is no list reads LearnedOK false; absent, null and a list read true.
func TestReadPlanLearned(t *testing.T) {
	for plan, want := range map[string]bool{`{}`: true, `{"learned":null}`: true, `{"learned":[]}`: true, `{"learned":"x"}`: false, `{"learned":{}}`: false} {
		root := project(t, map[string]string{"app/rec/plan.json": plan})
		if pl, p := readPlan(root, filepath.Join(root, "rec")); p != "" || pl.LearnedOK != want {
			t.Errorf("%s: LearnedOK %v, want %v (%q)", plan, pl.LearnedOK, want, p)
		}
	}
}

// Expected from: A 2 check (14), "a page in two groups": one checker naming a page twice is no second checker, and reads it once.
func TestReadPlanRepeatedPage(t *testing.T) {
	root := project(t, map[string]string{"app/rec/plan.json": `{"checks":[{"pages":["forms","forms"]}],"executor_pages":["forms","forms"]}`})
	if pl, p := readPlan(root, filepath.Join(root, "rec")); p != "" || len(pl.Checks) != 1 || !slices.Equal(pl.Checks[0].Pages, []string{"forms"}) || !slices.Equal(pl.ExecutorPages, []string{"forms"}) || len(checkerProblems(pl, index, 2)) != 0 {
		t.Errorf("%+v %q", pl.Checks, p)
	}
}

// Expected from: spec 20261223-cut-requests 2.1: every exit predicate has its record file.
func TestEveryGateHasItsRecordFile(t *testing.T) {
	for pred := range Gates {
		if ownFile[pred] == "" {
			t.Errorf("%s: no record file", pred)
		}
	}
}

// Expected from spec 20261224-testing-page-2 item 15: each of its three problems, and the values it says must pass.
func TestWordProblems(t *testing.T) {
	scales, err := dashboard.Scales("../..")
	if err != nil {
		t.Fatal(err)
	}
	sev := func(word string) string { return `{"defects":[{"severity":` + word + `}]}` }
	words := scales["level"]
	level := func(name string) string { return `{"tests":[{"level":"` + name + `"}]}` }
	for save, want := range map[string]string{
		sev(`"low to medium"`): "not a range", sev(`"Medium/low"`): "not a range", sev(`"P1"`): "", sev(`"medium, medium"`): "", sev(`null`): "",
		sev(`"\u041e\u0447\u0435\u043d\u044c \u0432\u044b\u0441\u043e\u043a\u0430\u044f"`): "",
		level(words[0] + " and " + words[1]):                                               "one row per level", level(words[2] + "/" + words[3]): "one row per level",
		level(words[2] + "-" + words[3] + " tests"): "", level(words[3] + " " + words[2]): "",
		level(words[2] + "_" + words[3]): "", level(words[3] + " (" + words[2] + ")"): "", level("tests/" + words[3] + "/" + words[2]): "",
		level(words[2] + "/" + words[3] + " tests"): "one row per level", level(words[2] + "; " + words[3]): "one row per level", level(words[2] + " \u0438 " + words[3]): "one row per level",
		level(words[3] + " (" + words[2] + ", " + words[1] + ")"): "", level(words[4] + "-and-" + words[2]): "one row per level", level(words[0] + "/" + words[2] + "/" + words[4]): "one row per level",
		level(words[2] + " (" + words[3] + "), " + words[4]):             "one row per level",
		`{"tests":[{"level":"api-and-contract"}]}`:                       "",
		`{"tests":[{"origin":"new","passed":1,"failed":1,"list":[{}]}]}`: "list every test", `{"tests":[{"origin":"new","passed":2,"list":[]}]}`: "list every test",
		`{"tests":[{"origin":"existing","failed":1,"list":[]}]}`: "every test that did not pass", `{"tests":[{"passed":9,"failed":1,"list":[{"result":"failed"}]}]}`: "",
		`{"tests":[{"origin":"new","failed":2,"list":[{"result":"failed"},{"result":"passed"}]}]}`: "every test that did not pass", `{"tests":[{"not_run":5,"list":[]}]}`: "every test that did not pass",
		`{"tests":[{"not_run":5,"failed":1,"list":[{"result":"Not run"},{"result":"failed "}]}]}`: "", level(words[2] + " tests of the [" + words[3] + "]"): "",
		`{"tests":[{"not_run":2,"list":[{"result":"skipped"},{"result":"blocked"}]}]}`: "",
		`{"tests":[{"origin":"new","passed":17}]}`:                                     "", `{"tests":[{"origin":"existing","passed":17,"list":[]}]}`: "",
	} {
		root := project(t, map[string]string{"app/rec/save.json": save, "app/rec/plan.json": "{}"})
		got := wordProblems(scales, root, filepath.Join(root, "rec"))
		if (want == "") != (len(got) == 0) || want != "" && !has(got, want) {
			t.Errorf("%s: want %q, got %q", save, want, got)
		}
	}
}

// Expected from W-761IMT: a request that tests the product always has a verdict; no other request owes one.
func TestVerdictIsOwed(t *testing.T) {
	scales, err := dashboard.Scales("../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		plan, save string
		owed       bool
	}{
		{`{"tests_product":true}`, `{"answer":"a"}`, true},
		{`{"tests_product":true}`, `{"verdict":null}`, true},
		{`{"tests_product":true}`, `{"verdict":{"word":"not decided"}}`, false},
		{`{"tests_product":false}`, `{"answer":"a"}`, false},
		{`{}`, `{"answer":"a"}`, false},
		{`{"tests_product":true}`, `torn`, false},
	} {
		root := project(t, map[string]string{"app/rec/save.json": c.save, "app/rec/plan.json": c.plan})
		if got := has(wordProblems(scales, root, filepath.Join(root, "rec")), "its answer has one"); got != c.owed {
			t.Errorf("%s %s: owed %v", c.plan, c.save, got)
		}
	}
}

// Expected from review 2 of the page, finding 3: the end of the last stage meets the check: one return, then a debt, and the
// request ends.
func TestWordProblemsAreReturnedOnce(t *testing.T) {
	t.Parallel()
	s, _ := host(t, "onepage")
	restaged(t, s, func(stages map[string][]map[string]any) {
		for _, op := range stages["free_final"] {
			if text, ok := op["text"].(string); ok {
				op["text"] = strings.Replace(text, "not set", "low to medium", 1)
			}
		}
	})
	_, rs := drive(t, s, "live")
	if lastState(rs) != "done" || count(rs, "gate_return") != 1 || count(rs, "debt") != 1 {
		t.Errorf("kinds %v", kinds(rs))
	}
}

// Expected from: the spec of 24.12.2026 (factory blocks), section 3b: the gate returns only what no writer keeps.
func TestRowScopeAndSource(t *testing.T) {
	root := project(t, map[string]string{"app/x": "x"})
	long := strings.Repeat("u", knowledge.MaxText+1)
	for row, want := range map[[4]string]bool{
		{"mobile app", "page:wiki", "", ""}: true, {"stand:zz", "page:wiki", "", ""}: true, {"", "page:wiki", "", ""}: false, {"", "", "other", ""}: true,
		{"request", "", "other", ""}: false, {"request", "page:wiki", "", ""}: false, {"project", "page:", "", ""}: false, {"project", "", "", long}: false,
	} {
		got := knowledgeRowProblems(root, []any{map[string]any{"text": "t", "scope": row[0], "source": row[1], "need": row[2], "until": row[3]}}, "f", "knowledge")
		if (len(got) == 0) != want {
			t.Errorf("%.40q: %q", row, got)
		}
	}
	if got := targetProblems(Plan{Targets: []Target{{Name: "a", Weight: " Main"}}}, true); len(got) != 0 {
		t.Errorf("weight Main: %q", got)
	}
	if got := saveSteps(map[string]any{"path": []any{map[string]any{"gap": "None "}}}); got[0].Gap != "" {
		t.Errorf("gap None: %q", got[0].Gap)
	}
}
