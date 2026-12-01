# Dispatch (card B9 amendment): retro.py missing --last N

task: t-4602
given: forge/tools/retro.py, forge/tests/test_token_tools.py
owns: forge/tools/retro.py, forge/tests/test_token_tools.py
non-goals: no change to write, check or sum; no change to the missing line that write and sum print
handoff: the report with the DoD run's output and a sample run of the new option
edges: --last N lists only the N newest sessions (the list is oldest first, so its tail); the `missing: <count>` line still counts the whole list; N below 1 is refused with exit 2, as trim.py refuses --last 0
DoD: `python -m pytest forge/tests/test_token_tools.py -q`
siblings: none -- cmd_missing is the only reader of the missing list that prints names one per line
test: forge/tests/test_token_tools.py, rows for the new option and for its refusal | expected from: this card

Why: after a long run of sessions `missing` prints up to 38 names; the Lead needs the last few.

Change: `retro.py missing --last N`.
