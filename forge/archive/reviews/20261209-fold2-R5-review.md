# Review: fold round 2, group R5 (C3-4, C3-6) -- critic t-9954JGZ, 09.12.2026

subject: forge/specs/drafts/20261209-fold2-R5-draft.md (R5-1..R5-19), as applied in the scratch tree /tmp/claude-0/s/162320899550/scratchpad/fold-2/all (order R2 R1 R3 R6 R4 R5). Lead's rulings: journal return of t-9954JGZ (Q1 pointer as drafted; Q2 A9's wording; Q3 A29 clause stays whole; Q4 A30 leaves C3-6's line).

## Verdict lines
- R5-1 (C3-4 pointer line): fit -- names `hunks` (A8) and the place listing / story-created function (A2), no rule restated; Q1 kept.
- R5-2 (C3-6 `repositories`): fit_with_fixes -- A2's clause folded whole, but one rule now stands twice in the row (F3).
- R5-3 (C3-6 `stand`): fit -- every part of A9's `variants` clause traced (spot-check 2); Q2 kept ("build-identity command" in both cells); A29 kept as pointer ("as A29 says", "A29 fields"), Q3 kept.
- R5-4 (sentence under the table): fit -- A1, A7, A8 columns and A7's default/absent_means land once; rewording keeps the same three rows.
- R5-5 (K6): fit -- A6's key moved verbatim; K1-K12 kept, so A27's row "C3-6 knowledge | whole; K1-K12" holds (count 1, part7).
- R5-6 (A26 pointer): fit -- the brief's pointer form, once in C3-6.
- R5-7 (C3-6 test): fit_with_fixes -- both rows moved, no duplicate row; the doc_language row lost its reason carrier (F4).
- R5-8, R5-9, R5-11, R5-13, R5-14, R5-16, R5-17, R5-19: fit -- each removed clause has its rule in C3-6 (section "Rule trace").
- R5-10 (A6 clause): fit as a passage -- but the same rule still stands in A6 Delivers (F1).
- R5-12, R5-15 (test rows removed): fit -- R5-15 applies after R1-12 as the Lead rewrote it (A7 test line in scratch ends "facts row real/mock | mocks plan").
- R5-18 (A9 clause 1): fit as a passage -- but "default 30" still stands in A9 edges (F2).
- A6 Delivers (no passage): blocker -- two homes of `doc_language`'s `asked_when`/`source_must_be` (F1).
- A9 edges (no passage): blocker -- two homes of `build_identity_timeout_s` default and source (F2).
- Lead's rulings kept: fit -- Q1 (R5-1), Q2 (R5-3), Q3 (A29's "C3-6/A9 key `stand`" clause count 1 in part8, untouched), Q4 (no passage touches A30 or any `amended by:` line).
- one road: fit -- rules move between cards; no language, project or harness gains a branch or exclusion.
- factory node: fit -- C3-4's and C3-6's `project differs:` and `free agent:` answers unchanged; each amendment keeps its own.
- VARIETY: none -- no unknown-value handling changes; no block, default or hand-off added.
- DUPLICATION AND CONSISTENCY: F1, F2, F3 (each a rule standing twice after the apply).
- CODE QUALITY: none found: text-only draft, no code, no script.
- tests: fit -- C3-6's test table gains A6's case inside its existing person-only row and A7's row once; the A6 and A7 originals leave (R5-12, R5-15); no duplicate row (grep "F75 yes under a waived" 0, "F75's yes under a waived G3.P" 1).
- architecture: none touched -- no AR-n, producer or reader changes (keys, K numbering and readers kept).
- class completeness: walked every remaining sentence of A1, A2, A6, A7, A8, A9 that names a C3-6 key (Delivers, edges, project differs, keys, test). Sentences that are the amendment's own procedure stay (A1 Raise "key `caps` with `--source answer`"; A2 X5's `test_form` match and F71 approval move; A7 "The approval move writes the key"; A8 "`change_ref` (its row: C3-6): found by the performer"; A9 edge "key `stand` absent -> the `product` performer ... sets address and commands `found:<how>`; account ... only by the person's answer"). Each card's `project differs:` restatement is that card's required answer. Two pure row restatements remain: F1, F2.
- probe: none -- draft gate: text passages only, no new behaviour to mutate.
- verdict: blocker (2 blocking findings: F1, F2); failure_class: capability (the draft judged A6's sentence as D4's words, which it is not, and did not walk A9 edges for the R5-18 values).

