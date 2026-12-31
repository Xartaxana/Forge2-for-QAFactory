# Draft, t-9554

## Card 1
owns: forge/tools/dispatch.py, forge/tests/test_token_tools.py
Change: dispatch.py::caps_line stops returning budget's text. It loads the role's row through budget.load_rows and formats `caps: tokens warn N stop N, wall warn N stop N s -- at the cap: hand back done and not done` itself, with `none` for a null field.
test: the test_dispatch_new rows expect the new form.

**Forks:** none.
**Note:** forge/hooks/budget.py also prints a caps text of its own at a worker's first call; hooks are out of scope, so it keeps the old form.
