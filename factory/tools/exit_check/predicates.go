// card: C3-3, A27

package exitcheck

import "factory/tools/record"

func (r Result) owns(row record.Item) bool {
	return row.Stage == r.Stage && row.Group == r.Group
}

// Only the schema can declare an empty outcome. An absent section, a
// conflicting empty marker, and another stage's or group's rows are not witnesses.
func leavesFilled(in Input) (debts []Gap, unknown string, provisional []Provisional) {
	counts := map[string]int{}
	empty := map[string]bool{}
	for _, row := range in.Rows {
		if row.Stage != in.Stage || row.Group != in.Group {
			continue
		}
		if row.Empty != "" {
			if in.Story.EmptyAllowed(row.Section, row.Empty) && len(row.Fields) == 0 {
				empty[row.Section] = true
			}
		} else if len(row.Fields) > 0 {
			counts[row.Section]++
		}
	}
	for _, section := range in.Story.Required(in.Stage) {
		if (counts[section] > 0) == empty[section] {
			debts = append(debts, Gap{section, section})
		}
	}
	return debts, "", nil
}
