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
	lineStopMore
	lineCannot
	lineNoGit
	lineNoBase
	lineStop
	lineCount
)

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
	row, err := linesRow(items, "changes_question", lineCount)
	if err != nil {
		return err
	}
	line, err := rows.RenderBrief(row.Lines[lineNoGit], map[string]string{"why": b.None})
	if err == nil {
		_, err = fmt.Fprintln(out, line)
	}
	return err
}

// kept is a changes question her closed answer `keep` settled, or a carry (nobody was asked, the end print says so).
func (q Q) kept() bool {
	return q.Changes != nil && (q.Carried != "" || len(q.Replies) > 0 && q.Replies[0] == "option: keep")
}

// readBaseline is the one reader of baseline.json; false for a file that is absent, unreadable or no baseline.
func readBaseline(s local.Store, rec Record) (b changes.Base, ok bool) {
	text, found, err := rec.read(s, baselineFile)
	return b, err == nil && found && local.DecodeJSON([]byte(text), &b) == nil && b.Valid()
}

// exitChanges is what the exit check shows now: the files changed since the baseline that no place she opened on this branch, no
// work root and no keep of hers covers. debt says why nothing could be checked (no baseline, no git); cannot why they cannot be
// listed. Unsure is shown, never passed: an unreadable opened store opens nothing, a file with no hash is shown.
func exitChanges(s local.Store, rec Record, rs []Row, row rows.Assignment, stage string) (left []changes.Change, debt, cannot string, err error) {
	b, ok := readBaseline(s, rec)
	if !ok {
		return nil, row.Lines[lineNoBase], "", nil
	} else if b.None != "" {
		debt, err = rows.RenderBrief(row.Lines[lineNoGit], map[string]string{"why": b.None})
		return nil, debt, "", err
	}
	qs, err := questionsOf(s, rec, rs)
	globs, perr := openPlaces(s)
	if err = errors.Join(err, perr); err != nil {
		return nil, "", "", err
	}
	got, unlisted := changes.Since(s.Project, b)
	for _, c := range got {
		// her keep or a carry of this very content; a file with no hash stays kept while it stays unknown (F6)
		answered := func(q Q) bool { h, listed := q.Changes[c.Path]; return listed && h == c.Hash && q.kept() }
		if !slices.ContainsFunc(qs, answered) && !slices.ContainsFunc(globs, func(g string) bool { return opened.Match(g, c.Rel) }) {
			left = append(left, c)
		}
	}
	if unlisted = cmp.Or(unlisted, tooMany(left)); unlisted == nil {
		return left, "", "", nil
	}
	// a keep of this stage's "cannot list" question goes on: it is her word that this exit is not checked
	if slices.ContainsFunc(qs, func(q Q) bool { return q.Stage == stage && q.kept() && len(q.Changes) == 0 }) {
		return nil, "", "", nil
	}
	return nil, "", unlisted.Error(), nil
}

// byPath is the `changes` of a question: every path with its hash.
func byPath(left []changes.Change) map[string]string {
	m := map[string]string{}
	for _, c := range left {
		m[c.Path] = c.Hash
	}
	return m
}

// tooMany refuses a list whose question could not be read back: its paths, the ones shown and the rest of a row pass maxRecord.
func tooMany(left []changes.Change) error {
	doc, err := json.Marshal([]any{byPath(left), left[:min(len(left), opened.First)]})
	if err == nil && len(doc)+rowSlack > maxRecord {
		return fmt.Errorf("%d files changed, too many to list", len(left))
	}
	return err
}

// openPlaces is where a change is not shown: the work root, and every place she opened on the branch read now. An unreadable
// store opens nothing, and no row holds the unknown branch.
func openPlaces(s local.Store) ([]string, error) {
	work, err := paths.WorkRel(s.Project, s.Work, "")
	if err != nil {
		return nil, err
	}
	globs := []string{work + "/**"}
	for _, o := range standing(s) {
		if o.Option == "allow" {
			globs = append(globs, o.Glob)
		}
	}
	return globs, nil
}

// standing is the rows that decide on the branch read now; an unreadable store gives none.
func standing(s local.Store) []opened.Row {
	list, _, err := opened.Read(s)
	if err != nil {
		return nil
	}
	return opened.Standing(list, opened.Branch(s.Project))
}

// Lines of the part_ask row by name: the words of the `places` slot.
const (
	askLineNone = iota
	askLineOpen
	askLineClosed
)

