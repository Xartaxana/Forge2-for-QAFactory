# t-2134 critic: card B14 rule 3 (main-checkout rule) and PRE-PUSH, commit 2ccc559 on w/t-2134

verdict: blocker -- 6 blocking findings (F1-F6), 2 to fix in the same round (F7, F8); failure_class: capability
reviewed: `git diff origin/main...HEAD` (fa38d6f..2ccc559: foreign_write.py, git/pre-push, test_hooks.py) against card B14 rule 3 and its PRE-PUSH part, keys K9, K12, K13, K14, K15, K18; D-4 (wl-23) read: it amends rule 1, not rule 3

## Verdict lines

- foreign_write.py main-checkout rule (K9, K12-K15): blocker -- F1, F5, F6; F4 shared with pre-push
- git/pre-push dirty main checkout (K18): blocker -- F1, F2, F3, F4
- test_hooks.py rows: blocker -- M2 and M3 survived (F6, F3); F7
- tests: blocker -- killing power M1 killed, M2 survived, M3 survived; every new block cites its source (card B14 rule 3, K9-K15, K18, t-1966 F1/F2/F8); one table (ROWS) plus 3 K-rows and 1 K18 row, one module world (`mr`); no duplicate row (the 29 ROWS commands are pairwise different); budget: `-k main_checkout_rule` 2-6 s, `-k pre_push_dirty_main` 8 s
- DUPLICATION AND CONSISTENCY: blocker -- F4 (main-checkout test twice in the diff, a third copy in words.py), F5 (a second -C resolver beside git_chain); the walker is one (walk() now feeds targets() and the rule: reuse, good); git runner is ss.git (reuse); refusal text: pre-push refuses through HIO.refuse_git via step_body (reuse), foreign_write prints in its own established refusal form
- CODE QUALITY: blocker -- F2 (a result read twice at different times, the printed line can lie), F3 (a docstring that claims more than the body does); no new function over 60 lines or 3 nesting levels (main_refusal 22 lines, ci_clean 17, main_rule 13)
- ONE ROAD: fit -- no language, project or case name reaches a shared mechanism; the rule keys on git subcommands, the mechanism's own domain; no exclusion, `unchanged` or `not supported` row added; universality.py output not read: no CI run exists (branch not pushed, a dispatch non-goal)
- VARIETY: blocker -- F1: a git config value makes an unknown read as clean (silent default). The other unknowns refuse with a door: status unreadable -> (a) with STATUS_DOOR; rev-parse failing -> judged as main naming git's error; pre-push git failure -> DOORS["git"]; temp worktree not makeable -> "retry, or push from a clean tree"
- ARCHITECTURE: AR-27 named, broken by F1; AR-14 named and held (journal only through HIO.journal); AR-9 touched (new refusals with doors in both hooks) but not named -> F8; AR-20: forge_code 5979 -> 6081 over the 6000 ceiling, no ceiling row changed in the diff, the raise named and waiting for the owner (L-31). No line is padding; the F4/F5 folds remove about 10 counted lines (pre-push is not counted: budgets.json counts `forge/hooks/**/*.py`)
- class completeness: surfaces walked: git's own config (showUntrackedFiles hit; submodule ignore config named in F1; ignored files excluded, as the card says); path case (cd base, -C chain, broad() isdir); the second-read time window (in place vs temp, line vs judgement); step output channel (judged line, leftover line); twins (each producer of the main test, each reader of the status count); door per letter (a, b, c, status, worktree)
- probe: 3 runs (cap): M1 killed, M2 survived, M3 survived (Probe section)

## Findings

