// card: L-589NRG

package free

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"factory/tools/journal"
	"factory/tools/local"
	"factory/tools/opened"
	"factory/tools/rows"
)

// The lines of the part_why_ceiling row; the first three are also whose word a ceiling is.
const (
	ceilingDefault = iota
	ceilingProject
	ceilingRequest
	ceilingFromStart  = 3
	ceilingFromGoOn   = 4
	ceilingNoStep     = 5
	ceilingNotCounted = 6
	ceilingNoTime     = 7
	ceilingUsed       = 8
	ceilingAtMost     = 9
	ceilingSkipped    = 10
	ceilingUnread     = 11
	ceilingNoCounter  = 12
	ceilingTimeNote   = 13
	ceilingLines      = 14
)

const (
	// ceilingsFile is the person's words for the project, one JSON object a line, in the work root.
	ceilingsFile = "ceilings.jsonl"
	// ceilingKind marks a word, in that file and among the rows of a request.
	ceilingKind = "ceiling"
)

// held is one ceiling as it holds now: Max is the word that decides, whose says whose it is.
type held struct {
	rows.Ceiling
	whose int
}

// isCeiling says the package has a ceiling of this name.
func isCeiling(table []rows.Ceiling, name string) bool {
	return slices.ContainsFunc(table, func(c rows.Ceiling) bool { return c.Name == name })
}

// words is the one reader of the person's words: the last word for a name decides, `default` takes the name's word back. A row
// that names no ceiling of the package, or holds no number and not `default`, holds nothing and is counted.
func words(rs []Row, table []rows.Ceiling) (said map[string]int, skipped int) {
	said = map[string]int{}
	for _, r := range rs {
		name := str(r["name"])
		n, ok := rows.CeilingNumber(r["max"])
		switch {
		case !isCeiling(table, name) || !ok && r["max"] != "default":
			skipped++
		case ok:
			said[name] = n
		default:
			delete(said, name)
		}
	}
	return said, skipped
}

// projectWords are the lines of the project's file that are words; skipped counts the other lines.
func projectWords(s local.Store) (out []Row, skipped int, err error) {
	skipped, err = opened.Lines(s, ceilingsFile, func(line []byte) bool {
		var r Row
		if json.Unmarshal(line, &r) != nil || kindOf(r) != ceilingKind {
			return false
		}
		out = append(out, r)
		return true
	})
	return out, skipped, err
}

// ceilings joins the package's numbers with the person's words: the request's, else the project's, else the package's. An
// empty rec means no request. A word that cannot be read never lowers or lifts anything; each place with one gives a note.
func ceilings(s local.Store, items []rows.Assignment, rec Record, rs []Row) (list []held, notes []string, err error) {
	table, err := packageTable(s, rows.Ceilings)
	if err != nil {
		return nil, nil, err
	}
	text, err := linesRow(items, "part_why_ceiling", ceilingLines)
	if err != nil {
		return nil, nil, err
	}
	m := &maker{}
	note := func(line int, slots map[string]string) { notes = append(notes, m.fill(text.Lines[line], slots)) }
	skippedNote := func(n int, place string) {
		if n > 0 {
			note(ceilingSkipped, map[string]string{"n": strconv.Itoa(n), "place": place})
		}
	}
	const projectPlace = ".light-factory/" + ceilingsFile
	lines, unusable, readErr := projectWords(s)
	if readErr != nil {
		note(ceilingUnread, map[string]string{"place": projectPlace, "why": local.Cause(readErr)})
	}
	project, bad := words(lines, table)
	skippedNote(unusable+bad, projectPlace)
	request, bad := words(kindRows(rs, ceilingKind), table)
	skippedNote(bad, rec.Rel+"/"+rowsFile)
	for _, c := range table {
		h := held{c, ceilingDefault}
		if n, ok := project[c.Name]; ok {
			h.Max, h.whose = n, ceilingProject
		}
		if n, ok := request[c.Name]; ok {
			h.Max, h.whose = n, ceilingRequest
		}
		list = append(list, h)
	}
	return list, notes, m.err
}

// amount shows a ceiling's number: seconds as a duration, a count as digits.
func amount(unit string, n int) string {
	if unit == "seconds" {
		return (time.Duration(n) * time.Second).String()
	}
	return strconv.Itoa(n)
}

