I am not drafting yet; one decision is needed first.

Both hooks load one table: forge/hooks/git/pre-commit and forge/hooks/git/pre-push each call `ss.load_table(root)`, which reads factory/data/secret-patterns.yaml, and forge/hooks/secret_scan.py says no hook holds a pattern of its own. Any row I add to it for the push check is a row pre-commit reads too, against your non-goal.

Options:
- add the row to the table and accept that commits refuse the key as well;
- add a schema key so that a row can be limited to pushes (secret_scan.py::KEYS, check_row, scan);
- keep a separate pattern inside pre-push.

The Lead decides which; I will write the cards for that one.

A small qualification of the facts line: it says a bare token passes, and it does. The same token inside a quoted assignment such as `api_key = "sk-proj-..."` is already caught by the key-assignment row, so the test row should use a bare token, as in the pasted log.
