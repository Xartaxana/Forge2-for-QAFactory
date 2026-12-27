# Recon t-11160CWD: the story flow as built on the branch w/story-flow (27.12.2026)

The scout's final message, verbatim. For the goal document `forge/specs/20261227-story-on-request-road-plan.md` (L-698CWD). The scout read a detached checkout of `origin/w/story-flow` at a78d4e38, outside this repository's main checkout; its paths are relative to that checkout. The Architect's spot check is at the end.

DIGEST: story flow as built on branch w/story-flow, folder of the detached checkout. Facts only, read from that folder. Nothing was run, nothing was written. Verdict: none offered; no journal accept or reject was run.

Base for carriers: all paths are under the checkout of the branch.

## E1. Stages of the story route (6 rows, all runs_on story)

Carrier: factory/data/stages.yaml::rows. Every row has "stop": "none". Brief text: factory/data/assignments.yaml::rows[kind=performer, stage=X] and rows[kind=critic, stage=plan|tests|report]. Gate and critic rows: factory/data/gate-rules.yaml::rows.

| stage | brief (performer role) | craft pages | required / optional leaves | exit | critic |
|---|---|---|---|---|---|
| sources | requirements analyst; leaves targets as a findings row about plan:targets | requirements, questions-to-person, test-design | req: sources, understanding, requirements; opt: findings, assumptions, unknowns, questions | G1 | none |
| product | product scout; health runs row, looks as findings kind look | stand, test-data, exploration, questions-to-person | req: runs, evidence; opt: findings, assumptions, unknowns, questions, requirements, sources | G2 | none |
| plan | test planner | requirements, impact-analysis, check-selection, test-design, levels, api-and-contract, automate, test-doubles, regression, questions-to-person, stand, test-data | req: expectations, checks, diff_hunks; opt: requirements, questions, findings, assumptions, sources | G3 | G3.C, fix_rounds 2 |
| tests | tester of one group; tests row written before the first run | test-case, test-design, test-code, api-and-contract, manual-pass, exploration, red-analysis, automate, test-doubles, questions-to-person, stand, test-data | req: cases, tests, links, runs, results, evidence; opt: reds, findings, assumptions, questions, requirements, sources, expectations, checks | G4 | G4.C, fix_rounds 2 |
| reds | analyst of reds; one bugs row per root cause | red-analysis, bug, test-design, test-case, questions-to-person, stand, test-data, manual-pass | req: reds, bugs; opt: runs, findings, cases, requirements, questions, sources, tests, links, expectations, checks, evidence, results | G5 | none |
| report | performer row, reads the whole record; writes answer file and save.json | report, bug | req: none; opt: findings, requirements, questions, sources, bugs | T4 | T4.C, fix_rounds 2 |

- Groups: only tests has groups_max 1 (stages.yaml). Groups run one after another (seams ruling, section 5).
- Fix rounds: fix_rounds 2 on G3.C, G4.C, T4.C (gate-rules.yaml). Code: factory/tools/free/story_critic.go::criticStep, line 55 (rd.rounds < FixRounds).
- Gate predicate: every G1 to G5 row names "S2.1". The only predicate in factory/tools/exit_check/story_rules.go::predicates is S2.1 (leavesFilled, predicates.go). T4 is the free road's save-form check, reused per spec part-D D-1; gateSave at factory/tools/free/gates.go::gateSave (line 657). I did not trace its wiring to the report line by line.
- Critic briefs: plan critic (assignments.yaml, kind critic stage plan): try to show a consequential failure gets through; check expectations against cited sources and the diff hunks. Tests critic (stage tests): read each check's case, test and result; break a copy of the test by putting the broken-product value in place of the answer, changing a double's answer, or inverting the check. Report critic (stage report): read save.json and the answer against the record. Critics write only findings rows (part_critic text, assignments.yaml).
- Silent critic: handed a second time once, factory/tools/free/story_critic.go::criticStep lines 52 to 54.
- Critic launch sites: the three gated stages plan, tests, report, plus that one re-hand. No other launch site found.
- Brief kinds with no code caller: "cases" (case author, stage null) and "explore" (deep look, stage reds) exist in assignments.yaml. Non-test Go calls only FindAssignment with kinds performer or critic (story_brief.go::storyText lines 43 to 47). Not found: any code path that launches them.

## E2. Story record

