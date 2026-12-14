// card: A8
// Package grounding compares supplied change references to a single local
// record/1 snapshot. It neither discovers a diff nor writes a plan.
package grounding

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"factory/tools/local"
	"factory/tools/record"
)

type link struct {
	IDs         []string `json:"ids"`
	Requirement string   `json:"requirement,omitempty"`
	Checks      checkIDs `json:"checks,omitempty"`
	OutOfScope  string   `json:"out_of_scope,omitempty"`
}

// Only an omitted checks field permits inference. A supplied null must
// not silently become the one check that happens to be live today.
type checkIDs []string

func (ids *checkIDs) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return errors.New("omit checks or supply a list")
	}
	return json.Unmarshal(data, (*[]string)(ids))
}

// Result describes the proposed mapping only. A complete list of references
// is not evidence that the author supplied every change or ran a check.
type Result struct {
	Scope      string   `json:"scope"`
	Gate       string   `json:"gate"`
	Mechanical string   `json:"mechanical"`
	Story      string   `json:"story,omitempty"`
	Base       string   `json:"base,omitempty"`
	Source     string   `json:"source,omitempty"`
	Hunks      []hunk   `json:"hunks"`
	Links      []link   `json:"links"`
	Findings   []string `json:"findings"`
}

func (r Result) ExitCode() int {
	if r.Mechanical == "debt" {
		return 1
	}
	return 2
}

func Preview(s local.Store, story string, in io.Reader) (Result, error) {
	r := Result{
		Scope: "Local preview of untrusted data. Change completeness, relevance, check conditions and execution are unverified.",
		Gate:  "unknown", Mechanical: "unknown", Hunks: []hunk{}, Links: []link{}, Findings: []string{},
	}
	if local.InLaunch() || in == nil || s.Redact == nil {
		return r, errors.New("supply sanitized input in an approved operator session")
	}
	p, err := readPacket(s, in)
	if err != nil {
		r.Findings = append(r.Findings, err.Error())
		return r, nil
	}
	d, err := record.Load(s, story)
	if err != nil {
		r.Findings = append(r.Findings, "cannot read the local story; check it with factory record load")
		return r, nil
	}
	if !d.Knows("requirements") || !d.Knows("checks") {
		r.Findings = append(r.Findings, "plan sections not built; inspect the approved story schema")
		return r, nil
	}
	hunks, err := enumerate(s, p.Hunks)
	if err != nil {
		r.Findings = append(r.Findings, err.Error())
		return r, nil
	}
	r.Story, r.Base, r.Source, r.Hunks = d.Story, p.Base, p.Source, hunks
	r.compare(indexPlan(d), p.Links)
	return r, nil
}

type plan struct {
	requirements map[string][]string
	checks       map[string]string
}

func indexPlan(d record.Story) plan {
	p := plan{map[string][]string{}, map[string]string{}}
	// The writer permits only backward references. Live excludes stale
	// and superseded rows, but includes controlled empty outcomes.
	for _, row := range d.Live("") {
		if row.Empty != "" {
			continue
		}
		switch row.Section {
		case "requirements":
			p.requirements[row.ID] = nil
		case "checks":
			req := row.Text("requirement")
			if ids, ok := p.requirements[req]; ok && len(row.List("then")) != 0 {
				p.requirements[req] = append(ids, row.ID)
				p.checks[row.ID] = req
			}
		}
	}
	return p
}

func (p plan) resolve(l *link) string {
	if len(l.IDs) == 0 {
		return "copy one or more exact hunk or file IDs from the preview"
	}
	if l.OutOfScope != "" {
		if strings.TrimSpace(l.OutOfScope) == "" || l.Requirement != "" || l.Checks != nil {
			return "give a nonblank out_of_scope reason alone or link a requirement and checks"
		}
		return ""
	}
	ids, ok := p.requirements[l.Requirement]
	if !ok {
		return "select a live requirement from factory record load or give an out_of_scope reason"
	}
	if l.Checks == nil && len(ids) == 1 {
		l.Checks = ids
	}
	if len(l.Checks) == 0 {
		return "name at least one live check with obligations for this requirement"
	}
	for _, id := range l.Checks {
		if p.checks[id] != l.Requirement {
			return "select live checks with obligations for this requirement from factory record load"
		}
	}
	return ""
}

// Resolve a file link once rather than expanding it into thousands of links.
type mark uint8

const (
	covered mark = 1 << iota
	excluded
)

func (r *Result) compare(p plan, links []link) {
	names := map[string]mark{}
	for _, h := range r.Hunks {
		names[h.ID], names[h.FileID] = 0, 0
	}
	for i, l := range links {
		if problem := p.resolve(&l); problem != "" {
			r.Findings = append(r.Findings, fmt.Sprintf("link %d: %s", i+1, problem))
			continue
		}
		if problem := nameTargets(names, l); problem != "" {
			r.Findings = append(r.Findings, fmt.Sprintf("link %d: %s", i+1, problem))
			continue
		}
		r.Links = append(r.Links, l)
	}
	r.Mechanical = "mapped"
	for i, h := range r.Hunks {
		switch names[h.ID] | names[h.FileID] {
		case covered:
			r.Hunks[i].State = "covered"
		case excluded:
			r.Hunks[i].State = "out_of_scope"
		case covered | excluded:
			r.Hunks[i].State = "uncovered"
			r.Findings = append(r.Findings, h.ID+": resolve conflicting scope in the hunk or file links")
		default:
			r.Hunks[i].State = "uncovered"
			r.Findings = append(r.Findings, h.ID+": add a requirement link or give an out_of_scope reason")
		}
	}
	if len(r.Findings) != 0 {
		r.Mechanical = "debt"
	}
}

func nameTargets(names map[string]mark, l link) string {
	for i, id := range l.IDs {
		if _, ok := names[id]; !ok {
			return fmt.Sprintf("id %d is unknown or stale; copy an exact current hunk or file ID", i+1)
		}
	}
	m := covered
	if l.OutOfScope != "" {
		m = excluded
	}
	for _, id := range l.IDs {
		names[id] |= m
	}
	return ""
}
