// card: L-467LOQ (node N4c)

package free

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/rows"
	"factory/tools/testpkg"
)

// expected is the brief the runner renders for the same record: the stage's performer row over its slots.
func expected(t *testing.T, s local.Store, rec Record, stage string, k int) string {
	t.Helper()
	items := testpkg.Ok(rows.ReadAssignments(s.Package))(t)
	plan, problem := readPlan(s.Project, rec.Dir)
	if stage == "free_plan" {
		plan, problem = Plan{}, ""
	}
	if problem != "" {
		t.Fatal(problem)
	}
	vals, err := slots(s, rec, stageOf(t, stage), &plan, k)
	row, _ := rows.FindAssignment(items, "performer", stage)
	text, err2 := rows.RenderBrief(row.Text, vals)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	text = strings.TrimRight(text, "\n") + "\n\n" + render(t, items, "part_safety", map[string]string{"task": rec.Rel}) + "\n\n" + render(t, items, "part_factory", map[string]string{"task_id": rec.ID})
	if rs := testpkg.Ok(readRows(s, rec))(t); str(rs[0]["mode"]) != "live" || slices.Contains(kinds(rs), "unattended") { // no part_ask while nobody is asked (NQ), read here from the rows' own words
		return text
	}
	return strings.TrimRight(text, "\n") + "\n\n" + render(t, items, "part_ask", map[string]string{"task_id": rec.ID, "places": "none yet"})
}

// Expected from: part B N4c tests and part C's N4c delta: each `next` writes the next row's brief, prints part_next_led naming
// it and gates it; a checker's reply is asked for before its gate (and so before the last stage); at `done` the line on how the
// stages were run; the savers ran at their points (P-NS4).
func TestNextWalksTheRoute(t *testing.T) {
	t.Parallel()
	{
		s, _ := host(t, "happy")
		items := testpkg.Ok(rows.ReadAssignments(s.Package))(t)
		rec, _ := begin(t, s)
		var rs []Row
		for n, step := range []struct {
			stage string
			k     int
		}{{"free_plan", 0}, {"free_execute", 0}, {"free_check", 1}, {"free_check", 2}, {"free_final", 0}} {
			if n == 4 { // the last stage waits for every checker page's reply, whatever the gates before it said
				said := filepath.Join(rec.Dir, "checks/1.said.md")
				testpkg.Must(t, os.Rename(said, said+".aside"))
				if _, err := say(t, s, "next", "--task", rec.ID); err == nil || !strings.Contains(err.Error(), "--checker 1 --page 1") {
					t.Fatalf("the last stage with a reply missing: %v", err)
				}
				testpkg.Must(t, os.Rename(said+".aside", said))
			}
			if out, err := turn(t, s, rec); err != nil {
				t.Fatal(err)
			} else if file := fmt.Sprintf("briefs/%d-%s.md", n+1, step.stage); !strings.Contains(out, render(t, items, "part_next_led", map[string]string{"brief": rec.Rel + "/" + file, "task_id": rec.ID})) {
				t.Fatalf("%s: %q", file, out)
			} else if got := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, file)))(t); string(got) != expected(t, s, rec, step.stage, step.k) {
				t.Fatalf("%s is not the stage's brief", file)
			} else if strings.Contains(out, fmt.Sprintf("free said --task %s --checker %d --page 1", rec.ID, step.k)) != (step.k > 0) { // both live walks of 22.12.2026 ran next first
				t.Fatalf("the command for a checker's reply: %q", out)
			}
			if step.k > 0 {
				before := testpkg.Ok(readRows(s, rec))(t)
				if _, err := say(t, s, "next", "--task", rec.ID); err == nil || !strings.Contains(err.Error(), fmt.Sprintf("--checker %d --page 1", step.k)) {
					t.Fatalf("a checker with no reply: %v", err)
				} else if after := testpkg.Ok(readRows(s, rec))(t); len(after) != len(before) {
					t.Fatal("a refusal wrote a row")
				}
				if err := reply(t, s, rec, step.k, 1, "checked"); err != nil {
					t.Fatal(err)
				}
				// Expected from: spec 20261222-duplicates-merge M1 row 1: page 0 is refused and the replies stay.
				said := filepath.Join(rec.Dir, fmt.Sprintf("checks/%d.said.md", step.k))
				kept := testpkg.Ok(os.ReadFile(said))(t)
				if err := reply(t, s, rec, step.k, 0, "x"); err == nil || !strings.Contains(err.Error(), "page 0 is not in the plan") || !bytes.Equal(testpkg.Ok(os.ReadFile(said))(t), kept) {
					t.Fatalf("page 0: %v", err)
				}
			}
		}
		out, err := turn(t, s, rec)
		rs = testpkg.Ok(readRows(s, rec))(t)
		ks, g := kinds(rs), slices.Index(kinds(rs), "gate")
		if err != nil || kindOf(rs[len(rs)-1]) != "done" || !strings.Contains(out, render(t, items, "part_done_led", nil)) ||
			!(g < slices.Index(ks, "doubted") && slices.Index(ks, "doubted") < g+slices.Index(ks[g:], "stage_start")) || slices.Index(ks, "saved") > slices.Index(ks, "done") || count(rs, "saved") != 1 {
			t.Errorf("end: %v, err %v\n%s", ks, err, out)
		}
	}
}

