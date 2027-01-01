// card: C3-2, A27

// Package free runs the free request's stages; this file is the four exit
// gates (T1-T4): the form of the record files, every check blocking.
package free

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
	"factory/tools/paths"
	"factory/tools/rows"
)

// maxRecord is the bound of every record file read (collect.readInput's 1 MiB).
const maxRecord = journal.MaxRecord

// Gate checks one stage's record files: project root, record dir, the checker
// number n (T3 only: 0 = every checker the plan names, k = checks/k.md, below 0
// or above the count a problem; T1, T2 and T4 ignore it), the craft index's page ids, the free-stages table. It
// returns the problems, never a verdict on meaning (RULES gate boundary). One
// road to T3: `next` gates group by group through Gates[row.Exit] with n.
type Gate func(root, record string, n int, index []string, table []rows.FreeStage) []string

// Gates is keyed by the exit predicate (E10), never by a stage id.
var Gates = map[string]Gate{
	pagescheck.PlanForm: gatePlan, pagescheck.WorkForm: gateWork,
	pagescheck.CheckForm: gateCheck, pagescheck.SaveForm: gateSave, pagescheck.OnboardForm: gateOnboard,
}

// ownFile is the record file each stage writes, by the exit predicate as Gates is; %d is the checker's number. A step that
// left none was cut or forgot it, and is handed again once before any gate judges it (W-732IMT).
var ownFile = map[string]string{
	pagescheck.PlanForm: "plan.json", pagescheck.WorkForm: "work.json",
	pagescheck.CheckForm: "checks/%d.md", pagescheck.SaveForm: "save.json", pagescheck.OnboardForm: "onboard.json",
}

// Plan is the one parsed form of plan.json (NB's slots and the steps read it
// through readPlan). A field of the wrong type reads as absent, so checkPlan
// names it instead of the parse failing.
type Plan struct {
	Goal, Route, RouteWhy string
	Malformed             []string // present fields that must be lists and are not
	Actions               []Action
	Risks                 bool
	Checks                []Check
	Doubt                 *Doubt
	ExecutorPages         []string
	Knowledge             []string
	KnowledgeOK           bool
	Learned               []any // closing-file rows citing their answers to the planner's own questions (N3); LearnedOK is false when present and not a list
	LearnedOK             bool
	Scope                 []string // other scopes this request runs in (stand:<n>, area:<n>); none = the project's rows only
	Outputs               []string // where the request's own results go (D-126CWD); none = every change is asked about
	// TestsProduct is the planner's `tests_product` answer (meaning in free_plan); OK is false when the field is absent, null or not a boolean.
	TestsProduct, TestsProductOK bool
	// PersonSees is the planner's `person_sees` answer (meaning in free_plan); OK is false when the field is absent, null or not a boolean (W-637LOQ).
	PersonSees, PersonSeesOK bool
	// Targets is the request's scope in this product (W-631LOQ); TargetsSet is false when the field is absent or null: a
	// plan written before the list existed.
	Targets    []Target
	TargetsSet bool
}

// Target is one part of the request's scope; Weight is the plan form's own word, main or ordinary (as `final message` in gateSave).
type Target struct{ Name, Weight string }

type Action struct {
	ID    string
	Pages []string
}
type Check struct{ Pages []string }
type Doubt struct {
	Between       []string
	BetweenOK     bool
	Why           string // NS sends it to collect with between and request_masked
	RequestMasked string
}

func str(v any) string { s, _ := v.(string); return s }

// strs reads a list of strings; ok is false for a non-list or a non-string
// element, which then reads as a text no index holds.
func strs(v any) (out []string, ok bool) {
	l, isList := v.([]any)
	ok = isList
	for _, e := range l {
		s, isStr := e.(string)
		if !isStr {
			s, ok = fmt.Sprintf("%v (not a string)", e), false
		}
		out = append(out, s)
	}
	return out, ok
}

func obj(v any) map[string]any { m, _ := v.(map[string]any); return m }
func list(v any) []any         { l, _ := v.([]any); return l }
func pyq(s string) string      { return "'" + s + "'" }

// shown is the path a problem names: relative to the project root (B-11).
func shown(root, p string) string {
	if r, in, err := paths.Rel(root, p); err == nil && in {
		return r
	}
	return filepath.ToSlash(p)
}

// readRecord reads <record>/<name> through local.Store.ReadBounded (confined,
// bounded, never truncated); the problem names the file relative to the project
// root for missing, unreadable, empty (blank) and oversized input, and never the
// OS error's absolute path (B-11). big marks the oversized case.
func readRecord(root, record, name string) (b []byte, problem string, big bool) {
	shownName := shown(root, filepath.Join(record, name))
	b, err := local.Store{Work: record}.ReadBounded(filepath.ToSlash(name), maxRecord)
	if err != nil {
		words, big := fault(err)
		return nil, fmt.Sprintf("`%s` %s", shownName, words), big
	}
	if strings.TrimSpace(string(b)) == "" {
		return nil, fmt.Sprintf("`%s` is empty", shownName), false
	}
	return b, "", false
}

func readObject(root, record, file string) (map[string]any, string) {
	name := shown(root, filepath.Join(record, file))
	b, p, _ := readRecord(root, record, file)
	if p != "" {
		return nil, p
	}
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, fmt.Sprintf("`%s` is not JSON (%v)", name, err)
	}
	m := obj(v)
	if m == nil {
		return nil, fmt.Sprintf("`%s` is not a JSON object", name)
	}
	return m, ""
}

