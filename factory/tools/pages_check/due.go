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
	// FixRounds is how often a critic's open finding goes back to the performer; only a critic row has it.
	FixRounds *int `json:"fix_rounds,omitempty"`
}

// The free stages' exit predicates (E10): the gate functions of package free key on them.
const (
	PlanForm  = "plan_form"
	WorkForm  = "work_form"
	CheckForm = "check_form"
	SaveForm  = "save_form"
	// OnboardForm is the onboarding stage's exit (N3 of the project-knowledge spec).
	OnboardForm = "onboard_form"
)

// FreeForms are the free stages' predicates; every other pair of gatePairs is a story gate's.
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

// gatePairs is the closed list of (when, checks) the code executes. A rule
// outside it would be shown and never checked (RULES Continuity), so it is
// refused.
var gatePairs = [][2]string{{"exit", "S2.1"},
	{"exit", PlanForm}, {"exit", WorkForm}, {"exit", CheckForm}, {"exit", SaveForm}, {"exit", OnboardForm},
	{"critic", "critic_read"}}

// Family is the one reader of a gate id: the row with that id and every row whose id begins with it and a dot, at when.
func Family(rules []GateRule, gate, when string) (family []GateRule) {
	for _, rule := range rules {
		if rule.When == when && (rule.ID == gate || strings.HasPrefix(rule.ID, gate+".")) {
			family = append(family, rule)
		}
	}
	return family
}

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
		// a free form is one row; a story predicate is a family, one row or more
		free := slices.Contains(FreeForms, pair[1])
		if ids := byPair[pair]; len(ids) == 0 || len(ids) > 1 && free {
			count := "at least one"
			if free {
				count = "exactly one"
			}
			problems = append(problems, fmt.Errorf("need %s %s rule at %s, found %d %v", count, pair[1], pair[0], len(ids), ids))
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
	fields := append([]string{r.Owner, r.Class, r.Protects, r.Origin, r.OnUnknown, r.Predicate}, r.Over...)
	// a story gate prints debt and door; a free form words its own refusals
	if !slices.Contains(FreeForms, r.Predicate) {
		fields = append(fields, r.Debt, r.Door)
	}
	for _, f := range fields {
		if strings.TrimSpace(f) == "" || strings.ContainsAny(f, "\r\n") {
			fail("incomplete declaration: every field needs one nonblank line")
			break
		}
	}
	if len(r.Over) == 0 {
		fail("incomplete declaration: over is empty")
	}
	if !slices.Contains(gatePairs, [2]string{r.When, r.Predicate}) {
		fail(fmt.Sprintf("no code checks %q at %q", r.Predicate, r.When))
	}
	if (r.When == "critic") != (r.FixRounds != nil) || r.FixRounds != nil && *r.FixRounds < 0 {
		fail("fix_rounds is a number from 0 on a critic row, and on no other")
	}
	return out
}