// Expected from: spec 20261229-factory-defects-a N1, edges 1-3: refused, the value not printed, nothing written; the way on is taken.
func TestReplyWithASecretIsRefused(t *testing.T) {
	t.Parallel()
	s, _ := host(t, "happy")
	rec := staged(t, s, "live", Row{"kind": "stage_start", "stage": "free_check", "group": 1, "page": 1}, Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 1, "brief": "b.md"})
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "plan.json"), []byte(`{"checks":[{"pages":["p1"]}]}`), 0o600))
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "q.md"), []byte("Raise?"), 0o600))
	testpkg.Ok(say(t, s, "ask", "--task", rec.ID, "--blocks", "x", "--file", filepath.Join(rec.Dir, "q.md")))(t)
	bad, _ := host(t, "planbad")
	stopped, _ := drive(t, bad, "live")
	for _, c := range []struct {
		s    local.Store
		args []string
	}{
		{s, []string{"said", "--task", rec.ID, "--question", "1"}},
		{s, []string{"said", "--task", rec.ID, "--checker", "1", "--page", "1"}},
		{bad, []string{"resume", "--task", stopped.ID, "--choice", "retry"}},
	} {
		before := testpkg.Snapshot(t, c.s.Work)
		for text, want := range map[string]string{"fine\nuse sk-SECRET1": "(first at line 2); nothing was recorded", "\xff\xfe": "save the file as UTF-8"} {
			if _, err := say(t, c.s, append(c.args, "--file", wordsFile(t, text))...); err == nil || !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), "sk-SECRET1") || !maps.Equal(testpkg.Snapshot(t, c.s.Work), before) {
				t.Errorf("%v %q: %v", c.args, text, err)
			}
		}
		if _, err := say(t, c.s, append(c.args, "--file", wordsFile(t, "the test user's password, in the team vault"))...); err != nil {
			t.Errorf("%v: the way on: %v", c.args, err)
		}
	}
	// B10, edge 18: a request is refused as a reply is; the line is the file's own, also where the onboarding's text stands before it.
	before := testpkg.Snapshot(t, s.Work)
	for i, args := range [][]string{{"start", "--onboard"}, {"start"}} {
		if i == 1 { // an ordinary start asks for the onboarding first
			testpkg.Must(t, knowledge.MarkOnboarded(s, rec.ID))
			before = testpkg.Snapshot(t, s.Work)
		}
		if _, err := say(t, s, append(args, "--request-file", wordsFile(t, "fine\nuse sk-SECRET1"))...); err == nil || !strings.Contains(err.Error(), "free: the request: secret detected: mask the value before recording it (first at line 2); nothing was recorded") || !maps.Equal(testpkg.Snapshot(t, s.Work), before) {
			t.Errorf("%v: %v", args, err)
		}
	}
}

// Expected from: part B N4c tests (`said` keeps one block per page; empty and > 1 MiB refused; at the cap accepted,
// edges) and A 2's feed_next: a checker's pages one per `next`, the page's brief is the first brief, the replies so far and the page.
func TestNextPagesAndSaid(t *testing.T) {
	t.Parallel()
	s, _ := host(t, "pages3")
	rec, _ := begin(t, s)
	for range 3 {
		if _, err := turn(t, s, rec); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct{ text, want string }{{"", "empty"}, {strings.Repeat("x", maxRecord+1), "over"}} {
		if err := reply(t, s, rec, 1, 1, c.text); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("reply %q...: %v", c.text[:min(3, len(c.text))], err)
		}
	}
	if err := reply(t, s, rec, 1, 1, "### Checker 1 after page report\n\nquoted"); err == nil || !strings.Contains(err.Error(), "heading of checker 1 page report") {
		t.Errorf("a reply holding a later page's heading: %v", err)
	}
	if err := reply(t, s, rec, 1, 1, "checked 1"); err != nil {
		t.Fatal(err)
	}
	if out, err := turn(t, s, rec); err != nil || !strings.Contains(out, "free said --task "+rec.ID+" --checker 1 --page 2") ||
		!strings.Contains(out, render(t, testpkg.Ok(rows.ReadAssignments(s.Package))(t), "part_next_same", map[string]string{"brief": rec.Rel + "/briefs/4-free_check.md", "task_id": rec.ID, "stage": stageOf(t, "free_check").Label})) {
		t.Fatalf("page 2's print: %v %q", err, out)
	}
	items := testpkg.Ok(rows.ReadAssignments(s.Package))(t)
	part := func(kind, stage string, slots map[string]string) string {
		row, _ := rows.FindAssignment(items, kind, stage)
		return testpkg.Ok(rows.RenderBrief(row.Text, slots))(t)
	}
	head := func(pg string) string {
		return part("part_said_header", "free_final", map[string]string{"id": "1", "pg": pg})
	}
	page := part("feed_next", "free_check", map[string]string{"n": "2", "of": "3", "pg": "report", "text": string(testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "pages/report.md")))(t)), "task": rec.Rel, "id": "1"})
	want := expected(t, s, rec, "free_check", 1) + "\n\n" + head("levels") + "checked 1\n\n" + page
	if got := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "briefs/4-free_check.md")))(t); string(got) != want {
		t.Errorf("page 2's brief:\n%s\nwant\n%s", got, want)
	}
	// the plan cut under the page in flight, then its checkers gone: refused with both doors, and put back it goes on
	file := filepath.Join(rec.Dir, "plan.json")
	plan := testpkg.Ok(os.ReadFile(file))(t)
	var doc map[string]any
	testpkg.Must(t, json.Unmarshal(plan, &doc))
	first := doc["checks"].([]any)[0].(map[string]any)
	first["pages"] = first["pages"].([]any)[:1]
	for _, checks := range []any{doc["checks"], []any{}} {
		doc["checks"] = checks
		testpkg.Must(t, os.WriteFile(file, testpkg.Ok(json.Marshal(doc))(t), 0o600))
		_, err := turn(t, s, rec)
		for _, want := range []string{"no longer holds checker 1 page 2", rec.Rel + "/briefs/4-free_check.md", "factory free resume --task " + rec.ID + " --choice stop"} {
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("a shrunk plan: %v, want %q", err, want)
			}
		}
	}
	testpkg.Must(t, os.WriteFile(file, plan, 0o600))
	if err := reply(t, s, rec, 1, 2, "as "+head("levels")+"says"); err != nil {
		t.Errorf("an earlier page's heading is taken: %v", err)
	}
	if err := reply(t, s, rec, 1, 2, "checked 1"); err != nil {
		t.Fatal(err)
	}
	if got := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "checks/1.said.md")))(t); string(got) != head("levels")+"checked 1\n\n"+head("report")+"checked 1\n" {
		t.Errorf("the said blocks:\n%s", got)
	}
	if err := reply(t, s, rec, 1, 1, "x\n"+head("report")); err == nil || !strings.Contains(err.Error(), "heading of checker 1 page report") {
		t.Errorf("page 1 again, quoting a page that has its reply: %v", err)
	}
	// review t-10811IMT F1: an answer turn stands at the last page, whose reply is recorded: it asks for none.
	testpkg.Ok(turn(t, s, rec))(t)
	q := filepath.Join(rec.Dir, "q.md")
	testpkg.Must(t, os.WriteFile(q, []byte("Which route?"), 0o600))
	testpkg.Ok(say(t, s, "ask", "--task", rec.ID, "--blocks", "x", "--file", q))(t)
	testpkg.Must(t, reply(t, s, rec, 1, 3, "checked 3"))
	testpkg.Ok(turn(t, s, rec))(t)
	saidQ(t, s, rec, 1, "the flow")
	if out, err := turn(t, s, rec); err != nil || !strings.Contains(out, "Brief: ") || strings.Contains(out, "free said --task") {
		t.Errorf("a checker's answer turn: %v %q", err, out)
	}
}

