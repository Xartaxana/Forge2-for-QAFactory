// card: C3-3, A27

// Package exitcheck checks the two A27 predicates and local structural
// links on a validated record. It never writes, launches or grants permission.
package exitcheck

import (
	"regexp"

	pagescheck "factory/tools/pages_check"
)

// Result is the single AR-18 output. Empty lists are explicit, not null.
type Result struct {
	Story       string        `json:"story"`
	Stage       string        `json:"stage"`
	Group       string        `json:"group"`
	When        string        `json:"when"`
	Verdict     string        `json:"verdict"`
	Debts       []Debt        `json:"debts"`
	Unknowns    []Unknown     `json:"unknowns"`
	Diagnostics []Diagnostic  `json:"diagnostics"`
	Provisional []Provisional `json:"provisional"`
	unreadable  bool
}

type Debt struct {
	Rule   string   `json:"rule"`
	Row    string   `json:"row"`
	OwedBy string   `json:"owed_by"`
	Kind   string   `json:"kind"`
	What   string   `json:"what"`
	Doors  []string `json:"doors"`
}

// Diagnostic reports a local observation without adding a gate or changing the verdict.
type Diagnostic struct {
	Rule  string `json:"rule"`
	Row   string `json:"row"`
	Stage string `json:"stage"`
	What  string `json:"what"`
	Door  string `json:"door"`
}

type Unknown struct {
	Rule    string `json:"rule"`
	Why     string `json:"why"`
	Default string `json:"default"`
}

type Provisional struct {
	Row    string `json:"row"`
	Reason string `json:"reason"`
}

var label = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$`)

func result(story, stage string) Result {
	if !label.MatchString(story) {
		story = ""
	}
	if !label.MatchString(stage) {
		stage = ""
	}
	return Result{Story: story, Stage: stage, When: "exit", Verdict: "unknown",
		Debts: []Debt{}, Unknowns: []Unknown{}, Diagnostics: []Diagnostic{}, Provisional: []Provisional{}}
}

// Unreadable reports a guarded read failure without echoing paths or
// potentially private fields from the record or the underlying error.
func Unreadable(story, stage string) Result {
	r := result(story, stage)
	r.unreadable = true
	return r.unknown("record", "Cannot read the approved story record. Check the package and record before retrying.", "none")
}

func (r Result) ExitCode() int {
	switch {
	case r.unreadable:
		return 2
	case len(r.Debts) != 0:
		return 1
	case r.Verdict == "met" && len(r.Unknowns) == 0:
		return 0
	default:
		return 3
	}
}

func (r Result) unknown(rule, why, fallback string) Result {
	r.Unknowns = append(r.Unknowns, Unknown{rule, why, fallback})
	if len(r.Debts) == 0 {
		r.Verdict = "unknown"
	}
	return r
}

func (r *Result) refuse(rule pagescheck.GateRule, row string) {
	r.Verdict = "refused"
	r.Debts = append(r.Debts, Debt{Rule: rule.ID, Row: row, OwedBy: r.Stage, Kind: "refused",
		What: rule.Debt + " " + row, Doors: []string{rule.Door}})
}

func (r *Result) note(rule, row, stage, what, door string) {
	r.Diagnostics = append(r.Diagnostics, Diagnostic{Rule: rule, Row: row, Stage: stage, What: what, Door: door})
}
