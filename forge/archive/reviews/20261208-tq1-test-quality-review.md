# TQ-1 plan review: forge/specs/20261208-tq1-test-quality-draft.md r0 -- critic t-9826JGZ (08.12.2026)

Reviewed commit 57c87d47651b (designer t-9822JGZ). Parts, draft and owner-words unchanged at HEAD 86c98ed1 (`git diff --stat 57c87d4 HEAD` on them: empty). W-412JGZ, W-413JGZ read verbatim. Rulings F-TQ1..F-TQ6 (a) taken as given; none found against the frame, a principle or factory/RULES.md.

## Verdict lines
- closing verdict: unfit -- 2 blockers (1, 2), 12 fixes (3-14; 3-9 block the apply), 5 notes (15-19).
- olds: fit -- 19 of 19 found exactly once in `forge/specs/2026112*-spec*.md` (python count).
- her words W-413JGZ: fit_with_fixes -- option (a) kept: G4.C reads cases, no gate row, no launch; the performer's return exists (TQ10); no passage contradicts her; road gaps 1-3.
- her words W-412JGZ: fit_with_fixes -- structures, merge/parametrise, assert kind judged at G4 by A34 L5's line; "used correctly" narrowed to "used" (8).
- return road (provision 4): blocker -- a sound case kept by `plan` has no road back to `tests` (1); the rework loop has no data bound (2).
- case subject: fit_with_fixes -- section 1 right; carriers (2), (3) routed or seen wrongly (5, 6).
- one home per rule: fit_with_fixes -- A33 L22 restates A33 L18 and A32 L16 (9); A34 L8 moved cleanly (TQ18).
- one road: fit_with_fixes -- one road per case defect but the expected-result overlap with A33 L14 (14).
- no new gate row, no new launch: fit -- section 3 still 40 rows; C4-2 "one call per gate, per group at G4" untouched.
- factory node: fit_with_fixes -- A32, A33 answered; C4-2 not (12).
- variety: fit -- axes 3, 6, 11 widen by a role read; unknown framework or case form -> the performer's search and judgment, never a block or silent default.
- readers: fit_with_fixes -- `factory/data/gate-rules.yaml` unanswered (11).
- tests: fit_with_fixes -- 3, 4, 13.
- duplication and consistency: fit_with_fixes -- 9, 10, 15. code quality: none found -- plan gate, no code.
- probe: none -- plan gate, no new behaviour in a tree.
- class completeness: siblings walked -- A32 L6 (14), A34 L5 self-check as criteria (7), G3.C coverage criteria (7), C4-2 shortfall edge (1, 3); neighbours: C3-5 `cases` (4), G4.C `over` (10).
- failure_class: capability (1), recon (2).

## Findings

1. **blocker** -- TQ4, TQ10, section 3 "Direction of error". Sound case: the performer closes CHK-5.1 by `other` `case returned: F-9`; the critic accepts and writes its finding; `plan`, relaunched, keeps CHK-5 with a `findings` row (A32 L6); G3.C re-reads; `plan` exits. No row supersedes CHK-5, so no G4.2 shortfall reaches `tests`; CHK-5.1 stays closed by an accepted `other`, and a case `plan` confirmed is never automated. The draft's adversarial line stops at "the critic marks its finding (A13)"; nothing reverses the accepted reason (frame 2a: "latest live decides; `returned` -> shortfall"). Fix: name that move (e.g. the G4 re-check writes `returned`, G4.2 reopens), its key and test row; decision the Lead's.

2. **blocker** -- section 5 edge "a case returned again after its rework -> the G4 finding counts in A13's rounds of that group". No carrier says A13 rounds survive a shortfall relaunch: they count per gate call (C4-2 `--round <n>`, K4), and each G4.2 shortfall is a new exit and `in_critic`. The cycle return -> `plan` revise -> G4.2 shortfall -> return has no counter; `refusal_relaunch_max` covers refusals only (C4-1), Grep finds no shortfall threshold. Against the frame's thresholds line (ruling К). Fix: a data row or a per-check counter across relaunches with its door, or a carrier for the claim.

