# Draft: fix round of piece 3 of the PR 101 split (story kernel)

designer: t-10315PGG, draft for Lead acceptance. Brief: forge/specs/20261215-pr101-piece3-fix-brief.md. Tree: /home/user/wt/t-10312PGG at 895ce1a0; the node builders are cut from `w/piece3-squash` 94e64dcf, the same files on main (Lead, after plan review t-10318PGG). All paths below are inside it unless they start with `forge/specs`). Keys are path::symbol, never line numbers.
manifest-skip: carry -- the dispatch says "skipped -- a fix-round spec of reviewed code".

## 1. Scope, invariants, variety

Goal. Close every finding of map section 7 that names a piece 3 path, by five nodes with disjoint owns (A shared readers and gate table, B rows, C record, D exit_check, E host_adapter), apply rulings 1-6, and return forks F-a to F-e plus four the reading found (F-f to F-i).

Invariants touched (factory/RULES.md) and the change check each demands (in every node's DoD):
- Minimal code: each deleted function's caller set is grepped with a positive control before deletion; removed code is not counted against the estimate (W-571PGG).
- Refusals and doors: every refusal a node adds or rewords names a command the refused party has in this tree; a test opens each door. Null-outcome table: every required section keeps one declared empty home (F-d).
- One action, one way: one reader per data file (record-schema, empty-outcomes, gate-rules, hook-points, knowledge-keys); one semantic validator of gate-rules; one package-data file reader; checked by Grep of each file name over factory/tools with a positive control.
- Universality (closed variety in data; project differs; free agent): no stage or route ID literal in a stage or route comparison or a stage argument of rows, record, exit_check non-test code. Checked after node D by Grep `(?i)(stage|route)\w*\s*[!=]=\s*"[^"]` and `\.note\("[^"]*", *[^,]+, *"[^"]` (an empty literal `""` is no ID) over those packages' non-test files -> 0 hits; positive control: the same Grep over `git show 895ce1a0:factory/tools/exit_check/trace.go` -> at least 3 hits. Allowed, named: json tags (record/story.go, exit_check/result.go), section names that equal a stage ID (history.go, files.go, edit.go, the exit_check gap texts) and `"none"` sentinels (rows.go check, walk.go::bindRules, walk_data.go, exit_check fallbacks).
- Continuity: every field read has a producer (pending_readers, free_route, writer, implied columns each have one reader); a gate never passes on an unknown (X7 stays unknown where no issued list exists).
- Writing factory code: every fix has a case that fails without it.

variety (frame spec 20261125-forge2-light-factory-spec.md section 1, Variety walk):
- axis 6 (destination and form): the free record lives at the factory's default place `stories/<id>/record.yaml` under the work root; its evidence path field accepts only `stories/<id>/...` (W-570PGG, W-572PGG: only the person changes a place). No new place.
- axis 8 (host profile): hook-point floors move from code to hook-points.yaml (node E); an unknown point is a row, not code.
- axis 9 (stops and question forms): local questions and the X7 person door are F-a and F-c; no new question form.
- axes 1-5, 7, 10, 11, 12, 13: none -- these nodes read no project command, surface, test command, readiness, source, stand, language, grouping, craft order or onboarding value.
- AR-1 (closed variety of the record language is rows): routes, stages, gate rules, empty outcomes, writer class and reader status become rows read by one loader each.

Owner and class of each check added or altered: gate-rules predicate floor (data; shape+presence), implied column (data; shape), record-schema reader (data; shape+xref), free-record header and row checks (data; shape), section `writer` column (data; safety P13: provenance of tool-written rows), pending readers (data; xref), hook-point safety predicate (data with Lead acceptance; safety P13, F-g), X7 (intent: the person's door, F-a).

Direction of error and adversarial inputs (functions taking a more consequential role):
- pagescheck.ReadGateRules becomes the only gate-table validator for rows, exit_check and the pieces 4 and 6 callers. Errs toward refusal: any doubt -> error -> exit_check `unknown` (never met). Adversarial: X1's predicate swapped to knowledge_outcome (probe M2); two row_or_empty exit rules; rows_walk at `exit`; `implied: true` on a `ci` rule; blank on_unknown; duplicate id; an unknown predicate word.
- rows.ReadSchema (F-h option 1) becomes the only record-schema reader for every record write. Errs toward refusal. Adversarial: every section prefix `R` (g3-F3 input); a field type `ref:nosuch`; from_stage unknown; free_route equal to a routes.yaml id; a `notes` section marked `writer: tool`; an empty-outcome row for an unknown section.
- record.storyFile.validate becomes the gate of the free record. Adversarial: a free record row naming a stage; a free record with a non-empty `stages` map; a routed record row with stage ""; each tamper row with a recomputed digest (probe M1).

## 2. Nodes

Order: A; then E; then B (it calls E's hook reader); then C; then D, the last node, which runs go_checks whole. Each node runs only its narrow target (seams, section 4).

### Node A -- shared package-data reader, test package copy, gate table (g2-F7, g2 test notes, g3-F3 gate half, g3 seam knownRule, g3-F8 helper, crap ReadBounded)

owns: factory/tools/pages_check/due.go, factory/tools/pages_check/pages_check_test.go (TestGateTable, TestThinGateTable only), factory/data/gate-rules.yaml, factory/tools/local/package_data.go (new), factory/tools/local/store_test.go, factory/tools/testpkg/copy.go (new), factory/tools/pages_check/pages_check.go (ReadIndex only).

Behaviour:
- local/package_data.go::PackageData(r *os.Root, name string, into any) (found bool, err error): Lstat regular, ReadFile, local.DecodeJSON; absent -> (false, nil); a link or directory -> error. A caller whose file is required (ReadIndex, LoadWithPatterns, ReadGateRules) turns found=false into its existing missing-file error; one row each in A and E. The one survivor of the four copies (g3 DUPLICATION): rows/walk_data.go::optional (B), record/contract.go::readData (C, deleted with the move to rows), pages_check/due.go::ReadGateRules (A), pages_check.go::ReadIndex (A), knowledge/keys.go::loadRules (B), host_adapter hook table and secret_rows.go::LoadWithPatterns (E) call it (pages_check and secret_rows already import local; local imports neither).
- tools/testpkg/copy.go::Package(t testing.TB, dirs ...string) string: copies `data` (and named dirs) of the factory package into t.TempDir by os.CopyFS; replaces the copies at record_test.go::TestEmptyOutcomeDefault, rows_test.go::TestLoadRefusesBrokenStory, walk_test.go::TestWalkStory and cmd/factory/project_test.go::fixture (B, C use it). Not linked into the binary (imported by tests only).
- due.go: dueHead and DueLines deleted (dead text naming `factory ask ask`; its one reader walk.go discards the lines). SupportedPilot and knownRule deleted. GateRule gains `Implied bool json:"implied"`; Implied(id) deleted, callers read rule.Implied. checkGateRows becomes the one semantic validator, called by ReadGateRules, returning every problem joined: complete declaration (over, owner, class, protects, origin, on_unknown, checks, debt, door nonblank and one line -- moved from rows/walk.go::checkRule); `when` from the phase list; the (when, checks) pair from the closed list of pairs the code executes -- (exit, row_or_empty), (exit, knowledge_outcome: declared, evaluated as `unknown` until piece 6 under F-a B), (ci, rows_walk) -- any other pair, an `after_critic` rule included, is refused (a gate shown and never checked breaks RULES Continuity; a code-held capability key, AR-1 legal form); the floor by predicate, not by ID: exactly one exit rule for each of row_or_empty and knowledge_outcome and one ci rule for rows_walk (moved from walk.go::checkFloor); implied only at exit. New `RuleFor(rules []GateRule, predicate string) (GateRule, bool)` for exit_check. dueLine appends required leaves when `r.Predicate == "row_or_empty"` (was `r.ID == "X1"`).
- gate-rules.yaml: `"implied": true` on X1 and X7; no other change (budgets.json ceiling 50 counts rows; 3 rows stay).

Edges: absent table -> ReadGateRules error (callers: walk returns it; exit_check unknown). Empty rows -> error. A fourth rule at `after_critic`, or any pair outside the closed list -> refused. Renamed IDs (X1 -> L1) -> accepted (g2-F7: data change needs no code change). Conflicting pair: two row_or_empty exit rules -> refused (ambiguous X1).

test: (strongest first)
1. TestGateRules (table, replaces TestGateTable and TestThinGateTable, reads the shipped table through testpkg.Package): shipped -> valid; each adversarial row of section 1 -> refused, naming the rule; IDs renamed -> valid; an after_critic rule -> refused.
2. TestDueRuleLines: the row_or_empty line carries the required leaves; the line text equals the data row's own debt and door (presence of the row's text, g2 test note).
3. TestPackageData: absent, link, duplicate key, wrong case key.
4. store_test.go::TestReadBounded: absent, exactly the limit, limit+1 -> ErrReadLimit (go-crap red ReadBounded).

project differs: gate table, predicates, phases -> n/a -- package-internal (the factory's own gate language; a project's checks live in its knowledge, not here). free agent: no -- a free agent has no gate table; the node gives nothing to the free path and demands nothing of it.
Estimate (nonblank, production): added 45, removed 50; tests added 90, removed 60 (estimate, not verified).

### Node B -- rows: routes as rows, the one record-schema reader, pending readers (g3-F3 schema half, g3-F5 rows sites, g3-F7(c) TestWalkStory, g3-F8 M2, analogs rows/due.go D2)

owns: factory/tools/rows/rows.go, walk.go, walk_data.go, package.go, due.go, schema.go (new), rows_test.go, walk_test.go; factory/tools/knowledge/keys.go (PackageReaders and loadRules only); factory/tools/record/story.go::EmptyAllowed is C's; factory/data/record-schema.yaml, empty-outcomes.yaml, knowledge-keys.yaml, stages.yaml (only under F-c keep).

Behaviour (F-h option 1, recommended; option 2 delta in F-h):
- rows.go: readStory -> readRoutes: every routes.yaml row validated (identifier ID, unique, stages resolve, every defined stage on at least one route); no row count, no `story` literal, no stage count. New `Routes(root) (map[string][]Stage, error)` replaces Load (its one caller in this tree, record/contract.go, binds Routes; the pieces 4 and 6 callers read Routes(root)[route]). checkHandoff: the last stage of a route reads "*" by position; the `report` ID and the `delivery` optional-leave literal go (direction of error: a data edit making delivery required makes X1 demand it -- a data decision the person can see).
- schema.go: `ReadSchema(root) (*Schema, error)`: reads record-schema.yaml and empty-outcomes.yaml through local.PackageData, validates what record/contract.go::checkSections, validField, bind and checkLeaves validate today (moved, not copied), plus: top-level `free_route` present and not a routes.yaml id; field `from_stage` names a stage or the free route; a `writer` value, when present, is `tool`; every empty-outcome row names a known section; each required section of each stage has an empty outcome or a `never` row (F-d option 1). Empty-outcome rows are `{"kind", "section", "words"}`; a never row is `{"section": "requirements", "never": "<reason>"}`. Refused: a `kind` value `never`; a row with both `kind` and `never`; a section with both a never row and an empty row. Schema.Empty holds no never row, so story.go::EmptyAllowed (C) cannot allow one. Exported fields: Schema, Header, Sections (Prefix, Fields, Writer), Levels, Empty, FreeRoute.
- walk_data.go: recordField, recordSection, recordSchema, readSchema deleted; walkSchema walks ReadSchema's result (field types now checked, g3-F3). validPair deleted: a launch pair is valid when its stage is on a route and assignments.yaml holds the (kind, stage) row (checkLaunches already checks both); free and agent-led kinds have no stage row in assignments.yaml, so they stay refused.
- walk.go: the deferred map leaves code; walkRules keeps only xref (orphan rule, unresolved exit or stop); checkRule and checkFloor deleted (A's validator; ReadGateRules' error is returned); bindRules adds the misplaced-implied check moved from due.go::validateExit.
- due.go: DueExit's `D2`/`sources` branch and validateExit's D2 branch deleted (no D2 row in data, fact F3).
- package.go: bindings name `rows` as the reader of record-schema.yaml and empty-outcomes.yaml; walkOtherTables reads hook-points.yaml only through E's exported `hostadapter.HookTable` (no raw read, no second CheckHookTable call); its empty-outcomes check and EmptyOutcome.declared deleted (ReadSchema covers them; EmptyOutcome stays the row type in schema.go); loadOtherData calls ReadGateRules and ReadSchema, no SupportedPilot. walkKnowledge: PackageReaders returns reader -> pending card; pending and built -> finding "drop the pending mark"; not pending and not built -> finding; pending and not built -> NotBuilt. The same pending map serves the schema field readers in fieldReaders.
- knowledge/keys.go: loadRules reads through local.PackageData; the raw struct gains `Pending map[string]string json:"pending_readers"`; PackageReaders returns map[string]string; a pending reader named by no key or schema field -> refused by the walk.
- data: record-schema.yaml gains a top-level `"free_route": "none"` (not in `header`, which lists record/1 fields); header `route` text reads "a routes.yaml id or free_route"; `"writer": "tool"` on sections questions, runs, evidence, knowledge_writes, exits (C reads it); new section `notes` (prefix NOTE; fields `kind` text enum [plan, evidence, change, question, next_step], `text` text, `path` path; readers [record]; from_stage `none`) for ruling 1. knowledge-keys.yaml gains `pending_readers` with the readers absent from this tree (the walk's output decides the list; context, docs_build, run_stage, run_tests and others, each with its card).

Edges: a second routes.yaml row (BOOT provision 9) -> loads; a stage renamed in data -> loads, final stage by position. Missing routes.yaml -> error (unchanged). The g3-F3 input (all prefixes `R`) -> walk finding and record refusal alike (one validator). `rows walk` on this tree -> exit 3 (NotBuilt only) instead of 1.

test:
1. walk_test.go::TestWalkStory split into a table (rows -> expected findings), each row under 60 lines: the M2 row (X1 predicate swapped -> refused by ReadGateRules); the g3-F3 row (prefixes `R` -> refused); a second route row; a renamed final stage; pending-and-built, built-not-pending, pending-not-built readers; a launches row for kind `free` at a stage -> finding.
2. rows_test.go::TestLoadRefusesBrokenStory gains: a stage on no route; free_route equal to a route id; `writer: other`.
3. TestReadSchema: shipped schema valid; the section 1 adversarial inputs refused; `{"kind":"never","section":"requirements","words":"x"}`, a row with both `kind` and `never`, and a section with a never row and an empty row -> each refused.
5. walk_test.go's "wrong fallback" row (floor `other`, valid once E drops `floors`) becomes a required outward_write row whose hook failure is open -> refused (F-g).
4. `go -C factory run ./cmd/factory rows walk` exit 3 with NotBuilt lines only: runs in D's DoD (cmd compiles only after C and D); D's hand-back quotes the tail.

project differs: routes, stages, sections, empty outcomes, reader status -> n/a -- package-internal (the factory's record language; a project's own document forms are axis 6 and stay with the performer and the person's word). free agent: no -- the node gives the free path the `notes` section and free_route read from data; a shared mechanism (the one schema reader) is shown on a path with no stages by C's free-record test.
Estimate: added 120, removed 150; tests added 110, removed 140 (estimate).

### Node C -- record: the stage-free free record, header from data, writer column, M1 (g3-F1, g3-F5 record sites, g3-F7(a), g3-F8(a), g3-F6 part, crap checkHeader/checkItem/derivedFrom/checkRoute/recordQuestion)

owns: factory/tools/record/contract.go, storage.go, edit.go, pause.go, fields.go, history.go, story.go, local_route.go, local_late.go, record_test.go; factory/cmd/factory/record_cli.go, local_question_cli.go, record_cli_test.go, project_test.go (fixture only); factory/cmd/factory/project.go (operatorProject).

Behaviour:
- contract.go: readData, fieldDef, sectionDef, checkSections, validField, checkLeaves and the empty-table binding deleted; loadContract binds rows.ReadSchema and rows.Routes (no rows.Load) (contract keeps the schema, the stage definitions by ID and the route orders).
- Free record (ruling 1): `Init(s, story, route, follows, mode)` with route = free_route and no follows writes a record/1 of the same form and digest with an empty `stages` map. On it: Add takes stage "" (a stage named -> refusal "a free record names no stage; use --stage only on a routed record"); body() admits any schema section (no stage-leaves filter), `writer: tool` sections still refused, empty outcomes from the table; Add and Revise skip `enter` on a free record (enter("") refuses), Stale unchanged; Pause and Resume refuse with the door "leave a notes row with kind next_step; factory record load reads it the next day". checkItem: a free record's row has stage ""; a routed record's row has a known stage. checkStates: a free record's map is empty.
- checkHeader: route is a routes.yaml id or free_route; follows (F-c move) must be empty -- the agent-led header arrives with piece 6; local_checkpoints must be null until piece 6 (F-c move); approved_plan_seq null (unchanged; F-a). No `story`/`none` literal. Mode list from header (unchanged).
- writerDoor reads Sections[s].Writer == "tool"; its seven branches for sections absent from the schema and the "trusted question writer" door go (g3-F7(a)); cascade's critic_findings skip goes.
- story.go: `Free() bool`, `IsFinal(stage) bool` (last stage of the record's route), `Routed() bool` for node D.
- F-c (recommended: move): local_late.go and local_route.go deleted; history.go's late derivation (derivedFrom's LocalCheckpoints branch, lateCheck, lateTestLinks, the late cases of primaryRef) and Story.repairFrom deleted; edit.go::Add's rewind and late-requirement refusals go, Revise's editSource becomes enter; pause.go's AskLocal, AnswerLocal, checkStageDetails' question loop, pending, and local_question_cli.go with the ask-local and answer-local actions go. Under F-c keep: stages.yaml gains `late_findings: true` on three stages (B) and local_late reads it; final stage by IsFinal; tests for checkRoute and derivedFrom.
- record_cli.go (F-b option 1): action `start --story <id> --mode <mode>` calls Init with free_route; refuses a routed start with a door this tree has: "a routed record opens in a later build; for a free record run factory record start --story <id> --mode <m>".
- edit.go::revision keeps the case-file refusal (decided by the Lead: a rework that overwrites the earlier case file loses evidence, W-564PGG; its door names the move, a new path).

Edges: free record and routed record with the same ID -> one record per ticket (Init refuses an existing record, unchanged). FACTORY_STORY alone and nonblank -> record start, add and load pass (F-f); FACTORY_STORY present but empty -> refused as a launch marker (local/caller.go::LaunchField's comment); with FACTORY_KIND also set -> refused (a worker); `--story` differing from FACTORY_STORY -> refused, the door naming this session's ticket. A free row with fields of a `writer: tool` section -> refused with "record a finding instead"; an empty outcome there -> accepted. 8 MiB and 1 MiB caps unchanged. Concurrent writers: one lock per story (unchanged); a crashed holder's lock: closed in piece 2 (local/store.go::Locked names the door).

test:
1. record_test.go::TestRecordValidators (M1, table): for each of approved_plan_seq non-null, `by` changed, `obtained_by` changed, stage state `done`, a free row naming a stage, a routed row with stage "", follows set, local_checkpoints set -> the file rewritten and resealed (test helper `reseal`: decode record.Story, mutate, marshal, record.Digest, re-encode with content_sha256) -> Load refuses with that validator's message; the control row reseals unchanged -> Load accepts.
2. TestFreeRecord: start free, Add notes rows kind plan, evidence (path under stories/<id>/evidence/), change, question, next_step with stage "" -> ids NOTE-1..5; Add with stage `sources` -> refused; Revise of NOTE-1 -> accepted; Pause -> refused with the door; a second Load in a new Store value (the next-day resume) returns the five rows; exit_check of the free record is node D's row.
3. TestWriterColumn: rows of each `writer: tool` section refused; their empty outcomes accepted.
4. TestTypedStory, TestProtectedBatch, TestLocalFiles split to under 60 lines each (g3-F7(c)); headers made only through Init with a route from the shipped routes.yaml (g3-F8 "headers the CLI cannot create").
5. record_cli_test.go: `record start` then `record add`, `record load` in a free record; TestLocalRecordCommandsRefuseAWorker keeps every row (it drives exit_check, whose own `!local.InLaunch()` guard stays); new rows: FACTORY_STORY alone passes start and load; FACTORY_STORY with FACTORY_KIND refused; `FACTORY_STORY=QA-1 record add --story QA-2` refused naming QA-1. These cmd rows run in D's DoD (cmd compiles only after D).

project differs: the record's place `stories/<id>/record.yaml` and the evidence path prefix -> the factory's default place, only the person changes it (W-570PGG, W-572PGG); the notes kinds -> n/a -- package-internal (the factory's own handoff, not a project form). free agent: no -- this node is what gives the free request kept evidence and a next-day resume (W-564PGG); the shared record writer is shown on a path with no stages (test 2).
Estimate (F-c move, F-b 1): added 70, removed 300; tests added 150, removed 180 (estimate). Under F-c keep: removed 60 instead.

### Node D -- exit_check: no route or stage literal, one gate reader, X7 per F-a (g3-F4, g3-F5 exit sites, g3-F7(b), g3-F7(c) TestLocalCoverage, g4-8 exit half)

owns: factory/tools/exit_check/check.go, predicates.go, result.go, trace.go, check_test.go, contract_test.go, predicates_test.go; factory/cmd/factory/exit_cli.go (readExit calls the new Check signature).

Behaviour:
- check.go: storyRoute deleted; `!snapshot.Routed()` -> unknown "stages" (a free record has no stage exit). loadRules returns rules from ReadGateRules; X1 and X7 found by pagescheck.RuleFor(predicate), not by ID; SupportedPilot gone.
- trace.go: `r.Stage == "report"` -> snapshot.IsFinal(r.Stage); requirePlan's `r.Stage != "plan"` -> the stage's required leaves include `checks` (derived from data, no column); priorResults' skip line `row.Stage != "tests" || ...` -> `row.Stage == r.Stage || ...` (it replays results of earlier stages; the owns loop checks the current one); executionGap no longer writes x.results: index() counts live results per key, resultGap flags a count above 1, requireResults checks a count above 0 (g3-F7(b)); requirePlan's note stage "plan" and door "at plan" and requireResults' "report" read the stage from the record. Under F-c move: IsLocalLateRequirement, DeferLocalPlan and Provisional's late branch go with their record functions.
- F-a option B (recommended): Check(root, stage, snapshot) drops `issued`; checkKnowledge, checkOutcomes, validIssued and Explained go; X7 is always `unknown` with the rule's on_unknown, its text saying the knowledge list is bound where a launch issues it. Option A: exit_cli.go reads `knowledge applicable` as the issued list when on_unknown is `default: knowledge applicable at exit` (one on_unknown vocabulary in pages_check), and the X7 door drops "asked with its question ID" until a writer of `questions` rows exists.

Edges: a routed record at its final stage with no results -> debt per obligation (unchanged); a renamed final stage -> same debts (test); gate table invalid -> unknown, exit 3, never met.

test:
1. TestLocalCoverage as a table (rows -> debts, diagnostics), each row named, under 60 lines; one row renames the final stage in a copied package (testpkg) and gets the same diagnostics.
2. TestUnknownExit: free record -> unknown "stages"; invalid gate table -> unknown; option B: any routed stage -> X7 unknown, never met.
3. contract_test.go fixtures carry the implied column.
4. TestLocalCoverage rows: a tests-stage result with a gap (no link to its obligation), checked at the final stage -> the gap note appears (kills the inverted skip); two live results for one key -> a resultGap note on each.
project differs: n/a -- package-internal. free agent: no -- exit_check states that a free record has no stage exit; it adds no demand on the free path.
Estimate (F-a B): added 15, removed 70; tests added 60, removed 90 (estimate).

### Node E -- host_adapter: floors from the table, one JSON decoder (g1-F15; crap CheckHookTable, valid, validShape)

owns: factory/tools/host_adapter/adapter.go, adapter_test.go; factory/data/hook-points.yaml (unchanged unless F-g option 2).

owns also: factory/tools/secret_rows/secret_rows.go (LoadWithPatterns reads through local.PackageData).
Behaviour: the `floors` map goes; exported `HookTable(pkg)` (B's walkOtherTables calls it) reads hook-points.yaml through local.PackageData and CheckHookTable's validation; state() builds Points from the table rows (a seventh row appears in probe_state with no code change); CheckHookTable checks shape (kind, need, failure, required, nonblank floor, unique id) and the safety predicate of F-g, with no point-ID literal and no count tied to code. register() reads the entry line through pagescheck.ReadIndex (Common.EntryLine), not json.Unmarshal. The receipt drops `synthetic` (a written constant compared with itself) and keeps package_digest (read by Checked and state: contradiction C2).
Edges: table unreadable -> probe_state refuses naming the package file (safe direction: no Points printed rather than code floors); a duplicate point -> refused; an existing host-probe.json carrying `synthetic` -> errBadReceipt with the probe door (DecodeJSON refuses unknown fields; re-probing writes the new form); report.Synthetic goes unless a grep finds a reader beyond the receipt.
test: 1. TestHookTable (table): shipped valid; duplicate id; required observe point failing open; the F-g rows; a seventh shipped-shape point -> valid and shown by probe_state. 2. TestStrictProfileAndPages: craft-pages with a duplicate or case-folded `entry_line` -> refused (json.Unmarshal gone). 3. TestProbeWritesOnlyWhatIsRead without `synthetic`; an old receipt with `synthetic` -> errBadReceipt naming the probe.
project differs: hook points -> a harness's points are rows of hook-points.yaml and host profiles (axis 8). free agent: no -- the probe already serves the free path; the node changes only where the floors live.
Estimate: added 30, removed 30; tests added 45, removed 10 (estimate).

## 3. W-564PGG three-path table (what piece 3 makes keep evidence and resume; what waits)

| path | evidence kept by piece 3 after this round | next-day resume in piece 3 | waits for |
|---|---|---|---|
| story flow (route from routes.yaml) | code only: no shipped command opens a routed record in piece 3; record/1, Add, Revise, Stale, exit_check X1 and trace are tested on routed records made by Init | Load; Pause and Resume of a routed stage (tests) | the command that opens a routed record (story start, piece 6); X7's issued list (F-a; launch binding, piece 6); person approval door (L-450PGG and the piece 6 record of section 5). A crashed holder's lock: closed in piece 2 (Store.Locked names the door) |
| agent-led fallback | code only, as the story row | the same Load, Pause, Resume (tests) | checkpoints and the late-requirement machinery (F-c, piece 6 with StartLocal); story verbs (story_local.go, piece 6) |
| free request | stage-free record: notes rows plan, evidence, change, question, next_step; findings, assumptions, unknowns, requirements, sources rows | `record load` reads the record whole; notes kind next_step carries the next move | START.md text naming `record start` (piece 4); `context --free --request` reprint and journal refile (pieces 2 and 4). In piece 3: `record start` (F-b) and FACTORY_STORY sessions (F-f) |

## 4. Seams (one writer per shared file)

- A -> B, D, E: local.PackageData, testpkg.Package (factory/tools/testpkg), GateRule.Implied, RuleFor, ReadGateRules returning the validated table; SupportedPilot, DueLines, Implied(id) gone (B and D remove their calls).
- E -> B: hostadapter.HookTable, the one hook-points reader.
- B -> C: rows.Routes (rows.Load gone), rows.ReadSchema with Schema.FreeRoute, Sections[].Writer, Empty; record-schema.yaml written by B only (C's free record reads `notes` and free_route).
- C -> D: record.Story.Free, Routed, IsFinal; exit_check reads no route literal.
- Compile: rows.Load gone breaks record until C; pagescheck's removals break rows and exit_check until B and D. Each node's DoD is its narrow target (A: ./tools/pages_check ./tools/local ./tools/testpkg; E: ./tools/host_adapter ./tools/secret_rows; B: ./tools/rows ./tools/knowledge; C: ./tools/record -- cmd imports exit_check, which calls SupportedPilot until D; D: ./tools/exit_check ./cmd/factory, C's cmd rows and B's `rows walk` witness included). D, the last node, runs go_checks whole: fmt, vet, test, dead, staticcheck, errcheck, clone, cognitive rc 0 and crap 0 reds.
- Pieces 4-7 callers (named, not changed): rows.Load, replaced by a comma-ok lookup in Routes(root) whose miss is refused naming routes.yaml (context/local_stage.go piece 4; run_stage piece 6), pagescheck.ReadGateRules and DueRuleLines (piece 4 context, piece 6 guidance), record.Load (pieces 4-5), exitcheck.Check and Explained (piece 6), record.LocalLateRequirements and DeferLocalPlan (docs_build, piece 5, under F-c move).

## 5. Findings of map section 7: closed or left

g1-F15 E | g2-F7 A | g2 ONE ROAD A | g2 test notes A | g3-F1 C (ruling 1) | g3-F2 left: piece 6, ruling 2 | g3-F3 A (gate), B (schema, F-h) | g3-F4 D, F-a; (c) person approval door and (d) story_local.go::localExit passing a lone X7 unknown left: L-457PGG (piece 6) | g3-F5 B, C, D; local_late.go per F-c | g3-F6 C per F-c; edit.go::revision's case-file refusal kept (C); rest by A-D deletions | g3-F7 (a) C, (b) D, (c) B, C, D (TestLocalRepair absent: fact F2) | g3-F8 (a) C M1, B M2, (b) A helper; localCheck absent (F2) | g3 seam knownRule A; empty-outcomes F-d | g4-1 left: piece 6 (ruling 2), except operatorProject in this tree: F-f | g4-3 local_late.go per F-c | g4-8 D (TestLocalCoverage); the cmd story tests: piece 6 | g4-11 F-e | g4-12 closed in the cut: main.go::run calls each command's check before run; report writes stderr (fact F6); witness rows stay in record_cli_test.go | g1-F6, g2-12 closed in piece 2 (Store.Locked door) | ReadIndex and LoadWithPatterns reader copies (g3 DUPLICATION analogs): A and E.

## 6. Forks (questions with recommendations; not decided)

- F-a (g3-F4) X7 from the CLI. Option A: execute on_unknown -- the issued list is `knowledge applicable` when the rule's on_unknown says so; the door "asked with its question ID" drops until a questions writer exists; the person door is a data row. L-450PGG then writes a `questions` row (a `writer: tool` section) or a person-confirmed answer X7 reads, and fills approved_plan_seq. Cost +35 lines and a knowledge read in exit_cli. Option B: no X7 predicate in piece 3; X7 is always unknown with on_unknown; the predicate and Explained return with the launch binding in piece 6. L-450PGG changes nothing in piece 3; its writer lands with the piece that brings X7 back. Cost -45 lines. Recommended: B (nothing in pieces 1-3 produces an issued list; RULES Refusals: no stage requires an artifact nothing produces; an unknown never passes).
- F-b free record opening before story start. (1) `record start --story <id> --mode <m>` in piece 3, free route only: +12 code, +15 test; START.md line changes in piece 4. (2) opened by `context --free` in piece 4: +8 in context, a record for every request, even small ones START does not ask to record. (3) implicit Init on the first `record add` with no stage: +6, no new verb, but a mistyped ID opens a second record (against START "never start a second record"). Recommended: (1).
- F-c per file. pause.go: Pause, Resume, enter, editable, checkStates kept (story flow and agent-led wait and resume); AskLocal, AnswerLocal and their question loop moved to piece 6 with local_question_cli.go (a second question home X7 ignores, g3-F6; caller: story_local.go). local_late.go: moved (callers docs_build piece 5 and the local route piece 6; it is true only when local_checkpoints is set, which only piece 6's StartLocal sets -- fact F8); it returns in piece 5 if docs_build needs it to compile, with the `late_findings` stages column. history.go late derivation: moved with local_late.go. local_route.go remainder: moved to piece 6 (StartLocal's file). Recommended: move (about 290 lines leave; checkRoute and derivedFrom crap reds go with them). Option keep: all stay with the stages.yaml column and tests (+60 test lines).
- F-d (P23) empty-outcomes.yaml lets a story with no sources and no requirements reach complete. (1) Replace `no_requirements` (and `no_sources`) with a `never` row ("a story names at least one requirement; the request itself is a source") read by ReadSchema; X1 then demands a row; +5 code. (2) Keep the rows; exit_check adds a final-stage debt when no requirement is live; +10. (3) Leave; the report states "no requirements" as a gap. Recommended: (1) for requirements, the owner's word for sources (P23 is the owner's principle).
- F-e (g4-11) storyFile.read re-validates and secret-scans every field on every command. Recommended: a node of its own after this round, measured first (RULES Engineering: measure before optimizing; the slow test is piece 6's TestLocalQuestionCommands), so this round's M1 validators stay as they are.
- F-f (found; g4-1 in this tree) project.go::operatorProject refuses every record command when FACTORY_STORY is set (local::InLaunch counts it; record_cli_test.go::TestLocalRecordCommandsRefuseAWorker pins it), so a free session with a ticket cannot keep its record (ruling 1 unreachable there). (1) operatorProject uses local.LaunchField for the record command (FACTORY_STORY passes); +1 -1 and one test row. (2) Leave to piece 6 (ruling 2). Recommended: (1).
- F-g (found; safety P13) CheckHookTable's literal requires outward_write and secrets to be required refuse hooks failing closed. (1) A general predicate: a required point with need `refuse` is a hook failing closed, plus a test that the shipped outward_write and secrets rows are required (test input). Direction of error: a data edit setting outward_write `required: false` passes the code. (2) A column `safety: true` on those rows that the predicate reads; same weakness against a data edit. Recommended: (1).
- F-h (found; ruling 3 vs the import graph) record imports rows (record/contract.go imports factory/tools/rows; fact F1), so rows cannot walk a record.Schema reader's result without a cycle. (1) rows owns the reader (ReadSchema), record binds it (AR-1: rows is the one loader); the bindings row names `rows`. (2) record exports Schema(pkg) returning a type rows defines; cmd/factory/rows.go passes it to rows.Walk(root, schema); +10 lines and a rows.go cmd change. Recommended: (1).
- F-i (found; ruling 5 vs the reader) "the write keeps only profile, sha and marker": package_digest is read by Checked and state ("package changed"); dropping it removes that refusal. Recommended: keep package_digest, drop `synthetic` (contradiction C2).

## 7. Small choices closed

- notes is one section with a kind enum, not five sections (one prefix; findings and the tool-written sections keep their meaning).
- free_route is a header key, not a routes.yaml row (a route row would have stages).
- reader status lives in knowledge-keys.yaml `pending_readers` (ruling 4 names that file) and serves schema field readers too (one home).
- plan check derives from required leaves (`checks`), no new column.
- the test package copy lives in factory/tools/testpkg (imported by tests only; factory/internal is outside the forge roots size_ratchet, budgets, universality, rule_cuts and refs read).

## 8. Readers (brief list answered; blind spots)

- record-schema.yaml: craft/exploration.md, craft/levels.md unchanged (findings and levels unchanged); record/contract.go, fields.go changes in C; rows/package.go, rows_test.go, walk_test.go changes in B; forge/mechanisms.json unchanged (its row names no reader).
- stages.yaml: record/fields.go (door text) unchanged; rows/package.go, rows.go, walk.go changes in B; forge/FACTORY.md unchanged (prose); mechanisms.json unchanged. The file changes only under F-c keep.
- gate-rules.yaml: exit_check/contract_test.go changes in D; rows/package.go, rows_test.go, walk.go, walk_test.go change in B; forge/budgets.json unchanged (3 rows, ceiling 50); forge/tests/test_budgets.py unchanged (own fixtures); forge/tools/size_ratchet.py unchanged (reads ids); mechanisms.json unchanged (gate:X1, X7, W1 ids unchanged).
- START.md (piece 4): changes in piece 4 per F-b; cmd/factory/project_test.go, craft-pages.yaml, install files unchanged.
- storage.go, edit.go, pause.go, walk_data.go, due.go: no outside reader (brief).
- Added: knowledge-keys.yaml: knowledge/keys.go changes in B; knowledge.go, knowledge_test.go unchanged (pending_readers optional); rows/package.go changes in B. empty-outcomes.yaml: record/contract.go (C, reader removed), rows/package.go (B, moves to schema.go). hook-points.yaml: host_adapter/adapter.go (E), rows/package.go calls E's HookTable (B).
- Blind spots: transitive readers -- the pieces 4-7 callers of section 4, named; a built path or name -- tools/<reader> dirs named in readers lists (pending_readers); a pinned value -- gate IDs X1, X7, W1 (size_ratchet and test_budgets read ids, unchanged), route ID `story` in tests (test input, allowed); short stem -- `rows`, a common word, owes nothing; prose -- FACTORY.md and craft pages unchanged; stale base -- `base 895ce1a0 is origin/main: no` per the brief (the piece branch; not measured, no shell).
- Grep: pattern `gate-rules|record-schema|stages\.yaml|routes\.yaml|hook-points|knowledge-keys|empty-outcomes` (-i) over the tree less forge/specs, forge/archive, logs: 41 files, 165 hits; less the 10 measure/runs and measure/seeded files and the RECORDS forge/worklist.yaml and forge/owner-words.yaml: 29 files, 135 hits in READER_ROOTS less RECORDS; each is answered above or is the node's own file.

## 9. Contradictions in the brief

- C1: ruling 3 says record exports the schema reader; the import graph forbids rows walking it (F-h).
- C2: ruling 5 drops package_digest, a field Checked reads (F-i).
- C3: ruling 2 leaves g4-1 out, yet operatorProject is in this tree and blocks ruling 1's free record under FACTORY_STORY (F-f).
- C4: the dispatch names W-550CZK in forge/owner-words.yaml; it is not there (fact F4); the drafts cite it only as the verdicts do.
- C5: the brief says local_route.go went to piece 6; the tree keeps a 75-line local_route.go (nextStage, checkRoute, editSource, rewind) -- F-c.

## 10. Facts (each with its command; no shell: Read, Grep, Glob)

- F1 record imports rows: Read record/contract.go import block -> "factory/tools/rows".
- F2 no TestLocalBoundary, TestLocalRepair or localCheck in the tree: Grep `^func ` over record, rows, exit_check tests -> absent (control: TestLocalPause, TestLocalQuestion present).
- F3 no D2 rule in data: Grep `"D2"` over factory/data, mechanisms.json, FACTORY.md, craft -> 0 (control: record-schema matched in the same call).
- F4 W-550CZK not in owner-words.yaml: Grep `550CZK` over forge -> 8 files, owner-words.yaml not among them (control: W-564PGG read in owner-words.yaml).
- F5 operatorProject refuses FACTORY_STORY: Read project.go::operatorProject and local/caller.go::InLaunch; Grep record_cli_test.go -> TestLocalRecordCommandsRefuseAWorker loops FACTORY_STORY.
- F6 g4-12 fixed in the cut: Read main.go::run (check before run) and project.go::report (stderr, ExitCode).
- F7 receipt fields: Read adapter.go::receipt, Checked, state -> package_digest read; synthetic compared with markerSummary.
- F8 nothing in the tree sets local_checkpoints: Grep `LocalCheckpoints\s*(=|:)` over factory -> only `*d.LocalCheckpoints = n` in local_route.go::rewind (needs non-nil).
- F9 record-schema has no plan, change or next-step section: Grep section keys -> 21 sections.
- F10 readers count: the Grep of section 8.
- F11 reader dirs absent: Glob factory/tools/{case_ids,ask,evidence,outward_write,run_tests,stand,world,docs_build,context,run_stage}/*.go -> none (control: the same Glob form listed rows and record files).
- Brief facts cited: go_checks at 895ce1a0 rc 0 except crap (9 reds); rows walk exits 1 (journal accept and hand-back of t-10312PGG).

## 11. Reading trail

Read: the brief; map t-10311PGG; verdicts g3 (whole), g4 findings, g2 finding 7 and test notes, g1 F15; factory/RULES.md whole; owner-words W-564PGG, W-570PGG, W-571PGG, W-572PGG; frame spec section 1 variety walk; free-request-ticket spec section 1 (form); START.md (PR source) lines of free requests and the typed record; tree: record/{local_route,record,storage,edit,pause,contract,story,fields,history,local_late}.go, rows/{rows,walk,walk_data,package,due}.go, pages_check/due.go, exit_check/{check,trace,predicates}.go, host_adapter/adapter.go (receipt, state, register, hook table), cmd/factory/{record_cli,exit_cli,main,local_question_cli}.go, project.go (report to adapter), data/{record-schema head,routes,gate-rules,stages,empty-outcomes,hook-points,knowledge-keys head}.yaml; critic.md readers-search line; dispatch.py READER_ROOTS and RECORDS.
Grep and Glob: as in section 10 and 8; function lists of record, rows, exit_check, host_adapter; test function lists; budgets and size_ratchet gate-rules lines.

## 12. Lead rulings on the forks (15.12.2026; decided by the Lead, until the owner's word; each reversible, on the owner's list)

- F-a: option B. No X7 predicate in piece 3; X7 is unknown with its on_unknown text and never passes; the predicate and Explained return with the launch binding in piece 6, and the person-answer writer (L-450PGG) lands with the piece that brings X7 back.
- F-b: option (1). `record start --story <id> --mode <m>` in piece 3, free route only; the START.md line follows in piece 4.
- F-c: move; the moved symbols are listed, with source ebb916e1, in the piece 6 work-list record. pause.go keeps Pause, Resume, enter, editable, checkStates (wait and resume on every path, W-564PGG); AskLocal, AnswerLocal, local_question_cli.go, local_late.go, history.go's late derivation and the local_route.go remainder go to piece 6 with StartLocal; local_late.go returns in piece 5 with its caller docs_build (cli.go, early.go; map section 2), with the `late_findings` stages column.
- F-d: option (1) for both rows, read from P23 (requirements are always derived, even with no AC; the description is a source): `no_requirements` and `no_sources` become `never` rows. The owner may undo it.
- F-e: not in this round; it goes to the piece 6 fix round, which holds the slow test (TestLocalQuestionCommands), measured first.
- F-f: option (1). operatorProject lets FACTORY_STORY through for the record command (local.LaunchField); FACTORY_KIND still refuses; a `--story` other than FACTORY_STORY is refused; exit_check's own guard stays (node C test 5).
- F-g: option (1). A general predicate: a required point with need `refuse` fails closed; a test pins the shipped outward_write and secrets rows as required.
- F-h: option (1). rows owns the record-schema reader (ReadSchema); record binds it; the bindings row names `rows`.
- F-i: keep package_digest (Checked and state read it); drop `synthetic`.
- C4: premise stale -- W-550CZK is in forge/owner-words.yaml on main and on the session branch, and on the builders' base 94e64dcf.

## 13. Plan review t-10318PGG applied (Lead, 15.12.2026)

Blocking findings 1-5, 7-9, 12a and the others 6, 10, 11, 12b, 13-18 are applied in place above (section 4 order and DoDs; A pair list; B never key, HookTable, Routes; C free Revise, door, F-f rows, project_test fixture; D priorResults, result counts, exit_cli.go, trace notes; E HookTable, secret_rows, old receipt; table of section 3). Re-review t-10319PGG: 8, 9, N1-N6 applied in place (never rows keyed on `kind`; grep patterns end in `"[^"]`; B's cmd witness in D's DoD; D test 4 rows; walk_test fallback row; required-file misses; comma-ok route lookup; empty FACTORY_STORY); dropped: N7 -- the piece 6 carrier paragraph is the source L-457PGG cites, and the byte cap binds a designer draft, not the Lead's edit. Decided by the Lead: rows.Load goes, Routes is the one API (18); edit.go::revision's case-file refusal stays as evidence keeping (11); ReadIndex to A, LoadWithPatterns to E (12b).

Piece 6 carrier (the work-list record opened with this edit cites it): (1) g3-F4(c) the P13 person-approval door with the person-answer writer (L-450PGG), X7's predicate and Explained (F-a B); (2) g3-F4(d) story_local.go::localExit passes a lone X7 unknown and must not; (3) F-c symbols returning from source ebb916e1: AskLocal, AnswerLocal, local_question_cli.go, history.go's late derivation (derivedFrom's LocalCheckpoints branch, lateCheck, lateTestLinks, primaryRef's late cases), Story.repairFrom, the local_route.go remainder (nextStage, checkRoute, editSource, rewind); local_late.go returns in piece 5 with docs_build; (4) F-e, storyFile.read re-validation cost, measured first.

Node B hand-back t-10322PGG (Lead, 15.12.2026). Decided by the Lead, for B's fix round together with the code critic's fixes: (Q1) the draft's premise for deleting validPair was false (rows/assignments.go::FindAssignment falls back to a null-stage row, so free and agent-led launches would pass); the pairing moves to data: a launch (kind, stage) is valid when assignments.yaml holds the exact (kind, stage) row, or the kind's null-stage row lists the stage in a new `launch_at` list (cases: tests, report; fix_round: every stage, written `*`); a null-stage row without `launch_at` (agent_led, free) admits no stage launch; validPair and its stage literals go; rows/assignments.go joins B's owns. (Q2) the stale pending-mark refusal: knowledge.PackageReaders also returns the set of readers named by a key, so a pending reader named by no key and no schema field is refused by the walk. The 12 pending_readers rows and their cards go to the code critic.

Round size (builders' counts of nonblank production lines, added/removed against the estimate): A +101/-72 (45/50); E +54/-38 (30/30); B +349/-259 (120/150); C +117/-474 (70/300); D +41/-134 (15/70); sum +662/-977 (280/600). B's schema.go holds checks moved from record/contract.go, which C removed. Over 2x: owner question L-458PGG before acceptance.
