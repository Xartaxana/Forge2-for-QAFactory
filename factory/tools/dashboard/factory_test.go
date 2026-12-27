// card: L-609IMT (task t-10932IMT)

package dashboard

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"factory/tools/local"
	"factory/tools/secret_rows"
)

// rows is a stage record: each row is `kind` or `kind,<fields>`, a second apart.
func rows(rs ...string) string {
	out := make([]string, len(rs))
	for i, r := range rs {
		kind, fields, _ := strings.Cut(r, ",")
		out[i] = fmt.Sprintf(`{"at":"2026-12-19T10:00:%02dZ","kind":"%s"%s}`, i, kind, strings.TrimSuffix(","+fields, ","))
	}
	return strings.Join(out, "\n") + "\n"
}

// panel is the n-th tab of the Factory view, 0 is All.
func panel(t *testing.T, html string, n int) string {
	t.Helper()
	parts := strings.Split(section(t, html, "factory"), `<input type="radio"`)
	if len(parts) <= n+1 {
		t.Fatalf("no factory tab %d", n)
	}
	return parts[n+1]
}

// cardsAre is each card of a panel as `label: class value | value`.
func cardsAre(p string) (out []string) {
	for _, m := range regexp.MustCompile(`<div class="card (a\d)(?: long)?"><p class="k">([^<]*)</p>(.*?)</div>`).FindAllStringSubmatch(p, -1) {
		var vs []string
		for _, v := range regexp.MustCompile(`<p class="v"[^>]*>(.*?)</p>`).FindAllStringSubmatch(m[3], -1) {
			vs = append(vs, v[1])
		}
		out = append(out, m[2]+": "+m[1]+" "+strings.Join(vs, " | "))
	}
	return out
}

// linesAre is the last table of a panel, the problems line by line, without the When column.
func linesAre(p string) (out []string) {
	_, table, _ := strings.Cut(p, "<h3>Line by line</h3>")
	for _, tr := range regexp.MustCompile(`<tr><td>.*?</tr>`).FindAllString(table, -1) {
		cells := regexp.MustCompile(`<td[^>]*>(.*?)</td>`).FindAllStringSubmatch(tr, -1)
		var vs []string
		for _, c := range cells[1:] {
			vs = append(vs, regexp.MustCompile(`</?span[^>]*>`).ReplaceAllString(c[1], ""))
		}
		out = append(out, strings.Join(vs, "; "))
	}
	return out
}

