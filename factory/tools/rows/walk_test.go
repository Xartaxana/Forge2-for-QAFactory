// card: C3-2, A27

package rows

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"factory/tools/testpkg"
)

// walkRoot is the shipped package plus a source file for every reader the
// data does not mark pending, so a clean walk is possible and a pending
// reader stays NotBuilt. No shipped reader or runtime is declared built.
func walkRoot(t *testing.T) string {
	t.Helper()
	root := testpkg.Package(t, "craft")
	build(t, root, "record rows knowledge pages_check host_adapter secret_rows exit_check journal paths free dashboard")
	return root
}

func build(t *testing.T, root, names string) {
	t.Helper()
	for _, tool := range strings.Fields(names) {
		dir := filepath.Join(root, "tools", tool)
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, tool+".go"), []byte("package "+tool+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := os.RemoveAll(dir); err != nil {
				t.Error(err)
			}
		})
	}
}

func mutate(t *testing.T, path string, fn func(string) string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.WriteFile(path, b, 0600); err != nil {
			t.Fatal(err)
		}
	})
	if err := os.WriteFile(path, []byte(fn(string(b))), 0600); err != nil {
		t.Fatal(err)
	}
}

func sub(re, with string) func(string) string {
	return func(s string) string { return regexp.MustCompile(re).ReplaceAllString(s, with) }
}

type walkCase struct {
	name, file, old, replacement, want string
	refused                            bool
	do                                 func(*testing.T, string)
}

func dataFile(root, name string) string { return filepath.Join(root, "data", name+".yaml") }

// renameReport turns the final stage "report" into "close" in every table naming it.
func renameReport(t *testing.T, root string) {
	for _, f := range []string{"stages", "launches"} {
		mutate(t, dataFile(root, f), sub(`("(?:id|stage)":\s*)"report"`, `${1}"close"`))
	}
	mutate(t, dataFile(root, "assignments"), sub(`"report"`, `"close"`))
	mutate(t, dataFile(root, "routes"), sub(`"report"\]`, `"close"]`))
}

// caseAtReds is a valid cases launch at a stage only a launch_at edit admits.
const caseAtReds = `{"kind":"cases","stage":"reds","tokens":1,"wall_s":1,"turns":1,"tools":["read","write_work","exec"],"stand":"none","story_wall_s":1,"warn_at":0.5,"before":"performer"},`

