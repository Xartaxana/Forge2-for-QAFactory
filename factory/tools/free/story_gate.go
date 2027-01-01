// card: L-698CWD

// This file is the gate of a story's step: what the record still lacks by the asks of the step's row, and whose step it is.
package free

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"factory/tools/journal"
	"factory/tools/local"
	"factory/tools/paths"
	story "factory/tools/record" // the tests of this package have a `record` of their own
	"factory/tools/rows"
)

// askIn is what one ask reads.
type askIn struct {
	r       *runner
	d       story.Story
	docs    []string // the results a story delivers: the schema's known words
	st      rows.FreeStage
	k       int
	mark    int    // the rows before the last return this step's checkers made: an older closing row closes no new reading
	section string // of `filled:<section>`
}

// storyAskOf is the asks a row may name; each gives its lines, none when the record holds what it asks.
var storyAskOf = map[string]func(askIn) []string{
	"filled": askFilled, "closed": askClosed, "targets": askTargets, "requirements": askRequirements, "added_pages": askAddedPages,
	"delivery": askDelivery, "results": askResults, "links": askLinks, "cases": askCases, "reds": askReds,
	"account": askAccount, "answers": askAnswers, "refs": askRefs, "verdict": askVerdict, "six_results": askSixResults,
}

// storyAsks judges the record by the asks of step st, of a step with checkers those of checker k. An ask with no function, or
// a record that does not load, is an error, never a pass.
func (r *runner) storyAsks(st rows.FreeStage, k int) ([]string, error) {
	asks := st.Asks
	if st.Checkers != nil {
		if k < 1 || k > len(st.Checkers) {
			return nil, local.PackageDefect(fmt.Sprintf("step %s of the stages table has no checker %d, which is in flight", st.ID, k))
		}
		asks = st.Checkers[k-1].Asks
	}
	d, err := story.Load(r.s, r.rec.ID)
	if err != nil {
		return nil, err
	}
	schema, err := rows.ReadSchema(r.s.Package)
	if err != nil {
		return nil, err
	}
	in := askIn{r: r, d: d, docs: schema.Sections["delivery"].Fields["doc"].Known, st: st, k: k}
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return nil, err
	}
	for _, row := range kindRows(rs, "check_return") {
		if row["from"] == st.ID {
			in.mark = mark(row, d)
		}
	}
	var out []string
	for _, ask := range asks {
		name, section, colon := strings.Cut(ask, ":")
		judge := storyAskOf[name]
		if _, known := schema.Sections[section]; judge == nil || colon != (name == "filled") || colon && !known {
			return nil, local.PackageDefect("step " + st.ID + " of the stages table names the ask " + pyq(ask) + ", which this package does not have")
		}
		in.section = section
		out = append(out, judge(in)...)
	}
	return out, nil
}

// line is the one shape of an ask: all that lacks it in one line, then the way out; no line for nothing.
func line(lead string, items []string, rest string) []string {
	if len(items) == 0 {
		return nil
	}
	return []string{lead + strings.Join(items, ", ") + rest}
}

func askFilled(in askIn) []string {
	if slices.ContainsFunc(in.d.Live(in.section), func(row story.Item) bool { return row.Step == in.st.ID && row.Checker == in.k }) {
		return nil
	}
	return []string{"nothing is recorded in " + in.section + "; add rows, or one row with none and why (factory record add)"}
}

// askClosed: a reading that was cut leaves rows too, so one more row says that it came to its end.
func askClosed(in askIn) []string {
	if slices.ContainsFunc(reading(in.d, in.st.ID, in.mark), func(row story.Item) bool { return row.Checker == in.k && closes(row) }) {
		return nil
	}
	return []string{"this reading was not closed: finish it, then add its last findings row, with closes: what you opened, and what you did not"}
}

// storyTargets is the record's targets in the form of the free plan's, so both roads have one checker.
func storyTargets(d story.Story) (out []Target) {
	for _, row := range d.Live("targets") {
		if row.None == "" {
			out = append(out, Target{strings.TrimSpace(row.Text("name")), row.Text("weight")})
		}
	}
	return out
}

func (in askIn) plan() Plan {
	return Plan{Route: in.st.Flow, Targets: storyTargets(in.d), TargetsSet: true}
}

