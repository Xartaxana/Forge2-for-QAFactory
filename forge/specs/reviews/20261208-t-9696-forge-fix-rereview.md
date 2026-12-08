# Critic t-9698: re-review of fix round 3, t-9696 (verdict t-9693)

Reviewed: `git -C /home/user/wt/t-9696 diff 1f9f5ba 5cc0b64` (3 files, +17 -19). The verdict it answers is forge/specs/reviews/20261208-t-9692-forge-fix-rereview.md (critic t-9693). 1f9f5ba is an ancestor of 5cc0b64. The builder is right that the branch is in journal.py::write; the dispatch called it main.

## Verdict lines

- F8 (double states() read): fit -- fixed as prescribed. journal.py:582-588 now runs `elif a.event == "return":`, calls `state = states(load(a.root)[0]).get(task)` once, then branches pending -> next line, prepared -> note. A grep for `states(load(` over forge/tools/*.py and forge/hooks/*.py gives 1 hit (journal.py:583); t-9693 counted 2 with the same grep, which is the positive control. Behaviour is unchanged: before and after, a return with no tail reaches the same two outputs, and any other state prints nothing.
- F3 (key at journal.py:134): fit -- fixed. The comment now reads "walk t-9681 item 4". `grep -n "walk 20261208"` over forge/tools, forge/hooks and forge/tests gives 0 hits. Positive control: the same grep on `git show 1f9f5ba:forge/tools/journal.py` gives 1. Both places now carry the one key (:134, :586).
- F9 (the note's door): fit -- fixed. The text at journal.py:587 is exactly the prescribed "... -- record the dispatch, then write this return again". It still goes to stderr with exit 0.
- F10 (calibration K15 and the commit): fit_with_fixes -- (b), (c) and (d) are fixed, (a) only half.
  - (a) half fixed. calibration.md:77 names "first catcher: the critic's Tests verdict line on a builder diff". That covers the builder half only. The prescribed critic half, "the Lead at acceptance", is missing, so a verdict that gives no answer on the refuting check (the row's second counted failure) still has no first catcher. Fix 1.
  - (b) fixed. calibration.md:79 says "K15 is a new row, not carry (walk t-9681 item 3)".
  - (c) fixed. The row now counts a hand-back that lacks "what that check leaves unproven".
  - (d) fixed. See the commit line below.
- F11 (folded test row): fit -- fixed in intent, with a different shape. The separate test is deleted and the prepared case is now the third row of test_journal_return_next_line (test_token_tools.py:1036-1045). The prescription was `evs,text,want` with a boolean. The builder's `want` is instead the list of the texts that must appear, and the assertion `[k for k, v in texts.items() if v in out] == want` also asserts that the other text is absent in every row. That is stronger than the prescribed form, so it is not a finding. The comment no longer says "on stderr"; it says "in the merged output", which matches what run() checks (test_token_tools.py:24 joins stdout and stderr). Test budget: over the batch (`git diff --numstat 2337964^ 5cc0b64`), the test file adds 8 lines and journal.py adds 8, which meets "test lines never exceed code lines".
- Commit 5cc0b64 axis lines: fit. forge/siblings.md has one axis (axis 1). The message has three mechanism headings (journal.py states/return note, builder.md hand-back duty, critic.md Tests duty) with one `axis 1: covered (...)` line under each, and `tier: builder`. I checked the two carrier claims: "leaves unproven" appears only in .claude/agents/builder.md, and "claimed effect" only in critic.md. The search covered .claude/agents, CLAUDE.md, forge/COORDINATOR.md and forge/tools/dispatch.py; the -i run of the same search is the positive control. Cyrillic in the message: 0, against 6 in the control string.
- Tests (fix diff): fit. Killing power was checked by tracing, not by running.
  - Row 3 expects the full F9 text. On 1f9f5ba, journal.py:585 printed only "... -- record the dispatch", so `v in out` is False and the row gets [] instead of ["note"]: red before.
  - Row 1 goes red if the next line is lost or the note leaks onto a pending task. Row 2 goes red if either text prints on a closed task.
  - The source of the expected values is named in the comment (dispatch t-9638 edges; t-9692 F3 with the F9 text). The rows do not overlap, and the world is built once per row in one table.
- No new logic: fit. The diff adds no function, no persistent state and no write path. Its only new name is the local `state`, which is the single read F8 prescribed. Nesting in write() is 2 levels.
- DUPLICATION AND CONSISTENCY: fit -- none found. I grepped `states(load(` (1 hit) and `def states` (1 hit, journal.py:119) over forge/tools and forge/hooks, and `walk 20261208` (0 hits; the positive control is above). The two message texts each live once in journal.py, plus their test strings.
- CODE QUALITY: fit -- none found. The edit is 6 lines net in journal.py, adds no function and has no dead branch: an unknown, open or closed state falls through and prints nothing, as before.
- One road: fit -- the next line and the note read the one states() road once. No language, project or case reaches a shared mechanism.
- Factory node: n/a -- forge tool, calibration and test only.
- VARIETY: fit -- an unknown or prepared state blocks nothing and gets no silent default. The note now names a door that ends in a pending return (F9).
- Architecture: factory frame AR-n touched: none.
- Hygiene: line endings are unchanged in all 3 files (LF in the base, LF now, 0 CRLF in both). Cyrillic in the diff: 0.
- class completeness: forge/siblings.md axis 1 is covered for all three mechanisms (above). Neighbours walked: the states() comment key and the note key (F3), the write() next line, the delete of the separate test and the fold into the table (F11), and the K15 note under the table (F10b).
- probe: none -- there is no runner with `--root` (tool: none yet in forge 2). Killing power was traced instead (Tests line).

Overall verdict: fit_with_fixes. 0 blocking findings, 1 fix that does not block.

## Findings

Fix 1 (does not block) forge/calibration.md:77. K15's first catcher covers only the builder half (the critic's Tests line). The verdict t-9693 F10(a) also asked for the critic half: "the Lead at acceptance (critic half)". Fix: append "; the Lead at acceptance (critic half)" after "the critic's Tests verdict line on a builder diff".

failure_class: n/a (no blocker).

## Seam and class notes

journal.py write(): the two outputs keep their order (pending first, prepared second) under one branch. Nothing else in write() moved. The test table keeps its first two rows, and the third is appended. K15 stays after K14.

## Spot-checks

- Builder claim "the branch is in journal.py::write": confirmed. journal.py:578-588 is inside `def write(a, held=False, issued=None)`.
- Commit claim "`def states` has one hit": `grep -c "def states" forge/tools/journal.py` gives 1. No other file defines it (the states(load( grep is the positive control).
- The branch is not pushed (`git branch -r | grep -c t-9696` gives 0), so there is no CI run to read for ratchets. origin/main is 4b12a8e.
- The builder's `similar:` and `friction:` lines are not attached to the dispatch, so they were not checked.

## Trail

- Read:
  - the fix diff and the commit message of 5cc0b64
  - verdict t-9693 in full
  - forge/siblings.md
  - journal.py:570-592
  - test_token_tools.py:19-30
- Commands and outputs:
  - `git status --porcelain` in the worktree: empty before and after the DoD run.
  - `git show 1f9f5ba:forge/tools/journal.py | grep -c "walk 20261208"` -> 1. Same grep over forge/tools, forge/hooks and forge/tests on the head -> 0.
  - `grep -n "states(load(" forge/tools/*.py forge/hooks/*.py` -> `forge/tools/journal.py:583`.
  - `git diff --numstat 2337964^ 5cc0b64` -> test_token_tools.py 8/5, journal.py 8/3.
  - Cyrillic count of the commit message -> 0 (control: 6).
  - CRLF counts -> 0 in all 3 files, base and head.
  - DoD `python -B -m pytest -q forge/tests/test_token_tools.py` -> `239 passed in 32.94s`.
