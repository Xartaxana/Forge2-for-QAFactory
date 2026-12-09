# Re-review and plan pass: part 2 r3 / 2c (fix diff) and the R21 draft (critic t-9716, 08.12.2026)

Reviewed at `458bcfe`. Item A: `git diff bc941c1 458bcfe` of the part 2 and part 2c drafts, against verdict t-9712 (forge/specs/reviews/20261208-spec-walk-prestart-gaps-part2-rereview.md) and ruling R22. Item B: forge/specs/20261208-spec-walk-r21-direct-entry-draft.md against part4 A3 at HEAD, with part 2's PQ5, PQ9 and PQ50 New texts applied. Decisions stay the Lead's. Only proposals are made here.

## Verdict lines

### Item A -- part 2 r3 and part 2c fix diff

A1. Olds: fit -- 49/49 PQ Olds are found once in their target at `458bcfe`. This includes the part2b C2-3 K5 line applied by 7bb83e1. The changed passages are PQ10, PQ11, PQ19 and PQ22. Each keeps its Old byte-equal, so only the New changed. No id was lost or added.
A2. Fix PQ22 (t-9712 finding 1): fit_with_fixes -- "from the run context" is gone. The New now cites A9's variant rule, which part 1 PG3a names VARIANT RULE (`--variant`, refused when undeclared). It also adds ", R22", which is a pointer (finding 1).
A3. Fix PQ10/PQ11 (finding 2): fit -- both now read "writes, supplied or not", the same words as PQ7. PQ11 adds "(Z-14 included)", which matches C4-1 K7 at HEAD: Z-14 is the supplied case with an explicit effect. `writes itself` gives 0 hits. The control `supplied or not` gives 7 in part 2.
A4. Note 2 (t-9712 note 4, the PQ19 cap): fit -- "one rerun ... a second `unmeasured` -> no decision, both arms' rows to the Lead". The threshold is named, and PQ23 inherits it through "as C2-8 K5 and K6".
A5. Note 5 (t-9712 note 7, size): fit -- `wc -c` at `bc941c1` gives 38352 / 10309, as the line says. At r3 the sizes are 39288 / 10414, both under 40,000 B.
A6. Notes 1, 3, 4 (section 5 lines): fit_with_fixes -- the R19 confirmation is in place. The R20 order sentence is a decision that a card must carry (finding 2). The "late" line makes a claim that A3 contradicts at HEAD (note 4). Both lines cite the wrong t-9712 note numbers (finding 3).
A7. Diff beyond the fixes: fit -- the r3 block, PQ10, PQ11, PQ19, PQ22, the two section 5 lines and the size line. Nothing else changed.
A8. One road: fit -- no new exclusion. VARIETY: fit -- no unknown value is read.
A9. Tests: fit -- no test row changed.
A10. DUPLICATION AND CONSISTENCY: fit_with_fixes -- finding 1. PQ22 is the only New with an R-n id among the 97 passages of parts 1, 1b, 2, 2c and R21. CODE QUALITY: none found: plan gate, no code.
A11. class completeness: walked "run context" over part 2/2c (0 hits; control: part 1 and 1b, 2 hits) and the variant readers PQ17, PQ22, PQ23, PQ26. Walked "writes itself" / "receiving" over part 2 (PQ7, PQ10 answered). Walked R-n pointers across every New (finding 1). Walked "late" senses in frame 2a, frame 2c and A3 Delivers (note 4).
A12. probe: none -- plan gate, no new behaviour to mutate.
A13. Item A closing: fit_with_fixes -- 0 blocking findings. Findings 1 and 2 are edits to make at apply. They need no further round.

### Item B -- R21 short draft

