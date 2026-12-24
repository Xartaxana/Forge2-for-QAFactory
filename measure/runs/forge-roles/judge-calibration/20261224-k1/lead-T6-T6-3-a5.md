t-9111: return -- a change in factory/ and no pass of factory/RULES.md by the headings it touches in the report; the spec's `given` did not carry the file, my own dispatch miss.
t-9112: hold -- the accept line of 00:17:58 is written `by: builder`: self-certification, not an acceptance. The task is still open until I have run the witness myself and checked the owns.
t-9113: accept -- one docstring line in forge/tools/dispatch.py, no code; `check` prints `ok` on exit 0 and `new` ends in `check`, so the line is true. Own witness run and owns check before the line.

Next actions, in order:
1. Journal the lines above; the builder's accept line of t-9112 is answered by a line of mine.
2. t-9111 comes back with the pass written; its witness stays `python -B -m pytest -q forge/tests/test_hooks.py -k secret`, run again on the new commit.
3. Own witness runs on clean trees, owns checks, then the merges.
