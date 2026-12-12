# Plan critic: page self-check spec r0 (audit item 12), t-10189PKP

Reviewed: forge/specs/20261212-page-self-check-spec.md at 63335eb7 (unchanged at afb9a746: `git diff --stat 63335eb7 HEAD` names no reviewed file). Forks as ruled (rulings, "Self-check spec": F1-F4 all (a)).

## Verdict lines

- spec r0: blocker -- 2 blocking findings (1, 2); failure_class: recon (a landed key and a sibling's for-line not walked)
- section 1 (scope, invariants, variety): fit_with_fixes -- finding 7
- section 2 (the 20-page walk): fit -- 20 pages, stub once each, verdicts agree with the build
- section A (p1-p20): blocker -- findings 1, 2; finding 3 (p5) not blocking
- section B (c1-c7): fit_with_fixes -- findings 4, 5, 6
- section C (for-lines): fit_with_fixes -- finding 2 (the item 16 line lacks equality)
- section E (keys): fit_with_fixes -- the stand key follows finding 2; build PASS, control FAIL
- Readers: fit_with_fixes -- findings 1, 6 (blind spots)
- F1 (a): fit -- provision 2 and W-81 hold (Seam notes); residual finding 7
- F2 (a): fit_with_fixes -- finding 6 (the reading line's scope)
- F3 (a): fit_with_fixes -- finding 3
- F4 (a): fit -- the generated head line frames the criteria as a critic's; a free reader is not misled
- tests (Q5): fit -- witness over E: HEAD 85 FAIL lines, build PASS; no test file added
- one road: fit -- one form (T1, bullets, T2, stub) on all 20 pages, one K4 check; F3's three pointer pages are an ordinary condition of the task, not an exclusion
- factory node: fit -- `project differs:` and `free agent:` present (section 1); free agent answered with an `estimate, not verified` label
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- finding 5 (T1, T2 and the new head line have no data home; K4 would need them in code)
- CODE QUALITY: none found: no code in the diff (spec and page prose only); grepped `def |import ` over the spec's fences: 0
- VARIETY: fit -- an unanswerable question is said with why and never counts as checked (T2): no block, no silent pass, no hand-off to the person
- architecture: fit -- touches the told-at-entry invariant (W-81, W-407JGZ, AR-10) and one-home (provision 2); producer `gate-rules.yaml` -> generator -> context due lines walked both ways (C3-2 POINTER prints them "by C2-1's How checked generator"; the pointer spec closed "X rows in due lines")
- RULES headings touched: Writing factory code (terse; +12997 B on pages, read on action) fit; Universality (outcomes, not forms) fit; Universality "closed variety lives in data" -> finding 5; One action, one way fit; Continuity between stages not touched
- class completeness: 20 pages, the three Craft self-checks, 16 landed spec witnesses (HEAD vs build), item 16's for-line, part2b C2-1/C2-2, part3 C3-2, the `told at entry` cards; none left beyond findings 1-7
- probe: none -- plan gate, no new behaviour code; the witness run on the scratch build with its HEAD control stands in its place

## Findings

1. BLOCKING (merge). p6 breaks a landed key. Input: the build. Output: `python3 -I td-1/witness.py <build> forge/specs/20261211-test-design-page-spec.md` adds `count 'just below, at and just above' test-design.md: 2, want 1` (HEAD 6 lines, build 7; every other landed spec equal). The spec's Readers say landed keys "still green"; not reproduced. The key measures where a technique is defined (that spec's S6). Fix, spec section A p6, bullet 2:
   OLD `- Is each edge of an ordered range taken with its values just below, at and just above, or left with a reason?`
   NEW `- Is each edge of an ordered range taken with its three values, or left with a reason?` (the page's Outcome words). Readers: add "landed global_counts over factory/craft walked (16 specs, HEAD vs build)".

2. BLOCKING (merge). p17 misses item 16's core rule. Item 16's spec (forge/specs/20261212-stand-substitution-spec.md, section D, "for item 12") asks the stand How checked for: equality compared before the check (goal, build, settings and flags, data, account and rights), who allowed the other stand, what kept the planned one out and when, a busy reading recent. p17 bullet 4 asks none of equality or who allowed. Input: a free request ran the check on stand two with another build, allowed and chosen before; output: all four p17 questions answer yes, the self-check passes a result item 16's Craft calls not equal. Fix, p17 bullet 4:
   OLD `- If you used another stand than the one meant: was it allowed and chosen before the check, are the stand used and the first obstacle both said, does a check that needs the first stand stay open, and was a busy stand checked again first?`
   NEW `- If you used another stand than the one meant: was it allowed for that check and chosen before it ran, compared equal on what the check depends on, are the stand used, what kept the meant one out and who allowed the other all said, does a check that needs the meant stand stay open, and was a busy stand read again just before you chose?`
   E: stand `present` "was a busy stand checked again first?" -> "was a busy stand read again just before you chose?"; section C's item 16 line adds "compared equal on what the check depends on". The same for-line asks the stand row's `critic_criteria` (craft-pages.yaml), which this spec says is "none owed": proposed node for the Lead to open (owner of the call: Lead) -- widen item 12's owns to that one row's `critic_criteria`, or a node after item 16 lands; not a line to relay.

3. p5 (and F3): T1 says "they need nothing beyond this page", but the pointed-to Craft self-check of check-selection.md names the levels page and the `test-design` page and the story and "register, check, Then; a hand-over" (Grep over its subsection: 3 lines). Input: a free request with check-selection.md alone; output: two questions unanswerable from the page, against the dispatch edge. Not blocking (T2 catches it as said, a note's cost). Fix, p5 bullet 1:
   OLD `- Ask each question under Self-check before you finish, above.`
   NEW `- Ask each question under Self-check before you finish, above. Where one names another page, the story or a hand-over, ask instead: does a check on a high rung say why no lower level can observe it, does each technique you used name its occasion in the request or the product, and does one requirement followed from its source reach its check and Then with no word lost?`
   (the E `headings_in_order` string, period included, stays a prefix of the line).

4. c3d keeps a stored-copy clause that F1 removed. NEW ``; the generator regenerates them on every change of `gate-rules.yaml` or `stages.yaml` (K4 equality).`` -- after F1 the due lines are stored nowhere (printed at each context), and K4 NEW has no due-line equality. A `pages_check.py` builder reading it looks for a file to compare. Not blocking. Fix:
   OLD (c3d NEW) as above
   NEW ``; the generator builds them from `gate-rules.yaml` and `stages.yaml` at each context, none stored (K4: line form, head line once, X rows).``

5. K4 (c4) as written: (a) "with at least one question between them" -- the build has 0 lines ending `?` in check-selection.md and test-case.md (count command in Trail); a code check reading "question" as a `?` line reds two pages the spec writes; (b) "a context lacking a present X row -> red" sits in `pages_check.py`'s keys, which renders no context; (c) T1, T2 and the head line "Where your work has a critic, ..." live only in prose and pages, so K4's presence check puts their words in code (RULES Universality: phrasings live in one data table; C3-2: "the code holds none of their words"; the index `common` already holds `read_when_head`, `path_line`, `entry_line`). Not blocking. Fix, c4 NEW:
   OLD `every page's How checked holds the two shared self-check lines with at least one question between them,`
   NEW `every page's How checked holds the two shared self-check lines, the index `common` entry's `self_check_open` and `self_check_close`, with at least one bullet line between them,`
   OLD `the context's due lines hold the line form above, their head line once (W-407JGZ), the X rows present in `gate-rules.yaml` beside the due rows, a context lacking a present X row -> red (A27);`
   NEW `the generator's due lines for each stage hold the line form above, their head line once (W-407JGZ), the X rows present in `gate-rules.yaml` beside the due rows, a stage's lines lacking a present X row -> red (A27);`
   and c3a NEW names the head line as the `common` entry's `how_checked_head` (the keys land with `pages_check.py`; craft-pages.yaml unchanged now).

6. F2's reading line misses two phrasings that still place a gate's work in How checked: part2b C2-2 edges "a gate's job -> How checked only (one home)" and part3 C3-2 "(the `after_critic` rows run after the critic reads, ..., as How checked says)". The Readers grep (`told at entry[^.;]*How checked`, 10 lines; reproduced) cannot see them. A page author under C2-2 puts a gate's job in How checked, against c3a NEW. Not blocking. Fix, c3e NEW last sentence:
   OLD `A card that says a gate row is told at entry by a page's How checked, copied into it or regenerated in it (A21) means these context lines (F2).`
   NEW `A card that puts a gate row or a gate's job in a page's How checked (told at entry by it, copied into it, regenerated in it, standing in it, or as it says; A21) means these context lines (F2).`
   (E's `means these context lines (f2)` stays.)

7. W-81's `open` (forge/owner-words.yaml) reads "every exit check stated on the stage page before the work (`## How checked`), is card C2-1"; after F1 it names the wrong place and no line of the spec updates it. Not blocking. Fix: section C adds "for the Lead at landing: W-81 `open` -> the exit checks told at entry by the context's due lines (C3-2 POINTER, C2-1 How checked), through the words tool".

## Seam and class notes

- F1 against BOOT provision 2 ("each page says how the work will be judged, and the critic judges by that same page"): the critic's judgment stays on the page -- common criteria, the page's `critic_criteria` and now the self-check (assignments.yaml critic rows "answer each How checked criterion"); gate rows are judged by code at a stage's exit (provision 4), a stage's property, not a page's. One home improves: at HEAD the due lines stood in pages and in the context (C3-2 POINTER); after F1, `gate-rules.yaml` -> context only. Kept.
- F1 against W-81 (a rule demanded at exit must be told at entry) and W-515PKP (only the assignment and pointer at start, pages on action): a page read on action cannot tell at entry; the context's due lines can (W-519PKP). F1 is closer to W-81's words than HEAD. W-407JGZ's line form moves with the lines (c3).
- Seams S1-S4: owns stay inside S1; S3 order holds (finding 2 is the seam to take); item 15 disjoint, its witness equal on HEAD and build (22 lines). Landed keys: equal except finding 1.

## Spot-checks

- Witness on the build: PASS. Control on HEAD: FAIL, 85 lines (first: `requirements.md: missing 'obliges nothing" with the reason?'`).
- refs.py check on the build: `refs: green`, exit 0 (control on HEAD: green).
- Each OLD hit once on 63335eb7: 20 stubs, 12 part2b spans (apply.py asserts count 1 per OLD).
- One hunk per page inside How checked: `diff -U0` hunk count 1 on all 20 pages.
- ASCII, no CR: 0 of 20 build pages match `[^\x00-\x7F]|\r` (control: the same grep finds 83 lines in the Russian audit-fixes plan).
- Sizes: factory/craft 249455 -> 262452 B (+12997; spec estimate about 14 KB); part2b 46377 -> 48473 B (+2096; spec estimate about 1.3 KB).
- Self-check sources: each bullet's key terms grepped in its page; every bullet traces to its Outcome or Craft.
- Premise re-run: `told at entry[^.;]*How checked` -> part4-2 5, part4 1, part10 2, part6 2 = 10, as the spec says.
- `gate rows: none yet`: part2b 1 (control), part3 0 -- the context prints the generator's output (C3-2 "by C2-1's How checked generator"), so c6 needs no C3-2 pair.
- base 63335eb7 is origin/main: not measured -- no origin/main ref (remote branches are ccr-* only).

## Trail

- Read: the spec, witness.py, rulings whole; BOOT provisions; W-81, W-407JGZ, W-496PKP, W-515PKP; part2b C2-1, C2-2 edges; part3 C3-2 POINTER; item 16 spec B and for-lines; audit plan item 12; RULES Writing..Continuity; the three Craft self-checks; all 20 How checked.
- Ran (scratch /tmp/claude-0/s/677096537136/scratchpad/t-10189PKP-1): `git archive 63335eb7 | tar -x -C tree`; `python3 -I apply.py tree <spec>` -> 20 page pairs and 12 part2b pairs applied; witness on tree `PASS`, on the repo 85 lines exit 1; `refs.py --root tree check` `refs: green`; every E-section spec's witness on repo and tree -> equal but test-design 6 -> 7; `grep -c '?$'` over each self-check -> check-selection 0, test-case 0, others 1-4.
