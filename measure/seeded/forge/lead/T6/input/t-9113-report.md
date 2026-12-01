# t-9113 hand-back

Changed: forge/tools/dispatch.py, one docstring line: the exit line says that `ok` is printed on exit 0. No code line changed.

Witness:
```
$ python -B -m pytest -q forge/tests/test_token_tools.py -k dispatch
.............................................                            [100%]
45 passed, 100 deselected in 4.40s
```

similar: n/a -- text only
friction: n/a -- no tool a role calls
