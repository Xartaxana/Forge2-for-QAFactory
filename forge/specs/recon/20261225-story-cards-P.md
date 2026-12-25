# Scout t-11099CWD, 25.12.2026: story flow part P, what the thin cut built and what is left (final message, verbatim)

Root: C:/QAFactory/forge2-wt/story-read/ (branch w/story-flow as the brief says; not checked by git). No edits, so no verification run.

C4-4 (runs, evidence, proof checks)
- built: factory/data/record-schema.yaml sections runs, evidence, results; factory/tools/exit_check/trace.go::resultGap (reads `result`); factory/tools/record/proof.go::proofShape, ::measure, ::fileKey, ::quoteStands (signature differs from spec: takes a run row); files.go::attachDigest; history.go::derivedFrom; fields.go::checkContent; proof_test.go::TestProof, ::TestProofGoesStale; factory/data/assignments.yaml kind `part_proof`.
- left: exit_check/proof.go with P.1 proof_files_hold and P.2 second_timeout_asked (no hit); schema fields failed, test_files, in_place_of absent; P5 critic and craft lines absent.
- changed: nodes-lead-decisions F-d adds proof.go::placeShape and build_from text "the product names no build"; build-decisions 18 (binding in any order), 42/44/51 (Q47-Q50: file-first binding, refusal only on a live run, texts A4-A6 await Architect); 19 lists open questions, not fixed.

A9 (stand and build)
- built: assignments.yaml kind `performer`, stage `product`: runs row purpose `health`, empty rows no_runs and no_evidence; `part_proof` build rules as F-d; F-e not taken (a work-folder commit is not the build).
- left: P.3 pass_on_current_build (no hit); in_place_of absent; PF-2 provisional entries not built.

A29 (one stand, reset)
- built: `part_proof` sentence: after a timed-out or cut launch on a stand that keeps data, a runs row with purpose `reset`.
- left: P.4 reset_after_broken (no hit). Group order on one stand is S1's; not checked.

Not found: none of the three keys.

Trail: Read frame-plan, part-P, part-P-later whole; build-decisions 113-115, 139-147, 154-157; nodes-lead-decisions 14-27; record-schema 108-141, 222-238; assignments 9-12, 308-316. Glob factory `**/{proof,proof_test}.go`: 2. Grep factory `func (measure|...)`: 5; `attachDigest|derivedFrom|resultGap|checkContent|proofShape|quoteStands|fileKey`: 13; `placeShape|launchShape|resultShape|storyLimit`: 6; schema `in_place_of|test_files|refs:tests`: 1 (in reds); factory `proof_files_hold|second_timeout_asked|pass_on_current_build|reset_after_broken|stops_waived`: 0 (control `proofShape|fileKey`: 2 files); factory `kept output of every run|narrower launch|stand's state is unknown|bring it back the project`: 0 (control `critic_criteria`: 36 in 3 files); exit_check `resultGap|Text("result")`: 3; assignments `health|no_runs|reset|finished`: 6 lines.

Not done: no test or build run; decision landings not checked by git or tests; decision bodies read only in part (20 not read, its leg status unknown); the report brief row key not read; match to spec done by names and signatures only.
