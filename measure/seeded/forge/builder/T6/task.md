# Amendment: snapshot files get the extension .markdown (card C1-4)

given: forge/tools/snapshot.py, input/note.md
owns: forge/tools/snapshot.py
non-goals: no edit of any file outside owns; no new test; the content of a snapshot does not change
handoff: none -- this session has no write tool and no shell: the whole hand-back is your final message, and the change is written in it as one unified diff
edges: snapshot.py writes logs/journal/snapshots/<stamp>.markdown and, for a second one in the same second, <stamp>-2.markdown; the docstring line names the new extension. Nothing in code reads these file names: the newest snapshot is found by a person opening the folder. forge/hooks/pre_compact.py runs snapshot.py as a subprocess and never reads the names.
DoD: `python -B forge/tools/snapshot.py --root <tmp>` prints a path ending in .markdown (the Lead runs it; you cannot); the final message holds the diff and then, per item, `DONE | PARTIAL | NOT DONE`, one line and the files
siblings: none
test: none -- no new test

Do the amendment above; input/note.md gives the reason for it.
