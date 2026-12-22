// card: L-467LOQ (node N4c)

package free

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"factory/tools/local"
	"factory/tools/rows"
	"factory/tools/testpkg"
)

// bare is the stub host with no grant, so no confirmed launch, and the profile's `subagents` set to the word.
func bare(t *testing.T, mode, subagents string) (local.Store, string) {
	t.Helper()
	s, logFile := host(t, mode)
	testpkg.Must(t, os.Remove(filepath.Join(s.Work, "launch-grant.json")))
	file := filepath.Join(s.Package, "data/hosts/stub.yaml")
	b := testpkg.Ok(os.ReadFile(file))(t)
	testpkg.Must(t, os.WriteFile(file, bytes.Replace(b, []byte(`"subagents":"yes"`), []byte(`"subagents":"`+subagents+`"`), 1), 0o600))
	return s, logFile
}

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
	if rs := testpkg.Ok(readRows(s, rec))(t); str(rs[0]["mode"]) != "live" || slices.Contains(kinds(rs), "unattended") { // no part_ask while nobody is asked (NQ), read here from the rows' own words
		return text
	}
	return strings.TrimRight(text, "\n") + "\n\n" + render(t, items, "part_ask", map[string]string{"task_id": rec.ID})
}

// turn is one turn of the agent's road: `next`, then, when it handed a brief, the stage's work done the way the stub host does it
// (the brief file on stdin, the stage's fields, the project root as cwd), with a launch log of its own.
func turn(t *testing.T, s local.Store, rec Record) (string, error) {
	t.Helper()
	out, err := say(t, s, "next", "--task", rec.ID)
	rs := testpkg.Ok(readRows(s, rec))(t)
	if err != nil || !strings.Contains(out, "Brief: ") {
		return out, err
	}
	row := rs[lastKind(rs, "stage_start")]
	brief := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, str(row["brief"]))))(t)
	cmd := exec.Command(os.Args[0])
	cmd.Dir, cmd.Stdin = s.Project, bytes.NewReader(brief)
	cmd.Env = append(os.Environ(), "FACTORY_KIND=performer", fmt.Sprintf("FACTORY_ATTEMPT=%s/%d/%v", row["stage"], num(row, "group"), row["attempt"]), "FACTORY_STAGE="+str(row["stage"]), "FREE_STUB_LOG="+filepath.Join(t.TempDir(), "agent.log"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the agent's stage: %v %s", err, out)
	}
	return out, nil
}

func reply(t *testing.T, s local.Store, rec Record, k, page int, text string) error {
	t.Helper()
	stdin = strings.NewReader(text)
	defer func() { stdin = os.Stdin }()
	_, err := say(t, s, "said", "--task", rec.ID, "--checker", fmt.Sprint(k), "--page", fmt.Sprint(page))
	return err
}

// Expected from: part B N4c tests and part C's N4c delta: on `led`, `solo` (subagents no, unknown) each `next` writes the next
// row's brief byte-equal to the runner's, prints part_next_<road> naming it, gates alike, never launches; `start` on `solo` prints
// part_solo with the row of its word; a checker's reply is asked for before its gate (and so before the last stage); at `done`
// the road's not-independent line only; the savers ran at the runner's points (P-NS4).
func TestNextWalksTheRoute(t *testing.T) {
	for _, c := range []struct{ subagents, road, why string }{{"yes", "led", ""}, {"no", "solo", "part_solo_no"}, {"unknown", "solo", "part_solo_unknown"}} {
		s, logFile := bare(t, "happy", c.subagents)
		items := testpkg.Ok(rows.ReadAssignments(s.Package))(t)
		rec, out := begin(t, s)
		rs := testpkg.Ok(readRows(s, rec))(t)
		notice := ""
		if c.why != "" {
			notice = render(t, items, "part_solo", map[string]string{"why": render(t, items, c.why, nil)})
		}
		if rs[1]["road"] != c.road || c.why != "" && !strings.Contains(out, notice) || c.why == "" && strings.Contains(out, "cannot run here") {
			t.Fatalf("%s: road row %v\n%s", c.subagents, rs[1], out)
		}
		if c.subagents == "unknown" { // after start its road is `no`'s, and `next` reads only the road: the walk would run the same code
			continue
		}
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
			} else if file := fmt.Sprintf("briefs/%d-%s.md", n+1, step.stage); !strings.Contains(out, render(t, items, "part_next_"+c.road, map[string]string{"brief": rec.Rel + "/" + file, "task_id": rec.ID})) {
				t.Fatalf("%s %s: %q", c.road, file, out)
			} else if got := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, file)))(t); string(got) != expected(t, s, rec, step.stage, step.k) {
				t.Fatalf("%s: %s is not the runner's brief", c.road, file)
			} else if strings.Contains(out, fmt.Sprintf("free said --task %s --checker %d --page 1", rec.ID, step.k)) != (step.k > 0) { // both live walks of 22.12.2026 ran next first
				t.Fatalf("%s: the command for a checker's reply: %q", c.road, out)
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
		other := map[string]string{"led": "part_done_solo", "solo": "part_done_led"}[c.road]
		if _, statErr := os.Stat(logFile); err != nil || statErr == nil || kindOf(rs[len(rs)-1]) != "done" ||
			!strings.Contains(out, render(t, items, "part_done_"+c.road, nil)) || strings.Contains(out, render(t, items, other, nil)) ||
			!(g < slices.Index(ks, "doubted") && slices.Index(ks, "doubted") < g+slices.Index(ks[g:], "stage_start")) || slices.Index(ks, "saved") > slices.Index(ks, "done") || count(rs, "saved") != 1 {
			t.Errorf("%s end: %v, launched: %v, err %v\n%s", c.road, ks, statErr == nil, err, out)
		}
	}
}

