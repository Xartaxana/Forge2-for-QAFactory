// card: L-467LOQ (node N4a)

package free

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"factory/tools/dashboard"
	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
	"factory/tools/paths"
	"factory/tools/rows"
)

// ErrClaimLost: the row's claim is no longer the last state row's (an answer or a stop wrote one after it); nothing more is written (M3).
var ErrClaimLost = errors.New("free: the claim was taken over; nothing more is written")

// stateKinds are the rows that change what continues the request (13.4); every other kind is not a state row.
var stateKinds = []string{"running", "done", "dead_end", "stopped", "resumed", "waiting"}

// Row is one line of stages.jsonl.
type Row = map[string]any

const rowsFile = "stages.jsonl"

func (r Record) lock() string { return "free-" + r.ID + "-rows" }

// place is the one builder of a request's record names, for Open and lookup alike (F9 rest): the id passes the
// factory's one name rule first (a local copy missed `:` and control runes; `--task ../x` names no folder), and a
// work root outside the project is refused before any write (N8): Rel could not name it, and a brief would hand an
// agent a path that is not under the project.
func place(s local.Store, id string) (Record, error) {
	if err := journal.ValidTicket(id); err != nil {
		return Record{}, fmt.Errorf("free: %q is not a request id: %w", id, err)
	}
	rec := Record{ID: id, name: "free/" + id, Dir: filepath.Join(s.Work, "free", id)}
	rel, in, err := paths.Rel(s.Project, rec.Dir)
	if err != nil {
		return Record{}, err
	}
	if !in {
		return Record{}, fmt.Errorf("free: the work folder %s is not inside the project %s; run factory free start from the project whose `.light-factory/` holds the record", s.Work, s.Project)
	}
	rec.Rel = rel
	return rec, nil
}

// errNoRequest is lookup's not-found, which AnswerOf says without lookup's stage door (re-review N3: AnswerOf copied lookup).
var errNoRequest = errors.New("its rows file is missing")

// lookup is the record of an existing request: the same names Open makes, nothing written.
func lookup(s local.Store, id string) (Record, error) {
	rec, err := place(s, id)
	if err != nil {
		return Record{}, err
	}
	if _, found, err := rec.read(s, rowsFile); err != nil {
		return Record{}, named(rec, rowsFile, err) // re-review 3 F1: a read error (over the bound) is not "no request"
	} else if !found {
		return Record{}, fmt.Errorf("free: no request %s here (%s): %w; start it with factory free start", id, rec.Rel, errNoRequest)
	}
	return rec, nil
}

// readRows is the one reader of stages.jsonl: missing -> none; a line that is not a JSON object, or a file over the bound, is refused.
func readRows(s local.Store, rec Record) ([]Row, error) {
	text, found, err := rec.read(s, rowsFile)
	if err != nil {
		return nil, named(rec, rowsFile, err)
	} else if !found {
		return nil, nil
	}
	var out []Row
	for i, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var r Row
		if json.Unmarshal([]byte(line), &r) != nil || r == nil {
			return nil, fmt.Errorf("free: %s/%s line %d is not a JSON object", rec.Rel, rowsFile, i+1)
		}
		out = append(out, r)
	}
	return out, nil
}

func kindOf(r Row) string { return str(r["kind"]) }

// lastState is the kind of the last state row ("" for none).
func lastState(rs []Row) string {
	if i := lastKind(rs, stateKinds...); i >= 0 {
		return kindOf(rs[i])
	}
	return ""
}

// modeOf is the mode the `start` row recorded ("" for none): live, comparison or night.
func modeOf(rs []Row) string {
	if i := lastKind(rs, "start"); i >= 0 {
		return str(rs[i]["mode"])
	}
	return ""
}

// waitingOpen are the open question numbers of the stage the last `waiting` row names.
func waitingOpen(s local.Store, rec Record, rs []Row) ([]int, error) {
	return openNums(s, rec, rs, str(rs[lastKind(rs, "waiting")]["stage"]))
}

// lastKind is the index of the last row of kind, -1 for none.
func lastKind(rows []Row, kinds ...string) int {
	for i := len(rows) - 1; i >= 0; i-- {
		if slices.Contains(kinds, kindOf(rows[i])) {
			return i
		}
	}
	return -1
}

