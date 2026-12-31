# Draft, t-9554

The header line is made by forge/hooks/budget.py::caps_text; dispatch.py::caps_line only calls into the hook. The card therefore changes the text where it is made.

## Card 1
owns: forge/hooks/budget.py, forge/tools/dispatch.py, forge/tests/test_token_tools.py
Change: caps_text returns `caps: tokens warn %s stop %s, wall warn %s stop %s s -- at the cap: hand back done and not done`.
test: the test_dispatch_new rows expect the new text; `none` stays for a null field.

**Forks:** none.
**Small choices closed:** the words `warn` and `stop` as the brief writes them.
**Readers:** budget.py::evaluate prints the same string to a worker, so both places change together.
