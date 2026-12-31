// card: L-343JGZ (node N3)

package free

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strconv"
	"strings"

	"factory/tools/changes"
	"factory/tools/journal"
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
	lineMade
	lineDeleted
	lineDenied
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
	return q.Changes != nil && (q.Carried != "" || slices.Contains(q.Replies, "option: keep"))
}

// readBaseline is the one reader of baseline.json; false for a file that is absent, unreadable or no baseline.
func readBaseline(s local.Store, rec Record) (b changes.Base, ok bool) {
	text, found, err := rec.read(s, baselineFile)
	return b, err == nil && found && local.DecodeJSON([]byte(text), &b) == nil && b.Valid()
}

// madeHere: a change in a place the plan names for the request's own results (D-126CWD). A deletion, a file with no hash and
// a name that begins with a wildcard are never one, so they are asked about.
func madeHere(pl Plan, c changes.Change) bool {
	return c.Stands() && slices.ContainsFunc(pl.Outputs, func(o string) bool {
		o = path.Clean(o)
		head, _, _ := strings.Cut(o, "/")
		if opened.Refuse(o) != nil || strings.ContainsAny(head, "*?") {
			return false
		}
		return opened.Match(o, c.Rel) || !strings.ContainsAny(path.Base(o), "*?") && opened.Match(o+"/**", c.Rel)
	})
}

// settled: her keep or a carry settles a path once; a deletion or a file with no hash only when it is what she was shown.
func settled(qs []Q, c changes.Change) bool {
	return slices.ContainsFunc(qs, func(q Q) bool {
		h, listed := q.Changes[c.Path]
		return listed && q.kept() && (c.Stands() || h == c.Hash)
	})
}

// exitChanges is what the exit check shows now, the files changed since the baseline: `made`, those in a place the plan names for
// the request's own results and she did not deny, and `left`, those no place she opened on this branch, no work root and no keep
// of hers covers. debt says why nothing could be checked (no baseline, no git); cannot why they cannot be listed. Unsure is shown,
// never passed: an opened store that cannot be read whole opens nothing and passes no result, a file with no hash is shown.
func exitChanges(s local.Store, rec Record, rs []Row, row rows.Assignment, stage string) (left, made []changes.Change, debt, cannot string, err error) {
	b, ok := readBaseline(s, rec)
	if !ok {
		return nil, nil, row.Lines[lineNoBase], "", nil
	} else if b.None != "" {
		debt, err = rows.RenderBrief(row.Lines[lineNoGit], map[string]string{"why": b.None})
		return nil, nil, debt, "", err
	}
	qs, err := questionsOf(s, rec, rs)
	if journal.StateClosed(lastState(rs)) { // nobody can mend the questions of an ended request: every change is shown, as if none was kept
		err = nil
	}
	work, perr := paths.WorkRel(s.Project, s.Work, "")
	pl, _ := planOf(s, rec, rs) // no plan or record, or one that does not read, names no place: all is asked
	if err = errors.Join(err, perr); err != nil {
		return nil, nil, "", "", err
	}
	got, unlisted := changes.Since(s.Project, b)
	left, made = sortChanges(s, got, work, pl, qs)
	if unlisted = cmp.Or(unlisted, tooMany(left)); unlisted == nil {
		return left, made, "", "", nil
	}
	// a keep of this stage's "cannot list" question goes on: it is her word that this exit is not checked
	if slices.ContainsFunc(qs, func(q Q) bool { return q.Stage == stage && q.kept() && len(q.Changes) == 0 }) {
		return nil, made, "", "", nil
	}
	return nil, made, "", unlisted.Error(), nil
}

// sortChanges is exitChanges' two lists out of the files changed. An allow whose refusal may stand in a line that does not read
// passes nothing either (A39).
func sortChanges(s local.Store, got []changes.Change, work string, pl Plan, qs []Q) (left, made []changes.Change) {
	list, skipped, unread := opened.Read(s)
	places := opened.Standing(list, opened.Branch(s.Project))
	for _, c := range got {
		switch {
		case opened.Match(work+"/**", c.Rel): // the factory's own folder
		case unread == nil && skipped == 0 && madeHere(pl, c) && !opened.Denied(places, c.Rel):
			made = append(made, c)
		case !settled(qs, c) && (skipped > 0 || !opened.Allowed(places, c.Rel)):
			left = append(left, c)
		}
	}
	return left, made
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
	askLineAllowed
	askLineDenied
)

