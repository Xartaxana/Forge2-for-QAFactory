# Review: test design page spec (critic t-10120PKP, plan gate)

Spec: forge/specs/20261211-test-design-page-spec.md (designer t-10119PKP, with the Lead's rulings). Base 630788d; HEAD 5f050da differs by one journal line only (`git diff --stat 630788d HEAD`). Form for every replacement below: OLD and NEW as in the spec's own B form (single backticks, or a double-backtick span whose text sits between the outer spaces); "spec A" means the fenced page text in the spec's section A.

## Verdict lines

- overall: blocker -- 7 blocking findings (1-7), each with a replacement the Lead can apply as written; failure_class: spec
- A (test-design.md): blocker -- a rule lost in the move (1); five techniques lack the "misses"/"mistake" parts the brief and the page itself promise (2); fixes 8, 9 non-blocking
- B (old/new pairs): blocker -- second homes left on pointing pages (3, 4, 5), a dangling depth reference (6), test-code's example contradicts the page's Outcome (7); fixes 10, 13 non-blocking
- C (craft-pages.yaml row): fit_with_fixes -- JSON parses, 15 rows, ids unique, row after `check-selection`; criterion 1 asks tests for something no tests page asks (11)
- D (spec edits): fit_with_fixes -- every OLD hits once; the `test-case` addition cites the wrong owner word (12)
- E (acceptance keys): fit_with_fixes -- every key passes on the spec's edits applied to a scratch copy; no key guards the rule-loss walk or the second homes (15)
- F1 (a) deep-look placement: fit -- part6 A26 holds `reds`, `tests` and `explore` with deep-look; the brief's "deep-look in no set" read C3-2 without its amends (K1 reproduced)
- F2 (a) `test-case` in `reds`: fit_with_fixes -- red-analysis says "Read the `test-case` page before your first case."; A32 owns the page (part10); carrier fix in 12
- F3 (a) `statements: []`: fit -- rows `regression` and `exploration` carry `[]`, C2-1 says "no digest row" for both
- F4 (a) CRUD and negative move: fit -- both rules survive on the page; requirements keeps the reading use in its pointer
- F5 (a) test-code transition table stays: fit -- a code-pattern line; global count gives test-code 1 as E expects
- F6 (a) sets: fit -- every set holding a pointing page gets the page; `product` (exploration says techniques are not used there) and `report` get none, by need
- F7 (a) where-bugs-hide split: fit_with_fixes -- the split holds, but two clauses are lost (1) and check-selection keeps a place's definition (3)
- one road: fit -- project knowledge reaches the page by the index's common rule and the page's practice line, as on every page; no language, project or stage branch; no exclusion row
- factory node: fit -- `project differs:` names the roads (practice found by the performer, a question on a contradiction; the person's word by the index's common rule) and `free agent: no` with its reason
- VARIETY: fit -- no code; axes 1-13 walked in section 1, no value read
- tests (Q5): fit_with_fixes -- the witness over E is the one test row, expected values from the spec; it would pass with findings 1-7 unfixed (15)
- DUPLICATION AND CONSISTENCY: blocker -- 3, 4, 5 (7-word runs shared with test-design, and rule restatements, on the post-edit pages)
- CODE QUALITY: none found: no code in the plan; text-quality findings 6 and 11
- class completeness: sibling axis 1 walked over all 14 craft pages (technique-word grep, trail) and the neighbours inside each artifact (each where-bugs-hide bullet, each technique's four parts); residuals: 13 (requirements "Error guessing from history", levels' merge example, manual-pass "vary the start")
- readers: fit -- premises re-run (spot-checks); the stale-base and AR lines are owed in section 1 (14)
- probe: none -- plan gate, no code behaviour; the spec's edits applied to a scratch copy and its E keys run instead

## Findings

1. Rule lost in the move (blocks: yes). Input: check-selection "Counts computed twice: ... drift apart by one; compare them." and "What the flow leaves behind: ... grows until a limit trips; plan a check for it."; deep-look "Counts computed twice: ... Compare them." Output after B2/B7: "compare them" and the check on what the flow leaves are on no page (rule-loss walk: absent from all 15 post-edit pages). Fix in spec A:
   OLD `- What the flow leaves behind: data it creates (a draft, a file, a scheduled job) and never removes grows until a limit trips.`
   NEW `- What the flow leaves behind: data it creates (a draft, a file, a scheduled job) and never removes grows until a limit trips; check what is left once the flow ends.`
   OLD `- Counts computed twice: totals, percentages and page counts built in two places drift apart by one.`
   NEW `- Counts computed twice: totals, percentages and page counts built in two places drift apart by one; compare them.`

2. The page's form claim is false for five techniques (blocks: yes). Spec A says "Each technique says when it pays, its rule, what it misses and its common mistake", B1 repeats it, and the brief asks for the blind spot and common mistake of each technique; Settings, CRUD, The negative of every rule, Error guessing have no "Misses" line and Claims has neither. Fix in spec A, inserted lines:
   - after `- Rule: check the changed setting in every state it can take.` insert `- Misses: two settings that act together; a setting changed while a flow is under way.`
   - before `- Mistake: create checked, update and delete forgotten.` insert `- Misses: what an operation does to other objects: a delete that leaves orphans, an update another view never shows.`
   - before `- Mistake: the refusal assumed from the success path.` insert `- Misses: a rule nobody wrote down; a refusal for another reason that looks like the right one.`
   - after `- Rule: each claim is a candidate check; where a claim and the story disagree, ask, quoting both.` insert two lines `- Misses: what the product never claims.` and `- Mistake: only the story read; the help text, the messages and the documents left unread.`
   - before `- Mistake: guessing alone, with no technique that covers the rest.` insert `- Misses: a bug unlike any the area had before.`

3. Second home on check-selection, and a heading sentence that claims more than its list (blocks: yes). After B2 the kept bullet still defines the place word for word as spec A's "Partial input" ("a field that goes to the server or redraws the page on each key loses what was typed"); and "What some of them ask of a plan:" heads Server-written values, Shared data, Order between checks, Look-alike outcomes, The changed branches, Appearance and A norm row, which are not on the page's list. Fix, B2:
   NEW block, its last line becomes `` The places where bugs hide are listed once on the `test-design` page; look for each of them while planning. What some of them ask of a plan, and places only a plan meets: ``
   add OLD `- Focus and partial input: a field that goes to the server or redraws the page on each key loses what was typed; its Then` NEW `- Focus and partial input: its Then` (grep -F: 1 hit on base).

4. Second home in check-selection's self-check (blocks: yes). B3 NEW restates the rule ("an ordered range with its three values at each edge, one example per class, each invalid value on its own"); the plan critic holds the page (F6, F12), and a later change on the page leaves this line stale -- the three-forms defect this work removes. Fix, B3:
   NEW `` - Does each technique the plan declares show up in the data by its rule on the `test-design` page, and does each name its occasion in the story? ``

5. Second home on test-code, and one word with two meanings (blocks: yes). B9 restates "at an edge of an ordered range its three values" and says "each invalid value in its own case", while spec A says invalid-value attempts "may live in one case": in the `tests` set both pages are read, and "case" means a written case on the page and a parameter row on test-code. Fix, B9 first NEW line:
   `` - The values a test takes come from its check, which chose them by the `test-design` page; each invalid value is its own parameter, named by its id, with the rest valid; several values through one setup and action are one parametrised test, as above. ``

6. Dangling reference in check-selection's depth bullet (blocks: yes). "at normal and low depth take fewer examples, by the rule each technique gives for that" -- only boundary values, decision tables, combinations and state models give a risk rule; classes, settings, CRUD, negatives, flows, claims and error guessing give none, so a plan at normal depth has nothing to follow for them. Fix, B1 NEW last line:
   `- Depth follows risk: at critical depth take each technique the story gives an occasion for by its full rule; at normal and low depth take fewer examples, chosen by meaning and risk, and say which were left and why.`

7. test-code's example contradicts the page's Outcome (blocks: yes). Spec A: "each edge of an ordered range is taken with its three values or left with a reason". B10 shows the upper edge whole and only the empty value at the lower edge 1, with no reason -- S4's Fix the class, half done. Fix, B10:
   first NEW `One setup and action, six cases, one parametrised test; each parameter id names its case, the count is asserted before unpacking, and the refusal check carries a control (a profile form whose display name takes 1 to 40 characters; both edges are taken, the empty name being the value below the lower one):`
   add OLD `    pytest.param("",       "required",  id="empty"),` NEW (three lines):
   ```
       pytest.param("",       "required",  id="empty"),
       pytest.param("a",      "accepted",  id="lower-limit"),
       pytest.param("aa",     "accepted",  id="lower-limit-plus-one"),
   ```

8. Values versus the oracle, P20 (blocks: no). Spec A "Values come from the requirements and from the product itself (... its own checks), never from a template and never from what the code happens to do" lets "what the page checks" read as an expected value. Fix in spec A:
   OLD `- Values come from the requirements and from the product itself (its field types, stored lengths, its own checks), never from a template and never from what the code happens to do.`
   NEW `- The values to try come from the requirements and from the product itself (its field types, stored lengths, its own checks), never from a template; what each value must give comes from the requirements, never from what the code happens to do.`

9. "while exploring" against exploration.md (blocks: no). The `explore` set holds exploration ("Test-design techniques and perturbations are not used here") and the page ("Any technique runs from a plan or while exploring"). Fix in spec A: OLD `- Any technique runs from a plan or while exploring, and each work` NEW `- Any technique runs from a plan or in a live exploratory run (the first wide, shallow look uses none), and each work`.

10. Loose "boundary" left beside "Only an ordered range has edges" (blocks: no). requirements "Boundaries nobody wrote: empty, one, many, maximum, zero, negative, duplicate, twice, another order" and check-selection's self-check "A boundary the text is silent on (empty, maximum, the second time)" call unordered cases boundaries, in the `plan` set the success-3 counter ("0 boundary checks on unordered fields") measures; global counts miss both ("boundary value" only). Fix, two new pairs (each grep -F 1 hit on base): requirements OLD `- Boundaries nobody wrote:` NEW `- Limits and cases nobody wrote:`; check-selection OLD `A boundary the text is silent on (empty, maximum, the second time)` NEW `A limit or case the text is silent on (empty, maximum, the second time)`.

11. Criterion 1 of the row (blocks: no). "each technique a plan, case or test uses names its occasion" -- test-code takes values from the check (B9) and asks a test to name nothing. Fix, C: `"each technique a plan uses names its occasion in the story, and a case or test that adds a technique its check did not name names its own; a technique with no occasion, or a list of techniques covered for its own sake, is a finding"`.

12. Carrier of the `test-case` addition (blocks: no). D1's last NEW cites W-505PKP for `test-case` in `reds`; W-505PKP's words are about the technique page only; the dangling `test-case` was taken into this work by plan v1, whose yes is W-506PKP. Fix, D1 last NEW: `` the thin pass's values: A27; the `test-design` page in each set whose pages point to it for a technique (with A26's `explore` row): W-505PKP; `test-case` in `reds`, where the analyst writes cases (A26 STAGE 5; page by A32 TC-1a): W-506PKP (plan v1 closes the dangling `test-case`); a set naming a page lands with the page or after it. ``

