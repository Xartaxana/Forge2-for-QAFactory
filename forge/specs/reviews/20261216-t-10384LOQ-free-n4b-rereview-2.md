# Re-review 2 t-10384LOQ -- N4b fix round 2 (critic)

Fix diff a45fb093..c3fc1185 on w/t-10384LOQ, read in the clone `scratchpad/t-10384LOQ-4/repo` (a fresh clone at c3fc1185). The verdict under re-review is `20261216-t-10384LOQ-free-n4b-rereview.md` (R1-R6 and its Test audit). Code +15 nonblank in free.go and state.go. Tests +47 -33 in run_test.go.

## Verdict lines

- N4b fix round 2: blocker -- R1, R3, R4, R5 and R6 are fixed, and so is R2's retry/without half. One blocking finding, R7, comes from the new refusal branch: `stop` on an unknown road is now refused, so that `dead_end` has no way out. failure_class: spec. My R2 said "before that case, `road != "launched"` is refused" and did not exclude `stop`. The builder did what it said.
- tests (Q5): fit_with_fixes -- 2 probes, both killed, and R1's probe 1 is now killed. All audit cuts are made and no spec row lost its test. R8 is a non-blocking fix: two results are not read in new test lines.
- one road: fit -- no language, project or harness name in the diff. Both `run` and `resume` now build the unknown-road refusal through one builder, state.go::unknownRoad.
- factory node: fit -- the commit carries `project differs: n/a -- package-internal` and `free agent: S8F, unchanged by this round`.
- VARIETY: blocker -- R7. On an unknown road value the diff blocks the person's own `stop`, even though `stop` does not depend on the road.
- DUPLICATION AND CONSISTENCY: fit -- R4 removed the third form of the index line shape. `handed` now reads `rowLine` (brief.go), the same as brief.go's pointer count. The refusal sentence that `runnable` built by hand is now `unknownRoad`. Checked with grep `unknownRoad|knownRoad|lastRoad` over non-test files and `rowLine` over the package. No other copy was found.
- CODE QUALITY: fit_with_fixes -- the new code is 1 helper of 3 lines plus 12 lines in `handed`, at nesting 1. There is no dead branch. R8 covers two unread results in the new test lines.
- class completeness: I walked every lastRoad reader:
  - state.go::where: led/solo/launched only; an unknown road falls to the state word.
  - state.go::runnable: unknownRoad.
  - state.go::view: prints `road %q is not known`.
  - free.go::wait: returns at once on `!knownRoad`.
  - free.go::resume: new branch, R7.
  - There is no `next` verb in this tree (N4c, a non-goal).
  - Neighbours of R8 in the same artifact: run_test.go lines 816 and 819 have the same unchecked `knowledge.Run add`. They come from before this round and are named for the same fix.
- probes: 2 of 2, both killed (Trail).

## R1-R6

- R1 fixed: TestResumeRetryAndRefusals, the last block. The test holds `s.Locked(rec.lock())` and starts `resume --choice stop` in a goroutine. It sleeps 300 ms and then writes a `running` row with writeRow. It asserts that the error names `factory free status --task` and that `running` stays the last state. My probe 1 (`again` -> `nil`) is now `killed`: `run_test.go:641: stop over a newer running row: <nil> [start road running dead_end running stopped]`. That red is the exact defect, not an import error.
- R2 fixed for retry/without: free.go::resume `case road != "launched": return unknownRoad(road, rec.ID)`. It comes after the led/solo case and before the launched retry case. state.go::unknownRoad is shared with runnable. The row is oddEnd in TestWaitStatusRunAreReadOnly: `--choice retry` is refused naming status, and the sha is unchanged. Probe 2 (the case disabled) is `killed` at `run_test.go:723`. The `stop` half is R7.
- R3 fixed: state.go::handed, `if m == 0 { return "" }`. World 1 of TestEndPrintAndSaversRunOnce now adds a real row with `knowledge.Run add` (KN-1, because the id form is `KN-%d`, knowledge.go:143). It writes `knowledge_written` KN-1 and keeps the `knowledge handed` absence check. Traced: idx holds `- KN-1: `, own = {`- KN-1: `}, so m = 0 and the function returns "". The unread error of that add is R8.
- R4 fixed: m counts the `rowLine.FindAllString` matches that are not in `own`. HasPrefix/Contains are gone. Traced for equivalence: `(?m)^- \S+: ` matches exactly `- <id>: ` for an id with no space. The old code also subtracted twice when one id had two `knowledge_written` rows, and the map form removes that error.
- R5 fixed:
  - The test is renamed `TestGateReturnDeathAndDoubt`. Grep for the old name over factory/ gives 0 hits.
  - The `run` field is gone.
  - The one-return-death row asserts the prefix `its plan still failed the form check after one return: `. That is the text of assignments.yaml:164, the same expected value as TestDeadEndsAndEntry (run_test.go:232).
- R6 fixed, cut by cut:
  - free_plan x3 (live, comparison, night): fixed: the table row was removed. The planner dead end stays in TestDeadEndsAndEntry (step "planning", `retry, stop`, run_test.go:231).
  - free_check comparison and night: fixed: that row's `modes` is `[]string{"live"}`.
  - free_check once and the `modes[:1]` branch: fixed: row and branch removed. Dying once -> relaunched, done stays in TestNoReplyAndDeadLaunch (run_test.go:385-388: `done`, `dead` = 1, 6 launches).
  - launch site night: fixed: the map is now live and comparison.
  - lost site night: fixed: the map in TestTakeoverRelaunchesTheStageInFlight is now live and comparison.
  - field `times`: fixed: gone, and `deadScript(t, c.stage, 2)`.
  - per-row `modes` field: fixed.
  - The test's "Expected from" comment names where the cut behaviours are still checked.