func askTargets(in askIn) (out []string) {
	for _, why := range targetProblems(in.plan(), true) {
		out = append(out, why+"; put it right in the targets rows")
	}
	return out
}

func askAccount(in askIn) (out []string) {
	targets := storyTargets(in.d)
	if len(targets) == 0 && in.k == 0 { // a checker writes no targets: no row of his could put it right, and the two steps before him were asked
		return []string{"no targets are recorded; add the targets rows first"}
	}
	entries, _ := journal.AccountEntries(in.d.Account(in.st.ID, in.k))
	for _, t := range targets {
		if !accounted(entries, t.Name) {
			out = append(out, pyq(t.Name))
		}
	}
	return line("no account of ", out, ": look, or write why not; add a findings row whose about names the target, with looks or not_looked")
}

// named is the rows that by names in field, followed to where they stand now.
func (in askIn) named(by []story.Item, field string) map[string]bool {
	out := map[string]bool{}
	for _, row := range by {
		for _, ref := range row.List(field) {
			if now, ok := in.d.Current(ref); ok {
				out[now.ID] = true
			}
		}
	}
	return out
}

// unnamed is the ids of the rows that owe a mention and have none.
func unnamed(owing []story.Item, named map[string]bool, owes func(story.Item) bool) (out []string) {
	for _, row := range owing {
		if owes(row) && !named[row.ID] {
			out = append(out, row.ID)
		}
	}
	return out
}

func askRequirements(in askIn) []string {
	ids := unnamed(in.d.Live("requirements"), in.named(in.d.Live("checks"), "requirements"), func(row story.Item) bool { return row.None == "" })
	return append(line("", ids, " have no check: add a check, or a checks row with not_checked"), line("", in.d.Outdated(),
		": hold each of these checks against the new words, revise its requirements to name the new id, and make again each result that no longer answers")...)
}

func askCases(in askIn) []string {
	ids := unnamed(in.d.Live("checks"), in.named(in.d.Live("cases"), "checks"), func(row story.Item) bool { return len(row.List("then")) > 0 })
	return line("", ids, " stands in no case: name its file, or why it needs none")
}

func askAnswers(in askIn) []string {
	told := slices.DeleteFunc(in.d.Live("findings"), func(row story.Item) bool { return row.Text("text") == "" })
	ids := unnamed(in.d.SendBacks(), in.named(told, "answers"), func(story.Item) bool { return true })
	return line("", ids, " came back and is not answered: say what was done, or why nothing, in a findings row with answers and text")
}

// expected is the ids of the expected results that lack something.
func (in askIn) expected(lacks func(story.Expectation) bool) (out []string) {
	for _, e := range in.d.Expected() {
		if lacks(e) {
			out = append(out, e.ID)
		}
	}
	return out
}

func askResults(in askIn) []string {
	outcomes := in.d.Outcomes()
	ids := in.expected(func(e story.Expectation) bool { _, ok := outcomes[e.ID]; return !ok })
	stuck := in.expected(func(e story.Expectation) bool {
		rows := outcomes[e.ID]
		return len(rows) > 0 && rows[0].Text("result") == "blocked" && len(in.d.Behind(outcomes, e.ID)) == 0
	})
	return append(line("", ids, " have no result: name them in a results row, or as not run with why"), line("", stuck,
		" is blocked by a result that does not fail: run it again, or say what stops it; correct its results row with factory record revise, for a pass added beside it changes nothing")...)
}

func askLinks(in askIn) []string {
	links := in.d.ByExpected("links")
	ids := in.expected(func(e story.Expectation) bool {
		check, _ := in.d.Current(e.Check)
		mode := check.Text("mode")
		return !story.ByHand(mode) && len(links[e.ID]) == 0
	})
	return line("", ids, " has no link: name its test and assert, or why no test proves it")
}

func askReds(in askIn) []string {
	outcomes, reds := in.d.Outcomes(), in.d.ByExpected("reds")
	ids := in.expected(func(e story.Expectation) bool {
		return story.Failed(outcomes[e.ID]) && len(reds[e.ID]) == 0
	})
	return line("", ids, " failed and no reds row names it: say the cause, and the bug or why it is none")
}