3. **fix, blocks** -- TQ4, TQ5, TQ6. An `open` G4 finding about a `plan` check meets two moves: frame `in_critic` "findings -> `fix_round`" and the C4-2 shortfall edge. Unsaid whether the group's fix round fires; if it does, `tests` is relaunched with nothing to fix (L6 keeps the check), the re-check marks it `outside_control`/`not_taken` -> `to_report`, and the report shows stuck a case `plan` then reworks. The draft names `run_stage.py` the shortfall writer (section 3) yet places {shortfall, no stop after approval} in `test_critic.py`; its "no stop" half duplicates A3's `f/tests/test_run_stage.py` row "plan shortfall without stop". Fix: state the move and the mark; trigger row in `test_run_stage.py`. With it: K10 "no other group's checks" conflicts with TQ3 "as the performer had them" (C3-2 hands "live rows of `reads` whole"), and the join is unnamed (checks carry no group; `check_group` is on expectations), so {another group's absent} cannot be built; name the join or drop the clause.

4. **fix, blocks** -- TQ19 test `f/tests/test_docs_build.py` {start state, preconditions and steps present when recorded; a step absent -> `not recorded`}. No steps or start-state field exists (draft section 1); they live only in supplier words or manual-pass text, so code printing them or deciding "a step absent" reads wording (AR-29, FR-12) or needs a field section 8 rules out. "named in the report": cases are written after G6.P (C3-7: "the approved report claims no state before that launch"), and the report is revised then only for X5 debts (C4-1 `at_stop`): no road. Fix: test keeps the precondition join only; drop or route "named in the report".

5. **fix, blocks** -- TQ4 routes by the check row's `stage`. Carrier (2) on a normal route: the row is `plan`'s, the project-form steps the `tests` performer's; a step defect goes to `plan`, not their author (F-TQ1 (a): "the case's author reworks"). Same for carrier (3). Fix: route by the author of the defective part; `tests`-written or performed steps -> its own fix round.

6. **fix, blocks** -- TQ3, K10 vs L23 carrier (3). C4-2 hands a document at G3/G6 only; `tests` has no `manual_pass_report` leave (L-182JGZ, open); TQ3's list omits the manual-pass steps L23 asks G4.C to judge. Fix: name their carrier, or an edge "before L-182JGZ -> the critic reads the file where the performer recorded it (AR-8)"; likewise where carrier (2)'s project-form cases are read.

7. **fix, blocks** -- TQ1, TQ8, TQ12: L23 "judged at G3.C and G4.C". TQ2 puts it in the G4.C row (How checked of `tests` pages), but the G3.C row is unchanged, and A34 L5's line (TQ17) covers self-check lines of `check-selection` and `test-code` only; L23 is on `automate`, unmarked. The G3 critic gets no How checked line (provision 2). Fix: add the case clause to G3.C, or mark L23 a self-check and widen L5's line to `automate`.

8. **fix, blocks** -- TQ12 L22 vs W-412JGZ ("правильно ли были использованы существующие методы и структуры фреймворка"). L22 asks found-and-used-or-extended, not used correctly: a fixture of the wrong scope, a page object bypassed through its internals, a fixed sleep beside the framework's wait. Fix: "used as the framework intends (its API, lifecycle and scope)".

9. **fix, blocks** -- TQ15 A33 L22: "never a proxy the test set itself (L18)" rewords A33 L18 ("an assert on the mock or on the constant it was given"); "each failure message ... for its future reader (A32 L16)" rewords L16 ("read the red line as its future reader"). With A34 L5's line the G4 critic reads each rule twice. Fix: point, do not reword.

10. **fix** -- TQ2: the criterion judges Thens against "the requirements they link" and TQ3 hands `requirements`, `expectations`, but the new `over` lacks `requirements` (G3.C has it). Add it or say why not.

11. **fix** -- section 6: TQ2 changes the G4.C row of `factory/data/gate-rules.yaml` (writer C3-3). Readers (frame 2c: `exit_check.py`, How checked via `pages_check.py`, `critic.py`, `dashboard.py`) unanswered; the editing stream unnamed (Apply names A32/A33/A34 owns only).

12. **fix** -- C4-2's Delivers, keys and test widen to cases; its `project differs:` and `free agent:` are untouched though a project's case store (a case manager, files) is a form held another way. Answer there, or point to A32 L23's line (TQ13).

13. **fix** -- TQ17's widened row {the G4 line printed} pins role text; A34's equality row (C2-1 K4) already reds a missing line: drop it. The TQ9/TQ10 `test_record.py` row {`case defect:` words accepted} is an equivalent row (`record.py` reads no words, section 8): drop or name C3-1's row.

14. **fix** -- TQ10 vs A33 L14: a Then with no expected value is both L23's "expected result missing" (`other` `case returned:`) and L14's "missing oracle -> `no reliable expectation source`" (A32 L6 row). One condition, two roads, different routing. Say which holds.

15. **note** -- TQ1, TQ2 reword L23's clauses and L22's topics in the frame and the G4.C row; labels with pointers pass, but "a case L23's line fails -> G3.C or G4.C finding" cannot drift.

16. **note** -- W-413JGZ "пока сам автоматизирует то что понятно": rework starts after the group's exit, on the critic's acceptance (F-TQ1, F-TQ3 (a)); safe-side reading; one sentence in TQ10 would say so.

17. **note** -- TQ12 L22 "beside the code": a comment form a project may forbid; TQ13 should name the road (project norm, else `deviation:`).

18. **note** -- head "32390 B by wc -c"; `wc -c` now 32887 (rulings line added after). Base 57c87d47 is origin/main: no (d19be45e its ancestor; 13 parts differ); applies on the branch.

19. **note** -- section 6's pattern omits `-part3.md` (TQ19); `dispatch.py context --all --owns` part3 -> `forge/board/plan.json` (1), covered by "unchanged".

## Seam and class notes
- TQ4 carries A34's amended edge whole; apply it before any edit of part3b that lands A34's words, or its Old vanishes.
- No new sibling outside the node: D1 at `tests` and the manual-pass leave are L-181JGZ, L-182JGZ (open); 6 depends on L-182JGZ.

## Spot-checks
- Old counts 19 x 1; control: the same script over `forge/specs/*draft*.md` finds the hits the draft names (rewalk TQ5, prestart part1b TQ6, p4 TQ13/14/16, p1a TQ19), none in sd1, ins1, collector.
- Draft items 3 (no `checks` in `tests` leaves), 4 (A32 L21 selectors), 5 (`held` in frame 2a): hold.
- Section 3 rows 40 = F9 "section 3: 40 with X7".
- `factory/` at HEAD: `RULES.md`, `data/secret-patterns.yaml` (git ls-files).

## Trail
- Read: the draft; owner-words W-412JGZ, W-413JGZ; `factory/RULES.md` whole; `forge/BOOT.md` provisions; frame 1, 2a states, 2b, 2c, 3; part3 C3-2, C3-5, C3-7, C3-6 (order of work), C3-1 keys/test; part3b C4-2 whole, C4-1 and C4-3 by Grep; part4 A3; part4-2 A13; part10 A32-A34 whole, section 4 homing; worklist L-180JGZ..L-182JGZ; `dispatch.py` READER_ROOTS. Not read: factory-design.md.
- Commands: python Old count over parts -> all 1; over drafts -> above; `git diff --stat 57c87d4 HEAD -- <parts, draft, owner-words>` -> empty; `git merge-base --is-ancestor d19be45e 57c87d4` -> yes; `dispatch.py context --all --owns` per part -> frame, part10: plan.json, refs.json; part3, part3b: plan.json; row count -> 40; Grep `relaunch_max|shortfall_relaunch` over parts -> refusal and explore counters only; Grep `^| L[0-9]* | W-` -> 0 (control `| PA-` -> 93): W- in an L-table rows cell is new; Grep `spec-part10` over forge/tools, forge/tests -> 0 (control `spec` -> dispatch.py, words.py, rule_cuts.py): no tool parses it.
