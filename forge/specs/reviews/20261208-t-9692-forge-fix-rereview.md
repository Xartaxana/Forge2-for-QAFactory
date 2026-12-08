# Critic t-9693: re-review of fix round t-9692 (verdict t-9689)

Reviewed: `git diff 2337964 1f9f5ba175c59b8e01635c2be49b50b5ae0d7723` (5 files, +11 -10). Worktree /home/user/wt/t-9692, `git rev-parse w/t-9692` = 1f9f5ba1. Verdict re-read: forge/specs/reviews/20261208-t-9686-forge-batch-review.md.

## Verdict lines

- F1 (Tests): fit -- fixed at forge/tests/test_token_tools.py:114, the door row t-9689 asked for. The unit test is deleted. Probe: the row is red on f7dc3f2 and green on 2337964 and on the head.
- F2 (commit and role lines): fit_with_fixes -- fixed. Commit 1f9f5ba carries all six Cost answers (protects, origin, cost per use, pays, detector, skip), `axis 1: covered (...)` and `tier: builder`. The tier value is the form dispatch.py MECH_CLAUSE prints. The binding of a builder-tier mechanism commit is the Lead's (COORDINATOR Cost of a mechanism, tier rule). K15 counts as a registered detector: COORDINATOR Cost of a mechanism accepts a calibration row that "reads that mechanism's own failure", and a row with no caught case yet still counts. K15's weekly reading counts the two failures of exactly these two duties: a hand-back with no claimed effect or refuting check, and a verdict with no answer on that check. It reads no other failure and no surrounding run. Gaps in F10, none blocking.
- F3 (journal.py note): fit_with_fixes -- partly fixed. The note is at journal.py:584-585 (stderr, exit 0). Not fixed: the ambiguous key "walk 20261208 item 4" at journal.py:134. The file now holds two keys for one item, because :584 says "walk t-9681 item 4". New defect in the note's own text: F9.
- F5 (builder.md:10): fit -- fixed. The repeated clause is cut.
- F6 (critic.md:10): fit -- fixed. The clause now reads "claimed effect failing".
- F7 (item (2) wording): fit -- there was nothing in the diff to fix, because the claim lived in the t-9686 hand-back. The residual stays a proposed close of walk t-9681 item 5 by the Lead, with scratchpad/t-9689-1/tie.py as carrier, or a node owned by "forge tools" with an id the Lead issues. This is the same proposal t-9689 made, not a line passed on.
- Tests (fix diff): fit_with_fixes -- F11 does not block. Killing power: the note row is red on 2337964 and green on the head. The source of the expected value is named (dispatch t-9692 F3).
- DUPLICATION AND CONSISTENCY: blocker -- F8. I grepped `states(load(` over forge/tools and forge/hooks: 2 hits, journal.py:582 and :584, the same expression twice. `def states` has one hit (journal.py:119), so there is no second state reader. In tests, the new test rebuilds the world of test_journal_return_next_line (F11).
- CODE QUALITY: blocker -- F8. critic.md has no queue severity for copy-paste. Nothing else: the change is 2 lines, adds no function and nests nothing.
- One road: fit -- the note reads the one states() road. No language, project or case reaches a shared mechanism.
- Factory node: n/a -- forge tool, role texts and calibration only.
- VARIETY: fit_with_fixes -- an unknown or prepared state blocks nothing and gets no silent default. The door the note names leads to a wrong view (F9). It does not stop a stage.
- Architecture: the factory frame AR-n touched: none. AR-20: budgets.json is unchanged. size_ratchet.py prints `rules_worker: 45015 bytes (ceiling 45056)`, which reproduces the builder's figure.
- class completeness: forge/siblings.md has one axis (axis 1), covered: the note reads states(). Neighbours walked: the write() next line, journal.py open, session_start open line (the door row is the control), the hook writer `_io.journal` (forge/hooks/_io.py:388-412: it relays only stdout `worktree not judged:` lines and drops stderr on exit 0; no hook writes `return`), and the calibration K rows K1-K14 against K15 (F10).
- probe: in memory, no tree edit (scratchpad/t-9693-1/probe.py execs `git show <rev>:forge/tools/journal.py`). 3 runs, each beside an unmutated control on the head. Results:
  - door row: revert f7dc3f2 is killed, reading `t-1@o RESULT PENDING`.
  - note row: revert 2337964 is killed (no note).
  - M3, stderr changed to stdout: survived. This is an equivalent mutant. The test helper's run() merges both streams (test_token_tools.py:24), returns are written by hand where the Lead sees both streams, and no consumer tells stdout from stderr.

failure_class: capability (F8, F9). F11 is spec, because the dispatch named a separate test.

## Findings