## Findings
F1 (blocking) part4, A6 `- Delivers:` first sentence: "repository documents English by default even when the person chats in another language; onboarding never asks; `knowledge.py set doc_language` only with `--source answer:<qid>` (A10)." After R5-10 removes the A6 clause "C3-6 `doc_language`: `asked_when: never` kept, `source_must_be: person` (A10)" because C3-6's row holds it (`doc_language | en | English, printed (F4) | never | person (A6, owner 25.11)`), this sentence still states the same two rules: "onboarding never asks" = `asked_when: never`; "only with `--source answer:<qid>` (A10)" = `source_must_be: person`. Scenario: a later edit of the row (for example `asked_when` becomes "first document") leaves A6 saying "never asks" -- the drift the fold exists to stop. Draft section 3 says A6's Delivers is "A6's words about its gate D4"; this sentence names onboarding and `knowledge.py set`, not D4. The key-phrase test cannot catch it because the wording differs. That makes this a dispatch edge "a folded sentence whose amendment sentence ... still stands". Fix: one passage in A6 Delivers dropping "onboarding never asks; `knowledge.py set doc_language` only with `--source answer:<qid>` (A10)" and keeping the language rule with a pointer, for example "...even when the person chats in another language (key `doc_language`, C3-6)". The sentence concerns only C3-6's key, so it is R5's zone. The wording is the designer's.

F2 (blocking) part4-2, A9 `- edges:`: "the build command over `build_identity_timeout_s` (default 30; the project's practice or the person's word replaces it, ruling К) -> `unmeasured: timeout`". R5-18 removes "`build_identity_timeout_s` default 30: `source_must_be: any`" from A9's clause because C3-6's row holds it ("`build_identity_timeout_s` (default 30)", source `any`). The asked_when column definition already says that a person's word or a found practice replaces the value. The parenthesis keeps the default and the source rule in A9. Key phrase "default 30" over the live parts after the apply: part3 1, part4-2 1 = 2. That is the DoD test failing for a rule of a removed clause. Fix: the parenthesis becomes a pointer, "(C3-6)". If the Lead counts an edge sentence as A9's own text, the parenthesis alone still names only C3-6's key.

F3 (not blocking, fix this round) part3, C3-6 row `repositories` (R5-2): the key cell says the `test_form` globs are "proposed in "Where tests go"", and the asked_when cell (R5-2 extended it) says "tests roots and each `test_form`: found and proposed in the test plan, written by the approval move". The proposing rule stands twice in one row. Fix: drop ", proposed in "Where tests go"" from the key cell, or move the section name into the asked_when cell ("proposed in the test plan's "Where tests go"").

F4 (not blocking) part3, C3-6 `- test:` first row (R5-7, with R5-12): A6's row moved without its reason. It stays in A6 on the row left behind ("| owner 20:50 Q3"). C3-6's row reasons name "A10, ..., ruling Г" and nothing points to A6 or the owner's word. Round-1 rule: a cited id is the reason and stays. Fix: add "A6" (or "owner 20:50 Q3") to that row's reason cell, as R5-7 did with "A7 K5" for A7's row.

