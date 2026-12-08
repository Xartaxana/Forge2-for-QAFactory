# Spec walk phases 2-4: the designers' brief and seams decided before drafting (the Lead, 08.12.2026)

Brief for the designers of phases 2, 3 and 4 of `forge/specs/20261208-spec-walk-light-plan.md` (v6). Phase 1 is applied to the spec files (frame, part 3, part 2b, `factory/RULES.md`; apply review `forge/specs/reviews/20261208-spec-walk-p1-apply-review.md`). Decided by the Lead; technical; the owner may undo any.
Why this file comes first: phase 1 took six fix rounds because three parallel designers met at seams nobody had decided (retro `logs/retro/339087cb-547c-5ccd-9b78-35a53332a327.md`). Here every passage has one writer named before drafting, and every amend line a card must take is handed to that card's designer now.

## 1. Rules for every designer of phases 2-4

1. Class decisions А-Л of the plan section "Что меняется" are rules: apply them to every inventory row of your cards; do not re-decide. Decisions 1-10 of "Развилки первой фазы", D-38 (G6.P is never waived) and the seams S1-S12 of `forge/specs/20261208-spec-walk-p1-seams.md` stand as applied.
2. One writer per card. You write only the cards of your row in section 2 (their body, keys, edges, tests, Readers) and the extra passages section 2 names for you. A change you need in a card that is not yours is returned as a fork (`## Forks`, with your recommended text), never written. The Lead routes it.
3. Every amend line listed for your cards in section 3 is taken in your draft: written as given, or adapted to the applied phase-1 text with the reason in one line. An amend line you think wrong is a fork, never silently dropped.
4. Form as in phase 1: per changed passage "Old" (a quote found exactly once in its file today, at HEAD after the phase-1 apply) and "New" (the full replacement); a ruling table with one row per inventory row of your cards (`ruling: <letter>`, kept/changed/left: <why>); the third question (ruling З) for every factory tool your cards own; `project differs:` and `free agent:` per card (factory/RULES.md, Universality across projects); edges with invariants; readers of every touched file; at most 40,000 bytes (`wc -c`).
5. Do not add a markdown heading that starts with a card id in your draft (`### A7 ...` gives the card a second home and turns `refs.py check` red); write card ids in body text or in `####`-less bold.
6. Self-harm guard of the plan: no fixed template, no line or byte ceiling on a person document, no refusal of foreign content for size or encoding (ruling Л), no closed vocabulary without `other` where the project's practice can differ (ruling Д), no right taken from found text (A10), every refusal names a door (AR-9).
7. Comparison mode and night mode: as in ruling Ж (no passes, no outward permissions, no new roots in the comparison; night rows: "waits for the night-mode card").

## 2. Who drafts what (one writer per card)

