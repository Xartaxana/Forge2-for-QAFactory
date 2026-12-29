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
		k := len(st.Checkers)
		text, err := r.brief(st, k)
		if err != nil {
			return err
		}
		return r.hand(st, k, r.lastPage(st, k), text, false)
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
	row := Row{"kind": "check_return", "stage": st.Back, "from": st.ID, "findings": ids, "rows": len(d.Rows)}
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
	st := r.table[back]
	text, err := r.brief(st, 0)
	if err != nil {
		return err
	}
	return r.hand(st, 0, r.lastPage(st, 0), text, false)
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

// withReturn adds what the check's return owes the brief of st: to the mending step the findings, until its gate (the fresh
// subagent of a gate's return would else never hear the checker's words); to the checker the mend it reads; to the report
// what the record itself counts.
func (r *runner) withReturn(rs []Row, st rows.FreeStage, text string) (string, error) {
	if st.Flow == "" { // a free request has no record
		return text, nil
	}
	var kind string
	var slots map[string]string
	var err error
	switch c := lastKind(rs, "check_return"); {
	case returnOpen(rs):
		kind = "part_check_return"
		slots, err = r.returnSlots(rs, rs[c])
	case mended(rs) && rs[c]["from"] == st.ID:
		kind = "part_check_again"
		slots, err = r.againSlots(rs[c])
	case st.ID == r.table[len(r.table)-1].ID:
		kind = "part_report_counts"
		slots, err = r.countSlots(st, rs)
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

// againSlots are the slots of the second reading: what was sent back with its answers, and the rows written since.
func (r *runner) againSlots(row Row) (map[string]string, error) {
	d, err := story.Load(r.s, r.rec.ID)
	if err != nil {
		return nil, fmt.Errorf("free: %w", err)
	}
	ids, _ := strs(row["findings"])
	return map[string]string{"findings": r.sentLines(d, ids), "rows": strings.Join(d.Since(mark(row, d)), "\n"), "task": r.rec.Rel, "task_id": r.rec.ID}, nil
}

// countSlots are what the report is given by code: what nobody read, the rows of the last mend when some of it is that, and
// how many requirements came after the person's list.
func (r *runner) countSlots(st rows.FreeStage, rs []Row) (map[string]string, error) {
	out := map[string]string{"unread": "", "rows": ""}
	d, err := story.Load(r.s, r.rec.ID)
	if err != nil {
		return nil, fmt.Errorf("free: %w", err)
	}
	if out["added"], err = r.addedLine(st, rs, d); err != nil {
		return nil, err
	}
	c := lastKind(rs, "check_return")
	if c < 0 {
		return out, nil
	}
	ids := unread(d, rs)
	out["unread"] = r.sentLines(d, ids)
	last, _ := strs(rs[c]["findings"])
	if slices.ContainsFunc(last, func(id string) bool { return slices.Contains(ids, id) }) {
		out["rows"] = strings.Join(d.Since(mark(rs[c], d)), "\n")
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
		line, answered := "- "+id+": "+knowledge.OneLine(r.s, sent), "; no answer is recorded"
		var answers string
		for _, row := range d.Live("findings") {
			if (askIn{d: d}).named([]story.Item{row}, "answers")[now.ID] {
				answers, answered = answers+"; answered in "+row.ID+": "+knowledge.OneLine(r.s, row.Text("text")), ""
			}
		}
		out = append(out, line+answers+answered)
	}
	return strings.Join(out, "\n")
}

// unread is the findings sent back that no row of the checker speaks of since their return.
func unread(d story.Story, rs []Row) (out []string) {
	for _, row := range kindRows(rs, "check_return") {
		since := slices.DeleteFunc(slices.Clone(d.Rows[mark(row, d):]), func(said story.Item) bool { return said.Step != str(row["from"]) })
		read := (askIn{d: d}).named(since, "about")
		ids, _ := strs(row["findings"])
		for _, id := range ids {
			if now, ok := d.Current(id); !ok || !read[now.ID] {
				out = append(out, id)
			}
		}
	}
	return out
}
