// card: C3-3, A27

package exitcheck

import (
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
	if err != nil || !pagescheck.SupportedPilot(rules) {
		return nil, false
	}
	result := map[string]pagescheck.GateRule{}
	for _, rule := range rules {
		result[rule.ID] = rule
	}
	return result, true
}
