# Scout digest: the free-request package, its verbs, gates and roads (t-10767IMT, 22.12.2026)

Saved verbatim by the Architect from the scout's final message.

Map of C:/QAFactory/forge2-repo/factory/tools/free/ (read only, nothing edited). Keys are <file>::<symbol> under that folder.

Counting method: code lines = Grep count of ^\s*[^\s/]; total = Grep count of ^. Function lengths are approximate (distance to the next function's line, including comments and blanks).
Totals (non-test, 13 files): 4,814 code lines, 5,851 total lines.

## 1. Per file
- answers.go: AnswerOf; its init sets knowledge.Answers. Code 27 / total 36. Top: AnswerOf ~20, init ~1.
- ask.go: ask (records a question), saidQuestion/saidWrite (records a reply), runner asked/park/carry/partAnswer/answerTurn, banRow/banPart (test-file write questions). Code 520 / total 632. Top: ask ~53, banPart ~44, saidQuestion ~41, answerTurn ~40, park ~32.
- brief.go: builds stage briefs: slots, briefRole, per-role fills (planner, executor, checker, scope, final), knowledge/knowledgePrefix, copyState. Code 359 / 435. Top: knowledge ~60, slots ~41, final ~38, checker ~24, executor ~22.
- entry.go: start guard against other open requests (openOthers, otherState). Code 63 / 76. Top: otherState ~27, openOthers ~26.
- feed.go: runner result into the record: feed, pageText, saidPages, writeSaid, retireSaid, writeReply. Code 169 / 202. Top: writeSaid ~44, saidPages ~35, feed ~27, pageText ~22, retireSaid ~17.
- free.go: verb table (subcommands), parse, flagAt, Run, CheckArgs, start/startLocked/agentStart, launched/spawn/launch, run, wait, status/openedNote, resume/answerAt/endRequest. Code 452 / 532. Top: wait ~32, openedNote ~32, startLocked ~31, resume ~29, answerAt ~28.
- gates.go: the exit gates gatePlan, gateWork, gateCheck, gateSave (and gateOnboard in onboard.go) and their form checks; Gates map. Code 591 / 719. Top: readPlan ~55, gateSave ~33, targetProblems ~31, gateWork ~30, routeProblems ~29.
- next.go: agent-led driver for free next: next, lead, leadOn, gateHanded, hand, handOut, sendBack, needSaid, readReply, said. Code 277 / 321. Top: next ~44, said ~44, hand ~30, leadOn ~29, gateHanded ~29.
- onboard.go: onboarding request: gateOnboard (T5), topicProblems, onboardRow, reonboardRefusal, onboardRequest, onboardRoute. Code 261 / 322. Top: topicProblems ~32, gateOnboard ~28, reonboardRefusal ~28, onboardRequest ~25, onboardRoute ~23.
- record.go: Open (record folder and request row), craftFiles, actionLines, fault. Code 104 / 139. Top: craftFiles ~33, Open ~32, fault ~13, actionLines ~11.
- run.go: the runner: runStages, newRunner, beats, stages, stageGroups, call (harness launch), granted, died, takeover, gate, giveBack, owed/writeOwed, agentRoad, led. Code 938 / 1124. Top: call ~42, problems ~41, giveBack ~36, granted ~36, runStages ~36.
- save.go: saver stages (knowledge rows, collect path lines, owners, final steps): save, gather, owners, pathLine, pathSteps, writeFact. Code 483 / 607. Top: save ~44, pathLine ~36, gather ~34, owners ~33, pathSteps ~30.
- state.go: the record: lock, readRows, appendRow, claim/claimRows, where, Stale, runnable, view (printed state), handed, end notes. Code 570 / 706. Top: view ~59, existingNotes ~43, claimRows ~37, handed ~35, finalGone ~22.
Only free.go, parts of run.go and the gates.go entry functions were read; the rest is from names.

## 2. Verbs and flags (verb table: free.go::subcommands; Usage const: free.go::Usage)
Where named: START = factory/START.md; assign = factory/data/assignments.yaml; craft-pages = factory/data/craft-pages.yaml; onboarding = factory/craft/onboarding.md; hosts = factory/data/hosts/claude-code.yaml; code = a Go print or doc.
- start: START (free start --request-file, --onboard); craft-pages; code (onboard.go, ask.go refusal texts). Named.
- run: assign (continue text "factory free run --task"); hosts (permission list); code only: free.go::spawn runs "free run --task --claim".
- wait: assign (watch text with --cap 600; part_ask text with --cap); code: ask.go::news prints "free wait ... --seen".
- status: START (two lines); assign (open-request text).
- resume: assign (retry/without/stop text, --choice); craft-pages (--choice stop); hosts; code (entry.go, state.go, ask.go::banPart text).
- next: START (one line); assign (led-road texts); code: next.go::needSaid and said texts.
- said: START (one line); assign (question text, --option); hosts; code: next.go::needSaid text.
- ask: onboarding.md (verb named in prose); assign (part_ask text with --blocks, --file); code: factory/tools/hook/hook.go text.

Flags:
- start --request-file: START, craft-pages, code. Named.
- start --onboard: START, code (onboard.go). Named.
- start --ticket: START; code (free.go::start). Named.
- start --mode: Usage text and the table only. NAMED NOWHERE in START/assign/craft/hosts/hook.
- run --claim: code only (free.go::spawn; run.go::runStages doc). NAMED NOWHERE for the agent.
- wait --cap: assign (two texts); code (ask.go::news). Named.
- wait --seen: code only (ask.go::news prints it), plus Usage. NAMED NOWHERE in START/assign/craft.
- resume --choice: assign; craft-pages; code. Named.
- said --question: assign; START; code. Named.
- said --option: assign (allow/keep_closed text); code (next.go::said, ask.go::banPart). Named.
- said --checker / --page: code only (next.go::needSaid refusal text). NAMED NOWHERE in START/assign/craft.
- ask --blocks, --file: assign (part_ask text); hook.go text. Named.
- ask --ban, --glob: hook.go text (outside the package); code (ask.go::banPart, ask.go::product doc). NOT in START/assign/craft.

Positive control for the NAMED NOWHERE claims: the same flag regex over START/data/craft hits --request-file, --ticket, --choice etc., so the search works.
Verb counts: START.md has 6 matching lines (Grep free (start|run|wait|status|resume|next|said|ask)\b, count mode); factory/ non-test Go has 44 files with matches incl. tests.

## 3. Gates (gates.go::Gates, keyed by pages_check constants in factory/tools/pages_check/due.go: PlanForm, WorkForm, CheckForm, SaveForm, OnboardForm)
- gatePlan (T1): reads plan.json and answer.md; checkPlan.
- gateWork (T2): reads work.json and plan.json; evidence paths must be inside the project and exist; done or not_done non-empty; accountProblems for targets.
- gateCheck (T3): reads plan.json and checks/<n>.md; checkFileProblems; refuses a plan with no checkers.
- gateSave (T4): reads save.json. Not read in detail.
- gateOnboard (T5, onboard.go): reads onboard.json and questions/<n>.json; topicProblems; knowledgeRowProblems.
Gates return problem strings only; the runner turns them into a gate return or dead end (run.go::gate, not read).
Config rows: factory/data/gate-rules.yaml rows T1..T5 (checks = plan_form, work_form, check_form, save_form, onboard_form). factory/data/free-stages.yaml exit field: free_plan->T1, free_execute->T2, free_check->T3 (groups_max 2), free_final->T4, free_onboard->T5.
Not in the free Gates map: gate-rules X1 (row_or_empty), X7 (knowledge_outcome), W1 (rows_walk). Read by factory/tools/pages_check/due.go (gatePairs) and factory/tools/rows/walk.go. Not traced further.

## 4. Runner: two roads
Harness road (started by code):
- free.go::start -> startLocked: if host_adapter Confirmed (factory/tools/host_adapter/launch.go::Confirmed) is true, launched claims the request and calls spawn.
- spawn starts this same executable as "free run --task <id> --claim <c>", detached, output to runner.log. It starts no harness itself.
- run.go::runStages -> call -> l.CallCancel (host_adapter). The launch profile (argv, resume_argv) comes from factory/data/hosts/*.yaml through host_adapter.
- Symbols: launched, spawn, launch, run (claim path), runStages, newRunner, beats, stages, stageGroups, planBefore, saveOnce, doubtOnce, entry, afterClaim, afterWaiting, afterDeadEnd, takeover, stage, pass, call, granted, died, killedLaunch, owed, writeOwed, sessionEvent, putTokens, rowTokens, feed, saidPages, watchDoor, answerTurn, park, carry, partAnswer, endRequest, answerAt, resume.
Fallback when code cannot start the harness: start writes road row led or solo (free.go::agentStart). The runner does the same when granted finds the grant changed, the launch unconfirmed, or a tool not granted (run.go::granted -> run.go::led, returns errStop). run.go::agentRoad chooses led (profile subagents word yes) or solo. The factory never starts a subagent; it prints the brief path and tells the agent to start one (assign, led text).
Agent road (the chat agent runs the stages): next.go::next, noFlowFirst, agentLed, lead, leadOn, gateHanded, hand, handOut, sendBack, lastPage, handPage, needSaid, readReply, said; run.go::agentRoad, led; free.go::agentStart, ledContinue.
Shared by both roads: gates, save, ask/said storage, state.go.
Only on the launched road: spawn, launch, launched, runStages, beats, call, granted's launch part, died, feed, killedLaunch, owed/writeOwed, sessionEvent, the claim/heartbeat, --claim.

## 5. Harness or OS names
- Non-test Go names no harness (claude, codex) and no shell. Grep claude|codex|windows|linux|darwin|powershell|bash, -i, *.go: non-test hits are only Windows comments in ask.go::questionFile (8.3 names). Positive control: the same pattern hits that comment. Test files also hit (runtime.GOOS in ask_test.go, gates_test.go).
- The package reaches the harness only through factory/tools/host_adapter: Confirmed, Grant, GrantAsk, Proven, Subagents, Launch.CallCancel (adapter.go::Proven, grant.go::Grant, grant.go::GrantAsk, launch.go::Confirmed, launch.go::Subagents). Grep hostadapter\.\w+|exec\.Command|os\.Getenv|runtime\.GOOS non-test: 19 hits.
- factory/data/hosts/claude-code.yaml permission list names free said, run, resume, start (not next, status, wait, ask). codex.yaml not read.
- factory/tools/hook/hook.go text names "free ask --ban write --glob ... --blocks ... --file" and "free resume --choice stop".

## 6. Callers
- Importers: factory/cmd/factory/main.go (free.Usage, free.Run, free.CheckArgs) and factory/cmd/factory/project.go (free.Unavailable, which is brief.go::Unavailable). project.go::launchedFree wraps the ask verb as the one door through the launch boundary.
- Grep \bfree\.[A-Z]\w* non-test factory/: 5 hits (3 in main.go, 1 in project.go code, 1 in a project.go comment naming free.Ask).
- Exported names with no non-test caller outside the package: AnswerOf (linked only by its own init), Slots, CheckSlots, Open, Stale, Heartbeat, ErrClaimLost, Gates, Gate, Plan, Target, Action, Check, Doubt, Record, Request, Row, Q.
- Unexported no-caller check: a Grep of about 75 unexported names (\b(names)\(, non-test) found at least one call site for each. About 130 unexported names were not checked.

## 7. Near-duplicate pairs (noticed, not searched exhaustively)
- free.go::launched and free.go::launch (claim+spawn vs spawn+watch).
- free.go::run and run.go::runStages (both start a runner).
- run.go::deadEnd (package func) and run.go::runner.deadEnd (method): same name.
- ask.go::answerTurn and free.go::answerAt (answer a waiting or dead-end state).
- gates.go::readPlan and run.go::runner.readPlan.
- ask.go::runner.asked, onboard.go::onboardingAsked, onboard.go::requestAsked (three "already asked" computations).
- gates.go::checkFileProblems and state.go::checkFile.
- save.go::owners and save.go::answerOwners.
- gates.go::rowFormProblems and rowWhereProblems.
- feed.go::saidPages and the saidHeader/writeSaid/retireSaid cluster.
- ask.go::numList and ask.go::numbersIn.
- brief.go::Slots and brief.go::slots (exported wrapper and body).

## Not done
- run.go bodies from afterClaim to takeover, stage, pass, gate, giveBack, problems: names only.
- save.go and state.go bodies beyond the names above; gates.go::gateSave and checkPlan bodies; brief.go bodies beyond knowledge; next.go bodies beyond next/said; record.go::Open body.
- Unexported no-caller check covers about 75 of about 205 unexported names.
- Function lengths are approximate; no tool measured them.
- factory/data/hosts/codex.yaml not read.
- Gate rows X1, X7, W1 traced only to pages_check/due.go and rows/walk.go.
- Test files not mapped (out of scope).
- factory/tools/hook/hook.go read only at the ask/resume text lines.

## Trail
Glob factory/tools/free/* (27 files). Grep ^func (\([^)]*\) )?\w+ over factory/tools/free (function list). Grep ^\s*[^\s/]  count *.go (per-file code lines, sum 4,814). Grep ^ count (total lines). Grep hostadapter\.\w+|exec\.Command|os\.Getenv|runtime\.GOOS (19 hits). Grep claude|codex|windows|linux|darwin|powershell|bash -i *.go (6 hits). Grep free (start|run|wait|status|resume|next|said|ask)\b over factory/ count (161 occurrences, 44 files); over START.md count (6 lines). Flags regex over START.md, data/**/*.yaml, craft/*.md (20 hits, omitted lines re-read); flags regex over non-test factory/ (about 100 hits). Grep free\.[A-Z]\w* non-test factory/ (5 hits). Grep "factory/tools/free" repo-wide (2 importers). Grep row_or_empty|knowledge_outcome|rows_walk|gate-rules|free-stages non-test factory/ (about 20 hits). Grep PlanForm/WorkForm constants in factory/tools/pages_check (5 hits). Grep func (Confirmed|Grant|Subagents|Proven|GrantAsk) in factory/tools/host_adapter (5 hits). Grep \b(about 75 unexported names)\( non-test (call sites for each name).
Read: factory/tools/free/free.go (1-520), run.go (1-300, 880-1069), gates.go (1-120, 473-553), onboard.go (24-58), ask.go (150-175, 560-584), next.go (252-277); factory/data/gate-rules.yaml; factory/data/free-stages.yaml; factory/data/assignments.yaml (named lines); factory/START.md (lines 8, 23, 27-30); factory/craft/onboarding.md (25); factory/tools/hook/hook.go (290-301).
