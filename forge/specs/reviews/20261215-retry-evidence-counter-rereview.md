verdict: blocker
failure_class: capability (fix 1 below: a session read only for its git line is counted as "transcript counters from the retro file")
reviewed: fe0c9ec (w/t-10316WAS), fix diff `git diff 7817396...fe0c9ec -- forge/tools forge/tests`; K17 at 2bee680 (claude/fervent-mendel-1cp31b)

fixes:
1. forge/tools/retro.py::session_counts -- blocking, adds logic (small). `taken = git_from_file(c, text) or taken` puts a session into `from_file` when only its git line was read. The output is a false line on the real files: `sum --since 2026-12-01` prints `transcript counters from the retro file: 6 of 7 sessions` next to `refuse (store tools): no transcript for 2 of 7 sessions`. Those add up to 8 of 7. Traced: a9e39d3d (window 2026-12-01, before STORE_SINCE) gives `taken True no_tx 1 git 4`. Its store counters were NOT read from the file, but it is counted in the 6. Fix: `from_file` takes only tx_from_file's result. If the Lead wants the git road shown, give it its own line, e.g. `git-hooks counters from the retro file: k of n`. Row: test_retro_sum_reads_the_stored_git_hooks_line with `day=OLD` asserts FROM absent and the pairs present. The row as written uses a NEW-day file, whose store family makes FROM true anyway, so it cannot see this.
2. forge/calibration.md::K17 -- minor, not blocking, text, no logic. Three limits from the first verdict's Q-D are still unnamed. (a) The count spans every agent of the session (subagents/ included), not the one that retried. (b) A `/evidence` typed by a person is no tool_use and is not counted. (c) With `not counted for k of n`, the `evidence page read` number covers n-k sessions while `reject`/`retried tasks` cover n. Name it so the comparison stays inside one set of sessions (FR-70).

R1 -- per fix of the first verdict:
- Fix 1: fixed otherwise, fit. stored_tx now takes the evidence family only from its line and the store family only for windows on or after STORE_SINCE. counts_block prints the evidence line, zero included, only for windows on or after EVIDENCE_SINCE. Real-file trace on this host (no transcripts, no git-hooks journal, 7 files):
  `--since 2026-12-01`: the store sums are true. worklist 72 = 61+11, journal 8 = 6+2, words 37 = 31+1+5, compound 11 = 7+1+3, dispatch.py 1, all from the five files dated 08.12 or later. a9e39d3d and a273aa52 (windows 12-01/12-02) are absent, and `no transcript for 2 of 7` is true. `evidence page read: not counted for 7 of 7 sessions` is true: no file holds the line, and no window starts on or after 12-15. No bare `evidence page read: 0`. `refuse (git hooks): pre-push=4` is true of a9e39d3d. FALSE: `transcript counters from the retro file: 6 of 7` (fix 1 above).
  `--since 2026-12-08`: every line is true. 5 sessions, all store-taken, `5 of 5`, `not counted for 5 of 5`, `none journaled` (all five files say so).
  No "never counted" reads as zero, and no counted value is dropped: a273aa52's `refuse (git hooks): 0` is not taken, but it adds zero.
- Fix 2: fixed. The noqa count over COMMENT tokens in test_start_tools.py is 2, which equals baseline `::noqa::x2`. test_dispatch_paths.py is 1, which equals row `::noqa`.
- Fix 3: fixed, with one defect: the git road leaks into the FROM count (fix 1 above). The gate holds: the stored line is read only when `git_word(loaded)` is "none journaled", every token must be `k=n`, and the final render gets None only when the summed git total is above 0.
- Fix 4: fixed. (a) check(out) == 0, plus a control with `owns:` removed, which must be non-zero. (b) The refused-new test is deleted, and a comment names why the edge is empty. (c) The duplicate is deleted. (d) The rows read TEXT/own_page, and one test reads the real page. (e) Two empty-section rows.
- Fix 5: fixed: `map(str, causes)`, row `[None, 7]` gives `(causes: None, 7)`.
- Fix 6: partly fixed. The mechanisms.json retro `detector` names K17. On the K17 text, see R5.
- Fix 7: fixed. from_file_line and `print(*note, end=...)` are gone. stored_tx uses one regex group. counts_lines is the one slice and is used by cmd_check and stored_tx, and it returns None for END before BEGIN. The remaining `m and`, `if ... else` and `or []` are BoolOp/IfExp, which the crap counter does count (BRANCH includes IfExp).

