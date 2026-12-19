# Code review t-10445LOQ: the spend line of a killed launch (t-10444LOQ, e2c93038)

Scope: `git diff b510ad24..e2c93038` (factory/tools/free/run.go::call +8, run_test.go +36), against the builder dispatch's edges as quoted in the review dispatch and the defect in 20261218-t-runner-ways-out-code-review note 9.

## Verdict lines

- run.go::call (the killed-launch event): fit -- does what the spec says on every edge: ErrCap and ErrCancelled (also the wrapped `...; stopping it:` form) write `killed:<stage>/<k>/<n>`, cost `unknown`, before `r.died`; ErrHostLaunch and the nil-error empty result take the old road; a journal error is returned like the known-session write.
- run_test.go (both rows): blocker -- the spec's central edge (a resumed launch is not merged into its known session) has no row; one row rebuilds a world that already exists; the helper parses the journal by hand where Spend already answers (F3, F4).
- class completeness: blocker -- the same defect has two more roads: the stop's own print (F1) and a takeover of a dead runner (F2). Walked: the launch callers (CallCancel, Call), the readers of `stage_session`, the print roads of `spend:`, the record-side `dead` writers.
- sibling host_adapter hello caller (adapter.go `l.Call(... HelloWallS)`): fit -- on a kill the receipt's cost is `unknown` (`no()` sets `Cost: unknownCost`). The hello belongs to no request, so no Spend line reads it.
- sibling free stop print (free.go answerAt -> view -> state.go `spend:`): blocker -- F1.
- sibling free takeover (run.go::takeover, its `dead` row "the runner stopped while it ran"): blocker -- F2.
- other launch callers: none. The only `.Call(`/`.CallCancel(` sites outside tests are adapter.go (hello) and run.go::call. launch.go's version check and free.go's runner spawn are not priced model launches.
- one road: fit -- spend is still read only through journal.Spend. The kill is written in the one launch function. No language, project or case branch.
- factory node (`project differs:` / `free agent:`): not judged -- neither line is in the commit, and the builder dispatch and report were not attached (request below). My reading: `project differs: n/a -- package-internal` (the event id is internal to the journal); `free agent:` a free agent would report no spend line at all, so the node gives an agent nothing worse.
- DUPLICATION AND CONSISTENCY: fix (blocks) -- in the tests only: TestKilledAtCapLeavesUnknownSpend duplicates the past-wall world of TestDeadEndsAndEntry (run_test.go, the `host(t, "sleep")` + `wall_s":1` replace block, the same Replace line copied), and killedSpend is a second parser of journal.jsonl beside journal.Spend. Production: none found (grep `StageSession(`, `attemptEnv(`, `"unknown"` in tools/free, tools/journal). The id reuses attemptEnv, and the write reuses journal.StageSession.
- CODE QUALITY: none found -- call is run.go 797-831 (35 lines), nesting 2. No dead branch, no unread result. The comment says what the code does.
- VARIETY: n/a -- the diff reads no variety axis. On an error that is not one of the four known kinds, it takes the old `died` road unchanged (no block, no silent default).
- architecture: the producer `stage_session` (journal.StageSession) and its readers were walked both ways. journal.read accepts any number of these events per request (journal.go read, `many per request`). bestCosts/Spend is the only reader that counts them. commands.go history.apply ignores the kind. The record-side readers (ask.go `stage_session`/`dead` rows) are untouched, as the non-goal says. Positive control: the scratch Spend runs below. No AR-n or RULES section is named in the commit (F5).
- ratchets: none touched.
- tests: blocker -- F3, F4. Killing power was not probed (no runner, see probe line). By trace, the resume-id mutant survives both rows.
- probe: none -- no mutation runner with `--root` exists in forge 2 (tool: none yet). The empirics below ran with no mutation, on a `git archive e2c93038` export in scratchpad/t-10445LOQ-1, with one added test file. The reviewed tree was not touched (`git status --porcelain` empty before and after).

