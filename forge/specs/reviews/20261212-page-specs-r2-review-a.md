# Critic re-review r2: test-case, test-data, test-doubles page specs (t-10164PKP)

Reviewed at HEAD 4427ab47 under the rulings (R1-R10, given): forge/specs/20261211-test-case-page-spec.md, -test-data-page-spec.md, -test-doubles-page-spec.md (r2), each against its r1 review. Scratch build: /tmp/claude-0/s/677096537136/scratchpad/t-10164PKP-1/build.py (the td-1/build.py form, extended), root `.../t-10164PKP-1/root`, landed in R1 order. Before the three specs it applies the pointer's N1 (craft-pages only: `read_when` from the pointer's E keys, 20 `actions` after `common`). Between test-data and test-doubles it applies what test-doubles' OLDs meet: impact-analysis's `plan` cell and api-and-contract's two cells, page (from its spec A block) and two actions rows.

## Verdict lines

- test-case-page-spec: fit_with_fixes -- 0 blocking; r1 findings 9/9 fixed; witness PASS; wc -c 38788
- test-data-page-spec: blocker -- 1 blocking finding (1); failure_class: capability; r1 findings 13/13 fixed; witness PASS only with the stand-row edits applied before the new row; wc -c 39483
- test-doubles-page-spec: blocker -- 1 blocking finding (3); failure_class: capability; r1 findings 15/15 fixed; witness PASS; wc -c 39530
- R5 (no count keys): fit -- none of the three E blocks has a `json` key or a page, action or cost number (Grep `"json"|"pages": 1[0-9]` over the three: one hit, test-case's reading trail, not a key)
- R6 pair placement: fit -- every link pair lands with the page it links: test-data b6-b9, test-doubles a3 and m1; OLDs hit once on the page as the earlier landings left them (spot-check 1)
- R8 no assumed story record: fit_with_fixes -- one reason line on test-data (2)
- R9 store write after approval: test-case fit, test-data fit, test-doubles blocker (3)
- R10 actions order: fit -- built tail `make-test-data check-api check-contract make-doubles`
- 40,000 B: fit -- all three under; finding 3's text fits test-doubles (about +250 B)
- one road / VARIETY: fit -- no project, tool or language reaches a page except as an example; unknowns go to a default or one question
- DUPLICATION AND CONSISTENCY: fit -- seed and masking homed on `test-data` and linked from test-doubles (R7); none found: Grep of the global-count terms over the built factory/craft (witness `global_counts`, all PASS)
- CODE QUALITY: none found -- no code in the specs; td-1/witness.py reused unchanged
- tests: n/a -- spec gate; E keys judged by the build
- probe: none -- spec gate, no builder tree; the witness's positive control is the red run in spot-check 2

class completeness: R9 walked over the three pages (test-case "reaches the project's store only when the person approves the hand-over", test-data "reaches its repository only after the person approves", test-doubles none); R8 over the three built pages (Grep `story|stage`); remove-line uniqueness over every REMOVE LINES and two-line OLD in the three specs (only test-data d2 collides); cost commands: test-case and test-doubles `grep -c .`, test-data `grep -cv '^ *$'`, the same number on craft-pages.yaml (0 blank lines, `grep -c '^ *$'` = 0), no finding; map-line placement: test-case, impact-analysis, test-doubles insert right after the test-design anchor, api-and-contract after impact-analysis's line; order in the map is read by nobody, no finding.

## Per spec: r1 findings

test-case (review t-10154PKP):
- 1 R1: fixed -- d2 `read_when` row, no `stages`; mechanisms.json owned; E row key, `gone` `"stages"`; the `16 pages` key dropped by R5.
- 2 write bound: fixed -- the sentence as given, E key.
- 3 example: fixed -- requirement 3, step 1, step 3 as given. A residual r1 did not name is in finding 4.
- 4 free path: fixed -- heading, "each check you are given", "decides when the cases are handed over", edge and variety lines, `absent_re` on both old texts.
- 5 supplied case: fixed.
- 6 E keys: fixed -- all seven present.
- 7 (a)-(e): fixed -- each as given.
- 8 stale premises: fixed -- K4, Readers, F5.
- 9 size, reason, word: partly -- reason and "by a person" fixed; the size is still an estimate. Measured: page 14,385 B (`wc -c`, scratch build).

test-data (review t-10155PKP):
- 1 count: fixed (R5, no count key). 2 mechanisms.json: fixed. 3 x2: fixed (deleted).
- 4 test-case link: fixed (b6, edge). 5 Builders: fixed, with a `gone` key. 6 reasons: fixed (three as given). 7 criterion 5: fixed.
- 8 E: fixed -- criteria by `present`, b1 NEW and row place keyed. 9 free path: fixed ("your record" gone, edge). A residual from R8 is in finding 2.
- 10 stale: fixed. 11 b7-b9: fixed verbatim. 12 routed: fixed in test-doubles r2. 13 Readers line: fixed.

test-doubles (review t-10158PKP):
- B1: fixed -- part3 owned, d4 insertion, DoD count 2 (built: 2). B2: fixed -- `read_when`, `make-doubles`, E keys. B3: fixed -- a3, owns, E, Readers; a3 OLD hits 1 on api-and-contract's A-block page. B4: fixed (m1 kept by R6).
- N1-N8: fixed, each text as given. N9: fixed. N10: fixed. N11: partly -- the page size is still an estimate. Measured: 14,451 B.

## Findings

1. test-data, d2 remove lines and DoD (blocks: yes). forge/specs/20261211-test-data-page-spec.md:172 says the three REMOVE LINES are "each unique in the file", and DoD :25 asks each "hits once ... 0 after". Two of them, `        "refs:A30",` and `        "slices:A9",`, are also lines of the new test-data row d2 inserts (:157, :158). Input: the spec's order (row first, then stand edits). Output: `grep -cF` gives 2 for each, so a once-only replace is refused and the witness goes red (spot-check 2). In the other order the witness passes, but after the edit each line still hits 1 (in the new row), so "0 after" is red under any correct build. Fix: at :172 replace "REMOVE LINES (each unique in the file)" with "Before the new row is inserted, REMOVE LINES (each once, in the stand row)". In the DoD at :25 change "0 after" to "0 after in the stand row (the new test-data row holds `refs:A30` and `slices:A9`)".

2. test-data, R8 residual (blocks: no). The page :111 "Why: an artifact outlives the run and is read by everyone the story is shown to." assumes a story, and a free request has none (R8). Fix: "... is read by everyone the work's results are shown to." No key needed.

3. test-doubles, R9 not carried (blocks: yes). R9: "every page that updates a project artifact says so". The page adds doubles to the project's mock base, re-records answers and creates a base (:83-:85, :94). It never says these reach the project's repository only after the person approves. Revision :19 claims R9 is "held by 'waits for the approval of its root'". That clause is a rights rule: a write outside every tests root. A write inside a tests root has no approval line. Input: a free agent on a free request re-records the provider stub in the project's mocks folder (inside a tests root). Output: the page allows the change to reach the repository with no word from the person. The sibling class is carried on test-data :71 ("reaches its repository only after the person approves: at the delivery stop on a flow, by her word on a free request") and test-case :149. Fix: append to the bullet at :83, after "A double outside a base is never written.": "A double, a recording or a base you add or change reaches the project's repository only after the person approves: at the delivery stop on a flow, by her word on a free request." Add E `present` "reaches the project's repository only after the person approves" (:255 area). At :19 replace the R9 clause with "R9 -> the approval sentence in the mock-base bullet".

4. test-case, example step 2 (blocks: no). The page :184 ends with "the field still shows 9". No source gives this: requirement 3 names the refusal and the message, not the field's state. A product that clears the field on refusal fails a correct case, which breaks the page's own rule "An expected result no source gives is never filled in". Fix: delete "; the field still shows 9". The Sizes line :382 should give the measured 14,385 B.

5. test-doubles, map line form (blocks: no). D d1 :223 says "(two leading spaces)", but its code span holds three (`` ``   - test-doubles`` ``; the span ends in "page" with no space, so nothing is stripped). Built as written, the line nests under the test-design item (spot-check 4). Fix: remove one space inside the span.

## Seam and class notes

- R1 seams hold when built: test-data b6 on test-case.md, b4/b5 then m1 on manual-pass.md, b8 then t1-t3 on test-code.md (different lines), api-and-contract's `levels, api-and-contract, automate,` then d4's `automate, test-doubles, `. Every earlier spec's witness still PASSes after the later landings (spot-check 2).
- Every row's `read_when` id is an `actions` row; `stages` is gone from every row. check-api and check-contract are unnamed only because the scratch build has no api-and-contract row.

## Spot-checks

1. OLD and anchor hits on the build (`build2.py` log): tc d2 1, p1 1; td b1-b9 1 each, b3 span 3 lines, x1 1, x3 `stand` once in each of the four cells; ia d-c 1, ac plan 1, ac tests 1; tb c2 1, d1 anchor 1, d4 `automate, ` 2 before, a1 span 4 lines, a2 1 (blank line before: True), t1 1, t2 1, t3 1, m1 1, a3 1. After: `grep -cF 'automate, test-doubles, '` part3 = 2. Control `zzzz-no-such` = 0.
2. Witness, spec's written order (build.py), test-data red verbatim:
   `factory/data/craft-pages.yaml: missing '"refs:a29",\n        "slices:a22"\n      ]'`
   `factory/data/craft-pages.yaml: still there '"refs:A29",\n        "refs:A30"'`
   (the log: `td remove: OLD hits 2` twice). With the stand edits first (build2.py), every run gives `PASS`, exit 0: test-case after its landing, after test-data and at the end; test-data after its landing and at the end; test-doubles after its landing.
3. Built bytes (`wc -c`): test-case 14385, test-data 12602, test-doubles 14451, stand 5591, manual-pass 8722, automate 7238, test-code 17449, bug 10425, check-selection 16893, craft-pages.yaml 21874 (`grep -c .` 534). `grep -lP '[^\x00-\x7f]|\r'` over the built factory/craft and factory/data: no file.
4. part2b after the build (`cat -A`): `  - test-design ...`, `   - test-doubles ...` (three spaces), `  - test-case ...`.
5. HEAD craft-pages.yaml round-trips `json.dumps(indent=2)` byte for byte; HEAD has 15 `"stages"` rows, no `read_when`.

## Trail

Read: rulings, the three r1 reviews and r2 specs, td-1/build.py and witness.py, whole; pointer spec E and d1; api-and-contract spec 2, C, D; impact-analysis Grep; part3 C3-2 rows; stand, automate, test-code, manual-pass by Grep; mechanisms.json row.
Commands: `python3 -I build.py` (written order) -> the red in spot-check 2; `python3 -I build2.py` (remove before insert) -> all PASS, the log in spot-check 1; `grep -cF` after loop (spot-check 1, finding 1); `wc -c`, `grep -c .`, `grep -lP` (spot-check 3); K7-shape check in python -> `stages left []`, unnamed only check-api, check-contract; Main checkout git state untouched.
