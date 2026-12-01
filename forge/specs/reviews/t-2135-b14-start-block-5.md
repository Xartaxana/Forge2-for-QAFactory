# t-2135 critic re-review 5: round 4 fixes R1-R5, 1a68556 over e370934

verdict: fit -- 0 blocking; R1-R5 closed, each with a row; no regression found; the R5 deviation (the kind computed per call) is not a fix still owed (measured below)
R1 retro reads Bad.n/.file: fit -- UNREAD is gone; git_word `any(b.file == GIT and not b.n ...)`, problems `[b for b in bad if not b.n]`, sessions `{b.file[:-6] for b in bad if not b.n and b.file != GIT}`, cmd_write's refusal `b.file == session + ".jsonl" and not b.n` and prints the Bad text itself; journal.load writes `Bad("unreadable file %s" % name, name)` (n=0), so the refusal reads `refused: unreadable file s1.jsonl; nothing to count` as before. Row test_retro_reads_bad_facts_not_wording uses reworded texts (`cannot open ...`); mutant M1 killed
R2 untracked flag in dirty_text: fit -- `status --short --untracked-files=normal -- <paths>`; row in test_block6_unknowns_and_cut sets `status.showUntrackedFiles no` on the fixture repo and an untracked hand carrier -> `dirty hand files: forge/new.md`; mutant M2 killed
R3 clip first line: fit -- `clip((str(why).splitlines() or [""])[0], 200)`; clip takes an optional cut, default CUT=64 unchanged for every other caller. Row asserts `(None, "fatal: one\nhint: two")` -> `("worktrees: ? -- fatal: one",) * 2`; red-before by trace: the old `"worktrees: ? -- %s" % why` returns the two-line text, unequal
R4 dead keys: fit -- `"prev": ""` deleted from both fixtures; `grep -rn '"prev"' forge/tests forge/hooks` finds nothing (positive control: the same grep shape on `"wt"` hits both fixtures). No behaviour, no row owed
R5 can_sweep via linked_kind: fit -- linked_kind: spent() guard first (unknown, `not collected: start budget`), then the lazy `import journal` (G1), then journal.linked_worktree(root, GIT_WAIT_S); linked_line and can_sweep both read it; unknown -> `(False, "worktrees: not swept -- not judged: <clip(why)>")`, linked -> the old line, main -> sweep; blocks no longer passed (one caller, worktrees_text, updated). Row: 8.3 names are ON on this disk (measured: GetShortPathNameW of a temp dir returned `...\TMP5KL~1`), so the row's real branch runs journal.linked_worktree on the short path and asserts `(True, "")`; the r4 verdict measured the old code on a short path as `(False, '... linked worktree')`, the red-before. The unknown assertion is exact text; the fail-open mutant M3 was invalid (see probe), its kill is by trace: a `(True, "")` for unknown is unequal to the asserted tuple
R5 deviation (kind per call, not once in compose): not owed -- both calls go through the same one rule (no second form, AR-13 holds); the second call runs only on a startup with 2 or more worktree blocks; measured cost 0.080-0.093 s per call (5 runs) against start_budget_s 30, and it is skipped past the budget by spent(). The two answers can differ only if git fails between the calls, and then each line tells its own unknown, never a sweep. Passing the kind would change two more signatures for no behaviour
tests (Q5): fit -- R1 a pure new row (no world); R2, R3, R5 add asserts inside existing worlds (test_block6_unknowns_and_cut, test_sweep_edges), no new world, no subprocess per check; expected values from the R items and part5 B14 r1; no duplicate row (grep `cannot open|showUntrackedFiles` over forge/tests: the other showUntrackedFiles rows judge the sweep's remove and ignored count, ratchets and pre-push, none dirty_text; `cannot open` only the new R1 row). On Linux CI the R5 row takes the monkeypatched branch (os.name check short-circuits ctypes.windll)
DUPLICATION AND CONSISTENCY: fit -- none found: grepped `UNREAD|unreadable file|unparsable line|cannot open` over forge .py outside tests (only journal.py's own writer, journal.py:256 `not b.n`, and retro's dated_bad text built from entries, not from Bad); `"status"` over forge/hooks and forge/tools (every status call now pins untracked: _io.py, session_start dirty_text and tree_state, ratchets.py; snapshot.py uses `=all`); `GetShortPathName|8\.3` (no earlier helper). Tokenizer, refusal-text builder, path resolver: not touched
CODE QUALITY: fit -- linked_kind 5 lines, can_sweep 8, no function over 60 lines or 3 levels; no dead branch (can_sweep's three answers each reached by a row or by the main path)
one road: none found -- the diff names no language, runner or project
VARIETY: fit -- the unknown of the sweep is now told (`not judged: <why>`) and never swept; an untracked carrier is no longer `none`; a multi-line git why stays one line
architecture: AR-13 (one judgment home: linked_worktree for the sweep, Bad facts for retro) and AR-27 (unknown told) touched; the commit names L-50 and the homes. Twins walked: Bad producer journal.load (n=0 unreadable, n>0 line) -> retro git_word / problems / sessions / cmd_write / missing_list (via sessions); linked_worktree -> linked_kind -> linked_line, can_sweep
ratchets: no ratchet row in the diff; forge_code 6454 -> 6463 (+9) named in the commit, the owner's (L-31); no CI run (no push)
regressions: none found; one behaviour change named: past the budget can_sweep now says `worktrees: not swept -- not judged: not collected: start budget` where the old path compare let the rows fall to `N not swept -- start budget`; both refuse the sweep and both name the budget
class completeness: surface = a judgment re-derived from text or a second source. Axes walked: (c) Bad wording -- retro's four readers moved, the display line `"  " + b` in render stays display; (a) linked/main -- can_sweep moved, take_sweep_lock's `--git-common-dir` reads the lock path, not the judgment; (d) status untracked -- every status call listed above; (e) why to one line -- worktrees_text (first line, 200), linked_line and can_sweep (clip, control characters escaped, 64), take_sweep_lock's why is git_out's `git exit N` or a clipped OSError
probe: 3 runs, cap reached -- M1 retro git_word back to the wording read (`"unreadable file " + GIT in bad`) -> killed; M2 dirty_text without `--untracked-files=normal` -> killed; M3 can_sweep unknown branch dropped and `kind != "linked"` swept -> invalid (old text found 0 times: the three-line old text did not reach the runner intact through the shell). Runner scratchpad/t-2135-r4-3-mut.py (byte copy, sha256 restore) on scratchpad/t-2135-r6-1 (`git archive 1a68556 forge factory/data`); forge 2 has no runner with `--root`, the dispatch allows byte copies. Control in the same copy: 3 passed
failure_class: n/a (no blocker)

## Findings

None blocking, none open. The R5 deviation is judged above as not owed.

## Seam and class notes

S1 The builder's hand-back (similar:, friction:, witness tail) was not attached to this dispatch; the commit message was read, which names R1-R5, forge_code and the tier.
S2 tier: the builder commit names claude-opus-5-5 (the Lead's model); this critic is claude-opus-5-5; the critic's pillar applies.

## Spot-checks

- 8.3 names on this disk: measured (GetShortPathNameW, 42 characters, `TMP5KL~1`), so the R5 row is a real git run here, not the monkeypatch.
- The refusal text of cmd_write is unchanged: journal.py:88's text is `unreadable file <name>`, and the new line prints that Bad.
- J in test_hooks is the module session_start's `import journal` reaches: the unknown assertion passes only through the monkeypatched J.linked_worktree (control green).

## Trail

- Read: dispatch d-2135m.txt; builder dispatch d-2135l.txt; verdict t-2135-b14-start-block-4.md; `git diff e370934 1a68556` (5 files) and the commit message; journal.py Bad, load, git_text, linked_worktree; session_start spent, room, remove_tree, sweep_row, can_sweep, worktrees_text, take_sweep_lock, git_run, git_out, linked_kind, linked_line, compose; test_start_tools block6; retro.py readers of bad.
- `git status --porcelain` empty in the worktree; head 1a68556.
- Control (copy): `3 passed in 6.72s` (test_retro_reads_bad_facts_not_wording, test_sweep_edges, test_block6_unknowns_and_cut).
- M1: `FAILED forge/tests/test_token_tools.py::test_retro_reads_bad_facts_not_wording` / `1 failed in 1.54s` / `outcome: killed`. M2: `FAILED forge/tests/test_start_tools.py::test_block6_unknowns_and_cut - Assert...` / `1 failed in 2.82s` / `outcome: killed`. M3: `outcome: invalid (old text found 0 times)`.
- linked_worktree timing on the main repo: `('main', '') ['0.085', '0.085', '0.093', '0.080', '0.088']`; `_io.DEFAULTS` start_budget_s 30, git_timeout_s 5.
- CRLF: session_start.py and retro.py at 1a68556 have 0 CR (LF before and after).
- DoD re-run (worktree): `python -B -m pytest forge/tests/test_token_tools.py forge/tests/test_hooks.py forge/tests/test_start_tools.py -q -p no:cacheprovider` -> `437 passed in 216.95s (0:03:36)`