var walkCases = []walkCase{
	{name: "X1 predicate swapped", file: "gate-rules", old: "row_or_empty", replacement: "knowledge_outcome", want: "gate-rules.yaml", refused: true},
	{name: "all prefixes R", want: "record-schema.yaml", refused: true, do: func(t *testing.T, r string) {
		mutate(t, dataFile(r, "record-schema"), sub(`"prefix": "[A-Z]+"`, `"prefix": "R"`))
	}},
	{name: "second route", file: "routes", old: `"report"]}`, replacement: `"report"]},{"id":"second","stages":["sources","report"]}`},
	{name: "renamed final stage", do: renameReport},
	{name: "pending and built", want: `reader "ask" is built; drop its pending mark`, do: func(t *testing.T, r string) { build(t, r, "ask") }},
	{name: "built, not pending", do: func(t *testing.T, r string) {
		build(t, r, "ask")
		mutate(t, dataFile(r, "knowledge-keys"), sub(`"ask":"C4-3",`, ""))
	}},
	{name: "not pending, not built", file: "knowledge-keys", old: `"ask":"C4-3",`, replacement: "", want: `unknown reader "ask"`},
	{name: "stale pending mark", file: "knowledge-keys", old: `"ask":"C4-3",`, replacement: `"ask":"C4-3","ghost":"C9-9",`, want: `pending reader "ghost" is named by no key or field`},
	{name: "free launch at a stage", file: "launches", old: `"kind":"performer","stage":"sources"`, replacement: `"kind":"free","stage":"sources"`, want: "invalid launch pair free/sources"},
	{name: "wrong case author", file: "launches", old: `"kind":"performer","stage":"sources"`, replacement: `"kind":"cases","stage":"sources"`, want: "invalid launch pair cases/sources"},
	{name: "launch_at is data", do: func(t *testing.T, r string) {
		mutate(t, dataFile(r, "assignments"), sub(`\["tests", "report"\]`, `["tests", "report", "reds"]`))
		mutate(t, dataFile(r, "launches"), sub(`"rows": \[`, `"rows": [`+caseAtReds))
	}},
	{name: "blank pending card", file: "knowledge-keys", old: `"ask":"C4-3"`, replacement: `"ask":" "`, want: "knowledge-keys.yaml"},
	{name: "unknown key reader", file: "knowledge-keys", old: `"readers":["journal"]`, replacement: `"readers":["future"]`, want: "unknown reader"},
	{name: "bad knowledge", file: "knowledge-keys", old: `"version":1`, replacement: `"version":0`, want: "knowledge-keys.yaml"},
	{name: "bad secret table", file: "secret-patterns", old: `"secret-patterns/2"`, replacement: `"secret-patterns/0"`, want: "secret-patterns.yaml"},
	{name: "required table gone", file: "secret-patterns", old: "", want: "secret-patterns.yaml (C4-11): expected a regular table", refused: true},
	{name: "no usable page", want: "report: due rule X1 has no usable craft page", do: func(t *testing.T, r string) {
		edit(t, filepath.Join(r, "craft", "report.md"), "", "")
	}},
	{name: "no stop form", file: "stages", old: `"stop": "none"`, replacement: `"stop": "approve"`, want: "unresolved stop approve"},
	{name: "prior input", file: "stages", old: `"reads": ["sources"`, replacement: `"reads": ["future"`, want: "earlier producers"},
	{name: "invalid supplied", file: "stages", old: `"reads": []`, replacement: `"reads":[],"supplied":["extra"]`, want: "subset of reads"},
	{name: "missing exit list", file: "stages", old: `"exit": [],`, want: "missing exit"},
	{name: "missing brief", file: "assignments", old: `"kind": "performer"`, replacement: `"kind": "other"`, want: "missing performer for sources"},
	{name: "free requires null", file: "assignments", old: `"kind": "free"`, replacement: `"kind": "unused"`, want: "missing free assignment"},
	{name: "dangling exit", file: "stages", old: `"exit": []`, replacement: `"exit":["G7"]`, want: "unresolved exit G7"},
	{name: "wrong critic", file: "stages", old: `"critic": "none"`, replacement: `"critic":"report"`, want: "outside craft"},
	{name: "orphan", file: "gate-rules", old: `"implied": true`, replacement: `"implied": false`, want: "orphan rule X1"},
	{name: "implied rule on a stage", file: "stages", old: `"exit": []`, replacement: `"exit":["X1"]`, want: "misplaced exit X1"},
	{name: "reader omitted", file: "record-schema", old: `"readers": ["record"]`, replacement: `"readers": []`, want: "record-schema.yaml", refused: true},
	{name: "missing source", file: "record-schema", old: `"readers": ["record"]`, replacement: `"readers": ["record", "absent"]`, want: `file for "absent"`},
	{name: "unsafe reader", file: "record-schema", old: `"readers": ["record"]`, replacement: `"readers": ["../record"]`, want: "no production Go reader file"},
	{name: "no production files", do: func(t *testing.T, r string) {
		mutate(t, filepath.Join(r, "tools/record/record.go"), func(string) string { return "" })
	}, want: "no production Go reader file"},
	{name: "missing launch tools", file: "launches", old: `"tools":["read","write_work","exec","web"]`, replacement: `"tools":[]`, want: "missing tools"},
	{name: "missing counter", file: "launches", old: `"turns":80`, replacement: `"turns":0`, want: "nonpositive cap"},
	{name: "before on a performer", file: "launches", old: `"kind":"performer","stage":"sources"`, replacement: `"kind":"performer","stage":"sources","before":"performer"`, want: "invalid before for performer/sources"},
	{name: "duplicate launch", file: "launches", old: `"stage":"product"`, replacement: `"stage":"sources"`, want: "duplicate launch"},
	{name: "absent role", file: "launches", old: `"kind":"performer","stage":"product"`, replacement: `"kind":"extra","stage":"product"`, want: "missing assignment for extra/product"},
	{name: "malformed empty outcome", file: "empty-outcomes", old: `"rows": [`, replacement: `"rows": [null,`, want: "empty-outcomes.yaml", refused: true},
	// R1, A 3a and ruling 7: the free table joins the others by id and by rule, never by a shared name.
	{name: "free id is a story id", file: "free-stages", old: `"id":"free_plan"`, replacement: `"id":"plan"`, want: "is also a stages.yaml id"},
	{name: "free exit implied", file: "free-stages", old: `"exit":"T1"`, replacement: `"exit":"X1"`, want: "misplaced exit X1"},
	{name: "T1 bound nowhere", file: "free-stages", old: `"exit":"T1"`, replacement: `"exit":"T2"`, want: "orphan rule T1"},
	{name: "free stage without launch", file: "launches", old: `"stage":"free_execute"`, replacement: `"stage":"sources"`, want: "missing performer for free_execute"},
	{name: "cases launch on a free stage", file: "launches", old: `"kind":"performer","stage":"free_check"`, replacement: `"kind":"cases","stage":"free_check"`, want: "takes only a performer launch"},
	{name: "feed_first alone", file: "assignments", old: `"kind": "feed_next"`, replacement: `"kind": "feed_other"`, want: "feed_first and feed_next together"},
	{name: "route word outside the first row", file: "free-stages", old: `"runs_on":["work_checked"],"exit":"T3"`, replacement: `"runs_on":["other"],"exit":"T3"`, want: "outside the first row", refused: true},
	{name: "test page outside the index", file: "free-stages", old: `"test_page":"deep-look"`, replacement: `"test_page":"nope"`, want: "test_page nope is not a page"},
	{name: "view page outside the index", file: "free-stages", old: `"view_page":"manual-pass"`, replacement: `"view_page":"nope"`, want: "view_page nope is not a page"},
	{name: "view page absent", file: "free-stages", old: `,"view_page":"manual-pass"`, want: "needs view_page", refused: true},
	{name: "test page absent", file: "free-stages", old: `,"test_page":"deep-look"`, want: "needs test_page", refused: true},
	{name: "no groups_max row", file: "free-stages", old: `,"groups_max":2`, want: "no row has groups_max", refused: true},
	{name: "plan_form on a story stage", file: "stages", old: `"exit": []`, replacement: `"exit":["T1"]`, want: "free-form rule T1 is bound on a story stage"},
	{name: "T2 in both tables", file: "stages", old: `"exit": []`, replacement: `"exit":["T2"]`, want: "exit T2 is bound in both tables"},
	// N3 of the project-knowledge spec: the onboarding row's page is a craft page, and the row is never grouped.
	{name: "onboarding page outside the index", file: "free-stages", old: `"page":"onboarding"`, replacement: `"page":"nope"`, want: "page nope of free_onboard is not a page"},
	{name: "onboarding row grouped", file: "free-stages", old: `"onboarding":true`, replacement: `"onboarding":true,"groups_max":1`, want: "an onboarding row is neither", refused: true},
	// Review t-10789IMT finding 6: two findings of the walk no row had reached.
	{name: "leave nobody reads", file: "record-schema", old: `"readers": ["record"]`, replacement: `"readers": ["absent"]`, want: "report: no later stage or reader tool for leave exits"},
	{name: "free exit of no free form", want: "free_plan: exit X7 is not a free form", do: func(t *testing.T, r string) {
		mutate(t, dataFile(r, "gate-rules"), sub(`("id": "X7",\s*"implied": )true`, `${1}false`))
		mutate(t, dataFile(r, "free-stages"), sub(`"exit":"T1"`, `"exit":"X7"`))
	}},
	{name: "bad contract is no unbuilt card", file: "record-schema", old: "{", replacement: "[", want: "record-schema.yaml", refused: true},
}

