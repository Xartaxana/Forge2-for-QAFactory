// card: L-698CWD

// This file is the return after the check: the findings a checker sends back go to the step the row's `back` names, `returns`
// times at most (L-698CWD); while a return is left, the last checker reads the mend.
package free

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"factory/tools/knowledge"
	story "factory/tools/record" // the tests of this package have a `record` of their own
	"factory/tools/rows"
)

// checkReturn moves the return on before row i is handed. New findings go to the mending step; after a mend the last checker
// reads it while a return is left. A return written and never handed (a cut, a ceiling) is handed again.
func (r *runner) checkReturn(i int, rs []Row) error {
	st, c := r.table[i-1], lastKind(rs, "check_return")
	left := returnLeft(rs, st)
	switch {
	case r.reopened(rs): // answers after the report: its author looks at them himself
		return nil
	case c > lastKind(rs, "stage_start"):
		return r.handMend(rs[c])
	case mended(rs):
		if !left || rs[c]["rows"] == nil { // no mark: an older package wrote it, and what came after it cannot be told
			return nil
		}
		return r.handWhole(st, len(st.Checkers))
	}
	d, err := story.Load(r.s, r.rec.ID)
	if err != nil {
		return fmt.Errorf("free: %w", err)
	}
	var was, ids, said []string
	for _, row := range kindRows(rs, "check_return") {
		sent, _ := strs(row["findings"])
		was = append(was, sent...)
	}
	for _, f := range d.SendBacks() {
		if !slices.Contains(was, f.ID) {
			ids, said = append(ids, f.ID), append(said, f.Text("send_back"))
		}
	}
	if ids == nil || !left {
		return nil
	}
	ended := []string{} // empty is not absent: an older package kept none
	for _, row := range d.Rows {
		if row.Ended != "" {
			ended = append(ended, row.ID)
		}
	}
	row := Row{"kind": "check_return", "stage": st.Back, "from": st.ID, "findings": ids, "rows": len(d.Rows), "ended": ended}
	if err = r.keepReturn(row, st.ID, 0, said); err != nil {
		return err
	}
	return r.handMend(row)
}

// handMend hands the step a return goes to.
func (r *runner) handMend(row Row) error {
	back, err := r.at(str(row["stage"]))
	if err != nil {
		return err
	}
	return r.handWhole(r.table[back], 0)
}

// handWhole hands a step, or its checker k, that was handed its parts before: the whole brief at once.
func (r *runner) handWhole(st rows.FreeStage, k int) error {
	text, err := r.brief(st, k)
	if err != nil {
		return err
	}
	return r.hand(st, k, r.lastPage(st, k), text, false)
}

// returnLeft: the row with checkers may still send findings back; a row that names no number sends once.
func returnLeft(rs []Row, from rows.FreeStage) bool {
	return len(kindRows(rs, "check_return")) < max(1, from.Returns)
}

// returnOpen: the step the check sent findings back to has not passed its gate since; no other step is handed meanwhile.
func returnOpen(rs []Row) bool { return lastKind(rs, "check_return") > lastKind(rs, "gate") }

// mended: the last gate is that of the last return's mend.
func mended(rs []Row) bool {
	c, g := lastKind(rs, "check_return"), lastKind(rs, "gate")
	return c >= 0 && g > c && rs[g]["stage"] == rs[c]["stage"]
}

// mark is how many rows the record held at the return of row; a row without it (an older package) marks the record as it is.
func mark(row Row, d story.Story) int {
	if row["rows"] == nil {
		return len(d.Rows)
	}
	return min(num(row, "rows"), len(d.Rows)) // a record restored from an older copy holds fewer
}

// since is what the record took, and ended, after the return of row.
func since(d story.Story, row Row) string {
	ended, listed := strs(row["ended"])
	if listed && ended == nil {
		ended = []string{}
	}
	return strings.Join(d.Since(mark(row, d), ended), "\n")
}

// reading is the live rows a checking step wrote from place n on: a row revised or ended says nothing any more.
func reading(d story.Story, step string, n int) (live []story.Item) {
	for _, row := range d.Rows[n:] {
		if now, _ := d.Current(row.ID); row.Step == step && row.Ended == "" && now.ID == row.ID {
			live = append(live, row)
		}
	}
	return live
}

// closes: the row says that its reading came to its end.
func closes(row story.Item) bool { return row.Text("closes") != "" }

// withReturn adds what the check's return owes the brief of st: to the mending step the findings, until its gate (the fresh
// subagent of a gate's return would else never hear the checker's words); to the checker the mend it reads; to the report
// what the record itself counts.
func (r *runner) withReturn(rs []Row, st rows.FreeStage, text string) (string, error) {
	if st.Flow == "" { // a free request has no record
		return text, nil
	}
	d, err := story.Load(r.s, r.rec.ID)
	if err != nil {
		return "", fmt.Errorf("free: %w", err)
	}
	var kind string
	var slots map[string]string
	switch c := lastKind(rs, "check_return"); {
	case returnOpen(rs):
		kind = "part_check_return"
		slots, err = r.returnSlots(rs, rs[c])
	case mended(rs) && rs[c]["from"] == st.ID:
		kind = "part_check_again"
		ids, _ := strs(rs[c]["findings"])
		slots = map[string]string{"findings": r.sentLines(d, ids), "rows": since(d, rs[c]), "task": r.rec.Rel, "task_id": r.rec.ID}
	case st.ID == r.table[len(r.table)-1].ID:
		kind = "part_report_counts"
		slots, err = r.countSlots(st, rs, d)
	default:
		return text, nil
	}
	if err != nil {
		return "", err
	}
	part, err := r.render(kind, "", slots)
	return strings.TrimRight(text, "\n") + "\n\n" + part, err
}