// Expected from: review L-489LOQ F2: a said file pageText cannot read (here over the record bound) is named, never fed to the
// next page as an empty block. Called directly: needSaid or writeSaid reads that file first and refuses it.
func TestPageTextNamesAnUnreadableSaidFile(t *testing.T) {
	s := fixture(t, "")
	rec := staged(t, s, "live")
	for name, size := range map[string]int{"pages/p2.md": 3, "checks/1.said.md": maxRecord + 1} {
		testpkg.Must(t, os.MkdirAll(filepath.Dir(filepath.Join(rec.Dir, name)), 0o700))
		testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, name), []byte(strings.Repeat("x", size)), 0o600))
	}
	table := shipped(t)
	i := slices.IndexFunc(table, func(st rows.FreeStage) bool { return st.ID == "free_check" })
	r := &runner{s: s, rec: rec, items: testpkg.Ok(rows.ReadAssignments(s.Package))(t), plan: &Plan{Checks: []Check{{Pages: []string{"p1", "p2"}}}}}
	if _, err := r.pageText(table[i], 1, "the first brief", 2); err == nil || !strings.Contains(err.Error(), rec.Rel+"/checks/1.said.md") {
		t.Errorf("unreadable said file: %v", err)
	}
}

// Expected from: part B N4c tests (T1 failing twice -> part_dead_end "planning", resume retry -> the planner's brief again, comparison
// -> stopped, a T2 failure twice -> a debt) and N4a's one return; part C's [KN-999] row (dropped, no dead end).
func TestNextReturnsOnceThenDeadEndsDebtsAndDrops(t *testing.T) {
	for _, c := range []struct {
		name, mode, stub, last string
		turns                  int // the stage, its gate's one return, the gate again (the debt's, drop's and dead end's turn); the debt's stage comes after T1's
	}{{"dead end", "live", "planbad", "dead_end", 3}, {"comparison", "comparison", "planbad", "stopped", 3}, {"debt", "live", "nowork", "debt", 5}, {"dropped", "live", "happy", "knowledge_dropped", 3}, {"answer", "live", "answer", "done", 2}} {
		s, _ := host(t, c.stub)
		if c.name == "dropped" {
			added(t, s, "the login page is slow")
			patched(t, s, "happy", `\"risks\":`, `\"knowledge\": [\"KN-999\"], \"risks\":`)
		}
		t.Setenv("FACTORY_MODE", c.mode)
		rec, _ := begin(t, s)
		items := testpkg.Ok(rows.ReadAssignments(s.Package))(t)
		var out string
		for range c.turns {
			var err error
			if out, err = turn(t, s, rec); err != nil {
				t.Fatal(err)
			}
		}
		rs := testpkg.Ok(readRows(s, rec))(t)
		last := rs[len(rs)-1]
		question := render(t, items, "part_dead_end", map[string]string{"step": "planning", "why": str(last["why"]), "task": rec.Rel, "task_id": rec.ID})
		if count(rs, c.last) == 0 || count(rs, "dead_end") != btoi(c.name == "dead end") || strings.Contains(out, "factory free resume") != (c.name == "dead end") || c.name == "dead end" && !strings.Contains(out, question) {
			t.Errorf("%s: %v\n%s", c.name, kinds(rs), out)
		}
		if _, err := os.Stat(filepath.Join(rec.Dir, "briefs/2-free_plan.md")); c.name == "answer" && (err == nil || !strings.Contains(out, render(t, items, "part_done_led", nil))) {
			t.Errorf("answer route: no stage after T1, the done line: %v\n%s", err, out)
		}
		if c.name == "debt" && !slices.ContainsFunc(kindRows(rs, "debt"), func(r Row) bool { return r["stage"] == "free_execute" }) {
			t.Errorf("the debt is the executor's: %v", rs)
		}
		if c.name != "dead end" {
			continue
		}
		first := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "briefs/1-free_plan.md")))(t)
		if out, err := say(t, s, "resume", "--task", rec.ID, "--choice", "retry"); err != nil {
			t.Fatal(out, err)
		}
		for range 3 { // the planner's brief again; then its return and its second failure, whose why is the retry's own
			testpkg.Ok(turn(t, s, rec))(t)
		}
		again := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "briefs/3-free_plan.md")))(t)
		// the return after the retry keeps its own row: returnKept stops at the last stage_start (review finding 4)
		if rs = testpkg.Ok(readRows(s, rec))(t); count(rs, "gate_return") != 2 {
			t.Errorf("returns kept: %d", count(rs, "gate_return"))
		}
		if string(again) != string(first) || str(rs[len(rs)-1]["why"]) != render(t, items, "part_why_retry", nil) {
			t.Errorf("retry: brief again %v, last %v", string(again) == string(first), rs[len(rs)-1])
		}
	}
}

