# Review of t-10846IMT (calibration tool), t-10848IMT

Reviewed: 9aac4da3 on 564d94b7. Window of every number: since 2026-12-15T15:04:21Z, `--root C:/QAFactory/forge2-repo`, 23.12.2026, 11 session journals.

calibration.py: blocker -- F1, F2: CI job `crap` goes red; half of the printed row 3 misses are not misses
transcript counts in retro.py: blocker -- F3: over half of the largest session's subagents are counted as `other`, and that is stored for good
seeded.py live: blocker -- F4: R2 still gives no verdict on the real journal, for a false reason
calibration.md rows: fit_with_fixes -- F7
the removed scripts: fit -- only run records and old reports name them; the outputs stay; text is in git
the mechanism row: fit_with_fixes -- F8
tests: blocker -- F1, F6
one road: fit -- no language, project or case branch
factory node: n/a -- forge and measure only
DUPLICATION AND CONSISTENCY: fit_with_fixes -- F9
CODE QUALITY: fit_with_fixes -- F9, F10
VARIETY: fit -- unknown role, model or transcript is counted or named, nothing stops
class completeness: walked empty window, torn line, missing transcript, same second, carriage return in an id, date-only `--since`, header passed by file; neighbours: rows 6, K8, K11

**Verdict: blocker** (failure_class: capability)

## Findings

F1. **Blocks.** measure/tools/calibration.py:194 `commit` (complexity 8) and :206 `git_part` (14): no test runs them. test_calibration.py is the only test that imports the tool and runs `journal`, `rejects`, `transcripts`, never `git` or `all`. At coverage 0 CRAP is 72 and 210 against the limit 20, with no row in forge/baselines/crap.json, so CI is red. Fix: one row with a temporary git repository (one mechanism commit without an axis line, one over 100 lines).

F2. **Blocks.** calibration.py:71-94 `next_move`, `mark`, `missed`. The Lead often writes `escalated` seconds after the redispatch (t-10378LOQ: reject 19:48:25, dispatch 19:48:35, escalated 19:48:39). The tool stops at the dispatch.
- Of 31 second rejects marked `none`, 16 are escalated right after the redispatch; 15 are real.
- Of the 33 printed misses, 15 are those and 3 are `last round`, which forge/COORDINATOR.md (Escalation and delegation) allows. 15 are real.
- Fix: an `escalated` before the next accept or reject counts; `last round` on the second reject is no miss.
- Same place, :126-127: a task whose third reject alone is in the window is printed under "second reject in the window" (by reading; no such case today). Test `counted[1]`.

F3. **Blocks.** forge/tools/retro.py `agent_role`. It reads `role:` from the first user message. The Lead also sends "Your dispatch header ... is the file <path>", which has no such line. Session 81c55668: 79 of 152 subagents are `other` (978/1459 one-call turns, the largest bucket). The journal's `role:<r> handle:<h>` equals the file name `agent-<h>.jsonl` and resolves 39 of the 79:

| role | turns printed | turns missed |
|---|---|---|
| builder | 797 | 650 |
| critic | 917 | 318 |
| scout | 265 | 60 |

For a cloud session the retro line is the only copy. Fix: join by handle first, then the message. Row 34 skips the same dispatches: print how many Agent calls had no header.

F4. **Blocks.** measure/tools/seeded.py `window_events`/`last_window`. Real run: `verdict: unknown (25 rejects without cause or role could make it worse)`. Of the 25, 3 are accepts, 19 are rejects of cause tooling and 1 of recon; none of these can move M1 or M2. Only 2 can, both capability (t-10808IMT, t-10812IMT: a `prepare` line and no `dispatch` line). With them M1 is 20/27 = 0.74 and M2 9/27 = 0.33: `within`. Fix: keep the cause of an unreadable reject; only capability, spec or no cause enters `unknown`. The existing LIVE rows (`Y` has no cause) still hold.

