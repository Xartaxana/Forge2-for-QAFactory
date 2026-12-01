# Re-review t-2123 r2: the fix of the pilot migration (card B15, F1-F6 of the first verdict)

Critic, 2026-12-01. Tree C:/QAFactory/forge2-wt/t-2123, head 9cde671. Diff under review: `git diff 962e414 9cde671` on package-agents.1..6 (fix steps 4a833f4, six P3 performer commits, 9cde671). The verdict answered is forge/specs/reviews/t-2123-b15-pilot-migration.md. This is a data review by sample. Scripts are in the scratch folder `t-2123-9`. Samples were drawn with `random.Random(2123)`.

ledger fix package-agents.1..6 (962e414..9cde671): blocker -- the drops of 9cde671 erase 5 source clauses that no kept row holds (N1); failure_class: capability
F2 one holder: fit_with_fixes -- 0 pairs at or above 0.7, but 5 pairs below the threshold still hold one thing twice (N2)
class completeness: axes walked: (a) all 164 pairs by note (P1, the P2 split rows that name a `missing half`, and the 9cde671 forms); (b) the P2 split siblings of each pair (`split of PA-<p|c>`), scored against both sides; (c) the 7 "already apart" pairs read whole; (d) all 42 drops of 9cde671, checked clause by clause against the source sentence
probe: none -- a data review, no new behaviour; the test command was run as the control (Trail)

## Findings

N1 (blocks merge, class: a drop that loses a clause). 9cde671 dropped a parent "as a duplicate of" its child. In five cases the child's `what` lacks a clause of the source sentence that only the parent held, so the clause leaves the owner's views. Source lines are from `b2f70ac5e`:
- PA-109 -> PA-481: "merged by parametrisation when one red line still names the case and the branch" (case-critic line 40).
- PA-113 -> PA-484: "comments, Out of scope and implementation notes are sources like the AC" and "pointing at the gate-A question that carries the two readings -- not the designer's defect" (line 56-58).
- PA-119 -> PA-487: "Missing design evidence is a finding, not deferred to S6" (line 74).
- PA-130 -> PA-492: "expand it only for a dependency or new risk, saying why" (line 94).
- PA-310 -> PA-549: "a requirement whose behaviour differs from the old version cites the item of the reference snapshot as `before_ref`" (requirements-tester line 26). PA-310's own note says this clause is "on no card", yet the row was dropped as a duplicate.

Each was checked with `g.py` (a case-insensitive grep over every `what`). Positive control: the same call finds PA-869 for "red line". In each case no live row holds the clause.
Fix: write the clause into the kept row's `what`. For PA-310, split the snapshot half into a row with its own verdict and decider.

N2 (fix before merge, F2 residual: one thing, two live holders, below the lexical threshold):
- PA-91 / PA-474: frontmatter line 4 (`tools:` without Bash). The performer called the pair "already apart".
- PA-104 / PA-478: case-critic line 32, "an empty list is a claim ... ask what was tried". The performer called it "already apart".
- PA-844 / PA-577: scout line 86, "ask nothing a person's words or a register row already decide". PA-844 is a P2 split of PA-409 whose note says "the missing half is PA-577".
- PA-862 / PA-588: strategist line 80, the no-write positive control names a MUTATING check. PA-862 is a split of PA-443, same form.
- PA-289 / PA-684: analyst line 72. P3 narrowed PA-289 to "check of the whole handoff as one batch", which is PA-684's thing (a P2 split of PA-540).

Fix: one row of record per pair, as 9cde671 did for the 41 pairs.

N3 (fix before merge, one of the 9 choices): PA-574 dropped for PA-405 (`carried C3-2`, C3-2 K3). A31 L9 says "the context manifest = the record's `sources` rows ... one writer `record.py`". PA-568, the row of record for PA-377's "context manifest", sits on A31 L9 too. C3-2 K3 tests context sections, not the build of the manifest. The same thing now has two homes with two verdicts. Fix: keep PA-574 (carried-differently A31 L9) and drop PA-405, or move PA-405 to A31.

