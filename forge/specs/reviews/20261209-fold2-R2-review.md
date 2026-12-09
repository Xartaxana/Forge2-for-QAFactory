# Review: fold round 2, group R2 (C3-2) -- t-9951JGZ critic, 09.12.2026

draft: forge/specs/drafts/20261209-fold2-R2-draft.md (r0, 37 passages); brief forge/specs/20261209-fold-round2-brief.md; the Lead's rulings: journal return of t-9951JGZ ("Q1 A36 own pointer, Q2 A28 whole pointer, Q3 A27 rows.py sentence folded (A27 stays a card, its sentence leaves), Q4 nothing"); scratch tree /tmp/claude-0/s/162320899550/scratchpad/fold-2/all (R2 R1 R3 R6 R4 R5 applied).

## Verdict lines
- R2 draft (the one check, rulings 2 (c)): fit_with_fixes -- every C3-2 rule of the 20 ids on the `amended by:` line stands once in the folded text, nothing new found; four small fixes, none blocking (findings 1-4), one reader for the Lead (finding 5).
- R2-1..R2-6 (table cells): fit -- each cell gains exactly the ids its amendment named (A3, A6, A7, A8, A16, A31, A32, A33, A37); no `+ <id>` C3-2 clause remains (counts 0).
- R2-7 (new bullet): fit_with_fixes -- the A3 conditional leaves and the four pointers are right; its second sentence restates the table cells (finding 1).
- R2-8 (`rows.py`): fit -- A27's built-reader rule, A12's `tools` check and A21's due-rule miss, each once.
- R2-9, R2-10 (`context.py`): fit -- A6, A8, A3 lines and B16 (d)'s `.ceiling` reading byte-equal in meaning.
- R2-11, R2-12 (K2, K13): fit -- A21's key and A3's context key clause, each once.
- R2-13 (test): fit_with_fixes -- every moved row present with a source; separators (finding 3).
- R2-14, R2-16..R2-18, R2-20, R2-21, R2-24..R2-27, R2-30, R2-32, R2-34..R2-37 (removals): fit -- each removed clause's rule is traced below.
- R2-15: fit_with_fixes -- pointer lost its verb (finding 2).
- R2-19, R2-22, R2-23, R2-28, R2-29, R2-31, R2-33 (pointers): fit -- each names subject and card, restates no rule; R2-31 follows F1-23.
- the Lead's rulings kept: fit -- Q1 A36 own pointer (R2-7); Q2 A28 whole, pointer only, (d) TOLD AT ENTRY untouched; Q3 A27 stays a card, its `rows.py` sentence leaves (R2-29) and stands in C3-2 (R2-8); Q4 nothing written (C3-2 holds no "lower `seq`" wording: Grep of `G4.1|lower.seq|earlier requirement` over the folded C3-2, 2 hits, neither a G4.1 wording); A4/A24 -> one pointer to A26 (brief).
- one road: fit -- none found: a text fold; no language, project or case gains a branch.
- factory node (project differs / free agent): fit -- C3-2's answers unchanged; each amendment's own lines stay with it.
- VARIETY: fit -- no value meets a new block, default or hand-off; text only.
- class completeness: surface = amendment sentences that name C3-2. Walked all 20 ids of the line, plus every `- amends` line naming C3-2 in the live parts (script, 21 hits): A23 (Q4, nothing), C4-12, C4-14, C4-15 (not on the line; their passages already stand in C3-2: "(C4-12)", "(C4-15)", the C4-14 door, read in the folded card). A24/A26/A27 have multi-line amends: read by hand.
- probe: none -- a docs-only fold draft, no new behaviour.

