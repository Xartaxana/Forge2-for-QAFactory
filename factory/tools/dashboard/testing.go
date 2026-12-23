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

// jsonFile is one JSON file of a request: its object, or why it cannot be read.
type jsonFile struct {
	doc map[string]any
	why string
}

// field is a key of a value that is an object; any other value has no key.
func field(v any, key string) any {
	m, _ := v.(map[string]any)
	return m[key]
}

func (b *builder) unreadableFile(err error) string {
	if errors.Is(err, fs.ErrNotExist) {
		return b.t.f("cannot_read", b.t.f("file_missing"))
	}
	return b.t.f("cannot_read", b.s.RedactText(local.Cause(err)))
}

func (b *builder) read(id, file string) jsonFile {
	data, err := b.s.ReadBounded("free/"+id+"/"+file, journal.MaxRecord)
	if err != nil {
		return jsonFile{why: b.unreadableFile(err)}
	}
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return jsonFile{why: b.t.f("cannot_read", b.t.f("not_json"))}
	}
	m, ok := v.(map[string]any)
	if !ok {
		return jsonFile{why: b.t.f("cannot_read", b.t.f("not_object"))}
	}
	return jsonFile{doc: m}
}

// list is a record's list under key: its entries, or the words that stand in their place.
func (b *builder) list(r jsonFile, key string) (entries []any, instead string) {
	v := r.doc[key]
	l, ok := v.([]any)
	switch {
	case r.why != "":
		return nil, r.why
	case v == nil:
		return nil, b.t.f("not_recorded")
	case !ok:
		return nil, b.t.f("cannot_read", b.t.f("not_list", key))
	case len(l) == 0:
		return nil, b.t.f("none_recorded")
	}
	return l, ""
}

