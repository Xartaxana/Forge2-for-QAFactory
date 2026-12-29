// card: L-608IMT (task t-10900IMT)

// The Testing tab: what the requests that tested the product recorded (spec 20261223-testing-page). It decides nothing and
// writes nothing; a field the record does not hold is "not recorded", never 0.

package dashboard

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/paths"
)

// cellRunes is where a cell is cut; its title holds the whole text.
const cellRunes = 200

// nameRunes is where a tab's label cuts the request's name.
const nameRunes = 40

// The three counts of a tests row, with the old page's look of each: passed green, failed red, not run amber.
var (
	testKeys  = [3]string{"passed", "failed", "not_run"}
	testLooks = [3]struct{ Tone, Pill string }{{"ok", "p-ok"}, {"warn", "p-bug"}, {"skip", "p-env"}}
	// the order both pictures draw them in: green, amber, red
	drawn = [3]int{0, 2, 1}
)

// pyramid is the old page's two pictures: the ring of the results, and a tier a level, the highest on top, its width by its
// count over the widest.
type pyramid struct {
	Light, Title, Outline, Unit string
	Total                       int64
	Ring                        []share
	Height                      int
	Tiers                       []tier
}
type share struct{ Tone, Legend, Len, Rest, Offset string }
type tier struct {
	Name  string
	Size  int
	Lines []svgText
	Segs  []segment
}
type svgText struct {
	Y    int
	Text string
}
type segment struct {
	Tone, X, W, Count, Mid string
	Y, Base                int
}

// jsonFile is one JSON file of a request: its object, or the error that kept it.
type jsonFile struct {
	doc map[string]any
	err error
}

// field is a key of a value that is an object; any other value has no key.
func field(v any, key string) any {
	m, _ := v.(map[string]any)
	return m[key]
}

// why is the words for a file that gave nothing: a missing file is one not written yet, "cannot be read" is for one that is there.
func (b *builder) why(err error) string {
	if errors.Is(err, fs.ErrNotExist) {
		return b.t.f("not_recorded")
	}
	return b.t.f("cannot_read", b.s.RedactText(local.Cause(err)))
}

func (b *builder) read(id, file string) jsonFile { return b.object("free/" + id + "/" + file) }

// object is the one reading of a JSON object in the work folder.
func (b *builder) object(path string) jsonFile {
	data, err := b.s.ReadBounded(path, journal.MaxRecord)
	if err != nil {
		return jsonFile{err: err}
	}
	var v any
	if json.Unmarshal(data, &v) != nil {
		return jsonFile{err: errors.New(b.t.f("not_json"))}
	}
	m, ok := v.(map[string]any)
	if !ok {
		return jsonFile{err: errors.New(b.t.f("not_object"))}
	}
	return jsonFile{doc: m}
}

// plan is a request's plan.json, read once for the tabs that name the request. A flow has no planner and writes none: it
// tests the product, so that word stands in the file's place and its save.json fills the Testing page (story road A5).
func (b *builder) plan(id string) jsonFile {
	f, ok := b.plans[id]
	if !ok {
		f = b.read(id, "plan.json")
		if slices.ContainsFunc(b.captured.Spans, func(sp *Span) bool { return sp.Journal.ID == id && flowOf(sp) != "" }) {
			f = jsonFile{doc: map[string]any{"tests_product": true}}
		}
		if b.plans == nil {
			b.plans = map[string]jsonFile{}
		}
		b.plans[id] = f
	}
	return f
}

// list is a record's list under key: its entries, or the words that stand in their place; read says a list was there.
func (b *builder) list(r jsonFile, key string) (entries []any, instead string, read bool) {
	v := r.doc[key]
	l, ok := v.([]any)
	switch {
	case errors.Is(r.err, fs.ErrNotExist) || r.err == nil && v == nil:
		return nil, b.t.f("not_recorded"), false
	case r.err != nil:
		return nil, b.why(r.err), false
	case !ok:
		return nil, b.t.f("cannot_read", b.t.f("not_list", key)), false
	case len(l) == 0:
		return nil, b.t.f("none_recorded"), true
	}
	return l, "", true
}

