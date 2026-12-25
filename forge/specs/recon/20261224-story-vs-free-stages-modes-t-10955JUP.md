# Scout digest t-10955JUP, verbatim: the story flow's code against the free request's code -- stage tables, routes, mode words (tree: w/story-flow-sync at the merge of main, 24.12.2026)

t-10955JUP scout digest (read-only; tree /home/user/wt/story-flow-sync; no edits, so no verification run was due)

finding rows (story-side stage/route/mode concerns):
story: factory/data/stages.yaml::rows (6 rows in order sources, product, plan, tests, reds, report; keys id, name, outcome, reads, leaves{required,optional}, craft, exit, critic, stop, grouped, parallel_max) | free: factory/data/free-stages.yaml::rows (5 rows in order free_plan, free_onboard, free_execute, free_check, free_final; keys id, label, runs_on, exit, page, test_page, view_page, onboarding, questions_max, onboarding_version, groups_max) | different key sets and ids; story stages carry leaves, reads, craft and exit as an empty list in every row; free stages carry runs_on, an exit gate id T1..T5 and page names; the onboarding stage exists only on the free side.
story: factory/data/stages.yaml::schema ("stages/1") | free: factory/data/free-stages.yaml::schema ("free-stages/1") | same top-level shape (schema + rows), different tag.
story: factory/data/routes.yaml::rows (one row id "story", stages [sources, product, plan, tests, reds, report]); factory/data/routes.yaml::schema ("routes/1") | free: none (no routes file); route = runs_on words on factory/data/free-stages.yaml::rows (answer, work, work_checked, onboard) | story: explicit ordered route list in its own file; free: no route list, order is row order, route is a word per stage row.
story: factory/tools/record/contract.go::loadContract (rows.ReadSchema + rows.Routes from the package dir; fills contract.stages and contract.routes maps keyed by id) | free: factory/tools/free/brief.go::freeTable (rows.FreeStages on os.OpenRoot(s.Package)) | story: two maps; free: one ordered slice.
story: factory/tools/record/contract.go::contract (fields stages map[string]rows.Stage, routes map[string][]string) | free: factory/tools/free/run.go::runner (field table []rows.FreeStage) | story: keyed maps; free: ordered slice plus items/index.
story: factory/tools/record/story.go::Story.onRoute (slices.Contains(routes[d.Route], stage); false when off route, no refusal) | free: factory/tools/free/run.go::runner.stages (skips row unless slices.Contains(st.RunsOn, r.plan.Route)) | same membership idea; story returns false, free filters.
story: factory/tools/record/story.go::Story.IsFinal (last element of routes[d.Route]) | free: factory/tools/free/brief.go::roleOf (by table position: index 0 planner, GroupsMax>0 checker, last index final) | final stage by route list vs by table position.
story: factory/data/stages.yaml::rows[].name (e.g. "sources and requirements") | free: factory/data/free-stages.yaml::rows[].label (e.g. "planning"); factory/tools/free/state.go::stageLabel (table lookup by id, falls back to the id) | key name differs; free falls back to the id.
story: factory/data/stages.yaml::rows[tests] (grouped true, parallel_max 2) | free: factory/data/free-stages.yaml::rows[free_check] (groups_max 2); factory/tools/free/run.go::runner.stageGroups reads GroupsMax and plan.Checks | story: flags plus parallel cap; free: a per-stage max of checker groups.
story: factory/tools/exit_check/check.go::Check (verdict by leaves and trace; refusal "Cannot resolve the stage and its leaves in this story." when Required is empty; Unreadable when schema is not record/1) | free: factory/tools/free/run.go::runner.gate (runs runner.predicate then writes the gate row) | story returns a verdict; free writes rows and dead ends.
story: factory/tools/exit_check/check.go::loadRules (pagescheck.ReadGateRules(root), pagescheck.RuleFor with RowOrEmpty and KnowledgeOutcome) | free: factory/tools/free/run.go::runner.predicate (pagescheck.ReadGateRules(s.Package); rule.ID == st.Exit; Gates[rule.Predicate]; refusal "free: exit %q of %s names no gate rule with a free gate") | story picks rules by predicate constants; free picks by the row's exit id.
story: factory/tools/record/mode.go::modeWords (splits schema.Header["mode"] on "|"; no literal list; header text is factory/data/record-schema.yaml line 3: "live|comparison|night") | free: factory/tools/free/mode.go::modeWords (literal []string{"live","comparison","night"}) | same three words; story reads them from the schema header, free keeps its own list (its comment says so); story mode.go raises no refusal.
story: factory/tools/record/story.go::Story.Mode (field, json "mode", stored per snapshot) | free: factory/tools/free/mode.go::modeWord (env FACTORY_MODE, default "live"; refusal "mode %q is not one of %s; set FACTORY_MODE to one of them"); factory/tools/free/state.go::modeOf (reads the start row's "mode"; factory/tools/free/run.go::deadEnd branches on it) | story stores the word per record; free reads env and start row, and only free raises a refusal.
story: factory/tools/record/record.go::present (TrimSpace non-empty and local.Store.Check) | free: factory/tools/free/free.go::start (s.Check(text) on the request) | blank test only on story side; not a stage/route/mode reader.
story: none | free: factory/data/free-stages.yaml::rows[free_onboard] (onboarding true, questions_max 10, onboarding_version 1); factory/tools/free/run.go::runner.onboardPlan (route = the onboarding row's one runs_on word; refused as a package defect otherwise) | free-only.

no twin lines (story-side symbols with no counterpart in the read files):
no twin: factory/tools/record/story.go::Story -- record snapshot type; free keeps rows as untyped map (factory/tools/free/state.go::Row)
no twin: factory/tools/record/story.go::StageState -- no per-stage state struct; free derives state from the last state row (state.go::lastKind)
no twin: factory/tools/record/story.go::Draft -- add-packet type; no free counterpart in read files
no twin: factory/tools/record/story.go::Item -- typed row with supersedes; free rows are untyped maps
no twin: factory/tools/record/story.go::Item.Text -- typed field reader; free reads fields by key (state.go::kindOf and str)
no twin: factory/tools/record/story.go::Item.List -- typed list reader; none in read files
no twin: factory/tools/record/story.go::Story.Live -- supersedes-chain filter; free filters by kind only (state.go::kindRows)
no twin: factory/tools/record/story.go::Story.Knows -- section check; no free section table
no twin: factory/tools/record/story.go::Story.EmptyAllowed -- empty-outcome check; none in read files
no twin: factory/tools/record/story.go::Story.EmptyWords -- empty-outcome words; none in read files
no twin: factory/tools/record/story.go::Story.Sections -- section keys; none in read files
no twin: factory/tools/record/story.go::Story.Required -- per-stage leaves; free-stages has no leaves key (free brief text comes from the performer row, free/brief.go::slots)
no twin: factory/tools/record/story.go::Story.Routed -- route existence; no route-existence check in read files (run.go::runner.onboardPlan checks word count only)
no twin: factory/tools/record/story.go::Story.rowStage -- entered-stage check; none in read files
no twin: factory/tools/record/details.go::goal -- ticket goal type; free start reads request and ticket (free.go::start)
no twin: factory/tools/record/details.go::briefText -- redacted preview of the goal; none in read files
no twin: factory/tools/record/details.go::TicketDetails -- goal read for the ticket list; none in read files
no twin: factory/tools/record/details.go::liveGoal -- goal anchor from the understanding section; free has no understanding stage

completeness: story-side top-level symbols read whole: record/story.go (Story, StageState, Draft, Item, Item.Text, Item.List, Story.Live, Story.Knows, Story.EmptyAllowed, Story.EmptyWords, Story.Sections, Story.Required, Story.Routed, Story.IsFinal, Story.onRoute, Story.rowStage), record/mode.go (modeWords), record/record.go (present), record/contract.go (contract, loadContract), record/details.go (goal, briefText, TicketDetails, liveGoal), exit_check/check.go (Check, loadRules); no consts or vars on the story side. Story data top-level keys: stages.yaml (schema, rows), routes.yaml (schema, rows); both covered above.
Free-side symbols named were checked by Grep: brief.go::roleOf, brief.go::freeTable, mode.go::modeWord exist in their files.

verdict: none given (dispatch non-goal: no verdict on which side is right). Fork as fact: the mode words are the same three today on both sides, held in two places (story: schema header; free: code).

trail:
- read whole: /tmp/claude-0/s/873736208073/scratchpad/scoutA.txt; tree files factory/data/stages.yaml, factory/data/routes.yaml, factory/data/free-stages.yaml, factory/tools/record/story.go, factory/tools/record/mode.go, factory/tools/record/record.go, factory/tools/record/contract.go, factory/tools/record/details.go, factory/tools/exit_check/check.go, factory/tools/free/mode.go, factory/tools/free/next.go, factory/tools/free/free.go, factory/tools/free/brief.go, factory/tools/free/run.go, factory/tools/free/state.go (all under /home/user/wt/story-flow-sync)
- Grep `^(func|type|const|var) ` -n over factory/tools: output overflowed to a file, not used for any row (hit count not taken)
- Grep `^[A-Za-z_][A-Za-z0-9_-]*:` over factory/data: 0 hits, not relied on
- Glob `**/*` over factory: file list only, not used for claims
- Grep `^func (Routes|ReadSchema|FreeStages|ReadGateRules|RuleFor|freeTable|modeWord|roleOf)\(` over factory: 8 hits (positive control: freeTable, roleOf, modeWord present)
- Grep `comparison` -i over factory, files_with_matches: 20 files (positive control: free/mode.go hit)
- Grep `comparison` -i over factory/tools/record, content: 3 hits, all in *_test.go (positive control: the test hits show the shape matches)
- Grep `comparison` -i over factory/tools/paths/paths.go: 2 hits, both comments
- Grep `mode` -i over factory/data/record-schema.yaml: 2 hits (lines 3 and 131)
- Grep `schema` -i over factory/data/record-schema.yaml: count 2 (positive control)

Not done:
- Bodies of rows.Routes, rows.ReadSchema, rows.FreeStages, pagescheck.ReadGateRules, pagescheck.RuleFor, and the Gates map, Record type, routeSets, onboardRow, checkLeaves, checkTrace, str: referenced but defined outside the given files; only signatures checked by Grep, not read.
- factory/data/record-schema.yaml read only by Grep (lines 3 and 131), not whole; gate-rules.yaml and craft-pages.yaml not read.
- Test files (*_test.go) not read; no test behaviour claimed.
- Free-side files outside the given list (free/ask.go, free/gates.go, free/entry.go, free/record.go, etc.) not read.
