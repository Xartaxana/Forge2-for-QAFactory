# Scout digest: rows, pages_check and exit_check: what runs in a request and what only in a build (t-10765IMT, 22.12.2026)

Saved verbatim by the Architect from the scout's final message.

Scout digest for t-10765IMT (rows, pages_check, exit_check). Read-only; nothing edited. Paths relative to C:/QAFactory/forge2-repo/. No line numbers.

## 1. Per non-test file: purpose; code lines
Code lines = non-blank (Grep `\S` count) minus comment-only (Grep `^\s*//` count). Lines with /* or */ not subtracted (rows/package.go 2, rows/walk_data.go 1). Test files excluded by name.

exit_check
- factory/tools/exit_check/check.go (32): Check, the exit entry (snapshot to leaf rows, trace, unknown for knowledge list); loadRules reads gate rules.
- factory/tools/exit_check/predicates.go (29): Result.owns, Result.checkLeaves (required section needs a live row or a schema-declared empty).
- factory/tools/exit_check/result.go (84): Result, Debt, Diagnostic, Unknown, Provisional types; Unreadable; Result.ExitCode; unknown/refuse/note helpers.
- factory/tools/exit_check/trace.go (173): local trace checks (links, results, plan and check coverage).

pages_check
- factory/tools/pages_check/due.go (162): GateRule; predicate consts (RowOrEmpty, KnowledgeOutcome, PlanForm, WorkForm, CheckForm, SaveForm, OnboardForm); FreeForms; ReadGateRules (data/gate-rules.yaml); RuleFor; DueRuleLines.
- factory/tools/pages_check/pages_check.go (371): Action, Page, NotCarried, Index types; ReadIndex (data/craft-pages.yaml); PagePath; Run (validates index and pages; --write-how-checked); CommandMarks; HeldMark; validateCommand.
- factory/tools/pages_check/selfcheck.go (160): Common, CommandForm types; generated How-checked renderer (renderPage chain, used only by Run); OutcomeParagraph (runtime, used by free).

rows
- factory/tools/rows/assignments.go (121): Assignment; ReadAssignments (data/assignments.yaml); FindAssignment; Launchable.
- factory/tools/rows/brief.go (37): RenderBrief (%(slot)s fill); consts MAX_PAGES, STAGE_MINUTES.
- factory/tools/rows/due.go (25): DueExit; Stage.validateExit.
- factory/tools/rows/free_stages.go (158): FreeStage; FreeStages (data/free-stages.yaml); TiedPagesProblem.
- factory/tools/rows/launches.go (24): Launch alias; ReadLaunches (data/launches.yaml); FindLaunch.
- factory/tools/rows/package.go (112): bindings (14 data files); packageFiles; walkPackage (Walk only); walkProfiles, walkOtherTables; loadOtherData (runs on load path).
- factory/tools/rows/pages.go (38): craftFiles; readPages; craftFiles.resolve (Walk only).
- factory/tools/rows/rows.go (266): Routes, Stage, Leaves; load (story loader); checkRouteStages, allStages, checkPlanData, readRoutes, bindRoutes, stageIndex, table; Stage.check and helpers; references; Leaves.addTo.
- factory/tools/rows/schema.go (196): Field, Section, Schema, EmptyOutcome; ReadSchema (record-schema.yaml, empty-outcomes.yaml) and its checks.
- factory/tools/rows/walk.go (197): WalkResult; Walk (rows walk check); walkStages, walkCraft, walkRules, bindRules, walkFree, walkFreeBriefs (all Walk only).
- factory/tools/rows/walk_data.go (178): walkSchema, checkLinks, walkReaders, walkPending, readerFile (Walk only); launch type; walkLaunches, checkLaunches, checkDeclaration, validTools (these run on the load path via checkPlanData).

Totals: exit_check 318; pages_check 693; rows 1353.

