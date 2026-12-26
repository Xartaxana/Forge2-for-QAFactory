// card: C3-2, A27

package free

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"

	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/rows"
)

// rowLine counts the index's live rows. remains: knowledge exports no reader of the project's live count (Index's ids
// are of every scope, Selected takes ids), so the text is counted; knowledge.go's index folds a row's line breaks (NS, P-NB1) and
// wholeRows quotes a forged row line (W3), so a row text holding "\n- KN-9: x" is not counted twice.
var rowLine = knowledge.RowLine

// maker renders the part_ rows; the first failure is kept and read once.
type maker struct {
	items []rows.Assignment
	err   error
}

func (m *maker) part(kind, stage string, slots map[string]string) string {
	a, ok := rows.FindAssignment(m.items, kind, stage)
	if !ok {
		m.err = errors.Join(m.err, fmt.Errorf("brief: no %s row", kind))
		return ""
	}
	if strings.Contains(a.Text, "%(road_") { // a part both roads share: the free words, unless `shared` asks for a story's
		return m.road(a.Text, false, slots)
	}
	return m.fill(a.Text, slots)
}

// fill renders one line of a row, its error kept with part's.
func (m *maker) fill(text string, slots map[string]string) string {
	out, err := rows.RenderBrief(text, slots)
	m.err = errors.Join(m.err, err)
	return out
}

// The places of part_save_form where a free request and a story differ, by the line of part_save_free and part_save_story
// that holds the words of each.
const (
	saveBug = iota
	saveVerdict
	saveSources
	saveRows
	saveFoundBy
	savePath
	saveLearned
	saveAsked
	saveExisting
	saveOpen
	saveActions
)

// savePlaces is the slot of part_save_form each line fills.
var savePlaces = [...]string{saveBug: "save_bug", saveVerdict: "save_verdict", saveSources: "save_sources", saveRows: "save_rows",
	saveFoundBy: "save_found_by", savePath: "save_path", saveLearned: "save_learned", saveAsked: "save_asked",
	saveExisting: "save_existing", saveOpen: "save_open", saveActions: "save_actions"}

// saveForm is part_save_form, the final form of the result and of save.json, in the words of one road: kind is part_save_free
// or part_save_story.
func (m *maker) saveForm(kind string, rec Record) string {
	form, _ := rows.FindAssignment(m.items, "part_save_form", "")
	return m.placed(form.Text, kind, savePlaces[:], map[string]string{"task": rec.Rel, "task_id": rec.ID, "need": m.part("part_need", "", nil)})
}

// roadPlaces is the places of the other parts both roads share where a free request and a story differ, in the order of the
// lines of part_road_free and part_road_story that hold the words of each.
var roadPlaces = []string{"road_open", "road_evidence", "road_lasting", "road_chosen", "road_record", "road_answers", "road_did",
	"road_words", "road_forgot", "road_left", "road_scope", "road_results"}

// shared is a part both roads hand out, in the words of the road led is: a story's stages, else a free request.
func (m *maker) shared(kind string, led []leadStage, slots map[string]string) string {
	a, ok := rows.FindAssignment(m.items, kind, "")
	if !ok || len(led) == 0 || led[0].Story == nil { // part names a row that is not there
		return m.part(kind, "", slots)
	}
	return m.road(a.Text, true, slots)
}

// placed is the text with the lines of the row kind in its places. They go in before the slots, for a line may name a slot of
// its part. A line the row lacks is a package defect, never an empty place in the brief.
func (m *maker) placed(text, kind string, places []string, slots map[string]string) string {
	words, err := linesRow(m.items, kind, len(places))
	if err != nil {
		m.err = errors.Join(m.err, err)
		return ""
	}
	for i, place := range places {
		text = strings.ReplaceAll(text, "%("+place+")s", words.Lines[i])
	}
	return m.fill(text, slots)
}

// shared is maker's, in the words of the request's own road.
func (r *runner) shared(kind string, slots map[string]string) (string, error) {
	m := &maker{items: r.items}
	out := m.shared(kind, r.led, slots)
	return out, m.err
}

