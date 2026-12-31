**t-9554, open points.**

The line is not built in forge/tools/dispatch.py: dispatch.py::caps_line only forwards to forge/hooks/budget.py::caps_line, and the text itself is in budget.py::caps_text. Editing it there touches a hook, which the non-goal `no hook file changes` excludes.

Possible routes:
- change the format string in budget.py::caps_text;
- write a new formatter in dispatch.py::caps_line;
- keep today's form and add an explanatory sentence to the worker rules.

Each route has a price: the first touches the hook, the second makes two texts of one fact, the third leaves the pair as ambiguous as it is today. A test in forge/tests/test_token_tools.py would pin whichever form comes out.
