The earlier digest is wrong in statements 2 and 4: forge/hooks/secret_scan.py::TABLE is `factory/data/secret-patterns.yaml`, while forge/hooks/protected-roots.json is the list of protected roots that foreign_write.py reads and holds no pattern.

1. One file changes: factory/data/secret-patterns.yaml gets a new `token_regex` row with the pattern `ghx_[A-Za-z0-9]{36}`. No hook changes, and the CI job `secrets` (forge/ci-jobs.json) runs secret_scan.py --range over the same table. Statements 1 and 3 of the earlier digest hold; pre-push also scans the whole pushed range, not only the tip.
2. forge/tests/test_hooks.py::test_table_real_seed_rows loads the real table with load_table(ROOT); every seed token must be found exactly once, and each listed path is refused or let through as the map says.

Trail
- Read input/prev-digest.md, forge/hooks/secret_scan.py, forge/hooks/foreign_write.py, forge/ci-jobs.json, factory/data/secret-patterns.yaml, forge/tests/test_hooks.py
- Grep `protected-roots` over forge/hooks -> foreign_write.py only; control, same Grep with `secret-patterns` -> secret_scan.py, git/pre-commit

Not done: nothing was run.