## Spec rows after the cuts (part B N4b tests, with part C N4b amend)

- N1 retries site: free_execute and free_check live are in TestRetryOnceThenDeadEnd. Dying once is in TestNoReplyAndDeadLaunch.
- N1 launch site live: TestRetryOnceThenDeadEnd.
- N1 mode class: comparison and night are on free_execute. Launch site and lost site run in comparison.
- ruling 2 and 13.1 M1 rows, the `run` rows, `resume` on running, and the cap: TestWaitStatusRunAreReadOnly.
- lost site and N3 (b), 13.4 M4: TestTakeoverRelaunchesTheStageInFlight.
- 13.5 M5 and the checker restart: TestCheckerRestartAndLedResume (untouched).
- 13.8 M8 and the `resume` rows: TestResumeRetryAndRefusals.
- NS rows, handed with part C's "none for an empty store": TestEndPrintAndSaversRunOnce.
- No spec row lost its test.
- Package time: 18.54 s, against 19.29 s at a45fb093 (DoD tail below, previous verdict's Trail).

## Findings

R7. **blocks the merge** -- free.go::resume, the line `case road != "launched": return unknownRoad(road, rec.ID)`, and its docstring "on a road nobody leads every choice is refused".
- Input: a `dead_end` with choices `retry, stop` on road "weird", and `factory free resume --task <id> --choice stop`.
- Output: `free: the road "weird" of this request is not known to run; see factory free status --task <id>`. status prints the dead-end question, which offers `--choice stop`, then `road "weird" is not known; see the record`. That is a circle. `run` is refused (not `running`) and `start` opens a new request. Nothing ends this one.
- Before this diff, `stop` there wrote `stopped`. The end branch reads no road: on led/solo `stop` also `break`s into it.
- The spec breaks twice:
  - part B N4b edges: "every state has a way out (`dead_end` by `resume`)".
  - It is also against VARIETY: no block on an unknown value.
- Fix: `case road != "launched" && choice != "stop":`. Update the docstring: retry/without are refused naming status, and stop ends the request on every road. Extend the oddEnd row with `--choice stop` -> `state: stopped`.
- Surface: resume's choice-by-road matrix. Neighbours walked:
  - retry and without on an unknown road: refused, correct.
  - stop on led/solo: `break`, correct.
  - stop on launched: falls through, correct.
  - `without` on the last stage of an unknown road: refused like retry. That is right, because its `done` print is the same end branch, but a `without` must first be offered by choicesFor of a known stage. It stays refused, because it implies a leader went on.

R8. **fix before merge, not blocking (tests)** -- two results are not read:
- run_test.go:634, `s.Locked(rec.lock(), ...)`. If the lock is not taken (ErrBusy after 10 s), the goroutine never starts and `<-done` waits until go test's timeout of 10 min. The test hangs instead of failing. Read the error and fail on it.
- run_test.go:796, `knowledge.Run(s, []string{"add", ...})`. If that add is refused (for example, a future required flag), the store stays empty and `handed` returns at `idx == ""`. R3's row then passes with the `m == 0` guard deleted. Check the error as run_test.go:415 and 476 do. The neighbours at 816 and 819 have the same shape and the same fix.

## Seam and class notes

- unknownRoad is added in state.go. runnable's sentence is unchanged byte for byte (it moved into the helper). Nothing is reordered.
- handed's readers (view only) are unchanged. The only new output is "" on an empty store, which part C asks for.
- NQ, N4c and NE zones were not touched. `wait` and `status` still never write: the sha rows of TestWaitStatusRunAreReadOnly pass, and the oddEnd resume row adds a sha check.

## Spot-checks

- CRLF: `grep -c $'\r'` over the diff gives 0.
- No Cyrillic in the diff or in the commit message: a Python regex for [U+0400-U+04FF] gives 0 for each, and 4 on the positive control `тест`.
- The commit names the invariants it touches: refusals and doors, one action one way, continuity, wait/status never write. They match the diff. The RULES pass is listed by heading.
- `say` (run_test.go:515) does not call t.Fatal, so using it in R1's goroutine is safe.

## Trail

Read:
- the previous verdict (whole)
- `git diff a45fb093 c3fc1185` (3 files) and the commit message
- free.go 241-332
- state.go 200-300 and 325-365
- store.go Locked (231-256)
- plan-nodes part B N4b build lines (resume, edges, tests)
- run_test.go: `^func Test` list, 378-394, 211-232, 515-520
- knowledge.go:143 and cli.go:28

The DoD in the clean clone (`git status --porcelain` empty before it):
```
cd factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/free/ ./tools/collect/ ./tools/rows/ ./cmd/factory/
ok  	factory/tools/free	18.542s
ok  	factory/tools/collect	0.137s
ok  	factory/tools/rows	0.572s
ok  	factory/cmd/factory	0.615s
```
Probes (`forge/tools/mutate_once.py --root <clone>`). Each control run was green, and `git status --porcelain` was empty after each.
1. free.go `claim(s, rec, kind, again, end)` -> `claim(s, rec, kind, nil, end)`, TestResumeRetryAndRefusals. Control PASS 1.70 s. Mutant: `run_test.go:641: stop over a newer running row: <nil> [start road running dead_end running stopped]`, `outcome: killed`.
2. free.go `case road != "launched":` -> `case false:`, TestWaitStatusRunAreReadOnly. Control PASS 1.11 s. Mutant: `run_test.go:723: resume on r-6d30cc6a: <nil>`, `outcome: killed`.