// full is a record's value as one line of data text, redacted and not cut; no value is "not recorded".
func (b *builder) full(v any) string {
	return cmp.Or(knowledge.OneLine(b.s, v), b.t.f("not_recorded"))
}

// short is s cut at n characters.
func short(s string, n int) string {
	if utf8.RuneCountInString(s) > n {
		return string([]rune(s)[:n]) + "..."
	}
	return s
}

// say is full as a table cell.
func (b *builder) say(v any) cell { return cut(b.full(v)) }

// cut is a redacted line as a table cell: cut, with the whole text in its title.
func cut(s string) cell {
	if utf8.RuneCountInString(s) > cellRunes {
		return cell{Show: short(s, cellRunes), Title: s}
	}
	return plain(s)
}

// part is one titled table of a tab, or its title and the words that stand in its place.
func (b *builder) part(title, instead string, rows []trow, head ...string) tbl {
	if len(rows) == 0 {
		return tbl{Title: b.t.f(title), Notes: []string{instead}}
	}
	for i, k := range head {
		head[i] = b.t.f(k)
	}
	return tbl{Title: b.t.f(title), Head: head, Rows: rows}
}

// state is the request's state by the last state row of its stage record; none yet is open.
func (b *builder) state(sp *Span) string {
	switch {
	case sp.Failed != nil:
		return b.why(sp.Failed)
	case sp.Torn > 0:
		return b.t.f("cannot_read", b.t.f("bad_line", sp.Torn))
	}
	if kind, _ := before(sp.Record, journal.StateKinds...)["kind"].(string); kind != "" {
		return b.t.f("state_" + kind)
	}
	return b.t.f("state_running")
}

// noJournal says no request is known and the journal has a word why: a count of 0 or an empty list would not be a known one.
func (b *builder) noJournal() bool { return len(b.captured.Spans) == 0 && len(b.captured.Journal) > 0 }

// testing is the Testing view: a tab for all requests, then one per request that tested the product, newest first.
func (b *builder) testing() view {
	all := tab{Label: b.t.f("tab_all"), Notes: slices.Clone(b.cap.Journal), Trends: b.trend.testing}
	if b.noJournal() {
		return view{ID: "testing", Tabs: []tab{all}}
	}
	var tabs []tab
	var rows []trow
	var bugs bugList
	var others [testedProduct]int
	for _, sp := range slices.Backward(b.cap.Spans) {
		id := sp.Journal.ID
		plan, how := b.tested(id)
		if how != testedProduct {
			others[how]++
			continue
		}
		t, row, defects, found := b.requestTab(sp, plan)
		tabs, rows = append(tabs, t), append(rows, trow{Cells: row})
		bugs.add(b, id, defects, found)
	}
	count, project := b.bugTable(bugs)
	all.Cards = []card{{Label: b.t.f("card_tested"), Values: plains(fmt.Sprint(len(rows))), Class: "a0"}, count}
	var apart []string
	for i, n := range others {
		if n > 0 {
			apart = append(apart, b.t.f([]string{"did_not_test", "set_up", "no_plan"}[i], n))
		}
	}
	if len(apart) > 0 {
		all.Notes = append(all.Notes, b.t.f("others", strings.Join(apart, "; ")))
	}
	all.Tables = []tbl{b.part("part_requests", b.t.f("none_tested"), rows, "col_request", "col_id", "col_ticket", "col_state", "col_verdict",
		"col_bugs", "col_passed", "col_failed", "col_not_run", "col_questions"), project}
	return view{ID: "testing", Tabs: append([]tab{all}, tabs...)}
}

// name is the request's own short name: the plan's title, else its goal; never the start of the request's text.
func (b *builder) name(plan jsonFile) string {
	return cmp.Or(knowledge.OneLine(b.s, plan.doc["title"]), knowledge.OneLine(b.s, plan.doc["goal"]), b.t.f("not_recorded"))
}

