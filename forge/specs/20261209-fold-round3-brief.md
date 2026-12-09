# Fold round 3: the phase 4 cards C4-1..C4-8 (Lead brief and seams, 09.12.2026, L-203HOU step 3)

Source: pass 3 rulings `forge/specs/20261209-slimming-pass-3-rulings.md` section 2 (c); the round 1 brief `forge/specs/20261209-fold-round1-brief.md` (its sections "What a fold is", "Seams" and "Draft form" hold here too, with `fold3-` in the file names and `P3G<n>-` passage ids, see Draft form below); the round 2 brief `forge/specs/20261209-fold-round2-brief.md` (its Lessons hold here). Rounds 1 and 2 are applied (round 2: 718498e, 3738cf4; A4 and A24 merged into A26).

## The Architect's answer (verbatim, 09.12.2026 13:20)
"Architect -> Lead: round 2 noted. Round 3: no objection, start from the C4 amended-by lines. No card is named in advance to stay whole and no merge is ruled in advance: the round-1 test decides (own subject, readable without the card it amends -> a card; otherwise folded). F60 into C4-1 and A17 into C4-6: fold if that test says so, the designer states it in one line each. A merge of several A-sections of one subject comes to me as a fork, as M did. After round 3 applies, tell me: that is the "first apply" L-204HOU waits for, and I start the owner's description from the clean spec."

## Lessons from round 2 (added to round 2's list)
- An amends line that names cards of several groups: each group's Old quotes only its own clause (from its card id up to the next `;` that starts another card's clause), never the whole line, so two groups' Olds never overlap. A clause that cannot be cut so (one sentence naming two groups' cards) is a fork to the Lead, not edited.
- A sentence a fold moves may be restated elsewhere in the amending card (its Delivers, edges, keys, test, project-differs lines): walk each line of each card that leaves the `amended by:` line, and say per card "clean" or the passage that removes the restatement (round 2 R1 F1, R4 F1, R5 F1-F2: two homes in other wording).
- The look beyond the requirements is ONE pointer to A26; A4 and A24 are stubs and are never cited.
- A card id that stays on `amended by:` keeps its clause; one that leaves has no clause naming the target left anywhere (amends, Delivers, deps). The designer's section 3 lists, per target, who stays and who leaves with the reason (the Lead rewrites the lines by that list).
- A whole mechanism keeps one pointer in the target card; a pointer restates no rule.

