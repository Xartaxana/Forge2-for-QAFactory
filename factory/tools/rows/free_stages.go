// card: C3-2, A27, L-698CWD

package rows

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
)

// FreeStage is one row of free-stages/1 (A 3a). GroupsMax 0 means the row
// has none: one brief, ungrouped. A row with checkers reads their number (L-698CWD).
type FreeStage struct {
	ID, Label string
	RunsOn    []string
	Exit      string
	GroupsMax int
	// TestPage is the first row only: the craft page a plan holds when the plan answers `tests_product` true (W-630LOQ).
	TestPage string
	// ViewPage is the first row only: the craft page a plan holds when the plan answers `tests_product` and `person_sees` true (W-637LOQ).
	ViewPage string
	// TypePages is the first row only, absent for none: the craft pages of the non-functional types; one that an action of the plan
	// names is handed to the executor whole, named in `executor_pages` or not (W-1028MOB).
	TypePages []string
	// Page is the craft page the stage's brief hands whole ("" none); Onboarding marks the stage that gets to know the project
	// (its brief hands every row of every scope); QuestionsMax caps the questions of the whole onboarding, over every request and stage (0: no cap; the onboarding row only). N3 of the project-knowledge spec.
	Page         string
	Onboarding   bool
	QuestionsMax int
	// OnboardingVersion is the onboarding row's version (W-652LOQ): a project onboarded under a lower one is onboarded again; 0 on every other row.
	OnboardingVersion int
	// Flow is the word a request of this route is started by (`flows`); "" on the free request's own rows, which hold no FlowKeys.
	Flow string
	FlowKeys
}

// FlowKeys are the keys only a flow's row holds, as written and as read.
type FlowKeys struct {
	Core     []Portion `json:"core"`
	Checkers []Checker `json:"checkers"`
	Stop     []string  `json:"stop"`
	Asks     []string  `json:"asks"`
	// Back is the earlier row of the flow a checker's finding returns to ("" none).
	Back string `json:"back"`
	// Returns is how often the findings go back (0: once); while one is left, the last checker reads the mend.
	Returns int `json:"returns"`
}

// Portion is the pages a step or a checker gets at one moment of its work.
type Portion struct {
	Moment string   `json:"moment"`
	Pages  []string `json:"pages"`
}

// Checker is one of the checkers a step is handed to, in order.
type Checker struct {
	ID    string    `json:"id"`
	Label string    `json:"label"`
	Core  []Portion `json:"core"`
	Asks  []string  `json:"asks"`
}

type freeRow struct {
	ID         string   `json:"id"`
	Label      string   `json:"label"`
	RunsOn     []string `json:"runs_on"`
	Exit       string   `json:"exit"`
	GroupsMax  *int     `json:"groups_max"`
	TestPage   *string  `json:"test_page"`
	ViewPage   *string  `json:"view_page"`
	TypePages  []string `json:"type_pages"`
	Page       *string  `json:"page"`
	Onboarding bool     `json:"onboarding"`
	Questions  *int     `json:"questions_max"`
	Version    *int     `json:"onboarding_version"`
	FlowKeys
}

// freeFile is free-stages.yaml whole: the stages and the ceilings of one request.
type freeFile struct {
	Schema   string       `json:"schema"`
	Flows    []string     `json:"flows"`
	Rows     []freeRow    `json:"rows"`
	Ceilings []ceilingRow `json:"ceilings"`
}

// freeData is the one decode of free-stages.yaml, for FreeStages and Ceilings.
func freeData(r *os.Root) (freeFile, error) {
	var f freeFile
	if err := read(r, "free-stages", &f); err != nil {
		return freeFile{}, err
	}
	if err := whole("free-stages", f.Schema, len(f.Rows)); err != nil {
		return freeFile{}, err
	}
	return f, nil
}

// flowOf is the flow of a row whose runs_on is exactly one word of flows, else "": a mix of words is left to the route check.
func flowOf(row freeRow, flows []string) string {
	if len(row.RunsOn) == 1 && slices.Contains(flows, row.RunsOn[0]) {
		return row.RunsOn[0]
	}
	return ""
}