// verdict is the verdict's word, its reason the hover title.
func (b *builder) verdict(save jsonFile) cell {
	v := save.doc["verdict"]
	switch m, object := v.(map[string]any); {
	case save.err != nil:
		return plain(b.why(save.err))
	case v == nil:
		return plain(b.t.f("no_verdict"))
	case object:
		word := b.say(m["word"])
		if m["why"] != nil {
			word.Title = b.full(m["why"])
		}
		return word
	}
	return b.say(v)
}

// requestNamed is a request's empty tab: its ticket and short name on the label, the name and id over its panel.
func (b *builder) requestNamed(r journal.Request, name string) tab {
	return tab{Label: b.full(r.Ticket) + " \u00b7 " + short(name, nameRunes), Name: name, ID: r.ID}
}

// requestTab is one request's tab, its row on the All tab and its recorded defects.
func (b *builder) requestTab(sp *Span, plan jsonFile) (t tab, row []cell, defects []any, found bool) {
	r := sp.Journal
	save, work := b.read(r.ID, "save.json"), b.read(r.ID, "work.json")
	name := b.name(plan)
	t = b.requestNamed(r, name)
	word := b.verdict(save)
	tests, sums, rate := b.tests(&t, save)
	first, again, flaky := b.runRates(r.ID)

	defects, instead, found := b.list(save, "defects")
	var rows []trow
	for _, d := range b.gravest(defects) {
		rows = append(rows, trow{Cells: b.bugCells(d)})
	}
	bugCount := plain(cmp.Or(instead, fmt.Sprint(len(defects))))
	marks := plains(instead)
	if found {
		marks = b.severities(defects)
	}
	bugs := b.bugFold("part_bugs", marks, rows, "col_number", "col_title", "col_severity", "col_found_by", "col_confirmed")

	last := save // the last stage's file of the route, as the end print takes its questions
	for _, x := range []jsonFile{work, plan} {
		if errors.Is(last.err, fs.ErrNotExist) { // a broken file says so, it is not passed over
			last = x
		}
	}
	open, asked := b.questions(last)
	t.Cards = []card{{Label: b.t.f("col_verdict"), Values: append([]cell{word}, marks...), Class: "a0", Long: utf8.RuneCountInString(word.Show) > longValue},
		{Label: b.t.f("col_questions"), Values: []cell{asked}, Class: "a2"}, first, rate, again, flaky}
	t.Tables = []tbl{bugs, tests, open}
	ticket := b.say(r.Ticket)
	ticket.Tone = "whole"
	row = slices.Concat([]cell{b.say(name), {Show: r.ID, Tone: "whole"}, ticket, plain(b.state(sp)), word, bugCount}, sums, []cell{asked})
	return t, row, defects, found
}

// bugFold is a bug table in its open block, the counts by severity (or the words that stand for them) in the summary.
func (b *builder) bugFold(name string, marks []cell, rows []trow, head ...string) tbl {
	t := b.part(name, "", rows, head...)
	return tbl{Folds: []fold{{Name: t.Title, Counts: marks, Open: true, Head: t.Head, Rows: rows}}}
}

// questions is the table of what stays open and its count: the number, the short name and what each waits for.
func (b *builder) questions(last jsonFile) (tbl, cell) {
	entries, instead, _ := b.list(last, "questions_open")
	var rows []trow
	for _, q := range entries {
		name := journal.Question(q)
		if knowledge.OneLine(b.s, name) == "" { // the chat's list skips it, so the numbers stay the chat's
			continue
		}
		number := int64(len(rows) + 1)
		if n, ok := journal.Count(field(q, "number")); ok && n > 0 {
			number = n
		}
		if s, _ := field(q, "title").(string); strings.TrimSpace(s) != "" {
			name = s
		}
		rows = append(rows, trow{Cells: []cell{plain(fmt.Sprint(number)), b.say(name), b.say(field(q, "waits_for"))}})
	}
	if len(rows) == 0 {
		instead = cmp.Or(instead, b.t.f("none_recorded"))
	}
	return b.part("col_questions", instead, rows, "col_number", "col_name", "col_waits_for"), plain(cmp.Or(instead, fmt.Sprint(len(rows))))
}

