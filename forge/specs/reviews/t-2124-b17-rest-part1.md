# t-2124 critic verdict: card B17, the rest, part 1 (builder commit f5c7ac1)

verdict: blocker -- 3 blocking findings (F1, F2, F3); failure_class: capability
reviewed: `git diff origin/main...f5c7ac1` against card B17 (part9), architect decision wl-21 (D-2), owner word W-245, card B2 (part4b)

## Verdict lines (one per built-now item)

- B17 (e) light worktree sweep: blocker -- F2: the journal-status condition has no row that kills it (M1 survived); every other safety condition holds by trace, rows and probe (M2, M3 killed); F6 fixed in this round
- B17 (a) `_io.write_output`: blocker -- F1: on a stuck pipe the hook hangs (measured), the card says it ends at once with exit 0
- B17 (a) `limits.json` + `_io.limits`: fit_with_fixes -- F8 (i)
- B17 (b) `_io.run_steps` (not wired yet): fit_with_fixes -- F7
- wl-21 reminder (budget.py `coordinator_line` + session_start `reset_coordinator_mark`): blocker -- F3: a second writer of budget.py's state file
- wl-21 re-read line, imperative and last: fit_with_fixes -- F5
- wl-21 spec amend of part9 B17: fit_with_fixes -- F4
- W-245 `FORGE_EVAL_ARM` removed (code, row, part4b B2 K6 and edge): fit -- grep empty outside specs, positive control 6 hits inside specs
- C1-4 `snapshot.py` one shared 10 s git deadline: fit -- `END` set per `main()`, a timeout or a spent deadline prints `? (not collected: deadline)`; one row (deadline gone before the first call)
- t-2108 P1 edge (git missing) amended to the printed text: fit -- `git: ? (<why>)` (session_start.py `git_hooks_text`), `worktrees: ? -- <why>`
- tests (Q5): fit_with_fixes -- F2 is the owed row; `branch -d refused` is not owed (not in the card's sweep test list; a refusal keeps the branch, safe direction); `unreadable journal` and `incomplete` are one row (journal.open_tasks maps an unreadable file to status `incomplete`)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F3 (second writer), F8 (defaults stated in three places, the shell-tool tuple a third time)
- CODE QUALITY: fit_with_fixes -- F1 unread result, F6 lying line and double git call, F9 line endings; no new function over 60 lines or 3 nesting levels
- ONE ROAD: fit -- no language, project or host branch added beyond the existing `("Bash", "PowerShell")` tool table; `forge/tools/universality.py --base origin/main` exit 0, silent (control without base prints `raises not judged: no base`)
- VARIETY: fit_with_fixes -- an unknown task state, journal status or git answer keeps the worktree and prints why (AR-27, AR-28); limits fall back with a printed line; F6: a failed lock read prints a false reason
- ARCHITECTURE: fit_with_fixes -- F10: the commit names no AR-n; AR-13/AR-14 (one writer) broken by F3; twins budget.py mark producer / session_start.py reset walked both ways (row `test_coordinator_reminder_once_and_reset`)
- class completeness: F4 (four COORDINATOR-print sentences and two rows reasons left in the same card); walked: amends line, (c), (e), cost, keys, edges, rows of part9 B17; part4b B2 K6, edge, test line
- probe: 3 mutants (M1 survived, M2 killed, M3 killed), table below

## Findings

F1 (blocks) `forge/hooks/_io.py` `write_output`, `forge/hooks/session_start.py` `emit`/`body`. Card B17 (a), FH-3038/FH-4110: "a stuck pipe ends the hook at once with exit 0 and no further write". The code returns False after the deadline, `emit` drops the result, the hook carries on to interpreter exit, which waits on the daemon thread still holding stdout. Measured: a child calling `write_output("x"*1000000, deadline_s=1)` with an unread stdout pipe printed `written=False after 1.0 s` and was `still running after 10 s (hang)`; control with the pipe read: `rc=0 ... 0.1 s`. The row `test_write_output_deadline` checks only the return value. Smallest fix: in `body`, reset the mark before emitting, and when `write_output` returns False end with `os._exit(0)` (in the caller, so the in-process row survives); add one subprocess row: a child whose stdout is never read exits within deadline + margin with code 0.

F2 (blocks) `forge/tests/test_hooks.py` `test_sweep_edges`. Mutant M1 (`if status != "ok":` -> `if status == "unknown":` in `tree_state`) survived the sweep rows: an `incomplete` journal (one broken line in any session file, or an unreadable file) would let a closed, merged, clean worktree go. The card lists `incomplete` in its sweep test list and K7 names `journal unreadable -> all kept`; the only status row injects `unknown`. Smallest fix: one row with a real fixture -- append `{bad` to the journal in `swtree`, sweep on `startup`, assert `(w/done) -- state unknown: journal incomplete` and the folder present.

F3 (blocks) `forge/hooks/session_start.py` `reset_coordinator_mark`. It re-implements budget.py's `state_of` and `save` (budget.py) for budget's own file `logs/budget/main-<sid>.json`: a second writer of one store (AR-13/AR-14; A22). It lacks budget.save's `os.replace` retry (TRIES_SAVE, t-2032 N4: on Windows `os.replace` loses to a reader) and its tmp clean-up: input a compaction while budget.py reads the file -> `PermissionError` swallowed -> the mark is not cleared (no reminder after the compaction) and `main-<sid>.json.tmp` stays in `logs/budget/`. Smallest fix: one function in budget.py (`clear_marks(root, session_id, names)` over `state_of`/`save`), imported by path as hio is, called from `body`.

F4 (fix in this round) part9 B17, the wl-21 withdrawal is half carried: (c) "BOOT and COORDINATOR are composed BEFORE the sweep"; cost "COORDINATOR print about 16 KB per start (F192)"; K2 "BOOT and COORDINATOR printed as on `startup`"; edges "the facts, BOOT and COORDINATOR are never lost to a slow sweep"; rows: H17 carries FH-1010 (the absent-COORDINATOR line, no longer printed) and NOT TAKEN FH-1014..6127 says "the print makes it moot" while wl-21 builds that read check (the reminder). Fix: amend these six places.

F5 (fix in this round) session_start.py `compose`: wl-21 (2) asks the line to say read whole now, before the first dispatch, accept or commit; the line reads `re-read now: forge/BOOT.md, forge/COORDINATOR.md (Lead, Architect)`. Fix: `re-read now, whole, before the first dispatch, accept or commit: ...` and the row strings.

F6 (fix in this round) session_start.py `take_sweep_lock`/`worktrees_text`. (i) A failed `rev-parse` (budget spent, git failing) or an `OSError` opening the lock prints `worktrees: swept by another session now` -- false; the why is discarded (`common, _ =`). Fix: return the why, print `worktrees: not swept -- <why>`; keep the busy text for a held lock only. (ii) After the budget stop the later removable rows read `removable (not swept: startup)`; should name the start budget. (iii) `tree_state` runs twice per removable worktree (the loop's `room()` test and `sweep_row`): a second `merge-base` inside the budget. Fix: compute once, pass it in.

F7 (fix in this round) `_io.run_steps`. (i) Card (b), FH-6003: "`WARN: ok` alone is not a warning"; input: a passing step printing `WARN: ok` -> returns `["WARN: ok", "gates: ok (1 checks)"]`. (ii) A warn step exiting non-zero with no `WARN` line (a traceback, exit 1) is counted as a passed check and its text hidden: `gates: ok (1 checks)`. The card is silent on a non-zero warn exit; the safe way is its text shown and the step named as for a crash (an unknown never reads as pass, AR-27). Rows for both.

F8 (fix in this round) duplication. (i) The six defaults stand in `limits.json`, `_io.DEFAULTS` and again as session_start.py's module constants `GIT_WAIT_S`, `START_BUDGET_S`, `OLD_PROCESS_S`, `ROWS_MAX`, `PROCESS_LIST_TIMEOUT_S`; fix: initialise them from `HIO.DEFAULTS`. (ii) `tool in ("Bash", "PowerShell")` now three times in budget.py (`tampers`, the plain-git test, `coordinator_line`); fix: one `SHELLS` constant. (iii) test_hooks.py `compose(str(tmp_path / "wt"), "resume", False)` passes the old `eval_arm` False into the new `warn` parameter; drop it.

F9 (fix in this round) hygiene: the commit turns both spec files from LF to CRLF (blob counts: part9 origin/main 0 CRLF of 281 lines, f5c7ac1 281 of 281; part4b 0 of 125 -> 125 of 125); the stat shows 562 and 250 changed lines for edits of 8 and 6 (`--ignore-cr-at-eol`). Fix: restore LF.

F10 (does not block) the commit names no AR-n; touched: AR-27/AR-28 (unknown kept and named: sweep, limits note, snapshot `?`), AR-13/AR-14 (F3). Name them in the fix-round commit.

F11 (does not block) named deviations: `task open` without `@<session>`, rows `- <path> (<branch>) -- <reason>` / `- removed: ...` instead of `kept: <path> -- ...`. The code is consistent and loses little; the card still demands both forms. Fix: amend (e)'s printed rows to the landed forms, as t-2108 P1 did; keeping `@<session>` or not is the Lead's call. The re-read line last is no deviation (wl-21 binds it).

## Seam and class notes

- Sweep safety, judged hardest, holds: (0) `prunable` kept; (1) branch `w/<id>`, journal `ok`, task dispatched and not open; (2) `merge-base --is-ancestor refs/heads/<b> refs/heads/main`; (2b) the re-read reloads the journal and re-runs (1)-(2) (M2 killed); (4) `worktree remove` and `branch -d` without force, so git's refusals keep dirty, untracked and locked trees (rows dirty, locked). Non-startup sources call only `tree_state` (read-only); lock and removal run only when `sweeping`. Linked-worktree run and busy lock rowed.
- Live state, read-only `resume` run against the main checkout: `w/t-2107 -- branch not in main` (measured unmerged; t-2107 closed by reject 27.11), `w/t-2119 -- branch not in main` (dirty too), t-2122..t-2124 `task open`; the Codex worktree's branch `codex/factory-agreements-verified` keeps it as `no task in branch name`. t-2107 is protected by condition (2) and would be by git's lock refusal (`git worktree lock`, row `locked`); the card has no hold carrier for an owner-held tree: proposed node, a hold carrier for owner-held worktrees, owner: Lead (decision the Lead's).
- `take_sweep_lock` swaps `journal.LOCK_WAIT_S` to 0 because `take_lock(wait_s)` belongs to t-2123: the swap must go in part 2 when `wait_s` lands (non-goal of this gate).
- Reminder loss on a refused call was traced and is unreachable for main (`shell_door` is worker-only, main is never cut).
- Ratchets incl. crap with coverage: the branch has no CI run (not pushed); read at the fix round's CI.
- The builder's hand-back is not in the manifest and the journal holds no `return` for t-2124: the `similar:`/`friction:` check had no carrier; the commit message was read instead.

## Probe (runner on a byte copy: `git archive f5c7ac1` into the scratchpad tree, committed there; `git status --porcelain` empty; control `-k "sweep or session_start_worktrees"`: `8 passed, 241 deselected in 8.17s`)

| id | place | change | outcome |
|---|---|---|---|
| M1 | session_start.py `tree_state` | `if status != "ok":` -> `if status == "unknown":` | survived (`8 passed`; sha256 equal) -- F2 |
| M2 | session_start.py `sweep_row` | re-read view -> first view | killed by `test_sweep_edges` |
| M3 | session_start.py `tree_state` | `task in tasks or task not in sent` -> `task in tasks` | killed by `test_session_start_worktrees` |

## Trail

- `git diff --stat origin/main...f5c7ac1`: 9 files, 839+/481-; with `--ignore-cr-at-eol`: 440+/82- (F9).
- Read: the whole diff of `_io.py`, `budget.py`, `session_start.py`, `snapshot.py`, `limits.json`, both test files, part9 B17, part4b B2; journal.py `take_lock`/`release_lock`; budget.py `evaluate`, `shell_door`, `keys`, `save`; architect queue wl-21; plan AR-27/28, AR-13/14.
- `python -B -m pytest forge/tests/test_hooks.py forge/tests/test_start_tools.py -q` in the worktree: `250 passed in 96.51s (0:01:36)`.
- `grep -rni forge_eval_arm` outside forge/specs: empty; inside forge/specs: `6`.
- stuck-pipe experiment (F1): `still running after 10 s (hang)` / `stderr: written=False after 1.0 s`; control `control rc=0 out=1000000 bytes 0.1 s`.
- `python -B forge/tools/refs.py check` before the verdict: `refs: green`.