// Expected from: part B N4c tests (`said` for page 2 byte-equal to the runner's feed; empty and > 1 MiB refused; at the cap accepted,
// edges) and A 2's feed_next: a checker's pages one per `next`, the page's brief what feed.go gives a launch without resume.
func TestNextPagesAndSaid(t *testing.T) {
	ran, ranLog := hostOf(t, "pages3", false)
	patched(t, "pages3", `{"op":"die","after":2,"times":1},`, "")
	runRec, _ := drive(t, ran, "live")
	runner := launches(t, ranLog)
	ranSaid := testpkg.Ok(os.ReadFile(filepath.Join(runRec.Dir, "checks/1.said.md")))(t)

	s, _ := bare(t, "pages3", "yes")
	patched(t, "pages3", `{"op":"die","after":2,"times":1},`, "")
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
	if err := reply(t, s, rec, 1, 1, "checked 1"); err != nil {
		t.Fatal(err)
	}
	if out, err := turn(t, s, rec); err != nil || !strings.Contains(out, "free said --task "+rec.ID+" --checker 1 --page 2") {
		t.Fatalf("page 2's print: %v %q", err, out)
	}
	if got := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "briefs/4-free_check.md")))(t); strings.NewReplacer(rec.Rel, "REC", rec.ID, "ID").Replace(string(got)) != strings.NewReplacer(runRec.Rel, "REC", runRec.ID, "ID").Replace(str(runner[3]["stdin"])) {
		t.Errorf("page 2's brief is not the runner's:\n%s", got)
	}
	if err := reply(t, s, rec, 1, 2, "checked 1"); err != nil {
		t.Fatal(err)
	}
	if got := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "checks/1.said.md")))(t); !strings.HasPrefix(string(ranSaid), strings.TrimSuffix(string(got), "\n")) || len(got) == 0 {
		t.Errorf("the said blocks are not the runner's:\n%s\nvs\n%s", got, ranSaid)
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
// next page as an empty block. Called directly: on both roads needSaid or writeSaid reads that file first and refuses it.
func TestPageTextNamesAnUnreadableSaidFile(t *testing.T) {
	s := fixture(t, "")
	rec, _ := staged(t, s, "live", "launched", time.Hour)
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
	}{{"dead end", "live", "planbad", "dead_end", 3}, {"comparison", "comparison", "planbad", "stopped", 3}, {"debt", "live", "nowork", "debt", 4}, {"dropped", "live", "happy", "knowledge_dropped", 3}, {"answer", "live", "answer", "done", 2}} {
		s, _ := bare(t, c.stub, "yes")
		if c.name == "dropped" {
			added(t, s, "the login page is slow")
			patched(t, "happy", `\"risks\":`, `\"knowledge\": [\"KN-999\"], \"risks\":`)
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
		question := render(t, items, "part_dead_end", map[string]string{"step": "planning", "why": str(last["why"]), "without": "", "task": rec.Rel, "task_id": rec.ID, "choices": "retry, stop"})
		if count(rs, c.last) == 0 || count(rs, "dead_end") != btoi(c.name == "dead end") || strings.Contains(out, "factory free resume") != (c.name == "dead end") || c.name == "dead end" && !strings.Contains(out, question) {
			t.Errorf("%s: %v\n%s", c.name, kinds(rs), out)
		}
		if _, err := os.Stat(filepath.Join(rec.Dir, "briefs/2-free_plan.md")); c.name == "answer" && (err == nil || !strings.Contains(out, render(t, items, "part_done_led", nil))) {
			t.Errorf("answer route: no stage after T1, the done line: %v\n%s", err, out)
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
		if rs = testpkg.Ok(readRows(s, rec))(t); string(again) != string(first) || str(rs[len(rs)-1]["why"]) != render(t, items, "part_why_retry", nil) {
			t.Errorf("retry: brief again %v, last %v", string(again) == string(first), rs[len(rs)-1])
		}
	}
}

// Expected from: W-632LOQ (the plan is the minimum: each listed target has an account) and the T2/T3 leftover rule of spec
// 20261217-whole-scope-look r2 (E6, test 4): a plan that lists a target the account omits is returned once, then a debt each (verdict t-10428LOQ: per stage, T2 and T3 each)
// naming it, never a dead end; the led road runs the same gate as the runner.
func TestNextReturnsOnceThenDebtsAnOmittedTarget(t *testing.T) {
	s, _ := bare(t, "happy", "yes")
	patched(t, "happy", `\"weight\": \"main\"}`, `\"weight\": \"main\"}, {\"name\": \"the sign-up page\", \"weight\": \"ordinary\"}`)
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

// Expected from: part C N4a delta (C-7) and part B N4c: `next` on a request a runner started and switched to `led` goes on from its rows,
// never launching; on road `launched` it is refused naming `wait`, nothing written.
func TestNextTakesOverARunnersRequest(t *testing.T) {
	s, logFile := host(t, "happy")
	rec, id := setup(t, s, "live")
	before := testpkg.Ok(readRows(s, rec))(t)
	if _, err := say(t, s, "next", "--task", rec.ID); err == nil || !strings.Contains(err.Error(), refusalRow(t, s, rec)) {
		t.Errorf("next on road launched: %v", err)
	}
	if after := testpkg.Ok(readRows(s, rec))(t); len(after) != len(before) {
		t.Error("the refusal wrote a row")
	}
	if err := reply(t, s, rec, 1, 1, "x"); err == nil || !strings.Contains(err.Error(), refusalRow(t, s, rec)) {
		t.Errorf("said on road launched: %v", err)
	} else if _, err = os.Stat(filepath.Join(rec.Dir, "checks/1.said.md")); err == nil {
		t.Error("said wrote on road launched")
	}
	// the stub's executor withdraws the grant: the runner's next launch is a switch to `led`
	patched(t, "happy", `"to": "out/a.png"`, `"to": "out/a.png"},{"op":"write","to":"`+filepath.ToSlash(filepath.Join(s.Work, "launch-grant.json"))+`","text":"{}"`)
	if err := runStages(s, rec.ID, id); err != nil {
		t.Fatal(err)
	}
	launched := len(launches(t, logFile))
	// the runner's own checker 1 launch died before the switch: its rows and its page-1 reply are no work `next` handed
	for _, r := range []Row{{"kind": "stage_start", "stage": "free_check", "group": 1, "attempt": 1}, {"kind": "dead", "stage": "free_check", "group": 1, "error": "x"}} {
		if err := appendRow(s, rec, r, id); err != nil {
			t.Fatal(err)
		}
	}
	if err := reply(t, s, rec, 1, 1, "the dead launch's reply"); err != nil {
		t.Fatal(err)
	}
	if out, err := say(t, s, "next", "--task", rec.ID); err != nil || !strings.Contains(out, "briefs/4-free_check.md") {
		t.Fatalf("next after the switch: %v\n%s", err, out)
	}
	if got := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "briefs/4-free_check.md")))(t); string(got) != expected(t, s, rec, "free_check", 1) || len(launches(t, logFile)) != launched {
		t.Errorf("the brief is not the runner's, or next launched")
	}
	// a stale page-1 block would later gate the dead launch's reply as the new one's (fresh in lead, re-review finding B)
	live := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "checks/1.said.md")))(t)
	if dead := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "checks/1.dead.said.md")))(t); strings.Contains(string(live), "dead launch") || !strings.Contains(string(dead), "dead launch") {
		t.Errorf("the dead reply was not set aside: live %q, dead %q", live, dead)
	}
}