// step is a word's place on a common scale: the first word of the scale that stands whole in the record's `scale`; when
// that holds none, in the word the project shows; a word of no step stands after them all.
func (b *builder) step(kind string, scale, shown any) int {
	words := b.c.Scales[kind].Words
	for _, v := range []any{scale, shown} {
		s, _ := v.(string)
		if at := journal.Steps(s, words); len(at) > 0 {
			return at[0]
		}
	}
	return len(words)
}

func (b *builder) graveness(d any) int {
	return b.step("severity", field(d, "scale"), field(d, "severity"))
}

// gravest is the defects with the gravest first, those of one step as recorded.
func (b *builder) gravest(defects []any) []any {
	out := slices.Clone(defects)
	slices.SortStableFunc(out, func(x, y any) int { return cmp.Compare(b.graveness(x), b.graveness(y)) })
	return out
}

// square is the colour class of a step; every word of no step is the last one's grey.
func square(step int) string { return fmt.Sprintf("s%d", min(step, 4)) }

// severities is the defects counted by their severity word, gravest first; words that differ only in case and share the
// step are one.
func (b *builder) severities(defects []any) (out []cell) {
	var n []int
	for _, d := range b.gravest(defects) {
		word, sq := b.full(field(d, "severity")), square(b.graveness(d))
		i := slices.IndexFunc(out, func(c cell) bool { return c.Square == sq && strings.EqualFold(c.Show, word) })
		if i < 0 {
			i, out, n = len(out), append(out, cell{Show: word, Square: sq}), append(n, 0)
		}
		n[i]++
	}
	for i := range out {
		out[i].Show = fmt.Sprintf("%s %d", out[i].Show, n[i])
	}
	if len(out) == 0 {
		return plains(b.t.f("no_bugs"))
	}
	return out
}

// level is the tests of one level: its counts (passed, failed, not run) and which are known, and its listed tests.
type level struct {
	name   string
	step   int
	n      [3]int64
	known  [3]bool
	listed [3]int
	open   bool // something in it did not pass, or is not known to have
	rows   []trow
	runs   []string
	notes  []string
}

func (l level) count() int64 { return l.n[0] + l.n[1] + l.n[2] }

func (l level) whole() bool { return l.known == [3]bool{true, true, true} }

// add takes one `tests` entry into its level; a count that is not a whole number leaves that sum unknown.
func (b *builder) add(l *level, e any) {
	for i, k := range testKeys {
		n, ok := journal.Count(field(e, k))
		l.n[i] += n
		l.known[i] = l.known[i] && ok
	}
	l.step = min(l.step, b.step("level", field(e, "scale"), field(e, "level")))
	if run, _ := field(e, "run").(string); run != "" {
		l.runs = addOnce(l.runs, b.full(run))
	}
	list := field(e, "list")
	listed, ok := list.([]any)
	if list != nil && !ok {
		l.notes, l.open = addOnce(l.notes, b.t.f("cannot_read", b.t.f("not_list", "list"))), true
	}
	for _, x := range listed {
		b.addTest(l, x, field(e, "origin"))
	}
}

// addTest is one listed test as a row: what it checks (its name over it on hover), new or existing, the result, why.
func (b *builder) addTest(l *level, x, origin any) {
	what, result, why := b.say(field(x, "what")), b.say(field(x, "result")), b.say(field(x, "why"))
	if _, object := x.(map[string]any); !object {
		what = b.say(x)
	}
	if test := field(x, "test"); test != nil {
		what.ID = b.full(test)
	}
	i := slices.Index([]string{"passed", "failed", "not run"}, strings.ToLower(result.Show))
	result.Pill = "p-grey"
	if i >= 0 {
		result.Pill, l.listed[i] = testLooks[i].Pill, l.listed[i]+1
	}
	if i != 0 {
		l.open = true
	} else if field(x, "why") == nil {
		why = plain("")
	}
	l.rows = append(l.rows, trow{Cells: []cell{what, b.say(origin), result, why}})
}

