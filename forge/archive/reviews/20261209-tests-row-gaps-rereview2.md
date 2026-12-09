# Re-review 2: tests-row gaps draft r2 (L-181JGZ, L-182JGZ) -- critic t-9847JGZ, plan gate

Reviewed: the fix diff dca5e434..38b0e373 of forge/specs/20261209-tests-row-gaps-draft.md (r2), judged against re-review t-9845JGZ (N1-N6) and the Architect's answer L-188JGZ (worklist `state: done`, queue section L-188JGZ). The cut r1 table and f16/f22/f23 moved to s9 are not findings.

## Verdict lines

- draft r2 (whole): blocker (unfit) -- 1 blocking finding (N7); failure_class: capability
- N1 (D1 by occurrence): fixed -- TR21 narrows by data (`when` stage, C3-2 `critic` not `none`), no round row -> debt; TR26 edits `doc_seen`; residual N11 (non-blocking)
- N2 (join with no home): fixed for a labelled group -- TR27 homes `group_checks` in C3-1 with K16, TR28 makes `context.py --group` its caller, TR29 covers J3; the one group is still left out (N7, N8)
- N3 (no presence door): fixed -- `--doc-presence` in TR26, called by TR23; residual N9 (non-blocking)
- N4 (`no_move` absolute): fixed -- TR19, TR23, TR12, s1, s4, s6 read "as a state the data lacks", K2 kept
- N5 (TR15 / PR-P31 order): fixed -- Head and s9; simulated below
- N6 (s9 holder line): fixed -- counts reproduce
- K12 rows: fit -- the critic-less document row (`understanding`: `sources` has `critic: none`) and the owed-report-after-rounds row (debt, never presence; the C4-1 `open` After_critic road) both stand in TR8 and TR9
- TR29 apply: fit -- unambiguous: base J3's New, where its Old stands once; the second TC-1b hit is prose outside J3
- each Old once in its base: fit -- TR21, TR23, TR26-TR28 once in the parts, TR29 once in J3's New; SF7/TR26, PR-P25/TR28 adjacent and safe in either order
- one road (Q12): blocker via N7 -- the unlabelled group reaches the join by no stated road
- VARIETY (Q10): fit_with_fixes -- an unknown label -> empty, no expectation -> `None`; the `when` field of a `--doc-presence` output is unnamed (N9)
- factory node: fit -- answers per card unchanged by r2
- tests (Q5): fit_with_fixes -- K16, C3-2 K12 and the K12 rows exist; the card test lines miss them (N10)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- `doc_seen` again restates D1 in other words (N11)
- CODE QUALITY: none found -- plan gate, no code
- class completeness: walked the callers of `group_checks` (TR22, TR27) at each argument value (label, `None`, a foreign label like `explore`), the D1 text holders (frame 3, `doc_seen`), the stage rows' `critic` column, C4-1 `open`/K2, A13, the C3-3 CLI head, the card test lines
- probe: none -- plan gate, no new behaviour in code

## Findings

N7. **TR28 gives the one group no check list** (blocking; TR28, TR27; AR one form per meaning, P31). TR28 gives a check list only "with `--group`". The unlabelled group has no label (TR11: `<id>.md`; TR27: `group` `None`), so it launches without `--group`. Its context then holds the `reads` whole (C3-2 `context.py`) and no list. Input: REQ-1 `check_group: B` (CHK-5), REQ-2 unlabelled (CHK-7), groups B and the one group in parallel. Output: the one group's case author (TC-1a TA8: "one full case per check of the group") and automator see CHK-5 with nothing saying it is B's. Both groups write and run cases for CHK-5 on the resource `check_group` exists to keep in one group (frame 2a). That is a second `cases` writer for CHK-5, and the only way out is the agent deriving the join itself, which TR27 forbids. The same passage also prints an empty list to the explorer's `--group explore` launch (part4-3) at `product`. Fix (TR28): "at a grouped stage (`tests`): with `--group <g>` `group_checks(story, g)`, with none `group_checks(story, None)`; other stages print no list"; add a K12 row {no `--group` lists CHK-7, not CHK-5}.

