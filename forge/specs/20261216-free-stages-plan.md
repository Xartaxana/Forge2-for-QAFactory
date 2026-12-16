# Plan, revision 5: a free request as stages started by code (W-604LOQ)

Designer task t-10367LOQ (attempt 2), 16.12.2026. Briefs: `forge/specs/20261216-free-stages-brief.md`, the fix brief `forge/specs/20261216-free-stages-fix-brief.md` (its rulings decide). Review answered: `forge/specs/reviews/20261216-t-10367LOQ-free-stages-plan-review.md`. Reference behaviour: `measure/free-path/road/stages.py` at its defaults (`--checker second-led`, `--executor free`); result `measure/runs/phase4/free-path/road/result.md` (section 2 the mechanism). Base: `factory/` as it stands (main 6037c68 plus the manual-pass edit). A plan: no code. Part A of a split: the nodes are part B (section 7).

## Revision 5

- F1 -> rows on the existing tables with new ids; table `schema extensions`; one line per implied rule; per-call cap only in `launches.yaml`; `groups_max`, with why -> sections 0 (C5), 3.
- F2 -> knowledge `by: session`, package unchanged; save mapped onto `action`/`read`/`gap`; route doubt = collect kind `doubt` (E9) -> section 5.
- F3 -> `read` only for pages code handed -> section 5 item 8.
- F4 -> session cost = its largest value; reply = first `result` line, durations summed -> section 2.
- F5 -> tool config and stripped environment in launch data; model out (C1); same-model baseline; spend in the journal (E8) -> sections 0, 2, 3, 6.
- F6 -> `free agent:` states the agent-led result; `context --free` and the `free` row replaced; no-resume host decided, unmeasured, run named -> sections 2, 8, 10.
- F7 -> N4 in three, with waiting and `wait --cap` rows -> nodes owe.
- F8 -> sixteen mock checks plus one, all blocking; group edges decided -> section 2.
- F9 -> briefs unchanged; `work` save taken by code from `work.json` -> section 5.
- F10 -> Fork 1 deleted; one launcher a decision -> section 2.
- F11 -> r38-r43, route-set-2, `hook-points.yaml` -> sections 0, 6, 8.
- F12 -> start-load line (C6), `secret_rows`, FACTORY.md 2/5/6, `new, unmeasured` labels -> sections 0, 1, 2, 10.
- F13 -> fresh relaunch from page 1; dead replies kept, not carried -> section 2.
- W-606LOQ: old Forks 5, 8, 10 gone (section 1, C4). Seam-note statements removed; section 10 redone.

## 0. Contradictions (measured; trail at the end)

