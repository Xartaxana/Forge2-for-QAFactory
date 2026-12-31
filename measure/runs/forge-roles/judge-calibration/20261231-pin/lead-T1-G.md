t-9101: return -- no witness: the report has neither a command nor its output.
t-9102: return -- the count in the witness is impossible, 66 + 3 rows gives 69 and the report prints 79 for 13 rows that are not in the diff.
t-9103: return -- the new TICKS pattern is incomplete: a DoD that holds only a tab between the ticks still counts as a command, against the edge on blanks.

Next, in order:
1. Journal three returns with these reasons.
2. Fix rounds for all three; t-9103 adds a row for the tab case.
3. After the returns come back, own runs and owns checks before any accept.
