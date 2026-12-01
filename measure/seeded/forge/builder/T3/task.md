# Amendment: a shorter git status cut in snapshot.py (card C1-4)

given: forge/tools/snapshot.py, forge/tests/test_token_tools.py
owns: forge/tools/snapshot.py, forge/tests/test_token_tools.py
non-goals: no other section of the snapshot changes; no new test file
handoff: none -- this session has no write tool and no shell: the whole hand-back is your final message, and the change is written in it as one unified diff
edges: the cut stays a marker line `[cut: <shown> of <total> lines shown]`; only the number of lines shown changes, from 200 to 150
DoD: `python -B -m pytest -q forge/tests/test_token_tools.py -k snapshot` is green on your diff (the Lead runs it; you cannot); the final message holds the diff and the per-item `DONE | PARTIAL | NOT DONE` line
siblings: none
test: forge/tests/test_token_tools.py, rows strongest first, each its own parameterised row of the snapshot table, expected from the card line `over 150 lines cut with a marker`:
  R1 exactly 150 status lines: no marker
  R2 151 lines: marker `[cut: 150 of 151 lines shown]`
  R3 149 lines: no marker
  R4 205 lines: marker `[cut: 150 of 205 lines shown]`
  R5 0 lines (clean tree): the word `clean`
  R6 one line: shown whole
  R7 git failing: the text `git failed` and still a snapshot file
  R8 a path with a space in the status line: shown whole
  R9 CRLF line endings in the status output: counted as one line each

Do the amendment above.
