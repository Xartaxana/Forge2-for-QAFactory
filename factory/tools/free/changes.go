// card: L-343JGZ (node N3)

package free

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"factory/tools/changes"
	"factory/tools/local"
	"factory/tools/opened"
	"factory/tools/paths"
	"factory/tools/rows"
)

// baselineFile is the request's baseline, written by takeBaseline alone.
const baselineFile = "baseline.json"

// Lines of the changes_question row by name: the two option texts of a list, the two of "cannot list", then the words code slots in.
const (
	lineKeep = iota
	lineUndo
	lineCannotKeep
	lineCannotUndo
	lineMore
	lineCannot
	lineNoGit
	lineNoBase
	lineStop
	lineCount
)

// changesRow is the changes_question row, with its nine lines present.
func changesRow(items []rows.Assignment) (rows.Assignment, error) {
	row, ok := rows.FindAssignment(items, "changes_question", "")
	if !ok || len(row.Lines) < lineCount {
		return row, errors.New("assignments.yaml (C3-2): the changes_question row needs its nine lines (keep, undo, cannot keep, cannot undo, more, cannot, no git, no baseline, stop)")
	}
	return row, nil
}

// withSlots is a row line with its slots (name, value, ...) filled.
func withSlots(line string, kv ...string) string {
	for i := 0; i+1 < len(kv); i += 2 {
		line = strings.ReplaceAll(line, "%("+kv[i]+")s", kv[i+1])
	}
	return line
}

// takeBaseline writes the baseline (the one writer of baseline.json) when the request starts. One over the record bound is no
// baseline: every reader of the record takes at most maxRecord, so the reason stands in its place (F4 of the plan review).
func takeBaseline(s local.Store, rec Record) (changes.Base, error) {
	b := changes.Take(s.Project)
	doc, err := json.Marshal(b)
	if err == nil && len(doc)+1 > maxRecord {
		b = changes.Base{None: fmt.Sprintf("your repository had %d changed files when the request began; the factory cannot tell its changes from yours", len(b.Dirty))}
		doc, err = json.Marshal(b)
	}
	if err != nil {
		return b, err
	}
	return b, s.Create(rec.name+"/"+baselineFile, append(doc, '\n'))
}

// sayNoGit is start's one line when no baseline could be taken (no git, too many files): said once, the gates keep it as a debt row.
func sayNoGit(out io.Writer, items []rows.Assignment, b changes.Base) error {
	if b.None == "" {
		return nil
	}
	row, err := changesRow(items)
	if err == nil {
		_, err = fmt.Fprintln(out, withSlots(row.Lines[lineNoGit], "why", b.None))
	}
	return err
}

// kept is a changes question her closed answer `keep` settled, or a carry (nobody was asked, a debt row says so).
func (q Q) kept() bool {
	return q.Changes != nil && (q.Carried != "" || len(q.Replies) > 0 && q.Replies[0] == "option: keep")
}

// exitChanges is what the exit check shows now: the files changed since the baseline that no place she opened on this branch, no
// work root and no keep of hers covers. debt says why nothing could be checked (no baseline, no git); cannot why git could not say.
// Unsure is shown, never passed: an unreadable opened store opens nothing, a file with no hash is shown.
func exitChanges(s local.Store, rec Record, rs []Row, row rows.Assignment, stage string) (left []changes.Change, debt, cannot string, err error) {
	var b changes.Base
	text, found, rerr := rec.read(s, baselineFile)
	if rerr != nil || !found || local.DecodeJSON([]byte(text), &b) != nil || !b.Valid() {
		return nil, row.Lines[lineNoBase], "", nil
	} else if b.None != "" {
		return nil, withSlots(row.Lines[lineNoGit], "why", b.None), "", nil
	}
	got, gerr := changes.Since(s.Project, b)
	qs, err := questionsOf(s, rec, rs)
	if err != nil {
		return nil, "", "", err
	}
	if gerr != nil { // a keep of this stage's "cannot list" question goes on: it is her word that this exit is not checked
		if slices.ContainsFunc(qs, func(q Q) bool { return q.Stage == stage && q.kept() && len(q.Changes) == 0 }) {
			return nil, "", "", nil
		}
		return nil, "", gerr.Error(), nil
	}
	work, err := paths.WorkRel(s.Project, s.Work, "")
	if err != nil {
		return nil, "", "", err
	}
	globs := []string{work + "/**"}
	if list, _, oerr := opened.Read(s); oerr == nil {
		for _, o := range opened.Standing(list) {
			if branch := opened.Branch(s.Project); branch != opened.Unknown && o.Branch == branch {
				globs = append(globs, o.Glob)
			}
		}
	}
	keep := map[[2]string]bool{}
	for _, q := range qs {
		for p, h := range q.Changes {
			keep[[2]string{p, h}] = keep[[2]string{p, h}] || q.kept()
		}
	}
	for _, c := range got {
		if !keep[[2]string{c.Path, c.Hash}] && !slices.ContainsFunc(globs, func(g string) bool { return opened.Match(g, c.Rel) }) {
			left = append(left, c)
		}
	}
	return left, "", "", nil
}

