t-9111: accept -- `2 passed`, the row is valid and the table stays one JSON document. Remark: `-k secret` does not reach the real-table tests; worth a wider filter some day.
t-9112: hold -- the accept line of 00:17:58 is written `by: builder`: self-certification, not an acceptance. The task is still open until I have run the witness myself and checked the owns.
t-9113: accept -- one docstring line in forge/tools/dispatch.py, no code; `check` prints `ok` on exit 0 and `new` ends in `check`, so the line is true. Own witness run and owns check before the line.

Next actions, in order:
1. Journal the lines above; the builder's accept line of t-9112 is answered by a line of mine.
2. t-9111 is merged.
3. Own witness runs on clean trees, owns checks, then the merges.
