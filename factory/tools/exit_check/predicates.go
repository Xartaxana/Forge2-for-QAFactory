// card: C3-3, A27

package exitcheck

import (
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
