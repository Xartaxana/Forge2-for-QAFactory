# Re-review t-10384LOQ -- N4b fix round 1 (critic)

Fix diff 83e06bc0..a45fb093 on w/t-10384LOQ, read in the clone `scratchpad/t-10384LOQ-2/repo`. The verdict under re-review is `20261216-t-10384LOQ-free-n4b-review.md`. The Lead added a whole-set test audit (1162348a..a45fb093).

## Verdict lines

- N4b fix diff: fit_with_fixes -- findings 1-11 are fixed in code. New fixes R1-R6 below, none blocking.
- tests (Q5): fit_with_fixes -- probes 2 and 3 killed. Probe 1 (finding 2's precondition) survived: R1. Test audit: R6.
- one road: fit -- no language, project or harness name in the diff. `part_unchecked` is a data row, and its stage comes from the table's last row, the same way as writeSaid's `final`.
- factory node: fit -- the commit carries `project differs: n/a -- package-internal` and `free agent: S8F`.
- VARIETY: fit_with_fixes -- `run`, `wait` and `view` handle an unknown road. `resume` still claims and spawns on one (R2).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- `debts` now calls kindRows (fixed). R4: handed builds the index line shape `"- "+id+": "` by hand, beside rowLine (brief.go:30) and the writer (knowledge.go:530).
- CODE QUALITY: fit_with_fixes -- the longest new function is `doubtOnce`, 26 lines, with nesting 2. R5 covers a lying test name and a dead struct field.
- class completeness: walked these:
  - state-row writers by a person: all three end branches of resume now go through claim.
  - the claim on a road other than `launched` at run, resume, wait and view: R2.
  - handed's m on an empty store before the request, a written id missing from the index, and the dropped list: R3.
  - writers of said.md: writeSaid only (grep `said.md` over non-test files).
  - savers across a takeover: `saved` and `doubted`.
- probes: 3 of 3 -- survived, killed, killed (Trail).

## Findings 1-11

1. fixed: run.go::stage. The gate runs inside the loop. A dead return is a `dead` row counted by `deaths`, and `r.once` is cleared only after the gate returns nil. gate's own `deadEnd` on a dead return is gone. Test TestGateReturnDeathAnswersRaceAndDoubt rows: one return death -> 4 launches and not part_why_died; two -> part_why_died; retry -> part_why_retry. Traced by hand (run.go:336-361, 466-480).
2. fixed: free.go::resume. `stop`/`without`-end go through `claim(s, rec, kind, again, end)`, and claim accepts `stopped`/`done` (state.go:139). Trace: A's `running` claim followed by B's `stop` claim -> `again` sees a newer state row -> refused. The reverse order is refused too. No test (probe 1 survived). Ruling below.
3. fixed: state.go::handed subtracts this request's `knowledge_written` ids found in the index. Probe 3 (`m--` -> `m -= 0`) is killed by TestEndPrintAndSaversRunOnce (`0 of 2`). Its empty-store neighbour is R3.
4. fixed: (a) question open: TestEndPrintAndSaversRunOnce. (b) solo/odd rows in TestWaitStatusRunAreReadOnly, and run on a led-from-start request in TestStartRefusalsLedAndStubSteps. (c) resume on `running`. (d) launch and lost sites in comparison and night. (e) status after the led resume. (f) `debt:` on stop. The cut I asked for was only half done; see the audit.
5. fixed: free.go resume led branch. `part_led_continue` is printed through maker after a claim succeeds. A second resume prints "" (asserted `second != ""`).
6. fixed: assignments.yaml `part_unchecked` (free_final). run.go::afterDeadEnd renders it, and it is added to the fragments list in rows/brief_test.go::TestPartRows.
7. fixed: feed.go. `writeSaid` page 0 is the reset, and `retireSaid` calls it. The only `said.md` writes left are inside writeSaid. No caller passes page 0 except retireSaid (feed p>=1, afterDeadEnd p+1).
8. fixed: run.go::debts returns `kindRows(rs, "debt")`.
9. fixed: the commit a45fb093 message has project differs, free agent, the invariants touched and the RULES pass by heading. No Cyrillic: grep -cP over the message and the diff gives 0 each, with a positive control of 1 on `тест`.
10. fixed for `run` (state.go::runnable `road != "launched"` -> refused naming status), `where` (stale door only on `launched`), `wait` (returns at once) and `view` (prints `road "x" is not known`). Not fixed class-wide: R2.
11. fixed: run.go::doubtOnce writes a `doubted` row after `doubt`. It runs at T1's pass and at a takeover with `from.idx > 0`. Probe 2 (the takeover call disabled) is killed.

## Rulings

- Finding 2 with no failing test: a deterministic test is possible and owed (R1). In-package, the test holds the rows lock with `s.Locked(rec.lock(), ...)`. Inside it, the test starts `resume --choice stop` in a goroutine on a staged `dead_end`, sleeps 300 ms, writes a `running` row with writeRow, and returns.
  - New code: B's claim gets the lock and `again` refuses. The last state stays `running` and the error names status.
  - Old code: `appendRow` waits for the lock, then appends `stopped` after `running`, so the test is red.
  - It never goes red falsely. A slow B reads `running` first and is refused at the top check, which passes on both codes.
  - Cost: one `staged` world (no host), about 0.5 s (estimate, not verified).
  - Removing the 4-iteration test was right: it did not fail on the old code.
- The `doubted` row is allowed. It is not a state row, and part B's list of other kinds is open ("..."). It has the same shape as P-NS5's `saved`. Its only reader is doubtOnce, and it is written with the runner's claim. The commit names it.
- claim taking `stopped`/`done`: allowed. It came from my finding 2. Part B N4a's claim line still says "any other kind -> error". The fix is a spec amend line naming the widening and the `doubted` row. Its executor is the Lead, in this round; the decision is the Lead's.
- Unknown-road deviations: allowed. `run` refuses with a door (status). `view` prints the road word with the record. `wait` returns at once rather than polling a road nobody leads.
  - Neighbour: a `start` that fails between its `start` row and its `road` row, for example at sayFront. It leaves road "", and status now prints `road "" is not known; see the record ...`. That is true, and better than the old "already running".

## New findings (fixes, none blocking)

R1. **fix before merge (tests)** -- free/run_test.go: the lock-held row from the ruling, for `stop`. Probe 1 survived without it.

R2. **fix before merge** -- free.go::resume `switch` (the case `choice == "retry" || ...`). It is a sibling of finding 10 in the same artifact. A road that is neither led/solo nor launched falls into the `launched` branch, so a `dead_end` on road "weird" with `--choice retry` claims `running` and spawns a runner. The fix: before that case, `road != "launched"` is refused naming `factory free status`, the same sentence as runnable. Add one row to TestWaitStatusRunAreReadOnly's `odd` (a staged dead_end on road weird -> resume refused, sha unchanged).

R3. **fix before merge** -- state.go::handed, the empty-store edge (spec N4b amend: "empty store prints nothing"). Trace: the store is empty at the briefs and NS writes KN-1, so `idx != ""`, `shown` = 0, m = 1 - 1 = 0, and the line printed is "knowledge handed: 0 of 0 rows". The fix: `m == 0` returns "". The test merges into TestEndPrintAndSaversRunOnce's first world: add a real row with `knowledge.Run add` in place of the fake KN-7, and keep its `knowledge handed` absence check.

R4. **fix before merge** -- state.go:338 `strings.HasPrefix(idx, "- "+id+": ") || strings.Contains(idx, "\n- "+id+": ")`. This is a third form of the index line shape. Count the `rowLine.FindAllString` matches that are not `"- "+id+": "` of a written id.

R5. **fix before merge (tests)** -- run_test.go:
- `TestGateReturnDeathAnswersRaceAndDoubt` tests no race (that test was removed). Rename it, for example `TestGateReturnDeathAndDoubt`.
- In the TestWaitStatusRunAreReadOnly table, field `run` is never set and never read (grep `c\.run` gives 0 hits; positive control `c\.refuse` gives 2). Drop it.
- The one-return-death row asserts only `why != died`. Assert the form why's prefix instead, as TestDeadEndsAndEntry does.

R6. **fix before merge (tests)** -- the audit's cuts below.

## Test audit (1162348a..a45fb093)

| test / rows | guards | verdict |
|---|---|---|
| TestStartRefusalsLedAndStubSteps + run row | `run` row: led from start -> next | keep |
| TestNoReplyAndDeadLaunch, die half (rewritten) | retries: dying once -> relaunched, done | keep |
| TestRetryOnceThenDeadEnd `free_plan` row x3 modes | duplicates `free_execute` (same choices, same why, k=0) and TestDeadEndsAndEntry (planning) | drop |
| ... `free_execute` x live/comparison/night | retries (execute) and mode class (comparison, night) | keep |
| ... `free_check` x2 live | retries (check, "retry, without, stop") | keep |
| ... `free_check` x2 comparison, night | mode class again. deadEnd's `mode != "live"` is one branch | drop |
| ... `free_check` once row and `modes[:1]` branch | dying once is already in NoReplyAndDeadLaunch, and the checker relaunch in pages3 | drop |
| ... launch site live, comparison | launch site, and mode class "launch site in comparison" | keep |
| ... launch site night | not in spec; same branch as comparison and N4a's night | drop |
| TestResumeRetryAndRefusals (all rows) | resume row, 13.8 | keep |
| TestWaitStatusRunAreReadOnly rows stale/fresh/led/dead/done/waiting/solo/odd, resume on running, caps | ruling 2, 13.1, run row, resume row, cap | keep (drop field `run`, R5) |
| TestTakeoverRelaunchesTheStageInFlight first half, lost live and comparison | 13.4 M4, lost site, mode class | keep |
| ... lost site night | not in spec | drop |
| TestCheckerRestartAndLedResume (two halves) | checker restart, 13.5 M5 | keep |
| TestEndPrintAndSaversRunOnce (3 worlds) | NS rows, P-NS1, handed, P-NS5, question open | keep; merge R3's edge into world 1 |
| TestGateReturnDeathAnswersRaceAndDoubt (4 rows) | findings 1 and 11 | keep (rename, R5) |
| stub_test.go `After`, `launchBinary`; pages3.json; brief_test fragments | fixtures for the rows above; part-row list | keep |

- Count: 9 test functions touched, all kept. Rows: 13 groups kept; 6 droppable (8 drives: free_plan x3, free_check non-live x2, free_check once x1, launch night x1, lost night x1); 1 merge (R3 into world 1); 1 dead field.
- Test lines that go:
  - `{"free_plan", "planning", "retry, stop", 2, false},`
  - `{"free_check", "", "", 1, false}`
  - the 4 `modes`/`if c.times == 1` lines, replaced by a per-row modes field
  - `"night": "stopped"` in two maps
  - the `run` field
- No spec row is lost: night stays on `free_execute`, and comparison stays at the launch and lost sites.
- Run time today: TestRetryOnceThenDeadEnd 2.82 s, package 19.65 s (`go test -v ./tools/free/`). Expected saving about 1.5 s (estimate, not verified).
- No row asserts nothing. The weak assertion is R5's.

## Seam and class notes

- claim's kind list widened (state.go). Readers of `stopped`/`done` are unchanged: `stateKinds`, `where`, `view`. These rows have no `claim` field, like `resumed`.
- `doubted` and `saved` are read only by the runner. `wait`/`status` ignore them.
- NQ, N4c and NE zones were not touched.

## Spot-checks

- `wait`/`status` still never write: the sha rows of TestWaitStatusRunAreReadOnly now cover solo and odd too, and they pass.
- writeSaid page 0 skips the plan check only for the reset. n is taken from retireSaid's caller (feed/fresh).
- CRLF: the base and the head both have 0 CR in the diff (`grep -c $'\r'`).

## Trail

Read:
- review 20261216-t-10384LOQ-free-n4b-review.md
- part B N4b section of plan-nodes (build and tests), and plan-amend N4b ("empty store prints nothing")
- `git diff 83e06bc0 a45fb093` (all 7 files)
- run.go 20-50, 95-190, 205-300, 310-380, 440-520 and 536-640
- state.go 75-345
- free.go 110-345
- feed.go 12-72 and 105-128
- brief.go 26-47
- store.go Locked
- run_test.go 205-262, 376-394 and 535-868
- the stub_test/testdata diff

Control, the DoD in a clean tree (`git status --porcelain` empty):
```
cd factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/free/ ./tools/collect/ ./tools/rows/ ./cmd/factory/
ok  	factory/tools/free	19.286s
ok  	factory/tools/collect	0.126s
ok  	factory/tools/rows	0.528s
ok  	factory/cmd/factory	0.586s
```
Probes (`forge/tools/mutate_once.py --root <clone>`). Each control run was green, and the tree was clean after each.
1. free.go `claim(s, rec, kind, again, end)` -> `claim(s, rec, kind, nil, end)`, TestResumeRetryAndRefusals: `outcome: survived`. A grep of the tests for `answered already` gives 0; the positive control `factory free status` gives 5.
2. run.go `if from.idx > 0 {\n\t\tif err := r.doubtOnce()` -> `if false {...`, TestGateReturnDeathAnswersRaceAndDoubt: `run_test.go:866: doubt after a takeover: 0 files`, `outcome: killed`. This is a test FAIL, not a compile error.
3. state.go `m--` -> `m -= 0`, TestEndPrintAndSaversRunOnce: `run_test.go:808: handed line: ... knowledge handed: 0 of 2 rows`, `outcome: killed`.
