# Review: fold round 1, group F1 (C2-1, C2-2), draft r2 (critic t-9944JGZ, 09.12.2026)

verdict: blocker -- 2 blocking findings (A21's `amends:` line left naming C2-1/C2-2 with a second, different id-range rule and a dangling "below"; C2-2's carry pointer makes the carry cards' edges and keys page rules); failure_class: capability
probe: none -- docs-only fold (spec text moves), no new behaviour, no runner with `--root`; the dispatch's test (a key-phrase Grep count) run instead, Trail

## Verdict lines
- F1-1: fit -- A21's "line form A21 gives" leaves Delivers; "+ authored critic criteria" survives as "the page's own critic criteria" in F1-3.
- F1-2: fit -- A34 amends "C2-1 `craft-pages.yaml` + one `common` critic-criteria entry" lands in the index sentence.
- F1-3: fit_with_fixes -- How checked paragraph byte-equal to A21's except the A27 ("present"), A24 (X1 leaves) and A34 (`common` criteria) readings and "(K4 equality)"; the `common` pointer names its rows by "home", which misses two of A34's five (finding 4).
- F1-4: fit_with_fixes -- id source, A1-A35+A37 range (A31 amends, A37 K2) and the A4..A16 sentence moved; the range now stands twice inside C2-1 (finding 5).
- F1-5: fit -- A21 K-news -> K5, K6; A21 `- key:` with A27's reading and A34 K4 inside K4; "`pages_check.py` red" -> "red" inside C2-1's own keys, same meaning.
- F1-6: fit -- A21 edge (range) and A34's two F212 edges; "(E3)" -> "(part10 E3)" same target.
- F1-7: fit -- A21's and A34's `test_pages_check.py` rows and their sources (audit 3; plan v1.10 F1; F212).
- F1-8: fit -- the Lead's FK1 (a) kept: A10 whole, one pointer where its `requirements` rule acts.
- F1-9: blocker -- the A21 `requirements` questions bullet is byte-exact (fit); the carry pointer adds a rule no source states (finding 2).
- F1-10: fit -- range start counts 1 in part4-2, end is the How checked paragraph's end; nothing between lost (every sentence traced to F1-3/F1-9).
- F1-11, F1-12, F1-13, F1-14: fit -- A21's C2-1/C2-2 edge, keys, test row and `- key:` removed; the C3-2 W1 edge, K-new and test row stay in A21.
- F1-15, F1-16, F1-17: fit -- A34 K4, the F212 edge pair and the `test_pages_check.py` row leave A34; K5-K7 keep their numbers.
- one road: fit -- text moves between cards; no language, project or case gains a branch; none of the three exits touched.
- factory node (project differs / free agent): fit -- C2-1's and C2-2's answers stand; A21's own lines stay with it (section 5), the How checked's free-agent reason is still in A21, not lost.
- variety: fit -- the draft's "none" holds: no unknown value gains a block, default or hand-off.
- rulings kept: fit -- A10 whole + one pointer; A26 untouched (part6 identical to the live part, `diff -q` silent); A31-A35, A37 tables, head paragraphs and row keys whole (part10 diff = A34 keys/edges/test lines only); one carry pointer per card; A21's C3-2 half stays in A21; the Architect's Q2 and Q3 kept.
- class completeness: the axes walked: every `amends:` line of a touched amendment (A21 missed, A34 missed: findings 1, 3), headings of touched cards (A21: finding 6), chained readings of A21 (A24, A25, A26, A27, A28, A31: finding 7), readers of A21 outside the fold (finding 8), part10 section 1 checks table (fit), the sibling F2 draft's citation of A21 (seam note).

## Findings
1. BLOCKING. part4-2 A21 `- amends:` (line 146 in the scratch tree) is untouched: "C2-2 `requirements.md` rules; C2-1 statement map and `pages_check.py`: a new id source `amend:A<n>` (valid when A<n> is a card of this part); C2-1 Delivers "How checked (...)" -> the generation below (F1); C3-2 W1 ...". After the apply (a) the id-source rule stands twice with two values: A21 "valid when A<n> is a card of this part" (part 4 = A1-A23) vs C2-1 "valid only for A1-A35 and A37" -- A21's own narrowing edge, which used to bound it, was deleted by F1-11; (b) "the generation below" points at nothing (F1-10 removed it); (c) the clauses name only F1 cards and hold rules, so the brief's amends rule puts them in F1's hands; (d) section 3's "what stays in A21 names C3-2 only (W1)" is false, and the Lead's mechanical amended-by rewrite, which reads `amends:` lines, would keep A21 on C2-1 and C2-2. Fix: add a passage part4-2, A21 amends: Old «- amends: C2-2 `requirements.md` rules; C2-1 statement map and `pages_check.py`: a new id source `amend:A<n>` (valid when A<n> is a card of this part); C2-1 Delivers "How checked (F12 (a): generated from gate rows naming this page ...)" -> the generation below (F1); C3-2 W1» New «- amends: C3-2 W1». Blocks.
2. BLOCKING. F1-9's new C2-2 bullet: "the carry-table rows of part10 whose home names `requirements`, `questions` or `report`, with their cards' head paragraphs, edges and keys, are this card's page rules (each written on its page ending `(amend:A3n)`)". No source says a carry card's edges, keys or head paragraph are page rules: part10 FORM says "A page rule ends `(amend:A3n)`; its words come from the source bullet"; A37 Delivers says "the nine rules on `requirements`" (rows L1-L9). Input -> wrong output: a C2-2 builder reads A31 K4 ("`check-selection` holds L14, L16 and L17") or A37's edge "no comments or attachments -> `read`, `received` ..." as a `requirements` page rule and writes it on the page ending `(amend:A31)` / `(amend:A37)` -- a key and a record rule on a craft page, and part10 K3 ("nothing added") then fails. A card sentence gains meaning beyond its amendments. Fix (part2b C2-2, F1-9 New): «- Carried craft lines (part10): the carry-table rows whose home names `requirements`, `questions` or `report` are page rules of these pages, each ending `(amend:A3n)`; their cards' edges and keys stay with those cards.» Blocks.
3. Not blocking, fix this round. part10 A34 `- amends:` keeps "`pages_check.py --write-how-checked` printing it in every page's How checked (F212 (a))" -- the same rule F1-3 now states in C2-1 (Grep "in every page's How checked": part2b 1, part10 2, one of them this clause). The clause names only C2-1 and holds a rule. Fix: passage on A34 amends reducing the C2-1 clause to «C2-1 `craft-pages.yaml` `common` critic-criteria entry (L1, L3, L5's line; A33 L14's and A35 L12's lines)» -- the row list stays, it is the table store's pointer.
4. Not blocking, fix this round. F1-3 bullet "Common critic criteria (F212)": "its lines are the carry-table rows of part10 whose home is the `common` criteria". A34 amends names five: L1, L3, L5's line, A33 L14's line, A35 L12. A34 L5's home cell is `check-selection` self-check lines ("the common entry adds the line ..."), A33 L14's home is "no reason of its own" with "critic criterion (`common`, F212)" mid-row: a builder selecting by home finds three, drops two. Fix: «its lines are those A34's amends names for the `common` entry (A34)».
5. Not blocking, fix this round. After F1-4 and F1-6 C2-1 states the `amend:` range twice: the map "valid only for A1-A35 and A37" and the edge "an `amend:` id outside A1-A35 and A37 -> red". A21 had it once (its edge). Fix: map clause ends at "carries" (the edge holds the range), or the edge drops its range and cites the map.
6. Not blocking. A21's heading "Questions to requirements on the stage-1 page; How checked from the due rows" names two halves that both left; what stays is W1. Fix: rename to its W1 subject, or say why headings stay this round.
7. Not blocking, the Lead's move once named. Chained readings stand twice after the apply: A24 (part5) "- A21: X1's generated How checked line names the stage's required leaves with their filters." and A27 (part7) "A21: the generated How checked lists the implied rows PRESENT ..." each also stand in C2-1 (Grep: "required leaves with their filters" 2, "lacking a present X row" 2), and both now name A21, which no longer holds How checked; the range edits of A25, A26, A28 and A31 name an A21 edge F1-11 deleted. A26 (FK2 (b)), A25, A28 (whole mechanisms) and A31 (FK3 (b)) stay by ruling. Section 4a lists all of it as prose "Chained", not as `shared:` lines, and names no move. Fix: write A24's and A27's clauses as `shared:` lines with the move ("A21:" -> "C2-1:", or the clause leaves since C2-1 holds it with the pointer), and one line saying the four range edits now target a removed edge (an amended-by-pass item). Whether FK4 (a) meant the sources to stay is the Lead's to say (question 1).
8. Not blocking. Readers: 4c greps C2-1 and C2-2 only; A21 is a touched card and its How checked half is cited as "(A21)" from part4, part4-3, part5, part7, part8, part10 (A31 K5, L2, A34 deps, section 5) and the amended-by map (Grep of "How checked|line form|amend:|A21's" lines with `\bA21\b`: 40 lines in 10 files). Each still lands on A21, whose new Delivers forwards to C2-1, so none is starved; the answer is missing. Fix: a 4c line "A21: <n> hits -- unchanged: A21 Delivers forwards to C2-1/C2-2".

## Seam and class notes
- The F2 draft (forge/specs/drafts/20261209-fold1-F2-draft.md, line 40, a sibling not judged) cites the `amend:` id source as "A21"; after F1 it is C2-1. Named for the Lead's apply order.
- part4-3's amendment index ("C2-1 (How checked generation; `amend:` ids) <- A21; C2-2 <- A10, A21") and the amended-by map are the Lead's rewrite; they follow finding 1.
- part2b touched additively: two bullets inserted before "Keep the manifesto", one after the `questions`/`requirements` bullet; nothing reordered; LF kept (0 CR in both copies).

## Spot-checks
- Apply equals the draft: the scratch-vs-live diff of part2b, part4-2 and part10 shows only the 17 passages' lines; part5, part6, part7, part8 identical.
- Key-phrase count (dispatch test), folded tree: 16 moved phrases count 1 each in their new home (e.g. "one reading only; testable" part2b 1, part4-2 0; "accepts `amend:A21`" 1; "before F212 lands" 1); duplicates 2 ("required leaves with their filters", "lacking a present X row") and 3 ("in every page's How checked"); A21 amends phrases ("a new id source", "valid when A<n> is a card", "the generation below") still 1 in part4-2. Positive control: the same script on the live tree counts each moved phrase 1 at its source; "zz no such rule" 2 in both trees.
- Range chain re-read: A21 edge A1-A24; A25 -> A1-A25; A26 -> A1-A26; A28 -> A1-A30; A31 amends -> A1-A35; A37 K2 accepts `amend:A37`: "A1-A35 and A37" is the latest reading (FK5).
- A21's How checked paragraph vs F1-3: same words except the three marked readings and "(C2-1 K4 equality)" -> "(K4 equality)".

## Trail
- Read: the brief whole; the draft r2 whole; part2b C2-1, C2-2 (live, scratch); part4-2 A10, A21 (live, scratch); part5 A24 head; part7 A27 amends; part8 A28 amends (Grep); part10 header, section 1, A34 whole, A31/A33/A35/A37 amends lines, the rows L16/L21 (A32), L14 (A33), L5 (A34), L12 (A35); the F2/F4 drafts (Grep for A21, A34, C2-1, C2-2); journal line of the Lead's r2 return (FK rulings).
- Commands: `diff -q` of the seven parts scratch vs live (part2b, part4-2, part10 differ; others silent); `diff` of the three (27, 12, 8 lines); `grep -c $'\r'` part2b both trees -> 0, 0; the count script /tmp/claude-0/s/162320899550/scratchpad/t-9944JGZ-crit-1/count.py on both trees (output in the hand-back); `grep -rniP "\bA21\b"` readers (positive control: `\bA34\b` in part10 -> 21).

## Re-review r3

verdict r3: fit -- findings 1-8 closed; 0 blocking findings; the new and changed passages hold
probe: none -- docs-only fold, no runner with `--root`; the key-phrase count was rerun on the r3 scratch tree instead

### Findings closed
- finding 1: closed -- F1-11: in the scratch tree, A21's `amends:` reads "C3-2 W1 + "a due rule with no page"." The second id-range rule ("valid when A<n> is a card"), "a new id source" and "the generation below" each count 0 across the parts.
- finding 2: closed -- F1-9's pointer now names rows only, each ending `(amend:A3n)`. The carry cards' edges and keys are no longer called page rules.
- finding 3: closed -- F1-19 cuts A34's C2-1 clause down to the row list. F1-23 turns the section 1 checks-table cell into a pointer to C2-1 K4 (the Lead accepted it; its owner, class and presence cells are unchanged). "in every page's How checked" now counts 1 (part2b).
- finding 4: closed -- F1-3: "its lines are those A34's amends names for the `common` entry (A34)". That list survives in A34 (F1-19).
- finding 5: closed -- F1-4's map clause carries no range; the range stands once, in the F1-6 edge.
- finding 6: closed -- F1-10 renames the heading to "A21 A due rule with no page (W1)". Nothing reads the old title: a Grep of the old title over forge/ and factory/ hits only part4-2 itself (positive control: the A22 title, the same Grep finds 1).
- finding 7: closed -- FK4 is restated to one home. F1-17 removes A24's "- A21:" sentence and F1-18 removes A27's "A21:" sentence; C2-1 keeps "(A24)" and "(A27)". "required leaves with their filters" and "lacking a present X row" each count 1 (part2b). Nothing is lost from the A27 line: the IN list now reads "A2: IN through the C4-5 hook. Every other A-card: ...". How checked is C2-1's own text, a phase-2 card built whole before the thin pass. A27's own other citations of How checked (its frame-invariants line, and the `pages_check.py` line in its readers) still say "A21" and reach C2-1 through A21's Delivers. Section 4a names the range edits of A25, A26, A28 and A31 as an item for the Lead's amended-by pass.
- finding 8: closed -- section 4c adds an A21 readers line: 67 hits in 11 files, answered "unchanged: A21 Delivers forwards".

### Passages judged in r3
- F1-3, F1-4, F1-6, F1-9: fit -- as in findings 2, 4 and 5; the rest of their text is unchanged from r2.
- F1-10, F1-11: fit -- the heading and `amends:` now match what stays in A21 (the C3-2 W1 edge, key and test).
- F1-17, F1-18: fit -- each removes exactly the A21 sentence; the neighbouring clauses are byte-equal; LF line endings kept (0 CR in part5 and part7).
- F1-19, F1-23: fit -- each removes only the restated rule; the row list and the table's other cells stay.
- A21's `amended by:` line (A24, A25, A26, A27, A28, A31) still names cards whose sentences left or now target a removed edge. That is the Lead's amended-by rewrite, named in 4a; it is not a finding against the draft.

### Trail r3
- Read: the draft's Revision r3 block, passages F1-3..F1-23 and sections 4a and 4c.
- Diffed the scratch tree (/tmp/claude-0/s/162320899550/scratchpad/fold-1/f1c) against the main checkout at cd79c6b. Changed lines per part: part2b 16 (C2-1 and C2-2 only), part4-2 14, part5 1, part7 2, part10 10; part6 and part8 0.
- Reran the count script (/tmp/claude-0/s/162320899550/scratchpad/t-9944JGZ-crit-1/count.py) on that tree. Every moved phrase counts 1 in part2b. "present in `gate-rules.yaml`" counts 2, both inside C2-1 (How checked and K4), which is fine. The three A21 amends phrases count 0. Control: "zz no such rule" counts 2.
