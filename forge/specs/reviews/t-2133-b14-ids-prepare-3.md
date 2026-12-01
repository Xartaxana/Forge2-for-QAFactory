# t-2133 critic re-review 3: B14 fix round 2 (607b235 over 6e5544b)

verdict: fit_with_fixes -- 0 blocking; N1 (the blocker) fixed, N2-N7 fixed; one new fix before merge (N8, a dead filter in held_by)

## Verdict lines

- N1 owns held across re-prepares: fit -- held_by unions the owns of every prepare line of a live task, a close of that task resets them; row (critic re-prepare r.md, then `new a` -> `owns held: t-9@s1`) red at base, m1 (the reset dropped) killed
- N2 no reopening after any accept: fit -- vet_launch refuses prepare and dispatch when any `accept` line names the task; the late-reject loop in test_prepare_then_dispatch_flow red at base (`t-9 is closed: prepare it first`, not the accept refusal)
- N3 longest base wins: fit -- `max(..., key=len(abspath))`; the param row `m/.claude/worktrees/w1` red at base (`"owns": [".claude/worktrees/w1/forge/x.py"]`)
- N4 worktrees not read, said once, one git call per new: fit -- printed on OSError and on any non-"not a git repository" failure; bases read once in prepared and passed to check; row red at base (count 0), m2 (check reads the bases again) killed (count 2)
- N5 no session id told with its door: fit -- the hook checks the payload's session_id before the call, tells the cause and the hand-written journal.py door; row red at base (the old "likely not prepared" hedge)
- N6 one id boundary: fit -- TASK is journal.TID byte for byte (Read both: `(?<![A-Za-z0-9-])t-(\d+)`), the hook reads group(0); the `run_t-2109` edge red at base (no line); the second form stays a copy (G1), see DUPLICATION
- N7 AR-n named: fit -- AR-13, AR-14, AR-27, AR-28 in the commit; they mean one reader / one writer and an unknown named (plan 20261125, the AR list in the invariants paragraph); the AR-13/14 claim "one id boundary" is two copies of one text, see DUPLICATION
- tests (Q5): fit -- all six new or widened rows red at base for their own cause (assertion lines, no import or collection error; trail); m1, m2 killed; m3 survived as an equivalent mutant (N8); no duplicate row; one new function, its own world once; the DoD set 53.86 s for both files
- DUPLICATION AND CONSISTENCY: fit -- (a) dispatch.worktrees' failure skeleton (try/except, `not a git repository` guard, 200-char cut) repeats journal.linked_worktree (journal.py, def linked_worktree) and stands beside session_start.git_out + tree_roots (t-2135's file): the convergence is already a node, L-50 scope adds of 02:30:36Z (linked_worktree tells its git failure) and 02:50:29Z (one home for git worktree list), so no fix in this round; (b) TASK in dispatch_line.py copies journal.TID: equal now, but a second form with no detector; proposed node: a scope add to L-50 "one TID home: dispatch_line reads journal.TID through the module load_roles already loads (dispatch.py imports journal), keeping the no-task note ahead of the role table if the Lead wants that order", owner the Lead -- the decision is the Lead's. Grep (case-insensitive) of the id-pattern shapes `t-(\d`, `t-\d`, `t-[0-9]` over forge/tools/*.py and forge/hooks/*.py: 3 hits, journal.py TID, journal.py's seed git grep (the same boundary in ERE), dispatch_line.py TASK -- the hits are their own positive control; no fourth form
- CODE QUALITY: fit_with_fixes -- N8; no function over 60 lines or 3 levels; complexities at head (crap_ratchet.function_rows): held_by 11, worktrees 5, rel_owns 6, problems 19, check 8, prepared 17, vet_launch 11, judge 12 (20 at base), dispatch_line body 11
- one road (Q12): fit -- prepare only through dispatch.py new; the no-session branch serves the task's own condition and the shared writer stays journal.py; no exclusion, no `not supported` row
- VARIETY: fit -- an unread worktree list is now said; a no-repository root stays root-only by the same rule as linked_worktree; a broken `.git` pointer is told (measured: `fatal: gitfile does not point to a valid repository`, no match on the silence guard); git messages English here under LC_ALL=ru_RU.UTF-8 (measured), so the guard is not locale-blind on this install
- architecture: fit -- AR-13/14 (one worktree read per new, held_by the one reader of prepare owns: open_lines reads no owns, collisions reads `issued`), AR-27/28 (worktrees not read, no session id) named and walked both ways (producer prepare line -> reader held_by; producer git -> reader rel_owns/problems)
- ratchet raises: none in the diff; problems 20 -> 19, judge 20 -> 12; CI is the judge
- class completeness: walked the owns surface (relative, root, sibling worktree, nested worktree, unregistered `.claude/worktrees` folder, broken `.git`), the lifecycle surface (prepare/dispatch/return/accept/reject, late close after accept, re-prepare at each state, a dispatch after a close with no prepare) and every reader of prepare lines (held_by, open_lines, collisions, issue); N2 sibling checked: the late-close tail still names the LAST close (a display, not a gate: no finding)
- probe: 3 runs through mutate_once.py --root <scratchpad>/t-2133-r3-1 (a git copy of 607b235, `git archive`): m1 killed, m2 killed, m3 survived (equivalent, N8); control green in the same tree with the same selection; tree clean before and after, sha256 equal each time