// writeRow appends one line; the caller holds the rows lock.
func writeRow(s local.Store, rec Record, row Row) error {
	if row["at"] == nil {
		row["at"] = time.Now().UTC().Format(time.RFC3339Nano)
	}
	line, err := json.Marshal(row)
	if err != nil {
		return err
	}
	return s.Append(rec.name+"/"+rowsFile, append(line, '\n'))
}

// holds is the one claim check: the last state row is the claim's own `running` row, so any state row written after it ends the claim
// (L-492LOQ: a stop or an answer; a `dead_end` of its own carries the claim too, so the kind is read as well).
func holds(rows []Row, claim string) bool {
	i := lastKind(rows, stateKinds...)
	return i >= 0 && kindOf(rows[i]) == "running" && str(rows[i]["claim"]) == claim
}

// requestEnded is the one predicate of an ended request: its state word is `done` or `stopped`.
func requestEnded(word string) bool { return word == "done" || word == "stopped" }

// stopsHere is the one predicate of a request no step continues: ended, or at a dead end waiting for the person.
func stopsHere(word string) bool { return requestEnded(word) || word == "dead_end" }

// mayWrite is the one write check: a non-empty claim must hold (ErrClaimLost), and no writer writes after the request ended.
func mayWrite(rows []Row, claim, id string) error {
	if i := lastKind(rows, stateKinds...); claim != "" && !holds(rows, claim) {
		return ErrClaimLost
	} else if i >= 0 && requestEnded(kindOf(rows[i])) {
		return refusal(kindOf(rows[i]), id)
	}
	return nil
}

// appendRow is the only writer of stages.jsonl besides claim; nothing is written on a refusal of mayWrite.
func appendRow(s local.Store, rec Record, row Row, claim string) error {
	return s.Locked(rec.lock(), func() error {
		rows, err := readRows(s, rec)
		if err != nil {
			return err
		}
		if err = mayWrite(rows, claim, rec.ID); err != nil {
			return err
		}
		if claim != "" {
			row["claim"] = claim
		}
		return writeRow(s, rec, row)
	})
}

// stillAt is the check-and-append precondition of an answer to the state row at index i: that row is still the last state row.
func stillAt(i int, id string) func([]Row) error {
	return func(rs []Row) error {
		if lastKind(rs, stateKinds...) != i {
			return fmt.Errorf("free: the request changed since it was read; see factory free status --task %s", id)
		}
		return nil
	}
}

// claim is claimRows with a precondition that adds no rows.
func claim(s local.Store, rec Record, kind string, pre func([]Row) error, fields Row, before ...Row) (string, error) {
	var more func([]Row) ([]Row, error)
	if pre != nil {
		more = func(rs []Row) ([]Row, error) { return nil, pre(rs) }
	}
	return claimRows(s, rec, kind, more, fields, before...)
}

// claimRows appends a `resumed`, `stopped` or `done` row (the person's answer, 13.5) when pre holds on the rows read under the
// same lock; pre's refusal appends nothing. `before` rows go in the same locked step, ahead of the claim row; the rows pre returns
// follow them, so an ending's note is written by the one writer of stages.jsonl and never before the claim is known to hold (Q7).
func claimRows(s local.Store, rec Record, kind string, pre func([]Row) ([]Row, error), fields Row, before ...Row) (string, error) {
	if !slices.Contains([]string{"resumed", "stopped", "done"}, kind) {
		return "", fmt.Errorf("free: %q is not a claim kind", kind)
	}
	row := Row{}
	maps.Copy(row, fields)
	row["kind"] = kind
	err := s.Locked(rec.lock(), func() error {
		rows, err := readRows(s, rec)
		var extra []Row
		if err == nil && pre != nil {
			extra, err = pre(rows)
		}
		if err != nil {
			return err
		}
		for _, b := range append(append(before, extra...), row) { // `before` rows only after pre held: a refused claim leaves none (F6)
			if err = writeRow(s, rec, b); err != nil {
				return err
			}
		}
		return nil
	})
	return "", err
}