// full is a record's value as one line of data text, redacted and not cut; no value is "not recorded".
func (b *builder) full(v any) string {
	var s string
	switch x := v.(type) {
	case nil:
	case string:
		s = x
	case float64:
		s = strconv.FormatFloat(x, 'f', -1, 64)
	default:
		data, err := json.Marshal(x)
		if err != nil {
			return b.t.f("cannot_read", err.Error())
		}
		s = string(data)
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

func (b *builder) labels(keys ...string) []string {
	for i, k := range keys {
		keys[i] = b.t.f(k)
	}
	return keys
}

// part is one titled table of a tab, or its title and the words that stand in its place.
func (b *builder) part(title, instead string, rows []trow, head ...string) tbl {
	if len(rows) == 0 {
		return tbl{Title: b.t.f(title), Notes: []string{instead}}
	}
	return tbl{Title: b.t.f(title), Head: b.labels(head...), Rows: rows}
}

// state is the request's state by the last state row of its stage record; none yet is open.
func (b *builder) state(id string) string {
	rs, bad, err := journal.StageRows(b.s, id)
	switch {
	case err != nil:
		return b.unreadableFile(err)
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
	all := tab{Label: b.t.f("tab_all")}
	v := view{ID: "testing"}
	if len(b.cap.Spans) == 0 && len(b.cap.Warnings) > 0 { // no readable journal: a count of 0 would not be a known 0
		all.Notes, v.Tabs = b.cap.Warnings, []tab{all}
		return v
	}
	var rows []trow
	var bugs bugList
	var didNot, onboarding, noPlan int
	spans := slices.Clone(b.cap.Spans)
	slices.Reverse(spans)
	for _, sp := range spans {
		id := sp.Journal.ID
		plan := b.read(id, "plan.json")
		_, err := b.s.ReadBounded("free/"+id+"/onboard.json", journal.MaxRecord)
		switch {
		case !errors.Is(err, fs.ErrNotExist):
			onboarding++
		case plan.why != "":
			noPlan++
		case plan.doc["tests_product"] != true:
			didNot++
		default:
			t, row, defects := b.requestTab(sp.Journal, plan)
			v.Tabs, rows = append(v.Tabs, t), append(rows, trow{Cells: row})
			bugs.add(b, id, defects)
		}
	}
	project := b.bugTable(bugs)
	all.Cards = []card{{Label: b.t.f("card_tested"), Values: plains(fmt.Sprint(len(rows))), Class: "a0"},
		{Label: b.t.f("card_bugs"), Values: plains(fmt.Sprint(len(project.Rows))), Class: "a3"}}
	all.Notes = []string{b.t.f("others", didNot, onboarding, noPlan)}
	all.Tables = []tbl{b.part("part_requests", b.t.f("none_tested"), rows, "col_request", "col_ticket", "col_state", "col_verdict",
		"col_bugs", "col_passed", "col_failed", "col_not_run", "col_questions"), project}
	v.Tabs = slices.Insert(v.Tabs, 0, all)
	return v
}

// requestTab is one request's tab, its row on the All tab and its recorded defects.
func (b *builder) requestTab(r journal.Request, plan jsonFile) (t tab, row []cell, defects []any) {
	save, work := b.read(r.ID, "save.json"), b.read(r.ID, "work.json")
	verdict, why := b.verdict(save)
	t = tab{Label: b.full(r.Ticket) + " \u00b7 " + r.ID, Notes: []string{b.t.f("verdict_line", verdict.Show)}}
	if why != "" {
		t.Notes = append(t.Notes, why)
	}
	tests, sums := b.tests(&t, save)
	checked := b.checked(r.ID, plan, work)

	defects, instead := b.list(save, "defects")
	var rows []trow
	for _, d := range defects {
		rows = append(rows, trow{Cells: append(b.bugCells(d), b.say(field(d, "file")))})
	}
	found := b.part("part_bugs", instead, rows, "col_title", "col_severity", "col_found_by", "col_confirmed", "col_file")
	bugCount := plain(cmp.Or(instead, fmt.Sprint(len(defects))))

	left, instead := b.list(save, "not_checked")
	if answer := save.doc["answer"]; answer != nil && instead == b.t.f("not_recorded") {
		instead = b.t.f("see_answer", b.full(answer))
	}
	rows = nil
	for _, n := range left {
		rows = append(rows, trow{Cells: plains(b.full(field(n, "what")), b.full(field(n, "why")), b.full(field(n, "waits_for")))})
	}
	notChecked := b.part("part_not_checked", instead, rows, "col_what", "col_why", "col_waits_for")

	last := save // the last stage's file of the route: the first that reads, as the end print takes its questions
	for _, x := range []jsonFile{work, plan} {
		if last.why == b.t.f("cannot_read", b.t.f("file_missing")) && x.why == "" { // a broken file says so, it is not passed over
			last = x
		}
	}
	questions, instead := b.list(last, "questions_open")
	open := tbl{Title: b.t.f("col_questions")}
	for _, q := range questions {
		open.Notes = append(open.Notes, b.full(q))
	}
	if instead != "" {
		open.Notes = []string{instead}
	}
	t.Tables = append(t.Tables, checked, found, tests, notChecked, open)
	row = slices.Concat([]cell{plain(r.ID), b.say(r.Ticket), plain(b.state(r.ID)), verdict, bugCount}, sums,
		[]cell{plain(cmp.Or(instead, fmt.Sprint(len(questions))))})
	return t, row, defects
}

func (b *builder) verdict(save jsonFile) (word cell, why string) {
	v := save.doc["verdict"]
	switch {
	case save.why != "":
		return plain(save.why), ""
	case v == nil:
		return plain(b.t.f("no_verdict")), ""
	}
	if _, ok := v.(map[string]any); !ok {
		return b.say(v), ""
	}
	return b.say(field(v, "word")), b.full(field(v, "why"))
}

// tests is the table by level and the three sums of one request; it draws the traffic light and the pyramid into t when every
// count is a whole number and they are not all 0: a picture over a count nobody recorded would show it as 0.
func (b *builder) tests(t *tab, save jsonFile) (table tbl, sums []cell) {
	entries, instead := b.list(save, "tests")
	var rows []trow
	var total [3]int64
	var known = [3]bool{true, true, true}
	var levels []string
	byLevel := map[string]*[3]int64{}
	for _, e := range entries {
		level := b.full(field(e, "level"))
		if byLevel[level] == nil {
			levels, byLevel[level] = append(levels, level), &[3]int64{}
		}
		cells := []cell{b.say(field(e, "level")), b.say(field(e, "origin"))}
		for i, k := range testKeys {
			n, ok := field(e, k).(float64)
			if ok = ok && n >= 0 && n <= 1e9 && n == math.Trunc(n); ok {
				total[i], byLevel[level][i] = total[i]+int64(n), byLevel[level][i]+int64(n)
			}
			known[i] = known[i] && ok
			cells = append(cells, b.say(field(e, k)))
		}
		rows = append(rows, trow{Cells: append(cells, b.say(field(e, "run")))})
	}
	table = b.part("part_tests", instead, rows, "col_level", "col_origin", "col_passed", "col_failed", "col_not_run", "col_run")
	for i := range testKeys {
		n := fmt.Sprint(total[i])
		if !known[i] {
			n = b.t.f("not_recorded")
		}
		sums = append(sums, plain(cmp.Or(instead, n)))
	}
	if all := total[0] + total[1] + total[2]; all > 0 && known == [3]bool{true, true, true} {
		b.draw(t, all, total, levels, byLevel)
	}
	return table, sums
}

func (b *builder) draw(t *tab, all int64, total [3]int64, levels []string, byLevel map[string]*[3]int64) {
	word := func(i int, n int64) string { return fmt.Sprintf("%s %d", b.t.f("col_"+testKeys[i]), n) }
	t.Donut = &donut{Label: b.t.f("tests_donut"), Centre: fmt.Sprint(all)}
	var done, most int64
	for i := range testKeys {
		part := tenths(total[i], all)
		t.Donut.Arcs = append(t.Donut.Arcs, arc{testClasses[i], word(i, total[i]), pct(part), pct(1000 - part), "-" + pct(done)})
		done += part
	}
	for _, l := range levels {
		most = max(most, byLevel[l][0]+byLevel[l][1]+byLevel[l][2])
	}
	for _, l := range levels {
		n := byLevel[l]
		row := bar{Label: l + ": " + word(0, n[0]) + ", " + word(1, n[1]) + ", " + word(2, n[2]), Width: pct(tenths(n[0]+n[1]+n[2], most))}
		for i := range testKeys {
			row.Arcs = append(row.Arcs, arc{Class: testClasses[i], Len: fmt.Sprint(n[i])})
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
	add := func(name string, account any, why string) {
		es, ok := journal.AccountEntries(account)
		if why == "" && !ok {
			why = b.t.f("cannot_read", b.t.f("no_account"))
		}
		if why != "" {
			notes = append(notes, name+": "+why)
		}
		out = append(out, tester{name, es})
	}
	add(b.t.f("executor"), work.doc["targets"], work.why)
	checks, _ := plan.doc["checks"].([]any)
	for k := range checks {
		data, err := b.s.ReadBounded(fmt.Sprintf("free/%s/checks/%d.md", id, k+1), journal.MaxRecord)
		why := ""
		if err != nil {
			why = b.unreadableFile(err)
		}
		account, _ := journal.NamedBlock(data, "targets")
		add(b.t.f("checker", fmt.Sprint(k+1)), account, why)
	}
	return out, notes
}

// target is one row of the checked table.
type target struct {
	name   string
	weight any
}

// targets are the plan's, then those only a tester names; instead stands for the plan's list when it gives none.
func (b *builder) targets(plan jsonFile, testers []tester) (out []target, instead string) {
	listed, instead := b.list(plan, "targets")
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
	return out, instead
}

// looks is a tester's cell for a target and, when their entry gives one, the reason it was not looked at.
func (b *builder) looks(who tester, name string) (looks cell, reason string) {
	i := slices.IndexFunc(who.entries, func(e map[string]any) bool {
		other, _ := e["target"].(string)
		return journal.SameTarget(other, name)
	})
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
	names, instead := b.targets(plan, testers)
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
		if instead == b.t.f("not_recorded") || instead == b.t.f("none_recorded") {
			instead = b.t.f("no_targets")
		}
		table.Head, table.Notes = nil, append(notes, instead)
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

// bug is one file's rows over the project, or one row that joins no other.
type bug struct {
	rows     []any    // those of the newest request that names the file
	finders  []string // of the oldest
	requests []string // newest first
}

// bugList joins the defects by file, requests given newest first; the ticket takes no part.
type bugList struct {
	bugs   []*bug
	byFile map[string]*bug
	alone  bool // some row joins no other
}

// defectFile is the file a defect names, on disk; ok is false for no file or one outside the project.
func (b *builder) defectFile(d any) (p string, ok bool) {
	name, _ := field(d, "file").(string)
	p, inside, ok := paths.Place(b.s.Project, name)
	return p, name != "" && inside && ok
}

func (l *bugList) add(b *builder, id string, defects []any) {
	if l.byFile == nil {
		l.byFile = map[string]*bug{}
	}
	for _, d := range defects {
		p, ok := b.defectFile(d)
		_, own, err := paths.Rel(filepath.Join(b.s.Work, "free"), p)
		joins := ok && err == nil && !own // a file in a request's own folder can never be named by another request
		x := l.byFile[p]
		if x == nil || !joins {
			x = &bug{}
			l.bugs = append(l.bugs, x)
			if joins {
				l.byFile[p] = x
			} else {
				l.alone = true
			}
		}
		if !slices.Contains(x.requests, id) {
			x.requests, x.finders = append(x.requests, id), nil
		}
		if len(x.requests) == 1 {
			x.rows = append(x.rows, d)
		}
		x.finders = addOnce(x.finders, b.bugCells(d)[2].Show)
	}
}

// fileGone is a defect that names a file of the project which is not there.
func (b *builder) fileGone(d any) bool {
	p, ok := b.defectFile(d)
	if !ok {
		return false
	}
	info, err := os.Stat(p)
	return err != nil || info.IsDir()
}

// bugTable is every bug of the project once; rows whose file is gone are one line.
func (b *builder) bugTable(l bugList) tbl {
	var rows []trow
	gone := 0
	for _, x := range l.bugs {
		for _, d := range x.rows {
			if b.fileGone(d) {
				gone++
				continue
			}
			cells := b.bugCells(d)
			if len(x.requests) > 1 {
				cells[2] = plain(strings.Join(x.finders, ", "))
			}
			rows = append(rows, trow{Cells: append(cells, plain(strings.Join(x.requests, ", ")), b.say(field(d, "file")))})
		}
	}
	table := b.part("part_project_bugs", b.t.f("none_recorded"), rows, "col_title", "col_severity", "col_found_by", "col_confirmed", "col_named_by", "col_file")
	if l.alone {
		table.Notes = append(table.Notes, b.t.f("may_repeat"))
	}
	if gone > 0 {
		table.Notes = append(table.Notes, b.t.f("gone", gone))
	}
	return table
}
