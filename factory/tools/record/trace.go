// card: L-698CWD

// This file is the record read from the requirement to its proof: what the gates and a later step ask of the rows.
package record

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"factory/tools/local"
)

// Expectation is one expected result of a live check: entry K of its then.
type Expectation struct {
	ID, Check string
	K         int
}

// Expected is every expected result of every live check.
func (d Story) Expected() (out []Expectation) {
	for _, check := range d.Live("checks") {
		for i := range check.List("then") {
			out = append(out, Expectation{check.ID + "." + strconv.Itoa(i+1), check.ID, i})
		}
	}
	return out
}

// Outcomes is the standing rows that decide each expected result, all of one word: the failed ones, else the blocked, else
// those of the first word that is not passed, else the passes. A pass beside a standing fail changes nothing (D-156CWD).
func (d Story) Outcomes() map[string][]Item {
	out := d.ByExpected("results")
	for id, rows := range out {
		word := "passed"
		for _, row := range rows {
			if got := row.Text("result"); got == "failed" || word == "passed" || got == "blocked" && word != "failed" {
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

// ByHand: a check of this mode needs no test.
func ByHand(mode string) bool { return mode == "manual" || mode == "person" }

// proven is the requirements expected result k (from 0) of a check proves: by proves, else all of the check's.
func proven(check Item, k int) []string {
	proves := check.List("proves")
	if k >= len(proves) {
		return check.List("requirements")
	}
	refs := strings.Split(proves[k], ",")
	for i := range refs {
		refs[i] = strings.TrimSpace(refs[i])
	}
	return refs
}

// Behind is the failed expected results that stop the way to a blocked one, also through blockers that are blocked
// themselves. It keeps what it has seen, so a loop ends and has none behind it; a blocker that passed, was ended or
// reworded, or has no result stops nothing.
func (d Story) Behind(outcomes map[string][]Item, expected string) (failed []string) {
	seen := map[string]bool{expected: true}
	for queue := []string{expected}; len(queue) > 0; queue = queue[1:] {
		for _, row := range outcomes[queue[0]] {
			for _, ref := range row.List("blocked_by") {
				now, ok := d.resolve(ref)
				switch {
				case !ok || seen[now]:
				case Failed(outcomes[now]):
					failed = append(failed, now)
				default:
					queue = append(queue, now)
				}
				seen[now] = true
			}
		}
	}
	return failed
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
		cells := []string{d.ids(proven(check, expected.K)), expected.ID, check.Text("mode"), word, strings.Join(results, ","),
			strings.Join(ids, ","), d.ids(tests), d.ids(bugs)}
		for i := range cells {
			cells[i] = cmp.Or(cells[i], "-")
		}
		out = append(out, flat(strings.Join(cells, " ")))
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

// Outdated is each live check that names a requirement by an id whose words were changed since: its results stand on the old
// words until somebody has held it against the new ones.
func (d Story) Outdated() (out []string) {
	for _, check := range d.Live("checks") {
		for _, ref := range check.List("requirements") {
			was, _ := d.row(ref)
			if now, ok := d.Current(ref); ok && now.Ended == "" && now.Text("text") != was.Text("text") {
				out = append(out, check.ID+" names "+ref+", which "+now.ID+" says in other words")
			}
		}
	}
	return out
}

// flat is stored words as one printed line.
func flat(text string) string { return strings.Join(strings.Fields(local.ModelView(text)), " ") }

// standing is the live rows that stand where refs stood, each once.
func (d Story) standing(refs []string) (out []Item) {
	for _, id := range strings.Split(d.ids(refs), ",") {
		if row, ok := d.row(id); ok && row.Ended == "" {
			out = append(out, row)
		}
	}
	return out
}

// words is one field of the rows that stand where refs stood.
func (d Story) words(refs []string, field string) (out []string) {
	for _, row := range d.standing(refs) {
		if text := row.Text(field); text != "" {
			out = append(out, text)
		}
	}
	return out
}

// names: one of refs stands now at id.
func (d Story) names(refs []string, id string) bool {
	return slices.Contains(strings.Split(d.ids(refs), ","), id)
}

// chain is what Chain reads once.
type chain struct {
	d                     Story
	outcomes, links, reds map[string][]Item
	whys                  []string // uncased
}

// Chain is the record read from each requirement to what came of it, in the words the rows hold and with no row number:
// the counts, each reason why there is no case, then a line a requirement and under it a line per expected result that proves it. Code counts them, so
// that a report does not judge them by hand.
func (d Story) Chain() []string {
	c := chain{d, d.Outcomes(), d.ByExpected("links"), d.ByExpected("reds"), d.uncased()}
	count, assumed, unsure, total := map[string]int{}, 0, 0, 0
	var body []string
	for _, req := range d.Live("requirements") {
		if req.None != "" {
			body = append(body, "- none: "+flat(req.None))
			continue
		}
		word, lines := c.requirement(req)
		body, total, count[word] = append(body, lines...), total+1, count[word]+1
		if req.Fields["assumption"] != nil {
			assumed++
			if word == "holds" {
				unsure++
			}
		}
	}
	above := func(refs []string) bool {
		return slices.ContainsFunc(d.Live("requirements"), func(req Item) bool { return req.None == "" && d.names(refs, req.ID) })
	}
	var rest []string // of none of the requirements above: they were ended, or a none row stood in their place
	for _, e := range d.Expected() {
		check, _ := d.row(e.Check)
		if !above(proven(check, e.K)) {
			rest = append(rest, "  - "+flat(c.expected(e, check)))
		}
	}
	for _, why := range d.unchecked(func(refs []string) bool { return !above(refs) }) {
		rest = append(rest, "  - not checked: "+flat(why))
	}
	if len(rest) > 0 {
		body = append(append(body, "- of no requirement above, not counted:"), rest...)
	}
	first := fmt.Sprintf("%d requirements: %d hold (%d of them on an assumption), %d broken, %d blocked, %d not proven, %d not checked; %d are assumptions",
		total, count["holds"], unsure, count["broken"], count["blocked"], count["not proven"], count["not checked"], assumed)
	head := []string{first}
	for i, why := range c.whys {
		head = append(head, "- "+c.numbered("no case", i)+": "+why)
	}
	return append(head, body...)
}

// noCase is why a case row names no case; a row with its file has none to give.
func noCase(row Item) string {
	if row.Text("path") != "" {
		return ""
	}
	return flat(row.Text("why"))
}

// uncased is those reasons, each once, in the order of the case rows, of the rows whose checks print a line. One reason
// repeated on every line filled the report of a story (L-767CWD).
func (d Story) uncased() (out []string) {
	expected := d.Expected()
	for _, row := range d.Live("cases") {
		printed := slices.ContainsFunc(expected, func(e Expectation) bool { return d.names(row.List("checks"), e.Check) })
		if why := noCase(row); why != "" && printed {
			out = append(out, why)
		}
	}
	return once(out)
}

// numbered is the word, with the number of reason i where there is more than one.
func (c chain) numbered(word string, i int) string {
	if len(c.whys) > 1 {
		return fmt.Sprintf("%s, reason %d", word, i+1)
	}
	return word
}

// unchecked is why something was not checked, each once, of the checks whose requirements are asked for.
func (d Story) unchecked(asked func(requirements []string) bool) (out []string) {
	for _, check := range d.Live("checks") {
		if why := check.Text("not_checked"); why != "" && asked(check.List("requirements")) {
			out = append(out, why)
		}
	}
	return once(out)
}

// requirement is the word of one requirement and its lines.
func (c chain) requirement(req Item) (string, []string) {
	var mine []Expectation
	var under []string
	held := 0
	for _, e := range c.d.Expected() {
		check, _ := c.d.row(e.Check)
		if !c.d.names(proven(check, e.K), req.ID) {
			continue
		}
		mine, under = append(mine, e), append(under, "  - "+flat(c.expected(e, check)))
		if rows := c.outcomes[e.ID]; len(rows) > 0 && rows[0].Text("result") == "passed" {
			held++
		}
	}
	var from []string
	if where := c.d.words(req.List("sources"), "where"); len(where) > 0 {
		from = append(from, "from: "+strings.Join(where, ", "))
	}
	if text := c.d.words(req.List("assumption"), "text"); len(text) > 0 {
		from = append(from, "assumption: "+strings.Join(text, ", "))
	}
	unchecked := c.d.unchecked(func(refs []string) bool { return c.d.names(refs, req.ID) })
	word, why := c.word(mine, unchecked)
	head := fmt.Sprintf("%s | %s | %s, %d of %d expected results hold", req.Text("text"), cmp.Or(strings.Join(from, "; "), "-"),
		word, held, len(mine))
	if len(why) > 0 {
		head += ": " + strings.Join(once(why), "; ")
	}
	if word == "broken" || word == "blocked" { // their head gives no reason, so what was not checked gets lines
		for _, text := range unchecked {
			under = append(under, "  - not checked: "+flat(text))
		}
	}
	return word, append([]string{"- " + flat(head)}, under...)
}

// word is what came of a requirement and why, the first that fits: so that no pass hides a fail or a gap, and only a red
// with a bug breaks it.
func (c chain) word(mine []Expectation, unchecked []string) (string, []string) {
	blocked := false
	var why []string
	for _, e := range mine {
		rows := c.outcomes[e.ID]
		switch {
		case len(rows) == 0:
			why = append(why, "no result")
		case Failed(rows) && len(c.bugs(e.ID)) > 0:
			return "broken", nil
		case rows[0].Text("result") == "blocked":
			blocked = true
		default:
			why = append(why, c.reasons(e.ID)...)
		}
	}
	switch {
	case len(mine) == 0:
		return "not checked", unchecked
	case blocked:
		return "blocked", nil
	case len(why)+len(unchecked) > 0:
		return "not proven", append(why, unchecked...)
	}
	return "holds", nil
}

// bugs is the titles of the live bugs the reds of an expected result name.
func (c chain) bugs(expected string) []string {
	var refs []string
	for _, red := range c.reds[expected] {
		refs = append(refs, red.List("bugs")...)
	}
	return c.d.words(refs, "title")
}

// reasons is why an expected result does not hold: for a failed one, and for each that stops a blocked one, its bugs, else
// the cause of the red; for any other the tester's words. A pass has none.
func (c chain) reasons(expected string) (out []string) {
	rows, failed := c.outcomes[expected], []string{expected}
	switch {
	case len(rows) == 0 || rows[0].Text("result") == "passed":
		return nil
	case rows[0].Text("result") == "blocked":
		failed = c.d.Behind(c.outcomes, expected)
	case !Failed(rows):
		for _, row := range rows {
			out = append(out, row.Text("why"))
		}
		return once(out)
	}
	for _, e := range failed {
		if titles := c.bugs(e); len(titles) > 0 {
			out = append(out, titles...)
		} else {
			out = append(out, c.causes(e)...)
		}
	}
	return once(out)
}

// once is texts, each once, in their order.
func once(texts []string) (out []string) {
	for _, text := range texts {
		if !slices.Contains(out, text) {
			out = append(out, text)
		}
	}
	return out
}

// causes is why a red with no bug is one.
func (c chain) causes(expected string) (out []string) {
	for _, red := range c.reds[expected] {
		out = append(out, strings.TrimSuffix("red of cause "+red.Text("cause")+": "+red.Text("why"), ": "))
	}
	if len(out) == 0 {
		out = []string{"failed with no cause recorded"}
	}
	return out
}

// expected is the line of one expected result: what it says, its outcome with the reasons, its case and its evidence.
func (c chain) expected(e Expectation, check Item) string {
	outcome := "no result"
	if rows := c.outcomes[e.ID]; len(rows) > 0 {
		outcome = rows[0].Text("result")
	}
	return fmt.Sprintf("%s | %s | case: %s | evidence: %s", check.List("then")[e.K], strings.Join(append([]string{outcome}, c.reasons(e.ID)...), ", "),
		c.cased(check.ID), c.evidence(e.ID, check.Text("mode")))
}

// cased is the cases of a check: where each stands and its name, or that there is none, by the number of its reason.
func (c chain) cased(check string) string {
	var out []string
	for _, row := range c.d.Live("cases") {
		if c.d.names(row.List("checks"), check) {
			where := row.Text("path")
			if i := slices.Index(c.whys, noCase(row)); i >= 0 {
				where = c.numbered("none", i)
			}
			out = append(out, strings.TrimSuffix(where+", "+row.Text("name"), ", "))
		}
	}
	return cmp.Or(strings.Join(out, "; "), "-")
}

// evidence is what shows the outcome of an expected result, so that a person can open it: the tests of a result that ran with
// their asserts, else its files, the first three; before them why no test proves it. A result not run is shown by nothing.
func (c chain) evidence(expected, mode string) string {
	rows := c.outcomes[expected]
	if len(rows) == 0 || rows[0].Text("result") == "not run" {
		return "none"
	}
	var tests, whys, files []string
	ran := false
	for _, row := range rows { // all of the deciding word: Outcomes
		ran = ran || len(row.List("run")) > 0
		files = append(files, c.shownBy(row)...)
	}
	for _, link := range c.links[expected] {
		if test := c.d.words(link.List("test"), "name"); len(test) > 0 {
			tests = append(tests, test[0]+", "+link.Text("assert"))
		} else {
			whys = append(whys, link.Text("why"))
		}
	}
	if ran && len(tests) > 0 {
		return strings.Join(append(tests, whys...), "; ")
	}
	if len(whys) == 0 && ByHand(mode) {
		whys = []string{"by hand"}
	}
	files = once(files)
	if more := len(files) - 3; more > 0 {
		files = append(files[:3], fmt.Sprintf("and %d more", more))
	}
	return strings.Join(append(whys, cmp.Or(strings.Join(files, ", "), "none")), "; ")
}

// shownBy is the files that show one result: of its live evidence, and its run's output when no evidence is of that run.
func (c chain) shownBy(row Item) (files []string) {
	run := c.d.ids(row.List("run"))
	own := false
	for _, evidence := range c.d.standing(row.List("evidence")) {
		files = append(files, evidence.List("files")...)
		from := evidence.List("run")
		own = own || len(from) == 0 || c.d.names(from, run)
	}
	if !own {
		files = append(files, c.d.words(row.List("run"), "output")...)
	}
	return files
}