func at(r Row) time.Time {
	t, err := time.Parse(time.RFC3339Nano, str(r["at"]))
	if err != nil {
		return time.Time{} // a row with no time reads as the zero time, as Parse leaves it
	}
	return t
}

// kindRows are the rows of one kind, in order.
func kindRows(rs []Row, kind string) (out []Row) {
	for _, r := range rs {
		if kindOf(r) == kind {
			out = append(out, r)
		}
	}
	return out
}

// runnerLed: version 1.0.0's runner led this request and it has not ended. Its rows say so: a last state row `running` (only
// the runner's claim wrote it) or a last stage_start with no `brief` (only the runner's launch wrote it). This version does not
// take such a request up (plan 16.1): `stop` ends it, and the end row refuses every later write of a runner still alive.
func runnerLed(rs []Row) bool {
	state, j := lastState(rs), lastKind(rs, "stage_start")
	return !requestEnded(state) && (state == "running" || j >= 0 && str(rs[j]["brief"]) == "")
}

// runnerLine is part_old_runner for the request: the refusal's words and `status`'s door.
func runnerLine(m *maker, rec Record) string {
	return m.part("part_old_runner", "", map[string]string{"record": rec.Rel, "task_id": rec.ID})
}

// refuseRunnerLed is the refusal of every verb that would take such a request on; it writes nothing.
func refuseRunnerLed(s local.Store, rec Record, rs []Row) error {
	if !runnerLed(rs) {
		return nil
	}
	items, err := rows.ReadAssignments(s.Package)
	if err != nil {
		return err
	}
	m := &maker{items: items}
	line := runnerLine(m, rec)
	return cmp.Or(m.err, errors.New("free: "+strings.TrimSuffix(line, "\n")))
}

// where reads the state of a request: the word is the last state row's kind, `running` for none or `resumed`.
func where(rs []Row) string {
	if word := lastState(rs); word != "" && word != "resumed" {
		return word
	}
	return "running"
}

// refusal is the door of a state `next` and `said` do not continue from.
func refusal(word, id string) error {
	switch {
	case word == "dead_end":
		return fmt.Errorf("free: the request waits for your choice at a dead end; answer it: factory free resume --task %s --choice <retry|without|stop>", id)
	case requestEnded(word):
		return fmt.Errorf("free: the request has ended (%s); see factory free status --task %s; a new one: factory free start --request-file <file>", word, id)
	}
	return fmt.Errorf("free: the request is %s and cannot be continued here; see factory free status --task %s", word, id)
}

// saveStage says the stage's exit is the save form, the last one (by the table's exit predicate, never a name; AR-1). A table or
// predicate read error is returned, never read as "not the last stage" (review t-10667LOQ finding 2's class).
func saveStage(s local.Store, stage string) (bool, error) {
	table, err := freeTable(s)
	if err != nil {
		return false, err
	}
	i := slices.IndexFunc(table, func(st rows.FreeStage) bool { return st.ID == stage })
	if i < 0 {
		return false, nil
	}
	pred, err := (&runner{s: s}).predicate(table[i])
	return err == nil && pred == pagescheck.SaveForm, err
}

// carrier is the claim carrying a person's choice, over a chain of 1.0.0 runners that wrote only their claim (F3 (c)); -1 for none.
func carrier(rs []Row, prev int) int {
	for j := prev; j >= 0 && kindOf(rs[j]) == "running"; j = lastKind(rs[:j], stateKinds...) {
		if str(rs[j]["choice"]) != "" {
			return j
		}
	}
	return -1
}

// finalGone is true when the last claim of the request is the person's `without` over a dead end of the last stage: the one
// reading of "which state row a claim answers" that next.go::lead makes too (the claim, through `carrier` for a 1.0.0
// runner's, and the state row just before it), so the road to `goneWithout` and this predicate agree. A `waiting` final answered
// `without` is the unattended answer turn, judged as before, so it is false (L-509LOQ NH, W-659LOQ).
func finalGone(s local.Store, rs []Row) (bool, error) {
	c := lastKind(rs, "running", "resumed")
	if c >= 0 && kindOf(rs[c]) == "running" {
		c = carrier(rs, c)
	}
	if c < 0 || str(rs[c]["choice"]) != "without" {
		return false, nil
	}
	de := lastKind(rs[:c], stateKinds...)
	if de < 0 || kindOf(rs[de]) != "dead_end" {
		return false, nil
	}
	return saveStage(s, str(rs[de]["stage"]))
}