// readPlan is the one reader of plan.json.
func readPlan(root, record string) (Plan, string) {
	m, p := readObject(root, record, "plan.json")
	if p != "" {
		return Plan{}, p
	}
	pl := Plan{Goal: str(m["goal"]), Route: str(m["route"]), RouteWhy: str(m["route_why"])}
	mustList := func(has bool, v any, field string) {
		// JSON null reads as absent, as the mock's `plan.get(...) or []` does (N2).
		if _, isList := v.([]any); has && v != nil && !isList {
			pl.Malformed = append(pl.Malformed, field+" must be a list")
		}
	}
	_, hasActions := m["actions"]
	mustList(hasActions, m["actions"], "`actions`")
	for _, a := range list(m["actions"]) {
		ac := Action{ID: fmt.Sprint(obj(a)["id"])}
		pg, hasPages := obj(a)["pages"]
		mustList(hasPages, pg, fmt.Sprintf("action %s `pages`", ac.ID))
		ac.Pages, _ = strs(pg)
		pl.Actions = append(pl.Actions, ac)
	}
	switch r := m["risks"].(type) {
	case []any:
		pl.Risks = len(r) > 0
	case string:
		pl.Risks = strings.TrimSpace(r) != ""
	}
	_, hasChecks := m["checks"]
	mustList(hasChecks, m["checks"], "`checks`")
	for _, c := range list(m["checks"]) {
		ch := Check{}
		ch.Pages = groupPages(obj(c)["pages"])
		pl.Checks = append(pl.Checks, ch)
	}
	pl.readDoubt(m["route_doubt"])
	_, hasExec := m["executor_pages"]
	mustList(hasExec, m["executor_pages"], "`executor_pages`")
	pl.ExecutorPages = groupPages(m["executor_pages"])
	pl.Knowledge, pl.KnowledgeOK = strs(m["knowledge"])
	pl.Learned, pl.LearnedOK = list(m["learned"]), m["learned"] == nil || list(m["learned"]) != nil
	_, hasScope := m["scope"]
	mustList(hasScope, m["scope"], "`scope`")
	pl.Scope, _ = strs(m["scope"])
	pl.Outputs = places(m["outputs"])
	pl.TestsProduct, pl.TestsProductOK = m["tests_product"].(bool)
	pl.PersonSees, pl.PersonSeesOK = m["person_sees"].(bool)
	_, hasTargets := m["targets"]
	mustList(hasTargets, m["targets"], "`targets`")
	pl.Targets, pl.TargetsSet = readTargets(m["targets"])
	return pl, ""
}

// groupPages is one reader's pages, a checker's or the executor's: a page named twice is read once, being no page of two readers.
func groupPages(v any) (out []string) {
	pages, _ := strs(v)
	for _, pg := range pages {
		if !slices.Contains(out, pg) {
			out = append(out, pg)
		}
	}
	return out
}

// places are the string items alone: a non-string names no place, and its placeholder would match a file of that name.
func places(v any) (out []string) {
	for _, item := range list(v) {
		if o, ok := item.(string); ok {
			out = append(out, o)
		}
	}
	return out
}

// readDoubt reads `route_doubt`: an object is the doubt; null and the word "null" (the brief once showed the empty form inside
// quotes) are no doubt; anything else is a form problem, never a doubt lost silently.
func (p *Plan) readDoubt(v any) {
	if d, ok := v.(map[string]any); ok {
		p.Doubt = &Doubt{Why: str(d["why"]), RequestMasked: str(d["request_masked"])}
		p.Doubt.Between, p.Doubt.BetweenOK = strs(d["between"])
	} else if v != nil && !strings.EqualFold(strings.TrimSpace(str(v)), "null") {
		p.Malformed = append(p.Malformed, "`route_doubt` is null, or an object with `between`, `why` and `request_masked`")
	}
}

// readTargets reads the plan's list; a non-object element is a target with a blank name, which (23) names.
func readTargets(v any) (out []Target, set bool) {
	for _, e := range list(v) {
		out = append(out, Target{strings.TrimSpace(str(obj(e)["name"])), str(obj(e)["weight"])})
	}
	return out, v != nil
}

// routeSets tells the route words by their place in the table: the first row
// holds the planner's set, a word in no later row is plan-only, a word of the
// row with groups_max is grouped (max is that row's bound).
func routeSets(table []rows.FreeStage) (later, grouped map[string]bool, groupedWords []string, max int) {
	later, grouped = map[string]bool{}, map[string]bool{}
	for _, st := range table[1:] {
		for _, w := range st.RunsOn {
			later[w] = true
			if st.GroupsMax > 0 {
				grouped[w], max = true, st.GroupsMax
				groupedWords = append(groupedWords, w)
			}
		}
	}
	return
}

