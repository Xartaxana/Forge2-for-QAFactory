verdict: fit_with_fixes

# t-11260JHC: re-review of the fixes of F1 to F8

Reviewed: `git diff 6120a96b7 8b0d1d4e4` in `w/story-road`, 8 files. All eight findings are closed as the first verdict words them. No finding blocks. Three new ones are to be fixed in the same round: N1 is a sibling of F1, N2 a sibling of F5, N3 comes from my own replacement text of F3.

## F1 to F8

- F1 `stop.go::liftStop`: fit -- walked on the shipped flow. Stop alone: `waiting carried resumed gate stage_start`, `status` names the step handed out. The words of the patch are the verdict's.
- F2 `docs/story.md`: fit -- word for word; agrees with `askResults`, `askLinks`, `askReds`.
- F3 `assignments.yaml`, two rows: fit_with_fixes -- word for word; see N3.
- F4 `flow_test.go`: fit -- moved to where checker 1 is out; the mutant that survived is now killed.
- F5 `ask.go::saidNext` and its test: fit_with_fixes -- word for word; see N2.
- F6 `check-selection.md`: fit -- word for word.
- F7 `START.md`: fit -- word for word; no twin of the old wording left in `factory/`.
- F8 `assignments.yaml`, `first_case`: fit -- word for word; the next part reads right after it.

Every changed line of the diff belongs to one of F1 to F8; nothing else was changed.

## The edges of F1

- beside a second open question: `waiting carried`, the request keeps waiting with that question alone; once it is answered, `resumed stage_start`. Run.
- a run nobody attends: `liftStop` returns before it writes; `asked` carries. Rows after `resume --choice without`: `waiting unattended resumed`. Run.
- after an answer in words: `!q.open()` returns before it writes. Traced; the test's second `stopped` holds the guard.
- a cut between `carried` and `resumed`: `status` says "answers in; continue", which is true there, for no step is out; `next` writes `resumed` once, no second `carried`, and hands the next step. Run, rows cut by hand.
- a failed read of the rows between the two writes: the error ends `next`, and the rows are those of the cut above, so the next `next` heals it. Traced.

**The other writers of a carried row: not the same class.** `ask.go::carry` runs only when `unattended(rs)`. A mode other than live never parks, and `without` writes `unattended` and `resumed` in one append, so `waiting` is never the last state there. `closeList` writes its `carried` rows in one append with `resumed` too.
**The other caller of `endWaiting`** is the head of `next`: right for all it can end. What it cannot end is N1.

## New findings

**N1. Does not block, fix before merge. `factory/tools/free/next.go::hand` (through `run.go::gate`, `giveBack`). A step given back at an open stop leaves the request `waiting` while the step is worked on: F1's state by another road.**
Older than this diff. `asked(first)` lets the gate run at an open stop, and `gate` gives back before `openStop`. Reproduced on the shipped flow: `story_sources` waits at its stop, a source its requirement names is ended, `next`. Rows: `waiting gate_return stage_start`, last state `waiting`; `status` names no step at work. When the person then agrees, `said` prints "continue: factory free next" over a working subagent. A lifted stop takes the same road, since the lift stands after the return. It needs a record changed while the request waits, and a step not returned before; hence no blocker.
Fix, in `hand`, before the `appendRow` of `startRow` (it covers every brief handed):

```go
	if lastState(rs) == "waiting" { // a step given back at an open stop: it is at work again, so the wait ends and the stop stays open
		if err = claim(r.s, r.rec, stillAt(lastKind(rs, stateKinds...), r.rec.ID), Row{"choice": "handed", "stage": st.ID}); err != nil {
			return err
		}
	}
```

Test, at the end of `stop_test.go::TestStopHoldsForWhatWasSeen`:

```go
	testpkg.Must(t, appendRow(s, rec, Row{"kind": "waiting", "stage": "tale_gather", "open": []int{6}})) // and given back at the open stop
	if err := r.hand(testpkg.Ok(freeTable(s))(t)[5], 0, 1, "again", true); !errors.Is(err, errHanded) || lastState(testpkg.Ok(readRows(s, rec))(t)) != "resumed" {
		t.Errorf("a step is at work while the request waits: %v", err)
	}
```

F1's lines stay: without them a question of `changes` opened in the same gate would get no `waiting` row of its own. No reader keys on the new `choice` word. Cost: +5 lines of code, +5 of test.

