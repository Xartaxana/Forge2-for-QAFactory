# Code review: story road, node A4, the return after the check (t-11235JHC)

Under review: `git diff 9e64c021b af7628ca9`, branch w/t-11227JHC. Line numbers are of af7628ca9. "Run" means run on a copy; the worktree was not changed.

node A4: fit_with_fixes -- the shipped shape of the story (testing, check, report) walks right on every edge; F1 is wrong for a flow with a row between check and report, and F2 is a hole in the test
fit to the spec (Q1): fit_with_fixes -- F1
silent points (Q2): fit -- findings in every brief until the gate is right (see Choices); F3 on what the hand-back says of `back`
seams (Q3): fit -- additive and local; the free request's list and gate return unchanged (its list and return tests run green on the fixed copy)
class completeness: axes walked: the hand-out cut at each point, who hands the step (return, gate return, answer turn, cut, ceiling), number of parts, rows between check and report, with and without check_return; neighbours: giveBack, takerOf, afterGate, openStop, dashboard readers; F1 and F2 came from these (Q4)
tests (Q5): fit_with_fixes -- F2; expected values come from section 6 and C-F3; rows to cut are in the table
duplication and consistency (Q6): fit_with_fixes -- F4: `load()` beside `openStop`'s own `story.Load`, `openReturn` a second form of `inFlight`'s comparison
code quality (Q7): fit_with_fixes -- F4; `hand` stands at complexity 15 of 15 (was 14), so nothing more may go into it
hygiene (Q8): fit -- LF as before, English, `docs:` line present, docs/story.md true against the diff
ratchets (Q9): fit -- no baseline or budget row in the diff
architecture (Q10): fit_with_fixes -- F5; producer `check_return` and its readers (back.go, run.go::afterGate, dashboard/factory.go) walked both ways
VARIETY: fit -- an unread record refuses with nothing written; no unknown value passes
judgment in code (Q11): fit -- code reads the checker's own field `send_back`
one road (Q12): fit -- everything is entered by the row key `back`; no flow or step word in code
factory node: fit -- A4 answers `project differs:` and `free agent:`; a harness that cannot reach the old subagent gives the brief to a fresh one (`part_next_same`), and the findings stand in it
otherwise: fit -- cases tried: `back` on a checkers' row (refused by the table), a flow without `back`, a step of one part, a finding reworded meanwhile, collect refusing
failure_class: none -- no blocking finding
replacement texts: the diff at the end re-read and run; not re-read: none

## Findings

**F1. Fix before merge, does not block. `run.go:295-300`, `afterGate`: after a reply to the list, the rows between the check and the last step are handed again.** `afterCheck` is asked before `reopened`, and it matches the returned step's gate for ever. Section 6 says "with its own gate, then the last step again".
Input: rows build, check (`back` build), sum, report; findings sent back; then a reply to the open list.
Result, run: `... tale_report waiting tale_build gate tale_build tale_sum/0`. With nothing sent back, the same flow goes straight to `tale_report`. The table accepts such a flow; the shipped story has no such row.
Fix: ask `reopened` first. In the replacement.

**F2. Fix before merge, does not block. `next.go:203`: the door "the one that did the step" is checked by nothing.** Mutant: `|| openReturn(rs, st.ID) != nil` removed; `TestCheckReturn` survives. The test world returns to a step of two parts, where `page > 1` already gives that door, as `story_test` with its three parts will. For a step of one part the term alone gives it. The assertion that stands there, `holdsAll(t, out, nil, "Before that")`, cannot fail: `replyNote` is empty at a last part of any flow step.
Fix: the row "a cut before the hand-out" returns to `tale_gather` (one part) and reads the door. In the replacement. The kill by this new assertion is traced, not run: the three mutant runs were spent. Trace: page 1, not returned, no answers, no cut, so `same` is false and `part_next_led` is printed, which has no "goes on from work of the stage".