// checkerProblems are (11)-(14): the checker count and each checker's pages.
func checkerProblems(p Plan, index []string, max int) []string {
	var out []string
	if max > 0 && len(p.Checks) > max {
		out = append(out, fmt.Sprintf("`checks` holds %d checkers, at most %d", len(p.Checks), max))
	}
	var seen []string
	for n, c := range p.Checks {
		if len(c.Pages) == 0 {
			out = append(out, fmt.Sprintf("checker %d needs `pages`: the page ids of its group", n+1))
			continue
		}
		for _, pg := range c.Pages {
			if !slices.Contains(index, pg) {
				out = append(out, fmt.Sprintf("checker %d: page %s is not in the index", n+1, pyq(pg)))
			} else if slices.Contains(seen, pg) {
				out = append(out, fmt.Sprintf("page %s is given to two checkers", pyq(pg)))
			}
			seen = append(seen, pg)
		}
	}
	return out
}

// doubtProblems are (15)-(16) of the plan's route_doubt, when it has one.
func doubtProblems(d *Doubt, routes []string) (out []string) {
	if d == nil {
		return nil
	}
	if !(d.BetweenOK && len(d.Between) == 2 && slices.Contains(routes, d.Between[0]) && slices.Contains(routes, d.Between[1])) {
		out = append(out, "`route_doubt.between` names the two routes you were unsure between")
	}
	if strings.TrimSpace(d.RequestMasked) == "" {
		out = append(out, "`route_doubt.request_masked` holds the request word for word with names and personal information masked")
	}
	return out
}

// testingProblems are (19)-(21), (27) and (28): the planner's `tests_product` answer (meaning in free_plan), and on true and a route
// with checkers the table's test page with the executor and in a checker group (W-630LOQ); then (27) the `person_sees` answer, read
// only when `tests_product` is true (an autotest request is not asked it), and (28) on true the table's view page held the same two
// ways (W-637LOQ). What the answers mean is the planner's (W-598LOQ). Two groups are (14).
func testingProblems(p Plan, test, view string, grouped bool) []string {
	switch {
	case !grouped:
		return nil
	case !p.TestsProductOK:
		return []string{"`tests_product` must be true or false: true when the request asks to test or check how a product behaves, otherwise false; a request only to write or fix automated tests is false"}
	case !p.TestsProduct:
		return nil
	}
	out := heldProblems(p, test, "`tests_product` is true")
	switch {
	case !p.PersonSeesOK:
		out = append(out, "`person_sees` must be true or false when `tests_product` is true: true when what the request asks to test includes something shown to a person who uses the product (a screen, a page, a message, an email, a document); output only a program reads is false")
	case p.PersonSees:
		out = append(out, heldProblems(p, view, "`tests_product` and `person_sees` are true")...)
	}
	return out
}

// heldProblems is the rule of a tied page: it goes in `executor_pages` and also in one checker group; lead says which answers tie it.
func heldProblems(p Plan, page, lead string) (out []string) {
	if !slices.Contains(p.ExecutorPages, page) {
		out = append(out, fmt.Sprintf("%s: page %s goes in `executor_pages`, and it also stays among the pages of one checker in `checks`", lead, pyq(page)))
	}
	if !checkerHolds(p, page) {
		out = append(out, fmt.Sprintf("%s: page %s goes among the pages of one checker in `checks`, and it also stays in `executor_pages`", lead, pyq(page)))
	}
	return out
}

func checkerHolds(p Plan, page string) bool {
	return slices.ContainsFunc(p.Checks, func(c Check) bool { return slices.Contains(c.Pages, page) })
}

// typeProblems is (29): the page of a non-functional type that an action names is also with one checker (W-1033MOB): what of
// the planned depth the executor left undone was seen by nobody where no checker held the page. The executor's copy is typePages'.
func typeProblems(p Plan, types []string) (out []string) {
	for _, pg := range types {
		if slices.ContainsFunc(p.Actions, func(a Action) bool { return slices.Contains(a.Pages, pg) }) && !checkerHolds(p, pg) {
			out = append(out, fmt.Sprintf("an action names page %s of a non-functional type: it also goes among the pages of one checker in `checks`, beyond the usual number of pages", pyq(pg)))
		}
	}
	return out
}

// targetProblems is (22)-(26): the plan's list of the request's scope, at least one main (W-631LOQ, W-701NRG); what the targets are is the
// planner's (W-598LOQ). Spec 20261217-whole-scope-look r2 (F5): a list that is no list is readPlan's, on every route.
func targetProblems(p Plan, onLater bool) (out []string) {
	if !onLater {
		return nil
	}
	if len(p.Targets) == 0 {
		return []string{fmt.Sprintf("route %s needs `targets`: the parts of the request's scope in this product, at least one of them main", p.Route)}
	}
	for i, t := range p.Targets {
		name := pyq(t.Name)
		if t.Name == "" {
			name = fmt.Sprintf("#%d", i+1)
			out = append(out, fmt.Sprintf("target %d needs `name`: the part of the request's scope it is", i+1))
		} else if slices.ContainsFunc(p.Targets[:i], func(o Target) bool { return journal.SameTarget(o.Name, t.Name) }) {
			out = append(out, fmt.Sprintf("target %s is named twice", name))
		}
		if t.Weight == "" { // a word of its own is read as ordinary and shown as written (W-779IMT)
			out = append(out, fmt.Sprintf("target %s: `weight` is main or ordinary", name))
		}
	}
	if !slices.ContainsFunc(p.Targets, func(t Target) bool { return strings.EqualFold(strings.TrimSpace(t.Weight), "main") }) {
		out = append(out, "`targets` has 0 main targets: at least one is main")
	}
	return out
}

