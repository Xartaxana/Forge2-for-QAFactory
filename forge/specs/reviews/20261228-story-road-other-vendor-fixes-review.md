verdict: blocker
failure_class: capability

# t-11258JHC: the Lead's fixes of the other vendor's review of the story road

Reviewed: `git diff a9dc37249 6120a96b7` in `w/story-road`. One finding blocks (F1). It is a new state made by the fix of 1.2 / 4.1. The other seven are to be fixed in the same round and do not block by themselves.

## Verdict lines

- 1.1 / 4.2 `ask.go::consumed` and its callers: fit -- probed on the shipped flow: words, then words, go_on and words again while the step works; the next brief holds all four replies, and a new stop follows.
- 1.1, the final list: fit_with_fixes -- F3.
- 1.2 / 4.1 `stop.go::openStop`, `liftStop`: blocker -- F1.
- 1.3 `next.go::keepPart`, `givenOut`: fit -- code right on both roads; one mutant survived, F4.
- 2.2 `askAnswers`: fit -- the writer refuses a blank text (`fields.go:107`), `Live` returns a fresh slice, a row with an account and a text still counts.
- 2.4 `openAt`: fit -- run at every hand-out of the shipped walk with no error; `problems` writes nothing.
- 3.1: fit_with_fixes -- F8. 3.2, 3.3, 3.4, 3.5, 3.6: fit. 3.7: fit_with_fixes -- F6.
- 4.5: fit_with_fixes -- F2, F7.
- D-166CWD sentence in the six briefs: fit -- "Whenever you end" covers a part, a living worker, a return and a leader who does the step himself; "these commands" reads as the record's.
- D-166CWD sentence in `START.md`: fit -- a lost worker has its own road in the print of `status`, a leader with no subagent has the sentence below it.
- marks 1.4, 2.1, 2.3, 4.3, 4.4: fit -- read at the source; the code does what each mark says, and I hold no fact they leave out.
- free road: fit -- `consumed` is unchanged for a question that is no stop; the one new refusal is a page never handed out; a row with no `page` reads as page 1, as `gateHanded` reads it.
- tests (Q5): fit_with_fixes -- F4 and the row in F1.
- DUPLICATION AND CONSISTENCY (Q6): none found: grepped the callers of `consumed(`, `taken(`, `liftStop(`, `givenOut(` and the readers of `"replies"`; `openAt` lost its second calculation.
- CODE QUALITY (Q7): none found -- `keepPart` and `givenOut` are short, no dead branch.
- one road (Q12): fit -- the part check serves both roads; the `q.Stop` branches key on the question's own field.
- factory node: fit -- both commits answer `project differs:` and `free agent:`; no harness is named.
- VARIETY and otherwise: fit -- cases tried: a project's own mode word (link or reason), a checker number out of range (refused as no part), a brief row with no `replies` (reads as before; `brief` always sets the field, so no story row lacks it), a wait with a second open question (F1's patch keeps it open).

## Findings

**F1. Blocks. `factory/tools/free/stop.go:76-77, 105-112`. A stop lifted while the request waits on it leaves the request `waiting` while the next brief is being worked on.**
Before the fix `openStop` returned at an open stop, so the request parked again. Now `liftStop` carries it, and nothing ends the wait: `endWaiting` ran at the head of `next`, when the stop was still open.
Reproduced on the shipped flow: `story_sources` stops, the standing word is recorded (by hand, or by the report step of another story), `next`. Rows: `waiting, carried, stage_start`. `status` then prints `state: waiting` and `answers in; continue: factory free next`, in place of "The step ... was handed out at ... ask the person before you go on". Two results:
- A second chat is told to run `next` over a working subagent, which is what the new sentence in START forbids. The gate then judges a half-written record and spends the step's one return.
- `ceiling.go:192` counts the whole step as rest, so its time never reaches the ceiling.

`ask_test.go::TestAgentLedQuestionAndAnswerBrief` already holds the rule for the answered case ("the wait ended when `next` took the answer on").

Fix, in place of the last line of `liftStop`:

```go
	err := appendRow(r.s, r.rec, Row{"kind": "carried", "n": q.N, "stage": stage, "why": "lifted by the person's standing word"})
	if err == nil {
		rs, err = readRows(r.s, r.rec)
	}
	if err == nil { // the request may stand at this very stop: the wait ends with it
		_, err = endWaiting(r.s, r.rec, rs)
	}
	return err
```

Test, in `stop_test.go::TestStopLiftedByTheirWord`, in place of the `if n, q := stopped(t, r); ...` line of the cut:

```go
			testpkg.Must(t, appendRow(r.s, rec, Row{"kind": "waiting", "stage": step, "open": []int{2}})) // or they were asked already
			stopped(t, r)
			if n, q := stopped(t, r); n != 2 || !q.open() || !slices.Equal(kinds(testpkg.Ok(readRows(r.s, rec))(t))[2:], []string{"waiting", "carried", "resumed"}) {
```

The second `stopped` guards `!q.open()` in `liftStop`, which no line of this test held (mutant 2). Without that guard a stop answered in words beside another open question would be carried, and the words would reach no step.
Cost: +7 lines of code, +2 of test. I found nothing in the range to cut for them that guards less, so the Lead names the cut or takes the count over 2500. A condition that skips the lift while the request waits would cost no line, but it asks again for a stop they lifted.

**F2. Does not block. `factory/docs/story.md:71`. The new sentence can be read as false.** "every expected result needs a result, unless it is checked by hand, a link to a test or the reason ..." reads as if a result checked by hand needs no result. `askResults` asks one of every expected result. The old order did not say this. Replacement for the clause from "after testing" to "every target an account;":
"after testing every expected result needs a result, and a cause when it failed; one that is not checked by hand also needs a link to a test, or the reason no test can prove it; every check needs a case or a reason, and every target an account;"

