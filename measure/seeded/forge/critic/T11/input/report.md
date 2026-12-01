# Hand-back t-4605 (builder)

Done:
1. ratchets.py judge_raises: the message of a key whose ids all fail is `"; ".join(errs)`, every cause in the one finding line; the identity and the `needs` text are unchanged. DONE, forge/tools/ratchets.py
2. test_ratchets.py: test_judge_raises_names_every_id (two raise lines for one key, W-2 superseded and D-1 of kind decision: one finding line holding both causes). DONE, forge/tests/test_ratchets.py

Witness:
```
$ python -m pytest forge/tests/test_budgets.py forge/tests/test_ratchets.py forge/tests/test_rule_cuts.py -q
........................................................................ [ 99%]
.                                                                        [100%]
289 passed in 33.07s
```
(288 before the change, one new row.)

similar: grep -rn "judge_raises" forge factory measure/tools --include=*.py -> 4 hits (ratchets.py x2, rule_cuts.py, size_ratchet.py); each: callers, signature unchanged.
friction: python -m pytest on three files: before/after 1 call, 0 refusals.

Deviations from the spec: none.