N8. **The group set has no carrier** (non-blocking; TR27; frame 2a `check_group`). `run_stage.py` is named a caller, and "none derives a group itself". But `group_checks(story, group)` cannot list the groups, so `next` derives them from the labels. A check whose requirement has no live expectation goes to `None`'s list (TR27). In a story where every expectation is labelled, no `None` group is ever launched. If that check is manual, no group owes it. The G3.1 shortfall (C3-3 K4) narrows the window. Fix (TR27): "the stage's groups: each live label, plus `None` when its list is not empty".

N9. **`--doc-presence` is half declared** (non-blocking; TR26, TR23; AR-18). C3-3's CLI head keeps `--when exit|after_critic`, and the flag stands only inside the predicate list. If a builder follows the head (`--when` required), the TR23 call exits 2 ("cannot read"), not with a debt. The output's `when` field has no value for this mode, and the C4-1 refusal trail journals the phase. Fix: TR26 amends the head to `--when exit|after_critic | --doc-presence` and names `when: doc_presence`. TR8 gains a key {`--doc-presence` runs no G4.5; due and unwritten -> D1 presence debt}.

N10. **Card test lines miss the new keys** (non-blocking; TR7, TR9, TR27, TR28). TR7 adds K10 and K11 to C3-2's test line but not K12. TR9 has no `--doc-presence` row. No passage adds `group_checks` to C3-1's test line. s6 names the rows, but s6 is not applied. Fix: extend TR7 and TR9, and add a C3-1 test-line passage or put the row in TR27's tail.

N11. **`doc_seen` is "one text" in other words** (non-blocking; TR26 vs TR21 and frame 3 D1). Its presence half drops "or form" and "at `path`" from D1, and it drops TR21's per-group scope clause. A builder who reads `doc_seen` skips a due form. This is N1's sibling class again. Fix: «`doc_seen` (frame 3 D1, its text there; D1, G6.1; S4, S5; `--doc-presence` ...)», with no restatement.

## Seam and class notes

- K12's road: C4-1 `open` "any other -> `refused` -> relaunch -> back to after_critic, the critic re-checking the changed rows as a fix round". A13 lets no round past the row without her word. Either reading leaves D1 a debt (K2 -> `no_move`, then the conductor), never met. The error direction is safe, and the Architect ruled this road.
- TR29 vs TR15, PR-P31: different spans of C4-2 Delivers. TR27 vs PR-P4 (`permitted`, an earlier span): disjoint.
- Direct `tests` entry with an unread `test_plan`: a debt, as D1 gave before TR21. Not new.

## Spot-checks

- Stage rows (part3 C3-2): `sources`, `product`, `reds` `critic: none`; `plan`, `tests`, `report` `craft`. So TR8's `understanding` row holds.
- C4-1 K2 "the third identical refusal goes to `no_move`" (part3b). C3-1 K16 and C3-2 K12 are unclaimed: a grep over forge/specs found only this draft. Control: the same grep found TC-1a's `C3-1 K15`.
- N6 counts: TR19 in TQ-1 2, TR20 in no draft, TR21 in p1a 1, TR27 in rewalk-fixes 1 (`n6.py`). Control: TR21 hit by the same call.
- N5 (`n5.py`): TR15 then PR-P31 -> 1, 1; PR-P31 first -> TR15's Old 0.
- Olds (`olds.py`): TR26, TR27, TR28 1 in part3; TR29 0 in the parts, 2 in TC-1b, 1 in J3's New. Control: TR1 1 in part3.

## Trail

- Read: the fix diff whole (215 lines), the re-review, worklist L-188JGZ (state line), queue section L-188JGZ, frame 2a `check_group`/states/D1 row, part3 C3-1 Delivers and keys, C3-2 stage rows and `context.py`, C3-3 Delivers and keys, F42, part3b C4-1 `open`/`fix_round`/keys, A13 (part4-2), TC-1b J3/J4/prose, TC-1a TA5/TA8, SF7, PR-P25, PR-P31, part4-3 explore launch.
- Scripts in /tmp/claude-0/s/162320899550/scratchpad/t-9847JGZ-1: `olds.py`, `n5.py`, `n6.py` (outputs above).
- Draft size 39643 B (`wc -c`). DoD: `python -B forge/tools/refs.py check` after writing.