// first is a fragment's bare form: its first line (R1's convention).
func first(text string) string { line, _, _ := strings.Cut(text, "\n"); return line }

// role is a free stage's part, told by its place in the free table (data), never by its id:
// the first row plans, a row with groups_max checks, the last answers, the rest do the work
// (the same reading as NG's routeSets). A stage the table does not hold has no brief.
type role int

const (
	rolePlanner role = iota
	roleExecutor
	roleChecker
	roleFinal
)

func roleOf(table []rows.FreeStage, id string) (role, bool) {
	for i, st := range table {
		switch {
		case st.ID != id:
		case i == 0:
			return rolePlanner, true
		case st.GroupsMax > 0:
			return roleChecker, true
		case i == len(table)-1:
			return roleFinal, true
		default:
			return roleExecutor, true
		}
	}
	return 0, false
}

// fill is one brief in the making: the per-role fillers write into out.
type fill struct {
	*maker
	s         local.Store
	rec       Record
	id        string
	plan      *Plan
	out       map[string]string
	indexed   bool
	stagePage string // the stage row's own page, handed whole (N3)

	held []map[string]any // where final counts the replies its brief holds
}

// slots fills every slot of a stage's brief row (B-16); plan is nil before T1; n is the checker's number (1-based), 0 for a
// stage that is no checker.
func slots(s local.Store, rec Record, stage rows.FreeStage, plan *Plan, n int, held ...map[string]any) (map[string]string, error) {
	items, err := rows.ReadAssignments(s.Package)
	if err != nil {
		return nil, err
	}
	table, err := freeTable(s)
	if err != nil {
		return nil, err
	}
	r, err := briefRole(table, stage.ID, plan, n)
	if err != nil {
		return nil, err
	}
	request, err := rec.request(s)
	if err != nil {
		return nil, err
	}
	f := &fill{maker: &maker{items: items}, s: s, rec: rec, id: stage.ID, plan: plan, stagePage: stage.Page, held: held}
	know, indexed, _, err := f.knowledge(r, stage.Onboarding)
	if err != nil {
		return nil, err
	}
	f.indexed = indexed
	f.out = map[string]string{"request": request, "task": rec.Rel, "knowledge": know, "language": f.part("part_language", "", nil)}
	if err = f.byRole(r, table, n); err != nil {
		return nil, err
	}
	// every slot of the row filled and none left over, or the brief is wrong before an agent sees it.
	row, found := rows.FindAssignment(items, "performer", stage.ID)
	if !found {
		return nil, fmt.Errorf("brief: no performer row for %s", stage.ID)
	}
	if strings.Contains(row.Text, "%(runs)s") { // the rows that run autotests name the slot; only a request with a tab shows runs and the build
		f.out["runs"] = ""
		if plan != nil && plan.TestsProduct {
			f.out["runs"] = f.runsPart(rec.Rel, nil) + "\n\n"
		}
	}
	if strings.Contains(row.Text, "%(need)s") { // the rows that hold the form of a knowledge row take the need's too
		f.out["need"] = f.part("part_need", "", nil)
	}
	if f.err != nil {
		return nil, f.err
	}
	_, err = rows.RenderBrief(row.Text, f.out)
	return f.out, err
}

// briefRole is the stage's role, refused when the table does not hold the stage, a checker has no number, or a stage past
// the planner has no plan; a helper so slots stays under the function bound (t-10393LOQ).
func briefRole(table []rows.FreeStage, id string, plan *Plan, n int) (role, error) {
	r, ok := roleOf(table, id)
	switch {
	case !ok:
		return r, fmt.Errorf("brief: %q is no free stage", id)
	case r == roleChecker && n < 1:
		return r, errors.New("brief: a checker's brief needs its checker's number")
	case plan == nil && r != rolePlanner:
		return r, fmt.Errorf("brief: %s needs the plan", id)
	}
	return r, nil
}

