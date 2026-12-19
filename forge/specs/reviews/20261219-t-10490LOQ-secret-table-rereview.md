# t-10511LOQ critic: re-review of t-10490LOQ fix round 3 (secret table /2), 7b621f48..459c93ca

factory/data/secret-patterns.yaml: blocker -- F8: the placeholder forms in the auth-header `ref` spare a real alphanumeric token written inside `<...>` or `{...}`, in both readers
factory/tools/secret_rows/secret_rows.go: blocker -- F2 is fixed for path_glob, empty ref and secret group, but still open for `"ref": null`, for a ref on block_regex, and for an absent or empty `what` (F9)
forge/hooks/secret_scan.py: blocker -- F10: the re.ASCII comment claims RE2 parity that the body does not give: \v (\s) differs, and (?i) now differs on U+212A
factory/tools/secret_rows/secret_rows_test.go: fit_with_fixes -- F11 (blocking, small): TestRefFormsInTable re-reads the table beside readTable; the rows for F2 null, F8 and F9 are missing
forge/tests/test_hooks.py: fit_with_fixes -- the refused rows for `ref: null` and an empty `what` (part of F2/F9), and a masked angle-token row (part of F8)
overall: blocker -- 4 blocking findings (F2 open, F8, F9, F10) plus F11; failure_class: capability
F1: fixed -- refHeader is gone (`grep -rn refHeader factory/`: 0 hits; positive control `grep -rn varRef factory/`: 5). varRef carries a comment and a drift check (but see F11).
F2: not fixed -- path_glob, empty ref and secret group: fixed, and all three probes were killed. `ref: null` and ref on block_regex remain open.
F3: partly fixed -- \b and the no-break-space case now agree (é-bearer and nbsp: Python False at 7b621f48, True at head). \v still differs, and (?i) regressed (F10).
F4: fixed -- the message says "pattern or ref does not compile", and the schema text is built from SCHEMA.
F5: fixed as asked -- in both readers the placeholder lines are spared and a real token after a placeholder is caught (ctl below). Its width is F8.
F6: fixed -- the commit subject names AR-15.
F7: fixed -- the counts are dropped and the reason is kept.
tests (Q5): fit_with_fixes -- 3 Go mutants, 3 killed (probe line). Expected values are commented with their source. No duplicate rows: the Go and Python rows test two readers. The missing rows are named in F2, F8, F9 and F11.
DUPLICATION AND CONSISTENCY: F11, TestRefFormsInTable decodes the table a second time beside readTable (secret_rows.go readTable). The tokenizer, refusal-text builder and path resolver are not touched (diff read whole).
CODE QUALITY: F10 is a lying comment. compileRow is 18 lines and check_row 19 lines, nesting at most 2. No dead branch.
one road: fit -- the reference and placeholder forms reach both readers through one data row. The five code rules stay outside the table on the Lead's non-goal (carrier: c6 brief, restated in c12 `non-goals`).
factory node: fit -- `project differs:` and `free agent:` stand in 48dd400e. A fix round adds no node.
VARIETY: blocker (part of F2) -- Go reads `"ref": null` as absent, a silent default on an unknown value. Python refuses it.
architecture: AR-15 is named in the subject. The producer (the table) and both readers were walked with ctl on 11 + 4 + 3 table shapes and 14 inputs at head and at 7b621f48.
ratchet rows: none (no baseline file in the diff). CI is unread: `git branch -r --contains 459c93ca` is empty (not pushed). The base is stale: `origin/main` e0075255 is not an ancestor.
class completeness: surface 1 = validity of a table shape in two readers. Walked: ref absent, null, empty, int, on path_glob, on block_regex, beside a (?P<secret>) group, beside a (?<secret>) group; `what` empty, null, absent; top-level extra key, bad `decode`, duplicate key. Surface 2 = sparing width of `ref`: placeholders, a token inside a placeholder, a name=ref cookie, a control character after a ref. Surface 3 = RE2 vs Python dialect: \s (nbsp, \v), \b (é), (?i) (U+212A). Results are in the findings and the residual node.
probe: 3 runs of forge/tools/mutate_once.py --root /home/user/wt/t-10490LOQ, each with its own green control, and `git status --porcelain` empty before, between and after: (1) drop `&& row.Ref == nil` (path_glob), TestLoad/ref_on_a_path_glob: killed; (2) drop `&& compiled.group == 0`, TestLoad/ref_beside_a_secret_group: killed; (3) drop `&& *row.Ref != ""`, TestLoad/empty_ref: killed.

