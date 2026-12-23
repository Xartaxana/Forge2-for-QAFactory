# Re-review: one road, claims, launch variables, launch rows (t-10817IMT, t-10818IMT)

Reviewed: `git diff 8891dfe4 9f8b4423`. What the first review found fit was not read again.

- A2: fit_with_fixes -- findings 1, 2; the claim left nothing behind it, no pair of commands writes anything new
- C: fit_with_fixes -- findings 2, 3
- R: fit_with_fixes -- finding 4
- t-10817IMT: fit_with_fixes -- nothing blocks
- t-10818IMT: fit_with_fixes -- nothing blocks
- tests: fit_with_fixes -- finding 4; one of three probes gave a kill, two ran out of time
- one road: fit -- one printed text, no harness name in the diff
- factory node: fit -- no new form or limit on a harness; five variables less to know
- VARIETY: fit -- an unset, empty or odd launch variable stops nothing; an empty `FACTORY_STORY` is refused with its door where a ticket is read
- DUPLICATION AND CONSISTENCY: finding 4 (a test); in code none found: grep of every removed name over factory, measure, forge/tools, forge/hooks
- CODE QUALITY: fit_with_fixes -- findings 1-3
- class completeness: axes walked: the pairs of commands below; `without` at a question, at a new and at an old dead end; the five variables and `FACTORY_STORY` none, same, other, empty; readers of `choices`, `claim`, `duration_s` and `launches.yaml`

## The first review's findings

- 1 (two doors at an old dead end): fixed, `state.go::view`; the row in `TestRunnerLedRequestOnlyStops` now holds a question and asserts it is not printed.
- 2 (CI): fixed. All 17 jobs of pull request 137 are green on 9f8b4423, `all-green` among them; `Transcripts` handles the error, `moneyKey`, `StageSession`, `goneWithout`, `ReadLaunches`, `FindLaunch` are gone.
- 3 (checker restart nobody reaches): fixed; `fresh`, `retireSaid`, `afterDeadEnd` are gone, `lead` hands the planner again.
- 4 (second return lost its guard): fixed, `next_test.go` asserts two `gate_return` rows after the retry.
- 5 (START.md, two harnesses): fixed, names the list, the field and the file.
- 6 (release notes, "Access is denied"): fixed.
- Nits: all fixed (register's usage line, the free row, one word "harness", the capital letter, the hand-over clause, the test's last row, the `probe/` folder, the `StartEnd` comment).

## New findings, none blocking

**1. `claim` keeps forms only tests use (A2).** `state.go::claim` takes a `kind`, and both product callers (`ask.go::endWaiting`, `free.go::answerAt`) pass `resumed`; a nil `pre`, handled in `claim` and `claimRows`, comes from two tests alone. The kind check in `claimRows` can refuse only a test's call. Fix: drop `kind` from `claim`, the nil branches and the kind check with its row in `TestClaimsAndRows`; let `TestSaversRefuseAfterTheEnd` append its `stopped` row by `appendRow`.

**2. Comments and test names still speak of a takeover (A2, C).** `journal.go`, comments of `Ended` and `EndedWithFile`: "a takeover rerun"; the same words were changed in `save.go`. Also `TestTakeoverAtAFailingGate`, `TestTakeoverAtAKnowledgeOnlyGate` and comments in `run_test.go`, `save_test.go`. Fix: "a rerun of a cut step".

**3. A loop over one name (C).** `project_test.go::installed`: `for _, k := range []string{"FACTORY_STORY"}`. Fix: the two calls without the loop.

**4. A test that repeats two others (R).** `walk_check_test.go::TestShippedLaunchesNameNoFreeStage`: the walk case "a launch of a free stage" shows that such a row is a finding, and `TestWalkRealTree` in the same file holds the shipped tables to no finding. Fix: delete it.

## Seen, not from this diff

Two `free next` at the same instant were never guarded on the agent-led road: at the base `next.go` already passed an empty claim. Such a pair can hand one stage twice (two `stage_start` rows; seen on the head, at 8891dfe4 by reading) and, at the last stage with no session id, writes two gate rows and two path lines (seen on both). The removed claim does not change this. If the Lead wants it closed: a proposed node, one check-and-append of the gate row as `stillAt` does for answers; owner: the Lead.

## Spot-checks

