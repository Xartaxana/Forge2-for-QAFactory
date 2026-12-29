# Plan gate, second reading: node N2 with section 4.7 (t-11556CWD, 29.12.2026)

Base read: `w/story-road`, head 6345ee3c3 (its `factory/` equals 9d1f75236), clean before and after.

## Verdict lines

- N2: blocker -- 4.5 holds on every case run; 4.7 loses words said before a step's last part (F1), hands a brief over the person's "close" (F2), and leaves out the free request and every ordinary question while START.md promises them the same (F3). failure_class: spec.
- question 1: words can be lost (F1) and handed after the close (F2); never without end; "not taken in" is replaced where it is still true (F4). `behind` says yes for a carried repeat whose own step is handed again, and that is right: the words go to that step as its own answer (run I). For a stop that is not carried it says no, and the old road hands them.
- question 2: no. `replies` says what the file held, not what the worker reads (F1); in a free request the last brief may hold no answers at all, so the measure is `taken`, over all briefs (F3). `handCut` and a cut answer turn: right (run F).
- question 3: no break. Two `check_return` rows, one wait, the reading's part and the return's part kept in the extra turn (run H); a ceiling and `go_on`: handed once (run G). Each extra turn counts as a step for the ceiling.
- question 4: F4, F5.
- question 5: F6.
- one road (Q12): blocker -- "a free request: no stop, no code" is an exclusion with no owner's word (F3).
- project differs / free agent / harness: fit_with_fixes -- sending is never needed; the agent that does the step itself is not told what to do (F5).
- otherwise: blocker -- tried: `go_on` to a passed stop (false print, F4), a row of an older package (false promise, F4), words then "close" (F2), words to an ordinary question (F3).
- architecture (Q10): fit_with_fixes -- `replies` gets a second reader beside `ask.go::taken` (F3); no stage stops on an unknown.
- duplication (Q6): the same: `late` reads `replies` by hand where `taken` does it. Else none found: grepped `"replies"` and `"answer"` over `tools/**/*.go`.
- code quality (Q7): none found in the blocks of 4.5 and 4.7.
- volume: fit -- `ask.go` and `next.go` grow by 67 lines with the mends (41 as written, 28 estimated). By the last review's sums about 3160 code lines against 2390 of tests (estimate).
- class completeness: walked: when the words come (first part, last part, own question open, gate return, cut, ceiling, list, after close), whose question (stop, repeat, ordinary, permission), who works (tester, both checkers, second reading, mend, report, free executor), older package.

## Findings

**F1. Words said before the last part reach nobody who lives. Blocks.** Input: words to stop 1 while part 1 of the testing runs. `next` hands part 2: the words stand only in the middle of the file, `replies` counts them, so no answer turn follows. `part_next_same` says that worker "reads only what stands at the file's end". The testing has four parts, so this is the owner's own case (W-955CWD) in three of them. A gate return does the same when the step has a stop and its own open question (run D2). Mend: `hand`, the one writer of briefs, puts the words at the end. In `next.go::hand`, before `name := ...`:

```go
if text, err = r.withMidwork(rs, text); err != nil {
	return err
}
```

and in `ask.go`:

```go
// withMidwork ends the brief of a step that goes on with what the person said since its last one: its worker reads only the file's end.
func (r *runner) withMidwork(rs []Row, text string) (string, error) {
	if _, ok := inFlight(rs); !ok || r.held == nil { // a new step's worker reads its brief whole
		return text, nil
	}
	qs, err := questionsOf(r.s, r.rec, rs)
	if err != nil {
		return "", err
	}
	for _, q := range qs {
		if slices.Contains(r.answers, q.N) || !late(q, rs) {
			continue
		}
		part, err := midwork(r.s, r.items, r.rec, q)
		if err != nil {
			return "", err
		}
		text += "\n\n" + part
		hold(r.held, q)
	}
	return text, nil
}
```

**F2. A brief goes out over their "close". Blocks.** Input: the request waits at the final list; the person says something to a stop, then closes (`resume --choice stop`). `closeList` calls `next`, `late` is true, the report step is handed again, and the state is `running`, not `done`. `part_ask_list` promises that an answer already passed is not taken in. Mend, in `partition`:

