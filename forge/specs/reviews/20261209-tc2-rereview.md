# TC-2 re-review r1 -- critic t-9844JGZ (09.12.2026)

Re-reviewed: forge/specs/20261209-tc2-analyst-cases-draft.md r1 (HEAD 3732a7227a61), against forge/specs/reviews/20261209-tc2-review.md only. Fix diff: `git diff acbe1c87f7b1 3732a7227a61 -- <draft>`. The F2 reversal (TC-2 keeps K10, applies before TR12) and Lead rulings r1/r2 are not re-opened.

## Verdict

- TC-2 draft r1: fit_with_fixes -- 0 blocking findings. F1-F7 are fixed. Two new fixes do not block: N1 (AC7, AC8, AC10) and N2 (s9 seam).
- F1 (AC8, AC1, s1 SUBJECT, AC10, AC11, edges): fixed -- the mark is tied to `stage: reds` / `tests`, the judged version is the chain's latest `tests` row, and any other live stage is listed with no mark. CASE-5 and {mixed chain} were added. No new defect.
- F2 (AC10, s3, s8, s9, Head apply order): fixed as reversed -- "AC10 before TR12". AC10's tail «no row id (K3; W-416JGZ).» is unique (spot-check 2). N2 is the seam leftover.
- F3 (AC13, AC14, AC15, AC16, AC18, s1 axis 6, edges): fixed -- one road: her word -> the project's form found -> `export-cases.md`. The group's `form` is taken as that road's result. Direct entry walks the road itself. A later form word is re-laid by C3-7. No new defect.
- F4 (AC7, AC8, AC10, AC11): fixed as asked, but the fix opened N1.
- F5 (AC7, edge `to_report`): fixed -- "the version G4.C judged", with its open G4.C findings named. The edge now has a passage (AC7) behind it.
- F6 (Head apply order, s9): fixed -- "AC5 before TR5". s9 names RD4, AC5 and TR5 per cell. The resulting cell, as s9 quotes it, matches TR5's New.
- F7 (s1 contradiction 1): fixed -- it is now a paraphrase with no quotation marks. The head quote is verbatim (spot-check 3).
- class completeness: walked -- the provenance surface of `tests_from_judged` and AC7's created clause (N1), the K-key pointers of both drafts (N2), and the leftover wording "another stage" / "accepted" (none left outside fork text F-TC2-3 (b), which is ruled).
- one road (Q12): fit -- F3 closed the second form chain. The mark rule now has one form in s1, AC1, AC8 and AC10. Every live case takes one delivery road.
- factory node (project differs / free agent): fit -- both answers name the form by stage 4's road (s1, AC16, AC17).
- VARIETY (axis 6): fit -- "widens, no new value", walked against TA28 (AC18). An unknown form gives `form: default`, said, with no block.
- tests (Q5): fit_with_fixes -- the CASE-5 row kills r0's "another stage" rule (under r0's AC8, CASE-5 lists `reworked`). The `tests_from_judged` row is weak: N1.
- probe: none -- plan gate, there is no code to mutate.

## Findings

**N1 (fix before apply, does not block; AC7, AC8, AC10; RULES Delivery and reporting "a report never changes the meaning of a role's own verdict"; s1 direction of error; P30).** AC8 defines `tests_from_judged` as "the live tests its `checks` link to (`links`), automated from that version". AC7 has the report say a reworked case's tests were "automated from that version, not from this rework". AC7 also says of a created case "no test automated from it". Code holds no case -> test link (TA2: `from` is on the case, and `links` key on obligations), so the facts cannot know which version a test came from. The draft's own edge, "a `tests` shortfall after `reds`", makes the claim false: "the analyst case is live ... the automator reads it".
- Input: CASE-3 is `tests` -> `reds` (rework). A shortfall reopens `tests` for CHK-3. The automator writes TEST-3b from the live `reds` row, and G4.C finds nothing about the case. Output: the facts list TEST-3b in `tests_from_judged`, and the report says it was "automated from that version, not from this rework". Both are wrong.
- Sibling: a created CASE-2 whose check gets a test in the same shortfall. The report says "no test automated from it", which is also wrong.
- Surface: test provenance read against analyst rows. Neighbours walked: a check walked by two cases (the default is one case per check, L24 / TA2, so this is rare and needs no other fix), a test repaired at `reds` under G5.4 (it falls under the same seq rule), and an absent `links` row (the list is empty, which is safe).
- Fix: keep the facts to data. A live test linked to the case's checks whose row `seq` is below the analyst row's `seq` is listed as written before the rework. A later one is listed apart, as written after it. AC7's created clause becomes "no test automated from it at stage 5; a test written from it after a shortfall named". In the K10 row (AC10), CASE-3's `tests_from_judged` should name its own test and not CASE-1's, and the row should add one test written after the `reds` row, listed apart. That gives the row killing power against a mutant that lists "all live tests" or "every linked test".

