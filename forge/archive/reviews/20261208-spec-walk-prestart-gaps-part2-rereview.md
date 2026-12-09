# Plan re-review: pre-start gaps part 2 r2 and part 2c (critic t-9712, 08.12.2026)

Reviewed at `bc941c1`: `git diff 3035d65 bc941c1` of forge/specs/20261208-spec-walk-prestart-gaps-part2-draft.md and forge/specs/20261208-spec-walk-prestart-gaps-part2c-draft.md whole, against verdict t-9700 (forge/specs/reviews/20261208-spec-walk-prestart-gaps-part2-review.md, items 1-17) and rulings R14-R21 (forge/specs/20261208-spec-walk-prestart-gaps-seams.md). Spec parts are unchanged between `bc941c1` and the current HEAD `6d9595e` (the shared tree's dirty part2b line is C2-3's K5 line, which no PQ Old touches).

## Verdict lines

1. Olds: fit -- 49/49 (PQ1-PQ37, PQ28b, PQ5b, PQ26b, PQ47-PQ55) give `grep -cF` = 1 in their target part at `bc941c1`. PQ18's Old is in two spec files and once in part2b, its target, as in r1. No two Olds overlap in their target, and no New holds another passage's Old (part 1 and 1b included).
2. Split: fit -- no passage was lost or doubled. 3035d65 held 38 ids; 2 + 2c hold 49 = 38 + 11 new, each once. 2c = PQ13-PQ25, PQ51-PQ54, as the revision line and the journal's `decomposable` event say. Rebuilt size (part 2 less its 181-byte pointer, plus 2c from its first heading) = 47,984 B, against the Lead's recorded 47,985 B for the unsplit r2: a move.
3. No shared Old with part 1 or 1b: fit -- 94 Old spans (45 PG + 49 PQ) were computed, with no overlap. Four PQ Olds share a line with a PG Old (PQ4/PG35, PQ49/PG38, PQ11/PG29, PG30, PG45, PQ12/PG36), on disjoint substrings.
4. Applies-after against the applied text: fit -- five-projects (A25 K9 tail, HANDOVER, amends, test rows), L-14 part 2 (A29 amends, keys, test, project differs, free agent) and stop_closed (frame 2a, C3-5, C4-1) leave every PQ Old once, and each New reads in place. A25 has no K10 and A29 has no K13, so PQ27 and PQ34 add free numbers. PQ13 "applies after PG14 in meaning" still reads right: PG14 gives `product_build` on evidence. Part 1 is now at the Architect (L-156), so PQ13, PQ17, PQ22, PQ23 and PQ26 wait for it in meaning (section 4 says so).
5. Items 1-17 of t-9700:
   - 1 fit -- R17 is followed. PQ47 puts the direct-entry clause once in frame 2a, worded as R17. PQ6, PQ48, PQ49 and PQ50 restate nothing. `seq > approved_plan_seq` today: frame 1, part3 2, part4 1, so after apply frame 1 only. A waived G3.P stays "none while `null`". Residual in C4-1: finding 2.
   - 2 fit -- the PQ50 `context.py` line names G3.1-G3.3 and the three pages, which match frame G3.3 and the C2-2/C2-3 owns. AR-10 is named and the row is in `test_rows.py` (PQ9).
   - 3 fit_with_fixes -- the fixture declares key `stand` `variants` (PQ17). PQ22/PQ23 carry `variant` and `attempt` (from the launch code, R10). PQ22's variant source is a second form (finding 1).
   - 4 fit -- R18 is followed: PQ26b puts `wall_s` on A25's `runs` row, written by `run_tests.py`, and the launch wall is A1's measure.
   - 5 fit -- C0-4 is the one home (PQ25), cited by PQ51-PQ54. Siblings C0-5, the C2-8 spike line and the C3-3 stop cell are unchanged, each with its why (section 5). Walk: the trail's grep, 15 hits, each answered.
   - 6 fit -- R19 is followed (PQ13-PQ15, one rejudge, then `unmeasured`, "never judged a third time"). See note 5.
   - 7 fit -- R20 is followed (PQ30, PQ32, PQ34). See note 6.
   - 8 fit -- PQ19 names the mixed outcomes, which give no decision and send rows to the Lead. Note 4 covers the rerun clause.
   - 9 fit -- PQ17 keeps a case-3 row per branch, and PQ19 scores each run by its own branch row. The conductor is a fresh chain-arm context counted in `launches`.
   - 10 fit -- the trigger is in `fixture/`, the key row names it, and only the scorer reads it (PQ17, PQ20).
   - 11 fit -- PQ9's `test_run_stage.py` clause is cut, and PQ12 keeps the ask alone.
   - 12 fit -- "unentered" is now defined by the record (PQ1, PQ2, PQ47).
   - 13 fit -- `measure/seeded/stand/shared-resource/` fits C2-6's `measure/seeded/<page>/<task>/` form and owns. The witness is carried by PQ32, PQ35 and PQ55.
   - 14 fit -- PQ5: the leaves cover the REQs `tests` writes or receives supplied.
   - 15 fit -- PQ27/PQ28 use R12/R13 wording.
   - 16 fit -- PQ17 and PQ25 match by case id, never by wording.
   - 17 fit -- PQ22 names the folder as outside C4-7's pattern.
