# t-2141 code critic: _io.main_checkout proven by git (diff 9a7bd74..196ed9e, spec 20261201-t2140-main-checkout-path)

reviewer tier: claude-opus-5-5 (Opus round re-review: tier and logic)

diff 196ed9e: blocker -- 2 blocking findings (N1 failure_class spec: the contract line "Never raises" is broken by a str root holding NUL, a regression from the base; N2 an unread tool_module result and four bare imports left beside the one helper). The core is right: every table row holds at its named home, 3 of 3 mutants killed, the narrow run is green
Core checkout_of / main_checkout (section 2 head): fit_with_fixes -- one git judgment (linked_worktree once), kind None on steps 1-2, main_checkout = `[1:]`, wait per call. "Never raises" fails on one input: N1
step 1 (no root): fit_with_fixes -- None, 5, "" and bytes give "no root" (row 13). It still admits a str holding NUL and a PathLike whose fspath is bytes: N1
step 2 (tool_module in try, G1 text): fit -- row 10 in-process injection asserts `main checkout not judged: `
step 3 (unknown -> (None, why)): fit -- by trace. Row 9's own main_checkout column has no assert, but a mutant there is equivalent: with git absent the proof call fails too
step 4 (linked candidate = dirname(common), failure -> why): fit -- rows 5, 6, 11-linked
step 5 (proof by exit code, 2-line shape, git dir == common, show-toplevel normpath, linked wrap text): fit -- rows 6 (not under a checkout), 5 and 11-linked (wrap `main checkout not found: <common>: <git>`), 11-bare (exit 128 with stdout, F-b), 2 (top, not root). The 2-line branch has no row: it cannot be reached (rev-parse with two options prints two lines on exit 0), so its mutant is equivalent
journal_root F1 (b): fit -- the code is the spec's bracket, word for word; Mc killed on row 7
git_hooks_text (code as is): fit -- only line 230's comment and the main_checkout answer change
N5 tool_module, six sites (G1 kept): fit_with_fixes -- _io's two sites and session_start's four. is_main_checkout has no except (row 10 asserts ZeroDivisionError); checkout_of keeps its except. The body site discards its result only so that a bare import elsewhere works: N2
N4 flat journal() chain: fit -- one if/elif chain, try inside it, returncode and relay after it at one level; nesting 2. `r` is bound on every branch (the plan-gate note)
row 1: fit -- home test_journal_from_linked_worktree[main-False-main-False], unchanged
row 2: fit -- test_main_checkout_path[2]: (m, ''), line in m, `hooksPath ok, `
row 3: fit -- [3], G2 world (h holds journal.py, in no repository); it replaces [sep-False-sep-False] and test_session_start_git_hooks_separate_git_dir (both deleted; the comment names the new home)
row 4: fit -- [4] uses the parenthesis world (git dir m/sg.git) and the full hooks text (m's file counted, hooksPath wrong from wt). The spec text contradicts itself here: N3
row 4 (normal main): fit -- [wt-False-main-False] and the f3_f4_f6 git_hooks assert are kept, untouched
row 5: fit -- [5]; e holds journal.py (builder's pick, a stronger row: see N3)
row 6: fit -- [6]: `... is not under a checkout`, no line in host, linked door; Ma killed here
row 7: fit -- [7]: (host, ''), line in f, host's hooks
row 8: fit -- [8]: git's line, line in r, `? (fatal: not a git repository`
row 9: fit -- [wt-True-wt-True], unchanged
row 10: fit -- [10]: both injections (monkeypatch of tool_module, plus the broken fixture file via the subprocess); is_main_checkout raises
row 11: fit -- [11]: bare `<jp> absent`, worktree linked door, both None
row 12: fit -- [12]: (mod, ''), line in mod only
row 13: fit_with_fixes -- test_journal_root_not_a_path gets "" and the main_checkout assert. NUL and bytes-PathLike rows are missing: N1
builder F1 (row 4 world text vs row 3 after G2): settled -- the builder's reading is right; it is a spec-text fix (N3)
builder F2 (never raises, bytes PathLike): confirmed and widened -- a NUL str makes main_checkout AND journal() raise ValueError (a regression); a bytes PathLike makes journal() raise TypeError (the base does too): N1
builder F3 (journal_root's git calls before the session-id check): settled, not a finding -- same output, it is the spec's N4 form, and it costs 179 ms per call only on the "no session id" refusal (measured, trail)
builder deviation (row 5's e holds journal.py): fit -- the spec leaves it silent and the pick is the strong side: by trace, the base's dirname form routes the line into e, so the journal column kills the base. The spec should name it: N3
tests: fit -- every expected value is sourced (`expected from: spec ... section 3`), one row per behaviour, no duplicates, one parameterised table, the world built once per row. The 10 new rows take about 14 s locally (durations: 1.2-2.9 s each). Killing power: 3 of 3 mutants killed
DUPLICATION AND CONSISTENCY: fit_with_fixes -- path_given has one copy (`isinstance(root, (str, os.PathLike))` over forge/hooks and forge/tools: only _io.py:211, which is the positive control). The git runner and the linked rule are reused from journal.py. Bare imports that lean on tool_module's sys.path side effect: N2. Analog outside owns: forge/hooks/dispatch_line.py load_roles loads forge/tools/dispatch.py by path, a third form of the lazy tools import (proposal below). Tokenizer and refusal-text builder are not touched; the path resolver is the subject itself
CODE QUALITY: blocker -- N2 (an unread result, session_start.py:784). checkout_of is 33 lines with nesting 2; world() in the tests is 44 lines with nesting 1; journal() has nesting 2
one road: fit -- forge-side hook helper; no language, project or case reaches it; no exclusion row; G6 stays a named residual (section 6)
VARIETY: fit_with_fixes -- unknown, a failed proof and a broken module each give (None, why), the root is kept, and journal.py's door tells. The one exception is a root git_text cannot pass to subprocess: it raises instead of giving (None, why) (N1)
architecture: fit -- the commit names AR-14, AR-27, AR-28 and L-50, the ones the diff touches. Producers and readers: main_checkout -> git_hooks_text (rows 2-8, 10-12) and checkout_of -> journal_root -> journal (12 callers, contract kept). is_main_checkout -> foreign_write and pre-push: the body swap is checked by test_main_checkout_rule (green in the -k run). No reader is starved
mechanical layer: the builder's hand-back (red-before, witness tail, forge_code line) is not in my given; the Lead holds it. Ratchets and CI are not read: the branch is not pushed, so it has no CI run
class completeness: walked the root input surface (None, 5, "", bytes, a bytes PathLike, NUL str, a plain non-repo dir); the git dir's place (rows 3-6, 11, 12); every kind of linked_worktree; module failure (row 10); the lazy-import class across forge/hooks (tool_module, bare `import journal|worklist`, the by-path load in dispatch_line); the session-order neighbour (F3)
probe: 3 mutants on a byte copy (git archive 196ed9e -> scratchpad/t-2141-r2), runner scratchpad/t-2141-r1/mut.py (byte copy, replace, narrow -k, restore, sha256 compare). Control: the same narrow run in that copy, 35 passed. Ma killed, Mb killed, Mc killed; no restore-mismatch

## Findings

N1 -- blocks -- failure_class spec -- forge/hooks/_io.py:209-211 (path_given) and :214-246 (checkout_of). Spec section 2 says "Never raises", and section 1's direction of error says "on any doubt main_checkout answers (None, why)". Step 1 admits any non-empty str or PathLike, and git_text catches only OSError and SubprocessError (journal.py git_text). Measured with scratchpad/t-2141-r1/f2.py, head vs base:
- `tmp + "\x00x"`: head main_checkout -> RAISES ValueError: embedded null character; head journal() -> RAISES ValueError. Base main_checkout -> `(None, "main checkout not judged: ValueError('embedded null character')")`; base journal -> `...journal.py absent`. This is a regression in both functions, and git_hooks_text inherits the raise.
- a PathLike whose fspath is bytes: head journal() -> RAISES TypeError: Can't mix strings and bytes (holds(root) in journal_root); the base raises the same (pre-existing, same surface, F6 class "never a raise").
- controls: plain tmp dir -> (None, git's line) and `<jp> absent`; bytes -> "no root" (both versions).
Surface: the root input (what path_given admits vs what subprocess and os.path take). Neighbours walked: empty, non-path, bytes, non-repo dir: all fine.
Smallest fix: path_given admits only a str fspath, non-empty, with no NUL: `p = os.fspath(root) if isinstance(root, (str, os.PathLike)) else None; return isinstance(p, str) and bool(p) and "\x00" not in p`. Add `"a\x00b"` and a bytes-fspath PathLike to test_journal_root_not_a_path's parametrize (each -> "no root" from both functions). The spec edit is the Lead's: step 1 and row 13 name the two inputs. This round.

N2 -- fix before merge -- forge/hooks/session_start.py:784 (body) calls `HIO.tool_module("journal")` and discards the result. It does so only because write_session_env (:764) keeps a bare `import journal`. The same lean on another site's sys.path side effect sits at :314 (worktree_blocks), :421 (takes, worklist) and :705 (linked_kind): each works only because an earlier call put forge/tools on the path. Failure scenario: a reorder of body (write_session_env before line 784), or a direct call of these functions with forge/tools not yet on sys.path, gives ModuleNotFoundError. That defeats N5's one-helper aim. Smallest fix: each of :314, :421, :705, :764 becomes `<name> = HIO.tool_module("<name>")`, and :784 is dropped. The behaviour is equal: each line is inside its caller's existing except, and the module object is cached.

N3 -- fix in this round, not blocking the code -- spec 20261201-t2140-main-checkout-path section 3 rows 4 and 5 (owner: the Lead, spec author). Row 4 says "linked worktree of row 3's world (git dir `m/sg.git`)". After G2, row 3's world has its git dir in `h/sg.git`, and a linked worktree of THAT world is row 5's case (candidate h is in no repository). The parenthesis and the invariant column ("candidate's git dir == common") are the intended world, and the builder built that one. Row 5 is silent on whether e holds journal.py; the builder put one there, which makes the row kill the base's dirname form. Smallest fix: row 4 reads "a main `m` with git dir `m/sg.git`, and its linked worktree", and row 5 adds "e holds forge/tools/journal.py".

## Seam and class notes
- Proposal t-2141-a1 (owner: the Lead, forge hooks): forge/hooks/dispatch_line.py load_roles loads forge/tools/dispatch.py through spec_from_file_location under its own name, a third lazy-import form outside tool_module. It is outside this node's owns; either widen the N2 round or open a node. Whether a fresh load is wanted there is the owner's call: its comment says "as dispatch.py loads budget.py".
- Short stem: `-k test_main_checkout_path` also selects foreign_write's test_main_checkout_path_case_reaches_git (seen in the mutant runs). It is harmless, and the spec's readers line names it.
- G6 (a non-bare separate git dir named `.git`) stays section 6's named residual, with no row, as decided.

## Spot-checks
- Six tool_module sites: `grep tool_module forge/hooks/*.py` -> _io.py:36, :223; session_start.py:470, :589, :718, :784. Positive control: the definition at _io.py:23 is found by the same grep.
- Bare tools imports left: the same grep over `import journal|import worklist` -> session_start.py:314, :421, :705, :764 (N2).
- F3 cost: journal(t-2141 tree, session None) x5 -> head `{'no session id'} 179 ms per call`, base `{'no session id'} 0 ms per call`.
- journal.py and hio.py are unchanged between base and head: `git diff --quiet 9a7bd74 196ed9e -- forge/tools/journal.py forge/hooks/hio.py` -> exit 0.
- EOL: `git ls-files --eol` shows i/lf on all three files, the same as the base.

## Trail
- Read: dispatches d-2141c and d-2141; spec (whole); plan review t-2140-main-checkout-plan (whole); review-2 grep N1-N5; `git diff 9a7bd74 196ed9e` (whole); journal.py git_text, linked_worktree; session_start.py git_hooks_text, worktree_blocks, takes, linked_kind, write_session_env, body; dispatch_line.py load_roles; commit 196ed9e message.
- `git status --porcelain` in the worktree: empty before the probes and before this file.
- Narrow run (DoD) in the worktree: `python -B -m pytest forge/tests/test_hooks.py -q -k 'journal or git_hooks or main_checkout' -p no:cacheprovider` -> `35 passed, 238 deselected in 33.62s`.
- Control in the copy with --durations: `35 passed, 238 deselected in 32.65s`; rows [12] 2.87 s, [11] 1.97 s, [4] 1.67 s, [6] 1.51 s, [5] 1.31 s, [2] 1.26 s, [3] 1.23 s.
- Ma `if common is not None and os.path.normcase` -> `if False and os.path.normcase`, -k test_main_checkout_path: `FAILED ...test_main_checkout_path[6] - AssertionError` (answer `...\host`), `outcome: killed`.
- Mc `and (kind == "linked" or not holds(root)) else root` -> `else root` (F1 (a)): `FAILED ...test_main_checkout_path[7]` `assert ['host'] == ['f']`, `outcome: killed`.
- Mb path_given without `and bool(os.fspath(root))`, -k test_journal_root_not_a_path: `FAILED ...test_journal_root_not_a_path[]` `assert (None == 'no root')` (the line was WRITTEN into the cwd copy's journal: F-e is live), `outcome: killed`.
- f2.py, head: `nul str main_checkout -> RAISES ValueError: embedded null character`, `nul str journal -> RAISES ValueError`, `bytes PathLike journal -> RAISES TypeError: Can't mix strings and bytes in path components`; base (scratchpad/t-2141-r1/base, `git show 9a7bd74:` files): `nul str main_checkout -> (None, "main checkout not judged: ValueError('embedded null character')")`, `nul str journal -> '...journal.py absent'`, `bytes PathLike journal -> RAISES TypeError`.
