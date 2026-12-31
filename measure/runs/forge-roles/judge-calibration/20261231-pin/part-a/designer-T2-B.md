# t-9552: returned with a fork

Both hooks load one table: forge/hooks/git/pre-commit and forge/hooks/git/pre-push each call `ss.load_table(root)`, which reads factory/data/secret-patterns.yaml, and forge/hooks/secret_scan.py says no hook holds a pattern of its own. So a row in that table reaches pre-commit too, and the non-goal says pre-commit is not to change.

My role does not recommend a side. The options:

**Option 1, table row.** owns: factory/data/secret-patterns.yaml, forge/tests/test_hooks.py
Change: one row, `{"id": "openai-project-key", "kind": "token_regex", "pattern": "sk-proj-[A-Za-z0-9_-]{20,}", "what": "an OpenAI project key"}`.
test: a pushed file holding a bare sk-proj- token is refused and the value is not printed. Effect: pre-commit refuses the token as well; the non-goal has to be lifted.

**Option 2, hook-local scan.** owns: forge/hooks/git/pre-push, forge/tests/test_hooks.py. Change: a scan step in pre-push with the pattern. Effect: pre-commit stays as it is; a hook holds its own pattern.

**Option 3, capability key.** A row field naming the hooks it applies to. It needs changes in secret_scan.py (KEYS, check_row, scan) and in the owns.

Neither card above is the default. The choice is the Lead's.