Carrier: factory/data/record-schema.yaml (sections). Header: request, ticket, schema, route, entry, seq, approved_plan_seq, content_sha256. Path: factory/tools/record/storage.go::48 gives free/<id>/record.yaml.
- requirements: text, source (ref sources), placement, found_while, why_not.
- checks: requirement (ref requirements), level, scale, mode (auto, manual, person, none), then (list), check_group (fields.go), variant, and others.
- expectations: requirement (ref), kind, source, readiness. diff_hunks: path, text, requirement (ref), out_of_scope.
- tests: what, test, files, requirement (ref), checks (refs checks), origin, where, action, how, lost, real, substituted, answers_from, absent.
- links: obligation, test (ref tests), check (ref checks), evidence (refs evidence).
- results: obligation, result (enum passed, failed, not run, unknown), run (ref runs), evidence (refs), reason, why, quote, question (ref questions).
- reds: cause, root_cause, run, bug (ref bugs), tests (refs), evidence, change, ground.
- bugs: title, steps, expectation, source, fact, repro, evidence, linked (refs bugs), severity, scale (known critical, major, medium, low), severity_why, file, found_by, confirmed, red_test, manifestations.
- Link chain: a check's obligation is "<check id>.<position>" (factory/tools/record/trace.go::ObligationID). factory/tools/record/trace.go::LinkedTest requires: the obligation is a known one, the test is a tests row, the check id matches, the test's requirement equals the check's requirement, and the test's checks list contains the check id. Results join to links by obligation. Reds join to bugs and tests.

## E3. Stops for the person

- Code declares no stop row: factory/tools/rows/rows.go::doors (line 100) refuses any stage with stop other than "none".
- FACTORY.md section 3 (mermaid and table) and section 4 describe stops after stages 1, 3, 5 and 6. No code holds them. seams section 5, fork S2-2 says: no stop at the report while nothing goes outward.
- Live question from any stage: a blocking question sets the stage to waiting (factory/tools/free/ask.go; run.go line 341: a critic asks nobody, ask.go line 459).
- `--bug` question, story only: factory/tools/free/ask.go::bugPart, lines 305 to 314. Rejected on a free request, and refused with --ban.
- Dead end after one return (story_gate.go::storyLeft, lines 277 to 302): factory/tools/free/run.go::deadEnd, lines 836 to 867. Live: the person is asked, with part_dead_end options retry or stop. Comparison, and night without a ceiling: state "stopped", named, no question.
- Ceiling: factory/tools/free/ceiling.go::stopAtCeiling, called from factory/tools/free/next.go::hand line 216. Shared with the free road. Live: the person is asked; night keeps the question.
- Group debts (story_gate.go::groupDebts, lines 65 to 76): given back once, then kept as a debt and named in the report. Not a stop.
- End: factory/tools/free/run.go::finish (line 124) runs the savers and writes a done row with the debt count. Live: the person gets the whole answer and the list of open questions (assignments.yaml part_ask_list).

## E4. Story-only packages and pages, and what they reuse

Story-only code: factory/tools/free/story.go, story_brief.go, story_critic.go, story_gate.go, story_rows.go, lead.go (leadStage with Critic and Stop). factory/tools/record/story.go (Story: Live, Required, IsFinal, onRoute, Routed), storage.go, edit.go (MayWrite and the critic's writes), history.go, fields.go (validation incl. obligation, checkPath), proof.go, trace.go, files.go, contract.go. factory/tools/exit_check/story_rules.go, predicates.go, check.go, trace.go, result.go. factory/tools/rows/assignments.go, schema.go (SectionForm), rows.go. factory/cmd/factory/exit_cli.go (the exit check verb). factory/data/stages.yaml, gate-rules.yaml, record-schema.yaml, assignments.yaml. Craft pages: factory/craft/*.md.

Reused from the free road: factory/tools/free/run.go (runner, gate, finish, saveOnce, deadEnd, errStop, errHanded), next.go (hand, ceiling call), ask.go (questions, mirror), ceiling.go, changes.go (r.changes), brief.go (saveForm and part_save_form slots, lines 51 to 75), state.go (readRows, modeOf), gates.go::gateSave. factory/tools/knowledge (Redacted, OneLine).
Spec-only, not traced in code: the savers (free/save.go) for the story end (seams S1-4).

## E5. Where the story decides how many autotests, and merge or parametrise

- No code. No non-test Go file in factory/tools mentions parametrise, framework or consolidate; the only hits are golden fixtures under free/testdata and rows/testdata. No numeric cap on tests in gate-rules.yaml, record-schema.yaml or stages.yaml.
- Craft decides: factory/craft/automate.md, heading "How many tests": for each group of checks pick reuse unchanged, extend, parametrise, consolidate into one scenario, or write new. Cases and tests are many-to-many. Heading "No working test base": propose a minimal base; the framework is chosen by judgement from the project's stack, and a framework named in the page is an example, not a condition.
- factory/craft/levels.md line 13 (merge candidates) and line 44 (parametrised example). factory/craft/check-selection.md line 69: search existing tests first, extend or parametrise before adding. factory/craft/test-code.md lines 50 and 66: critic asks whether an existing test was looked for and whether extend, merge or parametrise was weighed.
- Brief: assignments.yaml, tests row: "Write a case for each check that needs one. Automate the checks marked automated"; origin new or existing is a text field (record-schema.yaml, tests.origin).
- FACTORY.md section 15 item 4 states the owner's criterion (fit to the project's framework, parametrise where fitting). No code check found for it.

