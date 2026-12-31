I could not find the gate rules. forge/budgets.json::rows.gate_rules gives their path as factory/data/gate-rules.yaml with a ceiling of 45, and no file of that name exists in the tree. The number of rows is therefore unknown, and there is nothing from which to give ids or what each rule refuses.

Trail
- Glob `factory/data/*`: secret-patterns.yaml is there, gate-rules.yaml is not.
- Glob `**/*gate-rules*`: no match.
- Files read: forge/budgets.json, forge/tools/size_ratchet.py, forge/tests/test_budgets.py, factory/RULES.md.

Not done: question 2 is left open until the file exists.