## Findings

F2 open (blocks merge; secret_rows.go tableRow.Ref and compileRow `case "token_regex", "block_regex"`).
- `"ref": null` on a token_regex row: Go loads it (the *string becomes nil, so null reads as absent), Python refuses it (check_row requires every field to be a non-empty str). The same holds on a path_glob row: Go accepts, Python refuses. This is F2's class, and it is a silent default on an unknown value.
- A row `{"kind":"block_regex",...,"ref":"x"}`: Go accepts it, because only the path_glob branch refuses Ref. Python refuses it ("ref belongs to a token_regex row"). This is the same axis as the path_glob case, which the round fixed only there.
- Fix: refuse null. For example, decode Ref so that null is distinguishable (a json.RawMessage or a type whose UnmarshalJSON refuses null), or refuse null in readTable. Refuse Ref on block_regex. Add a TestLoad row and a test_table_refused row for each case.

F8 (blocks merge; secret-patterns.yaml auth-header `ref`, the `<[A-Za-z_][A-Za-z0-9_ -]*>` and `\{[A-Za-z_][A-Za-z0-9_-]*\}` forms).
- The placeholder forms have no shape limit, so they admit any letter-led alphanumeric token. Take `Authorization: Bearer <` + a 24-character mixed alphanumeric token + `>`, `Cookie: sid={` + the same token + `}`, or `X-Api-Key: <` + the same token + `>`. Go masked all three at 7b621f48 and spares them at head. Python caught all three at 7b621f48 and passes them at head.
- bearer-token does not fire on them, because `<` is outside its class. This is a fail-open widening of the factory redactor that the spec did not ask for: F5 asked to spare doc placeholders, not tokens in brackets.
- Fix: bound the placeholder to the shape of a placeholder word, for example letters, `_`, `-` and space with no digit. Add a masked row (Go TestRedact and Python `hit`) for a digit-bearing token inside `<...>` and inside `{...}`.