| id | cards (file) | inventory rows | extra passages this designer writes |
|---|---|---|---|
| p2a | C4-1, C4-2, C4-3 (part 3b) | t-9212 C4-1..C4-3 | seams О1 and О3 of `forge/specs/reports/20261128-factory-manual-review.md` ("Открытые стыки"): the contract text in C4-1, C4-3 and, as passages of the applied cards, in C3-2 (W1 supplied-material entry), C3-3 (G4.1 for a supplied source) and frame 2a (`refused` row, a person's pass bound to the same step and row; trusted revocation) |
| p2b | C4-4, C4-8 (part 3b) | t-9212 C4-4, C4-8; t-9213 C4-4, C4-8 | seams О2 and О4: contract text in C4-4, C4-8 and, as passages of the applied cards, in C3-1 (a row the writer did not accept: the artifact kept, re-bound or named a gap), C3-7 (per-item delivery receipt, unknown outcome named, destination re-checked before a retry) and frame X5 if its row text must change; the frame section 4 row C4-8 Owns (p1a section 5) |
| p2c | C4-5, C4-6, C4-7 (part 3b) and the L-15 cards C4-9, C4-10, C4-11 (new, appended to part 3b with their frame section 4 rows) | t-9212 C4-5..C4-7; t-9213 C4-5 | L-15 (`forge/specs/20261130-factory-problems-apart-draft.md`, `-collector-card-draft.md`, `-secret-parser-draft.md`, accepted 01.12): the cards reconciled with the applied phase 1 and the light rules, and PL6-PL11, PL16-PL19, PL21 rewritten against the applied text of the frame, part 3 and `factory/RULES.md`; PL1-PL5, PL22 (plan texts) given as passages the Lead applies |
| p2d | A1-A6 (part 4) | t-9212 A1-A6 | -- |
| p2e | A7-A23 (part 4-2) | t-9212 A7-A22 | -- |
| p2f | A36 (part 4-3), A27 (part 7) | t-9212 A36; t-9213 A27 | -- |
| p3a | A24, A25 (part 5) | t-9213 A24, A25 | -- |
| p3b | A26 (part 6) | t-9213 A26 | -- |
| p3c | A28, A29, A30 (part 8) | t-9214 A28-A30 | -- |
| p4 | A31-A35 (part 10) | t-9214 A31-A35 and its RULES rows | the RULES rows of t-9214 are returned as forks (RULES was phase 1's file) |
| A37 | A37 (L-141), its own task id | -- | r2 of `forge/specs/20261203-requirements-completeness-draft.md`: rebased on the applied phase 1 (X7 and C3-6's open entries now carry its Q2 (a) and the "proposed node"; its outcome set adopts `asked`, p1b section 5), cut to 40,000 bytes |

Inventories: `forge/specs/recon/20261202-t-9212-fixed-things-c4-a1-a23.md`, `-t-9213-fixed-things-a24-a27.md`, `-t-9214-fixed-things-a28-a35-rules.md`. Tools table: `forge/specs/recon/20261208-t-9587-factory-tools-table.md`.

## 3. Amend lines each card takes (decided; given by exact key)

Sources: p1a = `forge/specs/20261208-spec-walk-p1a-result-forms-draft.md` section 5 (table row of the card); p1b = `-p1b-knowledge-adoption-draft.md` section 5 (bullet of the card); p1c = `-p1c-levels-frame-pages-draft.md` section 5 (bullet of the card); PL<n> and the C4-9 "amends:" line = L-15 drafts above; L-114 notes = the history entries of work-list record L-114 dated 2026-12-08T08:33 and 08:37 (the owner's two questions).

| card | designer | amend lines to take |
|---|---|---|
| C4-1 | p2a | p1a C4-1; p1b C4-1; p1c C4-1 (`refusal_relaunch_max` door F14, no `no_move` on window size F16); C4-9 amends: `conductor.md` seam fallback row `conductor_fallback`, `person_words` row, `run_stage.py` journal line `no_move` and its dedupe |
| C4-2 | p2a | p1a C4-2 (the S3 line, verbatim) |
| C4-3 | p2a | p1a C4-3; p1b C4-3 (the waive choice and its `knowledge.py set`); C4-9 amends: form `collect`, `ask.py ask --scope project`, `template_missing` for forms (PL20's `ask.py` half), PL24 option text, no form offers an edit of the factory |
| C4-4 | p2b | p1a C4-4; p1b C4-4; p1c C4-4; L-114 note 08:33 (a run recorded by `obtained_by`, not `run_tests.py`: the critic at the tests gate re-runs or probes at least one test itself; if the card leaves the result on the agent's word alone, return it as a fork for the owner); L-114 note 08:37 (the 20-line print stays; advice, never a refusal, to read `output.txt` by search; for a run by the project's own tool, advice to redirect output to a file before `record`) |
| C4-5 | p2c | p1c C4-5 (unread content unknown for `secrets`/`outward_write`, door F21); PL23 |
| C4-6 | p2c | p1b C4-6; C4-9 amends: view `factory_problems`, its two figures, kind `no_move` in the closed journal kind list |
| C4-8 | p2b | p1a C4-8 (the tool leaves, decision 3; frame row Owns follows the body) |
| A1 | p2d | p1b A1; p1c A1 (К check: a finding for the owner, never a quiet edit); C4-9 amends: drift line -> "shown by this figure in the view `factory_problems` (no row)" (E3) |
| A2 | p2d | p1a A2; p1b A2; p1c A2 |
| A3, A4, A5 | p2d | p1a A3, A4, A5; p1c A3-A5 |
| A6 | p2d | p1a A6; p1b A6; p1c A6; PL20 (A6 Delivers) |
| A7 | p2e | p1a A7; p1b A7; p1c A7 |
| A8, A9, A10 | p2e | p1b A8, A9, A10 (all three parts of A10) |
| A13, A14 | p2e | p1c A13, A14 (К loop thresholds) |
| A15, A16, A23 | p2e | p1c (unchanged beyond `other`) |
| A20 | p2e | p1a closing note (cites the C3-5 F2 line) |
| A22 | p2e | p1a A22 |
| A36 | p2f | p1a A36; p1c A36 |
| A27 | p2f | p1a A27; p1b A27; p1c A27; PL12, PL13 |
| A24 | p3a | p1a A24; p1c A24 |
| A25 | p3a | p1a A25; p1c A25 |
| A26 | p3b | p1a A26; p1b A26; p1c A26 |
| A28 | p3c | p1a A28; p1c A28; PL24 (A28 (b) options text) |
| A29 | p3c | p1a A29; p1b A29; p1c A29; PL14 |
| A30 | p3c | p1a A30; p1b A30; p1c A30 |
| A31, A32, A33 | p4 | p1a A33; p1b A32 (L13, L14 norms); p1c A31-A33 |
| A34 | p4 | p1a A34; p1c A34 |
| A35 | p4 | p1a A35; p1b A35 (and L21 unchanged); p1c A35; PL15 |
| C0-4 | none in phases 2-4 | p1b and p1c name it (S12): the Lead applies the one line with phase 5 |

Gate-row count after X7 (apply review t-9607, S-a): frame section 3 holds 40 rows, with part 4-3's five 45, exactly the `gate_rules` ceiling (`forge/budgets.json`). Every pinned count in your cards' files is corrected: part 5 head, "Frame invariants touched", A24 and F108 (c) (G4.7 would be the 46th row) by p3a; part 6 "Frame invariants touched" by p3b; part 8 "Frame invariants touched" by p3c; part 10 A3n "Adds" by p4. A new gate row in any card is over the ceiling: it is a fork for the owner, never added silently.

PL20 has two halves: the A6 Delivers text (p2d) and the `ask.py` writer of `template_missing` (p2a, C4-3). PL24 is written once, in A28 (p3c); C4-3 (p2a) cites it.
An L-15 line that rests on a refusal phase 1 removed (E4: C3-6 K3 no longer refuses an unknown key, p1b) is dropped by p2c with that reason, and every other designer cites p2c for it.

## 4. Seams decided now (between designers of phases 2-4)

| # | seam | decision | writes |
|---|---|---|---|
| T1 | `factory_findings` typed fields and the kinds list (C3-1) | the C4-9 "amends:" line's field list, reconciled with the applied C3-1 (kinds tied to a removed refusal leave) | p2c, as a passage of C3-1; p2a, p2b, p2d, p2f, p3c, p4 name kinds by p2c's list |
| T2 | the waiver move and the stop card | the S1 text as applied (C3-6 note) is the one text; C4-1 carries the move, C4-3 the choice | p2a; A3-A5 (p2d) name `stops_waived` stop ids only |
| T3 | `docs_build.py facts` and person documents | as applied in C3-5 (p1a): code gives numbers, links, the unproven list; the performer writes the document; every "rebuilds the report", "template", "section list" in phases 2-4 cards becomes a facts item or a default-form item (p1a section 5 wording) | each card's own designer |
| T4 | delivery rows and receipts | the applied C3-1 `delivery` row and C3-7 text are the base; О2 extends them | p2b; p2c (C4-9) and p3c (A28, A29) cite |
| T5 | evidence obtained while the record is unavailable (О4) and evidence by the agent (L-114 08:33) | one text in C4-4 | p2b; A25 (p3a) and A34 (p4) cite |
| T6 | supplied material without a route (О1) and a person's pass at the original step (О3) | one text in C4-1/C4-3 plus their C3-2, C3-3, 2a passages | p2a; A3 (p2d) cites |
| T7 | К thresholds | a project policy number is a default key (`parallel_max`, `test_timeout_s`, reruns before `flaky`); a factory loop threshold is a data row with a door that keeps the work and names the rest | every card's designer by this rule |

## 5. DoD of every draft

`wc -c <draft>` at most 40,000; `python -B forge/tools/refs.py check` green with the draft in place; each "Old" quote `grep -F -c` 1 in its file at the base commit; a ruling row per inventory row of its cards; forks listed last (none open: write "none").
