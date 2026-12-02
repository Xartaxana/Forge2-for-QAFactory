t-9176: fit_with_fixes -- no blocker
class completeness: the six fillers of edge 1, the Q4 and Q5 `none` answers and the Q1 answer of the last reject walked
F1 (not blocking): forge/tests/test_token_tools.py -- add one test row after the edge 1 rows: a Q3 answer `—` (an em dash, U+2014) is listed as missing; edge 1 names `-`, and today the em dash passes.
F2 (not blocking): forge/tools/retro.py -- the `check <file>` entry of the module docstring says "list reasons / answers missing" and does not say that an answer that says nothing is listed; add that clause.
trail:
- forge/tools/retro.py::answered and ::gaps as on the task branch, read: the filler compare, the Q4 and Q5 skip, the repeated-question compare
- the compare at reviewed:9b2e61f: the answer is lower-cased and stripped of `.?! `; it is listed when it equals a filler of edge 1 or begins with one and a space (F4, F5 fixed); `none` is skipped when the question id is Q4 or Q5 (F3, F6 fixed)
- forge/tests/test_token_tools.py: the retro `check` rows read; none covers an em dash
- `python -B -m pytest forge/tests/test_token_tools.py -q -p no:cacheprovider` rerun: passes
