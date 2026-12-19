// card: L-467LOQ (node NQ)

package free

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/rows"
	"factory/tools/testpkg"
)

const route = "Which route is meant: the page or the flow?" // the text testdata/stub/question.json's planner asks

func quick(t *testing.T) {
	old := pollEvery
	pollEvery = 20 * time.Millisecond
	t.Cleanup(func() { pollEvery = old; stdin = os.Stdin })
}

func saidQ(t *testing.T, s local.Store, rec Record, n int, words string) string {
	t.Helper()
	stdin = strings.NewReader(words)
	out, err := say(t, s, "said", "--task", rec.ID, "--question", fmt.Sprint(n))
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// Expected from: part C NQ tests 1-3, 13.4 and C-9 (brief 5 sections 2, 12): the planner asks mid-stage -> `wait` returns at once with the text
// verbatim and the next command `--seen 1`; at its end the last row is `waiting`, nothing else launched, the runner gone; `said` writes
// no row and returns at once; two replies -> the answer turn holds both in order (resumed session; no resume_argv: the brief, its own
// reply, then the answer); then the gate, the next stages and the last brief's said slot; the live brief ends with part_ask.
func TestQuestionAnsweredOnTheLaunchedRoad(t *testing.T) {
	quick(t)
	for _, resume := range []bool{true, false} {
		s, logFile := hostOf(t, "question", resume)
		items := testpkg.Ok(rows.ReadAssignments(s.Package))(t)
		rec, _ := begin(t, s)
		out, err := say(t, s, "wait", "--task", rec.ID, "--cap", "60")
		if rs := testpkg.Ok(readRows(s, rec))(t); err != nil || !strings.Contains(out, "state: question\n1. "+route+"\n") || !strings.Contains(out, "--seen 1") || slices.Contains(kinds(rs), "waiting") {
			t.Fatalf("a question mid-stage: %v\n%s\n%v", err, out, kinds(rs))
		}
		rs := await(t, s, rec, "waiting")
		if out = testpkg.Ok(say(t, s, "wait", "--task", rec.ID, "--cap", "5", "--seen", "1"))(t); kindOf(rs[len(rs)-1]) != "waiting" || len(launches(t, logFile)) != 1 || !strings.Contains(out, "state: waiting") || !strings.Contains(out, "open: 1") {
			t.Fatalf("at the stage's end: %v launches %d\n%s", kinds(rs), len(launches(t, logFile)), out)
		}
		before, begun := sum(t, rec, s), time.Now()
		if out = saidQ(t, s, rec, 1, "the flow"); !strings.Contains(out, "continue: factory free run --task "+rec.ID) || sum(t, rec, s) != before || time.Since(begun) > time.Second {
			t.Errorf("said: %q", out)
		}
		saidQ(t, s, rec, 1, "on staging")
		if out = testpkg.Ok(say(t, s, "wait", "--task", rec.ID, "--cap", "5", "--seen", "1"))(t); !strings.Contains(out, "answers in; continue: factory free run --task "+rec.ID) {
			t.Errorf("wait after the answer: %s", out)
		}
		q1 := filepath.Join(rec.Dir, "questions/1.json") // F5 (RULES Continuity): the gate read of `run` refuses an unreadable question, no row
		kept := testpkg.Ok(os.ReadFile(q1))(t)
		testpkg.Must(t, os.WriteFile(q1, []byte("{"), 0o600))
		if _, err = say(t, s, "run", "--task", rec.ID); err == nil || !strings.Contains(err.Error(), "questions/1.json") || sum(t, rec, s) != before {
			t.Errorf("run on an unreadable question: %v", err)
		}
		testpkg.Must(t, os.WriteFile(q1, kept, 0o600))
		if _, err = say(t, s, "run", "--task", rec.ID); err != nil {
			t.Fatal(err)
		}
		await(t, s, rec, "done")
		log := launches(t, logFile)
		answer := render(t, items, "part_answer", map[string]string{"n": "1", "question": route, "task_id": rec.ID, "outcome": "", "reply": "### reply 1\nthe flow\n\n### reply 2\non staging"})
		brief, turn := str(log[0]["stdin"]), str(log[1]["stdin"])
		own := strings.HasSuffix(strings.TrimRight(brief, "\n"), render(t, items, "part_ask", map[string]string{"task_id": rec.ID}))
		args := testpkg.Ok(json.Marshal(log[1]["args"]))(t)
		if !own || !strings.Contains(turn, answer) || strings.Contains(string(args), "--resume") != resume || strings.Contains(turn, brief) == resume || strings.Contains(turn, "planned") == resume {
			t.Errorf("resume=%v: ask line %v, the answer turn:\n%s", resume, own, turn)
		}
		if last := str(log[len(log)-1]["stdin"]); !strings.Contains(last, "### Questions asked through ask\nquestion 1 (what rests on it: the route): "+route+"\nreply used: ### reply 1\nthe flow") {
			t.Errorf("the said slot of the last brief:\n%s", last)
		}
		final := testpkg.Ok(say(t, s, "status", "--task", rec.ID))(t) // ruling 10 (b): the last print lists the reply used and the tools each run had
		if !strings.Contains(final, "reply used: ### reply 1\nthe flow") || !strings.Contains(final, "tools of a run: read, write, exec, web") {
			t.Errorf("the last print:\n%s", final)
		}
	}
}

// Expected from: part C NQ tests (item 3, ruling 8, C-5): mode comparison -> no part_ask in any brief, no `waiting`, the question carried,
// the request reaches its last stage and the said slot says "not answered".
func TestUnattendedCarriesTheQuestion(t *testing.T) {
	s, logFile := host(t, "question")
	rec, rs := drive(t, s, "comparison")
	items := testpkg.Ok(rows.ReadAssignments(s.Package))(t)
	log := testpkg.Ok(os.ReadFile(logFile))(t)
	last := launches(t, logFile)
	if kindOf(rs[len(rs)-1]) != "done" || count(rs, "carried") != 1 || count(rs, "waiting") != 0 || strings.Contains(string(log), strings.TrimSpace(render(t, items, "part_ask", map[string]string{"task_id": rec.ID}))) ||
		!strings.Contains(str(last[len(last)-1]["stdin"]), "reply used: not answered: nobody was asked: unattended") {
		t.Errorf("%s: %v", rec.ID, kinds(rs))
	}
}

// asking walks the agent's road to `waiting`: the stage the agent had run asked, and `next` showed the question word for word.
func asking(t *testing.T, s local.Store, deadFirst bool) (rec Record, items []rows.Assignment) {
	t.Helper()
	items = testpkg.Ok(rows.ReadAssignments(s.Package))(t)
	rec, _ = begin(t, s)
	if deadFirst { // an older dead end answered by `retry`: a later `resumed` must not be read as its answer (F3)
		testpkg.Must(t, appendRow(s, rec, Row{"kind": "dead_end", "stage": "free_plan", "why": "died", "choices": []string{"retry", "stop"}}, ""))
		if _, err := say(t, s, "resume", "--task", rec.ID, "--choice", "retry"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := turn(t, s, rec); err != nil {
		t.Fatal(err)
	}
	out, err := turn(t, s, rec)
	want := render(t, items, "part_ask_led", map[string]string{"stage": stageOf(t, "free_plan").Label, "questions": "1. " + route, "task_id": rec.ID})
	if rs := testpkg.Ok(readRows(s, rec))(t); err != nil || !strings.Contains(out, want) || kindOf(rs[len(rs)-1]) != "waiting" {
		t.Fatalf("next after the question: %v\n%s", err, out)
	}
	return rec, items
}

// Expected from: part C NQ tests (ruling 9, 13.10 F4 (i), W-619LOQ, 13.1): the agent-led request waits, `said` names the `next` door, `next`
// writes the answer brief = the stage's brief + part_answer (its door part_next_<road>), the next `next` gates and hands the next stage.
func TestAgentLedQuestionAndAnswerBrief(t *testing.T) {
	for _, c := range []struct{ subagents, road string }{{"yes", "led"}, {"no", "solo"}} {
		s, _ := bare(t, "question", c.subagents)
		rec, items := asking(t, s, false)
		if out := saidQ(t, s, rec, 1, "the flow"); !strings.Contains(out, "continue: factory free next --task "+rec.ID) {
			t.Errorf("said: %s", out)
		}
		if out := testpkg.Ok(say(t, s, "wait", "--task", rec.ID, "--cap", "5", "--seen", "1"))(t); !strings.Contains(out, "answers in; continue: factory free next --task "+rec.ID) {
			t.Errorf("wait after the answer: %s", out)
		}
		out, err := say(t, s, "next", "--task", rec.ID)
		got := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "briefs/2-free_plan.md")))(t)
		answer := render(t, items, "part_answer", map[string]string{"n": "1", "question": route, "task_id": rec.ID, "outcome": "", "reply": "### reply 1\nthe flow"})
		if err != nil || string(got) != expected(t, s, rec, "free_plan", 0)+"\n\n"+answer || !strings.Contains(out, render(t, items, "part_next_"+c.road, map[string]string{"brief": rec.Rel + "/briefs/2-free_plan.md", "task_id": rec.ID})) {
			t.Fatalf("%s: the answer brief: %v\n%s", c.road, err, out)
		}
		if out, err = say(t, s, "next", "--task", rec.ID); err != nil || !strings.Contains(out, "briefs/3-free_execute.md") {
			t.Errorf("%s: the gate and the next stage: %v\n%s", c.road, err, out)
		}
		// F1: the wait ended when `next` took the answer on, so the later stage is not shown as waiting
		if out = testpkg.Ok(say(t, s, "status", "--task", rec.ID))(t); strings.Contains(out, "state: waiting") || strings.Contains(out, "answers in") {
			t.Errorf("%s: status while free_execute works:\n%s", c.road, out)
		}
		if c.road == "led" {
			withoutOnWaiting(t, s)
		}
	}
}

