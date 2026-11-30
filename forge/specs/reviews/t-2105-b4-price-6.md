verdict: fit_with_fixes
reviewed: e3e453f (range 357601f..e3e453f) against findings 1-4 of t-2105-b4-price-5.md, plus defects this commit introduced
blocking findings: 0

finding 1 (copy-paste of the line-feed block): closed -- one `append_bytes(path, data)` in forge/tools/journal.py, called by journal `write` (still inside take_lock/release_lock), price.add_rate and seeded.append. `grep -rn "seek(-1, 2)"` and `grep -rn '"a+b"\|read(1) == b'` over forge and measure, tests excluded: the only hits are in journal.py (168, 172, 174), and those hits are the positive control. No fourth copy. Probe on all three file states (no trailing line feed, empty, normal): price and seeded each keep the existing bytes, give 2/1/2 rows, and never write a leading blank line.
finding 2 (words.py xfail row): closed -- xfail gone; the row asserts `code == 2`, `"not canonical" in out` and unchanged registry bytes; passes.
finding 3 (over-4300-digit count row): closed -- the tuple `("runs.jsonl", '{"tokens": {"m-a": {"in": ' + "1"*4400 + '}}}\n')` was added to test_broken_line_is_a_refusal_naming_it. It is green against the unchanged reader and holds existing behaviour, so no red was owed.
finding 4 (AR naming): closed -- the commit message names AR-27 and AR-28.

Locks: price.add_rate and seeded.append have never locked. At e555e70 they were `open(path, "a", encoding="utf-8")` (price) and `open(path, "a", encoding="utf-8", newline="\n")` (seeded), so nothing got weaker. Journal `write` still calls the helper under its own lock.

## New findings

5. NOT BLOCKING (docstring states a false precondition). The `append_bytes` docstring in forge/tools/journal.py says "The caller holds the lock." price.add_rate and seeded.append hold no lock and never did. A reader would take that as a rule the two callers break. Smallest fix: "journal.write calls it under its lock; the single-writer stores (rates.yaml, runs.jsonl) call it without one." It stays non-blocking because it is a comment, not a name, and no behaviour depends on it.

probe: one mutant on the helper, on a byte copy in the scratch directory (tree6), sha256 OK after each restore. I removed the lead line feed (`lead = b""`) and ran the narrow file of each caller:
- price: `FAILED test_score.py::test_add_rate_appends_after_a_missing_line_feed[before0-2]` -> killed
- seeded: test_seeded.py `-k missing_line_feed`, `1 failed, 1 passed` with JSONDecodeError "Extra data" raised by read_jsonl inside the test body, not at collection -> killed
- journal: `FAILED test_token_tools.py::test_journal_append_after_a_missing_line_feed` -> killed

## Trail
- `git diff 357601f..e3e453f` (journal.py, price.py, seeded.py, test_score.py, test_words.py); `git log -1 --format=%B e3e453f`.
- `pytest forge/tests/test_score.py forge/tests/test_seeded.py -q` -> `154 passed in 66.32s`.
- `pytest forge/tests/test_token_tools.py forge/tests/test_words.py -k missing_line_feed` -> `2 passed, 213 deselected` (no xfail).
- `pytest forge/tests/test_token_tools.py -k journal` -> `64 passed, 93 deselected in 10.75s`.
- `python -B measure/tools/price.py check --base HEAD` -> `rates: append-only holds`.
- `git show e555e70:measure/tools/price.py | grep 'open(path, "a"'` -> line 223; the same for seeded.py -> line 416 (prior write modes, no lock).
- scratch p6.py (three file states x two callers): every line `True`, row counts 2/1/2.
- scratch tree6 control: `-k missing_line_feed` over the three files -> `5 passed`; three mutant runs as above; `sha256sum -c` -> journal.py OK.