```go
closed := slices.ContainsFunc(qs, func(q Q) bool { return q.List && q.Stage == stage && q.Carried != "" }) // no brief goes out over their "close"
// first case of the switch
case !closed && late(q, rs):
```

**F3. Only stops are heard. Blocks.** START.md sends the words "to the question it speaks of" and promises that `next` hands them over. For an ordinary question of a passed step, in a story or a free request, the code prints "every brief from the next on carries these words" and closes the step without them; the free executor's brief holds no answers at all (`replies` empty). Mend: `late` for every question that takes words, measured by `taken` (with the last row's `replies` each old answer would come again at each free step):

```go
// late: words said to a question whose step has passed, which no brief held yet (W-955CWD). A permission and a keep-or-undo
// question take offered words alone; a record with a row of an older package does not say what its briefs held.
func late(q Q, rs []Row) bool {
	if q.Glob != "" || q.Changes != nil || !q.behind(rs) ||
		slices.ContainsFunc(kindRows(rs, "stage_start"), func(r Row) bool { return r["replies"] == nil }) {
		return false
	}
	return slices.ContainsFunc(q.Replies[min(taken(q, rs), len(q.Replies)):], func(reply string) bool { return !isOption(reply) })
}
```

In `answerTurn` the condition for `midwork(q)` is `!q.List && q.Stage != st.ID`. Should the Lead keep free requests out, that needs the owner's word, and START.md must say it.

**F4. Prints that are false. Fix before merge.**
- `saidOn`: by its condition a bare `go_on` to a passed stop prints "Send the text below", and a record of an older package is promised a turn that never comes. Condition: `inFlight(rs)` and `late(q, rs)`, with `q` read again after the write, and the three states as written.
- Its line: `recorded. Send the text below to the subagent at work now, if your harness can; when you do this step yourself, take it in now. factory free next hands it over before the step is closed.`
- `replyPart`: on a request that has ended, "not taken in" is the truth and must stay. Condition for the new words: `late(q, rs) && !journal.StateClosed(lastState(rs))`.

**F5. Texts. Fix before merge.**
- START.md: "the sentence that ends `then run `factory free next``" is no sentence end; `; in a story the request stops twice` follows. "Send what that command prints" would send the agent's own line too. "Where no such question was asked yet" leaves the words with one subagent and no record. Replace `; in a story the request stops twice` by:

> . When the person says something about the request while a subagent works, do not wait for its end: pass it on the same way, to the question it speaks of (when they name none: in a story the last stop shown, else the last question that takes words). When the print holds a text for the subagent, send it that text, if your harness can send a message to one at work; if it cannot, `factory free next` hands it over before the step is closed. When you do the step yourself, take it in now. Where no question was asked yet, send the subagent their words as they are and have it record them as theirs; when you cannot send, give them with the next brief you hand on. In a story the request stops twice

- START.md, second edit: the colon after it would make "never answer a stop" the reason for not waiting. Replace `and waits for a new reply, also when the earlier one said to go on: never` by `and the work goes on without waiting; never`.
- `part_said_midwork`: "while you work" is false for a fresh subagent, "the list shown after" for an ordinary question, and a free request has no `findings`. First line and the sentence after "It decides":

> The person said this while this step was at work, to question %(n)s of the step "%(stage)s" (every reply in order, the later one decides; what was asked is the field `text` of `%(task)s/questions/%(n)s.json`):

> Look what it touches and change that, first where your brief has you record it, then in the work. In a story: what your step may write you revise, a changed plan with the `findings` row that begins `Plan changed:` and names `question %(n)s`; what it may not write you name in a `findings` row of your own that names `question %(n)s`, with `send_back` where your brief lets you send something back. In any other request your record file says what you changed and what another step has to change.

- `docs/story.md`, "The two stops": `Words said after it has gone past open nothing again: every later brief carries them.` becomes `Words said after it has gone past open no stop again: the step at work takes them in, and every later brief carries them.`

