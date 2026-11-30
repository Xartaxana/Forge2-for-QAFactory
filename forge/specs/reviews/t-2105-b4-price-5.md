verdict: blocker
reviewed: 82e1d46 (range e555e70..82e1d46), card B4 number contract (D-3), plan verdict t-2105-b4-number-contract-plan.md
failure_class: capability (two small fixes; the number contract itself holds)

N1: fit -- one mask `NUMBER = \d{1,12}(\.\d{1,12})?` serves `add_rate` and `parse_row`; raw text from `json.loads(parse_float=Raw, parse_int=Raw, parse_constant=refuse, object_pairs_hook=one_object)`; every present rate key must be a Raw that fully matches; `_d` and `Decimal` come from the raw text; any failure raises `<file>:<line>: not a rate row` from `read_rows`, so the whole file is refused. Reproduced: control run green, mutant M1 (float in the sum) killed.
N2: fit -- `token_why` returns `unmeasured` above `MAX_TOKENS = 10**12`; `prompt_over` keeps `positive`; `bucket` unchanged; a 4301-digit count in runs.jsonl refuses `runs.jsonl:1` (probe below). Mutant M2 (bound off by one) killed. No row holds the 4301-digit case (finding 3, not blocking).
N3: fit -- rate 999999999999.999999999999 x 10^12 tokens gives a finite float and `show` prints USD (row test_token_bound_and_finite_price). N3 has no own code (finiteness follows from the mask and the bound), so no separate mutant; the cap of 3 mutants per verdict was spent on N1, N2, N4.
N4: fit_with_fixes -- add-rate and seeded.append write a line feed first when the last byte is not one; existing bytes unchanged (rows assert `startswith(before)`); `check --base HEAD` -> `rates: append-only holds`. Mutant M3 (no lead line feed in add_rate) killed. Fixes: finding 1 (copy-paste of the block) and finding 2 (words.py row).
tests: fit_with_fixes -- every awkward input of the card line is a row (list under Spot-checks); new rows take 0.01-0.02 s each, test_score.py whole 1.95 s; the words.py row has no killing power on the dangerous direction (finding 2).
DUPLICATION AND CONSISTENCY: blocker -- finding 1.
CODE QUALITY: fit -- no function over 60 lines or 3 levels in the diff; `parse_row` is 10 lines.
VARIETY: fit -- an unknown or malformed value refuses the file with file:line or returns `unmeasured: <why>`; no silent default, no hand-off.
one road: fit -- no language, project or case branch in the diff.
class completeness: N4 class walked over the appenders named by the card and the dispatch: price.add_rate (fixed), seeded.append (fixed), journal.py:201 (already had the guard; row added, passes), words.py append (not an appender: it re-renders the whole registry and refuses a non-canonical file, registry unchanged), forge/tools/ci.py:163 (GitHub output file, written once per step into a runner-created file, never read back by a forge reader: not in the N4 class, no fix owed).
probe: M1, M2, M3 on a byte copy of measure/tools and forge/tools|tests in the scratch directory (never in the worktree), sha256 compared after each restore: all three restored OK.

## Findings

1. BLOCKING (copy-paste). The six-line "seek to end, read last byte, lead = b'\n' if missing" block now exists three times: forge/tools/journal.py:201-208 (base), measure/tools/price.py add_rate (the `with open(path, "a+b")` block) and measure/tools/seeded.py append. A fourth appender will copy it again, and a fix to one (for example a CRLF last byte) misses the others. Smallest fix: one function, e.g. `append_bytes(path, data)` in forge/tools/journal.py (seeded.py already imports journal; price.py already puts forge/tools on sys.path), called by price.add_rate and seeded.append; journal.py's own write calls it too in the same round, or, if journal.py is outside the builder's owns, the Lead opens that convergence as a node with an executor.

2. BLOCKING (test row, words.py). forge/tests/test_words.py `test_add_after_a_missing_line_feed` is `xfail(strict=True)` asserting that add succeeds and leaves W-1, W-2. Measured: `add` exits 2 with `refused: forge/owner-words.yaml is not canonical`, registry bytes unchanged. That refusal is already the card's error direction (toward refusing, never a merged row), so the row records a defect that does not exist. Worse, it cannot catch the defect that matters: a words.py that joined the two records and returned 0 would also fail the assertions, the xfail would still "pass", CI green. Smallest fix: drop the xfail and assert the safe behaviour:
   `before = open(os.path.join(root, words.REG), "rb").read()`; `code, out = run(root, "add", "-", stdin=...)`; `assert code == 2 and "not canonical" in out and open(os.path.join(root, words.REG), "rb").read() == before`. The analog report then reads "words.py: refuses, registry unchanged; no fix owed".

3. NOT BLOCKING (N2 row). N2 says a count over 4300 digits refuses its file naming file:line. The behaviour holds (probe: `runs.jsonl:1: not a runs.jsonl line`) but no row holds it; the builder's "already green" is a statement about the code, not a row. Smallest fix: one tuple in the existing table of test_broken_line_is_a_refusal_naming_it: `("runs.jsonl", '{"tokens": {"m-a": {"in": %s, "out": 0, "cache_read": 0, "cache_write": 0}}}\n' % ("1" * 4301))` (line 2 expected, already the table's rule).

