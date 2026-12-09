# TC-1 re-review: TC-1a, TC-1a2, TC-1b after fix round r1/r2 -- critic t-9836JGZ (08.12.2026)

Base: HEAD 40862ee7d0b8 (branch ccr-8f3f01ea-yyf9dt); fix diff da07cbf..40862ee7d0b8 over the three drafts and the seams file. Inputs: the prior verdict (critic t-9835JGZ), seams R8-R17, W-417JGZ verbatim, factory/RULES.md (Universality, Refusals and doors), forge/specs/reports/factory-design.md. Rulings are not reopened.

## Verdict lines

- TC-1: blocker (unfit) -- 1 blocking finding (N1, TC-1a/TC-1a2); failure_class: capability.
- TC-1a: blocker -- N1 blocks (TA10 with TA23); N2, N3, N6, N7 fixes, none blocking.
- TC-1a2: fit_with_fixes -- N1's writer clause lands in TA23 (blocking with N1); N2's TA21 side.
- TC-1b: fit_with_fixes -- N4, N5, neither blocking.
- prior findings: F1 closed; F2 closed; F3 closed; F4 closed (door: N2); F5 closed; F6 closed; F7 closed as a reading, its row count opens N1; F8 closed (measured); F9 closed; F10 closed; G1 closed, residual N5; G2 closed. None made worse.
- W-417JGZ concurrent road: fit_with_fixes -- TA9, TA10, TA15, TA24 carry it (author at the next `next` while the automator runs, outside `parallel_max`, `stand: none`); gaps N6 (wording, a missing row), N7 (fix round kept sequential).
- R15: fit_with_fixes -- J3 holds the G4.C line, TA29/TA21 the delivery side; J4/J5 lag (N4).
- R16: fit_with_fixes -- door reached by code in TA29, TA12, TA21, TA22; the stage's state while the door runs is unsaid (N2).
- split (R17): fit -- 29 passages of r1: TA1-TA16, TA27, TA29 in TC-1a, TA17-TA26, TA28 in TC-1a2, none in both, none missing; only TA12, TA13, TA15, TA21, TA22, TA29 differ from r1 (635896a), exactly the R16 revision line's list; each edge, test row, fork, readers row in one file, the other file pointing by section key.
- each Old once: fit -- 46/46 count 1 over `forge/specs/2026112*-spec*.md` (18+11+17); TA18's Old disjoint from SF9b's.
- one road: fit -- the in-stage order is data (`before: performer`), the supplied-case branch reads `obtained_by`; no language, project or case name reaches a shared mechanism.
- factory node (`project differs:` / `free agent:`): fit -- TC-1a s1 (shared by TC-1a2 s1) answers every touched card; F10's blind spot and net named; TA14, TA26 name roads; TC-1b unchanged and fit.
- VARIETY: fit -- axis 6 widened with its frame line (TA28), unknown form -> `form: default`; no block or silent default on an unknown value, but N2 (a stage move left to the builder).
- tests: fit_with_fixes -- rows below; missing: N1's, N6's, N4's mismatch bucket in the applied key and test line.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- TA15 restates TA9/TA11's trigger list partly and differently (N3); `retry` reused from C4-1 `at_stop` rather than a new launch kind (good); the C3-1 `bind` changed-hash (K12) and `delivery.sha256` (K10) checked: other objects, no second implementation.
- CODE QUALITY: none found: grepped every New for a code read of `case defect:`, `case kept:`, `deviation:` -- none; TA10, TA29 read ids, `seq`, `returns`, `obtained_by`, `before`, `sha256` only.
- class completeness: axes walked -- rows vs returns per counter (N1), each new move after G6.P against the stage's states (N2), each restated list against its home (N3; L6's expected-result clause is routing, not a restatement), the key and test siblings of each Lead-edited passage (N4), every draft-name pointer through the substitution (N5), event wording vs `next` reading for each concurrent condition (N6); neighbours: every passage and edge of the three files.
- probe: none -- plan gate, no code.