// checkPlan is T1, checks (1)-(17) and (19)-(28) of A 2 after the plan was read; (1) is
// readPlan's. answerBig is readRecord's problem when answer.md was over the
// bound, else "": it is named only where (5) applies, so a stray big file on
// another route is no dead end. Expected texts are stages.py's at fd35e9c.
func checkPlan(p Plan, answer []byte, answerBig string, index []string, table []rows.FreeStage) []string {
	if len(table) == 0 {
		return []string{"the free-stages table has no rows"}
	}
	routes := table[0].RunsOn
	later, grouped, groupedWords, max := routeSets(table)
	known := slices.Contains(routes, p.Route)
	out := routeProblems(p, answer, answerBig, routes, known && later[p.Route])
	out = append(out, p.Malformed...)
	out = append(out, checksProblems(p, known, grouped[p.Route], groupedWords)...)
	out = append(out, pageProblems(p, index)...)
	out = append(out, checkerProblems(p, index, max)...)
	out = append(out, doubtProblems(p.Doubt, routes)...)
	out = append(out, testingProblems(p, table[0].TestPage, table[0].ViewPage, known && grouped[p.Route])...)
	if known && grouped[p.Route] && p.TestsProduct {
		out = append(out, typeProblems(p, table[0].TypePages)...)
	}
	out = append(out, targetProblems(p, known && later[p.Route])...)
	out = append(out, scopeProblems(p.Scope)...)
	for _, pg := range p.ExecutorPages {
		if !slices.Contains(index, pg) {
			out = append(out, fmt.Sprintf("`executor_pages` names page %s, which is not in the index", pyq(pg)))
		}
	}
	return out
}

// scopeProblems are T1's form checks of `scope` (N4 item 5): each entry a scope form other than project, no repeat, at
// most one stand; whether a name exists is the runner's (run.go problems), which reads the store.
func scopeProblems(scope []string) (out []string) {
	seen, stands := map[string]bool{}, 0
	for _, w := range scope {
		if err := knowledge.ScopeForm(w); err != nil {
			out = append(out, fmt.Sprintf("`scope` entry %s: %v", pyq(w), err))
		} else if w == knowledge.ScopeProject {
			out = append(out, "`scope` lists other scopes than project: leave project out, its rows are always handed")
		}
		if seen[w] {
			out = append(out, fmt.Sprintf("`scope` names %s twice", pyq(w)))
		}
		seen[w] = true
		stands += btoi(strings.HasPrefix(w, "stand:"))
	}
	if stands > 1 {
		out = append(out, "`scope` names more than one stand: a request runs on one stand")
	}
	return out
}

// routeProblems are (2)-(7): the plan's goal, route and route_why, the answer a plan-only route needs, the actions and
// risks a later route needs; a helper so checkPlan stays under the function bound (t-10393LOQ).
func routeProblems(p Plan, answer []byte, answerBig string, routes []string, onLater bool) []string {
	var out []string
	add := func(f string, a ...any) { out = append(out, fmt.Sprintf(f, a...)) }
	known, r := slices.Contains(routes, p.Route), p.Route
	if strings.TrimSpace(p.Goal) == "" {
		add("`goal` is empty")
	}
	if !known {
		add("`route` must be one of %s", strings.Join(routes, ", "))
	}
	if strings.TrimSpace(p.RouteWhy) == "" {
		add("`route_why` is empty")
	}
	switch {
	case known && !onLater && answerBig != "":
		out = append(out, answerBig) // names the file from the project root, as every gate text does (N3)
	case known && !onLater && len(answer) == 0:
		add("route %s needs the answer itself in `answer.md`", r)
	}
	if onLater && len(p.Actions) == 0 {
		add("route %s needs `actions`", r)
	}
	if onLater && !p.Risks {
		add("`risks` is empty")
	}
	return out
}

// checksProblems are (8)-(9): checks on a route that has no checker, none on a route that needs them.
func checksProblems(p Plan, known, grouped bool, groupedWords []string) []string {
	switch {
	case known && !grouped && len(p.Checks) > 0:
		return []string{fmt.Sprintf("route %s has no checker stage, so its plan takes no `checks`: remove them; a result that needs a checker is route %s", p.Route, strings.Join(groupedWords, " or "))}
	case known && grouped && len(p.Checks) == 0:
		return []string{fmt.Sprintf("route %s needs `checks`: the independent checkers of the result", p.Route)}
	}
	return nil
}

// pageProblems is (10): each action page the index does not hold.
func pageProblems(p Plan, index []string) (out []string) {
	for _, a := range p.Actions {
		for _, pg := range a.Pages {
			if !slices.Contains(index, pg) {
				out = append(out, fmt.Sprintf("action %s names page %s, which is not in the index", a.ID, pyq(pg)))
			}
		}
	}
	return out
}

// leftover is a plan knowledge id the store does not hold (what is the id, or "field" when the field's form is wrong)
// with the gate's own sentence for it; debt marks a plan.json `learned` problem, written as a debt row
// and not a dropped id (N3, S10).
type leftover struct {
	what, problem string
	debt          bool
}

// learnedLeftovers are T1's problems of plan.json `learned`, once the plan is read: a bad row or a field that is no list is a debt, never a form problem
// (planning goes on; the writer refuses the row again alone).
func learnedLeftovers(root string, p Plan, name string) (out []leftover) {
	if !p.LearnedOK {
		return []leftover{{"learned", "`learned` must be a list of rows", true}}
	}
	for _, why := range knowledgeRowProblems(root, p.Learned, name, "learned") {
		out = append(out, leftover{"learned", why, true})
	}
	return out
}

