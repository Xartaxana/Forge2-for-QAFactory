# Plan re-review: comparison-run spec r1 (audit fixes plan item 15, t-10190PKP), critic t-10194PKP

Reviewed state: commit a9467b3b, forge/specs/20261212-comparison-run-spec.md (r1, 38520 B, sha256 `ea3ef0f9...`, non-ASCII 0, CR 0). The fix diff is scratchpad/l415-1/cmp-r1.diff. It is byte-equal to `git diff 3102aa1f a9467b3b` on the spec. The r0 verdict is forge/specs/reviews/20261212-comparison-run-review.md. The forks are taken as ruled (rulings, "Comparison spec", bullet r1: Q8 (a), Q9 (a), Q2 story projects (a)). The card files part2, part2b and part3b are unchanged between 885d4097 (the r0 base) and a9467b3b (`git diff --stat` empty), so the r0 build premises still hold. Scope is the fix diff only (non-goals).

## Verdict lines

- overall: fit_with_fixes -- B1, B2 and N1-N7 are all fixed. The scratch build of all 11 pairs on a9467b3b: witness PASS, negative control FAIL with 27 lines, refs green. One new non-blocking fix, R1: the story half of the new bar names no pair of runs, a sibling of B2 left in the bar text.
- B1: fixed -- OLD ``Bar (audit fixes plan, success 2): `free+factory` not worse than `free` on any row of C0-4's table on the same task`` NEW ``... on the same task -- on task U on every row of its key (per key row `found | missed`, false conclusions, judged by the key as C2-8 K5), on the story on any row of C0-4's table``. This is Q9 (a). The E key was changed to the same text, and it fires on ctl. "As C2-8 K5" resolves: part2b C2-8 K5 says "meaningful findings and false conclusions (by the key; ...)". The siblings agree: the m5 edge "worse than `free` on a row" covers both kinds of row, and K6's "bar line written per row with its cell" is unchanged. R1 is the residual.
- B2: fixed -- OLD ``on the story, against this card's `free` and `factory` rows`` NEW ``on the story on MyBooks and ao3-wrapper (each project its own runs, as K1), against `free` and `factory` arms of its own (2 fresh runs each, outside K1's six; K1's rows shown beside)``. This is Q9 (a), and K6 "at least 2 measured runs per arm" now holds for NO FLOWS. The sibling cr-3 in section 3 lists the three arms and gives the same count. Matrix row 14 ("cr-3's figures against `free`") and the section 2 "C, no flows" row are consistent with it. The section 6 pinned-value line (K1's six runs, F6's counts kept) is still true.
- N1: fixed -- L-428PKP now appears in four places: section 1 Needs ("Q3 (a), node L-428PKP, landing before C4-7 runs; it also turns C0-4's `never an arm on the agent-led path` guard..."), m3 ``and `skills: none` (L-428PKP);`` (with an E key), the cr-1 moment ("and L-428PKP's arms built") and the DoD id list. Worklist L-428PKP is `state: open`.
- N2: fixed -- m1 now reads ``on task U, a new free request on MyBooks outside LOCAL-1 (Q1 (a); A30 (d)'s `generality not measured` line stays)``, with an E key. The story projects are named in KNOWLEDGE, NO FLOWS, cr-2 and cr-3 as MyBooks and ao3-wrapper. These match K1 (part3b C4-7 Delivers: "MEASURING RUN on MyBooks and ao3-wrapper") and the Q2 story-projects ruling (a).
- N3: fixed -- OLD cr-9 ``three training packs (Q8)`` NEW ``three training packs (Q7)``. The only other "Q8" left in the spec is the new fork itself.
- N4: fixed -- m5 drops ``row 13: the forge-side pack reading of L-422PKP``. This is Q8 (a): only rows 09-12 may stay `not run` at phase 4's close. The m3 clause "rows 06, 07, 09-12, 13 wait on the nodes the matrix names" still agrees with that.
- N5: fixed -- the new pair m8 has OLD ``K5 the autonomy pair as C2-8 K5 and K6 with the same key bytes`` and NEW ``K5 the autonomy pair as C2-8 K5, K6 and K7 (its `caught or saved:` lines in `measure/runs/phase4/autonomy/result.md`) with the same key bytes``. It has a `present` key and a `gone` key. Its OLD hits once and sits on the same line as m4, with disjoint OLDs: applied in either order, each OLD still hits once. The carrier `measure/runs/phase4/autonomy/` is C4-7's own autonomy folder (part3b C4-7 Delivers).
- N6: fixed -- matrix rows 09-12 now carry ``item 13 (L-120; light-security spec, PR #90)``, cr-8 cites the same, and the matrix.yaml sentence cites forge/specs/20261212-light-security-acceptance.md scenarios 09-12 as the source of `observable` and `state_check` ("one form, not two"). m5 cites forge/specs/20261212-light-security-spec.md. The Q5 premise has been rewritten and reproduces: L-120 is `state: open` and tagged phase 7a, and the light-security spec has the row "6 · C4-7 | Вариант C, сценарии 09-12". Stale base: origin/main (2751d66f) is an ancestor of a9467b3b: yes.
- N7: fixed -- OLD ``-> `waits: second flow (W-528PKP)`, no moment.`` NEW ``..., moment: after the story flow is run in (W-528PKP).``. This matches W-528PKP's words ("Когда он будет обкатан, сделаем второй флоу"). The E key was changed to the same text.
- R1 (new, does not block): fit_with_fixes -- see Findings.
- class completeness: B1's walk covered the m5 worse-row edge, K6's bar line, Q9 and the E key. B2's walk covered cr-3, the section 2 arm table, matrix row 14, section 6's pinned values, K6 and the bar text (R1). N3's walk covered every `(Q` citation. N4's covered m3's wait list. N6's covered section 4 rows 09-12, cr-8, m5 and Q5. For the seams S1-S4: S1 is kept, because the light-security files are only cited and never paired. S2 is kept, because L-428PKP is a `for C0-4` need and not a pair. S3 is unchanged. S4 is kept, because cr-3's new runs have a moment and a carrier.
- one road: fit -- every new arm (NO FLOWS `free`, `factory`) is still prepared and launched by `arm.py` (m1).
- factory node: fit -- unchanged since r0.
- VARIETY: fit -- no unknown blocks or defaults. A U key row is `found | missed`, an unreached moment is `not run`, and the second-flow row now has a moment and is no longer open-ended.
- tests: fit -- the E keys are 6 + 22 `present` and 2 `gone`, with no duplicate key (case-folded). The r1 keys add 4 `present` (U request, NO FLOWS arms, L-428PKP, m8) and 1 `gone` (m8 OLD), and all 5 fire on ctl. The two changed keys (bar, second-flow moment) also fire on ctl. 22 + 4 + 1 = 27 lines, which matches the negative control.
- ratchet raises: none -- `git diff 3102aa1f a9467b3b -- forge/refs.json` is 0 lines.
- DUPLICATION AND CONSISTENCY: fit -- rows 09-12 now have one source (N6). Grepped `NO FLOWS|K1's|skills: none|any row of C0-4|on the story|Q8` over the spec.
- CODE QUALITY: none found: a texts-only spec, with no code.
- probe: none -- this is a plan gate. There is no new behaviour in code and no runner with `--root` (tool: none yet). The witness negative control and the refs positive control stand in for a probe.

## Findings

R1 (does not block; m1 Bar clause and its E key; a sibling of B2). The new bar's story half reads "on the story on any row of C0-4's table", but no comparison holds both `free+factory` and `free` on the story. UNFAMILIAR runs only on U. KNOWLEDGE has `free+factory` on the story but no `free`. NO FLOWS has `free` on the story (its own, fresh) but its C arm is `free+factory` `skills: none`. K1's `free` is one run per project, inside K1. Failure scenario: the Lead writes the K6 story bar line. He could score it against K1's single `free` run, which brings back B2's defect (one run, inside K1, where K6 asks for at least 2). Or he could score it with NO FLOWS's `skills: none` arm standing in for `free+factory`, which measures the wrong arm. Either way, a "not worse" on the story can be claimed from the wrong pair. Success 2 of the audit fixes plan names only the unfamiliar task, so the story half is an addition of the Q9 (a) ruling and is kept as ruled; only its pair is unnamed.
OLD ``on the story on any row of C0-4's table (the human count beside`` (greps once on the build)
NEW (recommended) ``on the story on any row of C0-4's table (KNOWLEDGE's `free+factory` runs against NO FLOWS's own `free` runs, per project, `compare` equal but the arm) (the human count beside``. The E bar key is extended to match.
Alternative: drop the story half, so the bar is U only, as in success 2. That reopens Q9 (a)'s wording, so the choice is the Lead's.
Where: forge/specs/20261212-comparison-run-spec.md, section 5 pair m1 NEW (Bar clause) and section E's bar key. Blocks merge: no.

## Seam and class notes

- The build changes only part2b and part3b (`diff -rq ctl tree`). Section 4's own observable words for rows 09-12 stay as a summary. The matrix.yaml sentence makes the light-security acceptance the one source. This is the N6 fix as asked, not a second form.
- R1 is the r0 verdict's own recommended B1 text carried forward. It is fixed in this round as a fix, not passed on as a line.

## Spot-checks

- Every OLD on a9467b3b hits once (count 1, lines 1), and every NEW hits 0 before. There are 11 pairs (r0 had 10, plus m8).
- Positive control for refs: in a copy (`pos`), m3's `(L-428PKP)` was changed to `(L-999999PKP, C4-99)`. refs went red with 1 finding, exit 1, on the edited-copy door ("copy edited and no legacy row": the unresolved tokens are the only legacy-kind hits in part3b). The built tree, holding only resolving ids, is green.
- Worklist status, read from the state field: L-428PKP, L-120 and L-422PKP are `open`.
- W-528PKP is `kind: word`, `scope: factory`, and its words are quoted under N7.

## Trail

Read: the r0 review (whole), the fix diff (whole), the rulings ("Comparison spec", "Audit wave 2 seams"), witness.py, part2b C2-8 K5 and edges, part3b C4-7 Delivers (projects, the autonomy folder), the audit fixes plan success lines, the light-security spec row 6 and acceptance rows 09-12, the worklist rows, the W-528PKP record, and refs.py scan_findings/judged_reds.

Ran (in scratchpad/t-10194PKP-1):
- `git diff 3102aa1f a9467b3b -- <spec> | diff - cmp-r1.diff` -> `SAME-DIFF`
- `git diff --stat 885d4097 a9467b3b -- part2b part3b part2` -> empty
- `git archive a9467b3b | tar -x -C tree`; `cp -r tree ctl`
- `bin/apply.py tree <spec> dry` -> `pairs: 11`, each `OLD count 1 lines 1; NEW count before 0`
- `witness.py ctl <spec>` -> 27 lines (25 `missing`, 2 `still there`), `exit 1`
- `bin/apply.py tree <spec>` -> c3, m3, m5, m6, m7, m8: OLD 0 NEW 1; c1, c2, m1, m2, m4: OLD 1 NEW 1 (OLD kept as a prefix)
- `witness.py tree <spec>` -> `PASS`, `exit 0`
- `diff -rq ctl tree` -> part2b and part3b only
- `refs.py check` in ctl and in tree -> `refs: green`, exit 0 each; in pos -> `refs: red, 1 findings`, exit 1
- E keys: part2b present 6, part3b present 22, gone 2, dups 0; built part3b counts: R1's OLD 1, m8 NEW 1, `(L-428PKP)` 1, `own (2 fresh runs each` 1
- `git merge-base --is-ancestor origin/main a9467b3b` -> yes (origin/main 2751d66f)