// counted is what a counter reads: the record, the row its portion starts at, the clock and the ceiling it is compared with.
type counted struct {
	rs    []Row
	from  int
	now   time.Time
	row   rows.Ceiling
	lines []string // of part_why_ceiling
}

// counters are the code of a ceiling row's `counter`. A why that is not empty means "not counted, because": never compared.
var counters = map[string]func(counted) (used int, why string){
	"stage_starts": stageStarts,
	"work_seconds": workSeconds,
}

// portionStart is the row every count starts at: the later of the last `start` and the last go_on, else the first.
func portionStart(rs []Row) int {
	for i := len(rs) - 1; i >= 0; i-- {
		if k := kindOf(rs[i]); k == "start" || k == "resumed" && rs[i]["choice"] == "go_on" {
			return i
		}
	}
	return 0
}

// stageStarts counts the hand-outs: a cut one, a return, a later page and an answer turn are each one.
func stageStarts(c counted) (int, string) {
	return len(kindRows(c.rs[c.from:], "stage_start")), ""
}

// workSeconds is the time the factory worked in the portion; a record with no time holds none to count.
func workSeconds(c counted) (int, string) {
	sum, timed := worked(c.rs[c.from:], c.now, c.row.GapMax)
	if !timed {
		return 0, c.lines[ceilingNoTime]
	}
	return int(sum / time.Second), ""
}

// worked sums the intervals from each row with a time to the next, now being the last. An interval is left out when the
// factory rests at its start, or a row without a time inside it says it rests. timed: a row had a time. The sum is of whole
// nanoseconds: a sum of float seconds read 99 for exactly 100.
func worked(rs []Row, now time.Time, limit int) (sum time.Duration, timed bool) {
	var last time.Time
	rests, skip := false, false
	for _, r := range append(slices.Clip(rs), Row{"at": now.Format(time.RFC3339Nano)}) {
		if t := at(r); !t.IsZero() {
			timed = !last.IsZero()
			if timed && !skip {
				sum = min(sum+gap(last, t, limit), rows.CeilingMax*time.Second)
			}
			last, skip = t, false
		}
		if k := kindOf(r); slices.Contains(stateKinds, k) {
			rests = slices.Contains(awaitsPerson, k) || journal.StateClosed(k)
		}
		skip = skip || rests
	}
	return sum, timed
}

// gap is what one interval counts: nothing for a clock that stepped back, at most limit seconds (when the row has one).
func gap(from, to time.Time, limit int) time.Duration {
	return min(max(to.Sub(from), 0), time.Duration(cmp.Or(limit, rows.CeilingMax))*time.Second)
}

// tally is one ceiling of a request with what its portion has used of it, and its line. With a why, used is not compared.
type tally struct {
	held
	used      int
	why, line string
}

// tallies counts every ceiling that holds for the request; notes are the words that could not be read.
func tallies(s local.Store, items []rows.Assignment, rec Record, rs []Row, now time.Time) (out []tally, notes []string, err error) {
	list, notes, err := ceilings(s, items, rec, rs)
	if err != nil {
		return nil, nil, err
	}
	text, err := linesRow(items, "part_why_ceiling", ceilingLines)
	if err != nil {
		return nil, nil, err
	}
	m := &maker{}
	for _, h := range list {
		t := tally{held: h}
		if count, known := counters[h.Counter]; known {
			t.used, t.why = count(counted{rs, portionStart(rs), now, h.Ceiling, text.Lines})
		} else {
			t.why = m.fill(text.Lines[ceilingNoCounter], map[string]string{"counter": h.Counter})
		}
		t.line = counterLine(m, text.Lines, t)
		out = append(out, t)
	}
	return out, notes, m.err
}

// counterLine is the one line of a counter: what is spent of it, or why it is not counted.
func counterLine(m *maker, lines []string, t tally) string {
	if t.why != "" {
		return m.fill(lines[ceilingNotCounted], map[string]string{"label": t.Label, "why": t.why})
	}
	return m.fill(lines[ceilingUsed], map[string]string{"label": t.Label, "used": amount(t.Unit, t.used), "max": amount(t.Unit, t.Max), "whose": lines[t.whose]})
}