// droppedKnowledge is T1's (18) one computation of the plan's knowledge ids the store's live rows do not hold; `next`
// drops them, texts renders their sentences. Joined to T1's problems by `gate`; not a plan_form check.
func droppedKnowledge(p Plan, live []string, indexEmpty bool) (out []leftover) {
	if indexEmpty {
		return nil
	}
	if !p.KnowledgeOK {
		return []leftover{{what: "field", problem: "`knowledge` must be a list of row ids of the knowledge index (it may be empty)"}}
	}
	for _, id := range p.Knowledge {
		if !slices.Contains(live, id) {
			out = append(out, leftover{what: id, problem: fmt.Sprintf("`knowledge` names %s, which is not a row of the knowledge index", pyq(id))})
		}
	}
	return out
}

func gatePlan(root, record string, _ int, index []string, table []rows.FreeStage) []string {
	pl, p := readPlan(root, record)
	if p != "" {
		return []string{p}
	}
	// missing or blank answer.md: checkPlan says so when the route needs it.
	answer, problem, big := readRecord(root, record, "answer.md")
	if !big {
		problem = ""
	}
	return checkPlan(pl, answer, problem, index, table)
}

// under resolves a record-named path from the project root, never the cwd (B-11), through the one resolver; outside the
// root it is no path.
func under(root, rel string) (string, bool) {
	p, in, ok := paths.Place(root, rel)
	return p, in && ok
}

func isFile(root, rel string) bool {
	p, ok := under(root, rel)
	fi, err := os.Stat(p)
	return ok && err == nil && !fi.IsDir()
}

// fileFault says why rel is no file of the project that opens, "" when it is one: a file nobody can read shows nothing.
// isFile stays a stat: lastQuestions tells by it an unreadable record file from an absent one.
func fileFault(root, rel string) string {
	p, in := under(root, rel)
	if fi, err := os.Stat(p); !in || err != nil || !fi.Mode().IsRegular() { // a pipe would hold the gate at its opening
		return "is not a file here"
	}
	f, err := os.Open(p)
	if err == nil {
		err = f.Close()
	}
	if err != nil {
		return "cannot be opened (" + local.Cause(err) + ")"
	}
	return ""
}

func gateWork(root, record string, _ int, _ []string, _ []rows.FreeStage) []string {
	name := shown(root, filepath.Join(record, "work.json"))
	doc, p := readObject(root, record, "work.json")
	if p != "" {
		return []string{p}
	}
	out := notLists(doc, name, "done", "not_done", "learned", "questions_open")
	out = append(out, knowledgeRowProblems(root, list(doc["learned"]), name, "learned")...)
	out = append(out, evidenceProblems(root, name, shown(root, record), list(doc["done"]))...)
	out = append(out, notDoneProblems(name, list(doc["not_done"]))...)
	if len(list(doc["done"])) == 0 && len(list(doc["not_done"])) == 0 && len(notLists(doc, name, "done", "not_done")) == 0 {
		out = append(out, fmt.Sprintf("`done` and `not_done` of `%s` are both empty", name))
	}
	pl, p := readPlan(root, record)
	if p != "" {
		return append(out, p)
	}
	return append(out, accountProblems(pl, shown(root, filepath.Join(record, "plan.json")), doc["targets"], name, "no `targets` list")...)
}

// wayOut starts the part of a refusal that tells the stage what to do; the person's debt line ends before it.
const wayOut = "; way out: "

// evidenceDoor is the one way on for a done row with no evidence that opens: every refusal of T2's evidence ends with it.
func evidenceDoor(record string) string {
	return fmt.Sprintf(wayOut+"look once at the result of the action and save what you see (a command's output, a screenshot, an excerpt of the file) under `%s/evidence/`, and name that file in the row; copy there a file kept outside the project; an action whose result can no longer be seen moves to `not_done`, and its `why` says that the record calls it done and nothing shows it now", record)
}

// evidenceProblems: each done row lists files of the project that show its result. The gate judges form only; whether a file
// shows the claim is the checkers' and the final stage's (P27).
func evidenceProblems(root, name, record string, done []any) (out []string) {
	door := evidenceDoor(record)
	for i, d := range done {
		row := obj(d)
		action, evidence := rowName(row, "action", "action", i), list(row["evidence"])
		if len(evidence) == 0 {
			out = append(out, fmt.Sprintf("%s in `done` of `%s` needs `evidence`, a list of the files that show its result%s", action, name, door))
		}
		for _, ev := range evidence {
			if why := evidenceFault(root, str(ev)); why != "" {
				out = append(out, fmt.Sprintf("evidence %s of %s in `%s` %s%s", pyq(fmt.Sprint(ev)), action, name, why, door))
			}
		}
	}
	return out
}

// evidenceFault says why an evidence item is no file of the project, "" when it is one; a non-string item arrives blank.
func evidenceFault(root, ev string) string {
	switch _, in := under(root, ev); {
	case strings.TrimSpace(ev) == "":
		return "is not the name of a file"
	case !in:
		return "is not a path inside the project"
	}
	return fileFault(root, ev)
}