// fold is one level as it opens and closes: closed only when everything in it passed.
func (b *builder) fold(l level) fold {
	f := fold{Name: l.name, Total: fmt.Sprint(l.count()), Title: strings.Join(l.runs, "; "), Open: l.open || !l.whole() || l.n[1]+l.n[2] > 0, Rows: l.rows, Notes: l.notes,
		Head: []string{b.t.f("col_what"), b.t.f("col_origin"), b.t.f("col_result"), b.t.f("col_why")}}
	if !l.whole() {
		f.Total = b.t.f("not_recorded")
	}
	for i, n := range l.n {
		switch {
		case !l.known[i] && n > 0:
			f.Counts = append(f.Counts, cell{Show: b.t.f("rest_unknown", n, b.t.f("col_"+testKeys[i])), Tone: testLooks[i].Tone})
		case !l.known[i]:
			f.Counts = append(f.Counts, cell{Show: b.t.f("col_"+testKeys[i]) + " " + b.t.f("not_recorded"), Tone: testLooks[i].Tone})
		case i == 0 || n > 0:
			f.Counts = append(f.Counts, cell{Show: fmt.Sprintf("%d %s", n, b.t.f("col_"+testKeys[i])), Tone: testLooks[i].Tone})
		}
	}
	f.Notes = append(f.Notes, b.unlisted(l)...)
	return f
}

// differs: a level's list holds more failed or not run tests than the level counts.
func (l level) differs() bool {
	return l.known[1] && int64(l.listed[1]) > l.n[1] || l.known[2] && int64(l.listed[2]) > l.n[2]
}

// unlisted is what a level's list and its counts do not agree on: more failures listed than counted, and the tests counted
// but not listed.
func (b *builder) unlisted(l level) (notes []string) {
	if l.differs() {
		notes = []string{b.t.f("counts_differ")}
	}
	key, more := "more_passed", l.n[0]-int64(l.listed[0])
	if int64(l.listed[1]) < l.n[1] || int64(l.listed[2]) < l.n[2] {
		key, more = "more", l.count()-int64(len(l.rows))
	}
	if l.whole() && more > 0 {
		notes = append(notes, b.t.f(key, more))
	}
	return notes
}

// levels are the `tests` entries by the level's shown word, in the pyramid's order, highest first.
func (b *builder) levels(entries []any) (out []level) {
	for _, e := range entries {
		name := b.full(field(e, "level"))
		at := slices.IndexFunc(out, func(l level) bool { return l.name == name })
		if at < 0 {
			at = len(out)
			out = append(out, level{name: name, step: len(b.c.Scales["level"].Words), known: [3]bool{true, true, true}})
		}
		b.add(&out[at], e)
	}
	slices.SortStableFunc(out, func(x, y level) int { return cmp.Compare(x.step, y.step) })
	return out
}

// tests is the levels and the three sums of one request; it draws the traffic light and the pyramid into t when every count
// is a whole number and they are not all 0: a picture over a count nobody recorded would show it as 0.
func (b *builder) tests(t *tab, save jsonFile) (table tbl, sums []cell, rate card) {
	entries, instead, _ := b.list(save, "tests")
	table = tbl{Title: b.t.f("part_tests")}
	if instead != "" {
		table.Notes = []string{instead}
	}
	levels := b.levels(entries)
	total := level{known: [3]bool{true, true, true}}
	for _, l := range levels {
		table.Folds = append(table.Folds, b.fold(l))
		for i := range total.n {
			total.n[i] += l.n[i]
			total.known[i] = total.known[i] && l.known[i]
		}
	}
	for i := range testKeys {
		n := fmt.Sprint(total.n[i])
		if !total.known[i] {
			n = b.t.f("not_recorded")
		}
		sums = append(sums, plain(cmp.Or(instead, n)))
	}
	rate = card{Label: b.t.f("card_rate"), Values: plains(b.t.f("not_recorded")), Class: "a0"}
	if total.count() > 0 && total.whole() { // never a 0 % over a count nobody recorded
		b.draw(t, total, levels)
		if !slices.ContainsFunc(levels, level.differs) {
			rate.Values = plains(percent(total.n[0], total.count()), b.t.f("rate_of", total.n[0], total.count()))
		}
	}
	return table, sums, rate
}

// tally is one card's count, a of b, over the lines whose numbers it needs hold.
type tally struct {
	a, b  int64
	lines int
}

