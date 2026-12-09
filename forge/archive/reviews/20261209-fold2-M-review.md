# Review: fold round 2, group M (A4, A24, A26 merged into A26) -- critic t-9949JGZ, 09.12.2026

reviewed: forge/specs/drafts/20261209-fold2-M-draft.md (r0, M-1..M-52, 44,726 B, judged whole) against the round 2 brief, carries 12 and 22, the unmerged A4 (part4), A24 (part5) and A26 (part6) in the main checkout, and the scratch tree `fold-2/allM` (M, then the six C3 drafts). The Lead's rulings: Q2 (a), Q3 (a); Q1 went to the Architect, who set phase-2 (the Lead's added check, its own heading below).

## Verdict lines
- draft M (whole): blocker -- 2 blocking findings (F1, F2); failure_class: F1 capability (the Q2 sibling class not walked through A26's own told-at-entry lines), F2 spec (the phase was set after the dispatch)
- M-1, M-2: fit -- A4 and A24 bodies become one pointer line each; the line names the subject and the card, it restates no rule; the `amended by:` lines stay for the Lead (non-goal)
- M-3: fit_with_fixes -- the heading says "a nothing-found names why and what was tried"; after Q2 what was tried is optional (F3, does not block)
- M-4, M-6..M-9, M-14: fit -- A4's amends clauses and Delivers moved verbatim; A24's rewording of A4 Delivers (the later text) won
- M-5: fit -- carry 22: the A21 range edit becomes a pointer to C2-1's edge (part2b holds "A1-A35 and A37" once); `amend:A26` on every page rule
- M-10, M-28, M-35, M-39, M-43, M-51: fit -- Q2 (a) applied: the `--tried` refusal leaves the card's amends, keys, error direction, cost, test and carry cell
- M-11, M-12, M-15, M-16, M-17: fit as a fold, but they carry A24 rows built only in phases 3-4 with no "built with" line (F2, blocks)
- M-13: fit_with_fixes -- the C3-5 bullet it edits keeps "the `nothing_beyond` reason with its tried list" (F3)
- M-18: fit_with_fixes -- REPORT's "the critic judges that the section agrees with its facts (G6.C, as C3-5 above)" restates the C3-5 bullet (F4); EXIT (1) restates the C3-1 rule "never required (D-57HOU)" (F3)
- M-19..M-27: fit -- self-references renamed; owns gains A24's `stand.md`, `rows.py`, `reasons.yaml`, `launches.yaml` (all A24's own); deps drop self ids, gain F90 (a)
- M-29..M-33, M-36: fit -- A24 K4/K9/K10 merged into A26 K16/K4/K13; A26's cut edge leaves for A24's (A24 said "is this line")
- M-34: fit -- the three comparison/night edges become one; A4's "never a pass" kept for night, ruling Ж for comparison
- M-37, M-38: fit -- project differs and free agent merged; A24's "how" dropped where A26's "how a look is made" already answers it
- M-40: fit_with_fixes -- A24's third-question entry "`pages_check.py` How checked -- helper at the factory's build" is lost (F5)
- M-41..M-50, M-52: fit -- test rows and carry cells traced to their source rows
- A26 text M does not touch (the `reds` and `--group explore` context lines): blocker -- F1
- key map (draft 3a): fit -- complete for A4 K1-K5 and A24 K1-K10; the 7 ledger proofs (A4 K1 x2, A4 K2, A24 K4 x4) all map; no reader cites `A26 K<n>`, so K1's and K16's changed meaning starves no one
- labels: fit -- every `A26 [A-Z]` label cited outside the card still resolves (STAGE 5 x11, X4 x5, NOT ASKED x2, ORDER, OLD LIMITS, ANSWERS, carry lines L1..L41)
- carry 12: fit_with_fixes -- gone from the card; still stands in part6 section 1 (F6)
- one road: fit -- text moves inside one card; no language, project or case gains or loses a road
- factory node (project differs / free agent): fit -- the three answers merged, none dropped
- VARIETY: fit -- no unknown value gains a block, default or hand-off; Q2 removes one refusal and keeps `needs: reason`
- tests: n/a -- a spec fold, no test file
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F3, F4 (same facts and same tried rule told twice in the card)
- CODE QUALITY: none found: no code in the diff
- class completeness: walked every `tried`/`--tried`/`nothing_beyond` mention in the 18 live parts, every A4/A24 sentence (fragment script, trail), every `A26 [A-Z]` and `A(4|24) K\d` citation; F1, F3 and F6 are the Q2 siblings
- probe: none -- a spec-text draft, no new behaviour or runner