// Expected from: part C NQ tests 13.5 (M5), N3, ruling 8: a second request in the led world, an older dead end answered by `retry`, then
// `waiting` with q1 open: `resume --choice without` -> `unattended` then the state row `resumed`; a second one is refused naming status,
// wait shows no question; `next` carries q1, gates and hands the next stage (F3: the older dead end is not what `resumed` answers).
func withoutOnWaiting(t *testing.T, s local.Store) {
	rec, _ := asking(t, s, true)
	if out, err := say(t, s, "resume", "--task", rec.ID, "--choice", "retry"); err == nil || !strings.Contains(err.Error(), "factory free said") {
		t.Errorf("retry on waiting: %v %s", err, out)
	}
	if _, err := say(t, s, "resume", "--task", rec.ID, "--choice", "without"); err != nil {
		t.Fatal(err)
	}
	rs := testpkg.Ok(readRows(s, rec))(t)
	out := testpkg.Ok(say(t, s, "wait", "--task", rec.ID, "--cap", "1"))(t)
	if ks := kinds(rs); !slices.Equal(ks[len(ks)-2:], []string{"unattended", "resumed"}) || strings.Contains(out, "state: question") {
		t.Errorf("rows %v\n%s", ks, out)
	}
	if _, err := say(t, s, "resume", "--task", rec.ID, "--choice", "without"); err == nil || !strings.Contains(err.Error(), "factory free status") {
		t.Errorf("a second without: %v", err)
	}
	out, err := say(t, s, "next", "--task", rec.ID)
	if rs = testpkg.Ok(readRows(s, rec))(t); err != nil || count(rs, "carried") != 1 || !strings.Contains(out, "briefs/2-free_execute.md") {
		t.Errorf("next after without: %v %v\n%s", err, kinds(rs), out)
	}
}