// flowsProblem checks the top-level list against the first row, which stays the planner's: so no flow row is first.
func flowsProblem(flows []string, raw []freeRow) string {
	for _, word := range flows {
		switch {
		case !identifier.MatchString(word):
			return fmt.Sprintf("flows (%s): not an identifier", word)
		case slices.Contains(raw[0].RunsOn, word):
			return fmt.Sprintf("flows (%s): a route word of row 1, which stays the planner's (a flow's row is never first)", word)
		}
	}
	return ""
}

func (k FlowKeys) none() bool {
	return k.Core == nil && k.Checkers == nil && k.Stop == nil && k.Asks == nil && k.Back == "" && k.Returns == 0
}

// flowRowProblem names what is wrong with the keys only a flow's row holds, or "": a wrong one would surface in a paid run as
// an empty brief. seen holds the ids, and keys with a "/": the moments, each flow's rows and its checkers row.
func flowRowProblem(row freeRow, seen map[string]bool, flow string) string {
	if flow == "" {
		if !row.none() {
			return "core, checkers, stop, asks, back and returns belong to a row of a flow only"
		}
		return ""
	}
	switch {
	case row.Onboarding || row.Page != nil || row.GroupsMax != nil:
		return "onboarding, page and groups_max belong to a row with no flow"
	case (row.Core == nil) == (row.Checkers == nil):
		return "a flow's row holds core or checkers, one of them"
	case row.Stop != nil && row.Checkers != nil:
		return "stop is a step's, not a checker's: none beside checkers"
	}
	if why := cmp.Or(backProblem(row, seen, flow), wordsProblem("stop must list identifiers", "", row.Stop), asksProblem(row.Asks)); why != "" {
		return why
	}
	if row.Checkers != nil {
		return checkersProblem(row.Checkers, seen, flow)
	}
	return portionsProblem(row.Core, seen)
}

// backProblem: what is wrong with where a row's findings return to and how often, or "".
func backProblem(row freeRow, seen map[string]bool, flow string) string {
	switch {
	case row.Back != "" && (row.Checkers == nil || !seen["row/"+flow+"/"+row.Back]):
		return "back belongs to a row with checkers and names an earlier row of its flow"
	case row.Returns < 0 || row.Returns > 0 && row.Back == "":
		return "returns is a number from 1 beside back"
	}
	return ""
}

// wordsProblem: an absent list is fine; a written one holds at least one word, each an identifier, bare or after prefix.
func wordsProblem(rule, prefix string, words []string) string {
	bad := func(w string) bool { return !identifier.MatchString(strings.TrimPrefix(w, prefix)) }
	if words != nil && (len(words) == 0 || slices.ContainsFunc(words, bad)) {
		return rule + ", at least one"
	}
	return ""
}

func asksProblem(asks []string) string {
	return wordsProblem("asks must list identifiers or filled:<identifier>", "filled:", asks)
}

// checkersProblem: one row with checkers a flow, since replies and pages are kept by the checker's number alone.
func checkersProblem(checkers []Checker, seen map[string]bool, flow string) string {
	switch {
	case len(checkers) == 0:
		return "checkers must list at least one"
	case seen["checkers/"+flow]:
		return "a second row with checkers in one flow"
	}
	seen["checkers/"+flow] = true
	for i, c := range checkers {
		switch {
		case !identifier.MatchString(c.ID) || slices.ContainsFunc(checkers[:i], func(o Checker) bool { return o.ID == c.ID }):
			return "invalid or repeated checker id"
		case strings.TrimSpace(c.Label) == "":
			return "a checker needs a label"
		}
		if why := cmp.Or(asksProblem(c.Asks), portionsProblem(c.Core, seen)); why != "" {
			return why
		}
	}
	return ""
}

