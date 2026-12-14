// card: A3, C3-1, C4-1

package record

// IsLocalLateRequirement uses the finding stage, not operator wording,
// stage timestamps, or an approval. A local checkpoint is never consent.
func (d Story) IsLocalLateRequirement(row Item) bool {
	return d.LocalCheckpoints != nil && row.Section == "requirements" && row.Empty == "" &&
		(row.Stage == "tests" || row.Stage == "reds" || row.Stage == "report")
}

// LocalLateRequirements is the unconfirmed set for the operator and facts.
// Derive it anew after every revision, withdrawal or checkpoint replay.
func (d Story) LocalLateRequirements() []Item {
	var late []Item
	for _, row := range d.Live("requirements") {
		if d.IsLocalLateRequirement(row) {
			late = append(late, row)
		}
	}
	return late
}

func (d Story) needsLatePlan(row Item) bool {
	return d.IsLocalLateRequirement(row) && row.Stage != "report"
}

// DeferLocalPlan only affects the initial finding batch. The next check
// requires its plan work. A report-only discovery stays a reported gap.
func (d Story) DeferLocalPlan(row Item) bool {
	return d.IsLocalLateRequirement(row) && (row.Stage == "report" || d.repairFrom > 0 && row.Seq >= d.repairFrom)
}