4. NOT BLOCKING (naming). The commit message 82e1d46 names no AR invariant; the diff touches the token reader `token_why`, whose docstring cites AR-27/AR-28. No reader is starved. Fix: name AR-27/AR-28 in the merge text.

## Seam and class notes
- `parse_row` converts non-rate Raw numbers back (`float` if `.eE` in the text, else `int`), so `prompt_over` keeps its old reading: probe `2e5` and `200000.0` refuse (`200000.0 is not a positive integer`), `200000` reads as int. A 4301-digit `prompt_over` raises ValueError inside the `try` of read_rows: refused as `not a rate row`.
- `"in": null` and `"in": true` now refuse the file (not Raw): the card's "must be a JSON number" read as written.
- `localcontext(prec=100)` covers the sum; the comparison `abs(total - harness) <= tol` runs at prec 28. Walked: the tolerance is at least 5e-25 of the total (d <= 12, rate < 10^12) and the harness is a float (granularity 128 near 10^18), so the prec-28 subtraction cannot flip `agree` inside N1/N2. The prec-100 context is therefore not load-bearing on any current row (not a finding; noted for the next reader).

## Spot-checks
Awkward inputs of the card line, each found as a row (forge/tests/test_score.py):
- `"in": 1e-7`, `-3.0`, `1E400`, `1234567890123`, `"3"`, `"in": 3.00, "in": 1e-7` (duplicate key), `"in" : 1e-7` -> HAND rows of test_hand_row_outside_the_mask_refuses_the_whole_file, each matching `<file>:3: not a rate row`. The bad row follows a good row of the same model, so an older row would have priced: the refusal is file-wide.
- add-rate `--in` 13 digits (`"1"*13`) and `"0." + "1"*13`, file unchanged -> test_add_rate_refuses_what_its_reader_misreads.
- rates `3` / `3.00` vs harness 3.01 -> yes / no; `123456789012.000000000001` x 10^6 vs 123456789012 -> no -> test_exact_decimal_and_written_precision. Control: a float sum says agree (probe printed `float sum agree would be: True`).
- 10^12 priced (3000000.0), 10^12 + 1 unmeasured -> test_token_bound_and_finite_price.
- no trailing line feed -> two rows; empty file -> one row, no leading blank line -> test_add_rate_appends_after_a_missing_line_feed and test_seeded.py::test_append_after_a_missing_line_feed.
Bad row BEFORE a good one (dispatch ask), probe: `1e-7`, `null`, `true`, `3.0e0`, `012`, duplicate `out` on line 2 of a file whose line 3 is a good m-a row -> all Refuse naming line 2; nothing priced.
Builder claims: one mask constant (read, true; the old `re.search(r'"%s": *-?\d+...` key regex is gone: grep `re.search` in price.py shows only the `[.eE]` test, positive control: the same grep finds it); 153 passed (reproduced, 84.45 s here); appender rows 1 passed, 1 xfailed (reproduced); `check --base HEAD` green and plain `check` a usage error (reproduced).

## Trail
- `git diff e555e70..82e1d46` (6 files, +129 -16); card line `- number contract (D-3;` read whole.
- `python -B -m pytest forge/tests/test_score.py forge/tests/test_seeded.py -q --durations=5` -> `153 passed in 84.45s`; slowest are pre-existing test_seeded.py::test_due rows (6.0-7.9 s), none from this diff.
- same files `-k "hand_row or exact_decimal or token_bound or missing_line_feed or add_rate_refuses" --durations=12` -> `32 passed, 121 deselected in 1.29s`, slowest new row 0.02 s.
- `pytest forge/tests/test_token_tools.py forge/tests/test_words.py -k missing_line_feed` -> `1 passed, 213 deselected, 1 xfailed`.
- scratch probe.py -> bad-first rows all `Refuse ... :2:`; `4301 digits -> Refuse ...runs.jsonl:1: not a runs.jsonl line`; prompt_over probes as above.
- scratch wprobe.py (world of test_words, last line feed stripped, add W-2) -> `2 refused: forge/owner-words.yaml is not canonical ... unchanged: True`.
- `python -B measure/tools/price.py check --base HEAD` -> `rates: append-only holds`; `check` -> `error: the following arguments are required: --base`, exit 2.
- scratch tree control: test_score.py `66 passed`, test_seeded.py `-k missing_line_feed` `2 passed`.
- M1 `Decimal(row[k])` -> `Decimal(float(row[k]))`: `FAILED test_exact_decimal_and_written_precision` (`'yes' == 'no'`), outcome killed.
- M2 `v > MAX_TOKENS:` -> `v > MAX_TOKENS + 1:`: `FAILED test_token_bound_and_finite_price`, outcome killed.
- M3 add_rate `lead = b"" if f.read(1) == b"\n" else b"\n"` -> `lead = b""`: `FAILED test_add_rate_appends_after_a_missing_line_feed[before0-2]`, outcome killed.
- `sha256sum -c base.sha` after the mutants -> price.py OK, seeded.py OK.
- `grep -rn "seek(-1, 2)" forge measure` (non-test) -> journal.py:205, price.py:260, seeded.py:420 (finding 1).
