// card: C3-3, A27

package exitcheck

import (
	pagescheck "factory/tools/pages_check"
	"factory/tools/record"
)

// Check takes a snapshot from record.Load; every record is routed.
// The knowledge list is bound where a launch issues it (piece 6), so X7 is
// always unknown here and an unknown never passes. This is ungrouped only.
func Check(root, stage string, snapshot record.Story) Result {
	r := result(snapshot.Request, stage)
	if r.Story == "" || snapshot.Schema != "record/2" {
		return Unreadable(snapshot.Request, stage)
	}
	leaves, knowledge, ok := loadRules(root)
	if !ok {
		return r.unknown("gate-rules", "Missing, invalid or unsupported local gate table. Restore the approved package.", "none")
	}
	// A new story has no entered stages. Its configured obligations still
	// exist: an unentered stage has missing leaves, not an unknown schema.
	required := snapshot.Required(stage)
	if len(required) == 0 {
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
	leaves, okLeaves := pagescheck.RuleFor(rules, pagescheck.RowOrEmpty)
	knowledge, okKnowledge := pagescheck.RuleFor(rules, pagescheck.KnowledgeOutcome)
	return leaves, knowledge, okLeaves && okKnowledge
}
