// card: L-360JGZ (node N3 of the project-knowledge spec 20261218)

package free

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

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
	return []string{"`outcome` is done, asked, not_applicable or unavailable"}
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

// startRequest is the request text of `free start`: her file, or with --onboard the factory's own onboarding request followed
// by her words when a file comes with it (L-507LOQ). Without --onboard a store with no marker refuses before anything is recorded; a store that cannot
// be read does not: `prepare` of the executable already said so once, and acting is never hindered (F15).
func startRequest(s local.Store, a map[string]string) (text string, onboard bool, err error) {
	if a["request-file"] == "" && a["onboard"] == "" {
		return "", false, local.Usage("give --request-file <file>, or --onboard (with --request-file <file> when she has said where to look)", Usage)
	}
	if a["onboard"] != "" {
		var words string
		if a["request-file"] != "" { // her words lead the onboarding; an empty or unreadable file refuses as for any request
			if words, err = readRequestFile(a["request-file"]); err != nil {
				return "", false, err
			}
		}
		items, err := rows.ReadAssignments(s.Package)
		if err != nil {
			return "", false, err
		}
		m := &maker{items: items}
		text = m.part("part_onboard_request", "", nil)
		if words != "" {
			text += m.part("part_onboard_words", "", map[string]string{"words": words})
		}
		return text, true, m.err
	}
	if task, err := knowledge.Onboarded(s); err == nil && task == "" {
		return "", false, fmt.Errorf("free: the factory gets to know a project once before its first request, and this project has not had it; run factory free start --onboard --request-file %s and do what it prints, then start this request again with the same request file", a["request-file"])
	}
	text, err = readRequestFile(a["request-file"])
	return text, false, err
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
	i := lastKind(rs, "start")
	onboarding := i >= 0 && rs[i]["onboard"] == true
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
	if _, err := knowledge.Texts(r.s); problem != "" || err != nil {
		return nil // the gate named the file; a readable store is what Line answers about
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
			if _, err := knowledge.Line(r.s, ref); err != nil {
				out = append(out, fmt.Sprintf("topic %d of `onboard.json`: row %s is no live row of the store: %s", i+1, pyq(ref), onboardDoor))
			}
		}
	}
	return out
}