**F3. Correct the hand-back, no code. Two stated cases cannot happen.** "`back` naming a row with checkers refuses 'no performer row' after the row is written" and "two rows holding `back`": `rows/free_stages.go::flowRowProblem` wants `back` on a row with checkers and naming an earlier row, and `checkersProblem` refuses a second row with checkers in a flow. Run: "row 8 (tale_check): back belongs to a row with checkers and names an earlier row of its flow", nothing written. The code pays for the impossible case; see F4.

**F4. Fix before merge, does not block. Code no edge asks for.** One `back` a flow means one `check_return` a request, and between it and the next gate no other step is handed. So the matching by `from` and by stage goes, `openReturn` becomes one comparison, `afterCheck` becomes four lines of `afterGate` (it also swallowed the error of `r.at` and would have run the check again in silence), and `load()` goes: `newRunner` has already refused an unread record with both doors in the same call.

**F5. Does not block.** The commit says "axes: not a mechanism" and names no invariant. Touched: AR-21 (findings whole: the brief holds `send_back` on one line, the ids lead to the whole row) and AR-25 (every state has a move). Name them in the fix commit.

## Pieces, least useful first

| piece | lines | verdict |
|---|---|---|
| `"back": true` in `startRow`, next.go:274-276, and its assertion, back_test.go:77-79 | 3 + 3 | nobody reads it, and the `check_return` row before it says the same. Section 6 asks for it, so the code stays in the replacement; propose that the Lead strikes it from the spec, then the 3 lines go |
| `\|\| st.Flow != ""`, ask.go:887 | 0 | goes: `ran()` finds no work form in such a flow and `st` stays; run |
| `load()`, flow.go:75-82 | 8 | goes, F4 |
| `afterCheck`, back.go:75-84 | 10 | 4 lines in `afterGate`, F1 and F4 |
| `openReturn`, back.go:49-56 | 8 | 2 lines with its comment, F4 |
| matching by `from` and stage in `checkReturn` | 1 | goes, F4 |
| `ends`, `finding`, `backWorld` in the test | about 40 | one table with `want`; no edge lost, F1 and F2 gained |
| `withReturn` past the first hand-out | 0 extra | stays |
| `keepReturn` | 10 for 6 | stays: one writer for both returns |

Nonblank lines added: code 114, by the replacement 92 (estimate 93); test 124, by the replacement 97 (estimate 55). The branch over its base: 1601 test lines, 2649 code lines.

## Choices of the builder

- Findings in every brief until the gate: right. A gate return or an answer to a blocking question may go to a fresh subagent, and `askAnswers` names only ids. Putting the part into `checkReturn` alone saves no line that matters.
- A list reply in a flow without `back` stays with the step that asked: right, and it needs no condition of its own.
- `send_back` on one line, redacted: right, `OneLine` does not cut the text.

## Edges

| edge | result |
|---|---|
| a finding ended or reworded between the row and the hand-out | run: the brief holds the words as sent, as rules 1 and 2 ask. The gate asks for the live row, and `answers` naming the old id is followed to it (`askIn.named`, `Current`) |
| cut after the hand-out | run: the brief again with `part_cut`, the findings once, no second row |
| cut after the returned step's gate | run: the report |
| ceiling at the return | run: `dead_end`, one `check_return`; after `go_on` with words the same step, findings and words in the brief |
| blocking question of the returned step | run: parked, then the answer with the findings, then the report |
| a stop on its row | run: asked, words go back with the findings, asked again, `go_on`, the report |
| list reply, no `check_return` | run: tester, gate, report; the check is not run |
| list reply after a `check_return` | run: the same; with a row between, F1 |
| list reply, no `back` | run: the report's step |
| second reply to the list | before the tester's gate, run: no turn of its own, as today (`consumed`); it reached the tester with his gate return |
| `back` on a checkers' row; two `back` | the table refuses, F3 |
| free request | the list and return tests green on the fixed copy |
| `said --page` at the returned step | traced: `saidStep` takes the step in flight and replaces that part's reply, as at a gate return; the list's door is the report's question, unchanged |
| collect refuses | run: one `save_note`, the step is handed |