13. Siblings not answered (blocks: no). Recon Q1 lists requirements "Techniques for sources" as an error-guessing home; levels' Merge example shares a 7-word run with the class rule; the spec answers neither. Fix: append to B's "Unchanged, answered" line `; requirements, Techniques for sources (Error guessing from history says where to search the area's earlier bugs while sources are collected, a reading use; Risk-based selection is reading depth, not a choice of examples); levels (its Merge example applies its own merge rule)`. The manual-pass "vary the start" analog leaves as a proposed node, owner the Lead, id from the journal: one home for "vary the start" (manual-pass, deep-look, red-analysis) -- not a "reported analog".

14. Section 1 owes two lines (blocks: no). Append to the invariants list: `; AR-8 (context hands the stage its pages) -> D1/D3; AR-10 (every check in the stage's page before work) -> the row's criteria judge plan and tests, both sets hold the page (D1); base 630788d carries origin/main 4b44fcb: yes`.

15. E keys (blocks: no; apply with 1-11). check-selection: `present` "three values at each edge" -> "by its rule on the `test-design` page, and does each name its occasion"; add `gone` "redraws the page on each key", "by the rule each technique gives", "A boundary the text is silent on". test-code: `present` "come from its check and the `test-design` page" -> "come from its check, which chose them by the `test-design` page", "four cases, one parametrised test" -> "six cases, one parametrised test", add "id=\"lower-limit-plus-one\"". test-design: add `present` "compare them.", "check what is left once the flow ends", "- misses: what the product never claims.", "what each value must give comes from the requirements". requirements: add `present` "- limits and cases nobody wrote:". global_counts: add `"just below, at and just above": {"test-design.md": 1, "others": 0}`. All of these pass on the fixed scratch copy (trail).

