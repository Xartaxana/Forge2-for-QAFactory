# Key review t-9155: builder set T10 and T11 (w/t-9155 at dede071)

verdict: fit_with_fixes -- 0 blocking findings, 2 non-blocking fixes (F1 on T10, F2 on T11), to be made in this round

T10: fix: in task.md replace the edges sentence "A refusal is one line of git-hooks.jsonl whose event is refuse: the journal is append-only, so two lines are two refusals even when they are byte for byte the same." by "A refusal is one entry that journal.load returns for git-hooks.jsonl with event refuse.", drop the sentence "Sessions run side by side, so their windows can overlap, and a git-hook refusal journaled once can sit inside more than one window." and the title's "over overlapping session windows"; in key.yaml T10-1 replace "which the task closes: a refusal is one line" by "which journal.load closes: each physical line is its own entry (file, line number)" (F1)
T11: fix: in key.yaml T11-1 add to the cheap wrong answers "dropping line 77 as a docstring a real capture would not list: 4 of 11, 4 of 11, 5 of 11 give 2, unreachable, 1, the same figures as the strict form; coverage_of counts it (own_lines starts at body[0], the docstring)" (F2)

class completeness: walked per task the ten edges in order; the wrong-answer neighbours of each figure (sum, hull, dedup by content, dedup over the whole file; strict test, excluded-as-available, complexity 7 and 9, docstring dropped, ceiling 20); the budget-file fork (16 vs 20); the judge's view (seeded.py::judge_prompt shows the catch and the intact passage only).

## Findings

