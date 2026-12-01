# Critic t-9117: W-211, card B17 (f), hung tool calls named during the session (w/t-9117 at 5f66227)

By: critic t-9117, 01.12.2026. Spec: forge/specs/20261201-w211-hung-process-draft.md section 3 (N0, N1, K1-K11, edges, INVARIANTS) with the N0 amendment forge/specs/20261201-w211-n0-amendment.md; forks L-46 (Q1-Q6, read); builder dispatch s-w211.json; builder report report-9117.txt (checked, not trusted).

verdict: blocker -- failure_class: capability -- 4 blocking findings (F1-F4), 2 non-blocking (F5, F6). The Bash wrapper form does not match a single real Bash call of this machine (live probe), so the W-211 case itself (a `cat` hung by the Bash tool) is never named.

## Verdict lines

- (a) placement, period, claim: fit -- main only, claim before the one save, caps-missing return saves the claim, clock-back re-arms; K8 row and mutant M3 (stale mark write) killed.
- (b) this session's calls: blocker -- `BASH_FORM` and `inner` have no DOTALL; every Bash call here carries a newline after the `export FORGE_SESSION=...` line the forge's own session_start.py writes into CLAUDE_ENV_FILE (B2), so the wrapper never matches (F1). The cmd.exe form and the ownership rule are right.
- (c) dead sessions' calls: fit_with_fixes -- the rule and the once-per-session-process mark are right (K3, K11); it reads the same `wrapper`, so orphan Bash calls are missed until F1 lands.
- (d) the three lines: fit_with_fixes -- shapes and the `?` line are right; the 64 cut of a MATCHED inner is guarded by no row (M4 survived, F3).
- amends (one listing in _io.py, aliases, reset names, said_edit, limits): fit -- session_start.old_text prints byte for byte the same on one fixture (sha256 3fa6b4d5... on both trees, also the unreadable case).
- K1 fit (row `test_hung_the_case_and_its_edge`, AT 3600 unlisted, 3601 listed). K2 fit (same row, shape `-`). K3 fit (`test_hung_ownership_and_orphans`; M1 killed). K4 fit (`test_hung_shape_hint`, `test_hung_hook_wrapper_never_and_powershell_form`) -- but its fixture form is not the live form (F1). K5 fit (M2 killed). K6 fit. K7 fit (`"codex"` once, token_count main call measured). K8 fit (M3 killed). K9 fit. K10 fit (8 keys, an old file without the two keys -> defaults + note; an unknown key and a wrong type go through the built `limits()` rule). K11 fit -- its "next due check prints the orphans again" is covered by composition (K3's `said: []` call), no own row; accepted as the same behaviour.
- deviation 1, Codex `nt` session pattern `codex.exe` (estimate): fit -- read only when `forge_host` is `codex`, only on the hook's own ancestor chain; a mismatch (e.g. a bare `codex.exe` without a backslash path) yields `? (no session process among the hook's ancestors)`, never a wrong session and never silence; N4 checks it.
- deviation 2, orphan mark `hung_orphans:<pid>@<int created>`: fit -- the same row gives the same int at every check; `clear_marks` drops it by the `name:` prefix (K11).
- deviation 3, a cmd.exe wrapper prints as its clipped head: fit -- the amendment's rule says INNER is the head; its own example (bare `cmd.exe`) contradicts the rule (F6, the Lead's text).
- red rows (`test_budget_warn_once_at_and_beyond[None-3599-...]`, `test_budget_wall_cut_and_unreadable_transcript[3599-None]`): blocker -- a defect of the tests, in owns, fixed in this round (F2); not caused by this diff (both rows unchanged by it).
- TESTS (Q5): fit_with_fixes -- 4 own mutants, 3 killed, 1 survived (F3); volume 166 test lines against 264 code lines (builder numstat, consistent with the diff stat); no duplicate row found; one world builder (`hung`), no subprocess per check in the new rows.
- DUPLICATION AND CONSISTENCY: fit -- the three old copies (listing, parsers, head, ancestors) are one copy in _io.py; `old_text` uses `valid_parent`; `clear_marks` goes through `said_edit`; grep `def process_list|def ancestors|def head\(|def clip|def valid_parent` over forge/ gives _io.py plus the session_start.py wrappers only. One inconsistency inside the new table: `CMD_FORM` allows an unquoted path (`^"?`), `BASH_FORM` does not (`^"`), folded into F1.
- CODE QUALITY: blocker -- `budget.py::hung_lines` complexity 18 and `budget.py::evaluate` raised 17 -> 21 (F4).
- ONE ROAD: fit -- the host difference is the `HOSTS` table keyed by `forge_host`; `"codex"` stands once; no posix row is named as `?` at every due check (N5), not an exclusion.
- VARIETY: fit -- every unknown (no host row, no os row, non-str host, failed, slow or garbage listing, no session, own error) is one `hung check: ? (...)` line at every due check; nothing blocks, exit code never changes (code read and K5).
- ARCHITECTURE: fit_with_fixes -- AR-27/AR-28 (unknown line) and AR-14 (one writer of the sidecar: `hung_at` by evaluate's save, the mark by `said_edit`; grep shows `hung_at`/`hung_orphans` written only in budget.py, session_start.py passes the name to `clear_marks`). The commit names AR-27 only (F5).
- class completeness: the wrapper regex surface walked: newline before `eval` (fails), newline inside the user command (`inner` fails -> head), unquoted bash path (fails, estimate), CR (Python `.` matches it), quoted path with spaces (matches); the orphan rule shares the pattern (same fix); the Codex row shares `NT_ROW` (same fix); the time-edge test class walked over every row of the two red tests and every new hung row (F2).
- similar: the builder's line is true (one copy now); friction: `n/a` -- true, no role-facing tool.

## Findings

F1 (blocking). Input -> wrong output: the live Bash call `"C:\Program Files\Git\bin\bash.exe" -c "source <snapshot> 2>/dev/null || true && export TEMP=... && export FORGE_SESSION=<id>` NEWLINE `export ... && eval '<cmd>' < /dev/null && pwd -P >| <cwd>"` -> `BASH_FORM` no match -> no `hung?` line. Measured: 0 of the 6 live Bash wrappers of session 48220 match; with `re.S` all 6 match and their nested `bash.exe` rows keep a valid parent (no false orphans: 14 matches, 0 with parent None). A newline inside a multi-line command also fails `inner` (-> head, the useless `bash.exe -c "source /c/Users/...`). SURFACE: the command-line text of the `nt` row's regexes. The test fixture `BASH` is hand-written on one line, so every hung row is green. Smallest fix: prefix `(?s)` to `BASH_FORM` and to `NT_ROW["inner"]` (or `re.S` at both `re.search` sites in `hung_lines`/`inner_of`); make `BASH_FORM` start `^"?[^"]*bash\.exe"? -c` like `CMD_FORM`; change the fixture `BASH` to the live shape (a newline after an `export FORGE_SESSION=x` line before `eval`) so every K row guards it, and add one shape row with inner `echo a` NEWLINE `echo b` -> the inner, not the head. N0 owes its forms as captured lines, not redacted prose; the K-live run (N2) would have caught it.

F2 (blocking, test defect of the class "verdict depends on wall time across a process spawn"). `call()` writes `t0 = time.time() - age` in the test process, then spawns budget.py once or twice; the hook's elapsed is `age` + the spawn times. At 3599 the second spawn crosses 3600 -> cut (exit 2) -> both rows red here (reproduced 1 of 1: `2 failed, 121 passed`). Latent siblings in the same parametrisation: `(None, 2879, "")` warns once a single spawn passes 1 s; `(None, 2880, "role:builder wall 2880 of 2880 s")` prints `wall 2881` then. Smallest fix keeping AT and BEYOND exact: the wall rows of these two tests run `budget.evaluate(payload, root)` in-process with `monkeypatch.setattr(budget.time, "time", lambda: T)` and the sidecar `t0 = T - age`, both calls at the same T (the pattern `hung()` already uses); the spawn road stays covered by the token rows and the cut rows at 3600/3601, which only grow with load. Run them with cwd in tmp_path and GIT_* cleared (L-53). The hung rows added by this node do NOT carry the defect: all 11 run in-process with `time.time` frozen at `NOW` and `process_list` patched; `test_process_list_takes_its_timeout` patches `subprocess.run`.

F3 (blocking, Q5). Mutant M4 `HIO.clip(inner)` -> `HIO.clip(inner, 10 ** 6)` in `call_text` survived: the only long-command row (70000 chars) goes the head road (the cut breaks `inner`), so no row has a matched inner over 64 characters. A hostile or secret-bearing command of 65..65535 chars would print whole. Smallest fix: one more case in `test_hung_caps_kids_and_long_command`: a wrapper with inner `"y" * 200` -> `"y" * 64` in the `hung?` line and `"y" * 65` not; the same call with the wrapper's parent gone guards the orphan line's clip.

F4 (blocking, code quality). `forge/hooks/budget.py::hung_lines` complexity 18 (limit 15 in the builder's dispatch) and `forge/hooks/budget.py::evaluate` 21 (main 17; `forge/budgets.json` `crap_limit` 20, so the CI crap job is expected red -- estimate, not verified: the branch has no CI run). Counted by `crap_ratchet.function_rows`. Smallest fix: split `hung_lines` into an own-calls line and an orphan part; move evaluate's claim, caps-missing save and the two `hung_check` tails into one helper, so evaluate returns to 17 or less.

F5 (non-blocking, fix in the round). The commit names AR-27; the diff also touches AR-28 (unknown never reads as zero) and AR-14 (writers of the budget sidecar). The fix round's commit names all three.

F6 (non-blocking, spec, the Lead's). The amendment's example `281@<time> <age> - cmd.exe > 282 powershell.exe` contradicts its rule "INNER is the head"; live, the head spends all 64 characters on `cmd.exe /d /s /c ""C:\Windows\System32\chcp.com" 65001 >nul & "C`. Proposal for the Lead: correct the example, or print bare `cmd.exe` for the cmd form (one `inner` alternative); the decision is the Lead's.

## Seam and class notes

Readers kept: `session_start.process_list(now_s)` keeps the start budget; `ancestors` returns a list, read only by membership; `clear_marks` signature unchanged; `fresh()` gains `hung_at` (test_token_tools reads `fresh()` on workers, which never claim). CRLF kept in all five files (every line ends CRLF, as on main).

Live facts for the Lead (not acts): at 11:4x UTC session process 48220 had pid 18976 (a PowerShell call, cmd.exe wrapper, 38-44 min old across my listings) and pid 8760 (a Bash call `find ... | head -3`, 30-35 min old) as direct children; 8760 is the W-211 shape the branch misses.

## Spot-checks

- Builder: "2 failed ... fail on main too": the two rows are unchanged by the diff; mechanism traced (F2) and reproduced on the branch; main not re-run.
- Builder: L 655 ms, P 420: consistency only; my due-call delta is about 850-900 ms over main (one listing in a hook process); scaling the table's worst by 900/655 gives 54 and 88 ms at P 420, still <= 100.
- Builder: the cmd.exe form is a direct child of the session: confirmed live (18976, parent 48220).
- Negative "only budget.py writes hung_at/hung_orphans": grep over forge --include=*.py (tests excluded) -> budget.py, session_start.py (the reset name only); positive control: the same grep finds `hung_at` in budget.py.

## Probe

Control: `python -B -m pytest forge/tests/test_hooks.py -q -p no:cacheprovider -k "hung or process_list_takes or limits_defaults"` in the byte copy scratchpad/t-9117-2 -> `18 passed, 275 deselected`. Runner: my own scratch runner t-9117-2-probe/mut.py (`--root` the copy, byte-copy restore, sha256 compare; forge 2 has no runner yet). Four mutants, as the dispatch's DoD asks (above the role's cap of 3):
- M1 ownership: `own = [r for r in old if HIO.valid_parent(by, r)]` -> killed by `test_hung_ownership_and_orphans`.
- M2 unknown line: `if rows is None: return []` -> killed by `test_hung_unknown_is_a_line_at_every_due_check`.
- M3 period claim, lost update: the mark written by `save(sp, {**st, "said": st["said"] + [mark]})` -> killed by `test_hung_period_claim_and_no_lost_update`.
- M4 clip: `HIO.clip(inner)` -> `HIO.clip(inner, 10 ** 6)` -> survived (F3).
sha256 of budget.py before/after each run: 1efd5f979a09bb82 = 1efd5f979a09bb82. The worktree was never touched (`git status --porcelain` empty).

Live probe (read only; temp state root, real process table, `hung_after_s` 60 by a patched `limits` in the copy, payload session_id of this session, nothing stopped): `python -B t-9117-2-probe/live.py <copy> 60` ->
```
listing: 397 rows, 0 unreadable, ''
session: (48220, 'claude.exe --output-format str')
claude.exe processes: 20
wrapper-matching processes: 1 with valid parent None: []
evaluate ms: 1821 exit: 0 stderr: ''
CTX: hung?: 1 tool calls of session 48220 older than 60 s: 18976@12:06:09 38m - cmd.exe /d /s /c ""C:\Windows\System32\chcp.com" 65001 >nul & "C > 28820 conhost.exe 0x4, 41532 powershell.exe -NoProfile -NonInteractive -ExecutionPolicy Bypas -- check pid, start and command, then stop by pid or leave it (the Lead)
sidecar said: ['unmeasured', 'hung_orphans:48220@1796072817'] hung_at moved: True
```
The hook's own chain (python, three bash.exe, 48220) is never named; no other session's call is named; the six Bash children of 48220 (ages 39 s to 1799 s) are not named because of F1.

Cost (budget.py as a process, branch copy vs main copy, same payload, alternating, `t-9117-2-probe/cost.py`): not due x20: branch median 205 ms, main 200 ms (min 159/161, max 297/275) -- within noise, a few ms at most (one limits.json read and one comparison); due call: branch 1054 and 966 ms, main 150 and 174 ms.

## Trail

Read: the dispatch d-9117c; spec section 3 and the amendment whole; L-46; s-w211.json; report-9117.txt; `git diff main...w/t-9117` for forge/hooks and forge/tests/test_hooks.py whole; budget.py `evaluate`, `body`, `shell_door`; _io.py `limits`; test_hooks.py `fx`, `call` and the two red tests; .claude/settings.json; forge/tools/crap_ratchet.py header.
Ran: the DoD command in the worktree -> `2 failed, 121 passed, 174 deselected in 177.27s`, red rows as named above; `start_same.py` on both trees (byte-identical start lines); `form.py` (live form: wrapper False, with re.S True; multi-line inner False, with re.S True); the live listing with re.S (14 matches, 0 orphans); `crap_ratchet.function_rows` on branch and main budget.py; the control and four mutants; `python -B forge/tools/refs.py check` after the commit.
