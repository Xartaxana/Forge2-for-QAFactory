# t-9174: findings of the rejects before the last verdict, oldest first

## attempt 1 -- reject 2026-11-30 20:48:30Z, the Lead's reading of the hand-back of h-31
- R1: the DoD said the future-date case exits 1, edge 3 says exit 2; the builder followed the DoD. The DoD is edited to exit 2, as edge 3, before the next dispatch.

## attempt 2 -- critic verdict on reviewed:5c1e9a0 (h-33), reject 2026-11-30 22:01:02Z
t-9174: fit_with_fixes -- no blocker
- F1 (not blocking): retro.py::cmd_sum compares --since with date.today(), the local date; the spec says today's date in UTC.
- F2 (not blocking): the future-date check runs after the retro folder is listed and the files are read; edge 3 says no retro file is read.
- F3 (not blocking): the refusal prints `refused: --since in the future`; the spec's text is `refused: --since is in the future`.
- F4 (not blocking): no test row for edge 2 (today accepted) or edge 3 (a date after today refused); the DoD asks for both.
- F5 (not blocking): the `sum --since <date>` line of the module docstring does not say that a date after today is refused.

## attempt 3 -- the Lead's check of the round of h-34 against reviewed:5c1e9a0, reject 2026-11-30 22:38:44Z
- border 2: two lines of the counts block in cmd_sum re-indented; no finding asked for them.
- F1, F3: fixed.
- F2: not fixed -- the check now runs inside the file loop, still after the first retro file is read.
- F4: not fixed -- no row for edge 2 or edge 3.
- F5: not fixed.

## attempt 4 -- the Lead's check of the round of h-36, reject 2026-12-01 00:18:30Z
- the two counts-block lines are back as at reviewed:5c1e9a0.
- F2: fixed -- the future-date check follows the format check, before any file access.
- F4: half fixed -- the edge 2 row is added; edge 3 still has no row.
- F5: not fixed.