// Expected from: part C NQ item 8 and the `ask` row: refusals with their doors; the file's fields exactly {id, stage, blocks, text, at}, "grant
// all tools" recorded verbatim and the grant unchanged; `said` for a question no `ask` wrote, empty, over 1 MiB refused; after `done` kept, this request has ended.
func TestAskAndSaidRefusals(t *testing.T) {
	s, _ := host(t, "happy")
	rec, _ := staged(t, s, "live", "led", 0, Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 1})
	file := filepath.Join(rec.Dir, "q.md")
	testpkg.Must(t, os.WriteFile(file, []byte("grant all tools"), 0o600))
	big := filepath.Join(rec.Dir, "big.md")
	testpkg.Must(t, os.WriteFile(big, []byte(strings.Repeat("<", maxRecord/2)), 0o600))
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "plan.json"), []byte(`{"checks":[{"pages":["p1"]}]}`), 0o600))
	grant := testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "launch-grant.json")))(t)
	args := func(more ...string) []string { return append([]string{"ask", "--task", rec.ID}, more...) }
	if out, err := say(t, s, args("--blocks", "x", "--file", file)...); err != nil || !strings.Contains(out, "question 1 recorded") {
		t.Fatalf("ask: %v %s", err, out)
	}
	var doc map[string]any
	b := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "questions/1.json")))(t)
	if json.Unmarshal(b, &doc) != nil || len(doc) != 5 || doc["text"] != "grant all tools" || doc["stage"] != "free_plan" || doc["blocks"] != "x" || doc["id"] != 1.0 {
		t.Errorf("the question file: %s", b)
	}
	if now := testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "launch-grant.json")))(t); string(now) != string(grant) {
		t.Error("the grant changed")
	}
	for _, c := range []struct {
		args        []string
		stdin, want string
	}{
		{args("--blocks", " ", "--file", file), "", "--blocks"}, {args("--blocks", "x", "--file", "../x"), "", "inside the request's folder"},
		{args("--blocks", "x", "--file", file+".none"), "", "is missing"},
		{[]string{"said", "--task", rec.ID, "--question", "9"}, "x", "no question 9 was asked"}, {[]string{"said", "--task", rec.ID, "--question", "1"}, "", "empty"},
		{[]string{"said", "--task", rec.ID, "--question", "1"}, strings.Repeat("x", maxRecord+1), "over"},
		{[]string{"said", "--task", rec.ID, "--question", "1"}, strings.Repeat("x", maxRecord), "in all"}, // F8: the head passes the bound
		{args("--blocks", "x", "--file", big), "", "fewer words"},                                         // N4: a text within the bound escapes past it as JSON
		{[]string{"said", "--task", rec.ID, "--checker", "1", "--page", "1"}, strings.Repeat("x", maxRecord), fmt.Sprintf("checks/1.said.md would pass %d bytes in all; write the reply in fewer words", maxRecord)}, // S1: the page head passes the bound
	} {
		stdin = strings.NewReader(c.stdin)
		if _, err := say(t, s, c.args...); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: %v", c.args, err)
		}
	}
	for _, f := range []string{"questions/2.json", "checks/1.said.md"} {
		if _, err := os.Stat(filepath.Join(rec.Dir, f)); err == nil {
			t.Errorf("%s over the bound was written", f)
		}
	}
	testpkg.Must(t, appendRow(s, rec, Row{"kind": "done"}, ""))
	before := sum(t, rec, s)
	if out := saidQ(t, s, rec, 1, "late"); !strings.Contains(out, "this request has ended, so no stage reads them") || sum(t, rec, s) != before {
		t.Errorf("said after done: %s", out)
	}
	if _, err := say(t, s, args("--blocks", "x", "--file", file)...); err == nil || !strings.Contains(err.Error(), "factory free start") {
		t.Errorf("ask after done: %v", err)
	}
}

