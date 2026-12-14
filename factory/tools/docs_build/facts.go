// card: C3-5, A27

// Package docsbuild derives internal facts for the author. It never writes
// the author's report, asserts release readiness or delivers a document.
package docsbuild

import (
	"factory/tools/record"
	runfixture "factory/tools/run_fixture"
)

const (
	reportedClean = "reported clean"
	reportedIssue = "reported issue"
	unverified    = "could not verify"
)

// Only counts and fixed labels belong to this projection. No actor-provided
// text, row identifiers, project paths or monetary figures enter the summary.
type summary struct {
	Clean      int `json:"reported_clean"`
	Issues     int `json:"reported_issues"`
	Unverified int `json:"could_not_verify"`
}

type section struct {
	Status string   `json:"status"`
	Count  int      `json:"count"`
	IDs    []string `json:"rows,omitempty"`
	Empty  []string `json:"empty,omitempty"`
}

type trace struct {
	Requirement string   `json:"requirement,omitempty"`
	Obligation  string   `json:"obligation"`
	Tests       []string `json:"tests,omitempty"`
	Results     []string `json:"results,omitempty"`
	Runs        []string `json:"runs,omitempty"`
	Evidence    []string `json:"evidence,omitempty"`
	Outcome     string   `json:"outcome"`
	Reason      string   `json:"not_proven_because"`
}

// The index links back to the original live rows rather than copying their
// prose. A future trusted run writer is required to mark anything proven.
type facts struct {
	Schema           string                  `json:"schema"`
	Story            string                  `json:"story"`
	Seq              int                     `json:"record_seq"`
	Sections         sections                `json:"sections"`
	Summary          *summary                `json:"reported_outcomes"`
	DeliveryReady    string                  `json:"delivery_ready"`
	NotCritiqued     string                  `json:"not_critiqued"`
	Trace            []trace                 `json:"traceability"`
	NotProven        []string                `json:"not_proven"`
	LeftToPerson     []string                `json:"left_to_person"`
	Unconfirmed      []string                `json:"unconfirmed"`
	LateRequirements []string                `json:"local_late_requirements,omitempty"`
	FailureClaims    []string                `json:"reported_failures"`
	Gaps             []string                `json:"gaps"`
	FixtureRun       *runfixture.Observation `json:"local_fixture_run,omitempty"`
}

func summarize(items []record.Item, files map[string]bool, names []string, late ...record.Item) facts {
	f := facts{Schema: "test-report-facts/1", Sections: blankSections(names),
		DeliveryReady: "not assessed: no independent execution or review", NotCritiqued: "whole story",
		Trace: []trace{}, NotProven: []string{}, LeftToPerson: []string{}, Unconfirmed: []string{}, Gaps: []string{}, FailureClaims: []string{}}
	for _, row := range items {
		if row.Section == "factory_findings" {
			continue
		}
		f.Sections.include(row)
	}
	for _, row := range late {
		f.LateRequirements = append(f.LateRequirements, row.ID)
	}
	idx := indexRows(items, files, late...)
	f.Gaps = append(f.Gaps, idx.indexTests(items)...)
	for _, row := range items {
		if row.Empty == "" {
			f.account(row, idx)
		}
	}
	return f
}

type sections map[string]section

func blankSections(names []string) sections {
	s := sections{}
	for _, name := range names {
		if name != "factory_findings" {
			s[name] = section{Status: "not recorded: " + name}
		}
	}
	return s
}

func (s sections) include(row record.Item) {
	v := s[row.Section]
	if row.Empty != "" {
		v.Empty = append(v.Empty, row.Empty)
		if v.Count == 0 {
			v.Status = "explicitly empty"
		}
	} else {
		v.Status = "recorded"
		v.Count++
		v.IDs = append(v.IDs, row.ID)
	}
	s[row.Section] = v
}

func (f *facts) account(row record.Item, idx index) {
	switch row.Section {
	case "requirements":
		if !idx.has(row.Text("source"), "sources") || idx.unconfirmed[row.ID] {
			f.Unconfirmed = append(f.Unconfirmed, row.ID)
		}
		if !idx.planned[row.ID] {
			f.Gaps = append(f.Gaps, "no obligations for requirement: "+row.ID)
		}
	case "results":
		if outcome, _ := claim(row.Text("status")); outcome == reportedIssue {
			f.FailureClaims = append(f.FailureClaims, row.ID)
		}
		if !idx.obligations[row.Text("obligation")] {
			f.Gaps = append(f.Gaps, "result without live obligation: "+row.ID)
		}
	case "questions", "assumptions", "unknowns":
		f.Unconfirmed = append(f.Unconfirmed, row.ID)
	case "evidence":
		if !idx.files[row.ID] {
			f.Gaps = append(f.Gaps, "evidence missing: "+row.ID)
		}
	case "checks":
		f.checkObligations(row, idx)
	}
}

func (f *facts) checkObligations(row record.Item, idx index) {
	then := row.List("then")
	if len(then) == 0 {
		f.Gaps = append(f.Gaps, "no obligations recorded: "+row.ID)
	}
	for i := range then {
		f.addTrace(row, idx, key(row.ID, i))
	}
}

func (f *facts) addTrace(check record.Item, idx index, obligation string) {
	t := idx.describe(check, obligation)
	if f.Summary == nil {
		f.Summary = &summary{}
	}
	switch t.Outcome {
	case reportedClean:
		f.Summary.Clean++
	case reportedIssue:
		f.Summary.Issues++
	default:
		f.Summary.Unverified++
	}
	if check.Text("mode") == "person" && !idx.pending(obligation) {
		f.LeftToPerson = append(f.LeftToPerson, obligation)
	}
	f.NotProven = append(f.NotProven, obligation)
	f.Trace = append(f.Trace, t)
}
