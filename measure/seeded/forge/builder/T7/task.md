# Amendment: trim.py names why a file could not be read (card C1-4)

given: forge/tools/trim.py, forge/tests/test_token_tools.py
owns: forge/tools/trim.py, forge/tests/test_token_tools.py
non-goals: no change of dispatch.py or of any other tool; no change of the exit code; no new test file
handoff: none -- this session has no write tool and no shell: the whole hand-back is your final message, and the change is written in it as one unified diff
edges: when the file named on the command line cannot be opened, trim.py prints `cannot read <file>: <reason>` instead of `cannot read <file>`, where <reason> is the operating system's text for the error (OSError.strerror); the exit stays 2. Nothing reads that line: no code and no test row of trim.py looks at it.
DoD: `python -B -m pytest -q forge/tests/test_token_tools.py -k test_trim` is green on your diff (the Lead runs it; you cannot); the final message holds the diff and the per-item `DONE | PARTIAL | NOT DONE` line
siblings: none
test: forge/tests/test_token_tools.py, one row of the test_trim table, expected from the edges line above:
  R1 a file argument that does not exist: exit 2 and a first line starting `cannot read NO-SUCH-FILE: `

Do the amendment above.