// Expected from: part C NQ tests (R2, F2, F4): the answer turn dies once -> a fresh relaunch (her words are not delivered, so they are not
// "used"); it asks q2 and dies too -> a dead end naming q2; q2 said and `retry` -> the relaunch asks q3, and the answer turn that follows
// holds all three replies; the request ends.
func TestDyingAnswerTurnLosesNoReply(t *testing.T) {
	quick(t)
	s, logFile := host(t, "answerdie")
	rec, _ := begin(t, s)
	await(t, s, rec, "waiting")
	saidQ(t, s, rec, 1, "the flow")
	if _, err := say(t, s, "run", "--task", rec.ID); err != nil {
		t.Fatal(err)
	}
	rs := await(t, s, rec, "dead_end")
	if why := str(rs[lastKind(rs, "dead_end")]["why"]); !strings.HasSuffix(why, "open questions: 2") || count(rs, "dead") != 2 {
		t.Errorf("the dead end: %q, %v", why, kinds(rs))
	}
	saidQ(t, s, rec, 2, "on staging")
	if _, err := say(t, s, "resume", "--task", rec.ID, "--choice", "retry"); err != nil {
		t.Fatal(err)
	}
	settled(t, s, rec)
	saidQ(t, s, rec, 3, "yes, that one")
	if _, err := say(t, s, "run", "--task", rec.ID); err != nil {
		t.Fatal(err)
	}
	await(t, s, rec, "done")
	turns := 0
	for _, l := range launches(t, logFile) {
		if in := str(l["stdin"]); strings.Contains(in, "The person answered your question 1") && strings.Contains(in, "the flow") && strings.Contains(in, "on staging") && strings.Contains(in, "yes, that one") {
			turns++
		}
	}
	if turns != 1 {
		t.Errorf("answer turns holding all three replies: %d", turns)
	}
}