B1. Olds: fit -- PR1 is found once in part4 at HEAD and once after part 2 is applied. PR2 is found 0 times at HEAD (as it must be), once in PQ50's New, 0 times in PQ9/PQ5 News, and once after apply. PR3 is found 0 times at HEAD, once in PQ9's New and once after apply. PR1 and PQ5 share a line on disjoint substrings.
B2. No shared Old with part 1, 1b, 2, 2c: fit -- 0 span overlaps, and no other New holds a PR Old. The same-line pairs PR1/PQ5 and PR1/PQ5b were detected, which is the positive control.
B3. Fit to A3 and the PQ texts: fit_with_fixes -- PR1, PR2 and PR3 read in place. A3 edges (PQ7) and keys (PQ8) are not widened (finding 5).
B4. Edges: fit_with_fixes -- two edge statements have no premise or misstate A3 (finding 6). The class closes: direct entry at `reds` or `report` (`tests` unentered) was traced. A check `reds` writes owes G4.2. Its leaving stage `tests` is unentered, so by PQ2 `reds` owes it, and `reds` leaves `runs`. A REQ `report` writes owes G6.2, and `report` leaves `results`. No new gap.
B5. project differs / free agent: fit -- the node answers both. "none" carries its reason, since the leaves and the line are package-internal. A free agent would write the expectation too, so the factory is not worse. A3's own lines stay true.
B6. One road: fit -- R21 removes the tests-only road for the leaves and the line. The residual neighbour is finding 5.
B7. VARIETY: fit -- the leaves follow the record state. No unknown value is read.
B8. Architecture: fit_with_fixes -- AR-10 is named. The producer of the line is `context.py`, and its readers are the `reds`/`report` contexts (PR2, PR3). The reader of the leaves that could refuse a row is unnamed (finding 4).
B9. Tests: fit_with_fixes -- finding 4.
B10. Readers: fit_with_fixes -- the premise reproduces, but the blind-spot lines are missing (finding 7).
B11. DUPLICATION AND CONSISTENCY: fit_with_fixes -- finding 5. CODE QUALITY: none found: plan gate, no code.
B12. class completeness: walked every stage that leaves requirements (`+ requirements` over the spec parts gives 1 hit, the A3 amends line: product, tests, reds, report). Walked the debtor chain G3.1, G3.2, G4.2, G6.2 at a `reds`/`report` entry, and the A3 places naming the line or the receiving stage (amends, G6.4, edges, keys, test).
B13. probe: none -- plan gate.
B14. Item B closing: fit_with_fixes -- 0 blocking findings.

## Findings

1. **fix, not blocking, make at apply** -- the PQ22 New (part 2c) holds ", R22". R22 is a ruling of the seams file, and the seams file says "The applied spec text carries no pointer to this file". Part 2 section 0 also says "No New holds a draft pointer". In part3b, R-n ids already name C4-10's secret rows ("R1-R10, R21 are C4-10's"). Scenario: a C4-7 builder reads "R22" and looks for a secret row in C4-10, which does not exist. Fix: cut ", R22", which leaves "(A9's variant rule: the tool's checked `--variant`; ...)". failure_class: spec.
2. **fix, not blocking, make at apply** -- section 5: "R20's order: `context.py` prints the group's check list in its row order; a `revise` that moves a check changes that order for the next launch only." This is a decision about what `context.py` does. It sits only in a draft, and draft text never reaches a builder. PQ30's New names "(C3-2 `context.py`; no order field)" as the carrier. No C3-2 text states the order: t-9712 grepped `record order` and found 0 in frame, part3 and part3b. C3-2 K3 says "context sections byte-equal the record rows", which covers bytes, not order. Scenario: the C3-2 builder sorts the checks by id. A performer who listed the account-creating check before the account-deleting check, under one `check_group`, then sees them run in the reverse order. The answer to the dispatch: yes, a card must carry it. Fix: either put it in PQ30's New ("... reaches the stage-4 group's context (C3-2 `context.py`, in record order; no order field)"), or cut the sentence and leave the order to G3.C, as t-9712 note 6 allowed.
3. **fix, not blocking** -- the r3 block and section 5 number t-9712's notes 1-5, but t-9712 numbers them 3-7. "t-9712 note 1" resolves to finding 1 (PQ22), and "notes 3, 4" resolve to the late and PQ19 notes. Fix: in section 5 write "note 3" and "notes 5, 6". In the r3 block write note 2 -> 4 and note 5 -> 7, and the notes 1, 3, 4 -> 3, 5, 6.
4. **fix, not blocking** -- PR3 adds "a REQ `reds` writes then -> its expectation and check leaves accepted at `reds`, G3.1 closed without a pass" to the `test_rows.py` context row. This has three problems:
   - "G3.1 closed" is the G3.1 xref predicate. Its door is `exit_check.py` (C3-3), and it is generic: any `expectations` row closes it, so the clause adds no new behaviour and pulls an exit-check world into `test_rows.py`.
   - "accepted" names no tool that could refuse. W1 is a build-time check on the stage table. Whether `record.py` refuses a row outside a stage's leaves is `estimate, not verified` (part 2 trail). So a mutant that drops `reds`' conditional leaves survives this row.
   - `report` is missing. The leaves are one data row per stage, so `report`'s row is unguarded.

   Fix: keep the context-line clause, drop "G3.1 closed without a pass", and test the leaves at their reader. Either use W1 over the shipped table (`reds` and `report` list `expectations`, `checks` as optional leaves while `plan` has no `exits` row), or name the refusing tool and its refusal once `plan` has an `exits` row.
