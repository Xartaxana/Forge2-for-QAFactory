// card: C3-2, A27

package rows

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

// FreeStage is one row of free-stages/1 (A 3a). GroupsMax 0 means the row
// has none: one launch, ungrouped.
type FreeStage struct {
	ID, Label string
	RunsOn    []string
	Exit      string
	GroupsMax int
	// TestPage is the first row only: the craft page a plan holds when the plan answers `tests_product` true (W-630LOQ).
	TestPage string
	// ViewPage is the first row only: the craft page a plan holds when the plan answers `tests_product` and `person_sees` true (W-637LOQ).
	ViewPage string
	// Page is the craft page the stage's brief hands whole ("" none); Onboarding marks the stage that gets to know the project
	// (its brief hands every row of every scope); QuestionsMax caps the questions of the whole onboarding, over every request and stage (0: no cap; the onboarding row only). N3 of the project-knowledge spec.
	Page         string
	Onboarding   bool
	QuestionsMax int
	// OnboardingVersion is the onboarding row's version (W-652LOQ): a project onboarded under a lower one is onboarded again; 0 on every other row.
	OnboardingVersion int
}

type freeRow struct {
	ID         string   `json:"id"`
	Label      string   `json:"label"`
	RunsOn     []string `json:"runs_on"`
	Exit       string   `json:"exit"`
	GroupsMax  *int     `json:"groups_max"`
	TestPage   *string  `json:"test_page"`
	ViewPage   *string  `json:"view_page"`
	Page       *string  `json:"page"`
	Onboarding bool     `json:"onboarding"`
	Questions  *int     `json:"questions_max"`
	Version    *int     `json:"onboarding_version"`
}

// freeRowProblem names what is wrong with one row, or "" (the first row's route words are the allowed list).
func freeRowProblem(row freeRow, seen map[string]bool, allowed []string, first, last bool) string {
	switch {
	case !identifier.MatchString(row.ID) || seen[row.ID]:
		return "invalid or repeated id"
	case strings.TrimSpace(row.Label) == "":
		return "empty label"
	case len(row.RunsOn) == 0:
		return "empty runs_on"
	case strings.TrimSpace(row.Exit) == "" || strings.ContainsAny(row.Exit, " ,\t\r\n"):
		return "exit must be one gate id"
	case row.GroupsMax != nil && *row.GroupsMax < 1:
		return "groups_max must be an integer >= 1"
	}
	if why := newFieldProblem(row, first, last); why != "" {
		return why
	}
	if why := tiedPageRowProblem(row, first); why != "" {
		return why
	}
	for _, word := range row.RunsOn {
		if !identifier.MatchString(word) || !slices.Contains(allowed, word) {
			return fmt.Sprintf("route word %q is outside the first row's list", word)
		}
	}
	return ""
}

// newFieldProblem holds the cases of freeRowProblem for questions_max, page and the onboarding place (N3); split out for go-crap.
func newFieldProblem(row freeRow, first, last bool) string {
	switch {
	case row.Questions != nil && *row.Questions < 0:
		return "questions_max must be an integer >= 0"
	case row.Questions != nil && !row.Onboarding:
		return "questions_max belongs to the onboarding row only (it caps the whole onboarding)"
	case row.Version != nil && (!row.Onboarding || *row.Version < 1):
		return "onboarding_version is an integer >= 1 on the onboarding row only"
	case row.Page != nil && (strings.TrimSpace(*row.Page) == "" || strings.ContainsAny(*row.Page, " \t\r\n")):
		return "page must be one craft page id"
	case row.Onboarding && (first || last || row.GroupsMax != nil):
		return "an onboarding row is neither the first, nor grouped, nor the last (the last is the final stage)"
	}
	return ""
}

// tiedPageRowProblem holds the tied-page cases of freeRowProblem for both keys, test_page and view_page (first row needs each key, later rows must carry none); split out for go-crap.
func tiedPageRowProblem(row freeRow, first bool) string {
	if why := pageKeyProblem("test_page", row.TestPage, first, "the craft page a plan holds when the plan answers `tests_product` true"); why != "" {
		return why
	}
	return pageKeyProblem("view_page", row.ViewPage, first, "the craft page a plan holds when the plan answers `tests_product` and `person_sees` true")
}