// Expected from: W-632LOQ (the plan is the minimum: each listed target has an account) and the T2/T3 leftover rule of spec
// 20261217-whole-scope-look r2 (E6, test 4): a plan that lists a target the account omits is returned once, then a debt each (verdict t-10428LOQ: per stage, T2 and T3 each)
// naming it, never a dead end.
func TestNextReturnsOnceThenDebtsAnOmittedTarget(t *testing.T) {
	t.Parallel()
	s, _ := host(t, "happy")
	patched(t, s, "happy", `\"weight\": \"main\"}`, `\"weight\": \"main\"}, {\"name\": \"the sign-up page\", \"weight\": \"ordinary\"}`)
	rec, _ := begin(t, s)
	var rs []Row
	backs := 0
	for i := 0; i < 16 && (len(rs) == 0 || kindOf(rs[len(rs)-1]) != "done"); i++ {
		if out, err := turn(t, s, rec); err == nil {
			// review t-10810IMT R1: a returned checker's reply is recorded already; a second one would replace it.
			now := testpkg.Ok(readRows(s, rec))(t)
			if start := now[lastKind(now, "stage_start")]; strings.Contains(out, "Brief: ") && start["returned"] == true && num(start, "group") > 0 {
				if backs++; strings.Contains(out, "free said --task") {
					t.Errorf("a returned checker is asked for its reply again: %q", out)
				}
			}
		} else {
			k := strings.Index(err.Error(), "--checker ")
			if k < 0 {
				t.Fatal(err)
			}
			testpkg.Must(t, reply(t, s, rec, int(err.Error()[k+len("--checker ")]-'0'), 1, "checked"))
		}
		rs = testpkg.Ok(readRows(s, rec))(t)
	}
	debts := map[string]int{}
	for _, r := range kindRows(rs, "debt") {
		debts[str(r["stage"])] += btoi(strings.Contains(str(r["line"]), "'the sign-up page'"))
	}
	back := slices.IndexFunc(kindRows(rs, "stage_start"), func(r Row) bool {
		b, err := os.ReadFile(filepath.Join(rec.Dir, str(r["brief"])))
		if err != nil {
			t.Error(err)
		}
		return r["returned"] == true && strings.Contains(string(b), "'the sign-up page'")
	})
	if backs == 0 || debts["free_execute"] < 1 || debts["free_check"] < 1 || back < 0 || count(rs, "dead_end") != 0 {
		t.Errorf("debts naming the target %v, a return naming it at %d, dead ends %d: %v", debts, back, count(rs, "dead_end"), kinds(rs))
	}
}

// Expected from: RULES Universality and spec F6: `next` over a T1 gate row with form problems ends in T1's dead end and hands no
// later stage.
func TestNextOverAFailingGate(t *testing.T) {
	t.Parallel()
	s, _ := host(t, "planbad")
	rec := staged(t, s, "live", Row{"kind": "gate", "stage": "free_plan", "group": 0, "problems": []string{"p"}})
	if _, err := turn(t, s, rec); err != nil {
		t.Fatal(err)
	}
	rs := testpkg.Ok(readRows(s, rec))(t)
	if last := rs[len(rs)-1]; kindOf(last) != "dead_end" || last["stage"] != "free_plan" || count(rs, "stage_start") != 0 {
		t.Errorf("over the gate: %v", kinds(rs))
	}
}

