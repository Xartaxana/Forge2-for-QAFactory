# Re-review t-10733LOQ: t-10730LOQ fix round, launch clock (L-556LOQ)

Critic of `git -C /home/user/wt/t-10730LOQ diff 69bdbffc..e578cdbb` (commit e578cdbb, branch w/t-10730LOQ) against the verdict 20261220-t-10730LOQ-launch-clock-review.md (F1-F3; F4 is card L-558LOQ). factory/RULES.md read whole.

## Verdict lines

- F1, one clock per launch, killed launch's journal time is the Result's DurationS: fit -- run.go drops its `t0` and passes `res.DurationS` to `killedLaunch`. CallCancel sets it on every road that reaches that branch: cap and cancel through `killedRes` (launch.go, killed branch, the stop-error return included), err nil with no session through `res`. Grep `time.Since(t0)|t0 := time.Now` over factory/tools production code finds only launch.go (positive control: the same grep finds dashboard/end_unix_test.go's t0). `killedRes` now has its reader, so the earlier unread-result finding is closed.
- F2, DurationMS field and fixture keys gone: fit -- the field, its comment, the stub field, the dead `nap.Result.DurationMS = ""` line, the decode row and both fixture result lines are removed. A grep of `duration_ms|DurationMS` (case-insensitive) over factory/ finds 0 hits (control `total_cost_usd`: 8). A profile with the key now goes to the strict decoder's existing refusal. The removed decode row's behaviour was removed by the spec, so no row is owed.
- F3, AR-27 named in the commit: fit -- the subject and body name AR-27 and how it is kept ("an unknown duration is measured, never defaulted to 0"). The self-contradicting axis-1 line is gone. The commit also carries `project differs:`, `free agent:` and `harness:`.
- tests (Q5): fit_with_fixes -- R2. The new free row kills the "0 passed" mutant. A mutant that passes the cap `float64(wall)` as the duration survives, because the row tests `least < 1` and the cap itself is exactly 1.
- builder's caveat (the cap row cannot tell the Result's value from a second clock that agrees): accepted, not a finding. Two agreeing clocks give the same value at the door, so no row can tell them apart without an injected clock, and a pin on source is a listed finding. The one-clock property is checked by the grep above, which this verdict records. The cap-constant mutant is a different defect, and a strict comparison does catch it (R2).
- one road: fit -- one writer of a launch's duration (CallCancel) and one reader road into the journal (`killedLaunch` / `sessionEvent`).
- DUPLICATION AND CONSISTENCY: fit -- none found. I grepped `time.Since(t0)`, `DurationS`, `duration_s` over factory/tools and `journal.jsonl` in free tests. The new row reads the raw journal file the same way as run_test.go and save_test.go already do. The journal package exports no event reader (grep `^func [A-Z]` over journal.go: StageSession, Spend, SumLaunches, Start, PathEnd, Ended, EndedWithFile, Accounting).
- CODE QUALITY: blocker -- R1. The rewritten comment at free/state.go `timing` claims "summed launch wall times", but the sum leaves out every capped or cancelled launch. There is no function over 60 lines, no nesting over 3, and no dead branch. The `killedSeconds` closure is 13 lines and used once.
- factory node: fit -- `project differs: n/a -- package-internal`. `free agent:` answered. `harness: any harness; duration needs no harness field` holds, because no profile field is read for the duration.
- VARIETY: fit -- on an unknown harness the duration is measured. Nothing blocks, nothing defaults silently and nothing goes to a person.
- architecture: fit -- AR-27 is named and kept. The producer of DurationMS and every reader of it (the fixtures) were removed in one commit (RULES Continuity). `killedRes` now has its reader.
- seams: fit -- run.go changes 2 lines in place, state.go 1 comment, and nothing is reordered.
- overall: blocker -- failure_class spec. There is 1 blocking finding, R1, a one-line comment. Its wording came from the earlier verdict's own F1 fix text ("now the launch's own wall time"). R2 does not block.
- class completeness: axis "a launch that ran gets its time", walked over every reader of `duration_s` in free (run.go stage_session row, sessionEvent, state.go timing). A third road showed up beyond F4(a) lost and F4(b) input not written: (c) `timing`'s last-print "stage time" leaves out capped and cancelled launches, because only stage_session rows carry `duration_s` and those launches leave through `died` first. This is older than the diff. Proposed as an axis of L-558LOQ, owner the Lead (R1). Axis "one clock per launch": closed.
- probe: 2 mutants on free/run.go through mutate_once.py --root /home/user/wt/t-10730LOQ. Control green both times. Results: 1 killed, 1 survived (Trail).

## Findings

