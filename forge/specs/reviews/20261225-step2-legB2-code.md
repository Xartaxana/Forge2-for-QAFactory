reviewed:f797ab14
verdict: fit_with_fixes

Leg B2 of story flow step 2, the diff af7738f3..f797ab14. I found no road to `done` with a problem left, and no free road that changed. Five fixes, F1 to F5. None blocks this leg; F3 blocks the step's CI. All belong in this round.

## Findings

**F1. No test holds the early read of the record at the stage where only that read protects.** `next.go::next` opens the record before anything is written. At `report` the gate is T4, which reads no record, so this read is the one guard there. Mutant m2 (the read removed) leaves the tests at f797ab14 green, because `story_test.go::TestStoryRoute` damages the record at `sources`, where `stepWorked` reads it anyway. At `report`, with a good `save.json` and a damaged record, the code refuses and writes nothing; the mutant writes `done`. The test names at df1e832d show no such row either (names read, the mutant not run there).
Fix (`factory/tools/free/story_test.go`, `TestStoryRoute`, the damaged-record case; not blocking): damage the record while `report` is in flight with a good `save.json`; expect the same refusal and a byte-equal rows file.

**F2. The dead end of a group does not say which group stopped.** With group b of a, b, c failing, the person reads: `The step "tests" stopped ... groups of checks not led: c. (retry) Run the step "tests" once more`. Group b is named nowhere, and `status --task` prints the same text (edge 14 asks for the group's name). The `dead_end` row holds only the number 2.
Fix (`factory/tools/free/story_gate.go::storyLeft`; not blocking): take the row from `st.freeRow()` and set its `Label` to `ledLabel(r.led, st.ID, <group_name of stepRow>)` before `deadEnd`. Neighbours with the same bare label: `ask.go::askText` and `next.go::door`; use `ledLabel` with `r.group` there when `Story` is set.

**F3. `pages_check/due.go::StoryPredicates` is reachable from tests alone, so CI's go-dead is red.** Leg B2 should not read it: `run.go::predicates` splits by `Gates`, `ReadGateRules` refuses a word outside `gatePairs`, and `Check` answers a word with no function as unknown. It cannot simply move to a test file, since tests of two packages call it.
Fix (`factory/tools/pages_check/due.go`, with `exit_check/predicates_test.go:115` and `pages_check_test.go:347`; blocks the step's merge through CI): delete it. In the `exit_check` test compare the map's keys with the predicates of the shipped gate rows that are not in `FreeForms`; `checkGateRows` already demands a row for every story pair. In the `pages_check` test drop the last term. The files are leg A's, so the Lead widens the owns.

**F4. Two comments no longer say what the code does.** `run.go::deadEnd`: the new words were pushed into the middle of the old sentence and give two brackets in a row. `run.go::gate`: "any other -> a debt row" is false for a story, where any problem is a dead end.
Fix (`factory/tools/free/run.go`, both comments; not blocking).

**F5. The commit names no invariant.** Part S2 names AR-19 and AR-23 for N1.
Fix (the round's commit message; not blocking): name both and how each is kept.

## The 14 edges

1. fit -- stages and groups go in turn, a retry gets its own group, and `finish` runs after the last. `pos{i, 0}` after a group's gate leads to the next owed name.
2. fit -- probed: five words with quotes, a slash, `%(task)s` and double blanks; no check; a check moved to another group; a late group. Names kept their numbers and all were led above `groups_max`.
3. fit -- live gives one question, comparison and night `stopped` with the problems in `why`. No `debt` row for a problem, no next brief. See F2.
4. fit -- probed at `report` and at the list; see F1. `resume --choice stop` ends the request in both.
5. fit -- an empty step is handed again with `cut`, no return spent; one row leads to the gate. With T4 it asks for `save.json`.
6. fit -- eight broken forms of `save.json` probed: one return, a dead end, no `saved` row. `gateSave` is untouched.
7. fit -- a plan whose checks have no `then` passed with no return. In a return the notes stand under "Seen, not owed:", not in the `gate_return` row.
8. fit -- two rows of group a did not pay for group b. A grouped stage with no name in its row is an error, never the empty word.
9. fit -- `Family` in table order, split by predicate; no row at all becomes an unknown, which is a problem.
10. fit -- a cut between `saved` and `done` keeps one path line. A cut before `saved` writes a second one in a printed session, as the free road's comment already says.
11. fit -- `seq`, `group_name`, `knowledge` on first, cut, returned and answer rows.
12. fit -- `mirror` at its three places, `bugDoor` in `hand` and `park`, as part S2 N4 places them; a free request calls neither.
13. fit -- group 2 of 3 stops, retry hands 2, its gate leads 3. A gate row cut before its dead end, or one with unreadable `problems`, still ends in the dead end.
14. fit_with_fixes -- labels are right in flight; F2 at the dead end.

## The builder's choices

- `pathLine` over `pathOf`: right. The plan is now read before the "already ended" check, but both callers have a plan.
- `deadEnd` with a variadic group: right. `ceiling.go` builds `deadAsk` without field names, so a new field there would not compile.
- A row not written by `factory` counts as the executor's: right today, since a load refuses any other author. Step 3 must write its rows as `factory`.
- A waiting story whose gate cannot run prints a line in `status`: right, and the dispatch asked for it.

## The siblings

- The reply to the report's list: not a defect of this leg; step 4 owns the text. Probed: answers written to `work.json` cost the one return, and any other problem after that is a dead end at once. Fix line for step 4 (`data/assignments.yaml`, `part_answer_list`): name `save.json` for a story in the bracket that lists the record files.
- A ceiling during a retry, then `go_on`: not a defect in the case I ran. The ceiling stopped the retry's own hand-out; after `go_on` the same group was handed and the story reached `done`. `lead` drops both ceiling rows through `pastCeilings`. I did not run a ceiling at the retry's later return.
- `StoryPredicates`: F3.
- `ceiling.go::doneSteps` prints a story's groups as "tests 1": the other session's file, record L-648EEQ.

## Verdict lines

- tests: fit_with_fixes -- F1. m1 and m3 are killed, but by an index panic: `TestStoryDeadEndInAGroup` reads `rs[-1]` when no dead end exists. A check before the index would name the fault.
- class completeness: axes walked: form of `save.json`, group word, damaged record by stage, mode, cut points, late and moved checks. Leftovers: F1, F2.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- `owed` and `notLed` repeat one read (cut 1). `groupOf` is the one reader of a check's group (grep `check_group` over `tools/free`). The gate, `hand`, `saveFile` and `pathOf` are shared with the free road.
- CODE QUALITY: fit_with_fixes -- F4. No function in the changed files is over 60 lines, by a line count of each.
- one road: fit -- no stage id, group word, section, language or project name in the code; the action word `story` is the factory's own (Q24).
- factory node: fit -- `project differs:` and `free agent:` stand in the builder's dispatch; nothing names a harness.
- VARIETY: fit -- an unknown word of a group is led under its own name; an unknown gate row is a named problem, then a question.
- otherwise: group word `%(task)s` -> led as written; predicate with no code -> unknown, never met; `path` with a string row -> returned; a mode other than live -> `stopped`; `problems` that is no list -> the gate runs again.
- free request: fit -- its test files and goldens are not in the diff, its tests pass, and each changed condition equals the old one when `Story` is nil.
- ratchets: no row changed. The universality scan on a copy lists no new default of this leg.

## Size

388 code lines without comments (435 with them) against 275: 1.4 times. Every function serves an edge. Cuts, about 15 lines:
1. `story.go::owed` and `story_gate.go::notLed` each read the rows and the record, then call `groupsOf`. Make `groupsOf` the runner's method that does both reads: about 8 lines.
2. `story_gate.go::storyLeft`: one `maker` with `part` and `fill` in place of `render` plus `RenderBrief`: about 7 lines.

Not cuts: `stepRow` (the gate after a cut and leg B3 need the name from the row), `waitingGate` (see below), `bugDoors` (keeps the free road out).

## What leg B3 must know

1. `state.go::waitingGate` already does what `factory exit check` needs: a runner, the stage and group of a row, `r.problems`. Give it the row in flight; do not write a second one. The diagnostics are in `r.seen` afterwards.
2. The group's word is `group_name` of the step's `stage_start` row. `r.group` is set only on `next`'s road.
3. Take the unread record's refusal from `storyRecordOf`. At `report` the gate reads no record, so the verb must open it itself.

## What step 3 must know

1. A second group cannot declare an empty outcome for a section the first group left empty, or filled: `record.Add` refuses it ("revise the empty outcome or stale the existing rows first"). Probed with groups a and b, both empty. The seams name the marker beside rows; the pair of empties has the same cause (`history.go::liveSet`, key without the group).
2. An error of `mirror` after the `gate` row stops `next` before `left`; the next call finishes it through `overGate`, so no problem is lost.
3. `seq` in `stage_start` is read after the brief is made, so it includes what `mirror` wrote.

## Trail

- Read: both dispatches, the diff whole, part S1 (S1-4, edges), part S2 (to the end of N1, N2 and N4 by grep), seams sections 1 to 3, 9, 11, part D by grep, RULES.md in part (contracts, code, universality, one way, continuity). Code: `run.go`, `next.go`, `lead.go`, `story*.go`, most of `ask.go`, `free.go`, `save.go`, `state.go`, `exit_check`, `record/edit.go`, `history.go`, `story.go`, `due.go`. Not read: the frame plan.
- DoD on a plain copy of f797ab14: build and vet silent; `ok` free 16.248s, rows 0.399s, record 1.569s, exit_check 0.603s, pages_check 0.245s, cmd/factory 0.893s.
- probe: `go test -overlay` on the copy, as the dispatch orders; control `ok` 1.049s. m1 (`storyLeft` never stops): killed. m2 (early read removed): survived; run again over my `report` probe it gave `done`. m3 (every group counts as led): killed.
- Behaviour probes: a scratch test file of 17 tests in a second copy. Its first runs had errors of its own (a mode flag that does not exist, an empty group word, a bad knowledge source), corrected and run again.
- Not run: CI (the branch is not pushed), and the tests of df1e832d, which changes test files only.
- `git status --porcelain` of the worktree prints nothing. Scratch: /tmp/claude-0/s/647587854664/scratchpad/t-11037EEQ-1.