## Findings
1. Not blocking, fix before apply. Draft R2-7 (part3 C3-2, new bullet), sentence 2: "`questions` in the `plan`, `tests` and `reds` sets (A31), `stand` in the `tests` and `reds` sets (F215 (a), A33) and `assumptions` in `tests`' reads (...; A32) land in the order part10 E5 gives." The three facts already stand in the cells R2-3..R2-5, so each now stands twice inside C3-2 (a pointer restating a rule, brief "one home"). Also E5 orders only craft sets naming an absent page (`questions.md`, `stand.md`); the `assumptions` read names no page, so the order clause says nothing for it. Proposed: "The `questions` and `stand` craft-set cells land in the order part10 E5 gives (A31, A33; F215 (a)); the `assumptions` read: F216 (a), a check's precondition reaches `tests` (A32)." -- or drop the restating half and keep the markers.
2. Not blocking, fix before apply. R2-15 (part4 A3 G6.4): New «, and the `context.py` lines for a late REQ and for an unentered `plan` (C3-2).» follows "the finding stage owes no option for its late REQ ... (...)" and has no verb, so it reads as a second object of "owes no". The old text said `context.py` ADDS them (told at entry). Proposed New: «; both are told at entry by the `context.py` lines for a late REQ and for an unentered `plan` (C3-2).»
3. Not blocking, fix before apply. R2-13 (part3 C3-2 test): the card's one table joins a row's sources with commas ("decision 1, D-38", "X7, W-407JGZ") and rows with ";". The moved rows keep their old line-end ";" between sources: "| audit 3; plan v1.10 F1;", "| audit 1.3, 1.5 (P14); plan v1.10 F9, F15;", "| plan 1д; plan v1.10 F6;" -- "plan v1.10 F1" etc. now parse as rows. Write "audit 3, plan v1.10 F1", "audit 1.3, 1.5 (P14), plan v1.10 F9, F15", "plan 1д, plan v1.10 F6". (Optional, not a finding: "W1 (each miss class, green rows)" now covers both new W1 classes.)
4. Not blocking. part4-2 A8 (unchanged by the draft): K5 "no `--base` -> the base from `change_ref`, printed with its source" and the edge "(...; so base and source always print)" are A8 lines about the print that now stands only in C3-2 `context.py` ("with the base used and its source (G3.5, A8)"). The draft moved A3's and A21's key clauses (K13, K2) but names neither A8 line. Either move K5's print half into a C3-2 key, or add a section 3 line saying why it stays with A8 (the default half is A8's `world.py` rule).
5. Not blocking, a reader for the Lead (round 3 zone). part7 A27 C4-1 sub-bullet: "`start` prints the `not built` lines and writes their rows (C3-2 line above; PL12)". "line above" now lands on R2-29's pointer, which forwards to C3-2: resolves in two steps. Repoint to "(C3-2 `rows.py`; PL12)" when C4-1 folds, or list it as `shared:` in 4a.

## Seam and class notes
- R2 writes in no A4, A24, A26 passage; parts touched: part3, part4 (A3, A6), part4-2, part7, part8, part10 (amends clauses only, tables whole).
- R2-16 and R2-15 cut a C3-2-only clause from A3 sentences that also serve C3-3; R3 edited the same keys line after R2 and both apply (scratch: A3 keys read "keys: G6.4: ... `unconfirmed` until `is_requirement`; C4-1 K1 ..."). Clause-level, no overlap.
- Stale prose outside the cards (no tool reads it): forge/specs/20261126-forge2-amended-by-map.md quotes A31's removed "with A26's and A33's changes the sets read" twice (a dated audit); part10 A35 amends "by A33's set change" still resolves through C3-2's "(F215 (a), A33)". Part10 section 1 "Adds", part10 and part8 section 5 C3-2 lines, part8 section 6 `stage_start_load.ceiling`: left for the Lead (draft 4a), counted below.
- Carry tables A31..A37 (rows, keys, edges) untouched: A31 K5, A33 K6, A37 K6 stay (brief lesson 3).