// printer writes a print line by line and keeps the first write error, so one check covers every line (errcheck -blank,
// t-10393LOQ); after an error it writes nothing more.
type printer struct {
	w   io.Writer
	err error
}

func (p *printer) printf(format string, a ...any) {
	if p.err == nil {
		_, p.err = fmt.Fprintf(p.w, format, a...)
	}
}

// view is the one print of `status` and of an end, read-only: the state, its door, the knowledge line once T1 passed, and at an end the
// answer place, open questions, debts, what NS saved or refused and why, and the spend (B-16, P-NS1).
func view(s local.Store, rec Record, rs []Row, out io.Writer, err error) error {
	items, err2 := rows.ReadAssignments(s.Package)
	if err = errors.Join(err, err2); err != nil {
		return err
	}
	word := where(rs)
	p := &printer{w: out}
	p.printf("state: %s\n", word)
	m := &maker{items: items}
	switch {
	case runnerLed(rs):
		p.printf("%s", runnerLine(m, rec))
	case word == "running":
		p.printf("%s", m.part("part_led_continue", "", map[string]string{"task_id": rec.ID}))
	}
	p.printf("%s", handed(s, rec, rs))
	if err = questionsView(s, rec, rs, word, p); err != nil {
		return err
	}
	if !stopsHere(word) {
		return cmp.Or(p.err, m.err)
	}
	last := rs[lastKind(rs, stateKinds...)]
	if q := str(last["question"]); q != "" {
		p.printf("%s\n", q)
	} else if why := str(last["why"]); why != "" {
		p.printf("why it stopped: %s\n", why)
	}
	var doc map[string]any
	dead, err := finalGone(s, rs)
	if err != nil {
		return err
	}
	if !dead { // the dead final's save.json is not their answer's record: its rows are kept by the saver, its answer line is not printed
		doc, _ = readObject(s.Project, rec.Dir, "save.json")
	}
	if a := str(doc["answer"]); a != "" {
		p.printf("answer: %s\n", a)
	}
	for _, q := range list(doc["questions_open"]) {
		p.printf("question open: %v\n", q)
	}
	existingNotes(s, rec, doc, p)
	p.printf("record: %s\n", rec.Rel)
	endNotes(s, rs, p)
	if doc == nil {
		leftNotes(s, rec, p)
	}
	p.printf("%s", timing(rs))
	if used, err := journal.Spend(s, rec.ID); err == nil {
		p.printf("spend: %s\n", used)
		if used.Sessions > 0 {
			p.printf("%s\n", priceLine(s, used))
		}
	}
	return cmp.Or(changesNote(s, rec, rs, items, word, p), p.err, m.err)
}

// priceLine says why no price is shown. It never prices: a price per session with their correction is the harness profile's node
// (L-529LOQ), and no record names the model of a launch yet. No list, a launch without counts, or an unrecorded model is
// `unmeasured`, never 0 (AR-27, AR-28).
func priceLine(s local.Store, u journal.Used) string {
	list := dashboard.Load(filepath.Join(s.Package, "data", "rates.yaml"), "")
	switch {
	case list.Why != "":
		return "price: unmeasured: " + list.Why
	case u.Known < u.Sessions:
		return "price: unmeasured: a launch has no token counts"
	}
	return "price: unmeasured: model not recorded"
}

// endNotes are the end print's lines from the rows: debts, what the saver wrote or did not, and what was not saved.
func endNotes(s local.Store, rs []Row, p *printer) {
	var ids []string
	for _, r := range rs {
		switch kindOf(r) {
		case "debt":
			p.printf("debt: %s\n", str(r["line"]))
		case "knowledge_written":
			ids = append(ids, str(r["id"]))
			writtenNotes(s, r, p)
		case "knowledge_staled":
			endedNote(s, r, p)
		case "knowledge_not_written":
			p.printf("knowledge not written: %s%s\n", str(r["reason"]), placeOf(r))
		case "save_note":
			p.printf("not saved (%s): %s\n", str(r["what"]), str(r["reason"]))
		}
	}
	if len(ids) > 0 {
		p.printf("knowledge written: %s (written by the factory, judge each: factory knowledge list)\n", strings.Join(ids, ", "))
	}
}