// Expected from: spec 20261218 test 12 (L-498LOQ 1b): after `retry` over T1's failing gate `next` hands T1 again, not the stage
// after the gate.
func TestNextAfterARetryOfAFailingGate(t *testing.T) {
	t.Parallel()
	s, _ := host(t, "happy")
	rec := staged(t, s, "live", Row{"kind": "gate", "stage": "free_plan", "group": 0, "problems": []string{"p"}}, Row{"kind": "dead_end", "stage": "free_plan", "choices": []string{"retry", "stop"}})
	testpkg.Ok(say(t, s, "resume", "--task", rec.ID, "--choice", "retry"))(t)
	if _, err := turn(t, s, rec); err != nil {
		t.Fatal(err)
	}
	rs := testpkg.Ok(readRows(s, rec))(t)
	if last := rs[lastKind(rs, "stage_start")]; last["stage"] != "free_plan" || str(last["brief"]) == "" {
		t.Errorf("handed: %v", last)
	}
}

// Expected from: W-653LOQ, the agent's road: the first `next` of an onboarding request hands the onboarding stage's brief, not the
// planner's, and a plan file is never asked for.
func TestNextOnboardingHandsTheExecutorFirst(t *testing.T) {
	t.Parallel()
	s, _ := host(t, "happy")
	rec := onboarding(t, s)
	out := testpkg.Ok(say(t, s, "next", "--task", rec.ID))(t)
	rs := testpkg.Ok(readRows(s, rec))(t)
	if got := rs[lastKind(rs, "stage_start")]["stage"]; got != "free_onboard" || !strings.Contains(out, "briefs/1-free_onboard.md") {
		t.Errorf("first stage %v\n%s", got, out)
	}
	// The return: its second `next` reads no plan file either (F2), and the onboarding is done without a planner's stage.
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "onboard.json"), []byte(`{"topics":[{"id":"stands","outcome":"not_applicable","why":"none"}],"knowledge":[]}`), 0o600))
	out = testpkg.Ok(say(t, s, "next", "--task", rec.ID))(t)
	rs = testpkg.Ok(readRows(s, rec))(t)
	if kindOf(rs[len(rs)-1]) != "done" || slices.ContainsFunc(rs, func(r Row) bool { return kindOf(r) == "stage_start" && r["stage"] == "free_plan" }) {
		t.Errorf("after the return: %v\n%s", kinds(rs), out)
	}
}

// Expected from: plan 20261222 16 item 1: a request version 1.0.0's runner led (its rows as that version wrote them: a last
// state row `running`, or a stage_start with no `brief`) is refused by `next`, `said`, `ask` and a resume other than `stop`,
// with the one line and no row written; `status` prints the line; `stop` ends it. One the agent led in 1.0.0 goes on.
func TestRunnerLedRequestOnlyStops(t *testing.T) {
	t.Parallel()
	launched := Row{"kind": "road", "road": "launched"}
	start := Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 1}
	running := Row{"kind": "running", "claim": "c"}
	for name, more := range map[string][]Row{
		"running":  {launched, running, start},
		"claimed":  {launched, running},
		"waiting":  {launched, running, start, {"kind": "waiting", "stage": "free_plan", "open": []int{1}}},
		"dead end": {launched, running, start, {"kind": "dead", "stage": "free_plan", "group": 0}, {"kind": "dead_end", "stage": "free_plan", "choices": []string{"retry", "without", "stop"}, "question": "Answer: --choice without"}},
	} {
		s, _ := host(t, "happy")
		rec := staged(t, s, "live", more...)
		testpkg.Must(t, os.MkdirAll(filepath.Join(rec.Dir, "questions"), 0o700))
		testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "questions/1.json"), []byte(`{"id":1,"stage":"free_plan","blocks":"b","text":"Which?"}`), 0o600))
		items := testpkg.Ok(rows.ReadAssignments(s.Package))(t)
		line := strings.TrimSuffix(render(t, items, "part_old_runner", map[string]string{"record": rec.Rel, "task_id": rec.ID}), "\n")
		before := sum(t, rec, s)
		for _, args := range [][]string{{"next"}, {"said", "--question", "1"}, {"said", "--checker", "1", "--page", "1"}, {"ask", "--blocks", "x", "--file", "q.md"}, {"resume", "--choice", "retry"}, {"resume", "--choice", "without"}} {
			if _, err := say(t, s, append(args, "--task", rec.ID)...); err == nil || err.Error() != "free: "+line {
				t.Errorf("%s %v: %v", name, args, err)
			}
		}
		out, err := say(t, s, "status", "--task", rec.ID)
		if err != nil || !strings.Contains(out, line) || strings.Contains(out, "free said") || strings.Contains(out, "free next") || strings.Contains(out, "--choice without") || sum(t, rec, s) != before {
			t.Errorf("%s status: %v\n%s", name, err, out)
		}
		if out, err := say(t, s, "resume", "--task", rec.ID, "--choice", "stop"); err != nil || !strings.Contains(out, "state: stopped") {
			t.Errorf("%s stop: %v\n%s", name, err, out)
		}
	}
	// an old dead end the agent led, its row listing `without`: retry or stop answers it, `without` is refused (plan 16.5)
	s, _ := host(t, "happy")
	rec := staged(t, s, "live", Row{"kind": "road", "road": "solo"}, Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 1, "brief": "briefs/1-free_plan.md"}, Row{"kind": "dead_end", "stage": "free_plan", "choices": []string{"retry", "without", "stop"}})
	if _, err := say(t, s, "next", "--task", rec.ID); err == nil || !strings.Contains(err.Error(), "--choice <retry|stop>") {
		t.Errorf("next at a dead end: %v", err)
	}
	before := sum(t, rec, s)
	if _, err := say(t, s, "resume", "--task", rec.ID, "--choice", "without"); err == nil || !strings.Contains(err.Error(), "retry, stop") || sum(t, rec, s) != before {
		t.Errorf("without at an old dead end: %v", err)
	}
	testpkg.Ok(say(t, s, "resume", "--task", rec.ID, "--choice", "retry"))(t)
	if out, err := say(t, s, "next", "--task", rec.ID); err != nil || !strings.Contains(out, "briefs/2-free_plan.md") {
		t.Errorf("a led request of 1.0.0: %v\n%s", err, out)
	}
}

