Question 1. The budget names factory/data/gate-rules.yaml (forge/budgets.json::rows.gate_rules, ceiling 45). There is no such file in this tree. Since it is not there, there are 0 rows against the ceiling of 45 (the size tool would print this case as `absent: 0`).

Question 2. There are no rule ids to list, for the same reason: no file, so no gate rule exists in this tree as far as this row is concerned.

Other mentions: forge/tests/test_budgets.py builds its own gate-rules rows in temporary trees (a test fixture, not the real file).

A caveat for whoever creates the file: its name ends in .yaml, but forge/tools/size_ratchet.py::count_rows reads it through ratchets.read_json, so it has to hold JSON with a `rows` array.

Trail: Glob `**/*gate-rules*` (no match); Grep `gate_rules|gate-rules` over forge/ and factory/; Read forge/budgets.json, size_ratchet.py.

Not done: no run of size_ratchet.py.
