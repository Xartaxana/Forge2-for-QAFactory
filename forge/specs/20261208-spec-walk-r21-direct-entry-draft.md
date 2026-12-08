# Spec walk: R21 -- the direct-entry debtor at `reds` and `report` (the Lead, 08.12.2026)

Ruling R21 of `forge/specs/20261208-spec-walk-prestart-gaps-seams.md` (part 2 r2 question Q15, rec (a); decided by the Lead, the owner may cancel). A new node beside part 2 (COORDINATOR: a new decision is not poured into a running task). Form: target, Old, New in guillemets; the Lead applies them, after part 2 (PR2-PR5 key to part 2's PQ50, PQ9, PQ8, PQ7 New texts). r2 (the Lead, verdict t-9716 (B)): PR3 row at W1, PR4, PR5, edges, readers.

## 1. Scope, invariants, checks

- Gap: on a direct entry (`plan` has no `exits` row, C4-1), a REQ written at `reds` or `report` is late and owed by that stage (part 2 PQ2, PQ10: C3-3 debtor), but only `tests` gains the `expectations`/`checks` leaves and the told-at-entry line (PQ5, PQ50); `reds` and `report` could close G3.1 only by a pass and G3.2 only by a reason.
- Rule: every stage after `plan` that may write requirements (`tests`, `reds`, `report`: A3 amends) gets, while `plan` has no `exits` row, the same conditional leaves and line. `product` runs before `plan` and is not touched.
- Invariants kept: AR-10 (a stage's debt is on its page before work); provision 4 (a gate checks the record at stage exit); the debtor stays one rule (C3-3, PQ2); no new leaf when `plan` has an `exits` row (the leaves stay conditional, PQ5's form).
- project differs: none -- the leaves follow the record's state, not the project's practice. free agent: a free agent writing a requirement late writes its expectation and check too; the factory asks the same of every late writer, not only `tests`: not worse.
- Readers: part4 (A3) is named outside forge/specs and logs only by forge/board/plan.json (6) and forge/refs.json (1) (critic t-9716; control part3b: plan.json 9); `refs.py check` reads `### <id> ` headings only. Blind spots: base origin/main `d19be45`, no spec change since `f6ad8bd`; no pinned value; `plan-unentered|plan did not run` appears in forge/specs only (records); no transitive reader.

## 2. Passages

**PR1** part4, A3 amends. Old: «`reds` + requirements, questions; `report` + requirements, questions;» New: «`reds` + requirements, questions; `report` + requirements, questions (each of `reds` and `report`, while `plan` has no `exits` row, + expectations, checks for the REQs it writes or receives supplied, as `tests`);»

**PR2** part4, A3 G6.4 paragraph; applies after part 2 PQ50. Old: «it adds to each `tests` context, so the debt» New: «it adds to each `tests`, `reds` and `report` context, so the debt»

**PR4** part4, A3 keys; applies after part 2 PQ8. Old: «the `tests` context holding the plan-unentered line» New: «the `tests`, `reds` and `report` contexts holding the plan-unentered line»

**PR5** part4, A3 edges; applies after part 2 PQ7. Old: «a REQ the receiving stage writes» New: «a REQ the receiving or a later stage writes»

**PR3** part4, A3 test; applies after part 2 PQ9. Old: «{the plan-unentered line in the `tests` context while `plan` has no `exits` row, absent once it has one}» New: «{the plan-unentered line in the `tests`, `reds` and `report` contexts while `plan` has no `exits` row, absent once it has one}; W1 over the shipped stage table {`reds` and `report` list `expectations`, `checks` as optional leaves only while `plan` has no `exits` row}»

## 3. Edges

- `plan` gaining its `exits` row between `tests` and `reds` is unreachable: C4-1 keeps skipped stages unentered (no `exits` row), and resume re-checks the same story; the REQs `tests` wrote keep their debt at `tests` (C3-3 debtor).
- A waived G3.P (`plan` exited, `approved_plan_seq` `null`) -> `plan` has an `exits` row: no leaves, no line (PQ9's not-late row).
- Comparison mode -> unchanged: the late REQ follows A3's comparison rule; the leaves are data, not a question. Night mode: waits for the night-mode card, as A3's edges say.

## 4. Seams

- Part 2 (`forge/specs/20261208-spec-walk-prestart-gaps-part2-draft.md`) owns PQ5, PQ9, PQ50; PR2 and PR3 edit their New texts after they land; PR1's Old is disjoint from PQ5's («`tests` + requirements;»).
- Part 1, 1b, 2c: no shared Old (Grep, 08.12.2026).
