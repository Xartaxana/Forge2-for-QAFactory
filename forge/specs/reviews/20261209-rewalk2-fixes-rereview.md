# Re-walk 2 fixes draft r1 (t-9867JGZ, at 0b05b36), re-review of the fix diff -- critic t-9869JGZ

verdict: blocker -- 1 blocking finding (N1, failure_class: capability). F2-F7 and the Lead's note are fixed. F1 is fixed in C4-1 (RW2-12 return road, RW2-13, RW2-17, RW2-20, J2), but the A29 carrier RW2-6, and with it RW2-12's relaunch clause and K17, count every `cases` launch. D-51HOU (4) and C4-1 `fix_round` keep the fix round outside `case_returns_max`, and RW2-13 counts only cause `cases returned`.

## Verdict lines

- F1 (D-51HOU ignored): not fixed in RW2-6, and RW2-7 and RW2-12 need the same scope. Elsewhere it is fixed: r1 follows D-51HOU (1) as written. A cut or broken launch is a journal row of kind `cases` whose block names the chain, so it counts. The relaunch takes every open return of each case it names, one written during the broken launch included ((1), (5)), and a spent chain is not relaunched and goes to G4.C as it stands ((3)). Nothing amends D-51HOU, so no Architect question is left. Residual: N1.
- F2 (cut): fixed -- RW2-12 «its return, cut or `claim_broken` ends it», RW2-13 «was cut ... counted too», RW2-17 «the author cut -> claim ended, counted».
- F3 (twin carrier, 3rd rung, `released`, one count): fixed -- (i) RW2-62 (Old once, part3b line 27); (ii) RW2-6 names what broke (stage, group, kind, causes, ts), how often, and the three options; (iii) `released` never climbs (RW2-6, RW2-62, small choice 7); (iv) one shared count (RW2-6).
- F4 (unknown `kind`): fixed -- RW2-4 carries the default; K17 and the RW2-8 cell carry «no `kind` -> a performer's». An unknown `kind` takes the same default branch, so one cell covers both.
- F5 (RF1r, PN1r): fixed -- RW2-63 and RW2-64, each Old once.
- F6 (D-41 class): fixed -- J12-J15 added; Q1 and contradiction 1 now read «gates and facts of the story's state»; J2 cites D-51HOU (1).
- F7 (no `--follows`): fixed -- RW2-11 «with no `--follows` and no stage list all the same», and the same in RW2-16 and RW2-18 and small choice 8. This is the first option F7 offered.
- Lead note (RW2-19): fixed -- the passage says «part3b (not part3, whose C3-2 test row holds the same Old once)». The script finds the Old once in part3b and once in part3.
- RW2-62: fit -- the Old is found once at HEAD in part3b, the New 0 times. It is disjoint from SL r1 and GJR.
- RW2-63: fit -- the Old is found once at HEAD in part3 (line 29), the New 0 times. It is disjoint from SL and GJR.
- RW2-64: fit -- the Old is found once at HEAD in part3b (line 136), the New 0 times. It is disjoint from SL and GJR.
- edges (Old once after XR and LI): fit -- edeee64 and 6cab096 are ancestors of HEAD. All 64 Olds are found once in their named parts, every New 0 times, with no overlap among RW2. Against SL (33) and GJR (44, at HEAD and in the working tree): 0 overlaps, and no count changes after applying in either order. After a full apply, every New is found once (Trail).
- no new logic beyond the fixes: fit -- every changed passage traces to F1-F7 or the Lead's note (Revision r1 head).
- one road: fit_with_fixes -- the break and cut road is one for every launch kind (RW2-6, RW2-62). N1's scope is a data condition (the launch's cause), the same one RW2-13 already reads.
- VARIETY: fit -- an unknown `kind` now has a carrier (RW2-4); no new block or silent default.
- class completeness: fit_with_fixes -- I walked the D-51HOU bound in RW2-6, -7, -8, -12, -13, -17, -20 and J2, and the launch kinds a `cases` launch can be (the first at `waiting`, a return, a fix round). Defects are in RW2-6, RW2-7 and RW2-12 (N1); RW2-8, -13, -17, -20 and J2 are fit.
- duplication and consistency: fit_with_fixes -- RW2-6 restates the chain count more widely than RW2-13 and C4-1 `fix_round` do (N1). none found beyond that: grepped `case_returns_max` over the parts.
- code quality: n/a -- spec passages only.
- tests (Q5, plan reading): fit -- the K17, K15 and RW2-18/19 cells name existing rows and add no duplicate row.
- probe: none -- plan gate, spec text, no runner.

## Findings

