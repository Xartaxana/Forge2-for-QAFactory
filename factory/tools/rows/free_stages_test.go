// card: C3-2, A27

package rows

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"factory/tools/testpkg"
)

// Expected from: A 3a (columns, absent forms), seam 5 and B-13 (groups_max >= 1: 0 and -1 refused), ruling 3(d) (a row with groups_max).
// Expected from: the test_page column: W-630LOQ, spec 20261217-plan-test-field r2 (E1, E2, F6); the view_page column: W-637LOQ, spec 20261218-visual-elements r2 (8.6).
func TestFreeStages(t *testing.T) {
	row := func(id, extra string) string {
		return `{"id":"` + id + `","label":"x","runs_on":["a","b"],"exit":"T1"` + extra + `}`
	}
	grouped, plain := row("one", `,"groups_max":2,"test_page":"p","view_page":"q"`), row("two", "")
	for _, tc := range []struct{ name, body, want string }{
		{"missing file", "", "free-stages.yaml"},
		{"not JSON", "nope", "free-stages.yaml"},
		{"no rows", `{"schema":"free-stages/1","rows":[]}`, "missing rows"},
		{"empty label", `{"schema":"free-stages/1","rows":[` + strings.Replace(grouped, `"x"`, `""`, 1) + `]}`, "empty label"},
		{"groups_max 0", `{"schema":"free-stages/1","rows":[` + strings.Replace(grouped, `2`, `0`, 1) + `]}`, "groups_max"},
		{"groups_max -1", `{"schema":"free-stages/1","rows":[` + strings.Replace(grouped, `2`, `-1`, 1) + `]}`, "groups_max"},
		{"no groups_max row", `{"schema":"free-stages/1","rows":[` + strings.Replace(plain, `"exit"`, `"test_page":"p","view_page":"q","exit"`, 1) + `]}`, "no row has groups_max"},
		{"test_page absent on the first row", `{"schema":"free-stages/1","rows":[` + strings.Replace(grouped, `,"test_page":"p"`, "", 1) + `]}`, "the first row needs test_page"},
		{"view_page absent on the first row", `{"schema":"free-stages/1","rows":[` + strings.Replace(grouped, `,"view_page":"q"`, "", 1) + `]}`, "the first row needs view_page"},
		{"view_page on a later row", `{"schema":"free-stages/1","rows":[` + grouped + `,` + row("two", `,"view_page":"q"`) + `]}`, "view_page belongs to the first row only"},
		{"test_page on a later row", `{"schema":"free-stages/1","rows":[` + grouped + `,` + row("two", `,"test_page":"p"`) + `]}`, "belongs to the first row only"},
		{"word outside the first row", `{"schema":"free-stages/1","rows":[` + grouped + `,` + strings.Replace(plain, `"b"`, `"c"`, 1) + `]}`, "outside the first row"},
		{"onboarding row last", `{"schema":"free-stages/1","rows":[` + grouped + `,` + row("two", `,"onboarding":true`) + `]}`, "an onboarding row is neither"},
		{"onboarding row first", `{"schema":"free-stages/1","rows":[` + strings.Replace(grouped, `"groups_max":2,`, `"onboarding":true,`, 1) + `,` + plain + `]}`, "an onboarding row is neither"},
		{"negative questions_max", `{"schema":"free-stages/1","rows":[` + grouped + `,` + row("two", `,"questions_max":-1`) + `]}`, "questions_max"},
		{"onboarding_version 0", `{"schema":"free-stages/1","rows":[` + grouped + `,` + row("two", `,"onboarding":true,"onboarding_version":0`) + `,` + plain + `]}`, "onboarding_version"},
		{"onboarding_version on a plain row", `{"schema":"free-stages/1","rows":[` + grouped + `,` + row("two", `,"onboarding_version":1`) + `]}`, "onboarding_version"},
		{"questions_max off the onboarding row", `{"schema":"free-stages/1","rows":[` + grouped + `,` + row("two", `,"questions_max":3`) + `]}`, "questions_max belongs to the onboarding row only"},
		{"a second onboarding row", `{"schema":"free-stages/1","rows":[` + grouped + `,` + row("two", `,"onboarding":true`) + `,` + row("three", `,"onboarding":true`) + `,` + plain + `]}`, "a second onboarding row"},
		{"absent groups_max is ungrouped", `{"schema":"free-stages/1","rows":[` + grouped + `,` + plain + `]}`, ""},
	} {
		root := t.TempDir()
		if tc.body != "" {
			if err := os.Mkdir(filepath.Join(root, "data"), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "data", "free-stages.yaml"), []byte(tc.body), 0600); err != nil {
				t.Fatal(err)
			}
		}
		r, err := os.OpenRoot(root)
		if err != nil {
			t.Fatal(err)
		}
		got, err := FreeStages(r)
		testpkg.Must(t, r.Close())
		if tc.want == "" && (err != nil || len(got) != 2 || got[0].GroupsMax != 2 || got[0].TestPage != "p" || got[0].ViewPage != "q" || got[1].GroupsMax != 0) ||
			tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%s: %+v %v", tc.name, got, err)
		}
	}
}

