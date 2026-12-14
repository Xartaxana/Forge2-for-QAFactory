// card: C3-3, A27

package exitcheck

import (
	"slices"
	"strings"

	pagescheck "factory/tools/pages_check"
	"factory/tools/record"
)

// Check takes a snapshot from record.Load and, only from the trusted caller,
// the exact IDs given to this stage. nil means no verified launch binding;
// an explicitly empty list means no knowledge was given. No journal, draft
// or command-line list can stand in for the binding. This is ungrouped only.
func Check(root, stage string, snapshot record.Story, issued []string) Result {
	r := result(snapshot.Story, stage)
	if r.Story == "" || snapshot.Schema != "record/1" {
		return Unreadable(snapshot.Story, stage)
	}
	gates, ok := loadRules(root)
	if !ok {
		return r.unknown("gate-rules", "Missing, invalid or unsupported local gate table. Restore the approved package.", "none")
	}
	// A new story has no entered stages. Its configured obligations still
	// exist: an unentered stage has missing leaves, not an unknown schema.
	required := snapshot.Required(stage)
	if len(required) == 0 || !storyRoute(snapshot) {
		return r.unknown("stages", "Cannot resolve the stage and its leaves in this story.", "none")
	}
	live := snapshot.Live("")
	r.checkLeaves(gates["X1"], required, live, snapshot.EmptyAllowed)
	r.checkTrace(live, snapshot)
	knowledge := gates["X7"]
	if !validIssued(issued) {
		return r.unknown("X7", "No verified knowledge list for this stage. The applicable set is not established by this local check.", knowledge.OnUnknown)
	}
	r.checkKnowledge(knowledge, issued, live)
	if len(r.Debts) == 0 {
		r.Verdict = "met"
	}
	return r
}

func storyRoute(snapshot record.Story) bool {
	return snapshot.Route == "story" || snapshot.Route == "none" && snapshot.Follows == "story"
}

func loadRules(root string) (map[string]pagescheck.GateRule, bool) {
	rules, err := pagescheck.ReadGateRules(root)
	if err != nil || !supported(rules) {
		return nil, false
	}
	result := map[string]pagescheck.GateRule{}
	for _, rule := range rules {
		result[rule.ID] = rule
	}
	return result, true
}

// ReadGateRules checks unique IDs and one-line text. Restrict execution
// to the A27 contract, independently of any later rules a preview can show.
// W1 is resolved by rows walk at build time, never by a stage exit.
func supported(rules []pagescheck.GateRule) bool {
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

func knownRule(rule pagescheck.GateRule) bool {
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