// returnSlots are the slots of the mending step's part; `reader` says whether anyone reads this mend.
func (r *runner) returnSlots(rs []Row, row Row) (map[string]string, error) {
	readers, err := linesRow(r.items, "part_check_return", 2)
	if err != nil {
		return nil, err
	}
	from, err := r.at(str(row["from"]))
	if err != nil {
		return nil, err
	}
	reader := readers.Lines[1]
	if returnLeft(rs, r.table[from]) && row["rows"] != nil {
		reader = readers.Lines[0]
	}
	ids, _ := strs(row["findings"])
	said, _ := strs(row["problems"])
	var lines []string
	for n := range min(len(ids), len(said)) {
		lines = append(lines, "- "+ids[n]+": "+knowledge.OneLine(r.s, said[n]))
	}
	return map[string]string{"findings": strings.Join(lines, "\n"), "reader": reader, "task": r.rec.Rel, "task_id": r.rec.ID}, nil
}

// countSlots are what the report is given by code: what nobody read, the rows of the last mend when some of it is that, and
// how many requirements came after the person's list.
func (r *runner) countSlots(st rows.FreeStage, rs []Row, d story.Story) (map[string]string, error) {
	added, err := r.addedLine(st, rs, d)
	if err != nil {
		return nil, err
	}
	out := map[string]string{"unread": "", "rows": "", "added": added}
	c := lastKind(rs, "check_return")
	if c < 0 {
		return out, nil
	}
	ids := unread(d, rs)
	out["unread"] = r.sentLines(d, ids)
	last, _ := strs(rs[c]["findings"])
	if slices.ContainsFunc(last, func(id string) bool { return slices.Contains(ids, id) }) {
		out["rows"] = since(d, rs[c])
	}
	return out, nil
}

// addedLine counts the live requirements that the first list the person agreed to, or was shown once corrected, did not
// hold, a reworded one followed to where it stands (the owner's word, 29.12.2026: the number comes from code).
func (r *runner) addedLine(st rows.FreeStage, rs []Row, d story.Story) (string, error) {
	row, err := linesRow(r.items, "part_report_counts", 2)
	if err != nil {
		return "", err
	}
	qs, err := questionsOf(r.s, r.rec, rs)
	if err != nil {
		return "", err
	}
	_, agreed := looks(qs, st.ID)
	if len(agreed) == 0 {
		return row.Lines[1], nil
	}
	seen := map[string]bool{}
	for _, id := range agreed[0].Shown {
		now, _ := d.Current(id)
		seen[now.ID] = true
	}
	total, added := 0, []string{}
	for _, req := range d.Live("requirements") {
		if req.None != "" {
			continue
		}
		total++
		if !seen[req.ID] {
			added = append(added, req.ID)
		}
	}
	return rows.RenderBrief(row.Lines[0], map[string]string{"n": strconv.Itoa(len(added)), "total": strconv.Itoa(total),
		"ids": cmp.Or(strings.Join(added, ", "), "none"), "question": strconv.Itoa(agreed[0].N), "stage": stageLabel(r.table, agreed[0].Stage)})
}

// sentLines is a line a finding sent back: its words, then each answer to it.
func (r *runner) sentLines(d story.Story, ids []string) string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		var sent string
		if i := slices.IndexFunc(d.Rows, func(row story.Item) bool { return row.ID == id }); i >= 0 {
			sent = d.Rows[i].Text("send_back")
		}
		now, _ := d.Current(id)
		var answers string
		for _, row := range d.Live("findings") {
			if (askIn{d: d}).named([]story.Item{row}, "answers")[now.ID] {
				answers += "; answered in " + row.ID + ": " + knowledge.OneLine(r.s, row.Text("text"))
			}
		}
		out = append(out, "- "+id+": "+knowledge.OneLine(r.s, sent)+cmp.Or(answers, "; no answer is recorded"))
	}
	return strings.Join(out, "\n")
}

// unread is the findings sent back that no live row of a closed reading speaks of since their return: a reading that was
// cut leaves them all unread.
func unread(d story.Story, rs []Row) (out []string) {
	for _, row := range kindRows(rs, "check_return") {
		said := reading(d, str(row["from"]), mark(row, d))
		if !slices.ContainsFunc(said, closes) {
			said = nil
		}
		read := (askIn{d: d}).named(said, "about")
		ids, _ := strs(row["findings"])
		for _, id := range ids {
			if now, ok := d.Current(id); !ok || !read[now.ID] {
				out = append(out, id)
			}
		}
	}
	return out
}
