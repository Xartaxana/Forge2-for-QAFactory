1. factory/data/gate-rules.yaml holds the gate rules (forge/budgets.json::rows.gate_rules, ceiling 45). The file contains an empty list, `{"rows": []}`, so the count is 0 rows of 45.

2. Because the list is empty, there is no rule id to name and no refusal or check to describe.

forge/tests/test_budgets.py also uses this path, in fixtures that write a gate-rules file into a temporary tree.

Trail: Grep `gate-rules` over forge/ and factory/; Read forge/budgets.json, forge/tests/test_budgets.py.

Not done: none.
