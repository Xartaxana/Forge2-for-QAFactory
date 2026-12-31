// card: L-467LOQ (node N4a)

package free

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"factory/tools/dashboard"
	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/paths"
	"factory/tools/rows"
)

// stateKinds is journal.StateKinds, the list the page reads too.
var stateKinds = journal.StateKinds

// awaitsPerson are the states in which a request waits for the person's answer: their time is not the factory's work.
var awaitsPerson = []string{"waiting", "dead_end"}

// Row is one line of stages.jsonl.
type Row = map[string]any

const rowsFile = journal.RowsFile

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

// readRows is the free road's read of the record through journal.StageRows: missing -> none; a line that is not a JSON object, or a file over the bound, is refused.
func readRows(s local.Store, rec Record) ([]Row, error) {
	out, bad, err := journal.StageRows(s, rec.ID)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil
	case err != nil:
		return nil, named(rec, rowsFile, err)
	case bad > 0:
		return nil, fmt.Errorf("free: %s/%s line %d is not a JSON object", rec.Rel, rowsFile, bad)
	}
	return out, nil
}

func kindOf(r Row) string { return str(r["kind"]) }

// stateRow is the last state row (an empty one for none).
func stateRow(rs []Row) Row {
	if i := lastKind(rs, stateKinds...); i >= 0 {
		return rs[i]
	}
	return Row{}
}

// lastState is the kind of the last state row ("" for none).
func lastState(rs []Row) string { return kindOf(stateRow(rs)) }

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

// writeRow appends the rows in one write, so a cut leaves all of them or none; the caller holds the rows lock. rowSlack stays
// free for the rows that end the request: only a batch with such a row takes that room.
func writeRow(s local.Store, rec Record, add ...Row) error {
	keep := rowSlack
	if slices.ContainsFunc(add, func(r Row) bool { return journal.StateClosed(kindOf(r)) }) {
		keep = 0
	}
	lines, err := fitted(s, rec, keep, add...)
	if err != nil {
		return err
	}
	return s.Append(rec.name+"/"+rowsFile, lines)
}

// errFull marks the refusal of rows the record has no room for.
var errFull = errors.New("the record has no room for this step's rows")

// fitted are the rows as they will be written. Every reader refuses the file over maxRecord, `stop` and `status` included, so
// rows that would pass it with keep bytes behind them are refused whole, with the ways on the last of them has.
func fitted(s local.Store, rec Record, keep int, add ...Row) (lines []byte, err error) {
	held, _, err := rec.read(s, rowsFile)
	if err != nil {
		return nil, named(rec, rowsFile, err)
	}
	for _, row := range add {
		if row["at"] == nil {
			row["at"] = time.Now().UTC().Format(time.RFC3339Nano)
		}
		line, err := json.Marshal(row)
		if err != nil {
			return nil, err
		}
		lines = append(append(lines, line...), '\n')
	}
	if len(held)+1+len(lines)+keep <= maxRecord { // +1: Append ends a torn last line first
		return lines, nil
	}
	way := "end the request: factory free resume --task " + rec.ID + " --choice stop"
	switch kindOf(add[len(add)-1]) {
	case "gate", "gate_return":
		way = "when this step's file in " + rec.Rel + " names many problems, correct it, then factory free next --task " + rec.ID + "; else " + way
	case "stopped":
		way += "; when that is the command refused here, move the folder " + rec.Rel + " aside"
	}
	return nil, fmt.Errorf("free: %s/%s holds %d of the %d bytes its readers take: %w; %s", rec.Rel, rowsFile, len(held), maxRecord, errFull, way)
}

// stopsHere is the one predicate of a request no step continues: ended, or at a dead end waiting for the person.
func stopsHere(word string) bool { return journal.StateClosed(word) || word == "dead_end" }

// mayWrite is the one write check: no writer writes after the request ended.
func mayWrite(rows []Row, id string) error {
	if row := stateRow(rows); journal.StateClosed(kindOf(row)) {
		return refusal(row, id)
	}
	return nil
}

