# Fold round 2: the phase 3 cards C3-1..C3-8 and the merge of A4, A24, A26 (Lead brief and seams, 09.12.2026, L-203HOU step 3)

Source: pass 3 rulings `forge/specs/20261209-slimming-pass-3-rulings.md` section 2 (c); the round 1 brief `forge/specs/20261209-fold-round1-brief.md` (its sections "What a fold is", "Seams" and "Draft form" hold here too, with `fold2-` in the file names and `R<n>-`/`M-` passage ids); the Architect's answers quoted below. Round 1 is applied (F1..F4, L-203HOU note).

## The Architect's answers (verbatim)
- Round 1 forks, 09.12.2026 12:11 (whole in the round 1 brief, Open): "The test for "a whole mechanism": the section has its own subject (a stage's own work, a gate, a tool or data of its own) and can be read without the card it amends. Then it is a card; what only changes a sentence of another card is folded into that card. Q1: (a), with one condition: the C2 card holds one pointer per mechanism, not per A-number. [...] Q3: (a). The A31/A32/A33/A35 carry tables are a store read by B15, like the recon carry ledgers: they stay as tables, keys unchanged, no new B15 rule. A text move must not cost a tool change."
- Round 2, 09.12.2026 12:41: "Round 2: both at once, not one after the other. Fix the merged card's key first (keep the latest id of the three, A26, as the card's key unless a reader depends on another; A4 and A24 leave as keys and their rules stand once in it), then run the A4/A24/A26 merge as one group of round 2 beside the C3 groups in build order, same brief form. The C3 designers point at the fixed key from the start, so no pointer is written twice. If the merge group's zone overlaps a C3 group's files, the merge goes first for those files only. Carry 22 as you set it: each card in its own round."

## The merged card's key (fixed by the Lead)
- Key: **A26**. A4 and A24 leave as keys. Readers that name A4 or A24 now (measured 09.12 by Grep): forge/board/plan.json rows A4 (phase-2) and A24 (phase-4); forge/specs/recon/carry ledgers, A4 21 hits and A24 9 hits (carry.py resolves a `where` card by its heading, `card_once`: a gone heading is a finding); 13 spec parts. No code reads A4 or A24 as a constant (forge/tools, factory, measure: Grep of `amend:A4`, `amend:A24` and quoted ids, 0 hits apart from a test fixture string). These readers do not block the key; they are repointed to A26 by the Lead after the merge applies (board rows, carry rows through their tool, the amended-by lines).
- Every C3 group writes the look beyond the requirements as ONE pointer to A26 from the start, e.g. "(the look beyond the requirements: A26)". It folds no sentence of A4, A24 or A26.

## Lessons from round 1 (each cost a reject there)
- One home: when a sentence folds into a card, the amendment's sentence leaves in the same draft, and an amends clause that names only this group's cards and holds a rule (a page rule, a marker `amend:An`, a key) moves with it. Otherwise the id stays on `amended by:` and the rule stands twice.
- A pointer names the subject and the page or card; it restates no rule. A deferred mechanism keeps its deferral word ("A25, deferred"). Fold-method words ("one pointer per mechanism") are the draft's, never the card's.
- The carry tables (part10 A31..A37) stay whole, rows, head paragraphs, edges and keys included; a card points to them once.
- A later reading of an amendment by another amendment (as A24 and A27 re-read A21) is folded too: the card states the latest reading once and the re-reading sentence leaves.
- Run the key phrases of every moved rule: each counts 1 across the live parts after the apply.

