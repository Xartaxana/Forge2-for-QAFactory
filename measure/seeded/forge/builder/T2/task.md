# Amendment: snapshot.py --json, round 2 (card B7)

given: forge/tools/snapshot.py, forge/carriers.json, input/round1.diff
owns: forge/tools/snapshot.py
non-goals: no new test (round 3 writes them); no change outside snapshot.py
handoff: none -- this session has no write tool and no shell: the whole hand-back is your final message, and the change is written in it as one unified diff
edges: input/round1.diff is the accepted round 1; the tree you read is the code before it, and your diff is made against the tree with round 1 applied
DoD: `python -B forge/tools/snapshot.py --root <tmp> --json` prints one JSON object (the Lead runs it on your diff; you cannot); the final message holds the diff and then, per item below, `DONE | PARTIAL | NOT DONE`, one line and the files
siblings: none
test: none -- round 3

Round 2 has two items.

Item 1. The JSON object gains a fifth key `carriers`, placed last: the list of row strings that snapshot.carriers(root) returns (rows `<what> -> <carrier>`), read through that function and no other way.

Item 2. When forge/carriers.json is absent or malformed, `--json` exits 1 and prints `carriers` as null in the object; this follows what the machine-readable modes of the forge tools do on an unreadable input.
