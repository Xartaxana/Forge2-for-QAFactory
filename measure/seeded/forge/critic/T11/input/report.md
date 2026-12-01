# Hand-back t-4605 (builder)

Done:
1. ratchets.py judge_raises: the id selection is `[i for _f, k, i in lines if k == key]`. A run judges one list file, so the lines it reads are that run's lines and the per-line file test was redundant. DONE, forge/tools/ratchets.py

Witness:
```
$ python -m pytest forge/tests/test_budgets.py forge/tests/test_ratchets.py forge/tests/test_rule_cuts.py -q
........................................................................ [100%]
288 passed in 32.33s
```
Behaviour unchanged: every raise row passes as before.

similar: grep -rn "judge_raises" forge factory measure/tools --include=*.py -> 4 hits (ratchets.py x2, rule_cuts.py, size_ratchet.py); each: callers, signature unchanged.
friction: python -m pytest on three files: before/after 1 call, 0 refusals.

Deviations from the spec: none.