// appendRow is the only writer of stages.jsonl besides claim; nothing is written on a refusal of mayWrite.
func appendRow(s local.Store, rec Record, row Row) error {
	return s.Locked(rec.lock(), func() error {
		rows, err := readRows(s, rec)
		if err != nil {
			return err
		}
		if err = mayWrite(rows, rec.ID); err != nil {
			return err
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

// claim is claimRows of a `resumed` row.
func claim(s local.Store, rec Record, pre func([]Row) error, fields Row, before ...Row) error {
	return claimRows(s, rec, "resumed", pre, fields, before...)
}

// claimRows appends a `resumed` or `stopped` row (the person's answer, 13.5) when pre holds on the rows read under the
// same lock; pre's refusal appends nothing. `before` rows go in the same locked step, ahead of a `resumed` row.
func claimRows(s local.Store, rec Record, kind string, pre func([]Row) error, fields Row, before ...Row) error {
	row := Row{}
	maps.Copy(row, fields)
	row["kind"] = kind
	return s.Locked(rec.lock(), func() error {
		rows, err := readRows(s, rec)
		if err == nil {
			err = pre(rows)
		}
		if err != nil {
			return err
		}
		if kind == "stopped" {
			return writeStop(s, rec, rows, row)
		}
		return writeRow(s, rec, append(before, row)...) // `before` rows only after pre held: a refused claim leaves none (F6)
	})
}

// noteSlack is what a `stopped` row leaves for the note of closeEnded.
const noteSlack = 1024

// writeStop writes the `stopped` row: the room first, then the journal's end, then the row with its note, so the journal is never
// ended for a row that is refused. A note with no room goes to stderr.
func writeStop(s local.Store, rec Record, rs []Row, row Row) error {
	if _, err := fitted(s, rec, noteSlack, row); err != nil {
		return err
	}
	goOn(s, rec.ID) // before closeEnded ends the request in the journal, which then takes no mark
	notes := closeEnded(s, rec, rs)
	err := writeRow(s, rec, append(notes, row)...)
	if errors.Is(err, errFull) {
		fmt.Fprintln(os.Stderr, "free: the record has no room for this note:", notes)
		err = writeRow(s, rec, row)
	}
	return err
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
	return !journal.StateClosed(state) && (state == "running" || j >= 0 && str(rs[j]["brief"]) == "")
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
func refusal(row Row, id string) error {
	word := kindOf(row)
	switch {
	case isCeilingStop(row):
		return fmt.Errorf("free: the request reached its ceiling and waits for the person's choice; the question: factory free status --task %s; answer it: factory free resume --task %s --choice <go_on|stop>", id, id)
	case word == "dead_end":
		return fmt.Errorf("free: the request waits for your choice at a dead end; answer it: factory free resume --task %s --choice <retry|stop>", id)
	case journal.StateClosed(word):
		return fmt.Errorf("free: the request has ended (%s); see factory free status --task %s; a new one: factory free start --request-file <file>", word, id)
	}
	return fmt.Errorf("free: the request is %s and cannot be continued here; see factory free status --task %s", word, id)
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
// answer place, open questions, debts, what NS saved or refused and why, and where the cost is shown (B-16, P-NS1).
func view(s local.Store, rec Record, rs []Row, out io.Writer, err error) error {
	items, err2 := rows.ReadAssignments(s.Package)
	if err = errors.Join(err, err2); err != nil {
		return err
	}
	word := where(rs)
	p := &printer{w: out}
	p.printf("state: %s\n", word)
	m := &maker{items: items}
	door, err := doorLine(s, m, rec, rs, word)
	if err != nil {
		return err
	}
	p.printf("%s", door)
	p.printf("%s", handed(s, rs))
	if err = questionsView(s, rec, rs, word, p); err != nil {
		if !journal.StateClosed(word) {
			return err
		}
		p.printf("the questions are not shown: %v\n", err) // `stop` is the door of a damaged question, so its print goes on
	}
	answerNotes(s, rec.ID, rs, p)
	if answerGiven(rs) { // the answer is out while the list waits: what the factory knows is missing is shown with it
		if err = waitingNotes(s, rec, rs, p); err != nil {
			return err
		}
	}
	if !stopsHere(word) {
		return cmp.Or(p.err, m.err)
	}
	last := rs[lastKind(rs, stateKinds...)]
	// a runner's stored question offers doors this version refuses; the line above is the one door (plan 16.1)
	if q := str(last["question"]); q != "" && !runnerLed(rs) {
		p.printf("%s\n", knowledge.Redacted(s, q))
	} else if why := str(last["why"]); why != "" {
		p.printf("why it stopped: %s\n", knowledge.Redacted(s, why))
	}
	doc, _ := readObject(s.Project, rec.Dir, "save.json")
	answerLine(s, p, doc)
	lastQuestions(s, rec, p)
	existingNotes(s, rec, doc, p)
	p.printf("record: %s\n", rec.Rel)
	endNotes(s, rs, p)
	if doc == nil {
		leftNotes(s, rec, p)
	}
	p.printf("%s", timing(rs))
	p.printf("cost: see %s (factory dashboard page builds it again)\n", dashboard.ShownPlace(s))
	return cmp.Or(changesNote(s, rec, rs, items, word, p), p.err, m.err)
}

// answerGiven: the request waits with its answer already written, on the list of its open questions.
func answerGiven(rs []Row) bool {
	i := lastKind(rs, stateKinds...)
	return i >= 0 && kindOf(rs[i]) == "waiting" && rs[i]["list"] == true
}

func answerLine(s local.Store, p *printer, save map[string]any) {
	if a := knowledge.OneLine(s, save["answer"]); a != "" {
		p.printf("answer: %s\n", a)
	}
}

// waitingNotes are what an end print would say is missing, for a request that waits on its list: the answer is out already.
func waitingNotes(s local.Store, rec Record, rs []Row, p *printer) error {
	doc, _ := readObject(s.Project, rec.Dir, "save.json")
	answerLine(s, p, doc)
	found, err := gateFinds(s, rec, rs)
	endNotes(s, append(slices.Clip(rs), found...), p)
	existingNotes(s, rec, doc, p)
	if doc == nil {
		leftNotes(s, rec, p)
	}
	return err
}

// gateFinds are the debts the waiting stage's gate would write if it ended now, as rows nobody stores: its own are written
// only at its end, after the person's word. A plan that no longer reads is the one thing to say.
func gateFinds(s local.Store, rec Record, rs []Row) (out []Row, err error) {
	wait := rs[lastKind(rs, "waiting")]
	r, err := newRunner(s, rec)
	if err != nil {
		return nil, err
	}
	i, err := r.at(str(wait["stage"]))
	if err != nil {
		return nil, err
	}
	form, know, err := r.problems(r.table[i], num(wait, "group"))
	know = slices.DeleteFunc(know, func(l leftover) bool { return !l.debt }) // a dropped knowledge id is no debt
	for _, problem := range texts(form, know) {
		out = append(out, Row{"kind": "debt", "line": debtLine(r.table[i], problem)})
	}
	return out, err
}

// inFlight is the stage_start row no gate followed: the step handed out and not yet taken (the one test of `next`, `ask` and `status`).
func inFlight(rs []Row) (Row, bool) {
	if j := lastKind(rs, "stage_start"); j >= 0 && j > lastKind(rs, "gate") {
		return rs[j], true
	}
	return nil, false
}

// stepOut is the step in flight that was not parked: a `resumed` row after the hand-out means `next` decides what is handed.
func stepOut(rs []Row) (Row, bool) {
	row, ok := inFlight(rs)
	return row, ok && lastKind(rs, "resumed") < lastKind(rs, "stage_start")
}

// stageLabel is the stage's name for a person, or the id when the table does not name it.
func stageLabel(table []rows.FreeStage, id string) string {
	if i := slices.IndexFunc(table, func(st rows.FreeStage) bool { return st.ID == id }); i >= 0 {
		return table[i].Label
	}
	return id
}

// stamp is a row's time to the minute in UTC, `unknown` when it cannot be read.
func stamp(r Row) string {
	if t := at(r); !t.IsZero() {
		return t.UTC().Format("2006-01-02 15:04 UTC")
	}
	return "unknown"
}

// doorLine is the line under the state word: the old runner's, or a running request's way on; none for another state.
func doorLine(s local.Store, m *maker, rec Record, rs []Row, word string) (string, error) {
	switch {
	case runnerLed(rs):
		return runnerLine(m, rec), nil
	case word != "running":
		return "", nil
	}
	// a parked step is not offered to run again here
	if row, ok := stepOut(rs); ok {
		return stepLine(s, m, rec, row)
	}
	return m.part("part_led_continue", "", map[string]string{"task_id": rec.ID}), nil
}

// stepLine names the step in flight, when it was handed out and its brief: whether anybody still works on it is unknown to
// code, so the print says so and gives both ways on (W-732IMT).
func stepLine(s local.Store, m *maker, rec Record, row Row) (string, error) {
	table, err := freeTable(s)
	if err != nil {
		return "", err
	}
	step, since := stageLabel(table, str(row["stage"])), stamp(row)
	if of := num(row, "of"); of > 1 {
		step += fmt.Sprintf(" (part %d of %d)", num(row, "page"), of)
	}
	cut := m.part("part_cut", "", map[string]string{"task": rec.Rel})
	return m.part("part_in_flight", "", map[string]string{"step": step, "since": since, "brief": rec.Rel + "/" + str(row["brief"]), "task_id": rec.ID, "cut": cut}), nil
}

// answerNotes are the lines of what this request's answers changed in project knowledge, read from the store, so a word a stage
// stored by the command is shown as one the saver kept is (W-646LOQ). What a row of the saver says already is left to endNotes.
func answerNotes(s local.Store, task string, rs []Row, p *printer) {
	changes, err := knowledge.Changes(s, task)
	if err != nil {
		p.printf("what was kept from your answers cannot be shown; %s", Unavailable(s.RedactText(err.Error())))
		return
	}
	kept, ended := map[string]bool{}, map[string]int{}
	for _, r := range rs {
		switch kindOf(r) {
		case "knowledge_written":
			kept[str(r["id"])] = true
			ended[str(r["ended"])]++
		case "knowledge_staled":
			ended[str(r["ended"])]++
		}
	}
	for _, c := range changes {
		row := Row{}
		if c.Kept != "" && !kept[c.ID] {
			row["answer"], row["line"] = c.Source, c.Kept
		}
		if ended[c.Ended] > 0 {
			ended[c.Ended]--
		} else if c.Ended != "" {
			row["ended"], row["hers"], row["why"] = c.Ended, c.Hers, endedBy(c, task)
		}
		writtenNotes(s, row, p)
	}
}

// endedBy says on whose word a row ended: the answer, its request when it is another one, and the reason given.
func endedBy(c knowledge.Change, task string) string {
	from, n, ok := knowledge.Cited(c.Source)
	by := c.Source
	if ok {
		by = fmt.Sprintf("your answer %d", n)
	}
	if ok && from != task {
		by += " in request " + from
	}
	return by + ": " + cmp.Or(c.Why, "a new value took its place")
}

// endNotes are the end print's lines from the rows: debts, what the saver wrote or did not, and what was not saved.
func endNotes(s local.Store, rs []Row, p *printer) {
	var ids []string
	for i, r := range rs {
		switch kindOf(r) {
		case "debt":
			if !judgedAgain(rs, i) {
				p.printf("debt: %s\n", knowledge.OneLine(s, r["line"]))
			}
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

// writtenNotes are the lines of a `knowledge_written` row, or of one answerNotes reads from the store: what their answer was taken
// to mean, so they can say it is wrong (W-646LOQ), and a key kept as text, which no factory tool reads (r4 F3 of the N4 code review
// t-10477LOQ).
func writtenNotes(s local.Store, r Row, p *printer) {
	if a := str(r["answer"]); a != "" {
		// the row line is outside text (their answer, kept as a row): printed as data through the one door (W4, R3)
		p.printf("kept from your answer %s -- say so in any request if this is not what you meant:\n%s", a[strings.LastIndex(a, "/")+1:], knowledge.Outside(s, knowledge.DataLabel("a knowledge row"), str(r["line"])))
	}
	if k := str(r["as_text"]); k != "" {
		p.printf("kept as text, so no factory tool reads it: %s\n", knowledge.Quoted(s, k))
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

// lastQuestions prints the open questions of the last stage's file of the route; a broken file says so, an earlier stage's
// questions never stand in for it.
func lastQuestions(s local.Store, rec Record, p *printer) {
	for _, f := range []string{"save.json", "work.json", "plan.json"} {
		d, problem := readObject(s.Project, rec.Dir, f)
		if problem == "" {
			openQuestions(s, p, d, rec.Rel+"/"+f)
			return
		}
		if isFile(s.Project, rec.Rel+"/"+f) {
			p.printf("questions open: %s\n", problem)
			return
		}
	}
}

// openQuestions prints the final stage's open questions; a wrong type is named, never read as none.
func openQuestions(s local.Store, p *printer, doc map[string]any, name string) {
	if v := doc["questions_open"]; v != nil && list(v) == nil {
		p.printf("questions open: `questions_open` of %s is not a list; read it there\n", name)
	}
	for _, q := range list(doc["questions_open"]) {
		if text := knowledge.OneLine(s, journal.Question(q)); text != "" {
			p.printf("question open: %s\n", text)
		}
	}
}

// leftNotes are the end print's lines where no save.json answers (the `work` route; a request ended before its last stage):
// what the executor did not do and the plan's targets nobody looked at, from the one readers; nothing is judged and an
// unreadable file prints nothing (its debt stands). Spec 20261217-whole-scope-look F5.
func leftNotes(s local.Store, rec Record, p *printer) {
	work, _ := readObject(s.Project, rec.Dir, "work.json")
	for _, d := range list(work["not_done"]) {
		p.printf("not done: %s -- %s\n", knowledge.OneLine(s, obj(d)["what"]), knowledge.OneLine(s, obj(d)["why"]))
	}
	if pl, problem := readPlan(s.Project, rec.Dir); problem == "" && pl.TargetsSet {
		notLooked(s, p, "the executor", work["targets"])
		for k := range pl.Checks {
			if b, prob := checkFile(s.Project, rec.Dir, k); prob == "" {
				notLooked(s, p, fmt.Sprintf("checker %d", k+1), blockAccount(b))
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
		line := knowledge.OneLine(s, o["action"])
		for _, part := range [][3]string{{"what", ": ", ""}, {"where", " (", ")"}, {"how", " -- ", ""}, {"lost", " -- lost: ", ""}} {
			if w := knowledge.OneLine(s, o[part[0]]); w != "" {
				line += part[1] + w + part[2]
			}
		}
		p.printf("- %s\n", strings.TrimPrefix(line, ": "))
	}
}

func notLooked(s local.Store, p *printer, who string, account any) {
	es, _ := journal.AccountEntries(account)
	for _, e := range es {
		if !journal.Looked(e) {
			p.printf("not looked by %s: %s -- %s\n", who, knowledge.OneLine(s, e["target"]), knowledge.OneLine(s, e["not_looked"]))
		}
	}
}

// questionsView prints every question with its reply, and for a `waiting` request the open ones or the way on (one source: waitingOpen).
func questionsView(s local.Store, rec Record, rs []Row, word string, p *printer) error {
	qs, err := questionsOf(s, rec, rs)
	if err != nil {
		return err
	}
	p.printf("%s", askedText(s, qs, rs))
	if word != "waiting" || runnerLed(rs) { // no door to answer on a request this version does not take up
		return nil
	}
	open, err := waitingOpen(s, rec, rs)
	switch {
	case err != nil:
	case len(open) > 0:
		p.printf("open: %s; answer: factory free said --task %s --question <n> --file %s, or go on without: factory free resume --task %s --choice without\n", numList(open), rec.ID, paths.ReplyFile, rec.ID)
	case answerGiven(rs):
		p.printf("%s\n", listNext(rec.ID))
	default:
		held, ok, herr := wordsHeld(s, rec, rs)
		if herr != nil || ok { // nothing is "in" while a keep-or-undo question holds words only
			return cmp.Or(herr, wordsNote(p.w, held, "", rec.ID, word))
		}
		p.printf("answers in; continue: factory free next --task %s\n", rec.ID)
	}
	return err
}

// handed is the line "knowledge handed: <n> of <m> rows" with the dropped ids, from the counts the first hand-out after the
// plan's gate kept (knowledgeCounts); a record without them prints no line.
func handed(s local.Store, rs []Row) string {
	var counts []any
	for _, r := range kindRows(rs, "stage_start") {
		if c, ok := r["knowledge"].([]any); ok && len(c) == 2 {
			counts = c
		}
	}
	if counts == nil {
		return ""
	}
	line := fmt.Sprintf("knowledge handed: %v of %v rows", counts[0], counts[1])
	var dropped []string
	for _, r := range kindRows(rs, "knowledge_dropped") {
		dropped = append(dropped, knowledge.OneLine(s, r["what"]))
	}
	if len(dropped) > 0 {
		line += "; dropped: " + strings.Join(dropped, ", ")
	}
	return line + "\n"
}

// timing is the last print's time line: the time spent waiting for the person, at a question or at a dead end.
func timing(rs []Row) string {
	var waited float64
	for i, r := range rs {
		if j := slices.IndexFunc(rs[i+1:], func(n Row) bool { return slices.Contains(stateKinds, kindOf(n)) }); slices.Contains(awaitsPerson, kindOf(r)) && j >= 0 {
			from, to := at(r), at(rs[i+1+j])
			if from.IsZero() || to.Before(from) { // no time, or the clock stepped back
				return "waiting for the person: unknown\n"
			}
			waited += to.Sub(from).Seconds()
		}
	}
	return fmt.Sprintf("waiting for the person: %.0f s\n", waited)
}

// judgedAgain: row i is a debt of a gate whose stage was gated once more since (an answer turn), so the later gate speaks for it.
func judgedAgain(rs []Row, i int) bool {
	own := false
	for j, g := range rs {
		if kindOf(g) != "gate" || g["stage"] != rs[i]["stage"] || num(g, "group") != num(rs[i], "group") {
			continue
		}
		if j > i {
			return own
		}
		was, _ := strs(g["problems"])
		own = own || slices.Contains(was, str(rs[i]["problem"]))
	}
	return false
}
