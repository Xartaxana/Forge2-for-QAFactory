# Code review t-10450LOQ: killed spend, round 3 (6f78517b) against the accepted spec

Reviewed: `git diff 3c11455b..6f78517b` (run.go, free.go, run_test.go). Spec: forge/specs/20261218-killed-spend-spec.md, with sections 14 and 15 binding. Plan review: forge/specs/reviews/20261218-t-killed-spend-plan-review.md. Tree: /home/user/wt/t-10450LOQ at 6f78517b, which is clean.

## Verdict lines

- verdict: fit_with_fixes -- 0 blocking findings, 3 to fix before merge (F1, F2, F3)
- card A (run.go): fit -- owed, writeOwed and sessionEvent match spec sections 2 and 5 byte for byte. owed's comment adds the twin line the Q3 ruling asks for. killedLaunch's caller list is fixed. The takeover insert sits after the `r.at(id)` check and before the dead row. call is section 3's code plus P2's skip.
- card B (free.go): fit -- the code is section 4's. The closure reads only its parameter `rows`, so the M13 shape holds. killInFlight is deleted. vet is clean, so `slices` is still used.
- card C (run_test.go): fit_with_fixes -- T1 (all 8 cases, P1 and P6 included), T3, T4, T5, T6, T7, T8, `capped` at both copies and the deleted racy check all match. T2's "hash unchanged" clause is read at the wrong moment (F1).
- tests (Q5): fit_with_fixes -- my probes killed M4 and M5. My probe of P2's skip line survived, and no row reaches that line (F2). F1 is a lying assertion. Every expected value has a source. There is no duplicate row and no new file.
- spec fit (T1-T8, P1, E1-E24): fit_with_fixes -- F1 (T2's sum expectation is not asserted). Everything else is as written. No unknown becomes a number.
- one road (Q12): fit -- Spend is still read only through journal.Spend. The journal has two StageSession call sites (run.go killedLaunch and sessionEvent), one per event form. One predicate serves the ending and the takeover. No language, project or host branch.
- factory node: fit -- the commit and spec section 1 carry `project differs: none -- package-internal` and `free agent: ... an honest unknown is not worse`.
- DUPLICATION AND CONSISTENCY: fit -- `capped` replaces two copies. killInFlight is gone. The twin, ask.go consumed, is named in owed's comment (the Q3 ruling). Checked for a second in-flight reader: grep `lastKind(..., "stage_start")` over the package's non-test files gives 5 hits (ask.go:206 askingStage, next.go:69 and :99, run.go:291 entry, run.go:329 takeover, run.go:862 owed). None of the others writes the journal.
- CODE QUALITY: fit_with_fixes -- F1. No function is over 60 lines: call 42, takeover 29, owed 19, answerAt 39. Nesting is at most 2. No dead branch.
- VARIETY: none -- the diff reads no variety axis. Journal events and rows are package data.
- architecture: AR-25, AR-27 and AR-28 are named in the commit title; two RULES section names asked by section 11 are not (F3). Producers and readers walked: the stage_session row's writer is call, and its readers are owed, ask.go consumed and free.go view. Each still finds the row. consumed is unchanged (P5).
- ratchet rows: none raised. The diff touches no ratchet file.
- size audit: no cut -- production is nonblank +84 -5 against b510ad24, net 79 against an estimate of about 71. The overrun is in the spec's own code: its owed block is 21 nonblank lines (estimated 18), and its writeOwed block is 16 (estimated 14). The builder adds one line, the Q3 twin comment the ruling requires. P2 costs 0 lines because it is folded into the append's condition. A cut would mean departing from accepted spec text.
- class completeness: the axes walked were each closing kind of owed (stage_session, dead, gate, brief), each road (ending, takeover, call's kill path, call's known path, call's no-session path) and each journal refusal class (busy, unwritable, input). Residual: the no-session path has no row (F2). M13 stays the spec's named gap.
- probe: 3 runs through forge/tools/mutate_once.py --root /home/user/wt/t-10450LOQ, each with its control green in the same tree: M4 killed, M5 killed, P2-skip survived (Trail).

## Findings

F1 (fix before merge, not blocking; run_test.go:1224-1232, T2). Spec section 6 asks for two things on T2's first stop: `errors.Is(inner, local.ErrBusy)` and an unchanged `sum` of stages.jsonl. The test takes `before := sum(...)` at 1224, then runs the second stop in the `if` init statement at 1230. Only after that does the condition evaluate `sum(t, rec, s) == before`. Go evaluates the init statement before the condition, so the hash is read after the second stop has appended `stopped`. On correct code that clause is always false. It never checks that the first stop wrote nothing. The builder's red-before gloss "T2: stages.jsonl hash changed" describes a state this clause cannot catch. On 1675a0f6 the red comes from `err != nil`, because the second stop is refused with `has ended`.

M7 is still killed, by the second stop's refusal. The clause is still a check whose sentence claims more than its body: the spec's "hash unchanged" expectation is not asserted.

Fix: take `mid := sum(t, rec, s)` right after the `s.Locked` block and test `mid != before`. Or drop the clause and remove the hash claim from the red-before line.

F2 (fix before merge, not blocking; spec-side, failure against section 15 P2; run.go:834). P2's `|| res.Session == ""` skip is load-bearing new behaviour. Without it, a result line that has a reply but no session makes sessionEvent's input refusal end the runner (the plan review's P2 trace, step 4). Probe 3 removed the skip and survived on TestDeadEndsAndEntry, the T8 world.

No row in the package reaches the line. Grep `"session" ?: ?""` (-i) over testdata/ and *_test.go gives 0 hits. Positive control: grep `"session" ?: ?"s-` with the same flags gives 39.

The spec asked for the line and named no row, so this is a value the spec left silent, not a builder defect. Proposed row: a T8 sibling that patches happy's free_plan result to `"session":""`. Its expectations: runStages returns no error at free_plan, and Spend carries free_plan's `killed:free_plan/0/1` as unknown. The Lead decides whether to add it in this round.

F3 (fix before merge, not blocking; commit 6f78517b message). Spec section 11 asks the commit to name RULES Measurement and money (two lines), Identity and evidence (way out) and One action (one writer), and RULES Changing the factory asks how each is kept. The message names Measurement and money and AR-25/27/28 only; "Identity and evidence" and "One action, one way, everywhere" appear nowhere (read with `git log -1 --format=%B 6f78517b`); "one writer per journal event" in the title names the second in substance only. Fix: the merge commit (Lead) adds one line naming both sections and how each is kept (way out: a busy journal refuses the stop or takeover whole and the next one retries; one writer: killedLaunch and sessionEvent).

## Seam and class notes

- Seam: free.go answerAt and run.go takeover are this node's owns. Lines were replaced in place, and only round 2's own killInFlight block was deleted. Nothing outside the three owned files changed. host_adapter, journal.go, the row kinds and the dead row are untouched (section 11).
- Not probed, near-equivalent: dropping ErrBusy or ErrUnwritable from writeOwed's pass-through set falls back to killedLaunch. That takes the same journal lock and returns the same class of error, so a busy or unwritable journal still refuses the ending or the takeover.
- E22 and P3 are prose (doors and cost). No code is owed.
- The builder's `similar:` and `friction:` lines are not in the hand-back summary I received, so I could not check them against the diff. The spec has no `similar:` lines either (grep -i `similar` over the spec gives 0 hits).
- CRLF and Cyrillic: run.go, free.go and run_test.go are LF ASCII (`file`), as at the base. The commit message has no Cyrillic (python scan: False).
- CI: no remote branch and no run (`git ls-remote` and `gh run list --branch w/t-10444LOQ` print nothing). Ratchets are the batch canon's; the builder reports go-dead, go-crap and go-errcheck ok (unverified here).

## Spot-checks

- Spend control values (empirics): each world's value is an exact-equality assertion, and the package run below is green on all of them.
  - stop: T1 `unknown`, `unknown (0 of 1 known)`, `0.5`, refused row `unknown (0 of 1 known)`, gated/resumed/dead end/waiting `unknown`.
  - T2 second stop: `unknown (0 of 1 known)`.
  - T3: `0.1`.
  - takeover: T4 `1.8`, T6 `unknown (5 of 6 known)`.
  - cap: past-wall `unknown (0 of 2 known)`.
  - resumed: T7 `unknown (1 of 3 known)`.
  - no-result: T8 `unknown (0 of 2 known)`.
- Red-before (consistency check, not re-run): T1 measured/refused/resumed, T4, T5 and T8 are what M3, M14, M6, M9, M10 and M12 predict in the plan review's trace. T1 stale running, gated and dead end being green on 1675a0f6 matches the plan review's spot-check. M4 and M5 had no witness, so I probed them.
- call duration: `hostadapter.Result.DurationS` is float64 (launch.go:116). sessionEvent's `row["duration_s"].(float64)` therefore keeps call's measured value in memory, and it reads float64 back from JSON.
- Line counts: my own diff count matches the builder's +84 -5 against b510ad24 and +65 -25 against 1675a0f6.

## Trail

- Read: spec whole; plan review lines 10-18, 56-72, 100-115; the round 3 diff whole; run.go 300-370 (takeover) and 801-900; mutate_once.py whole; run_test.go sum/staged/deadScript helpers.
- factory/RULES.md: every section read (headings 1-120, long lines cut at 400 characters); P2's skip is not a measurement change (Spend is the same with and without it), so F2 is not a breach of Measurement and money's measurer line.
- `cd factory && go test -count=1 ./tools/free/...` -> `ok  	factory/tools/free	40.596s`
- `go vet ./tools/free/...` -> no output, `vet-exit=0`
- Before each probe, `git status --porcelain` printed nothing.
- Probe 1 (M4): `--old '(k == "stage_session" || k == "dead" || k == "gate")' --new '(k == "stage_session" || k == "gate")' --test TestStopAtEveryState` -> `control ... ok 0.585s`, `run_test.go:1206: dead end: <nil>`, `outcome: killed`.
- Probe 2 (M5): `--old '|| k == "dead" || k == "gate")' --new '|| k == "dead")' --test TestStopAtEveryState` -> `control ... ok 0.590s`, `run_test.go:1206: gated: <nil>` / `spend: 0.5`, `outcome: killed`.
- Probe 3 (P2 skip): `--old 'err != nil || res.Session == "" { // no session' --new 'err != nil { // no session' --test TestDeadEndsAndEntry` -> `control ... ok 2.215s`, `mutant ... ok 2.195s`, `outcome: survived`.
- After the probes: run.go sha256 `c14ce460...cd9a` equals `git show HEAD:factory/tools/free/run.go | sha256sum`, and status printed nothing.
- Size: `git diff b510ad24..6f78517b -- run.go free.go | grep -E '^[+-][^+-]' | grep -vE '^[+-]\s*$'` -> `+84 -5`; against 1675a0f6 -> `+65 -25`.
- Function lengths (awk over `^func`): takeover 29, call 42, killedLaunch 18, owed 19, sessionEvent 8, answerAt 39.
