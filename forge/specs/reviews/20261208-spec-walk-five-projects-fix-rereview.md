# Plan re-review: five-projects walk fix draft r2 (critic t-9691, 08.12.2026)

Reviewed: `forge/specs/20261208-spec-walk-five-projects-fix-draft.md` r2 (t-9679, full rewrite) against verdict t-9677 (`forge/specs/reviews/20261208-spec-walk-five-projects-fix-review.md`), the Lead rulings F7-F9 (draft section 7), `factory/RULES.md` and the frame. Spec at HEAD `77a5a4bc`. Passage keys are the draft's `P<n>`; finding numbers below are this review's, "t-9677 n" is the earlier verdict's.

## Verdict lines

- t-9677 finding 1 (row-named existing file exempt): fit -- fixed in P3 (the hook opens only new or story-created paths), P5 (X5 exempts only story-created AND row-named), P8 (K9 row "existing tracked `old.md` named by a `delivery` row, changed by `exec` -> X5 debt"), choice 3. Neighbour cell open: finding 1 here.
- t-9677 finding 2 (found place over source): blocker -- fixed in P3 (person-sourced only), P5, P9, P14, P20, P24, but P1 (the frame 2e quote) still lets every project place out of OUTWARD: finding 2.
- t-9677 finding 3 (reader sentences): fit -- P53, P54 as F8 rules; A10's "never a right" stays true.
- t-9677 finding 4: fit -- P2 takes the verdict's wording.
- t-9677 finding 5: fit -- P55, P39, P41; `not_reached` is a C4-4 result value (part3b `results` enum `green|red|not_reached|setup_stopped`).
- t-9677 finding 6: fit_with_fixes -- P31 names the inline-test exclusion; "never a project place" claims more than A2's matcher: finding 6.
- t-9677 finding 7: fit_with_fixes -- (a) and (b) done in section 3, (c) answered (Olds 60/60 at HEAD, below); section 3 is stale again after r4 of L-14 and two applications: finding 7.
- t-9677 finding 8 (A2 board title): open, the Lead's -- `forge/board/plan.json` A2 still "Защитить корень продукта от записи".
- ruling F7: blocker -- done in P3, P5, P8, P9 except finding 1 (an ignored existing file counts as story-created: F7 says "new files", "written first by the story") and finding 2 (P1).
- ruling F8: fit -- P53, P54.
- ruling F9: fit -- P55, P39, P41.
- class walk P56-P61 (C3-5 project differs and edges, A25 Delivers, project differs, K9, frame Places): fit -- each New reads in its sentence, each Old once at HEAD; but the walk missed C3-7 and C4-8 `project differs:`/`free agent:` (finding 3) and P1 (finding 2).
- dropped P28 and choice 4 (no whole-root refusal at `set`): fit -- under F7 a found root opens nothing under a `product` root and adds nothing inside `work_root` or a `tests` root; a whole root she sets is her word, P9 names the residual (X3 lists, the critic reads each row's path). Note for the G6.P entry text: finding 4.
- every Old at HEAD `77a5a4bc` once (script): fit -- 60/60 `old 1 new 0`, none missing; each under the card the draft names.
- class completeness: blocker -- surface "story-created" (finding 1): walked ignored existing (open), untracked existing (snapshot lists it: holds), tracked deleted then rewritten (hook allows a "new" path, X5 debt: holds), no VCS / no snapshot (existing: holds), across stories (S2's snapshot lists S1's file: holds), `mv` by `exec` (X5: holds). Surface "found place opens a write": every text naming a found folder inside the roots (14 hits) is passaged or held, except P1 and the C3-7/C4-8 node answers (findings 2, 3). Surface F3 "exit code x obligation mode": the manual-obligation cell is pre-start walk finding 12, executor t-9688 R5 keyed to P38 (finding 7).
- one road: fit -- places through `knowledge.load`, probe through A2's matcher; no project, runner or language branch. The "story-created" reader is not one yet: finding 5.
- factory node: blocker -- finding 3 (C3-7, C4-8 answers claimed "unchanged and still true", now false).
- VARIETY: blocker -- finding 1: the snapshot is silent on ignored files and the silence becomes an allow, against the draft's own AR-28 line "story-created not established -> treated as existing".
- tests: fit_with_fixes -- P8/P12 rows cover the new axes; K9 lacks "an ignored existing file in her place -> refused" (finding 1).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- finding 5 (two consumers parse the snapshot); finding 2 (P1 vs P3/P4/P30). Grep `a new file of the story in a project place` 1 hit (P1) vs `place she set` 9 hits in the draft.
- CODE QUALITY: n/a -- no code.
- architecture: blocker -- frame 2e OUTWARD (P1) and A2 disagree on one cell (finding 2); 2g holds; AR-28 (finding 1).
- probe: none -- plan gate, no behaviour to mutate.
- failure_class (blockers): capability (findings 1, 2: P3's "story-created" definition and P1 do not carry F7 as ruled) and recon (finding 3: the class walk did not reach C3-7/C4-8 node answers).

## Findings

1. BLOCKING (part4 A2, P3, choice 3; F7; AR-28). P3 defines story-created as "absent from the story's first C3-4 snapshot: not tracked at its head, not among its untracked files". C3-4 Delivers: the snapshot holds "VCS head, status, sha256 of dirty and untracked files"; ignored files are in neither list, and `world.py diff` drops them ("minus VCS-ignored files"). Input: `docs_place qa/reports` set by her answer under a `product` root; `qa/reports/local-notes.md` exists, ignored by the project's `.gitignore`. The hook finds it absent from the first snapshot -> "story created" -> overwrite allowed; X5 ignores ignored files; X3 never lists them -> her file is lost with no trace. F7 opens "new files" and counts a file "written first by the story"; the draft's own AR-28 check reads "story-created not established ... -> treated as existing". Fix: an ignored path that exists at the first snapshot counts as existing -- the first snapshot also records the paths present in each project place (ignored included), or "an existing ignored file there -> existing unless the story's `observe` events show it created" (designer's choice); K9 gains "an ignored existing file in her place -> refused". Blocks apply.

2. BLOCKING (part4 A2 `amends:`, P1; F7; frame 2e). P1's New amends OUTWARD to "a write anywhere but ... or a new file of the story in a project place (A2)": every project place, found ones included. P3 and F7: a `found:` place under a `product` root opens nothing ("else outward"); P4 and P30 say "a project place she set". Input: found `docs_place qa/reports` under a `product` root; the performer writes `qa/reports/u.md` by a shell redirect in `exec`; X5's predicate `outward_permitted` "reads the new scope" from the amended 2e -> not outward, no debt; the hook text says refused. Two definitions of one cell, the same class as t-9677 finding 3. Fix: "or a new file of the story in a project place A2 opens (A2)" (or "a project place she set, inside `work_root` or a `tests` root any"). Blocks apply.

3. BLOCKING (part3 C3-7 `project differs:`/`free agent:`; part3b C4-8 the same; RULES Universality, a node answers in its own text). Section 1 lists C3-7 and C4-8 as "unchanged and still true". C3-7 free agent: "the factory does the same, keeps a local preview, and adds only the permission gate for outward writes"; C4-8 free agent: "a free agent writes cases and bugs where the project keeps them ...; the factory does the same"; both project differs: "destination -> `accept_target` (word or found way)". After F7 a found report or case folder under a `product` root is not used this story: the default place, a G6.P entry. Input: the project keeps cases in `qa/cases/` under the product root, found -> C4-8 says the factory writes there "the same"; P3 says the default place. Fix: one passage each (as P56, P59 did for C3-5, A25): "a found folder under a `product` root -> the default place until her yes at G6.P (A2)"; free agent: "adds the G6.P question before new files in a product folder it only found". Blocks apply.

4. Non-blocking, fix in this round (P3, choice 7; RULES "everything a person decides at a gate has an executor"). P3: "the place rides G6.P as one `ask.py ask --about knowledge:<key>` entry ... the delivering performer (C3-7) writes the story's results there; files in the default place stay"; choice 7: "no copy step". Unnamed: who raises the entry (the `report` performer, or the batch builder from the facts item), and what "writes the story's results there" means when nothing is copied (later stories only, or the report sent back to its performer and again to G6.P, the part4 road "an answer that changes a status sends the report back"). Also name in the entry what a yes opens ("new files anywhere under `<path>`"), which matters for a found whole root (P28's old case). Fix: one clause in P3.

5. Non-blocking, fix in this round (P3, section 1 readers "`world.py` unchanged"). Story-created has two consumers: the hook (P3) and X5 (P5). `world.py diff` is per stage, so a file created at stage 1 reads `changed` in stage 2's diff: X5 cannot take it from the diff, and the hook has no reader but the raw `world-<stage>-<group>.yaml`. Each parsing the snapshot form is a second reader of C3-4's file. Fix: one `world.py` library function ("present at the story's first snapshot") both import; A2's `amends:` names C3-4.

6. Non-blocking, fix in this round (part4-2 A22, P31). "never a project place" claims more than "judged by A2's matcher": a place inside a `tests` root is allowed by the matcher (P2: a place never narrows a `tests` root). Fix: "never by a project place's rights (the new files a place opens under a `product` root)".

7. Non-blocking (draft section 3). (a) L-14 is r4 (t-9687), not r2; its F1-d adds "awaiting your word" to the C3-5 facts list 171 bytes from P15's Old: disjoint and additive, name it. (b) The reference draft is applied (76273cb) and L-14 part 1 (3188d47): say so. (c) t-9688 (pre-start gaps, dispatched; no file in the repository) keys R5 to P38: pre-start walk finding 12 ("a run linked to a `mode: manual` obligation does not take its result from the exit code alone; `pending` until a verdict"). P38's New is that seam: carry the clause in P38 or name R5 so whichever lands second edits it. L14-6 still rewrites C4-3's G6.P message ("Project places": 0 hits in the L-14 draft, control `L14-6` 11 hits): the r2 note stands.

## Seam and class notes

- 0 span overlaps between the 60 Olds and the 18 L-14 r4 Olds at HEAD (script; F1-d nearest, 171 bytes from P15).
- The reference and L-14 part 1 applications left every Old of this draft once (part3, part4-2, part10, part2b included).

## Spot-checks

- Olds at HEAD: `olds.py 77a5a4bc` -> 60 lines `old 1 new 0`, `total 60` (P28 withdrawn: P1-P61 less P28); nearest heading per Old matches the draft's target (P61 under frame 2a's "Places:" bullet).
- New-text pointers: 0 added; control string with 8 seeded pointers -> 8/8.
- Place phrases `(inside|under) the (granted|write) roots|roots the person (already )?granted` over the spec parts: 14 (part3 9, part3b 2, part5 2, frame 1), each passaged (P14, P56, P57, P20, P23, P24, P25, P26, P58, P59, P61) or held (C3-6 line "set with `found:<how>`, no question"; C3-7 outward definition).
- C3-4 snapshot fields: Read part3 C3-4 Delivers (quoted in finding 1).
- `read only permission rows`: part3 1, part4-2 1, both passaged (P53, P54).
- Board titles: python json walk of `plan.json` at HEAD -> A2 "Защитить корень продукта от записи", C4-8 "Договор доставки кейсов и багов (по умолчанию Markdown)".


## Trail

Read: verdict t-9677 whole; draft r2 whole; r1 P1, P3, P4, P5, P19, P21, P22, P28, P30, choices (`git show a8928d9d:`); A2 whole; C3-4 Delivers, edges; C3-7 Delivers, project differs, free agent; C4-8 project differs, free agent; C3-6 project differs; A10, A25 node answers; C4-4 `results` enum; part4 G6.P "sends the report back"; frame 2e OUTWARD and Places; RULES Universality; L-14 r4 head, L14-6, F1-d; pre-start walk finding 12; journal t-9688 dispatch. Commands: `git log`, `git diff --stat a8928d9d 77a5a4b -- forge/specs/2026112*` (6 parts); `python3 -B scratchpad/t-9691-1/olds.py 77a5a4bc 77a5a4bc` (60/60); `overlap.py` (11 + 7 L-14 Olds found at HEAD, 0 overlaps); pointer scan (0, control 8/8); greps as in Spot-checks; `python -B forge/tools/refs.py check` (hand-back).
