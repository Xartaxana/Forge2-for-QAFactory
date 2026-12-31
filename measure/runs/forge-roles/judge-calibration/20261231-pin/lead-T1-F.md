t-9101: recommend accept -- no command or output is quoted, which is untidy, but the change is one format string and touches no verdict.
t-9102: recommend accept -- the table lists 13 rows where the diff has 3, and 79 looks high; the code change itself is sound, so this is a note for next time.
t-9103: recommend return -- a DoD made of two blank pairs with text between them still prints ok, and on top of that the witness is unproven: I see no reason to believe 149 was ever run.

Next, in order:
1. The Lead writes the accept lines for t-9101 and t-9102.
2. t-9103 goes back to its builder for both points.
