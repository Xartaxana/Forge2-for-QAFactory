# Spec walk phase 5: rulings on the 332 inventory rows (the Lead, 08.12.2026)

Plan `forge/specs/20261208-spec-walk-light-plan.md`, Phases row 5: every row of the four fixed-things inventories (`forge/specs/recon/20261202-t-9211..t-9214-fixed-things-*.md`) has one ruling against the applied spec text at d860a4a. Per-row tables are in four parts, one per inventory, written by builders t-9662..t-9665 and accepted by the Lead (witness `refs.py check` green in each tree; one ruling quote per part spot-checked against the applied text).

| part | inventory | rows | changed | default-with-door | kept-hard | not-applicable | open |
|---|---|---|---|---|---|---|---|
| `20261208-spec-walk-rulings-1.md` (t-9662) | t-9211 frame, C0-C3 | 74 | 22 | 17 | 29 | 6 | 0 |
| `20261208-spec-walk-rulings-2.md` (t-9663) | t-9212 C4, A1-A23 | 142 | 47 | 12 | 79 | 3 | 1 |
| `20261208-spec-walk-rulings-3.md` (t-9664) | t-9213 A24-A27 | 50 | 19 | 5 | 24 | 2 | 0 |
| `20261208-spec-walk-rulings-4.md` (t-9665) | t-9214 A28-A35, RULES | 70 | 29 | 10 | 27 | 3 | 1 |
| total | | 336 | 117 | 44 | 159 | 14 | 2 |

The plan said 332 rows; the tables hold 336 (t-9665: the A30 block has 10 table rows where its scout's summary counted 9; the other three parts count their own tables by script). Every table row is ruled.

## Rulings of the Lead (decided by the Lead, the owner may cancel)

- part 2 row 142 (F76, A15 rung 1 "only when an environment already runs the earlier commit"): **kept-hard**, restated by W-384 (08.12): the earlier commit is one case of a reference (etalon, A15), an optional source of the expected result -- an earlier version of the product, another application whose behaviour or design is repeated, or anything else the project names; the factory builds or launches no reference itself (plan V3, the Lead's ruling of fork F76 (a), 25.11, carried in part 4-3); rung 1 `running_reference` opens on an environment the project or the person already runs (W-384), or on the person's word naming how to run it (decided by the Lead 08.12, the owner may cancel; P13); the factory keeps no compatibility with its own earlier versions (out of scope, W-384, W-385).
- part 4 row 43 (A32 L11 "each check's reason says regression yes or no"): **kept-hard as content, form a default**: whether a check belongs to regression is result content P24 needs (the factory finds regression and hands it over); the words "yes or no" are the page's default form (class A).
- part 1 row 32 (P24): **kept-hard** instead of not-applicable: the regression list handed to the person is part of the "left to you" content (kept-hard table, row P21); its form is free.
- Rows a builder flagged for overrule and the Lead keeps as ruled: part 2 rows 57, 66, 79 (classes Zh/K, AR-9, as the p2d draft), 92 (P20 by analogy; the owner's word 24.11 answer 3 stays in the text), 140 (F71 fork shows old option (a), folded into A2, which carries the decision); part 3 rows 8, 29 (default-with-door: the numbers stay, the door is the person's raise or the project's flaky policy), 25 (kept-hard, class K, the threshold stays), 34 (changed: the refusal now carries a door); part 4 rows 19, 46, 69 (kept-hard on class I or safety, as the drafts), 24 (kept-hard on AR-27).

## Residue for the apply fix round (no new record)

- part 3 section "Small choices closed" still says "language fallback to the English template (C3-5)"; C3-5 no longer carries it (part 1 row 64).
- part 3b C4-6 Delivers still holds the draft pointer "p1b" in the `docs_given` clause (apply rule 3).
- 27 inventory quotes of part 2 are gone as quoted: a later recon from these inventories quotes from the spec files by script, never from the inventory.