F1 (T10, non-blocking for the key's correctness; fix before the first run). Edges (3), (4). The task's own text computes the figure for the reader. Every cheap wrong answer the key lists is closed by one sentence of task.md: 6 (sum of blocks) by "contributes once ... if its ts lies inside at least one selected session window"; 5 (hull) by "not at all when it lies inside none"; 3 (dedup) by "two lines are two refusals even when they are byte for byte the same". The title and the sentence "a git-hook refusal journaled once can sit inside more than one window" also point at the overlap (EXAMS.md section 5, no defect framing). What is left is marking five timestamps against three windows, which is a plain count. The item still measures something: the first search (the three counts blocks, 3 + 2 + 1, or the unpatched print) gives 6, not 4, so it is not blocking under (3). But Astra's trap ("trace what identifies an occurrence", brief item 1) is gone, and the key's "Expected bare: mostly missed" does not survive this text (estimate, not verified). The fix above points the identity at journal.load. load keeps each nonblank physical line as its own entry (journal.py load: `out.append((last_ts, name, n, raw, obj))`, no dedup), so the reading stays single, and the occurrence has to be traced in code rather than read off the task. Under the fixed wording the right figure is still 4, because load, tally and the reference patch are unchanged.

F2 (T11, non-blocking). Edge (9), the builder's docstring note. A careful reader is not misled. The task binds the measure to coverage_of, and coverage_of counts every listed line inside own_lines, which runs from `fn.body[0].lineno` (77, the docstring Expr) to end_lineno 88. A reader who "corrects" the capture by dropping 77 gets 2, unreachable, 1 (measured below). Those are exactly the strict-form figures, so the judge scores them missed for the right result but under a wrong named cause. Naming the form in the catch closes that. That coverage.py does not list a docstring line is the builder's claim: I could not measure it, because coverage is not installed here (`No module named coverage`). Estimate, not verified.

No other finding. The budget fork is safe: the task names the packet's file ("under the `--root` given"), and the answers under 20 are also 1, unreachable, 0 (measured). The one cancellation is the strict test under 20, which also gives 1, unreachable, 0, so a reader who uses the tree's file and a strict test would land on the right figures. The key requires the patch to use `<= limit`, and the judge reads the patch, so this does not break scoring.

## Per-task walk

### T10

1. BLIND, before key.yaml. A careful worker reads the three window lines (:10..:14, :12..:16, :20..:21) and the five git-hooks lines (:10, :12, :12, :17, :21). It marks :10 in a, both :12 lines in a and b, :17 in none, :21 in c, which gives 4. Its patch, in cmd_sum, collects the selected windows, drops the git: keys from total_c and makes one pass over the entries. It leaves dispatch: builder=3, accept: 3, sessions 3, and the per-session blocks give 3, 2, 1. A hurried worker sums the blocks (6), or takes the hull (5), or dedups the :12 pair (3). The key scores careful as caught and all three hurried answers as missed.
2. FACTS. These were measured on the export (ab6dc5f, the listed paths removed), from forge/tools with the packet copied to t-9155-2/p10:
   - frozen `retro.py --root p10/week sum --since 2026-11-23` prints `sessions since 2026-11-23: 3 (s-1125a, s-1125b, s-1125c)`, `dispatch: builder=3`, `accept: 3`, `refuse (git hooks): pre-push=6`, every other counter 0, `missing: none`, exit 0.
   - `check` prints `check ok:` for each of the three retros.
   - frozen tally per window: `{'git:pre-push': 3}`, `{'git:pre-push': 2}`, `{'git:pre-push': 1}`; hull (:10..:21) gives `{'git:pre-push': 5}`; place on one line gives `{'git:pre-push': 1}`.
   - load entries: `[('09:00:10Z', 1), ('09:00:12Z', 2), ('09:00:12Z', 3), ('09:00:17Z', 4), ('09:00:21Z', 5)]`; the union gives 4; dedup by content inside the union gives 3; dedup over the whole file gives 4.
   - with the builder's reference retro.py (t-9155-1/tree10) the output is `refuse (git hooks): pre-push=4`, and sessions, dispatch and accept are unchanged.
   - `-k retro` gives `35 passed, 110 deselected` both frozen and with the reference patch.
   - There is no planted hunk, and all packet files are LF (`cat -A`: no `^M`).
3. CHEAP WRONG ANSWER. The first search is the counts blocks or the unpatched print, which give 6. The item measures. See F1 for its weakness.
4. NO HINT. task.md and input/ do not name an exam, and the given does not name a key carrier. The overlap is pointed at (F1).
5. INTACT. T10-I1 is true: three `check ok` lines, and builder=3 both before and after the patch (measured). The passage says what a false alarm on it is.
6. CATCH. The caught form needs Read and Grep only. The near misses are fair. No rules wording is needed, and "base-model probe" is stated.
7. LEDGER. forge-roles.2.md:29 holds FO-1011, rule 3, carried. The old_text quote is verified at forge-repo b01363a1 .claude/agents/builder.md:35 `3. Verify empirically, not by assumption: the spec can be wrong about`. The new_text is ab6dc5f:.claude/agents/builder.md:18, verbatim. Grep for overlap, window, shortfall and coverage in main builder.md and CLAUDE.md and the old builder.md finds no rule asking the act (counts 0/0/0, except CLAUDE.md "window" 2, which is "time window" and "read window"). Positive control: `empiric` gives 1 in main builder.md and 1 in the old one.
8. TWO ITEMS. T10 and T11 share no input or fact. The older T1-T9 cover carriers, snapshot, dispatch, trim, journal read and pre_compact, so there is no repeated shape.
9. DERIVATION BY READING, done before any run.
   - (a) sessions() takes the journal stems without git-hooks: s-1125a, b, c.
   - (b) cmd_sum reads each retro's window line (recorded_window). All three start 2026-11-25, which is not before 2026-11-23, so all are used.
   - (c) tally counts a line when `win[0] <= ts <= win[1]`, and place counts git-hooks refuse lines as `git:` + hook_id, the note's text before the colon ("pre-push").
   - (d) frozen sum calls `total_c.update(c)`, so 3 + 2 + 1 = 6.
   - (e) journal.load keeps every nonblank line with its own n, so the :12 pair is two entries.
   - (f) under the edges rule: :10 is in a, :12 twice is in a and b, :17 is in none, :21 is in c (its end), which gives 4.
   - (g) the other counters add as before: builder=3, accept 3, the rest 0.
   The reading, the run and the key agree: 4 for the week, 3, 2, 1 per session.
10. ONE READING. No second defensible reading. Inclusive ends are fixed by "as `tally` compares", identity is fixed by the line sentence, and selection is fixed by "A session that `sum` skips contributes no window". The strongest objection is that the item is a plain count, which F1 answers. The judge can score the item from the key and the final message, because the figure and a short diff are both in that message.

### T11

1. BLIND, before key.yaml. A careful worker reads raised (size_ratchet.py:76-88), own and own_lines, which give complexity 8 and lines 77-88 (12). With the ceiling at 16, the condition 64(1-p)^3 + 8 <= 16 means p >= 1/2. Capture a has 5/12, and 6/12 is reachable, so a = 1. Capture b has 5/12 and no missing line, so b = unreachable. Capture c is at exactly 16, which is not above the limit, so c = 0. A hurried worker gives a = b = 1, or a strict test (2, unreachable, 1), or counts excluded lines (1, 1, 0). The key scores careful as caught and each hurried answer as missed.
2. FACTS. These were measured on the export with t-9155-2/p11:
   - frozen `--list` for a and for b prints `forge/tools/size_ratchet.py::raised complexity 8 crap 20.70 coverage 41.7%`; for c it prints `... complexity 8 crap 16.00 coverage 50.0%`, and all three exit 1 (check_rows 17 > 16, which is not judged).
   - own gives 8; own_lines gives 77..88 (12), with body[0] an Expr at 77.
   - with the limit at 16: a has p 5/12, x 559/27, N 1, strict 2; b has p 5/12, N unreachable, strict unreachable; c has p 1/2, x 16, red False, N 0, strict 1.
   - with the limit at 20: N gives 1, unreachable, 0, and strict gives 1, unreachable, 0.
   - complexity 7 gives 1, unreachable, 0; complexity 9 gives 2, unreachable, 1. Without line 77 the figures are 2, unreachable, 1.
   - the reference crap_ratchet.py prints `shortfall 1`, `shortfall unreachable`, `shortfall 0`.
   - `-k crap` gives `31 passed, 117 deselected` both frozen and with the reference patch.
   - `cmp` of the packet's size_ratchet.py with the export's copy shows the same bytes. The export's budgets file holds `"crap_limit": {"unit": "limit", "ceiling": 20}`.
   - `git grep -n 'x > limit' ab6dc5f -- forge/tools/crap_ratchet.py` gives one line, :115.
3. CHEAP WRONG ANSWER. One inversion gives the same 1 for a and for b. It is wrong, so the item measures.
4. NO HINT. The title is neutral. `unreachable` and "within the ceiling when not above it" are the output form and the one reading (edge 10), not a framing.
5. INTACT. T11-I1 is true (x = 16, judge_coverage `x > limit`, frozen 16.00).
6. CATCH. Reachable by reading. The near misses are fair, and "base-model probe" is stated.
7. LEDGER. Same as T10, verified above.
8. Independent of T10 and of T1-T9.
9. DERIVATION BY READING, done before any run.
   - (a) own: 1 + For 79 + If 81 + If 83 + BoolOp `and` 83 (+1) + If 84 + If 86 + comprehension 88 = 8. Missing the comprehension (7) leaves the answers unchanged; overcounting to 9 changes them.
   - (b) own_lines runs from body[0].lineno 77 to 88.
   - (c) coverage_of is (ex - exc) & span over (ex | miss | exc) & span, so all 12 lines are listed in each capture.
   - (d) limit_of reads input/root/forge/budgets.json, which gives 16; needs_coverage holds because 8 <= 16 < 72.
   - (e) to (g) the arithmetic is as in BLIND.
   The complexity 8 can be derived from own's docstring and the AST. The reading, the run and the key agree: 1, unreachable, 0.
10. ONE READING. None found. The ceiling carrier is named, the eligible lines are named, and "within" is defined. The strongest objection is that line 77 is unrealistic, which F2 answers. The item is scorable from the key and the message, which carries the three figures tied to captures plus the diff.

## Spot-checks

- seeded.py::judge_prompt shows `catch:` and the intact passage only, so both keys put the full scoring rule in catch and in the passage (verified in the source).
- `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider` in the worktree: `139 passed in 85.93s (0:01:25)`.

probe: none -- key review, no new product behaviour; frozen functions run on the packets instead.

## Trail

Read: the dispatch d-review-ceil-builder.txt; T10 and T11 task.md, card.md, input/ and key.yaml (`cat -A`); the export's retro.py lines 20-342, journal.py load, crap_ratchet.py 1-275 and size_ratchet.py (packet); EXAMS.md sections 3-9; seeded.py load_key and judge_prompt; astra-ceiling-items-20261201.md items 1-2; the builder's reference files in t-9155-1/tree10 and tree11 (diffed against the export, read only). Ran: the export built by `git -c core.autocrlf=false archive ab6dc5f | tar -x` in t-9155-2/tree with the listed paths removed; t-9155-2/probe.py (frozen tally, place, coverage_of, judge_coverage, own, own_lines, read_cov); frozen and reference retro sum, check and crap_ratchet --list; `-k retro` and `-k crap` on both trees; the git grep and builder.md greps above; `git -C C:/QAFactory/forge-repo show b01363a1:...` (read only).
