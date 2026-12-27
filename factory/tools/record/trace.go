// card: L-698CWD

// This file is the record read from the requirement to its proof: what the gates and a later step ask of the rows.
package record

import (
	"slices"
	"strconv"
	"strings"

	"factory/tools/local"
)

// Expectation is one expected result of a live check.
type Expectation struct{ ID, Check, Text string }

// ObligationID names one zero-based position in a check's then list.
func ObligationID(check string, position int) string {
	return check + "." + strconv.Itoa(position+1)
}

// Expected is every expected result of every live check.
func (d Story) Expected() (out []Expectation) {
	for _, check := range d.Live("checks") {
		for i, text := range check.List("then") {
			out = append(out, Expectation{ObligationID(check.ID, i), check.ID, text})
		}
	}
	return out
}

// Outcomes is the counting result of each expected result: the last row that names it. When that one was ended and not
// replaced the result is open, so an older pass never comes back by itself.
func (d Story) Outcomes() map[string]Item {
	out := map[string]Item{}
	for _, row := range d.Rows {
		if row.section != "results" || d.next[row.ID] != "" {
			continue
		}
		for _, expected := range row.List("expected") {
			now, ok := d.resolve(expected)
			switch {
			case !ok:
			case row.Ended != "":
				delete(out, now)
			default:
				out[now] = row
			}
		}
	}
	return out
}

// Links is the live links of each expected result; several add up.
func (d Story) Links() map[string][]Item { return d.byExpected("links") }

// Reds is the live reds rows of each expected result.
func (d Story) Reds() map[string][]Item { return d.byExpected("reds") }

func (d Story) byExpected(section string) map[string][]Item {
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

// Trace is a line per expected result: requirements, expected result, mode, outcome, its row, links, tests, bugs.
func (d Story) Trace() (out []string) {
	links, outcomes, reds := d.Links(), d.Outcomes(), d.Reds()
	for _, expected := range d.Expected() {
		check, _ := d.row(expected.Check)
		var tests, bugs, ids []string
		for _, link := range links[expected.ID] {
			ids = append(ids, link.ID)
			tests = append(tests, link.List("test")...)
		}
		for _, red := range reds[expected.ID] {
			bugs = append(bugs, red.List("bugs")...)
		}
		result := outcomes[expected.ID]
		cells := []string{d.ids(check.List("requirements")), expected.ID, check.Text("mode"), result.Text("result"), result.ID,
			strings.Join(ids, ","), d.ids(tests), d.ids(bugs)}
		for i := range cells {
			if cells[i] == "" {
				cells[i] = "-"
			}
		}
		out = append(out, strings.Join(strings.Fields(local.ModelView(strings.Join(cells, " "))), " "))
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