func (t *tally) add(holds bool, a, b int64) {
	if holds {
		t.a, t.b, t.lines = t.a+a, t.b+b, t.lines+1
	}
}

// runRates are the cards of the launches the agents wrote down (spec 20261224-run-metrics).
func (b *builder) runRates(id string) (card, card, card) {
	first, again, flaky, lines, err := b.launches(id)
	return b.runCard("card_first", "rate_of", first, lines, err), b.runCard("card_again", "rate_runs", again, lines, err),
		b.runCard("card_flaky", "rate_of", flaky, lines, err)
}

// launches counts a request's runs.jsonl, one launch a line: the one reading of the cards and of the trend. The file's
// text is counted and never shown; a torn line holds no number.
func (b *builder) launches(id string) (first, again, flaky tally, lines int, err error) {
	data, err := b.s.ReadBounded("free/"+id+"/runs.jsonl", journal.MaxRecord)
	both := map[string]bool{}
	for line := range strings.SplitSeq(strings.TrimPrefix(string(data), "\ufeff"), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		lines++
		var r map[string]any
		if json.Unmarshal([]byte(line), &r) != nil {
			continue
		}
		ran, okRan := journal.Count(r["ran"])
		n, ok := journal.Count(r["first"])
		ok = ok && okRan && n <= ran
		passed, okPassed := journal.Count(r["first_passed"])
		first.add(ok && okPassed && passed <= n, passed, n)
		dup, okDup := journal.Count(r["again"])
		purpose, okPurpose := r["on_purpose"].(bool)
		if purpose {
			dup, okDup = 0, true
		}
		again.add(okRan && okPurpose && okDup && dup <= ran, dup, ran)
		names, listed := r["both"].([]any)
		addNames(both, names)
		flaky.add(ok && listed, 0, n) // a list nobody wrote is not a list of none
	}
	flaky.a = int64(len(both))
	return first, again, flaky, lines, err
}

func addNames(to map[string]bool, names []any) {
	for _, v := range names {
		if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
			to[strings.TrimSpace(s)] = true
		}
	}
}

// runCard is a tally as a card; a divisor of 0, or a part above the whole, is "not recorded".
func (b *builder) runCard(label, of string, t tally, lines int, err error) card {
	c := card{Label: b.t.f(label), Values: plains(b.t.f("not_recorded")), Class: "a0"}
	switch {
	case err != nil:
		c.Values = plains(b.why(err))
	case t.b > 0 && t.a <= t.b:
		second := b.t.f(of, t.a, t.b)
		if t.lines < lines {
			second += b.t.f("not_counted", lines-t.lines, lines)
		}
		c.Values = plains(percent(t.a, t.b), second)
	}
	return c
}

// percent is n of all to two places; 0 % is said of none of them only, 100 % of all.
func percent(n, all int64) string {
	share := math.Round(10000*float64(n)/float64(all)) / 100
	if n > 0 && n < all {
		share = min(max(share, 0.01), 99.99)
	}
	return strconv.FormatFloat(share, 'f', -1, 64) + " %"
}

// shares is the old page's traffic light: a circle of radius 47, a part that is not 0 never under 1.2 percent of it (one
// failed test beside thousands is still seen), the longest giving up what the small ones took.
func (b *builder) shares(total level) (out []share) {
	const around, least = 295.31, 295.31 * 0.012
	all, took, longest := float64(total.count()), 0.0, 0.0
	for _, n := range total.n {
		if part := around * float64(n) / all; n > 0 {
			took, longest = took+max(0, least-part), max(longest, part)
		}
	}
	done := 0.0
	for _, i := range drawn {
		s := share{Tone: testLooks[i].Tone, Legend: fmt.Sprintf("%d %s", total.n[i], b.t.f("col_"+testKeys[i]))}
		if part := around * float64(total.n[i]) / all; part > 0 {
			switch {
			case part < least:
				part = least
			case part == longest:
				part = max(least, part-took)
			}
			s.Len, s.Rest, s.Offset = fmt.Sprintf("%.2f", part), fmt.Sprintf("%.2f", around-part), fmt.Sprintf("%.2f", around/4-done)
			done += part
		}
		out = append(out, s)
	}
	return out
}