## Groups (six designers in parallel)
| group | cards | amended by (card headers, 09.12 after round 2) |
|---|---|---|
| G1 | C4-1 | A1, A2, A3, A26, A5, A9, A12, A13, A14, A19, A36, A27, A28, A29, A30, A34, C4-9; and carry 1 (F60 (a)'s spent -> `no_move` branch, L-206JGZ) |
| G2 | C4-2, C4-7, C4-8 | C4-2: A1, A7, A13, A16, A22, A25, A34; C4-7: A27, B4; C4-8: A25 |
| G3 | C4-3 | A3, A26, A5, A6, A25, A27, A28, C4-9 |
| G4 | C4-4 | A1, A2, A9, A14, A25, A27, A29, A35, C4-11 |
| G5 | C4-5 | A1, A2, A12, A13, A18, A27, A35, B17, C4-9, C4-11 |
| G6 | C4-6 | A1, A17, A27, A29, A30, A35, B4, B16, C4-9; and the R1 critic's residual (A17 holds only a C4-6 dashboard view) |

- C4-9..C4-15 carry no `amended by:` line: nothing folds into them this round. A C4 card that amends another C4 card (C4-9, C4-11) and the B cards (B4, B16, B17) are judged by the same test.
- Each group writes passages only in its own cards and in amendment clauses that concern only its own cards; never in another group's card, never in A26's body (a clause of A26 naming a group card: the clause only).
- Carry 22 lands where its card is in a group: A25's and A28's id-range edits (the A21 range edge) point at C2-1's edge or leave, by the group whose card the clause names; A31 is a carry table and stays.
- Carry 1 (F60) is G1's; moving frame section 7 to the history and dropping part3's "Rests on: frame ... 7" pointer is the Lead's after the apply.
- A merge of several A sections of one subject is a fork to the Lead, who takes it to the Architect; no designer merges cards.

## Draft form
- File `forge/specs/drafts/20261209-fold3-G<n>-draft.md`; passages `**P3G<n>-k**` (the apply tool's id regex reads `P3[A-Z]\d-\d+`: G1 -> `P3G1-1`), each `<part>, <card or section>. Old: «...» New: «...»`; sections: 1 scope and checks, 2 passages, 3 for the Lead (per target: stays / leaves with reason; shared: lines; forks with options and a recommendation), 4 small choices closed, 5 trail.
- DoD: on a scratch copy (`git archive HEAD | tar -x -C scratchpad/<task>-<n>`) the draft applies with `python3 /tmp/claude-0/s/162320899550/scratchpad/apply-7/apply2.py <draft> --write`, every passage, and `python -B forge/tools/refs.py check` is green; key phrases of each moved rule count 1 over the live parts.

## After the apply (the Lead)
- Apply order G1..G6 (re-read an Old after an earlier group if they share a line); rewrite the C4 `amended by:` lines by the designers' section 3 lists; move what `shared:` lines remain; journal each accept.
- Carry 1: frame section 7 to the history, part3's pointer dropped. Carry 22 closed by the groups or noted.
- Tell the Architect: round 3 applied is the first apply L-204HOU waits for.

## Rulings during the round (the Lead)
- G4 (t-9960JGZ) Q1 (a) A9's `stand.py` owns and A29's torn-mark clauses stay in their cards; Q2 (a) A1's edge "status: cut" folds into C4-4; Q3 the "(A14)" pointer follows G1: if G1 folds A14's move into C4-1 it reads C4-1 (the Lead fixes it at apply, G1 applies first); Q4 A25's A21-range clause (carry 22) names cards of several groups: the Lead drops it at apply, pointing at C2-1's edge if anything remains; Q5 A27/A35 still naming `evidence.py attach` (cut in pass 3): the Lead's reader pass after the apply.
- G5 (t-9961JGZ) Q1, Q3, Q4 (a); Q2 (b): A27's C4-5 bullet keeps "(A2's reading, comparison mode included)", the Lead's passage P3G5-10; Q5 (a): C1-8 joins the `amended by:` lines of C4-5 and C4-1 at the rewrite, its sentences apply at C1-8's acceptance.
- G3 (t-9959JGZ) Q1 (a): carry 22's A21-range edits in A25 and A28 name A21 only: the Lead removes both after the apply (with G4 Q4); Q2 (a): C4-9's clause naming C4-1 and C4-3 together: the Lead cuts the C4-3 part after G1 applies. The designer's note that `ask.py answer` writing the requirement row stands in A3 (G6.4) and in A26 Delivers goes to the critic as a possible two-homes finding.
- G2 (t-9958JGZ) Q1, Q2, Q4 as drafted; Q3: carry 22's A25 clause, the Lead removes it once after all groups apply (with G3 Q1, G4 Q4); Q5: A13 stays a card (no merge asked of the Architect: the test keeps it). Seam: G2..G5 drafts apply in sequence on one scratch tree (22, 25, 17, 10 passages, all applied).
- G1 (t-9957JGZ) Q1 A14 folded as drafted (its C4-4 part is G4's); Q2 (a) C4-9's carrier list keeps "C4-1 (...)" as a citation, C4-9 leaves C4-1's line; Q3 A34's deps and K5 kept; Q4 A2 and A3 stay cards (the test: own subjects). G6 (t-9962JGZ) Q1-Q5 as recommended (A29's kinds and launch-pid clauses fold; A30 whole; B16 (d)'s writer sentence folds, B16 (d) stays B16's; C4-9's carrier clause leaves; C4-13 and C4-15 stay off C4-6's line: citations, nothing to fold).
- Seam (09.12 13:41, HEAD b8bc726 with the reader pass applied): G1..G6 in order apply all but P3G3-18 (part4) and P3G4-13, -15, -16 (part4-2), whose Olds G1 changes (A14's lines, a "; C4-1" cut); each applies alone. The Lead re-reads those four Olds after G1 at the apply.
- Critic rounds (09.12 ~13:55): G2, G3, G5 blocker, G4 fit_with_fixes; every fix taken as written by the Lead (drafts' "Lead r1/r2" blocks). G3 F3: the rule that `ask.py answer` writes the requirement row keeps ONE home, A26 (P3G3-26 turns A3's G6.4 parenthetical into a pointer). G5 F2: C4-13, C4-14, C4-15 name C4-5 (and C4-6) in their amends but their texts stand applied in the targets: they stay off the `amended by:` lines (an amended-by line lists amendments still to be read with the card); C1-8 joins (its sentences are not applied yet). Seam: P3G3-18 and P3G4-13/-15/-16 are rewritten for the ruled order G1..G6 and apply only after G1; the whole sequence applies (46, 23, 26, 20, 11, 24), refs green.
- G6 critic: fit_with_fixes, F1 taken (P3G6-4 "also" dropped). After-apply reader items from it: C4-9's carrier list crediting A1 with "frequent cuts of a stage"; A1's frame 2f clause listing C4-6's five kinds; B16 (d) stays an amendment to A30. From G2's critic: part7 A27 (4) lists C4-8 among A25's amendments.
- Re-reviews: G2 r1 fit_with_fixes (F4 taken), G3 r1 fit_with_fixes (R1 noted in the draft), G5 r2 fit_with_fixes. After-apply item from G5: C4-5 K4 "C4-9 K12 writes" -> "C4-1 K20" (after G1, C4-9 K12 points at C4-1 K20).
- Applied 09.12.2026 (~14:00): G1..G6 in order (48, 23, 26, 20, 11, 24), byte-identical to the critics' sequence tree. The Lead's after-apply edits: C4 `amended by:` lines (C4-1 A1, A2, A3, A26, A27, A28, A29, A36, C1-8; C4-2 A7, A13, A16, A22, A25, A34; C4-3 A26, A25, A27, A28; C4-4 A9, A25, A27, A29, A35, C4-11; C4-5 A2, A12, A18, A27, A35, C4-9, C4-11, C1-8; C4-6 A27, A30, A35; C4-7 and C4-8 lines removed); C4-5 K4 -> C4-1 K20; carry 22 (A25, A28 range edits removed); carry 1 (frame section 7 to the history). G3 Q2 re-ruled with G1 Q2: C4-9's carrier list is a citation, nothing cut; C4-9 leaves C4-3's line.
- Still open, reader items (not rules): part4-3 index C4 entries; A27/A35 `evidence.py attach`; part7 A27 (4) naming C4-8; C4-9's carrier list crediting A1; A1's frame 2f clause; section 3b note of G1 F5.
- Reader pass after the apply (Lead, 09.12): closed -- A27/A35 `evidence.py capture|attach` -> `capture` (part7 two places, part10); A27 (4) A25's list -> a pointer to A25's `amends:` (C4-8 was not among them); C4-9's carrier list: A1 is the producer of `cut`, the view is C4-6's; G1 reader items: part3 `floor_unproven` and part4-2 A19 START.md -> C4-1 K20 / C4-1 Start; part4-3 index: the C2/C3/C4 entries (stale, an A1..A24 snapshot) -> one pointer to each card's `amended by:` line; the frame 7 and 8 entries dropped (both sections are in the history); A36 `amends:` gains C3-3 (`--launch`, from the index) and C3-3's line gains A36; the class "frame 8 data row" (7 places in part4, part4-2, part5, part8) -> "data row". Left for the frame round: A1's frame 2f clause listing C4-6's five kinds (a pointer to C4-6 there). G1 F5 was a draft-only note: no spec text.
