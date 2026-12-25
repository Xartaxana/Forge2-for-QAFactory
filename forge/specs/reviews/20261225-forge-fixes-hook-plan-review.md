# Plan gate: class C, `forge/hooks/foreign_write.py` (t-11083RIL)

Reviewed: `forge/specs/20261225-forge-fixes-hook-plan.md` at base b5327136. probe: none -- a plan gate, no new behaviour yet.

## Verdict

fit_with_fixes, 0 blocking; F1, F2 and F6 go into the plan before code.

- premises table ("on main"): fit -- re-run: 4 `-C` shapes refused, literal `-C` shapes pass, controls refuse, longest note 252. Not re-run: the `MERGE_HEAD` and real-conflict runs.
- item 1 (the extra `-C` line): fit_with_fixes -- verdict-neutral only if built after the verdict and unable to raise (F1); the sentence claims a false cause on some shapes (F2); siblings (F4).
- item 2 (`; caller:`): fit_with_fixes -- the length holds; a malformed id would be journaled as `main` (F3).
- item 3 (no door text change): fit -- the merge door is in `MAIN_DOORS["c"]` and `git merge --continue` passes.
- edges: fit_with_fixes -- F2, F3, F5.
- tests: fit_with_fixes -- F6.
- not resolving the shell variable: fit -- see question 4.
- readers: fit_with_fixes -- no reader breaks; the plan's list misses callers (F7).
- one road (Q12): fit -- text built in one body for both hosts; no language, project or case named.
- duplication and consistency (Q6): fit -- none found, if F1's one walk is kept.
- VARIETY (Q10): fit_with_fixes -- an unusable id defaulting silently to `main` is F3. Invariants touched: AR-9 (a refusal names its door), AR-27 (unknown is said).
- otherwise: fit_with_fixes -- cases tried: id with NUL, id of another type (F3), session with NUL (F5), no session (exit 2, stderr says so), two `-C` (F2), `"$(...)"` and backtick values (refused, covered by `$` and backtick), glob, `%X%` and `@x` values (refused, no line: accepted silence).

class completeness: walked the input forms of an unread target (`-C`, `--git-dir`, `--work-tree`, `cd`), the outside fields (agent_id, session_id), the three refusal sites, and other refusing hooks. Open: F4, F5. Outside this node, as the dispatch asks, named only: `forge/hooks/budget.py:295` (note has a role, no caller id) and `forge/hooks/_io.py:324` `refuse_git` (git hooks get only `FORGE_SESSION`, no agent id).

## Findings

**F1 (before code). A text-only change can open the guard.** The hook runs under `HIO.guard(..., "warn", ...)` (`_io.py:296-315`): any exception raised before `return 2` ends in a non-2 exit, so the refused call proceeds. Two concrete ways:
- the line or caller text raises in `body` before `return 2`;
- `git_chain` or `Target` gains a field: `git_writes` unpacks `tree, gd, wt, i = git_target(...)`, raises ValueError, and the protected-root judgment of every git command is lost.

Add to item 1:
> Both texts are built in `body`, after `main_rule` has returned its refusal, never inside `main_rule`, `refusal_at` or `git_target`. The `-C` line is built by a function that returns "" on any exception, as `changed_line` does. If the value comes out of `git_chain`, every unpacking of `git_chain` and `git_target` (`git_target`, `git_writes`) changes in the same edit; `main_rule`'s tuple grows only at its end, since tests and `body` read it by index.

**F2 (before code). The sentence is false on some shapes.** `git -C "$X" -C <main> commit` from the worktree is refused because of the literal `<main>`, not because `$X` was unread. The plan's "so the command was judged in" blames `$X`. And `-C '$dir'` is a literal path to the shell, since the tokenizer drops the quotes. Replace the sentence of item 1 with:
> `the hook does not read the -C value <word> (a variable, a backtick or ~) and skipped it; the command was judged in <tree>: write the path itself`. `<tree>` is the directory `main_rule` already returns (`r[4]`, the one `changed_line` lists). `<word>` has its whitespace runs, newlines included, turned into one space and is cut to 120 characters, so the line stays one line. In PowerShell a backtick is the escape character and does not count.

**F3 (before merge). A present but unusable id is recorded as the main session.** `agent_id: 7` or a list gives `; caller: main`, a wrong attribution. The 24-character cut also truncates a 36-character UUID; there is room for it: 252 + 10 + 36 = 298. (Worker ids here are 17 characters; that Codex sends a UUID is an estimate, not verified.) Replace the id clause of item 2 with:
> `; caller: main` when `agent_id` is absent, null or an empty string; `; caller: ?` when it is present and not a string; else the id with every character outside `[A-Za-z0-9_-]` read as `?`, cut to 36. The longest note is then 298 of 300; T2 holds every door to the limit.

The first edge's "longer than 24" becomes "longer than 36".

