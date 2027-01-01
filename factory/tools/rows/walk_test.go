// card: C3-2, A27

package rows

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"factory/tools/testpkg"
)

// walkRoot is the shipped data plus a source file for every table's reader, so a clean walk is possible.
func walkRoot(t *testing.T) string {
	t.Helper()
	root := testpkg.Package(t)
	for _, tool := range tableReaders {
		dir := filepath.Join(root, "tools", tool)
		testpkg.Must(t, os.MkdirAll(dir, 0700))
		testpkg.Must(t, os.WriteFile(filepath.Join(dir, tool+".go"), []byte("package "+tool+"\n"), 0600))
	}
	return root
}

// edit replaces the first old in the file for the length of the test; an empty old removes the file.
func edit(t *testing.T, path, old, replacement string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(b), old) {
		t.Fatalf("missing fixture fragment %q: %v", old, err)
	}
	t.Cleanup(func() {
		if err := os.WriteFile(path, b, 0600); err != nil {
			t.Fatal(err)
		}
	})
	if old == "" {
		testpkg.Must(t, os.Remove(path))
		return
	}
	testpkg.Must(t, os.WriteFile(path, []byte(strings.Replace(string(b), old, replacement, 1)), 0600))
}

type walkCase struct {
	name, file, old, replacement, want string
	refused                            bool
}

var walkCases = []walkCase{
	{name: "bad secret table", file: "secret-patterns", old: `"secret-patterns/2"`, replacement: `"secret-patterns/0"`, want: "secret-patterns.yaml"},
	{name: "required table gone", file: "secret-patterns", want: "secret-patterns.yaml: expected a regular table"},
	{name: "missing brief", file: "assignments", old: `"stage": "free_plan"`, replacement: `"stage": "other"`, want: "missing performer for free_plan"},
	{name: "free requires null", file: "assignments", old: `"kind": "free"`, replacement: `"kind": "unused"`, want: "missing free assignment"},
	{name: "unresolved exit", file: "free-stages", old: `"exit":"T3"`, replacement: `"exit":"G7"`, want: "unresolved exit G7"},
	{name: "T1 bound nowhere", file: "free-stages", old: `"exit":"T1"`, replacement: `"exit":"T2"`, want: "orphan rule T1"},
	{name: "feed_first alone", file: "assignments", old: `"kind": "feed_next"`, replacement: `"kind": "feed_other"`, want: "feed_first and feed_next together"},
	{name: "route word outside the first row", file: "free-stages", old: `"runs_on":["work_checked"],"exit":"T3"`, replacement: `"runs_on":["other"],"exit":"T3"`, want: "outside the first row", refused: true},
	{name: "test page outside the index", file: "free-stages", old: `"test_page":"deep-look"`, replacement: `"test_page":"nope"`, want: "test_page nope is not a page"},
	{name: "view page outside the index", file: "free-stages", old: `"view_page":"manual-pass"`, replacement: `"view_page":"nope"`, want: "view_page nope is not a page"},
	{name: "type page outside the index", file: "free-stages", old: `"type_pages":["performance"`, replacement: `"type_pages":["nope"`, want: "type_pages nope is not a page"},
	{name: "view page absent", file: "free-stages", old: `,"view_page":"manual-pass"`, want: "needs view_page", refused: true},
	{name: "test page absent", file: "free-stages", old: `,"test_page":"deep-look"`, want: "needs test_page", refused: true},
	{name: "no groups_max row", file: "free-stages", old: `,"groups_max":2`, want: "no row has groups_max", refused: true},
	// N3 of the project-knowledge spec: the onboarding row's page is a craft page, and the row is never grouped.
	{name: "a later part with no moment row", file: "assignments", old: `"stage": "first_run"`, replacement: `"stage": "other"`, want: "moment first_run"},
	{name: "stop word that is no section", file: "free-stages", old: `"stop":["sources"`, replacement: `"stop":["sauces"`, want: "names sauces"},
	{name: "a part's page outside the index", file: "free-stages", old: `["red-analysis"]`, replacement: `["nope"]`, want: "page nope of story_test"},
	{name: "onboarding page outside the index", file: "free-stages", old: `"page":"onboarding"`, replacement: `"page":"nope"`, want: "page nope of free_onboard is not a page"},
	{name: "onboarding row grouped", file: "free-stages", old: `"onboarding":true`, replacement: `"onboarding":true,"groups_max":1`, want: "an onboarding row is neither", refused: true},
}

// Expected from: C3-2 K1, K2, K4: a malformed or unbound declaration is a failure.
func TestWalkFree(t *testing.T) {
	root := walkRoot(t)
	if got, err := walk(root); err != nil || len(got) != 0 {
		t.Fatalf("the unbroken copy: %q %v", got, err)
	}
	for _, tc := range walkCases {
		t.Run(tc.name, func(t *testing.T) {
			edit(t, filepath.Join(root, "data", tc.file+".yaml"), tc.old, tc.replacement)
			result, err := walk(root)
			text := strings.Join(result, " ")
			if err != nil {
				text = err.Error()
			}
			if tc.refused != (err != nil) || !strings.Contains(text, tc.want) {
				t.Fatalf("want %q (refused %v), got %q %v", tc.want, tc.refused, result, err)
			}
		})
	}
}
