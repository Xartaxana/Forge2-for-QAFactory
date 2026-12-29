// card: L-698CWD

package rows

import (
	"regexp"
	"slices"
	"testing"

	"factory/tools/testpkg"
)

// Expected from: part C section 10, node C1's test line: every section a story row tells its step to write is in
// record-schema.yaml and lists that step. A row tells it by one of the forms below; a section it only reads is in none.
func TestStoryRowsWriteOnlyWhatTheirStepMay(t *testing.T) {
	items := testpkg.Ok(ReadAssignments("../.."))(t)
	schema := testpkg.Ok(ReadSchema("../.."))(t)
	told := regexp.MustCompile("(?:[Ww]rite(?: one)?|is (?:a|one)|in one|Say in) `([a-z_]+)`|`([a-z_]+)` row at once")
	for _, c := range []struct{ kind, stage, step string }{
		{"performer", "story_sources", "story_sources"}, {"performer", "story_plan", "story_plan"},
		{"performer", "story_plan_check", "story_plan_check"},
		{"performer", "story_test", "story_test"}, {"performer", "second_tester", "story_check"},
		{"performer", "critic", "story_check"}, {"performer", "story_report", "story_report"},
		{"part_check_return", "", "story_test"}, {"part_check_again", "", "story_check"}, {"part_answer_list", "story_test", "story_test"},
	} {
		row, ok := FindAssignment(items, c.kind, c.stage)
		found := told.FindAllStringSubmatch(row.Text, -1)
		if !ok || len(found) == 0 && c.stage != "story_report" { // the report step writes by the place, not by name
			t.Errorf("%s/%s: no row, or it names nothing to write", c.kind, c.stage)
		}
		for _, m := range found {
			name := m[1] + m[2]
			if section, known := schema.Sections[name]; known && !slices.Contains(section.Steps, c.step) {
				t.Errorf("%s/%s tells %s to write %s, which the schema gives to %q", c.kind, c.stage, c.step, name, section.Steps)
			}
		}
	}
}