// testPlaces is her standing answers in their order, one text each, as a brief and `free status` name them (W-711IMT).
func testPlaces(items []rows.Assignment, places []opened.Row) ([]string, error) {
	ask, err := linesRow(items, "part_ask", askLineDenied+1)
	ban, berr := banRow(items)
	if err = errors.Join(err, berr); err != nil {
		return nil, err
	}
	var said []string
	for _, o := range places {
		line := askLineDenied
		if o.Option == "allow" {
			line = askLineAllowed
		}
		said = append(said, quoted(o.Glob)+" "+branchWords(ban, o.Branch)+ask.Lines[line])
	}
	if len(said) == 0 {
		said = []string{ask.Lines[askLineNone]}
	}
	return said, nil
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
func changesShown(row rows.Assignment, places []opened.Row, left []changes.Change, cannot string, rest int) (body, more string, err error) {
	if cannot != "" {
		body, err = rows.RenderBrief(row.Lines[lineCannot], map[string]string{"why": cannot})
		return body, "", err
	}
	var names []string
	for _, c := range left[:min(len(left), opened.First)] {
		name := changeName(c)
		if c.Hash == changes.Absent {
			name += row.Lines[lineDeleted]
		}
		if opened.Denied(places, c.Rel) {
			name += row.Lines[lineDenied]
		}
		names = append(names, name)
	}
	if n := len(left) - len(names); n > 0 {
		more, err = rows.RenderBrief(row.Lines[rest], map[string]string{"n": strconv.Itoa(n)})
	}
	return strings.Join(names, "\n"), more, err
}

// changes is the request's exit check (N3), run at the route's last exit alone, after the gate's return and before its row (D-126CWD):
// nothing left goes on; else ONE question over every file left with her options keep and undo (an empty `changes` when they cannot be listed), then the same park or carry
// as any question. No git or no baseline is one debt row, said once.
func (r *runner) changes(st rows.FreeStage, k int) error {
	if !r.lastOnRoute(st) { // once, at the request's last exit, before its answer goes out (D-126CWD)
		return nil
	}
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return err
	}
	row, err := linesRow(r.items, "changes_question", lineCount)
	if err != nil {
		return err
	}
	left, _, debt, cannot, err := exitChanges(r.s, r.rec, rs, row, st.ID)
	if err != nil {
		return err
	}
	body, more, err := changesShown(row, standing(r.s), left, cannot, lineMore)
	switch {
	case err != nil:
		return err
	case debt != "" && !debtSaid(rs, debt):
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
	return r.asked(st, k, false)
}

// debtSaid: a debt row holds this problem already, so it is not said again.
func debtSaid(rs []Row, problem string) bool {
	return slices.ContainsFunc(kindRows(rs, "debt"), func(d Row) bool { return d["problem"] == problem })
}

// debt is one debt row of the stage: `line`, which the end view prints to the person, is the problem without the stage's way out.
func (r *runner) debt(st rows.FreeStage, k int, problem string) error {
	return appendRow(r.s, r.rec, Row{"kind": "debt", "stage": st.ID, "group": k, "problem": problem, "line": debtLine(st, problem)})
}

// debtLine is what a person reads of a stage's debt.
func debtLine(st rows.FreeStage, problem string) string {
	what := problem
	if i := strings.LastIndex(problem, wayOut); i >= 0 { // the last one: a file's name may hold the same words
		what = problem[:i]
	}
	return st.Label + ": " + what
}

// changesNote is what the end view prints after the request's own lines (F13): the results in the places the plan names, then at
// a stop and a dead end why nothing could be checked, if no exit has said it, or the stop line and the changes still shown, no
// question (nothing is asked of a request that cannot go on).
func changesNote(s local.Store, rec Record, rs []Row, items []rows.Assignment, word string, p *printer) error {
	row, err := linesRow(items, "changes_question", lineCount)
	if err != nil {
		return err
	}
	left, made, debt, cannot, err := exitChanges(s, rec, rs, row, "")
	if err != nil {
		return err
	}
	body, more, err := changesShown(row, standing(s), made, "", lineStopMore)
	if err == nil && body != "" {
		p.printf("%s\n%s%s\n", row.Lines[lineMade], body, more)
	}
	if err != nil || word == "done" {
		return err
	}
	if debt != "" && !debtSaid(rs, debt) {
		p.printf("%s\n", debt) // no exit has said it yet
	}
	body, more, err = changesShown(row, standing(s), left, cannot, lineStopMore)
	if err == nil && body != "" {
		p.printf("%s\n%s%s\n", row.Lines[lineStop], body, more)
	}
	return err
}