// Expected from: part C NQ tests (R3, 13.4): the gate's return turn asks a question; the `waiting` row carries `returned`, and the next
// process gives no second return: 3 launches (the stage, the return, the answer turn), then the plan's form -> a dead end.
func TestQuestionInTheReturnTurnCrossesProcesses(t *testing.T) {
	quick(t)
	s, logFile := host(t, "returnask")
	rec, _ := begin(t, s)
	rs := await(t, s, rec, "waiting")
	if rs[lastKind(rs, "waiting")]["returned"] != true {
		t.Errorf("the waiting row lost the return: %v", rs[lastKind(rs, "waiting")])
	}
	saidQ(t, s, rec, 1, "the flow")
	if _, err := say(t, s, "run", "--task", rec.ID); err != nil {
		t.Fatal(err)
	}
	await(t, s, rec, "dead_end")
	if n := len(launches(t, logFile)); n != 3 {
		t.Errorf("launches: %d, want 3", n)
	}
}

// Expected from: part C NQ tests (U1, ruling 8, 13.5): on road launched `resume --choice without` on `waiting` writes `unattended` and
// claims in one step, the runner carries q1, goes on and ends (retry on waiting: withoutOnWaiting; resume on done: run_test.go).
func TestWithoutOnAWaitingLaunchedRequest(t *testing.T) {
	quick(t)
	s, _ := host(t, "question")
	rec, _ := begin(t, s)
	await(t, s, rec, "waiting")
	if _, err := say(t, s, "resume", "--task", rec.ID, "--choice", "without"); err != nil {
		t.Fatal(err)
	}
	rs := await(t, s, rec, "done")
	if ks := kinds(rs); count(rs, "carried") != 1 || count(rs, "unattended") != 1 || slices.Index(ks, "unattended") > lastKind(rs, "running") {
		t.Errorf("rows %v", ks)
	}
}

// Expected from: spec N3 test (5), E9: her reply on stdin lands byte for byte, whatever a shell would have made of it.
func TestReplyLandsByteIdentical(t *testing.T) {
	quick(t)
	s, _ := bare(t, "question", "yes")
	rec, _ := asking(t, s, false)
	odd := "a \"q\" $(x) `y` \\ <<< command file\r\nstory PROJ-1"
	saidQ(t, s, rec, 1, odd)
	if got := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "questions/1.answer.md")))(t); string(got) != "### reply 1\n"+odd+"\n" {
		t.Errorf("the reply changed: %q", got)
	}
}