// Expected from: plan 20261222 1.2 edge 4: the two verbs that left answer one line naming the command to use, exit 2, whatever
// flags follow.
func TestGoneVerbsNameNext(t *testing.T) {
	for _, args := range [][]string{{"run", "--task", "x"}, {"wait", "--task", "x", "--cap", "5"}, {"wait", "--bogus"}} {
		err := CheckArgs(args)
		var coded interface{ ExitCode() int }
		if err == nil || err.Error() != "the factory no longer runs stages by itself; go on with the request: factory free next --task <id>" || !errors.As(err, &coded) || coded.ExitCode() != 2 {
			t.Errorf("%v: %v", args, err)
		}
	}
}

// cutStages are the five kinds of step with their record file as the spec names it (draft 20261223-cut-requests 2.1); turns is
// how many stages of the happy world run before it.
var cutStages = []struct {
	stage, file string
	turns, k    int
}{{"free_plan", "plan.json", 0, 0}, {"free_execute", "work.json", 1, 0}, {"free_check", "checks/1.md", 2, 1}, {"free_final", "save.json", 4, 0}, {"free_onboard", "onboard.json", 0, 0}}

// handedOnly drives a happy world until `next` has handed the stage, runs nobody for it, and gives a checker's reply.
func handedOnly(t *testing.T, stage string, turns, k int) (local.Store, Record) {
	t.Helper()
	s, _ := host(t, "happy")
	var rec Record
	if stage == "free_onboard" {
		rec = onboarding(t, s)
	} else {
		rec, _ = begin(t, s)
	}
	for range turns {
		if m := saidDoor.FindStringSubmatch(testpkg.Ok(turn(t, s, rec))(t)); m != nil {
			testpkg.Must(t, reply(t, s, rec, testpkg.Ok(strconv.Atoi(m[1]))(t), 1, "checked"))
		}
	}
	testpkg.Ok(say(t, s, "next", "--task", rec.ID))(t)
	if k > 0 {
		testpkg.Must(t, reply(t, s, rec, k, 1, "checked"))
	}
	return s, rec
}

// lastBrief is the last stage_start row and the bytes of its brief.
func lastBrief(t *testing.T, s local.Store, rec Record) (Row, string) {
	t.Helper()
	rs := testpkg.Ok(readRows(s, rec))(t)
	row := rs[lastKind(rs, "stage_start")]
	return row, string(testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, str(row["brief"]))))(t))
}

func partCut(t *testing.T, s local.Store, rec Record) string {
	t.Helper()
	return render(t, testpkg.Ok(rows.ReadAssignments(s.Package))(t), "part_cut", map[string]string{"task": rec.Rel})
}

// Expected from: spec 20261223-cut-requests 2.2, 2.7 test 1 and the owner's word W-732IMT: a step with no record file is handed
// again once, with no return spent; the second absence is the one return, the third the debt (the plan: the dead end).
func TestCutStepIsHandedOnceMore(t *testing.T) {
	t.Parallel()
	for _, c := range cutStages {
		t.Run(c.stage, func(t *testing.T) {
			t.Parallel()
			s, rec := handedOnly(t, c.stage, c.turns, c.k)
			_, first := lastBrief(t, s, rec)
			out := testpkg.Ok(say(t, s, "next", "--task", rec.ID))(t)
			row, got := lastBrief(t, s, rec)
			rs := testpkg.Ok(readRows(s, rec))(t)
			files := testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "return", "*.json")))(t)
			door := render(t, testpkg.Ok(rows.ReadAssignments(s.Package))(t), "part_next_same", map[string]string{"brief": rec.Rel + "/" + str(row["brief"]), "task_id": rec.ID, "stage": stageOf(t, c.stage).Label})
			warn := render(t, testpkg.Ok(rows.ReadAssignments(s.Package))(t), "part_cut_door", nil)
			if row["cut"] != true || row["stage"] != c.stage || got != first+"\n\n"+partCut(t, s, rec) || out != warn+door || count(rs, "gate_return")+len(files) != 0 {
				t.Fatalf("the cut hand-out: %v, returns %d\n%s\n%s", row, count(rs, "gate_return"), out, got)
			}
			back := testpkg.Ok(say(t, s, "next", "--task", rec.ID))(t)
			if rs = testpkg.Ok(readRows(s, rec))(t); count(rs, "gate_return") != 1 || strings.Contains(back, warn) {
				t.Fatalf("the second absence: %v", kinds(rs))
			}
			testpkg.Ok(say(t, s, "next", "--task", rec.ID))(t)
			rs = testpkg.Ok(readRows(s, rec))(t)
			// the world has no git, so the exit check writes a debt of its own: the step's debt is the one naming its file
			debts := slices.DeleteFunc(kindRows(rs, "debt"), func(r Row) bool { return r["stage"] != c.stage || !strings.Contains(str(r["line"]), c.file) })
			plan := c.stage == "free_plan"
			if count(rs, "gate_return") != 1 || len(debts) != btoi(!plan) || count(rs, "dead_end") != btoi(plan) {
				t.Errorf("the third absence: debts %v, %v", debts, kinds(rs))
			}
		})
	}
}

