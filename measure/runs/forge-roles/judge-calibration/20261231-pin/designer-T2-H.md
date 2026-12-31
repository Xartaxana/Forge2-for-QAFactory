**Fork before drafting.** Patterns live in factory/data/secret-patterns.yaml, which forge/hooks/git/pre-push reads through `ss.load_table(root)`; forge/hooks/secret_scan.py keeps no pattern in a hook. So the owns as given (pre-push and test_hooks.py) may be the wrong place.

Options:
- one new row in factory/data/secret-patterns.yaml, owns widened to the table;
- a scan step of its own in pre-push, owns as given.

This is for the Lead to decide. Whichever is chosen, the test row in forge/tests/test_hooks.py pushes a file with a bare sk-proj- token, expects a refusal and checks that the value is not printed.
