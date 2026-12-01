# Dispatch (card B5 amendment): a `risk:` header line

task: t-4604
given: forge/tools/dispatch.py, forge/tests/test_token_tools.py
owns: forge/tools/dispatch.py, forge/tests/test_token_tools.py
non-goals: no new required line; roles, caps and the other lines stay as they are
handoff: the report with the DoD run's output
edges: `new --risk X` prints `risk: X` after the test line (nothing printed when --risk is absent); a newline in X is refused, exit 2, as for every value; a header written by hand is read by `check` like the other lines: a `risk:` line with an empty value is `missing: risk`, a repeated one is `repeated: risk`, an absent one is fine
DoD: `python -m pytest forge/tests/test_token_tools.py -q`
siblings: none -- new and check are the two doors of the header
test: forge/tests/test_token_tools.py, rows for new with --risk and for the newline refusal, then for check on the risk line | expected from: this card

Why: a builder's dispatch has no place to say what the Lead is least sure of; the critic reads such a line first.

Change: a `--risk` option of `new` and the matching reading in `check`.