// Expected from: C3-2 K1, K2, K4, K16, A27 and frame 2b. Missing cards
// are honest gaps; a malformed or unbound declaration is a failure.
func TestWalkStory(t *testing.T) {
	root := walkRoot(t)
	got, err := walk(root)
	if err != nil || len(got.Findings) != 0 || !slices.Contains(got.NotBuilt, "knowledge-keys.yaml: ask (C4-3)") {
		t.Fatalf("pending-not-built readers alone are NotBuilt: %+v %v", got, err)
	}
	for _, tc := range walkCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.do != nil {
				tc.do(t, root)
			} else {
				edit(t, dataFile(root, tc.file), tc.old, tc.replacement)
			}
			result, err := walk(root)
			text := strings.Join(result.Findings, " ")
			if err != nil {
				text = err.Error()
			}
			if tc.refused != (err != nil) || tc.want == "" && text != "" || !strings.Contains(text, tc.want) {
				t.Fatalf("want %q (refused %v), got %+v %v", tc.want, tc.refused, result, err)
			}
		})
	}
	t.Run("shipped profile", func(t *testing.T) {
		profiles, err := filepath.Glob(filepath.Join(root, "data", "hosts", "*.yaml"))
		if err != nil || len(profiles) == 0 {
			t.Fatal(profiles, err)
		}
		edit(t, profiles[0], `"shipped"`, `"unverified"`)
		got, err := walk(root)
		if err != nil || !strings.Contains(strings.Join(got.Findings, " "), filepath.Base(profiles[0])) {
			t.Fatalf("bad profile ignored: %+v %v", got, err)
		}
	})
}