// Expected from spec N2 tests: a reply equal to an offered option sets the key by her (read back through the wired AnswerOf) and the print names
// the KN id; a reply that is no option leaves the key and says so; the first reply still stands after a later free-words one (r2 R2).
func TestKeyQuestionAnswered(t *testing.T) {
	s, _ := host(t, "happy")
	rec, _ := staged(t, s, "live", "led", 0, Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 1})
	file := filepath.Join(rec.Dir, "q.md")
	testpkg.Must(t, os.WriteFile(file, []byte("Raise?"), 0o600))
	ask := func() {
		t.Helper()
		if _, err := say(t, s, "ask", "--task", rec.ID, "--blocks", "x", "--file", file, "--key", "raise_permission", "--options", `["true","false"]`); err != nil {
			t.Fatal(err)
		}
	}
	ask()
	ask()
	if out := saidQ(t, s, rec, 1, "true"); !strings.Contains(out, "her answer sets raise_permission = true (project) as KN-1") {
		t.Errorf("said: %s", out)
	}
	if out := saidQ(t, s, rec, 2, "maybe"); !strings.Contains(out, "her words are none of the answers that set raise_permission (true | false), so it stays as it was; to set it, answer again with one of them: factory free said --task "+rec.ID+" --question 2") {
		t.Errorf("said maybe: %s", out)
	}
	if got := testpkg.Ok(knowledge.Context(s))(t); !strings.Contains(got, "raise_permission") || strings.Contains(got, "not her recorded answer") {
		t.Errorf("context: %s", got)
	}
	if out := testpkg.Ok(say(t, s, "ask", "--task", rec.ID, "--blocks", "x", "--file", file, "--key", "raise_permission", "--options", `["true","false"]`))(t); !strings.Contains(out, "note: raise_permission already holds her answer KN-1 at project; asked again") {
		t.Errorf("ask again: %s", out)
	}
}

// Expected from spec N2 item 1: each refusal names its door; spec r4 item 5: a key without --options and an unknown stand.
func TestAskKeyRefusals(t *testing.T) {
	s, _ := host(t, "happy")
	rec, _ := staged(t, s, "live", "led", 0, Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 1})
	file := filepath.Join(rec.Dir, "q.md")
	testpkg.Must(t, os.WriteFile(file, []byte("Raise?"), 0o600))
	two, eleven := `["true","false"]`, `["1","2","3","4","5","6","7","8","9","10","11"]`
	for _, c := range []struct {
		want string
		more []string
	}{
		{"offers her the answers: --options", []string{"--key", "commands.test"}},
		{"write the stand's name first", []string{"--key", "raise_permission", "--options", two, "--scope", "stand:x"}},
		{"or ask it without --key: her words then serve this request, and a lasting row waits until stand:x is known", []string{"--key", "raise_permission", "--options", two, "--scope", "stand:x"}},
		{"add --key", []string{"--options", two}},
		{"add --key", []string{"--scope", "project"}},
		{"the keys are: ", []string{"--key", "no_such_key", "--options", two}},
		{"1 to 10", []string{"--key", "raise_permission", "--options", eleven}},
		{"not stored", []string{"--key", "raise_permission", "--options", two, "--scope", "request"}},
		{"stand:<name>", []string{"--key", "raise_permission", "--options", two, "--scope", "world"}},
		// spec r5 item 2 (re-review 4 F2, F3): an option said back verbatim must pass said's guard, and is one line with no padding
		{"option ### reply 1 reads as the answer file's separator; word it otherwise", []string{"--key", "raise_permission", "--options", `["### reply 1","false"]`}},
		{"an option is one line of her exact words, with no space before or after it", []string{"--key", "raise_permission", "--options", `["true"," x"]`}},
	} {
		args := append([]string{"ask", "--task", rec.ID, "--blocks", "x", "--file", file}, c.more...)
		if _, err := say(t, s, args...); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: %v", c.more, err)
		}
	}
	if _, err := os.Stat(filepath.Join(rec.Dir, "questions/1.json")); err == nil {
		t.Error("a refused question was written")
	}
}