## 2. Outside callers of exported names (non-test, factory/)
Method: Grep `\brows\.(...)\b`, `\b(pagescheck|exitcheck)\.[A-Z]\w*`, `\.ExitCode\(`, glob !*_test.go over factory/. Aliases: pagescheck = factory/tools/pages_check; exitcheck = factory/tools/exit_check. "(not read)" = enclosing symbol not read.

rows
- Routes: tools/record/contract.go::loadContract
- Stage: tools/record/contract.go::contract (field)
- Schema, ReadSchema: tools/record/contract.go::loadContract; ReadSchema also tools/record/mode.go::ModeWord
- Field: tools/record/fields.go::validation.scalar, ::validation.field
- FreeStages: cmd/factory/project.go::freeToolWords; tools/free/brief.go::freeTable
- FreeStage: cmd/factory/project.go::freeToolWords; many in tools/free/ (ask, brief, feed, gates, next, onboard, run, save, state), not counted exactly
- TiedPagesProblem: tools/free/run.go (not read)
- ReadAssignments: cmd/factory/project.go::grantText; tools/free/feed.go::saidPages, ::writeSaid; tools/free/brief.go::slots; tools/free/free.go::start, ::launch, ::openedNote, ::ledContinue; tools/free/run.go::deadEnd; others in ask.go, onboard.go, run.go, state.go (not read)
- FindAssignment: cmd/factory/project.go::grantText; tools/free/ask.go::banRow; tools/free/free.go::freeRow; tools/free/run.go::runner.brief, ::choicesFor; tools/free/brief.go (not read)
- Assignment: several in tools/free/ (ask, brief, feed, run, next)
- RenderBrief: tools/free/run.go::runner.brief; tools/free/brief.go (not read)
- ReadLaunches: cmd/factory/project.go::freeToolWords; tools/free/run.go::runner.granted
- FindLaunch: tools/free/run.go::runner.granted
- MAX_PAGES, STAGE_MINUTES: tools/free/brief.go (not read)
- FreeLineNoFlow, FreeLineRefile: tools/free/free.go::sayFront; tools/free/next.go (not read)
- FreeLineUntrusted: tools/free/free.go::freeRow; tools/free/brief.go (not read)
- Walk: cmd/factory/rows.go::checkRows
- WalkResult: cmd/factory/rows.go::renderWalk
- No caller outside package: Leaves; DueExit (only walk.go::walkStages); Launchable (only walk_data.go::checkLaunches); Launch (alias, name unused outside); Section; EmptyOutcome.

pages_check
- ReadIndex: tools/collect/collect.go (not read); tools/free/record.go (not read); tools/free/run.go (not read); tools/free/save.go (not read); tools/host_adapter/adapter.go (not read); tools/rows/pages.go::readPages
- PagePath: tools/collect/collect.go::resolvePage; tools/free/record.go (not read); tools/rows/pages.go::readPages
- Page: tools/collect/collect.go::resolvePage
- Action: tools/collect/collect.go::resolveAction; tools/free/save.go::pathSteps
- Index: tools/collect/collect.go::normalize; tools/free/record.go::actionLines; tools/free/save.go (not read)
- Run: cmd/factory/main.go::checkPages
- OutcomeParagraph: tools/free/record.go (not read)
- Common: tools/host_adapter/adapter.go::commandBlock
- CommandForm: tools/host_adapter/adapter.go::commandFormProblem
- HeldMark: tools/host_adapter/adapter.go::commandFormProblem, ::commandBlock
- GateRule: tools/exit_check/check.go::loadRules; predicates.go::Result.checkLeaves; result.go::Result.refuse; tools/rows/walk.go::Walk
- ReadGateRules: tools/exit_check/check.go::loadRules; tools/free/run.go::runner.predicate; tools/rows/package.go::loadOtherData; tools/rows/walk.go::Walk
- RuleFor, RowOrEmpty, KnowledgeOutcome: tools/exit_check/check.go::loadRules
- PlanForm, WorkForm, CheckForm, SaveForm, OnboardForm: tools/free/gates.go (table init); tools/free/run.go (several runner methods); tools/free/save.go (runner.gather, runner.ran); tools/free/state.go (not read)
- FreeForms: tools/rows/walk.go::walkFree
- DueRuleLines: tools/rows/walk.go::walkStages
- No caller outside package: CommandMarks (used only inside HeldMark/validateCommand); NotCarried (field of Index only)

