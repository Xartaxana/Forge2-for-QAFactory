# Code re-review t-10447LOQ: the spend line of a killed launch, fix round (t-10444LOQ, e2c93038..1675a0f6)

Scope: `git diff e2c93038..1675a0f6` (free.go +16, run.go +18/-1, run_test.go +16/-29). It is judged against F1-F4 of 20261218-t-killed-spend-code-review and the Lead's rulings 1-5. The go-dead red on the base (QuietRaceExit) is out of scope.

## Verdict lines

- run.go::killedLaunch (ruling 1): fit -- one writer for the `killed:` event. It reads `group`/`attempt` as int from call's own row and as float64 from a row read back. Probe 3 killed the int-branch mutant. The ids in the scratch journal are `killed:free_plan/0/2` and `/0/4`, never `/0/0`.
- run.go::call: fit -- the call site goes through killedLaunch with the measured seconds. Nothing else changed.
- free.go::answerAt + killInFlight (F1, ruling 3): fit -- killInFlight runs after `claim(kind)` succeeds and before `view`, and only on the ending road. It skips a stage_start that has a later stage_session or dead row of the same stage and group. A write error is returned and the stop row stands.
- run.go::takeover (F2, ruling 2): blocker -- R1. It writes the event even when the last stage_start already has a measured session.
- run_test.go: blocker -- R2. Probe 1 shows the stop-print row does not reliably kill the F1 mutant. The F3 row and the past-wall Spend check are fit. R3 and R4 do not block.
- class completeness: blocker -- R1 is a sibling defect in the same artifact: two callers decide "in flight" two ways. Walked: every `dead` writer (run.go:338 takeover and run.go:894 died; died's only caller is call:827), the ending roads of answerAt (stop, and `without` on the last stage), and the takeover entries (afterClaim with no carrier, the retry-after-gate case, which goes to overGate).
- builder's sibling list: takeover dead row "applied" -- applied, but too widely (R1). `died` "covered by call" -- correct: ErrCap and ErrCancelled write the event before r.died, and ErrHostLaunch never started a process. free.go ending "gets killInFlight" -- correct.
- one road: fit -- spend is still read only through journal.Spend, and there is now one writer of the killed event. The diff adds no language, project or case branch.
- factory node: fit -- `project differs: none`, `free agent: it prints no spend` (builder's hand-back). An honest unknown is not worse.
- DUPLICATION AND CONSISTENCY: fix before merge (R4). killInFlight's predicate ("the first later stage_session/dead row of the same stage and group", free.go:467-469) is a second form of ask.go:96 (`consumed`). Takeover has a third notion of "in flight": the last stage_start after the last gate (run.go:328-330). Its disagreement with killInFlight is R1. In tests, the 3-line `wall_s":1` block is copied at run_test.go:264-266 and 1140-1142.
- CODE QUALITY: none found -- killInFlight is free.go:465-473 (9 lines, nesting 1), killedLaunch is run.go:839-848 (10 lines, nesting 2). The comments say what the code does, and no result goes unread.
- VARIETY: n/a -- the diff reads no variety axis. A row with no `attempt` gives `killed:<stage>/<k>/0` (unknown, never a number). It does not block and does not default to a known cost.
- architecture: walked both ways. Producer: journal `stage_session` from StageSession (call, known) and killedLaunch (call, takeover, stop). Reader: bestCosts/Spend. The positive control is the scratch Spend runs E1-E3. The commit names no RULES section or AR-n (the earlier F5 is still open, does not block).
- tests: blocker -- R2. Expected values have sources (`Expected from` lines). The killing power of each row was probed (probe lines).
- ratchets: not read -- the branch is not pushed, so there is no CI run to read.
- probe 1: free.go `if err = killInFlight(s, rec, rs); err != nil {` -> `if err = error(nil); err != nil {`, test TestStopARunningRunner: control pass, mutant pass, outcome: survived.
- probe 2: run.go `if err = killedLaunch(r.s, r.rec, rs[j], 0); err != nil {` -> `if err = error(nil); err != nil {`, test TestTakeoverRelaunchesTheStageInFlight: control pass, mutant `Spend after a takeover: "1.3"`, outcome: killed.
- probe 3: run.go `if n, ok := start[key].(int); ok {` -> `... ok && n < 0 {`, test TestDeadEndsAndEntry: control pass, mutant `Spend past wall_s: "unknown (0 of 1 known)"`, outcome: killed.

Overall: blocker, 2 blocking findings (R1, R2). failure_class: spec for R1 (ruling 2 writes the event right after the dead row, unconditionally) and capability for R2.

## Findings

R1 (blocks; run.go:341; RULES Measurement and money, "an unknown is never reported as a fact", read the other way: a measured launch is not reported as an unread one). The surface is the takeover's "in flight" notion. Takeover treats the last stage_start after the last gate as in flight even when a stage_session already follows it. That happens when the runner died after the launch's session row and before its gate row, while the gate's checks were running. The new line then writes `killed:free_plan/0/1` unknown for a launch whose known session is already in the journal.

Input -> wrong output (E2, scratch): rows `stage_start(attempt 1), stage_session S0 0.5` plus the journal event, then a dead runner and `free run`. On the head, Spend reads `unknown (6 of 7 known)`. On e2c93038, the same world reads `1.8`: six launches, all measured, so `1.8` is right. The diff turns a correct number into a false count with one phantom unread launch.

Neighbours walked:
- in flight with no session (E3): head `unknown (5 of 6 known)` is right; the base's `1.3` was F2.
- a prior dead row from a cap kill: the event already exists and the same id merges.
- the stop road: killInFlight already has the right guard.

Fix, one line: in takeover, replace `killedLaunch(r.s, r.rec, rs[j], 0)` with `killInFlight(r.s, r.rec, rs)`. Its j is the same row (`lastKind(rs, "stage_start")`). The guard skips a stage_start that has a session or dead row after it, so a dead launch keeps its event and a measured one gets none. This also merges the two "in flight" notions (R4). A row for it: TestTakeoverRelaunchesTheStageInFlight's staged world with a `stage_session` row and journal event after the stage_start, with an exact Spend number.

R2 (blocks; run_test.go:1121-1122; Q5 killing power). F1's only row is a race. TestStopARunningRunner runs a live runner at `Heartbeat = 50ms`. The runner notices the lost claim, kills the stage process and writes the same `killed:` event within one beat. So the stop's own `view` can print `unknown (0 of 1 known)` with or without killInFlight. Probe 1 removed the killInFlight call and the row stayed green. The builder's red-before was also re-run: the new test file on the e2c93038 tree, where answerAt is byte-identical to the probe-1 mutant, went red 20 of 20 (`spend: unknown`). So the same code goes red or green depending on timing. The row does not guard F1.

Fix: put the check where no runner can race. One way is TestStopAtEveryState's "stale running" case (run_test.go:1158): add a `stage_start free_plan/0/1` row to its `more`, and assert `spend: unknown (0 of 1 known)` in that case's stop output. No runner process exists there, so only killInFlight can write the event. The live-runner check at 1121 can then be dropped, or stay as a smoke check. The builder picks the form.

R3 (does not block; run_test.go:1145). Ruling 4 asks for `unknown (1 of 2 known)`. The world actually gives `unknown (1 of 3 known)`: E4 shows the events `s-plan` 0.1, `killed:free_plan/0/2`, `s-plan` again (merged), and `killed:free_plan/0/4`, because the runner relaunches once after the dead return. The row asserts only the prefix `unknown (1 of `. That still kills the resume-id mutant (the builder's witness was `"0.1"`). Pinning the exact `unknown (1 of 3 known)` would state what the world does, and the `Expected from` line would explain the 3.

R4 (fix before merge, folded into R1). The duplication line: after R1, takeover reuses killInFlight, so only ask.go:96 is left as a related form. consumed asks a different question (a session before a dead row), so extending it is optional and not demanded here. The test copy of the `wall_s` block at run_test.go:264-266 and 1140-1142 should become one small helper (e.g. `capped(t, s)`), or be noted as accepted.

## Seam and class notes

- The stop reads `rs` before its claim, and the claim's `stillAt` refuses any new state row. But the runner writes the known journal event (call:828) before its stage_session row (call:833). A stop that lands between those two writes adds an unknown `killed:` id next to a known session, which is the same surface as R1. The window is two back-to-back writes, and the error goes toward unknown (safe). It is noted here, not a finding of this round.
- The `killed:` id stays journal-only. Nothing resumes from the journal (commands.go reads free_start/path_end sessions).
- F1-F4 status: F1 code done, but its row races (R2). F2 is done but over-applied (R1). F3 has a row (R3 does not block). F4: the id-literal parse is cut, the duplicate world is cut, and the past-wall Spend check is at run_test.go:274-276.

## Spot-checks

- The takeover's killed id equals the one a live old runner would write: both come from the same stage_start row through attemptEnv. E3 shows one unknown among 6 sessions.
- Negative claim "no other dead writer": `grep -in '"kind": "dead"'` over non-test free/*.go found 2 hits (338, 894). The same grep is the positive control: it finds the known takeover line.
- Builder claim "the resumed row passes on e2c93038": consistent with E4's ids (call wrote the killed id on the base too). Not re-run.
- Line endings: `grep -c $'\r'` is 0 on free.go, run.go and run_test.go. LF kept.

## Trail

- Read: the earlier verdict whole; the diff whole; free.go 400-473; run.go 255-345, 790-850, 889-895; ask.go 35, 84-104; state.go 185-200; run_test.go 684-702 (staged), 781-795, 1105-1172; RULES.md Measurement and money; mutate_once.py whole.
- DoD in the worktree: `go test -count=1 ./tools/free/...` -> `ok factory/tools/free 38.956s`; `go vet` exit 0. `git status --porcelain` was empty before probe 1 and after probe 3.
- Probes 1-3 used `python3 -B forge/tools/mutate_once.py --root /home/user/wt/t-10447LOQ --package tools/free ...`. The outputs are on the probe lines.
- Scratch, in `scratchpad/t-10447LOQ-1` (a `git archive 1675a0f6`) and `-2` (`git archive e2c93038` plus head's run_test.go), with review_scratch_test.go:
  - E1: `go test -count=10 -run ^TestStopARunningRunner$` on `-2`, twice -> 10 of 10 `the stop's spend` errors, then FAIL again; the message is `spend: unknown`.
  - E2: TestReviewTakeoverAfterSession -> head `before "0.5"`, `after takeover "unknown (6 of 7 known)"`; base `"1.8"`.
  - E3: TestReviewTakeoverInFlight -> head `"unknown (5 of 6 known)"`; base `"1.3"`.
  - E4: TestReviewResumedKill on head -> 4 journal stage_session events as in R3, Spend `"unknown (1 of 3 known)"`.
- `git diff e2c93038..1675a0f6 --numstat`: free.go 16/0, run.go 18/1, run_test.go 16/29.