R1 (blocks merge; failure_class spec; factory/tools/free/state.go, comment above `func timing`). The new comment says "the stage time (summed launch wall times, the factory's own clock)". The body sums `r["duration_s"]` over rows, and the only row writer of `duration_s` is the stage_session row at run.go (`sr := Row{... "duration_s": res.DurationS}`). A capped or cancelled launch returns through `r.died` before that row is written (run.go: `if err != nil || ... { return res, r.died(st, k, err) }`). So its time goes into the killed journal event only. Concrete case: a stage with one launch capped at 600 s and one measured launch of 40 s prints `stage time: 40 s`, while the journal and the dashboard count 640 s, and the comment says all launch wall times are summed. The old wording ("summed result durations") was exact, because a killed launch has no result. The overclaim came from my earlier F1 fix text. Fix this round: say what is summed, e.g. "summed stage_session wall times (the factory's own clock); a capped or cancelled launch's time is only in its killed journal event". The gap itself is two records of one quantity disagreeing (RULES Measurement and money). It is older than this diff and is proposed as axis (c) of L-558LOQ, which the Lead opens or widens.

R2 (does not block; factory/tools/free/run_test.go, the `killedSeconds` check, `n != 2 || least < 1`). Mutant `killedLaunch(r.s, r.rec, start, float64(wall))` survived. It stands for "a killed launch is booked at its cap" and is wrong for every cancel and no-session launch. The Result's DurationS is strictly greater than the cap. `t0` is read before `cmd.Start`, the cap timer is armed after Start, and `Wait` returns after the kill, all on the monotonic clock. The journal stores the float64 unrounded (journal.go `Duration float64 json:"duration_s"`, and killedLaunch passes it through). So `least <= 1` is sound and kills this mutant. Fix: change `<` to `<=` and say "more than the 1 s cap" in the message.

## Seam and class notes

- `timing` and the journal disagree on capped launches (R1, axis c). This is a residual for L-558LOQ, not a line to pass on.
- The `Ms` field of the free stub is still read (stub_test.go, the sleep of `nap`-type modes), so dropping it from the printed line leaves no dead field.
- Neither CRLF nor Cyrillic appears in the diff or the commit message (I read the commit text).

## Spot-checks

- No second clock: `grep -rn "time.Since(t0)\|t0 := time.Now" factory/tools` gives launch.go:451/477 in production code and dashboard/end_unix_test.go:29/31 (the positive control).
- No key left: `grep -rIn -i "duration_ms\|DurationMS" factory/` gives 0 lines, and the control `total_cost_usd` gives 8.
- Callers of CallCancel/Call outside tests: run.go:922, adapter.go:567 (hello, reads no duration) and launch.go:434 (Call wraps CallCancel). There is no other reader of the killed-path value.
- `wall` is an int (run.go `granted` signature), so mutant 2 compiled and was valid.
- The builder's red-before claim ("red with 0 passed") reproduced as mutant 1.
- CI was not read. Ratchets are the batch canon's.

## Trail

- Read: the fix diff in full and the commit message; launch.go CallCancel (t0 to return); run.go `call`, `killedLaunch`, `writeOwed`, `sessionEvent` head, `granted` signature; run_test.go TestDeadEndsAndEntry past-wall_s block; state.go `timing`; stub_test.go Ms field; journal.go exported functions; factory/RULES.md whole.
- `git status --porcelain` printed nothing before the probes and after each one. HEAD is e578cdbb.
- DoD run: `cd factory && go test ./tools/host_adapter/ -count=1 && go test ./tools/free/ -run 'Call|DeadEnds' -count=1` printed `ok factory/tools/host_adapter 1.302s` and `ok factory/tools/free 3.862s`.
- Mutant 1: `python -B forge/tools/mutate_once.py --root /home/user/wt/t-10730LOQ --target factory/tools/free/run.go --old 'killedLaunch(r.s, r.rec, start, res.DurationS)' --new 'killedLaunch(r.s, r.rec, start, 0)' --package tools/free --test TestDeadEndsAndEntry`. Control `--- PASS: TestDeadEndsAndEntry (2.62s)`. Mutant `run_test.go:306: killed events 2, shortest duration_s 0: want 2 events of the launch's own seconds, at least the 1 s cap`. outcome: killed.
- Mutant 2: same, with `--new 'killedLaunch(r.s, r.rec, start, float64(wall))'`. Control `--- PASS: TestDeadEndsAndEntry (2.65s)`. Mutant `--- PASS: TestDeadEndsAndEntry (2.61s)`. outcome: survived (R2).
- The runner restores by byte copy and sha256. I made no hand copy, edit or restore.