## Completeness
- All six route stages covered (E1). All critic launch sites named: plan, tests, report, and the silent re-hand.

## Not done
- Did not read craft pages other than automate.md (only grep hits from others). Did not read story_brief.go, ask.go, free/save.go, record/history.go or proof.go in full; the claims above rely on the sections named.
- Did not trace gates.go::gateSave to the T4 row line by line; the wiring is from spec part-D.
- Did not verify "cases" and "explore" dead status beyond the grep of FindAssignment kinds.
- Did not read measure/runs. Glob listed names under measure/ and nothing was opened. Did not open the seeds or the traps folders. Did not read the main checkout.
- No command was run, so no tests and no verification run; no file was edited, so none was owed.

## Trail
Files read (under the checkout of the branch): forge/FACTORY.md; factory/START.md; factory/RULES.md; forge/specs/20261224-story-flow-part-D.md (whole); forge/specs/20261224-story-flow-seams.md (whole); factory/data/stages.yaml; factory/data/record-schema.yaml; factory/data/gate-rules.yaml; factory/data/assignments.yaml (first 400 lines, including all story briefs and critic rows); factory/tools/exit_check/story_rules.go; factory/tools/record/story.go (grep only); factory/tools/record/trace.go (lines 1 to 40); factory/tools/record/fields.go (lines 136 to 153); factory/tools/free/story.go (lines 160 to 280); factory/tools/free/story_critic.go (lines 27 to 67); factory/tools/free/story_rows.go (lines 1 to 140); factory/tools/free/story_gate.go (lines 275 to 305); factory/tools/free/story_brief.go (lines 25 to 75); factory/tools/free/run.go (lines 124 to 168; 648 to 706; 835 to 868); factory/tools/free/free.go (grep only); factory/craft/automate.md (lines 1 to 70).

Searches (Grep unless noted; scope factory/tools or factory/data or factory/craft, usually excluding *_test.go): `(?i)critic` in factory/tools (content) and factory/data; `(?i)(stop_question|dead_end|...|mirror)` in factory/tools/free (content); `(?i)(parametri|framework|merge|one test per|...)` in factory (content); Glob `**/*story*` under the checkout (names only, no contents opened); `(?i)stop` in story*.go, lead.go, run.go, exit_check/*.go, rows/rows.go; `func |^// ` in story.go and story_gate.go; `func \(r \*runner\) (finish|hand|gate|deadEnd|stopAt)` and errStop/errHanded in factory/tools/free; `--bug|ceiling|...` in factory/tools/free; `^func |^//` in exit_check/story_rules.go, record/story.go, exit_check/predicates.go; `"explore"|"cases"|...` in tools free/rows/record/exit_check; `FindAssignment\(|kind\s*=` in factory/tools; `(?i)parametr|framework|consolidat` (count and content) in factory/tools and factory/craft; `func gateSave|func \(r \*runner\) changes\(|func save\(|record\.yaml|...` in factory/tools; `"obligation"|save_form|gateSave\(` in factory/tools.

## The Architect's spot check (27.12.2026)

Run on the same checkout: `stages.yaml` holds six stages (sources, product, plan, tests, reds, report), each with `"stop": "none"`, exits G1 to G5 and T4, `groups_max` 1 on tests; `gate-rules.yaml` holds `fix_rounds` 2 on G3.C, G4.C and T4.C and on no other row; `rows.go`, function `doors` of a stage, refuses a stage whose stop is not `none`. All three hold. So the story as built stops for the person nowhere by a stage's own rule: the stops FACTORY.md describes after stages 1, 3, 5 and 6 are held by no code.