**F4 (this round, coordinator's decision). The same defect in the sibling inputs.** From main, `cd "$WT" && git commit -m x` and `git --git-dir="$X" commit -m x` are refused with the general door and no word that the value was not read (both run). This is a separate line, so the edge on the `-C` line stays true. Add as item 1b:
> When no `-C` line is printed, the same function prints `the hook does not read the value <word> of <--git-dir | --work-tree | cd> and skipped it; the command was judged in <tree>: write the path itself` for an unread leading `--git-dir` or `--work-tree` of the refused command, else for the last unread `cd` before it in the same call. Exit code unchanged; stderr only.

If declined, the plan names both forms under "Not done" with the node that carries them.

**F5 (this round). A refusal lost today through the other outside field.** A payload with `session_id` `"a\0b"` and `git commit -m x` in main prints the refusal, then exits 1, not 2: `subprocess.run` raises ValueError on the NUL, and `_io.journal` (`_io.py:407`) catches only `(OSError, subprocess.SubprocessError)` although its docstring says "Never raises". The guard then calls the same function and raises again. The plan's filter closes this path for `agent_id`. Pre-existing and unlikely, since the harness writes the session id. Add as item 4, with `forge/hooks/_io.py` in the owns:
> `_io.journal` catches `ValueError` with the two it has; the refusal stays exit 2 and stderr says `journal not written`.

**F6 (before code). Tests exceed the volume rule.** `forge/TESTING.md` item 5: no more test lines than code lines. Estimate for the plan alone: about 25 code lines, about 50 test lines; the branch's lines so far were not given. T1 mostly repeats the table at `forge/tests/test_hooks.py:1938-1981` (`git -C <main> commit` refused, `git commit` in main refused, literal `-C` elsewhere passing). Rows to cut, weakest first: T1, then T4 as a separate test. Replace the section with:
> - T2 one table over `body` with `agent_id` absent, `7`, 64 characters, and one holding a newline, a quote and a NUL: exit 2, one journal line read by `journal.load`, its end `main`, `?`, the first 36 characters, the filtered id. In the same test every door constant with a 36-character id fits `NOTE_MAX`.
> - T3 `git -C "$WT" commit -m x` from main: exit 2, the extra line names `$WT`; `git commit -C HEAD` prints no such line.
> - One row for a NUL in `session_id`: exit 2.
> - Not written, covered by existing rows: the refusing controls and the passing literal `-C` shapes.

**F7 (not blocking). Callers missing from the readers list; one stale docstring.** Add to the list:
> `forge/hooks/codex_hook.py` calls `foreign_write.body` (unchanged: the same payload, `agent_id` passes through); `forge/tests/test_irreversible.py` and `test_worklist.py` (unchanged: verdict and `PANE_DOOR` only); `measure/tools/calibration.py` counts refusals by `by` (unchanged).

The module docstring lists `git -C $R` only as a residual that errs green; from main it errs red. The builder adds it to the red list in the same edit.

replacement texts: F1-F7 re-read; not re-read: none. None is code.

## The five questions

1. True where re-run. "27 shapes" is 15 (`fw_probe2.py`) plus 12 messages (`fw_probe3.py`).
2. Not by design; only through F1. A note over 300 is refused by journal.py and the exit stays 2.
3. The note limit and the missing session are decided rightly; F3 and F5 are the gaps.
4. Yes. Resolving `WT=<path>` turns today's exit 2 into 0, which the owner's condition forbids. The clearer text costs one retry.
5. No. `retro.py:97` cuts at the first colon; `journal.py:146`, `calibration.py:177` and `journal_reading.py:69` read `by`. No reader of the note's tail was found.

## Trail

Read: the plan; `foreign_write.py` whole; `_io.py` 296-431; `codex_hook.py`; `budget.py` `keys`, `failed_role`; `retro.py` 94-111; `journal.py` `note_problems`; `test_hooks.py` 520-538, 675-685, 1345-1370, 1935-2075; `forge/TESTING.md` 4-5.

Base: origin/main is now 2cb78365; `git diff --stat b5327136 origin/main` over `forge/hooks`, `test_hooks.py`, `retro.py`, `journal.py` is empty.

Searches: `["']refuse["']` over forge and measure `*.py` (positive control: the writers themselves are among the hits); `git grep foreign_write`; `git_chain|git_target|main_rule` outside the hook (tests only).

Runs, all against the scratch clone `lead-probes/fw` (HEAD b5327136, hook sha256 0f6d37c4 equal to the repository's):
- `fw_probe4.py`: REFUSED for `-C $WT` twice, `${WT}`, tilde, `<main>/nowhere`, `commit -C <dir>`; the other 9 passed.
- `fw_probe2.py`: 3 controls REFUSED exit 2; the other 22 passed exit 0. `fw_probe3.py`: 24 of 24 passed.
- own script `/tmp/claude-0/s/850366463201/scratchpad/t-11083RIL-1.py`: note lengths `a 109, b 131, c 252, status 71, cd 134, root 136, pane 104`; session NUL -> `1 ... own error`; session None -> `2 ... journal not written: no session id`; `git -C "$X" -C <main>` from the worktree -> 2; `cd "$WT" && git commit` -> 2; `--git-dir="$X"` -> 2.