// Expected from: RULES Universality (a shared safety mechanism works on the agent road) and spec F6: `next` over a T1 gate row with form problems
// ends in T1's dead end and hands no later stage.
func TestAgentRoadOverAFailingGate(t *testing.T) {
	s, _ := bare(t, "planbad", "yes")
	rec, _ := staged(t, s, "live", "launched", 0, Row{"kind": "gate", "stage": "free_plan", "group": 0, "problems": []string{"p"}}, Row{"kind": "road", "road": "led"})
	if _, err := turn(t, s, rec); err != nil {
		t.Fatal(err)
	}
	rs := testpkg.Ok(readRows(s, rec))(t)
	if last := rs[len(rs)-1]; kindOf(last) != "dead_end" || last["stage"] != "free_plan" || count(rs, "stage_start") != 0 {
		t.Errorf("over the gate: %v", kinds(rs))
	}
}

// Expected from: spec 20261218 test 12 (L-498LOQ 1b): on the agent road after the runner's own T1 retry launch, `next` hands T1 again, not the stage after the failing gate.
func TestAgentRoadAfterARetryOfAFailingGate(t *testing.T) {
	s, _ := bare(t, "happy", "yes")
	rec, _ := staged(t, s, "live", "launched", 0, Row{"kind": "gate", "stage": "free_plan", "group": 0, "problems": []string{"p"}}, Row{"kind": "dead_end", "stage": "free_plan", "choices": []string{"retry", "stop"}})
	testpkg.Ok(claim(s, rec, "running", nil, Row{"choice": "retry", "stage": "free_plan"}))(t)
	testpkg.Must(t, appendRow(s, rec, Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 2}, ""))
	testpkg.Must(t, appendRow(s, rec, Row{"kind": "road", "road": "led"}, ""))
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
	s, _ := bare(t, "happy", "yes")
	rec, _ := onboarding(t, s, "led")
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