## Seam and class notes

- N1/N2 seam: findings 1, 2, 8, 9 land in N1's page; 3-7, 10 in N2's pages; 11 in N1's row; 12 in N2's part3. One PR, no reorder.
- Sizes measured on the scratch copy (`wc -c`): check-selection 20520 -> 16916, requirements 21413 -> 20997, deep-look 9312 -> 7898, test-code 17326 -> 17715, exploration 4199 -> 4218, test-design 12040; per set `plan` +8.0 KB, `sources` +11.6, `tests` +11.0, `reds` +10.6. The brief's "reading does not grow" is false; K7 already says so. These replace the spec's estimates.
- Read and left alone: deep-look's hypothesis example (4 and 5 with a control) is one cell for a clamp, not an edge analysis; deep-look's practice line and the page's practice line name different lists.

## Spot-checks

- Every OLD, span start/end and remove-line start: grep -F count 1 on base (39 quotes; simulation log); each REMOVE start also one line start.
- K1: part6 A26 line "`reds` = red-analysis, bug, exploration ..., deep-look; the launch row `explore` (A36) = exploration, deep-look; `tests` + deep-look" -- reproduced.
- Readers: `grep -rnIi test-design factory forge/tools forge/tests forge/*.md forge/*.json` -> 2 hits (exploration, check-selection), as the spec says; positive control `craft-pages` in *.py -> carry.py, test_carry.py (+ mechanisms.json); pinned "14 pages/rows" in forge/tools, forge/tests, factory: 0 hits (control: the same grep finds mechanisms.json's craft-pages line).
- Rule-loss walk: every removed clause checked against all post-edit pages; the misses read by hand were rewordings except finding 1.
- Second homes: 7-word runs shared with test-design on post-edit pages: check-selection (finding 3), deep-look (names only), requirements ("what happens when it is not met", the reading use F4 keeps), levels (13).

## Trail

- Read whole: the spec, the brief, both recons, check-selection, requirements, deep-look, test-code, exploration; craft-pages.yaml parsed; RULES Universality and Writing factory code; part3 C3-2 table and its line 53; part2b C2-1 map; part6 A26 line; owner-words W-505PKP, W-506PKP; red-analysis's `test-case` sentence; part10 A32 owns.
- Scratch: /tmp/claude-0/s/677096537136/scratchpad/t-10120PKP-1/ -- `sim.py` (applies A-D to copies by reading the spec by line number; runs OLD counts, E keys, global counts): all OLD counts 1, `C json ok: pages 15, unique True`, `E headings test-design.md: True`, no present/gone/absent_re/ASCII failure, `global 'boundary value': {'test-design.md': 2}`, `'state transition': {'test-code.md': 1, 'test-design.md': 1}`. `walk.py` (rule-loss). `fix.py` (applies 1-11 to a second copy; every OLD 1 hit; updated keys all True; absent_re [] on the page).
- Grep over factory/craft: `boundar|equivalen|partition|pairwise|decision table|transition|error guess|crud|create, read` (positive: 30+ hits); "three values" (report.md's release decision, unrelated, hence the exact-phrase key in 15).
