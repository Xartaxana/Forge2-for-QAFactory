**Which file, how many rows.** The budget row forge/budgets.json::rows.gate_rules names factory/data/gate-rules.yaml, ceiling 45. The file is missing from the tree; a row count cannot be given.

**Ids.** None can be listed, the file being absent.

**A defect in the row itself.** The path ends in .yaml while forge/tools/size_ratchet.py::count_rows parses it as JSON (ratchets.read_json). The row is therefore malformed: it must be changed to a .json path before the ceiling can mean anything.

**Mentions.** forge/budgets.json (the row); forge/tests/test_budgets.py (a test file that uses the path in its fixtures).

**Trail.** Glob `**/*gate-rules*`: empty. Glob `factory/data/*`: shows secret-patterns.yaml. Grep `gate-rules` over the tree. Read size_ratchet.py::count_rows.

**Not done.** No tool was run.