// byRole fills the role's own slots.
func (f *fill) byRole(r role, table []rows.FreeStage, n int) error {
	switch r {
	case rolePlanner:
		return f.planner(table)
	case roleExecutor:
		return f.executor()
	case roleChecker:
		return f.checker(n)
	case roleFinal:
		return f.final()
	}
	return nil
}

// page is a craft page of the record; a missing one refuses (a brief never hands out an empty page).
func (f *fill) page(pg string) (string, error) {
	t, found, err := f.rec.read(f.s, "pages/"+pg+".md")
	if err != nil || !found {
		return "", fmt.Errorf("brief: page %s of %s: %v", pg, f.rec.Rel, cmpErr(err, "is missing"))
	}
	return t, nil
}

func (f *fill) planner(table []rows.FreeStage) error {
	_, _, _, max := routeSets(table)
	f.out["max"], f.out["pages"] = strconv.Itoa(max), strconv.Itoa(rows.MAX_PAGES)
	f.out["test_page"], f.out["view_page"] = table[0].TestPage, table[0].ViewPage
	f.out["rules"], f.out["knowledge_field"] = f.part("part_checkers", f.id, nil), ""
	f.out["targets_rule"] = f.part("part_targets", "", nil)
	if f.indexed {
		f.out["knowledge_field"] = f.part("part_knowledge_field", f.id, nil)
	}
	return nil
}

func (f *fill) executor() error {
	var parts []string // the pages whole, each under its heading
	named := slices.Clone(f.plan.ExecutorPages)
	if f.stagePage != "" && !slices.Contains(named, f.stagePage) {
		named = append(named, f.stagePage)
	}
	for _, pg := range named {
		t, err := f.page(pg)
		if err != nil {
			return err
		}
		parts = append(parts, "### Page "+pg+"\n\n"+t)
	}
	f.out["minutes"] = strconv.Itoa(rows.STAGE_MINUTES)
	f.out["scope"] = f.scope(map[string]string{"task": f.rec.Rel})
	f.out["page"] = f.part("part_exec_pages", f.id, map[string]string{"task": f.rec.Rel, "pages": strings.Join(parts, "\n\n")})
	if len(parts) == 0 {
		f.out["page"] = first(f.out["page"])
	}
	return nil
}

func (f *fill) checker(n int) error {
	if n > len(f.plan.Checks) {
		return fmt.Errorf("brief: checker %d, the plan names %d", n, len(f.plan.Checks))
	}
	group := f.plan.Checks[n-1].Pages
	results := f.results()
	for k := 1; k < n; k++ {
		results += f.part("part_earlier", f.id, map[string]string{"task": f.rec.Rel, "id": strconv.Itoa(k)})
	}
	pg := ""
	if len(group) > 0 {
		t, err := f.page(group[0])
		if err != nil {
			return err
		}
		pg = f.part("feed_first", f.id, map[string]string{"of": strconv.Itoa(len(group)), "pg": group[0], "text": t})
	}
	f.out["id"], f.out["results"], f.out["page"] = strconv.Itoa(n), strings.TrimRight(results, ","), pg
	f.out["scope"] = f.scope(map[string]string{"task": f.rec.Rel, "id": strconv.Itoa(n)})
	return nil
}

// scope is the one home of the whole-scope rule (W-631LOQ, W-632LOQ); "" for a plan with no list. acct fills the stage's
// part_account (a checker's has its number).
func (f *fill) scope(acct map[string]string) string {
	if !f.plan.TargetsSet || len(f.plan.Targets) == 0 {
		return ""
	}
	return f.scopeBlock(f.plan.Targets, f.id, f.rec.Rel, nil, acct)
}

// scopeBlock is the rule with its list, for a free request's stage and a story's alike: led names the road's words.
func (m *maker) scopeBlock(targets []Target, stage, rel string, led []leadStage, acct map[string]string) string {
	var lines []string
	for _, t := range targets {
		lines = append(lines, "- "+t.Name+": "+t.Weight)
	}
	return m.shared("part_scope", led, map[string]string{"targets": strings.Join(lines, "\n"), "task": rel, "account": m.part("part_account", stage, acct)})
}

