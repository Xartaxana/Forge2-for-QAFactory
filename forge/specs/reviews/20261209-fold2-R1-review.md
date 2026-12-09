# Review: fold round 2, group R1 (C3-1) -- critic t-9950JGZ, 09.12.2026

subject: forge/specs/drafts/20261209-fold2-R1-draft.md (r0, R1-1..R1-20), as applied in the scratch tree /tmp/claude-0/s/162320899550/scratchpad/fold-2/all (order R2 R1 R3 R6 R4 R5; group M not applied)
check (rulings 2 (c)): every rule of C3-1 and of the amendment text about it stands once in the folded text; nothing new.

## Verdict lines
- draft R1 (C3-1): fit_with_fixes -- 1 blocking finding (F1, two homes for A5's assumption `kind` values), 1 non-blocking (F2, R1-2 pointer field lists are partial)
- class completeness: walked the Delivers, edges, keys, test and project-differs lines of each card that left the amended-by line (A2, A3, A5, A7, A9, A15, A16, A17), looking for a sentence that restates a field R1-1 now holds. Found: A5 Delivers (F1, missed sibling of R1-10/R1-18). Clean: A3 (field names only in writer sentences, no enum), A15 (rung list stays only in A15; C3-1 points to it), A16 (`kind` enum stays only in A16; C3-1 lists entries), A9 (writer behaviour of `run_tests.py`/`evidence.py`), A2 (no field restated)
- Lead's rulings kept: Q1 (a) yes (all eight schema clauses folded); Q2 (a) yes (A27 untouched, one pointer); Q3 (a) yes (R1-14 drops A9's whole second clause, R1-1 points to A9's VARIANT RULE and BUILD RULE)
- one road: none found -- spec text moves between cards; no language, project or case gains or loses a road
- factory node: n/a -- no node added or changed in meaning; each amendment keeps its own `project differs:` / `free agent:` answers
- tests (Q5): n/a -- no code; the one moved test row (R1-5) is judged under F-checks below
- DUPLICATION AND CONSISTENCY: F1; otherwise none found: key phrases below, each counted across every live `*light-factory-spec*.md` of the scratch tree
- CODE QUALITY: n/a -- no code
- VARIETY: none -- the draft's own variety line holds; no unknown value gains a block or a silent default
- probe: none -- a plan/spec text gate, no new behaviour in code
- failure_class (F1): capability

## Findings
**F1 (blocking) two homes for the `assumptions` `kind` values.** R1-1 makes C3-1 the home of "`assumptions` take typed fields `reason`, `kind: reading|code_intended|other` (A5)" and R1-8 drops A5's amends clause. A5 Delivers (part4 A5, line 85 in the main checkout; still there in the scratch tree after R4/R6) still reads "`assumptions` rows each with `reason` and `kind` (`reading`: "I read it so"; `code_intended`: "the code does X, ...")". So the field pair and two of the enum values stand twice, and the two homes disagree: A5 gives two values, C3-1 three (`other`). Witness: `code_intended` counts 2 across the live parts (part3 1, part4 1). The draft's own phrase `reading|code_intended` counts 1 only because of how it was written. The draft took the same kind of Delivers sentence out of A7 (R1-10) and A17 (R1-18), so A5 is a sibling it missed. Smallest fix, in R1's zone and in the R1-10 form: one passage on A5 Delivers, Old «`assumptions` rows each with `reason` and `kind` (`reading`: "I read it so"; `code_intended`: "the code does X, I assume it is intended, e.g. for speed, not a bug")» New «`assumptions` rows (fields `reason`, `kind`: C3-1)». Then R1-1's A5 sentence takes the two glosses after the enum: «`kind: reading|code_intended|other` (`reading`: "I read it so"; `code_intended`: "the code does X, I assume it is intended, e.g. for speed, not a bug")». R4's passage on the rest of that sentence ("the document shows them ... (C3-5)") must still apply after this one. The Lead re-reads R4's Old, as was done for R1-7. Blocks merge: yes.

**F2 (non-blocking) R1-2's pointers list only part of the fields.** In the round 1 form ("A25, deferred: `manual-pass`") the words after the colon say where the rule acts. Here two of those lists stop short. "(A28: `questions` `cause`, `follows`, `unsettled`)" leaves out A28's other C3-1 changes: `bugs` + `no_test`, `source_quote`; `outcome` + `handed` with `why`; and the refusal of `handed` outside `product`/`tests`, which is a `record.py add` rule (part8 A28 amends). "(A25, deferred: evidence kind `replay`)" leaves out the `results` `replay`/`no_replay` field and `runs` `replay_of`, `wall_s` (part5 A25 amends). Someone who reads only the pointer and builds C3-1 would miss a refusal it owns. Fix at draft R1-2 (draft line 28): either name sections only, "(A28: `questions`, `bugs`, `outcome`)" and "(A25, deferred: `evidence`, `results`, `runs`)", or drop the lists. "built first" after A27 repeats the order rule of part3 Order / A27, so "this card's thin node (A27)" is enough. Blocks merge: no.

## Seam and class notes
- A7 stays on C3-1's amended-by line only because of the `shared:` K2 half. In the meantime C3-1's test line holds the R1-5 row ("`sides` answer source {`other`, a word outside the rows: both accepted}"), but the matching key still sits in A7 K2. So C3-1 has a test row with no C3-1 key until the Lead moves K2's `record.py` half to C3-1 K8. This follows the draft's 4a plan and is not a finding. The Lead's shared step closes it.
- Residual, proposed node (owner: the Lead, round 3 C4 groups): after R1-17..R1-20, A17 holds only a C4-6 dashboard view (amends: C4-6). By the Architect's test that is a sentence of another card, so it folds into C4-6 in C4-6's round. This is not R1's zone.
- New K8 clause "`lower_layer: component` ... accepted (A17)" (R1-4) has no `test_record.py` row. It had none before either (A17's only row is `test_dashboard.py`). Nothing is lost, and adding one is not this fold's job.
- 4c notes (K8's check-vs-row `variant`; A29 missing from the amended-by line) are correctly raised to the Lead and not decided in the draft.
- Seams: in the scratch tree, the token diff of C3-1 between main and scratch shows only R1's changes (R1-1, R1-2, R1-3, R1-4, R1-5). R1-7 was rewritten after R2-14 and applied, and A3's amends line in scratch no longer names C3-1.

## Trace: every C3-1 rule of the amendments -> its folded place
- A2 `findings` `about: plan:where_tests` fields `root`, `kind: tests_root|test_form|mock_base`, `value` -> R1-1; amends clause gone (R1-6).
- A3 `from` (findings row, written by `ask.py`), `found_while` enum, never refused, ruling Д -> R1-1, "optional" once; amends clause gone (R1-7).
- A5 `reason`, `kind` enum -> R1-1; amends clause gone (R1-8); Delivers restatement stands (F1).
- A7 `sides` on `tests` and `evidence` -> R1-1; amends (R1-9), Delivers (R1-10 pointer, R1-11), test row (R1-12 -> R1-5) gone; K2 shared.
- A9 clause 1 (`runs` `product_build`, `tests_commit`, `tests_snapshot`, status + `cut`) and clause 2 (`attempt`, `variant`, the `evidence` four fields "never by the role", supplied and `record --build` `stated_build`, undeclared `variant` accepted) -> R1-1, G6.2's count as a pointer to the BUILD RULE (A9 Delivers holds "variant <v> not declared"); both clauses gone (R1-13, R1-14). The dropped "as A4" is a citation; C3-1 K8 keeps "(as A4)".
- A15 "C3-1 expectation field" -> R1-1 "`reference_from` (the rung of A15's ladder)"; clause gone (R1-15). C3-8's "needs `reference_from`" (R6) is the G3.1 need, a different rule.
- A16 `reds` `test_changes` entries; `runs` `tests_snapshot` (one field with A9's) -> R1-1; clauses gone (R1-16).
- A17 `lower_layer` definition, never refused, absent never a debt, view-only -> R1-1; "accepted" half -> K8 (R1-4); amends, Delivers, edges, K2 reduced to the view (R1-17..R1-20); `factory_findings` "(above)" (R1-3).
- A22, A25, A27, A28, A34, A35, A37, A4/A24/A26 -> kept whole, one pointer each in R1-2 (F2). C4-9 -> shared, its rule already in C3-1.
Nothing new: the only words in the folded text that come from neither a card nor an amendment are the draft's listed pointers, plus "reader `dashboard.py`", which A17 names.

## Spot-checks (key phrases, count across the live parts of the scratch tree, positive control: same script finds `code_intended` 2)
1 each: `product_look|automation`, `reading|code_intended`, `tests_root|test_form|mock_base`, `reality: real|substituted|absent`, `covers: [red ids]`, "a value that is no stage or gate id", "the `findings` row an accepting answer was about", "`sides` answer source", "a word outside the rows: both accepted", "never by the role", "the build the material states", "`run_tests.py record --build`", "accepts an undeclared one", "status + `cut`", "`lower_layer: component`", "by the finder's judgment", "takes `reference_from`", "kept as a level word", `red_analysis`. Counts above 1, each read: "from env `FACTORY_ATTEMPT`" 2 and "`stand_state`, `account`, `prep`" 2 (the other is C4-4's own `run_tests.py`/K12 tool lines, unchanged); "`tests_commit`, `tests_snapshot`" 2 (part10, a carry row); `code_intended` 2 (F1).

## Trail
- Read: the dispatch; journal rows of t-9950JGZ in logs/journal/339087cb-...jsonl (Lead return: Q1 (a), Q2 (a), Q3 (a)); the brief whole; the draft whole; main part3 C3-1 whole; main part4 A2, A3, A5 (amends and lines that name C3-1 fields); scratch part4-2 A7, A9, A15, A16, A17, A22 whole; scratch A3/A5 amends; the C3-1 clauses of A25 (part5), A28 (part8), A34/A35 (part10); A27 thin-node lines (part7); C4-9 lines naming C3-1 (part3b); round 1 brief pointer lines; part2b round 1 pointer precedent.
- Ran (scripts under /tmp/claude-0/s/162320899550/scratchpad/t-9950JGZ-crit-1): chk.py, each passage's Old counted in main and New in scratch: R1-1..R1-6 and R1-8..R1-20 Old 1 in main; R1-7 Old 0 in main (rewritten to apply after R2-14), A3's C3-1 clause gone in scratch; every non-empty New present in scratch. dd.py, a token diff of C3-1 main vs scratch: only R1's five changes. cnt.py over ph.txt and ph2.txt: the counts above.
- Not run: refs.py and the apply (the Lead's, reported green, 140/140).

## Re-review r1 (09.12.2026)
subject: the `## Revision r1` block of the R1 draft (R1-1, R1-2 changed) and R4-26 (widened by the Lead); the tree /tmp/claude-0/s/162320899550/scratchpad/fold-2/chk2 (M, then R2 R1 R3 R6 R4 R5), read only.
- draft R1 r1 (C3-1): fit -- F1 closed, F2 closed, 0 blocking findings
- F1: closed. In chk2, C3-1 holds `kind: reading|code_intended|other` with both meaning notes (R1-1). A5's Delivers now reads «`assumptions` rows (fields `reason`, `kind`: C3-1); the document shows them under "Agent's assumptions" (C3-5).», a pointer that restates no rule. The understanding item stands once, in C3-5's `understanding` row as "Agent's assumptions (one line each with its reason; A5)" (R4-2). Counts across the live parts of chk2: `"I read it so"` 1, `reading|code_intended` 1, "one line each with its reason" 1, `code_intended` 2 occurrences on one line, both inside R1-1's one sentence (the enum and its note), part3 only: one home.
- F2: closed. R1-2 in chk2: "the look beyond the requirements (A26); the person's time (A28); the probe ladder (A22); a manual pass's replay (A25, deferred); this card's thin node (A27); the carry tables of A34, A35 and A37 (part10)". No field lists, no build order, and A25 keeps its deferral word. "Read with this schema" counts 1.
- class completeness: the token diff of C3-1 between the first tree (all) and chk2 shows exactly the five r1 changes (the inserted notes; A28, A22 and A25 lists dropped; "built first" dropped). With M applied first, C3-1 is otherwise unchanged. No new sibling.
- seam: the A5 pointer lives in R4-26, so it is R4's critic who judges that passage. My only check here is that its text closes F1.
- probe: none -- spec text gate.
- trail: Read the draft's Revision r1 block and section 2 (R1-1, R1-2); R4 draft R4-26 and R4-2 lines; in chk2: A5 Delivers (part4), C3-1 R1-1 and R1-2 lines, C3-5 `understanding` row (part3); ran a token diff of C3-1 (all vs chk2) and grep -o counts over chk2's `*light-factory-spec*.md` (output above).
