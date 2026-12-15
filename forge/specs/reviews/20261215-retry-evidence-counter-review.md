verdict: blocker
failure_class: spec (fix 1: the spec's stored_tx rule turns "never counted" into zero), capability (fix 2: a comment adds a noqa match)
reviewed: a98aa7e (git diff origin/main...a98aa7e, merge-base cb64775 = origin/main)

dispatch.py retry_lines/retry_rule: fit_with_fixes -- spec edges hold; non-string cause raises (fix 5)
retro.py evidence_reads/evidence_hit: fit -- window, path forms, Skill forms as specified
retro.py stored_tx/tx_from_file/cmd_sum: blocker -- a block that predates a counter reads as zero for it, the absence line disappears (fix 1)
tests: fit_with_fixes -- the noqa match reds CI (fix 2); two vacuous rows, one duplicate row, one row pinning the defect (fix 4)
calibration K17 + mechanisms rows: fit_with_fixes -- labels, commands and ids match; the row's limits are under-stated (fix 6)
duplication and consistency: one finding -- the counts-block slice is now in two places (fix 7)
code quality: two findings -- constructs that hide branches from the complexity counter (fix 7)
one road: fit -- no language, project or case branch; the page path and heading are constants of one forge page
factory node: n/a -- forge-only change, no factory/ path touched
variety: on an unknown value nothing blocks or refuses; retry_lines prints a `rule not printed` fact; stored_tx's silent zero default is fix 1
class completeness: walked the transcript-counter rows of NAMES (STORE_KEYS, evidence) and HOST_LOCAL's second row (git hooks): the git-hooks row is the same class, left (fix 3); the readers of the stored lines (session-retro skill, calibration B9, K17) were walked
probe: none -- no mutation runner with --root exists (tool: none yet); the kill analysis below is by trace

fixes:
1. forge/tools/retro.py::stored_tx / tx_from_file -- blocker, adds logic. A TX counter is printed only when non-zero, so a block written before a counter existed cannot tell "zero" from "not counted". stored_tx returns Counter() for such a block, tx_from_file clears no_tx, and sum drops the absence line. Real data on this host: all 7 files in logs/retro have no NO_TX line and none has `evidence page read` (all written before 15.12; a9e39d3d and a273aa52 before the store counters, commit 3c9e33f of 08.12). `retro.py sum --since 2026-11-01` at HEAD prints `transcript counters from the retro file: 7 of 7 sessions` and no absence line, where base printed `refuse (store tools): no transcript on this host`. Effect: on the first K17 reading, `retried tasks: 36` with no `evidence page read` line is a false finding. Fix: one data row of first dates, e.g. TX_SINCE = {key: first date written}. A stored key is taken only when the file's recorded window starts on or after that key's date; otherwise the session stays in no_tx. Coarser variant: one date for the whole TX_KEYS set, 2026-12-15. The row of test_retro_stored_tx_rows that expects {} for a block with no TX lines changes with it.
2. forge/tests/test_start_tools.py::test_retro_stored_tx_rows -- blocker (CI `suppress` red), no logic. The comment `# a function-level import: the module-level ones carry the E402 noqa, no new one` matches suppress_ratchet's `\bnoqa\b` over COMMENT tokens. The count goes from 2 (base) to 3. Baseline row `forge/tests/test_start_tools.py::noqa::x2` becomes the unbaselined id `::noqa::x3`. Reword the comment without the word.
3. forge/tools/retro.py::cmd_sum, git-hooks row -- major, adds logic or a node. The same class: logs/journal/git-hooks.jsonl is host-local (logs/journal/.gitignore). On this host sum prints `refuse (git hooks): none journaled` while a9e39d3d stores `refuse (git hooks): pre-push=4`. Either extend the stored road to this row (subkey form `k=n`) in this round, or open a node with an executor (Lead's call).
4. Tests, all minor, no logic. (a) forge/tests/test_dispatch_paths.py::test_retry_lines_leave_the_header_check_alone is vacuous: `retr:` is as key-shaped as `retry:`. Compare check(out) with check(out minus the retry block) instead; parse() closes a path block on any key line, and `duties` is the last header field. (b) test_retry_refused_new_shows_no_id cannot see a leak through the retry line: it asserts `task: t-2` absent, but a retry text naming `t-2` would not contain that substring. The edge is structurally empty anyway: an issued id (no --task) has no rejects, so no retry line is printed. Say so, or assert `t-2` absent from the retry lines. (c) test_retry_page_absent_keeps_exit_code duplicates the table row `(["spec"], None, ...)` of test_retry_lines_on_reprepare (code == 0 and `rule not printed` are already asserted there) and builds two worlds: cut it. (d) The rows using REAL pin the live skill wording (`Two failures in a row`, `Name a spike only`). A page edit reds a dispatch test, and with REAL = "" the rows silently change meaning. Use section(n) except for one row. (e) The empty-section branch (heading present, body blank) of retry_rule has no row.
5. forge/tools/dispatch.py::retry_lines -- minor, small logic. `", ".join(causes)` raises TypeError on a non-string `cause` (a hand-edited journal line `"cause": null`). The exception happens inside prepared's buffered block: the id stays hidden, but `new` exits with a traceback. journal.py's own reader formats with `%s` (journal.py `rejects` print). Use `", ".join(map(str, causes))`.
6. forge/calibration.md::K17 -- minor, text. Name the limits (see Q-D): a missing `evidence page read` line means zero or not counted, and the count is page opens, not reads of the section or the rule followed. The retry print itself says `read the rule below, from <EVIDENCE>` / `[cut: ... read <EVIDENCE>]`, so reads after a delivery are not evidence that other sections reach their moments. The print reaches the Lead's prepare output; whether the builder gets it depends on the Lead passing the printed text (estimate, not verified). A `/evidence` typed by a person is not a tool_use. Also forge/mechanisms.json retro row: `detector` still names only B9; add K17 for the evidence counter.
7. Code quality, minor, no logic. (a) forge/tools/retro.py::from_file_line `[...] * bool(n)` and cmd_sum `print(*note, end="\n" * len(note))` are branches written so the complexity counter does not see them; a plain `if n:` reads honestly (cmd_sum is at 17 of 20; an `if` makes 18). (b) stored_tx's `for line in block if key in TX_KEYS else ()` plus fullmatch then rsplit: iterate TX lines with one regex group. (c) The counts-block slice `lines[lines.index(BEGIN) + 1:lines.index(END)]` is now in stored_tx and cmd_check (retro.py): one helper. stored_tx also reads END-before-BEGIN as an empty block, so Counter() is a false zero again.

Q-A (spec edges, traced):
- tooling + spec: scan rej tuples are (file, n, cause, role) (journal.py scan). The filter `r[2] != "tooling"` keeps spec: `retry: 1 earlier reject(s) of this task (causes: spec)`. A missing cause gives "?", which counts. Table row 5 holds it.
- page without heading: RETRY_HEAD is not in the rstripped rows, so one line `rule not printed: no section "..."`, exit 0 (row 7). Unreadable page: read_text's reason (row 6, `absent`).
- refused `new` on a rejected task: retry_lines runs inside redirect_stdout(buf). On code or clash, the header is rebuilt with `(not issued: refused)` and the rest of the buffer is printed after it. The retry text holds no id, and the exit code is check's. With --task the id is the caller's, not issued.
- Read outside the window: the stamp is truncated to the second plus Z and compared `win[0] <= stamp <= win[1]` (same as store_refusals). 10:00:30 is outside 10:00:19 and not counted (NOT_COUNTED row). No window ("", ""): nothing counted.
- stored block with NO_TX: stored_tx gives None, the session stays in no_tx, and the absence line is printed (test_retro_sum_keeps_absence...).
- mixed two-session sum: s1 is read from its file, s2's block has NO_TX. Output: `no transcript for 1 of 2 sessions` and `...from the retro file: 1 of 2` (test_retro_sum_mixes...).
- Spec-silent: scan's rej is never reset on accept. A task accepted and reopened still prints `retry:`, although the page says a pass breaks the streak. The line is also printed from the first reject, before a second failure exists. Both are the spec's literal choice; noted for the Lead, no fix asked.

Q-B (error direction):
- retry_lines exit code: no path changes it; read_text returns reasons and never raises. Raise: only on a non-string cause (fix 5, hand edit only, minor). No id leak (see Q-A).
- stored_tx, transcript on this host: c["no_tx"] is 0, so stored_tx is not called and the recount wins (tested). Not real.
- double count: c from a no-transcript recount holds 0 for the TX keys and update adds the stored values once. Not real.
- file rewritten by `write` on a no-transcript host: `refreshed` replaces the block with a NO_TX one, so the stored counters are lost for good and the session is absent, not zero. The direction is safe; the data loss is pre-existing, and the docstring names it ("whose file was written with no transcript, stays absent").
- retro file from before the counters: REAL and severe (fix 1). Shown on this host's 7 real files.
- `[cut: ...]` block: render cuts detail lines only, never counter lines, and the cut line does not fullmatch `<label>: <digits>`. Not real.

Q-C (tests would fail if broken):
- Kill by trace: the tooling filter dropped (rows 4 and 5 red); RETRY_MAX changed or the cut dropped (rows 8 and 9); the window check dropped in evidence_reads (the 10:00:30 NOT_COUNTED row gives 1); the HOST_LOCAL label dropped (test_retro_evidence_line_is_not_judged... goes red: check differs); the recount-wins branch flipped (the 2-vs-7 assert); the int-only rule (`many` row); the NO_TX early return dropped (test_retro_sum_keeps_absence...).
- Vacuous: test_retry_lines_leave_the_header_check_alone and, for the retry edge, test_retry_refused_new_shows_no_id (fix 4). Duplicate: test_retry_page_absent_keeps_exit_code. test_retro_stored_tx_rows row 3 asserts the false zero as correct.
- The changed assertion in test_retro_check_on_a_host_without_the_transcript_is_not_red is the spec's consequence. That file is written by the fixture env with a transcript, so sum now reads its stored lines. The absence-line behaviour is still checked in test_start_tools.py::test_retro_sum_keeps_absence_for_a_file_written_without_the_transcript. Not weakened.

Q-D (what K17 cannot show; the row is partly honest):
It names Bash reads, the retro-file road and absent sessions. It does not name:
- a session written before 15.12 reads as zero on a host without its transcript (fix 1);
- zero prints no line;
- an open is not a read of the repeated-failure section, nor the rule followed;
- the delivery itself asks for a Read, so reads and delivery are confounded: zero reads is the only direction the row can conclude from;
- `reject` includes tooling rejects, which get no delivery;
- the count spans all agents (subagents/ included), not the one that retried;
- a slash-command load is not counted.

Q-E (class and seams):
- The git-hooks counter is the same class, left in retro.py (fix 3).
- session-retro SKILL.md mentions only `retro.py sum`/`missing` and does not restate the absence rule: no stale text. session-handoff has no hit for `no transcript|absent, not zero|store tools|retro.py sum` (positive control: the same grep finds calibration.md B9 and K17).
- mechanisms.json: ids t-10313WAS and K17, and the dispatch row's phrase "a fact and never a refusal", match the code. The K17 labels `evidence page read`, `reject`, `retried tasks` exist in NAMES. Its command `retro.py sum --since` matches main(). The retro row `detector` does not name K17 (fix 6). The `cost` nonblank counts (311, 417) were already stale at base (432 and 621 now): pre-existing, not this diff's.
- Seams: prepared's context print was changed from a join to a per-line print: the same bytes for a non-empty ctx, and nothing for an empty one, as before.

Q-F (CI):
- suppress: red (fix 2).
- crap: prepared c=19 (base 19), cmd_sum 17 (base 17), stored_tx 8, retry_rule 7, evidence_hit 7, all at or under 20. prepared at 19 needs about 86% coverage; its rows are unchanged and tests pass. Estimate, not verified: the CI coverage run is the judge.
- Non-ASCII in added lines: none (grep -P '[^\x00-\x7F]' over the added lines is empty). New `# noqa:` directives: none.
- Size: the budgets.json rows touched (forge_code) have ceiling null. CI runs 49561425339 and 49562613880 are queued; not read.

trail:
- read: git diff origin/main...a98aa7e (6 files); retro.py lines 160-577; dispatch.py parse, check, prepared, new; journal.py scan; .claude/skills/evidence/SKILL.md; suppress_ratchet.py lines 10-54; crap_ratchet.py own, function_rows; forge/budgets.json; forge/ci-jobs.json; forge/baselines/suppress.json (test_start_tools row).
- Skill input shape: grep of the transcripts on this host. The Skill schema says `skill`, with `plugin:skill` and `dir:skill` forms; no real Skill tool_use exists here. Positive control: the same grep shape finds Read tool_use rows.
- `python -B forge/tools/retro.py sum --since 2026-11-01` (HEAD) tail: `refuse (store tools, compound): 11` / `transcript counters from the retro file: 7 of 7 sessions (no transcript on this host; a file is not recounted here)`. The same with base tools (git archive origin/main into scratchpad t-10315WAS-1/base): `refuse (store tools): no transcript on this host`.
- logs/retro: 7 files; `grep -L "no transcript"` gives 7; `grep -l "evidence page read"` gives 0. Real blocks read: a9e39d3d, a273aa52, b7dfdfe3.
- noqa count over COMMENT tokens (suppress_ratchet's pattern): test_start_tools.py base 2, head 3; the other three files unchanged.
- complexity via crap_ratchet.function_rows: as in Q-F.
- `python -B -m pytest forge/tests/test_dispatch_paths.py forge/tests/test_start_tools.py -q -p no:cacheprovider`: `146 passed in 8.71s`.