## Phase 3-4 calls of A24's sections in the merged A26 (the Lead's added check)
Phases from forge/board/plan.json (C3-1, C3-3, C3-5 phase-3; C3-2 phase-3 via L-7; C4-1, C4-6, C4-7, A1, A12, A36 phase-4). The list is not empty. The merged A26 has no "built with" line (precedent form: part8 A28 (d) "built with them (phase 4)"); its owns line says "as those cards' revisions when accepted first", which does not say the work waits for phase 3 or 4. Each row is a finding under F2:
1. C3-1 `record.py empty --reason`, `empty-outcomes.yaml` row `nothing_beyond` (C3-1 bullet; EXIT (1); K1; `test_record.py` row) -- built with C3-1.
2. C3-2 `rows.py` W1 filter check, `stages.yaml` `product` leave + filter, `context.py` stage row with filter and look line (frame 2b bullet; STAGE 2; K31; `test_rows.py` W1 rows) -- built with C3-2.
3. C3-3 `exit_check.py` X1 filtered leave at `product` (gate row X1), the goal-row skip in X1/X4, CLI `--launch explore --stage reds` only, `reasons.yaml` `stopped at a cap` (C3-3 bullet; goal-row bullet; STAGE 2 EXIT; K4, K13, K29, K30 (gate row G2.1), K33; `test_exit_check.py` X1/X4 rows) -- built with C3-3.
4. C3-5 `docs_build.py facts` two groups and `not done at stage 5: no goal named` (REPORT; K32; `test_docs_build.py` row) -- built with C3-5.
5. C4-1 `run_stage.py`: no explore step after `product`, the cut close line in the relaunch block, A1's dead end (A36 and C4-1 bullets; cut edge; K16, K28; `test_run_stage.py` rows) -- built with C4-1.
6. C4-6 dashboard (stage-2 wall and tokens) and C4-7 measuring runs (BOUND) -- built with C4-6, C4-7.
7. A1 `launches.yaml` `explore` row at `reds`, the `product` caps row bounding the look (A1 bullet; BOUND; owns) -- built with A1.
8. A12 tools row `explore` at `reds` only (A12 bullet) -- built with A12.
9. A36 the explore launch at `reds` only and its goal row (A36 bullets; STAGE 5 look) -- built with A36.
Class note: A4's clauses (C3-1 fields, C3-3 `answered_ref`, C4-1 plan-stop move, C4-3 `ask.py answer`) and A26's own (C3-3 X4, C4-1 explore exit, A36) call phases 3-4 too. A4 and A26 already sat in phase-2 with these calls. One `built with` line per card in deps covers all three origins at once.

## Findings
F1 (blocks; part6 A26 STAGE 5, the `context.py` lines at `reds` and at `--group explore`, untouched by M). Both still say "nothing found: `nothing_beyond` with `--tried`". After Q2 (M-10) the row needs `reason` and `--tried` is optional. Failure scenario: a `reds` performer follows its entry line, runs `record.py empty --kind nothing_beyond --tried "..."` and is refused for the missing `--reason`. The line told at entry names the optional flag and leaves out the required one (AR-10). The `product` line (STAGE 2) is right. Fix: in both lines, "with `--reason` (what was tried as `--tried` when given)". Same class as carry 12.