// notDoneProblems: each not_done row says what was not done and why.
func notDoneProblems(name string, rows []any) (out []string) {
	for i, d := range rows {
		row := obj(d)
		for _, field := range []string{"what", "why"} {
			if strings.TrimSpace(str(row[field])) == "" {
				out = append(out, fmt.Sprintf("`not_done` %s of `%s` needs `%s`", rowName(map[string]any{"what": str(row["what"])}, "what", "row", i), name, field))
			}
		}
	}
	return out
}

// gateCheck is T3: n > 0 gates checks/<n>.md (`next`, group by group), n 0
// every checker the plan names. A plan naming none, and an n below 0 or above
// the plan's count, is a problem naming n, never a pass with nothing read (N1).
func gateCheck(root, record string, n int, _ []string, _ []rows.FreeStage) []string {
	pl, p := readPlan(root, record)
	if p != "" {
		return []string{p}
	}
	planName := shown(root, filepath.Join(record, "plan.json"))
	if len(pl.Checks) == 0 {
		return []string{fmt.Sprintf("`%s` names no checker in `checks`", planName)}
	}
	if n < 0 || n > len(pl.Checks) {
		return []string{fmt.Sprintf("`%s` names %d checkers, not %d", planName, len(pl.Checks), n)}
	}
	var out []string
	for k := range pl.Checks {
		if n == 0 || n == k+1 {
			out = append(out, checkFileProblems(root, record, pl, planName, k+1)...)
		}
	}
	return out
}

// checkFileProblems are T3's checks of one checker's file: its account of the targets, then its ```learned block when it has one.
func checkFileProblems(root, record string, pl Plan, planName string, k int) []string {
	b, p := checkFile(root, record, k-1)
	if p != "" {
		return []string{p}
	}
	name := shown(root, filepath.Join(record, fmt.Sprintf("checks/%d.md", k)))
	out := accountProblems(pl, planName, blockAccount(b), name, "no closing ```targets block holding a JSON list")
	if v, found := journal.NamedBlock(b, "learned"); found {
		if rows, isList := v.([]any); isList {
			return append(out, knowledgeRowProblems(root, rows, name, "learned")...)
		}
		out = append(out, fmt.Sprintf("`%s` has a bad ```learned block: a ```learned block holds a JSON list of rows and ends with a ``` line", name))
	}
	return out
}

// accounted is an entry for the target with looks or a non-blank reason; the reason is never read for meaning (W-598LOQ).
func accounted(es []map[string]any, name string) bool {
	return slices.ContainsFunc(es, func(e map[string]any) bool {
		return journal.SameTarget(str(e["target"]), name) && (journal.Looked(e) || strings.TrimSpace(str(e["not_looked"])) != "")
	})
}

// blockAccount is the checker's account: the JSON between the LAST line "```targets" and the next "```" line; none, unclosed
// or invalid reads nil (an unknown, never a pass).
func blockAccount(md []byte) any {
	v, _ := journal.NamedBlock(md, "targets")
	return v
}

// accountProblems is T2-b/T3-b: each plan target has looks or a not_looked reason in the stage's account (W-632LOQ); the
// reason is never judged (W-598LOQ); a target only in the account is never read; a plan before the list has no check.
func accountProblems(p Plan, planName string, account any, file, missing string) (out []string) {
	if !p.TargetsSet {
		return nil
	}
	if !slices.ContainsFunc(p.Targets, func(t Target) bool { return t.Name != "" }) {
		return []string{fmt.Sprintf("`%s` holds no list of targets with a name, so no account can be read against it", planName)}
	}
	es, ok := journal.AccountEntries(account)
	if !ok {
		return []string{fmt.Sprintf("`%s` has %s: the account of each target of the plan, with its looks or why it was not looked at", file, missing)}
	}
	for _, t := range p.Targets {
		if t.Name != "" && !accounted(es, t.Name) {
			out = append(out, fmt.Sprintf("target %s of the plan has no entry in `%s` with `target` %s and `looks` a number of 1 or more, or a `not_looked` reason: look at it, or write why not", pyq(t.Name), file, pyq(t.Name)))
		}
	}
	return out
}

func gateSave(root, record string, _ int, _ []string, _ []rows.FreeStage) []string {
	name := shown(root, filepath.Join(record, "save.json"))
	doc, p := readObject(root, record, "save.json")
	if p != "" {
		return []string{p}
	}
	var out []string
	add := func(f string, a ...any) { out = append(out, fmt.Sprintf(f, a...)) }
	if ans := strings.TrimSpace(str(doc["answer"])); ans == "" {
		add("`answer` of `%s` is empty", name)
	} else if why := fileFault(root, ans); ans != "final message" && why != "" {
		add("`answer` %s of `%s` %s", pyq(ans), name, why)
	}
	out = append(out, notLists(doc, name, "defects", "knowledge", "questions_open", "tests")...)
	out = append(out, shownProblems(doc, name)...)
	out = append(out, defectProblems(root, name, list(doc["defects"]))...)
	out = append(out, knowledgeRowProblems(root, list(doc["knowledge"]), name, "knowledge")...)
	return append(out, pathProblems(name, doc["path"])...)
}

// verdictWords are the factory's four; the project's own wording stands in `why`.
var verdictWords = []string{"ready", "ready after your checks", "not ready", "not decided"}

