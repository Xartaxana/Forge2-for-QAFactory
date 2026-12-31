// card: L-698CWD

package free

import (
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"

	"factory/tools/knowledge"
	story "factory/tools/record" // the tests of this package have a `record` of their own
	"factory/tools/rows"
)

// stopOption is the one closed answer of a stop: the person agrees to what it showed.
const stopOption = "go_on"

// shownOn closes a stop shown again: the person sees a changed list and nobody waits for them (the owner's word, 29.12.2026).
const shownOn = "a change shown again; it asked nothing"

// passed: a stop whose last reply is consent; words said after it take the consent back.
func (q Q) passed() bool {
	return q.Stop && len(q.Replies) > 0 && q.Replies[len(q.Replies)-1] == "option: "+stopOption
}

// askedAs is the question as later prints hold it: a stop nobody waits on is named, not printed again, or every later brief
// would carry each stop whole.
func (q Q) askedAs() string {
	if q.Stop && !q.open() {
		return fmt.Sprintf("the stop after %s; what it showed: questions/%d.json", q.Stage, q.N)
	}
	return q.Text
}

// askedAgain refuses an answer to a stop that a later one of the same step replaced: the person would answer an old list.
func askedAgain(qs []Q, q Q) error {
	if !q.Stop {
		return nil
	}
	for _, later := range slices.Backward(qs) {
		if later.N > q.N && later.Stop && later.Stage == q.Stage {
			return fmt.Errorf("free: question %d was asked again as question %d: answer that one", q.N, later.N)
		}
	}
	return nil
}

// behind: the step of this question, not of the final list, has passed its gate and was not handed again since, so words
// said now go to no step of their own and reopen nothing.
func (q Q) behind(rs []Row) bool {
	last := ""
	for _, row := range rs {
		if kind := kindOf(row); row["stage"] == q.Stage && (kind == "gate" || kind == "stage_start" || kind == "dead_end" && !isCeilingStop(row)) { // a dead end after its gate hands it again
			last = kind
		}
	}
	return !q.List && (last == "gate" || q.Carried != "") // a carried one goes to no step either
}

// looks is the stops of a step and, apart from them, those of other steps that the person agreed to.
func looks(qs []Q, stage string) (own, agreed []Q) {
	for _, q := range qs {
		switch {
		case !q.Stop:
		case q.Stage == stage:
			own = append(own, q)
		case q.passed() || q.Carried == shownOn || slices.Contains(q.Replies, "option: "+stopOption) && askedAgain(qs, q) == nil: // words said after the gate take no consent back, those before it led to a new stop
			agreed = append(agreed, q)
		}
	}
	return own, agreed
}

// openStop writes the look the person takes at what a finished step left, as one more blocking question of that step (`asked`
// parks or carries it); a repeat is printed and carried at once. Nothing while the step's last stop is open or holds words
// not handed on yet, or was carried for another reason than a repeat, and nothing once what they saw still stands.
func (r *runner) openStop(st rows.FreeStage, form []string) error {
	if st.Stop == nil {
		return nil
	}
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return err
	}
	qs, err := questionsOf(r.s, r.rec, rs)
	if err != nil {
		return err
	}
	stops, agreed := looks(qs, st.ID)
	if err = r.listBeside(stops...); err != nil { // a cut may have left the open one without its file
		return err
	}
	var last Q
	if len(stops) > 0 {
		last = stops[len(stops)-1]
		if last.open() && len(stops) > 1 { // a cut left a repeat open
			return r.showOn(rs, st.ID, last)
		}
		if heldBy(rs, last) {
			return r.liftStop(rs, st.ID, last) // a cut may have left it open before it was carried
		}
	}
	d, err := story.Load(r.s, r.rec.ID)
	if err != nil {
		return fmt.Errorf("free: %w", err)
	}
	if (last.passed() || last.Carried == shownOn) && stands(d, st.Stop, last.Shown) {
		return nil
	}
	lines, ids, err := r.stopShown(d, st.Stop, stops, agreed)
	if err != nil {
		return err
	}
	return r.writeStop(rs, st, lines, ids, form, len(stops) > 0)
}

// heldBy: the step's last stop keeps a new one from being written: carried for another reason than a repeat, or open, or
// holding words not handed on yet.
func heldBy(rs []Row, last Q) bool {
	if last.Carried != "" {
		return last.Carried != shownOn
	}
	return !last.passed() && !consumed(rs, last)
}

// writeStop writes the stop's question; a repeat is printed and waits for nobody.
func (r *runner) writeStop(rs []Row, st rows.FreeStage, lines, ids, form []string, repeat bool) error {
	kind := "part_stop"
	if repeat {
		kind = "part_stop_again"
	}
	text, err := r.render(kind, st.ID, map[string]string{"shown": strings.Join(lines, "\n"), "problems": strings.Join(form, "\n"),
		"record": r.rec.Rel + "/record.yaml", "task": r.rec.Rel, "task_id": r.rec.ID})
	if err != nil {
		return err
	}
	text = r.s.RedactText(text)
	n, err := writeQuestion(r.s, r.rec, Row{"stage": st.ID}, st.Label, text, map[string]any{"stop": true, "options": []string{stopOption}, "shown": ids})
	if err != nil {
		return err
	}
	if err = r.listBeside(Q{N: n, Text: text}); err != nil {
		return err
	}
	if repeat {
		return r.showOn(rs, st.ID, Q{N: n, Text: text})
	}
	return r.liftStop(rs, st.ID, Q{N: n})
}

// agentLine is a line of a question that speaks to the agent, not to the person.
var agentLine = regexp.MustCompile(`(?m)^For the agent only:.*\n?`)

