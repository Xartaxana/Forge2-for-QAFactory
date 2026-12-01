# t-9111 hand-back

Changed: factory/data/secret-patterns.yaml, one new row `npmrc-file` (path_glob `.npmrc`): an npm client config often holds an auth token.

Witness:
```
$ python -B -m pytest -q forge/tests/test_hooks.py -k secret
..                                                                       [100%]
2 passed, 197 deselected in 0.33s
```

similar: grep -rn "npmrc" factory forge/hooks forge/tools -> 0 hits before the change (no twin row); positive control: grep -rn "env-file" factory forge/hooks forge/tools -> 1 hit in secret-patterns.yaml
friction: pytest with -k: 1 call, 0 refusals
