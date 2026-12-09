# Critic review t-9976JGZ: report reopen draft r1 (L-213HOU; reviewed commit 176a8caa)

## Verdict lines
- verdict: blocker -- failure_class: capability (four blocking findings: F1, F2, F3, F8; each fix is one sentence)
- P4R-1: fit_with_fixes -- the one home; the critical definition comes from W-462HOU and the road is the same for every finder; the code clause carries F1's D1 gap, and its told-at-entry line has no producer (F4); the night caps clause has no named judge (F6)
- P4R-2: fit -- K21 rows match P4R-1
- P4R-3: fit
- P4R-4: fit_with_fixes -- a mis-marked `open` finding at G6.C has no code route (F7)
- P4R-5: fit_with_fixes -- covers only `manual_pass_report`, while P4R-1 says "a document of an exited stage" (F5)
- P4R-6: fit
- P4R-7: blocker -- "D1 excepted" sends a D1 debt after the G6 read to a `tests` shortfall (F1)
- P4R-8: fit
- P4R-9: fit
- P4R-10: blocker -- says "read again in a G6 fix round", but with debtor `tests` the C3-3 edges make it a shortfall (F1)
- P4R-11: blocker -- same as P4R-7 (F1)
- P4R-12: fit
- P4R-13: blocker -- a red that is not counted, on another variant, lands as the report's final "green on another environment" line (F8)
- P4R-14: fit
- P4R-15: fit
- P4R-16: fit
- P4R-17: fit
- P4R-18: fit
- P4R-19: fit
- P4R-20: fit -- the Architect's condition (3), consistent with the C4-3 "approve as is" reading
- siblings (frame 2a, 2c, C3-3 X6): blocker -- three lines still say `returned` -> shortfall at `report` (F2)
- one road: fit_with_fixes -- Q1 (b) gives one road for code, performer and critic, but the critic's question has no named writer (F3)
- factory node: fit -- section 1 carries `project differs: none` and `free agent: unchanged`, each with its why
- VARIETY: fit -- an unknown value never blocks and is never defaulted silently; the one gap is F7 (an `open` mark at G6.C)
- tests: n/a -- a spec draft, no test file
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- no second list of critical errors (grep of `goal, boundary or expected` over the 18 parts: 1 hit, A31 L4); P4R-13 avoids listing a G6.2 debt twice ("where its obligation is not listed already"); the second readings are F1 and F2
- CODE QUALITY: none found: no code in the diff
- class completeness: walked: frame 2a (state table and reason verdict line), 2c (debtor sentence, reasons, invariants), section 3 G6.1-G6.P; C3-3 (debtor rule, edges, X6 door table, K4, K12, G6.3 row); C3-5 Not proven; C4-1 (exited, After_critic unmet, fix_round, at_stop); C4-2 (Delivers critic writes, edges, keys); C4-3 (G6.P approve, DISAGREEMENT, OPTIONS); A3 (Delivers, G6.4, edges, keys); A9 (BUILD RULE, gate row G6.2); A21 and C2-1 How checked; A31 L4; A34. Open: F2, and the C3-3 variant string (F8)
- probe: none -- docs-only gate, no new behaviour in code

## Findings
**F1 (blocks; P4R-7, P4R-10, P4R-11, P4R-1).** The surface is the debt-kind rule for D1 at `report`. The old K12 says D1 on a `manual_pass_report` at `report` is owed by `tests` ("the row's own stage, N1"). P4R-10's New adds: changed after the G6 read -> "D1 debt, read again in a G6 fix round, never `reported`". The debtor stays `tests`, which has exited. P4R-7 and P4R-11 then say "D1 excepted", so the C3-3 edge "a debt whose debtor exited -> `kind: shortfall`" applies, and code reopens `tests`. The G6 fix round never comes into play: the C4-1 After_critic unmet road "-> `refused` -> relaunch -> back to after_critic" needs an exiting debtor, as frame 2c says: "Debtor exiting -> `refused`; exited -> shortfall". Input: TR-1 is changed after the G6 round row -> output: a `tests` shortfall relaunch. That is a reopen on a non-critical error (W-459HOU), and it contradicts P4R-10 itself. The dispatch edge holds only in its "never `reported`" half.
- P4R-7 New -> «debtor exited -> shortfall, save at `--stage report`, where a debt whose debtor exited is `kind: reported` and no shortfall, and D1 on a document of an exited stage is owed by `report` (`kind: refused`: a G6 fix round, the G6 critic reading the document, C4-2), never `reported` (C4-1 REPORT REOPEN):»
- P4R-10 New -> «at `report`, a `manual_pass_report` changed after its G4 round -> read in the G6 round (C4-2), D1 met on that round row, no `tests` shortfall (C4-1 REPORT REOPEN); changed after the G6 read -> D1 debt owed by `report` (`refused`), read again in a G6 fix round, never `reported` and never a `tests` shortfall»
- P4R-11 New -> «a debt whose debtor exited -> `kind: shortfall` (N1), at `--stage report` `kind: reported`, save D1, owed there by `report` (`kind: refused`) (C4-1 REPORT REOPEN), and with `reported` debts alone the verdict is `met`, exit 0;»
- P4R-1 New, inner text: Old «so D1 owes no shortfall;» New «so D1 owes no shortfall, and one changed after that read is a D1 debt owed by `report`, read again in a G6 fix round;»

