# Critic t-9689: diff review of builder t-9686 (forge fix batch, mechanism paths)

Reviewed: `git diff f7dc3f26 2337964` (head 233796481ff1e66090d2727f85d4523f05a7b140), worktree /home/user/wt/t-9686, branch w/t-9686. Spec: forge/specs/reviews/20261208-spec-walk-prestart-checks-walk.md items 3-6 and its section "Check 2".

## Verdict lines

- forge/tools/journal.py states(): fit_with_fixes -- matches walk item 4 (a return moves only open or pending to pending; prepared and unknown ignored); every reader stays right (walked below); F3 is not blocking
- item (2) same-second cross-file tie, no change: fit -- measurement reproduces (0 cross-file same-second pairs, 5 tasks with events in two files); the wording "not reachable" overstates it, see F7
- forge/COORDINATOR.md dispatch-repeat line: fit -- "(a new prepare first)" matches vet_launch, which refuses a dispatch on a closed task with "prepare it first"
- .claude/agents/builder.md new bullet: blocker -- F2 (no Cost-of-a-mechanism answers: no detector, no skip guard, no case; 17 bytes of headroom), F5 not blocking
- .claude/agents/critic.md Tests insert: blocker -- F2 (same mechanism answers missing), F6 not blocking
- Tests: blocker -- F1: 5 of the 6 new rows repeat rows of the door table, and the test goes to the internal function, not the door; 9 test lines for 1 code line. Killing power: row 1 kills the revert (red on f7dc3f2, green on head, reproduced)
- DUPLICATION AND CONSISTENCY: code: none found: grep `def .*states\b|== "return"` over forge/*.py outside tests gives one state machine (journal.py:119), and the positive control hits journal.py:134 and :582; tests: duplicate rows, F1
- CODE QUALITY: none found: one changed line; states() is 20 lines with 2 nesting levels; no dead branch (`"pending"` in the tuple behaves the same as leaving it out, since a return on pending stays pending; kept as an explicit name, not a finding)
- One road: fit -- no language, project or case reaches a shared mechanism; states() stays the one state reader (dispatch.py:40 "one state reader")
- Factory node: n/a -- forge tool and role texts, no factory node
- VARIETY: fit_with_fixes -- a return on a prepared task is written with no word to the Lead (F3); no stage stops, the open list still shows the task as PREPARED, so it does not block
- Architecture: the factory frame AR-n touched: none (forge journal tool); AR-20 (ratchets only shrink) not touched: budgets.json is unchanged, rules_worker 45039/45056 and rules_coordinator 60240/60416 re-measured with `wc -c` at 2337964. The commit does not say "none" either; that gap is folded into F2
- class completeness: forge/siblings.md has one axis (axis 1, one road): covered, no second reader. Neighbours walked: pending(), open_tasks(), open_lines() (journal.py open, session_start open line and open_n count), judge/vet_launch, the write() next line, snapshot.journal_text, dispatch.py held owns (prepare/close only, a return does not touch it), the COORDINATOR dispatch-repeat line (the only "after a reject" line in forge/*.md, CLAUDE.md and .claude/agents)
- probe: none -- forge 2 has no runner with `--root` (forge/tools listing: no mutation runner; critic.md "tool: none yet"). The dispatch's road (hand edit, then restore by `git show HEAD:<path>`) is the one critic.md Mechanical layer bars ("no copy, edit or restore by hand"). In its place, an in-memory witness that does not touch the tree: the base source f7dc3f2 is the guard-dropped mutant, and row 1 fails on it (outputs in Trail)

failure_class: capability (F1; the commit lines of F2) and spec (F2's detector: walk item 3 budgeted 198 of 215 bytes with no case and no detector)

## Findings

F1 (Tests, blocks the merge) forge/tests/test_token_tools.py:1045-1052. Only the first of the six rows is new behaviour. The others repeat the door table test_journal_open_and_read (test_token_tools.py:101-115), which already runs `journal.py open`:
- (dispatch,return)->pending is :105.
- (dispatch,return,return)->pending is :111.
- (dispatch,return,dispatch)->open is :109.
- (return)->None is :110.
- (dispatch,return,reject,return)->"" takes the same CLOSING-then-return branch as :112, (dispatch,accept,return).

The new test also calls the internal states() rather than the door. It adds 9 test lines for 1 code line, against builder.md "test lines never exceed code lines".

Rows to cut, weakest first: rows 4, 2, 3, 6, 5. Fix: delete the test and add one row to the door table: `([("prepare", "t-1"), ("return", "t-1")], "", 0, ["t-1@o PREPARED", "!PENDING"])`. Checked in memory: open_lines gives `t-1@o RESULT PENDING` on f7dc3f2 (red) and `t-1@o PREPARED 316 h` on 2337964 (green).

F2 (role lines and commit, blocks the merge) Commit 2337964 touches five mechanism paths (dispatch.py::MECHANISM: `.claude/agents/`, `forge/*.md`, `forge/tools/`). Its message has no `axis N:` lines, no `axes: not a mechanism (...)` and no `tier:` line. The journal.py commits before it carry these lines (`git log f7dc3f2 -- forge/tools/journal.py`: "axis 1: covered ...", "tier: claude-sonnet-5-5").

Both role lines add a duty, so COORDINATOR Recognition counts each as a mechanism. They owe the Cost answers: protects, origin, cost, pays, detector, skip. Concrete gap: builder.md:10 names no detector, no skip guard and not even the `(case: ...)` that every other bullet in the file carries. The critic.md clause does read the builder's line, but neither line says so. Without that, calibration check 8 cannot tell this duty from a wish.

The bytes are short: 17 free under the rules_worker ceiling. That gap is the spec's. Fixes:
- (a) Name a carrier: a merge message with `axis 1: covered`, `tier:` and the six answers for each role line. The detector of the builder line can be "the critic's Tests clause reads it"; the critic clause's own detector goes in forge/calibration.md or in the line.
- (b) F5 frees 32 bytes for a `(case: walk t-9681 item 3)`.

The Lead decides who writes it (builder fix round or Lead merge message) and whether a Sonnet builder's mechanism commit goes to the Lead (COORDINATOR, the tier rule).

F3 (journal.py:134 with write() at :582, does not block) The comment says "a prepared task ran nothing". That holds only while the dispatch line is never lost. COORDINATOR Journal names that case ("its dispatch line is missing") and gives its repair to the Lead.

Scenario: the PostToolUse hook misses the dispatch, the worker hands back, the Lead writes `return`. write() prints the path and the line, with no `next:` and no word that the dispatch line is missing. `journal.py open` shows `t@s PREPARED <age>`, which reads as "never launched".

Real journals: 0 returns while states() == prepared, against 338 returns while open (carrier: scratchpad/t-9689-1/prep_ret2.py on /home/user/Forge2-for-QAFactory). So the change moves no recorded task.

Fix (the decision is the Lead's): in the write() branch at :582, print `no dispatch line for <t>: record it through journal.py dispatch, then accept or reject` when the state is prepared. Also replace the ambiguous key "walk 20261208 item 4": forge/specs holds 57 files named 20261208-spec-walk-*, counted with ls. Use "walk t-9681 item 4" or the file name.

F5 (builder.md:10, does not block) "its result after the last edit" repeats CLAUDE.md Worker duties ("One verification run after your last edit; its output goes into your hand-back"), and a rule should stand once. It does not contradict that line. Cutting the clause frees 32 bytes for F2's case marker.

F6 (critic.md:10, does not block) The critic judges "the claimed defect", but the builder hands back "the effect you claim". For a feature item there is no claimed defect to read. Fix at 0 bytes: "the claimed effect". No contradiction with the existing line "For a defect item the builder's red-before line is read": the new clause is broader, covering a check that is not a test.

F7 (item (2) claim, does not block) The measurement shows "not observed", not "not reachable". Reachability stays `estimate, not verified` (two sessions writing for one task within one second). My count of task ids is 321 on the worktree copy and 325 on the main checkout now, with the literal id "unknown" counted; 322 is not reproduced exactly and is not load-bearing. Residual: walk item 5. Proposed: the Lead closes it with this measurement as carrier, or opens a node owned by "forge tools" with an id the Lead issues. Not done by a line passed on.

## Seam and class notes

The change is additive and local: one condition, nothing reordered. Readers, walked both ways with a positive control:
- open_tasks: a prepared task stays listed (it is truthy), before and after.
- pending() and snapshot "(result pending)": prepared+return no longer counts.
- open_lines and session_start: the line reads PREPARED, and open_n's RESULT PENDING count drops by one in that case.
- vet_launch: a dispatch on prepared is still allowed.
- A return after reject stays "" (row 5; the door row :108 is the control).
- dispatch.py held owns: a return does not touch them.

## Spot-checks

- Red-before: rows on f7dc3f2 gave `[False, True, True, True, True, True]` and on 2337964 all True. Row 1 is the red, not an import error.
- Item (2) negative claim: 0 cross-file same-second pairs on both trees. Positive controls: the same script finds 156 same-file same-second pairs, and finds 1 pair on a seeded two-file tie (scratchpad/t-9689-1/seed).
- Size witness: 45039 and 60240 reproduce.
- Branch w/t-9686 is not pushed (`git branch -r | grep -c t-9686` gives 0), so there is no CI run to read for the ratchets. Base f7dc3f2 is in origin/main: no (origin/main 4b12a8e1).
- The builder's `similar:` and `friction:` lines are not attached to the dispatch, so they were not checked.

## Trail

- Read: the diff (5 files); journal.py:95-175 and :500-640; session_start.py:308-330 and :708-730; snapshot.py:70-90; dispatch.py:315-335; test_token_tools.py:100-132 and :1015-1052; the walk file items 3-6; COORDINATOR Cost of a mechanism; forge/siblings.md; budgets.json; the commit message of 2337964.
- `git status --porcelain` in the worktree: empty. `python -B -m pytest -q forge/tests/test_token_tools.py`: `243 passed in 30.64s`.
- scratchpad/t-9689-1/tie.py on main: `tasks: 325 two-file tasks: 5 ['t-2102', 't-2103', 't-2105', 't-2109', 'unknown']`, `cross-file same-second pairs: 0`, `same-file same-second pairs (control): 156`. On the worktree: 321 / 5 / 0 / 155. On the seed: `cross-file same-second pairs: 1`.
- rows.py (in-memory exec of `git show <rev>:forge/tools/journal.py`): `2337964 rows pass: [True, True, True, True, True, True]`, `f7dc3f2 rows pass: [False, True, True, True, True, True]`.
- door.py: `f7dc3f2 ['t-1@o RESULT PENDING']`, `2337964 ['t-1@o PREPARED 316 h']`.
- prep_ret2.py: `returns while states()==prepared: 0 []`, `control, returns while states()==open: 338`.
- wc -c at 2337964: rules_worker paths 45039; rules_coordinator paths 60240.