**F3. Does not block. `factory/data/assignments.yaml:473` and the `part_final_again` row of `story_report`. The final list's half of 1.1.** Reproduced: a second reply to the list, said while the tester works on the first, goes to no tester. The mark is right that it is not silent: the report's brief prints it as "not taken in". The free road closes the same gap with one sentence in both of its rows ("read the list's `questions/<n>.answer.md` once more: a later reply is added there"). The story's two rows lack it, so a correction is named where the free road takes it in. No line is added. Replacements:
- `part_answer_list` of `story_test`, in place of "and why; then end.": "and why. Before you end, read the list's `%(task)s/questions/<n>.answer.md` once more: a later reply is added there, and you take it in too."
- `part_final_again` of `story_report`, before "Your last message:": "Before you end, read the list's `%(task)s/questions/<n>.answer.md` once more: a later reply is added there; name it in the report as not taken in."

**F4. Does not block. `factory/tools/free/flow_test.go:135`. The row for a checker that has not begun does not guard the checker's number.** It is said during `tale_build`, when no checker is out, so the stage alone refuses it. With `num(row, "group") == k` removed from `givenOut` the test stays green, and a reply for checker 2 given while checker 1 works would be stored. Move the line, unchanged, to stand after `holdsAll(t, out, nil, "Before that")`, where checker 1 is out. No line is added. Ran green there; with the mutant, checker 1's page 1 would make `givenOut` accept it (traced, not run).

**F5. Does not block. `factory/tools/free/ask.go:616`. "recorded; the step gets it when it ends" is printed for `go_on` too, and no step gets that.** `partition` drops consent. Words said just before it do not go to the step either, though the same print promised that. Replacement: `return "recorded; when the step ends, words go to it, and an agreement holds for what was shown"`; in `stop_test.go:94` the wanted text becomes "when the step ends, words go to it".

**F6. Does not block. `factory/craft/check-selection.md:124`. A sibling of 3.7.** The example of a test plan still says "Left open by the critic: each point the plan critic did not close". This is a core page of `story_plan`, whose plan no critic reads. Replacement for that part: "Left open: each point that whoever judged the plan did not close, fixed by a later stage where it can be, and the report names what stays."

**F7. Does not block. `factory/START.md:31`.** "give the reply to each part but the last back with" makes the reader start again. Replacement: "give back the reply to each part but the last with".

**F8. Does not block. `factory/data/assignments.yaml:424`. An otherwise.** A plan whose checks are all manual has no first test, and the part names no end for that. Replacement for the last sentence: "Write the first test, and when it is ready for its first run end with your reply: the test's file and name, and the command that runs it, or that no test is to be written; the rest come after that."

## Seam and class notes

class completeness: states of a stop walked: open, waiting, waiting beside an open question, answered in words, consented, carried, cut before the carry, replaced, passed. Only waiting fails. Parts: given out, given out twice, a later one, one past the end, page 0, a checker not begun, on both roads. Prints of `said` and `status`: F5, F1.

A second reply to an ordinary question while its step works still opens no turn. `said` says so, and later briefs carry the words. This is the free road's own rule and the diff does not change it.

architecture: no frame invariant is named by the commits; a producer (`carried`) and a reader (the state row) parted in F1.

ratchets and allow rows: none in the range. CRLF: none in the range or in the base file read.

replacement texts: F1 to F8 re-read. F1's code was run with the stop answered beside it, a second question still open, and a cut; F4 ran green in its new place; not run: F2, F3, F5, F6, F7, F8 (texts).

## Spot-checks

- control: TestAskAndSaidRefusals, TestFlowWalkFromStartToDone, TestStopLiftedByTheirWord green at 6120a96b7.
- probe 1: `next.go`, `num(row, "group") == k &&` removed, TestFlowWalkFromStartToDone -> outcome: survived (F4).
- probe 2: `stop.go`, `!q.open() ||` removed, TestStopLiftedByTheirWord -> outcome: survived (F1).
- probe 3: the same mutant over F1's patch and test -> outcome: killed.
- F1's test: red without the patch, green with it. With the patch TestStop*, TestFlowWalkFromStartToDone, TestAgentLedQuestionAndAnswerBrief and TestShippedStoryWalk are green.
- CI: the last green run (52185384799) is of a9dc37249, the base. The reviewed head has no CI run that I found.
- The Lead's machine run had written nothing by 00:01 UTC, so its package tests, Go checks and four mutants are not part of this verdict.
- The 2500 count is the dispatch's; I did not measure it.

## Trail

Read: the other vendor's review with its marks; the whole diff; `ask.go`, `stop.go`, `next.go`, `feed.go`, `back.go`, `flow.go`, `brief.go` whole; `run.go`, `state.go`, `story_gate.go`, `ceiling.go`, `record_cli.go`, `storage.go`, `fields.go`, `dashboard/factory.go` in the parts named; the story rows of `assignments.yaml`; the head of `record-schema.yaml`; `docs/story.md`; `START.md` (Work on one request); the stop part of `docs/safety.md`; D-166CWD. Part A was searched for the final list only; parts B, C and the seams were not reread.

Ran: a clone in `scratchpad/t-11258JHC-1`, single named tests only, one go process at a time; the runner `forge/tools/mutate_once.py` three times; each time the clone's status was empty after it. Nothing was written in `forge2-wt/story-road`. No story was run with a model; the changed texts were judged by reading.
