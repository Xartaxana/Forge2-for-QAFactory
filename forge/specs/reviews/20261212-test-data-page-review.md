# Review: test data page spec r1 (t-10146PKP), critic t-10155PKP

Reviewed: forge/specs/20261211-test-data-page-spec.md (r1) under the Lead's rulings of 2026-12-12 (R1-R4, test-data F1-F6).

## Verdict lines

- verdict: blocker -- 3 blocking findings (1-3), all mechanical, all fixed by the replacement texts below; failure_class: spec (the draft read the pointer spec r0 and predates R1; the pointer r1 and R1 changed its inputs)
- section 1 scope, nodes, invariants: fit_with_fixes -- N1 owns lack forge/mechanisms.json (R1, finding 2); DoD "16 rows" (finding 1); N2 "HELD" stale (finding 10); no free-path edge (finding 9)
- d1 page text: fit_with_fixes -- craft sound; one restated test-code rule (finding 5); three rules without a reason (finding 6); two "record" words a free path lacks (finding 9)
- d2 rows: fit_with_fixes -- criterion 5 overrides the project's pattern (finding 7)
- d3 read-when: fit -- one action row, tester-worded (R4), five ids in actions order
- b1-b5 pairs: fit -- every OLD hits once; b3's three lines are in d1 verbatim
- x1 map: fit -- OLD once; 65 ids keep one home each
- x2 K7 count: blocker -- dead OLD (finding 3)
- x3 set cells: fit -- four OLDs once each against the current C3-2; F2 (a) makes it this spec's (finding 10 for the stale HELD text)
- E keys: blocker -- `"pages": 16` red under R1 (finding 1); criteria and b1 unchecked (finding 8)
- Readers: fit_with_fixes -- mechanisms.json answered "unchanged" against R1 (finding 2); stale base line (spot-check 6)
- F1 order: fit -- resolved by R1; text to restate (findings 1-3)
- F2 sets: fit -- (a), x3 current
- F3 move: fit -- (a), move verified verbatim; seam on the test-case page (finding 4)
- F4 policy: fit -- (a) keeps the common rule (a practice never widens rights)
- F5 analogs: fit_with_fixes -- R3 needs OLD/NEW pairs, the draft has OLDs only (finding 11)
- F6 actions: fit -- (a)
- small choices S1-S6: fit
- sizes: fit -- labelled estimates; d1 measured 12037 bytes (spot-check 4)
- one road: fit -- project knowledge reaches the page one way (person's word, practice found, default, said); no tool, language or project named; no branch per project
- factory node (project differs / free agent): fit -- both answered, roads named, free agent `no` with its reason and `estimate, not verified`
- variety: fit -- no axis value read on the page; axes 7 and 11 held by the `stand` key and `check_group`, linked
- duplication and consistency: fit_with_fixes -- one restatement (finding 5); none else found: grepped `global admin|mystery guest|first available|run-unique|masked` over factory/craft
- code quality: n/a -- no code in the diff
- tests: n/a -- spec gate; the witness keys are judged under E
- class completeness: walked one home per rule across factory/craft (stand, test-code, check-selection, bug, manual-pass) and the five sibling page specs' page texts for data rules and `stand` links; neighbours: findings 4, 11, 12, 13
- probe: none -- spec gate, no new behaviour in a tree

## Findings

1. Blocking. E `json` `"pages": 16` and DoD "pages 16 rows". Under R1 the pointer (15 rows) and test-case (its E `"pages": 16`, forge/specs/20261211-test-case-page-spec.md) land first, so the index holds 17 rows when this lands; the witness goes red. Replacement: E `"pages": 17`; DoD "`pages` 17 rows (pointer 15, test-case, this page); re-counted at landing by R1".
2. Blocking. R1: each landing "re-measures the craft-pages `cost` in forge/mechanisms.json". N1 owns omit it; Readers says "unchanged". Replacement: N1 owns add `forge/mechanisms.json` (the craft-pages row's `cost` only); DoD "cost re-measured after the edit (nonblank lines, bytes, page count)"; Readers line "forge/mechanisms.json -- `cost` re-measured (R1)". E: `"forge/mechanisms.json": {"present": ["17 pages"]}` if the cost text still names a page count at landing, else no key and the report says so.
3. Blocking. x2 OLD `the shipped index (15 pages, 20 actions) green` never exists: the pointer spec r1 c4 NEW reads "the shipped index green, whatever its page and action count" (its Revision r1 line 2). Part2b today: 0 hits. DoD "each OLD hits once before" is red whatever the order. Replacement: delete x2, its N1 text, K3, the part2b `gone` "(15 pages, 20 actions)", the key note on it, and x2 in F1 and `similar:`.
4. Non-blocking, Lead's routing. The test-case page lands first (R1) and its d1 says "real personal data never appears, as the `stand` page says." b3 moves that rule off `stand`; the link survives one hop through b3's pointer line, but points at a page that no longer homes the rule. The edge "absent pages (test-case, onboarding) -> named nowhere" is stale under R1: test-case is present at landing. Replacement pair (p1, test-case.md): OLD `` real personal data never appears, as the `stand` page says. `` NEW `` real personal data never appears, as the `test-data` page says. `` Either R3 (into t-10150PKP's r2, linking a page one landing early) or carried in this N1 commit as the move's consequence (RULES Continuity); the choice is the Lead's. Edge text: "test-case lands before (R1): its stand link for real data -> p1; onboarding absent, named nowhere".
5. Fix before merge (one home). d1 Builders: "A check sets every field it asserts on, even when it equals the default." restates test-code.md "Each value an assertion depends on is set or named in the test itself; builders and fixtures supply only what no assertion reads." and d1's mystery-guest bullet already links it. Replacement: "- Builders: one base per type with the fewest fields that make a valid record, each state a named variant of it. Why: a base with many fields ties distant checks to its values, and a default can hide a bug that shows only under another value."
6. Fix before merge (reason per rule). Three rules carry no Why. Replacements: append to the question bullet "Why: a right on a shared stand is the person's to give; a guess risks other people's data, and waiting idle wastes the run."; saved state: "- A saved signed-in state (cookies, tokens) is a secret: keep it out of the repository and delete it when it expires. Why: whoever reads it is signed in as that account, with no password. Credentials live where the `stand` page says."; masking: "A failure from production turned into a fixture is masked before it enters the repository, since the repository is read by everyone who reads the code."
7. Fix before merge. Criterion 5 "created names are unique per run and worker by the project's pattern or the default" fails a project pattern that is unique per run only, although the page follows the project's pattern first. Replacement: "created names follow the project's pattern, or with none are unique per run and worker; random data has its seed in the run's output".
8. Fix before merge (E catches each change). The `json` row omits `critic_criteria`: the five judged criteria are written by no key. b1's NEW is unchecked (a dropped "A block" passes). Replacement: add `"critic_criteria": [<the five, as revised by 7>]` to the `json` row; stand `present` add `"before step 1. a block names its owner"`; craft-pages `present` add `"\"seeded_set\": null\n    },\n    {\n      \"id\": \"test-data\""` (the row right after `stand`; holds only if no page lands between, true under R1).
9. Fix before merge (P32, R4). The page serves a free path except two words: "write in your record which defaults you took" and "your record lists what was left". Replacements: "say which defaults you took where you report the work, so a person can change them"; "say what was left". Edge line: "a free path with no stage -> reached by `make-test-data` and the four action lines; no stage, plan or story word on the page (Grep on d1: 0)".
10. Non-blocking. Text stale after the rulings: N2 "HELD for the Lead's ruling on F2", E "The part3 entry waits for N2 (F2 (a)); F2 (c) deletes it", F1-F6 as open questions, K3/K4. Replacement: N2 "sets, F2 (a) ruled: this spec writes the four cells (x3), after the then-current line (R1)"; Forks "ruled 2026-12-12: F1 by R1, F2-F6 (a)"; a Revision r2 block.
11. Fix before merge (R3, F5 (a)). Hand three pairs, each OLD one hit (spot-check 2):
   - bug.md to t-10151PKP: OLD `- A real person's data in a quoted value is masked: evidence outlives the run.` NEW `` - A real person's data in a quoted value is masked as the `test-data` page says: evidence outlives the run. ``
   - test-code.md to t-10149PKP: OLD `own data, unique per run (a run-unique tag where the stand cannot be cleaned), cleaned up the project's way, safe in parallel.` NEW `` own data, made, named and removed as the `test-data` page says, safe in parallel. ``
   - check-selection.md to t-10148PKP: OLD `Data and accounts the project's way first; only what it cannot make is a question at the stop.` NEW `` Data and accounts as the `test-data` page says; only what it cannot make is a question at the stop. `` ("Shared data:" stays: a planning rule.)
12. Non-blocking analog, another node's zone: forge/specs/20261211-test-doubles-page-spec.md d1 "can carry secrets or personal data: mask those before the recording is stored" restates masking; it lands after this page, so a link "as the `test-data` page says" fits its r2. Named for the Lead to route to t-10149PKP.
13. Non-blocking. The test-case spec's `similar:` names stand.md "a case states what it needs from the stand before step 1" and its check-selection twin as this zone and t-10148PKP's. The draft keeps it on stand (S2) without answering that line. Replacement: Readers line "stand case-needs rule: unchanged: a stand need of a case is stand's; the precondition-giver rule is the plan's (check-selection)", or a node the Lead opens.

## Seam and class notes

- manual-pass.md is this spec's (b4, b5) and receives test-doubles' mock pair (rulings); r2 applies all three in one N1 commit, OLDs re-grepped after b4/b5.
- x3 cells: impact-analysis, api-and-contract, test-doubles land after and must rebase on the cells x3 writes (R1 "then-current line").
- The `make-test-data` action follows R4 ("make, mask or isolate test data").

## Spot-checks

1. Every OLD, span edge and remove line, `grep -cF` on HEAD: stand b1, b2, b3 start and end, the accounts line 1 each; manual-pass b4, b5 1 each; craft-pages the three remove lines, `"slices:A22",`, `"slices:A25"` 1 each; part2b x1 1; part3 x3 four 1 each; x2 0. Positive control: `A stand is unsafe to break` 1; negative control `zzzz-no-such-text` 0.
2. F5 OLDs: bug.md 1, test-code.md 1, check-selection.md 1 and 1 (Shared data).
3. d1 extracted and checked (script in scratchpad/t-10155PKP-1): ASCII, no CR; every `absent_re` 0 matches; headings in order; every `present` key found; the three stand lines are substrings of d1 (S4 verbatim). `global_counts`: d1 holds 1 each; today stand holds `global admin` 1, `shared seeded data` 1, `reaches an artifact` 2, all removed by b1/b3; no other page holds any.
4. d1 = 12037 bytes (`len(encode())`), spec says about 11900.
5. Links to `stand` in factory: check-selection (`check_group`) and test-code (rerun) only, both unmoved; control `` `red-analysis` page `` 5 hits in 3 files. In sibling page texts: test-case lines on stand's case needs (unmoved) and real data (finding 4).
6. Base: `git branch -r` lists ccr-* branches only, no origin/main; the draft's "base is origin/main: no" cannot be measured here; HEAD moved to 0a5ce526 during the review (another session).
7. Witness semantics (td-1/witness.py read): `present` lowercase, `gone` exact, `json` checks count, unique ids and the listed row fields only -- hence finding 8.

## Trail

Read: the spec whole; rulings whole; recon t-10144PKP sections A-C; pointer spec r1 lines 8-87 and E 160-206; factory/craft stand.md, manual-pass.md whole; test-code.md, check-selection.md, bug.md by Grep/lines; craft-pages.yaml stand row and head; mechanisms.json craft-pages row; P32; RULES Universality; witness.py whole; test-case, test-doubles, page-sections, impact-analysis, api-and-contract specs by Grep.
Commands: `grep -cF` per OLD (output above); `python3 -I scratchpad/t-10155PKP-1/chk.py` (output: `bytes 12037 nonascii [] CR False`; absent_re all `[]`; headings `[82, 481, 10290, 10386]`; global counts as in spot-check 3); `json.load` craft-pages: 15 pages; `git rev-parse origin/main`: "Needed a single revision".