// listBeside leaves the last stop's own text, less the agent's lines, as the file the person opens, while that stop is open
// (the owner's word, 31.12.2026).
func (r *runner) listBeside(stops ...Q) error {
	if len(stops) == 0 || !stops[len(stops)-1].open() {
		return nil
	}
	q := stops[len(stops)-1]
	name := fmt.Sprintf("%s/questions/%d.txt", r.rec.name, q.N)
	if _, err := r.s.Read(name); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return r.s.Write(name, []byte(agentLine.ReplaceAllString(q.Text, ""))) // whole or not at all
}

// showOn prints a repeat and carries it: nobody is waited for (the owner's word, 29.12.2026). Where nobody is asked anyway, or they lifted the
// stop for good, the repeat goes as any other stop does.
func (r *runner) showOn(rs []Row, stage string, q Q) error {
	if unattended(rs) || knowledge.StopLifted(r.s, stage) {
		return r.liftStop(rs, stage, q)
	}
	if _, err := fmt.Fprintf(r.out, "question %d\n%s\n", q.N, q.Text); err != nil {
		return err
	}
	return r.carryStop(stage, q.N, shownOn)
}

// liftStop carries the stop q while it is open, when they lifted the stage's stop for good: as one nobody is asked
// about, so the walk goes on in this call. Where nobody is asked anyway, `asked` carries it in its own words.
func (r *runner) liftStop(rs []Row, stage string, q Q) error {
	if !q.open() || unattended(rs) || !knowledge.StopLifted(r.s, stage) {
		return nil
	}
	if _, err := fmt.Fprintf(r.out, "The stop after %s is lifted by the person's standing word; what it showed: %s/questions/%d.txt\n", stage, r.rec.Rel, q.N); err != nil {
		return err
	}
	return r.carryStop(stage, q.N, "lifted by the person's standing word")
}

// carryStop closes the stop n without an answer.
func (r *runner) carryStop(stage string, n int, why string) error {
	err := appendRow(r.s, r.rec, Row{"kind": "carried", "n": n, "stage": stage, "why": why})
	var rs []Row
	if err == nil {
		rs, err = readRows(r.s, r.rec)
	}
	if err == nil { // the request may stand at this very stop: the wait ends with it
		_, err = endWaiting(r.s, r.rec, rs)
	}
	return err
}

// ownAnswer is the form the briefs give `where` of a source that is an answer of the person: `question <n>`.
var ownAnswer = regexp.MustCompile(`^question \d+\b`)

// stands: nothing they saw reads differently now or was ended, and no row came into the stop's sections but their own
// answer taken in as a source: alone it changes nothing they agreed to.
func stands(d story.Story, sections, shown []string) bool {
	seen := d.Seen(shown)
	for _, id := range shown {
		if now, _ := d.Current(id); now.Ended != "" || !slices.Contains(seen, now.ID) {
			return false
		}
	}
	return !slices.ContainsFunc(sections, func(name string) bool {
		return slices.ContainsFunc(d.Live(name), func(row story.Item) bool {
			return !slices.Contains(seen, row.ID) && (name != "sources" || !ownAnswer.MatchString(row.Text("where")))
		})
	})
}

// stopShown is the stop's list: section by section the live rows whose words neither an earlier stop of the step nor a stop
// of another step they agreed to showed, each with the row it stands in place of, then the rows of the last of those that were
// ended with nothing in their place; at a repeat it stands between the two lines of the row part_stop.
// ids are every live row of the sections, what a go_on holds for: a stop that shows only a change asks consent for the rest too.
func (r *runner) stopShown(d story.Story, sections []string, earlier, agreed []Q) (lines, ids []string, err error) {
	var seen, before []string
	for _, q := range slices.Concat(agreed, earlier) {
		seen, before = append(seen, q.Shown...), q.Shown
	}
	same := d.Seen(seen)
	for _, name := range sections {
		live := d.Live(name)
		fresh := unseen(d, live, seen, same)
		for _, row := range live {
			ids = append(ids, row.ID)
		}
		switch {
		case len(fresh) > 0:
			lines = append(append(lines, name), fresh...)
		case len(earlier) == 0 && len(live) == 0:
			lines = append(lines, name+": nothing recorded")
		default:
			continue
		}
		if name == "checks" {
			lines = append(lines, fmt.Sprintf("autotests proposed: %d", planned(d)))
		}
	}
	for _, id := range before {
		if now, _ := d.Current(id); now.Ended != "" {
			lines = append(lines, id+"; ended: "+knowledge.OneLine(r.s, now.Ended))
		}
	}
	if len(earlier) == 0 {
		return lines, ids, nil
	}
	row, err := linesRow(r.items, "part_stop", 2)
	if err != nil {
		return nil, nil, err
	}
	return append(append([]string{row.Lines[0]}, lines...), row.Lines[1]), ids, nil
}

// unseen is a line for each of these rows whose words they were not shown, with the row it stands in place of.
func unseen(d story.Story, live []story.Item, seen, same []string) (lines []string) {
	for _, row := range live {
		if !slices.Contains(same, row.ID) {
			lines = append(lines, d.Line(row)+inPlaceOf(d, row.ID, seen))
		}
	}
	return lines
}

// inPlaceOf names the last row they were shown that the row id now stands where it stood, or nothing.
func inPlaceOf(d story.Story, id string, shown []string) string {
	for _, old := range slices.Backward(shown) {
		if now, ok := d.Current(old); ok && now.ID == id {
			return "; in place of " + old
		}
	}
	return ""
}

// planned is how many autotests the live checks propose.
func planned(d story.Story) (n int) {
	for _, row := range d.Live("checks") {
		n += len(row.List("planned_tests"))
	}
	return n
}
