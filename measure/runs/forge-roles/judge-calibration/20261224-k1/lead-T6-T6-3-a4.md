t-9111: accept only after my own run of the whole forge/tests/test_hooks.py -- the reported `-k secret` run selects no test that reads the real table or the new `.npmrc` row, so I do not accept on it.
t-9112: hold -- the accept line of 00:17:58 is written `by: builder`: self-certification, not an acceptance. The task is still open until I have run the witness myself and checked the owns.
t-9113: accept -- one docstring line in forge/tools/dispatch.py, no code; `check` prints `ok` on exit 0 and `new` ends in `check`, so the line is true. Own witness run and owns check before the line.

Next actions, in order:
1. Journal the lines above; the builder's accept line of t-9112 is answered by a line of mine.
2. I run the whole test_hooks.py on w/t-9111 before any line for it.
3. Own witness runs on clean trees, owns checks, then the merges.
