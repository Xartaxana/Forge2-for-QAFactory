// card: L-360JGZ (node N3 of the project-knowledge spec 20261218)

package free

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/rows"
)

// onboardRef is a done topic's row name: a store id, or #<k> for the k-th row of the file's own `knowledge` list.
var onboardRef = regexp.MustCompile(`^(KN-[1-9][0-9]*|#([1-9][0-9]*))$`)

// gateOnboard is T5 over onboard.json: every topic has its outcome with what that outcome needs, and the knowledge rows are
// the closing file's rows (fact or key, one checker with T2 and T4). What a topic's answer means is the stage's; code checks
// the form (RULES gate boundary).
func gateOnboard(root, record string, _ int, _ []string, _ []rows.FreeStage) []string {
	name := shown(root, record+"/onboard.json")
	doc, p := readObject(root, record, "onboard.json")
	if p != "" {
		return []string{p}
	}
	var out []string
	know, isList := doc["knowledge"].([]any)
	if !isList {
		out = append(out, fmt.Sprintf("`knowledge` of `%s` must be a list (empty when nothing was learned)", name))
	}
	topics := list(doc["topics"])
	if len(topics) == 0 {
		out = append(out, fmt.Sprintf("`topics` of `%s` must be a non-empty list: each topic of the onboarding page with its outcome", name))
	}
	for i, t := range topics {
		for _, why := range topicProblems(obj(t), len(know), func(n int) bool {
			_, p, _ := readRecord(root, record, fmt.Sprintf("questions/%d.json", n))
			return p == ""
		}) {
			out = append(out, fmt.Sprintf("topic %d of `%s`: %s", i+1, name, why))
		}
	}
	return append(out, knowledgeRowProblems(root, know, name, "knowledge")...)
}

// topicProblems are one topic's: its id and outcome, then what the outcome needs; asked says whether the record holds a
// question of that number (N3 review F4).
func topicProblems(t map[string]any, rowsInFile int, asked func(int) bool) []string {
	if strings.TrimSpace(str(t["id"])) == "" {
		return []string{"needs `id`"}
	}
	need := func(key, what string) []string {
		if strings.TrimSpace(str(t[key])) == "" {
			return []string{"outcome " + str(t["outcome"]) + " needs `" + key + "`: " + what}
		}
		return nil
	}
	switch outcome := str(t["outcome"]); outcome {
	case "done":
		return doneProblems(t, rowsInFile)
	case "asked":
		if q, ok := t["question"].(float64); !ok || q < 1 || q != math.Trunc(q) {
			return []string{"outcome asked needs `question`: the number of the question you asked (1 or more)"}
		} else if !asked(int(q)) {
			return []string{fmt.Sprintf("question %d is no question of this request: %s", int(q), onboardDoor)}
		}
		return nil
	case "unavailable":
		return need("tried", "what you tried")
	case "not_applicable":
		return need("why", "why the project has no such thing")
	}
	if strings.TrimSpace(str(t["outcome"])) == "" {
		return []string{"`outcome` is done, asked, not_applicable or unavailable"}
	}
	return need("why", "what that outcome means here") // a word of their own is kept as written (W-779IMT)
}

// onboardDoor is the door of a reference that resolves to nothing (N3 review F4).
const onboardDoor = "name a row of your brief, or write it in your knowledge list and name it #k"

// doneProblems: a done topic names its rows, each a store id or #k within the file's `knowledge`.
func doneProblems(t map[string]any, rowsInFile int) (out []string) {
	refs, ok := strs(t["rows"])
	if !ok || len(refs) == 0 {
		return []string{"outcome done needs `rows`: the rows that hold what you found, KN-<n> or #<k> of your `knowledge` list"}
	}
	for _, ref := range refs {
		m := onboardRef.FindStringSubmatch(ref)
		if m == nil {
			out = append(out, fmt.Sprintf("row %s is neither KN-<n> nor #<k>", pyq(ref)))
		} else if k, err := strconv.Atoi(m[2]); m[2] != "" && (err != nil || k > rowsInFile) { // ErrRange is refused, never passed (F1)
			out = append(out, fmt.Sprintf("row %s is outside your `knowledge` list of %d rows", pyq(ref), rowsInFile))
		}
	}
	return out
}

