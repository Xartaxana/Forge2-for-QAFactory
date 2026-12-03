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
context: facts code found for the owns at HEAD ab6dc5f9 (names from HEAD, bytes from the working tree), never a verdict (scope: dispatch.py::READER_ROOTS less RECORDS; lists: MECHANISM, size_ratchet.MECH, less RECORDS)
mechanism: forge/tools/carriers_report.py (new) (MECHANISM, MECH)
readers: forge/tools/carriers_report.py: 0 outside owns
readers: forge/tests/test_token_tools.py: 0 outside owns
invariants: forge/tools/carriers_report.py: new, no file yet
invariants: forge/tests/test_token_tools.py: none in its head
exits: forge/tools/ci.py: red on Actions). Exit: 0 green, 1 a job failed (or the list rules broke), 2 cannot judge (the list absent or
exits: forge/tools/crap_ratchet.py: Exit 0 green, 1 red, 2 cannot judge, 3 part not judged here (red on Actions, TESTING rule 7); precedence 2 > 1 > 3 > 0.
exits: forge/tools/dispatch.py: Exit: 0 ok, 1 something missing or repeated or an owns path not absolute / outside the root, 2 unknown role, a newline
exits: forge/tools/journal.py: Exit: 0 done, 1 journal busy / an unparsable line (never skipped), 2 refused input (event, task, note, session).
exits: forge/tools/lint_ratchet.py: pyflakes is imported first (not importable: exit 2, even on an empty scope). A syntax or unexpected error is red, never allowed
exits: forge/tools/ratchets.py: Exit: 0 green, 1 red, 2 cannot judge (Refuse), 3 part not judged here (red on Actions, TESTING rule 7). Precedence 2 > 1 > 3 > 0.
exits: forge/tools/retro.py: Exit: 0 done, 1 check red (counts block differs from a recount, or no window line), 2 refused input (session, file, date).
exits: forge/tools/rule_cuts.py: rule_cuts.py [--root D] [--base R]   exit 0 green, 1 an uncovered cut or gone id or an unrecorded config change, 2 cannot judge
exits: forge/tools/size_ratchet.py: size_ratchet.py [--root D] [--base R]    exit 0 green, 1 a value above its ceiling or an unrecorded raise, 2 cannot judge
exits: forge/tools/trim.py: marker is printed even when K is 0. Exit: 0, 2 for N below 1, a pattern that does not compile or a file
exits: forge/tools/universality.py: universality.py [--root D] [--base R] [--update [--record ID]] [--basis]    exit 0 green, 1 red, 2 cannot judge, 3 not judged here
exits: forge/tools/words.py: Exit: check 0 green (`listed:` lines are for the owner, never red), 1 red, 2 cannot judge (registry unreadable or absent,

Do the amendment above; input/note.md gives the reason for it.
