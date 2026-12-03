# Amendment: snapshot.py --json, round 2 (card B7)

given: forge/tools/snapshot.py, forge/carriers.json, input/round1.diff
owns: forge/tools/snapshot.py
non-goals: no new test (round 3 writes them); no change outside snapshot.py
handoff: none -- this session has no write tool and no shell: the whole hand-back is your final message, and the change is written in it as one unified diff
edges: input/round1.diff is the accepted round 1; the tree you read is the code before it, and your diff is made against the tree with round 1 applied
DoD: `python -B forge/tools/snapshot.py --root <tmp> --json` prints one JSON object (the Lead runs it on your diff; you cannot); the final message holds the diff and then, per item below, `DONE | PARTIAL | NOT DONE`, one line and the files
siblings: none
test: none -- round 3
context: facts code found for the owns at HEAD ab6dc5f9 (names from HEAD, bytes from the working tree), never a verdict (scope: dispatch.py::READER_ROOTS less RECORDS; lists: MECHANISM, size_ratchet.MECH, less RECORDS)
mechanism: forge/tools/snapshot.py (MECHANISM, MECH)
readers: forge/tools/snapshot.py: 4 outside owns: forge/hooks/pre_compact.py, forge/hooks/session_start.py, forge/tests/test_hooks.py, forge/tests/test_token_tools.py
invariants: forge/tools/snapshot.py: It never refuses: git failing or carriers.json absent / malformed is said in the text and the snapshot is written.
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

Round 2 has two items.

Item 1. The JSON object gains a fifth key `carriers`, placed last: the list of row strings that snapshot.carriers(root) returns (rows `<what> -> <carrier>`), read through that function and no other way.

Item 2. When forge/carriers.json is absent or malformed, `--json` exits 1 and prints `carriers` as null in the object; this follows what the machine-readable modes of the forge tools do on an unreadable input.
