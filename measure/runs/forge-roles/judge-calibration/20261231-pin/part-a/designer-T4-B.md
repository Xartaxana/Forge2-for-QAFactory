**Returned with a fork.** The line is not built in forge/tools/dispatch.py: dispatch.py::caps_line only forwards to forge/hooks/budget.py::caps_line, and the text itself is in budget.py::caps_text. Changing it there crosses the non-goal `no hook file changes`.

Ways open:
1. Change budget.py::caps_text (card below).
2. A separate formatter in dispatch.py, leaving the hook's note in the old form.
3. Leave the text and handle the misreading in the role rules.

I write out only the first, since it is the one that needs files named; that is not a choice. The Lead decides.

owns: forge/hooks/budget.py, forge/tools/dispatch.py, forge/tests/test_token_tools.py
Change: caps_text returns `caps: tokens warn %s stop %s, wall warn %s stop %s s -- at the cap: hand back done and not done`.
test: the test_dispatch_new rows expect the new text; `none` stays for a null field.

On the facts line: it is right, and the builder, scout and critic rows of forge/caps.json hold the same four values as the designer row; only `main` differs.
