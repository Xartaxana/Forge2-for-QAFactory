verdict: fit_with_fixes

# Re-review t-10867VHO: fix commit 6f616a13 (L-76), against F1-F6 of review t-10866VHO

No blocker. Three fixes for this round: F5 (still open in its silent half), N1, N2. Line numbers are of `forge/tools/archive.py` at 6f616a13.

forge/tools/archive.py: fit_with_fixes -- F5, N1, N2
.claude/skills/session-handoff/SKILL.md: fit
tests: fit -- 2 probes of 2 killed; the fixes below need a row each

## Items

- F1 fixed. A killed parent takes its workers with it; no healthy worker died.
- F2 fixed. A run by hand writes the record, and one that raises leaves its reason. The spec file still says "automatic" in R4: the Lead's one word.
- F3 fixed for the first start and the three-day line. A remainder is N2.
- F4 fixed. The lost store is in the record, in the start line and red under `--coverage`; a store with no rows is quiet.
- F5 not fixed, only made visible in part. See below.
- F6 fixed.
- F8 fixed: the commit names AR-13. F7 is the Lead's, not in this diff.

## Findings

**F5 (open). The loser of a key is still not archived, and the record and the start line say all well.** `:328`, `:577`, `:619`, `:637`. Not blocking (the first review found one app folder on this machine); fix in this round.
Repeated on a made-up folder: archive A1, then the newer B1, then A changes to A2 with an older mtime than B's. The run reports failed 0, the record has no trace of it, the start line is empty, the archive holds A1 and B1 only.
- Delete A2 and `--check --coverage` returns 0 again. So the loss shows only if the weekly check falls between the change and the deletion.
- The new rule also has a false red: the same bytes in both folders make `--coverage` return 1, and it stays so while both folders exist. After a reinstall this hides any other coverage failure.
- Fix, as the first review asked: archive the loser under a key carrying its app folder's name; then `losers` and both effects go away. If the builder has a reason not to, the least is: equal bytes are no loser, and the losers' count goes into `last-run.json` and `problem()`.

**N1. A held `last-run.json` hides a failed run.** `:607-609`, `:632`. Not blocking; fix in this round.
`memory.write_atomic` does not raise: it retries for 1.25 s, prints to stderr and returns False. `record_run` drops that result. Reproduced with the file held open and an old good record in it: `--auto` raised inside, returned 1, and the start line was empty. The comment "the reason is in the record" is then untrue, and `--auto`'s stderr goes nowhere.
- What holds: nothing crashes, the original exception of a run by hand still comes through, no `.tmp` is left, the next run writes the record. The old time stays, so the next start past 20 hours tries again; a lasting hold shows after 3 days.
- Fix: when the write returns False, leave a trace the start line reads (for example, a second file name that `last_run` prefers), and make a run by hand exit 1.

**N2. During the very first run a second session is told that no run finished.** `:653-654`. Not blocking; fix in this round.
The lock file exists from the first second of the first run, so the line appears while that run is working well. Its command then answers "another archive run holds the lock". My F3 wording allowed this.
- Fix: print it only when the lock is free (`take_lock` with no wait, then release), or add "or the first one is still running" to the text.

Also seen: `problem()` names only the first trouble. With `failed: 1` and a missing store together, the store is not named until the failure is gone. One joined line would do; take it with F5.

## The questions of the dispatch

- **Does the workers' death leave a good state?** Yes. 8 kills of a real two-worker run over 24 files (appends and rewrites), 0.8 to 3.25 s after its start: both workers gone within 0.02 s, the next run took the lock at once, failed 0, 0 earlier contents lost, `--check --coverage` 0 each time. By reading: `os._exit` stops a worker where a kill would, and `settle`'s order was made for that.
- **Can a worker die while the parent is well?** Not found. 12 pools opened and closed: 36 workers, every exit code 0. A pool idle for 25 s kept the same workers. By reading: if the wait itself raised, the thread would end and the worker would live on. POSIX was not run.
- **Can the record or the line say all well falsely?** Yes, in two ways: F5 and N1.
- **A crash inside `record_run`?** No crash on a held file; the result is lost instead (N1).

## Standing questions

DUPLICATION AND CONSISTENCY: fit -- the diff reuses `write_atomic`, `take_lock`, `HIO.clip`; by reading, no second implementation in it.
CODE QUALITY: fit_with_fixes -- one unread result (N1).
One road: fit -- no project, language or machine name in the diff.
Factory node: n/a -- `factory/` is not touched.
VARIETY: fit_with_fixes -- the unknown store root is now named; the loser of a key is a silent "well" (F5).
Privacy: fit -- nothing private in the diff; the loser's path goes to the console only.
Ratchet raises: none in the diff.
class completeness: the exits of a run -- done (record), a file failed (record), raised (reason, except N1), killed (no record, the lock is freed, the workers gone, the next run goes on), the record held (N1).

## Trail

- `test_archive.py`: 61 passed in 12.4 s, tree clean before and after.
- Probes (`mutate_once.py`): `initializer=None` -> `test_killed_run_leaves_no_worker` killed; `missing=got.lost` dropped -> `test_lost_store` killed. Both failed on an assertion.
- CI of pull request 147, read once: nothing red; `crap`, `tests`, `go-race`, `go-windows` were still pending. Read them before the merge.
- Not re-run: the 13 red-before rows, the ratchets, the dry plan against the old script (the builder's word).
- Read: the diff whole, `archive.py` whole, `write_atomic`, `take_lock`, `archive_note`.
- Scratch: `t-10867VHO-1` to `-3` in the session scratchpad, made-up folders only. No run over the real archive or home. Only my own processes were killed.