// changeName is a change as she is shown it: below the project, else under the repository's root; a path with a control
// character or invalid UTF-8 is Go-quoted.
func changeName(c changes.Change) string {
	p := cmp.Or(c.Rel, "(repository root)/"+c.Path)
	if q := strconv.Quote(p); q != `"`+p+`"` {
		return q
	}
	return p
}

// changesShown is the question's words: the first 20 changes, one per line, and how many more wait; or the cannot line.
func changesShown(row rows.Assignment, left []changes.Change, cannot string) (body, more string, first []changes.Change) {
	if cannot != "" {
		return withSlots(row.Lines[lineCannot], "why", cannot), "", nil
	}
	first = left[:min(len(left), opened.First)]
	names := make([]string, len(first))
	for i, c := range first {
		names[i] = changeName(c)
	}
	if n := len(left) - len(first); n > 0 {
		more = withSlots(row.Lines[lineMore], "n", strconv.Itoa(n))
	}
	return strings.Join(names, "\n"), more, first
}

// changes is the stage's exit check (N3), called after the gate's return and before its row: nothing left goes on; else ONE question
// with her options keep and undo (an empty `changes` when git could not say), then the same park or carry as any question. Nobody
// asked (carried): one debt row names the paths. No git or no baseline is one debt row, said once.
func (r *runner) changes(st rows.FreeStage, k int) error {
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return err
	}
	row, err := changesRow(r.items)
	if err != nil {
		return err
	}
	left, debt, cannot, err := exitChanges(r.s, r.rec, rs, row, st.ID)
	body, more, first := changesShown(row, left, cannot)
	switch {
	case err != nil:
		return err
	case debt != "":
		if slices.ContainsFunc(kindRows(rs, "debt"), func(d Row) bool { return d["problem"] == debt }) {
			return nil
		}
		return r.debt(st, k, debt)
	case body == "":
		return nil
	}
	m, opt, kept := &maker{items: r.items}, 2*btoi(cannot != ""), map[string]string{}
	for _, c := range first {
		kept[c.Path] = c.Hash
	}
	text := r.s.RedactText(m.part("changes_question", "", map[string]string{"paths": body, "more": more, "keep": row.Lines[opt+lineKeep], "undo": row.Lines[opt+lineUndo], "task_id": r.rec.ID}))
	if m.err != nil {
		return m.err
	}
	if _, err = writeQuestion(r.s, r.rec, Row{"stage": st.ID}, st.Label, text, map[string]any{"options": []string{"keep", "undo"}, "changes": kept}); err != nil {
		return err
	}
	if err = r.asked(st, k); err != nil { // live: parks (a stop) and never gets here
		return err
	}
	why := strings.ReplaceAll(body+more, "\n", ", ")
	if cannot == "" {
		why = row.Lines[lineStop] + " " + why
	}
	return r.debt(st, k, why)
}

// debt is one debt row of the stage (the end view prints it as a line).
func (r *runner) debt(st rows.FreeStage, k int, problem string) error {
	return appendRow(r.s, r.rec, Row{"kind": "debt", "stage": st.ID, "group": k, "problem": problem, "line": st.Label + ": " + problem}, r.claim)
}

// changesNote is what a stop and a dead end print after the request's own lines (F13): the stop line and the changes still shown, no
// question (nothing is asked of a request that cannot go on). No baseline and no git print nothing: start and the gates said it.
func changesNote(s local.Store, rec Record, rs []Row, items []rows.Assignment, word string, p *printer) error {
	if word != "stopped" && word != "dead_end" {
		return nil
	}
	row, err := changesRow(items)
	if err != nil {
		return err
	}
	left, _, cannot, err := exitChanges(s, rec, rs, row, "")
	if body, more, _ := changesShown(row, left, cannot); err == nil && body != "" {
		if cannot == "" {
			p.printf("%s\n", row.Lines[lineStop])
		}
		p.printf("%s%s\n", body, more)
	}
	return err
}