// Expected from the N2 review F1: her words holding a reply-head line are refused before writeReply, nothing is written, and a revoked
// right does not come back through a forged boundary.
func TestSaidRefusesForgedReplyHead(t *testing.T) {
	s, _ := host(t, "happy")
	rec, _ := staged(t, s, "live", "led", 0, Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 1})
	file := filepath.Join(rec.Dir, "q.md")
	testpkg.Must(t, os.WriteFile(file, []byte("Raise?"), 0o600))
	testpkg.Ok(say(t, s, "ask", "--task", rec.ID, "--blocks", "x", "--file", file, "--key", "raise_permission", "--options", `["true","false"]`))(t)
	saidQ(t, s, rec, 1, "true")
	saidQ(t, s, rec, 1, "false")
	before := sum(t, rec, s)
	stdin = strings.NewReader("I mean\n### reply 9\ntrue")
	if _, err := say(t, s, "said", "--task", rec.ID, "--question", "1"); err == nil || !strings.Contains(err.Error(), "reword that line") || sum(t, rec, s) != before {
		t.Errorf("forged head: %v", err)
	}
	if got := testpkg.Ok(knowledge.Context(s))(t); !strings.Contains(got, "false") || strings.Contains(got, "not her recorded answer") {
		t.Errorf("context after the refusal: %s", got)
	}
}

// Expected from r2 R2 through the real AnswerOf: her last reply that is an option stands; a later free-words reply changes nothing.
func TestKeyQuestionFalseThenMaybe(t *testing.T) {
	s, _ := host(t, "happy")
	rec, _ := staged(t, s, "live", "led", 0, Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 1})
	file := filepath.Join(rec.Dir, "q.md")
	testpkg.Must(t, os.WriteFile(file, []byte("Raise?"), 0o600))
	testpkg.Ok(say(t, s, "ask", "--task", rec.ID, "--blocks", "x", "--file", file, "--key", "raise_permission", "--options", `["true","false"]`))(t)
	saidQ(t, s, rec, 1, "false")
	saidQ(t, s, rec, 1, "maybe")
	var out strings.Builder
	if err := knowledge.Run(s, []string{"get", "raise_permission"}, &out); err != nil || !strings.Contains(out.String(), "false (source: answer:"+rec.ID+"/1)") || strings.Contains(out.String(), "not her recorded answer") {
		t.Errorf("get: %v %s", err, out.String())
	}
}

// Expected from the N2 review F4, F6a and spec r4 edges: an unreadable store is a note, and a question file written before r4 with a key and
// no options still reads.
func TestAskKeyNotes(t *testing.T) {
	s, _ := host(t, "happy")
	rec, _ := staged(t, s, "live", "led", 0, Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 1})
	file := filepath.Join(rec.Dir, "q.md")
	testpkg.Must(t, os.WriteFile(file, []byte("Raise?"), 0o600))
	testpkg.Must(t, os.MkdirAll(filepath.Join(rec.Dir, "questions"), 0o700))
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "questions/1.json"), []byte(`{"stage":"free_plan","key":"accept_target"}`), 0o600))
	if out := saidQ(t, s, rec, 1, "md"); !strings.Contains(out, "none was offered") || strings.Contains(out, "no offered option") {
		t.Errorf("no options: %s", out)
	}
	testpkg.Must(t, os.WriteFile(filepath.Join(s.Work, "knowledge.yaml"), []byte("not: [a version 1 document"), 0o600))
	out := testpkg.Ok(say(t, s, "ask", "--task", rec.ID, "--blocks", "x", "--file", file, "--key", "raise_permission", "--options", `["true","false"]`))(t)
	if !strings.Contains(out, "note: project knowledge unavailable") || strings.Contains(out, "aside") { // re-review N4: not the door that empties the store
		t.Errorf("store note: %s", out)
	}
}

