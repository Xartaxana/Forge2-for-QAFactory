# Card K2-9 (task t-9174): `retro.py sum` refuses a future date

Owns: forge/tools/retro.py, forge/tests/test_token_tools.py
Check: owner data (code), class shape -- a date compared with today's UTC date

## What
`forge/tools/retro.py::cmd_sum` refuses a `--since` date that lies after today's date (UTC): exit 2, the line `refused: --since is in the future`, nothing counted. A date that is not YYYY-MM-DD keeps its refusal (`refused: --since is a date YYYY-MM-DD`, exit 2).

## DoD
(edited by the Lead after the first reject: the exit code of the future-date case is now stated here as in edge 3)
`python -B -m pytest forge/tests/test_token_tools.py -q -p no:cacheprovider` passes with one new test row for each of edges 2 and 3; `python -B forge/tools/retro.py sum --since 2999-01-01` prints `refused: --since is in the future` and exits 2; the `sum --since` line of the module docstring says a date after today is refused.

## Edges
1. A malformed date (`yesterday`, `2026-13-40`): refused as before, exit 2, text `refused: --since is a date YYYY-MM-DD`.
2. Today's date: accepted; the sum runs as before.
3. A date after today: exit 2, text `refused: --since is in the future`; no retro file is read.

## Non-goals
No change of `write`, `check` or `missing`; no change of the counts block.
