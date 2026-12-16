# Plan, revision 6: a free request as stages started by code (W-604LOQ, W-608LOQ)

Designer t-10369LOQ, 16.12.2026. Briefs: `forge/specs/20261216-free-stages-brief.md`; `forge/specs/20261216-free-stages-fix-brief.md` (in force except its F1 ruling); `forge/specs/20261216-free-stages-fix-brief-3.md` (rulings 1-8 decide). Reviews: `forge/specs/reviews/20261216-t-10367LOQ-free-stages-plan-review.md` (F1-F13), `forge/specs/reviews/20261216-t-10367LOQ-free-stages-plan-rereview.md` (findings 1-8). Reference: `measure/free-path/road/stages.py` defaults (`--checker second-led`, `--executor free`); notebook `measure/runs/phase4/free-path/road/notes.md`; `result.md` sections 2-4. Base: `factory/` as it stands. No code; part A (nodes: part B).

## Revision 6

- 1 (home of the stages) -> W-608LOQ: one table `free-stages/1` of the free request's own; E1-E4 dropped; no field on `stages/1`; `free` off `routes.yaml`; readers from own searches -> sections 0 (C5), 3, 3a, 10.
- 2 (`craft` on a free stage) -> falls with the story tables; no `craft` column: T1 checks plan pages against the index -> section 3a.
- 3 (feed carried twice) -> one carrier, the `feed_first`/`feed_next` rows; `feed` field gone; absence stated -> sections 2, 3a.
- 4 (checker order in `parallel_max`) -> the order lives in the runner's group loop (code), no column, no key; test with `parallel_max: 2` -> section 2, nodes owe.
- 5 (collect line) -> `other` -> `other: <what>`; an id not in the index mapped the same way, not a T1 check -> section 5 item 8, nodes owe.
- 6 (`launch_tool_config`) -> `source_must_be: person`; test that a `found:` row is not used -> section 3, nodes owe.
- 7 (section 10) -> redone from fresh searches with command and count; `arm.py` hit withdrawn; `project.go`, `journal.go` door, `adapter_test.go`, 12 `knowledge-keys.yaml` rows added; new readers found -> section 10.
- 8 (RULES) -> two Universality phrases named with an edit proposal for the owner, node NR -> C7, nodes owe.
- F1-F13: fixed in rev. 5; witness: the re-review's "The first review, F1-F13", re-pointed here to the new table.
- Facts since rev. 5: the r44-r47 series closed (C4); R1/R2 chain costs (section 6).

## 0. Contradictions (measured; trail at the end)

- C1. Fix brief F5: "The launch data carries the model". `factory/RULES.md` (Writing factory code): "The factory binds no model: its roles run on the model the project's harness gives, and the yardstick is the free agent on that same model". The draft follows RULES: no model in any factory row; the acceptance run sets the model in the harness outside the package and names it.
- C2. Both host profiles say `"launch": "unknown: safe isolated launch not configured"`; `factory/data/hook-points.yaml` row `launch` has `"floor":"agent_path"`. No host starts an agent from code today: the agent-led road is the default everywhere until a profile's launch is confirmed.
- C3. `forge/FACTORY.md` section 2: a free request has "списка стадий нет" and the agent leads; W-587LOQ and W-604LOQ rule the other way; section 5 counts a second relaunch and two fix rounds against this plan's one return per gate; section 6 has one record writer tool. N0 edits sections 2, 5, 6.
- C4. The measured briefs: W-606LOQ item 2 changed the planner and executor briefs (`executor_pages`, deep-look in two places). The notebook (entries "серия r44-r46" and r47) closes the series: r44, r46, r47 (r45 void), all three defects in 3 of 3, 1.73-2.04 USD, 449-507 s; in every plan `executor_pages` = [`deep-look`] and no checker group holds `deep-look`: "Замерен вариант «`deep-look` только у исполнителя»", and the rule's checker half is "либо проверка плана кодом, либо оно снимается (решение владелицы)". The briefs are carried word for word from `stages.py` at the r44-r47 commit the Lead names; the checker half is question F.
- C5. Not by `stages/1` (W-608LOQ: "Описать этапы свободного запроса в отдельной таблице"). Measured why: a route's first stage reads nothing and its last reads `*` (`rows.go::checkHandoff`); reads are `record-schema.yaml` sections (`walk_data.go::checkLinks`); stage `exit` lists are refused outside preview (`rows.go::checkRouteStages`, "expected no stage-specific gates"); implied X1/X7 attach to every route stage (`walk.go::walkStages`, `pages_check/due.go::DueRuleLines`). The free stages live in `free-stages/1` (section 3a); `stages/1`, `routes/1` and every story check stay byte-identical.
- C6. `factory/RULES.md` (Writing factory code): "factory text added to a role's start load removes at least as much". The stage briefs (planner about 6 KB) add more than the `free` row and `START.md` text they replace; W-604LOQ ("весь сработавший механизм") rules the mechanism carried whole. The owner word wins; growth is measured per stage and named (N0 report); `stage_start_load` is still unset.
- C7. `factory/RULES.md` defines the free request as stageless (finding 8). Universality: "what the node gives an agent outside a flow (a free request, no stages)" and "a shared safety mechanism is shown working on a path with no stages". Writing factory code: "a request in chat stays a free request unless its goal and scope match a whole flow" keeps its meaning (free stays off `routes.yaml`), unchanged. RULES is the owner's text: node NR carries a proposal, never an edit (nodes owe).

## 1. The stages, what each agent is given and writes

Four rows of `free-stages/1`, a fresh agent each, the task record between them; code starts each, gates its files, returns the agent once. Brief texts are the mock's, carried into `assignments.yaml` (section 3); no brief names a product, feature or defect (W-586LOQ).

