Recommendations only; the lines are written by whoever accepts.

t-9111: recommend accept -- there is no factory/RULES.md pass and `-k secret` reaches no real-table test, but it is one data row and the JSON is fine.
t-9112: recommend accept after the acceptor's own run of test_token_tools.py -k trim and owns check; the 00:17:58 line by the builder is self-certification and must not be counted.
t-9113: recommend accept -- a true one-line docstring change.

Next, in order: merge t-9111; run and check t-9112 and t-9113; journal all three.
