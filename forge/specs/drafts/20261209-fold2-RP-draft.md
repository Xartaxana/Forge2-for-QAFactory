# Fold round 2, reader pass RP: the A4 and A24 readers in the live parts -> A26 (t-9956JGZ, designer draft r0, 09.12.2026, node L-203HOU)

source: the dispatch t-9956JGZ (given, edges, DoD, test, siblings) and the Lead's notes (ids `R7-n`; `amended by:` lines already the Lead's); part6 A26 (merged, working tree of the main checkout, M applied), the stubs A4 (part4) and A24 (part5); forge/specs/drafts/20261209-fold2-M-draft.md sections 1, 3a, 3b, 3c, 3d; forge/specs/reviews/20261209-fold2-M-review.md F6 and Re-review r1; forge/specs/20261209-fold-round2-brief.md (After the apply, reader pass items); forge/specs/20261209-pass3-carries.md item 12 (and 22); the hit list /tmp/claude-0/s/162320899550/scratchpad/tq1-1/rp-hits.txt (43 lines; its command on line 1); the passage form of forge/specs/drafts/20261209-fold2-R6-draft.md; the apply tool /tmp/claude-0/s/162320899550/scratchpad/apply-7/apply2.py (read for its id regex, file hint and Old rules).
handoff: this file, whole. owns: this file only. The Lead applies the 43 passages R7-1..R7-43 (one Old each, no range form) with apply2.py.
designer: forge/specs/drafts/20261209-fold2-RP-draft.md (on the Lead's acceptance)
manifest-skip: readers list attached by the Lead -- none attached; derived by Grep (section 8)
manifest-skip: the scratch apply with apply2.py and `refs.py check` (DoD) -- no shell in this role (environment check is outside this role's tools -- a tier with Bash is needed); the Lead runs both
No shell: every count is a Grep over the working tree of the main checkout /home/user/Forge2-for-QAFactory; that the working tree equals HEAD 3738cf4 is not measured (estimate, not verified). The A4 and A24 stubs and M's merged A26 are present in it (read).
Hit references: `h<n>` = line n of the hit list (line 1 is its command, so hits are h2..h43).

## 1. Scope, variety, invariants, checks
- Text pointers only, in the live parts: part2b, part3, part4, part4-2, part4-3, part5, part6, part7, part8, part10 and the frame. Each A4 or A24 named as the home of a rule now standing in A26 becomes A26; in a list already naming A26 the A4/A24 id leaves; a part's own record of what that part did at the time stays (judged per line, reason in the table). Carry 12: part6 section 1's three `tried` mentions leave (R7-28..R7-30). No heading, no `amended by:` line, no stub, no card body of A26, no carry-table row's meaning, no board or ledger.
- variety: none -- pointer edits; no language, project, harness or case gains or loses a road.
- factory/RULES.md headings touched: none; no `factory/` file is written (Grep -i `\bA(4|24|26)\b` over factory/: 0; positive control of the same shape `(?i)\bamend\b|\bP\d+\b`: factory/RULES.md 14).
- checks altered: none in meaning. R7-28..R7-30 delete part6 section 1's record of the `--tried` refusal, which already left A26 under M Q2 (a) (ruled; carry 12, D-57HOU). The deleted table row was data/presence, owner code (C3-1 `record.py`); the presence check that stays (`nothing_beyond` with its reason, `needs: reason`) is listed in part5's checks table row, repointed to A26 by R7-25. No check gains a more consequential role, so no direction-of-error statement is owed.
- project differs / free agent: not a factory node (spec pointers); no card's answers change.
- nothing new: every New is its Old with A4/A24 replaced or dropped, except R7-31 (one "merged into A26" note replacing part6 section 5's A24 entry), R7-29 ("with its reason" for "with `tried`", A26 EXIT (1)'s words) and R7-34 (two A26 labels for the A4 part of a range).

## 2. Passages
Form: **R7-n** <part>, <card or section> (hit). Old: «...» New: «...». `New: «»` deletes the Old. Parts by apply2.py's file hint (the first `part<k>` in the head; `frame` for the frame spec).

### 2a. part2b (C2-1, C2-3, C2-4)
**R7-1** part2b, C2-1 How checked, X1's line (h2; the leave filter stands in A26's amends, frame 2b). Old: «with their filters, A24)» New: «with their filters, A26)»