## Probes (`mutate_once.py`, on clones)

1. next.go, `|| openReturn(rs, st.ID) != nil` removed: control green, `outcome: survived` (F2).
2. back.go, `openReturn` closed by `stage_start` instead of `gate`: control green, `outcome: killed` by "two go back once, a form return repeats them", at an assertion.
3. The first mutant on the first draft of the replacement, which read the door in the row of a two-part step: `outcome: survived`. It showed that the row needs a step of one part; the draft was changed after it.

## Trail

- Read: part A sections 4, 6, 7, 9, 10, 13, 14; part C C-F3 and its rows; seams S7; RULES.md; back.go, ask.go, run.go, next.go, flow.go, stop.go, state.go, ceiling.go, story_gate.go, record/trace.go, rows/free_stages.go, dashboard/{factory,capture}.go, record-schema.yaml.
- The new test on the builder's code: FAIL in "a reply to the open list" alone (F1), three rows pass. On the replacement: four pass.
- Last run on the replacement: `go test ./tools/free -run 'TestEdge$|TestCheckReturn$|TestFlow|TestStop'` ok 19.443s; staticcheck and errcheck 0 findings; vet and gofmt clean. List and return tests: ok 45.711s, one edit earlier (before `load()` went).
- Complexity by `go_metrics`, before and after: checkReturn 12, 10; takerOf 6, 5; afterGate 6, 7; hand 15, 15; withList 8, 8. CRAP needs the full coverage of CI; not judged here.
- Not run: whole suites, clone, dead code, CRAP.

## Replacement code

A patch over af7628ca9: `git apply` takes it (checked on a clean clone). Traced and run for a two-part step, a one-part step, nothing sent back, a list reply, and a row between check and report. The same file: C:/Users/i_mas/AppData/Local/Temp/claude/s/236103067267/scratchpad/t-11235JHC-1/replacement.diff

~~~diff
diff --git a/factory/tools/free/ask.go b/factory/tools/free/ask.go
index c90c68eeb..3c8e35b93 100644
--- a/factory/tools/free/ask.go
+++ b/factory/tools/free/ask.go
@@ -873,8 +873,8 @@ func (r *runner) answerTurn(st rows.FreeStage, k int, pend []Q) error {
 }
 
 // takerOf is the stage an answer turn goes to: for a reply to the list (its new turn has its own one return) a flow's step