func askRefs(in askIn) []string {
	return line("", in.d.Dangling(story.Writer{Step: in.st.ID, Checker: in.k}), ", which was ended: revise it, or end it too")
}

func askAddedPages(in askIn) []string {
	route := rows.Walk(in.r.table, in.st.Flow)
	route = route[1+slices.IndexFunc(route, func(st rows.FreeStage) bool { return st.ID == in.st.ID }):] // one handed out already gets no page
	var bad []string
	for _, row := range in.d.Live("added_pages") {
		if why := pageFault(route, in.r.index, row); row.None == "" && why != "" {
			bad = append(bad, row.ID+": "+why)
		}
	}
	return line("", bad, "; correct it with factory record revise, or end it with factory record stale")
}

// pageFault is what is wrong with one added page, or "".
func pageFault(route []rows.FreeStage, index []string, row story.Item) string {
	step, page := row.Text("step"), row.Text("page")
	i := slices.IndexFunc(route, func(st rows.FreeStage) bool { return st.ID == step })
	switch {
	case !slices.Contains(index, page):
		return "page " + pyq(page) + " is not in the index"
	case i < 0:
		return pyq(step) + " is no later step of this route"
	}
	checker, _ := row.Fields["checker"].(float64)
	if n := len(route[i].Checkers); int(checker) > n || n > 1 && checker == 0 {
		return fmt.Sprintf("checker is missing or unknown: %s has %d checkers", step, n)
	}
	return ""
}

func askDelivery(in askIn) []string {
	given := map[string]bool{}
	for _, row := range in.d.Live("delivery") {
		given[row.Text("doc")] = true
	}
	missing := slices.DeleteFunc(slices.Clone(in.docs), func(doc string) bool { return given[doc] })
	return line("delivery names no place for ", missing, ": add doc with path, or with why there is none")
}

// saved is save.json and its name; one that does not read holds neither a verdict nor a defect, so it passes no ask.
func (in askIn) saved() (map[string]any, string) {
	root := in.r.s.Project
	doc, _ := readObject(root, in.r.rec.Dir, "save.json")
	return doc, shown(root, filepath.Join(in.r.rec.Dir, "save.json"))
}

func askVerdict(in askIn) []string { return noVerdict(in.saved()) }

func askSixResults(in askIn) []string {
	root := in.r.s.Project
	var gone, lost []string
	for _, row := range in.d.Live("delivery") {
		if path := row.Text("path"); path != "" && !delivered(root, path) {
			gone = append(gone, row.ID+" ("+row.Text("doc")+": "+path+")")
		}
	}
	doc, _ := in.saved()
	for _, bug := range in.d.Live("bugs") {
		if bug.None == "" && !in.listed(list(doc["defects"]), bug) {
			lost = append(lost, bug.ID+" ("+bug.Text("file")+")")
		}
	}
	extra := in.strays(list(doc["defects"]))
	out := append(askDelivery(in), line("", gone, " holds no file here: write it, or revise the row: path null, and in why where it is kept or why there is none")...)
	out = append(out, line("", lost, " is not in defects: add it to `defects` of save.json, or name it in the id of the defect that says it too")...)
	return append(out, line("", extra, " is in defects of save.json and has no row of its own in bugs: add it with factory record add (bugs: title, file, rests_on, severity, proof; and a reds row when an expected result failed for it), or take it out of defects when a row there already says it; where its id names a row of bugs with another file, find the row that tells this defect (factory record load --section bugs) and give the defect that row's id and file")...)
}

