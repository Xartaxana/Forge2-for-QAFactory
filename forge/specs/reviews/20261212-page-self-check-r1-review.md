# Plan critic re-review: page self-check spec r1 (audit item 12), t-10196PKP

Reviewed: forge/specs/20261212-page-self-check-spec.md at 9efa73ac (r1); fix diff sc-r1.diff (r0 63335eb7 -> r1 9efa73ac) against the r0 review's findings 1-7 (forge/specs/reviews/20261212-page-self-check-review.md), the y1 pair and the Lead's rulings after r0 (rulings file, "Self-check spec": finding 2's call, F5 (a), the 41969 B file kept whole). Scope as dispatched: the fix diff only.

## Verdict lines

- finding 1 (p6 breaks test-design's landed count): fixed -- OLD `just below, at and just above` gone, NEW `taken with its three values` verbatim; Readers line added; test-design witness 6 lines on HEAD and 6 on the build (r0: 6 -> 7)
- finding 2 (p17 misses item 16's equality and who-allowed): fixed -- p17 NEW verbatim as the r0 fix; E stand key moved to `read again just before you chose?`; section C adds equality; y1 widens N1 to the stand row's `critic_criteria` per the Lead's ruling; residual "and when" -> finding 1 below (not blocking)
- finding 3 (p5 pointer questions unanswerable from the page): fixed -- NEW verbatim; E `headings_in_order` string stays a prefix (witness PASS)
- finding 4 (c3d stored-copy clause): fixed -- NEW verbatim; reads in place on the build with c3e and K4 (none stored, K4 line form, head line, X rows)
- finding 5 (K4 question / context / words in code): fixed -- c4 both NEW spans verbatim; c3a names `how_checked_head` "(it lands with `pages_check.py`)"
- finding 6 (F2 reading line scope): fixed -- c3e NEW verbatim; E `means these context lines (f2)` present on the build
- finding 7 (W-81 `open`): fixed -- section C line for the Lead at landing, through the words tool (ruling: the Lead's at landing)
- y1 (the stand row's `critic_criteria`): fit_with_fixes -- OLD once in the index (line 470), one added line, index loads as JSON, 4 criteria; finding 1
- F5 (a) (the craft-pages `cost`): fit_with_fixes -- finding 2 (the ruling is not in N1's owns or DoD)
- tests (Q5): fit -- witness over E: build PASS, HEAD FAIL 86 lines; the new y1 key bites on HEAD (`factory/data/craft-pages.yaml: missing 'compared equal ...'`); no test file added
- one road: fit -- y1 takes the index road every page row takes (`critic_criteria`), one writer (S1); F5 takes R5's one road for an index edit
- factory node: fit -- `project differs:` and `free agent:` unchanged from r0 (section 1), the stand criterion is outcome words, no form
- DUPLICATION AND CONSISTENCY: fit -- p17 bullet 4 and y1 say one rule to two readers (the agent's self-check, the critic's criterion), the same split r0 drew on every page from Outcome and index criteria (section 2) and F1 (a) ruled; none found beyond it: grepped the y1 words over factory/ (`a block names its owner and the change that ends it` -i: stand.md 1, the index 1)
- CODE QUALITY: none found: no code in the diff (fences and inline pairs are page, index and spec prose)
- VARIETY: fit -- an unknown equality condition is "not equal" (item 16 Craft), p17/y1 ask whether it was compared; no block, no silent default, no hand-off added
- architecture: fit -- AR touched as r0 (W-81, W-407JGZ, AR-10 told at entry); y1 adds no reader or form: the index's `critic_criteria` -> `pages_check.py` (unbuilt) -> stand How checked, and the critic rows (assignments.yaml) read it, walked both ways
- class completeness: the 7 r0 findings, item 16's "for item 12" line term by term (section D) against p17, y1 and section C, item 16's Craft bullets on substitution, the 16 landed E-section specs (HEAD vs build), the mechanisms.json `cost` measured; residuals in findings 1-2
- probe: none -- plan gate, no new behaviour code; the witness on the scratch build with its HEAD control stands in its place
- overall: fit_with_fixes -- r0 findings 1-7 all fixed verbatim, build PASS, landed keys equal, refs green; two non-blocking fixes (item 16's "when" in p17/y1; F5 (a) not in N1's owns/DoD)

## Findings

1. Not blocking (fix before merge). p17 bullet 4 and y1 drop item 16's "and when". Item 16's for-line (forge/specs/20261212-stand-substitution-spec.md, section D, "for item 12") asks the stand How checked and its `critic_criteria` for "what kept the planned one out and when"; its Craft keeps "what kept the planned one out (who held it or what failed, and when you saw it)" because "a busy or down stand is a reading at a time". Input: a result "ran on stand B; A was held by the load test; allowed by the person's answer", no time. Output: every clause of p17 bullet 4 and of y1 answers yes; item 16's rule wants the time. The r0 review's own NEW dropped it (the designer copied it verbatim), so this is r0 finding 2's residual. Surface: the term-by-term carry of a sibling's for-line; neighbours walked: equality (present, "equal on what the check depends on" as item 16 words it), who allowed (present), allowed for that check (present), chosen before (present), needs-own-stand open (present), busy read just before (present), re-probe of an earlier equality at use (item 16 Craft, not in its for-line: not owed). Fix, spec section A:
   - p17 OLD `are the stand used, what kept the meant one out and who allowed the other all said,` NEW `are the stand used, what kept the meant one out and when it was seen, and who allowed the other all said,`
   - y1 NEW line OLD `what kept the meant one out and who allowed the other; a check` NEW `what kept the meant one out and who allowed the other, and when the obstacle was seen; a check` (the E key on craft-pages.yaml stays a substring; no E change)
   - section C, item 16 line, OLD `the stand used and the first obstacle are both said;` NEW `the stand used, the first obstacle and when it was seen, and who allowed the other are all said;` (the for-line's "in these terms" now names every term p17 asks)

2. Not blocking (fix before merge). F5 (a) is ruled but not carried: N1's owns line names factory/craft, part2b and the index only, and the DoD reads "`git diff --stat` shows only N1's files"; section 1 says only "mechanisms.json: F5". Input: the Lead builds N1's manifest from its owns line. Output: the builder cannot write forge/mechanisms.json (or its edit fails the DoD's stat line), and the `cost` stays "581 nonblank lines, 26390 bytes" while the built index measures 582 nonblank lines, 26722 B (commands in Trail). R5 already grants the landing node that file, so the fix is a carrier only. Fix, section 1:
   - N1 owns, after the index entry, add: `, /home/user/Forge2-for-QAFactory/forge/mechanisms.json (the craft-pages `cost` only; F5 (a), R5)`
   - DoD (N1), after `the index still loads as JSON`, add: `; the craft-pages `cost` re-measured by command (`grep -c .` and `wc -c` of the index) and its output in the report`

## Seam and class notes

- Item 16 r1 is accepted with small fixes pending; p17 and y1 now use its equality ("compared equal on what the check depends on") and who-allowed words. Item 16 says "the planned one", p17/y1 "the meant one": section C lets p17 take item 16's words at landing; y1's E key pins "the meant one out", so a builder that rewords p17 alone leaves y1 on "meant" -- the same meaning, no key breaks; noted, not a finding.
- K4's `self_check_open` / `self_check_close`: absent from the index `common` today (keys: rule, manifesto_goal, read_when_head, critic_read_when, path_line, entry_line, critic_criteria); K4 is `pages_check.py`'s key and its builder lands them with their values, which c3a quotes (T1, T2). Consistent with r0 finding 5's fix.
- S3 order and S1 hold: y1 is the one row the ruling grants; stand.md body stays item 16's. Item 16's witness: 62 lines on HEAD and on the build (it has not landed; equal).
- File size 41969 B kept whole by the Lead's ruling; the two fixes add about 150 B.

## Spot-checks

- Each r0 NEW is in r1 verbatim (script over the r0 review's NEW strings: all present; the OLD spans of findings 1 and 2 gone; finding 4's old NEW gone).
- Build PASS; HEAD control FAIL, 86 lines (r0: 85; the new index key adds one).
- 16 landed E-section specs: witness output equal on HEAD and build, all 16 (test-design 6/6).
- refs.py on the build: `refs: green`, exit 0; control on the repo: `refs: green`.
- Premise re-run (Readers, y1): `"id": ?"stand"` over forge/specs 0; control `"id": ?"[a-z-]+"` 24 lines (grep -c summed), as the spec says.
- Index stale claim: HEAD 581 nonblank, 26390 B (equals the `cost`); build 582, 26722 B.
- ASCII and no CR in the built index: 0 lines match `[^\x00-\x7F]|\r` (control: the same grep finds 1 line in the rulings file).

## Trail

- Read: the r1 spec sections 1, A head, C, E, Readers (offsets 20-110, 300-380); sc-r1.diff whole; r0 review whole; rulings "Self-check spec" and R5; item 16 spec lines on equality, who allows, busy reading and its "for item 12" line; the index's stand row; witness.py; t-10189PKP-1/apply.py.
- Ran (scratch /tmp/claude-0/s/677096537136/scratchpad/t-10196PKP-1): `git archive 9efa73ac | tar -x -C tree`; `apply.py` (r0's, plus y1) -> 20 page pairs, 12 part2b pairs, `y1: applied at line 471 ; stand criteria 4`; `witness.py tree <spec>` -> `PASS` exit 0; `witness.py . <spec>` -> exit 1, 86 lines; per landed spec `witness.py . f` vs `witness.py tree f` sorted md5 -> 16 equal; `refs.py --root tree check` -> `refs: green` exit 0; `grep -c .` / `wc -c` on HEAD and built index -> `581 nonblank, 26390 B` / `582 nonblank, 26722 B`; `diff -U0` of the index -> one hunk `@@ -470,0 +471 @@`.
