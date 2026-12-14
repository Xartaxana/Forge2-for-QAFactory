// card: C3-5, A27

package docsbuild

import (
	"fmt"
	"strings"
)

// A private reading aid, not a document for delivery. Only local numbers
// and fixed vocabulary enter the Markdown; never quote an actor's words,
// paths, statuses, empty-outcome text or links, even inside code spans.
func renderDraft(f facts, digest [32]byte) []byte {
	labels := draftLabels(f)
	lines := []string{
		"# Test report · Local draft", "",
		"Working notes only. No approval or delivery. Nothing here is independently verified.",
		fmt.Sprintf("Matching facts (SHA-256): %x", digest), "",
		"## Scope", "",
	}
	for _, name := range []string{"Sources", "Requirements", "Checks", "Tests", "Results", "Runs", "Evidence", "Questions", "Assumptions"} {
		lines = append(lines, "- "+name+": "+draftCount(f.Sections[strings.ToLower(name)]))
	}
	if f.Summary != nil {
		lines = append(lines, "", fmt.Sprintf("Planned check outcomes: %d. With matching records (unverified): %d reported clean, %d reported issues. Other outcomes: %d.",
			len(f.Trace), f.Summary.Clean, f.Summary.Issues, f.Summary.Unverified))
	}
	lines = append(lines, "", "## Reported defects", "",
		"- Bug entries (unverified): "+draftCount(f.Sections["bugs"]),
		"- Reported failures (unverified): "+labels.list(f.FailureClaims, "none recorded"),
		"", "Failure reports include claims without supporting records.",
		"", "## Trace (not proven)", "",
		"Numbers indicate positions within each section of this snapshot. The number after the dot identifies the expectation within a check.", "")
	lines = append(lines, labels.traceLines(f)...)
	lines = append(lines, "", "## Gaps and open work", "",
		"- Unconfirmed: "+labels.list(f.Unconfirmed, "none recorded"),
		"- Planned for a person: "+labels.list(f.LeftToPerson, "none recorded"))
	if len(f.LateRequirements) > 0 {
		lines = append(lines, "- Added after the local plan checkpoint (not confirmed): "+labels.list(f.LateRequirements, "Unknown requirement"))
	}
	for _, gap := range f.Gaps {
		kind, id, _ := strings.Cut(gap, ": ")
		lines = append(lines, "- "+labels.list([]string{id}, "Unknown reference")+": "+gapLabel(kind))
	}
	return []byte(strings.Join(lines, "\n") + "\n")
}

func draftCount(s section) string {
	switch {
	case s.Count > 0:
		return fmt.Sprint(s.Count)
	case len(s.Empty) > 0:
		return "explicitly empty"
	default:
		return "not recorded"
	}
}

type labelsByID map[string]string

func draftLabels(f facts) labelsByID {
	names := labelsByID{}
	for name, label := range map[string]string{
		"requirements": "Requirement", "checks": "Check", "tests": "Test", "results": "Result", "runs": "Run",
		"evidence": "Evidence", "links": "Link", "questions": "Question", "assumptions": "Assumption", "unknowns": "Unknown",
	} {
		for i, id := range f.Sections[name].IDs {
			names[id] = fmt.Sprintf("%s %d", label, i+1)
		}
	}
	next := map[string]int{}
	for _, t := range f.Trace {
		check, _, _ := strings.Cut(t.Obligation, ".")
		next[check]++
		names[t.Obligation] = fmt.Sprintf("%s.%d", names[check], next[check])
	}
	return names
}

func (names labelsByID) list(ids []string, absent string) string {
	if len(ids) == 0 {
		return absent
	}
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		label := names[id]
		if label == "" {
			label = absent
		}
		parts = append(parts, label)
	}
	return strings.Join(parts, ", ")
}

func (names labelsByID) traceLines(f facts) []string {
	if len(f.Trace) == 0 {
		return []string{"No check outcomes planned. Coverage cannot be assessed."}
	}
	lines := []string{"Requirement | Check | Tests | Results | Runs | Evidence | Assessment", "--- | --- | --- | --- | --- | --- | ---"}
	for _, t := range f.Trace {
		lines = append(lines, strings.Join([]string{
			names.list([]string{t.Requirement}, "not linked"), names[t.Obligation],
			names.list(t.Tests, "not linked"), names.list(t.Results, "not recorded"),
			names.list(t.Runs, "not linked"), names.list(t.Evidence, "not linked"), assessment(t),
		}, " | "))
	}
	return lines
}

func gapLabel(kind string) string {
	switch kind {
	case "no obligations for requirement", "no obligations recorded":
		return "no check outcomes planned"
	case "result without live obligation":
		return "result without a current check outcome"
	case "evidence missing", "test link not confirmed":
		return kind
	default:
		return "needs review"
	}
}

func assessment(t trace) string {
	switch t.Outcome {
	case reportedClean, reportedIssue:
		return t.Outcome + " (unverified)"
	}
	if strings.HasPrefix(t.Reason, "evidence missing: ") {
		return "evidence missing"
	}
	switch t.Reason {
	case "waiting", "blocked", "not_run", "unreachable", "deferred", "not_planned", "not_reached",
		"pending: judgment owed", "not recorded: result", "multiple live results; review needed",
		"requirement not recorded", "unconfirmed dependency", "requirement source unconfirmed",
		"run status does not support result", "execution variant not aligned", "evidence not recorded",
		"evidence is not live", "run and evidence not linked", "evidence variant not aligned":
		return strings.ReplaceAll(t.Reason, "_", " ")
	}
	return unverified
}
