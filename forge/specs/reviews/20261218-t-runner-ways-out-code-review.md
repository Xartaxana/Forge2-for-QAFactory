# Code review: the free runner's ways out (L-498LOQ, L-492LOQ)

Critic t-10441LOQ, 18.12.2026. Subject: diff 45def67f..a8506037 (14 files, +360/-54) against forge/specs/20261218-runner-ways-out-spec.md sections 2, 9 and 10, and the plan review forge/specs/reviews/20261218-t-runner-ways-out-plan-review.md.

verdict: blocker -- 6 blocking findings (1-6), each a bounded fix in N1's owns; failure_class: capability. The core holds: `holds`, the end rule, `overGate`/`left`/`split`, 1b, the stop through `resume`, and one kill road in CallCancel. The narrow runs and the race run are green.

## Verdict lines

- L-498 takeover (`overGate`, `left`, `split`, 1b): fit_with_fixes -- I1 and I5 hold for T1-T4 (traced). T1 knowledge-only and the agent road have no row (4).
- L-492 claim and end rule (`holds`, `appendRow`, `runStages`): fit_with_fixes -- I2 holds on the launched road. On the agent road the savers have no end check (2).
- L-492 stop (`resume`, `offeredAt`, `answerAt`, entry door): fit -- I3, I4, I6 hold. Every state that has not ended has a way out, and it is tested.
- F1 kill (`CallCancel`, `beats`): fit -- first kill wins through the CAS, `why` is read after `<-stopped`. hello keeps Call. Race run green.
- F2: fit_with_fixes -- (2).
- F3: blocker -- (3).
- F4: fit -- one builder, `refusal`. Its done/stopped text gained the status door.
- tests (Q5): fit_with_fixes -- P1 and P2 killed, P3 survived (4). Gaps judged below.
- one road: fit -- one stop on all three roads. One leftovers step for `gate` and `overGate`. One kill road for cap and stop.
- factory node (`project differs:` / `free agent:`): fit -- 1.4 holds after F1: a stop now ends the launch in flight within one Heartbeat.
- VARIETY: fit -- no axis read. Unreadable `problems` reruns the gate (D4).
- architecture: fit -- the commit names I1-I10 and Q1. Twins: `gate`/`overGate` share `left`; `Call`/`CallCancel` share one body.
- DUPLICATION AND CONSISTENCY: blocker -- 5 (the ended predicate, the state-row guard), 1 (GORACE init copied). Grepped `"stopped"`, `"done"`, `row := Row{}`, `atexit_sleep_ms`, `lastKind(.*"running")` (I7: 0 claim checks outside `holds`), `afterGate(` (only `overGate`).
- CODE QUALITY: fit_with_fixes -- no function is over 60 lines or 3 nesting levels (CallCancel 51 nonblank, overGate 30). There are 9 lines of struct realign churn (6).
- seams: fit -- the stop-clause golden is regenerated. cmd/factory is green. hello caller unchanged.
- ratchets: not read -- the branch is not pushed, so there is no CI run. Finding 1 turns go-errcheck red.
- hygiene: gofmt and vet clean, no CR. No Cyrillic under factory/ (0 added lines; positive control: forge/ diff gives 1, the FACTORY.md bullet).
- class completeness: walked the takeover's inputs (gate row, stage in flight, the dead claim's choice over dead_end, waiting and a chain of claims: 3), every writer of section 5 (24 appendRow, 6 claim, 2 writeRow, matched), the savers on both claim kinds (2), and the "ended" predicate's sites (5).
- probe: P1 killed, P2 killed, P3 survived (Trail).

## Findings

**1 (blocking).** factory/tools/host_adapter/launch_test.go::init calls `os.Setenv` unchecked. It copies the line that go-errcheck flagged in free/stub_test.go. errcheck runs over `./...` with tests (forge/tools/go_checks.py, ci-jobs `go-errcheck`), so CI goes red. Main fixed the original in ede03676 as `testpkg.Must(testpkg.Panics, os.Setenv(...))`. Fix: the same wrap. Proof: CI job go-errcheck green. Duplication: the 6-line block is now in two packages. A `testpkg` helper is outside N1's owns, so I propose a node to the Lead (owner: Lead; files free/stub_test.go::init, host_adapter/launch_test.go::init).

