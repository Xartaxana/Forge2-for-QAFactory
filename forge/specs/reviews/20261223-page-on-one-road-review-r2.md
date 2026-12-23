verdict: fit_with_fixes

# t-10840IMT: re-review, `7b013baf..d819869d -- factory`

- N1: fixed. The torn roads1 copy names its launches; `agree` is gone.
- N2: fixed, but opens R1.
- N3: fixed.

**R1. A stage whose work was found is now marked incomplete.** capture.go:624, page.go:833-862. Not blocking; fix this round.
Input: plan has a request in its window, check has none.
Before: `plan | 0 | 1 | 15 | ✅`. Now: `plan | 0 (unknown: ... hand-outs of check) | 1 (unknown: ...) | ❌`; general chat too. A stage just handed out does this until its first request.
Cause: the unit names a request, so stageRows puts it on every stage.
Smallest fix, tried in a clone: a `Stage` field on Unmeasured; stageRows puts such a unit on its own stage only, not in the rest. Plan reads clean; check, Sum and Summary stay marked. TestProfileRowAbsent compares the printed struct and needs its text changed. Add a row: one stage found, one not.

## The question

- All work found: no false unknown.
- Mark lost: none. Tried: absent child file, two requests in one session. Span order (read): each span adds only its own units.
- Summary now agrees with the Sum: right.

## Lines

- tests: fit_with_fixes -- R1's row
- one road, factory node, VARIETY: fit
- duplication: none found: `StageRows(` has two callers, both handle `bad`
- code quality: fit
- class completeness: found/empty, all found, absent child, two requests, open hand-out, torn record

## Trail

- Scratch: scratchpad/t-10840IMT-1. Five inputs and four real project copies, old and new code; only the torn copy's page changed size.
- mutate_once.py: `launched` dropped, killed; `IsZero` dropped, killed; the `named already` guard, invalid (my test argument), so not probed.
- Not checked: CI, the free package whole.