// portionsProblem checks one core and records its moments: a moment names one portion in the whole table.
func portionsProblem(core []Portion, seen map[string]bool) string {
	if len(core) == 0 {
		return "empty core"
	}
	for _, p := range core {
		switch {
		case len(p.Pages) == 0:
			return fmt.Sprintf("the portion %q has no pages", p.Moment)
		case !identifier.MatchString(p.Moment) || seen["moment/"+p.Moment]:
			return fmt.Sprintf("invalid or repeated moment %q", p.Moment)
		}
		seen["moment/"+p.Moment] = true
	}
	return ""
}

// Walk is the rows of one request, in order: the flow's, or with "" the free request's own; empty for a word no row has.
func Walk(table []FreeStage, flow string) (out []FreeStage) {
	for _, st := range table {
		if st.Flow == flow {
			out = append(out, st)
		}
	}
	return out
}

// Flows are the words a request can be started by, in the table's order.
func Flows(table []FreeStage) (out []string) {
	for _, st := range table {
		if st.Flow != "" && !slices.Contains(out, st.Flow) {
			out = append(out, st.Flow)
		}
	}
	return out
}

// freeRowProblem names what is wrong with one row, or "" (the first row's route words are the allowed list; a flow's row has
// its one word from flows instead). last is the last row with no flow.
func freeRowProblem(row freeRow, seen map[string]bool, allowed []string, flow string, first, last bool) string {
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
	if flow == "" {
		for _, word := range row.RunsOn {
			if !identifier.MatchString(word) || !slices.Contains(allowed, word) {
				return fmt.Sprintf("route word %q is outside the first row's list", word)
			}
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
	if !first && row.TypePages != nil {
		return "type_pages belongs to the first row only"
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
	if why := flowsProblem(file.Flows, raw); why != "" {
		return nil, fmt.Errorf("free-stages.yaml (W-608LOQ): %s", why)
	}
	var out []FreeStage
	grouped, onboarding, seen := false, false, map[string]bool{}
	last := lastFree(raw, file.Flows)
	for i, row := range raw {
		flow := flowOf(row, file.Flows)
		why := freeRowProblem(row, seen, raw[0].RunsOn, flow, i == 0, i == last)
		if why == "" {
			why = flowRowProblem(row, seen, flow)
		}
		if why != "" {
			return nil, fmt.Errorf("free-stages.yaml (W-608LOQ): row %d (%s): %s", i+1, row.ID, why)
		}
		if row.Onboarding && onboarding {
			return nil, fmt.Errorf("free-stages.yaml (W-608LOQ): row %d (%s): a second onboarding row (the cap and the version are read from one)", i+1, row.ID)
		}
		onboarding = onboarding || row.Onboarding
		stage := stageOf(row, flow)
		grouped = grouped || row.GroupsMax != nil
		seen[row.ID], seen["row/"+flow+"/"+row.ID] = true, true
		out = append(out, stage)
	}
	if !grouped {
		return nil, fmt.Errorf("free-stages.yaml (W-608LOQ): no row has groups_max, so the planner has no checker limit")
	}
	return out, nil
}

// lastFree is the place of the last row with no flow: the free request's final stage.
func lastFree(raw []freeRow, flows []string) int {
	last := len(raw) - 1
	for flowOf(raw[last], flows) != "" { // row 1 has no flow (flowsProblem)
		last--
	}
	return last
}

// FreeStagesIn is FreeStages of the package at pkg, for a caller that holds no root.
func FreeStagesIn(pkg string) (out []FreeStage, err error) {
	r, err := os.OpenRoot(pkg)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	return FreeStages(r)
}

// stageOf is the FreeStage a checked row reads as; split out of FreeStages for go-cognitive (a pure split).
func stageOf(row freeRow, flow string) FreeStage {
	stage := FreeStage{ID: row.ID, Label: row.Label, RunsOn: row.RunsOn, Exit: row.Exit, Onboarding: row.Onboarding, OnboardingVersion: onboardingVersion(row),
		Flow: flow, FlowKeys: row.FlowKeys, GroupsMax: len(row.Checkers), TypePages: row.TypePages}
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