// pageKeyProblem is the one rule for a first-row page key (W-630LOQ, W-637LOQ): the first row needs it, one word; a later row must not carry it.
func pageKeyProblem(key string, v *string, first bool, meaning string) string {
	switch {
	case first && (v == nil || strings.TrimSpace(*v) == "" || strings.ContainsAny(*v, " \t\r\n")):
		return "the first row needs " + key + ": " + meaning
	case !first && v != nil:
		return key + " belongs to the first row only"
	}
	return ""
}

// FreeStages is the one reader of free-stages.yaml; the runner and the walk
// call it. A shipped package table: no size bound (B-12).
func FreeStages(r *os.Root) ([]FreeStage, error) {
	raw, err := table[freeRow](r, "free-stages")
	if err != nil {
		return nil, err
	}
	var out []FreeStage
	grouped, onboarding, seen := false, false, map[string]bool{}
	for i, row := range raw {
		if why := freeRowProblem(row, seen, raw[0].RunsOn, i == 0, i == len(raw)-1); why != "" {
			return nil, fmt.Errorf("free-stages.yaml (W-608LOQ): row %d (%s): %s", i+1, row.ID, why)
		}
		if row.Onboarding && onboarding {
			return nil, fmt.Errorf("free-stages.yaml (W-608LOQ): row %d (%s): a second onboarding row (the cap and the version are read from one)", i+1, row.ID)
		}
		onboarding = onboarding || row.Onboarding
		stage := stageOf(row)
		grouped = grouped || row.GroupsMax != nil
		seen[row.ID] = true
		out = append(out, stage)
	}
	if !grouped {
		return nil, fmt.Errorf("free-stages.yaml (W-608LOQ): no row has groups_max, so the planner has no checker limit")
	}
	return out, nil
}

// stageOf is the FreeStage a checked row reads as; split out of FreeStages for go-cognitive (a pure split).
func stageOf(row freeRow) FreeStage {
	stage := FreeStage{ID: row.ID, Label: row.Label, RunsOn: row.RunsOn, Exit: row.Exit, Onboarding: row.Onboarding, OnboardingVersion: onboardingVersion(row)}
	if row.GroupsMax != nil {
		stage.GroupsMax = *row.GroupsMax
	}
	if row.TestPage != nil {
		stage.TestPage = *row.TestPage
	}
	if row.ViewPage != nil {
		stage.ViewPage = *row.ViewPage
	}
	if row.Page != nil {
		stage.Page = *row.Page
	}
	if row.Questions != nil {
		stage.QuestionsMax = *row.Questions
	}
	return stage
}

// onboardingVersion is the onboarding row's version, 1 when absent; 0 on any other row.
func onboardingVersion(row freeRow) int {
	switch {
	case !row.Onboarding:
		return 0
	case row.Version != nil:
		return *row.Version
	}
	return 1
}

// TiedPagesProblem is the one check that the first row's test_page and view_page, and any row's page, are craft pages: the walk
// calls it with the craft-pages ids, the runner's start with the index's; "" when all are, test_page named first (W-630LOQ, W-637LOQ).
func TiedPagesProblem(free []FreeStage, ids []string) string {
	if len(free) == 0 {
		return ""
	}
	if !slices.Contains(ids, free[0].TestPage) {
		return fmt.Sprintf("free-stages.yaml: test_page %s is not a page of craft-pages.yaml", free[0].TestPage)
	}
	if !slices.Contains(ids, free[0].ViewPage) {
		return fmt.Sprintf("free-stages.yaml: view_page %s is not a page of craft-pages.yaml", free[0].ViewPage)
	}
	for _, st := range free {
		if st.Page != "" && !slices.Contains(ids, st.Page) {
			return fmt.Sprintf("free-stages.yaml: page %s of %s is not a page of craft-pages.yaml", st.Page, st.ID)
		}
	}
	return ""
}