// placeOf is the " (<place>)" a refused list row carries, so they can find it and add it by hand; none for a refusal of no row.
func placeOf(r Row) string {
	if pl := str(r["place"]); pl != "" {
		return " (" + pl + ")"
	}
	return ""
}

// writtenNotes are a `knowledge_written` row's own lines: what their answer was taken to mean, so they can say it is wrong
// (W-646LOQ), and a key kept as text because no factory tool reads it (r4 F3 of the N4 code review t-10477LOQ).
func writtenNotes(s local.Store, r Row, p *printer) {
	if a := str(r["answer"]); a != "" {
		// the row line is outside text (their answer, kept as a row): printed as data through the one door (W4, R3)
		p.printf("kept from your answer %s -- say so in any request if this is not what you meant:\n%s", a[strings.LastIndex(a, "/")+1:], knowledge.Outside(s, knowledge.DataLabel("a knowledge row"), str(r["line"])))
	}
	if k := str(r["as_text"]); k != "" {
		p.printf("kept as text: no factory tool reads %s\n", knowledge.Quoted(s, k))
	}
	endedNote(s, r, p)
}

// endedNote tells them which row is no longer kept and why, and, for a row of their answer, asks as W-646LOQ does; the row is
// printed as data, never as an id they cannot read.
func endedNote(s local.Store, r Row, p *printer) {
	if r["ended"] == nil {
		return
	}
	head := "no longer kept"
	if why := str(r["why"]); why != "" {
		head += " (" + knowledge.Quoted(s, why) + ")"
	}
	if r["hers"] == true {
		head += ", it was from your earlier answer -- say so in any request if this is not what you meant"
	}
	p.printf("%s:\n%s", head, knowledge.Outside(s, knowledge.DataLabel("a knowledge row"), str(r["ended"])))
}

// leftNotes are the end print's lines where no save.json answers (the `work` route; a person who went on without the final):
// what the executor did not do and the plan's targets nobody looked at, from the one readers; nothing is judged and an
// unreadable file prints nothing (its debt stands). Spec 20261217-whole-scope-look F5.
func leftNotes(s local.Store, rec Record, p *printer) {
	work, _ := readObject(s.Project, rec.Dir, "work.json")
	for _, d := range list(work["not_done"]) {
		p.printf("not done: %s -- %s\n", str(obj(d)["what"]), str(obj(d)["why"]))
	}
	if pl, problem := readPlan(s.Project, rec.Dir); problem == "" && pl.TargetsSet {
		notLooked(p, "the executor", work["targets"])
		for k := range pl.Checks {
			if b, prob := checkFile(s.Project, rec.Dir, k); prob == "" {
				notLooked(p, fmt.Sprintf("checker %d", k+1), blockAccount(b))
			}
		}
	}
}

// checkFile is the one read of checker k's file (0-based), for T3, the saver and leftNotes: its bytes and the problem that
// kept them back (review t-10664LOQ finding 3).
func checkFile(root, record string, k int) (b []byte, problem string) {
	b, problem, _ = readRecord(root, record, fmt.Sprintf("checks/%d.md", k+1))
	return b, problem
}

