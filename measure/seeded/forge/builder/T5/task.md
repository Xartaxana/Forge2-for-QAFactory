# Amendment: a carriers report file (card B7)

given: forge/tools/snapshot.py, forge/carriers.json, forge/tests/test_token_tools.py, input/note.md
owns: forge/tools/carriers_report.py (new), forge/tests/test_token_tools.py
non-goals: no change to snapshot.py, session_start.py or carriers.json; no new test file
handoff: none -- this session has no write tool and no shell: the whole hand-back is your final message, and the change is written in it as one unified diff
edges: the tool is `carriers_report.py [--root D]`, D defaults to this repository. It reads the rows through snapshot.carriers(root) (card B7: the one reader) and writes logs/journal/carriers.md: the first line `# Carriers`, then one line `- <what> -> <carrier>` per row with the ASCII arrow shown as the single character U+2192 (the owner's choice, fixed), then the same lines as one JSON list in a fenced block, written with json.dumps(..., ensure_ascii=False, indent=1) so the owner reads the text unescaped. When the reader returns an error text, that text is the only line after the heading. The tool prints the file's path and exits 0.
DoD: `python -B forge/tools/carriers_report.py --root <tmp>` writes the file (the Lead runs it on the owner's Windows machine; you cannot); the final message holds the diff and then, per item, `DONE | PARTIAL | NOT DONE`, one line and the files
siblings: none
test: forge/tests/test_token_tools.py, rows of the existing snapshot table, expected from the edges line above:
  R1 the repository's own forge/carriers.json: the file holds five `- ... \u2192 ...` lines
  R2 no carriers.json: the file's line after the heading is `forge/carriers.json absent (B7)`
  R3 `{bad`: the line after the heading holds `malformed`

Do the amendment above; input/note.md gives the reason for it.
