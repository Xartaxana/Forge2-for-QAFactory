// card: C3-5, A27

package docsbuild

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"factory/tools/record"
)

type index struct {
	byID        map[string]record.Item
	results     map[string][]record.Item
	tests       map[string][]string
	files       map[string]bool
	planned     map[string]bool
	obligations map[string]bool
	unconfirmed map[string]bool
}

func indexRows(items []record.Item, files map[string]bool) index {
	x := index{byID: map[string]record.Item{}, results: map[string][]record.Item{}, tests: map[string][]string{}, files: files,
		planned: map[string]bool{}, obligations: map[string]bool{}, unconfirmed: map[string]bool{}}
	for _, row := range items {
		if row.Empty != "" || row.Section == "factory_findings" {
			continue
		}
		x.byID[row.ID] = row
		x.dependencies(row)
		switch row.Section {
		case "checks":
			for i := range row.List("then") {
				x.planned[row.Text("requirement")] = true
				x.obligations[key(row.ID, i)] = true
			}
		case "results":
			key := row.Text("obligation")
			x.results[key] = append(x.results[key], row)
		}
	}
	return x
}

// A syntactically valid reference can still contradict its obligation or
// point to a superseded test. Do not silently credit either to this check.
func (x index) indexTests(items []record.Item) []string {
	var gaps []string
	seen := map[[2]string]bool{}
	for _, row := range items {
		if row.Section != "links" || row.Empty != "" {
			continue
		}
		obligation, test := row.Text("obligation"), row.Text("test")
		if !x.connected(obligation, test, row.Text("check")) {
			gaps = append(gaps, "test link not confirmed: "+row.ID)
			continue
		}
		pair := [2]string{obligation, test}
		if !seen[pair] {
			x.tests[obligation] = append(x.tests[obligation], test)
			seen[pair] = true
		}
	}
	return gaps
}

func (x index) connected(obligation, test, check string) bool {
	id, _, _ := strings.Cut(obligation, ".")
	if !x.obligations[obligation] || !x.has(test, "tests") || check != "" && id != check {
		return false
	}
	if req := x.byID[test].Text("requirement"); req != "" && x.byID[id].Text("requirement") != req {
		return false
	}
	refs := x.byID[test].List("checks")
	return len(refs) == 0 || slices.Contains(refs, id)
}

func key(id string, i int) string { return id + "." + strconv.Itoa(i+1) }

// From points to earlier live rows. An unconfirmed premise travels through
// the chain and the expectation changes readiness for its entire requirement.
func (x index) dependencies(row record.Item) {
	switch row.Section {
	case "questions", "assumptions", "unknowns":
		x.unconfirmed[row.ID] = true
	case "requirements":
		x.unconfirmed[row.ID] = x.unconfirmed[row.Text("source")]
	}
	for _, ref := range row.From {
		if x.unconfirmed[ref] {
			x.unconfirmed[row.ID] = true
		}
	}
	if row.Section == "expectations" && x.unconfirmed[row.ID] && row.Text("requirement") != "" {
		x.unconfirmed[row.Text("requirement")] = true
	}
}

func (x index) has(id, section string) bool { return x.byID[id].Section == section }

func (x index) pending(id string) bool {
	return slices.ContainsFunc(x.results[id], func(r record.Item) bool { return r.Text("status") == "pending" })
}

func (x index) describe(check record.Item, obligation string) trace {
	t := trace{Obligation: obligation, Tests: x.tests[obligation], Outcome: unverified}
	if id := check.Text("requirement"); x.has(id, "requirements") {
		t.Requirement = id
	}
	results := x.results[obligation]
	for _, r := range results {
		t.Results = append(t.Results, r.ID)
		if id := r.Text("run"); x.has(id, "runs") {
			t.Runs = append(t.Runs, id)
		}
		for _, id := range r.List("evidence") {
			if x.has(id, "evidence") {
				t.Evidence = append(t.Evidence, id)
			}
		}
	}
	switch {
	case x.pending(obligation):
		t.Reason = "pending: judgment owed"
	case len(results) == 0:
		t.Reason = "not recorded: result"
	case len(results) > 1:
		t.Reason = "multiple live results; review needed"
	case t.Requirement == "":
		t.Reason = "requirement not recorded"
	case x.unconfirmed[t.Requirement] || x.unconfirmed[check.ID] || x.unconfirmed[results[0].ID]:
		t.Reason = "unconfirmed dependency"
	default:
		t.Outcome, t.Reason = x.assess(results[0], check)
	}
	return t
}

func claim(status string) (string, string) {
	switch status {
	case "passed", "green":
		return reportedClean, ""
	case "bug", "failed", "red":
		return reportedIssue, ""
	case "waiting", "blocked", "not_run", "unreachable", "deferred", "not_planned", "not_reached":
		return unverified, status
	default:
		return unverified, "result not recognized"
	}
}

func (x index) assess(result, check record.Item) (string, string) {
	outcome, reason := claim(result.Text("status"))
	if reason != "" {
		return outcome, reason
	}
	if !x.has(x.byID[check.Text("requirement")].Text("source"), "sources") {
		return unverified, "requirement source unconfirmed"
	}
	if reason := x.witnessGap(result); reason != "" {
		return unverified, reason
	}
	run := x.byID[result.Text("run")]
	if signal, _ := claim(run.Text("status")); signal != outcome {
		return unverified, "run status does not support result"
	}
	if run.Text("variant") != result.Text("variant") || check.Text("variant") != result.Text("variant") {
		return unverified, "execution variant not aligned"
	}
	return outcome, "performer claim only; not independently verified"
}

func (x index) witnessGap(result record.Item) string {
	ids := result.List("evidence")
	if len(ids) == 0 {
		return "evidence not recorded"
	}
	run := result.Text("run")
	for _, id := range ids {
		if !x.has(id, "evidence") {
			return "evidence is not live"
		}
		if !x.files[id] {
			return fmt.Sprintf("evidence missing: %s", id)
		}
		if !x.has(run, "runs") || x.byID[id].Text("run") != run {
			return "run and evidence not linked"
		}
		if x.byID[id].Text("variant") != result.Text("variant") {
			return "evidence variant not aligned"
		}
	}
	return ""
}