// shownProblems are the form of what the Testing page shows (L-608IMT N2): an absent field or a null count is no problem,
// so a record of the earlier brief closes, and no stage is pushed to invent a number.
func shownProblems(doc map[string]any, name string) (out []string) {
	add := func(f string, a ...any) { out = append(out, fmt.Sprintf(f, a...)) }
	if v := doc["verdict"]; v != nil && !slices.Contains(verdictWords, str(obj(v)["word"])) {
		add("`verdict` of `%s` must be {word, why}, `word` one of: %s", name, strings.Join(verdictWords, ", "))
	}
	for i, e := range list(doc["tests"]) {
		if obj(e) == nil {
			add("`tests` row %d of `%s` must be an object {level, origin, passed, failed, not_run, run}", i+1, name)
		}
	}
	for i, d := range list(doc["defects"]) {
		v := obj(d)["severity"]
		if _, ok := v.(string); v != nil && !ok {
			add("`severity` of defect %d of `%s` must be a text, the word the bug gives, or null", i+1, name)
		}
	}
	return append(out, countProblems(name, list(doc["tests"]))...)
}

var (
	bracketed = regexp.MustCompile(`\([^)]*\)|\[[^\]]*\]`)
	aWord     = regexp.MustCompile(`[\p{L}\p{N}]+`)
)

// twoLevels tells two levels in one row ("<one> and <other>", "<one>/<other>") from one level the project names with two of the
// words: side by side, with one of them in brackets, or as a folder. It knows no joining word, so the row's language is no matter.
func twoLevels(level string, words []string) bool {
	level = bracketed.ReplaceAllString(strings.ToLower(level), " ")
	other := func(part string) bool { return !slices.Contains(words, strings.TrimSpace(part)) }
	if parts := strings.Split(level, "/"); len(parts) > 2 && slices.ContainsFunc(parts, other) {
		return false
	}
	last, end := "", 0
	for _, at := range aWord.FindAllStringIndex(level, -1) {
		word := level[at[0]:at[1]]
		if other(word) {
			continue
		}
		if last != "" && word != last && strings.Trim(level[end:at[0]], " _:-") != "" {
			return true
		}
		last, end = word, at[1]
	}
	return false
}

// noVerdict is the line of a save.json with no verdict: one text for a free request that tests the product and for a story.
func noVerdict(doc map[string]any, name string) []string {
	if doc["verdict"] != nil {
		return nil
	}
	return []string{fmt.Sprintf("`verdict` of `%s` is missing: the request asks to test the product, so its answer has one, by the lines of the delivery word in the page `report`", name)}
}

// wordProblems are what a wording alone did not hold (W-753IMT), read from save.json against the common scales: two words of
// a scale in one severity or level, a `list` shorter than what a `new` row says ran, or with fewer failed or no not-run
// tests against the row's counts; and a test of the product with no verdict (L-636IMT). A word of no scale is no problem.
func wordProblems(scales map[string][]string, root, record string) (out []string) {
	name := shown(root, filepath.Join(record, "save.json"))
	doc, _ := readObject(root, record, "save.json") // one that does not read is gateSave's problem
	add := func(f string, a ...any) { out = append(out, fmt.Sprintf(f, a...)) }
	if plan, _ := readObject(root, record, "plan.json"); plan["tests_product"] == true && doc != nil {
		out = noVerdict(doc, name)
	}
	for i, d := range list(doc["defects"]) {
		if len(journal.Steps(str(obj(d)["severity"]), scales["severity"])) > 1 {
			add("`severity` of defect %d of `%s`: one word of the project's scale, not a range; the same word in the bug and in the answer", i+1, name)
		}
	}
	for i, e := range list(doc["tests"]) {
		row := obj(e)
		if twoLevels(str(row["level"]), scales["level"]) {
			add("`tests` %s of `%s`: one row per level: split it by where each test lies; if it is one level, put its second word in brackets", rowName(row, "level", "level", i), name)
		}
		passed, _ := journal.Count(row["passed"])
		failed, _ := journal.Count(row["failed"])
		idle, _ := journal.Count(row["not_run"])
		l, results := list(row["list"]), map[string]int64{}
		for _, e := range l {
			results[strings.ToLower(strings.TrimSpace(str(obj(e)["result"])))]++
		}
		switch {
		case l == nil: // an old record keeps no list
		case row["origin"] == "new" && int64(len(l)) < passed+failed:
			add("`tests` %s of `%s`: list every test written in this request", rowName(row, "level", "level", i), name)
		case results["failed"] < failed, idle > 0 && int64(len(l)) == results["passed"]+results["failed"]: // any other word is a not-run word
			add("`tests` %s of `%s`: list every test that did not pass, `result` \"failed\" or \"not run\", with its why", rowName(row, "level", "level", i), name)
		}
	}
	return out
}

// countProblems: each count of a `tests` row is absent, null or a whole number from 0.
func countProblems(name string, tests []any) (out []string) {
	for i, e := range tests {
		row := obj(e)
		for _, count := range []string{"passed", "failed", "not_run"} {
			if _, ok := journal.Count(row[count]); row[count] != nil && !ok {
				out = append(out, fmt.Sprintf("`%s` of `tests` %s of `%s` must be a whole number from 0 to 1000000000, or null", count, rowName(row, "level", "level", i), name))
			}
		}
	}
	return out
}

