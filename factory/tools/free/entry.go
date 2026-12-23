// card: L-490LOQ (node N3 of the entry command spec)

package free

import (
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/rows"
)

// The bounds of the printed list: the entries a held start shows, the waiting requests a reminder names, the characters of a
// request's first words.
const (
	shownOpen    = 5
	shownWaiting = 3
	firstChars   = 160
)

// The lines of the part_open_request row.
const (
	openStep = iota
	openWaits
	openAnswersIn
	openDeadEnd
	openRunner
	openBetween
	openUnread
	openMore
	openNone
	openLines
)

// others is what one reading of every request says: the entries of those not ended, newest activity first, and of them those
// that wait for the person. Only a readable one holds a start: no command could end an unreadable one, so it would hold every
// start for good.
type others struct {
	row            rows.Assignment
	lines, waiting []string
	readable       int
	reminded       bool // a request started within term said the reminder
}

// entry is one unfinished request as the list shows it. moved is the time of its last row: a step, a question or a wait writes
// no journal event, so the journal's order would hide the request that moved last under the cap.
type entry struct {
	text            string
	moved           time.Time // zero for an unreadable record: it goes last
	readable, waits bool
}

// openOthers reads every request of the project before this one is recorded (W-627LOQ, n7-5e: a second command while a
// request is open must not put two workers on one stand). The caller of a start holds `free-start`.
func openOthers(s local.Store, m *maker, term time.Duration) (o others, err error) {
	filed, err := journal.Requests(s)
	if err != nil {
		return o, err
	}
	if o.row, err = linesRow(m.items, "part_open_request", openLines); err != nil {
		return o, err
	}
	var found []entry
	for _, req := range filed {
		e, err := o.look(s, m, req, term)
		if err != nil {
			return o, err
		}
		if e.text != "" {
			found = append(found, e)
		}
	}
	slices.SortStableFunc(found, func(a, b entry) int { return b.moved.Compare(a.moved) })
	for _, e := range found {
		o.lines = append(o.lines, e.text)
		if e.readable {
			o.readable++
		}
		if e.waits {
			o.waiting = append(o.waiting, e.text)
		}
	}
	return o, m.err
}

// look reads one request: its entry, empty for one that is not listed, and whether it said the reminder within term.
func (o *others) look(s local.Store, m *maker, req journal.Request, term time.Duration) (entry, error) {
	rec, err := place(s, req.ID)
	var rs []Row
	if err == nil {
		rs, err = readRows(s, rec)
	}
	if err != nil {
		return entry{text: m.fill(o.row.Lines[openUnread], map[string]string{"id": req.ID, "rec": rec.Rel}) + "\n"}, nil
	}
	o.reminded = o.reminded || remindedWithin(rs, term)
	if len(rs) == 0 || requestEnded(lastState(rs)) { // a cut before Open, or an ended request
		return entry{}, nil
	}
	stands, waits, err := standsAt(s, o.row, rec, rs)
	if err != nil {
		return entry{}, err
	}
	last := rs[len(rs)-1]
	text := m.part("part_open_request", "", map[string]string{
		"id": req.ID, "ticket": req.Ticket, "begun": stamp(rs[0]), "moved": stamp(last), "stands": stands, "words": firstWords(s, rec),
	})
	return entry{text: text, moved: at(last), readable: true, waits: waits}, nil
}

// remindedWithin: the request's start row says the reminder was given less than term ago. A mark ahead of the clock or with
// no readable time is no mark.
func remindedWithin(rs []Row, term time.Duration) bool {
	i := lastKind(rs, "start")
	if i < 0 || rs[i]["reminded"] != true {
		return false
	}
	age := time.Since(at(rs[i]))
	return age >= 0 && age < term
}

// standsAt is the one place that says where a request not ended stands, and whether it waits for the person.
func standsAt(s local.Store, row rows.Assignment, rec Record, rs []Row) (stands string, waits bool, err error) {
	state := lastState(rs)
	switch {
	case runnerLed(rs):
		return row.Lines[openRunner], false, nil
	case state == "dead_end":
		return row.Lines[openDeadEnd], true, nil
	case answerGiven(rs): // a list answered in part has no open question, yet it is what they said they would finish
		return row.Lines[openWaits], true, nil
	case state == "waiting":
		if nums, err := waitingOpen(s, rec, rs); err != nil || len(nums) > 0 { // unreadable questions read as waiting
			return row.Lines[openWaits], true, nil
		}
		return row.Lines[openAnswersIn], false, nil
	}
	step, out := stepOut(rs)
	if !out {
		return row.Lines[openBetween], false, nil
	}
	table, err := freeTable(s)
	if err != nil {
		return "", false, err
	}
	stands, err = rows.RenderBrief(row.Lines[openStep], map[string]string{"step": stageLabel(table, str(step["stage"]))})
	return stands, false, err
}

// firstWords are the request's own first words: one line, redacted first and cut after, so that a cut never leaves half a secret.
func firstWords(s local.Store, rec Record) string {
	text, found, err := rec.read(s, "request.md")
	if err != nil || !found {
		return "unknown"
	}
	words := []rune(knowledge.Quoted(s, text))
	return string(words[:min(len(words), firstChars)])
}

// shown is the first n entries and, past them, the count line.
func (o others) shown(m *maker, entries []string, n int) string {
	if len(entries) <= n {
		return strings.Join(entries, "")
	}
	return strings.Join(entries[:n], "") + m.fill(o.row.Lines[openMore], map[string]string{"n": strconv.Itoa(len(entries) - n)}) + "\n"
}

// sayHeld is the print of a start that started nothing.
func sayHeld(out io.Writer, m *maker, o others) error {
	text := m.part("part_open_list", "", map[string]string{"list": o.shown(m, o.lines, shownOpen)})
	if m.err != nil {
		return m.err
	}
	_, err := io.WriteString(out, text)
	return err
}

// sayReminder names the requests that wait for the person and counts the other unfinished ones (W-734IMT).
func sayReminder(out io.Writer, m *maker, o others, days int) error {
	row, err := linesRow(m.items, "part_remind", 1)
	if err != nil {
		return err
	}
	var waiting, unfinished string
	if len(o.waiting) > 0 {
		waiting = m.part("part_remind_waiting", "", map[string]string{"list": o.shown(m, o.waiting, shownWaiting)})
	}
	if n := o.readable - len(o.waiting); n > 0 {
		unfinished = m.fill(row.Lines[0], map[string]string{"n": strconv.Itoa(n)}) + "\n"
	}
	text := m.part("part_remind", "", map[string]string{"waiting": waiting, "unfinished": unfinished, "days": strconv.Itoa(days)})
	if m.err != nil {
		return m.err
	}
	_, err = io.WriteString(out, text)
	return err
}

// listOpen is `status` with no --task: every unfinished request, no cap.
func listOpen(s local.Store, out io.Writer) error {
	items, err := rows.ReadAssignments(s.Package)
	if err != nil {
		return err
	}
	o, err := openOthers(s, &maker{items: items}, 0)
	if err != nil {
		return err
	}
	list := strings.Join(o.lines, "")
	if list == "" {
		list = o.row.Lines[openNone] + "\n"
	}
	_, err = fmt.Fprint(out, list)
	return err
}
