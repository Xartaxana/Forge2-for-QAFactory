# Review: test data page spec r1 (t-10146PKP), critic t-10155PKP

Reviewed: forge/specs/20261211-test-data-page-spec.md (r1) under the Lead's rulings of 2026-12-12 (R1-R4; test-data F1-F6).

## Verdict lines

- verdict: blocker -- 3 blocking findings (1-3), all mechanical, closed by the replacements below; failure_class: spec (the draft read pointer r0 and predates R1; pointer r1 and R1 changed its inputs)
- section 1 scope, nodes, invariants: fit_with_fixes -- owns lack mechanisms.json (2); DoD 16 rows (1); N2 HELD stale (10); no free-path edge (9)
- d1 page text: fit_with_fixes -- sound craft; one restated test-code rule (5); three rules without a reason (6); two "record" words (9)
- d2 rows: fit_with_fixes -- criterion 5 overrides the project's pattern (7)
- d3 read-when: fit -- one action row, tester-worded (R4), five ids in actions order
- b1-b5 pairs: fit -- every OLD hits once; b3's three lines sit in d1 verbatim
- x1 map: fit -- OLD once; each id keeps one home
- x2 K7 count: blocker -- dead OLD (3)
- x3 set cells: fit -- four OLDs once each in the current C3-2; F2 (a) makes them this spec's
- E keys: blocker -- `"pages": 16` red under R1 (1); criteria and b1 unchecked (8)
- Readers: fit_with_fixes -- mechanisms.json "unchanged" against R1 (2); base line unmeasurable here (spot-check 5)
- F1 order: fit -- resolved by R1; text restated by 1-3
- F2 sets: fit -- (a), x3 current
- F3 move: fit -- (a), move verbatim; test-case seam (4)
- F4 policy: fit -- (a), a practice never widens rights
- F5 analogs: fit_with_fixes -- R3 needs OLD/NEW pairs, the draft has OLDs only (11)
- F6 actions: fit -- (a)
- small choices S1-S6: fit
- sizes: fit -- labelled estimates; d1 measured 12037 bytes
- one road: fit -- project knowledge reaches the page one way (person's word, practice found, default, said); no tool, language or project named
- factory node: fit -- `project differs:` names its roads; `free agent: no` with reason and `estimate, not verified`
- variety: fit -- no axis value read; axes 7 and 11 held by the `stand` key and `check_group`, linked
- duplication and consistency: fit_with_fixes -- one restatement (5); grepped `global admin|mystery guest|first available|run-unique|masked` over factory/craft
- code quality: n/a -- no code
- tests: n/a -- spec gate; witness keys judged under E
- class completeness: one home per rule walked over stand, test-code, check-selection, bug, manual-pass and the five sibling page texts (data rules, `stand` links); neighbours 4, 11, 12, 13
- probe: none -- spec gate, no new behaviour in a tree

## Findings

1. Blocking. E `json` `"pages": 16`, DoD "16 rows". Under R1 the pointer (15 rows) and test-case (its E `"pages": 16`) land first: 17 rows at this landing, witness red. Replacement: E `"pages": 17`; DoD "`pages` 17 rows (pointer 15, test-case, this page); re-counted at landing by R1".
2. Blocking. R1: each landing "re-measures the craft-pages `cost` in forge/mechanisms.json"; N1 owns omit it, Readers says "unchanged". Replacement: N1 owns add `forge/mechanisms.json` (the craft-pages row's `cost` only); DoD "cost re-measured after the edit (nonblank lines, bytes, page count)"; Readers "forge/mechanisms.json -- `cost` re-measured (R1)".
3. Blocking. x2 OLD `the shipped index (15 pages, 20 actions) green` never exists: pointer r1 c4 NEW reads "the shipped index green, whatever its page and action count"; part2b today 0 hits. DoD "each OLD hits once before" is red in any order. Replacement: delete x2, K3, the part2b `gone` "(15 pages, 20 actions)", its key note, and x2 in N1, F1 and `similar:`.
4. Non-blocking, Lead's routing. test-case lands first (R1); its d1 says "real personal data never appears, as the `stand` page says." b3 moves that rule off `stand`: the link works one hop through b3's pointer, but misses the home. The edge "absent pages (test-case, onboarding) -> named nowhere" is stale under R1. Pair p1 (test-case.md): OLD `` real personal data never appears, as the `stand` page says. `` NEW `` real personal data never appears, as the `test-data` page says. `` Route: R3 (t-10150PKP's r2, a link one landing early) or this N1 commit as the move's consequence (RULES Continuity) -- the Lead's choice. Edge: "test-case present at landing (R1): its real-data link -> p1; onboarding absent, named nowhere".
5. Fix before merge (one home). d1 Builders "A check sets every field it asserts on, even when it equals the default." restates test-code.md "Each value an assertion depends on is set or named in the test itself; builders and fixtures supply only what no assertion reads.", which d1's mystery-guest bullet already links. Replacement: "- Builders: one base per type with the fewest fields that make a valid record, each state a named variant of it. Why: a base with many fields ties distant checks to its values, and a default can hide a bug that shows only under another value."
6. Fix before merge (reason per rule). Append to the question bullet: "Why: a right on a shared stand is the person's to give; a guess risks other people's data, and waiting idle wastes the run." Saved state: "- A saved signed-in state (cookies, tokens) is a secret: keep it out of the repository and delete it when it expires. Why: whoever reads it is signed in as that account, with no password. Credentials live where the `stand` page says." Masking: "A failure from production turned into a fixture is masked before it enters the repository, since the repository is read by everyone who reads the code."
7. Fix before merge. Criterion 5 "unique per run and worker by the project's pattern or the default" fails a project pattern unique per run only, though the page puts the project's pattern first. Replacement: "created names follow the project's pattern, or with none are unique per run and worker; random data has its seed in the run's output".
8. Fix before merge (E catches each change). The `json` row omits `critic_criteria`, so the five judged criteria are unchecked; b1's NEW is unchecked. Replacement: add `"critic_criteria": [<the five, as revised by 7>]` to the `json` row; stand `present` add `"before step 1. a block names its owner"`; craft-pages `present` add `"\"seeded_set\": null\n    },\n    {\n      \"id\": \"test-data\""` (row right after `stand`).
9. Fix before merge (P32, R4). The page serves a free path but for "write in your record which defaults you took" and "your record lists what was left". Replacements: "say which defaults you took where you report the work, so a person can change them"; "say what was left". Edge: "a free path with no stage -> `make-test-data` and the four action lines; no stage, plan or story word on the page".
10. Non-blocking. Stale after the rulings: N2 "HELD", E "The part3 entry waits for N2 (F2 (a)); F2 (c) deletes it", forks as open questions, K3/K4. Replacement: N2 "sets, F2 (a) ruled: this spec writes the four cells (x3) on the then-current line (R1)"; Forks "ruled 2026-12-12: F1 by R1, F2-F6 (a)"; a Revision r2 block.
11. Fix before merge (R3, F5 (a)). Three pairs, each OLD one hit:
   - bug.md to t-10151PKP: OLD `- A real person's data in a quoted value is masked: evidence outlives the run.` NEW `` - A real person's data in a quoted value is masked as the `test-data` page says: evidence outlives the run. ``
   - test-code.md to t-10149PKP: OLD `own data, unique per run (a run-unique tag where the stand cannot be cleaned), cleaned up the project's way, safe in parallel.` NEW `` own data, made, named and removed as the `test-data` page says, safe in parallel. ``
   - check-selection.md to t-10148PKP: OLD `Data and accounts the project's way first; only what it cannot make is a question at the stop.` NEW `` Data and accounts as the `test-data` page says; only what it cannot make is a question at the stop. `` ("Shared data:" stays: a planning rule.)
12. Non-blocking analog, another node's zone: forge/specs/20261211-test-doubles-page-spec.md d1 "can carry secrets or personal data: mask those before the recording is stored"; it lands after this page, so "as the `test-data` page says" fits t-10149PKP's r2. Named for the Lead to route.
13. Non-blocking. The test-case spec's `similar:` names stand.md's "a case states what it needs from the stand before step 1" and its check-selection twin as this zone's and t-10148PKP's; the draft keeps it on stand (S2) without answering. Replacement Readers line: "stand case-needs rule: unchanged -- a case's stand needs are stand's; the precondition giver is the plan's (check-selection)", or a node the Lead opens.

## Seam and class notes

- manual-pass.md takes b4, b5 and test-doubles' mock pair (rulings) in one N1 commit; OLDs re-grepped after b4/b5.
- Later landings (impact-analysis, api-and-contract, test-doubles) rebase on the cells x3 writes (R1).

## Spot-checks

1. `grep -cF` on HEAD, each 1: stand b1, b2, b3 first and last line, the accounts line; manual-pass b4, b5; craft-pages the three remove lines, `"slices:A22",`, `"slices:A25"`; part2b x1; part3 x3 (four); F5 OLDs bug, test-code, check-selection (two). x2: 0. Controls: `A stand is unsafe to break` 1; `zzzz-no-such-text` 0.
2. d1 extracted (scratchpad/t-10155PKP-1/chk.py): ASCII, no CR, `absent_re` 0 matches, headings in order, every `present` found, the three stand lines substrings of d1. `global_counts`: d1 1 each; stand today `global admin` 1, `shared seeded data` 1, `reaches an artifact` 2, all removed by b1/b3; no other page.
3. Links to `stand` in factory: check-selection (`check_group`), test-code (rerun), both unmoved; control `` `red-analysis` page `` 5 hits in 3 files. Sibling page texts: test-case two links (case needs unmoved; real data, finding 4).
4. Digest vs page: no rule contradicts; Cypress "clean before" is reconciled ("Prepare at the start"); practice 2's "check its invariants" after the read-back is dropped (optional add).
5. Base: `git branch -r` shows ccr-* only, no origin/main; HEAD moved to 0a5ce526 during the review (another session).
6. witness.py: `json` checks count, unique ids and the listed row fields only -- hence finding 8.

## Trail

Read: spec, rulings, witness.py whole; recon sections A-C; pointer r1 lines 8-87, E 160-206; stand.md, manual-pass.md whole; test-code, check-selection, bug by line; craft-pages stand row; mechanisms.json row; P32; RULES Universality; five sibling specs by Grep.
Commands: `grep -cF` per OLD; `python3 -I chk.py` -> `bytes 12037 nonascii [] CR False`, absent_re `[]` x5, headings `[82, 481, 10290, 10386]`; `json.load` craft-pages -> 15 pages; `git rev-parse origin/main` -> "Needed a single revision".