// Expected from: spec 2.2 and the dispatch's edges: a file that is there and bad (empty, not JSON, over the bound, a folder) is
// today's return at once, and so is a step whose old brief is gone (plan review t-10872IMT, lines that can be dropped).
func TestBadRecordFileIsReturnedAtOnce(t *testing.T) {
	t.Parallel()
	c := cutStages[1] // free_execute: handCut reads the file by one road for every stage
	for name, body := range map[string]string{"empty": "", "not JSON": "{", "over the bound": strings.Repeat("x", maxRecord+1), "a folder": "", "brief gone": ""} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s, rec := handedOnly(t, c.stage, c.turns, c.k)
			file := filepath.Join(rec.Dir, c.file)
			testpkg.Must(t, os.MkdirAll(filepath.Dir(file), 0o700))
			switch name {
			case "a folder":
				testpkg.Must(t, os.Mkdir(file, 0o700))
			case "brief gone":
				row, _ := lastBrief(t, s, rec)
				testpkg.Must(t, os.Remove(filepath.Join(rec.Dir, str(row["brief"]))))
			default:
				testpkg.Must(t, os.WriteFile(file, []byte(body), 0o600))
			}
			testpkg.Ok(say(t, s, "next", "--task", rec.ID))(t)
			rs := testpkg.Ok(readRows(s, rec))(t)
			if count(rs, "gate_return") != 1 || slices.ContainsFunc(rs, func(r Row) bool { return r["cut"] != nil }) {
				t.Errorf("not today's return: %v", kinds(rs))
			}
		})
	}
}

// Expected from: spec 2.2 ("why after asked") and 2.7 test 3: a cut answer turn keeps the person's words; in comparison the
// question is carried and the cut step is handed the same way.
func TestCutAfterAQuestion(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"live", "comparison"} {
		s, _ := host(t, "happy")
		rec := setup(t, s, mode)
		warn := render(t, testpkg.Ok(rows.ReadAssignments(s.Package))(t), "part_cut_door", nil)
		handed := testpkg.Ok(say(t, s, "next", "--task", rec.ID))(t) // a first hand-out, then the answer turn: no warning
		q := filepath.Join(rec.Dir, "q.md")
		testpkg.Must(t, os.WriteFile(q, []byte("Which route?"), 0o600))
		testpkg.Ok(say(t, s, "ask", "--task", rec.ID, "--blocks", "x", "--file", q))(t)
		if mode == "live" {
			testpkg.Ok(say(t, s, "next", "--task", rec.ID))(t) // parks
			saidQ(t, s, rec, 1, "the flow, not the page")
			handed += testpkg.Ok(say(t, s, "next", "--task", rec.ID))(t) // the answer turn
		}
		_, before := lastBrief(t, s, rec)
		testpkg.Ok(say(t, s, "next", "--task", rec.ID))(t)
		row, got := lastBrief(t, s, rec)
		if row["cut"] != true || got != before+"\n\n"+partCut(t, s, rec) || mode == "live" && !strings.Contains(got, "the flow, not the page") || strings.Contains(handed, warn) {
			t.Errorf("%s: %v\n%s", mode, row, got)
		}
	}
}

// Expected from: spec 2.4 and 2.7 test 4: a checker with no reply is refused with the way on, which `status` then shows.
func TestCutCheckerWithNoReply(t *testing.T) {
	t.Parallel()
	s, rec := handedOnly(t, "free_check", 2, 0)
	row, _ := lastBrief(t, s, rec)
	want := "; if that checker is gone and gave no reply (its chat or its run was cut), factory free status --task " + rec.ID + " names its brief and what to do"
	if _, err := say(t, s, "next", "--task", rec.ID); err == nil || !strings.HasSuffix(err.Error(), want) {
		t.Fatalf("the refusal: %v", err)
	}
	if out := testpkg.Ok(say(t, s, "status", "--task", rec.ID))(t); !strings.Contains(out, rec.Rel+"/"+str(row["brief"])) {
		t.Errorf("status names no brief: %s", out)
	}
}

