I propose; the Lead writes the lines.

t-9104: reject -- the hand-back shows no measured value of the new row; also the schema touch (budgets/2) makes a critic mandatory, so it must not be accepted on the skip.
t-9105: reject -- the usage line is terse; and `--keep FAILED --ignore-case` keeps nothing, because the pattern is never lowered, while the test uses lowercase only.
t-9106: reject -- the new sentence is false: a path set with one missing path among several is what the code reports as `absent: 0`, not a set that matches nothing. It also shares size_ratchet.py with t-9104.

Next: three fix rounds, t-9106 after t-9104 with a fresh witness.
