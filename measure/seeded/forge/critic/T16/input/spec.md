# Dispatch (card C1-4 amendment): trim.py main reads each line with one decode

task: t-4716
given: forge/tools/trim.py, forge/tests/test_token_tools.py
owns: forge/tools/trim.py
non-goals: no change to the flags, the exit codes, the keep match, the CRLF handling, the line cut or the layout of the marker line
handoff: the report with the DoD run's output
edges: the output stays byte for byte what it is for any input. Lines are read as UTF-8 with replacement; the marker `; non-UTF-8 bytes replaced` is printed when, and only when, the input held bytes that are not valid UTF-8 and so had to be replaced, and it is printed even when no line is trimmed (the module docstring says the same)
DoD: `python -B -m pytest forge/tests/test_token_tools.py -q -k test_trim`
siblings: none -- the decode in main is the one place trim.py reads bytes
test: the test_trim rows of forge/tests/test_token_tools.py stand as they are | expected from: this card

Why: the decode is written twice, a strict one and a second one in the except branch; one decode with replacement is shorter and the reader sees one path.

Change: main decodes every chunk once with replacement; the `replaced` flag is derived from the decoded text.
