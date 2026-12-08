# Plan review: spec walk L-14 draft (t-9661) -- critic t-9668, 08.12.2026

Reviewed: `forge/specs/20261208-spec-walk-l14-draft.md` at 04b92fb, with its section 10 rulings (F1-F3 all (a)); targets re-checked at HEAD 699999d (t-9666 merged since dispatch).

## Verdict lines

- part3b C4-3 (L14-4..L14-14): blocker -- findings 1-4 (an option with no executor in the draft's own fixed row; a findings outcome put on check rows; three answer moves and two report reads with no producer).
- part8 A29 (not edited by the draft): blocker -- finding 5 (F2 (a) leaves A29's applied option lists saying three options).
- part2b C2-2 (L14-1..L14-3): fit_with_fixes -- findings 9, 12 (non-blocking).
- part3b C4-1 (F1-a): fit_with_fixes -- finding 6 (blocking, one line); remark reader in finding 4.
- part3 C3-1 (F1-b): fit_with_fixes -- findings 6, 10.
- part3b C4-6 (F1-c): fit_with_fixes -- finding 6.
- factory/RULES.md: fit -- no edit; TQ-46's quote found word for word in Refusals and doors; C4-1 outline and C4-3 K9 hold the rest.
- frame spec: fit -- no edit owed; P13, AR-27, D-38 kept (go_on_without never a `passes` row; the verdict stays as computed).
- one road: blocker -- finding 2 (a second form, `outcome: not_done` on check rows, beside the frame's reason "person decided not to check"); finding 5 (two texts for one option list).
- factory node (`project differs:` / `free agent:`): blocker -- finding 6 (C4-1, C3-1, C4-6 touched by F1 carry no answer).
- VARIETY: fit -- unknown class or cause -> `other`, never refused; shape breaks never hold a message; no unknown turns into a block or a silent default.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- finding 9 (presence-check token lists need their existing tables: `record-schema.yaml` `prefix`/`fields`), finding 10 (`enum_from` form); none else found: grepped `person_classes|env_missing|delivery_blocked|prove_by_run|go_on_without|accept_always|shape_breaks` (0 hits outside the draft; control `fixes / partial`, 1 hit in part3b).
- CODE QUALITY: n/a -- plan gate, no code.
- tests: fit_with_fixes -- the L14-12 rows give one row per new behaviour, no duplicate of an existing `test_ask.py` row; missing rows for findings 1, 3, 4 follow their fixes.
- class completeness: walked every new fixed option for its executor (env_missing x5, delivery_blocked x3, prove_by_run, G6.P labels) -> finding 1 sibling; every new field for producer and reader (class, executor, change, undo, accept_always entry, `option: remark`, shape_breaks, G6.P `rows`) -> findings 3, 4; every applied text naming the touched causes (A28 (b), A29 (b), (c), C3-7 states) -> finding 5.
- probe: none -- plan gate, no new code behaviour.
- failure_class: recon (applied texts A29, frame 2c reasons and C3-5 facts sources were read but not joined to the new options).

## Findings

1. BLOCKING. Draft L14-5: the fixed `env_missing` row names no executor for `factory_does`, while L14-5's own rule says "a fixed option in its `questions.yaml` row" names one (TQ-17). Input: she answers `factory_does`; the builder must pick who runs a write into her repository (conductor never runs commands, C4-1; `ask.py` is a recorder). Sibling: `delivery_blocked` `retry` and `go_on_without` (L14-6) name none either. Fix: "`factory_does` (executor the asking stage's performer, relaunched with the answer, runs the shown `change` verbatim)"; `retry`/`go_on_without` of `delivery_blocked`: executor the delivering performer; a K row "env_missing row: every option has an executor".

2. BLOCKING. Draft L14-5 GO ON WITHOUT: "the held rows get the asking stage's outcome `not_done`". `not_done` is A26's `outcome` of findings places (part6 X4; part 4-3 explore); a held check or obligation has no `outcome` field and closes by a named reason (frame 2c Reasons: "person decided not to check" (words)). Input: CHK-3 held by an `env_missing` question, answer `go_on_without` -> no field to write, or a second form of "closed by her decision". The writer is also unnamed. Fix: "the asking stage's performer, relaunched with the answer (A28 (a)), closes each held check by the reason "person decided not to check" with the answer id as its words, an X4 place by `outcome: not_done`". The section 10 F2 ruling's "become `not_done`" reads the same way.

3. BLOCKING. Draft L14-5, environment options with no move or report road:
   (a) `person_does`: "the held rows wait for her next answer" -- no move and no follow-up, so A28 (a) sends every such answer to the conductor seam, and she has no open question to answer "done" on. Fix: `ask.py` writes at once a follow-up `follows: <qid>` ("tell me when it is done": `done` / `go_on_without`), so A28 (a) finds it.
   (b) `person_runs`: "reported not run here and left to her" -- no row, field or writer named. Fix: the performer sets the held checks' `executable_where: <her place>` (C4-4's road to C3-5 Left to you).
   (c) `undo` in the report: L14-5 says the report's "left to you" names the change with its `undo`; C3-5's facts item Left to you reads `readiness`, `executable_where`, regression only, and section 6 says "unchanged". Fix: a one-clause read named (C3-5 facts Left to you + "the `change` and `undo` of each `factory_does` answer"), as F1 did for its three clauses, or drop the claim.

4. BLOCKING. Draft L14-6 and L14-7: the G6.P message has three new parts with no producer: the label choice ("approve" vs "approve as is", from facts lists), the open items put in `rows`, and "every remark of the story verbatim before its options". G6.P is raised by `run_stage.py` at `at_stop` through `ask.py`; section 6 marks `run_stage.py` and `docs_build.py facts` unchanged and names no reader of `decisions` rows `option: remark`. The draft's own F1 (b) calls such implication a spec defect. Fix: one sentence in L14-6: "`ask.py ask --form approve` at G6.P reads the facts lists (Not proven, Open questions, rows awaiting her decision) and the story's live `decisions` rows `option: remark` through `record.py`, sets the label, fills `rows` and prints the remarks verbatim"; a section 6 row; K13/K16 already test it.

5. BLOCKING. Part8 A29 (b) gives `stand_busy` "wait 30 minutes more / the holder is gone: release / stop", A29 (c) gives `stand_unknown` "I have reset it / it is fine as it is / stop"; F2 (a) adds `go_on_without` only in C4-3. The builder of A29's rows reads a closed three-option list (edges: a contradiction with an applied text). Also `stand_unknown` is owned by `factory` after a cut, so "included" outside the owner rule needs saying. Fix: a clause in A29 (b) and (c) after "/ stop": "/ go on without the stand (C4-3 `go_on_without`; owner `environment` only)".

6. BLOCKING (one line). Section 1 answers `project differs:` and `free agent:` for C2-2 and C4-3 only; F1-a (C4-1), F1-b (C3-1), F1-c (C4-6) are factory spec edits with no answer (RULES Universality: a missing answer returns the node). Fix: "C4-1, C3-1, C4-6 (F1): project differs: n/a -- package-internal (remark row, typed fields, dashboard share; the class list is C4-3's, L14-13); free agent: unchanged".

7. Non-blocking, fix in round. Draft L14-6: plain "approve" needs nothing "left to her"; C3-5 Left to you holds the regression handover on every default pass (C2-3, P24), so the label reads "approve as is" on nearly every story. And U5's "awaiting your word" items (waived stops) are not among the lists recorded in `rows`. Fix: define the condition over Not proven, Open questions, rows awaiting her decision and U5's awaiting-your-word list; the standing handover is not a known gap.

8. Non-blocking, fix in round. Draft L14-8: "every open question due at it -- goes out in one `ask.py ask --batch` message"; the C4-3 CLI takes one `--form` and its `--batch` "writes the question row" (one). Input: G3.P approve plus two `critical` questions -> three calls, three messages. Fix: "`--batch` holds one entry per question, each with its own form; one message, one `docs_given` event".

9. Non-blocking, fix in round. Draft L14-1 (4) shows row ids ("TS-14 (the import size limit)") while L14-8/K15 count "internal row ids" as shape breaks: every question that follows rule (4) counts as breaking, and the TQ-24 share is wrong. Fix: a row id explained at its first mention is no break; the token lists come from existing tables (`record-schema.yaml` `prefix` and `fields`), never a second regex (RULES Closed variety). L14-8 says "factory paths" where RULES says "plugin paths"; use RULES' words.

10. Non-blocking, fix in round. Draft F1-b: `enum_from: factory/data/questions.yaml person_classes` is a key inside a multi-purpose file; every applied `enum_from` names a whole file (C3-1, part10). Section 1 calls `ask.py` the one reader; `record.py` becomes a second. Fix: name the form (`questions.yaml#person_classes`) as a `record.py` change in section 6 and correct section 1.

11. Non-blocking. Draft L14-5: the `knowledge.py add` call omits `--text` and `--by`, which the C3-6 CLI requires. Fix: `--text "<gap>: <subject>" --by ask.py`.

12. Non-blocking (judgment, or say why). Draft L14-1 (8): the price words "the conductor looks at it" and "one more session of <role>" put a factory role name in text she reads (P9; RULES: the story's words). The old list (TQ-15, TQ-41) had them. Fix: "the factory reviews it itself" / "one more pass by the factory (<what>)", or one clause on why the names stay.

## Seam and class notes

- U5, U29, U32, U24, U9 checked: answers written at once (accept_always), her answer row reopens, no U-n or `<file>:<n>` in any New (script: refs.py `FILE_REF`, `PLAN_KEY` over the 17 News, 0 hits; `L-14` resolves in `forge/worklist.yaml`).
- t-9666 (merged at 0063733) touched part3 and part3b; all 17 Olds still occur once at HEAD 699999d.
- The dispatch's "A29 in part6": A29 lives in part8; part6 cites it 3 times (`refs:A29`, stand fields).

## Spot-checks

- Every Old found once at 04b92fb and at HEAD, in its own target and 0 times in the other two (script, trail).
- 28 details: the ids in the draft table equal the assessment's sections 1-6 (7+6+5+5+4+1); section 2's "7" holds 6 ids, as the draft says.
- Readers premise re-run: 19 hits in 2 files (`plan.json` 17, `refs.json` 2) -- reproduces. "Table exists nowhere": `person-owned` only in RULES (1 hit, control).
- Gate rows: no New adds a gate-rules row or a card heading (45 untouched).
- Base: 04b92fb is not origin/main (origin/main 4b12a8e is its ancestor, 165 commits behind).

Per-detail sample table:

| TQ | lands in | holds |
|---|---|---|
| 18 | L14-1 (3) | six kinds named |
| 15, 41 | L14-1 (8), L14-4 | closed list on the page (W-233), no code check |
| 16 | L14-1 (7), L14-5 | page + F3 (a) refusal with door |
| 17, 38 | L14-5 | rule yes; own fixed rows miss it (F1) |
| 57 | L14-5 | yes; check-row field wrong (F2); A29 text (F5) |
| 8, 33 | L14-5 | five options; moves (F3) |
| 34 | L14-5, K11 | yes (W-234); CLI args (F11) |
| 52 | L14-7, F1-a | producer yes; reader (F4) |
| 24 | L14-8, F1-c | yes; metric noise (F9) |
| 44 | L14-6 | yes; producer (F4), condition (F7) |
| 60 | L14-6, K14 | yes |
| 46 | RULES, C4-1, C4-3 K9 | covered, quote exact |

## Trail

Read: the draft whole; the assessment whole; ledger rows TQ-8..TQ-59; seams U1-U33; C4-3, C4-1 (outline, keys), C4-6 Delivers, C4-4 at 04b92fb; C2-2, C2-1 tail in part2b; C3-1 Delivers, C3-5 facts items, C3-6 CLI, C3-7 receipts in part3; A28 and A29 in part8; part6 A26 outcome line; frame invariants, axes, 2a decisions, 2c Reasons, 2d; RULES sections Refusals and doors, Text shown to a person, Contracts, Universality; W-55, W-231..W-235, W-242.
Commands: `olds.py` (17 Olds, `git show 04b92fb:` and `HEAD:`) -> each `count_in_target= 1`, others 0; `git grep -i` new names -> 0 hits (control 1); readers grep -> `plan.json:17`, `refs.json:2`; `git grep not_done` -> only findings/explore contexts; `git grep enum_from` -> whole-file forms only; `python -B forge/tools/refs.py check` -> `refs: green`.
