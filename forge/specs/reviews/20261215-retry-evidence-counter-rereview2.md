verdict: blocker
failure_class: spec (the item B ruling sets n = the shorter detail length with no condition on a cut; the builder applied it as written)
reviewed: 817421c (w/t-10316WAS), fix diff `git diff fe0c9ec...817421c -- forge/tools/retro.py forge/tests/test_start_tools.py`; K17 at b82b882 (claude/fervent-mendel-1cp31b)

fixes:
1. forge/tools/retro.py::judged_here / detail_cut -- blocking, adds logic (small). On a host with no transcript, every file drops the store family (all 7 real files print the note), so alignment runs on every check there. It trims both sides to the shorter detail count and removes both markers, whether or not any cut moved. Three hand edits of the real file logs/retro/339087cb-547c-5ccd-9b78-35a53332a327.md (scratch copies) all give `check ok`, exit 0: (a) the last shown line `  task t-9784JGZ: 2` deleted; (b) the marker changed to `  [cut: 3 of 99 detail lines]`; (c) both. Pure-function cases, also ok: no cut on either side with the file missing its last detail line; no cut with a hand-added `  task t-9: 5`; a git-only drop with an edited marker. Control: with no host-local drop, a missing last line is red. The note then says "past the cut" when there is no cut.
   Proposal (the decision is the Lead's): align only when the store row dropped AND at least one side holds a marker. The git row is one line on each side (`pre-push=4` / `0` / `none journaled`), so it never moves the cut. When the recount's non-detail part is the shorter (the usual case: NO_TX is 1 line, the store lines 1-6), re-cut the recount to the file's room: `BLOCK_MAX - non-detail lines of the file`, total D taken from the recount's marker. Then compare the whole thing, marker included. Only when the recount cuts earlier (a file with no store or evidence line) do the file's lines past the recount's cut stay unjudged; that is the one real unknown. Rows: the three edits above go red; the existing aligns row stays green.
2. forge/tools/retro.py::detail_cut -- fix before merge, no logic. The marker prefix `"  [cut: "` is a literal three times in detail_cut and once more inside render's format. Make it one constant shared with render, so the writer and the reader of the marker cannot drift.

S1 -- fix 1 of the re-review: fixed.
- `sum --since 2026-12-01` (exit 0): `refuse (store tools): no transcript for 2 of 7 sessions`, `evidence page read: not counted for 7 of 7 sessions`, `from the retro file: store tools 5, evidence 0, git hooks 1 of 7 sessions (...)`. Store: 5 + 2 = 7. a9e39d3d and a273aa52 (windows 12-01/12-02, before STORE_SINCE) are absent and not taken. Evidence: 0 + 7 = 7, and no file holds the line (grep of `evidence page read` over the 7 files: only REASONS prose, no block line). Git: 1 taken, which is a9e39d3d `pre-push=4`, and the summed `refuse (git hooks): pre-push=4` agrees. No session is in both taken and absent of any family. The old 8-of-7 sum is gone.
- `--since 2026-12-08`: store 5 taken + 0 absent (no absence line) = 5; evidence `not counted for 5 of 5`, taken 0; git 0, `none journaled` (all five files say so). Every tail line is true.
- Note, not a fix (pre-existing, named in the re-review R2): git has no absence share line, so its invariant is only readable as "taken k of n". b7dfdfe3 is taken for store with all zeros. Its block has no NO_TX line, its window starts 12-14 (after STORE_SINCE), and it holds no store line: this is the ruled reading (zeros not printed).

S2 -- item B: right in its aim (the live red on 339087cb is now `check ok` with both notes), wrong in reach (fix 1).
- Differences only past the shorter cut: the file never held those lines, so nothing is lost there. But the marker's `of D` total is thrown away, and that total is the only carrier of the full detail count. It is a loss, small: `retried tasks` and `reject` are still judged.
- A hand-edited marker after a host-local drop: passes. Real loss, blocking with the rest (fix 1). The row test_retro_check_keeps_a_hand_edited_cut_marker_red runs only on a transcript host, so it cannot see this.
- Bad-line names as detail lines: they come first (render: `bad` before tasks), so they sit inside the common part and a difference there stays red (pure-function case: red). No loss.
- Order: render sorts the tasks, and the bad lines keep journal order; both sides use one renderer, so no loss.
- The git row: it never moves the cut, but it switches alignment on all the same. On a transcript host with no git-hooks journal, this hides the marker and trailing-line edits (fix 1).
- When the recount cuts earlier (the file has no store or evidence line, e.g. a b7dfdfe3-shaped file with a cut), a wrong last line in the file passes. That is unavoidable, since the host cannot recount it, and it is the only case the note truly describes.
- detail_cut/trim do what the ruling says: n = min of the non-marker detail counts, the first n of each kept in place, the markers removed, the non-detail lines untouched. The builder's deviation (markers removed when the detail parts are identical) falls out of the same ruling and is part of fix 1.

S3 -- tests.
- frm rows: the old git-only row asserts `frm(0, 0, 1, 1)` exactly. It reds if git leaks into store (the old defect) or if git_from_file's result is dropped. The no-family row reds if `any(filed.values())` becomes unconditional. reads_the_stored_git_hooks_line is now stronger (`frm(1,1,1,1)`).
- aligns row: reds without detail_cut (the marker differs), with max for min, or with markers kept. Its `t-1: 3` edit keeps a common-part difference red.
- hand-edited-marker row: reds if the `if notes:` gate is dropped.
- No earlier assertion is weakened. The `.replace(...)` strings follow the new tail text, and the old `FROM + ": 1 of 1"` checks become exact per-family triples.
- Gap: no row has a host-local drop with no cut, or with an edited marker (fix 1 rows).
- probe: none -- no Python mutation runner with `--root` (mutate_once.py runs go test only, re-review trail). The kills above are by trace.

S4 -- CI.
- noqa COMMENT tokens: retro.py 1 (baseline row `forge/tools/retro.py::noqa`), test_start_tools.py 2 (`::noqa::x2`); equal. The new `part = lambda` carries no noqa, and no E731 linter runs: ci-jobs.json has 0 hits for flake8|ruff|E731|pycodestyle (positive control: `pytest` 1 hit), and clone_ratchet.py:258 is an un-noqa'd lambda already.
- Complexity by crap_ratchet.function_rows: cmd_sum 17 (was 18), judged_here 10, detail_cut 3, detail_cut.trim 5, sum_tail 4, tx_from_file 3, session_counts 2, the new tests 1-6. All are under crap_limit 20. judged_here needs about 54% coverage (estimate, not verified: coverage is not installed).
- Non-ASCII in added lines: 0 (positive control `é`: 1). No CRLF in the diff; both files LF ASCII, as before.
- Narrow run: 58 passed in 12.58s.

S5 -- K17 matches the code. It names `evidence page read`, `not counted for <k> of <n> sessions` (sum_tail's form) and `missing` (missing_line, seen in both runs). The three limits are there: subagents included; a `/evidence` typed by a person is never counted; with sessions not counted it covers fewer sessions than `reject`/`retried tasks`. The row says `sum` takes the count from the retro file, but it does not quote the new `from the retro file:` line. That is acceptable, because the row reads `not counted` for the share.

one road: fit -- a forge tool's own data rows (HOST_LOCAL, dates); no language or project branch.
duplication and consistency: fix 2. Grepped `\[cut: ` in retro.py: render and detail_cut, plus cmd_missing's separate `[cut: %d of %d]` (another block, no leading spaces).
code quality: fix 1's lying note ("past the cut" with no cut); nothing else. detail_cut is 18 lines, nesting 3.
class completeness: walked the three sum families (store, evidence, git) for taken/absent; for check, both HOST_LOCAL rows, both cut directions, markers, bad-line and task details. The defect's surface is the detail section of a cut block under a host-local drop; its neighbours (no cut, git-only, recount earlier) are covered in fix 1.

trail:
- read: the re-review verdict; the fix diff; retro.py render, HOST_LOCAL, detail_cut, judged_here, cmd_check, main (`--root` default ROOT); crap_ratchet own/function_rows; budgets.json crap_limit 20; suppress.json retro rows; calibration.md K17 at b82b882; the counts blocks of the 7 logs/retro files.
- worktree `git status --porcelain`: empty before and after (0 lines).
- `retro.py sum --since 2026-12-01` / `2026-12-08`: output as quoted in S1, exit 0.
- `retro.py check` on each of the 7 files: all `check ok`, exit 0. 339087cb prints both notes; a273aa52 and a9e39d3d print the store and git notes.
- Scratch copies in /tmp/claude-0/s/474157687736/scratchpad/t-10318WAS-1 (del.md, mark.md, both.md) of 339087cb: `check ok`, exit 0 each (fix 1).
- A pure-function script on judged_here: the control (no drop, missing line) is red. Store drop with no cut, missing or extra line: ok. Git drop with an edited marker: ok. Bad-name difference in the common part: red. Recount cut earlier with the file's last line wrong: ok.
- `python -B -m pytest forge/tests/test_start_tools.py -q -p no:cacheprovider`: `58 passed in 12.58s`.
