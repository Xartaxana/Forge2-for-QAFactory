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
	planned     map[string]bool
	obligations map[string]bool
	links       map[string]map[string]bool // test -> check IDs and exact obligation IDs
	results     map[string]int             // live results per obligation key
}

const repairRow = "Use factory record revise to correct the row or factory record stale to withdraw it."

func (r *Result) checkTrace(live []record.Item, snapshot record.Story) {
	x := traceIndex{
		rows: map[string]record.Item{}, planned: map[string]bool{}, obligations: map[string]bool{},
		links: map[string]map[string]bool{}, results: map[string]int{},
	}
	// The writer only admits backward references. Index a link after its
	// test and check, then check the reverse direction over the whole set.
	for _, row := range live {
		if row.Empty == "" && row.Group == r.Group {
			x.index(row)
		}
	}
	if snapshot.IsFinal(r.Stage) {
		r.priorResults(x, live)
	}
	for _, row := range live {
		if r.owns(row) && row.Empty == "" {
			if gap := x.gap(row); gap != "" {
				r.note("local-trace", row.ID, row.Stage, gap, repairRow)
			}
		}
	}
	r.coverage(live, x, snapshot)
}

func (x traceIndex) index(row record.Item) {
	x.rows[row.ID] = row
	switch row.Section {
	case "results":
		x.results[row.Text("obligation")]++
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

// The final stage may complete missing outcomes, not override earlier live
// results: it replays the results of the stages before it (the owns loop
// checks its own), so later rows never obstruct the earlier checkpoint.
func (r *Result) priorResults(x traceIndex, live []record.Item) {
	for _, row := range live {
		if row.Stage == r.Stage || row.Section != "results" || row.Empty != "" || row.Group != r.Group {
			continue
		}
		if gap := x.executionGap(row); gap != "" {
			r.note("local-trace", row.ID, row.Stage, gap, repairRow)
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
		return x.resultGap(row)
	}
	return ""
}

func (x traceIndex) resultGap(row record.Item) string {
	key := row.Text("obligation")
	check, _, _ := strings.Cut(key, ".")
	variant := x.rows[check].Text("variant")
	if !x.obligations[key] || row.Text("result") == "" || variant != "" && variant != row.Text("variant") {
		return "Name a live obligation, its variant and a result."
	}
	if x.results[key] > 1 {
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
		if snapshot.IsFinal(r.Stage) && row.Section == "checks" {
			r.requireResults(row, x.results)
		}
	}
}

// A stage whose required leaves include checks owes a check with obligations
// for every live requirement; the stage is read from the record, no name.
func (r *Result) requirePlan(row record.Item, x traceIndex, snapshot record.Story) {
	if !slices.Contains(snapshot.Required(r.Stage), "checks") || x.planned[row.ID] {
		return
	}
	r.note("local-plan", row.ID, r.Stage, "No live check with obligations for requirement.",
		"Use factory record add or factory record revise at "+r.Stage+" to supply a check with requirement and then.")
}

func (r *Result) requireResults(row record.Item, results map[string]int) {
	for i := range row.List("then") {
		key := record.ObligationID(row.ID, i)
		if results[key] == 0 {
			r.note("local-trace", key, r.Stage, "No live result for obligation.",
				"Use factory record add or factory record revise to supply the row with its result and, if it did not run, why.")
		}
	}
}
