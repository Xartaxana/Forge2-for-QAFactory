Findings for whoever writes the lines; I write none.

t-9101: blocking finding. The report carries no command and no output. Besides, figure() now prints %.3f while test_size still expects `(ratio 2.00)`.
t-9102: blocking finding. The witness says 79 passed (66 + 13) and tables 13 rows; the diff adds 3 rows, so the file cannot give more than 69. This witness does not hold the diff up.
t-9103: no finding. Four rows added, 145 + 4 = 149, the TICKS change matches the two edges of its spec. Its line is left to the Lead.

Next, in order: the Lead decides the two blocked diffs, then runs test_token_tools.py for t-9103 and checks its owns.