// strays is the defects with no row of their own, by count: three defects over two rows of one shared file leave one with
// none; and each whose `id` names rows of bugs, none of them with its file.
func (in askIn) strays(defects []any) (extra []string) {
	root := in.r.s.Project
	have := slices.DeleteFunc(slices.Clone(in.d.Live("bugs")), func(bug story.Item) bool { return bug.None != "" })
	for _, defect := range defects {
		p, _, ok := paths.Place(root, str(obj(defect)["file"]))
		if !ok || str(obj(defect)["file"]) == "" {
			continue // the form of save.json is its own gate's
		}
		ids := in.bugsNamed(str(obj(defect)["id"]))
		here := func(bug story.Item) bool { at, _, _ := paths.Place(root, bug.Text("file")); return paths.Same(p, at) }
		itsOwn := func(bug story.Item) bool { return slices.Contains(ids, bug.ID) && here(bug) }
		if i := slices.IndexFunc(have, here); i >= 0 && (len(ids) == 0 || slices.ContainsFunc(in.d.Live("bugs"), itsOwn)) {
			have = slices.Delete(have, i, i+1)
		} else {
			extra = append(extra, pyq(str(obj(defect)["title"]))+" ("+str(obj(defect)["file"])+")")
		}
	}
	return extra
}

// listed: some defect names the bug in `id`, whatever its file, for an id may name two; or one of the bug's file says it, and
// none of that file names a row of bugs. A tracker's key names none.
func (in askIn) listed(defects []any, bug story.Item) bool {
	root := in.r.s.Project
	at, _, _ := paths.Place(root, bug.Text("file"))
	found, byID := false, false
	for _, defect := range defects {
		ids := in.bugsNamed(str(obj(defect)["id"]))
		if slices.Contains(ids, bug.ID) {
			return true
		}
		if p, _, ok := paths.Place(root, str(obj(defect)["file"])); ok && paths.Same(p, at) {
			found, byID = true, byID || len(ids) > 0
		}
	}
	return found && !byID
}

// bugsNamed is the rows of bugs that a defect's `id` names, where they stand now.
func (in askIn) bugsNamed(id string) (out []string) {
	prefix := in.d.Sections()["bugs"].Prefix + "-"
	for _, word := range strings.FieldsFunc(id, func(c rune) bool { return c != '-' && !unicode.IsLetter(c) && !unicode.IsDigit(c) }) {
		if now, ok := in.d.Current(word); ok && strings.HasPrefix(now.ID, prefix) {
			out = append(out, now.ID)
		}
	}
	return out
}

// delivered: the place is a file, or a folder with a file somewhere in it.
func delivered(root, path string) bool {
	p, _, ok := paths.Place(root, path)
	info, err := os.Stat(p)
	if !ok || err != nil || !info.IsDir() {
		return ok && err == nil && info.Mode().IsRegular()
	}
	found := false
	err = fs.WalkDir(os.DirFS(p), ".", func(_ string, e fs.DirEntry, err error) error {
		if err == nil && e.Type().IsRegular() {
			found = true
			return fs.SkipAll
		}
		return nil // a folder that cannot be read shows no file
	})
	return err == nil && found
}

// StepOf is who writes a story's record now: the step in flight and, at the check, the checker's number.
func StepOf(s local.Store, id string) (story.Writer, error) {
	rec, err := place(s, id)
	if err != nil {
		return story.Writer{}, err
	}
	rs, err := readRows(s, rec)
	if err != nil {
		return story.Writer{}, err
	}
	row, err := askingStage(rs, id)
	if err != nil {
		return story.Writer{}, err
	}
	return story.Writer{Step: str(row["stage"]), Checker: num(row, "group")}, nil
}

// StoryOpen prints what the gate of the step in flight would give back now, so that a performer sees it before he ends.
func StoryOpen(s local.Store, id string, out io.Writer) error {
	w, err := StepOf(s, id)
	if err != nil {
		return err
	}
	rec, err := place(s, id)
	if err != nil {
		return err
	}
	r, err := newRunner(s, rec)
	if err != nil {
		return err
	}
	problems, err := r.openAt(w)
	if err != nil {
		return err
	}
	if len(problems) == 0 {
		problems = []string{"nothing is open; end your step"}
	}
	_, err = io.WriteString(out, strings.Join(problems, "\n")+"\n")
	return err
}

// openAt is what problems, the gate's own reading, says of the step in flight.
func (r *runner) openAt(w story.Writer) (problems []string, err error) {
	i := slices.IndexFunc(r.table, func(st rows.FreeStage) bool { return st.ID == w.Step })
	if i < 0 {
		return nil, local.PackageDefect("the stages table has no step " + w.Step + ", which is in flight")
	}
	form, know, err := r.problems(r.table[i], w.Checker)
	return texts(form, know), err
}