6. Diff beyond the fixes: fit -- every new or changed passage traces to an item. The rest is housekeeping the revision line lists: base, Q12-Q14 closed, "scenarios", Q15, small choices 6-10. PQ54's free-words clause is needed for case 3's scripted "another stand: <the spare>".
7. R21 / Q15: its absence does not block this verdict. The passages must land in the next part-2 round, before apply, as R21 says.
8. Architecture: fit -- AR-10 (twice), frame 2c, 2a, row 1.7, AR-27/28 and P13 are named in section 1. Producer and reader both ways: `wall_s` (run_tests -> facts), "late" (frame 2a -> exit_check, context, facts), and `variant`/`attempt` (part 1 producers -> C2-8, C4-7).
9. VARIETY: fit -- an unknown resource stays role-held (G3.C). Direct entry errs toward a debt that the stage itself can pay. An unscripted question stays open.
10. One road: fit_with_fixes -- the plan-unentered leaves and line reach `tests` only. R21 extends them to every later stage in the next round, so the carrier is that ruling (Lead, part 2 next round). Finding 1 is a second form of one field's source.
11. Factory node: fit -- the Universality answers are walked in section 1, and A29's answers change (PQ36, PQ37).
12. Tests: fit -- every changed card has a row or a stated absence (section 3). No duplicate: PQ4 tests the debtor, PQ9 tests "late", PQ12 tests the direct-entry ask.
13. DUPLICATION AND CONSISTENCY: fit_with_fixes -- findings 1 and 2, note 3.
14. CODE QUALITY: none found: plan gate, no code.
15. class completeness: walked the "late" class (frame 2a, 2c "Late rows", A3 lines, G6.4, C3-5, C4-2 context), finding note 3. Walked the supplied-REQ class (PQ2, PQ3, PQ4, PQ5, PQ7-PQ12), finding 2. Walked the operator class (15 hits), with no residual. Walked the variant/attempt readers (PQ17, PQ22, PQ23, PQ26, section 1), finding 1. Walked the rejudge loop (PQ13-PQ15, PQ19), note 4.
16. probe: none -- plan gate, no new behaviour to mutate.
17. Closing verdict: fit_with_fixes -- 0 blockers, 2 fixes that block apply, 5 notes. Both fixes land in the R21 round.

## Findings

1. **fix, blocks apply** -- PQ22 (part 2c): "every run and evidence row carries its `variant` (from the run context; ...)". This names a source for the variant. Part 1's producer at `bc941c1` is the tool's `--variant <name>` (PG3a), and R22 (6d9595e, after this commit) rules "the variant is the tool's checked `--variant` option" and takes it off PG14's tool-filled list. The seams rule says part 2 "defines none of its own". Scenario: a C4-7 builder reads PQ22 and fills `variant` from the context with no option. The R9/R22 refusal of an undeclared or missing variant never fires on the pair's rows. Fix: cite A9's variant rule as PQ17 does ("naming its `variant` (A9's variant rule)") and drop "from the run context". failure_class: spec (R22 landed after the draft).
2. **fix, blocks apply** -- PQ10 and PQ11 (C4-1, untouched by r2) still say "a requirement the receiving performer writes itself" and "a REQ the `tests` performer writes itself". In r1 that contrasted with the supplied exception, which r2 dropped (PQ7-PQ9: "supplied or not"; small choice 6). C4-1 K7 is the supplied Z-14/Z-15 case. After apply, K7 adds the ask only for a self-written REQ, while A3 K-direct (PQ8) asks Z-14's supplied REQ too. Scenario: the C4-1 K7 test asserts one question naming only the self-written REQ, and the A3 test expects Z-14 named as well, so two cards give two outcomes for one record. Fix: "writes itself" -> "writes, supplied or not" in PQ10 and PQ11 (class of item 1/14, same artifact).

