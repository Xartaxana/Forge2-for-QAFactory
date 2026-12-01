# t-2127 critic re-review: card B17 part 2, fix round 1 (0f709cc on review 1's commit 06fc911)

verdict: blocker -- 1 blocking finding (N1: run_steps, the sibling of F1 in the same file, still passes an unknown step kind); F1-F9 all fixed; N2, N3 fix before merge, not blocking; failure_class: recon (review 1's class walk for F1 grepped `policy ==` and missed the `kind ==` reader, and the builder followed that walk)
reviewed: `git diff 06fc911..0f709cc` (10 files) against review 1's F1-F9 (forge/specs/reviews/t-2127-b17-rest-part2.md); earlier commits not re-judged except where F1's class reaches them

## Verdict lines (F1-F9)

- F1: fixed: `_io.py` guard, `if policy != "warn": return code`, and the printed word `refused` for every policy but `warn`; row `test_guard_policies` `("refuse", "Refuse", "") -> [2, 2, 2]`; M3 killed. Class not complete: N1
- F2: fixed: `_io.arg_root` gives the guard the body's `--root` in budget.py, foreign_write.py, pre_compact.py (dispatch_line.py too, F3). No row holds it (N2, M5 survived); a missing `--root` value prints argparse's error twice (N3)
- F3: fixed: codex_hook.py passes `ROOT` (the same root its body hands to budget.body and foreign_write.body); dispatch_line.py passes `arg_root(<its run_root default>, argv)`
- F4: fixed: pre-push `parse` returns `(ok, bad, act)`, and `body` and `step_body` both read the one filter; no other `parse(` caller (grep over forge/tests and forge/hooks/git: 3 hits, all in pre-push); live P1/P2 below
- F5: fixed: test_token_tools.py `odd` row asserts `"## open tasks\nno journal lines"`; M4 (`if not found` -> `if not entries`) killed
- F6: fixed: test_hooks.py `test_sweep_edges` times the lock-busy `sweep`, `< 5` s against LOCK_WAIT_S 10 (traced: `take_lock(..., 0)` -> `take_lock(...)` waits 10 s and fails the bound; not run, mutant cap)
- F7: fixed: the `fw.SHELLS is bd.SHELLS` conjunct and `import budget as bd` cut; `fw` is still read by the file's other rows
- F8: fixed: card B17's cost line (part9, B16 (b)) now names the second range walk with review 1's numbers and its carrier (t-2127 F8). It was placed in the card rather than next to STEP, which is the carrier B16 (b) gives cost lines. Seam note: the spec file is not on the card's owns line, and I cannot see the fix dispatch's owns, so the Lead judges whether that edit was owned
- F9: fixed: the commit body names AR-14, AR-27, AR-28

## Other verdict lines

- tests (Q5): fit_with_fixes -- N2. The three new assertions are rows at a door with no duplicates: guard table widened in place, one snapshot word, one time bound. No red-before owed: F1 was a defect item, and its row fails on the reverted text (M3: `assert [2, 0, 0] == ...`)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- N3. `arg_root` (`_io.py`) is a second `--root` parser next to `run_root` (`_io.py`) and pre_compact's `run`, with the same argparse shape and the same default written again on each hook's main line (grep `dirname(os.path.dirname(HERE))` over forge/hooks/*.py: 9 hits, the positive control for the shape). It gives the same answer on every input I walked (`--root D`, `--root=D`, none, `--ro D` abbreviation, `--root=` -> `""`, unknown extra args): the guard needs the root before the body runs, so a second read is fair. The cost is the doubled message (N3). F4 removed the old copy
- CODE QUALITY: fit_with_fixes -- N3 (the docstring claims more than the body does); `arg_root` is 10 lines, nesting 1; no dead branch
- ONE ROAD: fit -- no language, project or host branch is added; the change is a policy word and a root argument
- VARIETY: blocker -- N1 (unknown step kind -> silent pass, counted as a check). Unknown guard policy -> refuse (fixed); a bad `--root` -> default for the guard while the body prints its line and exits 0 (warn hooks never block); `--root=` -> `""` -> the guard writes no `hook_failed` while the body runs on cwd (pre-existing body behaviour from before this diff; the guard errs toward writing nothing, the exit stays 0)
- ARCHITECTURE: blocker -- AR-27 (an unknown never reads as pass) is broken by N1. The run_steps docstring itself cites AR-27 for the warn branch; AR-14 and AR-28 are unchanged; twins: guard root <-> body root now come from the same argv (F2)
- ratchets: no ratchet row in the diff. CI not readable: `gh run list --branch w/t-2127` printed nothing. Crap with coverage (limit 20) stays the Lead's CI read; `arg_root` has complexity 2, so it scores at most 6 with zero coverage
- class completeness: F1's class (a policy word other than the exact safe one reads as pass) walked over every reader of a policy or kind word in forge/hooks: guard `policy` (fixed), run_steps `kind == "refuse"` (N1), run_steps `kind == "warn"` (safe: a non-warn kind falls through to the refuse arm once N1 is fixed); callers today pass only the literals `refuse`/`warn` (pre-push, pre-commit plans), so both defects are latent in the same way. F2/F3 walked over all 9 `guard(` callers: the 5 warn hooks with a root now pass it; session_start resolves its root itself; the 3 refuse callers journal through refuse_git
- hygiene: all 10 blobs LF before and after (CR count 0 -> 0 per `git cat-file -p`); pre-push mode 100755 kept
- probe: 3 mutants (cap): M3 killed, M4 killed, M5 survived; live P1/P2 on a temp clone

## Findings

N1 (BLOCKS) `forge/hooks/_io.py` run_steps, `if kind == "refuse" and code != 0:` (from part 1, f5c7ac1, in this node's own file and the same B17 (a)/(b) policy pair as F1). A step whose kind is not exactly `refuse` or `warn` and that exits non-zero is counted as a passed check. Input (measured in the clone, fake `run` returning exit 1, text `step says no`): kind `refuse` -> `(1, ['step says no'])`; `Refuse` -> `(0, ['gates: ok (1 checks)'])`; `""` -> `(0, ['gates: ok (1 checks)'])`; `warn` -> named as did not run. A refused push passes and is reported as checked, which is worse than F1. Smallest fix: `if kind != "warn" and code != 0:`, plus one row in `test_run_steps_order_code_and_names`: `run_steps([("r", py("import sys;sys.exit(3)"), "Refuse", 20)], "", [])[0] == 3`.

N2 (fix before merge, not blocking) the F2 fix has no row: M5 (`return ap.parse_known_args(argv)[0].root` -> `return default_root`) survived `test_hooks.py` + `test_start_tools.py` (253 passed). Reverting F2 entirely would also pass. Smallest fix: one assertion in `test_guard_policies`: `[hio.io.arg_root("d", a) for a in (["--root", "D"], ["--root=D"], [], ["--root"])] == ["D", "D", "d", "d"]`.

N3 (fix before merge, not blocking) `_io.py` arg_root docstring: "A bad argument gives the default; the body reports it". The helper reports it too: `echo '{}' | python -B forge/hooks/budget.py --root` prints `usage: budget.py [--root ROOT]` / `error: argument --root: expected one argument` from arg_root, then the same pair again from run_root, then `budget not checked: bad arguments (usage: --root D)`. Smallest fix: make arg_root quiet so the docstring is true: `ap.error = lambda m: sys.exit(2)` before the parse (the existing `except SystemExit` returns the default).

## Seam and class notes

- dispatch_line.py and codex_hook.py are not on the card's owns line. Review 1's F3 asked for them, and each change is one argument on the main line, nothing reordered.
- t-2128 shares no file with this diff.

## Spot-checks

- P1 (pre-push refusal still refuses after F4), temp clone with a local bare `origin`: a commit with a private-key header, then an empty commit whose message carries an owner-word line, `git push origin probe-x` -> `pre-push: refused: secret: 1d1c737c393b leak.txt:1 row private-key-header (...)`, exit 1, 68.7 s (a new branch walks the full history twice, F8). `git ls-remote origin probe-x` printed nothing. Before that, the tip without an owner-word line -> `refused: push to remote origin (...), not origin: tip commit 1d1c737c393b lacks an owner-word line`, exit 1.
- P2 (a delete goes through the one filter): `git push origin :refs/heads/del-me` -> `gates: ok (4 checks)`, ci dropped (4 of 5 steps), branch deleted, exit 0.
- arg_root, called directly: `['--root','D']` -> `'D'`; `['--root=D']` -> `'D'`; `[]` -> `'dflt'`; `['--root']` -> `'dflt'` (with the argparse error line); `['--ro','D']` -> `'D'`; `['--root','D','--timeout-s','x']` -> `'D'`; `['--root=']` -> `''`.

## Probe

There is no runner with `--root` (tool: none yet). I used a disposable `git clone --no-hardlinks` of the worktree at 0f709cc with origin removed, and a scratchpad script `mut2127r.py` that takes a byte copy, makes one exact replace (old text must occur once), runs pytest, restores the bytes and compares sha256. `git status --porcelain` printed nothing before the first mutant. Controls in the clone: `test_token_tools.py -k test_snapshot` `7 passed, 151 deselected in 5.73s`; `test_hooks.py` `252 passed in 162.11s`.

- M3 guard policy (`_io.py`): `if policy != "warn":` -> `if policy == "refuse":` (F1 reverted), `-k guard_policies` -> killed: `FAILED test_guard_policies - assert [2, 0, 0] == [...`, sha256 06dd517990784e83 both sides
- M4 F5 (`snapshot.py`): `if not found else` -> `if not entries else`, `-k test_snapshot` -> killed: `FAILED test_snapshot[False-None-False-odd-words6]`, sha256 f57140239ea6d77b both sides
- M5 arg_root (`_io.py`): `return ap.parse_known_args(argv)[0].root` -> `return default_root`, `test_hooks.py test_start_tools.py` -> survived: `253 passed in 134.15s`, sha256 06dd517990784e83 both sides (N2)

No kill was an import or collection error. `git status --porcelain` in the clone printed nothing after the mutants. My `--root=` probe of pre_compact wrote one snapshot into the clone's cwd, and I deleted it by hand.

## Trail

- Read: dispatch d-2127r.txt; review 1 (whole); `git diff 06fc911..0f709cc` and the commit body; `_io.py` run_steps, guard, journal, arg_root, run_root; pre_compact.py run and main; codex_hook.py (whole); the main lines of budget, foreign_write and dispatch_line; snapshot.py `opened`; test_token_tools.py test_snapshot; test_hooks.py run_steps rows.
- `python -B -m pytest forge/tests/test_hooks.py forge/tests/test_token_tools.py forge/tests/test_start_tools.py -q` in the worktree (status clean): `411 passed in 180.20s (0:03:00)`.
- `git log -S'kind == "refuse"' -- forge/hooks/_io.py`: `f5c7ac1 B17 rest: ... run_steps/write_output ... (t-2124)`, an ancestor of 57f19b5.
- Builder report not in the dispatch: its `similar:` / `friction:` lines cannot be checked. The F5 mutant the builder did not run was run here (M4).
