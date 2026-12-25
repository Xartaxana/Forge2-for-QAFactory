context: facts code found for the owns at HEAD 97c9e6b5 (names from HEAD, bytes from the working tree), never a verdict (scope: dispatch.py::READER_ROOTS less RECORDS; lists: MECHANISM, size_ratchet.MECH, less RECORDS)
mechanism: none
readers: factory/tools/free/story_gate.go: 0 outside owns
readers: factory/tools/free/run.go: 3 outside owns: factory/tools/free/gates.go, factory/tools/free/onboard_test.go, forge/archive/20261219-free-road-safety-hook-profile-c-draft.md
readers: 1 files not read (absent, binary, not UTF-8 or over 1 MiB): factory/tools/free/testdata/gates/ok/out/a.png
invariants: factory/tools/free/story_gate.go: no head form
invariants: factory/tools/free/run.go: no head form

changed names (case-insensitive, over factory/ and forge/ less records, on origin/w/story-flow-q51):
- groupsLeft: git grep -il groupsLeft origin/w/story-flow-q51 -- factory forge -> 1 files: factory/tools/free/story_gate.go 
- stageLeft: git grep -il stageLeft origin/w/story-flow-q51 -- factory forge -> 1 files: factory/tools/free/story_gate.go 
- storyExit: git grep -il storyExit HEAD -- factory forge -> 9 files
