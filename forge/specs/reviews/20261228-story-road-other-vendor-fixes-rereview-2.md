verdict: fit_with_fixes

# t-11262JHC: re-review of the fixes of N1 to N3

Reviewed: `git diff 8b0d1d4e4 390b91ed1` in `w/story-road`, 4 files, 12 lines added, 2 replaced. The three fixes are right and complete for their class, and the free road does not change. Nothing blocks. One fix, T1, is to a test row: one line for one, no line added. No code is asked for.

## N1 to N3

- N1 `next.go::hand`: fit -- the wait ends before the brief is recorded, the stop stays open, and it is asked again after the step.
- N2 `stop.go::behind`: fit -- the sentence is now true for a carried stop; the other reader, `replyPart`, asks `q.Carried == ""` first and does not change.
- N3 `assignments.yaml`, `part_final_again` of `story_report`: fit -- "not taken in" is the mark `replyRuns` prints. Every reply given before the brief stands above, so one that does not stand there came later, after the tester's turn. Text, read only.
- the two test rows: fit_with_fixes -- both guard their lines (red before, green after); the first misses the order, see T1.

## Findings

**T1. Does not block, fix before merge. `factory/tools/free/stop_test.go:148`. The row of N1 passes also when the `resumed` row is written after the `stage_start` row.**
It asks only for the last state, and `stage_start` is no state row. With the order turned, `stepOut` reads false, so `status` says "continue" over a working subagent: the very fault N1 mends. The code today has the right order; left as it is, a later edit could bring the fault back with the tests green. Traced, not run as a mutant (see the probe line). Replace line 148 by:

```go
	if err := r.hand(testpkg.Ok(freeTable(s))(t)[5], 0, 1, "again", true); !errors.Is(err, errHanded) || !strings.HasSuffix(strings.Join(kinds(testpkg.Ok(readRows(s, rec))(t)), " "), "waiting resumed stage_start") {
```

**O1. Does not block; older than this diff, no change asked in this round. `stop.go::openStop`.** When a step given back at an open stop ends and the person has said nothing meanwhile, `next` shows the old question word for word, with rows that were ended since. After their `go_on` a second stop shows the change. Reproduced. Nothing is lost and no consent passes for what was not seen; the person reads one outdated list and answers twice. I have no patch that adds no line. Whether it becomes a node is the Lead's decision.

## The edges

Run on the shipped flow, `story_sources` at its stop with a source ended:
- given back: `waiting gate_return resumed stage_start`; `status` names the step at work.
- agreement said while it works: "when the step ends ..."; then a new stop shows the change.
- words said while it works: one answer turn, the words stand in its brief, then a new stop.
- nothing said: the same stop again, with a `waiting` row of its own; one more `next` adds no row.
- cut between `resumed` and `stage_start`: `status` offers `next`, which hands the step with no second `gate_return` and no second `resumed`. With the record mended in between: it waits again at the stop.
- the ceiling met at the give-back: `dead_end`, then `go_on`; `next` hands the step and writes no `handed` row, for the wait has ended.
- time: the given-back step now counts as work and the person's wait ends where the brief goes out. Before, all of it counted as waiting (this last from the code, not run).

Traced:
- two `next` at once: when both read the wait, the second `claim` is refused and writes no row. When the second reads after the first one's `resumed`, two hand-outs are possible, as on any hand-out before this diff.
- a `resume` between the read and the claim: `stillAt` refuses, so no brief is recorded over the person's choice.
- a full record: the claim or the `stage_start` row is refused with the door of `fitted`; `stop` keeps its room.
- `answerTurn`, `checkReturn`, `handOut`: not reached with the last state `waiting` on the shipped tables. `handPage` and `handCut` need a plan or a record file changed during the wait; the same lines serve them.
- the free road: no row has a stop, so an open question parks before the gate and `hand` is not reached.
- `behind` for a carried stop: before the gate it now gives the sentence of a passed stop; at and after the gate the same; at `waiting` and at a ceiling other branches answer.

**Siblings.** Writers of `resumed`: `endWaiting`, `closeList`, `answerAt`, and now `hand`; all go through `claim` with `stillAt`. Readers of `choice` compare with `retry` and `go_on` alone (`lead`, `portionStart`, `withWords`, `pastCeilings`, `stopAtCeiling`), so `handed` meets none. The dashboard reads neither the word nor `resumed` as the end of a hand-out; the new `waiting` row ends the given-back step's window where it should.

## Verdict lines

- tests (Q5): fit_with_fixes -- T1.
- DUPLICATION AND CONSISTENCY (Q6): none found: grepped `claim(`, `endWaiting(`, `stillAt(`, `"waiting"`. `endWaiting` cannot serve here: it returns while a question is open.
- CODE QUALITY (Q7): none found: `hand` is 41 lines, no dead branch.
- one road (Q12): fit -- keyed on the request's state, no name of a language, project or case.
- factory node: fit -- the commit answers `project differs:` and `free agent:`; no harness is named.
- VARIETY and otherwise: fit -- cases tried: agreement, words, silence, cut, mended record, ceiling. None is refused or loses work.
- class completeness: every caller of `hand`, every writer of `resumed` and every reader of its choice walked; no open road left.
- docs: `docs/story.md` stands: its section on the two stops says nothing this diff makes false.
- ratchets, allow rows: none in the diff. Line ends: LF in the index and the tree, as the attributes ask.
- replacement texts: T1 re-read and run: green on 390b91ed1, red on 8b0d1d4e4.
- probe: none valid -- three runs of `mutate_once.py`, all `outcome: invalid`: two hit the runner's time limit, and the third I spoiled by starting it in the same clone while the second call still ran. The limit is three, so none was repeated. In place of a kill: the new test file on the code before the fix.

## Trail

Read: the verdict above; the whole diff and its commit message; `stop.go` and `next.go` whole; `ask.go`, `state.go`, `run.go`, `ceiling.go`, `free.go`, `back.go`, `entry.go`, `flow.go`, `changes.go` and `dashboard/capture.go` in the parts the wait passes through; the rows `part_final_again` and `part_answer_list` of both roads; `docs/story.md` by search.

Ran, in clones in `scratchpad/t-11262JHC-1`, single named tests:
- the new `stop_test.go` on 8b0d1d4e4: both rows red at their own assertions (lines 149 and 219); on 390b91ed1 both green.
- seven walks written for this review, kept as `zz_test.go.txt`; the output of six is in `walk.txt`. The ceiling walk failed there on a wrong ceiling name of mine; it was run again with the right one and its output was read, not kept.

Not checked: the whole package, the Go checks, the eight mutants of the machine run, and CI. No remote branch in the worktree holds 390b91ed1. Nothing was written in `forge2-wt/story-road`; its status is clean at 390b91ed1.
