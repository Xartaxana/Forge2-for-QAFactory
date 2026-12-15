// card: C3-3, A27

package exitcheck

import (
	pagescheck "factory/tools/pages_check"
	"factory/tools/record"
)

// Predicates the gate table must carry; the rules are found by them, never by ID.
const (
	rowOrEmpty       = "row_or_empty"
	knowledgeOutcome = "knowledge_outcome"
)

// Check takes a snapshot from record.Load. A free record has no stage exit.
// The knowledge list is bound where a launch issues it (piece 6), so X7 is
// always unknown here and an unknown never passes. This is ungrouped only.
func Check(root, stage string, snapshot record.Story) Result {
	r := result(snapshot.Story, stage)
	if r.Story == "" || snapshot.Schema != "record/1" {
		return Unreadable(snapshot.Story, stage)
	}
	leaves, knowledge, ok := loadRules(root)
	if !ok {
		return r.unknown("gate-rules", "Missing, invalid or unsupported local gate table. Restore the approved package.", "none")
	}
	// A new story has no entered stages. Its configured obligations still
	// exist: an unentered stage has missing leaves, not an unknown schema.
	required := snapshot.Required(stage)
	if len(required) == 0 || !snapshot.Routed() {
		return r.unknown("stages", "Cannot resolve the stage and its leaves in this story.", "none")
	}
	live := snapshot.Live("")
	r.checkLeaves(leaves, required, live, snapshot.EmptyAllowed)
	r.checkTrace(live, snapshot)
	return r.unknown(knowledge.ID, "No verified knowledge list for this stage. It is bound where a launch issues it, so this local check cannot establish it.", knowledge.OnUnknown)
}

func loadRules(root string) (leaves, knowledge pagescheck.GateRule, ok bool) {
	rules, err := pagescheck.ReadGateRules(root)
	if err != nil {
		return leaves, knowledge, false
	}
	leaves, okLeaves := pagescheck.RuleFor(rules, rowOrEmpty)
	knowledge, okKnowledge := pagescheck.RuleFor(rules, knowledgeOutcome)
	return leaves, knowledge, okLeaves && okKnowledge
}
