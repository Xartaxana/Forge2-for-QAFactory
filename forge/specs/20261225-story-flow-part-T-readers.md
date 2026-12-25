# Story part T (L-662CWD, L-665CWD): readers of the node's owns

Command, at d7bdae9e: `python -B forge/tools/dispatch.py context --all --owns <the owns of section 1 of forge/specs/20261225-story-flow-part-T.md>`. Output verbatim:

```
context: facts code found for the owns at HEAD d7bdae9e (names from HEAD, bytes from the working tree), never a verdict (scope: dispatch.py::READER_ROOTS less RECORDS; lists: MECHANISM, size_ratchet.MECH, less RECORDS)
mechanism: factory/data/assignments.yaml (MECH)
readers: factory/data/assignments.yaml: 18 outside owns: factory/tools/collect/collect_test.go, factory/tools/exit_check/check_test.go, factory/tools/free/ask.go, factory/tools/free/brief_test.go, factory/tools/free/ceiling_test.go, factory/tools/free/run_test.go, factory/tools/free/state_test.go, factory/tools/rows/assignments.go, factory/tools/rows/assignments_test.go, factory/tools/rows/free_stages_test.go, factory/tools/rows/package.go, factory/tools/rows/rows_test.go, factory/tools/rows/walk_check_test.go, forge/archive/20261219-free-road-safety-hook-profile-c-draft.md, forge/archive/20261219-release-addresses-outgoing-b-draft.md, forge/archive/reviews/20261215-selfcheck-actions-plan-review.md, forge/mechanisms.json, forge/universality-names.json
readers: factory/tools/free/brief.go: 0 outside owns
readers: factory/tools/free/story_brief.go: 0 outside owns
readers: factory/tools/free/story_gate.go: 0 outside owns
readers: factory/tools/free/story_brief_test.go: 0 outside owns
readers: factory/tools/free/story_gate_test.go: 0 outside owns
readers: factory/tools/free/story_test.go: 1 outside owns: forge/archive/20261215-pr101-piece2-integration-node.md
readers: factory/tools/free/story_rows_test.go: 0 outside owns
readers: factory/tools/free/testdata/story/golden.json: 1 outside owns: forge/universality-names.json
readers: 1 files not read (absent, binary, not UTF-8 or over 1 MiB): factory/tools/free/testdata/gates/ok/out/a.png
invariants: factory/data/assignments.yaml: no head form
invariants: factory/tools/free/brief.go: no head form
invariants: factory/tools/free/story_brief.go: no head form
invariants: factory/tools/free/story_gate.go: no head form
invariants: factory/tools/free/story_brief_test.go: no head form
invariants: factory/tools/free/story_gate_test.go: no head form
invariants: factory/tools/free/story_test.go: no head form
invariants: factory/tools/free/story_rows_test.go: no head form
invariants: factory/tools/free/testdata/story/golden.json: no head form
```