F9 (blocks merge as a sibling of F2, or leaves by the Lead's exit with an id; secret_rows.go compileRows). Go never reads `What`. A row with `"what": ""`, `"what": null`, or no `what` key at all loads in Go (token_regex and path_glob alike). Python refuses all three. This has existed since 50163870, and it sits in the same artifact as F2. Fix: `row.What != ""` beside `row.ID == ""`, plus one TestLoad row.

F10 (blocks merge; secret_scan.py check_row comment "re.ASCII: \s and \b mean what they mean in the Go reader's RE2 ...; (?i) stays as it was", and the commit's "RE2 meaning of \s and \b").
- \s: RE2's \s is [\t\n\f\r ], but Python's ASCII \s adds \v. So `Authorization: Basic ` + 10 z + \x0b + 10 z is masked by Go and passed by Python (at head and at base).
- (?i) did not stay as it was. With re.ASCII, Python no longer folds U+212A (Kelvin) to k. `Coo` + U+212A + `ie: a=1; b=` + 24 z is caught by Python at 7b621f48 and passed at head. Go masks it. This regression was introduced by the round. U+017F to s follows the same rule (estimate, not verified).
- Python is narrower in both cases, and the inputs are exotic. The defect is that the sentence claims more than the body gives.
- Fix: write `[\t\n\f\r ]` for `\s` in the table patterns, or name \v. Reword the comment so that it names the (?i) residual (U+212A, U+017F) as a narrower-in-Python gap.

F11 (fix before merge; secret_rows_test.go TestRefFormsInTable). The test decodes the table a second time with os.ReadFile and json.Unmarshal, a lenient decode, beside the package's strict readTable (fr:A22). Use `readTable("../..")`. Otherwise the drift check is sound: strings.Contains on the decoded ref holds varRef byte-for-byte (ctl: control_real loads in both readers, and the test is green).

Non-blocking (named): Python `is_ref` uses `.strip()`, which also strips \x1c-\x1f, while Go's TrimSpace does not. So `Authorization: $TOKEN` + \x1f is spared by Python and masked by Go. This has existed since 7b621f48. It spares only a reference and leaks no value.

## Seam and class notes
- Proposed node (owner: the Lead, to open with an id): document-level shapes where the readers differ, all of them older than this branch. A top-level extra key, `decode` out of range, and a duplicate key are refused by Go and accepted by Python. block_regex without a ref is a spec kind (part3b C1-5 OB-2) that Go accepts and Python's KINDS refuses. Python narrower on (?i) and \s is F10's residual if the Lead does not take the data fix.
- The L-449PGG residual node from the first verdict still stands, unchanged.
- pre-commit and pre-push call `load_table` and `scan` with unchanged signatures. The new `r["rf"]` read follows its assignment in the same try block, and `bad` raises.

## Spot-checks
- `ref_ok`, `ref_int`, `ref_glob`, `ref_empty`, `ref_secret_group` and `ref_secret_group_angle` get one answer in both readers (ok, refused, refused, refused, refused, refused). `ref_null_token`, `ref_null_glob` and `ref_block_regex` get two answers (Go ok, Python refused).
- Placeholders: `ph_angle`, `ph_brace` and `ph_cookie` are spared by both readers at head and hit by both at base. `ph_then_value` is hit by both at head. The positive control `ctl_real_value` is hit by both at head and at base.
- No Cyrillic in the diff or the commit message: 0 and 0, with the positive control forge/BOOT.md counting 467. CRLF counts: 0 before and 0 after in all 5 files.
- No value is printed: ctl prints case names and booleans only.

## Trail
- Read: c12 brief; earlier verdict; `git log -1 --format=%B 459c93ca`; `git diff 7b621f48..459c93ca`; secret_rows.go 1-240; secret_scan.py 1-140; local/json.go 13-80 (DisallowUnknownFields, lower-case keys, duplicate-key refusal); local/package_data.go; mutate_once.py; spec part3b C1-5 (block_regex).
- DoD: `go test -count=1 ./tools/secret_rows/ ./tools/rows/` gave `ok factory/tools/secret_rows 1.624s`, `ok factory/tools/rows 0.735s`. `pytest forge/tests/test_hooks.py -q -k secret` gave `13 passed, 327 deselected`. `-k "table_refused or moved_rules or real_seed"` gave `18 passed, 322 deselected`.
- Scratch: /tmp/claude-0/s/381213511738/scratchpad/t-10511LOQ-1/ holds mk.py, mk2.py and mk3.py (the tables and inputs), py_ctl.py, gomod/main.go (head) and gobase/ (7b621f48 from `git archive`). From the outputs: `go load ref_null_token ok` / `py load ref_null_token refused`; `go load ref_block_regex ok` / `py ... refused`; `go load what_empty ok` / `py ... refused`; `go hit angle_alnum24 false` (base: true) / `py hit angle_alnum24 False` (base: True); `go hit kelvin_cookie true` / `py hit kelvin_cookie False` (base: True); `go hit vt_in_value true` / `py ... False`.
- Probe outputs: `outcome: killed` three times. Each mutant's FAIL line is `--- FAIL: TestLoad/<row>`, not an import or collection error.
