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
var gatePairs = [][2]string{{"exit", "row_or_empty"}, {"exit", "knowledge_outcome"}, {"ci", "rows_walk"}}

// checkGateRows is the one semantic validator of the table. It errs toward
// refusal and returns every problem, each naming its rule. The floor is by
// predicate, so renamed IDs stay valid (g2-F7).
func checkGateRows(rules []GateRule) error {
	var problems []error
	seen := map[string]bool{}
	byPair := map[[2]string][]string{}
	for _, rule := range rules {
		fail := func(why string) { problems = append(problems, fmt.Errorf("rule %q: %s", rule.ID, why)) }
		if !gateID.MatchString(rule.ID) || seen[rule.ID] {
			fail("invalid or duplicate id")
		}
		seen[rule.ID] = true
		fields := append([]string{rule.Owner, rule.Class, rule.Protects, rule.Origin, rule.OnUnknown, rule.Predicate, rule.Debt, rule.Door}, rule.Over...)
		for _, f := range fields {
			if strings.TrimSpace(f) == "" || strings.ContainsAny(f, "\r\n") {
				fail("incomplete declaration: every field needs one nonblank line")
				break
			}
		}
		if len(rule.Over) == 0 {
			fail("incomplete declaration: over is empty")
		}
		if !slices.Contains(gatePhases, rule.When) {
			fail("invalid phase " + rule.When)
		}
		pair := [2]string{rule.When, rule.Predicate}
		if slices.Contains(gatePairs, pair) {
			byPair[pair] = append(byPair[pair], rule.ID)
		} else {
			fail(fmt.Sprintf("no code checks %q at %q", rule.Predicate, rule.When))
		}
		if rule.Implied && rule.When != "exit" {
			fail("implied rule must run at exit")
		}
	}
	for _, pair := range gatePairs {
		if ids := byPair[pair]; len(ids) != 1 {
			problems = append(problems, fmt.Errorf("need exactly one %s rule at %s, found %d %v", pair[1], pair[0], len(ids), ids))
		}
	}
	return errors.Join(problems...)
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
	if r.Predicate == "row_or_empty" {
		line += "; required leaves: " + strings.Join(required, ", ")
	}
	return line, nil
}