// Expected from spec 20261224-factory-page: the Source table, "Not counted twice", Stage (F5), Edges and cards 1-5: each row
// is one record with its counts by hand (returned, let through, not kept, stopped, started again) and its lines newest first.
func TestFactoryRecords(t *testing.T) {
	const s, g = `"stage":"plan","group":0`, `"stage":"do","group":0`
	for _, c := range []struct {
		name, record string
		counts       [5]int
		handins      string
		lines        []string
	}{
		{"each kind", rows("stage_start,"+s, "gate_return,"+s+`,"problems":["r1"]`, "stage_start,"+s+`,"cut":true`, "gate,"+s+`,"problems":["g1"]`,
			"knowledge_dropped,"+`"what":"KN-1","problem":"dropped"`, "debt,"+s+`,"problem":"d1"`, "knowledge_not_written,"+`"reason":"refused","place":"save.json row 2"`,
			"save_note,"+`"what":"facts","reason":"no file"`, "dead_end,"+g+`,"why":"no move"`),
			[5]int{1, 2, 3, 1, 1}, "1 of 2", []string{"do; stopped; no move", "after the stages; not kept; facts: no file",
				"after the stages; not kept; refused (save.json row 2)", "plan; let through with something missing; d1", "plan; not kept; dropped",
				"plan; let through with something missing; g1", "plan; started again; plan", "plan; reason for a return; r1"}},
		{"a plan failed twice let nothing through", rows("stage_start,"+s, "gate_return,"+s+`,"problems":["a"]`, "gate,"+s+`,"problems":["a","b","c"]`, "dead_end,"+s+`,"why":"w"`),
			[5]int{1, 0, 0, 1, 0}, "1 of 2", []string{"plan; stopped; w", "plan; reason for a return; a"}},
		{"stopped while it ran after a gate of its stage", rows("stage_start,"+s, "gate,"+s+`,"problems":["a"]`, "stopped,"+`"why":"w"`),
			[5]int{0, 0, 0, 1, 0}, "0 of 1", []string{"plan; stopped; w"}},
		{"the next stage's stop leaves the gap", rows("stage_start,"+s, "gate,"+s+`,"problems":["a"]`, "stage_start,"+g, "stopped,"+`"why":"w"`),
			[5]int{0, 1, 0, 1, 0}, "0 of 1", []string{"do; stopped; w", "plan; let through with something missing; a"}},
		{"a dropped id is not kept only", rows("gate,"+s+`,"problems":["x","y"]`, "knowledge_dropped,"+`"what":"KN-1","problem":"x"`),
			[5]int{0, 1, 1, 0, 0}, "0 of 1", []string{"plan; not kept; x", "plan; let through with something missing; y"}},
		{"a stage gated again: the last gate speaks, its debts with it", rows("debt,"+s+`,"problem":"a"`, "gate,"+s+`,"problems":["a"]`, "debt,"+s+`,"problem":"lone"`, "gate,"+s+`,"problems":[]`),
			[5]int{0, 1, 0, 0, 0}, "0 of 2", []string{"plan; let through with something missing; lone"}},
		{"returned by the check: a return, no hand-in", rows("gate,"+s+`,"problems":[]`, "check_return,"+s+`,"problems":["r"]`),
			[5]int{1, 0, 0, 0, 0}, "1 of 1", []string{"plan; reason for a return; r"}},
		{"the stop after a dead end and its path note are that stop", rows("dead_end,"+s+`,"why":"w"`, "save_note,"+`"what":"path","reason":"r"`, "stopped,"+s+`,"why":"chose"`),
			[5]int{0, 0, 0, 1, 0}, "", []string{"plan; stopped; w"}},
		{"a retried dead end then a stop is two", rows("dead_end,"+s+`,"why":"w"`, "resumed", "stopped,"+s+`,"why":"chose"`),
			[5]int{0, 0, 0, 2, 0}, "", []string{"plan; stopped; chose", "plan; stopped; w"}},
		{"problems null, empty, missing pass; a text and a number are one each", rows("gate,"+s+`,"problems":null`, "gate,"+g+`,"problems":[]`,
			`gate,"stage":"c","group":0`, `gate,"stage":"d","group":0,"problems":"text"`, `gate,"stage":"e","group":0,"problems":[7]`),
			[5]int{0, 2, 0, 0, 0}, "0 of 5", []string{"e; let through with something missing; 7", "d; let through with something missing; text"}},
		{"two checkers of one stage: each one's gap stands", rows("stage_start,"+s, `gate,"stage":"check","group":1,"problems":["a"]`,
			`stage_start,"stage":"check","group":2`, `gate,"stage":"check","group":2,"problems":[]`),
			[5]int{0, 1, 0, 0, 0}, "0 of 2", []string{"check; let through with something missing; a"}},
		{"a ceiling stop between two checkers leaves checker 1's gap", rows(`stage_start,"stage":"check","group":1`, `gate,"stage":"check","group":1,"problems":["a"]`,
			`dead_end,"stage":"check","why":"c","ceiling":["stages"]`, `resumed,"choice":"go_on","stage":"check"`, `stage_start,"stage":"check","group":2`, `gate,"stage":"check","group":2,"problems":[]`),
			[5]int{0, 1, 0, 1, 0}, "0 of 2", []string{"check; stopped; c", "check; let through with something missing; a"}},
		{"a ceiling that ends a comparison request leaves the gap", rows(`stage_start,"stage":"check","group":1`, `gate,"stage":"check","group":1,"problems":["a"]`,
			`stopped,"stage":"check","why":"c","ceiling":["work_s"]`),
			[5]int{0, 1, 0, 1, 0}, "0 of 1", []string{"check; stopped; c", "check; let through with something missing; a"}},
		{"a stop chosen at the ceiling question leaves the gap and is one stop", rows(`stage_start,"stage":"check","group":1`, `gate,"stage":"check","group":1,"problems":["a"]`,
			`dead_end,"stage":"check","why":"c","ceiling":["stages"]`, `stopped,"stage":"check","why":"chose"`),
			[5]int{0, 1, 0, 1, 0}, "0 of 1", []string{"check; stopped; c", "check; let through with something missing; a"}},
		{"the value of ceiling is not read", rows(`stage_start,"stage":"check","group":1`, `gate,"stage":"check","group":1,"problems":["a"]`,
			`dead_end,"stage":"check","why":"c","ceiling":null`, `resumed,"choice":"go_on","stage":"check"`, `stage_start,"stage":"check","group":2`, `gate,"stage":"check","group":2,"problems":[]`),
			[5]int{0, 1, 0, 1, 0}, "0 of 2", []string{"check; stopped; c", "check; let through with something missing; a"}},
		{"a row of another kind that holds ceiling changes nothing", rows("stage_start,"+s, "gate,"+s+`,"problems":["a"]`, `note,"ceiling":["stages"]`, "dead_end,"+s+`,"why":"w"`),
			[5]int{0, 0, 0, 1, 0}, "0 of 1", []string{"plan; stopped; w"}},
		{"a damaged group is one group, never a crash", rows(`gate,"stage":"c","group":[1],"problems":["a"]`, `gate,"stage":"c","group":[1],"problems":["b"]`),
			[5]int{0, 1, 0, 0, 0}, "0 of 2", []string{"c; let through with something missing; b"}},
		{"a path note with no stop after it is not kept", rows("save_note,"+`"what":"path","reason":"r"`, "done"),
			[5]int{0, 0, 1, 0, 0}, "", []string{"after the stages; not kept; path: r"}},
		{"version 1.0.0", rows("stage_start,"+s, "stage_session,"+s, "gate_return,"+s+`,"problems":["old"]`),
			[5]int{1, 0, 0, 0, 0}, "1 of 1", []string{"plan; reason for a return; old"}},
		{"nothing recorded", rows("start"), [5]int{}, "", nil},
	} {
		p := panel(t, buildPage(t, recordWorld(t, map[string]string{"stages.jsonl": c.record})), 1)
		var want []string
		for i, label := range []string{"Hand-ins returned for rework", "Let through with something missing", "Not kept", "Stopped", "Started again"} {
			class, value := []string{"a2", "a3", "a2", "a3", "a2"}[i], fmt.Sprint(c.counts[i])
			if c.counts[i] == 0 {
				class = "a1"
			}
			if i == 0 && c.handins != "" {
				_, of, _ := strings.Cut(c.handins, " of ") // the hand-ins, and a line a reason
				value += fmt.Sprintf(" | all hand-ins: %s, reasons: %d", of, strings.Count(strings.Join(c.lines, "\n")+"\n", "; reason for a return; "))
			}
			want = append(want, label+": "+class+" "+value)
		}
		if got := cardsAre(p); !slices.Equal(got[:min(5, len(got))], want) || !strings.Contains(p, "Marathon agents</p><p class=\"v\">not measured") {
			t.Errorf("%s: cards %q, want %q", c.name, got, want)
		}
		if got := linesAre(p); !slices.Equal(got, c.lines) {
			t.Errorf("%s: lines %q, want %q", c.name, got, c.lines)
		}
		if ring, none := strings.Contains(p, `aria-label="Quality of the work"`), c.lines == nil; ring == none || strings.Contains(p, "No problems recorded") != none {
			t.Errorf("%s: the ring or the empty words", c.name)
		}
	}
}