## Notes (do not block)

3. "Late" now has two frame homes: 2a (PQ47, the approval/direct-entry value) and 2c "Late rows (`seq` above what the section's critic saw)". PQ49 sets "late rows, frame 2c" next to "late by frame 2a" on one line. The citations disambiguate. Calling 2a's value "late requirement" (A3's own "late REQ") would keep one word to one meaning.
4. PQ19 says "an `unmeasured` run or comparison -> rerun, no decision on it" and sets no cap. A comparison left `unmeasured` after R19's one rejudge goes back to new runs, so the loop has no threshold. Name one (for example, one rerun, then the pair reported `unmeasured`).
5. Small choice 9 reads "still order-dependent" within the rejudge round. So t-9700 finding 6's scenario (split first round, then a rejudge where both orders give X) now counts X. That is a plain reading of R19 (a rejudge that can never resolve would be idle), but R19's "the stricter reading of C2-6" can also be read over every kept judgment. This is the Lead's to confirm, not a defect of the draft.
6. R20/PQ30: "the order of its check list as that list reaches the stage-4 group's context". No C3-2 text states the row order `context.py` prints (grep `record order` over frame, part3, part3b: 0; the control `record order` over part8: 2 lines). A `revise` appends the new row, so a revised check moves to the end of the list. G3.C (PQ34) judges the order at the critic gate, so the risk is held by role. It is the ruling's to say record order if wanted.
7. Section 8's r2 size line says "about 40,000 B", but the revision line and the journal say 47,985 B. The section 8 line is stale.

## Seam and class notes

- R21's passages (reds, report) and fixes 1-2 land in one next round. Part 2 applies after part 1 lands (L-156) for PQ13, PQ17, PQ22, PQ23 and PQ26 (meaning only).
- R22 touches PG14's field list, not PQ13's `product_build` reading.

## Spot-checks

- A3 test line at HEAD has no `test_docs_build.py` row, so PQ9's facts row is new, not a duplicate.
- A1 `wall_s` = launch wall minus `run_tests.py` intervals (part4 A1), as small choice 7 states.
- Supplied rows are written by the receiving stage through `record.py` (part3 `rows.py` W1; part3b direct entry), so PQ47 covers them, as PQ7-PQ9 say.
- G3.3 row text = PQ50's list (frame section 3). Page paths: part2b C2-2/C2-3 owns (5 hits).
- `writes itself`: 2 hits (PQ10, PQ11). Control `performer-written`: 4 hits, same file.

## Trail

Read: verdict t-9700 whole; seams R7-R21 (R22 from HEAD); part 2 at `bc941c1` whole; part 2c whole; the diff via word-diffs per passage; frame 2a/2c/3 G3 rows, section 5 row 1.7, P13; part3 C3-2 W1, supplied inputs, C3-3 K13/test, C3-5 lines; part3b C4-1 direct entry, K7, C4-7; part4 A1 `wall_s`, A3 lines and test; part5 A25 lines; part8 A28 edges, A29 amends/keys/test/free agent, A30 (c); part10 A37; part 1 PG2, PG3a, PG14, PG39, PG9; journal events of t-9706.
Commands (scratchpad/t-9712-1): `olds.py` (49 ids, dup none, lost none, every `in-target 1`, PQ18 `all-parts 2`); `grepcf.py` (`grep -cF = 1 49`); `overlap.py` (`spans 94`, no OVERLAP, no CROSS, 4 same-line pairs); size rebuild `47984`; `wd.py` word-diffs. Greps: `approved_plan_seq|after approval|late` and `stops only|stop questions only|launching model` over the spec parts, `run context`, `writes itself`, `check_group`, `measure/seeded/`, `K1[0-9]` in A25/A29. DoD: `python -B forge/tools/refs.py check` (output in the hand-back).
