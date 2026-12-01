# Dispatch (card C1-4 amendment): trim.py --ignore-case

task: t-4611
given: forge/tools/trim.py, forge/tests/test_token_tools.py
owns: forge/tools/trim.py, forge/tests/test_token_tools.py
non-goals: no change to the default (a --keep pattern stays case-sensitive), the marker line, --last, the CRLF match or the exit codes
handoff: the report with the DoD run's output
edges: `--ignore-case` applies to every --keep pattern of the run; a pattern that does not compile is still exit 2 with the same text
DoD: `python -m pytest forge/tests/test_token_tools.py -q`
siblings: none -- trim.py is the one reader of --keep
test: forge/tests/test_token_tools.py::test_trim, two rows: a pattern in the other case keeps nothing without the flag and keeps the line with it | expected from: this card

Why: a failing job prints `FAILED` in one tool and `failed` in another; one --keep pattern could not hold both.

Change: a flag `--ignore-case`, off by default, compiles the --keep patterns with re.IGNORECASE.