// Expected from spec, table 3 and Edges: a reason is the problem with the particular taken out (F7: a field stays), equal
// reasons are one row, most frequent first; the text is escaped, redacted and cut with the whole in the title; no time is
// "unknown" and last; over 200 lines the newest 200 and the rest counted; the ring's part carries its count.
func TestFactoryReasonsAndTexts(t *testing.T) {
	ret := `gate_return,"stage":"p","group":0,"problems":`
	long := strings.Repeat("y", 300)
	s := recordWorld(t, map[string]string{"stages.jsonl": rows(
		ret+`["needs `+"`weight`"+` of target 'Request (page)' in `+"`.light-factory/a.json`"+`: 2 main, found:docs/a.md; way out: fix it"]`,
		ret+`["needs `+"`weight`"+` of target \"Bob's\" in work/b.json: 15 main, found:c; way out: other"]`,
		ret+`["needs `+"`level`"+` of the person's plan"]`,
		ret+`["<script>x</script> `+long+`"]`, ret+`["cites page:team/rules of the wiki"]`) + `{"kind":"dead_end","stage":"p","why":"token=ghp_` + strings.Repeat("a1B2", 9) + `"}` + "\n"})
	pkg, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	if s.Redact, err = secretrows.Load(pkg); err != nil {
		t.Fatal(err)
	}
	p := panel(t, rawPage(t, s), 0)
	for _, want := range []string{
		"needs `weight` of target … in …: … main, found:…</td><td>2</td><td>1</td><td>2026-12-19 10:00</td>",
		"needs `level` of the person&#39;s plan</td><td>1</td>", "&lt;script&gt;", `title="&lt;script&gt;x&lt;/script&gt; ` + long + `"`,
		"<td>unknown</td>", "cites page:\u2026 of the wiki</td>", "<li class=\"a2\"><i></i>reason for a return 5</li>", "<li class=\"s1\"><i></i>stopped 1</li>",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	if got := linesAre(p); len(got) != 6 || !strings.Contains(got[5], "stopped") {
		t.Errorf("a row with no time is not last: %q", got)
	}
	if strings.Contains(p, "<script>") || strings.Contains(p, "ghp_a1B2") {
		t.Error("a text is not escaped or a secret not redacted")
	}
	var kinds []string
	for i := range 201 {
		kinds = append(kinds, ret+`["reason `+string(rune('a'+i%26))+string(rune('a'+i/26))+`"]`)
	}
	p = panel(t, buildPage(t, recordWorld(t, map[string]string{"stages.jsonl": rows(kinds...)})), 1)
	reasons, _, _ := strings.Cut(p, "<h3>Line by line</h3>")
	if n := strings.Count(reasons, "<tr><td"); n != 200 || !strings.Contains(reasons, "1 more, not listed") {
		t.Errorf("%d reasons of 201", n)
	}
	many := rows(ret + `["` + strings.Repeat(`m","`, 204) + `m"]`)
	p = panel(t, buildPage(t, recordWorld(t, map[string]string{"stages.jsonl": many})), 1)
	if n := len(linesAre(p)); n != 200 || !strings.Contains(p, "5 more, not listed") || !strings.Contains(p, "<td>m</td><td>205</td>") {
		t.Errorf("%d lines of 205", n)
	}
}

// Expected from spec, The page and Edges: a tab a request, newest first, project setup by its start row (F9); a torn line
// counts the rows before it and a missing record is unknown, never 0, on the tab and on All; no journal says its words.
func TestFactoryTabsAndUnknown(t *testing.T) {
	setup := rows(`start,"onboard":true`, `gate_return,"stage":"o","group":0,"problems":["a"]`) + "{torn\n"
	s := recordWorld(t, map[string]string{"stages.jsonl": setup}, map[string]string{"stages.jsonl": "", "plan.json": `{"title":"the story"}`})
	stageRecord(t, s, reqB) // an empty record is read whole
	html := buildPage(t, s)
	for _, want := range []string{"LOCAL-1 · project setup</label>", "LOCAL-2 · the story</label>",
		reqA + ": not read whole: line 3 is not a JSON object"} {
		if !strings.Contains(section(t, html, "factory"), want) {
			t.Errorf("the tab lacks %q", want)
		}
	}
	all, setupTab := cardsAre(panel(t, html, 0)), cardsAre(panel(t, html, 2))
	if all[0] != "Hand-ins returned for rework: a2 1 | all hand-ins: 1, reasons: 1 | unknown for requests: 1" || all[1] != "Let through with something missing: a2 unknown | unknown for requests: 1" {
		t.Errorf("All with a torn record: %q", all)
	}
	if setupTab[0] != "Hand-ins returned for rework: a2 1 | all hand-ins: 1, reasons: 1" || setupTab[3] != "Stopped: a2 unknown" || !strings.Contains(panel(t, html, 2), `<p class="note">line 3 is not a JSON object</p>`) {
		t.Errorf("the torn request's tab: %q", setupTab)
	}
	gone := recordWorld(t, map[string]string{"plan.json": tested})
	if err := removeRecord(gone, reqA); err != nil {
		t.Fatal(err)
	}
	html = buildPage(t, gone)
	if strings.Contains(section(t, html, "testing"), "cannot be read") { // a missing file is "not recorded" there
		t.Error("the Testing tab on a missing stage record")
	}
	p := panel(t, html, 1)
	if got := cardsAre(p); got[3] != "Stopped: a2 unknown" || !strings.Contains(p, "free/"+reqA+"/stages.jsonl is missing") || strings.Contains(html, "No problems recorded") {
		t.Errorf("a missing record: %q", got)
	}
	// no readable journal: the note the Testing tab shows, and no count of 0
	if p := panel(t, buildPage(t, recordWorld(t)), 0); !strings.Contains(p, "invalid journal lines") || len(cardsAre(p)) != 0 {
		t.Error("a journal that reads no request")
	}
}

// Expected from spec card 6 (F6): over 80 model requests in one subagent file is a marathon, 80 is not; the longest is named
// by the stage holding most of its requests; no subagent row is "not measured" (TestFactoryRecords).
func TestFactoryMarathon(t *testing.T) {
	files := map[string][]string{"C.jsonl": {human("10:00:00"), model("c1", "10:00:02", "tuA"), model("c2", "10:00:06", "tuB")}}
	for name, n := range map[string]int{"A": 81, "B": 80} {
		var sub []string
		for i := range n {
			sub = append(sub, model(fmt.Sprintf("%s%d", name, i), fmt.Sprintf("10:%02d:%02d", 1+i/60, i%60), ""))
		}
		files["C/subagents/agent-"+name+".jsonl"], files["C/subagents/agent-"+name+".meta.json"] = sub, []string{`{"toolUseId":"tu` + name + `","spawnDepth":1}`}
	}
	s := ratedWorld(t, []string{start("10:00:01", "C", reqA, "LOCAL-1", "named")}, files)
	stageRecord(t, s, reqA, at("10:00:00", "stage_start", "free_check"))
	for n := range 2 {
		got := cardsAre(panel(t, buildPage(t, s), n))
		if len(got) != 6 || got[5] != "Marathon agents: a3 1 | free_check, 81 requests, &lt;$0.01" {
			t.Errorf("tab %d: %q", n, got)
		}
	}
	// agents of the same chat that hold no request of a stage are the person's own (review t-10937IMT F1)
	stageRecord(t, s, reqA, at("10:00:00", "start", ""))
	if got := cardsAre(panel(t, buildPage(t, s), 0)); got[5] != "Marathon agents: a2 not measured" {
		t.Errorf("agents outside every stage: %q", got[5])
	}
	// a subagent whose file is gone stands beside the count
	files["C.jsonl"] = append(files["C.jsonl"], model("c3", "10:00:07", "tuGone"))
	s = ratedWorld(t, []string{start("10:00:01", "C", reqA, "LOCAL-1", "named")}, files)
	stageRecord(t, s, reqA, at("10:00:00", "stage_start", "free_check"))
	if got := cardsAre(panel(t, buildPage(t, s), 0)); !strings.HasPrefix(got[5], "Marathon agents: a3 1 (") {
		t.Errorf("a lost agent file beside the count: %q", got[5])
	}
}

// removeRecord drops a request's stage record.
func removeRecord(s local.Store, id string) error {
	return os.Remove(filepath.Join(s.Work, "free", id, "stages.jsonl"))
}