// draw is the traffic light and the pyramid. The pyramid is the old one of the story block (width 300, tier 22, gap 8),
// moved 40 to the right so that a level's name never runs under its tier.
func (b *builder) draw(t *tab, total level, levels []level) {
	levels = slices.DeleteFunc(slices.Clone(levels), func(l level) bool { return l.count() == 0 }) // no empty tier, as on the old page
	var most int64
	for _, l := range levels {
		most = max(most, l.count())
	}
	height := 30*len(levels) + 8
	t.Pyramid = &pyramid{Light: b.t.f("title_light"), Title: b.t.f("title_pyramid"), Unit: b.t.f("centre_tests"), Total: total.count(),
		Ring: b.shares(total), Height: height, Outline: fmt.Sprintf("M 210 4 L 118 %d M 242 4 L 334 %d", height-6, height-6)}
	for i, l := range levels {
		t.Pyramid.Tiers = append(t.Pyramid.Tiers, tierOf(l, 6+30*i, most))
	}
}

// tierOf is a level's name and its rounded segments centred on the pyramid's axis; a count stands inside a segment wider
// than 16 and than 8 a digit.
func tierOf(l level, y int, most int64) tier {
	const axis, widest, narrowest = 226.0, 210.0, 28.0
	t := tier{Name: l.name, Size: 11, Lines: lines(l.name, y)}
	if len(t.Lines) > 1 {
		t.Size = 10
	}
	all := l.count()
	width := max(narrowest, widest*float64(all)/float64(most))
	x := axis - width/2
	for _, i := range drawn {
		if l.n[i] == 0 {
			continue
		}
		w := max(3, width*float64(l.n[i])/float64(all))
		s := segment{Tone: testLooks[i].Tone, X: fmt.Sprintf("%.1f", x), W: fmt.Sprintf("%.1f", w), Y: y, Mid: fmt.Sprintf("%.1f", x+w/2), Base: y + 15}
		if n := fmt.Sprint(l.n[i]); w > float64(max(16, 8*len(n))) {
			s.Count = n
		}
		t.Segs, x = append(t.Segs, s), x+w
	}
	return t
}

// lines is a tier's name beside it: over 18 characters on two lines, cut at the space nearest the middle when there is one.
func lines(name string, y int) []svgText {
	const most = 18
	r := []rune(name)
	if len(r) <= most {
		return []svgText{{y + 15, name}}
	}
	mid := len(r) / 2
	cut, near := mid, len(r)
	for i, c := range r {
		if d := max(i-mid, mid-i); c == ' ' && d < near {
			cut, near = i, d
		}
	}
	return []svgText{{y + 9, short(string(r[:cut]), most)}, {y + 21, short(strings.TrimSpace(string(r[cut:])), most)}}
}

// bugCells are a defect's number (its file in the title), title, severity, finder (`check:1` reads "checker 1") and
// confirmation.
func (b *builder) bugCells(d any) []cell {
	number := b.say(field(d, "id"))
	number.Title = knowledge.OneLine(b.s, field(d, "file"))
	severity := b.say(field(d, "severity"))
	severity.Square = square(b.graveness(d))
	found := b.say(field(d, "found_by"))
	if k, ok := strings.CutPrefix(found.Show, "check:"); ok {
		found = plain(b.t.f("checker", k))
	}
	return []cell{number, b.say(field(d, "title")), severity, found, b.say(field(d, "confirmed"))}
}

// bug is one place's rows over the project, or one row that joins no other.
type bug struct {
	file, anchor string   // the place below the project and its `#anchor`; no file: joins no other
	rows         []defect // those of the newest request that names it
	finders      []string // of the oldest
	requests     []string // newest first
}

type defect struct {
	d     any
	gone  bool
	place *bug // set for a row the table shows
}

// bugList joins the defects by place, requests given newest first; the ticket takes no part.
type bugList struct {
	bugs    []*bug
	alone   bool // some row joins no other
	unknown int  // requests whose list of defects was not read
}