// sayCeilings is what `free status --task` and `free ceiling --task` say of the ceilings; a request the 1.0.0 runner led has none.
func sayCeilings(s local.Store, rec Record, rs []Row, out io.Writer) error {
	if runnerLed(rs) {
		return nil
	}
	items, err := rows.ReadAssignments(s.Package)
	if err != nil {
		return err
	}
	list, notes, err := tallies(s, items, rec, rs, time.Now())
	if err != nil {
		return err
	}
	var lines []string
	for _, t := range list {
		lines = append(lines, "ceiling: "+t.line)
	}
	_, err = fmt.Fprintln(out, strings.Join(append(lines, notes...), "\n"))
	return err
}

// ceiling is the look before a hand-out of group k: a counter at its maximum stops the request (errStop) before any brief is
// written, else say is what stands after the door: the notes, then the line of the counters near their maximum.
func (r *runner) ceiling(rs []Row, st leadStage, k int) (say string, err error) {
	list, notes, err := tallies(r.s, r.items, r.rec, rs, time.Now())
	if err != nil {
		return "", err
	}
	for _, n := range notes {
		say += n + "\n"
	}
	if len(kindRows(rs[portionStart(rs):], "stage_start")) == 0 { // the first brief of a portion is never compared
		return say, nil
	}
	var full, near []tally
	for _, t := range list {
		switch {
		case t.why != "": // not counted: never compared
		case t.used >= t.Max:
			full = append(full, t)
		case t.used >= t.Max-t.Max/5:
			near = append(near, t)
		}
	}
	if len(full) > 0 {
		return "", r.stopAtCeiling(rs, st, k, list, full)
	}
	if len(near) == 0 {
		return say, nil
	}
	line, err := r.render("part_ceiling_near", "", map[string]string{"spent": spent(near)})
	return say + line, err
}

// spent is the counters' lines, as the question and the near line say them.
func spent(list []tally) string {
	lines := make([]string, len(list))
	for i, t := range list {
		lines[i] = t.line
	}
	return strings.Join(lines, "; ")
}

// stopAtCeiling stops the step through deadEnd, the one writer of dead_end: part_why_ceiling is its why, part_ceiling_end its
// question. A story's row keeps the group once one was handed (seams Q53): the status names it from that hand-out.
func (r *runner) stopAtCeiling(rs []Row, st leadStage, k int, list, full []tally) error {
	text, err := linesRow(r.items, "part_why_ceiling", ceilingLines)
	if err != nil {
		return err
	}
	var labels, reached, names []string
	for _, t := range full {
		labels, reached = append(labels, t.Label), append(reached, t.Name)
	}
	gapMax := 0
	for _, t := range list {
		names = append(names, t.Name)
		if t.Unit == "seconds" {
			gapMax = max(gapMax, t.GapMax)
		}
	}
	since := ceilingFromStart
	if rs[portionStart(rs)]["choice"] == "go_on" {
		since = ceilingFromGoOn
	}
	m := &maker{items: r.items}
	why := m.part("part_why_ceiling", "", map[string]string{"names": strings.Join(labels, ", "), "spent": spent(list),
		"since": text.Lines[since], "done": cmp.Or(strings.Join(doneSteps(r.s, rs, r.led), ", "), text.Lines[ceilingNoStep])})
	note := ""
	if gapMax > 0 {
		note = m.fill(text.Lines[ceilingTimeNote], map[string]string{"gap": amount("seconds", gapMax)}) + "\n"
	}
	if m.err != nil {
		return m.err
	}
	var group []int
	if st.Story != nil && k > 0 {
		group = []int{k}
	}
	return deadEnd(r.s, r.rec, st, why, deadAsk{"part_ceiling_end", map[string]string{"time": note, "names": strings.Join(names, ", ")}, reached}, group...)
}

// doneSteps are the stages that passed a gate, each stage and group once, a group by its word where a row has one, else its
// number; an ordinary dead end takes its stage back.
func doneSteps(s local.Store, rs []Row, led []leadStage) (out []string) {
	for _, r := range rs {
		kind := kindOf(r)
		if kind != "gate" && (kind != "dead_end" || isCeilingStop(r)) {
			continue
		}
		label := ledLabel(led, str(r["stage"]), "")
		if k := num(r, "group"); k > 0 {
			label += " " + cmp.Or(groupWord(s, rs, r), strconv.Itoa(k))
		}
		if kind == "dead_end" {
			out = slices.DeleteFunc(out, func(done string) bool { return done == label })
		} else if !slices.Contains(out, label) {
			out = append(out, label)
		}
	}
	return out
}

