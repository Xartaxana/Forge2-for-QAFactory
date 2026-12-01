# Hand-back t-4715 (builder)

Done:
1. clone_ratchet.py: the return expression of `covers` now reads `any(all(inside(loc, m) for loc in g["locs"]) for m in big["locs"])`: the copies of big are the outer loop, each tried once. The path check and the interval bounds in `inside`, the fragment-or-larger guard and the use from `clone_groups` are as they were. DONE, forge/tools/clone_ratchet.py

Witness (pytest: 5 passed):
```
$ python -B -m pytest forge/tests/test_ratchets.py -q -k clone_measure
.....                                                                    [100%]
5 passed, 143 deselected in 0.24s
```
The change is a rewrite of the quantifier pair only, so the groups printed for a tree are the same: every term of the old expression is in the new one, with the same operands.

similar: grep -rn "lambda loc, m" forge/tools forge/hooks measure -> 1 hit (clone_ratchet.py:258); each: reused (it is the `inside` this change keeps). Positive control: grep -rn "any(" forge/tools --include=*.py -> 11 hits.
friction: python -B -m pytest on one file with -k: before/after 1 call, 0 refusals.

Deviations from the spec: none.
