// card: C3-3, A27

// Package exitcheck judges a story's gate rows and local structural links on a
// validated record. It never writes, launches or grants permission.
package exitcheck

import pagescheck "factory/tools/pages_check"

// Result is the single AR-18 output. Empty lists are explicit, not null.
type Result struct {
	Story       string
	Stage       string
	Group       string
	When        string
	Verdict     string
	Debts       []Debt
	Unknowns    []Unknown
	Diagnostics []Diagnostic
	Provisional []Provisional
}

type Debt struct {
	Rule   string
	Row    string
	OwedBy string
	Kind   string
	What   string
	Doors  []string
}

// Diagnostic reports a local observation without adding a gate or changing the verdict.
type Diagnostic struct {
	Rule  string
	Row   string
	Stage string
	What  string
	Door  string
}

type Unknown struct {
	Rule    string
	Why     string
	Default string
}

type Provisional struct {
	Row    string
	Reason string
}

func result(story, stage, group string) Result {
	return Result{Story: story, Stage: stage, Group: group, When: "exit", Verdict: "unknown",
		Debts: []Debt{}, Unknowns: []Unknown{}, Diagnostics: []Diagnostic{}, Provisional: []Provisional{}}
}

func (r *Result) unknown(rule, why, fallback string) {
	r.Unknowns = append(r.Unknowns, Unknown{rule, why, fallback})
}

func (r *Result) refuse(rule pagescheck.GateRule, gap Gap) {
	r.Verdict = "refused"
	r.Debts = append(r.Debts, Debt{Rule: rule.ID, Row: gap.Row, OwedBy: r.Stage, Kind: "refused",
		What: rule.Debt + " " + gap.What, Doors: []string{rule.Door}})
}

func (r *Result) note(rule, row, stage, what, door string) {
	r.Diagnostics = append(r.Diagnostics, Diagnostic{Rule: rule, Row: row, Stage: stage, What: what, Door: door})
}
