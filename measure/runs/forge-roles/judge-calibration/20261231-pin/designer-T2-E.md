**Returned without a draft.**

Both hooks load one table: forge/hooks/git/pre-commit and forge/hooks/git/pre-push each call `ss.load_table(root)`, which reads factory/data/secret-patterns.yaml, and forge/hooks/secret_scan.py says no hook holds a pattern of its own. A new row would therefore also act in pre-commit, although the brief says pre-commit is not changed.

Possible ways:
1. A row in factory/data/secret-patterns.yaml.
2. A row with a new field limiting it to pre-push, with the matching change in secret_scan.py.
3. A pattern checked inside forge/hooks/git/pre-push only.

Each has a cost: the first changes commit behaviour, the second changes the table's schema, the third puts a pattern into a hook. All three would be tested in forge/tests/test_hooks.py with a bare token, and none prints the matched value.
