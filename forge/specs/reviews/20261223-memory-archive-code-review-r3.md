verdict: fit_with_fixes

# Re-review t-10868VHO: commit 12dec620 (L-76), against F5, N1, N2 of review r2

No blocker. F5, N1 and N2 are fixed. One new defect of this diff, D1, not blocking: fix in this round.

forge/tools/archive.py: fit_with_fixes -- D1
tests: fit -- 3 probes of 3 killed; D1 needs a row

## Items

- F5 fixed, in the "least" form. Equal bytes in two app folders: `--check --coverage` 0, no line. A changed older file: `losers: 1` in the record, a start line. What this form accepts: once the loser is deleted, the next run clears the line and its bytes are gone.
- N1 fixed. With `last-run.json` held open, a raising `--auto` left its reason in `last-run-2.json` and the start line showed it; the next good run cleared it. With both names held, a run by hand exits 1; a raising `--auto` stays silent (3-day line).
- N2 fixed. Lock held: no line. Lock free and no record: the line.
- "Also seen" of r2 fixed: the troubles are joined.

## Findings

**D1. The start line says "not archived" about a file that is archived.** `:330-331`, `:656-657`. Not blocking; fix in this round.
Input: one key in app folder A, archived by a run; then a newer file of that key appears in folder B. The next run keeps A's bytes as `x.16a36e86.xz` and archives B's. Yet the record says `losers: 1`, the line says "1 file(s) not archived", and `--coverage` returns 1. This repeats at every start while both folders exist, and the command the line offers does not clear it.
- Neighbours walked: equal bytes, older bytes never archived, loser deleted: all right.
- Fix: a loser whose sha256 stands in any manifest row of its key is no loser (all rows, not only the last). Row: archive A, add a newer B, run; expect no line and coverage 0.

## Readers of last-run.json

`last_run` only, for `auto_run` and `status_line`; both see the newer file. `--check` does not take the second file for an orphan (exit 0 with both present).

## Standing questions

DUPLICATION AND CONSISTENCY: fit -- none found: by reading the diff.
CODE QUALITY: fit.
One road: fit.
Factory node: n/a.
VARIETY: fit_with_fixes -- D1.
Privacy: fit. Ratchet raises: none in the diff.
class completeness: record free / first held / both held; lock free / held; losers as in D1.

## Trail

- `archive.py`, its test file and `memory.py` are the same at 12dec620 and at the worktree's head 427a062b (a merge of main), where I ran.
- `test_archive.py`: 64 passed in 17.3 s; tree clean before and after.
- Probes (`mutate_once.py`), all killed on an assertion: `if not same` -> `if True`; only the first record name written; the line printed with the lock held.
- CI of pull request 147: nothing red; `crap`, `tests`, `quick-b`, `quick-c`, Go jobs pending: read before the merge.
- Not re-run: the 11 red-before rows, the ratchets. Scratch: `t-10868VHO-1`, made-up folders only.
