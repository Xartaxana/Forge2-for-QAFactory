verdict: fit_with_fixes

# Review t-10866VHO: the transcript archiver as a forge tool (L-76)

Under review: t-10865VHO, commit 4a607935. F1, F2, F4 block the merge; the rest are fixed in the same round (F7 is the Lead's).
Paths are under `forge/`; line numbers are of the reviewed commit.

forge/tools/archive.py: fit_with_fixes -- the moved core equals the old script; F1-F5
forge/hooks/session_start.py: fit -- no hang, no held pipe, no start outside a main checkout with an archive folder
.claude/skills/session-handoff/SKILL.md: fit_with_fixes -- F6
forge/calibration.md, forge/mechanisms.json: fit
tests: fit_with_fixes -- 3 probes of 3 killed; F1, F2, F4, F5 need a row each

## Findings

**F1. Killing a run leaves its workers alive, outside the lock, for good. Blocks.** `tools/archive.py:501`, `:568`.
The lock belongs to the parent, the packing is done by pool processes. Measured on a made-up folder (24 files of 6.3 MB, `--workers 2`): I killed the parent after 4 s. Both workers were still using CPU when I looked, more than 100 s later, while a second run held the lock and packed the same keys. After all 24 files were done, the two orphans were still there, idle, and I had to stop them.
- E2 and R3 are broken: the lock is free, but the killed run is still writing.
- Both sides write the same `<dst>.tmp`. 25 rounds of two unlocked packs of one rewritten file: 35 packs ok, 15 failed with PermissionError, the old copy lost 0 times. So on Windows this is false failures, not loss. By reading only: on POSIX a rename of a `.tmp` another process has open succeeds, so the protection Windows gives is absent there.
- Nobody sees the orphans: their command line is `multiprocessing.spawn`, with no tree path for the start hook's `old processes` line to match.
- Fix: a pool `initializer` that starts a daemon thread waiting on `multiprocessing.parent_process().join()`, then `os._exit(1)`. Tried in a separate toy pool: with it both workers were gone 1.5 s after the kill, without it both lived. A kill at any step is already safe (settle's order).

**F2. A manual run does not clear the failure line. Blocks.** `tools/archive.py:685-690`.
Reproduced: a record with `failed: 1`, then a clean `run_archive`: the start line still says `the last run failed on 1 file(s)` and names the very command that was just run. It stays until the next automatic run, up to 20 hours. I agree with the Lead: every finished archiving run writes the record, a plain run that raises included (record the reason, then raise). The `--auto` freshness may then count a manual run too: it did the same work. R4's word "automatic" changes in the spec.

**F3. The line with no record is noise at the first start. Fix before merge.** `tools/archive.py:611-612`, `:618`.
Three simultaneous first starts on a made-up folder all printed `no finished automatic run is recorded`, and the run they had started finished 1.6 s later. The same happens after any break of three days: the line reports what this very start is repairing. R6 asks for the three-day line, so do not drop it.
- No record and no `archive.lock`: nothing has ever been started, print nothing.
- No record but the lock file exists: a run started and never finished, print the line.
- Three days: say that a run was started now, and give the command for the case the line is still there at the next start.

**F4. A store whose folder is missing counts as "all well". Blocks.** `tools/archive.py:361-363`, `:557`, `:604`.
Reproduced: the only store's root points nowhere; `--auto` records `archived 0, failed 0, unreadable 0`, and the status line is empty. "root missing" is printed only to a console that `--auto` throws away, and `--check --coverage` does not count it. A session with another `CLAUDE_CONFIG_DIR`, or a host that moves its folder, stops the archiving in silence while the host goes on deleting. 
- Fix: a store that has manifest rows but no root goes into `last-run.json` and the start line, and fails `--coverage`. A store with no rows (`codex-archived-sessions` has no folder in the archive) stays quiet.

**F5. Same key in two app folders: the loser's present bytes may never be archived. Fix before merge.** `tools/archive.py:312-327`.
Answer to the question: yes, the loser's already archived copy stays, as `<name>.<hex>.xz`. But if the loser changes while it is still the older one, that version is not archived. Reproduced: archive A1, then the newer B1, then A changes to A2 with an mtime below B's, then A is deleted: the archive holds A1 and B1, A2 is nowhere, `--check --coverage` returns 0. One app folder matches here today, so nothing is lost now; a reinstall creates the case.
- Fix: archive the loser too, under a key that carries its app folder's name (data in the manifest, not in the code). Today's keys do not change.

**F6. The handoff line gives no hint of the run's length. Fix before merge.** `.claude/skills/session-handoff/SKILL.md`, section 5.
The archive's manifest shows 1,187 files and 1.4 GB added on 22.12 alone. An agent's foreground command is cut at 2 minutes by default, and a cut run is F1. Add: run it in the background and wait for its last line. "another archive run holds the lock" means wait and repeat, or the last session is not in.

**F7. The old script is still the documented door and takes no lock. For the Lead, at the merge.** `README.md` of the archive folder tells the reader to run `tools/archive.py` there. Together with a daily `--auto` this is F1's race. The builder may not write there, so it needs a node: point the README at the forge command and retire the old `archive.py`. The other old scripts import `common.py`: it stays.

**F8. The commit names no AR-n.** It touches AR-13 (the host's folder through `band.config_base`), and the code comment says so. Not blocking.

## Standing questions

**Data loss: none found in the moved code.** Every difference from the old script in keep-old, rename, read-back and manifest writing:

| difference | reason holds? |
|---|---|
| `keep_label` hashes a damaged file in blocks, not whole | yes, same hash |
| `same_bytes` inlined into `park_file` | yes, same call |
| `lp` from memory.py: a path starting with two backslashes gets no prefix | yes for local paths |
| the walk is collected before classify; a source gone meanwhile is no error | yes, the host deletes files |
| walk errors make a run exit 1 | yes, E3 asks for it |

**The builder's three decisions:** only `--auto` writes the record -- no, F2. The line with no record -- no, F3. Walk errors exit 1 -- yes.

**The hook.** `archive_note` runs only with no `--root`, only where `.git` is a folder, and does nothing with no archive folder; so a linked worktree, a test's root, CI and a cloud session start nothing. Errors become one line. Three parallel starts returned in 0.19 s each, imports included, and the pipes closed at 0.25 s; one archiver ran (30 rows, not 90). Not verified: whether the desktop host ends hook children with the session (E6); the test covers only a plain Python parent. Live check: after the first real start, close the session and check that `last-run.json` appears.

**Size.** Non-blank lines: 583 against 477 of the old script with `common.py`. The growth is the lock, `--auto`, the record, the status line and the start. Nothing to cut is worth a round.

DUPLICATION AND CONSISTENCY: fit -- two overlaps, neither blocks. (1) `read_manifest` + `last_of` (`:90-113`) and `memory.manifest` (`tools/memory.py:115`) both read "last row of a key"; memory.py is outside the builder's owns. If the Lead widens them, the reader goes into memory.py and both use it. (2) `open_manifest` (`:473`) repeats the cut-line repair of `journal.append_bytes`; keep it: it opens the manifest before packing, so a held manifest stops the run before any file is replaced. The other helpers are reused, not copied.
CODE QUALITY: fit -- by reading: no function over 60 lines, no dead branch.
One road: fit -- no project or machine name reaches a shared mechanism; stores are rows of one table.
Factory node: n/a -- forge only, `factory/` is not touched.
VARIETY: fit_with_fixes -- an unknown store root becomes a silent "well" (F4); nothing blocks a stage.
Privacy: fit -- no user, machine or app id in the code or tests; the folder is refused inside a work tree by memory.py's one rule. `reason` in the record may hold a local path; it stays on the machine.
Ratchet raises: none in the diff.
class completeness: walked -- kills (parent, between steps by lost rows), parallel runs, held source and held archive file, shrink, rewrite, damage, two roots, no root, lost record; neighbour writer memory.py writes only its own `text/` and reads past a cut manifest line (E4 row present).

## Requirements

R1 fit; R2 fit_with_fixes (F5); R3 fit_with_fixes (F1); R4 fit_with_fixes (F2, F4); R5 fit; R6 fit_with_fixes (F2, F3); R7 fit_with_fixes (F6); R8 fit.
E1 fit; E2 fit_with_fixes (F1); E3 fit; E4 fit; E5 fit; E6 fit, the live host not verified.

## Spot-checks

- Old against new, 60 random histories, 420 runs of each (append, rewrite, shrink, delete, cut manifest line): 0 differences in archive files, manifest rows (without `ts`) and `--check --coverage` codes. A second set that also damaged archive files: 0 differences.
- Loss search in the first set: after every run each earlier archived content was still there or was the start of a present one: 0 lost. Positive control: in the set where my script itself overwrote archive files, the same search reported 47.
- Held source: named, exit data right, archived by the next run. Held archive file on an append and on a rewrite: the run reports the failure, the old file stays, the next run finishes, `--check` 0.
- Builder's witness: the archive rows of both test files, 63 passed in 8.3 s. The dry plan was not re-run.

Probes (`mutate_once.py`, clean tree before and after, control run green):
- the lock result ignored in `main` -> `test_one_run_at_a_time`: killed
- the `superset` condition dropped in `keep_label` -> `test_filter_change_and_completed_cut_line`: killed
- "newer wins" reversed in `sources_of` -> `test_store_roots`: killed

CI: the branch has no pull request, so no run was read; "ratchets are green" is the builder's word. Open the PR before the merge.

## Trail

Read whole: the spec, the diff, both `archive.py`, `common.py`, `test_archive.py`. In part: `memory.py`, `journal.py`, `band.py`, `session_start.py`, the archive's README.
Real archive: only its README, tool sources and manifest were read; the old script ran on made-up folders only. No run, `--check` or `--auto` over the real archive or home.
Scratch: `t-10866VHO-1` to `-6` in the session scratchpad. Processes stopped: only my own.