R2 -- new defects:
- session_counts `taken`: real, blocking (fix 1).
- stored_tx: on a NO_TX block or no block, it returns an empty Counter. The store family is taken only when `start >= STORE_SINCE`, and evidence only from its line. A store line in a window before STORE_SINCE is ignored, so the session stays absent (safe; row exists). An evidence line inside a NO_TX block is ignored, so it is not counted (safe). counts_block cannot write it, because ev_counted needs a transcript. A non-integer value is not counted (safe).
- tx_from_file: `no_tx = int(not store)`. Evidence taken without store cannot happen on real data (EVIDENCE_SINCE > STORE_SINCE). Safe.
- git_from_file: duplicate keys (`pre-push=4 pre-push=2`) keep the last value, an under-count. render never writes duplicates (one Counter key each), so this is a hand edit only: not real. A host that had a journal but zero refusals prints `refuse (git hooks): 0` (a273aa52). That line is not taken, and if every session is like it, the sum says `none journaled`. That is the absent direction, not a false zero: acceptable. Note, not a fix: the summed git line has no `of n` share, and a `none journaled` session may mean "no hook ever wrote" rather than "never counted" (git_word's own ambiguity, pre-existing).
- sum_tail: `used > ev_counted` holds. A transcript host mixing windows before and after 12-15 gives a true `not counted for k of n`.
- render condition: prints the evidence line when ev_counted > 0, zero included. sum prints it only when at least one session counted. Correct.
- check outcome (END before BEGIN: exit 1 changed to exit 2 `refused`): no code reads retro check's exit code. Its only reader is the session-retro skill text. Both are non-pass, so harmless.
- Note, minor, Lead's call: EVIDENCE_SINCE is the branch's date, not the merge date. A 15.12 session whose file is written by main's retro.py before this merge lacks `evidence page read: N`, so `check` on a transcript host goes red (exit 1 differs) until `write`. That is the safe direction. STORE_SINCE is the day, while commit 3c9e33f landed at 01:55Z. A 12-08 session written by the older tool before then would read its store counters as zero. No instance among the real files: 339087cb starts 00:31Z but holds store lines.

R3 -- tests (kill by trace; probe: none):
- stored_tx rows: flipping `start >= STORE_SINCE` reds the NEW/OLD pair. Dropping `got["store"]` from the elif reds the last row. Dropping the evidence branch reds the `evidence page read: 0` row.
- tx_from_file `no_tx` forced to 0: red in test_retro_sum_old_file_stays_absent_without_the_transcript (N asserted).
- The render condition reverted: red in test_retro_new_file_stores_evidence_zero_included[0]. sum_tail `>` changed to `>=`: same test (`not counted` absent).
- The EVIDENCE_SINCE gate dropped: red in test_retro_old_file_recounts_with_no_evidence_line (line absent from text).
- The git_none gate dropped: red in ..._never_reads_the_stored_line. `all(pairs)` changed to any: red in the `pre-push=4 bad` row. The None-on-total line dropped: red in ..._reads_the_stored_git_hooks_line.
- No row sees fix 1. That is the gap.
- Changed meanings: `evidence page read: 0` for a counted zero is the ruling. The NOT_COUNTED rows still kill a dropped window check (they would print 1, not 0). The "many" row is stronger (it adds `not counted for 1 of 1` and the absence of `: 7`). Nothing is weakened.
- Minor notes, not fixes: test_retry_lines_leave_the_header_check_alone carries a control assertion inside the test (the ruling asked for it; it is the first row to cut under budget). own_page and section build the same page shape twice in test_dispatch_paths.py: section(n) could be own_page(...).

R4 -- CI:
- noqa: 2 (x2 baseline) and 1 (x1). Non-ASCII in added lines: none. The grep -P `[^\x00-\x7F]` positive control fires on `é`.
- Complexity, crap_ratchet.function_rows at fe0c9ec: cmd_sum 18, prepared 19, render 15, cmd_check 10, stored_tx 8, counts_block 8, git_from_file 7, all others 4 or less. All are within crap_limit 20. Needed coverage: cmd_sum about 82%, prepared about 86%, render about 72%. The retro branches are also hit by test_token_tools.py (missing/incomplete/no journal rows), and the rc uses `patch = subprocess`. Plausible, estimate, not verified: coverage is not installed here.
- No CI run exists for w/t-10316WAS: `gh run list --branch w/t-10316WAS` is empty, while the same command without the branch lists runs.
- Narrow run: 167 passed.

R5 -- K17: matches the code. It names `evidence page read`, the `not counted for <k> of <n> sessions` form exactly as sum_tail prints it, `missing`, and the rule that a file without the line is not counted, never zero. The limits named: an open is not a read or a rule followed, the print confounds reads, tooling rejects get no print, Bash reads are not counted. Still missing: subagent span, slash command, and the n-k vs n comparison (fix 2, minor).

one road: fit -- dates are data constants of one forge tool; no language/project branch. Factory node: n/a (forge only).
duplication and consistency: one minor note (own_page/section, R3); the counts slice duplication of the first round is resolved (counts_lines). Grepped `lines.index(BEGIN)` in retro.py: one hit, in counts_lines.
code quality: none found beyond fix 1; grepped retro.py for `* bool(`, `end="\n" *`: no hits (the same grep at a98aa7e found both).
class completeness: walked the transcript families (store, evidence) and HOST_LOCAL git; the leak between them is fix 1.
probe: none -- forge/tools/mutate_once.py is a Go-only runner (go test), no Python runner with --root.

trail:
- read: first verdict 20261215-retry-evidence-counter-review.md; the fix diff (4 files); retro.py total, git_word, tx_line, render, counts_block; crap_ratchet.py BRANCH, own, function_rows, write_rc, run_coverage; calibration.md K17; mechanisms.json retro `detector`; the 7 logs/retro files (window, refuse, evidence lines).
- `git log -1 3c9e33f`: 2026-12-08 01:55:56 +0000.
- `retro.py sum --since 2026-12-01` / `--since 2026-12-08` in the worktree: output as quoted in R1. Exit 0 for both.
- session_counts traced per real file by a read-only script: a9e39d3d `taken True no_tx 1 git 4`, a273aa52 `taken False no_tx 1`, the other five `taken True no_tx 0`.
- noqa: tokenize COMMENT with `\bnoqa\b`: test_dispatch_paths.py 1, test_start_tools.py 2. suppress.json rows `::noqa` and `::noqa::x2`.
- Readers of `retro.py check` (Grep excluding specs): only .claude/skills/session-retro/SKILL.md.
- `python -B -m pytest forge/tests/test_dispatch_paths.py forge/tests/test_start_tools.py -q -p no:cacheprovider`: `167 passed in 14.65s`. `git status --porcelain` in the worktree prints nothing.