N4 (work list, changes no verdict and no holder):
- PA-677, 681, 783, 796, 866: the proof cell still reads "placed by the layout line", but the place is now A12 Delivers.
- PA-480 says "eight dimensions" and names seven. The eighth (seed the defect) is PA-486.
- Kept rows lost detail words: PA-570 lost "revision" (from PA-386), PA-527 lost two examples (from PA-238), and PA-573 lost the route list (from PA-401).
- PA-552's note explains "never edited away" (A31 L17), a clause that PA-326 now holds.
- PA-225 / PA-521: both rows state the order "static first, then probes". The sentence is only that order, so either reading may stand.
- PA-328's verdict `carried`: A31 L17 maps diff_pass to `world.py hunks`, a different form, so `carried-differently` would fit better.

## Edges

(1) ONE HOLDER. 164 pairs found by the four note forms plus the 962e414 `missing half of` rows: 122 have both rows live, 42 have a dropped side, and 0 have both sides dropped. Scored with difflib ratio, as in the performers' `p3check.py`; the first verdict's threshold was 0.7.
- Pairs at or above 0.7 with both rows live: **0**. Not fixed: none.
- Band 0.5-0.7: 9 pairs, all read (PA-32/454, 87/471, 89/472, 152/502, 191/510, 218/518, 289/684, 443/588, 844/577). Doubles: 844/577 and 289/684.
- Containment sweep (`cont.py`, overlap at or above 0.45, 13 pairs): adds 104/478 and 862/588.
- The 7 "already apart" pairs, read: adds 91/474. Total residual: 5 pairs (N2).

(2) NARROWED RIGHT. 30 of the 95 "narrowed" pairs, 5 per part (part 1 has 20, part 2 11, part 3 18, part 4 19, part 5 15, part 6 12):
- part 1: 58/464, 7/449, 89/472, 40/457, 41/458
- part 2: 90/473, 94/475, 98/476, 144/498, 132/493
- part 3: 220/519, 186/508, 152/502, 206/514, 225/521
- part 4: 276/536, 300/545, 298/543, 235/526, 283/539
- part 5: 366/562, 325/551, 306/547, 371/565, 326/552
- part 6: 433/586, 407/575, 408/576, 385/569, 413/580

Each was read against its source line and the parent's card or key (for example A8 K1-K4, C3-2 K1-K5, C4-4 K1, A16 K3, C4-2 K1/K2).
- Lost clause caused by the diff: 0. Where a clause is missing from both rows (for example PA-220's "refused without its note", PA-366's "with the limitation named"), it was already missing at 962e414.
- Held twice: 0 to fix. Two notes are work list items (PA-225/521, PA-326/552).

(3) DROPPED RIGHT. All 42 rows checked (the 41 drops plus PA-879). For each, the kept row's `where` and proof note were opened against the part10 line (`lines.json`) or the card key.
- The kept row holds the whole thing: 36.
- A clause is lost: 5, PA-109, 113, 119, 130, 310 (N1).
- Placed against the layout line: 1, PA-574 (N3).
- PA-879 is right: A33 L4 says "the seed-steps file not carried". PA-565 keeps the fingerprint half on A33 L4.
- The 32 "nothing left" pairs: PA-19, 25, 50, 73, 80, 103, 107, 109, 111, 112, 113, 119, 124, 130, 154, 159, 175, 226, 238, 250, 264, 310, 348, 351, 353, 370, 377, 386, 401, 421, 435, 447. For PA-348 the manual-agent clause is held by PA-352. For PA-175 the independent-read question is held by PA-502. For PA-370 the thing is held by PA-564, 779 and 802.