## Findings

**N1 (TC-1a TA10, TC-1a2 TA23, TC-1a TA12; blocking; W-413JGZ, W-415JGZ step 3, R2/R9, AR-25/P22).** R9 counts `returns: case` ROWS; L6 (TA23) gives one part per row (`case defect: <what> -- <the part: ...>`) and never says one row per return. TA10 makes a return open only while its chain "holds at most `case_returns_max` returns". Input: the automator's first launch meets three defects in CASE-1 (a precondition, step 3, expected 5) and writes three rows, as L6's form invites. Traced: each row is unanswered, the chain holds 3 > 2, so none is open; on the performer's return no author launch is live, none is answered, "a return past the bound launches nothing" -> `exit_check`. Output: CASE-1 never went back once; it reaches G4.C as it stands, against the owner's "a case it finds defective goes back to the case author". With two rows in the first launch, both "returns" are spent in one author launch. Fix (inside R9): L6 "one `returns: case` row per case per launch, naming every defect met (`case defect: <what> -- <part>; ...`)"; TA12 row "three defects in CASE-1 in one launch -> one row, one author launch".

**N2 (TC-1a TA29, TA12; TC-1a2 TA21; fix, not blocking; AR-25/P22 every state has a move, VARIETY no silent default).** TA29 leaves the case off the block line, so it has no `delivery` row; C4-1 `at_stop` reads "none open -> exited" after the delivery launch (the case raised no `delivery_blocked` entry). Input: G6.P approved, I1 to `md`, CASE-1 changed after its row. The delivery launch for I1 returns with form `notice`, nothing open -> `exited`, while TA29 still has to launch the author, a G4.C round and a `retry`. The order and the stage's state meanwhile (`held` or not), the case's `delivery` row meanwhile, and which findings of that G4.C round count (a test finding about the test automated from the old case would send a sound case `not_sent`) are left to the builder. Fix: TA29 says the story is not `exited` while a door it opened runs; the case's row state meanwhile; only findings `about` that case count.

**N3 (TC-1a TA15 vs TA9, TA11; fix; AR-10 one home, RULES One action one way).** TA15 lists when kind `cases` runs: "at a group's first launch, at once on a case return, and for a case whose upload was refused". TA9 has first, `shortfall` and `stale`; TA11 has the G4.C fix round. A reader of A1 gets a narrower list than C4-1 runs. Fix: TA15 points to the moves ("launched by C4-1: `waiting`, `open`, `fix_round`, `at_stop`") and lists none.

**N4 (TC-1b J4, J5; fix; R15, tests).** The Lead's J3 clause has its mismatch outcome (`case <id> changed after its row`); the K10 key (J4) and the C4-2 test line (J5), the passages that land, name only "its bytes compared to its row's `sha256`". The mismatch bucket lives only in the draft's section 3. A builder reading C4-2 writes no mismatch row. Fix: J4 K10 and J5 add "a file changed after its row -> the line `case <id> changed after its row`".

**N5 (TC-1b J6, J10, J13; TC-1a TA4; fix; G1 residual, RULES Continuity between stages).** Section 6 substitutes "the group's cases (TC-1a)" and "the case author's page (TC-1a)" only. Left in applied text: J13 L23 "in the form taken (TC-1a)", J10 "else the default; TC-1a", J6's tail "the form and place that node's project differs line names" (no antecedent after substitution), TA4 "`critic.py` (G4.C hash line, TC-1b)". A part10 reader cannot resolve a draft label. Fix: point to C3-2/frame 2a case (J6, J10, J13) and C4-2 (TA4). TA25's "TC-1a" is provenance, like the parts' "(SF-1)": no finding.

**N6 (TC-1a TA10, TA12; fix; W-417JGZ, edge "a return written while an author launch runs").** TA10 says "a return written meanwhile taken at its return; the author's return while the performer runs launches nothing". Read as an event, the second clause drops the first. Read as the `next` rule, it holds. The K15 bucket set has no row for it. Fix: "launches no performer; a return still open is taken at the next `next`"; K15 row "a return written during an author launch -> a second author launch after it returns".

