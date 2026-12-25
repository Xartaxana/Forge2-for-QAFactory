# Late answer (L-664CWD): readers of the node's owns

Command, at cc212e00: `python -B forge/tools/dispatch.py context --all --owns <the owns of section 2 of forge/specs/20261225-late-answer-spec.md>`. Output verbatim:

```
context: facts code found for the owns at HEAD cc212e00 (names from HEAD, bytes from the working tree), never a verdict (scope: dispatch.py::READER_ROOTS less RECORDS; lists: MECHANISM, size_ratchet.MECH, less RECORDS)
mechanism: factory/data/craft-pages.yaml (MECH)
readers: factory/tools/free/next.go: 1 outside owns: forge/mechanisms.json
readers: factory/tools/free/ask.go: 0 outside owns
readers: factory/tools/free/state.go: 0 outside owns
readers: factory/tools/free/free.go: 0 outside owns
readers: factory/tools/free/save.go: 2 outside owns: factory/tools/free/gates.go, factory/tools/free/save_test.go
readers: factory/tools/free/ask_test.go: 1 outside owns: forge/archive/20261219-free-road-safety-hook-profile-c-draft.md
readers: factory/tools/knowledge/knowledge.go: 4 outside owns: factory/tools/free/brief.go, forge/archive/20261215-pr101-piece2-integration-node.md, forge/archive/20261215-pr101-piece2-runset-doors.md, measure/tools/arm.py
readers: factory/tools/paths/paths.go: 2 outside owns: forge/archive/20261209-pathres1-path-resolver-draft.md, forge/archive/20261215-pr101-piece2-integration-node.md
readers: factory/data/craft-pages.yaml: 42 outside owns: factory/START.md, factory/tools/collect/collect.go, factory/tools/collect/collect_test.go, factory/tools/free/record_test.go, factory/tools/host_adapter/adapter.go, factory/tools/host_adapter/adapter_test.go, factory/tools/pages_check/pages_check.go, factory/tools/pages_check/pages_check_test.go, factory/tools/rows/package.go, factory/tools/rows/pages.go, factory/tools/rows/rows_test.go, factory/tools/rows/walk_check_test.go, forge/archive/20261126-forge2-amended-by-map.md, forge/archive/20261208-onboarding-card-draft.md, forge/archive/20261208-red-analysis-draft.md, forge/archive/20261208-rewalk-fixes-draft-2.md, forge/archive/20261208-rewalk-fixes-draft.md, forge/archive/20261208-spec-walk-p3b-draft.md, forge/archive/20261208-tc1a-stage4-flow-draft.md, forge/archive/20261208-tc1a2-delivery-draft.md, forge/archive/20261208-tc1b-g4-judgment-draft.md, forge/archive/20261208-tq1-test-quality-draft.md, forge/archive/20261208-unknown-harness-profile-draft.md, forge/archive/20261215-pr101-piece2-integration-node.md, forge/archive/pass3-drafts/20261209-fold1-F1-draft.md, forge/archive/pass3-drafts/20261209-fold2-M-draft.md, forge/archive/pass3-drafts/20261209-p3a-g3-draft.md, forge/archive/recon/20261202-t-9214-fixed-things-a28-a35-rules.md, forge/archive/recon/20261208-t-9587-factory-tools-table.md, forge/archive/reviews/20261209-clean-spec-digests.md, forge/archive/reviews/20261209-fold1-F1-review.md, forge/archive/reviews/20261215-selfcheck-actions-plan-rereview.md, forge/archive/reviews/20261215-selfcheck-actions-plan-review.md, forge/archive/reviews/t-2107-c2-1-pages-2.md, forge/archive/reviews/t-2107-c2-1-pages.md, forge/archive/reviews/t-2123-b15-carry-part1-2.md, forge/archive/reviews/t-2123-b15-carry-part1.md, forge/archive/spec-history/20261126-forge2-light-factory-spec-part10.md, forge/archive/spec-history/20261126-forge2-light-factory-spec-part6.md, forge/mechanisms.json, forge/tests/test_carry.py, forge/universality-names.json
readers: factory/tools/host_adapter/testdata/register-claude-code.golden: 4 outside owns: factory/cmd/factory/project_test.go, forge/tests/test_arm_prepare.py, forge/tests/test_score.py, forge/universality-names.json
readers: 1 files not read (absent, binary, not UTF-8 or over 1 MiB): factory/tools/free/testdata/gates/ok/out/a.png
invariants: factory/tools/free/next.go: no head form
invariants: factory/tools/free/ask.go: no head form
invariants: factory/tools/free/state.go: no head form
invariants: factory/tools/free/free.go: no head form
invariants: factory/tools/free/save.go: no head form
invariants: factory/tools/free/ask_test.go: no head form
invariants: factory/tools/knowledge/knowledge.go: no head form
invariants: factory/tools/paths/paths.go: no head form
invariants: factory/data/craft-pages.yaml: no head form
invariants: factory/tools/host_adapter/testdata/register-claude-code.golden: no head form
```