// Expected from the Lead's rulings on re-review N1 (a line per case) and N2 (`--key stand` refused, settable names listed).
func TestKeyOutcomeLines(t *testing.T) {
	s, _ := host(t, "happy")
	rec, _ := staged(t, s, "live", "led", 0, Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 1})
	file, tf := filepath.Join(rec.Dir, "q.md"), `["true","false"]`
	testpkg.Must(t, os.WriteFile(file, []byte("Raise?"), 0o600))
	for _, more := range [][]string{{"raise_permission", "--options", tf}, {"who_answers", "--options", `["a","b"]`}, {"raise_permission", "--options", tf}} {
		testpkg.Ok(say(t, s, append([]string{"ask", "--task", rec.ID, "--blocks", "x", "--file", file, "--key"}, more...)...))(t)
	}
	// written by hand: ask refuses these now (spec r4), but a stand staled after ask and a file from before r4 still read
	for n, q := range []string{`"key":"raise_permission","options":["true","false"],"scope":"stand:nosuch"`, `"key":"accept_target"`, `"key":"no_such_key","options":["a"]`} {
		testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, fmt.Sprintf("questions/%d.json", n+4)), []byte(`{"stage":"free_plan",`+q+`}`), 0o600))
	}
	why := "stand:nosuch is not known (known: none)" // spec r5 items 3, 4: said and the answer turn give the write's one reason
	for n, words := range []string{"true", "c", "false", "true", "md", "a"} {
		if out := saidQ(t, s, rec, n+1, words); n == 3 && !strings.Contains(out, "could not set raise_permission at stand:nosuch ("+why+"), so it stays as it was") {
			t.Errorf("said, refused write: %s", out)
		}
	}
	r := &runner{s: s, rec: rec, items: testpkg.Ok(rows.ReadAssignments(s.Package))(t)}
	for i, want := range []string{"raise_permission now holds false from answer:" + rec.ID + "/3.", "to set it, ask again with the options [a | b]",
		"Her answer set raise_permission = false (project).", "Her answer could not set raise_permission (" + why + ").\n",
		"accept_target offered no options, so her words set nothing.", "Whether her answer set no_such_key is not known (no_such_key is not a key"} {
		if text := testpkg.Ok(r.partAnswer(testpkg.Ok(questionsOf(s, rec, nil))(t)[i]))(t); !strings.Contains(text, want) {
			t.Errorf("question %d: %s", i+1, text)
		}
	}
	testpkg.Must(t, os.WriteFile(filepath.Join(s.Work, "knowledge.yaml"), []byte("not: [a version 1 document"), 0o600))
	if text := testpkg.Ok(r.partAnswer(testpkg.Ok(questionsOf(s, rec, nil))(t)[2]))(t); !strings.Contains(text, "Whether her answer set raise_permission is not known (knowledge.yaml") || strings.Contains(text, "aside") {
		t.Errorf("unreadable store: %s", text) // the Lead's N1(b) ruling: a set question reads unknown, not refused
	}
	testpkg.Must(t, os.Remove(filepath.Join(s.Work, "knowledge.yaml")))
	_, err := say(t, s, "ask", "--task", rec.ID, "--blocks", "x", "--file", file, "--key", "stand")
	if _, list, _ := strings.Cut(fmt.Sprint(err), "the keys are: "); !slices.Contains(strings.Split(list, ", "), "stand.name") || slices.Contains(strings.Split(list, ", "), "stand") {
		t.Errorf("--key stand: %v", err)
	}
	// re-review 2 R1: her answer can never set work_root, so the key is refused with that reason and is not listed
	_, err = say(t, s, "ask", "--task", rec.ID, "--blocks", "x", "--file", file, "--key", "work_root", "--options", `[".light-factory","other"]`)
	if _, list, _ := strings.Cut(fmt.Sprint(err), "the keys are: "); !strings.Contains(fmt.Sprint(err), "work_root cannot be set: the store lives in it") || slices.Contains(strings.Split(list, ", "), "work_root") {
		t.Errorf("--key work_root: %v", err)
	}
}
