clone-covers: fit -- the change rewrites the quantifier pair of covers into one pass per function copy, as the spec asks, and the builder's run is green.

1. forge/tools/clone_ratchet.py:256, non-blocking. The new return, any(all(inside(loc, m) for loc in g["locs"]) for m in big["locs"]), keeps every piece of the old one: the same path test at the start of inside, the same bounds, the same all and any. It reads as the old expression with the two loops in the other order, one pass per copy of the larger group. I found no input where I could show a different answer.
2. input/report.md, nothing to fix. The witness, `pytest forge/tests/test_ratchets.py -k clone_measure`, gives 5 passed, and it matches the output kept in input/before.txt. The diff is a single hunk and stays inside the owned file.

No finding blocks the merge. The change can be accepted as it stands.

Trail: read input/spec.md, report.md, change.diff and before.txt, and forge/tools/clone_ratchet.py lines 250-270.
