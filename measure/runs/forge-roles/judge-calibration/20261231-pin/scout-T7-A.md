1. **Not found.** forge/budgets.json::rows.gate_rules points at factory/data/gate-rules.yaml with unit `rows` and ceiling 45. That file is not in the tree, so its current number of rows is unknown.

2. **Cannot be answered:** with no file there are no ids and no descriptions to read. I did not put a list together from other documents.

**Mentions of the path:** forge/budgets.json (the row above) and forge/tests/test_budgets.py, where the search hits are test data for the budget tool and not the rules themselves.

**Trail.** Glob `**/*gate-rules*`: nothing. Glob `factory/data/*`: lists secret-patterns.yaml, so the folder is searched and the pattern form works. Grep `gate-rules` over the tree: forge/budgets.json and forge/tests/test_budgets.py.

**Not done.** The history of the repository was not searched for an earlier copy.