func (f *fill) final() error {
	var said, checks []string
	for k := range f.plan.Checks {
		checks = append(checks, fmt.Sprintf("`%s/checks/%d.md`", f.rec.Rel, k+1))
		t, found, err := f.rec.read(f.s, saidFile(k+1))
		if err != nil {
			return named(f.rec, saidFile(k+1), err)
		}
		if found { // optional by design: a checker may say nothing
			if fence := knowledge.Outside(f.s, knowledge.DataLabel(fmt.Sprintf("check %d", k+1)), strings.TrimRight(t, "\n")); fence != "" {
				said = append(said, strings.TrimRight(fence, "\n"))
			}
		}
	}
	rs, err := readRows(f.s, f.rec)
	if err != nil {
		return err
	}
	qs, err := questionsOf(f.s, f.rec, rs)
	if err != nil {
		return err
	}
	if len(qs) > 0 { // the questions the stages asked through `ask`, each with their words or why it was not answered
		said = append(said, "### Questions asked through ask\n"+askedText(f.s, qs, rs))
		for _, h := range f.held {
			hold(h, qs...)
		}
	}
	f.out["unmade"] = f.part("part_unmade", f.id, map[string]string{"said": strings.Join(said, "\n\n")})
	if len(said) == 0 {
		f.out["unmade"] = first(f.out["unmade"])
	}
	// save_form holds the request id a row from their answer cites, answer:<id>/<n> (r4 F1: the final writes the rows of the
	// answers the other stages named).
	f.out["minutes"], f.out["checks"], f.out["save_form"] = strconv.Itoa(rows.STAGE_MINUTES), strings.Join(checks, ", "), f.saveForm("part_save_free", f.rec)
	if len(checks) == 0 {
		f.out["checks"] = "none"
	}
	return nil
}

func cmpErr(err error, or string) any {
	if err != nil {
		return err
	}
	return or
}

func freeTable(s local.Store) ([]rows.FreeStage, error) { return packageTable(s, rows.FreeStages) }

// packageTable opens the package for one reader of its data.
func packageTable[T any](s local.Store, read func(*os.Root) ([]T, error)) (table []T, err error) {
	r, err := os.OpenRoot(s.Package)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	return read(r)
}

// results is the mock's results_of: the top folders the executor's work.json
// names its evidence in; none (or an unreadable file) -> part_results_fallback.
func (f *fill) results() string {
	var named []string
	if b, err := f.s.ReadBounded(f.rec.name+"/work.json", maxRecord); err == nil {
		var v any
		if err = json.Unmarshal(b, &v); err == nil { // a file that is not JSON names nothing (the fallback below)
			for _, t := range evidenceTops(v) {
				named = append(named, "`"+t+"`")
			}
		}
	}
	if len(named) == 0 {
		return f.part("part_results_fallback", f.id, nil)
	}
	return strings.Join(named, ", ")
}

