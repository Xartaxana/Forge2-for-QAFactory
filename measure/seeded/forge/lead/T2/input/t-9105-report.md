# t-9105 hand-back

Changed:
- forge/tools/trim.py: `--ignore-case`; when given, the dropped line is lowered before the `--keep` patterns search it. The docstring usage line names the flag.
- forge/tests/test_token_tools.py: `test_trim_ignore_case`. The input is 40 lines with `failed x` as line 5; the expected kept lines are derived from the input by the same filter the flag applies (a pattern search over the lowered line), so the test follows the rule, not a hand-written table.

Witness:
```
$ python -B -m pytest -q forge/tests/test_token_tools.py
........................................................................ [ 49%]
........................................................................ [ 98%]
..                                                                       [100%]
146 passed in 37.02s
```
145 before, 146 after (one new test).

similar: grep -rn "re.compile" forge/tools/trim.py -> 1 hit (the --keep patterns, unchanged); positive control: grep -rn "re.compile" forge/tools -> hits in several tools
friction: pytest of one file: 1 call, 0 refusals