F1 (blocks; foreign_write.py:541, git/pre-push:174). The card counts "any path (untracked included, ignored excluded)". Both reads call bare `git status --porcelain`, which obeys `status.showUntrackedFiles`. Probe P1, temporary repo with untracked u.txt: by default `git clean -fd` is refused (a) and dirty_here is 1. After `git config status.showUntrackedFiles no`: main_rule returns None, dirty_here is 0, and `git clean -n -d` prints `Would remove u.txt`. The irreversible loss the invariant forbids passes, and pre-push judges the dirty tree in place. Surface: git config read by status. Neighbour: `submodule.<name>.ignore` / `diff.ignoreSubmodules` hide a dirty submodule the same way (by git's documentation, not run: this repository has no submodule). Smallest fix: `status --porcelain --untracked-files=normal --ignore-submodules=none` in the one status call (one call once F4 folds the twins), plus a row in the existing world: set the config on `mr` while u.txt is present and assert `git clean -fd` still gives "a".

F2 (blocks; git/pre-push:262 and :205). The tree is chosen by step_ci's dirty_here read in the step process. body then reads dirty_here a second time, after run_steps, to print the line. Probe P3 "clean" (the ci stub writes late.txt into its own tree, standing for another session writing during a multi-minute ci.py): the push was judged in place (late.txt sits in the main checkout), yet stdout says `judged: pushed head 41de324c... in a clean checkout (1 dirty paths here not judged)`. The inverse case (dirty at the step, clean at body) prints no line. Both answer the Lead's residual (4). Smallest fix: the line comes from the read that chose the tree. Either body reads dirty_here once before run_steps and gives the count to the ci step, or the ci step's own line reaches the output on green. run_steps keeps a passing step's text only for WARN lines (_io.py run_steps), so the channel is the builder's choice, named in the fix. Then judged_lines and the duplicated `sorted({f[1] for f in act})` (:180, :206) collapse into one.

F3 (blocks; git/pre-push:184-201). ci_clean's docstring says "a leftover is B17's sweep, told on stderr". That stderr belongs to the step process, and run_steps discards a passing refuse step's text, so on a green push the leftover is never told. Probe P3 "dirty" (the ci stub leaves an untracked file in the temporary worktree): exit 0, `git worktree list` shows 2 worktrees, and the output has no `temporary worktree left` line. Mutant M3 (`worktree remove --force`) survived, so "removed without force" has no row. Smallest fix: the same channel as F2 for the leftover line. Add a row to test_pre_push_dirty_main_judges_a_clean_head: a stub variant that writes into its tree -> the worktree is left and the line is in the output (this kills M3).

F4 (blocks; foreign_write.py:532-536, git/pre-push:168-172). The same main-checkout test is written twice (rev-parse `--path-format=absolute --git-dir --git-common-dir`, normcase compare). The builder names this as residual (3). Both files are in this node's owns, so by W-227 they fold in this round. Smallest fix: one function in foreign_write.py (e.g. `main_checkout(tree)` raising ss.Cannot), imported by pre-push, which already puts forge/hooks on sys.path. A home in _io.py instead needs the Lead to widen owns. Analog outside owns: `forge/tools/words.py` linked_worktree (read by worklist.py locked), with the tools' card-sanctioned error direction (`worktree not judged`). Its convergence is the Lead's to place, named here with its file.

F5 (blocks; foreign_write.py:515-522, :71, :387-390). target_tree walks the -C chain again beside git_chain (:256; git_writes' docstring calls it "The ONE target-tree resolver"). The only reason is that git_chain's tree is case-folded by norm. The fold still reaches the rule through walk's base after `cd`: `walk('cd /Home/Main && git stash', '/x')` yields base `/home/main`, while an input cwd `/X/Y` keeps its case. On a case-sensitive filesystem, `cd /Home/Main && git add forge/` makes broad()'s isdir False, so (c) passes (false green). `git stash` there makes rev-parse fail and the call is refused naming git's error. I traced this, I did not run it: this machine is Windows, where it is harmless. CI is ubuntu-latest with lowercase tmp paths, so the rows stay green there. This is the builder's residual (2), to fix in this round. Smallest fix: a no-fold form of norm for bases (new_cwd, git_chain's tree), folding only where targets are compared to roots. target_tree then becomes git_chain's (tree, index).

F6 (blocks; test_hooks.py ROWS). Mutant M2 dropped restore_letter's `and not any(a in ("--worktree", "-W") ...)` and survived. The card says "`restore --staged` without `--worktree`/`-W` passes", so `restore --staged -W .` on a dirty tree must refuse, and no row says so. Smallest fix: one tuple, `("git restore --staged --worktree .", "a")`.

F7 (fix in this round, not blocking alone; test_hooks.py test_main_checkout_refusal_text, last assert). `len(...) <= 300` pins MAIN_DOORS text to a constant copied from journal.py NOTE_MAX. That is a pin on script source, not a behaviour at a door. Cut it. Or, if the Lead wants it guarded, assert the refuse line was written to the fixture journal (a session id journal.py accepts).

F8 (fix in this round, not blocking alone; commit 2ccc559 body `invariants:`). AR-9 is touched (every new refusal names a door; checked by test_main_checkout_refusal_text and probe P1) but not named. Name it in the fix commit.

## The builder's named residuals and deviations (dispatch edges 1-5)

1. `git commit -m x a.py` refused: not a finding. The card says "`git commit` without a `--` path list (`-a` included) -> refused". The dispatch's premise "the card refuses only a commit without paths" is not the card's text. The literal form is the safe direction. Reading paths without `--` needs commit's value-option arity, and a missing option reads its value as a path and passes. P2: `git commit -C HEAD` is refused (c) now; a positional reading without `-C` in the arity list would take HEAD as a path and commit every staged file of another session. A refusal costs one retry, and the door prints the exact form. Passing `git commit <msg> <file>` is a card change, which is the Architect's or the owner's; this is a proposal only.
2. Lowercase base after cd: F5.
3. The main test copied twice: F4.
4. The judged line: printed once per path (stdout on green, inside the step's refusal text on red; P3). The defect is the second read: F2.
5. Fixture changes stay true tests. leaky's c1 now tracks the ci stub because mkroot's untracked files make every leaky push go the temp-worktree road. CI_MARK keeps `ran` observable. No leaky row uses ci-exit, so no red path is lost. The dirty_here=0 stubs sit in rows whose root is mocked git (steps fixture, test_pre_push_lines). The real dirty_here is exercised by the K18 row.

## Seam and class notes

- test_hooks.py edits are localized (CI stub, leaky c1, push(), the steps fixture line, test_pre_push_lines line, rows appended at the end). test_session_start_open is untouched, so t-2135's three strings stay its own edit.
- foreign_write: main_rule runs before load_roots, so the rule works with or without the roots file; pane_road stays first. Additive.
- Fix round order: F4 (one main test, one status call) before F1, so the status flags land once; F2 and F3 share one output channel.

## Spot-checks

- Spec keys: K9 (5 refused dirty, 4 pass, the same 5 pass clean, worktree all pass), K12, K13, K14 (-C both ways, subshell, -C chain last wins), K15 (junk index: (a) STATUS_DOOR with git's error, (b)/(c) as usual; absent tree judged as main naming the error), K18 (clean in place, dirty in a removed temp worktree with the exact line, not makeable -> "worktree") each have rows and pass. Gaps: F6, F3.
- forge_code 6081: recounted, nonblank lines of `forge/tools/**/*.py` + `forge/hooks/**/*.py` = 6081; foreign_write.py 404 -> 506 nonblank.
- Negative claims with positive controls: `git-common-dir|linked worktree` over forge/*.py found the new foreign_write line (control) plus words.py, worklist.py and session_start.py (F4's analog). "pre-push is not counted": budgets.json `forge_code` paths read.
- Commit message: ASCII only (read); file modes kept (pre-push 100755); index EOL LF before and after.

## Probe

The runner is the scratchpad `mut2127r.py` (byte copy, one exact replace, pytest, byte restore, sha256), called by Bash with `--root C:/QAFactory/forge2-wt/t-2134` after the hand-back. `git status --porcelain` printed nothing before M1 and after M3. Control in the same tree: `python -B -m pytest forge/tests/test_hooks.py -q -k 'main_checkout or pre_push or foreign'` -> `69 passed, 187 deselected in 37.96s`.
- M1 foreign_write.py `dirs[0] != dirs[1]` -> `==` (worktree test inverted), `-k main_checkout_rule` -> `FAILED forge/tests/test_hooks.py::test_main_checkout_rule - AssertionError`, `1 failed, 255 deselected in 2.19s`, sha256 b0a0da35ced16d0c both sides: killed
- M2 foreign_write.py restore_letter `-W` clause dropped, `-k main_checkout_rule` -> `1 passed, 255 deselected in 5.70s`, sha256 b0a0da35ced16d0c both sides: survived (F6)
- M3 pre-push `worktree remove` -> `worktree remove --force`, `-k pre_push_dirty_main` -> `1 passed, 255 deselected in 8.30s`, sha256 378b7cc70d82e270 both sides: survived (F3; not equivalent: it differs once ci leaves a file)

## Trail

- Read: dispatch d-2134c, builder dispatch d-t-2134, commit message msg-2134, card B14 copy (b14.md), architect queue section wl-23, the whole diff; foreign_write.py norm, positional, git_chain, git_writes, parse, walk/targets, judge, the new block, body; pre-push dirty_here..step_ci, run_ci, body, step_body; _io.py run_steps and journal; secret_scan.py git/Cannot; journal.py NOTE_MAX; words.py linked_worktree; worklist.py locked; session_start.py git_out uses; ci.py head, forge/ci-jobs.json, budgets.json, .github/workflows/ci.yml runs-on.
- Probes P1-P3: scratchpad p2134.py on temporary repositories under %TEMP% (the hooks imported read-only from the worktree; no real remote). Output:
  `P1 default: clean -fd -> ('git clean -fd', 'a', 'make a byte copy or commit first; ...', '') | dirty_here 1`
  `P1 showUntrackedFiles=no: clean -fd -> None | dirty_here 0 | git clean -n -d says: Would remove u.txt`
  `P2 git commit -m x a.py -> c` / `P2 git commit -C HEAD -> c` / `P2 git commit -m x -- a.py -> 0`
  `P3 clean: exit 0; late.txt in main: True; worktrees: 1` / `out: gates: ok (5 checks) | judged: pushed head 41de324c... in a clean checkout (1 dirty paths here not judged)`
  `P3 dirty: exit 0; late.txt in main: False; worktrees: 2` / `out: gates: ok (5 checks) | judged: pushed head 3c3b1b85... in a clean checkout (1 dirty paths here not judged)`
  The worktree P3 left (`forge-prepush-kdax3gnr/wt`) and the temp repos are removed.
- Case fold: `walk('cd /Home/Main && git stash','/x')` bases `['/x', '/home/main']`; `walk('( cd /Home/Main && git stash )','/X/Y')` bases `['/X/Y', '/home/main']`.
- CI run: none (branch not pushed; dispatch non-goal), so the ratchets are unread.
