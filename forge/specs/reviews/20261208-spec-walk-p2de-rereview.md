# Re-review t-9641: fix round of p2d (A1-A6) and p2e (A7-A23) (critic, 08.12.2026)

Object: `git diff 0a0e410 d727e90` of `forge/specs/20261208-spec-walk-p2d-draft.md` and `-p2e-draft.md` (the working tree equals d727e90 for both). Verdict under re-review: `forge/specs/reviews/20261208-spec-walk-p2de-review.md` (t-9623). Rulings: `forge/specs/20261208-spec-walk-p2-4-seams.md` U1-U19, U1 as corrected by W-383. Base of the Old quotes: cd2b6e0 (`git show cd2b6e0:<file>`; cd2b6e0 is an ancestor of d727e90, and part 3, part 4 and part 4-2 are unchanged between them; the frame differs only in its F9 note). References are by passage id, never by line.

## Verdict lines

- p2d: fit_with_fixes -- D1-D7 fixed. U5, U9, U10, U16 and U17 are applied. One new seam defect: N1 (fix before apply, in F-p1). Blocking findings: 0.
- p2e: fit_with_fixes -- E1-E5 fixed. U1, U7, U8, U9 and U10 are applied. Three new defects came in with the fixes: N1 (the A7 side), N2 (A9 #2), N3 (A14, the W-380 sibling). All are fix before apply. Blocking findings: 0.
- Old quotes: fit -- p2d 73/73 (60 part 4, 12 new part 4, F-p1 1 in the frame) and p2e 78/78 (75 part 4-2, 3 part 3 in section 3b) each give `str.count` 1 and a `grep -F` line count of 1 at cd2b6e0. No spans overlap. No New holds another Old. All 17 p2e insertions land at a line end.
- line references: fit -- the two drafts hold 0 `<file>.<ext>:<n>` or `partN:<n>` tokens (positive control on `part3:34 x.md:3`: 1). `refs.py check`: green.
- sizes: fit -- p2d 39859 bytes, p2e 39831 bytes (`wc -c`).
- two questions (factory node): fit -- `- free agent:` appears 6 times in p2d and 17 in p2e. `- project differs:` appears 7 times in p2d (one in section 1, as at 0a0e410) and 17 in p2e. The changed answers (A1, A6, A9) cite W-380, W-381 and U1.
- one road: fit_with_fixes -- N1: the U5 frame line and A7 give two roads for the mock base under a waived G3.P.
- VARIETY: fit_with_fixes -- N2: on a stand that is reachable only by a probe, A9 gives two answers.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- N1, N2, N3. Grepped: `night`, `report`, `the cut wins`, `story cap|story_wall_s`, `probe`, `moves as on approved`, `X1-X6 implied`, `build-identity command`, `awaiting your word`, `matcher`.
- CODE QUALITY: none found: spec text only.
- tests: fit -- D6 is gone (A5's D4 rows point to A6). Each new K row has a source: K11 (W-380), K8 (D3), K5 (E3), the A13 last-round row (К) and the `test_knowledge.py` F75 row (E3). No duplicate rows.
- forks: fit -- p2d F1-F4 are closed by U5, U16, U17 and S1-p1. p2e F1 and F2 are closed by U7 and U8 (section 3b). The drafts open no new fork.
- class completeness: W-380 -- every `story cap`, `story_wall_s` and `the cut wins` hit in all spec parts at the base (part 4: 4, part 4-2: 2, part 4-3: 2, part 8: 6). Only A14 still carries cut-first (N3). U5 -- the frame 2a `at_stop` line against every waived-stop move in A2-A7 (N1). Night -- every `night` hit in applied A1-A6 (7) and A7-A23 (5, the base count): all read "waits". T3 -- every `report` hit in applied part 4-2 (12): the rest are stage names, `to_report`, `test_report` items or "named in the report" stops.
- probe: none -- a plan re-review of spec drafts. There is no code and no runner with `--root`.

## Per-finding table (t-9623)

| finding | state | where |
|---|---|---|
| D1 | fixed | 39859 bytes; forks closed; sections 7-9 cut |
| D2 | fixed | A1-p11, p12, p13; A3-p13; A4-p12; A5-p11 (applied A1-A6: 7 night hits, all "waits") |
| D3 | fixed | A2-p6 (the hook's matcher); K8 in A2-p9 |
| D4 | fixed | A3-p12, in A3 Delivers after "the finding stage goes on." |
| D5 | fixed | A4-p13, p14; A6-p10 |
| D6 | fixed | A5-p10 ("D4 rows: A6") |
| D7 | fixed | A5-p1, the critic's text |
| E1 | fixed | A13 #4, #5, A14 #4, A15 #3, A21 #1 and A9 #5 re-anchored; section 8 reworded; refs green |
| E2 | fixed | A7 #10, A10 #6, #11, A11 #2 (the t-9623 "A12" text is in A11: verified), A14 #5, A19 #3 |
| E3 | fixed, see N1 | A7 #10 edge, K5 in #12, test row in #13 |
| E4 | fixed by U1, see N2 | A9 #2 and its project-differs line; sections 1, 6 |
| E5 | fixed | A10 #12, A16 #2, A22 #6; sibling A9 #6 |

## U rulings that name these drafts

| ruling | state |
|---|---|
| U1 (A9/G2.1: p2e) | applied, with the defect N2; the W-383 clause "with its command" is missing (N2) |
| U5 (p2d: frame 2a, A3-A5 cite) | applied: F-p1, A3-p3, A4-p2, A5-p6, 1.1, row 30; seam N1 |
| U7 (p2e: C3-2) | applied: 3b C3-2 #1 |
| U8 (p2e: C3-6 `stand`) | applied: 3b C3-6 #1, #2 (default 30, `any`) |
| U9 (each draft) | applied: 0 tokens; p2d cut |
| U10 (p2d A1-A5; p2e A7, A10, A12, A14, A16, A19, A22) | applied; A12 holds no night or report-section line at the base (5 night lines: A10 x2, A11, A14, A19) |
| U16 (p2d, W-380) | applied in A1-p8, p9, p10, p11, p13 and rows 2, 5; the sibling A14 is not applied (N3) |
| U17 (p2d, W-381) | applied: A6-p9, row 31, 1.1 |
| U2-U4, U6, U11-U15, U18, U19 | name no p2d or p2e text; U15: A3-p4 names only the key |

## Findings

N1. Fix before apply. Brought in by the fix round: the U5 frame line (p2d) against the E3 fix (p2e). The surface is a waived G3.P and what the G3.P approval would have written. p2d F-p1 writes frame 2a once: what the stop would confirm ("the test plan, its late REQs and proposed tests at G3.P; a root: 2e") "runs no approval move, stays unconfirmed ... and her answer at G6.P confirms it". p2e A7 #10 says that under the same waived G3.P, F75 names the found base and "her yes runs the approval move over its `findings` row", during the run. Input: `stops_waived` holds G3.P, `test/mocks/` is found, and the `tests` stage needs a mock. Read by frame 2a, `mock_base` waits for G6.P, so G4.6 fails every mock at `tests`. Read by A7, F75 asks at first need and writes the key. The frame names only the root's exception (2e), not the mock base. A second, smaller point: F75's own text (part 4-3) says "yes -> base created in a tests root", while A7's yes writes a found base. Smallest fix: in F-p1, "a root: 2e" becomes "a root: 2e; a mock base: A7 (F75, at first need)". In A7 #10, "her yes runs the approval move" becomes "her yes writes the found base (none created) by the approval move".

N2. Fix before apply. Brought in by the U1 fix in p2e A9 #2. The surface is the word "probe" across U1's text and A9. A9 #2 lists `stand.py probe` as a tool-run road at G2.1. The same passage then ends "a probe replaces neither (AR-7)". In U1 that clause refers to the C4-2 inversion probe. In A9, "probe" means `stand.py probe` throughout: the title, Delivers, and the untouched amends line "G2.1 accepts a probe run". Section 6's edge line repeats the clause. Input: a stand checked only by `stand.py probe` (liveness exit 0, `runs` row `obtained_by: stand.py`). The first clause of A9 #2 counts it at G2.1, and the last clause says it does not count. Two neighbours sit in the same artifact. (a) The amends line still says G2.1 accepts only "a probe run", narrower than the two roads now written. Its Old `G2.1 accepts a probe run;` counts 1 at cd2b6e0. (b) W-383 and U1 keep an unproven green "with its command, so the person can run it herself". A9 #2 names the run in the Not proven list but not its command. Smallest fix: in A9 #2 and section 6, "a probe replaces neither" becomes "a C4-2 inversion probe replaces neither (U1)". In A9 #2, "named in the facts' Not proven list" becomes "named with its command in the facts' Not proven list". Add a new A9 passage, Old «G2.1 accepts a probe run;», New «G2.1 accepts a health-check run by C4-4's two roads (U1);».

N3. Fix before apply. W-380 sibling, left by the U16 fix. The surface is the story cap reached while a test run is going. p2d A1-p10 now says "the story cap during a test run -> the conductor decides first (W-380); its stop, or the person's, wins". p2e A14's edge keeps "the story cap (A1) during a run -> the cut wins, run `status: cut`". The fix round touched the next words of that same line (A14 #5) and left this clause. Input: the story reaches 100 % of `story_wall_s` during a 20-minute suite. By A1 and the owner's word, the conductor may let the run finish. By A14, the run is cut. Smallest fix: widen A14 #5. Old «the cut wins, run `status: cut`; same in comparison/night;» counts 1 at cd2b6e0. New «the conductor decides first (A1, W-380); its stop, or the person's, wins, run `status: cut`; same in comparison; night: waits for the night-mode card;». Class walked: no other part carries a cut-first story-cap rule (see the class completeness line).

## Seam and class notes

- A1-p11 puts K11 inside the K2 sentence, so K11 reads between K2 and K3. This is not a defect. The Lead may move it after K10 at apply.
- D3's "one library function, C4-5": p2c says nothing about a matcher (`matcher` 0 hits; control `hook` 6 hits). A2 already amends C4-5, so the amended-by line carries the clause to C4-5's readers. No node needed.
- Anchors across topics in the same files are disjoint at cd2b6e0. p2a1 edits the frame 2a `refused` row, and F-p1 edits the `at_stop` row. p2a1's C3-2 Olds sit at other spans than p2e's `X1-X6 implied` span. p3c P34's `stand` Old is outside C3-6.
- "Awaiting your word" (F-p1) has a producer: C3-5's facts list already carries "rows awaiting the person's decision".

- Not judged, outside the dispatch: during this review the working tree of the seams file gained U20-U27 (uncommitted; `git diff` of the file shows 11 lines added). U25 names p2e A9: at G2.1 a `command_from: agent` run stands as tool-run, shown with its command. That overlaps N2 (b) and supports it. U27 names p2e A10's waive-option wording, and U24 cuts `U-n` pointers in New text at apply (both drafts carry them). The Lead decides whether this fix round owes them.

## Spot-checks

- The Old-quote script parsed 151 passages (p2d 73, p2e 78) and found 0 BAD. Controls: `Turns` gives 1 in part 4; an absent string gives 0.
- `git show cd2b6e0:<file> | grep -c -F` by hand gave 1 each for: `models.json); plan v1.7.`, `plan V6.`, `plan v1.10 F3.`, `plan v1.8; plan v1.10 F14.`, A19's `comparison/night -> no question...`, A10 #11, A1-p9, A1-p11, A3-p12, F-p1 (frame), and the three part 3 Olds. Control: `zzqq-absent` gives 0.
- An apply simulation rebuilt part 4, part 4-2, part 3 and the frame. In the result, U8's C3-6 row and U7's C3-2 line read as ruled, and A21 now reads "(X7 also told ..., S6), part3:34;". That line reference is in untouched text and does not enter the draft.
- Ruling rows: p2d 35 table rows and p2e 44 numbered list rows (1-44, in order).

## Trail

- Read: verdict t-9623; seams U1-U19; W-380..W-383 (`forge/owner-words.yaml`); the whole fix diff of both drafts; base A1-A6 key and edge lines; base A9, A11, A14 lines; frame 2a `at_stop` and 2e roots; part 4-3 F75; part 3 G2.1 row, C3-5 facts, C3-6 `stand`; p2a1 head and passages; p3c P34; the brief rule 7 and T3.
- Commands: `wc -c` (39859, 39831); `python -B forge/tools/refs.py check` (refs: green); scratchpad `t-9641-1/oldq.py`, `ctl.py`, `apply.py` (`python3 -I`); greps named above; `git merge-base --is-ancestor cd2b6e0 d727e90` (ancestor); `git diff --stat cd2b6e0 d727e90` of the four base files (frame F9 only).