**F2 (blocks; new passages P4R-21..P4R-23).** The surface is the lines that still say a `returned` reason verdict opens a shortfall. Section 4c keeps three such lines on the grounds that "the debt's kind at `report` is set once". But these lines state the kind themselves. P4R-1 names "X6 after a `returned` verdict" as `reported`. Input: the G6 critic returns an `other` reason on TEST-4 (`tests` has exited) -> frame 2a gives a `tests` shortfall, P4R-7 gives `reported`. Two readings for the exact case the home names. Each Old counts 1 at 176a8caa and again after the 20 passages are applied:
- P4R-21 frame, 2a reason verdict. Old «`returned` -> shortfall on its stage.» New «`returned` -> shortfall on its stage (at `report`: a `reported` debt, C4-1 REPORT REOPEN).»
- P4R-22 frame, 2c reasons. Old «accepted or returned in `reason_verdicts` (-> shortfall).» New «accepted or returned in `reason_verdicts` (-> shortfall; at `report` a `reported` debt, C4-1 REPORT REOPEN).»
- P4R-23 part3, C3-3 X6 door row. Old «`returned` opens a shortfall)» New «`returned` opens a shortfall, at `report` a `reported` debt, C4-1 REPORT REOPEN)»
Section 4c of the draft then reads "edited by pointers (P4R-21..P4R-23)".

**F3 (blocks; new passage P4R-24).** The surface is the writer of the G6 critic's question. Under Q1 (b), P4R-1 and P4R-4 make the G6 critic "put one `critical` question". But C4-2 Delivers lists the critic's writes in full: "`critic_findings` ..., `probes`, `reason_verdicts` ... and the `results` revise of a `pending` result (below) via `record.py`". A question is not among them. The frame question row also says `holds` is "performer judgment". Grep of `ask.py` and `question` in C4-2: only "third question: `critic.py` -- a gate". So, as written, the critic's half of the one road has no named carrier.
- P4R-24 part3b, C4-2 Delivers. Old «the `results` revise of a `pending` result (below) via `record.py`.» New «the `results` revise of a `pending` result (below) via `record.py`; at G6.C also the one `critical` question of C4-1 REPORT REOPEN, by `ask.py ask --form critical` (its finding stays `to_report`).»

