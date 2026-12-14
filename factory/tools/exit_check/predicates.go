// card: C3-3, A27

package exitcheck

import (
	"slices"
	"strings"

	pagescheck "factory/tools/pages_check"
	"factory/tools/record"
)

func (r Result) owns(row record.Item) bool {
	return row.Stage == r.Stage && row.Group == r.Group
}

// Only the schema can declare an empty outcome. An absent section, a
// conflicting empty marker, and another stage's evidence are not witnesses.
func (r *Result) checkLeaves(rule pagescheck.GateRule, required []string, live []record.Item, allowed func(string, string) bool) {
	counts := map[string]int{}
	empty := map[string]bool{}
	for _, row := range live {
		if !r.owns(row) {
			continue
		}
		if row.Empty != "" {
			if allowed(row.Section, row.Empty) && len(row.Fields) == 0 {
				empty[row.Section] = true
			}
		} else if len(row.Fields) > 0 {
			counts[row.Section]++
		}
	}
	for _, section := range required {
		if (counts[section] > 0) == empty[section] {
			r.refuse(rule, section)
		}
	}
}

func validIssued(issued []string) bool {
	if issued == nil {
		return false
	}
	seen := map[string]bool{}
	for _, id := range issued {
		if !label.MatchString(id) || seen[id] {
			return false
		}
		seen[id] = true
	}
	return true
}

func (r *Result) checkKnowledge(rule pagescheck.GateRule, issued []string, live []record.Item) {
	questions := map[string]bool{}
	var outcomes []record.Item
	for _, row := range live {
		if !r.owns(row) || row.Empty != "" {
			continue
		}
		switch row.Section {
		case "questions":
			questions[row.ID] = true
		case "findings":
			if strings.HasPrefix(row.Text("about"), "knowledge:") {
				outcomes = append(outcomes, row)
			}
		}
	}
	r.checkOutcomes(rule, issued, outcomes, questions)
}

func (r *Result) checkOutcomes(rule pagescheck.GateRule, issued []string, outcomes []record.Item, questions map[string]bool) {
	owed := map[string]bool{}
	for _, id := range issued {
		owed["knowledge:"+id] = true
	}
	for _, row := range outcomes {
		about := row.Text("about")
		if !owed[about] || !Explained(row.Text("outcome"), row.Text("why"), row.List("attempts"), questions[row.Text("question")]) {
			r.refuse(rule, row.ID)
		}
		delete(owed, about)
	}
	for _, id := range issued {
		if owed["knowledge:"+id] {
			r.refuse(rule, "knowledge:"+id)
		}
	}
}

// Explained checks the outcome against the evidence the caller can verify.
// Only a matching live question in the same scope can establish asked.
func Explained(outcome, why string, attempts []string, linkedQuestion bool) bool {
	switch outcome {
	case "done":
		return true
	case "not_applicable":
		return strings.TrimSpace(why) != ""
	case "unavailable":

		return len(attempts) != 0 && !slices.ContainsFunc(attempts, func(s string) bool { return strings.TrimSpace(s) == "" })
	case "asked":
		return linkedQuestion
	}
	return false
}