Overall: blocker, 4 blocking findings (F1-F4), failure_class: spec. The dispatch named neither the stop print nor the takeover road, and it named the resume edge without a row for it.

## Findings

F1 (blocks; RULES Measurement and money: "an unknown is never reported as a fact"). The stop prints a spend that omits the launch it stops. Surface: the stop command's end print. answerAt writes `stopped` and calls view at once, and view prints `spend:` from Spend (state.go `if spend, err := journal.Spend`). The runner writes the killed event only after its next beat sees the lost claim: Heartbeat, 30 s in production (state.go `var Heartbeat = 30 * time.Second`). Input -> wrong output: a request with one known session S0=0.5, stopped while free_plan runs. The stop prints `spend: 0.5`, and `free status` later prints `unknown (1 of 2 known)`. Measured: 2 of 3 runs at a 50 ms heartbeat printed `0.5` (trail E2). At 30 s the wrong number is the expected case. Neighbours walked: a refused journal write on the same road (E3). The stop stands (`rows [... stage_start stopped]`, `state: stopped`), and the runner's error (`record busy ... journal.lock is held`) reaches only runner.log. Spend then lacks the killed launch for good, so with a known session it prints a number. Proposed fix, a decision for the Lead: when answerAt ends a request whose last `stage_start` has no closing `stage_session`/`dead` row, it writes the same `killed:<stage>/<group>/<attempt>` unknown event from that row before the print. The runner's later write of the same id merges in bestCosts (E1: the same killed id written twice still reads `unknown (2 of 4 known)`), so nothing is counted twice. This also covers the refused-write neighbour.

F2 (blocks; the same defect in the same artifact). A launch whose runner died is counted dead with no spend. Surface: run.go::takeover. It writes `dead` "the runner stopped while it ran" for the in-flight `stage_start` and relaunches, but writes no journal event. Scenario: stage 1 known 0.5. The runner process dies during stage 2's launch (OOM, reboot, kill -9); the stage process may run on to its cap. The takeover relaunches, and that launch costs 0.3. Spend prints `0.8`, a number that leaves out a launch it never measured. A runner that is still alive is covered by this diff (its lost claim gives ErrCancelled), but a dead one is not. Fix in this round (run.go, a few lines): takeover writes `killed:`+attemptEnv(id, k, attempt of that stage_start row), cost unknown. It is the same id an alive old runner would write, so the two merge (E1).

F3 (blocks; Q5, a row per behaviour). The spec's named edge, "a resumed launch's own session id must NOT be used", has no row. Both rows kill a first launch (resume `""`, run.go `r.call(st, k, text, "")`). The resumed calls are feed.go `r.call(st, k, next, res.Session)`, giveBack's `r.lastSession` and ask.go's `resume`. Mutant by trace: `session := "killed:"+attemptEnv(...); if resume != "" { session = resume }`. Both rows stay green, yet the product then prints `0.75` where E1 shows `unknown (2 of 3 known)`. Needed: one row where a resumed launch is killed and Spend reads `unknown (1 of 2 known)`. A stub that answers the first page and sleeps on the second (`patched` on pages3) is one way; the builder picks the cheapest.

F4 (blocks; Q5 duplicate row / test budget; RULES One action: a fact with a reader is read through it). The 34 test lines are not all needed:
- TestKilledAtCapLeavesUnknownSpend (10 lines) rebuilds TestDeadEndsAndEntry's past-wall world byte for byte and adds two 1-s cap kills to CI. One line, `killedSpend(t, s, rec, 2)` or the Spend check, at the end of that block does the same.
- The hand parse in killedSpend (the `ev` loop, about 13 lines) adds only a pin on the id literal. The exact Spend string `unknown (0 of N known)` already proves N distinct sessions with none known, and it is red on the base, where Spend reads `unknown`. The claim that "no exported event reader exists" is true (journal exports Spend, Ended, Requests, PathEnd, Start, StageSession), but it is beside the point, because Spend is the door. Weakest first, cut: the id-literal loop, then the duplicate world. Freed budget: the F3 row and, after F1, `spend: unknown (1 of 2 known)` in the stop's own output in TestStopARunningRunner.

