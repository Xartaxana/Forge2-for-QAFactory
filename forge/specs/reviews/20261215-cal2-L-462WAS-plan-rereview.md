# Plan re-review: L-462WAS draft, fix round r1 (t-10331WAS) -- critic t-10338WAS

Reviewed: forge/specs/20261215-cal2-L-462WAS-draft.md at 66ce14ee (byte-equal at a07240da), with the fix diff, first verdict t-10333WAS and rulings R1-R6. The draft code N1 (1)-(5) was applied verbatim to cp -a copies, scratchpad/t-10338WAS-1..3. Docstrings were not applied. Nothing was written in the main checkout.

## Verdict lines

verdict: L-462WAS draft r1: blocker -- 2 blocking findings (F8 the restated off-cloud edge measured false, F9 the rows do not fit the volume rule and the stop rule drops the R1 row); failure_class: spec; N1's code is fit as measured
- F1 (cap) answered: fit -- on the cloud with BOOT at 6104 B: 9466 B with a session id (level 2), 9371 B without one (level 4), 9231 B in a linked worktree (level 5, the cut form fires); all are under 9500, and the re-read line is last
- F2 (Q4, new key) answered: fit -- `repos`/`repos_text` are added; `old`/`old_text` are untouched
- F3 (never-cut row) answered: fit -- T2 margins against CAP: levels -1..3 are +237..+291, level 4 is 0/+1, level 5 is -270/-269. Sizing on `render(p, 4)` rather than R3's `render(p, -1)` keeps the measured form.
- F4 (add_repo deferred) answered: fit -- the text is present inside the 378 B
- F5 (linked worktree) answered: fit -- a live start prints `unknown -- linked worktree` twice; T4 is green
- F6 (mechanisms.json) answered: fit -- both replace anchors are present once; M1 step 3 reproduces 742
- F7 (readers) answered: fit_with_fixes -- F10
- edge, emitted <= CAP at the ceiling on the cloud: fit -- section 3 is within 5 B of the measurement
- edge, re-read line last: fit -- 17 of 17 measured runs
- edge, off the cloud only the repos lines are new: blocker -- F8
- siblings (parts A-D add no start-print line): fit -- the L-457/458/461 drafts name session_start.py only as a reader or importer
- tests (Q5): blocker -- red-before 4 of 4 red, green 4 of 4 in 0.67 s; F9
- one road: fit -- unchanged from the first verdict
- factory node: n/a -- a forge hook
- VARIETY: fit -- an unknown attach state prints `unknown -- <why>`; nothing blocks
- DUPLICATION AND CONSISTENCY: none found: `os.listdir(parent|listdir(os.path.dirname` over forge/hooks and forge/tools (first verdict; that code is unchanged); `beside` reuses `linked_kind` and `clip`
- CODE QUALITY: fit -- three functions of 9-12 lines, nesting 2, no noqa, no lambda assigned
- readers: fit_with_fixes -- F10
- base: d7ed7de3 is origin/main: yes. HEAD does not descend from it, but `git diff --stat d7ed7de3 HEAD` over session_start.py, mechanisms.json, budgets.json and BOOT.md is empty.
- class completeness: walked every cut level for 2 hosts x 2 session cases x 2 BOOT sizes, the off-cloud level shift (F8), the linked-worktree neighbour at level 5, every row against the volume rule and the one-world rule (F9), and each prior finding
- probe: none -- plan gate; no runner with `--root` (tool: none yet); the red-before and green runs were done on scratch copies

## Findings

F8 (blocks; spec; draft section 1 "everything else is byte-equal to today", and edge row 1)

SURFACE: a never-cut 140 B line on every host, against today's off-cloud slack. Measured off the cloud, today's code against the draft's, with the `now:` line masked:
- Today's BOOT (6022 B), no session id: today emits 9447 B at level 0 (slack 53 B), and the open list prints whole. The draft emits 9297 B at level 1, where the open list becomes `[cut: open list: 7 open, 2 RESULT PENDING; ...]`.
- BOOT at 6104 B, with a session id: today emits 9393 B at level -1. The draft emits 9404 B at level 0, where the merged-branches and cards lines take their `[cut: names; ...]` forms.

R1's restated edge therefore fails whenever today's slack is under 140 B. No builder can satisfy it while Q4(a) keeps the line never cut on every host.

Fix (text only): section 1 and edge row 1 should read: "off the cloud the repos line is new; when today's slack is under 140 B, `fit` takes the next cut level, as for any growth". Restating the dispatch edge again is the Lead's decision. The alternative, a cuttable off-cloud line, reopens Q4.

F9 (blocks; tests; draft section Tests, rows T3 and T4)

