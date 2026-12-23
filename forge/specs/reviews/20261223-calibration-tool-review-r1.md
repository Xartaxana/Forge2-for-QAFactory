# Re-review of t-10846IMT (calibration tool), t-10850IMT

Reviewed: `dec0391b..0b465210`. Window since 2026-12-15T15:04:21Z, root C:/QAFactory/forge2-repo, last line 02:06:59Z.

## F1 to F10

- F1 fixed: test_calibration.py `test_git_part_names_...`; `commit` 8 and `git_part` 14 fully covered.
- F2 fixed: calibration.py `MOVES`, `mark`, `missed`.
- F3 fixed: retro.py `handle_roles`. 39 subagents of 81c55668 now get their role. The 40 still `other` are release-smoke players.
- F4 fixed: seeded.py `window_events`, `report_live`; the real run says `within`.
- F5 fixed for a bare date; sibling left, N3.
- F6 fixed: miss count and row 6 asserted.
- F7 fixed: calibration.md rows 6, K8, K11.
- F8 fixed: 212 lines.
- F9 fixed: `journal.ROLE_NOTE`, `dispatch.NAMES`.
- F10 fixed: `KINDS` and the K6 line gone; the new print is N5.

## The numbers

**Misses, 16 against 15: the tool prints 16 correctly by its rule; 15 are real violations. Not new lines, no bug.** Cut at 00:40Z the tool also gives 16. The 15 are the tasks whose second reject has no mark. The 16th, t-10466LOQ, was escalated after its second reject, went to the Architect after the fourth, then got two more rejects; the last says "stopped by the Architect", so nobody stood above. The first review counted it among the late escalations; really 14 of those leave, plus 3 `last round`: 33 - 17 = 16.

**75 second rejects against 74:** a new line, t-10841IMT at 01:54:15Z, converging (21 to 22).

**M1 0.78 against 0.74: both right, two causes.**
- The first review had 18 readable capability rejects and added the 2 with an unreadable role: 20/27. The tool keeps those 2 out of M1 and adds them only when testing the limit.
- Three capability rejects came later (01:46:15Z, 01:54:15Z, 02:00:27Z): 21/27 = 0.78. With the 2 unreadable, 23/27 = 0.85, still under 1.0.
- M2 is 9/27 in both. My own reader gives the same counts.

## CRAP by line trace, limit 20

No touched function is over the limit. Retro's child processes are traced too; an estimate, `coverage` is not installed.
- calibration.py: highest `acceptances` 17.0, `git_part` 14.0.
- retro.py: `session_counts_tx` 15.0, `render` 15.0, `cmd_check` 12.3.
- seeded.py: `window_events` 15.1, `report_live` 11.0.

## Findings on the fix diff (none blocks; all before merge)

N1. calibration.py:72, `escalating:` counts as a mark. No rule or journal line has it; only the open record L-584NRG plans it. `escalating: lead`, then a redispatch and an accept with no `escalated`, is no miss: a promise passes as the act. Fix: remove the word here; L-584NRG adds it with its rule.

N2. calibration.py:64-66, `next_move` stops at a tooling reject, which `tries` calls no attempt. Reject, reject, phantom reject, `escalated` gives a false miss (run). Fix: skip rejects that are not in `tries`.

N3. calibration.py:244-247, a time without `Z` is accepted and git reads it as local. `2026-12-22T00:00:00` gives 185 commits, with `Z` 165. Fix: require `Z` when there is a `T`.

N4. retro.py:347-348, reading back `Agent calls with no header` is run by no test, nor the prose line above it. Fix: add both lines to the stored block of the existing "elsewhere" test.

N5. calibration.py:231, "nothing counted in the window" also follows "none: no transcript here, no stored line" (5 sessions), so unmeasured reads as zero. Fix: print it only when a transcript is here.

## Edges

- Shared handle: 84 of 2198 handles stand on several dispatch lines, none with two roles.
- Reject with no cause: still weighs on both numbers (LIVE row `Y`).
- `last round` matches anywhere in a note; all 3 hits are true marks.

tests: fit_with_fixes -- N4; no duplicate row
one road: fit -- no such branch
factory node: n/a -- forge and measure only
DUPLICATION AND CONSISTENCY: none found: grepped `ROLE_NOTE`, `HANDLE` in forge/tools, measure/tools
CODE QUALITY: fit_with_fixes -- N1
VARIETY: fit_with_fixes -- N5
class completeness: walked `--since` forms, trail orders, causes, handles

## Trail

- Probe, mutate_once.py, clean tree, 3 of 3 `outcome: killed`: `dispatch` back in `MOVES`; the handle's role ignored; an unreadable spec reject not weighed.
- Control: test_calibration.py 7 passed; test_seeded.py -k live 26; test_start_tools.py -k retro 48.
- No pull request exists, so no CI run was read.

**Verdict: fit_with_fixes** (0 blocking, 5 before merge)