**F8 (blocks; P4R-13).** The surface is the Not proven strings for results that are not counted. On the build axis G6.2 never turns a red into a debt: A9's BUILD RULE discounts only greens ("G6.2 counts a green only when ..."). But C3-3 `result_per_obligation` says "a check naming a `variant` counts only results whose run or evidence has it; another -> not counted, "green on another environment: <v>, check names <w>"". Input: CHK-3 names `w`, and its only result is a red on `v` -> today a `tests` shortfall runs it on `w`; after the draft it is `reported`, and the report's final word is a Not proven line calling it "green". A red named as green is a red hidden, which W-462HOU calls critical. A stale red (its `tests` row superseded at `reds`) also becomes `reported`, but its reds row stands, so it is named, not hidden.
- P4R-13 New -> «Not proven (each debt `exit_check.py` gave `kind: reported` at `report`, by its `what`, where its obligation is not listed already, a red among its uncounted results named as a red with its run, never as a green (C4-1 REPORT REOPEN); each obligation `result_per_obligation` leaves uncounted,»
The source string in C3-3 (part3, "green on another environment") is the same analog. The Lead decides whether it gets its own passage.

**F4 (does not block; P4R-1, section 3b).** P4R-1 ends with "Told at entry ...: `report` How checked (A21)". Section 3b calls this "a page text". But C2-1 (part2b) generates How checked "from `gate-rules.yaml`, its one home", and K4 says "How checked equals its regeneration". Hand-written text there fails K4, so the reader has no producer. P4R-1 Old «Told at entry to the report performer and the G6 critic: `report` How checked (A21).» New «Told at entry: to the report performer by the `debt` words of the G6.2, G6.3 and D1 rows, which `report` How checked copies verbatim (C2-1, A21), and to the G6 critic by the `report` page's own critic criteria (C2-1 How checked).» Section 3b's first item should say the same.

**F5 (does not block; P4R-5).** P4R-1 says "a document of an exited stage changed after its own critic round is read in the G6 round". P4R-5 delivers only `manual_pass_report`. Frame 3 D1 checks "each due document" at G6, and K12 owes a changed `test_plan` to `plan` (a shortfall). New -> «..., at G6 also any due document of an exited stage changed after its own stage's critic round (a `manual_pass_report` after its G4 round, the `test_plan` after its G3 round), with its facts, so D1 reads the G6 round row and no shortfall is owed (C4-1 REPORT REOPEN)». Once F1 is fixed, the miss costs one extra fix round, not a reopen. Whether a `test_plan` can change at `report` is an estimate, not verified.

**F6 (does not block; P4R-1, P4R-2; disagreement with condition (2), which stays the Architect's).** "takes the reopen option only when the reopened work fits the story's caps" names no judge and no measure of "fits". D-58HOU has the launching model answer "by option id and nothing more", so it cannot also forecast a cap. K21's "over the story's caps" therefore cannot be tested. One alternative that keeps D-58HOU: «...answers by option id (C4-3 Modes); the reopened stage runs inside the story's caps as they stand (D-58HOU: its answer raises no cap), and at a cap the A1 cut ends it, its rows named in Not proven.» A second: name code as the judge, reading A1's cap measure before the relaunch. Neither raises a cap. The decision is the Architect's.

**F7 (does not block; P4R-4).** Before the draft, code routed an `open` finding on an exited row at G6.C to a shortfall. After P4R-4 the critic should write `to_report`, but a mis-marked `open` gets no stated route: an unknown value with a silent default. Append to P4R-4's New: «; an `open` one there is routed as `to_report`, never a shortfall.»

## Seam and class notes
- Seams: no Old of this draft, and no proposed Old (P4R-21..P4R-24), appears in the fold4 H1-H5 or lead-pass drafts. Grep of 11 phrases: 0 hits each, except `G6.3` once in H4 (P4H4-9, part8 A28 (d), a different sentence). That hit is the positive control.
- Edges from the dispatch: her own G6.P answers keep their roads. P4R-1 lists approved, `fixes`, `partial`, `intent changed`, `stop`, `is_requirement`/`not_requirement`/`decide_later`, and REOPEN words. G6.4's debtor is `report` (A3: "debtor `report` (the exiting stage, N1)"), so `not_requirement` stays `refused` with its door, never `reported`, and R5 is safe. No cap is raised (with F6 open). Q1 (b) gives one road whoever finds the error, with F3 open.

## Spot-checks
- Every Old counts 1 at 176a8caa: apply2.py refuses `count != 1` (lines 54-58), and the run returned `bad []`.
- A31 L4 exists: part10 row L4 under `### A31`, "a blocker changing goal, boundary or expected behaviour is a `critical` question (C4-3)".
- The four owner words read as `kind: word`: owner-words.yaml rows W-459HOU..W-462HOU. D-58HOU is `kind: decision`, cited as a decision.
- Frame 3: G6.3 is "no open gate debt (critic findings: report, not debt)", and D1 at G6 covers "each due document". C3-5 Not proven already lists uncounted obligations "with the reason G6.2 names".

## Trail
- Read: the brief, the scout rows, the draft (whole); owner-words.yaml rows D-58HOU, W-459HOU..W-462HOU; part3 C3-2 table, C3-3 (lines 75-105), C3-5 facts; part3b C4-1 (fix_round, at_stop, After_critic), C4-2 edges and Delivers, C4-3 (G6.P, DISAGREEMENT); part4 A3 (whole); part4-2 A9 (lines 26-36), A21; part2b C2-1 How checked and K4; part10 A31 L4; frame 2a, 2c, 3 (rows G3.1, G3.2, G6.*, D1); apply2.py.
- Test (verbatim tail): scratch `/tmp/claude-0/s/162320899550/scratchpad/t-9976JGZ-c1`, created from `git archive 176a8caab1958ed60eabacbcc8611e3df81105ce`; `apply2.py ... --write` -> `passages 20 applied 20 bad []`, `New not present after all: []`, part3 +760 B, part3b +4857 B, part4-2 +34 B, part4 +562 B, frame +93 B, `written`; `python -B forge/tools/refs.py check` -> `legacy rows not judged against a base`, `refs: green`.
- Counts of the proposed Olds, in the frame at HEAD and again after the apply: `returned` -> shortfall on its stage. 1; (-> shortfall). 1; part3 `returned` opens a shortfall) 1; part3b `results` revise ... via `record.py`. 1.