F2 (blocks; the Lead's added check above). Under phase-2, nine A24-origin rows call phase 3-4 builds and carry no "built with <card id>". Fix: one deps-line clause, e.g. "built with C3-1, C3-2, C3-3, C3-5 (phase 3), C4-1, C4-6, C4-7, A1, A12, A36 (phase 4)", or a split portion if the Architect chooses (draft Q1 (c)). The phase stays the Architect's.

F3 (does not block; Q2 siblings inside A26). (a) M-3's heading "names why and what was tried" claims a record the gate no longer asks; fix: "names why (what was tried when given)". (b) The C3-5 bullet keeps "the `nothing_beyond` reason with its tried list", while REPORT says "with what was tried when given": the same facts item is described two ways. (c) EXIT (1) restates the C3-1 bullet's "never required (D-57HOU)", which counts 2 in the card. Fix: EXIT (1) keeps "carries its reason (C3-1 above)" only. Page advice ("how a nothing-found is written (with what was tried)", HOMES) is craft, not a refusal, and stays.

F4 (does not block; M-18 REPORT). "the critic judges that the section agrees with its facts (G6.C, as C3-5 above)" and "a project form names, orders and merges it its own way (C3-5)" restate the C3-5 bullet ("the performer writes it in the form taken, the critic judges it against the facts (P27)"). That is a pointer restating a rule. Fix: REPORT keeps only what C3-5 lacks (the two groups, the stage-5 fact, the example item, the empty-line leave-out).

F5 (does not block; M-40). A24's third question classed `pages_check.py` How checked as a build-time helper. The merged line classes `pages_check.py` only for the `data` entry. Fix: "`pages_check.py` -- ... the `data` entry names a file, and How checked carries X1 with the filter (A21); stays."

F6 (does not block M; executor the Lead). Carry 12 says the refusal leaves everywhere it stood. It still stands in part6 section 1: the checks row "`nothing_beyond` carries at least one `tried` entry | A26 (C3-1 `record.py`)" and the frame-invariants line "AR-29 ... (a `tried` entry exists" / "AR-23 empty is a row (`nothing_beyond` with `tried`)". The draft (3c) names only the row. Group M may not write there (brief). The Lead's after-apply pass must list both, or carry 12 stays open. Readers sections 5/6 ("A24 (context line, `--tried`"; "C3-1 (... `nothing_beyond` `tried`)") go with the same pass.

## Seam and class notes
- Seam: `allM` A26, A4 and A24 are byte-identical to my M-only apply on copies of the main checkout (52/52, each Old unique). So no C3 group wrote in the three cards, and M applies in any order.
- Disagreements: A4 "the product look is the `explore` launch after stage 2" vs A24 -> A24 (later) won. A26 `--tried` required vs A24/D-57HOU optional -> fork Q2, ruled (a). A26's A24-pointer bullet (K3 "`--reason` alone refused") -> leaves with Q2. Q3's fact stays, as ruled (A36 part4-3 also states it; ruling recorded).
- "before it no set names `deep-look`" (M-8) for "every set stays as A24 left it". Every A26 set change names `deep-look`, and A4's `reds` + `exploration` already stood. Equivalent, nothing new.

## Spot-checks
- Draft claim "every sentence moved or named in section 4": my fragment script reports 25 A4 and 73 A24 fragments not verbatim in the merged card. I traced each one by hand: each is a renamed self-reference, a merged key or edge, or a pointer to the rule's home (C3-1 fields, QUESTIONS, EXIT (2), the C3-5 bullet). The one loss is F5. One standing-already item is missing from draft section 4: A24's "the report section -> a facts list ... (ruling А)" = A26's "the beyond section -> a facts list and a default-form item" (no defect).
- Key phrases over the 18 live parts of `allM`: 1 each for 27 moved rules (e.g. "Guard at exit, not mid-stage", "may carry ONE filter", "the look is closed: do not resume it", "--launch explore --stage product"). The 2 and 3 counts are pointers or outside cards: "NOT ONLY WHAT FAILED" (a pointer label), "writes the requirement row itself" (part4 G6.4 reading, pre-existing), "in two groups" (part5 section 1), "not done at stage 5" (A36 edge, Q3). The one in-card exception is "never required (D-57HOU)" (F3). Refusal phrases "needs what you tried", "`needs: [reason, tried]`", "--tried \" \"", "one `--tried`" count 0. Positive control: the same loop counts "`nothing_beyond` carries at least one `tried`" 1 (part6:13).
- A28's `--tried` (part8 L44, L52) is `ask.py ask --form critical`'s own flag, never refused. It is not carry 12.

## Trail
- Read: the draft whole; the brief; carries 12, 22; main checkout part4 A4 (L67-79), part5 A24 (L29-51), part6 A26 (L29-59) and section 1; `allM` part6 A26 (L29-71), A4, A24; forge/board/plan.json rows A4, A24, A26, C*, A1, A12, A28, A36, L-7; sibling review R4 (form).
- `python3 apply_m.py <draft>` on copies (scratchpad/t-9949JGZ-crit-1): "applied 52"; `diff` A26/A4/A24 vs `allM`: empty, rc 0.
- `frag.py a4.txt a24.txt`: "a4.txt 121 missing 25", "a24.txt 195 missing 73" (traced by hand, above).
- `grep -o -F -i` loop over `ls 2026112*-forge2-light-factory-spec*.md` (18 files): counts as in Spot-checks.
- `grep -r -o 'A26 [A-Z]...'` less archive/drafts/reviews: STAGE 5 11, L41 15, X4 5, NOT ASKED 2, ORDER 1, OLD LIMITS 1, ANSWERS 1; each resolves in the merged card. `grep -E 'A26 K[0-9]+'` less archive: draft only (control `A28 K[0-9]+` in part6: 1). `\bA(4|24) K[0-9]*`: 7 ledger hits + rulings 1.

## Re-review r1 (critic t-9949JGZ, draft r1 at 718498e; the fix diff against r0 at 3d3f440)

### Verdict lines
- draft M r1 (whole): fit_with_fixes -- F1-F5 closed as prescribed, 0 blocking findings, 1 fix that does not block (R1-F1)
- F1: fixed -- M-54 and M-55. Both context lines now read "with `--reason` (what was tried as `--tried` when given)". "`nothing_beyond` with `--tried`" counts 0 in the applied A26.
- F2: fixed -- M-27 adds "Built with C3-1, C3-2, C3-3, C3-5 (phase 3) and C4-1, C4-6, C4-7, A1, A12, A36 (phase 4)". That covers all nine rows of my list, and G2.1 (K30) is covered through C3-3's `gate-rules.yaml`. It is one clause in deps, so no second home. It is the build-order rule the Architect ruled at 13:00 (brief end, verbatim), so no rule of the designer's own. The board refs are the Lead's.
- F3: fixed -- (a) M-3: the heading reads "names why (what was tried when given)". (b) M-53: "with its tried list" counts 0. (c) M-18: EXIT (1) keeps only "carries its reason (C3-1 above)", so "never required (D-57HOU)" counts 1 (the C3-1 bullet).
- F4: fixed -- M-18: REPORT drops the critic sentence and the project-form sentence. "merges it its own way" counts 0 in A26, and "the critic judges" counts 1 (the C3-5 bullet).
- F5: fixed -- M-40. "How checked carries X1 with the filter (A21)" counts 2 (STAGE 2 and the third question). The third-question line names what each tool checks and classes it, as it already does for the `data` entry (also stated in C2-1's bullet). It is not a second home, and the wording is the one I prescribed.
- F6: the Lead's -- the brief's reader-pass item now lists all three `tried` mentions in part6 section 1. Not judged here.
- M-53, M-54, M-55: fit -- each Old counts 1 and is disjoint from the other Olds on its line. Each is a Q2 rewording of an existing sentence, so no new rule and no second home.
- R1-F1 (does not block; part6 A26 deps line, the M-27 New): the A4 rows of the merged card call phase 3-4 builds that the built-with clause does not name, and neither does deps:
  - C3-8 (phase 3): `common_logic` dropped, `person_word` `needs`, the Guard's C3-8 `other`.
  - C4-3 (phase 4): `bug_or_not` sections `beyond`/`proposed_tests`, and `ask.py answer` writing the requirement row (QUESTIONS; K25).
  - A3 (phase 3): G6.4 counting that row confirmed.
  The Architect's check named the A24 sections only, and A4 sat in phase-2 with these calls already. So this is the same class, and a gap rather than a defect. Fix of this round, if the Lead takes it: add "C3-8, A3 (phase 3)" and "C4-3 (phase 4)" to the clause and to deps. Whether to widen past A24 is the Lead's decision.
- seam: fit -- M r1 applies over HEAD 718498e with the six C3 groups applied: 55/55, each Old unique. part4, part5 and part6 come out byte-identical to the tree t-9949JGZ-rr-1 (cmp). The C3 groups left A4, A24 and A26 unchanged (diff 3d3f440 vs 718498e over the three card ranges: empty).
- passages otherwise: fit -- between r0 and r1 only M-3, M-18, M-27 and M-40 changed, and M-53..M-55 were added (diff of the passage lines). The rest stands as judged in r0.
- size: 46,250 B, over the designer cap; the Lead takes it whole (not a finding).
- probe: none -- spec text, no new behaviour.

### Trail
- `diff fix.diff` read whole (101 lines); `git show 718498e:...brief` tail (the Architect 13:00 verbatim); `plan.json` phases A3 phase-3, C3-8 phase-3, C4-3 phase-4.
- Copies of part4, part5, part6 at 718498e plus the r1 draft in scratchpad/t-9949JGZ-crit-2: `python3 apply_m.py draft.md` -> "applied 55"; `cmp` against t-9949JGZ-rr-1 -> "same" x3.
- `diff` of the three card ranges at 3d3f440 vs 718498e -> "unchanged by C3" x3.
- `grep -o -F` over the applied A26: "with `--reason` (what was tried as `--tried` when given)" 2; "`nothing_beyond` with `--tried`" 0; "never required (D-57HOU)" 1; "with its tried list" 0; "names why (what was tried when given)" 1; "the critic judges" 1; "merges it its own way" 0; "How checked carries X1 with the filter (A21)" 2; "Built with C3-1" 1.
- `diff` of `^\*\*M-` lines r0 vs r1: M-3, M-18, M-27, M-40 changed; M-53, M-54, M-55 added.