## Rule trace (each amendment rule -> folded place)
- A1 "new key `caps`: `source_must_be: person`, `since: 1`, ... A10" -> C3-6 "`caps` (A1, person)" under "gain `source_must_be`, `since: 1`"; the source column header names A10. Removed R5-8.
- A2 "project root stays readable; per `product` root optional `test_form`: globs the `plan` performer found, proposed in Where tests go, written by the approval move; person, A10; ruling Г" -> C3-6 `repositories`: key cell, asked_when cell "(A10 `sets_keys`)", source "person (via approval or answer)". Removed R5-9.
- A6 clause -> row already held it (R5-10); K-new -> K6 (R5-5/R5-11); test row -> C3-6 test (R5-7/R5-12); still in A6 Delivers (F1).
- A7 clause and Delivers columns (person, `sets_keys` road, A10, `since: 1`, default none, absent_means "no base") -> R5-4; base form stays in A7 (R5-14); test row -> R5-7 (reason "A7 K5" = A7 K5 "her yes writes it", checked).
- A8 "C3-6 key `change_ref`" and "(C3-6 row: any, `since: 1`, reader `world.py hunks`)" -> R5-4. Removed R5-16, R5-17.
- A9 clause 1 (address, liveness, build-identity, timeout default 30: any; account, secret_names: person, A10 list (3); `since: 1`) -> already in C3-6's `stand` row. Removed R5-18; "default 30" still in edges (F2).
- A9 clause 2 (`variants`): examples, names with optional address / build-identity command / account / secret names / `sharing`, `reset` (A29 LEASE UNIT), person-only account and secrets (absent -> key's), default none, absent_means one variant `default`, `any` for the rest found as the address is / `found:<how>` / her word (CALLERS), `default` stays declared (VARIANT RULE), `since: 1` -> all in R5-3. Removed R5-19.
- Stays, not folded, correctly: A10 clause (FK1 (a)), A16 pointer already in C3-4, A26 (pointer R5-6), A27 table row and shared sentence, A29 clause (Q3), C4-11 shared sentences.

## Seam and class notes
- shared: lines in draft 4a match the scratch text (C4-11 `secret_patterns` parenthesis vs C3-6's row; A27 bullet). M's draft also lists A26's "C3-6: no key (decision 9..." as shared with R5. R5's draft says "no sentence touched", so the two agree.
- No R5 passage lies in another group's card. In the scratch diff, every change inside C3-4 and C3-6 is an R5 passage.

## Spot-checks
1. Apply: every R5 Old counts 1 in main (R5-15: 0 in main by design, rewritten after R1-12). Every New is present in scratch. Removed Olds count 0 in scratch. R5-1 and R5-5 are inserts, so their Old stays as a prefix.
2. Key phrases over the 18 live spec parts in scratch (positive control: the same loop found "LEASE UNIT" part3 1, part8 2 and "test, dev, stage, a mock stand" part3 1 plus frame 1): count 1 in part3 and 0 elsewhere for "build variants such as defective and clean", "stays declared beside every written variant", "A29 LEASE UNIT", "as the key's address is", `absent_means "no base"`, "the list of test-file globs", "the project root stays readable", "refused naming the column and its door", "one variant `default`", "none written -> `default`", "reader `world.py hunks`", "F75's yes under a waived G3.P". Count 0: "the row C3-6 already names", "F75 yes under a waived", "C3-6 K-new", "C3-6 row", "C3-6 `repositories`", "C3-6 `doc_language`". Count 2: "default 30" (F2).
3. Premises re-run: A27 "C3-6 knowledge | whole; K1-K12" count 1 (part7); C4-12 "`caps` (A1), `mock_base` (A7), `change_ref` (" present (part3b).

## Trail
- Read: the draft, whole; the round 2 brief, whole; the round 1 brief's "What a fold is" and "Seams" sections; scratch part3 C3-4 and C3-6, whole; scratch A2, A6, A7, A9, whole; A1 and A8 (lines naming the key); A29 and A30 `amends` in part8; A26's C3-6 lines in part6; the M draft's C3-6 lines; the journal return of t-9954JGZ.
- Ran: secdiff.py (a word diff per section, main vs scratch, for A1, A2, A6, A7, A8, A9, A10, C3-4, C3-6) and newcnt.py (Old/New counts). Both are in /tmp/claude-0/s/162320899550/scratchpad/t-9954JGZ-crit-1/. Also a phrase-count loop over `*light-factory-spec*.md`.
- Outputs: newcnt gives "R5-n part old_main 1 ... new_scratch 1" for all 19 rows (R5-15 old_main 0; R5-18 new "-"). Phrase counts are in spot-check 2. "default 30" is part3 1, part4-2 1 in scratch and part3 1, part4-2 2 in main.

## Re-review r1 (draft `## Revision r1`; tree /tmp/claude-0/s/162320899550/scratchpad/fold-2/chk, M then R2 R1 R3 R6 R4 R5)
- F1 (R5-20): closed -- A6 Delivers now reads "repository documents English by default even when the person chats in another language; its key row stands in C3-6 (`doc_language`)." That is a pointer and restates no rule. Over the live parts, "onboarding never asks" and "only with `--source answer:<qid>`" each count 0, and "its key row stands in C3-6" counts 1 (part4).
- F2 (R5-21): closed -- A9 edges now reads "the build command over `build_identity_timeout_s` (C3-6) -> `unmeasured: timeout`". "default 30" counts 1 (part3, C3-6 `stand` row).
- F3 (R5-2): closed -- the key cell now ends "...found in the project, ruling Г; the project root stays readable". The asked_when cell reads "found and proposed in the test plan ("Where tests go")". "Where tests go" appears once inside C3-6. C3-6's other "proposed in the test plan" is its own `project differs:` answer, which stood before the fold and was not added by it.
- F4 (R5-7): closed -- the reason cell reads "A10, A6 (owner 20:50 Q3), the waiver from her answer alone, ...". A cited reason may repeat: A6's own test row keeps it too.
- Changed passages: R5-2, R5-7, R5-20 and R5-21 each stand once in the chk tree, as their New. Nothing else changed in C3-6, A6 or A9, and no rule was lost or added. Key phrases still count 1 in part3 only: "stays declared beside every written variant", "the list of test-file globs", "refused naming the column and its door", "F75's yes under a waived G3.P", "A29 LEASE UNIT", `absent_means "no base"`.
- Note (not blocking, draft prose only, never applied to a card): the draft's section 3 A6 bullet still says A6's Delivers "are left", and section 1's "nothing new" pointer list does not name R5-20's or R5-21's pointer. The Revision r1 block supersedes both.
- probe: none -- draft gate, text only.
- verdict r1: fit (0 blocking findings).