F5. Fix before merge, not blocking. calibration.py:253 accepts a date-only `--since`; git reads it as that date at the current time of day. `2026-12-22` gives 129 commits, `2026-12-22T00:00:00Z` 165, while the journal parts start at midnight. Fix: append `T00:00:00Z`.

F6. Not blocking. `missed` and `acceptances` run in tests but no assertion reads their numbers; a changed streak rule would pass. Fix: assert the miss count in the marks test (with F2's order) and one row 6 line.

F7. Not blocking. forge/calibration.md rows 6, K8, K11 still say `tool: none yet`, though `journal` prints their counts.

F8. Not blocking. mechanism-row.txt: "about 260 nonblank lines"; the file has 220 (`grep -c .`). Keys match the other measure/tools rows.

F9. Not blocking. calibration.py:27 is a third reader of the dispatch role beside journal.py:391 `ROLE_NOTE` and retro.py:56 `ROLE`; use `journal.ROLE_NOTE`. retro.py `HEADER` repeats dispatch.py:50 `NAMES`.

F10. Not blocking. What can go:
- `KINDS` and its loop (:30-35, :138-140): phrases of reading 2; three of six match 0 of 80 notes, one matches 1.
- the constant line "K6: one number" (:178); the docstring can say it.
- Add instead: "transcript here" with nothing in the window (4a36c8e4, fff1607f) prints no line; say so.
The rest earns its place: 265 lines replace 244.

## The question on `crap`

retro.py stays green, by reading and a line trace, not by a CI run. `cmd_sum` (17) is untouched and tested through subprocesses, which the job's coverage follows (`patch = subprocess`). The new functions get enough from test_calibration.py. calibration.py turns the job red (F1).

## Numbers recomputed

By my own reader of the journal files, without the tool:
- sessions 11, journals 12, lines 3187, tasks 582: equal.
- spec rejects now 80: critic 21, builder 39, designer 20, which is the tool's designer 16 plus none 4. The builder's 79 is one reject earlier.
- marks 31/19/21/3 of 74: equal. Cut at 00:40Z: 73 tasks, 78 spec rejects, marks none 31, converging 20, escalated 19, last round 3: equal to the builder's.
- **Not equal to reading 3's own carrier**: extra_reading.out holds none 27, converging 20, escalated 23, last round 3. The 4-task difference is unexplained; the builder's line should say so.
- "53 -> 33": the old journal_reading.py prints 53, the old check3_trails.py already printed 33. A choice between two old scripts, not a repair.
- Transcripts: the new counts are lower than the old script's by one turn per role and 3 dispatches a session (d1467a3b: 9 to 6). The old script also counted `api-request-blob` copies; the new one is right. Name the break for rows 18(e) and 34.

## Class notes

- K6 split (asked by L-585NRG) is not done. The tool's reason holds: 62 of 63 critic lines without `reviewed:` stand on the critic's own id. Record it when L-585NRG closes.
- 18 reject lines of 2026-12-23T00:38Z carry ids ending in a carriage return (`t-9266\r`). They add 18 false tasks to every count. Data, not this diff; `journal.py` accepting such an id is a proposed node, owner the Lead.
- Edges that hold: empty root, torn line, missing transcript, fewer than 27 accepts, rejects after the last accept (counted), equal seconds.

probe: none -- the tree is not clean (mechanism-row.txt is untracked) and mutate_once.py requires an empty status

## Trail

- Read: the whole diff, the five removed scripts, the calibration-3 report, L-585NRG, L-147.
- Tests: test_calibration.py 4 passed; test_start_tools.py -k retro 48; test_seeded.py -k live 24; test_token_tools.py -k retro 38.
- Ran: the tool on both roots; `seeded.py live`; `crap_ratchet.py --local --list` (complexity only, no `coverage` module here); a line trace of the calibration and live tests.
- No pull request exists for the branch, so no CI run was read.