**N2. Does not block. `factory/tools/free/stop.go::behind`. Words to a lifted stop whose step is at work again get F5's sentence, and it is not true for them.** Reproduced: the stop is lifted beside a question, the question is answered, the step works, words to the stop print "when the step ends, words go to it". `partition` drops a carried question, so the step never gets them; the next step's brief holds them. The sentence for a passed stop is the true one. Fix, the last line of `behind`:

```go
	return q.Stop && (last == "gate" || q.Carried != "") // a carried one goes to no step either
```

Test, in `TestStopLiftedByTheirWord`, after the check of the cut, inside `if lifted`:

```go
			holdsAll(t, saidQ(t, r.s, rec, 2, "and this"), []string{"every brief from the next on carries these words"})
```

The other reader of `behind`, `replyPart`, asks for `q.Carried == ""` first, so it does not change. Cost: no line of code, +1 of test.

**N3. Does not block. `factory/data/assignments.yaml`, `part_final_again` of `story_report`. My F3 text can make the report say a false thing.** The tester now reads a later reply from the file and takes it in. `taken` counts only what briefs held, so the report's brief still marks that reply "not taken in", and the new sentence tells the report to name "a later reply" so. A correction that was taken in would be reported as not taken in. Two replacements in that row:
- "Hold each answer above against the newest rows; one missing there is named in the report as not taken in." becomes "Hold each answer above against the newest rows, one marked \"not taken in\" too: the tester may have read it late. One missing there is named in the report as not taken in."
- "a later reply is added there; name it in the report as not taken in." becomes "a reply that does not stand above came later; name it in the report as not taken in."

## Verdict lines

- tests (Q5): fit -- both changed rows kill their mutants; N1 and N2 bring their own rows, red on the reviewed code.
- DUPLICATION AND CONSISTENCY (Q6): none found: grepped `endWaiting(`, `"carried"`, `"resumed"`, `.hand(`; the fix reuses `endWaiting`.
- CODE QUALITY (Q7): none found: `liftStop` is 18 lines, no dead branch.
- one road (Q12): fit -- no name of a language, project or case; the branch keys on the question's own state.
- factory node: fit -- no new choice, no harness named; the commit answers `project differs:` and `free agent:`.
- VARIETY and otherwise: fit -- cases tried: a stop alone, beside a question, unattended, answered, cut, given back (N1), words to a carried stop (N2).
- class completeness: a request left `waiting` with a brief out: every caller of `hand` walked (`answerTurn`, `checkReturn`, `handPage`, `handCut`, `handOut`, `sendBack`); only `sendBack` from the gate reaches it on a shipped flow (N1).
- ratchets, allow rows: none in the diff. Line ends: LF in the index and the tree, as `.gitattributes` asks.
- replacement texts: N1, N2, N3 re-read. N1 and N2 were run together: given back at an open stop, then agreed while the step works (a new stop shows the change), and words to a lifted stop. N3 is text, not run.

## Trail

Read: the first verdict; the whole diff; `stop.go` whole; `ask.go`, `next.go`, `run.go`, `state.go`, `ceiling.go`, `free.go`, `story_gate.go`, `back.go` in the parts the wait passes through; the tests changed; the rows `moment`, `part_answer_list`, `part_final_again` and their twins of the free road.

Ran, in clones in `scratchpad/t-11260JHC-1`, single named tests, one go process at a time:
- probe 1: `stop.go`, the `endWaiting` call of `liftStop` removed, TestStopLiftedByTheirWord -> control green, outcome: killed.
- probe 2: `next.go::givenOut`, `num(row, "group") == k &&` removed, TestFlowWalkFromStartToDone -> control green, outcome: killed.
- four walks of the shipped flow (alone with the cut, beside a question, given back, unattended), written for this review.
- the test rows of N1 and N2 on the reviewed code: both red. With the patches: TestStop*, TestFlowWalkFromStartToDone, TestShippedStoryWalk, TestAgentLedQuestionAndAnswerBrief, TestUnattendedCarriesTheQuestion green; gofmt names no file.

The machine run's output was empty when I last read it, so the package, the Go checks and its seven mutants are not part of this verdict. The reviewed commit has no CI run: `origin/w/story-road` stands at a9dc37249. The line count of the branch was not measured. Nothing was written in `forge2-wt/story-road`.
