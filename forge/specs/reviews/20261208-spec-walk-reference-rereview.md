# Plan re-review: the reference (etalon) draft r2 (t-9680, critic; draft t-9678 over t-9673; verdict t-9676)

Target: the fix diff `git diff e2fdbfb 186adb5 -- forge/specs/20261208-spec-walk-reference-draft.md` (58+/47-), r2 at HEAD 186adb5 (39613 B, `git show 186adb5:<draft> | wc -c`). The target files of the 23 passages are byte-equal between 5f60daf (the draft's "Olds at HEAD") and 186adb5: `git diff --stat 5f60daf 186adb5` lists only the draft, a review and logs.

## Verdict lines

- finding 1 (Lead ruling cited as the owner's word): fixed -- P3, P4, P10, P16, P21, P22 each tag the person door "decided by the Lead 08.12, the owner may cancel; P13" (Russian «решил Lead 08.12, владелец может отменить; P13») and keep W-384 on the "already running" clause; contradiction 2, fork R4 ("Decided: (a) by the Lead ... asking the owner as for R3 is the Lead's call") and section 10 agree. P10 keeps its lead-in "Restated by W-384 (08.12, the owner's word):", but the person clause in it now carries its own tag, so the sentence no longer passes the Lead's clause off as hers.
- finding 2 (board coverage red): fixed outside the draft -- L-114 `ownerIds` holds W-384 and W-385 at 186adb5; `check_coverage.py` passes (trail). The commit named as the carrier is wrong: new finding A.
- finding 3 (P4 read-only invariant too wide): fixed -- P4 New: "the factory writes nothing to another product"; "the project's own earlier build on its stand -> a write to it ... follows the ordinary permission check, as any write". The remaining foreign-product refusal is a safety refusal that a person's word still passes (RULES Universality: "a safety refusal stays a refusal, and a person's word still passes any gate (P13)"), so this is the same check, not a second rule beside it.
- finding 4 (blind-spot premise): fixed -- section 3 blind spot and F5 now name `RULES.md`, `data/secret-patterns.yaml` (Glob `factory/**/*`); `git ls-tree -r --name-only 186adb5 factory/` lists exactly those two.
- finding 5 (homonym of «эталон»): fixed -- a section 3 readers row plus the short-stem blind spot. The designer puts it under «Где живёт суждение» inside «Что затронуто», not under «3. Фордж-2», and that is correct: the hit is plan line 1348, the heading «Что затронуто» is at 1300, «3. Фордж-2» at 1095, and «**Где живёт суждение.**» at 1346. t-9676's location was off.
- finding 6 (W-385 not cited): fixed -- "W-384, W-385" sits on the no-compatibility clause in P3, P10, P16, P22; section 0 owns W-385 `executed_in`; fork R3 and section 10 say "Decided: (a), the owner's word W-385". One stretch in section 10 is new finding C.
- finding 7 (concept named two ways): fixed -- P7 says "builds or launches no reference unasked", and P10 says the same.
- Olds at HEAD 186adb5: fit -- P1-P23 each `count= 1` (script, trail).
- size-cut claim ("no item dropped"): not held -- new finding B (a live sibling line lost) and finding D (the `similar:` answer lost). Every other cut in sections 0, 5, 6 is covered by text that stayed (Spot-checks).
- tests (the draft's greps): fit -- tests 1, 3, 4 reproduce on a scratch tree built by applying the r2 passages (1 -> 0 in the four spec parts, 3 -> 3, 4 -> part4-2 3, part3 1); I did not rerun test 5 because the fix diff does not touch it.
- one road: fit -- every person door is one door, P13, tagged the same way in English and Russian; the foreign-product write refusal stays inside the protected-action check (finding 3 above).
- factory node: fit -- P7's `free agent: no` now holds: an own earlier build is written through the ordinary permission check, as a free agent with the same rights would do it; `project differs:` (P6) is unchanged in the diff.
- VARIETY: fit -- the diff changes no unknown-value move (next rung, then a question).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- the person-door tag reads the same in all six passages (applied-tree grep: 7 lines, the six tagged plus the untagged P6 `project differs:`, which cites no owner word); finding A is a wrong carrier. none found beyond: grep of `W-384` over the applied tree with the tagged lines filtered out; every remaining citation cites W-384 for the reference concept or the "already running" clause.
- CODE QUALITY: none found -- no code in the node.
- class completeness: walked every W-384 and W-385 citation on the applied tree (12 lines: plan 7, part4-2 2, part3 1, part4-3 1, rulings 1); none carries an untagged Lead clause. The sibling axis "same door, no citation": P6 line 97 ("or the person's word naming how") has no attribution and so no defect. I walked the cut in sections 0 and 5-8 item by item against r1.
- overall: fit_with_fixes, 0 blocking findings, 4 fixes (A-D), none blocks the apply.
- probe: none -- plan gate, no new behaviour in code.

## Findings

A. **Does not block; fix with the next touch of the draft. Wrong carrier commit for the board link.** forge/specs/20261208-spec-walk-reference-draft.md line 6 ("on L-114 (5f60daf)") and line 296 ("already on L-114, 5f60daf"). The link was written by a8928d9 "board: link W-384, W-385 to L-114". 5f60daf changes only L-151 in plan.json. a8928d9 comes after e2fdbfb and is an ancestor of 5f60daf. Failure: a reader running `git show 5f60daf -- forge/board/plan.json` to find the link finds L-151 only. Fix: name a8928d9.

B. **Does not block; fix before the Lead applies. A live sibling's no-overlap line was lost in the cut.** r1 section 7 had three bullets: t-9671 (C4-3, C2-2, A29), the five-projects designer's card list (… A2, A22, A27, C4-4, A35), and critic t-9670. r2 line 353 keeps one bullet, critic t-9677 (C3-1, C2-3). t-9671 is the L-14 draft r2: its header reads "designer draft r2 (t-9661, t-9671)", and it is still live (L-14 r2 blocker, review t-9675). So r2 no longer states its relation to the L-14 draft (C4-3), and of the five-projects fix it names only C3-1 and C2-3, not A2 or its part4-2 cards (A10, A22), which sit in the same file as A15. I checked, and the relation is no overlap: the L-14 draft's passages sit in C2-2, C4-3, C4-1, C3-1, C4-6 and A29; the five-projects fix draft's passages sit in A2, C3-5/6/7, C4-8, C4-4, A10, A22, A27, A35, A32, the frame, C3-1 and C2-3 (P46, P47). Neither touches A15, C3-8, F76, A31, the plan or the rulings. The only shared file is part4-2, where the A10/A22 cards differ from A15. Fix: line 353 adds "L-14 draft (t-9671; C2-2, C4-3, C3-1, A29): no shared passage" and "five-projects fix (A2, A10, A22 … in part4-2 beside A15): other cards, no shared Old".

C. **Does not block. Section 10 attributes frame axis 13 to W-385.** Line 372: "(a) by the owner's word W-385 (keep the config-key migration line of `factory/RULES.md` and frame axis 13)". W-385 verbatim is «Оставить (Recommended)», answering an `asked` that names only "the factory/RULES.md line that fills a project's missing config keys". "frame axis 13 stay" is the Lead's `open` field, which is not the owner's word. Frame axis 13 itself reads "held by key -- first story without onboarding; no state from the old factory (owner 25.11)" and holds no migration words. This is section 10, not applied text, so the harm is low, but it is the class of finding 1 again. Fix: "(keep the config-key migration line of `factory/RULES.md`, W-385; axis 13 unchanged, the Lead's reading)".

D. **Does not block. The `similar:` answer was cut from the draft.** r1 section 8 carried `similar:` (A8 and A4 `beyond` read, both name the diff, no passage) and `friction:`. Line 357 replaces both with "r2: in the t-9678 hand-back". The `similar:` line is a class-completeness result: it belongs to the durable draft, not only to a hand-back the Lead reads once. Fix: put the r1 `similar:` sentence back (about 180 B; the draft has 387 B of headroom under 40,000).

## Seam and class notes

- Overlap with the siblings named in the dispatch (not reviewed): the walk-fix draft (five-projects fix) and the L-14 draft each edit C3-1 (P46; F1-b), and the reference draft has no passage there (contradiction 4). The five-projects fix draft's own note (its line 190) still says "Its draft is not in the repository yet, so overlap is `estimate, not verified`": stale, and it is that draft's to fix (named for the Lead, t-9679).
- Ratchets and exclusions: none raised or kept.

## Spot-checks

- The size cut, item by item against r1. Contradiction 1 keeps the control ("control: part 4-2 gives 7"). Contradiction 3 is replaced by W-385. Contradiction 4 drops "(part3)"/"(part2b)", which the card ids cover (F7: one heading per id). Contradiction 6's "other senses (section 3)" now points to F2, which says "other senses". In section 5, item 2's list is covered by section 3's history rows (plan «Ответы владельца» and dated records; recon/reviews/carry; rulings-2) plus "F76's question text stays", and items 4-10 have their content kept. In section 6, F1's control is folded in, and F9 (the p2e passages already at HEAD) is subsumed by F8, which counts the Olds at HEAD. Lost: section 7 (B) and section 8 `similar:` (D). The dropped verification line is replaced by the facts below.
- Owner words read from the `words` field: W-384 «Делается, только если старая версия уже где-то запущена ...» has no person door; W-385 «Оставить (Recommended)».
- Board positive control: `git show e2fdbfb:forge/board/plan.json | grep -c W-384` -> 0 (the red of t-9676), 186adb5 -> L-114 holds W-384, W-385.
- Base: origin/main 4b12a8e is an ancestor of 186adb5.

## Trail

- Read: the fix diff whole; review t-9676; owner-words W-384, W-385 (`words`, `asked`, `open`); RULES Universality lines 77, 79-81; frame axis 13 (line 83) and the C3-6 keys line; factory-design.md safety line («Перед защищаемым действием код проверяет запреты и разрешение»); the plan headings and lines 1300-1348 at 186adb5; the sibling drafts' passage headers and their hits for A15|C3-8|A31|F76|plan.json|эталон.
- `python -I -B /tmp/claude-0/s/162320899550/scratchpad/t-9680-1/olds.py` (draft and targets read through `git show 186adb5:`) -> P1-P23 each `count= 1`, `applied 7`.
- On the applied tree: `grep -c -E 'назовёт человек|person names how|person.s word naming'` -> part4-2 3, part4-3 1, rulings 1, plan 2; tests 1/3/4 as above; control `grep -c -i -E 'keep_as_before|W-384'` part4-2 -> 2.
- `python -B forge/board/check_coverage.py` (working-tree plan.json equals 186adb5, `git diff 186adb5 -- forge/board/plan.json` 0 lines) -> `303 cards, 151 worklist records, 97 canonical specs, 17 phases, 246 decision records with open fields`.
- `git log e2fdbfb..186adb5 -- forge/board/plan.json` -> a8928d9 (L-114, W-384, W-385), 5f60daf (L-151), f0f8ce8; `merge-base --is-ancestor` for a8928d9 < 5f60daf and origin/main < 186adb5.
- `python -B forge/tools/refs.py check` -> see the hand-back.
