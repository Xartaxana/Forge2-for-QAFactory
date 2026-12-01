# t-2124 critic verdict, fix round 1: card B17, the rest, part 1 (fix commit dede7f0 on review ea11f79)

verdict: fit_with_fixes -- 0 blocking findings; F1-F11 of the first review closed; 3 new findings (N1-N3), none blocking, each with a smallest fix for this round
reviewed: `git diff ea11f79..dede7f0` (6 files) against the first review (t-2124-b17-rest-part1.md), card B17 (part9), wl-21; the Lead's accepted deviation (task-open row without `@<session>`, card amended) is not judged

## Verdict lines

- F1 stuck stdout: closed -- `body` resets the mark first, then `if not emit(...): os._exit(0)`; row `test_stuck_stdout_ends_the_hook_at_once` (child, 1 MB, deadline 1 s, stdout never read, `wait(timeout=8) == 0`); M4 killed
- F2 incomplete journal: closed -- `test_sweep_edges` appends `{bad` to the fixture journal, asserts `journal incomplete` and the folder kept; M1 now killed
- F3 second writer: closed -- `budget.clear_marks` over `state_of`/`save` (TRIES_SAVE 6, tmp removed on final failure); `reset_coordinator_mark` only calls it; row `test_reset_survives_a_reader_holding_the_file` (two PermissionErrors, mark cleared, only `main-s1.json` left)
- F4 card amend: closed for the six named places -- (c), cost, K2, edges, H17 row, NOT TAKEN FH-1014..6127 all amended; N1: three more places in part9 still carry the withdrawn print (my first class walk missed them)
- F5 re-read line: closed -- `re-read now, whole, before the first dispatch, accept or commit: forge/BOOT.md, forge/COORDINATOR.md (Lead, Architect)`; rows use one `RN` constant
- F6 lock reason / budget rows / double git: closed -- (i) `take_sweep_lock` returns `(lock, why)`, `not swept -- <why>` unless the lock is held (row with `git exit 128`; M5 killed); (ii) rows after the stop read `removable (not swept: start budget)` (row asserts it); (iii) `tree_state` once per worktree, passed to `sweep_row`
- F7 run_steps: closed in code -- `WARN: ok` alone is no warning; a warn step exiting non-zero with no WARN line is shown and named (rows for both); N2: the card is still silent on that edge, and an empty-output failure prints a blank line
- F8 duplication: closed -- module constants from `HIO.DEFAULTS`; `SHELLS` once in budget.py (foreign_write.py's copy is L-3, non-goal); stale `False` argument dropped
- F9 line endings: closed -- byte count by Python over `git cat-file -p`: part9 1ddad1f 0/281 CRLF, f5c7ac1 281/281, dede7f0 0/281; part4b 0/125, 125/125, 0/125; `git diff --stat origin/main...dede7f0` on the two specs: 14 and 6 lines
- F10 AR-n named: closed -- commit names AR-27, AR-28, AR-13, AR-14
- F11 printed rows: closed -- (e) printed rows and OTHER SOURCES amended to `- removed: ...` / `- <path> (<branch>) -- <reason>`, task-open deviation stated with its reason, the Lead's call named
- B17 (e) sweep safety after F6: fit -- see Seam notes; lock failure and post-budget rows walked, no removal is reachable on either
- tests (Q5): fit -- two new rows, one extended; each kills a probe (M1, M4, M5); no duplicate row (grep `def test_.*(stuck|clear_marks|reset|coordinator)` over test_hooks.py: 3 rows; the reset row and `test_coordinator_reminder_once_and_reset` test different doors: the retry vs. the reminder cycle); no new file
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- N3 (the main sidecar path rebuilt a third time in budget.py); grepped: `main-%s`, `"logs", "budget"`, `("Bash", "PowerShell")` over forge/hooks
- CODE QUALITY: fit -- no new function over 60 lines or 3 nesting levels (`clear_marks` 11 lines, `take_sweep_lock` 18); no dead branch: `lock not opened` is reached by `os.open` raising inside `journal.take_lock` (take_lock catches only the locking call)
- ONE ROAD: fit -- no language, host or project branch added; `SHELLS` is the existing tool table made one name
- VARIETY: fit -- an unknown lock state, git answer or warn-step exit is now named, never read as busy or as pass (AR-27, AR-28)
- ARCHITECTURE: fit -- AR-13/AR-14: budget.py is again the one writer of `logs/budget/main-<sid>.json` (twin walked: `evaluate`/`coordinator_line` add the marks, `clear_marks` drops them, row `test_coordinator_reminder_once_and_reset` green); AR-27/28 as VARIETY
- class completeness: N1 walks part9 for every COORDINATOR-print sentence (grep `print[a-z]* (forge/)?COORDINATOR|COORDINATOR(\.md)? (print|whole)` plus `26624` and `B17's print`); part4b: no hit (positive control: 26 `coordinator` hits in part9); F7's sibling (the refuse branch's empty-text fallback) checked: it has one
- probe: 3 mutants, all killed (table below)