// placed reads the file a defect names, once: its path below the project and its anchor, and whether it is gone. file is empty
// for a row that joins no other: no file, a folder, one outside the project, or one in a request's own folder, which no other
// request can name.
func (b *builder) placed(d any) (file, anchor string, gone bool) {
	name, _ := field(d, "file").(string)
	p, inside, ok := paths.Place(b.s.Project, name)
	if !ok || !inside {
		return "", "", false
	}
	info, statErr := os.Stat(p)
	gone = errors.Is(statErr, fs.ErrNotExist)
	_, own, ownErr := paths.Rel(filepath.Join(b.s.Work, "free"), p)
	file, _, err := paths.Rel(b.s.Project, p)
	if own || ownErr != nil || err != nil || statErr == nil && info.IsDir() {
		return "", "", gone
	}
	_, anchor, _ = strings.Cut(strings.TrimSpace(name), "#")
	return file, anchor, gone
}

func (l *bugList) add(b *builder, id string, defects []any, found bool) {
	if !found {
		l.unknown++
	}
	for _, d := range defects {
		file, anchor, gone := b.placed(d)
		i := slices.IndexFunc(l.bugs, func(x *bug) bool { return file != "" && paths.Same(x.file, file) && x.anchor == anchor })
		if i < 0 {
			i = len(l.bugs)
			l.bugs, l.alone = append(l.bugs, &bug{file: file, anchor: anchor}), l.alone || file == ""
		}
		x := l.bugs[i]
		if !slices.Contains(x.requests, id) {
			x.requests, x.finders = append(x.requests, id), nil
		}
		if len(x.requests) == 1 {
			x.rows = append(x.rows, defect{d: d, gone: gone})
		}
		x.finders = addOnce(x.finders, b.bugCells(d)[3].Show)
	}
}

// split is the joined rows whose file is there, gravest first, and the count of those whose file is gone.
func (b *builder) split(l bugList) (shown []defect, gone int) {
	for _, x := range l.bugs {
		for _, r := range x.rows {
			if r.gone {
				gone++
				continue
			}
			r.place = x
			shown = append(shown, r)
		}
	}
	slices.SortStableFunc(shown, func(x, y defect) int { return cmp.Compare(b.graveness(x.d), b.graveness(y.d)) })
	return shown, gone
}

// bugTable is the card and the table of every bug of the project once, gravest first; rows whose file is gone are one line.
// With a list not read, both say for how many requests, and "none recorded" is said of read lists with nothing gone only.
func (b *builder) bugTable(l bugList) (card, tbl) {
	shown, gone := b.split(l)
	var rows []trow
	var defects []any
	for _, r := range shown {
		x, cells := r.place, b.bugCells(r.d)
		if len(x.requests) > 1 {
			cells[3] = plain(strings.Join(x.finders, ", "))
		}
		rows, defects = append(rows, trow{Cells: append(cells, plain(strings.Join(x.requests, ", ")))}), append(defects, r.d)
	}
	values, marks := plains(fmt.Sprint(len(rows))), plains("0") // "0" stays in the summary when every file is gone
	if len(rows) > 0 {
		marks = b.severities(defects)
		values = append(values, marks...)
	}
	count := card{Label: b.t.f("card_bugs"), Values: values, Class: "a3"}
	var notes []string
	switch {
	case l.unknown > 0:
		word := b.t.f("unknown_for", l.unknown)
		if len(rows) == 0 {
			count.Values, marks = plains(b.t.f("not_recorded")), plains(b.t.f("not_recorded"))
		}
		count.Values, notes = append(count.Values, plain(word)), []string{word}
	case len(rows) == 0 && gone == 0:
		marks = plains(b.t.f("none_recorded"))
	}
	if l.alone {
		notes = append(notes, b.t.f("may_repeat"))
	}
	if gone > 0 {
		notes = append(notes, b.t.f("gone", gone))
	}
	table := b.bugFold("part_project_bugs", marks, rows, "col_number", "col_title", "col_severity", "col_found_by", "col_confirmed", "col_named_by")
	table.Folds[0].Notes = notes
	return count, table
}