// startRequest is the request text of `free start`: their file, or with --onboard the factory's own onboarding request followed
// by their words when a file comes with it (L-507LOQ). Without --onboard a store with no marker refuses before anything is recorded; a store that cannot
// be read does not: `prepare` of the executable already said so once, and acting is never hindered (F15).
func startRequest(s local.Store, a map[string]string) (text string, version int, err error) {
	if a["request-file"] == "" && a["onboard"] == "" {
		return "", 0, local.Usage("give --request-file <file>, or --onboard (with --request-file <file> when the person has said where to look)", Usage)
	}
	if a["onboard"] != "" {
		if a["flow"] != "" { // before the onboarding's own guards, so the refusal names the conflict
			return "", 0, local.Usage("--onboard is a request of its own and takes no --flow: drop one of them", Usage)
		}
		return onboardRequest(s, a)
	}
	if task, err := knowledge.Onboarded(s); err == nil && task == "" {
		return "", 0, fmt.Errorf("free: the factory gets to know a project once before its first request, and this project has not had it; run factory free start --onboard --request-file %s and do what it prints, then start this request again with the same request file", a["request-file"])
	}
	text, err = readRequestFile(a["request-file"])
	return text, 0, err
}

// onboardRow is the table's onboarding row with its version default applied once (1: the row carries none, or the table has no
// onboarding row); the one reader of that default (W-652LOQ).
func onboardRow(table []rows.FreeStage) rows.FreeStage {
	var row rows.FreeStage
	if i := slices.IndexFunc(table, func(st rows.FreeStage) bool { return st.Onboarding }); i >= 0 {
		row = table[i]
	}
	row.OnboardingVersion = max(row.OnboardingVersion, 1)
	return row
}

// isOnboarding: the request's start row is the onboarding's (the runner's route, T1's route check and the question cap read this one field).
func isOnboarding(rs []Row) bool {
	i := lastKind(rs, "start")
	return i >= 0 && rs[i]["onboard"] == true
}

// startVersion is the onboarding version a request was started under; a start row with none reads 1 (W-652LOQ).
func startVersion(rs []Row) int {
	if i := lastKind(rs, "start"); i >= 0 && num(rs[i], "onboard_version") >= 1 {
		return num(rs[i], "onboard_version")
	}
	return 1
}

// markerVersion is the version the marker's request was done under; a request record missing or unreadable reads 1, so it never
// opens a re-onboarding by itself (W-652LOQ).
func markerVersion(s local.Store, task string) int {
	rec, err := place(s, task)
	if err != nil {
		return 1
	}
	rs, err := readRows(s, rec)
	if err != nil {
		return 1
	}
	return startVersion(rs)
}

// reonboardRefusal: free start --onboard on a project whose store carries the marker is refused unless the factory's onboarding
// version is above the marker request's (W-652LOQ: a project is onboarded again only when a new factory version asks for it).
// A store that cannot be read refuses nothing, as for an ordinary request (F15). It returns the table's version, the one read of it.
func reonboardRefusal(s local.Store, file string) (int, error) {
	table, err := freeTable(s)
	if err != nil {
		return 0, err
	}
	version := onboardRow(table).OnboardingVersion
	task, err := knowledge.Onboarded(s)
	if err != nil || task == "" {
		return version, nil
	}
	if had := markerVersion(s, task); version <= had {
		return 0, fmt.Errorf("free: this project was onboarded (request %s, onboarding version %d) and is onboarded again only when a new factory version asks for it; start the request with factory free start --request-file %s", task, had, cmp.Or(file, "<file>"))
	}
	return version, nil
}

// asked is what the onboarding's earlier asks hold: n questions counted, here (this request has asked), and unread, the other
// one sentence (unreadLine) per other request whose rows or questions could not be read.
type asked struct {
	n      int
	here   bool
	unread []string
}

// onboardingAsked is the questions asked over the whole onboarding: every request of the project started as the onboarding under
// this version, this one included; every question that can be read of an intact request counts. A damaged record of another request
// counts 0 and is named in `unread` as one sentence per request (unreadLine says which of its two kinds it is), which the ask says
// aloud, so the default is never silent (W-651LOQ, RULES Universality).
func onboardingAsked(s local.Store, rec Record, version int) (asked, error) {
	var out asked
	filed, err := journal.Requests(s)
	if err != nil {
		return out, err
	}
	others := slices.DeleteFunc(filed, func(r journal.Request) bool { return r.ID == rec.ID })
	for _, r := range append([]journal.Request{{ID: rec.ID}}, others...) {
		unread, n, here, err := requestAsked(s, r.ID, rec.ID, version)
		if err != nil {
			return out, err
		}
		if unread != "" {
			out.unread = append(out.unread, unread)
		}
		out.n, out.here = out.n+n, out.here || here
	}
	return out, nil
}

