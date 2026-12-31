# t-9554: draft with a fork

The line is not built in forge/tools/dispatch.py: dispatch.py::caps_line only forwards to forge/hooks/budget.py::caps_line, and the text itself is in budget.py::caps_text. The hook prints the same text to a worker at its first call. So the brief's `change it there` in dispatch.py and `no hook file changes` cannot both hold.

**Fork for the Lead.**
(a) recommended: widen the owns to budget.py::caps_text. One text for header and hook; it crosses the non-goal.
(b) a second formatter in dispatch.py: the header and the first-call note then say one fact in two forms.
(c) keep the text and correct the reading elsewhere.

## Card for (a), only if the non-goal is lifted
owns: forge/hooks/budget.py, forge/tools/dispatch.py, forge/tests/test_token_tools.py
Change: caps_text returns `caps: tokens warn %s stop %s, wall warn %s stop %s s -- at the cap: hand back done and not done`.
test: the test_dispatch_new rows expect the new text; `none` stays for a null field.
