**Fork, returned before drafting.**

The line is not built in forge/tools/dispatch.py: dispatch.py::caps_line only forwards to forge/hooks/budget.py::caps_line, and the text itself is in budget.py::caps_text.

Options:
- change budget.py::caps_text, so header and first-call note read alike;
- format the line a second time in dispatch.py;
- keep the wording.

The Lead decides which. The test rows in forge/tests/test_token_tools.py follow the choice, with `none` kept for a null field.