**2 (blocking).** run.go::saveOnce and doubtOnce check only `r.claim != "" && !holds(...)`. Plan review F2 asked for the end refusal on claim "" too. On the led or solo road `next` runs with claim "" (next.go::newRunner). Scenario: a `next` in flight reaches T4 and the stop lands before saveOnce reads the rows. `r.save` -> `knowledge.Add` writes a KN row. Only then does `appendRow(knowledge_written, "")` refuse "has ended". So the why text and the S5 bullet ("nothing ... written") are false on the agent road. This is a re-implementation of `appendRow`'s rule. Fix: move `appendRow`'s switch into one state.go function (for example `mayWrite(rows, claim, id) error`) and call it from appendRow, saveOnce and doubtOnce. Proof, a new row in state_test.go or run_test.go: for claim in {own, ""}, with the last state `stopped`, `saveOnce` and `doubtOnce` return an error, and the knowledge store and the collect files are unchanged. This also closes the builder's F2 test gap.

**3 (blocking).** run.go::entry, F3 is only partly done. The branch covers one case: the last claim row carries a choice, a dead_end precedes it, and no stage_start follows it.
- (b), prescribed by plan review F3 ("When the choice is `retry` and the gate follows it, set `r.once`"): not done. Rows: dead_end T1, running(retry), stage_start T1, gate T1 ["p"], runner dies. A takeover goes `takeover` -> `overGate` -> `planLeft` with `r.once == ""`. The dead end says `part_why_form`, not `part_why_retry` (13.8, M8).
- (c), sibling: a chain. If runner c (a `run` takeover, claim row with no choice) also dies before its stage_start, runner d sees `running(c)` with no choice. It takes `overGate` -> a second T1 dead end, and her retry is lost. A deterministic cause gives this chain: `granted` fails on every runner.
- (d), sibling: a `without` answered at `waiting` (free.go::answerAt claims `running` with `choice: without`). If runner b dies before its answer turn, c sees de = `waiting`, takes `takeover`, writes `dead` for the asking stage and relaunches it fresh. Her `without` is lost.
Fix: find the dead claim that carries the choice (walk back over `running` rows that no stage_start follows). Dispatch on the state row before it: dead_end -> `afterDeadEnd` (today), waiting -> `afterWaiting`. When the choice is `retry` and a gate row of that stage follows it, set `r.once = "part_why_retry"` before `takeover`. Proof: three more rows in run_test.go::TestTakeoverKeepsTheDeadRunnersRetry: (b) why == part_why_retry; (c) one more `claim(running)` before the takeover, why == part_why_retry; (d) no `dead` row, and the answer turn's stage_start carries no new attempt. (c) and (d) leave this round only by the Lead's exit, with an id.

**4 (blocking, tests).** These rows are missing:
- (a) The F6 behaviour row, T1 knowledge-only takeover. Probe P3 (`split` skipped) survived TestTakeoverAtAFailingGate. With that mutant, a T1 gate row whose problems are knowledge-only reaches a dead end instead of `knowledge_dropped` rows, against I1 ("exactly what the gate's own step does"). Row: `takenOver` on a happy fixture patched with `"knowledge": ["KN-999"]` (the TestEndPrintAndSaversRunOnce pattern), cut after the T1 gate. Want: 1 `knowledge_dropped`, no dead_end, a `free_execute` launch. A variant with that row already kept wants 0 more.
- (b) The agent-road `overGate` row: RULES Universality, "a shared safety mechanism is shown working on the free request's agent-led road", and spec F6. Row: row 1's cut on `bare(t, "planbad", ...)`, road led, through `turn`. Want: last row dead_end free_plan, and no `free_execute` brief.

**5 (blocking, duplication).**
- (a) The "request has ended" predicate is added twice: state.go::appendRow (`slices.Contains([]string{"stopped","done"}, ...)`) and free.go::resume (`word == "done" || word == "stopped"`). These sit beside the existing entry.go::otherState:62 and ask.go:259. Fix: one helper in state.go, used by appendRow, resume and otherState. ask.go:259 is the analog outside owns, named with its file for the Lead. The name `ended` is taken (state.go::ended(s, stage)). Proof: the existing rows (TestClaimEndsAtAnyStateRow, TestStopAtEveryState, TestResumeRetryAndRefusals "resume on done").
- (b) `row := Row{}; if i >= 0 { row = rs[i] }` is written twice, in free.go::resume and free.go::answerAt. Fix: resume passes `row` to answerAt. Proof: TestStopAtEveryState "no state row".

**6 (blocking, quality).** The runner struct in run.go has 9 changed lines that are only gofmt realignment, caused by `cancel chan struct{}`. Placing the field after `out io.Writer` removes the churn. Proof: `git diff --stat` on run.go shows -9. This sits inside the size audit below.