// isCeilingStop: a dead end that holds the key `ceiling`, whatever its value.
func isCeilingStop(row Row) bool {
	_, held := row["ceiling"]
	return held && kindOf(row) == "dead_end"
}

// deadChoices are the choices a dead end offers.
func deadChoices(row Row) []string {
	if isCeilingStop(row) {
		return []string{"go_on", "stop"}
	}
	return []string{"retry", "stop"} // an old row may list `without`, which no longer answers a dead end
}

// pastCeilings is the rows without the ceiling stops and their go_on answers, so the step the ceiling met is taken as if it
// had not been met; the file is untouched.
func pastCeilings(rs []Row) []Row {
	return slices.DeleteFunc(slices.Clone(rs), func(r Row) bool { return isCeilingStop(r) || kindOf(r) == "resumed" && r["choice"] == "go_on" })
}

// ceilingWord is the row `--set <name>=<n|default>` asks to write; both checks run before anything is written.
func ceilingWord(table []rows.Ceiling, set string) (Row, error) {
	name, value, _ := strings.Cut(set, "=")
	if !isCeiling(table, name) {
		names := make([]string, len(table))
		for i, c := range table {
			names[i] = c.Name
		}
		return nil, fmt.Errorf("free: no ceiling is named %q; the names: %s", name, strings.Join(names, ", "))
	}
	row := Row{"kind": ceilingKind, "name": name, "max": value}
	if value == "default" {
		return row, nil
	}
	n, err := strconv.ParseUint(value, 10, 64) // digits alone: no sign, no space
	number, ok := rows.CeilingNumber(float64(n))
	if err != nil || !ok {
		return nil, fmt.Errorf("free: a ceiling is a whole number from 1 to %d, or the word default", rows.CeilingMax)
	}
	row["max"] = number
	return row, nil
}

// keepForRequest writes the word into the request's record and reads the record back.
func keepForRequest(s local.Store, task string, row Row) (Record, []Row, error) {
	rec, err := lookup(s, task)
	if err != nil {
		return rec, nil, err
	}
	rs, err := readRows(s, rec)
	if err != nil {
		return rec, nil, err
	}
	if err = refuseRunnerLed(s, rec, rs); err != nil {
		return rec, nil, err
	}
	if err = appendRow(s, rec, row); err != nil {
		return rec, nil, err
	}
	rs, err = readRows(s, rec)
	return rec, rs, err
}

// keepForProject appends the word to the project's file.
func keepForProject(s local.Store, row Row) error {
	row["at"] = time.Now().UTC().Format(time.RFC3339)
	line, err := json.Marshal(row)
	if err != nil {
		return err
	}
	return s.Locked(ceilingsFile, func() error { return s.Append(ceilingsFile, append(line, '\n')) })
}

// ceilingSet is `free ceiling`: it keeps the person's word, then says the ceiling that now holds, with
// --task also what is spent, and what could not be read.
func ceilingSet(s local.Store, a map[string]string, out io.Writer) error {
	table, err := packageTable(s, rows.Ceilings)
	if err != nil {
		return err
	}
	row, err := ceilingWord(table, a["set"])
	if err != nil {
		return err
	}
	items, err := rows.ReadAssignments(s.Package)
	if err != nil {
		return err
	}
	text, err := linesRow(items, "part_why_ceiling", ceilingLines)
	if err != nil {
		return err
	}
	var rec Record
	var rs []Row
	if a["task"] == "" {
		err = keepForProject(s, row)
	} else {
		rec, rs, err = keepForRequest(s, a["task"], row)
	}
	if err != nil {
		return err
	}
	list, notes, err := ceilings(s, items, rec, rs)
	if err != nil {
		return err
	}
	h := list[slices.IndexFunc(list, func(h held) bool { return h.Name == row["name"] })]
	m := &maker{}
	line := m.fill(text.Lines[ceilingAtMost], map[string]string{"label": h.Label, "max": amount(h.Unit, h.Max), "whose": text.Lines[h.whose]})
	if m.err != nil {
		return m.err
	}
	if a["task"] != "" {
		notes = nil // sayCeilings, the last printer of the call, says them
	}
	if _, err = fmt.Fprintln(out, strings.Join(append([]string{line}, notes...), "\n")); err != nil || a["task"] == "" {
		return err
	}
	return sayCeilings(s, rec, rs, out)
}
