# Build report t-10172PKP: test-case and test-data pages

dispatch check: clean. (1) claims: pointer landed, yaml has read_when and actions -- holds (grep read_when, 'test-code' row); each OLD hit once before -- holds (script asserted 1 hit per OLD, span, remove line). (2) fit. (3) none. (4) mechanism: factory/data/craft-pages.yaml (MECH), forge/mechanisms.json (MECH).

Commits: 2d72b0ba test-case (page, row, p1, cost); second commit test-data (page, row, make-test-data action, b1-b9, x1, x3, cost, this report). Both: axis 1: n/a (advice pages and index; no code reads them yet); tier: builder.

Items: test-case N1 DONE; test-data N1 DONE. Files: owns only.

Witness: python3 -I td-1/witness.py <wt> <spec> -> PASS for test-case and PASS for test-data on the final tree. Negative control: "never a global admin" changed to "never an admin" in test-data.md -> witness reported missing key and count 0, exit nonzero; restored, PASS.
Other: craft-pages.yaml json.load ok, 17 pages, ids unique; ci.py --only refs, size, carry, words each green (the combined comma form is "not a built row"; ran one by one).

Cost re-measured (cost.py, grep -cv '^ *$', wc -c, json page count): after test-case 481 lines, 19257 bytes, 16 pages; after test-data 506 lines, 20604 bytes, 17 pages (How checked 6 x 17 = 102 lines, 881 x 17 = 14.98 KB).
Sizes: test-case.md 14356 B (spec said 14,385 - 25 = 14,360; 4 B off, witness passes); test-data.md 12612 B; stand.md 5591; manual-pass.md 8814.

Deviations: none. Findings: spec says 15 pages; tree had 15, so the page count after test-case is 16 and after test-data 17. mechanisms.json cost text "about 13.2 KB" is 881 x pages; I scaled it.
Beyond given: factory/data/craft-pages.yaml, mechanisms.json cost text, critic's build.py (reference), part3 cells.
similar: n/a -- no tool code (one-off scripts in scratchpad).
friction: n/a -- no tool a role calls.
carry: skipped per dispatch.
estimate: none; factory code lines: none (pages only).