Not blocking:
- 7. Spec test 5 (runStages after its own claim is followed by `stopped`: no row, no launch) is not written, and the report's gap list does not name it. It costs 3 lines at the end of run_test.go::TestLostClaimStopsTheRunner: `claim(stopped)`, `runStages(b)`, rows and launches unchanged. Without the `holds` check, `afterDeadEnd`'s `fresh`/`writeSaid` run before the first appendRow refuses.
- 8. TestStopARunningRunner does not assert the why. Add `strings.Contains(out, "while it ran")`. This kills a flip of answerAt's `kindOf(row) != "dead_end" && !waiting` (I6).
- 9. Seam: a killed launch (cap or stop) returns `Result{}`, so `journal.StageSession` never records its session and status under-reports the spend (RULES Measurement and money). This predates the diff for the cap; the stop makes it common. Proposed node, owner the Lead: CallCancel returns the session it read before the kill, and the runner journals it.

## Builder's gaps, judged

- Rows 7 and 8: dropping both is accepted. Row 8 duplicates TestResumeRetryAndRefusals' finding-2 row (run_test.go, "stop over a newer running row"): the same `stillAt` guard in `claim`, and `i` at `running` goes through the same line. For row 7, the stop on the led road is TestStopAtEveryState "resumed", and the end of a `next` in flight is TestClaimEndsAtAnyStateRow's unclaimed row.
- F2 tests: owed. Finding 2's row covers them.
- F6 rows: owed (4).
- ask_test end-rule row: dropping it is accepted. It duplicates state_test.go::TestClaimEndsAtAnyStateRow. ask.go's writers call the same appendRow.
- Size: `git diff 45def67f..a8506037 -- 'factory/*.go' ':!*_test.go'` gives 163 added and 48 removed nonblank lines. Where they went: about 21 net in CallCancel (F1), about 10 for F2 and F3, about 25 lines of doc comments, 9 of realign churn (6), and about 8 of duplicates (5). No dead branch or unread result found. Every function is under the bound. The estimate of 80 did not price F1's goroutine and the comments. Fixes 5 and 6 cut about 15.
- GORACE init: finding 1.

## Spot-checks

- Invariants. I1: `takeover` j<g -> `overGate` -> `left(..., rs[g+1:])` -> `afterGate`. The count skip writes the missing debts once. TestTakeoverAtAFailingGate "written once" and "not twice" are red and green on the base. I2: `holds` reads both kind and claim (P1). I3: TestStopAtEveryState covers 6 states plus a second stop. I4: the entry door is opened in TestSecondStartRefusedWithItsDoor. I5: "x" and absent rerun the gate, `[]` passes. I7: 0 claim checks outside `holds` (free.go:267 and run.go:821 read `grant_sha256`; run.go:103 is a position).
- Kill race. When the cap and the cancel fire together, one CAS sends once into the buffer-1 `stopped`. A cancel after Wait kills a reaped process (ErrProcessDone -> nil), and the result is dropped. That is harmless, because the claim is already lost and `died` -> ErrClaimLost. The `done` close ends the watcher, and Call(nil) leaks no goroutine. `beats` closes `lost` once and only on ErrClaimLost.
- Red before. Rows 1, 2, 3/6, 4 and 12 and the F3 row were traced red on the base. TestCallCancelKillsTheLaunch was red only at compile; P2 shows its road kills.

## Trail

- Read whole: the spec, the plan review, factory/RULES.md, the diff. Read in part: run.go 85-330, 360-480, 525-550, 625-800, 840-900; next.go 80-150; free.go 350-460; state.go 100-180, 330-390; launch.go 374-453; run_test.go 505-534, 620-670; forge/tools/mutate_once.py; go_checks.py errcheck row; `git show ede03676`.
- Grep: appendRow per file: ask 3, free 3, next 1, run 14, save 3 (24). The control: the definitions are among the hits.
- `go test ./tools/free/... ./tools/host_adapter/... ./cmd/factory/...` -> `ok factory/tools/free 34.499s`, `ok factory/tools/host_adapter 0.689s`, `ok factory/cmd/factory 0.740s`.
- `go test -race ./tools/free/` -> `ok factory/tools/free 84.676s`.
- `git status --porcelain` printed nothing before and after each probe. Each probe was run with `python3 -B forge/tools/mutate_once.py --root /home/user/wt/t-10441LOQ`, and the runner's own control run was green each time:
  - P1: state.go `holds`, the kind check dropped; TestClaimEndsAtAnyStateRow. Fail line: `stopped: its own claim after it: <nil>`. Outcome: killed.
  - P2: run.go `beats`, `close(lost)` -> `_ = lost`; TestStopARunningRunner. Fail line: `the stage process outlived the stop` (10.07s). Outcome: killed.
  - P3: run.go `overGate`, `form, know = split(form, kn)` -> `know = kn`; TestTakeoverAtAFailingGate. PASS. Outcome: survived.
