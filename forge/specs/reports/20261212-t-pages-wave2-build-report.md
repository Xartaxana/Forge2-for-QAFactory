# Build report t-10175PKP: page wave 2 (impact-analysis, api-and-contract, test-doubles, page sections)

dispatch check: clean. (1) claims: each spec's OLDs hit once on the tree the earlier landings left (asserted by the build script, 0 misses); api-and-contract owns impact-analysis for pair b3: holds. (2) parts fit. (3) outside owns: none. (4) mechanism paths: factory/data/craft-pages.yaml, forge/mechanisms.json, commits b6cdb6bd, 93036c56, f04e73e7, 1f1ac417 (tier: builder; axis 1: n/a, advice text no code reads).

## Items
- impact-analysis spec: DONE, b6cdb6bd. Page (12410 B), pairs c1-c3, r1, r2, g1-g4, d-a..d-c, d1-d3 (part2b, part3, part10). Sizes: check-selection 16893->16677, requirements 21017->21135, regression 5943->5066.
- api-and-contract spec: DONE, 93036c56. Page (15853 B), levels b1, b2 (3852->4208), impact-analysis b3, row after automate, actions check-api, check-contract, part3 plan/tests cells, map line.
- test-doubles spec: DONE, f04e73e7. Page (14629 B), a1-a3, t1-t3, m1, row after test-code, automate criterion, action make-doubles, cells, map line. automate 8253->7238, test-code 17800->17449, manual-pass 8814->8722.
- page sections spec: DONE, 1f1ac417. a1-a4, b1-b4, c1-c6, action reproduce-report, read_when on bug, red-analysis, stand, two criteria. regression 5066->8737, bug 10425->15341, test-design 12726->18597.
- craft-pages cost by command (`grep -c .`, `wc -c`): 523/21693 (18 pages) -> 548/23297 (19) -> 570/24514 (20) -> 579/25087 (20); How-checked figures 6 lines and 0.88 KB per page (existing ratio) -> 120 lines, 17.6 KB.
- craft-pages.yaml 20604 -> 25087 B, json.load ok, ids unique, every read_when id an actions id. R10: actions rows appended in order.

## Witness (python3 -I witness.py <root> <spec>), final tree
- PASS: api-and-contract, test-doubles, page-sections, test-case, test-data.
- impact-analysis: FAIL on two keys changed by design by the api-and-contract spec: `the `levels` page` (its section B pair b3 rewrites that sentence to `api-and-contract`) and global count `` `impact-analysis` page`` others 0 (api-and-contract.md A, line "is the `impact-analysis` page's work"). Its other keys PASS (it passed alone at its landing).
- stage-task-pointer: FAIL on five `read_when` byte keys changed by design: check-selection and regression (impact spec D d-a, d-b: `impact` dropped), bug, red-analysis (page-sections D d2: `reproduce-report`), stand (D d3: `run-regression`).
- Negative control: copy in temp with "A green build does not bound the radius" altered -> witness reports `missing 'a green build does not bound the radius'`, rc 1.
- ci.py: refs green, size ok, carry green, words ok (one job per call, after the last edit). factory files: no byte > 0x7F, no CR (13 files). git diff --stat f1db163c...HEAD: only owns plus this report.

## Deviations
- part2b map lines: kept in landing order after the test-design line (impact, api, doubles); the test-doubles spec said "after the test-design line", the api spec said after impact's line if present; I applied the api rule to both.
- part3 test-doubles cells: anchors `api-and-contract, automate, regression,` and `red-analysis, automate, questions-to-person` (count of `automate, test-doubles, ` = 2).

similar: Grep over factory/craft for the phrases moved (global_counts of each E) -> witness PASS; each: reused. Positive control: the negative control above.
friction: none measured; builds by scripts (scratchpad/t-10175PKP-1/lib.py, b1-b4.py) asserting one hit per OLD.
carry: skipped -- craft-page nodes of accepted specs; no card carry rows.
estimate: none (no factory code; text only). Needed beyond the given basket: forge/specs/20261211-stage-task-pointer-spec.md, test-case and test-data specs (witness runs), craft-pages.yaml, mechanisms.json.
No loop or process left running.
