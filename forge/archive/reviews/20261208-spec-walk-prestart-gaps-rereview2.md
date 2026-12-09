# Re-review 2: pre-start gaps part 1 r3 and part 1b (critic t-9723, re-review tier, 08.12.2026)

Reviewed at fc32d94, the Lead's r3 under D-42 (`forge/specs/reviews/20261208-architect-queue.md`, L-156). It answers verdict t-9708 (`forge/specs/reviews/20261208-spec-walk-prestart-gaps-rereview.md`). Passages are named by key.

## Verdict lines

1. fix 1 (variant carrier, R22): fit -- PG14 takes `variant` out of the tool-filled list and adds "from its checked `--variant` option". K12 (PG16) says "`variant` from `--variant`, refused when undeclared". PG13, PG15 and PG40 give the option. No passage still fills `variant` from the run context (Grep `context` near `variant` over both drafts).
2. fix 2 (sha256): fit -- PG23 reads `output.txt` and `--report` files "as C4-4 keeps them". `sha256` appears once over both drafts, in the Revision line.
3. fix 3 (revise build, D-42 correcting R22): fit -- PG23 matches D-42 bullet 3 clause by clause: the run of the superseded pending row; its variant and build by A9's rule; only evidence of that variant and build is a basis; another build is named and is no basis. Seams R22 records the correction.
4. fix 4 (green unequal to its attempt's build): fit_with_fixes -- finding 1.
5. fix 5 (`record --build`, D-42): fit_with_fixes -- findings 2 and 3.
6. fix 6 (A9 siblings): fit -- PG51 and PG52 use the verdict's wording.
7. fix 7 (duplicate rows): fit_with_fixes -- findings 4 and 5.
8. fix 8 (the critic's writes): fit -- PG53. Its sentence sits before PG23's Old in C4-2 Delivers (offsets 16550 < 17139), so "(below)" is true.
9. note 9 (reader): fit -- `context.py` stays; D-42 confirms it.
10. screens class (D-42): fit_with_fixes -- finding 6. PG47-PG50 bring A20 and C3-5 to the phrase PG20, PG23 and PG42 use. The claim that frame 2d is not applicable holds: Grep `screenshot` (-i) over the spec parts gives no hit in the frame. Control: the same Grep finds part4-2 A20 and part3 C3-5.
11. olds: fit -- PG47-PG53 are found once each in their target and once over all spec parts (`grep -cF`-equivalent count). Each has 0 hits in part 2 (32 Olds), 2c (17) and R21 (5), and no span overlaps theirs. All 53 PG Olds are found once. Simulation: PG News first leaves every part 2, 2c and R21 Old applicable; each of those drafts first leaves every PG Old found once.
12. size: fit -- part 1 is 39,110 B (`wc -c`), 890 B under the cap.
13. diff beyond the fixes and D-42: fit -- every hunk of fc32d94 in the three files maps to a Revision r3 line or to the R22 correction.
14. one road: fit -- `stated_build` is one field read by one rule for supplied rows and `record`. The evidence phrase is one across the C4-2, C4-4, A20 and C3-5 sites.
15. factory node: fit_with_fixes -- finding 3 (PG7 project differs).
16. variety: fit -- `record` without `--build` is named ("as today"); an undeclared variant is refused with the list. Finding 2 is an unknown going uncounted (the safe direction), not a block.
17. architecture: fit_with_fixes -- AR-7, AR-27 and AR-28 are named. The `stated_build` twin on `runs` rows is not declared (finding 3).
18. duplication and consistency: fit_with_fixes -- finding 5.
19. code quality: none found -- a plan gate, no code.
20. tests (PG6, PG17, PG35): fit_with_fixes -- findings 4 and 5.
21. class completeness: walked
    - the variant carrier on run, record, capture, attach and probe;
    - the build of each row kind (run, probe, evidence, supplied, record, critic revise);
    - the G6.2 reason clauses;
    - the `stated_build` producer, field list and project differs;
    - the screens sites (A20 heading, carried and project differs; C3-5; frame 2d; the board title).
    Leftovers: findings 1-6, each local to a passage.
22. probe: none -- plan gate, no code.
23. closing: fit_with_fixes -- 0 blocking findings, 6 fixes before apply. Each is one clause in a named passage; no round is needed.

## Findings

1. **fix before apply (non-blocking) -- the PG3 reason clauses overlap after fix 4 (part 1 PG3).**
   - "unequal to its attempt's or to its variant's current -> 'green on another build'" is the exact complement of the counting condition, so it catches every uncounted green.
   - Input: variant `clean`, R-1 green on 42, a later green `unmeasured: timeout`. Clause 1 gives "green on another build: unmeasured: timeout, current 42". K5 (PG5) and PG4 expect "build not identified".
   - The same holds for a supplied green unequal to either: clause 1 and the "supplied build" clause both fire.
   - A `record --build 41` green is not "a supplied green", so only the catch-all fits. D-42 says it is read "as a supplied row's ... the facts say stated".
   - The wording is t-9708's own fix 4, followed literally; r2's "equal to its attempt's but not the current" did not catch unmeasured greens.
   - Fix: "a measured green unequal to its attempt's or its variant's current -> ...", and "a supplied green, or a `record` green with `--build`, unequal to either -> 'supplied build <s>, current <c>'" (the string is the Lead's choice).
2. **fix before apply (non-blocking) -- fix 5 misses D-42's named case (part 1 PG3, with PG40).**
   - PG3: "an attempt's build on a variant is its latest measured row there (a supplied row: its receiving attempt's)". Nothing is said when the attempt has no measured row.
   - Input: a CI project. `stand.py probe --variant clean` measures 42 (its `runs` row is in the `product` launch's attempt, or none). The `tests` attempt holds only `record --build 42` rows, which are stated, never measured.
   - The attempt's build is therefore undefined, the green fails "equals both", and the result is not counted. That is D-42's "loses every recorded green once one row of the variant is measured".
   - Sibling: a supplied row whose receiving attempt measured nothing.
   - Fix (proposed; the choice is the Lead's or the Architect's): "an attempt with no measured row on the variant: its build is the variant's current".
3. **fix before apply (non-blocking) -- the twins of fix 5 are not walked (part 1 PG2, PG7, section 1).**
   - PG2 (A9 amends, C3-1 fields) declares `stated_build` only as "a supplied row's".
   - The section 1 Continuity line names its producer as "the receiving performer through `record.py`" only.
   - PG7 (project differs) names "a supplied build" only.
   - r3 writes `stated_build` on a `runs` row from `run_tests.py record` (PG40), so the field has a producer but no declaration.
   - Fix: PG2 adds "`runs` field `stated_build` (`run_tests.py record --build`, C4-4)". The section 1 line adds that producer. PG7 reads "a supplied or recorded build -> as its source states it". Together these come to about 150 B, within the 890 B left.
4. **fix before apply (non-blocking) -- fix 7 lost two counting rows (part 1 PG35).**
   - r2's PG6 held "supplied {equal, other, none, confirmed}". r3 cut the row from PG6, but PG35 has only "supplied equal and other".
   - The C3-3 test line at HEAD has no `confirmed` row: Grep `confirmed` over part3 gives 5 hits, none of them in C3-3 test.
   - The behaviour is K6 (PG5): "stating nothing -> open"; "her confirmation -> counted, `person_confirmed`".
   - Fix: PG35 "supplied equal, other, none and confirmed".
5. **fix before apply (non-blocking) -- a duplicate row (part 1 PG6 against part 1b PG17).**
   - "`record --build` -> `stated_build`" is in PG6 (A9 test, `f/tests/test_run_tests.py`) and in PG17 (C4-4 test, `factory/tests/test_run_tests.py`, the same file name).
   - The door is `run_tests.py record` (C4-4). PG17 also holds the "none" case.
   - Fix: cut the row from PG6.
   - Sibling in the same artifact (from r2): "variant rule {...}" is in both PG6 and PG17. PG17 covers run, record, capture and attach; PG6 keeps "probe per variant". Cut it from PG6 in the same edit.
6. **fix before apply (non-blocking) -- the readers line is false after PG47 (part 1 Readers; part 1b PG47).**
   - Part 1 says "`forge/board/plan.json` -- unchanged (no title or id changes)", but PG47 renames A20's heading.
   - `forge/board/plan.json` card A20 keeps the title "Прилагать скриншоты к отчёту ручного прохода", the screens form in the board's words.
   - Fix: the readers line answers it: either the board title changes at apply, or "unchanged: <why>". Grep of the heading text gives 2 hits (part4-2 and PG47); control: A21's heading, 1 hit.

## Seam and class notes

- Notes, not findings:
  - PG8's "never counts ... a build stated but not measured" (text r3 did not touch) reads against counted stated builds: K6, and now `record --build`. Listed for the apply.
  - D-42's "no basis" rule is the critic's reading, with no code door, so no key or test row is owed.
  - A run that is `unmeasured` beside a measured capture gives no basis; that is the safe direction, and G6.2 does not count it either.
- Dispatch base: `7eb2ed5` is older than r2. The r3 fix diff is fc32d94 alone (equal to `6d9595e..fc32d94` on the three files). The rest of `7eb2ed5..HEAD` there is r2 (judged by t-9708) and seams R17-R21 (part 2's rulings).
- Surfaces walked: the build of each row kind (findings 2, 3); the G6.2 reason strings (finding 1); test rows across A9 and C4-4 (findings 4, 5); readers of a renamed heading (finding 6).

## Spot-checks

- The A9 test (`f/tests/test_run_tests.py`) and the C4-4 test (`factory/tests/test_run_tests.py`) target the same file name (part4-2 A9 test line; part3b C4-4 test line).
- `stand.py probe` writes a `runs` row with `obtained_by: stand.py` (part4-2 A9 Delivers). PG3b gives probe no attempt option, and PG2 gives `attempt` from the launch env.
- The C4-2 order: "the critic writes" sits at 16550 and "for a `record` run it opens" at 17139 in part3b.

## Trail

Read:
- verdict t-9708 whole; D-42 (architect queue L-156);
- `git diff 7eb2ed5 HEAD` on the three files, and `git diff fc32d94^ fc32d94` on them;
- part 1 PG2-PG8, PG35, section 1 Continuity and the Readers lines;
- part 1b whole at HEAD;
- part4-2 A9 (Delivers, gate row, edges, test) and A20;
- part3 C3-3 test line and C3-5 rows 121-123; part3b C4-2 Delivers and the C4-4 `run` and test lines;
- `forge/board/plan.json` A20.

Commands (scratchpad `/tmp/claude-0/s/162320899550/scratchpad/t-9723-1/`):
- `olds2.py`: PG47-PG53 -> "count in target 1, over all spec parts 1, in other drafts 0, overlap []" each; part 1 19 passages, bad 0; part 1b 34, bad 0.
- `pgover.py`: no span overlap among the PG passages; "sim done" with no broken line.
- `wc -c`: 39110 and 20186.
- The Greps named above; `python -B forge/tools/refs.py check` (hand-back).