**N2 (fix, does not block; s9 seam "tests-row TR12", s3; seam note).** s3 and s9 move TR12 to K11 but stop at "TR13's Old (C3-5 test) is disjoint from AC11's". TR13's New still ends "facts per group (K10)". If the parallel TR round renumbers only TR12, part3 carries two "(K10)" test pointers: AC11's and TR13's, which then means K11. That is the ambiguity F2 named. Fix: in s9 (and in s3's key line), name TR13's "(K10)" pointer as becoming "(K11)" in that draft's round. That makes it the seam call the next node must keep.

## Seam and class notes

- TR12's r0 Old «no such question or pass names -> its state alone.» still matches once inside AC10's New. Left as it is, TR12 would insert between AC10's first sentence and K10. The parallel TR round's anchor on the unique tail settles this, and this draft needs no edit.
- Analog, not of this fix: TC-1a2 TA24 (A32 L24) lists the form as "(found, C3-6, or her word; else ...)" with no order. TC-1a s1, AC15 and AC16 order "her word -> found -> default". This is in forge/specs/20261208-tc1a2-delivery-draft.md TA24, outside this node's owns, and named for the Lead. Whether the two orders diverge in practice: `estimate, not verified`.
- I suspected that `reds` reads no `questions` (her form word) and checked it: context.py "hands everything, forbids nothing" (part3 C3-2, W-353). There is no gap.

## Spot-checks

1. Olds: a script over every `Old: «...»` of AC1-AC18 found each exactly once. AC5, AC7, AC8, AC10 and AC11 are in part3. AC1-AC4 and AC6 are in TC-1a. AC9, AC12-AC14 and AC18 are in TC-1a2. AC15-AC17 are in RD-1. None is in the frame, part3b or part6 at HEAD. This agrees with the Lead's count of 21.
2. AC10 tail «no row id (K3; W-416JGZ).»: 0 in part3 and 0 in every other `2026120[89]-*.md` draft. It occurs once among TC-2's News (AC10). Positive control: `W-353` gives 8 in part3, while W-416JGZ gives 0 there.
3. Head quote of W-416JGZ: substring of forge/owner-words.yaml -> True, and it occurs once in the draft.
4. TR5 New «reds, bugs, exits / delivery, runs, findings» applied over AC5's New gives s9's quoted cell (read at TR5).
5. C3-7 re-laying for a later form word: TC-1a2 TA20 and TA28 ("re-laying them in a form word given after stage 4, writes no content"). F3's edge carrier holds.
6. The automator reading the analyst case after a shortfall: the draft's own s4 edge. This is N1's carrier.

## Trail

- Read: the r0 verdict whole; the r1 draft whole; the fix diff (old and new lines of every touched passage); TC-1a TA2 and its s1 variety walk; TC-1a2 TA20, TA21, TA24 (L24), TA28; tests-row TR5, TR12, TR13; part3 C3-2 table rows `tests` and `reds`, and `context.py` in C3-2; part4 A3 amends; frame 2a Sections.
- Commands: `git status --porcelain` -> one journal file modified, not mine. `git diff --stat acbe1c87f7b1 3732a7227a61` -> the draft 133 lines changed. Python counts of the Olds, the tail and the quote, results above. Scratch: /tmp/claude-0/s/162320899550/scratchpad/t-9844JGZ-1.
