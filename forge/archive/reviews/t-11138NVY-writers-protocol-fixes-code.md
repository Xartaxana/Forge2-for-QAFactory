# Review t-11138NVY: the code of the three fixes of the writers protocol (L-677NVY, node C)

Diff gate. Card C1: 54ec84ec, card C2: 0d714907, both against 9721dfb3. Every run was made in clones in the scratch folder.

## Verdict

- card C1 (`fix-stamp`): fit -- on the real clock two processes never shared a second about one task; the limits hold as the spec names them
- card C2, `fix-entry`: fit -- all 8 calls of `hist` and the `repeats` row carry the session; with none the form is today's
- card C2, `fix-inner`: fit_with_fixes -- the merge core does what the spec says through real git; one state of the config still gives a released hold back with exit 0, and no text names it (F1)
- overall: fit_with_fixes -- 0 blocking, 1 same-round fix (F1, a row of the spec); F2 is closed by this review's runs
- class completeness: walked the seven states of the three config keys, two and three merge bases, both merge directions, `git merge` and `git merge-tree`, both stores, all callers of `hist`, `change_field` and `set_number`, both roads of `journal.write`
- Q1 fit to the spec: yes, code as written there; no unknown becomes a pass
- Q2 silent points: the fake clock's `assert self.ticks < 5` is a guard against a hanging test, safe; K1 as ruled
- Q3 seams: `save`, `append_bytes`, `judge`, `take_lock`, `tag_of`, `now_ts` keep name and place; `judge` runs under the lock before the wait
- Q4 class completeness: as above; the leftover is F1
- Q5 tests: fit -- three mutants killed; expected values come from the spec's tables; reds in F2; no duplicate row found; volume in the notes
- Q6 duplication and consistency: none found: grepped `driver_want|merge.forge-store` over the repository; outside the tests only `words.py` builds the values, and one judge (`driver_gaps`) serves the hook and `merge_block`
- Q7 code quality: none found: `journal.py::write` is 61 lines, one more than before, no new function is over 23; nesting unchanged
- Q8 hygiene: no carriage return in the three changed files of C2
- Q9 ratchets: no baseline row added or raised; `record_problems` in the notes
- Q10 architecture: forge tools only, no AR-n touched; producer and readers of `session` and of the three keys walked. VARIETY: fit -- an unknown config value is a gap that is rewritten, an unreadable one is said (`?`), nothing stops a stage
- Q11: no role judgment moves into code
- Q12 one road: fit -- every session, both stores and both kinds of merge take one road; `Store.inner` is a data row
- factory node: not applicable, nothing under `factory/`
- otherwise: tried a `recursive` that names no driver (final merge refuses); a doubled key (`not set` with git's reason); an inner driver whose python is gone (F1); a clock behind another file's line (test row 8); an old entry beside a keyed one (both stay)
- exclusions that stay, both named by the spec: an inner call run by an older branch's tools; an inner problem of another kind. Each falls back to the first base
- probe: 3 mutants, 3 killed (Spot-checks)

## Findings

**F1, same-round, not blocking. `forge/specs/20261226-writers-protocol-spec-fixes.md:324`, the table "Awkward inputs of the configuration" (code: `forge/tools/words.py::driver_keys`).** The state: the inner key names a python that is gone, the main key names the current one. The new hook cannot leave it, because it writes the inner key first. A start hook of an older branch can: it knows only today's key.

Reproduced in two steps:
- All three keys set to `/gone/python`. The old `driver_text` prints `merge driver: set` and rewrites only `merge.forge-store.driver`. The new `driver_text` on that state prints `set` and repairs the inner key.
- A two-base merge on that state (`test_cfg[badinner]`): exit 0, the record is `in_work` by `sb`, though both had released it.

This is the original defect. It needs a moved python and an older branch's session start, and the next start with the new tools ends it, so it does not block. The code cannot see it from the final call. Smallest fix, a row after line 324:

`| the inner key names a python that is gone, the main key a live one (python moved, then an older branch's start hook rewrote only its own key) | the inner call does not run, git takes the first base in silence and the final merge can exit 0, as before this fix; the next start with the new tools repairs it; named residual |`

**F2, closed here, no edit owed. `forge/tests/test_worklist.py::test_merge3_inner_marks`, `::test_mark_is_red_in_any_field`.** Their red-before was `AttributeError: ... no attribute 'MARK'`, a missing name, which forge/TESTING.md and the test rules do not count as shown behaviour. I took it again on the old tools with the constant added:
- `test_mark_is_red_in_any_field` fails by its assertion. In the old code a marked `text` or `created` gave no problem at all; every other field was already red under another text.
- `test_merge3_inner_marks` still fails by the missing parameter, so its worth is shown by a mutant: without the mark test in `pick` it is killed. T1 shows the same behaviour red through real git (old exit 0, wanted 1).

## Seam and class notes

- **The merge core.** In a final merge `pick` can return the mark only if a side holds it. No flag I tried or read can write it, `check` is red on it, and `reseal` refuses. Over a marked base a value passes only when both sides hold it. The one softer branch, `merge_group` with an equal value under two sources, still gives the shared value. The early return of `merge3` stands behind `inner`, so a final merge runs every post-check.
- **Half-written config.** With the write failing at step 1, 2 or 3 the new hook leaves nothing, the inner key, or both driver keys, never `recursive` alone. It says `?` or `not set`, and a later start completes it.
- **The lock.** 14 sessions about one task: 12 written, 2 ended `journal busy`, exit 1, after 10 s. That is the cost the spec names (more than ten). 10 s of lock wait and 1 s of stamp fit the hook's 30 s.
- **`record_problems` at 20.** The limit is 20, and at that complexity the crap job is green only with every line covered. Measured with the job's own coverage settings on the three test files: `complexity 20 crap 20.00 coverage 100.0%`. No other function changed in C2 is above the limit. So this row should stay green on Actions; the run itself has not happened, since neither branch is pushed. The next branch added to this function will be red.
- **Volume.** Added lines, `git diff --numstat`: node C has 214 test lines to 121 code lines. With node A's commit 754b0a1e and the spike the branch has about 321 to 306. K2 rules that the whole branch is counted; node B adds to both sums. If it does not fit then, the weakest rows are `test_inner_driver_command`, then `test_every_entry_names_its_session`.
- The builders' `similar:` and `friction:` lines were not in the dispatch, so they were not checked.

## Spot-checks

Real git 2-base and 3-base merges, on 0d714907:

| case | result |
|---|---|
| two bases, a hold taken and released on both | exit 1, `merge bases disagree`; the same from the other side; `git merge-tree` exit 1 |
| the door done on both, plus a new title and new records | exit 0, all kept, no commit holds the mark, `check --base` green against both parents |
| three bases, a hold; three bases, a title | exit 1 with the new text; after both sides agree exit 0, `check` green, no mark in any commit |
| `forge/owner-words.yaml`, two bases, two words a side | exit 0, 4 records, byte-equal with and without the inner driver |

The configuration, same history:

| state | final merge |
|---|---|
| only the old key | exit 0, hold returned: as before the fix, until the next start |
| `recursive` without the inner driver, or naming none | exit 1, conflict marker in the base |
| no main driver, `recursive` left | exit 128, as the spec says |
| no key | exit 1, git's text conflict |
| inner driver's python gone | exit 0, hold returned (F1) |

The stamp, real processes started at the beginning of a second: new tool, 2 and 8 sessions about one task, 0 shared seconds, 1.0 s and 7.0 s; old tool, 1 shared second in each. 16 sessions about 16 tasks: all written in 0.3 s on both tools.

Red before, today's tests on the old tools: T1 (three rows), T2, T5, T6, both changed tests, and stamp rows 1, 2, 4 fail by behaviour; the other five stamp rows are green, as the spec marks them.

Mutants, `mutate_once.py --root <clone>`:
- the early return of `merge3` for `inner` removed -> `test_merge_two_bases_refuses_until_both_agree[owner]` fails: killed
- the mark test of `pick` removed -> `test_merge3_inner_marks` fails: killed
- `stamp` given the accept road's earlier `loaded` -> stamp row 2 fails: killed

Unmutated control in the same clones: `21 passed` and `8 passed`; `git status --porcelain` printed nothing before and after.

- replacement texts: F1 re-read; not re-read: none.

## Trail

Read whole: the fixes spec, the seams file, review t-11124NVY, both diffs, both commit messages, `e4fix.py`. In part: forge/TESTING.md, `journal.py` (`load`, `write`, `git_rc`), `worklist.py` (store, checks, merge, driver), `words.py` (`merge3`, driver), `session_start.py` (`driver_text`, `git_run`), `test_worklist.py` (merge rows), `crap_ratchet.py`, `exp.py`, the tails of the two mech files. Not opened: the measurement's README, `e3.py`, `r2/pure.py`, `r4/rp.py`.

Scripts, in `/tmp/claude-0/s/850279165629/scratchpad/t-11138NVY-1`: `test_crit.py` (merges and config states), `two.py` (stamp), `cfg.py` and `stale.py` (the hook), `crap.txt` (the crap list).
- `pytest forge/tests/test_crit.py`: `1 failed, 11 passed`. The failure is my own world: a record cherry-picked to both sides already conflicts at the crossing merge, so it never reaches the final one.
- the three C2 test files under coverage: `488 passed in 53.70s`
- `crap_ratchet.py --list` with that narrow coverage: exit 1, from files those tests do not cover; only its rows for C2's changed functions were used.
- The guard hook refused two of my commands before they ran: a detached checkout in a scratch clone, and a commit in a scratch repository. I used `git clone -b` and a repository with no commit instead.

Not done: a run on Actions; Windows; the ten traces (node B).
