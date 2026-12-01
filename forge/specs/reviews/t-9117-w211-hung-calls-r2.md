# Critic t-9117 round 2: W-211, card B17 (f), fix round of F1-F6 (w/t-9117 at 35c802f)

By: critic t-9117, 01.12.2026. Input: `git diff 285bcc4 35c802f -- forge/hooks/budget.py forge/tests/test_hooks.py`; the verdict being closed forge/specs/reviews/t-9117-w211-hung-calls.md (F1-F6); the Lead's amendment forge/specs/20261201-w211-n0-amendment.md (amendment 1, F6 bullet); the builder's mechanical layer as quoted in the dispatch.

verdict: fit_with_fixes -- 0 blocking findings; F1-F6 fixed; one new non-blocking finding F7 (a test row for the unquoted Bash path the fix added), to be fixed in the round (W-227).

## Verdict lines

- F1 (wrapper and inner without DOTALL): fixed -- `(?s)` on `NT_ROW["wrapper"]` and `["inner"]`, `BASH_FORM` takes `^"?...bash\.exe"?`, fixture `BASH` carries a newline after `export FORGE_SESSION=x`, row `echo a`NEWLINE`echo b` -> inner. Live, read only (`python -B scratchpad/t-9117-4/live.py <tree>`, the hook's own `HIO.process_list`): fix head **bash 3 of 3 live wrappers matched, cmd 1 of 1**; the reviewed head dbb27e6 on the same table: bash 0 of 3, cmd 1 of 1. All three Bash wrappers hold a newline. No unmatched line to quote. The 5 nested `bash.exe` rows that also match the wrapper keep a valid parent (no false orphans). The branch's `evaluate` on a temp state root at `hung_after_s` 3600 names `18976` (cmd form, 1h14m, `- cmd.exe > ... powershell.exe`) and `8760` (Bash, 1h06m) in one `hung?:` line, the hook's own chain never.
- F2 (wall rows read a real clock across a spawn): fixed -- `call_wall` runs `budget.evaluate` in-process with `budget.time.time` (the `time` module itself, so `_io` too) frozen at 1e9 and `t0 = 1e9 - age`; every `time.time()` read of budget.py (459, 610, 619, 642, 643 on the fix head) sees T. Ran `-k "warn_once_at_and_beyond or wall_cut_and_unreadable"` 5 times beside the background full run: `9 passed` x5, 6.69-8.26 s; 5 more beside two parallel pytests (test_start_tools.py, test_token_tools.py): `9 passed` x5, 6.00-9.57 s. 10 of 10 green; no row reads a real clock.
- F3 (no row for a matched inner over 64): fixed -- `for ppid in (100, 999)` x `n in (64, 65, 200)`: AT 64 whole and BEYOND 65/200 cut, in the `hung?` line (ppid 100) and the orphan line (ppid 999). My mutants mG (own clip 65) and mH (orphan clip 63) both killed, so both edges hold on both lines.
- F4 (complexity): fixed -- my `crap_ratchet.function_rows` over both heads: dbb27e6 `hung_lines` 18, `evaluate` 21, file max 21; 35c802f `evaluate` 17, `hung_lines` 12, `hung_check` 10, `own_line` 4, `orphan_line` 4, `hung_tail` 4, `call_text` 4, `claim_due` 2, `inner_of` 2, file max 17 (builder's numbers reproduced). Behaviour unchanged, measured: `scratchpad/t-9117-4/same.py` drives `evaluate` (patched clock, listing, pid) over 13 fixture cases (K1, K2 AT, K3, six calls, six kids, long + bell, inner 200, orphan inner 200, shapes, cmd form, no session, caps missing, claim not due) on both heads in the one-line form both match: 12 of 13 outputs byte-identical (code, stderr, lines, `said`, `hung_at`); the one diff is the cmd form's inner (`cmd.exe /d /s /c ""C:\...chcp.com" ...` -> `cmd.exe`), which is F6, intended. Mutant mC (`hung_tail` caps-missing save dropped) killed.
- F5 (commit names AR-27 only): fixed -- 35c802f's title and body name AR-27, AR-28, AR-14.
- F6 (cmd form INNER): fixed per amendment 1 -- `inner` gains `|^"?[^"]*?(cmd\.exe)"? /d /s /c ""[^"]*chcp\.com"`, `inner_of` reads `m.group(m.lastindex)`; the row asserts ` - cmd.exe > 282 powershell.exe` (the amendment's example); live: inner `cmd.exe` for 18976.
- rename `world` -> `hung_world`: confirmed -- my one full run in the worktree `python -B -m pytest forge/tests/test_hooks.py -q -p no:cacheprovider` -> `293 passed in 314.37s (0:05:14)`.
- TESTS (Q5): fit_with_fixes -- 4 own mutants, 3 killed, 1 survived (F7); no new file, no new world, the new rows sit in existing tests; no duplicate row found (grep -nE `"y" \* 64|call_wall\(` over test_hooks.py: only the new sites, 6 hits; the same grep's positive control is its own hits).
- DUPLICATION AND CONSISTENCY: fit -- `call_wall` and `hung()` (test_hooks.py, the hung helper) both run `evaluate` in-process with a frozen clock, but build different worlds (worker sidecar and GIT_* cleared vs. main sidecar with a patched listing); a shared helper would be one parameterised mess, so no reuse owed. The GIT_* clearing of test_hooks.py's git helper is an env dict for subprocesses, not a second form of this. `CMD_FORM` and `BASH_FORM` now share the `^"?` prefix (the inconsistency folded into F1 is closed). grep `def clip|def head\(|def valid_parent` over forge/hooks: _io.py only.
- CODE QUALITY: fit -- no new function over 60 lines or 3 levels; `hung_tail(..., save_first)` is a flag argument, but it carries exactly the one old branch (caps missing saved nothing before) and its two callers read plainly; not a finding.
- ONE ROAD: fit -- unchanged by the fix: the patterns stay data in `NT_ROW`, shared by the claude and codex rows.
- VARIETY: fit -- unchanged: an unmatched call form still errs green as the amendment names; unknowns stay `hung check: ?` lines.
- ARCHITECTURE: fit -- AR-27, AR-28, AR-14 named; `hung_at` still written only by evaluate's save (now via `hung_tail` on the caps-missing road), the mark only via `said_edit`.
- class completeness: the wrapper/inner surface walked on the patterns directly (`scratchpad/t-9117-4/form.py`): newline before eval, newline in inner, a quote (`'\''`) in inner, `&&` and `|` in inner, an inner that itself holds `' < /dev/null`, unquoted path, CRLF before eval, cmd quoted and unquoted -> all wrapper True with the right inner; no `eval` at all and a plain `cmd.exe /c dir` -> wrapper False (the named residual, errs green). An inner with a quote prints the shell-escaped text (`echo '\''a b'\''`); the spec names no unescaping, so it is not a finding.
- similar: the dispatch carries no `similar:` line for this round; the fix adds no second copy (DUPLICATION line). friction: none given; none seen.

## Findings

F7 (non-blocking, fix in the round, Q5). `forge/hooks/budget.py:73` `BASH_FORM` now starts `^"?...bash\.exe"?` (the unquoted-path form the first review asked for), but no row feeds an unquoted Bash path: mutant mA `^"?` -> `^"` survived (`16 passed`). Input -> wrong output under the mutant: `C:\Program Files\Git\bin\bash.exe -c "source ... eval 'cat' < /dev/null ..."` as a 3601 s old child of the session -> no `hung?` line, while the suite stays green. The form is not live here (3 of 3 live wrappers are quoted), hence not blocking. Smallest fix: one more call in `test_hung_caps_kids_and_long_command` (test_hooks.py:1487) or `test_hung_hook_wrapper_never_and_powershell_form` (test_hooks.py:1473) with `BASH.replace('"C:\\Program Files\\Git\\bin\\bash.exe"', 'C:\\Program Files\\Git\\bin\\bash.exe', 1)` -> listed.

## Seam and class notes

CRLF kept: budget.py 719 of 719 lines, test_hooks.py 1651 of 1651 end CRLF. The commit message reads ASCII only. Live fact for the Lead (not an act): pid 8760, a Bash call of session 48220 started 12:14:57 local, 1h06m old at 13:21, its inner begins `S=C:/Users/i_mas/AppData/Local/Temp/claude/...`, kid 49256 `bash.exe`; pid 18976, the cmd form, 1h14m. Both are what W-211 names; stop or leave is the Lead's.

## Spot-checks

- Builder: "293 passed" twice -> reproduced once, `293 passed in 314.37s`.
- Builder: complexity numbers -> reproduced (F4 line).
- Builder: m1-m5 killed with `-k hung` -> not re-run; my mG/mH sit next to m3/m5 at the exact edges and were killed.
- Builder: the `world` shadow caused 10 failures of test_main_checkout_path -> consistent: the full run is green after the rename; the old head not re-run.
- Negative "no live wrapper unmatched": positive control on the same table and script: the reviewed head reports `bash: 0 of 3`, so the count separates.

## Probe

Control: in the byte copy `scratchpad/t-9117-4/new` (git archive of 35c802f) `python -B -m pytest forge/tests/test_hooks.py -q -p no:cacheprovider -k hung` -> `16 passed, 277 deselected in 1.17s`; the worktree's `git status --porcelain` printed nothing. Runner: scratch `scratchpad/t-9117-4/mut.py` (`--root` the copy, byte-copy restore, sha256 compare; forge 2 has no runner yet). Four mutants as the dispatch allows:
- mA `BASH_FORM = r'^"?[^"]*bash` -> `r'^"[^"]*bash` -> survived (F7).
- mG `shape_of(inner, r[3], kids), HIO.clip(inner))` -> `HIO.clip(inner, 65))` -> killed by `test_hung_caps_kids_and_long_command`.
- mH orphan `HIO.clip(inner_of(row, r[3])))` -> `HIO.clip(inner_of(row, r[3]), 63))` -> killed by `test_hung_caps_kids_and_long_command`.
- mC `if save_first and st.get` -> `if False and st.get` -> killed by `test_hung_worker_lost_state_and_caps_missing`.
sha256 of budget.py before/after each run: cfb7bbcc88554f03 = cfb7bbcc88554f03.

## Trail

Read: the first verdict whole; the amendment whole; the fix diff whole; the commit message of 35c802f; budget.py `call_text`, `hung_lines`; _io.py `clip`, `valid_parent`, `ancestors`; test_hooks.py `hung`, `call_wall`; crap_ratchet.py `function_rows`.
Ran (scratch `C:/Users/i_mas/AppData/Local/Temp/claude/57a17d91168f4ad2/0e4776ae-4a66-4981-9aad-e6105568537c/scratchpad/t-9117-4`): `live.py` on both heads (counts above); the earlier critic's `t-9117-2-probe/live.py <new> 3600` (`listing: 390 rows, 0 unreadable`, `wrapper-matching processes: 15 with valid parent None: []`, `evaluate ms: 1974 exit: 0`, the `hung?: 2 tool calls of session 48220` line); `form.py` (11 rows); the wall tests 10 times; `same.py` on both heads, `diff` -> one hunk (cmd form); `function_rows` on both heads; the full test_hooks.py run; the control and four mutants; `python -B forge/tools/refs.py check` after the commit.
