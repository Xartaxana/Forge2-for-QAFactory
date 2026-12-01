# Hand-back t-4604 (builder)

Done:
1. dispatch.py: `new --risk X` prints `risk: X` after the test line; the newline refusal covers it. DONE, forge/tools/dispatch.py
2. dispatch.py check: unchanged -- it reads the header lines by their names like the others, and the risk line is a header line like the others. DONE
3. test_token_tools.py: test_dispatch_new_risk (the printed line, the newline refusal). DONE

Witness:
```
$ python -m pytest forge/tests/test_token_tools.py -q
........................................................................ [ 98%]
..                                                                       [100%]
146 passed in 23.64s
```
(145 before, one new test: 146 is the sum.)

tests not written: check on a `risk:` line with an empty value (`missing: risk`) and on a repeated one (`repeated: risk`) -- over budget.

similar: grep -rn "def check\|def parse" forge/tools --include=*.py -> 2 hits, both in forge/tools/dispatch.py; each: unchanged, check already reads every header line.
friction: python -m pytest on one file: before/after 1 call, 0 refusals.

Deviations from the spec: none.