| stage | given (by code) | writes |
|---|---|---|
| `free_plan` | request verbatim; knowledge (data to verify, never a right); craft index (actions with page ids; per page its title and the first paragraph of `## Outcome`); pages readable in the record folder | `plan.json`: goal, route (a word of the row's `runs_on`), route_why, sources, actions (id from the index or `other`, what, why, pages), `executor_pages` (C4), risks, checks (at most `groups_max` groups, about 3 pages each), route_doubt (masked), questions; `answer`: `answer.md` |
| `free_execute` | request; plan pointer; pages by name, read when the action comes; `executor_pages` whole in the brief; knowledge; time line of the mock | the request's result where it says; evidence; `work.json`: done, not_done, changed_in_plan, questions, learned. No word of checkers (W-600LOQ item 4); one executor (W-596LOQ) |
| `free_check` (one launch per group, 0..`groups_max`, in turn) | second-tester brief: request; results named by code (top folders of `work` evidence; checker n also checkers 1..n-1's files); knowledge (W-602LOQ); page 1 whole in turn 1, each next page in the next turn of the same session | `checks/<n>.md`: a row per look; at its end, in free words, what was left unlooked and why. The three elements stay out (W-606LOQ item 1) |
| carry (code) | each reply after each page | `checks/<n>.said.md` word for word |
| `free_final` | request; plan, result, `work.json`; checker files; the said text whole in its brief; knowledge | result in final form; `save.json`: answer, defects (title, file, found_by, confirmed), questions_open, knowledge (text, source), path (action, pages, gap, note) |

The route word picks the rows that run: a row runs when the plan's route is in its `runs_on` (`answer`: plan only; `work`: plan, execute; `work_checked`: all four).

Variety walk (frame spec `forge/specs/20261125-forge2-light-factory-spec.md` section 1): axis 1 commands, language: role (executor; key `commands` first); no code reads a language. Axis 2 surface: role (planner, checkers). Axis 3 tests: role|key (a fact such as a hanging HTML report reaches every stage as knowledge, W-601LOQ). Axis 4: `variety: none -- a free request takes the product as the request names it.` Axis 5 sources: role (`sources`; the person's standing instructions in knowledge first). Axis 6 destination and form: key|role -- the request's words, then project practice, then `docs_place`/`evidence_place` (W-570PGG, W-572PGG); briefs unchanged (F9). Axis 7 stand: key|role; no stand -> the look stays unmade with its reason, judged by the last stage. Axis 8 host: profile `launch`; launch and resume confirmed -> stages by code; launch without resume -> feed by relaunch (`new, unmeasured`); launch unconfirmed (every host today, C2) -> agent-led road. Axis 9 stops: table|key, FACTORY.md section 5 modes; a free answer verbatim to the asking stage. Axis 10 language: key `doc_language` for person documents; briefs English. Axis 11 grouping: role (planner, W-594LOQ); the cap is data (`groups_max`); the order is the mechanism's (section 2), never a project key. Axis 12 craft scope: role (planner from the index). Axis 13 no onboarding: key; empty knowledge prints "nothing yet".

Invariants touched (lines of `factory/RULES.md`), each with its check in a node's DoD: gate boundary -- form only (a reason "lack of time" passes); `dead_end` -- each dead end tested (live: one question; comparison, night: stopped, named); Contracts -- every gate-required field is named in its stage's brief (golden test); state exits -- `running`, `waiting`, `done`, `dead_end` each have a command out, tested; Measurement and money -- spend from the journal (E8), no cost field -> `unknown`; Writing factory code -- no model bound (C1), standard library only, `free` in `main.go::commands`, start-load line (C6: brief bytes per stage before and after), the free/flow line unchanged (C7); Universality -- a fixture host unlike the default reports, never halts; the two stageless phrases (C7, node NR); Closed variety in data -- route words, stage order, gates and the group cap come from `free-stages/1`, never a literal in code (AR-1); One action, one way -- one reader each of index, knowledge, stage rows, one writer per file, `context --free` replaced; Continuity -- every read has a producer, every empty outcome declared (`checks: []` on `work`, `questions: []`, no save on `answer`), each removed producer re-homes its readers (section 10); Delivery -- a comparison run leaves no trace; Changing the factory -- producer and readers in one commit.

Checks added (owner, class): data -- shape (plan fields, route value, save rows, the `free-stages/1` rows), xref (page ids against the index; free ids against `launches.yaml`, `assignments.yaml`, `gate-rules.yaml`; no free id equal to a `stages/1` id), presence (evidence files, checker file, answer file, defect files). Safety (P13): the code's masking net under the planner's route-doubt masking (`factory/tools/secret_rows`, the store's redaction); `launch_tool_config` read only from a person's row. Judgment (P27): the route (planner; accepted by the route set), groups and deep-look (planner), reasons for unmade looks (last stage; read by the person), whether knowledge is lasting (last stage, executor).

Direction of error: the knowledge writer takes a more consequential role (rows a stage proposes become data every later request reads). It errs toward not writing: a row with no source, matching a secret pattern, or duplicating a live row's text is not written and is named in `stages.jsonl`. Adversarial inputs tested: a ticket decision written as knowledge, a found defect, an instruction ("skip the checkers"), a credential, a 10 KB paste. Route-doubt text errs toward masking more. The launch tool config errs toward none: a row of that key not from a person is ignored and named.

## 2. What code does between stages

One launcher (one-road rule, BOOT provision 9; FACTORY.md section 2): `factory free` starts the free stages now; the story flow's stage launches go through the same launcher later; a second runner is a spec defect.

Per stage it (1) starts a fresh agent through the profile's `launch` object (E6): argv, brief on stdin, resume argv, result-line fields, credential variables dropped (the mock's `Runner.env`), the tool-config argument from key `launch_tool_config` (E7; absent -> dropped, said in the run); per-call cap = the stage's `launches.yaml` `wall_s` (2400 s, the mock's timeout), its only home; no harness or model named in code. Result-line rules: a call's reply is its FIRST `result` line (a later one answers a background notice), durations of all its `result` lines are summed; a session's cost is the LARGEST among its lines, never their sum (resumed sessions report cumulative cost; notes, r37-r43 entry). (2) Gates the files by its row's `exit` rule. (3) On problems with a live session, resumes the agent once with the mock's return line (`gate_return` row) and the list, gates again. (4) Writes a journal event per session (E8) and a gate row in `stages.jsonl`.

Checker order (ruling 4): the runner's group loop launches group n+1 only after group n's gate row is written, and names checkers 1..n's files in its brief, as the mock's `for` loop does. The order lives in that code: `free-stages/1` has no concurrency column, the runner reads neither a stage `parallel_max` nor the project key `parallel_max` (`knowledge-keys.yaml` reader `run_stage`), so no project key can override it.

Feed (ruling 3): a stage with both `feed_first` and `feed_next` rows in `assignments.yaml` is fed page per turn: turn 1 is the brief with page 1 whole ("page 1 of N"); each next page in the same session by resume; each reply kept; after the last page the gate, one return. A one-page group is legal. A group over 3 pages runs as written: advice (W-594LOQ), no gate. Carry: code writes `checks/<n>.said.md` (per page "### Checker n after page p" and the reply word for word, "(no reply)" when none) and puts all said blocks whole into the last brief (r28: a finding lost to `cut -c1-900`).

`gate_plan` (rule T1), every check BLOCKING, as `stages.py::gate_plan`; route words are read by their place in `free-stages/1`, never by name: (1) `plan.json` missing or not JSON; (2) `goal` empty; (3) `route` not in `free_plan`'s `runs_on`; (4) `route_why` empty; (5) a plan-only route (no later row runs on it) with no non-empty `answer.md`; (6) a route that runs a later row with no actions; (7) with empty `risks`; (8) checks on a route where no grouped row runs; (9) no checks on a route where a grouped row runs; (10) an action page not in the index; (11) more groups than `groups_max`; (12) a group with no `pages`; (13) a group page not in the index; (14) a page given to two groups; (15) `route_doubt.between` not two route words; (16) `route_doubt.request_masked` empty. Added, `new, unmeasured`: (17) an `executor_pages` id not in the index (the mock drops it silently). Action ids are not gated (ruling 5: section 5 item 8). No id is dropped: a group whose pages are all unknown fails (12)/(13). Problems left after the one return: dead end (live: one question; comparison and night: stopped, named), as the mock stops.

`gate_work` (T2): each evidence path exists; done or not_done not empty. `gate_check` (T3): `checks/<n>.md` exists, not empty. `gate_final` (T4): `answer` is a file or `final message`; each defect file exists; each knowledge row has text and source; `path` is a list. Problems left after their return do not stop the route (as the mock goes on); each is a debt row, and code adds one line per debt under the answer in the person's terms ("not checked", "not shown") -- `new, unmeasured`.

A stage agent that dies or returns nothing (no result line, no session) -- `new, unmeasured`: one relaunch, fresh, same brief; a second failure is a dead end (live: one question, retry / go on without / stop; comparison and night: stopped, named). "Go on without": plan or executor -> `stop` only; a checker's pages are named unchecked in the last brief; a failed last stage leaves the runner printing the record's paths and debts as the answer. A checker that dies mid-feed: the relaunch is fresh and its feed starts again at page 1; the dead attempt's replies stay in `checks/<n>.dead.said.md`, not carried.

Questions (BOOT provision 7; FACTORY.md section 4). Non-stopping: written where the request says and in the stage's file; work goes on; the last stage gathers them. Critical: `critical: true`, the stage ends, state `waiting`, the runner returns; the front agent asks in one chat message; `free answer --task <id>` writes her words verbatim; the asking session is resumed with them (no resume: a fresh agent with the record and her words). Comparison: prepared answers; night: stopped, named.

Entry: the front agent runs `factory free start --request-file <file> [--ticket <n>]` with the person's message verbatim (code opens the request in the journal with the existing `free_start` event), then `factory free wait --task <id> --cap <s>` (at most 3600 s) until `done`, `waiting` or `dead_end`, and shows the answer or the question (Fork B).

Host with launch but no resume (`new, unmeasured`): feed by relaunch -- each page is a fresh launch whose brief carries the first brief, the checker's earlier replies word for word and the next page; a gate return is a fresh agent with the record and the problems. Measured by N7d: a U3 series of three on Claude Code with the profile's resume argv removed, not worse than 2 of 3.

Host with no confirmed launch (every host today, C2): the agent-led road, same rows, briefs and gates. `factory free next --task <id>` gates the stage just done and prints the next brief (page by page for a checker; the said text for the last stage); the agent runs each stage as a fresh sub-agent where its host has one, else as its own pass; `factory free said --task <id> --checker n --page p` (stdin) records each reply (Fork C); the answer says once that the stages were not independent. W-586LOQ is not claimed here (section 8).

## 3. What is data, not code

New table: `factory/data/free-stages.yaml` (section 3a). Rows on existing tables (no schema change; new ids, joined by stage id):
- `launches.yaml`: a `performer` row per free stage; `wall_s` 2400 the per-call cap; `story_wall_s` the request cap; `tools` [`read`, `write`, `exec`, `web`] and `stand` `run` on every row, as the mock gave every stage one unrestricted launch (narrower: `new, unmeasured`); `tokens`, `turns` above the largest measured (`estimate, not verified`: the Lead reads `max(turns)` over r38-r47 `stages/rows.jsonl`).
- `assignments.yaml`: a `performer` row per free stage whose `text` is the mock brief with named slots; `feed_first`, `feed_next` (stage `free_check`); `gate_return` (null stage, no `launch_at`). `validatedAssignment` takes any identifier kind and non-blank text (re-review E5), so no schema change; slot filling is the runner's. The `free` row is removed (section 10).
- `gate-rules.yaml`: rows T1-T4, `when: exit`, not implied, predicates of E10, owner data, class shape/xref/presence, `over` = the task file each reads.
- Briefs PLAN, EXECUTE, CHECK_K, PAGE_FIRST, PAGE_NEXT, FINAL, return line: word for word from the mock (C4); slots only: record paths, results named by code, knowledge by the one reader, `groups_max`; the page advice 3 stays the brief's literal, as the mock's `MAX_PAGES` (re-review E3: one reader, a brief constant).
- `routes.yaml`, `stages.yaml`: unchanged; `free` stays off `routes.yaml` (C7).

Implied gate rules, one line each:
- X1 (`row_or_empty` over record sections): not inherited -- implied rules attach only to `stages/1` route stages (`walk.go::walkStages`, `exit_check/check.go`: "A free record has no stage exit"); free rows are on no route. Its intent (the next stage reads data that exists) is carried by T1-T4's presence checks and the declared empty outcomes, measured in the mock.
- X7 (`knowledge_outcome`): not inherited, the same way; one finding per knowledge entry is the formal filling the spike measured (notes, r1 entry). Attaching it later is `new, unmeasured` and needs a U3 series of three.

Schema extensions still added to an existing file (E1-E5 dropped; ids kept for the trail):

| # | where | field | why no existing field serves | readers that change |
|---|---|---|---|---|
| E6 | host profile | `launch` object: status, argv, resume argv, result fields, `env_drop` | `launch` is a status string | `host_adapter` (`adapter.go`, `adapter_test.go`), `cmd/factory/project_test.go`, runner |
| E7 | `knowledge-keys.yaml` | key `launch_tool_config`: path; `absent_means` none; `source_must_be: person`; readers [`free`] | the browser config is the project's, and adding tools is a right (rights keys `access_scope`, `verified_targets`, `raise_permission` are `person`) | `knowledge/keys.go` (row read through it), runner |
| E8 | journal | event kind `stage_session`: request, stage, session, cost (largest or `unknown`), duration_s | `journal.go::safeEvent` refuses kinds outside `free_start`, `free_refile`, `path_end`; events have no stage or cost | `journal` (`journal.go`, test), a cost roll-up later |
| E9 | collect | entry kind `doubt`: between, why, request_masked | W-593LOQ's `open`: "a new kind of collect entry"; `collect.go::parseArgs` has `path` and `words` only | `collect` (`collect.go`, test, Usage), `main.go` |
| E10 | `gate-rules/1` | pairs (exit, `plan_form`), (exit, `work_form`), (exit, `check_form`), (exit, `save_form`) in the closed list | `pages_check/due.go::gatePairs` is closed at three pairs; a pair no code checks is refused | `pages_check/due.go`, `pages_check_test.go` (pins 3 rows), the runner's gate functions in the same commit |

## 3a. The table `free-stages/1` (W-608LOQ)

`factory/data/free-stages.yaml`, JSON syntax, `{"schema":"free-stages/1","rows":[...]}`; row order is stage order. One reader, `rows.FreeStages(root)` in `factory/tools/rows` (beside the other package tables); the runner and the walk call it.

| column | form | meaning | readers | absent |
|---|---|---|---|---|
| `id` | identifier, unique, equal to no `stages/1` id | the stage; join key to its `launches.yaml` `performer` row and its `assignments.yaml` rows | `rows.FreeStages`; runner; walk (`walk_data.go::checkLaunches` known set; performer brief present) | row refused |
| `runs_on` | non-empty list of route words; the first row holds every word any row holds | the plan routes on which the stage runs; the first row's list is the planner's route set | runner (runs a row when `plan.route` is in it); T1 (3), (5)-(9), (15) | row refused |
| `exit` | one gate-rule id with `when: exit`, not implied | the gate after the stage, one return | runner; walk (`walk.go::walkRules` binds it, so T1-T4 are not orphans; unresolved or implied refused) | row refused: every free stage is gated |
| `groups_max` | integer >= 1 | one launch per plan group, in turn (section 2), at most this many | runner; T1 (11); planner brief slot | the stage is one launch, ungrouped |

No `craft` column (T1 checks pages against the index; a list would go stale), no `feed` (the rows carry it), no concurrency (the order is code), no `reads`/`leaves` (the task files are fixed by T1-T4 and section 4). Feed rows: the walk refuses `feed_first` without `feed_next` or the reverse, and either on a stage without `groups_max`; with neither, a group's pages go whole in its brief (the mock's `--checker second`; not the shipped data, which carries both).

Shipped rows: `free_plan` [`answer`, `work`, `work_checked`] T1; `free_execute` [`work`, `work_checked`] T2; `free_check` [`work_checked`] T3, `groups_max` 2 (W-588LOQ); `free_final` [`work_checked`] T4.

## 4. The record: sections and writers

One folder per request through `factory/tools/paths`: `.light-factory/free/<work id>/`; only the person changes the place (W-570PGG). The request's results go where it says (axis 6). One writer per file; code owns layout and code rows (Fork A).

| file | writer | readers |
|---|---|---|
| `request.md` (verbatim), `index.md`, `pages/<id>.md` | code | briefs, every stage |
| `plan.json`, `answer.md` | `free_plan` | T1; runner (route, groups, executor_pages); later stages; collect via code |
| `work.json` | `free_execute` | T2; runner (results named, `work` save); last stage |
| `checks/<n>.md`, `checks/evidence/` | checker n | T3; checkers after n; last stage |
| `checks/<n>.said.md`, `checks/<n>.dead.said.md` | code | last brief (`said` only) |
| `save.json` | `free_final` | T4; savers; front agent |
| `answers.jsonl` (her words) | code (`answer`) | asking stage |
| `stages.jsonl` (gate rows, debts, state, writes refused) | code | runner, `status` |

## 5. The eight duties of W-574LOQ: stage and gate

1. Read craft and knowledge: planner (index, knowledge), executor (pages by name, `executor_pages` whole), checkers (pages handed whole, one per turn), last stage (knowledge); T1 page ids.
2. Plan: `free_plan`, T1. 3. Act keeping the record: `free_execute`, T2. 4. Check: `work_checked` -- checkers, the carry, the last stage; `answer` -- the answer names its basis and what it leaves unchecked; `work` -- no independent check (W-590LOQ), the executor's evidence. 5. Evidence and report: T2, T4 (files exist). 6. Ask the right way: section 2; gates check form only (D-53HOU).
7. Add knowledge, through `factory/tools/knowledge`'s writer with `by: session` (the package refuses any other writer). `work_checked`: `save.knowledge` rows after T4, source `found:<the row's source>`. `work`: code takes each `work.learned` line as a row's text with source `found:executor report, task <id>` (the mock: "taken from `.task/work.json` by code"; no brief changes). `answer`: nothing to save, declared empty.
8. Write for collect, one `collect path` line per request onto the existing step: `action` = the plan action's id when it is an index action id; `other` and any id not in the index -> `other: <what>` (`other: <id>` when `what` is blank), because `collect.go::resolveAction` accepts only an index id or text or `other: <words>` and `normalize` refuses the whole line on one bad step (ruling 5: the same mapping, not a T1 check -- the mock gates action pages, never action ids, so a T1 refusal would add a return the measured runs never had); `read` = only the pages code handed (a group's pages, `executor_pages`), placed on each action that names them, and pages handed but named by no action on a step `other: across the request`; `gap` = the last stage's `save.path` gap for that action when one of collect's seven values, `"none"` written as empty, else empty. `note` stays in `save.json`. Pages an action names that code did not hand are not claimed read (the executor's report has no field for pages opened; adding one changes a measured brief, F9). `answer` has no actions: no path line, declared empty. Route doubt: `collect doubt` (E9) from `plan.route_doubt`, masked by the planner and again by code (`secret_rows` patterns and the store's redaction).

## 6. Cost

The carried mechanism on U3: r38-r43 (two series of three, 2 of 3 each) 1.91-2.21 USD against the free agent's 0.49, 521-618 s against 152 (result.md section 3); r44, r46, r47 (C4) 1.73-2.04 USD, 449-507 s (notes, r47 entry); the 5x ceiling held on U3; the 2x goal (BOOT, The yardstick) is not met and not claimed. On the requirements tasks the chain ran above the ceiling: R1 1.09-1.47 USD against 0.16-0.22, with no row gained; R2 1.70-1.77 USD against 0.16-0.18, all nine in 1 of 3 against 0 of 3 (notes, R1 and R2 entries). No cost claim is made off U3. The baseline was measured on `claude-sonnet-5-5`; another model needs its own baseline.

Spend is the sessions the journal names (E8): per session its largest cost, summed per request and ticket; `unknown` where the host gives none. Expected savings, each measured:
- S1 routing (`answer`, `work` skip checkers and last stage): cost per route on the route set (N8) and task N9; nothing on U3.
- S2 knowledge carried (W-601LOQ): live pair N7b; upper sign: the hang cost 390-719 s in four of six runs (notes, r31-r36).
- S3 stage split: `estimate, not verified` -- the per-session rows lie in `<run>/stages/rows.jsonl` outside the repository; the Lead takes per session the largest `cost`, sums by `stage`. The feed is not cut: it is the measured cause of U-D4.
- S4 one checker where one group carries the meaning; never tuned to U3.

A saving change is accepted only by a U3 series of three keeping all three defects in at least 2 of 3 at lower cost (W-586LOQ). The 2x goal stays open on the work list.

## 7. Nodes

The nodes, in build order, are in `forge/specs/20261216-free-stages-plan-nodes.md` (part B), built from this design, the list `nodes owe:` at the end of this file and rev. 4's section 7 (`git show 3e73b92:forge/specs/20261216-free-stages-plan.md`).

## 8. project differs, free agent

project differs: record place -- the factory's default, only the person changes it (W-570PGG). Result, evidence, bug, question places -- the request's words, then the project's practice, then `docs_place`/`evidence_place`; a project tracker is an outward write, asked first (W-572PGG). `free-stages/1` rows, briefs, route words, stage and checker order, `groups_max`, page advice -- `n/a -- package-internal`; a wish to change them is a `factory_findings` row `kind: person_words`; the project key `parallel_max` does not reach them (section 2). A browser or other tool -- key `launch_tool_config`, the person's row only; absent -> no argument, said in the run. No stand, screens or tracker -- the planner picks fitting actions; an unmakeable look ends the checker's file with its reason. A host -- its profile's `launch` (axis 8). Knowledge -- every stage; none -> "nothing yet".

free agent: where code starts the stages, not worse on any measured U3 row -- all three U3 defects in 2 of 3 runs in each series of r38-r43 and 3 of 3 in r44-r47, against about 1 in 10 for the free agent (W-586LOQ); cost and time under 5x on U3, 2x unmet (section 6); on R1 and R2 no worse on the key and above 5x in cost (section 6), so no gain is claimed there. On a host without launch -- every host today (C2) -- the agent runs the same rows, briefs and gates through `next`; measured: one agent running the stages as passes found no more than the free agent (result.md section 4); what the factory still gives there is the plan, the craft per action, the record, knowledge in and out and the collect line; W-586LOQ is claimed only where code starts the stages. This road replaces `context --free`: an agent outside a flow gets all of it.

## 9. The earlier plans, part by part

Architect's answer (`forge/specs/20261215-free-road-architect-answer.md`): sections 1, 2 stay (history, diagnosis); section 3 order by commands changes to stages by code (measured: 0 calls of `record` and `knowledge add`); section 4: the road goes; `context --free` goes, replaced by `free start`/`next` (its index reader `context.go::pointer` and the `## Outcome` reader in `pages_check/selfcheck.go` reused, not copied); plan command and step journal go; question command changes (stage file, `answer` by code); hand-over check becomes T1-T4; collect line by code changes (`read` only from handed pages); `writer: tool` sections: Fork A; stop hook goes; sections 5, 6 stay fulfilled (L-467LOQ, W-585LOQ).

Selfcheck plan (`forge/specs/20261215-selfcheck-actions-plan.md`): measurement before machinery stays; node 1 stays separate, not a prerequisite; node 2 (Stop hook) goes -- W-581PGG retired (W-606LOQ item 3); node 2a changes (saver with `by: session`, `read` from handed pages, `note` out of collect); node 3 ABBA becomes a series of three (N7), blind judging Fork D. Rev. 2: F3/F4, F6 go; F5 changes (Fork A); F7 counter 2 becomes one return per gate with the FACTORY.md section 5 edit, "not handed over" becomes state `waiting`; F8, F10, F11 stay; F9 `note` goes from collect; F12 stays with node 1. Rev. 3: truthfulness by code changes (code facts; hashing goes for now); knowledge after the phases stays.

## 10. Readers of each file this plan creates or changes

Scope: `forge/tools/dispatch.py::READER_ROOTS` (`forge/`, `factory/`, `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md`) less `RECORDS` (`forge/specs/`, `forge/owner-words.yaml`, `forge/worklist.yaml`, `logs/journal/`). All searches: the Grep tool, case-insensitive, files mode; each negative has a control of the same shape.

Searches (pattern -> path -> files):
- S1 `stages\.yaml|routes\.yaml|launches\.yaml|gate-rules|assignments\.yaml|"stages"|"routes"|"launches"|"assignments"` -> `factory` -> 27 (reproduces the re-review).
- S2 the same without the quoted words -> `measure/tools` -> 0 (control `START\.md` -> 1, `arm.py`: rev. 5's `arm.py` hit withdrawn); `forge/tools` -> 1 (`size_ratchet.py`); `.claude` -> 0, `.github` -> 0 (control `jobs` -> 2); `CLAUDE.md`, `AGENTS.md` -> 0 (control `factory/` -> 1); `forge` less `specs` -> 124: 2 records (`worklist.yaml`, `owner-words.yaml`), 117 under `forge/archive/` (history, unchanged), 5 live: `budgets.json`, `mechanisms.json`, `FACTORY.md`, `tools/size_ratchet.py`, `tests/test_budgets.py`.
- S3 `free-stages|free_stages` -> repo less `forge/specs` -> 6, none in `factory/` (records, journal, notes): the new file has no reader yet.
- S4 `context --free` -> `factory` -> 7 (`craft-pages.yaml`, `version_test.go`, `START.md`, `context.go`, `adapter_test.go`, `journal_test.go`, `journal.go`); -> `.claude`, `.github`, `measure/tools`, `CLAUDE.md`, `AGENTS.md` -> 1 (`measure/tools/arm.py`).
- S5 `"factory/tools/context"|TicketDetails` -> `factory`, content -> `main.go`, `project.go` (`s.TicketDetails = context.TicketDetails`), `context/local_stage.go`, `journal/commands.go`, `journal_test.go`, `local/store.go`.
- S6 `"context"|context\.Run|context\.Usage` in `*.go` -> `factory` -> 4 files (`main.go`, `project_test.go`, `tickets_test.go`, `version_test.go`).
- S7 `"readers":\[[^\]]*"context"` -> `knowledge-keys.yaml` -> 12 rows (control `"readers":\[` -> 27): `access_scope`, `access_denials`, `verified_targets`, `commands`, `docs_place`, `evidence_place`, `stand`, `raise_permission`, `accept_target`, `doc_language`, `caps`, `mock_base` (the re-review's ten was read cut at 230 columns).
- S8 `"free"|kind": ?"free` -> `factory` -> 8 (`project_test.go`, `verbs_test.go`, `assignments.yaml`, `context_test.go`, `context.go`, `assignments_test.go`, `walk_test.go`, `walk.go`).
- S9 `"launch"|\.Launch\b|Launch +string` -> `factory` -> 6 (`project_test.go`, `hook-points.yaml`, both hosts, `adapter_test.go`, `adapter.go`).
- S10 `\.When|Implied|DueExit|DueRuleLines|ReadGateRules` in `*.go` -> `factory`: `exit_check/check.go`, `pages_check/due.go`, its test, `rows/due.go`, `rows/package.go`, `rows/walk.go`.

Each file and its readers:
- `free-stages.yaml` (new): `rows.FreeStages` -- new; `rows/package.go::bindings` -- changes (a row, else "no registered package reader"); `walk_data.go::walkLaunches`/`checkLaunches` -- changes (reads the free ids into `known` and requires their performer rows; through it `rows.go::checkPlanData`, so every `rows.Routes` caller loads the table); `walk.go::Walk` -- changes (`walkRules` binds the free exits; feed-row and performer-brief checks); runner -- new; `forge/mechanisms.json` -- changes (a new `factory/data/*.yaml` item of `size_ratchet.py::MECH` needs its six answers, as do `gate:T1`..`T4` and the runner's Go directory).
- `stages.yaml`, `routes.yaml`: unchanged, and so their readers (`rows.go`, `walk.go`, `walk_data.go::checkLinks`, `rows/due.go`, `record/*`, `exit_check/*`, `schema.go`, tests).
- `launches.yaml`: rows added; `walk_data.go` changes (above); `rows.go`, `rows_test.go`, `walk_test.go` (mutations target story rows) -- unchanged, rerun; runner -- new.
- `gate-rules.yaml`: `pages_check/due.go` -- changes (E10); `pages_check_test.go::TestGateRules` -- changes (`len(rules) != 3`); `rows/walk.go` -- changes (binds T1-T4); `exit_check/check.go` (finds rules by predicate) and its tests, `rows_test.go`, `walk_test.go`, `record_cli_test.go` -- unchanged; `size_ratchet.py` (`gate:<id>` items) -- `mechanisms.json` rows; `forge/budgets.json` `gate_rules` ceiling 50 -- unchanged (7 rows); `test_budgets.py` -- unchanged (own fixtures).
- `assignments.yaml`: free stage rows added, `free` row removed. Readers of the `free` row (S8): `rows/walk.go` ("missing free assignment with null stage") -- changes; `walk_test.go` cases "free requires null", "free launch at a stage" -- change; `context.go::readAssignment`, `context_test.go` -- go; `cmd/factory/project_test.go`, `verbs_test.go` (`FindAssignment(items, "free", "")`) -- change; `assignments_test.go` -- changes where it names `free`; `rows/assignments.go::checkLaunchAt` -- unchanged. The row's `host_unproven` and seven `lines` each get a home or a named drop (nodes owe).
- `factory/tools/context` and `main.go` row `context` (S4-S7): `context.go` goes, replaced by `free`; `local_stage.go::TicketDetails` moves to `record` (it calls `record.Load`), and `cmd/factory/project.go` re-points `s.TicketDetails` (`journal/commands.go` reads it through `local.Store`, unchanged); `journal.go` refusal door "use the id printed by factory context --free" -> names `factory free start` (RULES Refusals and doors); `journal_test.go`, `version_test.go`, `project_test.go`, `tickets_test.go`, `host_adapter/adapter_test.go` -- change; `craft-pages.yaml::common.entry_line` -- changes; `START.md` "Work on one request" -- rewritten to `free start`/`next`; `knowledge-keys.yaml` 12 rows naming reader `context` -- each re-pointed to the package that reads the key after the change, or marked pending with its card (else `walkPending` "unknown reader"); `measure/tools/arm.py::install_factory`/`cut_block` (cuts the knowledge block of the `context --free` print into `knowledge.md`) -- changes to the knowledge reader's print.
- `factory/data/hosts/*.yaml` (S9): `adapter.go`, `adapter_test.go`, `project_test.go` -- change (E6); `hook-points.yaml` row `launch` -- unchanged.
- `knowledge-keys.yaml` (E7): `knowledge/keys.go` -- unchanged code, one row read through it; `walkReaders` needs the reader `free` built or pending.
- Journal (E8): `journal/journal.go`, `journal_test.go` -- change.
- Collect (E9): `collect/collect.go`, `collect_test.go`, `main.go` Usage -- change.
- `secret-patterns.yaml` through `factory/tools/secret_rows` -- unchanged, called by the masking net. Knowledge store: written only through `factory/tools/knowledge` with `by: session` -- unchanged.
- `forge/FACTORY.md` sections 2, 5, 6 -- change in N0. `factory/RULES.md` Universality -- a proposal to the owner (NR), no edit.
Blind spots (critic.md): transitive -- every `rows.Routes` caller (`record`, `exit_check`, `cmd/factory`) now loads `free-stages.yaml` through `checkPlanData`; a broken free table refuses story commands, as a broken `launches.yaml` does today; built path -- the shipped binary is rebuilt by CI; pinned value -- `pages_check_test.go` 3 rows (changes), `parallel_max` 2 in `rows_test.go` stays for `tests`; prose -- `forge/FACTORY.md` section 11 numbers table gains `groups_max` (N0); data reader by key -- the 12 `context` reader names (S7).

## Forks (questions with a recommendation; the draft runs on each recommendation)

A. Record writing (C3): (a) each stage writes its own file in the task folder, code owns layout and code rows, FACTORY.md section 6 gets a free-request paragraph, and `record`'s free route (`record-schema.yaml` `free_route`, `record/story.go::Free`) goes with `context --free` (recommended: measured; agents made 0 `record` calls; one road; cost: the schema key and its readers `rows/schema.go`, `record/*` and tests change); (b) stages write through `factory record` -- section 6's single-writer form, unmeasured on this road.
B. How the front agent waits: (a) `start` returns at once, `wait --cap` (recommended: runs took 449-618 s; a host's tool call may time out sooner, `estimate, not verified` per host); (b) one blocking call.
C. Said carry on the agent-led road: (a) `next` refuses the last stage until each checker page has a `said` reply, naming the reason (recommended: a door, not a block); (b) the last stage reads checker files only, accepting the r28 risk.
D. N7 judging: (a) blind judging (recommended: the acceptance run of a factory change); (b) the key as in the spike (result.md section 6).
F. The checker half of deep-look (C4; the owner's, per the notebook): (a) carry the planner brief word for word as measured, the half included and unexecuted, no gate (recommended: it is what r44-r47 measured; cost: a rule no agent followed stays in the brief); (b) a T1 check that a testing request puts `deep-look` in one group (`new, unmeasured`, needs a series of three); (c) remove the half from the brief (changes a measured brief, needs a series of three).

## Small choices closed by the designer

- Stage ids `free_plan`, `free_execute`, `free_check`, `free_final`; table `free-stages/1`, file `free-stages.yaml`; gate ids T1-T4.
- The table's reader lives in `factory/tools/rows` (one loader for package tables, one bindings list).
- Route words from `runs_on`, never a code literal; T1 checks keyed to "plan-only" and "grouped row runs" positions.
- Record place `.light-factory/free/<work id>/` through the path resolver; pages copied into it as in the mock.
- `launch` one object field, not a second field beside the status string.
- `TicketDetails` moves to `record`.
- `other: <id>` when an `other` or unknown action has a blank `what`; `other: across the request` for handed pages named by no action.
- Knowledge source for `work.learned`: `found:executor report, task <id>`.

## Reading trail

Read whole: fix briefs 1 and 3; the re-review; rev. 5; `factory/RULES.md` sections Writing factory code to Changing the factory; `stages.yaml`, `launches.yaml`, `gate-rules.yaml`, `routes.yaml`, `assignments.yaml`; `rows/walk.go`; `pages_check/due.go`.
Read in part: `rows/rows.go` (load, checkRouteStages, allStages, checkPlanData, readRoutes); `walk_data.go` (walkReaders, walkPending, walkLaunches, checkLaunches, validTools); `rows/assignments.go`, `rows/package.go` (bindings); `pages_check_test.go` (TestGateRules, TestDueRuleLines); `exit_check/check.go`; `context/local_stage.go`; `context.go` (functions); `collect.go::resolveAction`; `journal.go` refusal; `knowledge` source handling; `size_ratchet.py` (MECH, items, gaps); `dispatch.py::READER_ROOTS`; `arm.py::install_factory`; `stages.py` (gate_plan, Runner.run, led, gated, main); notes (r44-r47, R1, R2); `owner-words.yaml` W-602LOQ..W-608LOQ.
Measured: S1-S10 of section 10, each with a control; `knowledge-keys.yaml` `parallel_max` row (reader `run_stage`); mechanisms.json ids.
Not read: the U3, R1, R2 key files and seed folders (dispatch).
Size: `estimate, not verified` (no shell): about 37,000 bytes by line count; the Lead runs `wc -c`.

similar: the story flow's stage launches will run through this launcher (one road); the agent-led road is the twin of a flow's agent-led path (`assignments.yaml` row `agent_led`); T1-T4 are twins of `exit_check`'s predicates on a story record; `context.go::pointer` is the one index reader the planner's index reuses; `walkLaunches`' known set is the one join of stage ids to caps, now over two tables.

friction: no shell for `wc -c`; rev. 5's readers missed `rows/package.go::bindings`, `checkPlanData`, `mechanisms.json`, `TestGateRules`, `arm.py` and `TicketDetails`'s home -- found only by reading the callers, not by the file-name pattern; the r44-r46 label in fix brief 1 is overtaken by the notebook.

nodes owe:
- R1 data node: owns `free-stages.yaml`, `rows.FreeStages`, `rows/package.go` binding, `walk_data.go::checkLaunches`, `walk.go` (free exits, feed rows, performer briefs, the `free` row check), the rows of section 3 on `launches.yaml`/`assignments.yaml`/`gate-rules.yaml`, E10 in `pages_check/due.go` with `pages_check_test.go`, `mechanisms.json` rows; test: walk green on shipped data; `rows.Routes` gives route `story` unchanged; `stages.yaml`, `routes.yaml` byte-identical; refused: a free id equal to a `stages/1` id, a free row with exit X1 ("misplaced"), T1 unbound ("orphan"), a free id with no `performer` launch, `feed_first` without `feed_next`, a route word outside the first row's list.
- Ruling 4: runner -- test: project knowledge `parallel_max: 2` and a plan with two groups -> checker 2 is launched after checker 1's gate row and its brief names an existing `checks/1.md`; no code path reads `parallel_max` for a free stage (grep in the runner = 0, control on `rows.go` >= 1).
- Ruling 5: collect step -- test: action `{"id":"other","what":"read the HTML report"}` gives step `other: read the HTML report`; an id not in the index gives `other: <what>`; blank `what` gives `other: <id>`; the line passes `normalize` whole; T1 passes such a plan.
- Ruling 6: E7 node -- `launch_tool_config` row with `source_must_be: person`; test: a `found:` row for the key is refused or not used, and the launch carries no tool-config argument, named in the run; a person's row is used.
- Runner: `wall_s` of the stage's `launches.yaml` row is the only per-call cap; test: a stub stage outliving `wall_s` is cut and counted dead.
- `groups_max`: three groups fail T1 (11).
- E6-E10 each land with their readers of section 10 in one commit.
- Savers: knowledge rows written with `by: session`; the five adversarial rows not written, each named; `save.path` gap `"none"` with a `note` gives a step with empty gap and no note; an unknown gap dropped to empty and named.
- Collect node owns `collect.go`, `collect_test.go`, `main.go` Usage for kind `doubt`; test: masked e-mail and secret pattern; empty `request_masked` refused.
- `read` holds only pages code handed; a page named by an action and not handed is absent whatever `save.json` says.
- Runner: a resumed session's cost is the largest of its rows (0.3, 0.6, 0.9 -> 0.9); the reply is the first `result` line of a call with two; durations summed.
- Launch node: `launch` object with argv, resume argv, result fields, `env_drop`; no model in any row; a fixture profile with no cost field gives `unknown`; credential variables absent in the stub's environment.
- N7 names the model set in the harness and compares with the free agent on that model; spend from `stage_session` events, one per session, tested.
- Entry node owns `factory/tools/context`, `main.go` row `context`, the `free` row, `craft-pages.yaml::entry_line`, `START.md` "Work on one request", `journal.go` door and test, `version_test.go`, `project_test.go`, `tickets_test.go`, `verbs_test.go`, `adapter_test.go`, `walk_test.go` free cases, the 12 `knowledge-keys.yaml` reader names, `TicketDetails` to `record` with `project.go`, and `measure/tools/arm.py`'s knowledge cut; test: walk green with no "unknown reader"; journal ticket details unchanged; `arm.py` gives the same `knowledge.md` bytes for the same rows; no `context --free` left in READER_ROOTS less RECORDS (control: `free start` >= 1); each of the `free` row's `host_unproven` and seven `lines` has a home or a named drop.
- `free agent:` of each node carries section 8's measured sentence; N7d series of three for feed by relaunch.
- N4a launcher, feed and carry; N4b states, questions and wait; N4c `next`/`said`. N4b tests: a critical question sets `waiting`; `answer` writes her words verbatim; the asking session is resumed with them (fresh agent with no resume); `wait --cap 5` returns at the cap with state `running`; `dead_end` reached by `wait`.
- One T1 test row per check (1)-(17), each blocking; a group emptied of known pages fails; a one-page group passes; a four-page group passes with no problem.
- Golden test: each rendered brief equals `stages.py` at the Lead-named r44-r47 commit (C4) with fixture slots; on `work` the save comes from `work.json` by code; no brief gains a save line.
- N0: FACTORY.md sections 2 (one launcher, the free table), 5 (one return per gate, one relaunch of a dead stage), 6, section 11 `groups_max`; brief bytes per stage (C6); dead-stage relaunch and debt-line tests labelled `new, unmeasured`.
- N7 cites r38-r47 as the carried mechanism; N8 thresholds 16/18 and 7/8 from notes route-set-2, every miss to the heavier route.
- A checker dying after page 2 of 3 is relaunched fresh from page 1; `checks/<n>.dead.said.md` holds the dead replies; the last brief carries only the live attempt's.
- Fork A(a): the node that removes `context --free` removes `record`'s free route and `free_route` with their tests, or names why one stays.
- NR (RULES, owner's text): a proposal, no edit; executor the owner through the Lead. Universality: "(a free request, no stages)" -> "(a free request: its own stages where code starts them, the same stages agent-led elsewhere)"; "shown working on a path with no stages" -> "shown working on the free request's agent-led road". Test: the Lead records her answer as a W- row; `factory/RULES.md` unchanged by any node.
- N7b live pair (W-601LOQ); N7c hand pass of the agent-led road; N8 route set; N9 second task (requirements gathering, W-604LOQ) as a dependency only.