-// that a row's `back` names, else the route's work stage; else st. A flow with no `back`, a route with no work stage and a
-// planner with no plan read yet keep st.
+// that a row's `back` names, else the route's work stage; else st. A route with no work stage and a planner with no plan read
+// yet keep st.
 func (r *runner) takerOf(st rows.FreeStage, pend []Q) (rows.FreeStage, error) {
 	if !slices.ContainsFunc(pend, func(q Q) bool { return q.List }) {
 		return st, nil
@@ -884,7 +884,7 @@ func (r *runner) takerOf(st rows.FreeStage, pend []Q) (rows.FreeStage, error) {
 		b, err := r.at(r.table[i].Back)
 		return r.table[b], err
 	}
-	if r.plan == nil || st.Flow != "" {
+	if r.plan == nil {
 		return st, nil
 	}
 	forms, err := r.ran()
diff --git a/factory/tools/free/back.go b/factory/tools/free/back.go
index aaf7fe54b..29f10a222 100644
--- a/factory/tools/free/back.go
+++ b/factory/tools/free/back.go
@@ -4,29 +4,30 @@
 package free
 
 import (
-	"slices"
+	"fmt"
 	"strings"
 
 	"factory/tools/knowledge"
+	story "factory/tools/record" // the tests of this package have a `record` of their own
 )
 
-// checkReturn hands the step that a checker's findings go back to, before row i is handed. The check_return row is written
-// once, so nothing is checked twice and no second return starts; a row with no hand-out after it (a cut, a ceiling) is
-// handed again.
+// checkReturn hands the step that a checker's findings go back to, before row i is handed. The table allows a flow one row with
+// checkers, so one `back`: the check_return row is written once, no second return starts, and a row with no hand-out after it
+// (a cut, a ceiling) is handed again.
 func (r *runner) checkReturn(i int, rs []Row) error {
+	c := lastKind(rs, "check_return")
+	if c >= 0 && c < lastKind(rs, "stage_start") {
+		return nil
+	}
 	back, err := r.at(r.table[i-1].Back)
 	if err != nil {
 		return err
 	}
 	st, from := r.table[back], r.table[i-1].ID
-	at := slices.IndexFunc(rs, func(row Row) bool { return kindOf(row) == "check_return" && row["from"] == from })
-	if at >= 0 && slices.ContainsFunc(rs[at:], func(row Row) bool { return kindOf(row) == "stage_start" && row["stage"] == st.ID }) {
-		return nil
-	}
-	if at < 0 {
-		d, err := r.load()
+	if c < 0 {
+		d, err := story.Load(r.s, r.rec.ID)
 		if err != nil {
-			return err
+			return fmt.Errorf("free: %w", err)
 		}
 		var ids, said []string
 		for _, f := range d.SendBacks() {
@@ -46,22 +47,16 @@ func (r *runner) checkReturn(i int, rs []Row) error {
 	return r.hand(st, 0, r.lastPage(st, 0), text, false)
 }
 
-// openReturn is the check_return row whose step has not passed its gate since, nil for none.
-func openReturn(rs []Row, stage string) Row {
-	c := lastKind(rs, "check_return")
-	if c < 0 || rs[c]["stage"] != stage || slices.ContainsFunc(rs[c:], func(row Row) bool { return kindOf(row) == "gate" && row["stage"] == stage }) {
-		return nil
-	}
-	return rs[c]
-}
+// returnOpen: the step the check sent findings back to has not passed its gate since; no other step is handed meanwhile.
+func returnOpen(rs []Row) bool { return lastKind(rs, "check_return") > lastKind(rs, "gate") }
 
 // withReturn adds the findings to every brief of the returned step until its gate: the fresh subagent of a gate's return
 // would else never hear the checker's words.
-func (r *runner) withReturn(rs []Row, stage, text string) (string, error) {
-	row := openReturn(rs, stage)
-	if row == nil {
+func (r *runner) withReturn(rs []Row, text string) (string, error) {
+	if !returnOpen(rs) {
 		return text, nil
 	}
+	row := rs[lastKind(rs, "check_return")]
 	ids, _ := strs(row["findings"])
 	said, _ := strs(row["problems"])
 	var lines []string
@@ -71,14 +66,3 @@ func (r *runner) withReturn(rs []Row, stage, text string) (string, error) {
 	part, err := r.render("part_check_return", "", map[string]string{"findings": strings.Join(lines, "\n"), "task": r.rec.Rel, "task_id": r.rec.ID})
 	return strings.TrimRight(text, "\n") + "\n\n" + part, err
 }
-
-// afterCheck is the position after the gate of a returned step, past the checker's row; false: this gate ends no return.
-func (r *runner) afterCheck(rs []Row) (pos, bool) {
-	g := lastKind(rs, "gate")
-	c := lastKind(rs[:g], "check_return")
-	if c < 0 || rs[c]["stage"] != rs[g]["stage"] {
-		return pos{}, false
-	}
-	i, err := r.at(str(rs[c]["from"]))
-	return pos{i + 1, 0}, err == nil
-}
diff --git a/factory/tools/free/back_test.go b/factory/tools/free/back_test.go
index 75727f20c..748f65f7f 100644
--- a/factory/tools/free/back_test.go
+++ b/factory/tools/free/back_test.go
@@ -10,120 +10,92 @@ import (
 	"testing"
 
 	"factory/tools/local"
-	story "factory/tools/record"
 	"factory/tools/testpkg"
 )
 
-// backWorld is the flow world whose checking row sends findings back to the builder, told and walked until the critic's
-// last part is out.
-func backWorld(t *testing.T, findings ...story.Draft) (local.Store, Record) {
-	t.Helper()
-	s := flowWorld(t, strings.Replace(gather, `,"stop":["sources","requirements","assumptions"]`, "", 1))
-	change := func(file, old, with string) {
-		path := filepath.Join(s.Package, "data", file+".yaml")
-		text := string(testpkg.Ok(os.ReadFile(path))(t))
-		testpkg.Must(t, os.WriteFile(path, []byte(strings.Replace(text, old, with, 1)), 0o600))
-	}
-	change("free-stages", `"id":"tale_check",`, `"id":"tale_check","back":"tale_build",`)
-	change("assignments", `"rows": [`, `"rows": [
-{"kind":"part_check_return","stage":null,"text":"Back from the check:\n%(findings)s\n%(task)s %(task_id)s"},
-{"kind":"part_answer_list","stage":"tale_build","text":"the tale's list %(task)s"},`)
-	rec := told(t, s)
-	for range 6 {
-		out, _ := nextBrief(t, s, rec)
-		for _, reply := range [][]string{{"--page", "1"}, {"--checker", "2", "--page", "1"}} {
-			if strings.Contains(out, "said --task "+rec.ID+" "+strings.Join(reply, " ")+" ") {
-				testpkg.Ok(say(t, s, append([]string{"said", "--task", rec.ID, "--file", wordsFile(t, "did it")}, reply...)...))(t)
-			}
-		}
-	}
-	tell(t, &runner{s: s, rec: rec}, story.Writer{Step: "story_check", Checker: 1}, findings...)
-	return s, rec
-}
-
-// Expected from: part A section 6 and A4's test lines: the findings with `send_back` go to the step `back` names, once.
+// Expected from: part A section 6 and A4's test lines: the findings with `send_back` go to the step `back` names, once; the
+// steps after the check follow. C-F3: the reply to the open list goes to that step too, and then the last step alone.
 func TestCheckReturn(t *testing.T) {
 	t.Parallel()
-	finding := func(text, back string) story.Draft {
-		f := map[string]any{"text": text}
-		if back != "" {
-			f["send_back"] = back
-		}
-		return draft("findings", f)
-	}
-	two := []story.Draft{finding("a", "redo the sum"), finding("b", "redo the tax"), finding("c", "")}
-	words := []string{"Back from the check:", ": redo the sum", ": redo the tax"}
-	// ends fails unless the road past the critic's gate is `want`, with one check_return row (none for no finding sent back)
-	// and one collect file.
-	ends := func(t *testing.T, s local.Store, rec Record, returns int, want ...string) {
-		t.Helper()
-		rs := testpkg.Ok(readRows(s, rec))(t)
-		got := road(rs)
-		at := slices.Index(got, "tale_check/2 p2/2 tale_again")
-		files := testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "return", "*.json")))(t)
-		if !slices.Equal(got[at+2:], want) || count(rs, "check_return") != returns || returns == 1 && len(files) != 1 {
-			t.Error(got[at+2:], count(rs, "check_return"), files)
-		}
-	}
-	const back, gate, report = "tale_build/0 p2/2 tale_more", "gate tale_build", "tale_report/0 p1/1 tale_end"
+	const back, gate, sum, last = "tale_build/0 p2/2 tale_more", "gate tale_build", "tale_sum/0 p1/1 tale_add", "tale_report/0 p1/1 tale_end"
+	words := []string{"Back from the check:", ": redo the sum\n", ": redo the tax\n"}
+	two := []rec{{"text": "a", "send_back": "redo the sum"}, {"text": "b", "send_back": "redo\nthe tax"}, {"text": "c"}}
 	for name, c := range map[string]struct {
-		findings []story.Draft
-		run      func(*testing.T, local.Store, Record)
+		sent []rec
+		to   string // the row `back` names
+		run  func(t *testing.T, s local.Store, rec Record, assignments string)
+		want []string // the road past the check's gate
 	}{
-		"two go back once, a form return repeats them": {two, func(t *testing.T, s local.Store, rec Record) {
-			out, brief := nextBrief(t, s, rec)
-			holdsAll(t, brief, append(words, "`"+rec.Rel+"/pages/levels.md`"), "### Page levels", ": c")
-			holdsAll(t, out, nil, "Before that")
-			if rs := testpkg.Ok(readRows(s, rec))(t); rs[lastKind(rs, "stage_start")]["back"] != true {
-				t.Error("no back:", rs[lastKind(rs, "stage_start")])
-			}
+		"two go back once, a form return repeats them": {two, "tale_build", func(t *testing.T, s local.Store, rec Record, _ string) {
+			_, brief := nextBrief(t, s, rec)
+			holdsAll(t, brief, append(words, "`"+rec.Rel+"/pages/levels.md`"), "### Page levels", "FND-3")
 			save := string(testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "save.json")))(t))
 			write(t, s, rec.Rel+"/save.json", "{}")
 			_, brief = nextBrief(t, s, rec)
 			holdsAll(t, brief, words)
 			write(t, s, rec.Rel+"/save.json", save)
 			_, brief = nextBrief(t, s, rec)
-			holdsAll(t, brief, []string{"I am tale_report"}, "Back from the check:")
-			nextBrief(t, s, rec)
-			rs := testpkg.Ok(readRows(s, rec))(t)
-			if got := road(rs); !slices.Equal(got[len(got)-6:], []string{back, back, gate, report, "gate tale_report", "done"}) || count(rs, "check_return") != 1 || count(rs, "gate_return") != 1 {
-				t.Error(got)
-			}
-		}},
-		"a cut before the hand-out": {two, func(t *testing.T, s local.Store, rec Record) {
-			path := filepath.Join(s.Package, "data", "assignments.yaml")
-			whole := testpkg.Ok(os.ReadFile(path))(t)
-			testpkg.Must(t, os.WriteFile(path, []byte(strings.Replace(string(whole), "part_check_return", "gone", 1)), 0o600))
+			holdsAll(t, brief, nil, words[0])
+		}, []string{back, back, gate, sum}},
+		"a cut before the hand-out, a step of one part": {two, "tale_gather", func(t *testing.T, s local.Store, rec Record, assignments string) {
+			whole := testpkg.Ok(os.ReadFile(assignments))(t)
+			testpkg.Must(t, os.WriteFile(assignments, []byte(strings.Replace(string(whole), "part_check_return", "gone", 1)), 0o600))
 			refusedWith(t, s, []string{"no part_check_return row"}, "next", "--task", rec.ID)
-			testpkg.Must(t, os.WriteFile(path, whole, 0o600))
-			_, brief := nextBrief(t, s, rec)
+			testpkg.Must(t, os.WriteFile(assignments, whole, 0o600))
+			out, brief := nextBrief(t, s, rec)
 			holdsAll(t, brief, words)
-			ends(t, s, rec, 1, back)
-		}},
-		"nothing goes back": {[]story.Draft{finding("c", "")}, func(t *testing.T, s local.Store, rec Record) {
+			holdsAll(t, out, []string{`goes on from work of the stage "gathering"`})
+		}, []string{"tale_gather/0 p1/1 tale_start"}},
+		"nothing goes back": {two[2:], "tale_build", func(t *testing.T, s local.Store, rec Record, _ string) {
 			nextBrief(t, s, rec)
-			ends(t, s, rec, 0, report)
-		}},
-		// C-F3: the reply to the open list goes to the returned step, then the report again; the check is not run again
-		"a reply to the open list": {two, func(t *testing.T, s local.Store, rec Record) {
+		}, []string{sum}},
+		"a reply to the open list": {two, "tale_build", func(t *testing.T, s local.Store, rec Record, _ string) {
 			save := strings.TrimSuffix(strings.TrimSpace(string(testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "save.json")))(t))), "}")
 			write(t, s, rec.Rel+"/save.json", save+`,"questions_open":["Which tax?"]}`)
-			for range 3 {
+			for range 4 {
 				nextBrief(t, s, rec)
 			}
 			saidQ(t, s, rec, 1, "the local one")
 			_, brief := nextBrief(t, s, rec)
-			holdsAll(t, brief, []string{"I am tale_build", "the local one", "the tale's list"}, "Back from the check:")
+			holdsAll(t, brief, []string{"I am tale_build", "the local one", "the tale's list"}, words[0])
 			write(t, s, rec.Rel+"/save.json", save+`,"answers":[{"question":"1"}]}`)
 			nextBrief(t, s, rec)
 			nextBrief(t, s, rec)
-			ends(t, s, rec, 1, back, gate, report, "waiting", back, gate, report, "gate tale_report", "done")
-		}},
+		}, []string{back, gate, sum, "gate tale_sum", last, "waiting", back, gate, last, "gate tale_report", "done"}},
 	} {
 		t.Run(name, func(t *testing.T) {
 			t.Parallel()
-			s, rec := backWorld(t, c.findings...)
-			c.run(t, s, rec)
+			s := flowWorld(t, strings.Replace(gather, `,"stop":["sources","requirements","assumptions"]`, "", 1))
+			change := func(file, old, with string) string {
+				path := filepath.Join(s.Package, "data", file+".yaml")
+				testpkg.Must(t, os.WriteFile(path, []byte(strings.Replace(string(testpkg.Ok(os.ReadFile(path))(t)), old, with, 1)), 0o600))
+				return path
+			}
+			change("free-stages", `"id":"tale_check",`, `"id":"tale_check","back":"`+c.to+`",`)
+			change("free-stages", `{"id":"tale_report"`, `{"id":"tale_sum","label":"summing","runs_on":["tale"],"exit":"T4","core":[{"moment":"tale_add","pages":["stand"]}]},
+{"id":"tale_report"`)
+			assignments := change("assignments", `"rows": [`, `"rows": [{"kind":"performer","stage":"tale_sum","text":"I am tale_sum"},
+{"kind":"part_check_return","stage":null,"text":"Back from the check:\n%(findings)s\n%(task)s %(task_id)s"},
+{"kind":"part_answer_list","stage":"tale_build","text":"the tale's list %(task)s"},`)
+			rec := told(t, s)
+			for _, part := range [][]string{nil, {"--page", "1"}, nil, nil, {"--checker", "2", "--page", "1"}} {
+				nextBrief(t, s, rec)
+				if part != nil {
+					testpkg.Ok(say(t, s, append([]string{"said", "--task", rec.ID, "--file", wordsFile(t, "did it")}, part...)...))(t)
+				}
+			}
+			nextBrief(t, s, rec)
+			for _, sent := range c.sent {
+				tell(t, &runner{s: s, rec: rec}, checking, draft("findings", sent))
+			}
+			c.run(t, s, rec, assignments)
+			rs := testpkg.Ok(readRows(s, rec))(t)
+			got := road(rs)
+			got = got[slices.Index(got, "tale_check/2 p2/2 tale_again")+2:]
+			files := testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "return", "*.json")))(t)
+			if n := count(rs, "check_return"); !slices.Equal(got, c.want) || n != btoi(len(c.sent) > 1) || len(files) != n+count(rs, "gate_return") {
+				t.Error(got, n, files)
+			}
 		})
 	}
 }