## Groups (seven designers in parallel)
| group | cards | amended by (card headers, 09.12, after round 1) |
|---|---|---|
| M | A4, A24, A26 merged into A26 | A4 part4, A24 part5, A26 part6; their own `amended by:` lines |
| R1 | C3-1 | A2, A3, A4, A5, A7, A9, A15, A16, A17, A22, A24, A25, A26, A27, A28, A34, A35, A37, C4-9 |
| R2 | C3-2 | A3, A4, A6, A7, A8, A10, A12, A16, A21, A24, A36, A26, A27, A28, A31, A32, A33, A37, B16, C4-11 |
| R3 | C3-3 | A3, A4, A6, A7, A8, A9, A16, A23, A24, A36, A25, A26, A27, A28, A30, A33, A34, A37 |
| R4 | C3-5 | A2, A3, A4, A5, A6, A7, A22, A24, A36, A25, A26, A27, A28, A29, A30, A33, A34, A35, A37, C4-9 |
| R5 | C3-4, C3-6 | C3-4: A8, A16; C3-6: A1, A2, A6, A7, A8, A9, A10, A26, A27, A29, A30, C4-11 |
| R6 | C3-7, C3-8 | C3-8: A4, A5, A7, A15, A27; C3-7 has no `amended by:` line (corrected by the Lead after designer R6: the first table read C3-8's line twice) |

- Group M writes passages only in A4, A24 and A26 (part4, part5, part6). The merged A26 holds every rule of the three once; A4 and A24 become one line each ("merged into A26"), so their headings still resolve until the Lead repoints the readers. The merged card's phase (A4 phase-2, A24 phase-4 on the board) is a fork for the Lead, not decided by the designer.
- Groups R1..R6 write passages only in their own cards and in amendment sentences that concern only their own cards; never in A4, A24 or A26. Where a C3 group and M would touch the same passage, M's text applies first and the C3 group's Old is re-read after it (the Architect's rule).
- Carries landing here: `forge/specs/20261209-pass3-carries.md` item 22 (A21's old range edge in A25, A26, A28, A31: A26's edit goes with group M; A25, A28, A31 stay whole mechanisms or tables and wait for their own rounds); L-206JGZ (F60 into C4-1) is round 3. L-205JGZ is not this round.

## After the apply (the Lead)
- Apply M first, then R1..R6; rewrite the `amended by:` lines; repoint the A4 and A24 readers to A26; move what `shared:` lines remain; journal each accept.
- The Architect on group M's phase, 09.12.2026 13:00 (verbatim): "(a) phase-2, the keeper's own phase (A26 and A4 are phase-2 on the board already, and A26 already rests on A24's filter, so today's order was the inconsistent one). One check before apply, by the M designer or its critic: list what the A24 sections call that is built only in phases 3-4 (a C3/C4 tool, a gate row). If the list is empty, nothing more. If not, those rows of the merged card carry a dependency line "built with <card id>" and the board row gets that card in its refs; no second milestone, no split of the card. (c) is refused: one card, one phase. Your two rulings on M (`--tried` refusal leaves; the stage-5 "not done" fact stays) stand."
- Reader pass items (collected from the reviews): part4-3 index line "C3-8 <- A4, A5, A7, A15, F73" (R6 critic finding 3); the frame section 6 line, part10 sections 1 and 5, part8 section 5 and the part4-3 index that still describe C3-2 changes as the amendments' own (designer R2, 4a); part6 section 1 row "nothing_beyond carries a tried entry" (designer M, under Q2); part10 L5 "(C3-8, A4)" -> A26 (designer R6); the A4/A24 key map in the M draft 3a for the carry proofs.
- Reader pass items, more: part6 section 1 carries the `tried` refusal three times (the checks row and two mentions in the AR-23/AR-29 line; critic t-9949JGZ F6): all three leave, carry 12 closes with them.
- Reader pass items, more: part7 A27's C4-1 sub-bullet "(C3-2 line above; PL12)" -> "(C3-2 `rows.py`; PL12)" (critic t-9951JGZ finding 5).
- Applied 09.12.2026 13:12 (718498e): R2 R1 R3 R6 R4 R5, all passages; C3 `amended by:` lines rewritten per the designers' section 3 lists (A5 leaves C3-5: its remaining "C3-5" is a citation inside "frame 2d"). Accepts: t-9951JGZ, t-9952JGZ, t-9955JGZ; t-9950JGZ, t-9953JGZ, t-9954JGZ were closed by their rejects, their re-review verdicts (fit) stand in the review files.
- Reader pass done without M: the part4-3 index C3 entries rebuilt from the `amended by:` lines (part4 family only: C3-1 <- A4, A7, A22; C3-2 <- A4, A10, A36; C3-3 <- A4, A23, A36; C3-4 <- A8, A16; C3-5 <- A4, A7, A22, A36; C3-6 <- A10; C3-8 <- A4, F73; A4 leaves with M); part10 sections 1 and 5 say the A31/A32/A33 changes are stated in C3-2 itself; part7 A27 "(C3-2 `rows.py`; PL12)". Not changed: part8 section 5 (A28 keeps its C3-2 clause, whole mechanism); the frame section 6 holds no C3-2 line (grep from its heading to the end: 0; control: the same grep over the whole frame finds C3-2 at axes 6, 11 and the card table).
- Waits for M: part10 L5 "(C3-8, A4)" -> A26; A4/A24 readers and key map; part6 section 1 `tried` (carry 12); A4 out of the part4-3 index.
