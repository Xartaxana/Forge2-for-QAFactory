// card: N3 (project-knowledge spec 20261218, phase 3)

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
		for _, why := range topicProblems(obj(t), len(know)) {
			out = append(out, fmt.Sprintf("topic %d of `%s`: %s", i+1, name, why))
		}
	}
	return append(out, knowledgeRowProblems(root, know, name, "knowledge")...)
}

// topicProblems are one topic's: its id and outcome, then what the outcome needs.
func topicProblems(t map[string]any, rowsInFile int) []string {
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
		}
		return nil
	case "unavailable":
		return need("tried", "what you tried")
	case "not_applicable":
		return need("why", "why the project has no such thing")
	}
	return []string{"`outcome` is done, asked, not_applicable or unavailable"}
}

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
		} else if k, _ := strconv.Atoi(m[2]); m[2] != "" && k > rowsInFile {
			out = append(out, fmt.Sprintf("row %s is outside your `knowledge` list of %d rows", pyq(ref), rowsInFile))
		}
	}
	return out
}

// startRequest is the request text of `free start`: her file, or with --onboard the factory's own onboarding request. Exactly
// one of the two is given. Without --onboard a store with no marker refuses before anything is recorded; a store that cannot
// be read does not: `prepare` of the executable already said so once, and acting is never hindered (F15).
func startRequest(s local.Store, a map[string]string) (text string, onboard bool, err error) {
	if (a["request-file"] == "") == (a["onboard"] == "") {
		return "", false, local.Usage("give exactly one of --request-file <file> and --onboard", Usage)
	}
	if a["onboard"] != "" {
		items, err := rows.ReadAssignments(s.Package)
		if err != nil {
			return "", false, err
		}
		m := &maker{items: items}
		text = m.part("part_onboard_request", "", nil)
		return text, true, m.err
	}
	if task, err := knowledge.Onboarded(s); err == nil && task == "" {
		return "", false, fmt.Errorf("free: the factory gets to know a project once before its first request, and this project has not had it; run factory free start --onboard and do what it prints, then start this request again with the same request file")
	}
	text, err = readRequestFile(a["request-file"])
	return text, false, err
}

// onboardRoute is why a plan's route does not fit the request (T1): the onboarding request takes only the onboarding's routes,
// and no other request takes them. The routes are the `runs_on` of the rows that carry `onboarding` (data, no name in code).
func (r *runner) onboardRoute(route string) string {
	var only []string
	for _, st := range r.table {
		if st.Onboarding {
			only = append(only, st.RunsOn...)
		}
	}
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return ""
	}
	i := lastKind(rs, "start")
	onboarding := i >= 0 && rs[i]["onboard"] == true
	switch in := slices.Contains(only, route); {
	case onboarding && !in:
		return "this request is the onboarding: its route is " + strings.Join(only, " or ")
	case !onboarding && in:
		return fmt.Sprintf("route %s is only the onboarding's (factory free start --onboard)", route)
	}
	return ""
}