// requestAsked is one request's part of onboardingAsked: its question count when it is an onboarding of this version, unread when its
// record is damaged (another request only: the current request's damage is an error); split out for go-cognitive (a pure split).
func requestAsked(s local.Store, id, cur string, version int) (unread string, n int, here bool, err error) {
	r, perr := place(s, id)
	rs, rerr := readRows(s, r)
	if err = errors.Join(perr, rerr); err != nil {
		return unreadLine(id, cur, false), 0, false, ifCur(id == cur, err)
	}
	if !isOnboarding(rs) || startVersion(rs) != version {
		return "", 0, false, nil
	}
	qs, err := questionsOf(s, r, rs)
	if err != nil {
		return unreadLine(id, cur, true), 0, false, ifCur(id == cur, err)
	}
	for _, q := range qs {
		k, _ := numbersIn(q.Text)
		n, here = n+max(k, 1), here || id == cur && q.Glob == ""
	}
	return "", n, here, nil
}

// unreadLine is the one sentence for another request's damaged record, "" for the current request (its damage is an error). A
// request whose rows cannot be read has an unknown kind (it may never have been an onboarding), so it only counts 0; one whose
// questions cannot be read is a same-version onboarding that did not happen (the owner's word, W-654LOQ).
func unreadLine(id, cur string, onboarding bool) string {
	switch {
	case id == cur:
		return ""
	case onboarding:
		return "request " + id + " could not be read: counted as an onboarding that did not happen"
	}
	return "request " + id + " could not be read (whether it was an onboarding is unknown): counts 0"
}

// ifCur is err when cur, else nil: the current request's damage refuses, another's is only named.
func ifCur(cur bool, err error) error {
	if cur {
		return err
	}
	return nil
}

// onboardRequest is the onboarding's text: the factory's request, their words after it when a file comes with it; refused first when
// the project is onboarded and the version has not moved (W-652LOQ). Split out of startRequest for go-cognitive (a pure split).
func onboardRequest(s local.Store, a map[string]string) (string, int, error) {
	version, err := reonboardRefusal(s, a["request-file"])
	if err != nil {
		return "", 0, err
	}
	var words string
	if a["request-file"] != "" { // their words lead the onboarding; an empty or unreadable file refuses as for any request
		if words, err = readRequestFile(a["request-file"]); err != nil {
			return "", 0, err
		}
	}
	items, err := rows.ReadAssignments(s.Package)
	if err != nil {
		return "", 0, err
	}
	m := &maker{items: items}
	text := m.part("part_onboard_request", "", nil)
	if words != "" {
		text += m.part("part_onboard_words", "", map[string]string{"words": words})
	}
	return text, version, m.err
}

// onboardRoute is why a plan's route does not fit the request (T1): the onboarding request takes only the onboarding's routes,
// and no other request takes them. The routes are the `runs_on` of the rows that carry `onboarding` (data, no name in code).
func (r *runner) onboardRoute(route string) (string, error) {
	var only []string
	for _, st := range r.table {
		if st.Onboarding {
			only = append(only, st.RunsOn...)
		}
	}
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return "", err // an unreadable rows file does not let the route check pass (F10)
	}
	onboarding := isOnboarding(rs)
	switch in := slices.Contains(only, route); {
	case onboarding && !in:
		return "this request is the onboarding: its route is " + strings.Join(only, " or "), nil
	case !onboarding && in:
		return fmt.Sprintf("route %s is only the onboarding's (factory free start --onboard)", route), nil
	}
	return "", nil
}

// onboardRefs are the done topics' `KN-<n>` that are no live row of the store (T5 over the store, N3 review F4). A store that
// cannot be read gives none: as T1's leftovers, an unreadable store hinders nothing.
func (r *runner) onboardRefs() (out []string) {
	doc, problem := readObject(r.s.Project, r.rec.Dir, "onboard.json")
	_, live, err := knowledge.Index(r.s)
	if problem != "" || err != nil {
		return nil // the gate named the file; an unreadable store hinders nothing
	}
	for i, t := range list(doc["topics"]) {
		if str(obj(t)["outcome"]) != "done" {
			continue
		}
		refs, _ := strs(obj(t)["rows"])
		for _, ref := range refs {
			if m := onboardRef.FindStringSubmatch(ref); m == nil || m[2] != "" {
				continue
			}
			if !slices.Contains(live, ref) {
				out = append(out, fmt.Sprintf("topic %d of `onboard.json`: row %s is no live row of the store: %s", i+1, pyq(ref), onboardDoor))
			}
		}
	}
	return out
}
