// card: L-698CWD

// This file is the record read from the requirement to its proof: what the gates and a later step ask of the rows.
package record

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"factory/tools/local"
)

// Expectation is one expected result of a live check.
type Expectation struct{ ID, Check string }

// Expected is every expected result of every live check.
func (d Story) Expected() (out []Expectation) {
	for _, check := range d.Live("checks") {
		for i := range check.List("then") {
			out = append(out, Expectation{check.ID + "." + strconv.Itoa(i+1), check.ID})
		}
	}
	return out
}

// Outcomes is the standing rows that decide each expected result, all of one word: the failed ones, else those of the first
// word that is not passed, else the passes. No order decides, so a pass beside a standing fail changes nothing (D-156CWD).
func (d Story) Outcomes() map[string][]Item {
	out := d.ByExpected("results")
	for id, rows := range out {
		word := "passed"
		for _, row := range rows {
			if got := row.Text("result"); got == "failed" || word == "passed" {
				word = got
			}
		}
		out[id] = slices.DeleteFunc(rows, func(row Item) bool { return row.Text("result") != word })
	}
	return out
}

// Failed: a standing row says failed of this expected result.
func Failed(outcome []Item) bool { return len(outcome) > 0 && outcome[0].Text("result") == "failed" }

// ByExpected is the live rows of a section (results, links, reds) that name each expected result; several add up.
func (d Story) ByExpected(section string) map[string][]Item {
	out := map[string][]Item{}
	for _, row := range d.Live(section) {
		for _, expected := range row.List("expected") {
			if now, ok := d.resolve(expected); ok {
				out[now] = append(out[now], row)
			}
		}
	}
	return out
}

// Trace is a line per expected result: requirements, expected result, mode, outcome, its rows, links, tests, bugs; then the
// fails that were settled.
func (d Story) Trace() (out []string) {
	links, outcomes, reds := d.ByExpected("links"), d.Outcomes(), d.ByExpected("reds")
	for _, expected := range d.Expected() {
		check, _ := d.row(expected.Check)
		var results, tests, bugs, ids []string
		word := ""
		for _, row := range outcomes[expected.ID] {
			word, results = row.Text("result"), append(results, row.ID)
		}
		for _, link := range links[expected.ID] {
			ids = append(ids, link.ID)
			tests = append(tests, link.List("test")...)
		}
		for _, red := range reds[expected.ID] {
			bugs = append(bugs, red.List("bugs")...)
		}
		cells := []string{d.ids(check.List("requirements")), expected.ID, check.Text("mode"), word, strings.Join(results, ","),
			strings.Join(ids, ","), d.ids(tests), d.ids(bugs)}
		for i := range cells {
			cells[i] = cmp.Or(cells[i], "-")
		}
		out = append(out, strings.Join(strings.Fields(local.ModelView(strings.Join(cells, " "))), " "))
	}
	return append(out, d.settled(outcomes)...)
}

// settled is a line for each failed row, live or not, and each expected result it names that is failed no more, or whose
// check was reworded or ended: a reader sees every fail that went, and can ask why.
func (d Story) settled(outcomes map[string][]Item) (out []string) {
	for _, row := range d.Rows {
		if row.section != "results" || row.Text("result") != "failed" {
			continue
		}
		for _, expected := range row.List("expected") {
			now, stands := d.resolve(expected)
			if !stands {
				now = expected // no key of outcomes: they are names of live checks
			}
			if !Failed(outcomes[now]) {
				out = append(out, "was failed: "+now+" "+row.ID)
			}
		}
	}
	return out
}

// ids is the rows that stand where refs stood, each once.
func (d Story) ids(refs []string) string {
	var out []string
	for _, ref := range refs {
		if now, ok := d.Current(ref); ok && !slices.Contains(out, now.ID) {
			out = append(out, now.ID)
		}
	}
	return strings.Join(out, ",")
}

// SendBacks is the checkers' live findings that go back to the tester; none, no return.
func (d Story) SendBacks() []Item {
	return slices.DeleteFunc(d.Live("findings"), func(row Item) bool { return row.Text("send_back") == "" })
}

// Account is what the step's (and checker's) findings say of each target, in the free account's form: one entry a target, by
// the last row that speaks of it.
func (d Story) Account(step string, checker int) []any {
	said := map[string]Item{}
	for _, row := range d.Live("findings") {
		if row.Step != step || row.Checker != checker || row.Fields["looks"] == nil && row.Fields["not_looked"] == nil {
			continue
		}
		for _, ref := range row.List("about") {
			if now, ok := d.Current(ref); ok {
				said[now.ID] = row
			}
		}
	}
	var out []any
	for _, target := range d.Live("targets") {
		if row, ok := said[target.ID]; ok {
			out = append(out, map[string]any{"target": target.Text("name"), "looks": row.Fields["looks"], "not_looked": row.Text("not_looked")})
		}
	}
	return out
}

// Dangling is each live row w may change that still names a row ended and not replaced: "CHK-9 names REQ-3".
func (d Story) Dangling(w Writer) (out []string) {
	for _, row := range d.Live("") {
		if _, err := d.own(w, row.ID); err != nil {
			continue
		}
		refs := d.cited(row)
		slices.Sort(refs)
		for _, ref := range slices.Compact(refs) {
			if now, ok := d.Current(ref); ok && now.Ended != "" {
				out = append(out, row.ID+" names "+now.ID)
			}
		}
	}
	return out
}