- Claims. At 8891dfe4 the only `newRunner` call outside tests passes `""`, so `holds` and `ErrClaimLost` could not fire there. Pairs run on the built head binary, 4-5 times each:
  - next + next, stage handed: one or two handed briefs; the same on 8891dfe4 is by reading, its run was cut by the time limit
  - next + stop: `stopped` is the last row every time, `next` refused
  - retry + retry: one `resumed`, the other refused
  - retry + stop: `resumed`, then `stopped`, both by the rules
  - next + next after a retry: the planner handed twice, or handed and returned at once
  - next + next after an answer: one `resumed`, one or two briefs, the words kept
  - said + next, said + without: the words are in the question's file every time
- Not finished in time: next + stop at the last stage, said + said, without + next, next + stop after an answer. By reading: `appendRow` and `claimRows` read the rows under one lock, and `saveOnce` and `doubtOnce` ask `mayWrite` first.
- Head driven through a planner dead end, `without` (refused, "retry, stop"), retry, a second dead end ("it failed again after your retry"), stop. `status` and the refusal offer the same two choices. After the stop every verb refuses and writes nothing.
- A question answered `without`: `unattended`, `resumed`, `carried`, then the request goes to `done`; rows equal to 8891dfe4.
- Head against 8891dfe4 on four whole requests (`planbad`, `question` with `without`, `happy`, `happy` with a stop): the prints differ in the changed texts and in `stage time: 0 s; `, now absent. The dead-end row loses `choices`; nobody reads it (grep over factory, measure, forge).
- The five variables set (two of them empty): on `planbad`, `question` with `without` and `happy`, prints, briefs, rows and journal equal the run without them. That run covers `free`, `journal`, `knowledge`, `dashboard page`, `host_adapter list`, `install`, `record`, `exit_check`.
- An old agent-led dead end listing `without`: refused, nothing written, `retry` hands the stage (the test). No 1.0.0 record holds one: at the base `choicesFor` gives no `without` to the plan form, the agent-led road's one dead end.
- Story flow, base against head: with no variable set `record start`, `load`, `add` and `exit_check` answer the same, refusals included. Different, as the plan names: `FACTORY_KIND` no longer stops them; `exit_check` reads the record with a ticket set, and with an empty or another story's one too (it only reads); an empty `FACTORY_STORY` is refused by `record` with "unset the variable".
- Savers after a cut: `TestEndPrintAndSaversRunOnce` keeps one `saved` row and one path line; read, green in CI.

## Trail

- Read: the diff whole, tests included; head next.go, run.go, state.go, free.go, ask.go in the parts the diff touches; caller.go, exit_cli.go; plan sections 4, 6, 7, 15, 16; forge/FACTORY.md, the free request's exits (true as written).
- Run, in scratchpad `t-10817IMT-crit-2`: `drive.py`, `cmp.py`, `race.py`, `story.py` on the head built from a clone at 9f8b4423. The first start of 21 drivers at once ran into its time limit; the results are of later runs. Three planned whole-request forms (`pages3`, `nowork`, `finalask`) were not rerun.
- probe: `mutate_once.py --root <that clone> --package tools/free`, the clone clean before and after. Three runs:
  - `state.go::requestEnded` without `stopped`, `TestSaversRefuseAfterTheEnd`: `outcome: killed` (a second doubt file)
  - `free.go::offeredAt` with `without` at a dead end, `TestRunnerLedRequestOnlyStops`: `outcome: invalid` (120 s limit, the computer was loaded; its control run was green)
  - `run.go::stages`, `<` to `<=`, `TestNextReturnsOnceThenDeadEndsDebtsAndDrops`: `outcome: invalid` (the same limit)
- CI: `gh pr view 137`: head 9f8b4423, 17 of 17 SUCCESS.

## The Lead's walk of the fix diff (after 9f8b4423)

- 1 fixed: `state.go::claim` writes `resumed` alone, no nil `pre`, no kind check; the test row on another kind goes, `TestSaversRefuseAfterTheEnd` uses `appendRow`.
- 2 fixed: `journal.go`, `run_test.go`, `save_test.go` speak of a cut step.
- 3 fixed: `project_test.go::installed`, no loop. 4 fixed: `TestShippedLaunchesNameNoFreeStage` deleted.
- No new function, branch, state or write path: border 0.
- dropped: two `free next` at once at the last stage double a gate row and a path line -- one agent leads a request and runs one command at a time; the doubled line loses nothing, and a guard would be the claim just removed.