exit_check
- Check: cmd/factory/exit_cli.go::readExit
- Unreadable: cmd/factory/exit_cli.go::checkExit, ::readExit
- Result: cmd/factory/exit_cli.go::checkExit, ::readExit
- Result.ExitCode: cmd/factory/exit_cli.go::checkExit
- No caller outside package: Debt, Diagnostic, Unknown, Provisional (fields of Result only; they appear in its JSON)

## 3. Verbs: does a person's request run them?
Command table: cmd/factory/main.go::commands.
- pages_check -> pagescheck.Run. Factory text (md/yaml/json): verb 0 hits. forge/ci-jobs.json: 1 hit, job "pages" (state built, group quick-a, `go -C factory run ./cmd/factory pages_check`). forge/tests/test_dispatch_paths.py: 1 (same job). forge/tools/go_checks.py: 2 (fuzz package ./tools/pages_check, not the verb). Mark: CI verb.
- rows walk -> rows.Walk. forge/ci-jobs.json: 1 hit, job "w1" (state not_built, `python -B factory/tools/rows.py walk`). Glob **/rows.py: 0 files (positive control, Glob factory/tools/rows/*.go: 22 files). forge/tests/test_dispatch_paths.py: 1 (same row). Factory text: 0. Mark: builder/CI verb with no runner now (the named script does not exist).
- exit_check -> exitcheck.Check. Factory text: data/knowledge-keys.yaml 1 and data/record-schema.yaml 27, both as reader names, not a verb. START/assignments/craft: 0. forge/tools, forge/ci-jobs.json, .github/workflows/ci.yml and release.yml, forge/tests: 0 for the verb (positive control: same pattern hit pages_check and rows walk in those globs). Hits only in forge/specs and forge/archive (out of scope). Mark: no caller.
- record -> record_cli.go::recordCommand -> record.Load -> loadContract -> rows.Routes. Factory text: "factory record" 0 hits. Forge: 0. Mark: no caller.
- journal tickets -> journal/commands.go::runTickets -> OpenTickets -> mergeStory -> s.TicketDetails (set in cmd/factory/project.go) -> record.TicketDetails -> record.Load -> loadContract -> rows.Routes. Named in START.md ("Use `factory journal tickets` to find previous work"), 1 hit. Mark: reached in a person's request. This is the one request path into the rows load, which includes walkLaunches and loadOtherData (ReadGateRules, knowledge.PackageReaders, ReadSchema, hostadapter.CheckProfile, hostadapter.HookTable, secretrows.Load).
- free verbs (tools/free/free.go::Run: start, run, wait, status, resume, next, said, ask). Use rows.ReadAssignments, FindAssignment, FreeStages, RenderBrief, ReadLaunches, FindLaunch, TiedPagesProblem, free-line consts; pagescheck.ReadIndex, ReadGateRules, OutcomeParagraph, form consts; record.ModeWord -> rows.ReadSchema (start only). Named: START names start, status, next, said. assignments.yaml names run (1) and wait (1). resume: only data/hosts/claude-code.yaml allowlist (1). ask: 0 hits (positive control: same grep hit the other free verbs). Mark: reached in a person's request. free does not call record.Load, so it does not reach rows.Routes.
- collect: uses pagescheck.ReadIndex, PagePath, Action, Page, Index. Named in START (`factory collect words`). Mark: request path.
- host_adapter: uses pagescheck.ReadIndex, HeldMark, Common, CommandForm. cmd/factory/project.go init wires freeToolWords and grantText (rows.FreeStages, ReadLaunches, ReadAssignments, FindAssignment) into hostadapter.FreeTools and GrantText. Named in START's operator section (START says an agent in the project's chat never runs it). Mark: operator verb named in START.

## 4. Result lists
(a) Reached in a person's request
- Only via journal tickets: rows/rows.go load path (load, checkRouteStages, allStages, checkPlanData, readRoutes, bindRoutes, stageIndex, table, Stage.check and helpers, references, Leaves.addTo); rows/package.go (packageFiles, loadOtherData, walkProfiles, walkOtherTables); rows/walk_data.go (walkLaunches, checkLaunches, checkDeclaration, validTools); and through them pagescheck.ReadGateRules and rows.ReadSchema.
- Via free, collect, host_adapter: rows/assignments.go (all), rows/brief.go (RenderBrief, consts), rows/free_stages.go (all), rows/launches.go (all), rows/schema.go (all, via ModeWord and the record loader), rows/pages.go::readPages; pages_check/pages_check.go (ReadIndex, PagePath, Index, Page, Action, HeldMark, CommandMarks); pages_check/selfcheck.go (Common, CommandForm, OutcomeParagraph, pageHeading, nextHeading, headingName, sectionEnd); pages_check/due.go (GateRule, ReadGateRules and its checks, RowOrEmpty, KnowledgeOutcome, form consts).
- exit_check/*: no request-time caller.

(b) Reached only by a builder's, operator's or CI verb
- pages_check verb (CI job "pages", built): pagescheck.Run, validateIndex, validateCommand, validateActions, statementIDs, validatePages, validatePageMetadata, pageChecker.checkFile, validateCoverage, validateFiles, reportFailure, the renderPage chain (renderPage, validateRenderInput, renderSection, selfCheckEnd, generatedBlock, renderCriteria, internalReference), change. Also FuzzRenderPage in selfcheck_test.go (run by forge/tools/go_checks.py).
- rows walk verb (CI job "w1", not built, no runner): rows.Walk, WalkResult, walkStages, walkCraft, walkRules, bindRules, walkFree, walkFreeBriefs, walkSchema, checkLinks, walkReaders, walkPending, readerFile, walkPackage, craftFiles.resolve, DueExit, DueRuleLines, FreeForms.
- exit_check verb (no runner found): exitcheck.Check and all of exit_check/ (check.go, predicates.go, trace.go). result.go types still form the verb's JSON output.

(c) Exported names with no non-test caller outside their package
- rows: Leaves, DueExit, Launchable (called internally on the load path, so the code runs, but no outside name), Launch, Section, EmptyOutcome.
- pages_check: CommandMarks, NotCarried.
- exit_check: Debt, Diagnostic, Unknown, Provisional.

## 5. If the (b) code were not shipped, what breaks in factory/
- pages_check Run path (Run, renderPage chain, validators): the pages_check verb and CI job "pages" break. The generated How-checked blocks in factory/craft/*.md can no longer be regenerated; the FuzzRenderPage target breaks. Still needed at runtime: data/craft-pages.yaml (ReadIndex). Tests: pages_check/pages_check_test.go, selfcheck_test.go.
- rows walk path (Walk and walk* helpers, DueExit, readerFile, craftFiles.resolve): the rows walk verb and CI job "w1" break. Data it validates: the 14 bindings in rows/package.go (assignments, craft-pages, dashboard, empty-outcomes, free-stages, gate-rules, hook-points, knowledge-keys, launches, rates, record-schema, routes, secret-patterns, stages) and data/hosts/*.yaml. walkReaders requires a Go directory per reader name, so removing tools/exit_check/ makes the walk report about 27 record-schema.yaml fields as having no production reader file for exit_check. Golden and tests: rows/testdata/briefs/golden.json (brief_test.go::TestGoldenBriefs), rows/walk_test.go.
- exit_check package: cmd/factory/exit_cli.go imports it, so the verb changes in the same edit. Tests: exit_check/check_test.go, contract_test.go, predicates_test.go.
- Caveat: the rows load path is not builder-only. journal tickets reaches rows.Routes through record.Load, so walkLaunches and loadOtherData (including walkProfiles and walkOtherTables) run in a person's request.

## Trail
Searches (Grep unless noted; hit counts as returned):
- `^(func|type|var|const) [A-Z]|^func \([^)]*\) [A-Z]` over factory/tools/{rows,pages_check,exit_check}: exported list.
- `^\s*(const|var)\s*\(` over rows: 1 block in assignments.go, 1 in brief.go.
- Consts in pages_check/due.go (content grep).
- Import grep `"[^"]*factory/tools/(rows|pages_check|exit_check)"` over factory/ (non-test): 24 importers.
- `\brows\.(...)\b` over factory/ (non-test): ~110 lines; `(pagescheck|exitcheck)` pattern: ~50 lines.
- `rows\.(MAX_PAGES|STAGE_MINUTES|FreeLine\w*|Launchable|Leaves|DueExit|Section|EmptyOutcome|Launch|FindAssignment)\b|\.ExitCode\(` over factory/ (non-test): 22 lines.
- `\S` count, `^\s*//` count, `/\*|\*/` count over factory/tools/{rows,pages_check,exit_check}/*.go: per-file figures in section 1.
- `record\.(Add|Revise|Stale|Init|Pause|Resume|TicketDetails|Load|ModeWord|Digest)\(|openFile\(|mutate\(|change\(|locked\(` over factory/ (non-test): 22 lines.
- `TicketDetails\(|record\.[A-Z]\w*` over factory/ (non-test): 14 lines.
- `OpenTickets\(|runTickets\(|Requests\(s` over factory/ (non-test): 6 lines.
- `exit_check|pages_check|rows walk|rows --pilot|factory rows\b` over factory/*.md,*.yaml,*.json: 2 files (knowledge-keys.yaml, record-schema.yaml), count 29.
- Same pattern with -o over factory/*.md,*.yaml,*.json: only "factory rows" (knowledge-keys.yaml, 1).
- `factory (record|exit_check|pages_check|rows)\b` over factory/*.md,*.yaml,*.json: 1 hit.
- `factory (free (start|status|next|said|run|wait|resume|ask)|record|exit_check|journal|collect|host_adapter)\b` over factory/*.md,*.yaml: START.md, assignments.yaml, hosts/claude-code.yaml; "free ask" 0.
- Same pattern on forge/tools (py), forge/ci-jobs.json, .github/workflows, forge/tests: pages_check in ci-jobs.json (1), test_dispatch_paths.py (1), carry.py (1), go_checks.py (2); rows walk in ci-jobs.json (1); exit_check 0 in all four.
- Glob **/rows.py: 0 files. Glob factory/tools/rows/*.go: 22 files (positive control). Glob .github/workflows/*.yml: 2 files.
- Read: factory/START.md (all); cmd/factory/main.go (commands table through checkPages); cmd/factory/rows.go; cmd/factory/exit_cli.go; cmd/factory/project.go (195-242); cmd/factory/record_cli.go (grep); tools/exit_check/{check,predicates,result,trace}.go; tools/pages_check/{pages_check,due,selfcheck}.go; tools/rows/{rows,walk,package,schema,assignments,free_stages,launches,brief,due,pages}.go; tools/rows/walk_data.go (all); tools/record/storage.go (44-64); tools/free/free.go (grep of func/case lines).

Not done
- Enclosing functions not read for about 20 free, collect and host_adapter caller sites (marked "not read" above).
- Enclosing function of cmd/factory/project.go line 128 (s.TicketDetails assignment) not read, so the journal tickets chain assumes that assignment is on every project path (not verified).
- Test files excluded from counts and not read.
- hook and dashboard verbs, and knowledge, secret_rows, dashboard internals not checked for uses of these packages (Grep showed no direct imports). knowledge.PackageReaders, secretrows.Load, hostadapter.HookTable and CheckProfile not sized.
- forge/specs and forge/archive mentions of exit_check and pages_check not read (out of named scope).
- Live CI state (whether job "pages" passes, whether "w1" is wired elsewhere) not measured; all statements are file readings.