F8 (blocks: fix before merge) forge/tools/journal.py:582-585. `states(load(a.root)[0]).get(task)` is evaluated twice. A return on a prepared, closed or unknown task reads every journal file twice; main's logs/journal holds 759468 bytes (`du -sb`). Fix: compute the state once under `elif a.event == "return":`, then branch on it.

F9 (does not block) journal.py:585. The note's door is "record the dispatch". Following it on the head (scratchpad/t-9693-1/door_follow.py) goes: prepare, return (the note prints), then dispatch (exit 0, no next line). After that, `journal.py open` shows `t-1@s1`: a live worker, not RESULT PENDING, and the return is lost, because states() ignored it before the dispatch. The Lead waits for a worker that has already returned. t-9689's proposal included "then accept or reject". Fix: "... -- record the dispatch, then write this return again".

F10 (does not block) forge/calibration.md:77 and the commit message.
- (a) K15 names no first catcher. The note under the table says each K row names who catches non-compliance first, and K1-K13 do. Fix: "first catcher: the critic's Tests line (builder half); the Lead at acceptance (critic half)".
- (b) The note says "Rows K1 to K14 (W-285, L-96): what the old forge held by code". K15 is a new detector, not old carry. Fix: extend the note to say so, or file the row under the R series (role-text detectors).
- (c) K15's reading leaves out the third element of the builder line, "what it leaves unproven".
- (d) COORDINATOR asks for one `axis N:` line per axis per mechanism. The single axis line answers journal.py only; the two role duties get none. Fix: one line each, in the merge message (no commit-msg gate exists, B16).

F11 (does not block, spec) forge/tests/test_token_tools.py:1046-1050. The batch adds 3 code lines (journal.py:134, :584-585) and 6 test lines (row :114 plus a 5-line test), against builder.md "test lines never exceed code lines". The new test lays the same o.jsonl and jw-return world as test_journal_return_next_line (:1037-1043). Fix: give that table the parameters `evs,text,want` and a third row `(["prepare"], NOTE, True)`, then delete the new test. That brings test lines to code lines or below. Separately, the comment "noted on stderr" claims more than the row can see (M3 survived); drop "on stderr" from it.

## Seam and class notes

Every edit is additive. The door row is inserted inside the existing table, so no row is reordered. The new elif follows the next-line branch. K15 is appended after K14. The F3 note text and the next-line text share the elif chain; F8's fix keeps their order.

## Spot-checks

- t-9689 F2 said "every other bullet in the file carries a `(case: ...)`". Not reproduced: `grep -n "^- " builder.md | grep -vc "(case:"` gives 28 of 36 bullets (the control is the same grep without -v). So a missing case marker on builder.md:10 is not a finding.
- The builder's claim "tags would pass 45056 (45071)": 45015 + 28 + 28 (`printf ' (detector: calibration K15)' | wc -c` gives 28) = 45071. Reproduced.
- The key "walk t-9681" resolves to forge/specs/reviews/20261208-spec-walk-prestart-checks-walk.md, line 1 "(critic t-9681, ...)".
- Cyrillic in the commit message: 0. The control string gives 4.
- The branch is not pushed (`git branch -r | grep -c t-9692` gives 0), so there is no CI run to read for ratchets. 2337964 is an ancestor of 1f9f5ba. origin/main is 4b12a8e.
- The builder's `similar:` and `friction:` lines are not attached to the dispatch, so they were not checked.

## Trail

- Read: the fix diff; journal.py:115-140, :545-590, :648-667, :251-254; test_token_tools.py:19-45, :95-131, :1020-1050; forge/hooks/_io.py:395-412; COORDINATOR Cost of a mechanism; forge/siblings.md; calibration.md:1-8, :63-84; dispatch.py:45-62, :466-467; builder.md bullets; walk file headings; commit messages of 1f9f5ba and 00ff401.
- `git status --porcelain` in the worktree: empty before and after the probe.
- probe.py output:
  - `f7dc3f2 door: (False, ['t-1@o RESULT PENDING']) note: (False, ...)`
  - `2337964 door: (True, ['t-1@o PREPARED 316 h']) note: (False, ...)`
  - `1f9f5ba door: (True, ...) note: (True, {'code': 0, 'in_stdout': False, 'in_stderr': True})`
  - `control head closed-task return prints note: False`
  - `M3 stderr->stdout: note row passes (merged out+err): (True, {... 'in_stdout': True, 'in_stderr': False})`
- door_follow.py output:
  - `return: return on prepared t-1: no dispatch line -- record the dispatch`
  - `dispatch exit: 0 extra lines: []`
  - `open after the door: ['t-1@s1']`
- DoD run: in the hand-back.