## Findings

N8 (fix before merge, not blocking; dispatch.py held_by, the `live` read and `if live.get(t)` in the return). The filter is dead: held gets t only from a prepare line after t's last close (any close pops), and journal.states marks a task live exactly when a prepare or dispatch follows its last counted close (a prepare after a close sets "prepared"), over the same entries in the same order, skipping the same taskless lines -- so held's keys are a subset of the live ones. Witness: m3 (`held.items() if live.get(t) for q in qs` -> `held.items() for q in qs`) survived on the four held_by/worktree rows. Cost: one extra states() pass over the whole journal under the lock, and a second rule a reader must reconcile with the pop. Smallest fix: drop `live` and the condition (the docstring's "prepared or open" stays true by the pop); no row needed (an internal condition with no door of its own).

## Seam and class notes

- worktrees() prints to stdout ahead of the header, as `judged on an incomplete journal` and `worktree not judged` already do: same convention, no new form.
- check(text, root, bases=None): the CLI `dispatch.py check` road still reads the bases itself; additive.
- The N5 door names no `--by`: journal.py defaults `by` to lead (write(): `a.by or "lead"`), the hook's own value -- equal.
- vet_launch on a dispatch with no task cannot be reached: NEEDS_TASK holds dispatch and accept, so a taskless accept line that would match `None` cannot be written.
- The commit's N4 claim (one git worktree list per new) holds; refusal() still runs linked_worktree's rev-parse and issue() its git grep: other commands, not a second list.

## Spot-checks

- Red at base: the three code files of 6e5544b over the 607b235 tests (byte copy t-2133-r3-2): 6 failed, 188 passed; each FAIL is the row's own assertion (quoted in the trail). Positive control: the same tests at 607b235 green (DoD run, 194 passed).
- "not a git repository" silence vs a real failure: the broken-pointer case measured above; the no-repo message measured (`fatal: not a git repository (or any of the parent directories): .git`).
- TID equality: both lines read with Read (journal.py TID, dispatch_line.py TASK).
- L-50 scope adds: read in forge/worklist.yaml (state open; history notes 02:30:36Z, 02:50:29Z); no TID scope add there yet.
- CRLF kept: CR count = LF count in all five files at head (282, 414, 127, 732, 127).

## Trail

- Read: d-2133j, review 2, `git diff 6e5544b 607b235` whole, the 607b235 message, journal.py states/load/linked_worktree/main_root/vet_fields/vet_launch/judge/write/open_lines/collisions, dispatch.py worktrees/rel_owns/inside/problems/check/held_by/prepared/new, dispatch_line.py plan/tell/body, _io.journal, session_start.py worktree_blocks/tree_roots (t-2135 tree), test rows named above, L-50/L-51, plan 20261125 AR-13/14/27/28 lines.
- DoD re-run in C:/QAFactory/forge2-wt/t-2133, `python -B -m pytest forge/tests/test_token_tools.py forge/tests/test_dispatch_line.py -q`: `194 passed in 53.86s`; `git status --porcelain` empty after.
- Red at base (t-2133-r3-2): `6 failed, 188 passed in 54.88s`; FAILs: test_prepare_then_dispatch_flow (`'accepted work is never reopened' in 't-9 is closed: prepare it first ...'`), test_prepare_never_demotes... (`assert (0 == 1)`), test_new_says_unread_worktrees_once (`0 == 1`, output starts `worktree not judged: [WinError 2]`), test_owns_of_a_worktree_builder[m/.claude/worktrees/w1] (owns `.claude/worktrees/w1/forge/x.py`), test_edge_table[builder: run_t-2109 x] (`[] == [('dispatch', ...handle:ab12')]`), test_no_session_id_gives_no_line (`journal.py refused the line for t-1: likely the id is not prepared ...`).
- Probe tree t-2133-r3-1: `git status --porcelain | wc -l` 0 before m1 and after m3; PYTEST_ADDOPTS `-k never_demotes or unread_worktrees or worktree_builder or dispatch_flow` (the runner runs the whole file; this keeps it under its 60 s cap); control `5 passed, 170 deselected in 9.36s`.
- m1 dispatch.py `            held.pop(t, None)` -> `            pass`: `1 failed, 4 passed`, FAILED test_prepare_never_demotes_a_live_task_and_reject_frees_the_area, sha256 33a09269... equal=True, `outcome: killed`.
- m2 dispatch.py `check(header(a, task, rels, dod), a.root, bases)` -> `check(header(a, task, rels, dod), a.root)`: `1 failed, 4 passed`, FAILED test_new_says_unread_worktrees_once, sha256 33a09269... equal=True, `outcome: killed`.
- m3 dispatch.py `held.items() if live.get(t) for q in qs` -> `held.items() for q in qs`: `5 passed`, sha256 33a09269... equal=True, `outcome: survived` (equivalent: N8).
- t-2133-r3-3: `.git` = `gitdir: C:/nonexistent-t2133` -> `fatal: gitfile does not point to a valid repository: ...`, rc=128 for worktree list and rev-parse.
- Grep for the id-pattern shapes (Grep tool, -i, glob {tools,hooks}/*.py under forge): dispatch_line.py TASK, journal.py TID, journal.py seed git grep -- 3 hits.
- crap_ratchet.function_rows over the three files at head: complexities quoted in CODE QUALITY.
