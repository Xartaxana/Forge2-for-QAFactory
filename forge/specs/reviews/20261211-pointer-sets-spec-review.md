# Plan review: pointer-sets spec (critic t-10131PKP, L-412PKP)

Reviewed: forge/specs/20261211-pointer-sets-spec.md as accepted at 005c935 (Lead's rulings F0-F7 bind). Base read: HEAD bbe45b0 (no factory or spec change since 005c935: `git diff --stat 005c935 HEAD` touches only BOOT, worklist, a journal).

verdict: blocker -- 3 blocking findings (F3 move leaves the order duty with no home at `plan` and three spec texts naming stand as the home; pointers on the named road missed); failure_class: recon

## Verdict lines

- pointer options (P1-P15 as ruled): fit_with_fixes -- each option serves its reader (spot-checks); b1 widens to a mode rule (finding 6).
- OLD uniqueness (sections A, B): fit -- all 22 OLDs hit exactly once in their file as it stands now; the 20 applied ones hit 0 after (trail, apply.py).
- F3 one home of the `check_group` rule: blocker -- findings 1, 2.
- set additions vs the Lead's rulings: fit -- p3-1, p3-2, p6-1, p6-2 add exactly F1 (a), F2 (a); p8-1 is F5 (a); c1, c3 not applied.
- section E keys: fit_with_fixes -- on a simulated correct build every key holds, on the base 48 lines fail, two wrong builds are caught; the named witness cannot read the keys (finding 4); absent regex misses card and principle ids (finding 7).
- craft hygiene (English ASCII, no ids, no forge refs): fit -- simulated seven pages: 0 bytes > 0x7F, 0 CR, 0 hits of the id regexes (with a positive control).
- sweep re-run per hit: fit -- all 13 pointers closed; the 4 remaining hits are the Lead's non-pointers (table below).
- class completeness: blocker -- finding 3.
- readers: fit_with_fixes -- the spec's Readers miss frame 2a, part2b C2-3 and A29's seeded set (finding 1) and the A28 cost line (finding 5).
- one road (Q12): fit_with_fixes -- no project, language or case branch; p8-1's per-id pointer sentence has no data carrier (finding 8).
- factory node: fit -- `project differs:` and `free agent:` answered; a free agent meets no dead pointer, the factory role does: the change is factory-only.
- VARIETY: fit -- axes 1-13 none: no axis value read; no code reads page text; an unknown neither blocks nor defaults.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- finding 4 (a second witness reader with new key names beside td-1/witness.py); finding 2 (stand's example a second home by example). Grepped: `check_group|mutable resource|proven isolation|shared resource` over the frame spec, every part, factory/craft, craft-pages.yaml, RULES.
- CODE QUALITY: none found: no code in the plan; N3's script is scratch.
- tests (Q5): fit -- E keys are the strongest row the spec can have (no code reads page text); expected values sourced from section A/B NEW texts.
- probe: none -- plan gate, no runner with `--root` (tool: none yet); instead the build was simulated on byte copies in the scratch folder (no repo file written).

## Findings

1. BLOCKING. F3 leaves three spec texts naming stand as the rule's page. Carriers: frame spec 2a `check_group` field: "...in record order (C3-2 `context.py`; no order field) (C2-4 `stand.md`, A29; judged at G3.C)"; part2b C2-3 Delivers: "checks that share a mutable resource (A29: `check-selection` points to the `stand` page's rule, AR-10)"; part2b C2-6: "the stand shared-resource set (A29)"; part8 A29 amends "C2-6 the seeded set `measure/seeded/stand/shared-resource/` (K13's witness)" and A29 test "witness the seeded set `measure/seeded/stand/shared-resource/`". Failure: `seeded.py run --page <id> --arm with|without` runs that set with and without the stand page, which after f1 no longer holds the grouping: both arms equal, K13's witness reads "the page adds nothing" for a rule that lives on check-selection; a C2-3 builder reads part2b and restores the pointer. The Readers answer "A29 K13 ... Unchanged" is wrong. Fix: add b-edits for frame 2a (`C2-3 check-selection.md` for the grouping, `C2-4 stand.md` for the run order), part2b C2-3 and C2-6, A29 amends and test (`measure/seeded/check-selection/shared-resource/`), each with `must_contain`/`must_not_contain` keys; N2 owns widen to the frame spec and part2b (the Lead's call).

2. BLOCKING. F3 leaves the order duty with no home where it is set, and a second home by example. The run order is record order, written by the planner (frame 2a "no order field"); part8 A29 K13: "in one `check_group` with its check list in the needed order ... -> no finding". After b2 check-selection says only "share one `check_group`; the plan's critic judges it"; the order is on stand, which `plan` does not load. Input: CHK-1 deletes the demo member, CHK-2 edits its profile, one group, CHK-1 written first -> the critic reading b2 has nothing to flag; stage 4 runs CHK-1 then CHK-2 and CHK-2 goes red on data. Meanwhile stand's example "A shared resource: two checks both edit the demo member's profile ...: one `check_group`, the order of its check list as written." stays on stand (read at `product`, `tests`, `reds`, where nobody makes groups): the grouping rule taught by example on the page it left. Fix: b2 NEW "share one `check_group`, written in the order they must run; the plan's critic judges it."; p8-3 adds "written in the order they must run"; move the example to check-selection's Examples (or reword stand's to the run order alone); E `global_counts` `check_group` and the b2 `must_contain` follow.

3. BLOCKING (class). Pointers on the named road missed by the sweep and the designer. K1 counts a page named in a context as held; part3 C3-2 names requirements.md, check-selection.md, levels.md in each `tests`, `reds` and `report` context while `plan` has no `exits` row. Their pointers: levels "After you have decided what is worth automating (see the automate page)" -> automate absent in `reds`, `report`; check-selection's three `test-design` pointers ("defined once on the `test-design` page", "listed once on the `test-design` page", "its rule on the `test-design` page") and requirements' "defined on the `test-design` page" -> test-design absent in `report`. Section D answers only `plan` for them. Fix in round: add test-design.md and automate.md to the "plan did not run" line's named pages (part3, already N2's; tens of bytes) or (iii) drop levels' parenthesis and name test-design.md; with a key each. Or the Lead's exit (moved, with an id).

4. Not blocking, fix before N3. The witness the dispatch names cannot check section E: td-1/witness.py reads `present`, `gone`, `absent_re` per file; E uses `must_contain`, `must_not_contain`, `unchanged`, top-level `absent_re_each_touched_page`. Run on the base: first line `absent_re_each_touched_page: missing file` (it treats the key as a path), so no tree can ever PASS, and every must_* key is ignored. Fix: E takes the witness's key names (and `unchanged` added to it), or N3 extends td-1/witness.py, never a second reader. My evaluator (scratch ekeys.py, the spec's semantics) shows the keys themselves are sound.

5. Not blocking. Cost claims broken or stale. A28 CHOICE "pointer -- about 80 B per `product` launch": p8-1 adds a second line (~130 B) at `product`; F1 "+140%" and section F "product ~26.0 KB", "explore ~69.2 KB (+53%)" use ~15.4 KB for questions-to-person. Measured on the simulation (`wc -c`-equivalent sizes): product 10445 -> 23943 (+129%), reds 75591 -> 83934 (+11%), explore 45250 -> 67512 (+49%), tests 100075 -> 99636. Fix: p8-1 also states the `product` pointer cost (about 210 B); section F restated from the measured sizes (the Lead's ruling already orders the builder's `wc -c`).

6. Not blocking. b1 decides a mode, not only a route. "A Then on what a person must read and act on is walked by hand" sends the whole Then to a hand walk; manual-pass itself keeps "an automated check of its presence is green" beside the perception walk. Input: Then "after a declined card the message 'Card declined, try another card' is shown and stays until closed" -> no automated test, so regression loses the text check. Errs toward cost, not a pass. Fix (check-selection.md, b1 NEW): "Whether a person can read and act on what a Then shows is walked by hand, where it is judged as a person perceives it; its presence may still be automated." and the E `must_contain`.

7. Not blocking. E `absent_re_each_touched_page` lacks card, gate and principle ids: a NEW line carrying "(A29)" or "G3.C" passes. Fix: add `\b(A[0-9]+|C[0-9]-[0-9]+|G[0-9]\.[0-9A-Z]+|P[0-9]+)\b` (0 hits on the simulated seven pages).

8. Not blocking. p8-1 prints a per-id sentence ("-- read it before you cut a breach down for a bug draft") while A28 says `craft_ref` holds "ids named, not loaded": no carrier for the per-id clause, so the C3-2 builder puts a page-id table in `context.py` (RULES Universality: closed variety in data). Fix: p8-1 says the clause lives in the `craft_ref` cell beside its id (one data row per id).

9. Not blocking. Pointer rows P1-P15 collide with owner principle keys (CLAUDE.md: `P<n>` resolves in forge/PRINCIPLES.md): section 1 "stand drops the clause (P13)" reads as P13 "A person's word carries the factory through any gate". Fix: rename the rows (e.g. PT1-PT15) or write "pointer P13".

10. Not blocking. K5 "not measurable today": the clause "factory text added to a role's start load removes at least as much" is measured in bytes (+13728 vs -191 at `product`); the sentence that governs a craft page is "has no cap but is added tersely" (RULES Writing factory code). Whether the start-load clause covers craft pages is the owner's reading; proposed: K5 cites the "added tersely" sentence and states the byte figures, the reading goes to the tier above.

## Seam and class notes

- N1/N2 owns disjoint; ORDER (b2 with f1, set with page) holds. Findings 1-3 widen N2 to the frame spec and part2b.
- Class walked: page-name mentions in all 15 pages in every shape (`<name> page|rule|Outcome`, "on `<name>`", "see the <name> page", "the <name> page's craft", bare hyphenated names), against loaded sets, `craft_ref` and the direct-entry named line, both directions (pages added bring their own pointers: questions-to-person none after d1, manual-pass -> red-analysis held, red-analysis named at `product` none after e1-e3). Only finding 3's are new.

## Spot-checks

- Sweep re-run on the base: 17 hits, identical to the recon. Per hit: automate:14 closed (a1); automate:47 not a pointer; check-selection:33 closed (b1); check-selection:74 closed (b2); deep-look:4 and :28 closed (p3-2, p6-1 set additions); deep-look:12 closed (c2); exploration:7 not a pointer; exploration:12 closed (p3-1, p6-1); questions-to-person:44 closed (d1); red-analysis:16, :27 not pointers; red-analysis:51, :85, :89 closed (e1, e2, e3); stand:11 closed (p3-1); stand:15 closed (f2). K2's two found: requirements closed (g1); bug -> red-analysis at `product` closed (p8-1). The same script with the new sets on the simulated tree: 4 hits, all non-pointers.
- Option fit, checked at the spot: P1 `plan` loads levels whole; P9/P10 `tests` has bug by `craft_ref`, `reds` loads it, explore drafts no bug; P11 `reds` names test-case (page absent, outside the round); P13 test-code twin stays where red-analysis is loaded; P14 g1 matches check-selection "The kind of harm (data, money, access and so on) is written in words" and craft-pages.yaml's "damage is said as who loses what".
- K1 premises reproduced: part3 "plan did not run: ... pages factory/craft/requirements.md, check-selection.md, levels.md -- read them before your first such row" in each `tests`, `reds`, `report` context; A28 "printed by `context.py` from the new `stages.yaml` column `craft_ref` (ids named, not loaded)".
- Lead's measured sizes reproduce (`wc -c`): stand 6217, levels 3852, automate 8300, questions-to-person 13728, manual-pass 8735, red-analysis 20512, deep-look 7784, bug 10396, requirements 21009, check-selection 16791.
- Non-ASCII grep positive control: forge/FACTORY.md 263 lines; id regex positive control: the spec 94 lines.
- Stale base: base bbe45b0 is origin/main: no (origin/main 7e62f3c is its ancestor, 21 local commits).

## Trail

- Read: the spec whole; the sweep; ptr.py; td-1/witness.py; RULES Contracts, Writing factory code; PRINCIPLES P13, P27, P31; part3 C3-2 rows, note, context.py line; part6 A26 craft sets, STAGE 2, STAGE 5; part8 A28 amends and TOLD AT ENTRY, A29 amends, K13, test; frame 2a `check_group`, G3.C; part2b C2-3, C2-6; part4-3 A36; craft-pages.yaml greps; stand, check-selection headings and grouping lines; manual-pass perception rule.
- `python3 -I .../l412-1/ptr.py /home/user/Forge2-for-QAFactory` -> 17 hits (listed above), exit 0.
- `python3 -I .../td-1/witness.py ROOT SPEC` on the base -> `absent_re_each_touched_page: missing file` + 10 count lines, exit 1.
- `.../t-10131PKP-1/apply.py` (copies, OLD count, apply): every OLD count 1 (lines 1); after 0, NEW 1; c1, c3 counted, not applied.
- `.../t-10131PKP-1/ekeys.py` simulated tree -> PASS exit 0; base -> 48 failing lines; wrong build c3 applied -> 2 failures; wrong build f1 reworded keeping the grouping -> 1 failure.
- `ptr-new.py` (new sets) on the simulated tree -> 4 hits (automate:47, exploration:7, red-analysis:16, :27).