// notLists names each key present, not null and not a list: a wrong type never reads as empty.
func notLists(doc map[string]any, name string, keys ...string) (out []string) {
	for _, key := range keys {
		if v := doc[key]; v != nil && list(v) == nil {
			out = append(out, fmt.Sprintf("`%s` of `%s` must be a list", key, name))
		}
	}
	return out
}

// rowName names a record row by `word` and its own label (an id may be a number, as in the plan), or "row" and its number from 1.
func rowName(row map[string]any, key, word string, i int) string {
	if v := row[key]; v != nil && strings.TrimSpace(fmt.Sprint(v)) != "" {
		return word + " " + strings.TrimSpace(fmt.Sprint(v))
	}
	return "row " + strconv.Itoa(i+1)
}

const defectDoor = wayOut + "name the file that describes the defect; when the defect stands only outside the project, in the answer or in a tracker, name the answer file or the evidence file that shows it"

// defectProblems: each defect of save.json names a file of the project that describes it.
func defectProblems(root, name string, defects []any) (out []string) {
	for i, d := range defects {
		f := str(obj(d)["file"])
		if strings.TrimSpace(f) == "" {
			out = append(out, fmt.Sprintf("defect %d of `%s` has no `file`%s", i+1, name, defectDoor))
		} else if why := fileFault(root, f); why != "" {
			out = append(out, fmt.Sprintf("defect file %s of `%s` %s%s", pyq(f), name, why, defectDoor))
		}
	}
	return out
}

// pathProblems: `path` is a list and a row's `pages`, when given, is one (save.go::saveSteps would drop another type silently).
func pathProblems(name string, v any) (out []string) {
	steps, ok := v.([]any)
	if !ok {
		return []string{fmt.Sprintf("`path` of `%s` must be a list", name)}
	}
	for i, s := range steps {
		row := obj(s)
		if pg := row["pages"]; pg != nil && list(pg) == nil {
			out = append(out, fmt.Sprintf("`pages` of `path` %s of `%s` must be a list", rowName(row, "action", "action", i), name))
		}
	}
	return out
}

// knowledgeRowProblems are the checks of a closing file's knowledge rows (T4 `knowledge`, T2 `learned`): each row is one
// fact {text, source, scope}, one key {key, value, source, scope} or one stale {stale, why, source}, its source a place, a
// page or their answer (SourceForm), its scope any but one of this request.
// Whether their answer exists and a stand is known are the writer's (`Add`, `Set`: one home).
func knowledgeRowProblems(root string, rows []any, name, field string) (out []string) {
	for i, k := range rows {
		row, bad := obj(k), func(why string) string { return fmt.Sprintf("%s row %d of `%s`: %s", field, i+1, name, why) }
		if row == nil {
			out = append(out, bad("each row is {text, source, scope} or {key, value, source, scope}, or {stale, why, source}"))
			continue
		}
		for _, why := range append(rowFormProblems(row), rowWhereProblems(root, row)...) {
			out = append(out, bad(why))
		}
	}
	return out
}

// mixedForms says whether a row holds the fields of two of the three forms; a need is a fact row.
func mixedForms(text, key, stale, need bool) bool {
	return text && key || stale && (text || key) || need && (stale || key)
}

// rowFormProblems are one knowledge row's form checks: exactly one of the three forms, each field non-empty and not over MaxText.
func rowFormProblems(row map[string]any) (out []string) {
	_, hasText := row["text"]
	_, hasKey := row["key"]
	_, hasValue := row["value"]
	_, hasStale := row["stale"]
	keyed := hasKey || hasValue
	need := needOf(row) != ""
	text := strings.TrimSpace(str(row["text"]))
	switch {
	case mixedForms(hasText, keyed, hasStale, need):
		return []string{"holds both fields of two forms: a row is one of a fact {text, source, scope}, a key {key, value, source, scope} or a stale row {stale, why, source}"}
	case hasStale:
		text = str(row["why"])
		if strings.TrimSpace(str(row["stale"])) == "" || strings.TrimSpace(text) == "" {
			out = append(out, "a stale row needs `stale` (the row's id) and `why`")
		}
	case keyed:
		if strings.TrimSpace(str(row["key"])) == "" || strings.TrimSpace(str(row["value"])) == "" {
			out = append(out, "a key row needs `key` and `value`")
		}
		text = str(row["value"])
	case text == "":
		return []string{"needs `text` (a fact) or `key` and `value`"}
	default:
		text = factOf(row, "", 0).text // as it is stored: what is done until then stands at its end
	}
	if max(len(text), len(str(row["source"])), len(str(row["key"])), len(str(row["until"]))) > knowledge.MaxText {
		out = append(out, fmt.Sprintf("its text, key, value, why, until or source is over %d bytes: a longer text is a paste, not a fact", knowledge.MaxText))
	}
	return out
}

// rowWhereProblems are one knowledge row's source and scope checks; a stale row takes no scope, an id is global.
func rowWhereProblems(root string, row map[string]any) (out []string) {
	scope := str(row["scope"])
	if needOf(row) != "" { // a need has no source, and with no scope it is the project's
		scope = cmp.Or(strings.TrimSpace(scope), knowledge.ScopeProject)
	} else if why := knowledge.SourceForm(root, strings.TrimSpace(str(row["source"]))); why != "" {
		out = append(out, why)
	}
	_, stale := row["stale"]
	if err := knowledge.RowScope(scope); err != nil && !stale {
		out = append(out, "`scope`: "+err.Error())
	}
	return out
}