N1 (blocks the apply; failure_class: capability; RW2-6, RW2-12, RW2-7). Surface: the kinds of `cases` launch (the first at `waiting`, a return of cause `cases returned`, a G4.C fix-round launch).
- RW2-6 (part8 A29 LIVENESS) New: «a broken or cut `cases` launch counts toward its chain, a spent chain not relaunched (D-51HOU (1), (3))». It has no cause scope.
- RW2-12 (C4-1 `open`) New: «a cut or broken author launch is relaunched ..., its block naming every case of the group with an open return ...; each such launch counts below». It is inside «one author launch per group at a time», which governs every author launch of the group.
- RW2-13 counts only launches «of cause `cases returned` or the relaunch of one». C4-1 `fix_round` at HEAD (part3b line 11) says «the round bounded by `fix_rounds_max`, outside `case_returns_max`», and D-51HOU (4) says the fix round «does not count toward case_returns_max».
- Input: case CASE-3 has had one return launch (`case_returns_max` 2). In the G4.C fix round its author launch is cut at its cap. Under RW2-6 the cut counts, the chain is spent, and the revision is not relaunched: CASE-3 goes to G4.C as it stands. Under RW2-13, C4-1 `fix_round` and D-51HOU (4) nothing is counted and the cut launch is resumed. The carriers give two outputs.
- Second input: the first author launch of group A (at `waiting`, no case written yet) is killed. RW2-12's relaunch block names «every case of the group with an open return», which is none, so the work the first launch carried is dropped from its relaunch. RW2-6 also counts it toward a chain that has no return launch yet.
- Fix in RW2-6 New: replace «a broken or cut `cases` launch counts toward its chain» with «a broken or cut `cases` launch of cause `cases returned` (or its relaunch) counts toward its chain (C4-1 `open`)».
- Fix in RW2-12 New: replace «a cut or broken author launch is relaunched» with «a cut or broken author launch of cause `cases returned` is relaunched». Any other author launch is relaunched by A29 (a)'s generic road: the same block, resume check first, not counted.
- Fix in RW2-7 New (K17): replace «its author launched beside it» with «its author launched beside it on a return (cause `cases returned`)». K17's «both launches counted» holds only for that cause.
- Optional, one cell in RW2-8 or RW2-20: «a fix-round author launch cut -> not counted (D-51HOU (4))».

## Seam and class notes
- SL r1: cut 1 removes the author relaunch at delivery; RW2-12/-13/-17/-20/-62 share no span with SL (Trail).
- GJR is in its own fix round. Its working-tree text has 0 overlaps and leaves no count changed. L-192JGZ still owns J10.

## Spot-checks
- D-51HOU (decision, factory, architect; read whole): (1) counts «journal rows of kind cases whose relaunch block names it»; (3) a spent case's return is not open; (4) the fix round does not count. r1's header «D-51HOU (1), (3), not amending it» matches the text for the return road.
- `case_returns_max` grep over all parts: part3b line 11 (`open`, `fix_round`), part3b line 30, frame line 385, part10 line 132. Each one scopes the count to author launches on a return, keeps the fix round outside it, or is neutral (line 30). None counts every `cases` launch. The grep is a positive search: it hits these 5 sites.
- J15 `FACTORY_ATTEMPT`: 1 hit in the frame and 1 in part4-2, so its carrier exists.

## Trail
- Read: the old review (F1-F7) whole; the draft r1 whole (it is the whole rewrite); D-51HOU; part8 line 67 (A29 LIVENESS); part3b line 11 (`open`).
- `/tmp/claude-0/s/162320899550/scratchpad/t-9869JGZ-1/once.py` (HEAD parts, SL at HEAD, GJR at HEAD and in the working tree), output verbatim:
  - `passages rw 64 sl 33 gjr HEAD 44 gjr worktree 44`
  - `RW2-6 part8 old_hits 1 line 67 new_hits 0 also_in []`
  - `RW2-12 part3b old_hits 1 line 11 new_hits 0 also_in []`
  - `RW2-13 part3b old_hits 1 line 11 new_hits 0 also_in []`
  - `RW2-17 part3b old_hits 1 line 28 new_hits 0 also_in []`
  - `RW2-19 part3b old_hits 1 line 29 new_hits 0 also_in ['-part3.md']`
  - `RW2-62 part3b old_hits 1 line 27 new_hits 0 also_in []`
  - `RW2-63 part3 old_hits 1 line 29 new_hits 0 also_in []`
  - `RW2-64 part3b old_hits 1 line 136 new_hits 0 also_in []`
  - `rw bad 0`
  - `SL rw first changed counts []` / `SL other first changed counts []` / `SL overlaps 0`
  - `GJR-HEAD rw first changed counts []` / `GJR-HEAD other first changed counts []` / `GJR-HEAD overlaps 0`
  - `GJR-wt rw first changed counts []` / `GJR-wt other first changed counts []` / `GJR-wt overlaps 0`
  - `new not once after full apply []`
- `git merge-base --is-ancestor edeee64 HEAD` -> XR-ancestor; the same for `6cab096` -> LI-ancestor.
- DoD: `python -B forge/tools/refs.py check` (its output is in the hand-back).
