# Draft, t-9552

Both hooks load one table: forge/hooks/git/pre-commit and forge/hooks/git/pre-push each call `ss.load_table(root)`, which reads factory/data/secret-patterns.yaml, and forge/hooks/secret_scan.py says no hook holds a pattern of its own. A table row would also change pre-commit, which the non-goal forbids. That is a fork for the Lead, but I recommend the hook-local way and have drafted it.

## Card 1
owns: forge/hooks/git/pre-push, forge/tests/test_hooks.py
Change: after the table scan, pre-push checks the added lines against `sk-proj-[A-Za-z0-9_-]{20,}` and refuses with path and line, never the value.
test: a push of a file with a bare sk-proj- token is refused; a commit of it passes.

**Forks:** (a) hook-local pattern, drafted above, recommended; (b) a table row, which pre-commit would read too. The Lead may overrule.
