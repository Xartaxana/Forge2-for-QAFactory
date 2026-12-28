// card: L-698CWD

package free

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"factory/tools/knowledge"
	story "factory/tools/record" // the tests of this package have a `record` of their own
	"factory/tools/rows"
)

// stopOption is the one closed answer of a stop: the person agrees to what it showed.
const stopOption = "go_on"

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
		case q.passed() || slices.Contains(q.Replies, "option: "+stopOption) && askedAgain(qs, q) == nil: // words said after the gate take no consent back, those before it led to a new stop
			agreed = append(agreed, q)
		}
	}
	return own, agreed
}

// openStop writes the look the person takes at what a finished step left, as one more blocking question of that step (`asked`
// parks or carries it). Nothing while the step's last stop is carried, open or holds words not handed on yet, and nothing
// once they agreed to what still stands.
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
	var last Q
	if len(stops) > 0 {
		last = stops[len(stops)-1]
		if last.Carried != "" || !last.passed() && !consumed(rs, last) {
			return r.liftStop(rs, st.ID, last) // a cut may have left it open before it was carried
		}
	}
	d, err := story.Load(r.s, r.rec.ID)
	if err != nil {
		return fmt.Errorf("free: %w", err)
	}
	if last.passed() && stands(d, st.Stop, last.Shown) {
		return nil
	}
	lines, ids, err := r.stopShown(d, st.Stop, stops, agreed)
	if err != nil {
		return err
	}
	text, err := r.render("part_stop", st.ID, map[string]string{"shown": strings.Join(lines, "\n"), "problems": strings.Join(form, "\n"),
		"record": r.rec.Rel + "/record.yaml", "task": r.rec.Rel, "task_id": r.rec.ID})
	if err != nil {
		return err
	}
	n, err := writeQuestion(r.s, r.rec, Row{"stage": st.ID}, st.Label, r.s.RedactText(text), map[string]any{"stop": true, "options": []string{stopOption}, "shown": ids})
	if err != nil {
		return err
	}
	return r.liftStop(rs, st.ID, Q{N: n})
}

// liftStop carries the stop q while it is open, when they lifted the stage's stop for good: as one nobody is asked
// about, so the walk goes on in this call. Where nobody is asked anyway, `asked` carries it in its own words.
func (r *runner) liftStop(rs []Row, stage string, q Q) error {
	if !q.open() || unattended(rs) || !knowledge.StopLifted(r.s, stage) {
		return nil
	}
	if _, err := fmt.Fprintf(r.out, "The stop after %s is lifted by the person's standing word; what it showed: %s/questions/%d.json\n", stage, r.rec.Rel, q.N); err != nil {
		return err
	}
	err := appendRow(r.s, r.rec, Row{"kind": "carried", "n": q.N, "stage": stage, "why": "lifted by the person's standing word"})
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

// stands: nothing they saw was replaced or ended, and no row came into the stop's sections but their own answer taken in
// as a source: alone it changes nothing they agreed to.
func stands(d story.Story, sections, shown []string) bool {
	for _, id := range shown {
		if now, _ := d.Current(id); now.ID != id || now.Ended != "" {
			return false
		}
	}
	return !slices.ContainsFunc(sections, func(name string) bool {
		return slices.ContainsFunc(d.Live(name), func(row story.Item) bool {
			return !slices.Contains(shown, row.ID) && (name != "sources" || !ownAnswer.MatchString(row.Text("where")))
		})
	})
}

// stopShown is the stop's list: section by section the live rows that neither an earlier stop of the step nor a stop of
// another step they agreed to showed, then the rows of the last of those that were ended with nothing in their place; at a repeat it stands between the two lines of the row part_stop.
// ids are every live row of the sections, what a go_on holds for: a stop that shows only a change asks consent for the rest too.
func (r *runner) stopShown(d story.Story, sections []string, earlier, agreed []Q) (lines, ids []string, err error) {
	var seen, before []string
	for _, q := range slices.Concat(agreed, earlier) {
		seen, before = append(seen, q.Shown...), q.Shown
	}
	for _, name := range sections {
		var fresh []string
		for _, row := range d.Live(name) {
			ids = append(ids, row.ID)
			if !slices.Contains(seen, row.ID) {
				fresh = append(fresh, d.Line(row))
			}
		}
		switch {
		case len(fresh) > 0:
			lines = append(append(lines, name), fresh...)
		case len(earlier) == 0 && len(d.Live(name)) == 0:
			lines = append(lines, name+": nothing recorded")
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