## Findings

N1 (fix in this round, does not block) part9, the wl-21 withdrawal, three places left after F4: (a) section 5, the B2 entry still lists "COORDINATOR print, cap 26624"; (b) section 6, the reader line of `CLAUDE.md`, `forge/COORDINATOR.md` still says "B17's print (COORDINATOR)"; (c) decision F192 carries its choice (a) "B2 prints COORDINATOR.md whole ... cap 26624" with no mark that wl-21 withdrew it (the mark stands only in B17's amends line). A reader of F192 or section 5 alone builds the print again. Fix: (a) "COORDINATOR named in the re-read line (wl-21), cap 6144"; (b) "B17's re-read line names COORDINATOR (wl-21)"; (c) append "(a) WITHDRAWN by wl-21, see B17 amends" to F192. My first review's walk (F4) missed these; the class is now walked whole (grep above).

N2 (fix in this round, does not block) `_io.run_steps` vs card B17 (b). (i) The code now picks a value the card left silent (a warn step exiting non-zero with no WARN line counts as crashed: shown, not counted, named `did not run`); the card's (b) and edges do not say so (grep `non-zero|no WARN|without a WARN` over part9: 2 hits, neither in B17). Fix: one clause in (b): "a warn step exiting non-zero without a `WARN` line counts as crashed". (ii) Input: a warn step `sys.exit(1)` with no output -> measured `(0, ['', 'gates: ok (0 checks, w did not run)'])`: a blank line printed and no text. The refuse branch already has a fallback (`"%s refused (exit %s)"`). Fix: `text.rstrip() or "%s exited %s" % (name, code)` in the warn branch; extend the F7 (ii) row with the empty case.

N3 (fix in this round, does not block) `forge/hooks/budget.py` `clear_marks` builds `os.path.join(root, "logs", "budget", "main-%s.json" % session_id)`: the main key is `keys`'s (`"main-%s" % sid`) and the sidecar path is built in `evaluate` and `failed_role` already; now three path builders and two main-key builders in one file. Input: the sidecar folder or key form changes in `evaluate` -> `clear_marks` silently clears nothing (no reminder after a compaction), and no row fails until the fixture follows. Fix: one `sidecar(root, key)` in budget.py used by `evaluate`, `failed_role`, `clear_marks`, and the main key from one place.

## Seam and class notes

- Sweep safety re-judged after F6. Lock failure: `take_sweep_lock` returns `(None, why)` on a failed `rev-parse` (budget spent, git failing), on a missing journal module, or on `os.open` raising; `worktrees_text` then sets `sweeping = False`, so each row runs only `tree_state` (read-only) and `sweep_row` takes the `not sweeping` branch -- no `remove_tree` call is reachable; `release_lock` runs only for a held lock; `LOCK_WAIT_S` is restored in `finally`. Rows after the budget stop: `sweeping` turns False once, at the first removable row that fails `room()`, and never back; later rows run `tree_state`, whose git call returns `not collected: start budget` once `spent()` (kept `state unknown: git failed: ...`); a removable one reads `removable (not swept: start budget)`. Moving `tree_state` out of `sweep_row` keeps (2b): on a sweeping row `sweep_row` still calls `tree_state(root, b, reread())` right before `remove_tree` (unchanged lines).
- F1's exit is the caller's (`body`), as asked; the in-process row `test_write_output_deadline` still holds. `os._exit(0)` skips `hook_failed`: right, nothing failed but the pipe, and the card asks no further write. Measured what the exit prevents (child with `os._exit` patched to a no-op): `rc=3221226505 3.5 s`, stderr `... possibly due to daemon threads / Python runtime state: finalizing`; unpatched `rc=0 1.1 s`. So the old hook did not only hang (first review) -- it can also die with 0xC0000409, a non-zero exit, against K1 "exit 0 on every input".
- `import budget` inside `reset_coordinator_mark`: budget.py has no top-level work beyond `sys.path.insert(0, HERE)` and the `hio` import (grep of top-level statements); its `__main__` is guarded.
- CI (crap with coverage, limit 20): the branch is not pushed, no run to read; read at the merge's CI. `body`'s `os._exit` line runs only in a subprocess, so line coverage will not count it (`estimate, not verified`: body's complexity is about 4, CRAP stays under 20 even at 0% for that line).
- `similar:`/`friction:`: no builder hand-back in the manifest; the commit message was read: it lists every finding with its change, consistent with the diff.

## Probe (runner `scratchpad/cr2124/mutate_once.py --root C:/QAFactory/forge2-wt/t-2124`, the builder's tree at dede7f0; `git status --porcelain` empty before and after; control `-k "sweep or stuck_stdout or session_start_worktrees"`: `9 passed, 242 deselected in 15.76s`)

| id | place | change | outcome |
|---|---|---|---|
| M1 | session_start.py `tree_state` | `if status != "ok":` -> `if status == "unknown":` | killed by `test_sweep_edges` (`1 failed, 7 passed`; sha256 equal) -- was survived in round 0 |
| M4 | session_start.py `body` (F1's exit path) | `os._exit(0)` -> `pass` | killed by `test_stuck_stdout_ends_the_hook_at_once` (AssertionError, `1 failed, 250 deselected in 4.08s`; sha256 equal) |
| M5 | session_start.py `take_sweep_lock` | `return None, why or "journal.py not loaded"` -> `return None, ""` | killed by `test_sweep_edges` (`1 failed, 6 passed`; sha256 equal) |

## Trail

- `git diff ea11f79..dede7f0 -- forge/hooks/ forge/tests/` read whole; specs read by `--ignore-cr-at-eol --word-diff` (B17 (c), cost, K2, edges, test, rows, (e) printed rows).
- Read: session_start.py `room`, `apply_limits`, `tree_state`, `remove_tree`, `sweep_row`, `can_sweep`, `worktrees_text`, `take_sweep_lock`, `git_run`, `git_out`, `body`, `run`; `_io.write_output`, `run_steps`, `DEFAULTS`; budget.py `state_of`, `save`, `clear_marks`, `keys`, `TRIES_SAVE`; journal.py `take_lock`, `release_lock`.
- `python -B -m pytest forge/tests/test_hooks.py forge/tests/test_start_tools.py -q` in the worktree: `252 passed in 103.42s (0:01:43)`.
- run_steps empty-output probe (N2): `(0, ['', 'gates: ok (0 checks, w did not run)'])`; with `WARN: x` and exit 1: `(0, ['WARN: x', 'gates: ok (1 checks)'])`.
- Line endings: Git Bash `grep -c $'\r'` reported 281 CRs at every commit (the text layer strips CR) -- discarded; Python `count(b'\r\n')` over `git cat-file -p` gave the F9 numbers above.
- N1 grep: hits in section 5 B2 entry, section 6 reader line, F192; part4b none; `grep -c -i coordinator` part9: 26.
- `python -B forge/tools/refs.py check` before the commit: `refs: green`; after the commit: in the hand-back.