F5 (does not block). The mechanical layer is not attached: no DoD tails, no red-before line, no builder report. I did not execute the builder's layer. Builder claims: "+8/-0 nonblank" is verified (diff: 42 added nonblank = 8 run.go + 34 run_test.go, 0 removed). "red-before was shown" is not verified. By reading, the base fails at `stage_session events: []` (a real red, not a compile or collection error), since killedSpend uses only base symbols. The commit names no RULES section or AR-n (RULES Changing the factory). Request: the builder's report with these lines and the node's `project differs:`/`free agent:` answers.

## Seam and class notes

- The `killed:` id is a journal-only form. If anyone ever resumes or looks up sessions from the journal, it must skip this prefix; today nothing does (commands.go reads only free_start/path_end sessions).
- The record keeps no stage_session row for a kill, as the non-goal says. The `dead` row stays the record-side trace.
- Note 9's own proposal (CallCancel returns the session read before the kill) was not taken. The spec's `killed:` id is the safer direction: a partial known cost never stands in for a launch it did not finish.

## Spot-checks

- Spend controls (E1). The rule "no unknown becomes a number" holds at every step after a kill, and a later resumed total (S2 0.9) does not erase the unknown. The forbidden merge under S2 reproduces the defect (`0.75`), which is a positive control for the spec's ban.
- CallCancel returns `Result{}` with `why` on both kill reasons (launch.go `if killed.Load()`), and with `fmt.Errorf("%w; stopping it...")` when the kill fails. errors.Is catches both.
- The attempt id is unique per launch: attempt() counts the prior `stage_start` rows of (stage, group) plus one, and the takeover's relaunch counts the dead launch's row.
- Line endings: base and head LF (`grep -c $'\r'` 0 on both). Kept.

## Trail

- Read: run.go 740-900, 95-200, 320-350 (takeover); journal.go 60-300; launch.go 370-470; adapter.go 520-570; free.go 380-480; state.go 395-430; save.go 112-124, 210-240; feed.go 20-45; commands.go 110-140, 340-355; run_test.go 225-276, 1080-1161; stub_test.go host; local/store.go Locked; RULES.md whole; note 9.
- `go test -count=1 ./tools/free/... ; go vet ./tools/free/...` in the worktree: `ok factory/tools/free 38.334s`, vet exit 0.
- E1 TestReviewSpendControls (scratch): empty `unknown`; S1 0.5 `0.5`; S2 0.25 `0.75`; kill with no event `0.75`; kill under S2 `0.75`; `killed:free_plan/0/3` `unknown (2 of 3 known)`; `.../4` `unknown (2 of 4 known)`; the same id again `unknown (2 of 4 known)`; S2 total 0.9 `unknown (2 of 4 known)`.
- E2 TestReviewStopPrintSpend, -count=3: stop print `spend: unknown (1 of 2 known)` / `spend: 0.5` / `spend: 0.5`. After the runner, all three read `unknown (1 of 2 known)`. Runner err nil.
- E3 TestReviewStopJournalRefused (journal.lock held): stop `state: stopped`; runner err `record busy: retry the operation: lock .../requests/journal.lock is held...`; rows `[start road running stage_start stopped]`; later status `state: stopped`, `spend: unknown`.
- `grep -rn "\.Call(\|\.CallCancel(" --include=*.go . | grep -v _test`: 3 hits (adapter.go:562, launch.go:386 wrapper, run.go:815).
- `grep -rn 'stage_session\|bestCosts' --include=*.go . | grep -v _test`: only journal.go and run.go (+ ask.go record rows).
