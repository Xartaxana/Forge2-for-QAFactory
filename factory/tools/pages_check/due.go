// card: C2-1, A21, A27

package pagescheck

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"

	"factory/tools/local"
)

// GateRule is the shared gate-rules/1 row, not a gate verdict.
type GateRule struct {
	ID        string   `json:"id"`
	Over      []string `json:"over"`
	When      string   `json:"when"`
	Predicate string   `json:"checks"`
	Owner     string   `json:"owner"`
	Class     string   `json:"class"`
	Debt      string   `json:"debt"`
	Door      string   `json:"door"`
	Protects  string   `json:"protects"`
	Origin    string   `json:"origin"`
	OnUnknown string   `json:"on_unknown"`
	DefaultOf string   `json:"default_of,omitempty"`
	Implied   bool     `json:"implied"`
}

// The predicates other packages find a rule by, never by ID.
const (
	RowOrEmpty       = "row_or_empty"
	KnowledgeOutcome = "knowledge_outcome"
)

// The free stages' exit predicates (E10): the runner's gate functions key on them.
const (
	PlanForm  = "plan_form"
	WorkForm  = "work_form"
	CheckForm = "check_form"
	SaveForm  = "save_form"
	// OnboardForm is the onboarding stage's exit (N3 of the project-knowledge spec).
	OnboardForm = "onboard_form"
)

// FreeForms lists them for the walk, which keeps them off stages/1 stages.
var FreeForms = []string{PlanForm, WorkForm, CheckForm, SaveForm, OnboardForm}

const gateFile = "data/gate-rules.yaml"

// ReadGateRules distinguishes the pre-C3-3 absence from an invalid table.
// Only data from the package is read. No fallback to a project's files.
func ReadGateRules(root string) (rules []GateRule, err error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, errors.New("gate-rules.yaml (C3-3): cannot open package")
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	var table struct {
		Schema string     `json:"schema"`
		Rows   []GateRule `json:"rows"`
	}
	found, err := local.PackageData(r, gateFile, &table)
	if err == nil && !found {
		err = fs.ErrNotExist
	}
	if err != nil {
		return nil, fmt.Errorf("gate-rules.yaml (C3-3): %w", err)
	}
	if table.Schema != "gate-rules/1" || len(table.Rows) == 0 {
		return nil, errors.New("gate-rules.yaml (C3-3): wrong schema or missing rows")
	}
	if err := checkGateRows(table.Rows); err != nil {
		return nil, fmt.Errorf("gate-rules.yaml (C3-3): %w", err)
	}
	return table.Rows, nil
}

var gateID = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9._-]*$`)

var gatePhases = []string{"exit", "after_critic", "critic", "stop", "ci"}

// gatePairs is the closed list of (when, checks) the code executes. A rule
// outside it would be shown and never checked (RULES Continuity), so it is
// refused; X7's pair is declared and reads `unknown` until piece 6 (F-a).
var gatePairs = [][2]string{{"exit", RowOrEmpty}, {"exit", KnowledgeOutcome}, {"ci", "rows_walk"},
	{"exit", PlanForm}, {"exit", WorkForm}, {"exit", CheckForm}, {"exit", SaveForm}, {"exit", OnboardForm}}

// checkGateRows is the one semantic validator of the table. It errs toward
// refusal and returns every problem, each naming its rule. The floor is by
// predicate, so renamed IDs stay valid (g2-F7).
func checkGateRows(rules []GateRule) error {
	var problems []error
	seen := map[string]bool{}
	byPair := map[[2]string][]string{}
	for _, rule := range rules {
		problems = append(problems, rule.problems()...)
		if seen[rule.ID] {
			problems = append(problems, fmt.Errorf("rule %q: invalid or duplicate id", rule.ID))
		}
		seen[rule.ID] = true
		pair := [2]string{rule.When, rule.Predicate}
		if slices.Contains(gatePairs, pair) {
			byPair[pair] = append(byPair[pair], rule.ID)
		}
	}
	for _, pair := range gatePairs {
		if ids := byPair[pair]; len(ids) != 1 {
			problems = append(problems, fmt.Errorf("need exactly one %s rule at %s, found %d %v", pair[1], pair[0], len(ids), ids))
		}
	}
	return errors.Join(problems...)
}

// problems lists what is wrong with one rule alone; the table-wide checks
// (duplicate id, one rule per pair) stay in checkGateRows.
func (r GateRule) problems() []error {
	var out []error
	fail := func(why string) { out = append(out, fmt.Errorf("rule %q: %s", r.ID, why)) }
	if !gateID.MatchString(r.ID) {
		fail("invalid or duplicate id")
	}
	fields := append([]string{r.Owner, r.Class, r.Protects, r.Origin, r.OnUnknown, r.Predicate, r.Debt, r.Door}, r.Over...)
	for _, f := range fields {
		if strings.TrimSpace(f) == "" || strings.ContainsAny(f, "\r\n") {
			fail("incomplete declaration: every field needs one nonblank line")
			break
		}
	}
	if len(r.Over) == 0 {
		fail("incomplete declaration: over is empty")
	}
	if !slices.Contains(gatePhases, r.When) {
		fail("invalid phase " + r.When)
	}
	if !slices.Contains(gatePairs, [2]string{r.When, r.Predicate}) {
		fail(fmt.Sprintf("no code checks %q at %q", r.Predicate, r.When))
	}
	if r.Implied && r.When != "exit" {
		fail("implied rule must run at exit")
	}
	return out
}

// RuleFor finds the rule that carries a predicate; the table is valid, so
// there is one per predicate in the closed list.
func RuleFor(rules []GateRule, predicate string) (GateRule, bool) {
	for _, rule := range rules {
		if rule.Predicate == predicate {
			return rule, true
		}
	}
	return GateRule{}, false
}

// DueRuleLines renders checks from a built table. A local operator cannot
// authorize a gate by answering a note, so no approval text is added.
func DueRuleLines(rules []GateRule, exit, required []string) ([]string, error) {
	byID := make(map[string]GateRule, len(rules))
	due := append([]string(nil), exit...)
	for _, rule := range rules {
		byID[rule.ID] = rule
		if rule.Implied {
			due = append(due, rule.ID)
		}
	}
	if len(due) == 0 {
		return nil, errors.New("gate-rules.yaml (C3-3): no rule due at this stage")
	}
	lines := make([]string, 0, len(due))
	for _, id := range due {
		rule, ok := byID[id]
		if !ok {
			return nil, fmt.Errorf("gate-rules.yaml (C3-3): missing or repeated due rule %s", id)
		}
		delete(byID, id)
		line, err := rule.dueLine(required)
		if err != nil {
			return nil, err
		}
		lines = append(lines, line)
	}
	return lines, nil
}

func (r GateRule) dueLine(required []string) (string, error) {
	if r.When != "exit" {
		return "", fmt.Errorf("gate-rules.yaml (C3-3): %s is not an exit rule", r.ID)
	}
	line := fmt.Sprintf("%s (exit; %s): %s -- doors: %s", r.ID, r.Predicate, r.Debt, r.Door)
	if r.Predicate == RowOrEmpty {
		line += "; required leaves: " + strings.Join(required, ", ")
	}
	return line, nil
}