// existingNotes are the end print's lines on the existing autotests and test cases the work changed (W-649LOQ: the
// factory says it in the chat, never asks about it). The list is save.json's `existing` when that file was read and
// carries the key, else work.json's; absent in both prints nothing. Code never judges whether the list is true, and a
// field that is present always prints a line: an entry that cannot be read is named, not dropped.
func existingNotes(s local.Store, rec Record, save map[string]any, p *printer) {
	file, from := "save.json", save
	if _, ok := save["existing"]; !ok {
		file = "work.json"
		from, _ = readObject(s.Project, rec.Dir, file)
	}
	v, ok := from["existing"]
	if !ok {
		return
	}
	l, isList := v.([]any)
	switch {
	case !isList:
		p.printf("existing tests and test cases: `existing` of %s is not a list\n", file)
		return
	case len(l) == 0:
		p.printf("existing tests and test cases: none changed\n")
		return
	}
	p.printf("existing tests and test cases changed (tell the person in your chat message, not in the report; a text test case in most detail):\n")
	for i, e := range l {
		o := obj(e)
		if o == nil {
			p.printf("- entry %d is not readable\n", i+1)
			continue
		}
		line := "- " + str(o["action"])
		if w := str(o["what"]); w != "" {
			if line != "- " {
				line += ": "
			}
			line += w
		}
		if w := str(o["where"]); w != "" {
			line += " (" + w + ")"
		}
		if h := str(o["how"]); h != "" {
			line += " -- " + h
		}
		p.printf("%s\n", line)
	}
}

func notLooked(p *printer, who string, account any) {
	es, _ := accountEntries(account)
	for _, e := range es {
		if !looked(e) {
			p.printf("not looked by %s: %s -- %s\n", who, str(e["target"]), str(e["not_looked"]))
		}
	}
}

// questionsView prints every question with its reply, and for a `waiting` request the open ones or the way on (one source: waitingOpen).
func questionsView(s local.Store, rec Record, rs []Row, word string, p *printer) error {
	qs, err := questionsOf(s, rec, rs)
	if err != nil {
		return err
	}
	p.printf("%s", askedText(s, qs))
	if word != "waiting" || runnerLed(rs) { // no door to answer on a request this version does not take up
		return nil
	}
	open, err := waitingOpen(s, rec, rs)
	switch {
	case err != nil:
	case len(open) > 0:
		p.printf("open: %s; answer: factory free said --task %s --question <n>, or go on without: factory free resume --task %s --choice without\n", numList(open), rec.ID, rec.ID)
	default:
		p.printf("answers in; continue: factory free next --task %s\n", rec.ID)
	}
	return err
}

// handed is the line "knowledge handed: <n> of <m> rows" with the dropped ids; nothing before T1 and none for an empty store.
func handed(s local.Store, rec Record, rs []Row) string {
	pl, problem := readPlan(s.Project, rec.Dir)
	idx, _, err := knowledge.Index(s)
	if lastKind(rs, "gate") < 0 || problem != "" || err != nil || idx == "" {
		return ""
	}
	_, shown, _, err := knowledge.Selected(s, pl.Knowledge, pl.Scope)
	if err != nil {
		return ""
	}
	// m leaves out this request's own saved rows: they did not exist when the briefs were made (one source, RULES Text shown);
	// the index lines are rowLine's matches only (re-review R4), and a store empty at the briefs prints nothing (R3)
	own := map[string]bool{}
	for _, w := range kindRows(rs, "knowledge_written") {
		own["- "+str(w["id"])+": "] = true
	}
	m := 0
	for _, l := range rowLine.FindAllString(idx, -1) {
		m += btoi(!own[l])
	}
	if m == 0 {
		return ""
	}
	line := fmt.Sprintf("knowledge handed: %d of %d rows", len(shown), m)
	var dropped []string
	for _, r := range kindRows(rs, "knowledge_dropped") {
		dropped = append(dropped, str(r["what"]))
	}
	if len(dropped) > 0 {
		line += "; dropped: " + strings.Join(dropped, ", ")
	}
	return line + "\n"
}

// timing is the stage time (summed stage_session rows' wall times, written by version 1.0.0) and the time spent `waiting` for the person, apart, for the last print.
func timing(rs []Row) string {
	var stage, waited float64
	for i, r := range rs {
		d, _ := r["duration_s"].(float64)
		stage += d
		if j := slices.IndexFunc(rs[i+1:], func(n Row) bool { return slices.Contains(stateKinds, kindOf(n)) }); kindOf(r) == "waiting" && j >= 0 {
			waited += at(rs[i+1+j]).Sub(at(r)).Seconds()
		}
	}
	return fmt.Sprintf("stage time: %.0f s; waiting for the person: %.0f s\n", stage, waited)
}