- C1. Fix brief F5: "The launch data carries the model". `factory/RULES.md` (Writing factory code): "The factory binds no model: its roles run on the model the project's harness gives, and the yardstick is the free agent on that same model". The draft runs on the file: no model in any factory row; the acceptance run sets the model in the harness outside the package (as `measure/free-path/U3/card.yaml` `model:` did) and names it.
- C2. Both host profiles say `"launch": "unknown: safe isolated launch not configured"`; `factory/data/hook-points.yaml` row `launch` has `"floor":"agent_path"`. Today no host starts an agent from code: the agent-led road is the default everywhere until a profile's launch is confirmed.
- C3. `forge/FACTORY.md` section 2: a free request has "списка стадий нет" and the agent leads; W-587LOQ and W-604LOQ rule the other way; section 5 counts a second relaunch and two fix rounds against this plan's one return per gate; section 6 has one record writer tool. N0 edits sections 2, 5, 6.
- C4. W-606LOQ item 2 changed the measured planner and executor briefs (`executor_pages`, deep-look in two places); its `open`: "a series of three is run before it enters the plan as measured". The plan carries the briefs as `under measurement, r44-r46`; the nodes take them from `stages.py` at the commit the Lead names after scoring r44-r46 (r41-r43's commit if that series is worse).
- C5. `stages/1` as it stands cannot hold the free stages: a route's first stage must read nothing and its last must read `*` (`rows.go::checkHandoff`), so a one-stage route `answer` cannot exist and a stage cannot be last on one route and middle on another; reads must be `record-schema.yaml` sections (`walk_data.go::checkLinks`); any stage `exit` list is refused outside preview ("expected no stage-specific gates", `rows.go::checkRouteStages`); `parallel_max` is the number of groups at once on the stand, replaced by the project key `parallel_max` (`knowledge-keys.yaml`, `factory/craft/stand.md`), not a count of agents. Answered by the extensions of section 3.
- C6. `factory/RULES.md` (Writing factory code): "factory text added to a role's start load removes at least as much". The stage briefs (planner about 6 KB) add more than the `free` row and `START.md` text they replace remove; W-604LOQ ("весь сработавший механизм") rules the mechanism carried whole. The owner word wins; the growth is measured and named (N0 report), and `stage_start_load` is still unset.

## 1. The stages, what each agent is given and writes

Four stage rows, a fresh agent each, the task record between them; code starts each, gates its files, returns the agent once. Brief texts are the mock's, carried into `assignments.yaml` (section 3); no brief names a product, feature or defect (W-586LOQ).

| stage | given (by code) | writes |
|---|---|---|
| `free_plan` | request verbatim; knowledge (data to verify, never a right); craft index (actions with page ids; per page its title and the first paragraph of `## Outcome`); pages readable in the record folder | `plan.json`: goal, route (`answer`/`work`/`work_checked`), route_why, sources, actions with page ids, `executor_pages` (deep-look on a request to test or check a product; under measurement r44-r46), risks, checks (at most `groups_max`, about `group_pages_advice` pages each, deep-look with one checker), route_doubt (masked), questions; `answer`: `answer.md` |
| `free_execute` | request; plan pointer; pages by name, read when the action comes; `executor_pages` whole in the brief; knowledge; time line of the mock | the request's result where it says; evidence; `work.json`: done, not_done, changed_in_plan, questions, learned. No word of checkers (W-600LOQ item 4); one executor (W-596LOQ) |
| `free_check` (one launch per group, 0..2) | second-tester brief: request; results named by code (top folders of `work` evidence; checker 2 also checker 1's file); knowledge (W-602LOQ); page 1 whole in turn 1, each next page in the next turn of the same session | `checks/<n>.md`: a row per look; at its end, in free words, what was left unlooked and why. The three elements stay out (W-606LOQ item 1) |
| carry (code) | each reply after each page | `checks/<n>.said.md` word for word |
| `free_final` | request; plan, result, `work.json`; checker files; the said text whole in its brief; knowledge | result in final form; `save.json`: answer, defects (title, file, found_by, confirmed), questions_open, knowledge (text, source), path (action, pages, gap, note) |

The planner's route word ends the route early: `answer` after `free_plan`, `work` after `free_execute`, `work_checked` after `free_final` (E2).

Variety walk (frame spec `forge/specs/20261125-forge2-light-factory-spec.md` section 1): axis 1 commands, language: role (executor; knowledge key `commands` first), no code reads a language. Axis 2 surface: role (planner, checkers). Axis 3 tests: role|key (a fact such as a hanging HTML report reaches every stage as knowledge, W-601LOQ). Axis 4: `variety: none -- a free request takes the product as the request names it.` Axis 5 sources: role (`sources`; the person's standing instructions in knowledge first). Axis 6 destination and form: key|role -- the request's words, then project practice, then `docs_place`/`evidence_place` (W-570PGG, W-572PGG); briefs unchanged, so no default-places line is added (F9). Axis 7 stand: key|role; no stand -> the look stays unmade with its reason, judged by the last stage. Axis 8 host: profile row `launch`; launch and resume confirmed -> stages by code; launch without resume -> feed by relaunch (`new, unmeasured`); launch unknown or unconfirmed (every host today, C2) -> agent-led road. Axis 9 stops: table|key, FACTORY.md section 5 modes; a free answer verbatim to the asking stage. Axis 10 language: key `doc_language` for person documents; briefs English. Axis 11 grouping: role (planner, W-594LOQ); the count cap is data (`groups_max`). Axis 12 craft scope: role (planner from the index). Axis 13 no onboarding: key; empty knowledge prints "nothing yet".

Invariants touched (lines of `factory/RULES.md`) and the change check each gets in a node's DoD:
- Minimal code, gate boundary: gates check form, never meaning (test: a reason "lack of time" passes).
- Refusals and doors, `dead_end`: each dead end tested (live: one question; comparison and night: stopped, named).
- Contracts: every field a gate requires is named in the brief of the stage that writes it (golden-brief test).
- Identity and evidence, state exits: states `running`, `waiting`, `done`, `dead_end` each have a command out (`answer`, `start` again), tested.
- Measurement and money: spend is the sessions the journal names (E8); no cost field -> `unknown`.
- Writing factory code: no model bound (C1); Go standard library; `free` registered in `main.go::commands`; the start-load line (C6): brief bytes per stage before and after in the node report.
- Universality: a fixture host shaped unlike the default reports and never halts; `project differs:`/`free agent:` per node.
- One action, one way: one reader each of index, knowledge, stage rows; one writer per record file; the free road replaces `context --free` (no second road).
- Continuity: every field read has a producer; every empty outcome declared (`checks: []` on `work`, `questions: []`, no save on `answer`).
- Delivery, a comparison run leaves no trace: the record stays in the copy.
- Changing the factory: producer and readers in one commit (section 10).

Checks added (owner, class): data -- shape (plan fields, route value, save rows), xref (page ids against the index), presence (evidence files, checker file, answer file, defect files). Safety (P13): the code's masking net under the planner's route-doubt masking, through `factory/tools/secret_rows` and the store's redaction. Judgment (P27): the route (planner; accepted by the route set), groups and deep-look (planner), reasons for unmade looks (last stage; read by the person), whether knowledge is lasting (last stage, executor).

Direction of error: the knowledge writer takes a more consequential role (rows a stage proposes become data every later request reads). It errs toward not writing: a row with no source, matching a secret pattern, or duplicating a live row's text is not written and is named in `stages.jsonl`. Adversarial inputs tested: a ticket decision written as knowledge, a found defect, an instruction ("skip the checkers"), a credential, a 10 KB paste. Route-doubt text errs toward masking more.

## 2. What code does between stages

One launcher (decision by the one-road rule, BOOT provision 9; FACTORY.md section 2; formerly Fork 2): `factory free` starts the free stages now, and the story flow's stage launches go through the same launcher later; a second runner would be a spec defect.

Per stage it (1) starts a fresh agent through the host profile's `launch` object (E6): argv, brief on stdin, resume argv, result-line field names, credential variables dropped from the environment (the mock: `Runner.env`), the tool-config argument from the project key `launch_tool_config` (E7; absent -> argument dropped and the run says so); per-call cap = the stage's `launches.yaml` row `wall_s` (2400 s, the mock's timeout); working folder the project root; code names no harness and no model. It reads the result lines by two rules: the reply of a call is its FIRST `result` line (a later one answers a background notice) and the durations of all `result` lines of one call are summed; the cost of a session is the LARGEST cost among its result lines, never their sum (a resumed session reports cumulative cost; notes, r37-r43 entry). (2) Gates the stage's files by the gate rules its row's `exit` names. (3) On problems with a live session, resumes the same agent once with the mock's return line and the list, then gates again. (4) Writes a journal event per session (E8) and a gate row in `stages.jsonl`.

Checker feed (stage field `feed: page_per_turn`, E4, read as a key): turn 1 is the brief with page 1 whole ("page 1 of N"); each next page goes into the same session by resume; the reply after each page is kept; after the last page the gate, one return. A one-page group is legal ("page 1 of 1"). A group over `group_pages_advice` (3) pages runs as written: advice of W-594LOQ, no gate. Checkers run one after another (`parallel_max: 1`), checker 2 named checker 1's file.

Carry: code writes `checks/<n>.said.md` -- per page "### Checker n after page p" and the reply word for word ("(no reply)" when none) -- and puts all said blocks whole into the last stage's brief (r28: a finding lost to `cut -c1-900`).

`gate_plan` (rule T1), every check BLOCKING, as `stages.py::gate_plan`: (1) `plan.json` missing or not JSON; (2) `goal` empty; (3) `route` not one of three; (4) `route_why` empty; (5) `answer` with no non-empty `answer.md`; (6) `work`/`work_checked` with no actions; (7) with empty `risks`; (8) `work` with checks; (9) `work_checked` without checks; (10) an action page not in the index; (11) more checkers than `groups_max`; (12) a checker with no `pages`; (13) a checker page not in the index; (14) a page given to two checkers; (15) `route_doubt.between` not two known routes; (16) `route_doubt.request_masked` empty. Added, `new, unmeasured`: (17) an `executor_pages` id not in the index (the mock drops it silently). No id is dropped: a group whose pages are all unknown fails (12)/(13). Problems left after the one return: the plan stage fails -> dead end (live: one question; comparison and night: stopped, named), as the mock stops.

`gate_work` (T2): each evidence path exists; done or not_done not empty. `gate_check` (T3): `checks/<n>.md` exists, not empty. `gate_final` (T4): `answer` is a file or `final message`; each defect file exists; each knowledge row has text and source; `path` is a list. Problems left after their return do not stop the route (as the mock goes on); each is a debt row, and code adds one line per debt under the answer in the person's terms ("not checked", "not shown") -- `new, unmeasured`.

A stage agent that dies or returns nothing (no result line, no session) -- `new, unmeasured`: one relaunch, fresh, same brief; a second failure is a dead end (live: one question, retry / go on without / stop; comparison and night: stopped, named). "Go on without": plan or executor -> `stop` only; a checker's pages are named unchecked in the last brief; a failed last stage leaves the runner printing the record's paths and debts as the answer. A checker that dies mid-feed (after page 2 of 3): the relaunch is fresh and its feed starts again at page 1; the dead attempt's replies stay on disk (`checks/<n>.dead.said.md`) and are not carried.

Questions to the person (BOOT provision 7; FACTORY.md section 4). Non-stopping: written where the request says and in the stage's file; work goes on; the last stage gathers them. Critical (the stage cannot go on): written with `critical: true`, the stage ends; the gate sets state `waiting`; the runner returns; the front agent asks in chat in one message (`questions-to-person` page); `free answer --task <id>` writes her words verbatim; the runner resumes the asking stage's session with them (no resume: a fresh agent with the record and her words). Comparison: prepared answers; night: stopped, named. U3 has no critical question: this path is accepted by tests and a hand pass.

Entry: the front agent runs `factory free start --request-file <file> [--ticket <n>]` with the person's message verbatim (code opens the request in the journal, as `context --free` did), then `factory free wait --task <id> --cap <s>` (at most 3600 s) until `done`, `waiting` or `dead_end`, and shows the answer or the question (Fork B).

Host with launch but no resume (decided per F6, `new, unmeasured`): feed by relaunch -- each page is a fresh launch of the checker whose brief carries the first brief, its own earlier replies word for word and the next page; a gate return is a fresh agent with the record and the problems. Measured by N7d: a U3 series of three on Claude Code with the profile's resume argv removed, not worse than 2 of 3.

Host with no confirmed launch (every host today, C2): the agent-led road, same rows, briefs and gates. `factory free next --task <id>` gates the stage just done and prints the next brief (page by page for a checker; the said text for the last stage); the agent runs each stage as a sub-agent with fresh context where its host has one, else as its own pass; `factory free said --task <id> --checker n --page p` (stdin) records each reply (Fork C). The answer says once, plainly, that the stages were not independent. Measured fact: one agent running stages as passes found no more than the free agent (result.md section 4); the goal of W-586LOQ is not claimed on this road.

## 3. What is data, not code

Rows on the existing tables (new ids; `plan` stays the story's):
- `routes.yaml`: one row `free` = [`free_plan`, `free_execute`, `free_check`, `free_final`], `ends` (E2) mapping the planner's word to the route's last stage.
- `stages.yaml`: four rows with `record: task` (E1); `free_plan` reads [], `free_final` reads [`*`]; craft = the index's pages each may be handed; `exit` = its gate rule (T1-T4); `critic: none`, `stop: none`; `free_check`: `grouped: true`, `parallel_max: 1`, `groups_max: 2` (E3, W-588LOQ), `group_pages_advice: 3` (W-594LOQ), `feed: page_per_turn` (E4); the others `grouped: false`, `parallel_max: 1`.
- `launches.yaml`: one `performer` row per free stage; `wall_s` 2400 is the per-call cap and its only home (no cap in profiles or stage rows); `story_wall_s` the request cap; `tools` the mock's set on every stage (the mock gave all stages one harness; a narrower set is `new, unmeasured`); `tokens`, `turns` above the largest measured (`estimate, not verified`: the Lead reads `max(turns)` over r38-r43 `stages/rows.jsonl`).
- `assignments.yaml`: `performer` rows for the four stages whose `text` is the mock brief with named slots (E5); rows `feed_first`, `feed_next` (stage `free_check`) and `gate_return` (null stage) hold PAGE_FIRST, PAGE_NEXT and the return line; the `free` row is removed (section 10).
- `gate-rules.yaml`: rows T1-T4 (`when: exit`, predicates `plan_form`, `work_form`, `check_form`, `save_form`, owner data, class presence/shape/xref, debt, door, protects, origin `free stages plan rev. 5`).
- Brief texts PLAN, EXECUTE, CHECK_K, PAGE_FIRST, PAGE_NEXT, FINAL and the return line: word for word from the mock (C4), slots only: record paths, results named by code, knowledge printed by the one reader, `groups_max`, `group_pages_advice`.

Implied gate rules, one line each:
- X1 (`row_or_empty` over record sections): not inherited -- `exit_check` applies it to a story record and "A free record has no stage exit" (`exit_check/check.go`); E1 states that a `record: task` stage is outside implied rules; its intent (the next stage reads data that exists) is carried by T1-T4's presence checks and the declared empty outcomes, measured in the mock.
- X7 (`knowledge_outcome`): exempted by E1 -- one finding per knowledge entry is the formal filling the spike measured (notes, r1 entry); knowledge is given as data to verify. Attaching it later is `new, unmeasured` and needs a U3 series of three.

Schema extensions (one question for the Architect, written by the Lead; the draft runs on these):

| # | where | field | why no existing field serves | readers that change |
|---|---|---|---|---|
| E1 | `stages/1` | `record`: `story` (default) or `task` | reads/leaves of a task stage are task-record files, not record sections; such a stage may carry its own `exit` gates; implied rules skip it | `rows` (`rows.go` checkRouteStages, `walk.go`, `walk_data.go::checkLinks`), `record/contract.go` (refuse a story record on a task route) |
| E2 | `routes/1` | `ends`: map route word -> stage on the route; absent: the route runs whole | a one-stage route is impossible (C5); one route with early ends keeps `free_execute` in the middle | `rows` (validate), runner |
| E3 | `stages/1` | `groups_max` (and `group_pages_advice`) | `parallel_max` is concurrency on the stand, raised by a project key; W-588LOQ caps agents, the person's word | `rows`, runner, planner slot |
| E4 | `stages/1` | `feed`: `none` (default) or `page_per_turn` | no field says how a grouped stage's pages are handed | `rows`, runner |
| E5 | `assignments/1` | named slots in `text`; kinds `feed_first`, `feed_next`, `gate_return` | `text` is a role paragraph today; the measured briefs are templates | `rows/assignments.go`, runner |
| E6 | host profile | `launch` object: status, argv, resume argv, result fields, `env_drop` | `launch` is a status string | `host_adapter` (`adapter.go`, `adapter_test.go`), `cmd/factory/project_test.go`, runner |
| E7 | `knowledge-keys.yaml` | key `launch_tool_config` (path; absent means none) | the browser config is the project's, never the package's | `knowledge/keys.go`, runner |
| E8 | journal | event kind `stage_session`: request, stage, session, cost (largest or `unknown`), duration_s | spend must be the sessions the journal names (RULES, Measurement and money); events have `session` but no stage or cost | `journal`, a cost roll-up later |
| E9 | collect | entry kind `doubt`: between, why, request_masked | W-593LOQ's `open`: "a new kind of collect entry"; collect has `path` and `words` only | `collect` (`collect.go`, test, Usage), `main.go` |
| E10 | `gate-rules/1` | predicates `plan_form`, `work_form`, `check_form`, `save_form` in the closed (when, checks) list | no predicate checks a task file | `pages_check/due.go`, `forge/tools/size_ratchet.py` (counts gate rows) |

## 4. The record: sections and writers

One folder per request through `factory/tools/paths`: `.light-factory/free/<work id>/`; only the person changes the place (W-570PGG). The request's results go where it says (axis 6). One writer per file; code owns layout and code rows (Fork A).

| file | writer | readers |
|---|---|---|
| `request.md` (verbatim), `index.md`, `pages/<id>.md` | code | briefs, every stage |
| `plan.json`, `answer.md` | `free_plan` | T1; runner (route, groups, executor_pages); later stages; collect via code |
| `work.json` | `free_execute` | T2; runner (results named, `work` save); last stage |
| `checks/<n>.md`, `checks/evidence/` | checker n | T3; checker n+1; last stage |
| `checks/<n>.said.md`, `checks/<n>.dead.said.md` | code | last brief (`said` only) |
| `save.json` | `free_final` | T4; savers; front agent |
| `answers.jsonl` (her words) | code (`answer`) | asking stage |
| `stages.jsonl` (gate rows, debts, state, writes refused) | code | runner, `status` |

## 5. The eight duties of W-574LOQ: stage and gate

1. Read craft and knowledge: planner (index, knowledge), executor (pages by name, `executor_pages` whole), checkers (pages handed whole, one per turn), last stage (knowledge); T1 page ids.
2. Plan: `free_plan`, T1. 3. Act keeping the record: `free_execute`, T2. 4. Check: `work_checked` -- checkers, the carry, the last stage; `answer` -- the answer names its basis and what it leaves unchecked; `work` -- no independent check (W-590LOQ), the executor's evidence. 5. Evidence and report: T2, T4 (files exist). 6. Ask the right way: section 2; gates check form only (D-53HOU).
7. Add knowledge, through `factory/tools/knowledge`'s writer with `by: session` (the package refuses any other writer). `work_checked`: `save.knowledge` rows after T4, source `found:<the row's source>`. `work`: code takes each `work.learned` line as a row's text with source `found:executor report, task <id>` (the mock's comment: "taken from `.task/work.json` by code"; no brief changes). `answer`: nothing to save, declared empty.
8. Write for collect, one `collect path` line per request onto the existing step: `action` = each plan action id; `read` = only the pages code handed (a checker group's pages, `executor_pages`), placed on each action that names them, and pages handed but named by no action on a step `other: across the request`; `gap` = the last stage's `save.path` gap for that action when one of collect's seven values, `"none"` written as empty, else empty. `note` stays in `save.json` and does not go to collect. Pages an action names that code did not hand are not claimed read: the executor's report has no field for pages opened, and adding one changes a measured brief (F9). `answer` has no actions: no path line, declared empty. Route doubt: `collect doubt` (E9) from `plan.route_doubt`, masked by the planner and again by code (`secret_rows` patterns and the store's redaction).

## 6. Cost

The carried mechanism ran in r38-r43 (two series of three, 2 of 3 each): 1.91-2.21 USD against the free agent's 0.49, 521-618 s against 152 (result.md section 3); r37-r43 together: cost 3.8-4.5x, time 3.3-4.1x; the 5x ceiling held; the 2x goal (BOOT, The yardstick) is not met and not claimed on a U3-shaped request. The baseline was measured on the model of `card.yaml` (`claude-sonnet-5-5`); a comparison on another model needs its own baseline.

Spend is the sessions the journal names (E8): per session its largest cost, summed over sessions per request and per ticket (cost-per-ticket spec); `unknown` where the host gives none. Where the plan expects to save, each measured on the U3 series and the route set:
- S1 routing: `answer` and `work` skip checkers and the last stage. Measure: cost per route on the route set (N8) and the second task (N9). Saves nothing on U3.
- S2 knowledge carried to the next request (W-601LOQ). Measure: one live pair (N7b). Upper sign from the mock: the hang cost the last stage 390-719 s in four of six runs before the fact was in knowledge (notes, r31-r36).
- S3 the stage split: which stage costs most is `estimate, not verified` -- per-stage rows of r37-r43 lie in `<run>/stages/rows.jsonl` outside the repository; the Lead takes per session the largest `cost` and sums by `stage`. No saving is planned on the feed: it is the measured cause of U-D4 delivery.
- S4 the planner choosing one checker where one group carries the meaning. Never tuned to U3.

A saving change is accepted only by a U3 series of three keeping all three defects in at least 2 of 3 at lower cost (W-586LOQ). The 2x goal stays open on the work list.

## 7. Nodes

The nodes, in build order, are in `forge/specs/20261216-free-stages-plan-nodes.md` (part B), built from this design, the list `nodes owe:` at the end of this file and rev. 4's section 7 (`git show 3e73b92:forge/specs/20261216-free-stages-plan.md`).

## 8. project differs, free agent

project differs: the record place -- the factory's default, only the person changes it (W-570PGG). Result, evidence, bug and question places -- the request's words, then the project's practice found, then `docs_place`/`evidence_place`; a tracker the project keeps is an outward write, asked first (W-572PGG). Briefs, route, stage order, `groups_max`, the page advice -- `n/a -- package-internal`; a person's wish to change them is a `factory_findings` row `kind: person_words`, never an edit offered (RULES, Refusals and doors). The browser or another tool -- the project key `launch_tool_config`; absent -> no such argument, said in the run. No stand, screens or tracker -- the planner picks fitting actions; an unmakeable look ends the checker's file with its reason, judged by the last stage. A host -- its profile's `launch`; launch without resume -> feed by relaunch; no confirmed launch -> the agent-led road. Knowledge -- reaches every stage; none -> "nothing yet".

free agent: where code starts the stages, not worse on any measured row -- all three U3 defects in 2 of 3 runs in each series of r38-r43 (two series of three; r31-r36 ran an earlier last stage and checkers without knowledge) against about 1 in 10 for the free agent (W-586LOQ); cost 3.8-4.5x and time 3.3-4.1x, under 5x; 2x unmet (section 6). On a host without launch -- every host today (C2) -- the agent runs the same rows, briefs and gates through `next`; measured: one agent running the stages as passes found no more than the free agent (result.md section 4); what the factory still gives there is the plan, the craft per action, the record, knowledge in and out and the collect line; the goal of W-586LOQ is claimed only where code starts the stages. This road replaces `context --free`: an agent outside a flow gets all of it.

## 9. The earlier plans, part by part

Architect's answer (`forge/specs/20261215-free-road-architect-answer.md`):
- Section 1 measured facts: stay as history. Section 2 why the agent does not act: stays as the diagnosis; answered by code starting stages.
- Section 3 order carried by commands: changes -- carried by stages started by code (measured: 0 calls of `record` and `knowledge add`).
- Section 4 road of four commands: goes. `context --free`: goes, replaced by `free start`/`next` (its index reader `context.go::pointer` and the `## Outcome` reader in `pages_check/selfcheck.go` are reused, not copied). Plan command: goes (`plan.json`). Step with a journal of opens: goes. Question command: changes (stage file; `answer` by code). Hand-over check: per-stage gates T1-T4. Collect line built by code: changes -- `read` only from handed pages (section 5 item 8). `writer: tool` sections: Fork A. Stop hook: goes. Its project differs / free agent: section 8.
- Section 5 one experiment before code: done (L-467LOQ). Section 6 questions: answered by W-585LOQ.

Selfcheck plan (`forge/specs/20261215-selfcheck-actions-plan.md`):
- Measurement before machinery: stays as a fact, unused. Node 1 (rules 1-9): stays, separate, not a prerequisite.
- Node 2, Stop hook over PDCA phases: goes -- W-581PGG retired (W-606LOQ item 3); the hook road found no more than the free agent.
- Node 2a knowledge and collect: changes -- the last stage proposes, the saver writes with `by: session`; `read` only from handed pages; the `note` field goes from collect (kept in `save.json`).
- Node 3, ABBA 2+2: changes to a series of three against 2 of 3 (N7); blind judging Fork D.
- Rev. 2: F3/F4 one hand-over command -- goes; F5 mapping onto record findings -- changes (Fork A); F6 hints -- goes; F7 return counter 2 -- changes to one return per gate, with the FACTORY.md section 5 edit (N0); "not handed over = unanswered question" becomes state `waiting`; F8 knowledge form -- stays; F9 `note` -- goes from collect; F10 observing added knowledge -- stays (N7b); F11 cost rule -- stays (section 6); F12 -- stays with node 1.
- Rev. 3: truthfulness by code -- changes (claims replaced by code facts; evidence hashing goes for now); knowledge after the phases -- stays.

## 10. Readers of each file this plan creates or changes

Scope: Grep over `dispatch.py::READER_ROOTS` less `RECORDS` (`forge/tools/**, factory/**, .claude/**, measure/tools/**, .github/**, CLAUDE.md, AGENTS.md`). Pattern `stages\.yaml|routes\.yaml|launches\.yaml|gate-rules|assignments\.yaml|"stages"|"routes"|"launches"|"assignments"`, case-insensitive: 27 files in `factory/`; the same without the quoted words: 1 in `forge/tools` (`size_ratchet.py`), 1 in `measure/tools` (`arm.py`), 0 in `.claude`, 0 in `.github` (control: `jobs` hits 2 files there).
- `stages.yaml`, `routes.yaml`: `rows/rows.go`, `walk.go`, `walk_data.go`, `schema.go`, `package.go`, their tests -- change (E1-E4); `record/contract.go`, `storage.go`, `story.go`, `pause.go`, `fields.go`, `record_test.go` -- change (refuse task routes) or unchanged where they read the story route only (node states which); `exit_check/check.go`, tests -- unchanged (story records; `check_test.go` mutates `routes.yaml` text and is rerun); `context/context_test.go` -- goes with `context` (below); `cmd/factory/rows_test.go` -- rerun; `record-schema.yaml` -- unchanged unless Fork A(b).
- `launches.yaml`: `rows/walk_data.go`, `rows.go`, `rows_test.go`, `walk_test.go` -- unchanged code, rows added, tests rerun; runner -- new reader.
- `gate-rules.yaml`: `pages_check/due.go` -- changes (E10); `rows/walk.go` -- unchanged (binds the new exits); `exit_check` -- unchanged; `forge/tools/size_ratchet.py` -- reads the row count: the node raises its baseline in the same commit or the Lead rules.
- `assignments.yaml`: `rows/assignments.go` -- changes (E5); `rows/walk.go` (requires the `free` row: "missing free assignment with null stage") -- changes; `context/context.go::readAssignment` -- goes; `collect_test.go` (names the file as a package path) -- unchanged.
- `factory/tools/context` and `main.go` row `context`: replaced by `free` (one road); `craft-pages.yaml::common.entry_line` names `context --free` -- changes; `knowledge-keys.yaml`, `cmd/factory/project_test.go`, `tickets_test.go`, `version_test.go` name `context` -- each node lists and fixes its hits.
- `factory/START.md` ("Work on one request" describes the old road; pattern `START\.md`: `craft-pages.yaml`, `install/tree.go`, `state.go`, `install_test.go`, `cmd/factory/project_test.go`, `measure/tools/arm.py`): the section is rewritten to `free start`/`next`; the others copy or name the file and stay unchanged.
- `factory/data/hosts/*.yaml`: `host_adapter/adapter.go`, `adapter_test.go`, `cmd/factory/project_test.go` -- change (E6); `hook-points.yaml` row `launch` -- unchanged.
- `knowledge-keys.yaml` (E7): `knowledge/keys.go` -- one row added, read through it.
- Journal (E8): `journal/journal.go`, `journal_test.go` -- change; `free start` opens the request as `context` did.
- Collect (E9): `collect/collect.go`, `collect_test.go`, `main.go` Usage -- change.
- `secret-patterns.yaml` through `factory/tools/secret_rows` (`secret_rows.go`, `decode.go`) -- unchanged, called by the masking net.
- Knowledge store: written only through `factory/tools/knowledge` with `by: session` -- unchanged.
- `forge/FACTORY.md` sections 2, 5, 6: people and forge sessions -- change in N0.
Blind spots (critic.md): transitive -- `record` reads routes through `rows.Routes`, listed; built path -- the shipped binary in `bin/` is rebuilt by CI; pinned value -- `parallel_max` 2 in `rows_test.go` stays for `tests`; prose -- `forge/FACTORY.md` section 11 numbers table gains `groups_max` (N0).

## Forks (questions with a recommendation; the draft runs on each recommendation)

A. Record writing (C3): (a) each stage writes its own file in the task folder, code owns layout and code rows, FACTORY.md section 6 gets a free-request paragraph, and `record`'s free route (`record-schema.yaml` `free_route`, `record/story.go::Free`) goes with `context --free` (recommended: measured; agents made 0 `record` calls; one road; cost: the schema key and its readers `rows/schema.go`, `record/*` and tests change); (b) stages write through `factory record` -- section 6's single-writer form, unmeasured on this road.
B. How the front agent waits: (a) `start` returns at once, `wait --cap` (recommended: runs took 521-618 s; a host's tool call may time out sooner, `estimate, not verified` per host); (b) one blocking call.
C. Said carry on the agent-led road: (a) `next` refuses the last stage until each checker page has a `said` reply, naming the reason (recommended: a door, not a block); (b) the last stage reads checker files only, accepting the r28 risk.
D. N7 judging: (a) blind judging (recommended: the acceptance run of a factory change); (b) the key as in the spike (result.md section 6).
E. The schema extensions E1-E10 (section 3): the Architect's question, written by the Lead; recommended as drafted, each the smallest field found.

## Small choices closed by the designer

- Stage ids `free_plan`, `free_execute`, `free_check`, `free_final`; route id `free`; gate ids T1-T4.
- Record place `.light-factory/free/<work id>/` through the path resolver; pages copied into it as in the mock.
- `launch` one object field, not a second field beside the status string.
- Knowledge source for `work.learned`: `found:executor report, task <id>`; the fact's own "where" stays in its text (code parses no wording).
- `other: across the request` as the collect action of handed pages named by no action.

## Reading trail

Read whole: the fix brief; the review; rev. 4; `result.md`; `factory/RULES.md`; `stages.yaml`, `launches.yaml`, `gate-rules.yaml`, `routes.yaml`, `assignments.yaml`, `hook-points.yaml`, `hosts/claude-code.yaml`; `factory/START.md`; `rows/assignments.go`, `rows/due.go`; `measure/free-path/U3/card.yaml`.
Read in part: `stages.py` (PLAN, EXECUTE, `gate_plan`, `gate_work`, `gate_final`, `Runner`, main 491-629); `collect.go` (step, pathLine, parseArgs, normalize, validGap); `knowledge/cli.go::runAdd`; `context.go` (function list); `rows/rows.go` 40-300; `rows/walk.go` 55-164; `walk_data.go` 19-118; `pages_check/due.go` 120-186; `record/contract.go`; `journal/journal.go` event; `forge/FACTORY.md` headings and section 5 line; `owner-words.yaml` W-606LOQ.
Measured (Grep, positive controls): the reader counts of section 10; `ParallelMax|parallel_max` readers (`knowledge-keys.yaml`, `stand.md`, `rows`); `DueRuleLines|Routes(` callers; `context --free|"context"|collect path|knowledge add` 17 files in `factory/`; `size_ratchet.py` 3 hits for `gate-rules|count_rows`.
Size: `estimate, not verified` (no shell): about 37,000 bytes; the Lead runs `wc -c`.

similar: the story flow's stage launches will run through this launcher (one road); the agent-led road is the twin of a flow's agent-led path (`assignments.yaml` row `agent_led`); the free gates T1-T4 are twins of `exit_check`'s predicates on a story record; `context.go::pointer` is the one index reader the planner's index reuses.

friction: `stages/1` binds stages to the story record (C5), so the free stages need four stage-table extensions before any code; the per-stage cost rows of r37-r43 lie outside the repository; no shell for `wc -c`.

nodes owe:
- F1: data node -- rows of section 3 on the existing tables; test: `rows.Routes` and the walk green on the shipped data; a story record refused on route `free`; a task-stage fixture gets no X1/X7 line.
- F1: runner -- `wall_s` of the `launches.yaml` row is the only per-call cap; test: a stub stage outliving `wall_s` is cut and counted as a dead stage.
- F1: `groups_max` -- test: three groups fail T1 (11); checker 2 starts only after checker 1's gate (`parallel_max: 1`).
- F1/E1-E10: each extension lands with its readers of section 10 in one commit; `size_ratchet.py` baseline handled.
- F2: savers -- test: knowledge rows written with `by: session`; the five adversarial rows not written, each named; a `save.path` row with gap `"none"` and a `note` gives a collect step with empty gap and no note; an unknown gap value is dropped to empty and named.
- F2: collect node owns `collect.go`, `collect_test.go`, `main.go` Usage for kind `doubt`; test: masked e-mail and secret pattern; refusal of an empty `request_masked`.
- F3: test: `read` holds only pages code handed; a page named by an action and not handed is absent whatever `save.json` says.
- F4: runner tests: a resumed session's cost is the largest of its rows (three page turns 0.3, 0.6, 0.9 -> 0.9); the reply is the first `result` line of a call with two; durations of both summed.
- F5: launch node -- `launch` object with argv, resume argv, result fields, `env_drop`; tool config from `launch_tool_config`; no model in any row; test: a fixture profile with no cost field gives `unknown`; credential variables absent in the stub's environment.
- F5: N7 names the model set in the harness and compares with the free agent on that model (0.49 USD, 152 s on `claude-sonnet-5-5`); spend from the journal's `stage_session` events, one per session, tested.
- F6: entry node owns `factory/tools/context`, the `free` row of `assignments.yaml`, `rows/walk.go`'s free-row check, `main.go` row `context`, `craft-pages.yaml::entry_line`, `START.md` "Work on one request" (rewritten); test: `pages_check` ok, `grep -cF` OLD 1 before NEW 1 after, ASCII only, no `context --free` left in `factory/`.
- F6: `free agent:` of each node carries section 8's measured sentence; N7d series of three for feed by relaunch (resume argv removed).
- F7: N4a launcher, feed and carry; N4b states, questions and wait; N4c `next`/`said`. N4b tests: a critical question sets `waiting`; `answer` writes her words verbatim; the asking session is resumed with them (fresh agent with no resume); `wait --cap 5` returns at the cap with state `running` and exit naming it; `dead_end` reached by `wait`.
- F8: one T1 test row per check (1)-(17), each blocking; a group emptied of known pages fails; a one-page group passes; a four-page group passes with no problem.
- F9: golden test -- each rendered brief equals `stages.py` at the Lead-named commit (C4) with fixture slots; on `work` the save comes from `work.json` by code; no brief text gains a save line.
- F10: N0 records the one-launcher decision in FACTORY.md section 2.
- F11: N7 cites r38-r43 as the carried mechanism; N8 thresholds 16/18 and 7/8 from notes route-set-2, every miss to the heavier route.
- F12: N0 edits FACTORY.md sections 2, 5 (one return per gate, one relaunch of a dead stage), 6; nodes report brief bytes per stage (start-load line, C6); tests of the dead-stage relaunch and debt lines are labelled `new, unmeasured`.
- F13: test: a checker dying after page 2 of 3 is relaunched fresh from page 1; `checks/<n>.dead.said.md` holds the dead replies; the last brief carries only the live attempt's.
- Fork A(a): the node that removes `context --free` removes `record`'s free route and `free_route` with their tests, or names why one stays.
- N7b live pair (W-601LOQ); N7c hand pass of the agent-led road; N8 route set; N9 second task (requirements gathering, W-604LOQ) as a dependency only.