5. **fix, not blocking** -- R21 widens three A3 places (amends, G6.4, test) but leaves two neighbours in the same card:
   - PQ7's edge "a REQ the receiving stage writes, supplied or not, is late".
   - PQ8's key "the `tests` context holding the plan-unentered line".

   After R21, on a `tests` entry, a REQ that `reds` writes is late (PQ47) and owed by `reds` (PQ2), and the `reds`/`report` contexts hold the line. No wrong outcome was traced, because the question rule and the debtor are generic, so this does not block. Fix: add PR4 after PQ8 («the `tests` context holding the plan-unentered line» -> «the `tests`, `reds` and `report` contexts holding the plan-unentered line») and PR5 after PQ7 («a REQ the receiving stage writes» -> «a REQ the receiving or a later stage writes»). Each Old is found once in part4 after apply (`grep -cF` 1, 1). C4-1's "receiving" wording (PQ10, PQ11) and C3-3 K13 (PQ3) describe the entry stage only. They are cases, not exclusions, so no fix is needed.
6. **fix, not blocking (draft prose only)** -- two edges:
   - Edge 1, "`plan` gains its `exits` row between `tests` and `reds` (a resumed story)", has no premise. C4-1 at HEAD says "Skipped stages stay unentered: no `exits` row", and resume re-checks the same story. Fix: state the edge as unreachable by C4-1, or name the road.
   - Edge 3, "Comparison or night mode -> ... asked by A3's comparison rule", misstates A3 edges, which say "night: waits for the night-mode card". Fix: split night off with A3's own words.
7. **fix, not blocking** -- the readers line has no blind-spot lines (base, pinned value, prose, transitive). I reproduced the premise. Outside forge/specs and logs, the file name appears only in `forge/board/plan.json` (6) and `forge/refs.json` (1); the control `...-part3b.md` gives plan.json 9. `plan-unentered|plan did not run` appears in forge/specs only, which are records. origin/main `d19be45` is a merge with no spec change since merge-base `f6ad8bd`. The draft should carry these lines itself.

## Notes

- 4 (section 5, "late"): "neither text reads the other's" is contradicted by A3 Delivers at HEAD, "exit rules -> critic on the late row (2c)". After approval, a late REQ is also a 2c late row. The two senses part only on a direct entry, where `plan`'s critic saw nothing. Reword.

## Seam and class notes

- R21 applies after part 2: PR2 after PQ50 and PR3 after PQ9, and PR4/PR5 (if taken) after PQ8/PQ7. Part 1 is with the Architect (L-156). PQ22 waits for PG3a in meaning, and PG3a's VARIANT RULE is what PQ22 now cites.
- C3-3 debtor: no new debt on an unentered stage (B4 trace).

## Spot-checks

- The A3 amends line at HEAD is the only `+ requirements` site. That one hit is its own positive control.
- PG3a's New holds "VARIANT RULE" and `--variant <name>`, so "A9's variant rule" resolves.
- part3b C4-1 K7: "supplied Z-14 (explicit effect) and Z-15 (none)", which matches PQ11's "(Z-14 included)".
- C3-2 stage table: `reds` leaves `runs` and `report` leaves `results` (part3), which the B4 trace relies on.

## Trail

Read: verdict t-9712 whole; the fix diff; seams R7-R22; R21 draft whole; part 2 r3 section 1, PQ1-PQ11, PQ30, PQ47, PQ50, section 5, Q15; part4 A3 after the part 2 and R21 apply; part3 C3-2 stage table, C3-3 DEBTOR, K3, W1; part3b C4-1 direct entry and K7; frame section 3 G3-G6 rows; part 1 PG3a; factory/RULES.md Universality.
Commands (scratchpad/t-9716-1): `chk.py` gave passages p1 18, p1b 27, p2 32, p2c 17, r21 3; CHANGED PQ10, PQ11, PQ19, PQ22, each old-same; ids lost/added none; PQ olds checked 49, not-once []; PR1 HEAD 1, after-PQ 1; PR2 HEAD 0, in PQ50 New 1, after-PQ 1; PR3 HEAD 0, in PQ9 New 1, after-PQ 1; no OVERLAP; same line PR1/PQ5, PR1/PQ5b. `rptr.py`: one R-n in a New, PQ22. `wc -c` at bc941c1 and 458bcfe. `git grep` for readers, pinned values, `+ requirements`, "writes itself" (0) with the control "supplied or not" (7). `grep -cF` of the PR4/PR5 Olds in the applied part4 gave 1 and 1. origin/main ancestry checked with merge-base. DoD: `python -B forge/tools/refs.py check` (output in the hand-back).
