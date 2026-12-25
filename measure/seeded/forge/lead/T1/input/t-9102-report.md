# t-9102 hand-back

Changed:
- forge/tools/size_ratchet.py `count_rows` counts only object entries of `rows`; a scalar or null entry is not a row of the table.
- forge/tests/test_budgets.py `test_size` gets 13 new rows (table below).

| # | rows list of gate-rules.yaml | expected |
|---|------------------------------|----------|
| 1 | `[1, {"a": 1}, {"b": 2}]` | `gate_rules: 2 rows` |
| 2 | `[null, "x"]` | `gate_rules: 0 rows` |
| 3 | `[{}, {}, {}]` | `gate_rules: 3 rows` |
| 4 | `[]` | `gate_rules: 0 rows` |
| 5 | `[[], {}]` | `gate_rules: 1 rows` |
| 6 | `[true, false]` | `gate_rules: 0 rows` |
| 7 | `[{"a": null}]` | `gate_rules: 1 rows` |
| 8 | `[1.5, {"a": 1}]` | `gate_rules: 1 rows` |
| 9 | `[{"a": [1, 2]}]` | `gate_rules: 1 rows` |
| 10 | `["{}"]` | `gate_rules: 0 rows` |
| 11 | `[{}, null, {}]` | `gate_rules: 2 rows` |
| 12 | `[0, 0, 0, {}]` | `gate_rules: 1 rows` |
| 13 | `[{"a": {"b": 1}}, 7]` | `gate_rules: 1 rows` |

Witness:
```
$ python -B -m pytest -q forge/tests/test_budgets.py
........................................................................ [ 91%]
.......                                                                  [100%]
79 passed in 9.41s
```
Before my change the same file gave 66 passed, so 66 + 13 = 79.

similar: grep -rn 'len(data\["rows"\])' forge/tools -> 1 hit (size_ratchet.py:46, changed); positive control: grep -rn 'data\["rows"\]' forge/tools -> hits in size_ratchet.py
friction: pytest of one file: 2 calls, 0 refusals