## Rule trace (amendment -> folded place)
- A3: leaves product/tests/reds/report + requirements, reds/report + questions -> cells R2-2, R2-4..R2-6; conditional expectations/checks -> R2-7 bullet; G6.4 exit -> R2-6; two context lines -> R2-9; key clause -> K13 (R2-12); test rows -> R2-13. Left in A3: one pointer (R2-15).
- A6: D4 after_critic -> R2-1; context line -> R2-9; A6 keeps a pointer (R2-19).
- A7: G4.6 -> R2-4. A16: G5.4 -> R2-5.
- A8: `diff_hunks` required -> R2-3; G3.5 -> R2-3; change line + base and source -> R2-9; pointer R2-23 (see finding 4).
- A12: `tools` per (kind, stage) -> W1 sentence R2-8; edge folded into it; test row -> R2-13.
- A21: W1 miss + invariant -> R2-8; key -> K2 R2-11; test row -> R2-13; A21 keeps one Delivers pointer (R2-28).
- A27: `rows.py` built-reader sentence -> R2-8; test row -> R2-13; check-table cell -> pointer R2-31; thin values and `context.py` sentence stay (pointer R2-7).
- A31 questions sets, A32 `assumptions` read, A33 `stand` sets -> cells R2-3..R2-5 (and finding 1); A31's sum leaves (R2-34) -- A26's deep-look/exploration clause stands in part6 A26 amends, so nothing is lost.
- A37 sources leaves -> R2-2..R2-6; late-source line already in C3-2 (`amend:A37`); skip-list edge stays (L8).
- B16 (d) `.ceiling` -> R2-10; B16 amends and Delivers keep a pointer (R2-32, R2-33).
- Stay: A4, A24, A26 (M; pointer), A36, A28 (pointers), A10 (existing pointer), C4-11 (shared).

## Spot-checks
- Each Old byte-exact and unique in the main checkout (script: 37/37 count 1); in the scratch every Old gone (R2-7, R2-13 are inserts, their Old is the New's prefix) and every New present (R2-14's New was re-edited by R1/R3 after: the C3-2 clauses are absent, phrase "+ G6.4" counts 0). Short News count many (e.g. «;») by design.
- Key phrases over the live parts of the scratch tree (frame + parts 2..10), case-insensitive, count 1 each, part3: "plan did not run", "a requirement found now", "write the rows file for", "change: <n> hunks", "the base used and its source", "row of `launches.yaml` has `tools`", "no due rule is untold", "due rule without page", "W1 `tools` per (kind, stage)", "the expected data files = those named by a built reader", "once B16 (d) lands", "optional leaves only while `plan` has no `exits` row", "an unbuilt card's file absent -> not expected", "a check's precondition reaches `tests`", "kind: not_built", "as A28's `craft_ref` line", "for the REQs they write". Gone (0): "pair without `tools`", "reads the scalar before", "+ D4", "+ G4.6", "+ G3.5", "+ G5.4", "+ G6.4", "+ `assumptions`", "+ `stand`", "+ `questions`", "the late-source context line", "the full sets in A31", "with A26's and A33's changes". Positive control: the same script on the main checkout finds each moved phrase 1 in its old part (e.g. "plan did not run" part4:1, "no due rule is untold" part4-2:1).
- Counts above 1, each read: "a due rule with no page" 3 = C3-2 K2 + A21 heading + A21 pointer; "plan-unentered line" 2 = K13 + test row; "never read as empty" 2 = C3-1 record edge + C3-2; "stage_start_load.ceiling" 2 = part8 sections 5, 6 (Lead's).
- Draft claims re-run: "A26 keeps its own deep-look clause" -- part6 A26 amends: "`reds` = red-analysis, bug, exploration, deep-look; ... `tests` + deep-look"; reproduced. "C3-2 holds no G4.1 wording" -- reproduced (above).

## Trail
- Read: CLAUDE.md; the dispatch; journal rows of t-9951JGZ; the brief; round 1 brief (fold, seams, draft form, Open); rulings 2 (c) (Grep); the draft whole; C3-2 main and scratch (awk extract, diffed); part4 A3, A6; part4-2 A8, A12, A21, A7/A16/A10/A23 amends (Grep); part4-3 A36 amends; part6 A26 C3-2 clauses; part7 A27 (Grep); part8 B16 (Grep); part10 E1-E5, A31/A32/A33/A37 amends, Delivers, keys; part3b C4-11 clause; F1/F2 reviews (Grep F1-23, A7).
- Commands: scratchpad/t-9951JGZ-crit-1/chk.py (Old/New counts, main and scratch: 37 lines, Old main 1 each); count.py over phr.txt and phr2.txt (results above); `cmp` of every main part with scratch (7 parts differ: part3, 4, 4-2, 4-3, 7, 8, 10); amends-naming-C3-2 scan (21 cards).
