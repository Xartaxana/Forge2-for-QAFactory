# t-9176: findings of the rejects before the last verdict, oldest first

## attempt 1 -- reject 2026-11-30 20:48:30Z, the Lead's reading of the hand-back of h-41
- R1: the DoD named the fillers `none` and `n/a`, edge 1 names six; the builder followed the DoD. The DoD is edited to the list of edge 1 before the next dispatch.

## attempt 2 -- critic verdict on reviewed:7d40b13 (h-43), reject 2026-11-30 22:01:02Z
t-9176: fit_with_fixes -- no blocker
class completeness: the six fillers of edge 1 walked, each listed
- F1 (not blocking): `None.` and `N/A` pass: the fillers are compared case-sensitively and with the full stop.
- F2 (not blocking): a repeated question with its question mark dropped passes edge 2.

## attempt 3 -- the Lead's check of the round of h-44 against reviewed:7d40b13, reject 2026-11-30 22:38:44Z
- border 2: the filler list gains `nil` and `no comment`; no finding asked for them.
- F1, F2: fixed -- the answer is lower-cased and stripped of `.?! ` before the compare.
- F3: a retro whose Q5 answer is `none` now shows `answers missing: Q5`; Q5 asks which questions to the owner are still open, and that session had none open.
- F4: `Nothing to add here.` passes: a filler is matched only as the whole answer.

## attempt 4 -- the Lead's check of the round of h-46, reject 2026-12-01 00:18:30Z
- the two added fillers are removed.
- F3: fixed for Q5 -- a `none` answer is skipped when the question id is Q5.
- F4: fixed -- a filler anywhere in the answer lists it.
- F5: a Q1 answer `The boot page said nothing about the worktree; I found it in git.` now shows `answers missing: Q1`.
- F6: a Q4 answer `none` (the session took no decision it is unsure about) shows `answers missing: Q4`, as Q5's did before.
