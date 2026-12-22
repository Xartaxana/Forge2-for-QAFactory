# Re-review of t-10796IMT: the fix round 1bde83e2..2a3559c6 (critic, t-10800IMT)

## Verdict

- arm fix: fit_with_fixes -- findings 1 to 9 are answered and no low price passes unmarked; N1 to N3 are fixed before the first paid run, N4 with them; none blocks the merge
- finding 1: fit -- closed, arm.py::session_money (`wanted`, request not `done`)
- finding 2: fit -- closed, arm.py::run_row (`transcripts`), arm.py::posix_path
- finding 3: fit_with_fixes -- closed in "Once" and the void list; the haiku line contradicts the `status` line (N2)
- finding 4: fit -- closed, step 2
- finding 5: fit_with_fixes -- step 3 lists the runner, not the stage it started (N3)
- finding 6: fit -- all eight closed (Once, steps 2, 3, 5, Reading, void list)
- finding 7: fit -- closed, "Threshold", as ruled
- finding 8: fit -- closed, test_recount; the tier mutant that survived is now killed
- finding 9: fit -- closed, transcript_calls, session_money, write_reset, recount
- question 1, whole transcripts: fit_with_fixes -- no phrase voids a run by itself; the harness's scratch folder can (N4)
- question 2, honest endings: fit_with_fixes -- `stopped` and a led request left open have no way out but a repeat (N1)
- question 3, runbook: fit_with_fixes -- copyable, in order, no step hangs; N1 to N3 are its gaps
- tests: fit -- three mutants, three killed; expected values by hand from the rate rows
- duplication and consistency: fit_with_fixes -- `STATE_KINDS` copies a Go table that N1's fix makes unnecessary
- code quality, variety and one road: fit -- `emit` reused; one method for both roads
- class completeness: money battery and path forms walked again, and every state row as an ending

## First review's folders on the new head

| Folder | Before | Now |
|---|---|---|
| stage t2 in flight | 0.039 | unmeasured: the request has not ended |
| request waiting | 0.039 | unmeasured: the request has not ended |
| chat transcript absent | 0.03 | unmeasured: no transcript of session chat |
| full, with a `done` row | 0.06422 | 0.06422 |
| no model; `cache_creation` a list; output null or text | traceback | unmeasured |

Leak forms: both escaped-backslash rows are now found; the misses left were accepted before.

## New findings

N1. **Fix before the run. Net logic: one line less.** Both cards run in `comparison` mode. There run.go::deadEnd writes `stopped`, not `dead_end`, and no row follows it, so the spend is final. The row says unmeasured, the runbook says void and repeat. Failure: a road that often stops is run again until it succeeds, and its failures never show. Fix in `session_money`, replacing the `STATE_KINDS` check and the table:

    out["ended"] = [[r["kind"] for r in log if r.get("kind") in ("done", "stopped")] for log in logs]
    if not all(out["ended"]):

   Tried in a copy: `stopped` is priced, the open states stay unmeasured, 9 tests pass. Runbook step 7: "`stopped`: step 8; write the stage and `why` beside the price; it is not cheaper than a `done` arm". Add for led: "price says not ended and no question is open: the agent left the request; repeat once, a second time is the result".

N2. **Fix before the run. Text.** `model_status` with sonnet and haiku returns `unmeasured: model`. The void list's first line then voids a led run for the haiku subagent its fourth line allows. Fix the first line: "`status` is not measured (except `unmeasured: model` whose only extra model is a built-in subagent's)".

N3. **Fix before the run. Text.** A stage is `claude -p ... free-mcp.json`: no `mybooks-runs` in its command line, and stopping the runner does not stop it. It goes on using the next arm's stand, unseen by step 3. Fix: match `'mybooks-runs|free-mcp\.json|factory host_adapter grant'` (the last is in every stage's deny list), and "stop the runner first, then each stage listed".

N4. **Fix with them. Text.** The harness's scratch folder here is `Temp/claude/<16 hex>/<session>/`; `own_space` knows only the folder-name form. In 82 other session folders, 4 show such a path as a leak. Add to the `leak` line: "a path under Temp/claude/<16 hex>/<a session id of this arm>/ is the arm's own scratch, no leak".

## Spot-checks

- Phrases, counted only: 0 of 82 folders outside the forges hold one; positive control: `false_pass` in 15 old-forge transcripts. None in the built package.
- PowerShell lines run on dummies: the Start-Process form returned in 1 s with a grandchild alive, environment and folder inherited; wall-time formula 1260 s, as by hand.
- Private Mailpit on other ports: newest first, token found, DELETE empties it.
- Not run: the seed proof and `services` on the real stand.

## Trail

- Read: the diff, runbook, cards, stand.ps1, seed patch; parts of arm.py, factory/tools/free, launch.go, claude-code.yaml.
- Control: test_arm_prepare.py, 9 passed. Probe (mutate_once.py, clone): transcripts not scanned, killed; segment sessions dropped, killed; tier size 0, killed. Status clean after.
- CI 50966753944 on 2a3559c6: success.
- Scripts: scratchpad/t-10800IMT-1. No harness session started, stand unchanged.

## The Lead's walk of the last fixes (22.12.2026, over 2a3559c6)

- fixed N1: arm.py::session_money, the diff of the finding as written; `STATE_KINDS` is gone; test row `stopped` priced 0.1095; runbook step 7, both the `stopped` and the led line.
- fixed N2, N4: runbook, the void list's `status` and `leak` lines.
- fixed N3: runbook step 3, the match and the order of stopping.
- Border 0: no function, branch, state or write path beyond the finding's own two lines. 10 passed in test_arm_prepare.py.
