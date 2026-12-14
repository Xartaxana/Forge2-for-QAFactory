// card: C3-5, C4-4, A27

package docsbuild

import "fmt"

func (labels labelsByID) fixtureLines(f facts) []string {
	if f.FixtureRun == nil {
		return nil
	}
	lines := []string{
		"", "## Bundled basket fixture", "",
		"Local synthetic observation only. This is not a test result on the project or independent verification.",
		"- Associated with " + labels.list([]string{f.FixtureRun.Obligation}, "an unlinked check") + ".",
	}
	// Only the checked receipt's fixed variants and outcomes have labels.
	variants := map[string]string{"clean": "Clean control", "seeded-minimum": "Seeded defect control"}
	outcomes := map[string]string{"passed": "passed", "failed": "failed"}
	for _, r := range f.FixtureRun.Results {
		lines = append(lines, fmt.Sprintf("- %s: %s (empty basket: %d; one item: %d).", variants[r.Variant], outcomes[r.Outcome], r.Empty, r.One))
	}
	return lines
}
