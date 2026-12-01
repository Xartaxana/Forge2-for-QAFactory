# t-2140 critic review: _io.journal routes a linked worktree's line to the main checkout (296f1d8 over ec0cb50)

_io.journal_root / _io.journal: blocker -- a second linked-vs-main judgment beside journal.linked_worktree (L-50); on two measured inputs it disagrees with the one rule and loses a line the base wrote (F1). failure_class: spec (the dispatch prescribed "dirname of the common dir differs from root", in _io.journal only)
test_journal_from_linked_worktree: fit_with_fixes -- row (a) kills the defect (M1 killed); row (b) pins the silent unknown (F2)
Q-a (second judgment): blocker -- answered in F1: the "is it linked" question must go to journal.linked_worktree (lazy import, G1 guarded); only the main checkout's PATH is a separate fact, and it may come from the common dir
Q-b (never raises / misrouting): blocker -- separate-git-dir main checkout and submodule: line lost (F1); a non-str root raises TypeError at base and head alike (F6, pre-existing, no caller passes one)
Q-c (git absent in a linked worktree): fit_with_fixes -- routing back to root is the card's residual (unknown writes on), but journal.py's `worktree not judged:` line is dropped by _io.journal, so the hook tells nothing (F2)
Q-d (red-before by a mutant): answered -- M1 (`root = journal_root(root)` -> `root = root`) killed row [wt-False-True] on a byte copy; control green
DUPLICATION AND CONSISTENCY: fit_with_fixes -- F1 (second git runner beside journal.git_text, journal.py:191; second linked judgment beside journal.linked_worktree, journal.py:203), F3 (timeout 5 beside DEFAULTS["git_timeout_s"], _io.py:42); class note: session_start.git_hooks_text derives main the same way (session_start.py:228-230)
CODE QUALITY: fit -- journal_root 13 lines, nesting 1; no dead branch, no unread result
one road: fit -- no language, project or case reaches the mechanism outside a data row; none found: `grep -ciE "python|pytest|node|java|ruby"` over the diff's added lines -> 1 hit, the `@pytest.mark.parametrize` decorator (positive control: `journal` over the diff -> 20)
VARIETY: fit_with_fixes -- on an unknown (git absent) no block and the line is written, but the unknown is silent at the hook's surface (F2); stops no stage, so not blocking
architecture: AR-14 (one writer per store: the line still goes only through a journal.py, now main's) and AR-27 (an unknown is told) are touched; the commit names neither (F4)
ratchets: none raised (diff +30 lines, no ratchet row touched); forge_code is the owner's (L-31)
hygiene: CRLF kept in both files (blob: every line CR at base and head, 269/269 and 1377/1377)
class completeness: axes walked -- the derivation of "main" from git (journal.linked_worktree, journal.worktree_blocks, session_start.git_hooks_text, session_start.take_sweep_lock), the git runner (journal.git_text, session_start.git_out, _io.genv users), the timeout source (DEFAULTS), every _io.journal caller (budget, dispatch_line, foreign_write, pre_compact, session_start, guard, refuse_git); neighbours in _io.py: is_main_checkout already takes the one rule lazily (the pattern F1 asks for)
probe: 2 runs of 3 (1 invalid: old text did not match because of CRLF; 1 killed), scratch runner on a byte copy (scratchpad/t-2140-r1 = `git archive 296f1d8`); forge 2 has no runner with `--root`, the dispatch allows byte copies

## Findings

F1 -- blocks -- forge/hooks/_io.py:203-215 (journal_root). It judges "linked" as `dirname(git-common-dir) != root`, a second form beside journal.linked_worktree's `git-dir != git-common-dir` (L-50 made that the one home; t-2135 R5 was this class). The two disagree where the common dir's parent is not the checkout. Measured (scratchpad/t-2140-r2 head, t-2140-r4 base with ec0cb50's _io.py and journal.py):
- main checkout made by `git init --separate-git-dir <x>/sepgit.git`: linked_worktree `('main', '')`; base writes `sep/logs/journal/s1.jsonl` (True); head routes to `<x>` (the git dir's parent) and prints `journal not written: <x>\forge\tools\journal.py absent` -- line lost.
- a submodule `sup/mod`: linked_worktree `('main', '')`; base writes `mod/...s1.jsonl` (True); head routes to `sup/.git/modules` -- `journal.py absent`, line lost.
- linked worktree of a bare repo: lost at base (refused, linked) and head (`absent`); the head's text names a path that is no checkout.
- a subdirectory of a main checkout: base lost (`sub\forge\tools\journal.py absent`), head writes into the toplevel. Better, but again a judgment the one rule does not make.
Smallest fix (all in _io.py, the builder's owns): journal_root imports journal lazily the way is_main_checkout does (_io.py:22-31), inside `try/except Exception: return root` (journal() never raises; G1); routes only when `journal.linked_worktree(root, DEFAULTS["git_timeout_s"])[0] == "linked"`; takes the common dir through `journal.git_text(root, ["rev-parse", "--path-format=absolute", "--git-common-dir"], ...)` (the existing runner, which drops GIT_* like genv); and keeps root when `<main>/forge/tools/journal.py` is not a file (journal.py then refuses with its own "linked worktree" door, a truer text than `absent`). Add one row to the same table: a separate-git-dir main checkout -> the line in that checkout (it kills the dirname form). Failure class spec: the dispatch's edges prescribed this comparison and "_io.journal only".

F2 -- fix in this round, not blocking -- forge/hooks/_io.py:232-236 and forge/tests/test_hooks.py:467. With git absent, journal.py prints `worktree not judged: [WinError 2] ...` on stdout and exits 0 (measured, scratchpad/t-2140-r5: the line landed in `wt/logs/journal/s1.jsonl`, `exit 0`); _io.journal reads output only when `r.returncode`, so the hook says nothing and the line sits in the builder's worktree. Row (b) asserts exactly that silence (`"journal not written" not in ...err`). The dispatch asked "behaviour as before, one stderr line"; before is zero lines, so the dispatch contradicts itself (spec), and the builder chose "as before". Smallest fix: on exit 0, relay a stdout line starting `worktree not judged:` to stderr as one line (`journal: worktree not judged: <why>`); row (b) then asserts that line. The write-on direction stays the card's residual (B14 rule 4).

F3 -- fix in this round, not blocking -- forge/hooks/_io.py:209 `timeout=5`: a second source of the git wait beside `DEFAULTS["git_timeout_s"]` (_io.py:42), which session_start reads (session_start.py:46) and limits.json overrides. Fix: `DEFAULTS["git_timeout_s"]` (folded into F1's fix).

F4 -- fix in this round, not blocking -- commit 296f1d8's message names no AR-n. Touched: AR-14 (the journal line still has one writer, journal.py, now the main checkout's copy) and AR-27 (the unknown of row (b) told, F2). Fix: the fix-round commit names both and L-50.

F5 -- fix in this round, not blocking -- forge/tests/test_hooks.py:467 joins two checks with `and` in one assert, so a red does not say whether the worktree file or the stderr check failed; split it when F2 rewrites the row (it then expects a line, not its absence).

F6 -- fix in this round, not blocking -- forge/hooks/_io.py:218-224: the docstring says "Never raises", but `journal(None, ...)` and `journal(5, ...)` raise `TypeError('expected str, bytes or os.PathLike object, ...')` at base and head alike (measured). No caller passes one today (refuse_git and guard test `if root`; budget/foreign_write pass arg_root's str), so this is not the diff's regression, but journal_root is now the first statement. Fix: `if not isinstance(root, (str, os.PathLike))` -> why `no root` before journal_root.

## Seam and class notes
- Callers widened: every _io.journal caller now writes into the main checkout when run from a linked worktree (foreign_write, budget, dispatch_line, pre_compact, session_start, guard), not only pre-push. This matches B14 rule 3 (the journal lives in main); dispatch_line's returned why now reports main's journal.py.
- Sibling outside owns, named with its file: forge/hooks/session_start.py:228-230 (git_hooks_text) derives `main = dirname(common)` the same way; with a separate-git-dir checkout it would read core.hooksPath from the git dir's parent (by reading, not run). The Lead can widen the round or open a node; when F1 lands a helper, git_hooks_text is its second user.
- The main checkout's journal.py, not the worktree's, now writes the line: a branch that changes journal.py's CLI is judged by main's copy. That is the intended B14 direction.

## Spot-checks
- Builder's commit line "journal_root reads git's common dir like journal.linked_worktree (the rule stays one)": not reproduced. linked_worktree compares git-dir with common-dir; journal_root compares the common dir's parent with root, and they part on the F1 inputs (run above).
- Red-before of row (a): re-shown by M1 (below); the builder named no `scratchpad/t-2140-*` folder (`ls -d scratchpad/t-2140*` -> `No such file or directory` before mine; positive control: the same `ls` lists `_io.orig`, `b12` etc. in that folder).
- Q-c premise: journal.py's `linked` prints `worktree not judged` on stdout (journal.py:215-220, read) -- run output above.

## Trail
- Read: dispatch d-2140c.txt, builder dispatch d-2140.txt, `git diff ec0cb50 296f1d8`, _io.py:1-45 and 190-260, journal.py:180-250, session_start.py:222-236 and 570-590, secret_scan.toplevel, pre-push call sites of refuse_git, review t-2135-b14-start-block-4.
- Grep: `git-common-dir|common_dir|dirname(common` over forge .py and git hooks (4 sites: _io.py:208, session_start.py:228 and 577, journal.py:207); `io.journal(|.journal(|refuse_git(` over hooks (13 callers).
- DoD re-run in the worktree: `python -B -m pytest forge/tests/test_hooks.py -q -k journal -p no:cacheprovider` -> `14 passed, 246 deselected in 7.65s`; `git status --porcelain` empty after.
- Control in the byte copy: same command -> `14 passed, 246 deselected in 7.52s`.
- Probe run 1: target `"    root = journal_root(root)\n"` -> `outcome: invalid (old text found 0 times)` (CRLF).
- Probe M1: `root = journal_root(root)` -> `root = root` -> `FAILED forge/tests/test_hooks.py::test_journal_from_linked_worktree[wt-False-True]`, `1 failed, 13 passed`, sha256 before 0eaedc5567eaa269 after 0eaedc5567eaa269, `outcome: killed`.
- Edge runs: scratchpad/t-2140-tools/edges.py (head, t-2140-r2) and edges_base.py (base, t-2140-r4), outputs quoted in F1 and F6.
- Q-c run: `PATH="" python -B journal.py --root wt --event refuse --by t --session s1 --note=n` -> `worktree not judged: [WinError 2] ...`, the line written in `wt\logs\journal\s1.jsonl`, `exit 0`, `m/logs/journal` absent.
- EOL: `git show <rev>:<file> | grep -c $'\r$'` equals `wc -l` for both files at ec0cb50 and 296f1d8.
