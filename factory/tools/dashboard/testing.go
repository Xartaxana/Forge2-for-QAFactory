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
	"factory/tools/local"
	"factory/tools/paths"
)

// cellRunes is where a cell is cut; its title holds the whole text.
const cellRunes = 200

// The three counts of a tests row and their colours: passed green, failed red, not run amber.
var (
	testKeys    = [3]string{"passed", "failed", "not_run"}
	testClasses = [3]string{"a1", "a3", "a2"}
)

// bar is one level of the pyramid: its width by count, its segments by result (an arc's Len is the segment's weight).
type bar struct {
	Label, Width string
	Arcs         []arc
}

// jsonFile is one JSON file of a request: its object, or the error that kept it.
type jsonFile struct {
	doc map[string]any
	err error
}

// lack says why a record's list gives no entry: a list that was read, empty or not, is none of the two.
type lack int

const (
	readList lack = iota
	noList
	badList
)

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

func (b *builder) read(id, file string) jsonFile {
	data, err := b.s.ReadBounded("free/"+id+"/"+file, journal.MaxRecord)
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

// list is a record's list under key: its entries, or the words that stand in their place and why.
func (b *builder) list(r jsonFile, key string) (entries []any, instead string, found lack) {
	v := r.doc[key]
	l, ok := v.([]any)
	switch {
	case errors.Is(r.err, fs.ErrNotExist) || r.err == nil && v == nil:
		return nil, b.t.f("not_recorded"), noList
	case r.err != nil:
		return nil, b.why(r.err), badList
	case !ok:
		return nil, b.t.f("cannot_read", b.t.f("not_list", key)), badList
	case len(l) == 0:
		return nil, b.t.f("none_recorded"), readList
	}
	return l, "", readList
}

// full is a record's value as one line of data text, redacted and not cut; no value is "not recorded".
func (b *builder) full(v any) string {
	var s string
	switch x := v.(type) {
	case nil:
	case float64:
		s = strconv.FormatFloat(x, 'f', -1, 64)
	default:
		s = fmt.Sprint(x)
	}
	if s = strings.Join(strings.Fields(b.s.RedactText(s)), " "); s == "" {
		return b.t.f("not_recorded")
	}
	return s
}

// say is full as a table cell: cut, with the whole text in its title.
func (b *builder) say(v any) cell {
	s := b.full(v)
	if utf8.RuneCountInString(s) > cellRunes {
		return cell{string([]rune(s)[:cellRunes]) + "...", s}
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
func (b *builder) state(id string) string {
	rs, bad, err := journal.StageRows(b.s, id)
	switch {
	case err != nil:
		return b.why(err)
	case bad > 0:
		return b.t.f("cannot_read", b.t.f("bad_line", bad))
	}
	for _, r := range slices.Backward(rs) {
		if kind, _ := r["kind"].(string); slices.Contains(journal.StateKinds, kind) {
			return b.t.f("state_" + kind)
		}
	}
	return b.t.f("state_running")
}

// testing is the Testing view: a tab for all requests, then one per request that tested the product, newest first.
func (b *builder) testing() view {
	all := tab{Label: b.t.f("tab_all"), Notes: slices.Clone(b.cap.Warnings)}
	if len(b.cap.Spans) == 0 && len(all.Notes) > 0 { // no readable journal: a count of 0 would not be a known 0
		return view{ID: "testing", Tabs: []tab{all}}
	}
	var tabs []tab
	var rows []trow
	var bugs bugList
	var didNot, onboarding, noPlan int
	for _, sp := range slices.Backward(b.cap.Spans) {
		id := sp.Journal.ID
		plan := b.read(id, "plan.json")
		_, err := b.s.ReadBounded("free/"+id+"/onboard.json", journal.MaxRecord)
		switch {
		case !errors.Is(err, fs.ErrNotExist):
			onboarding++
		case plan.err != nil:
			noPlan++
		case plan.doc["tests_product"] != true:
			didNot++
		default:
			t, row, defects, found := b.requestTab(sp.Journal, plan)
			tabs, rows = append(tabs, t), append(rows, trow{Cells: row})
			bugs.add(b, id, defects, found)
		}
	}
	count, project := b.bugTable(bugs)
	all.Cards = []card{{Label: b.t.f("card_tested"), Values: plains(fmt.Sprint(len(rows))), Class: "a0"}, count}
	var apart []string
	for i, n := range []int{didNot, onboarding, noPlan} {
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

// requestTab is one request's tab, its row on the All tab and its recorded defects.
func (b *builder) requestTab(r journal.Request, plan jsonFile) (t tab, row []cell, defects []any, found lack) {
	save, work := b.read(r.ID, "save.json"), b.read(r.ID, "work.json")
	words, err := journal.FirstWords(b.s, r.ID)
	if err != nil {
		words = b.why(err)
	}
	t = tab{Label: b.full(r.Ticket) + " \u00b7 " + r.ID, Notes: []string{b.t.f("asked", b.full(words))}}
	v := save.doc["verdict"]
	verdict := []cell{b.say(v)} // the word, then why when the verdict gives one
	switch m, object := v.(map[string]any); {
	case save.err != nil:
		verdict[0] = plain(b.why(save.err))
	case v == nil:
		verdict[0] = plain(b.t.f("no_verdict"))
	case object:
		verdict = []cell{b.say(m["word"]), plain(b.full(m["why"]))}
	}
	tests, sums := b.tests(&t, save)
	checked := b.checked(r.ID, plan, work)

	defects, instead, found := b.list(save, "defects")
	var rows []trow
	for _, d := range defects {
		rows = append(rows, trow{Cells: append(b.bugCells(d), b.say(field(d, "file")))})
	}
	bugs := b.part("part_bugs", instead, rows, "col_title", "col_severity", "col_found_by", "col_confirmed", "col_file")
	bugCount := plain(cmp.Or(instead, fmt.Sprint(len(defects))))

	left, instead, lacking := b.list(save, "not_checked")
	if answer := save.doc["answer"]; answer != nil && lacking == noList {
		instead = b.t.f("see_answer", b.full(answer))
	}
	rows = nil
	for _, n := range left {
		rows = append(rows, trow{Cells: plains(b.full(field(n, "what")), b.full(field(n, "why")), b.full(field(n, "waits_for")))})
	}
	notChecked := b.part("part_not_checked", instead, rows, "col_what", "col_why", "col_waits_for")

	last := save // the last stage's file of the route: the first that reads, as the end print takes its questions
	for _, x := range []jsonFile{work, plan} {
		if errors.Is(last.err, fs.ErrNotExist) && x.err == nil { // a broken file says so, it is not passed over
			last = x
		}
	}
	questions, instead, _ := b.list(last, "questions_open")
	asked := plain(cmp.Or(instead, fmt.Sprint(len(questions))))
	open := tbl{Title: b.t.f("col_questions")}
	if instead != "" {
		open.Notes = []string{instead}
	}
	for _, q := range questions {
		open.Text = append(open.Text, b.full(q))
	}
	t.Cards = []card{{Label: b.t.f("col_verdict"), Values: verdict, Class: "a0", Long: utf8.RuneCountInString(verdict[0].Show) > longValue},
		{Label: b.t.f("col_questions"), Values: []cell{asked}, Class: "a2"}}
	t.Tables = []tbl{checked, bugs, tests, notChecked, open}
	row = slices.Concat([]cell{b.say(words), plain(r.ID), b.say(r.Ticket), plain(b.state(r.ID)), verdict[0], bugCount}, sums, []cell{asked})
	return t, row, defects, found
}

// level is the counts of one level of the tests, or of all of them: passed, failed, not run.
type level struct {
	name string
	n    [3]int64
}

func (l level) count() int64 { return l.n[0] + l.n[1] + l.n[2] }

// tally adds one entry's counts to its level; a count that is not a whole number leaves that sum unknown.
func tally(e any, l *level, known *[3]bool) {
	for i, k := range testKeys {
		n, ok := field(e, k).(float64)
		if ok = ok && n >= 0 && n <= 1e9 && n == math.Trunc(n); ok {
			l.n[i] += int64(n)
		}
		known[i] = known[i] && ok
	}
}

// tests is the table by level and the three sums of one request; it draws the traffic light and the pyramid into t when every
// count is a whole number and they are not all 0: a picture over a count nobody recorded would show it as 0.
func (b *builder) tests(t *tab, save jsonFile) (table tbl, sums []cell) {
	entries, instead, _ := b.list(save, "tests")
	var rows []trow
	var levels []level
	known := [3]bool{true, true, true}
	for _, e := range entries {
		name := b.full(field(e, "level"))
		at := slices.IndexFunc(levels, func(l level) bool { return l.name == name })
		if at < 0 {
			at = len(levels)
			levels = append(levels, level{name: name})
		}
		cells := []cell{b.say(field(e, "level")), b.say(field(e, "origin"))}
		for _, k := range testKeys {
			cells = append(cells, b.say(field(e, k)))
		}
		tally(e, &levels[at], &known)
		rows = append(rows, trow{Cells: append(cells, b.say(field(e, "run")))})
	}
	table = b.part("part_tests", instead, rows, "col_level", "col_origin", "col_passed", "col_failed", "col_not_run", "col_run")
	var total level
	for _, l := range levels {
		for i := range total.n {
			total.n[i] += l.n[i]
		}
	}
	for i := range testKeys {
		n := fmt.Sprint(total.n[i])
		if !known[i] {
			n = b.t.f("not_recorded")
		}
		sums = append(sums, plain(cmp.Or(instead, n)))
	}
	if total.count() > 0 && known == [3]bool{true, true, true} {
		b.draw(t, total, levels)
	}
	return table, sums
}

// seen is tenths for a drawn part: a part above 0 is at least 1.0, so that one failed test beside thousands is still there.
func seen(part, whole int64) int64 {
	if part > 0 {
		return max(tenths(part, whole), 10)
	}
	return 0
}

// draw is the traffic light and the pyramid: the last level of the record, the highest, on top.
func (b *builder) draw(t *tab, total level, levels []level) {
	word := func(i int, n int64) string { return fmt.Sprintf("%s %d", b.t.f("col_"+testKeys[i]), n) }
	all := total.count()
	t.Donut = &donut{Label: b.t.f("tests_donut"), Centre: fmt.Sprint(all)}
	var done, most int64
	for i, n := range total.n {
		part := seen(n, all)
		t.Donut.Arcs = append(t.Donut.Arcs, arc{testClasses[i], word(i, n), pct(part), pct(1000 - part), "-" + pct(done)})
		done += part
	}
	for _, l := range levels {
		most = max(most, l.count())
	}
	for _, l := range slices.Backward(levels) {
		row := bar{Label: l.name + ": " + word(0, l.n[0]) + ", " + word(1, l.n[1]) + ", " + word(2, l.n[2]), Width: pct(seen(l.count(), most))}
		for i, n := range l.n {
			row.Arcs = append(row.Arcs, arc{Class: testClasses[i], Len: fmt.Sprint(n)})
		}
		t.Bars = append(t.Bars, row)
	}
}

// tester is one column of the checked table: who, and the entries of their account.
type tester struct {
	name    string
	entries []map[string]any
}

// testers are the executor (work.json) and each checker the plan names (its file's targets block), with the notes of those
// whose account cannot be read.
func (b *builder) testers(id string, plan, work jsonFile) (out []tester, notes []string) {
	add := func(name string, account any, err error) {
		es, ok := journal.AccountEntries(account)
		switch {
		case err != nil:
			notes = append(notes, name+": "+b.why(err))
		case !ok:
			notes = append(notes, name+": "+b.t.f("cannot_read", b.t.f("no_account")))
		}
		out = append(out, tester{name, es})
	}
	add(b.t.f("executor"), work.doc["targets"], work.err)
	checks, instead, found := b.list(plan, "checks")
	if found == badList {
		notes = append(notes, instead)
	}
	for k := range checks {
		data, err := b.s.ReadBounded(fmt.Sprintf("free/%s/checks/%d.md", id, k+1), journal.MaxRecord)
		account, _ := journal.NamedBlock(data, "targets")
		add(b.t.f("checker", fmt.Sprint(k+1)), account, err)
	}
	return out, notes
}

// target is one row of the checked table.
type target struct {
	name   string
	weight any
}

// targets are the plan's, then those only a tester names; broken says the plan's list cannot be read.
func (b *builder) targets(plan jsonFile, testers []tester) (out []target, broken string) {
	listed, instead, found := b.list(plan, "targets")
	if found == badList {
		broken = instead
	}
	for _, t := range listed {
		name, _ := field(t, "name").(string)
		out = append(out, target{name, field(t, "weight")})
	}
	for _, who := range testers {
		for _, e := range who.entries {
			name, _ := e["target"].(string)
			if strings.TrimSpace(name) != "" && !slices.ContainsFunc(out, func(t target) bool { return journal.SameTarget(t.name, name) }) {
				out = append(out, target{name, b.t.f("added")})
			}
		}
	}
	return out, broken
}

// looks is a tester's cell for a target and, when their entry gives one, the reason it was not looked at. Of several entries
// for a target the first that is a look counts, as the gate accepts any.
func (b *builder) looks(who tester, name string) (looks cell, reason string) {
	named := func(e map[string]any) bool {
		other, _ := e["target"].(string)
		return journal.SameTarget(other, name)
	}
	i := slices.IndexFunc(who.entries, func(e map[string]any) bool { return named(e) && journal.Looked(e) })
	if i < 0 {
		i = slices.IndexFunc(who.entries, named)
	}
	if i < 0 {
		return plain("-"), ""
	}
	looks = plain("-")
	if journal.Looked(who.entries[i]) {
		looks = b.say(who.entries[i]["looks"])
	}
	if why, _ := who.entries[i]["not_looked"].(string); strings.TrimSpace(why) != "" {
		reason = who.name + ": " + b.full(why)
	}
	return looks, reason
}

// checked is a row per target; under a row, why a tester did not look.
func (b *builder) checked(id string, plan, work jsonFile) tbl {
	testers, notes := b.testers(id, plan, work)
	names, broken := b.targets(plan, testers)
	if broken != "" {
		notes = append(notes, broken)
	}
	head := []string{b.t.f("col_target"), b.t.f("col_weight")}
	for _, who := range testers {
		head = append(head, who.name)
	}
	table := tbl{Title: b.t.f("part_checked"), Notes: notes, Head: head}
	for _, t := range names {
		cells := []cell{b.say(t.name), b.say(t.weight)}
		var reasons []string
		for _, who := range testers {
			looks, reason := b.looks(who, t.name)
			cells = append(cells, looks)
			if reason != "" {
				reasons = append(reasons, reason)
			}
		}
		table.Rows = append(table.Rows, trow{Cells: cells})
		if len(reasons) > 0 {
			table.Rows = append(table.Rows, trow{Cells: plains(strings.Join(reasons, "; ")), Sub: true, Wide: true})
		}
	}
	if len(table.Rows) == 0 {
		table.Head = nil
		if broken == "" {
			table.Notes = append(notes, b.t.f("no_targets"))
		}
	}
	return table
}

// bugCells are a defect's title, severity, finder (`check:1` reads "checker 1") and confirmation.
func (b *builder) bugCells(d any) []cell {
	found := b.say(field(d, "found_by"))
	if k, ok := strings.CutPrefix(found.Show, "check:"); ok {
		found = plain(b.t.f("checker", k))
	}
	return []cell{b.say(field(d, "title")), b.say(field(d, "severity")), found, b.say(field(d, "confirmed"))}
}

// bug is one place's rows over the project, or one row that joins no other.
type bug struct {
	file, anchor string   // the place below the project and its `#anchor`; no file: joins no other
	rows         []defect // those of the newest request that names it
	finders      []string // of the oldest
	requests     []string // newest first
}

type defect struct {
	d    any
	gone bool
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

func (l *bugList) add(b *builder, id string, defects []any, found lack) {
	if found != readList {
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
			x.rows = append(x.rows, defect{d, gone})
		}
		x.finders = addOnce(x.finders, b.bugCells(d)[2].Show)
	}
}

// bugTable is the card and the table of every bug of the project once; rows whose file is gone are one line. With a list not
// read, both say for how many requests, and "none recorded" is said of read lists with nothing gone only.
func (b *builder) bugTable(l bugList) (card, tbl) {
	var rows []trow
	gone := 0
	for _, x := range l.bugs {
		for _, r := range x.rows {
			if r.gone {
				gone++
				continue
			}
			cells := b.bugCells(r.d)
			if len(x.requests) > 1 {
				cells[2] = plain(strings.Join(x.finders, ", "))
			}
			rows = append(rows, trow{Cells: append(cells, plain(strings.Join(x.requests, ", ")), b.say(field(r.d, "file")))})
		}
	}
	count := card{Label: b.t.f("card_bugs"), Values: plains(fmt.Sprint(len(rows))), Class: "a3"}
	table := b.part("part_project_bugs", "", rows, "col_title", "col_severity", "col_found_by", "col_confirmed", "col_named_by", "col_file")
	table.Notes = nil
	switch {
	case l.unknown > 0:
		word := b.t.f("unknown_for", l.unknown)
		if len(rows) == 0 {
			count.Values = plains(b.t.f("not_recorded"))
		}
		count.Values, table.Notes = append(count.Values, plain(word)), []string{word}
	case len(rows) == 0 && gone == 0:
		table.Notes = []string{b.t.f("none_recorded")}
	}
	if l.alone {
		table.Notes = append(table.Notes, b.t.f("may_repeat"))
	}
	if gone > 0 {
		table.Notes = append(table.Notes, b.t.f("gone", gone))
	}
	return count, table
}
