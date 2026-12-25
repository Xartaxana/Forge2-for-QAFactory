// card: C3-2, A27

package rows

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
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
	for file, want := range map[string]string{"stages": "8331aa0f2f65dabcecbde29d1f28e1d23ef9b8a552bd648d6d062c011cd2d9ce", "routes": "6ba6e20c6369da2e972482639343d13409e925db94a3e9f795e7a0bcc4ef75c8"} {
		b, err := os.ReadFile("../../data/" + file + ".yaml")
		if sum := sha256.Sum256(b); err != nil || hex.EncodeToString(sum[:]) != want {
			t.Errorf("%s.yaml changed", file)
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

// Expected from: spec r4 N2 item 2 and tests 5, 11, 12; the shipped numbers (test 14) from r3 section 2.
func TestCeilings(t *testing.T) {
	count := `{"name":"n","counter":"c","label":"l","unit":"count","max":1}`
	secs := `{"name":"w","counter":"c","label":"l","unit":"seconds","max":1000000000,"gap_max":5}`
	as := func(row, old, with string) string { return `,"ceilings":[` + strings.Replace(row, old, with, 1) + `]` }
	root := t.TempDir()
	testpkg.Must(t, os.Mkdir(filepath.Join(root, "data"), 0700))
	r := testpkg.Ok(os.OpenRoot(root))(t)
	defer func() { testpkg.Must(t, r.Close()) }()
	for _, tc := range []struct{ list, want string }{
		{`,"ceilings":[` + count + `,` + secs + `]`, ""}, {"", "no ceilings, so nothing"}, {`,"ceilings":[]`, "no ceilings, so nothing"},
		{as(count, `,"max":1`, ""), "(n): max"}, {as(count, `:1`, `:null`), "(n): max"}, {as(count, `:1`, `:0`), "(n): max"},
		{as(count, `:1`, `:-1`), "(n): max"}, {as(count, `:1`, `:"5"`), "(n): max"}, {as(count, `:1`, `:1.5`), "(n): max"}, {as(count, `:1`, `:1000000001`), "(n): max"},
		{as(count, `"n"`, `"N"`), "ceiling 1 (N): "}, {as(count, `"c"`, `""`), "(n): counter"}, {as(count, `"l"`, `" "`), "(n): empty label"},
		{as(count, `"count"`, `"days"`), "(n): unit"}, {`,"ceilings":[` + count + `,` + count + `]`, "ceiling 2 (n): "},
		{as(secs, `,"gap_max":5`, ""), "(w): gap_max"}, {as(secs, `:5`, `:0`), "(w): gap_max"}, {as(count, `:1`, `:1,"gap_max":5`), "(n): gap_max"},
	} {
		testpkg.Must(t, os.WriteFile(filepath.Join(root, "data", "free-stages.yaml"), []byte(`{"schema":"free-stages/1","rows":[{"id":"one","label":"x","runs_on":["a"],"exit":"T1","groups_max":2,"test_page":"p","view_page":"q"}]`+tc.list+`}`), 0600))
		got, err := Ceilings(r)
		if tc.want == "" && (err != nil || len(got) != 2 || got[0].Max != 1 || got[1].Max != CeilingMax) ||
			tc.want != "" && (err == nil || !strings.Contains(err.Error(), "free-stages.yaml (W-608LOQ): ") || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%s: %+v %v", tc.list, got, err)
		}
		if _, err = FreeStages(r); err != nil {
			t.Errorf("%s: stages: %v", tc.list, err)
		}
	}
	testpkg.Must(t, os.WriteFile(filepath.Join(root, "data", "assignments.yaml"), []byte(`{"schema":"assignments/1","rows":[],"ceilings":[]}`), 0600))
	if _, err := ReadAssignments(root); err == nil || !strings.Contains(err.Error(), `unknown field "ceilings"`) {
		t.Error(err)
	}
	testpkg.Must(t, os.WriteFile(filepath.Join(root, "data", "free-stages.yaml"), []byte(`{"schema":"free-stages/1","rows":[],"limits":[]}`), 0600))
	if _, err := FreeStages(r); err == nil || !strings.Contains(err.Error(), `unknown field "limits"`) {
		t.Error(err)
	}
	shipped := testpkg.Ok(os.OpenRoot("../.."))(t)
	defer func() { testpkg.Must(t, shipped.Close()) }()
	got, err := Ceilings(shipped)
	want := []Ceiling{{"work_s", "work_seconds", "time at work", "seconds", 20100, 14400}, {"stages", "stage_starts", "steps handed out", "count", 110, 0}}
	if err != nil || !slices.Equal(got, want) {
		t.Fatal(got, err)
	}
}