**N7 (TC-1a TA11, s8 small choice; fix, not blocking; W-417JGZ's reason, R5 "does not wait idle").** The fix round stays author, then automator. Input: G4.C round 1 finds a defect in CASE-1 and a weak assert in TEST-7, whose case is sound. The automator waits for the author's launch before fixing TEST-7. The owner's reason ("two different agents, they can work in parallel") reaches this round. Fork for the Lead: (a) as drafted; (b) concurrent, sequential only for tests automated from a case being revised. The decision is the Lead's.

## Seam and class notes

- Size: TC-1a is 39898 B (wc -c), 102 B under the cap. N1, N3, N6, N7 land in TC-1a, so the round must trim (the Revision blocks) or move text by R17's rule.
- TC-1b S7 still says "at delivery TC-1a's R11 passage refuses the case". That holds under R16 (refusal, then the door), so it is not stale.
- `retry` is today her answer to a `delivery_blocked` entry (C4-1 `at_stop`, K13). TA29 gives code a second trigger for the same launch, a reuse with its cause named. N2 is the state gap around it.

## Test rows each fix adds

- TC-1a: `test_record.py` C3-1 K15 (`cases` rows, `sha256` at add/revise, missing file, `returns` enum, `stage` kept: TA5/TA6); `test_rows.py` C3-2 K9 {case author, automator, relaunch} (TA8); `test_run_stage.py` C4-1 K15 {revised, kept, concurrent, third defect, supplied landed, supplied returned, `mode: none` only, all cases present, two groups}, G4.C case round, delivery hash {author relaunch and retry, changed again} (TA12/TA13). C4-8 K3 is witness-only (contract card, points to C4-1 K15). No duplicate row.
- TC-1b: `test_critic.py` G4 context row with `sha256` {equal -> read; changed -> the line} (section 3).
- Missing: N1's one-launch multi-defect row, N6's row, N4's bucket in J4/J5. Keys free: C3-1, C4-1 end at K14, C3-2 at K8, C4-2 at K9 (prior verdict, unchanged).

## Spot-checks

- Olds: a script over the 18 part files counted each Old of the three drafts. 46 lines count 1; the regex matched 18/11/17, the Lead's numbers (positive control).
- SF9b's Old «the `reds` performer the `bug_or_not` body,» (stops-free-words draft) and TA18's «the delivering performer cases and bugs (C3-7)» are disjoint (part3 C3-5 line, Grep).
- Split: the r1 passages from `git show 635896a` compared byte for byte with r2. 29 = 18 + 11, the six changed passages are R16's, the rest verbatim.
- TC-1b diff: section 1 and sections 4, 7, 8 untouched, as its Revision r1 claims; E10, E13 gone; S2 trimmed.
- W-417JGZ read verbatim in forge/owner-words.yaml: "Это два разных агента, они могут работать параллельно. Автору тест кейсов стенд не нужен".
- N1's premise: TA10's open condition and TA23's word form, as quoted in N1. N2's premise: part3b C4-1 `at_stop` "none open -> exited" and K13 (`retry` = her option).
- `revise` makes a new row with `supersedes` (frame 2a, `record.py`); C4-8 K4 "stale and superseded rows never delivered".

## Trail

- Read whole: the three drafts at HEAD, the seams file, the prior verdict; the TC-1b fix diff; part3b C4-1 `at_stop`/`waiting` and C4-8 by Grep; part3 C3-1 `bind`, C3-5 `test_report` traceability; part4 A3 direct entry; frame 2a row fields.
- `olds.py` (scratchpad t-9836JGZ-1) -> `count 1 46`, no other line.
- Split script -> `r1 29 ... both set() missing set()`, changed TA12, TA13, TA15, TA21, TA22, TA29.
- `wc -c` -> 39898, 13769, 31917.
- `python -B forge/tools/refs.py check` -> `refs: green`.