diff --git a/factory/tools/free/flow.go b/factory/tools/free/flow.go
index 9c77b373a..5ab2df579 100644
--- a/factory/tools/free/flow.go
+++ b/factory/tools/free/flow.go
@@ -72,22 +72,13 @@ func portions(st rows.FreeStage, k int, added []story.Item) []rows.Portion {
 	return core
 }
 
-// load is the request's story record; an unread one is never an empty one.
-func (r *runner) load() (story.Story, error) {
-	d, err := story.Load(r.s, r.rec.ID)
-	if err != nil {
-		return d, fmt.Errorf("free: the story's record cannot be read (%w); see: factory record load --task %s; to end the request: factory free resume --task %s --choice stop", err, r.rec.ID, r.rec.ID)
-	}
-	return d, nil
-}
-
 // storyPlan gives a flow's request its plan, as onboardPlan gives the onboarding its own: no planner runs. A flow tests the
 // product, and its results go where the record says. An unread record is never an empty one. An added page the index does not
 // know is left out: the plan's gate named it and it is a debt, and past that gate no step could put its row right.
 func (r *runner) storyPlan(flow string) error {
-	d, err := r.load()
+	d, err := story.Load(r.s, r.rec.ID)
 	if err != nil {
-		return err
+		return fmt.Errorf("free: the story's record cannot be read (%w); see: factory record load --task %s; to end the request: factory free resume --task %s --choice stop", err, r.rec.ID, r.rec.ID)
 	}
 	r.added = slices.DeleteFunc(d.Live("added_pages"), func(row story.Item) bool { return !slices.Contains(r.index, row.Text("page")) })
 	r.noPlan, r.plan = true, &Plan{Route: flow, TestsProduct: true, Targets: storyTargets(d), TargetsSet: true}
diff --git a/factory/tools/free/next.go b/factory/tools/free/next.go
index 5aa70d443..8054a0951 100644
--- a/factory/tools/free/next.go
+++ b/factory/tools/free/next.go
@@ -200,7 +200,7 @@ func (r *runner) hand(st rows.FreeStage, k, page int, text string, returned bool
 	if err = appendRow(r.s, r.rec, r.startRow(rs, st, k, page, name, returned)); err != nil {
 		return err
 	}
-	again := r.answers != nil || r.cut || openReturn(rs, st.ID) != nil
+	again := r.answers != nil || r.cut || returnOpen(rs)
 	door, err := r.door(rs, st, name, page > 1 || returned || again)
 	if err != nil {
 		return err
@@ -271,7 +271,7 @@ func (r *runner) startRow(rs []Row, st rows.FreeStage, k, page int, name string,
 	if r.cut {
 		row["cut"] = true
 	}
-	if openReturn(rs, st.ID) != nil {
+	if returnOpen(rs) {
 		row["back"] = true
 	}
 	if parts := r.parts(st, k); st.Flow != "" && page <= len(parts) {
diff --git a/factory/tools/free/run.go b/factory/tools/free/run.go
index fff7bbd99..de7d37398 100644
--- a/factory/tools/free/run.go
+++ b/factory/tools/free/run.go
@@ -292,12 +292,13 @@ func (r *runner) afterGate(rs []Row) (pos, error) {
 	if err != nil {
 		return pos{}, err
 	}
-	if p, mine := r.afterCheck(rs); mine {
-		return p, nil
-	}
 	if r.reopened(rs) { // the checkers are not run again over answers
 		return pos{len(r.table) - 1, 0}, nil
 	}
+	if c := lastKind(rs, "check_return"); c >= 0 && rs[c]["stage"] == rs[g]["stage"] { // past the checkers: nothing is checked twice
+		i, err = r.at(str(rs[c]["from"]))
+		return pos{i + 1, 0}, err
+	}
 	if r.table[i].GroupsMax > 0 {
 		return pos{i, num(rs[g], "group") + 1}, nil
 	}
@@ -403,7 +404,7 @@ func (r *runner) withList(st rows.FreeStage, text string) (string, error) {
 	if text, err = r.withWords(rs, st, text); err != nil {
 		return "", err
 	}
-	if text, err = r.withReturn(rs, st.ID, text); err != nil {
+	if text, err = r.withReturn(rs, text); err != nil {
 		return "", err
 	}
 	kind, handed, err := r.listPart(rs, st.ID, r.answers)
~~~