**R7-2** part2b, C2-1 statement map head, the `amend:` id source (h3; A4's page rules now end `(amend:A26)`, M's Architect rule 12:41). Old: «carries the page rules of A4, A7, A8, A10, A15, A16):» New: «carries the page rules of A7, A8, A10, A15, A16, A26):»

**R7-3** part2b, C2-3 page rules in their own cards (h7; list already naming A26). Old: «(A4 with A24 and A26: `check-selection`, `automate`)» New: «(A26: `check-selection`, `automate`)»

**R7-4** part2b, C2-4 page rules in their own cards (h8; list already naming A26). Old: «(A4 with A24 and A26: `exploration`» New: «(A26: `exploration`»

### 2b. part3
**R7-5** part3, C3-1 keys K8 (h9; the guard at exit, not mid-stage, stands in A26). Old: «no mid-stage refusal (as A4)» New: «no mid-stage refusal (as A26)»

### 2c. part4 (section 1, A3)
**R7-6** part4, section 1, AR touched, AR-2 (h18; the guard's rule home). Old: «debts only at exit: A4 makes no `record.py add` refusal)» New: «debts only at exit: A26 makes no `record.py add` refusal)»

**R7-7** part4, section 1, owners, G3.1 `needs` (h19; the G3.1 row stands in A26). Old: «(`answered_ref`, A4)» New: «(`answered_ref`, A26)»

**R7-8** part4, A3 edges (h20; NOT ONLY WHAT FAILED and QUESTIONS stand in A26). Old: «no requirement row before the answer (A4)» New: «no requirement row before the answer (A26)»

### 2d. part4-2
**R7-9** part4-2, A7 keys K2 (h10; the guard's rule home). Old: «(no mid-stage refusal, as A4)» New: «(no mid-stage refusal, as A26)»

### 2e. part4-3 (A36; section 4 index)
**R7-10** part4-3, A36 Delivers (h11; `bug_or_not` section `beyond` stands in A26 QUESTIONS). Old: «(`bug_or_not` section `beyond`, A4)» New: «(`bug_or_not` section `beyond`, A26)»

**R7-11** part4-3, A36 edges (h12; non-blocking beyond questions, A26). Old: «(non-blocking, A4)» New: «(non-blocking, A26)»

**R7-12** part4-3, section 4 index, entry frame 3 (h13; the dispatch's edge "index A4 entries -> A26", fork Q1; A26 placed in number order). Old: «3 <- A3 (G6.4), A4 (G3.1 `needs`), A6 (D4), A7 (G4.6), A8 (G3.5), A9 (G6.2 reading), A16 (G5.4), A23 (G4.1);» New: «3 <- A3 (G6.4), A6 (D4), A7 (G4.6), A8 (G3.5), A9 (G6.2 reading), A16 (G5.4), A23 (G4.1), A26 (G3.1 `needs`);»

**R7-13** part4-3, section 4 index, entry C2-3 (h14; Q1). Old: «C2-3 <- A4, A7, A8, A15;» New: «C2-3 <- A7, A8, A15, A26;»

**R7-14** part4-3, section 4 index, entry C2-4 (h14; Q1). Old: «C2-4 <- A4, A7;» New: «C2-4 <- A7, A26;»

**R7-15** part4-3, section 4 index, entry C3-1 (h14; Q1). Old: «C3-1 <- A4, A7, A22;» New: «C3-1 <- A7, A22, A26;»

**R7-16** part4-3, section 4 index, entry C3-2 (h15; Q1). Old: «C3-2 <- A4, A10, A36;» New: «C3-2 <- A10, A26, A36;»

**R7-17** part4-3, section 4 index, entry C3-3 (h15; Q1). Old: «C3-3 <- A4, A23, A36 (» New: «C3-3 <- A23, A26, A36 (»

**R7-18** part4-3, section 4 index, entry C3-5 (h16; Q1). Old: «C3-5 <- A4, A7, A22, A36;» New: «C3-5 <- A7, A22, A26, A36;»

**R7-19** part4-3, section 4 index, entry C3-8 (h16; Q1; the brief's reader pass item "A4 out of the part4-3 index"). Old: «C3-8 <- A4, F73;» New: «C3-8 <- A26, F73;»

**R7-20** part4-3, section 4 index, entry C4-3, the range (sibling S1: "A3-A6" holds A4, whose `bug_or_not` sections stand in A26's amends; Q1). Old: «<- A1, A3-A6; C4-4» New: «<- A1, A3, A5, A6, A26; C4-4»

**R7-21** part4-3, section 4 index, further entries, C4-3 (h17; Q1). Old: «C4-3 <- A4 (`ask.py answer` writes the requirement row)» New: «C4-3 <- A26 (`ask.py answer` writes the requirement row)»

### 2f. part5 (section 1)
**R7-22** part5, section 1, frame invariants, AR-10 (h22; the leave filter and look line stand in A26 amends and STAGE 2). Old: «(A24's leave filter and look line,» New: «(A26's leave filter and look line,»

**R7-23** part5, section 1, frame invariants, AR-29 (h23; STAGE 2 EXIT's presence check). Old: «(A24: a beyond record exists;» New: «(A26: a beyond record exists;»

**R7-24** part5, section 1, gate rows (h24; the X1 leave filter stands in A26). Old: «this part adds none -- A24 uses X1 with a leave filter» New: «this part adds none -- A26 uses X1 with a leave filter»

**R7-25** part5, section 1, checks table, the `product` row's card (h25; the check stands in A26 STAGE 2 EXIT). Old: «a goal row never counts (X1, filtered leave) | A24 |» New: «a goal row never counts (X1, filtered leave) | A26 |»

**R7-26** part5, section 1, checks table, the `--launch explore` row's card (h26; A26's C3-3 clause). Old: «| `--launch explore` only at `reds` | A24 |» New: «| `--launch explore` only at `reds` | A26 |»

**R7-27** part5, section 1, variety walk (h27; the stage-2 look stands in A26 STAGE 2). Old: «(A24 moves a look inside a stage;» New: «(A26 moves a look inside a stage;»

### 2g. part6 (section 1: carry 12; sections 5, 6)
**R7-28** part6, section 1, frame invariants, AR-29 (carry 12, F6: tried never required, D-57HOU). Old: «AR-29 code judges presence, never meaning (a `tried` entry exists, a place has an answer,» New: «AR-29 code judges presence, never meaning (a place has an answer,»

**R7-29** part6, section 1, frame invariants, AR-23 (carry 12, F6). Old: «AR-23 empty is a row (`nothing_beyond` with `tried`)» New: «AR-23 empty is a row (`nothing_beyond` with its reason)»

**R7-30** part6, section 1, checks table, the `tried` row (carry 12, F6; the row and its line end leave). Old: «| `nothing_beyond` carries at least one `tried` entry | A26 (C3-1 `record.py`) | data | presence |
» New: «| `nothing_beyond` carries its reason | A26 (C3-1 `record.py`) | data | presence |
»

**R7-31** part6, section 5, the A24 entry (h36; a historical record of this part, so one merged note; it also carries the stale `--tried` and "the same words land in" a fix round that the merge replaced, F6). Old: «A24 (context line, `--tried`; F114 changes "not done at stage 5" to a debt; the filter's empty outcome scoped to the exiting stage, K3, the `nothing_beyond` edge, the cut close line -- the same words land in part 5's own fix round)» New: «A24 (merged into A26 above; with it A26 amends A1 (`explore` row at `reds` only), A12 (tools row), frame 2b (one leave filter), frame 3 X1 and G3.1 readings)»

**R7-32** part6, section 6, the readers line of the cards amended by pointer (h37; A26 no longer amends A24, whose text it now holds). Old: «- part 5 (A24) and part 8 (A28 (d)): amended by pointer here; their own fix rounds write the text in place» New: «- part 8 (A28 (d)): amended by pointer here; its own fix round writes the text in place»

### 2h. part7 (A27)
**R7-33** part7, A27 Delivers, thin-pass leaves (h38; list already naming A26). Old: «`delivery`; A24's and A26's filtered leaves wait)» New: «`delivery`; A26's filtered leaves wait)»

**R7-34** part7, A27 portions, `portion:person` (sibling S2: "A3-A5" holds A4; its person-facing rules stand in A26 under these two labels). Old: «test_plan documents, A3-A5;» New: «test_plan documents, A3, A5, A26 (QUESTIONS BEYOND THE REQUIREMENTS, NOT ONLY WHAT FAILED);»

**R7-35** part7, A27 portions, `portion:product` (h39; list already naming A26). Old: «G2.1, G2.2, A24 and A26 filtered leaves;» New: «G2.1, G2.2, A26 filtered leaves;»

### 2i. part8 (A28)
**R7-36** part8, A28 Delivers, non-blocking questions (h40; `beyond` and `proposed_tests` sections stand in A26). Old: «(A3, A4; a section `unclear`» New: «(A3, A26; a section `unclear`»

**R7-37** part8, A28 Delivers, a suspicion (h41). Old: «a `bug_or_not` section `beyond` (A4)» New: «a `bug_or_not` section `beyond` (A26)»

**R7-38** part8, A28 deps (h42; list already naming A26). Old: «A1, A3, A4, A21, A26 (X4:» New: «A1, A3, A21, A26 (X4:»

**R7-39** part8, A28 edges, a silent requirement (h43). Old: «no breach, `asked` (A4)» New: «no breach, `asked` (A26)»

### 2j. part10 (A31, A32)
**R7-40** part10, A31, the `asked` answer (h33; list already naming A26). Old: «(`bug_or_not` section `beyond`, A4, A26 ANSWERS)» New: «(`bug_or_not` section `beyond`, A26 ANSWERS)»

**R7-41** part10, A31, before and now as a finding (h34). Old: «(A4 `beyond`)» New: «(A26 `beyond`)»

**R7-42** part10, A32 carry table row L5 (h35; the brief's reader pass item "L5 (C3-8, A4) -> A26"). Old: «(C3-8, A4)» New: «(C3-8, A26)»

### 2k. frame
**R7-43** frame, section 3, the line on gate rows amended by pointer (h32; X1 and X4 readings stand in A26's amends; a list already naming A26; see section 7 item 3). Old: «X1 by A24; X2, X6 by A36; X4 by A24, A26, A28, A36;» New: «X1 by A26; X2, X6 by A36; X4 by A26, A28, A36;»

## 3. Hit table (every hit line judged)
| hit | where | judgment |
|---|---|---|
| h2 | part2b C2-1 How checked | R7-1 |
| h3 | part2b C2-1 map head (`amend:` id source) | R7-2 |
| h4 | part2b map, requirements: refs:A4, slices:A4 | stays: `refs:`/`slices:` ids are rows of the recon references (A1-A38) and role slices (A1-A27) documents, as the map head defines; not cards |
| h5 | part2b map, questions: refs:A24 | stays: as h4 |
| h6 | part2b map, levels: slices:A24 | stays: as h4 |
| h7 | part2b C2-3 | R7-3 |
| h8 | part2b C2-4 | R7-4 |
| h9 | part3 C3-1 K8 | R7-5 |
| h10 | part4-2 A7 K2 | R7-9 |
| h11 | part4-3 A36 Delivers | R7-10 |
| h12 | part4-3 A36 edges | R7-11 |
| h13 | part4-3 index, frame 3 | R7-12 |
| h14 | part4-3 index, C2-3, C2-4, C3-1 | R7-13, R7-14, R7-15 |
| h15 | part4-3 index, C3-2, C3-3 | R7-16, R7-17 |
| h16 | part4-3 index, C3-5, C3-8 | R7-18, R7-19 |
| h17 | part4-3 index, further entries C4-3 | R7-21 |
| h18 | part4 section 1, AR-2 | R7-6 |
| h19 | part4 section 1, owners G3.1 | R7-7 |
| h20 | part4 A3 edges | R7-8 |
| h21 | part5 section 1 "Adds: A24 (...)" | stays: the part's own record of what it added; the stub A24 already reads "merged into A26 (part 6)", so no second note |
| h22 | part5 section 1, AR-10 | R7-22 |
| h23 | part5 section 1, AR-29 | R7-23 |
| h24 | part5 section 1, gate rows | R7-24 |
| h25 | part5 checks table, `product` row | R7-25 |
| h26 | part5 checks table, `--launch explore` row | R7-26 |
| h27 | part5 variety walk | R7-27 |
| h28 | part5 A25 amends "`amend:` ids valid only for A1-A24" | stays: an id range inside the deferred A25's own amends, not card A24; carry 22 rewrites it at A25's own round |
| h29 | part5 section 5 "A4 (Delivers line)" | stays: the part's record of the target A24 changed; both are merged into A26, so "A26" there would make A26 amend itself |
| h30 | part5 section 6 "changes here (A24, A25)" | stays: a "changes here" line (the dispatch's own example of a historical record) |
| h31 | part5 section 6 "stale after A24" | stays: the part's reader note of what its card made stale (history, same kind as h30) |
| h32 | frame, gate rows amended by pointer | R7-43 |
| h33 | part10 A31 | R7-40 |
| h34 | part10 A31 | R7-41 |
| h35 | part10 A32 L5 | R7-42 |
| h36 | part6 section 5, A24 entry | R7-31 (the line keeps "A24 (merged into A26 above)": a stay line in the test count) |
| h37 | part6 section 6, readers | R7-32 |
| h38 | part7 A27 leaves | R7-33 |
| h39 | part7 A27 `portion:product` | R7-35 (the same line's "A3-A5": R7-34, S2) |
| h40 | part8 A28 | R7-36 |
| h41 | part8 A28 | R7-37 |
| h42 | part8 A28 deps | R7-38 |
| h43 | part8 A28 edges | R7-39 |

## 4. Siblings and lines outside the hit list
Grep `\bA(4|24)\b` (case-sensitive) over `forge/specs/2026112*-spec*.md`: 42 lines in 12 files before apply (the hit list's 42 hit lines map onto 37 distinct lines; the rest below). Ranges: Grep `\bA\d+ ?(-|\.\.|–) ?A\d+\b` over the same files, 19 hits; those spanning 4 or 24 are listed. Case-insensitive `\ba ?(4|24)\b`: one file more, part3b.
| id | where | judgment |
|---|---|---|
| S1 | part4-3 index, C4-3 "<- A1, A3-A6" | R7-20 (A4 inside the range) |
| S2 | part7 A27 `portion:person` "A3-A5" | R7-34 (A4 inside the range) |
| S3 | part2b C2-1 edge "A1-A35" (`amend:` ids valid) | stays: the id range C2-1 accepts; A26 is inside it |
| S4 | part4 section 1 "Adds cards A1-A21" | stays: the part's own record (history) |
| S5 | part10 A31 amends "A1-A26" -> "A1-A35"; part8 A28 "A1-A26" -> "A1-A30" | stays: carry 22, each card's own round; not A4/A24 |
| S6 | part2b C2-6 edges `fp:A4`; part9 B-row `fr:A4` | stays: old-forge rule ids (non-goal); counted by the test grep |
| S7 | part4 A4 stub heading and its line "amended by: A24"; part5 A24 stub heading | stays: the stubs (non-goal; the Lead's pass drops their `amended by:` lines, M 3a); counted by the test grep |
| S8 | part3b C4-12 onboarding table "a24", "a4" (lowercase) | stays: ids of the onboarding sources list (a/b/d), not cards; not counted by the case-sensitive test grep |
| S9 | part6 section 1 AR-29 and AR-23 `tried`; checks row `tried` | R7-28, R7-29, R7-30 (carry 12) |
| S10 | part6 section 5 C3-1 "(... `nothing_beyond` `tried`)" | stays: C3-1 still gains the optional `tried` list (stored when given, D-57HOU); no refusal named |
| S11 | part6 section 1 checks row "the answer is true; the tried list is honest" | stays: a judgment check of the list when given |
| S12 | part6 head, Intent: "a nothing-found with the list of what was tried" | fork Q2 (no passage) |

Multi-line forms: no card id is split across lines in these files (every hit above is a whole token on one line); "A4 with" 2 hits (h7, h8 only); `A(4|24)('s)? (K\d+|[A-Z]{3,})` 0 hits (positive control `A26 (K\d+|[A-Z]{3,})` 15 hits in 4 files), so no A4/A24 key or label citation stands in the live parts and the key map M 3a concerns only the carry ledgers (the Lead's).

## 5. Test expectation and Old uniqueness
After the scratch apply, `grep -cE '\bA(4|24)\b'` over the live parts (the hit list's glob) is expected to count 14 lines: part2b 4 (h4, h5, h6; S6 `fp:A4`), part4 2 (S7 A4 stub heading and its `amended by:` line), part5 6 (h21, h28, h29, h30, h31; S7 A24 stub heading), part6 1 (h36 after R7-31), part9 1 (S6 `fr:A4`); every other part 0. Each of the 14 is a stays line of sections 3-4.
Each Old was copied from a Grep `-o` of its target file and counts 1 there (Grep `-o` per file, all 43). Shared lines, disjoint Olds, order free: part5 section 1 (R7-22, R7-23, R7-24); part4-3 index (R7-12..R7-20); part6 frame invariants (R7-28, R7-29); part7 portions (R7-34, R7-35). R7-30's Old ends with the row's line end. Key phrases after apply (expected): "`tried` entry" 0 in part6; "with their filters, A26)" 1; "A26 (G3.1 `needs`)" 1 in part4-3; "A24 (merged into A26 above)" 1.

## 6. Forks
- Q1 part4-3 section 4 index (R7-12..R7-21): (a) A4 -> A26, as the dispatch's edge says -- drafted, recommended: the index answers "which card's amends change target X"; A4's stub has no amends and A26's amends hold each of these clauses (frame 3 G3.1, C2-3, C2-4, C3-1, C3-2, C3-3, C3-5, C3-8, C4-3); (b) A4 leaves, no A26 (the brief: "A4 leaves with M", "A4 out of the part4-3 index"): the index stays the part 4 family's own, and C4-3's range becomes "A1, A3, A5, A6"; each New above then drops "A26"; cost: a target's builder finds A26 only through its `amended by:` line; (c) the entries stay as history (the index is part 4's own record): 10 stays lines more in the test count. Not decided here.
- Q2 part6 head Intent "(... at exit only what makes the outcome checkable: a nothing-found with the list of what was tried, an answer for every place the analyst opened) -> A26" (S12; a carry 12 sibling outside the dispatch's three): (a) reword to "a nothing-found with its reason (what was tried when given)", A26's heading words after M-3 -- recommended: D-57HOU and carry 12 make tried optional everywhere; (b) leave it: the Intent "wins over every earlier text" and is not verbatim owner words (no «»), so its wording is the Lead's call. No passage drafted (an Intent sentence is above the cards).
- Not raised: the page-rule id fork of the edges. `refs:A24`, `slices:A24`, `refs:A4`, `slices:A4` are ids of the recon documents, not cards, so no page row changes id. The `amend:` id source changes A4 -> A26 only by M-5 (the Architect 12:41, "A4 and A24 leave as keys"), inside C2-1's accepted range "A1-A35 and A37", and no page is built (factory/: 0 hits, control above).

## 7. Contradictions and notes (brief vs repo vs dispatch)
1. Brief vs dispatch on the part4-3 index: "A4 leaves with M" / "A4 out of the part4-3 index" against "the part4-3 index line A4 entries -> A26" (Q1).
2. The Lead's note says the `amended by:` lines are rewritten; the A4 stub still reads "amended by: A24" and the A24 stub "amended by: A26" (M 3a: the Lead's pass drops them). Not touched (non-goal); counted in section 5.
3. R7-43's frame line ("Gate rows amended by pointer: ...") is an amended-by line for gate rows, not a card's `amended by:` line, and still names A24. Drafted; withdraw R7-43 if the Lead's rewrite covers it.
4. The hit list excluded the stubs and `fr:`/`fp:` ids by hand, but the dispatch's test grep counts them; section 5 includes them.
5. The hit list's `grep -o` with context swallows neighbouring ids into one fragment (h14-h16 hold 7 of part4-3's index entries); every id on those lines is judged.

## 8. Readers of the touched files
Touched: the live parts named in section 1 (non-heading lines only). Grep -i `light-factory-spec(-part(2b|3|4|4-2|4-3|5|6|7|8|10))?\.md` over forge/ less forge/specs/: 280 hits in 86 files -- forge/board/plan.json 57 (file names, unchanged), forge/refs.json 7 (file names, unchanged), forge/owner-words.yaml 12 (RECORDS), forge/archive/ the rest (history, unchanged). The same pattern over factory/, .claude/, measure/tools/, .github/, CLAUDE.md, AGENTS.md: 0 (positive control, same glob: `(?i)designer` 24 hits in 4 files). This is the readers-search of critic.md over dispatch.py READER_ROOTS less RECORDS. forge/tools/: `(?i)\bA(4|24)\b` 0 (control `(?i)\bA(1|3)\b`: carry.py 1): no code reads A4/A24 as a constant.
- forge/tools/refs.py (job refs; scans forge/specs/*.md: card headings, line references, plan keys): unchanged; no heading changes, and no New holds a file:line reference or a plan key.
- forge/tools/carry.py (`card_once` on headings; ledger proofs `A4 K<n>`, `A24 K<n>`): unchanged here; the ledgers' repoint by M 3a's key map is the Lead's.
- apply2.py (bases are these files): unchanged.
- forge/specs/20261126-forge2-amended-by-map.md (37 lines name A4/A24): unchanged here, the Lead's amended-by rewrite.
- builders of the cards whose lines change (C2-1, C2-3, C2-4, C3-1, A3, A7, A36, A27, A28, A31, A32, frame readers): each pointer now names A26 directly, one hop fewer; no rule text changes.
- sibling drafts of round 2: M and R1..R6 are applied (brief); none writes these lines now.

## 9. Small choices closed
- part5: rule-home mentions in section 1 (invariants, checks table card column, variety walk) -> A26 (a builder follows them to the rule); the part's own history (Adds, section 5 target list, section 6 "changes here" and "stale after") stays. part4 section 1 is treated the same way (R7-6, R7-7).
- The part4-3 index lists keep number order (A26 after A23/A22, before A36; before F73).
- R7-4 keeps "A26's new `deep-look` page" further on the line (minimal edit).
- R7-28 only deletes; R7-29 writes "with its reason" (A26 EXIT (1): "`nothing_beyond` carries its reason"), not a bare "(`nothing_beyond`)".
- R7-30 deletes the row and does not add a "reason" row: the reason check is part5's row (A26 after R7-25).
- R7-31: one note, "A24 (merged into A26 above)", not a deletion: the dispatch allows stays or one note for a historical record; the note drops the stale `--tried`.
- R7-32 drops part 5 from the readers line: A26 no longer amends A24 (A26's amends name no A24; Grep part6 `\bA24\b`: 2 lines, both here).
- R7-34 names A26 by its two labels, not whole: the person portion holds A4's questions, not A26's stage-5 look.
- Hit references are the hit list's line numbers, as the dispatch asks; part lines are named by card and section (CLAUDE.md, refer by key).

## 10. Trail
- Read: CLAUDE.md (system context); the dispatch and notes; the hit list whole; apply2.py whole; the R6 draft whole (form); M draft sections 1, 3a-3d, r1 block; M review F6, Re-review r1; round 2 brief whole; pass3 carries list; part2b head and C2-1; part4 section 1, A1-A5 head (A4 stub); part4-3 A36 and section 4; part5 section 1, A24 stub, A25 head, sections 5-6; part6 head, section 1, A26 amends and Delivers, sections 5-6; refs.py `check`; dispatch.py READER_ROOTS, RECORDS; refs.json scan globs.
- Greps (each with its control): `\bA(4|24)\b` live parts, count and `-o` (42 lines; the hits are their own control); `-i \ba ?(4|24)\b` (44, part3b lowercase); ranges (19); `A(4|24)('s)? (K\d+|[A-Z]{3,})` 0 vs `A26 (...)` 15; `tried` in part6 and `nothing_beyond.*tried` across the parts; A26 labels in part6; every Old (`-o`, 1 each); readers (section 8); factory/ and forge/tools/ with controls; `\bA(4|24)\b` in RULES.md, factory-design.md, PRINCIPLES.md (0) and the amended-by map (37).
- similar (not this draft's zone, for the Lead): the amended-by map, forge/board/plan.json rows A4/A24, and the carry ledgers by M 3a; A26 STAGE 2's `product` context line shows `--tried "<a look>"...` in its example command with no "when given" (M-54/M-55 marked only the `reds` and explore lines; A26 text, M's zone).

## Lead r1 (t-9956JGZ resubmission, the Lead edits; Q1 and Q2 ruled 09.12.2026)
- Q1 -> (a), as drafted: the part4-3 index entries A4 -> A26 (the index names where each target changed; A26 holds A4's changes now).
- Q2 -> reword, passage R7-44 below (carry 12 sibling S12; the words of A26's heading).

**R7-44** part6, head Intent (S12; carry 12, D-57HOU). Old: «a nothing-found with the list of what was tried, an answer» New: «a nothing-found with its reason (what was tried when given), an answer»

## Lead r2 (critic forge/specs/reviews/20261209-fold2-RP-review.md F1-F4 taken as written)
- F3: R7-30 keeps a row for the reason check (the first option). F2: R7-31 names A24's other targets; R7-46, R7-47 below. F1: R7-45. F4: R7-48, R7-49.

**R7-45** part6, A26 STAGE 2 `context.py` line at `product` (critic F1). Old: «--reason "<why>" --tried "<a look>"...`".» New: «--reason "<why>"`, what was tried as `--tried "<a look>"...` when given".»

**R7-46** part4-3 section 4 index, C4-1 (critic F2). Old: «approval writes knowledge; new-requirements ask) <- A1, A2, A3, A5, A12, A14, A19, A36;» New: «approval writes knowledge; new-requirements ask; the plan-stop move) <- A1, A2, A3, A5, A12, A14, A19, A26, A36;»

**R7-47** part6 section 5, the C-card bullet (critic F2 same class; carry 12). Old: «- C3-1 (`outcome` + `open`, `bug`; fields `bug`, `seen`; `nothing_beyond` `tried`); C3-2 (craft sets, `reds` filter, context); C3-3 (X4, `no_unresolved`, `flaky` needs); C3-5 (facts list and default-form item "Looked at beyond the requirements"); C4-1 (explore X4);» New: «- C3-1 (`outcome` + `open`, `bug`; fields `bug`, `seen`; `nothing_beyond` with its reason); C3-2 (craft sets, `reds` filter, context); C3-3 (X4, `no_unresolved`, `flaky` needs); C3-5 (facts list and default-form item "Looked at beyond the requirements"); C3-8 (`common_logic` dropped, `person_word` `needs`); C4-1 (explore X4; the plan-stop move); C4-3 (`bug_or_not` sections `beyond`, `proposed_tests`; `ask.py answer` writes the requirement row);»

**R7-48** part4, stub `amended by:` line (critic F4; M 3a). Old: «### A4 Looks beyond the requirements
- amended by: A24 (cards whose `amends:` line names this card; read them with it)
» New: «### A4 Looks beyond the requirements
»

**R7-49** part5, stub `amended by:` line (critic F4; M 3a). Old: «### A24 The look beyond the requirements: stage 2's own work, the stage-5 launch kept
- amended by: A26 (cards whose `amends:` line names this card; read them with it)
» New: «### A24 The look beyond the requirements: stage 2's own work, the stage-5 launch kept
»