**F6. Tests. Fix before build.** Rows 1 and 3 stay; row 1 must say "in its last part", or it goes red or proves nothing. Missing, strongest first: words in an early part stand after the part's own text and are not handed again (F1); words at the list, then close: `done`, no brief (F2); an ordinary question in a free request: one turn at the executor, none at the checkers, and none for an old answer (F3). Row 3 also asserts that `said --option go_on` prints no part. To cut: row 2, which goes through the same branch as row 1 once the gate is written. Row 4 can happen only at a ceiling between two steps: build it there.

**F7. The node. Fix before build.** N2's owns lack `factory/tools/free/next.go`. Present tests that change and are not named: TestStopLiftedByTheirWord ("and this"), TestStopHoldsForWhatWasSeen ("too late" is no longer "not taken in"); with F3 also TestWordsToAPassedStep (its carried row; part B says it keeps its rows) and TestReplyUsedAcrossTheSteps (the third word now reaches the last step).

replacement texts: F1 to F3 and F4's conditions compiled and run on: first part, last part, own open question, gate return, cut, ceiling, list and close, repeat, two returns, older package, ordinary question in both roads. F4's line and F5 re-read in place, not rendered; not re-read: none.

## Seam and class notes

- `status`: `part_in_flight` still names `next` or the same brief again, and both reach the words. No change.
- A cut answer turn of a story step (T6 has no file) is not seen by the gate, as for every answer today; `status` gives the brief again. So "never not at all" holds for the hand-out, not for the worker.
- Words given to the first checker are in the critic's brief as "reply used"; his `send_back` carries them on.

## Spot-checks

- "The step at work gets them never": reproduced on the unchanged reading of `partition`.
- "Its row counts them in `replies`": reproduced, `[1:1]` to `[1:2]`.
- Every caller of `partition`: `ask.go::asked` and tests alone.

probe: none -- a plan gate, no new behaviour in the tree; the blocks were run on a scratch copy.

## Trail

Read: part C whole; part B sections 2 to 4.7, 5.5, 6, 10 to 13; the earlier review; `ask.go`, `stop.go`, `next.go`, `run.go`, `flow.go`, `back.go`, `feed.go`, `state.go`, START.md whole; `free.go` from `startLocked`; `stop_test.go`, `flow_test.go`, `story_walk_test.go`, `back_test.go`; the story rows and shared parts of `assignments.yaml`, `record-schema.yaml`, `free-stages.yaml`; ROLES.md, critic. In part: `factory/RULES.md` (two rules of Universality, the headings). Not opened: the frame plan, part A.

Scratch: `scratchpad/t-11556CWD-1`, `lit` (4.5, 4.7 and the road of 3.2 as written; `Seen` of 4.2 and the asks of 3.2 left out) and `fix` (with F1 to F4). `go vet ./tools/free`: clean in both. Unchanged copy, narrow run: `ok factory/tools/free 28.915s`. More than one run was needed: my mend changed twice.

```
lit A  part 2 handed: replies=[1:2]; no midwork part; then gate tale_build
fix A  part 2 handed: replies=[1:2]; midwork part; then gate tale_build
lit D2 form return: replies=[1:2]; no midwork part      fix D2: midwork part
lit E  close: report step handed, answer=[1], state running      fix E: state done
lit C  go_on: "Send the text below", holds the part      fix C: "the step that asked is passed"
lit J  "factory free next hands it over"; next: gate
lit    free request, words to question 1: gate free_execute, replies=[]
fix    free request: free_execute answer=[1] replies=[1:2]; an old answer alone: no extra turn, done
both H check_return rows 2, waiting 1
```

Red present tests, `lit`: TestShippedStoryWalk, TestStopLiftedByTheirWord, TestStopHoldsForWhatWasSeen, TestFlowRefusalsAndCuts "a question and words at a stop". `fix`: these and the two of F7. The whole package with `fix` ran once and broke off at a nil `held` in TestStopHoldsForWhatWasSeen; the guard in F1 mends it, and after it only the narrow set was run, so the rest of the package is not verified with it.
