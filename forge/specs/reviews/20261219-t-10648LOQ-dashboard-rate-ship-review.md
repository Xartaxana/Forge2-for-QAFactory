# Review t-10648LOQ: N7b rate ship (w/t-10645LOQ, 93200276..fd8803bd)

Critic review of builder t-10645LOQ against draft-b N7b (forge/specs/20261219-dashboard-free-cut-draft-b.md) and the n7b brief. Tree /home/user/wt/t-10645LOQ, HEAD fd8803bd.

## Verdict lines
- measure/tools/price.py: blocker -- F1 (the `ship` CLI exit code, the only thing job `rates` reads, survives a mutant) and F2 (`shipped()` is a second row-line reader beside `read_rows`)
- factory/data/rates.yaml: fit -- byte-equal to `ship` output (`ship --check` green); Go `ParseRates` reads it as the same 6 rates as the line form of measure/rates.yaml (scratch test, Trail)
- forge/ci-jobs.json: fit -- ci.py:205 runs a job with `shell=True`, so `&&` chains; the job command ran green locally
- forge/mechanisms.json: fit -- all 7 fields present (id, protects, origin, cost, pays, detector, skip); inserted after N3's `factory/tools/dashboard` row; additive, nothing reordered (serial order N3 -> N7b -> N4 kept)
- forge/tests/test_score.py: fit_with_fixes -- F1 needs a row here (blocking); F3 is a guard against a vacuous loop (non-blocking)
- tests (Q5): fit_with_fixes -- 2 of 3 mutants killed, 1 survived (F1). Expected values come from N3's price_cases.json `expect`. `at` and `extra` both carry weight: dropping either changes 3 of the 9 cases (Trail). No duplicate row; no new file. The file runs in 24.77 s
- one road: fit -- one writer (`ship`), and `add-rate` reaches it through the same function. No language, project or currency name in code. Her currency/rate goes through the correction row (Go side, unchanged)
- factory node: fit -- the hand-back carries `project differs:` (USD list, her rate in her correction row) and `free agent: no` (package-time forge command)
- VARIETY: fit -- an unknown value is never passed on silently. An absent source is refused (`no rates file`). A malformed source row is refused by `read_rows` before any byte is written. An absent or differing copy turns `--check` red and names the door `run price.py ship`. A row with a missing kind is copied as written, and both sides then read that kind as unknown (case `a kind with tokens and no rate is unmeasured, never 0`)
- architecture: fit_with_fixes -- the diff touches AR-14 (one writer per store: `ship` alone writes factory/data/rates.yaml; my search found no other writer, Spot-checks) and AR-28 (absent source refused, never a default). Neither commit nor the hand-back names an AR-n (F4, non-blocking); no reader starved
- DUPLICATION AND CONSISTENCY: blocker -- F2. The `"rates: factory/data/rates.yaml"` literal at price.py:382 repeats the SHIPPED path as text (part of F1's fix)
- CODE QUALITY: fit -- no new function over 60 lines or 3 nesting levels (`shipped` 8 lines, `ship` 11 lines); no dead branch; `ship` returns [] in write mode and `add_rate` ignores it (a write either succeeds or raises: not an unread result)
- ratchet rows: none -- the diff touches no forge/baselines file
- exclusions that stay: none
- class completeness: walked: every caller of `price.main`, `price.add_rate` and `price.ship` in forge/tests and measure; every Python writer under factory/data; the sibling axes of F1 (`check` exit code: already a row, test_score.py:214-215) and of F2 (the same filter in `read_rows`, price.py:95,98)
- battery: absent token kind -> case `a kind with tokens and no rate is unmeasured, never 0` (row). Tier edge -> `haiku at 100000 prompt tokens` (row). Empty correction path -> n/a: Python has no correction file; this is N3's Go `withCorrection` (`path == ""`). Missing rate -> `speed fast with no row` (row). A sum with one part unknown, and a comparison of two sums -> n/a here: these are the sum-kind cases, which by the non-goals are not Python's in N7b. No edge is missing for forge/batteries.json
- probe: 3 runs -- 2 killed, 1 survived (F1); tree clean and factory/data/rates.yaml sha256 d4f5268a... unchanged after each run

failure_class: capability

## Findings
F1 (blocks merge; measure/tools/price.py:383, forge/tests/test_score.py:213). Job `rates` relies on one thing: the exit code of `price.py ship --check`. No test calls `main(["ship", ...])`; `test_ship` calls `price.ship()` directly. Input: mutant `return 1 if bad else 0` -> `return 0` in the `ship` branch of `dispatch`. Result: test_main_runs_each_command passes 6/6, outcome survived. Failure scenario: a drifted package copy then leaves CI green. Fix: add two rows to the existing table (SHIPPED is already patched to tmp there): `(["ship", "--check"], False, 1, "is absent, not")` and `(["ship"], False, 0, "written")`. Print the path from SHIPPED (relative to ROOT) rather than the literal at line 382, so the output names the file that was actually checked.

F2 (blocks merge, A22 second reader; measure/tools/price.py:228 vs :95,:98). `shipped()` re-reads the file with its own copy of the row-line grammar: blank lines and lines starting with `#` are skipped, then `strip()[1:]`. `read_rows` already holds that grammar. Today they agree, because `read_rows` runs first and refuses any line it would not read. Failure scenario: suppose `read_rows` learns to skip a new non-row line form, such as a YAML `---` marker. `shipped()` would then copy that line into the JSON array. The package file becomes invalid JSON, Go `Load` returns `no rate list` and every price shows unmeasured. `ship --check` would stay green, because the copy matches its own bad output. Fix: `read_rows` keeps each row's raw text (for example `row["_text"]`), and `shipped()` builds the array from `read_rows(path)`, giving one read and one grammar.

F3 (non-blocking; forge/tests/test_score.py:974). The loop over `kind == "bucket"` cases passes on zero cases. If N3's file renames the kind, the Python half of "cases green on both sides" checks nothing and still passes. Fix: assert that the count of bucket cases is above 0.

F4 (non-blocking; hand-back and commits). (a) The hand-back says "All 10 bucket cases pass"; price_cases.json holds 9 bucket cases (Trail), so the claim does not reproduce. (b) fd8803bd changes factory/data/rates.yaml, a MECH path, and carries no `axis 1:` / `axes:` line. (c) Per-function complexity figures were not reported, as the duty asks; `similar:` admits there was no search. (d) No AR-n is named (see architecture line).

## Seam and class notes
- add_rate's new parameter `out=None` is additive; its existing callers (test_score.py:114,116,132,203) pass a tmp path and do not ship. Only `dispatch` passes SHIPPED.
- The builder's own finding: only test_main_runs_each_command calls `price.main` (the `cx` fixture calls `arm.main collect`, and that never reaches `add_rate`). The fix covers every caller. Positive control: the same grep finds the `price.add_rate` and `price.ship` calls.
- N4 must keep the `{"rows": [...]}` top-level form. Its Load caller passes the list path; no Go constant names the file yet.
- CI has not run: the branch is not pushed. The ratchets (size_ratchet MECH row, lint, crap) belong to the branch CI run, which is owed before merge. I did not re-run them.

## Spot-checks
- Red-before: `ship` is absent on base. Read at `git diff`: the subparser line was added at price.py:368. This is a door-level red, not an import red.
- One writer: a grep for `"factory", "data"|factory/data/` over forge/tools/*.py and measure/tools/*.py finds price.py as the only writer (size_ratchet and words only read). The positive control is the same grep hitting price.py:21. A repo grep for `data/rates.yaml` in *.py/*.go/*.json/*.yml outside archive hits only mechanisms.json and the tests' tmp names. Control: the same shape for `free-stages.yaml` gives 10 hits.
- Go reads the shipped bytes: scratch copy of factory/ plus a throwaway test (zz_ship_test.go, in my scratch only). `ParseRates(factory/data/rates.yaml)` equals `ParseRates(measure/rates.yaml)`, 6 rows. The control `{"rows": [], "extra": 1}` is refused.
- Cyrillic: 0 in the diff and the commit messages (python regex over U+0400-U+04FF; control string of 2 letters -> 2).
- Lint: lint_ratchet is pyflakes, with no line-length rule. Line 237 (157 chars) is not a finding.

## Trail
- Read: crn7b and n7b briefs, the n7b hand-back, draft-b N3/N7b and the readers section, `git diff 93200276..fd8803bd` (5 files), price.py 75-130 and 376-394, test_score.py 195-235 and 275-292, price.go 68-132 and 170-200, local/json.go DecodeJSON, ci.py:205, mutate_once.py.
- Before: `git status --porcelain` empty; factory/data/rates.yaml sha256 d4f5268a7c034b3c77fde8557e69252454099d29e531ac0763f1784ce9c50b51.
- DoD control: `232 passed in 24.77s` / `rates: factory/data/rates.yaml matches` / `exit 0`.
- Job command: `price.py check --base 93200276 && price.py ship --check` -> `rates: append-only holds` / `rates: factory/data/rates.yaml matches` / exit 0.
- Mutant 1: price.py `return [] if have == want else` -> `return [] if True else`, test_ship: control `1 passed`, mutant `FAILED ... assert ([])` at :960, `outcome: killed`.
- Mutant 2: price.py `        ship(path, out)  # one road` -> `        pass  # one road`, test_ship: control `1 passed`, mutant failed at :966, `outcome: killed`.
- Mutant 3: dispatch `ship` branch `return 1 if bad else 0` -> `return 0`, test_main_runs_each_command: control `6 passed`, mutant `6 passed`, `outcome: survived`.
- After each run: status empty, sha256 d4f5268a... unchanged.
- Scratch /tmp/claude-0/s/381213511738/scratchpad/t-10648LOQ-1/at.py: `bucket cases 9 with at 1 with extra 3`. Dropping `at` changes `the latest row at or before at` (3.0 vs 2.0). Dropping `extra` changes 3 cases.
- Go: `go test -run TestZZShipped` in the scratch copy -> `rows 6 equal; extra key refused`, PASS.