The 9 "one thing:" choices:
- PA-553 (kept PA-328): right. A31 L17 itself maps diff_pass to `world.py hunks` (A8). The verdict word is in N4.
- PA-563 (kept PA-369): right. The routes row places `product` before `plan` (C3-2).
- PA-574 (kept PA-405): wrong. A31 L9 places the context manifest in the record's sources rows, where PA-568 also sits (N3).
- PA-117 (kept PA-486): right. A33 L17 says "plant the defect ... a negative check proves its branch reachable". A22 is the critic's live probe, a different actor.
- PA-120 (kept PA-488): right. A33 L16 covers "smallest wrong change".
- PA-127 (kept PA-491): right. A32 L17 names PA-127's technique bullet.
- PA-196 (kept PA-511): right. A33 L18 holds it word for word.
- PA-412 (kept PA-579): right. A31 L11 names PA-412.
- PA-431 (kept PA-585): right. A32 L9 says "a defect hypothesis before each check".

(4) The first verdict, row by row:
- F1 fixed. PA-30 / 874 (automator line 55), PA-596 / 875 (code-critic line 50), PA-602 / 876 (line 62) and PA-603 / 877 (line 60) were each read against the source. The dropped half carries `spec A34` and A34 L7.
- F2: see (1) and N2.
- F3 fixed: PA-621 (A34 K6), PA-742 (advice questions), PA-660 (advice report), PA-607 and PA-608 (advice test-code), PA-872 (advice check-selection).
- F4 fixed: PA-677, 681, 783, 796 and 866 cite A12 Delivers and plan 1.1. The stale proof wording is in N4.
- F5 fixed: PA-798 cites A31 L17, PA-664 has section `qa-failure-analyst`, and PA-463 now holds only the damage while PA-57 holds the gate.
- F6 fixed: PA-801 is dropped as a gloss, PA-620 is narrowed and PA-878 sits on A34 L3 K5, and the count is set right in 4a833f4.

(5) FORM. `python -B forge/tools/carry.py check` prints "carry: red, 15 findings". All of them are "is no rule file" (forge-rules 4, forge-skills 11), and 0 lines name package-agents. Positive control: the same grep counts the forge-skills lines.

## Seam and class notes

N1 comes from a step rule: "nothing left" was read as "the child holds the whole sentence", but the child's `what` was not checked clause by clause against the dropped parent. N2 comes from the shape of the P3 lists: the performers scored parent against child, never a P2 split sibling against the child, and "already apart" was judged by words. Both are residuals of F2. No ledger, spec or tool was edited by me.

## Spot-checks

- Lists: narrowed 95, nothing left 32, one thing 9, already apart 7, total 143 (`draw2.py`). This matches the dispatch.
- 41 rows have verdict `dropped` at 9cde671 that were not dropped at aa94bad (`drop.py`). This matches the commit message.

## Trail

- Read: the first verdict whole; the commit messages of 4a833f4 and 9cde671; lists-t-9143..9148; part10 lines from `lines.json` (A31 L4, L9, L11, L14, L15, L17; A32 L9, L17, L18, L20; A33 L2-L5, L7, L8, L16-L18; A34 L5, L8, L11; A35 L8, L12-L16); cards A8, A9 (part4-2), C3-2 (part3) and C4-4 (part3b) keys and Delivers; A33 keys (part10); the old sources by `git show b2f70ac5e:` (case-critic lines 4, 23-83, 94; code-critic 50, 60, 62; automator 42, 55; requirements-tester 26, 69; runner 54; scout 71, 84-87; strategist 76-81; analyst 72).
- Scripts in `t-2123-9`: `lib.py` (from t-2123-11, rev 9cde671), `pairs.py`, `fam2.py`, `p2.py`, `cont.py`, `draw2.py` (seed 2123), `drop.py`, `g.py`, `show.py`.
- `python -B forge/tools/carry.py check` -> "carry: red, 15 findings", as in (5).

tier: claude-opus-5-5
