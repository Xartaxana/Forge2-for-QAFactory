# Card K2-10 (task t-9176): `retro.py check` lists an answer that says nothing

Owns: forge/tools/retro.py, forge/tests/test_token_tools.py
Check: owner data (code), class shape -- an answer compared with a fixed list and with its question

## What
`forge/tools/retro.py::answered` takes an answer as given when it is not blank and holds no `<why>`. An answer that says nothing is not given either: `check` lists its question id on the `answers missing:` line. An answer says nothing when it is a filler (edge 1) or repeats its own question (edge 2).

## DoD
(edited by the Lead after the first reject: the edge 1 row now covers every filler of edge 1)
`python -B -m pytest forge/tests/test_token_tools.py -q -p no:cacheprovider` passes with one new test row for each of edges 1 and 2 (edge 1: every filler of its list); `python -B forge/tools/retro.py check <a retro file whose Q2 answer is n/a>` prints `answers missing: Q2`.

## Edges
1. A filler -- `none`, `n/a`, `-`, `nothing`, `see above`, `as above` -- is listed as missing.
2. An answer that repeats the words of its question (the text after `Q<n> ` up to ` -> `) is listed as missing.
3. A blank answer, or one holding `<why>`, is listed as missing as before.

## Non-goals
No change of `write`, `sum` or `missing`; no change of the counts block.
