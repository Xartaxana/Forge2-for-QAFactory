// card: C4-8
// Package caseids compares proposed annotations in supplied, sanitized test
// text to local case IDs. It never opens a project test or confirms delivery.
package caseids

import (
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"

	"factory/tools/local"
	"factory/tools/record"
)

type sample struct {
	Test   string  `json:"test"`
	Before *string `json:"before"`
	After  *string `json:"after"`
}

type packet struct {
	Form  string   `json:"form"`
	Tests []sample `json:"tests"`
}

// Result counts distinct new (test, case) pairs only for consistent samples.
// Input ordinals identify issues without echoing caller text or guessed IDs.
type Result struct {
	Publication string   `json:"publication"`
	Matched     int      `json:"matched"`
	Duplicates  int      `json:"duplicates"`
	Findings    []string `json:"findings"`
}

// ExitCode cannot authorize publication: a pasted pair is not a trusted
// snapshot and a local case ID is not a confirmed destination receipt.
func (r Result) ExitCode() int {
	if len(r.Findings) != 0 {
		return 1
	}
	return 2
}

// Preview has no writer. Do not treat local proposals as project knowledge,
// recorded test results, delivery receipts or a list of all touched files.
func Preview(s local.Store, story string, in io.Reader) (Result, error) {
	r := Result{Publication: "unknown", Findings: []string{}}
	if local.InLaunch() || s.Redact == nil || in == nil {
		return r, errors.New("use sanitized input in an approved operator session")
	}
	p, err := readPacket(s, in)
	if err != nil {
		return r, err
	}
	d, err := record.Load(s, story)
	if err != nil {
		return r, errors.New("cannot read the local story; check it with record load")
	}
	form, err := compileForm(p.Form)
	if err != nil {
		return r, err
	}
	live := map[string]record.Item{}
	for _, row := range d.Live("") {
		if row.Empty == "" {
			live[row.ID] = row
		}
	}
	seen := map[string]bool{}
	for i, t := range p.Tests {
		if seen[t.Test] {
			r.find(i, "supply only one before/after pair per test")
			continue
		}
		seen[t.Test] = true
		r.compare(i, t, live, form)
	}
	return r, nil
}

func readPacket(s local.Store, in io.Reader) (packet, error) {
	const limit = 1 << 20
	var p packet
	b, err := io.ReadAll(io.LimitReader(in, limit+1))
	if err != nil || len(b) > limit || local.DecodeJSON(b, &p) != nil || len(p.Tests) == 0 || !s.Sanitized(p.Form) {
		return p, errors.New("supply one sanitized JSON object up to 1 MiB with a literal form and selected tests, using lossless UTF-8 without U+FFFD")
	}
	for i, t := range p.Tests {
		if t.Test == "" || t.Before == nil || t.After == nil || !s.Sanitized(t.Test, *t.Before, *t.After) {
			return p, fmt.Errorf("input %d: supply a test ID and sanitized before and after text in lossless UTF-8 without U+FFFD", i+1)
		}
	}
	return p, nil
}

func (r *Result) find(i int, reason string) {
	r.Findings = append(r.Findings, fmt.Sprintf("input %d: %s", i+1, reason))
}

func (r *Result) compare(i int, t sample, live map[string]record.Item, form *regexp.Regexp) {
	test := live[t.Test]
	if test.Section != "tests" {
		r.find(i, "select a live test from record load")
		return
	}
	if form == nil {
		r.find(i, "no ID form; leave tests unchanged or supply the local preview form")
		return
	}
	ids, line := additions(form, *t.Before, *t.After)
	if line != 0 {
		r.find(i, fmt.Sprintf("line %d: restore the original text and propose only ID insertions", line))
		return
	}
	if len(ids) == 0 {
		r.find(i, "no new reference; supply a case ID annotation")
		return
	}
	seen := map[string]bool{}
	for _, id := range ids {
		if !linked(live, test, live[id]) {
			r.find(i, "missing, stale or unrelated case; use a live case sharing a live check with the test")
			return
		}
		seen[id] = true
	}
	// Link identity spans the whole test, including unchanged lines.
	for _, match := range form.FindAllStringSubmatch(*t.Before, -1) {
		delete(seen, match[1])
	}
	r.Matched += len(seen)
	r.Duplicates += len(ids) - len(seen)
}

// Record fields may still point to stale or superseded dependencies. This
// preview checks explicitly listed check IDs, not inferred obligation links.
func linked(live map[string]record.Item, test, c record.Item) bool {
	if c.Section != "cases" {
		return false
	}
	checks := map[string]bool{}
	for _, id := range test.List("checks") {
		checks[id] = true
	}
	for _, id := range c.List("checks") {
		check := live[id]
		req := check.Text("requirement")
		if !checks[id] || check.Section != "checks" || req != "" && live[req].Section != "requirements" {
			continue
		}
		if own := test.Text("requirement"); own == "" || own == req {
			return true
		}
	}
	return false
}

func compileForm(form string) (*regexp.Regexp, error) {
	if form == "" || form == "none" {
		return nil, nil
	}
	left, right, ok := strings.Cut(form, "{id}")
	if !ok || strings.Contains(right, "{id}") || strings.ContainsAny(form, "\r\n") {
		return nil, errors.New("supply a single-line literal form containing one {id}")
	}
	re, err := regexp.Compile(regexp.QuoteMeta(left) + "([A-Za-z0-9._-]+)" + regexp.QuoteMeta(right))
	if err != nil {
		return nil, errors.New("supply a shorter literal form")
	}
	return re, nil
}
