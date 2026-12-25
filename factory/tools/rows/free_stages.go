// card: C3-2, A27

package rows

import (
	"fmt"
	"math"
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

// freeFile is free-stages.yaml whole: the stages and the ceilings of one request.
type freeFile struct {
	Schema   string       `json:"schema"`
	Rows     []freeRow    `json:"rows"`
	Ceilings []ceilingRow `json:"ceilings"`
}

// freeData is the one decode of free-stages.yaml, for FreeStages and Ceilings.
func freeData(r *os.Root) (freeFile, error) {
	var f freeFile
	if err := read(r, "free-stages", &f); err != nil {
		return freeFile{}, err
	}
	if err := whole("free-stages", f.Schema, "free-stages/1", len(f.Rows)); err != nil {
		return freeFile{}, err
	}
	return f, nil
}

// cellProblem judges the cells a row of either stage table has (Q41): id, label, runs_on, exit and groups_max.
func cellProblem(id, label string, runsOn []string, exit string, groupsMax *int, seen map[string]bool) string {
	switch {
	case !identifier.MatchString(id) || seen[id]:
		return "invalid or repeated id"
	case strings.TrimSpace(label) == "":
		return "empty label"
	case len(runsOn) == 0:
		return "empty runs_on"
	case strings.TrimSpace(exit) == "" || strings.ContainsAny(exit, " ,\t\r\n"):
		return "exit must be one gate id"
	case groupsMax != nil && *groupsMax < 1:
		return "groups_max must be an integer >= 1"
	}
	return ""
}

// routeWordProblem names a runs_on word that is no identifier or not one of the first row's.
func routeWordProblem(runsOn, allowed []string) string {
	for _, word := range runsOn {
		if !identifier.MatchString(word) || !slices.Contains(allowed, word) {
			return fmt.Sprintf("route word %q is outside the first row's list", word)
		}
	}
	return ""
}

// freeRowProblem names what is wrong with one row, or "" (the first row's route words are the allowed list).
func freeRowProblem(row freeRow, seen map[string]bool, allowed []string, first, last bool) string {
	if why := cellProblem(row.ID, row.Label, row.RunsOn, row.Exit, row.GroupsMax, seen); why != "" {
		return why
	}
	if why := newFieldProblem(row, first, last); why != "" {
		return why
	}
	if why := tiedPageRowProblem(row, first); why != "" {
		return why
	}
	return routeWordProblem(row.RunsOn, allowed)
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

// FreeStages is the one reader of free-stages.yaml; package free and the walk
// call it. A shipped package table: no size bound (B-12).
func FreeStages(r *os.Root) ([]FreeStage, error) {
	file, err := freeData(r)
	if err != nil {
		return nil, err
	}
	raw := file.Rows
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

// Ceiling is one limit of a request. Counter picks the code that counts it; GapMax is 0 on a row counted by number.
type Ceiling struct {
	Name, Counter, Label, Unit string
	Max, GapMax                int
}

// Max and GapMax are any, so a wrong type is refused by Ceilings alone and the stages are still read.
type ceilingRow struct {
	Name    string `json:"name"`
	Counter string `json:"counter"`
	Label   string `json:"label"`
	Unit    string `json:"unit"`
	Max     any    `json:"max"`
	GapMax  any    `json:"gap_max"`
}

// CeilingMax is the largest number a ceiling takes.
const CeilingMax = 1_000_000_000

// CeilingNumber is the one range check of a ceiling, for the package row and the person's word: a whole number from 1 to CeilingMax.
func CeilingNumber(v any) (int, bool) {
	n, ok := v.(float64)
	if !ok || n < 1 || n > CeilingMax || n != math.Trunc(n) {
		return 0, false
	}
	return int(n), true
}

// Ceilings is the one reader of the ceilings list of free-stages.yaml.
func Ceilings(r *os.Root) ([]Ceiling, error) {
	file, err := freeData(r)
	if err != nil {
		return nil, err
	}
	if len(file.Ceilings) == 0 {
		return nil, fmt.Errorf("free-stages.yaml (W-608LOQ): no ceilings, so nothing stops a request that runs away")
	}
	var out []Ceiling
	seen := map[string]bool{}
	for i, row := range file.Ceilings {
		c, why := ceilingOf(row, seen)
		if why != "" {
			return nil, fmt.Errorf("free-stages.yaml (W-608LOQ): ceiling %d (%s): %s", i+1, row.Name, why)
		}
		seen[row.Name] = true
		out = append(out, c)
	}
	return out, nil
}

// ceilingOf is the Ceiling a row reads as, or what is wrong with the row.
func ceilingOf(row ceilingRow, seen map[string]bool) (Ceiling, string) {
	c := Ceiling{Name: row.Name, Counter: row.Counter, Label: row.Label, Unit: row.Unit}
	switch {
	case !identifier.MatchString(row.Name) || seen[row.Name]:
		return c, "invalid or repeated name"
	case !identifier.MatchString(row.Counter):
		return c, "counter must be one identifier"
	case strings.TrimSpace(row.Label) == "":
		return c, "empty label"
	case row.Unit != "seconds" && row.Unit != "count":
		return c, "unit must be seconds or count"
	}
	var ok bool
	if c.Max, ok = CeilingNumber(row.Max); !ok {
		return c, fmt.Sprintf("max must be a whole number from 1 to %d", CeilingMax)
	}
	if row.Unit == "count" && row.GapMax != nil {
		return c, "gap_max belongs to a row counted in seconds only"
	}
	if c.GapMax, ok = CeilingNumber(row.GapMax); !ok && row.Unit == "seconds" {
		return c, fmt.Sprintf("gap_max must be a whole number from 1 to %d on a row counted in seconds", CeilingMax)
	}
	return c, ""
}
