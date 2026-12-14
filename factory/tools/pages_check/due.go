// card: C2-1, A21, A27

package pagescheck

import (
	"errors"
	"fmt"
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
	info, err := r.Lstat(gateFile)
	if err != nil {
		return nil, fmt.Errorf("gate-rules.yaml (C3-3): %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("gate-rules.yaml (C3-3): expected a regular file")
	}
	data, err := r.ReadFile(gateFile)
	if err != nil {
		return nil, errors.New("gate-rules.yaml (C3-3): cannot read table")
	}
	var table struct {
		Schema string     `json:"schema"`
		Rows   []GateRule `json:"rows"`
	}
	if err := local.DecodeJSON(data, &table); err != nil {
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

func checkGateRows(rules []GateRule) error {
	seen := map[string]bool{}
	for _, rule := range rules {
		if !gateID.MatchString(rule.ID) || seen[rule.ID] {
			return fmt.Errorf("invalid or duplicate rule %q", rule.ID)
		}
		seen[rule.ID] = true
		if Implied(rule.ID) && rule.When != "exit" {
			return fmt.Errorf("implied rule %s must run at exit", rule.ID)
		}
		switch rule.When {
		case "exit", "after_critic", "critic", "stop", "ci":
		default:
			return fmt.Errorf("invalid phase for %s", rule.ID)
		}
		for _, field := range []string{rule.Predicate, rule.Debt, rule.Door} {
			if strings.TrimSpace(field) == "" || strings.ContainsAny(field, "\r\n") {
				return fmt.Errorf("expected one-line checks, debt and door for %s", rule.ID)
			}
		}
	}
	return nil
}

// Implied rules are due at every stage without being listed in stage.exit.
func Implied(id string) bool {
	return len(id) == 2 && id[0] == 'X' && id[1] >= '1' && id[1] <= '7'
}

const dueHead = "A rule marked after the critic reads is checked once the critic has read, against what your return left in place: have in place what its doors name; a door naming factory critic is not your move. In mode: live every rule below except D1 also passes by the person's word: factory ask ask --form critical --cause <id> --tried ... naming the rule, its rows in the question's holds (factory_refusal when you judge the debt wrong)"

// DueLines derives the stage's checks from the current table and stage row.
// The caller passes nil only when the table is not built. Pages never change.
func DueLines(rules []GateRule, exit, required []string) ([]string, error) {
	if rules == nil && len(exit) == 0 {
		return []string{"gate rows: none yet"}, nil
	}
	lines, err := DueRuleLines(rules, exit, required)
	if err != nil {
		return nil, err
	}
	return append([]string{dueHead}, lines...), nil
}

// DueRuleLines renders checks from a built table without the live approval
// instructions. A local operator cannot authorize a gate by answering a note.
func DueRuleLines(rules []GateRule, exit, required []string) ([]string, error) {
	byID := make(map[string]GateRule, len(rules))
	due := append([]string(nil), exit...)
	for _, rule := range rules {
		byID[rule.ID] = rule
		if Implied(rule.ID) {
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
	when := r.When
	switch when {
	case "exit":
	case "after_critic":
		when = "after the critic reads"
	default:
		return "", fmt.Errorf("gate-rules.yaml (C3-3): %s is not an exit rule", r.ID)
	}
	line := fmt.Sprintf("%s (%s; %s): %s -- doors: %s", r.ID, when, r.Predicate, r.Debt, r.Door)
	if r.ID == "X1" {
		line += "; required leaves: " + strings.Join(required, ", ")
	}
	return line, nil
}

// ReadGateRules checks unique IDs and one-line text. Restrict execution
// to the A27 contract, independently of any later rules a preview can show.
// W1 is resolved by rows walk at build time, never by a stage exit.
func SupportedPilot(rules []GateRule) bool {
	if len(rules) != 3 {
		return false
	}
	for _, rule := range rules {
		if rule.Owner != "data" || strings.TrimSpace(rule.Protects) == "" || strings.TrimSpace(rule.Origin) == "" || !knownRule(rule) {
			return false
		}
	}
	return true
}

func knownRule(rule GateRule) bool {
	expected, ok := map[string]struct {
		when, predicate, class, fallback string
		over                             []string
	}{
		"X1": {"exit", "row_or_empty", "presence", "ask", []string{"leaves"}},
		"X7": {"exit", "knowledge_outcome", "presence", "default: knowledge applicable at exit", []string{"findings"}},
		"W1": {"ci", "rows_walk", "xref", "ask", []string{"stages", "record_schema"}},
	}[rule.ID]
	return ok && rule.When == expected.when && rule.Predicate == expected.predicate &&
		rule.Class == expected.class && rule.OnUnknown == expected.fallback && slices.Equal(rule.Over, expected.over)
}