Written verbatim, the rows add 60 nonblank test lines against 41 product lines (`size_ratchet.figure`: tests 16247 -> 16307, product 22371 -> 22412). Docstring item (11) adds about 5 more product lines. The draft estimated 52 against 55. Following the draft's stop rule, the builder writes top-down and stops after T2. That drops T3, the only row for R1's off-cloud line, edge 2 (` TRUE\n`) and edge 7 (`attached`). It also drops T4 (R5). Separately, T3 and T4 each call `world()`, so the file builds its world twice, which is a listed finding.

Fix:
- merge T4 into T3 on the same world (`worktree add` after the compose asserts, then `repos_text(wt, True)`);
- inline `git` into `world`;
- join T1's five asserts into one line and T2's six into one line;
- re-estimate with the figure command;
- if a row still does not fit, name it in a `tests not written:` line; T3 ranks above T1's `startswith` assert.

F10 (fix before merge, non-blocking; draft section 5, readers of mechanisms.json)

Replace "8 files, 16 hits; estimate until ..." with the tool line: `dispatch.py context --all --owns forge/mechanisms.json` -> `52 outside owns`. The 5 readers outside the archive (builder.md, factory/RULES.md, COORDINATOR.md, test_budgets.py, size_ratchet.py) are all answered already. No tool parses the `cost` count: Grep `nonblank lines of code` over forge/tools, forge/tests and forge/hooks gives 0 hits; the control over forge/mechanisms.json gives 27.

## Seam and class notes

- Level 5 is live, not theoretical. In a linked worktree on the cloud, with BOOT at the ceiling and no session id, level 4 is 9501 B, so the start emits the pointer line at 9231 B.
- At today's BOOT a cloud start with a session id emits 9438 B at level 1: the open list is cut and the work list stays (section 3 estimated 9440).

## Spot-checks

- Bytes measured live, each piece plus its newline, against the draft's hand counts:
  - repos line off the cloud: 140 (matches)
  - repos line on the cloud, two `not attached`: 168 (matches)
  - repos line in a linked worktree: 196 (matches)
  - cloud block: 166 + 212 = 378 (matches)
  - cut form: 108 (matches)
- Cloud, BOOT 6104 B, no session id: level 4 is 9371 B (draft 9366) and level 5 is 9101 B (draft 9096). Level-5 floor slack: 399 B without a session id, 454 B with one.
- No `cut` in the full block or the off-cloud repos line; DoD 3 `-k` set: 61 passed both ways; DoD 4: 2 on the cloud, 1 off, tail `re-read now`.
- Red-before on today's code:
  - T1 fails with AssertionError (repos line absent; the cap assert passes);
  - T2-T4 fail with AttributeError at the call (`cloud_text`, `CLOUD_ROADS`, `repos_text`), not at collection.

## Trail

Read: the draft and first review (whole); session_start.py (constants..run); journal.linked_worktree; test_start_tools.py (block6, test_cards_line_and_cap); TESTING.md item 5; budgets.json; the mechanisms.json row; size_ratchet `figure`; the sibling drafts (Grep).

Commands were run in /tmp/claude-0/s/474157687736/scratchpad: t-10338WAS-apply.py, t-10338WAS-measure.py, outputs t-10338WAS-out-*.txt. The measured starts are live hook runs with `resume` and CLAUDE_ENV_FILE pointed at the scratchpad.
- apply -> `52 +, 3 -`, ast parses.
- rows on today's code: `4 failed in 0.69s`; on the draft code: `4 passed in 0.67s`; on the draft code off the cloud: `4 passed in 0.61s`.
- BOOT at 6104 B, emitted bytes with a session id / without one:
  - today, cloud: 9394 / 9239
  - today, off the cloud: 9393 / 9239
  - draft, cloud: 9466 / 9371; with a session id, levels -1..5 are 9939/9810/9520/9465/9465/9316/9046
  - draft, off the cloud: 9404 (level 0) / 9379
- BOOT restored from the main checkout's bytes (sha256 4a003db405aa34af):
  - today, cloud and off the cloud alike: 9311 (level -1) / 9447 (level 0)
  - draft, cloud: 9438 / 9289
  - draft, off the cloud: 9451 / 9297 (level 1)
- linked worktree t-10338WAS-3 (draft code, BOOT 6104 B, cloud, no session id): 9231; levels 4/5 are 9501/9231.
- `size_ratchet.figure` before/after: tests 16247/16307, product 22371/22412.
- `dispatch.py context --all --owns forge/mechanisms.json` -> `52 outside owns`.
- `git rev-parse origin/main` -> d7ed7de3; `merge-base --is-ancestor d7ed7de3 HEAD` -> rc 1.