// Expected from: A 3a shipped rows; B-7 (the checkPlanData path); R1 edges (stages.yaml, routes.yaml unchanged: sha256 of 842021b's files).
func TestShippedFreeStages(t *testing.T) {
	r, err := os.OpenRoot("../..")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { testpkg.Must(t, r.Close()) }()
	got, err := FreeStages(r)
	if err != nil || len(got) != 5 || got[3].GroupsMax != 2 {
		t.Fatal(got, err)
	}
	if _, err := Routes("../.."); err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{"stages": "7f3c38d76dd7e77bda4824c337bc406d2858810dc8501399f2d564920eaef40e", "routes": "6ba6e20c6369da2e972482639343d13409e925db94a3e9f795e7a0bcc4ef75c8"} {
		b, err := os.ReadFile("../../data/" + file + ".yaml")
		if sum := sha256.Sum256(b); err != nil || hex.EncodeToString(sum[:]) != want {
			t.Errorf("%s.yaml changed", file)
		}
	}
}

// Expected from: finding 2 of the R1 review: refusal order follows the table (stages, then free stages), run after run.
func TestCheckLaunchesOrder(t *testing.T) {
	stages := []Stage{{ID: "s_b"}, {ID: "s_a"}}
	free := []FreeStage{{ID: "f_z"}, {ID: "f_c"}}
	for range 20 {
		w := &WalkResult{}
		w.checkLaunches(stages, free, nil, nil)
		want := []string{"s_b", "s_a", "f_z", "f_c"}
		if len(w.Findings) != 4 {
			t.Fatal(w.Findings)
		}
		for i, id := range want {
			if !strings.HasSuffix(w.Findings[i], " "+id) {
				t.Fatalf("order: %v", w.Findings)
			}
		}
	}
}

// Expected from: W-652LOQ edge 3 of t-10484LOQ: the onboarding row's version reads as written and 1 when absent; other rows read 0.
func TestOnboardingVersionReads(t *testing.T) {
	for _, tc := range []struct {
		extra string
		want  int
	}{{"", 1}, {`,"onboarding_version":3`, 3}} {
		root := t.TempDir()
		row := func(id, extra string) string {
			return `{"id":"` + id + `","label":"x","runs_on":["a"],"exit":"T1"` + extra + `}`
		}
		body := `{"schema":"free-stages/1","rows":[` + row("one", `,"groups_max":2,"test_page":"p","view_page":"q"`) + `,` + row("two", `,"onboarding":true`+tc.extra) + `,` + row("three", "") + `]}`
		testpkg.Must(t, os.Mkdir(filepath.Join(root, "data"), 0700))
		testpkg.Must(t, os.WriteFile(filepath.Join(root, "data", "free-stages.yaml"), []byte(body), 0600))
		r := testpkg.Ok(os.OpenRoot(root))(t)
		got, err := FreeStages(r)
		testpkg.Must(t, err)
		testpkg.Must(t, r.Close())
		if got[0].OnboardingVersion != 0 || got[1].OnboardingVersion != tc.want || got[2].OnboardingVersion != 0 {
			t.Errorf("%q: %+v", tc.extra, got)
		}
	}
}
