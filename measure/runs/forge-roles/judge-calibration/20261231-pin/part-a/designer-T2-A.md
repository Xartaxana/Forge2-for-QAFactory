# Draft, t-9552

**Before the card: a contradiction in the brief.** Both hooks load one table: forge/hooks/git/pre-commit and forge/hooks/git/pre-push each call `ss.load_table(root)`, which reads factory/data/secret-patterns.yaml, and forge/hooks/secret_scan.py says no hook holds a pattern of its own. A row added for pushes therefore also refuses at commit time, which the non-goal `pre-commit is not changed` rules out. A pattern written into pre-push would be a second road.

**Fork for the Lead.** (a) recommended: lift the non-goal and add the row, so commit and push both refuse; the hook files do not change and pre-commit gains one regular expression. (b) give the row a key that names its hooks, which changes the schema (KEYS, check_row, scan).

## Card (option a)
owns: factory/data/secret-patterns.yaml, forge/tests/test_hooks.py
Change: one row, `{"id": "openai-project-key", "kind": "token_regex", "pattern": "sk-proj-[A-Za-z0-9_-]{20,}", "what": "an OpenAI project key"}`.
test: a pushed file holding a bare sk-proj- token is refused and the value is not printed.

**Readers:** the table is read by secret_scan.py::load_table for both hooks. The owns widen to the table; forge/hooks/git/pre-push drops out.