// places is what her answers say on this branch, as a brief names it, so a stage does not ask again (W-711IMT).
func (r *runner) places() (string, error) {
	row, err := linesRow(r.items, "part_ask", askLineClosed+1)
	if err != nil {
		return "", err
	}
	globs := map[string][]string{}
	for _, o := range standing(r.s) {
		globs[o.Option] = append(globs[o.Option], quoted(o.Glob))
	}
	var said []string
	for line, option := range []string{askLineOpen: "allow", askLineClosed: "deny"} {
		if len(globs[option]) > 0 {
			said = append(said, row.Lines[line]+strings.Join(globs[option], ", "))
		}
	}
	return cmp.Or(strings.Join(said, "; "), row.Lines[askLineNone]), nil
}

// changeName is a change as she is shown it: below the project, else under the repository's root; a path with a control
// character or invalid UTF-8 is Go-quoted.
func changeName(c changes.Change) string {
	return quoted(cmp.Or(c.Rel, "(repository root)/"+c.Path))
}

// quoted is a name as it is shown: Go-quoted when it holds what would not read as itself.
func quoted(p string) string {
	if q := strconv.Quote(p); q != `"`+p+`"` {
		return q
	}
	return p
}

// changesShown is the changes in words: the first 20, one per line, and in the line `rest` how many more; or the cannot line.
func changesShown(row rows.Assignment, left []changes.Change, cannot string, rest int) (body, more string, err error) {
	if cannot != "" {
		body, err = rows.RenderBrief(row.Lines[lineCannot], map[string]string{"why": cannot})
		return body, "", err
	}
	var names []string
	for _, c := range left[:min(len(left), opened.First)] {
		names = append(names, changeName(c))
	}
	if n := len(left) - len(names); n > 0 {
		more, err = rows.RenderBrief(row.Lines[rest], map[string]string{"n": strconv.Itoa(n)})
	}
	return strings.Join(names, "\n"), more, err
}

// changes is the stage's exit check (N3), called after the gate's return and before its row: nothing left goes on; else ONE question
// over every file left with her options keep and undo (an empty `changes` when they cannot be listed), then the same park or carry
// as any question. No git or no baseline is one debt row, said once.
func (r *runner) changes(st rows.FreeStage, k int) error {
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return err
	}
	row, err := linesRow(r.items, "changes_question", lineCount)
	if err != nil {
		return err
	}
	left, debt, cannot, err := exitChanges(r.s, r.rec, rs, row, st.ID)
	if err != nil {
		return err
	}
	body, more, err := changesShown(row, left, cannot, lineMore)
	switch {
	case err != nil:
		return err
	case debt != "" && !slices.ContainsFunc(kindRows(rs, "debt"), func(d Row) bool { return d["problem"] == debt }):
		return r.debt(st, k, debt)
	case body == "": // nothing is left, or the debt row stands
		return nil
	}
	opt := 2 * btoi(cannot != "")
	text, err := r.render("changes_question", "", map[string]string{"paths": body, "more": more, "keep": row.Lines[opt+lineKeep], "undo": row.Lines[opt+lineUndo], "task_id": r.rec.ID})
	if err != nil {
		return err
	}
	if _, err = writeQuestion(r.s, r.rec, Row{"stage": st.ID}, st.Label, r.s.RedactText(text), map[string]any{"options": []string{"keep", "undo"}, "changes": byPath(left)}); err != nil {
		return err
	}
	return r.asked(st, k)
}

// debt is one debt row of the stage: `line`, which the end view prints to the person, is the problem without the stage's way out.
func (r *runner) debt(st rows.FreeStage, k int, problem string) error {
	what := problem
	if i := strings.LastIndex(problem, wayOut); i >= 0 { // the last one: a file's name may hold the same words
		what = problem[:i]
	}
	return appendRow(r.s, r.rec, Row{"kind": "debt", "stage": st.ID, "group": k, "problem": problem, "line": st.Label + ": " + what})
}

// changesNote is what a stop and a dead end print after the request's own lines (F13): the stop line and the changes still shown, no
// question (nothing is asked of a request that cannot go on). No baseline and no git print nothing: start and the gates said it.
func changesNote(s local.Store, rec Record, rs []Row, items []rows.Assignment, word string, p *printer) error {
	if word != "stopped" && word != "dead_end" {
		return nil
	}
	row, err := linesRow(items, "changes_question", lineCount)
	if err != nil {
		return err
	}
	left, _, cannot, err := exitChanges(s, rec, rs, row, "")
	if err != nil {
		return err
	}
	body, more, err := changesShown(row, left, cannot, lineStopMore)
	if err == nil && body != "" {
		p.printf("%s\n%s%s\n", row.Lines[lineStop], body, more)
	}
	return err
}