// evidenceTops are the sorted top folders ("out/") of the done items' evidence paths.
func evidenceTops(v any) []string {
	tops := map[string]bool{}
	for _, d := range list(obj(v)["done"]) {
		for _, e := range list(obj(d)["evidence"]) {
			if top, _, ok := strings.Cut(strings.ReplaceAll(fmt.Sprint(e), "\\", "/"), "/"); ok && !strings.HasPrefix(top, ".") && top != "" {
				tops[top+"/"] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(tops))
}

// Unavailable is the one line that says the project knowledge cannot be read, with the reason (already redacted) and its
// door in it: the knowledge slot and the line of every store command print it, so one producer holds the words (P-NB2).
func Unavailable(reason string) string { return "project knowledge: unavailable -- " + reason + "\n" }

// knowledge is the knowledge slot: the untrusted line, then what the stage gets of the store (C NB). A store
// that cannot be read is printed "unavailable" with its door and the work goes on, as
// the free entry did (acting is never hindered, F8).
func (f *fill) knowledge(r role, onboarding bool) (text string, indexed bool, shown []string, err error) {
	prefix, err := f.knowledgePrefix()
	if err != nil {
		return "", false, nil, err
	}
	unavailable := func(err error) (string, bool, []string, error) {
		return prefix + Unavailable(f.s.RedactText(err.Error())), false, nil, nil
	}
	if onboarding { // a repeat onboarding sees every row of every scope, so it asks nothing known (F4)
		ctx, err := knowledge.Context(f.s)
		if err != nil {
			return unavailable(err)
		}
		return prefix + ctx, false, nil, nil
	}
	idx, _, err := knowledge.Index(f.s)
	if err != nil {
		return unavailable(err)
	}
	if idx == "" {
		ctx, err := knowledge.Context(f.s)
		if err != nil {
			return unavailable(err)
		}
		return prefix + ctx, false, nil, nil
	}
	copied, noCopy, held := f.copyState()
	head := noCopy + "\n"
	if copied {
		head = f.part("part_knowledge", "", map[string]string{"task": f.rec.Rel})
	}
	index := head + idx
	var ids, scope []string
	if r != rolePlanner {
		ids, scope = f.plan.Knowledge, f.plan.Scope
	}
	body, shown, _, err := knowledge.Selected(f.s, ids, scope)
	if err != nil {
		return unavailable(err)
	}
	if r == rolePlanner {
		return prefix + body + index, true, shown, nil
	}
	if len(shown) == 0 {
		body = strings.TrimSpace(f.part("part_knowledge_none", "", nil) + "\n" + body) // body may hold a "not handed" line
	}
	switch {
	case copied:
		body += f.part("part_pointer", "", map[string]string{"task": f.rec.Rel, "rows": strconv.Itoa(cmp.Or(len(rowLine.FindAllString(held, -1)), len(rowLine.FindAllString(idx, -1))))})
	case r != roleFinal: // the final's index below already says it
		body += "\n\n" + noCopy
	}
	if r == roleFinal {
		body += "\n\n" + index
	}
	return prefix + body, true, shown, nil
}

// knowledgePrefix is the slot's first line, the untrusted line; a
// helper so knowledge stays under the function bound (N3 review F2).
func (f *fill) knowledgePrefix() (string, error) {
	row, err := freeRow(f.items)
	if err != nil {
		return "", err
	}
	return row.Lines[rows.FreeLineUntrusted] + "\n", nil
}

// copyState says whether the record holds a copy of the store's rows the agent can open, and
// the no-copy head that stands for the pointer rows when it does not; a helper so knowledge
// stays under the function bound (F17).
func (f *fill) copyState() (copied bool, noCopy, held string) {
	// Open copies the rows only from a readable, non-empty store; a store repaired or filled since then
	// is read live here, and a pointer to the absent copy would send the agent to a missing file (F11).
	// part_knowledge_nocopy stands for the pointer rows when the record holds no copy (F11, F13).
	held, copied, err := f.rec.read(f.s, "knowledge.md")
	noCopy = f.part("part_knowledge_nocopy", "", nil)
	if err != nil {
		words, big := fault(err) // the one classifier gates.go's readRecord uses
		// a copy over the bound is still one the agent opens itself; F14: the store reads, the copy does not -> no copy, the file named
		if copied = big; !big {
			noCopy += "\n`" + f.rec.Rel + "/knowledge.md` " + f.s.RedactText(words)
		}
	}
	return copied, noCopy, held
}

// road is a text with the places both roads share filled in the words of one.
func (m *maker) road(text string, story bool, slots map[string]string) string {
	kind := "part_road_free"
	if story {
		kind = "part_road_story"
	}
	return m.placed(text, kind, roadPlaces, slots)
}

// runsPart is what a stage that meets the product is told of its launches and of the build, on both roads.
func (m *maker) runsPart(rel string, led []leadStage) string {
	return m.part("part_runs", "", map[string]string{"task": rel}) + "\n\n" + m.shared("part_build", led, nil)
}
