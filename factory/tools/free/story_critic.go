// card: L-335JGZ

package free

import (
	"slices"
	"strconv"
	"strings"

	"factory/tools/knowledge"
	pagescheck "factory/tools/pages_check"
	storyrecord "factory/tools/record"
)

// reading is what the rows and the record say of a stage's critic since the last gate row.
type reading struct {
	word   string // the exits row's `critic`; "" where no critic was handed
	rounds int    // fix rounds given
	owed   bool   // nobody has read the work since it was made or last rewritten
	first  int    // the record's seq at the first critic's hand-out
	before int    // the seq of the critic whose reading the work was last rewritten after
	last   Row    // the last critic's stage_start
	open   []storyrecord.Item
	left   []leftover // at the last stage alone: what the end names
}

// criticStep is the critic inside the gate, after the gate found nothing to return: it hands the critic or a fix round
// (errHanded), else it says what the reading came to. No outcome of a reading is a dead end (W-482XPQ).
func (r *runner) criticStep(st leadStage, k int) (reading, error) {
	if st.Critic == "none" {
		return reading{}, nil
	}
	rules, err := pagescheck.ReadGateRules(r.s.Package)
	if err != nil {
		return reading{}, err
	}
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return reading{}, err
	}
	d, err := storyRecordOf(r.s, r.rec)
	if err != nil {
		return reading{}, err
	}
	rd, err := r.readingOf(st, rs, d)
	if err != nil {
		return rd, err
	}
	switch silent := rd.word == "silent"; {
	case rd.owed:
		return rd, r.handCritic(st, k, rd)
	case silent && rd.last["cut"] != true: // silent once: its worker may still be at work
		r.cut = true
		return rd, r.handCritic(st, k, rd)
	case !silent && len(rd.open) > 0 && rd.rounds < *pagescheck.Family(rules, st.Critic, "critic")[0].FixRounds:
		return rd, r.handFix(st, k, rd)
	}
	return rd, nil
}

// handCritic hands the critic's brief; a later round reads only what its findings and the rows written since point at. One
// handed again after silence is told to look at what the worker before it left, a probe half done among it.
func (r *runner) handCritic(st leadStage, k int, rd reading) error {
	r.critic = rd.rounds + 1
	text, err := r.brief(st, k)
	if err == nil && r.critic > 1 && len(rd.open) > 0 { // with no finding to name, "read only these" would leave the rewrite unread
		text, err = r.withPart(text, "critic_again", map[string]string{"ids": idsOf(rd.open), "seq": strconv.Itoa(rd.before)})
	}
	if err == nil && r.cut {
		text, err = r.withPart(text, "part_cut", map[string]string{"task": r.rec.Rel})
	}
	if err != nil {
		return err
	}
	return r.hand(st, k, 1, text, false)
}

// handFix hands the performer the open findings by their ids. Not sendBack: that spends the form's one return.
func (r *runner) handFix(st leadStage, k int, rd reading) error {
	r.fix = rd.rounds + 1
	text, err := r.brief(st, k)
	if err == nil {
		text, err = r.withPart(text, "critic_return", map[string]string{"ids": idsOf(rd.open), "task_id": r.rec.ID})
	}
	if err != nil {
		return err
	}
	return r.hand(st, k, 1, text, false)
}

// withPart is a brief with one more part at its end.
func (r *runner) withPart(text, kind string, slots map[string]string) (string, error) {
	part, err := r.shared(kind, slots)
	return text + "\n\n" + part, err
}

// readingOf reads the stage's critic from the rows and the record; it writes nothing.
func (r *runner) readingOf(st leadStage, rs []Row, d storyrecord.Story) (rd reading, err error) {
	rd = readSteps(rs)
	if rd.last == nil {
		return rd, nil
	}
	rd.word = criticWord(d, st.ID, num(rd.last, "seq"))
	for _, f := range unsettled(d) {
		if f.Stage == st.ID && f.Seq > rd.first && f.Text("mark") == "open" {
			rd.open = append(rd.open, f)
		}
	}
	rd.left, err = r.namedAtEnd(st, rd, d)
	return rd, err
}

// readSteps walks the hand-outs since the last gate row. A fix or a returned step rewrites the work, so it owes a new
// reading: a report returned after its reading must not stay `independent`.
func readSteps(rs []Row) (rd reading) {
	rd.owed = true
	for _, row := range rs[lastKind(rs, "gate")+1:] {
		switch {
		case kindOf(row) != "stage_start":
		case num(row, "critic") > 0:
			if rd.last == nil {
				rd.first = num(row, "seq")
			}
			rd.last, rd.owed = row, false
		case num(row, "fix") > 0 || row["returned"] == true:
			rd.rounds, rd.owed, rd.before = max(rd.rounds, num(row, "fix")), true, num(rd.last, "seq")
		}
	}
	return rd
}

// criticWord is who read, by the marked rows written after the last critic was handed. Where it cannot tell, it never
// says `independent`.
func criticWord(d storyrecord.Story, stage string, since int) string {
	word := "silent"
	for _, row := range d.Rows {
		if row.Section != "findings" || row.Stage != stage || row.Text("mark") == "" || row.Seq <= since {
			continue
		}
		switch row.Text("method") {
		case "not_independent":
			return "not_independent"
		case "independent":
			word = "independent"
		default:
			if word == "silent" {
				word = "not_independent"
			}
		}
	}
	return word
}

// unsettled are the live findings a critic neither saw settled nor left as a note; a mark the writer no longer takes is
// among them.
func unsettled(d storyrecord.Story) []storyrecord.Item {
	return slices.DeleteFunc(d.Live("findings"), func(f storyrecord.Item) bool {
		return slices.Contains([]string{"", "fixed", "note"}, f.Text("mark"))
	})
}

// idsOf names rows in a brief: nothing of a finding's words enters a brief by code (W-834CWD).
func idsOf(found []storyrecord.Item) string {
	var ids []string
	for _, f := range found {
		ids = append(ids, f.ID)
	}
	return strings.Join(ids, ", ")
}

// namedAtEnd is what the person is told at the last stage: each finding of its critic still unsettled, and a silent critic.
func (r *runner) namedAtEnd(st leadStage, rd reading, d storyrecord.Story) (left []leftover, err error) {
	if !r.lastOnRoute(st) {
		return nil, nil
	}
	row, err := linesRow(r.items, "critic_return", 2)
	if err != nil {
		return nil, err
	}
	m := &maker{items: r.items}
	for _, f := range unsettled(d) {
		if f.Stage == st.ID {
			line := m.fill(row.Lines[0], map[string]string{"text": knowledge.OneLine(r.s, f.Text("text"))})
			left = append(left, leftover{problem: line, debt: true})
		}
	}
	if rd.word == "silent" {
		left = append(left, leftover{problem: row.Lines[1], debt: true})
	}
	return left, m.err
}

// rowAfterCritic is the gate's row with the critic's step before it: what the reading left travels with the leftovers. A story's
// form problem is a dead end, so it has no reading.
func (r *runner) rowAfterCritic(st leadStage, k int, form []string, know []leftover) (Row, []leftover, error) {
	var rd reading
	if st.Story != nil && len(form) == 0 {
		var err error
		if rd, err = r.criticStep(st, k); err != nil {
			return nil, nil, err
		}
		know = append(know, rd.left...)
	}
	row := gateRow(st, k, form, know)
	if rd.word != "" {
		row["critic"], row["rounds"] = rd.word, rd.rounds
	}
	return row, know, nil
}