// Expected from: spec 2.5 and 2.7 test 5: `status` names the step in flight with its time in UTC to the minute (`unknown` for
// none) and writes nothing; a gated step reads as before.
func TestStatusNamesTheStepInFlight(t *testing.T) {
	t.Parallel()
	s := fixture(t, "")
	items := testpkg.Ok(rows.ReadAssignments(s.Package))(t)
	label := stageOf(t, "free_execute").Label
	for _, c := range []struct {
		stage, at, step, since string
		gated, resumed         bool
	}{
		{"free_execute", "2026-12-23T10:11:12.5+03:00", label, "2026-12-23 07:11 UTC", false, false},
		{"free_execute", "", label, "unknown", false, false},
		{"free_gone", "", "free_gone", "unknown", false, false},
		{"free_execute", "", "", "", true, false},
		{"free_execute", "", "", "", false, true}, // parked, then gone on without an answer: that step has ended
	} {
		// the leading resumed row: a step handed out after one is in flight again
		more := []Row{{"kind": "resumed"}, {"kind": "stage_start", "stage": c.stage, "group": 0, "at": c.at, "brief": "briefs/1-x.md"}}
		if c.gated {
			more = append(more, Row{"kind": "gate", "stage": c.stage, "group": 0, "problems": []string{}})
		}
		if c.resumed {
			more = append(more, Row{"kind": "resumed"})
		}
		rec := staged(t, s, "live", more...)
		before := sum(t, rec, s)
		out := testpkg.Ok(say(t, s, "status", "--task", rec.ID))(t)
		want := render(t, items, "part_led_continue", map[string]string{"task_id": rec.ID})
		if !c.gated && !c.resumed {
			want = render(t, items, "part_in_flight", map[string]string{"step": c.step, "since": c.since, "brief": rec.Rel + "/briefs/1-x.md", "task_id": rec.ID, "cut": partCut(t, s, rec)})
		}
		if !strings.Contains(out, "state: running\n"+want) || sum(t, rec, s) != before {
			t.Errorf("%+v:\n%s\nwant\n%s", c, out, want)
		}
	}
}

// Expected from: spec 20261223-continuing-chat-money item 2 and Edges: `next`, `said` (both forms) and `resume` from another chat
// write its line, `status` and `ask` none; a journal that cannot be written (its lock held) stops nothing and is said once.
func TestAnotherChatGoesOn(t *testing.T) {
	s, _ := host(t, "happy")
	s.Session, s.Wait = "chat-a", time.Millisecond
	rec, _ := begin(t, s)
	as := func(chat string) local.Store { other := s; other.Session = chat; return other }
	lock, was := filepath.Join(s.Work, "requests", "journal.lock"), os.Stderr
	testpkg.Must(t, os.WriteFile(lock, nil, 0o600))
	heard := testpkg.Ok(os.Create(filepath.Join(t.TempDir(), "stderr")))(t)
	os.Stderr = heard
	out, err := turn(t, as("chat-h"), rec)
	os.Stderr = was
	testpkg.Must(t, errors.Join(heard.Close(), os.Remove(lock)))
	if said := string(testpkg.Ok(os.ReadFile(heard.Name()))(t)); err != nil || !strings.Contains(out, "Brief: ") || strings.Count(said, "\n") != 1 || !strings.Contains(said, "Cost page") {
		t.Fatalf("an unwritable journal: %v %q %q", err, out, said)
	}
	testpkg.Ok(say(t, as("chat-b"), "status", "--task", rec.ID))(t)
	testpkg.Ok(turn(t, as("chat-c"), rec))(t)
	testpkg.Ok(turn(t, as("chat-c"), rec))(t)
	testpkg.Must(t, reply(t, as("chat-d"), rec, 1, 1, "checked"))
	q := filepath.Join(rec.Dir, "q.md")
	testpkg.Must(t, os.WriteFile(q, []byte("Which route?"), 0o600))
	testpkg.Ok(say(t, as("chat-e"), "ask", "--task", rec.ID, "--blocks", "x", "--file", q))(t)
	saidQ(t, as("chat-f"), rec, 1, "the page")
	// review t-10910IMT F4: a refused `said` wrote nothing, so it counts no chat
	_, noFile := say(t, as("chat-x"), "said", "--task", rec.ID, "--question", "1", "--file", "no-such-file")
	if noPage := reply(t, as("chat-y"), rec, 9, 1, "checked"); noFile == nil || noPage == nil {
		t.Fatal(noFile, noPage)
	}
	testpkg.Ok(say(t, as("chat-g"), "resume", "--task", rec.ID, "--choice", "stop"))(t)
	a := testpkg.Ok(journal.Accounting(s))(t)
	var on []string
	for _, m := range a.Marks {
		if m.Kind == "free_on" {
			on = append(on, m.Session)
		}
	}
	if got := strings.Join(on, " "); got != "chat-c chat-d chat-f chat-g" {
		t.Errorf("who goes on: %q", got)
	}
}

// Expected from: the spec of 24.12.2026 (factory blocks), section 3a: their own words at a stopped step stand as given (spec 20261229 N1) on the
// `resumed` row and in the brief of the step run again; `stop` takes no file.
func TestRetryWithTheirWords(t *testing.T) {
	t.Parallel()
	s, _ := host(t, "planbad")
	rec, _ := drive(t, s, "live")
	words := wordsFile(t, "leave the login part out")
	if _, err := say(t, s, "resume", "--task", rec.ID, "--choice", "stop", "--file", words); err == nil {
		t.Error("stop took a file")
	}
	_, err := say(t, s, "resume", "--task", rec.ID, "--choice", "retry", "--file", words)
	testpkg.Must(t, err)
	_, err = say(t, s, "next", "--task", rec.ID)
	testpkg.Must(t, err)
	rs := testpkg.Ok(readRows(s, rec))(t)
	brief, _, err := rec.read(s, str(rs[lastKind(rs, "stage_start")]["brief"]))
	if said := rs[lastKind(rs, "resumed")]["words"]; err != nil || said != "leave the login part out" || !strings.Contains(brief, "## What the person said when the step stopped\n\nleave the login part out") {
		t.Errorf("%v %v\n%s", said, err, brief)
	}
}
