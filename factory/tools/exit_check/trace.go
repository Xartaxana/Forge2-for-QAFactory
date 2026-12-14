// card: C3-3, A27

package exitcheck

import (
	"slices"
	"strings"

	"factory/tools/record"
)

// Local consistency only: no judgment about a reason, execution, proof,
// approval or delivery. A historical reference accepted by record.Load
// need not still point to a live row after a revision outside its From chain.
type traceIndex struct {
	rows        map[string]record.Item
	expected    map[string]bool
	planned     map[string]bool
	obligations map[string]bool
	links       map[string]map[string]bool // test -> check IDs and exact obligation IDs
	results     map[string]bool
}

const repairRow = "Correct the rejected batch and retry factory story local advance, or use factory record revise or factory record stale on an existing row and replay."

func (r *Result) checkTrace(live []record.Item, snapshot record.Story) {
	x := traceIndex{
		rows: map[string]record.Item{}, expected: map[string]bool{},
		planned: map[string]bool{}, obligations: map[string]bool{},
		links: map[string]map[string]bool{}, results: map[string]bool{},
	}
	// The writer only admits backward references. Index a link after its
	// test and check, then check the reverse direction over the whole set.
	for _, row := range live {
		if row.Empty == "" && row.Group == r.Group {
			x.index(row)
		}
	}
	if r.Stage == "report" {
		r.priorResults(x, live)
	}
	for _, row := range live {
		if r.owns(row) && row.Empty == "" {
			if gap := x.gap(row); gap != "" {
				r.debt("local-trace", row.ID, row.Stage, gap, repairRow)
			}
		}
	}
	r.coverage(live, x, snapshot)
}

func (x traceIndex) index(row record.Item) {
	x.rows[row.ID] = row
	switch row.Section {
	case "expectations":
		x.expected[row.Text("requirement")] = row.Text("kind") != ""
	case "checks":
		req := row.Text("requirement")
		if x.rows[req].Section != "requirements" {
			return
		}
		for i := range row.List("then") {
			x.planned[req] = true
			x.obligations[record.ObligationID(row.ID, i)] = true
		}
	case "links":
		if x.connected(row) {
			test, obligation := row.Text("test"), row.Text("obligation")
			check, _, _ := strings.Cut(obligation, ".")
			if x.links[test] == nil {
				x.links[test] = map[string]bool{}
			}
			x.links[test][check], x.links[test][obligation] = true, true
		}
	}
}

// A report may complete missing outcomes, not override earlier live
// results. Later rows never obstruct replay of the tests checkpoint.
func (r *Result) priorResults(x traceIndex, live []record.Item) {
	for _, row := range live {
		if row.Stage != "tests" || row.Section != "results" || row.Empty != "" || row.Group != r.Group {
			continue
		}
		if gap := x.executionGap(row); gap != "" {
			r.debt("local-trace", row.ID, row.Stage, gap, repairRow)
		}
	}
}

func (x traceIndex) missing(ids []string) bool {
	return slices.ContainsFunc(ids, func(id string) bool { return x.rows[id].ID == "" })
}

func (x traceIndex) connected(row record.Item) bool {
	return row.LinkedTest(x.rows, x.obligations) && !x.missing(row.List("evidence"))
}

func (x traceIndex) gap(row record.Item) string {
	switch row.Section {
	case "requirements":
		if id := row.Text("source"); id != "" && x.rows[id].Section != "sources" {
			return "Reference a live source."
		}
	case "understanding":
		if x.missing(row.List("checking")) {
			return "Use live requirements in checking."
		}
	case "checks":
		if x.rows[row.Text("requirement")].Section != "requirements" || len(row.List("then")) == 0 {
			return "Name a live requirement and at least one then item."
		}
	case "reds":
		if id := row.Text("bug"); id != "" && x.rows[id].Section != "bugs" {
			return "Reference a live bug."
		}
	case "bugs":
		if x.missing(row.List("linked")) || x.missing(row.List("evidence")) {
			return "Reference only live bugs and evidence."
		}
	default:
		return x.executionGap(row)
	}
	return ""
}

func (x traceIndex) executionGap(row record.Item) string {
	switch row.Section {
	case "cases":
		if ids := row.List("checks"); len(ids) == 0 || x.missing(ids) {
			return "Link the case to live checks."
		}
	case "tests":
		links := x.links[row.ID]
		if len(links) == 0 || slices.ContainsFunc(row.List("checks"), func(id string) bool { return !links[id] }) {
			return "Link the test to a live obligation for each named check."
		}
	case "links":
		if !x.connected(row) {
			return "Align the obligation with its live test, check, requirement and any evidence."
		}
	case "results":
		if gap := x.resultGap(row); gap != "" {
			return gap
		}
		x.results[row.Text("obligation")] = true
	}
	return ""
}

func (x traceIndex) resultGap(row record.Item) string {
	key := row.Text("obligation")
	check, _, _ := strings.Cut(key, ".")
	variant := x.rows[check].Text("variant")
	if !x.obligations[key] || row.Text("status") == "" || variant != "" && variant != row.Text("variant") {
		return "Name a live obligation, its variant and a status."
	}
	if x.results[key] {
		return "Keep one live result for this obligation."
	}
	if run := row.Text("run"); run != "" && x.rows[run].Section != "runs" || x.missing(row.List("evidence")) {
		return "Reference only live runs and evidence."
	}
	for _, id := range row.From {
		if x.rows[id].Section == "tests" && !x.links[id][key] {
			return "Link the cited test to this exact obligation."
		}
	}
	return ""
}

// No exclusion can be inferred from free-form placement text. The report
// can name a blocked or unverified outcome without claiming a run happened.
func (r *Result) coverage(live []record.Item, x traceIndex, snapshot record.Story) {
	for _, row := range live {
		if row.Empty != "" || row.Group != r.Group {
			continue
		}
		if row.Section == "requirements" {
			r.requirePlan(row, x, snapshot)
		}
		if r.Stage == "report" && row.Section == "checks" {
			r.requireResults(row, x.results)
		}
	}
}

func (r *Result) requirePlan(row record.Item, x traceIndex, snapshot record.Story) {
	late := snapshot.IsLocalLateRequirement(row)
	if late && (r.Stage == "report" || r.owns(row)) {
		why := "unconfirmed: a local checkpoint is not approval"
		if row.Stage == "report" && !x.planned[row.ID] {
			why += "; not proven: no check for a requirement discovered at report"
		}
		r.Provisional = append(r.Provisional, Provisional{Row: row.ID, Reason: why})
	}
	if r.Stage != "plan" || snapshot.DeferLocalPlan(row) {
		return
	}
	if late && !x.expected[row.ID] {
		r.debt("local-plan", row.ID, "plan", "No live expectation with a kind for late requirement.",
			"Supply an expectation with requirement and kind to factory story local advance at plan, or use factory record revise.")
	}
	if !x.planned[row.ID] {
		r.debt("local-plan", row.ID, "plan", "No live check with obligations for requirement.",
			"Supply its check with requirement and then to factory story local advance at plan, or use factory record add or factory record revise.")
	}
}

func (r *Result) requireResults(row record.Item, results map[string]bool) {
	for i := range row.List("then") {
		key := record.ObligationID(row.ID, i)
		if !results[key] {
			r.debt("local-trace", key, "report", "No live result for obligation.",
				"Supply a result with its status and any blocker to factory story local advance, or use factory record add or factory record revise.")
		}
	}
}
