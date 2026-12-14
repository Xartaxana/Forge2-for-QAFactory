// card: C3-5, A27

package docsbuild

import (
	"fmt"
	"strings"
)

// The same value supplies the serialized facts and their private reading aid.
type projection interface {
	draftLines() (title string, lines []string)
}

// A private reading aid, not a document for delivery. Only local numbers
// and fixed vocabulary enter the Markdown; never quote an actor's words,
// paths, statuses, empty-outcome text or links, even inside code spans.
func renderDraft(view projection, digest [32]byte) []byte {
	title, body := view.draftLines()
	lines := []string{
		"# " + title + " · Local draft", "",
		"Working notes only. No approval or delivery. Nothing here is independently verified.",
		fmt.Sprintf("Matching facts (SHA-256): %x", digest), "",
		"## Scope", "",
	}
	return []byte(strings.Join(append(lines, body...), "\n") + "\n")
}

func (f facts) draftLines() (string, []string) {
	labels := draftLabels(f.Sections)
	next := map[string]int{}
	for _, t := range f.Trace {
		check, _, _ := strings.Cut(t.Obligation, ".")
		labels[t.Obligation] = key(labels[check], next[check])
		next[check]++
	}
	lines := f.Sections.scope("Sources", "Requirements", "Checks", "Tests", "Results", "Runs", "Evidence", "Questions", "Assumptions")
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
	lines = append(lines, labels.fixtureLines(f)...)
	extra := []string{"- Planned for a person: " + labels.list(f.LeftToPerson, "none recorded")}
	if len(f.LateRequirements) > 0 {
		extra = append(extra, "- Added after the local plan checkpoint (not confirmed): "+labels.list(f.LateRequirements, "Unknown requirement"))
	}
	return "Test report", append(lines, labels.openWork(f.Unconfirmed, f.Gaps, extra...)...)
}

func (b brief) draftLines() (string, []string) {
	labels := draftLabels(b.Sections)
	title := "Understanding"
	scope := []string{"Sources", "Understanding", "Requirements", "Questions", "Assumptions", "Findings"}
	if b.Plan != nil {
		title = "Test plan"
		scope = []string{"Understanding", "Requirements", "Checks", "Questions", "Assumptions", "Findings", "Critic findings"}
	}
	lines := b.Sections.scope(scope...)
	lines = append(lines, "", "## Trace", "",
		"Numbers refer to positions in the matching facts, not permanent identifiers.", "")
	if b.Plan != nil {
		lines = append(lines, labels.planLines(*b.Plan)...)
	} else {
		lines = append(lines, labels.placementLines(*b.Placement)...)
	}
	lines = append(lines, labels.openWork(b.Unconfirmed, b.Gaps)...)
	if len(b.Notes) > 0 {
		lines = append(lines, "", "### Local questions", "", "Local answers do not confirm assumptions or approve a plan.", "")
		for i, note := range b.Notes {
			status := "pending"
			if note.Status == "answered locally" {
				status = "answered locally"
			}
			lines = append(lines, fmt.Sprintf("- Local question %d: %s", i+1, status))
		}
	}
	return title, lines
}

func (names labelsByID) placementLines(p placement) []string {
	if len(p.Checking)+len(p.Unplaced) == 0 {
		return []string{"No live requirements recorded. Scope is not established."}
	}
	lines := []string{"An unplaced requirement is not an exclusion.", "",
		"Requirement | Source | Placement", "--- | --- | ---"}
	for _, group := range []struct {
		ids   []string
		label string
	}{{p.Checking, "checking"}, {p.Unplaced, "unplaced"}} {
		for _, id := range group.ids {
			source := names.list([]string{p.Sources[id]}, "not linked")
			lines = append(lines, names[id]+" | "+source+" | "+group.label)
		}
	}
	return lines
}

func (names labelsByID) planLines(p plan) []string {
	if len(p.Checks) == 0 {
		return []string{"No live checks recorded. Coverage cannot be assessed."}
	}
	lines := []string{"The number after the dot identifies a planned outcome, not a test result.", "",
		"Requirement | Check | Planned outcomes", "--- | --- | ---"}
	for _, c := range p.Checks {
		for i, id := range c.Obligations {
			names[id] = key(names[c.Check], i)
		}
		lines = append(lines, strings.Join([]string{names.list([]string{c.Requirement}, "not linked"),
			names[c.Check], names.list(c.Obligations, "not recorded")}, " | "))
	}
	return lines
}

func (names labelsByID) openWork(unconfirmed, gaps []string, extra ...string) []string {
	lines := []string{"", "## Gaps and open work", "", "- Unconfirmed: " + names.list(unconfirmed, "none recorded")}
	lines = append(lines, extra...)
	for _, gap := range gaps {
		kind, id, _ := strings.Cut(gap, ": ")
		lines = append(lines, "- "+names.list([]string{id}, "Unknown reference")+": "+gapLabel(kind))
	}
	return lines
}

func (s sections) scope(names ...string) []string {
	var lines []string
	for _, name := range names {
		field := strings.ReplaceAll(strings.ToLower(name), " ", "_")
		lines = append(lines, "- "+name+": "+draftCount(s[field]))
	}
	return lines
}

func draftCount(s section) string {
	switch {
	case s.Count > 0:
		return fmt.Sprint(s.Count)
	case len(s.Empty) > 0:
		return "explicitly empty"
	case strings.HasPrefix(s.Status, "not built: "):
		return "not built"
	default:
		return "not recorded"
	}
}

type labelsByID map[string]string

func draftLabels(s sections) labelsByID {
	names := labelsByID{}
	for name, label := range map[string]string{
		"requirements": "Requirement", "checks": "Check", "tests": "Test", "results": "Result", "runs": "Run",
		"evidence": "Evidence", "links": "Link", "questions": "Question", "assumptions": "Assumption", "unknowns": "Unknown",
		"sources": "Source",
	} {
		for i, id := range s[name].IDs {
			names[id] = fmt.Sprintf("%s %d", label, i+1)
		}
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
	case "evidence missing", "test link not confirmed", "placement not established", "check without live requirement":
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
