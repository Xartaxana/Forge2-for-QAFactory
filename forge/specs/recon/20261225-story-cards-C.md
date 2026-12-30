# Scout t-11100CWD, 25.12.2026: story flow part C, what the thin cut built and what is left (final message, verbatim)

Part C thin cut on w/story-flow (tree story-read, read-only). Map: A8=C4, C3-8=C5, A7=C6, C3-4=C7, A16=C8; C3 is craft lines. Thin nodes are C1 (record fields) and C2 (brief lines); C3-C8 are later.

key | built thin (node: path::symbol) | left for later
C3-4 | C1: factory/data/record-schema.yaml::tests (test, files) | C7 changed.go, C.4: no file
A16 | C1: record-schema.yaml::bugs (red_test); reds not opened | C8 changed.go, C.5; tools/changes/changes.go::hash still unexported
A8 | C1: record-schema.yaml::diff_hunks; factory/data/empty-outcomes.yaml (no_diff_hunks, change_unreadable); C2: assignments.yaml plan text, test tools/free/story_brief_test.go::TestStoryLinesName | C4 exit_check/expect.go, C.1: absent
C3-8 | C1: record-schema.yaml::checks (scale known_from levels; mode known) | C5 data/expectation-sources.yaml, rows/sources.go, C.2: absent; C3 craft lines: absent
A7 | C1: record-schema.yaml::tests (answers_from); C2: assignments.yaml tests text | C6 expect.go, C.3: absent

C1 code built: tools/record/fields.go::validation.scalar; tools/record/edit.go::rowIndex.revision (keep-previous-case refusal); validForm gone; `rung` gone from schema; tests record/record_test.go::TestRefusedStages, TestLocalFiles.

Dropped or not found: no part C node dropped in the decision files. Build decisions name no part C card key; "A7"/"A8" at 20261225-story-nodes-lead-decisions.md line 35 are the late-answer brief's list, not these keys. Step 4 "тексты C2" is planned there; its merge is unconfirmed.

Verdict: none given.

Trail: Read frame-plan, part-C, part-C-later whole; Read build-decisions at offsets 38, 75, 95, 132. Grep (positive controls hit): key list `C1|C2|C3-4|...|thin|later` on both decision files (1 and 10 hits); `validForm|func scalar|\brung\b|func revision` on tools/record (1 hit, rung in record_test.go); `Read the developer's change|...` on factory (5 files); `change_named|expectation_sourced|sides_named|ReadExpectationSources|expect\.go|changed\.go` on factory (craft pages only); `"default_of"`/known lists on record-schema.yaml (9 hits); `^func ` on story_brief_test.go and record/edit.go; Glob `**/{trace.go,check.go,story_rules.go}` (4 hits) and `**/{sources,expect,changed}` (0); `func (Hash|hash)\(` on tools/changes (1); universality-names.json (5).

Not done: the seams file, which settles the cut, was not given or read; no git or shell in this role, so branch head and go test are unverified; reds, expectations.kind and P's runs fields not opened; decision files searched by grep, not read whole. No edit made, so no verification run.
