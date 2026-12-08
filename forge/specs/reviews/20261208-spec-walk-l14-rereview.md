# Plan re-review: spec walk L-14 draft r2 (t-9671) -- critic t-9675, 08.12.2026

Reviewed: `forge/specs/20261208-spec-walk-l14-draft.md` r2 at HEAD e2fdbfb (revision block, sections 1-9, Lead ruling F4 (a)) against review t-9668 (`forge/specs/reviews/20261208-spec-walk-l14-review.md`, findings 1-12); r1 at 04b92fb.

## Verdict lines

- r2 as a whole: blocker -- 2 blocking findings (13, 14), both new readings r2 itself wrote; 1 non-blocking (15).
- part3b C4-3 (L14-4..L14-14): blocker -- findings 13, 14.
- part8 A29 (F2-a..F2-c): fit_with_fixes -- finding 15 (non-blocking).
- part2b C2-2 (L14-1..L14-3): fit -- findings 9, 12 fixed.
- part3b C4-1 (F1-a), part3 C3-1 (F1-b), part3b C4-6 (F1-c): fit -- findings 6, 10 fixed.
- one road: fit -- one closing form for a held check (frame 2c reason), one option list per A29 row; `class` stored as text as `cause` is.
- factory node (`project differs:` / `free agent:`): fit -- section 1 answers C2-2, C4-3, C4-1, C3-1, C4-6, A29.
- VARIETY: fit_with_fixes -- finding 14 (a facts list with no producer is read as empty, so "approve" over waived items); unknown class or cause -> `other`; shape breaks never hold a message.
- DUPLICATION AND CONSISTENCY: fit -- token lists from `record-schema.yaml` `fields`/`prefix` and the journal's `launch` ids; no `enum_from` key form; none found else: `git grep -i -E` of the ten new names at HEAD -> only the draft and the r1 review (control `stand_busy`: part8 4, draft 6, p3c 1).
- CODE QUALITY: n/a -- plan gate, no code.
- tests: fit -- L14-12 rows one per new behaviour (follow-up, place set, closed by the reason, one batch of three forms, explained row id); no duplicate of a `test_ask.py` row.
- class completeness: walked every fixed option K10 now names (A28 (b) factory rows, A29 (b), (c), `approve` V4, `bug_or_not`) for an executor -> finding 13; every input of the G6.P label for its C3-5 producer -> finding 14; every A29 sentence the no-lease relaunch meets (lease, INVARIANT, `run_tests.py` start print) -> finding 15.
- probe: none -- plan gate, no new code behaviour.
- failure_class: recon (A28/A29 option lists and C3-5's list names were read but not joined to K10 and the G6.P label).

## Per finding of t-9668

1. fixed in L14-5, L14-6 for every new option (env_missing x5, the follow-up's two, delivery_blocked x3, `prove_by_run`); the class is not closed by r2's own K10 -> finding 13.
2. fixed in L14-5 (performer relaunched, frame 2c reason "person decided not to check" with the answer id, X4 place `outcome: not_done`) and section 9 F2 reading; the reason is the frame's word for word (frame 2c Reasons, `(words)`).
3. (a) fixed in L14-5, K11 (`ask.py` writes `follows: <qid>` at once, `--unsettled` words given, `follow_up_max` counted, section 6 blind spots); (b) fixed in L14-5, K11, section 6 (`executable_where`, the C3-5 Left to you item that already reads it); (c) fixed by dropping the claim, choice 8 (judged below).
4. fixed in L14-6 and section 6 (`ask.py ask --form approve` reads the facts and the `decisions` remark rows through `record.py`; two reader rows); one of its four lists has no producer -> finding 14.
5. fixed in F2-a, F2-b, F2-c (A29 (b), (c), K4); `stand_busy` is owner `environment` (A29 amends: "`stand_busy` (owner environment), `stand_unknown` (owner factory after a cut, else environment)"), so F2-b's "owner `environment` only" is the right bound.
6. fixed in section 1 (`project differs:` and `free agent:` for C4-1, C3-1, C4-6 and A29).
7. fixed in L14-6, K13 (condition over the verdict and four lists; the regression handover is no gap); the fourth list -> finding 14.
8. fixed in L14-8, K17 (an entry per question with its own `form`, one message, one `docs_given`).
9. fixed in L14-8, K15, L14-1 (4) (explained id no break; tokens from existing tables; "plugin paths").
10. fixed by choice 10 (judged below); section 1 and section 6 now agree (`ask.py` the one reader of `person_classes`, `record.py` stores text).
11. fixed in L14-5 (`--text`, `--by`, as the C3-6 `add` line has them).
12. fixed in L14-1 (8), choice 12 (no role name in a price line; "one more pass by the factory (<what>)").

## The three closures that differ from the suggestion

- Choice 8 (undo: no report item): fit. TQ-37 says "the factory then says how to undo it"; r2 shows `undo` on its own line in the option before she picks and keeps it in the answer row. Telling it before consent is the stricter direction (she cannot agree without seeing it), the r1 suggestion allowed "or drop the claim", and no reader is left owing an item: section 6's report row says "unchanged: no undo item".
- Choice 10 (`class` as text, no `enum_from`): fit. Every applied `enum_from` names a whole file (part3: `factory-problem-kinds.yaml`); A28's `cause` is typed the same way (an unknown id asked as `other`, kept as words); one reader of the table stays true; no second road.
- Choice 11 (factory-owned `stand_unknown` gets no `go_on_without`): fit. RULES Refusals and doors: a factory reason is never her choice; A29 (c) still leaves her two non-stop ways ("I have reset it", "it is fine as it is"), so TQ-57's "always an answer" keeps a way past; it is also the bound r1 finding 5 asked for.

## Findings (new in r2)

13. BLOCKING. Draft L14-10 K10: "every fixed option (the A28, A29 and L-14 rows) names its executor in its row", and L14-5: "a fixed option in its `questions.yaml` row" names one. No A28 or A29 option names an executor at HEAD (`grep -i executor` on part8: 0 hits), A28 (b) gives `causes` rows the fields `id`, `owner`, `ways_out`, `options` only, and r2 edits none of them. Input: the builder writes the `stand_busy` row and must pick the executor of "the holder is gone: release" (`run_stage.py` through `stand.py`, or her own `stand.py release`, which A29 (b) also names), of "I have reset it" / "it is fine as it is" (who writes `known`), of A28's factory "pass" (`ask.py` writes the `passes` row, `run_stage.py` moves) and of FR-50's three answers; K10 cannot pass without values the spec left silent. Siblings in the same artifact: `approve`'s V4 options and `bug_or_not`'s "file it" / "not needed" (only `prove_by_run` names `reds`). Fix (the designer picks one): (a) one clause in L14-10 or L14-5 naming them, e.g. "A28 (b), A29 (b), (c) and the `approve`, `bug_or_not` rows: every move option executor `run_stage.py`, a pass by `ask.py` (N6), FR-50's two answers that bring the source executor the asking stage"; or (b) narrow K10 and L14-5's rule to the L-14 rows and open a node, with owner, for the A28/A29 executors.

14. BLOCKING. Draft L14-6 reads "awaiting your word" as a facts list, and section 6 says "producer unchanged; `ask.py` reads the four lists". C3-5's `docs_build.py facts` enumerates its lists at HEAD -- Not proven; Left to you; Not critiqued; Added after approval; Open questions; What you decided; Reasons; rows awaiting the person's decision; Checked less; Goes outward -- with no "awaiting your word"; A30 (b) defines "rows awaiting the person's decision" as rows of an open question, bug drafts awaiting G5.P and late unconfirmed REQs, so a waived stop's items are not in it. The frame 2a line says such items are "listed in the report facts as "awaiting your word" (C3-5)", but the card it points to does not carry the list; the premise does not reproduce. Input: G3.P waived by `stops_waived`, verdict `yes`, the other three lists empty -> facts hold no such list -> `ask.py` labels "approve", `rows` names none of the plan items, and her "approve" confirms a plan she was never shown as open (AR-27: a missing list read as empty). Fix: a fourth outside-card clause (F1-d) in C3-5 facts: "awaiting your word (frame 2a: the items of each stop with a `waived` row in `stops_waived`, unconfirmed until G6.P)", the section 6 facts row changed to "changes in F1-d", and a `test_docs_build.py` facts row "a waived G3.P -> its items listed".

15. Non-blocking, fix in round. F2-a, F2-b (Lead ruling F4 (a)): the waiting target is relaunched with no lease. A29 (b) keeps "Sharing `one` -> one holder" and A29 (c) "INVARIANT: no green from a run started on a stand of unknown state"; C4-4's `run_tests.py` only "prints the stand state at start", with no lease check named. Input: `stand_busy`, she answers "go on without the stand", the performer runs a stand check anyway -> its run goes beside the holder's run, and the holder's story cannot see it; under `stand_unknown` the same run can record a green on an unknown stand. F4 (a) names this residual, but the A29 INVARIANT is still written as absolute. Fix (the choice stays the Lead's): F2-b names the exception ("a no-lease relaunch rests on the performer's closing and the G4 critic"), or, cheaper and read by code: a launch with no lease on a leased stand gets a `lease: none` mark in the run row that `run_tests.py` writes at start, so the critic reads evidence and not a claim.

## Seam and class notes

- r2 touches no heading, card id or gate row (45 untouched); every New is an addition after its Old or a widening inside one clause; nothing is reordered.
- F2-a's "`stand: none` move" reuses the `launches.yaml` column value `none` (A29 amends: column `stand` `none|run|walk`); no new value.
- `--by ask.py` fills a slot written `--by <agent:role>`. That was r1's own suggestion, and no check of the slot's form was found (part3 C3-6 lines read); no finding.
- Sibling: the A15 reference draft is reviewed in parallel; nothing here touches it.

## Spot-checks

- Olds: script over the 20 Olds of r2 (sections 3-5) at HEAD e2fdbfb -> each `count= 1` in its own target (part2b 3, part3b 13, part3 1, part8 3) and 0 in the other three; the revision block's "20 Olds" holds.
- News: script over the 20 News (16,408 characters) with refs.py `FILE_REF`, `PLAN_KEY` and a pointer pattern (U-n, T-n, t-n, r1/r2, F-n, choice/finding/section n, L14-n) -> 0 hits; 10 TQ ids in L14-1 (sources, choice 7); one Cyrillic ruling letter Д in L14-13, as part8 already writes "ruling Д".
- Readers premise re-run: `git grep -c -i -E` with the draft's pattern over READER_ROOTS less RECORDS -> `plan.json:30`, `refs.json:4` = 34; reproduces.
- Frame 2c reason "person decided not to check" `(words)`: frame line Reasons, cited by part10; found.
- Draft size: 39,869 bytes (`wc -c`), under 40,000.

## Trail

Read: r2 whole; review t-9668 whole; part8 A28 (b) options and fields, A29 (b), (c), amends, K4; part3b C4-3 Delivers (`executor` on answers); part3 C3-5 facts lists, C3-6 CLI lines, C3-1 `enum_from` forms; frame 2a "awaiting your word" line, 2c Reasons; A30 (b) definition; ledger rows TQ-26, TQ-37, TQ-43, TQ-57; `forge/tools/dispatch.py` READER_ROOTS, RECORDS; `forge/tools/refs.py` patterns.
Commands: `olds.py` (scratchpad t-9675-1) -> 20 lines `count= 1`, others 0; `news2.py` -> `news 20 16408`, one `cyrillic ['Д']`, `TQ ids in news 10`, no pointer hit; `grep -n -i executor` part8 -> no output, part3b -> 3 lines (C4-3 Delivers, K1, edges); `grep -i awaiting` part3 -> only "rows awaiting the person's decision"; `git grep -l` new names -> 2 files; readers grep -> 30 + 4; `python -B forge/tools/refs.py check` -> see the hand-back.
