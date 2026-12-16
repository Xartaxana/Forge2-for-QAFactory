# Plan, revision 4: a free request as stages started by code (W-604LOQ)

Designer task t-10367LOQ, 16.12.2026. Brief: `forge/specs/20261216-free-stages-brief.md`. Reference behaviour: `measure/free-path/road/stages.py` at its defaults (`--checker second-led`, `--executor free`); result `measure/runs/phase4/free-path/road/result.md` (section 2 the mechanism). Owner's ruling W-604LOQ: "Да, переносим расширенную формулировку. И весь сработавший механизм." A plan: no code; every open choice is a fork with a recommendation. It replaces the road of commands (`forge/specs/20261215-free-road-architect-answer.md` section 4) and the hook plan (`forge/specs/20261215-selfcheck-actions-plan.md` nodes 2, 2a) where they differ (part by part in section 9).

## 0. Contradictions in the brief and the given files (measured; trail at the end)

- C1. The brief reuses "the record, `context --free`, collect". On this checkout (branch `claude/happy-mccarthy-po17om`) `factory/cmd/factory/main.go::commands` holds six commands: version, pages_check, install, host_adapter, knowledge, journal; there is no `context`, `record`, `collect` or `exit_check`, no `factory/data/record-schema.yaml`, no `factory/START.md`. The Architect counted 11 commands on main 6037c68 (its section 1); `craft-pages.yaml::common.entry_line` names `factory context --free`, which this tree lacks. Main's state is `estimate, not verified`; the Lead runs `git show main:factory/cmd/factory/main.go | grep -c '^\s*{"'` and `git ls-tree main factory/START.md factory/data/record-schema.yaml`. Fork 1.
- C2. Both shipped host profiles say `"launch": "unknown: safe isolated launch not configured"`, and `host_adapter/adapter.go::floors` maps `launch` to `agent_path`: today the factory starts no agent from code on any host; the no-launch edge is the default until N1.
- C3. FACTORY.md section 2: a free request has "списка стадий нет" and the agent leads transitions. W-587LOQ and W-604LOQ settle it the other way; N0 edits section 2. BOOT's words ("агент сам собирает последовательность действий") still hold: the planner agent composes the actions.
- C4. FACTORY.md section 6: one record file, one writer tool; in the mock each stage agent writes its own file in `.task/`. Fork 4.
- C5. In the mock route `work` returns after the executor; its comment says "taken from `.task/work.json` by code", and no code does it: on `work` (and `answer`) the duties "add knowledge" and "write for collect" fall through. Fork 3.
- C6. W-602LOQ's `open` field still reads "whether she also means the executor or every checker is asked"; the brief treats it as ruled. The plan follows the brief and the mock (one checker holds deep-look); Fork 8 repeats the question.
- C7. BOOT provision 9 ("one launch road") and FACTORY.md section 2 (`run_stage.py` launches all): a separate free-request launcher would be a second road. Fork 2.
- C8. The frame spec (`forge/specs/20261125-forge2-light-factory-spec.md`, section 1, axes 1-13) is not in the given; the variety walk reads its axis lines (needed beyond the manifest).

## 1. The stages, what each agent is given and writes

Four stages, a fresh agent each, the task record between them; code starts each, gates the record after it and returns the agent once. Texts are the mock's briefs carried into data (section 3); no brief names a product, feature or defect (W-586LOQ).

| stage | given (by code) | writes | reused | new |
|---|---|---|---|---|
| 1 plan | request verbatim; knowledge (data to verify, never a right); craft index: actions with page ids, per page its title and the first paragraph of `## Outcome` ("Gives"); pages readable in the record folder | `plan`: goal, route (`answer`/`work`/`work_checked`), route_why, sources, actions with page ids, risks, checker groups (at most two, about three pages each, composed by meaning from its own actions' pages; `deep-look` held by one checker of a request to test or check a product), route_doubt (masked request), questions; route `answer`: the answer | `craft-pages.yaml` (actions, pages, read_when, title, file); 20 pages with `## Outcome`; knowledge reader (`applicable`/`list`) | index printer (one reader, shared with `context --free` if main has it, Fork 1) |
| 2 executor | request; plan pointer; pages by name (`<record>/pages/<id>.md`, read when the action comes); knowledge; time allowance 30 min | result where the request says; evidence; `work`: done (action, result, evidence), not_done (what, why), changed_in_plan, questions, learned | knowledge | no word of checkers (W-600LOQ item 4); one executor (W-596LOQ) |
| 3 checkers, 0-2 | second-tester brief (`CHECK_K`): request; results named by code (top folders of `work` evidence; checker 2 also checker 1's file); knowledge (W-602LOQ); page 1 whole in turn 1, each next page whole in the next turn of the same conversation | `checks/<n>.md`: a row per look (did, saw, evidence under `checks/evidence/`, kind: defect with its expectation's source, question, clean); at its end what was left unlooked and why, free words | pages (`factory/craft/*.md`; manual-pass as landed by t-10366LOQ) | page-by-page feed; no time section, unmade list or "do not stop" phrase (Fork 5) |
| 3b carry (code) | each checker reply after each page | `checks/<n>.said.md` word for word | -- | the said carry (result.md section 2 item 4; r28 loss) |
| 4 last | request; plan, result, `work`; checker files; the said text whole in its brief; knowledge; time allowance | result in final form as the request asks; `save`: answer (file or `final message`), defects (title, file, found_by, confirmed), questions_open, knowledge (text, source), path (action, gap, note) | knowledge tool (rows written after the gate); collect (Fork 1) | no repeat of what is shown with evidence (W-601LOQ); judges unmade reasons (W-598LOQ) |

Routes: `answer` = stage 1; `work` = 1-2; `work_checked` = 1-4. Who writes the save section on the first two: Fork 3.

Variety walk (frame spec section 1): axis 1 commands, language: role (executor; key `commands` read first), no code reads a language. Axis 2 surface: role (planner, checkers; pages universal per selfcheck node 1, W-583PGG). Axis 3 tests: role|key (a fact such as the hanging HTML report reaches every stage as knowledge, W-601LOQ). Axis 4: `variety: none -- a free request takes the product as the request names it.` Axis 5 sources: role (`sources`; the person's standing instructions in knowledge first). Axis 6 destination and form: key|role -- the request's words, then project practice, then `docs_place`/`evidence_place` (W-570PGG, W-572PGG); a line naming those defaults joins the executor and last-stage briefs (inert on U3, which names its places; accepted by N7). Axis 7 stand: key|role; no stand -> the look stays unmade with its reason, the last stage judges it. Axis 8 host: table, profile row `launch`; unknown or unproven -> agent-led road (section 2). Axis 9 stops: table|key, the three modes of FACTORY.md section 5; a free answer verbatim to the asking stage. Axis 10 language: key `doc_language` for person documents; briefs English. Axis 11 grouping: role (planner, W-594LOQ); at most two is data; unknown shape -> one group. Axis 12 craft scope: role (planner from the index). Axis 13 no onboarding: key; empty knowledge prints "nothing yet", the road runs.

Invariants touched (lines of `factory/RULES.md`) and the change check each gets in a node's DoD:
- Minimal code, gate boundary: gates check form, never meaning (N3: no gate reads a reason's text).
- Refusals and doors, `dead_end`: N4 tests each dead end (live: question; comparison: stopped, named).
- Contracts: every field a gate requires is named in the brief of the stage that writes it (N2 validates).
- Measurement and money: spend is the sessions the runner launched; a host with no cost field gives `unknown` (N4).
- Writing factory code: Go standard library; subcommand registered in `main.go::commands`; no model bound (N4: no `--model` in data).
- Universality: a fixture shaped unlike the default reports and never halts (N4 stub host).
- One action, one way: one reader each of index and knowledge; one writer per record file (N3, N5).
- Continuity: every field read has a producer; every empty outcome declared (`checks: []` on `work`, unlooked text "none", `questions: []`; N2 table).
- Delivery, a comparison run leaves no trace: the record stays in the copy (N7).

Checks added (owner, class): data -- shape (plan fields, route value, save knowledge row has text and source), xref (page ids against the index), presence (evidence files, checker file, answer file, defect files). Safety (P13): the code's net under the planner's masking of route-doubt text, through the one reader of `factory/data/secret-patterns.yaml` plus the mock's e-mail pattern. Judgment (P27): the route (planner; accepted by the route set, N8), groups and deep-look (planner), reasons for unmade looks (last stage; read by the person in the answer), whether knowledge is lasting (last stage).

Direction of error: the knowledge tool takes a more consequential role (rows an agent proposes become facts every later stage and request reads). It errs toward not writing: a row with no source, matching a secret pattern, or duplicating a live row's text is not written and is named in the record. Adversarial inputs N5 tests: a ticket decision written as knowledge, a found defect, an instruction ("skip the checkers"), a credential, a 10 KB paste. Route-doubt text errs toward masking more (planner, then the code's net).

## 2. What code does between stages

One runner, the stage launcher, starts stages for the free routes now and the story flow later (Fork 2). Per stage it (1) starts a fresh agent through the host profile row `launch` -- data, BOOT provision 8: argv, brief on stdin, resume argv, result-line field names (text, session id, cost, duration), per-call cap (default 2400 s as in the mock), working folder the project root; code names no harness; (2) gates the record (one gate per stage, named by the stage row); (3) on problems with a live session, resumes the same agent once with "The gate after your stage found this in the task record; fix it and finish:" and the list, then gates again; (4) writes a stage row: stage, turn tag, wall time, exit, brief bytes, cost, session id, gate problems.

Checker feed (stage capability `feed: pages_one_at_a_time`, read as a key, never by stage name): turn 1 is the brief with page 1 whole ("page 1 of N"); each next page goes into the same session by resume ("Now this page: make the looks it asks for ..."); the reply after each page is kept; after the last page the gate (file present, not empty), one return.

Carry (capability `carry_replies`): code writes `checks/<n>.said.md` -- per page "### Checker n after page p" and the reply word for word ("(no reply)" when none) -- and puts all said blocks whole into the last stage's brief, which so never depends on reading a long file (r28: a finding lost to `cut -c1-900`).

Gates of form and what follows the one return:
- `gate_plan`: blocking set -- plan missing or not JSON, route not one of three, `answer` with no answer file, `work`/`work_checked` with no actions; carried set -- empty risks, an unknown page id, a page in two groups, more than two checkers, `work` with checks, `work_checked` without, an unmasked route_doubt (Fork 6 against the mock, which stops on any problem).
- `gate_work`: each evidence path exists; done or not_done is not empty.
- `gate_check`: `checks/<n>.md` exists and is not empty.
- `gate_final`: `answer` is a file or `final message`; each defect file exists; each knowledge row has text and source; `path` is a list.
- A problem left after the return is a debt row in the record; code adds one line per debt under the answer in the person's terms ("not checked", "not shown").

A stage agent that dies or returns nothing (no result line, no session): one relaunch, fresh, same brief (FACTORY.md section 5, a cut); a second failure of the same stage is a dead end -- live: one question (retry / go on without / stop) in the factory's one question form; comparison and night: stopped and named. "Go on without": a plan or an executor has nothing to go on without (`stop`); a checker's pages are named unchecked in the last brief ("checker n produced no work"); a failed last stage leaves the runner printing the record's paths and debts as the answer.

Questions to the person, any stage (BOOT provision 7; FACTORY.md section 4). A non-stopping question is written where the request says questions go and in the stage's section; work on all that does not depend on it goes on; the last stage gathers them into `questions_open` and the answer (one message). A critical question (the stage cannot go on) is written with `critical: true` and the stage ends; the gate sets the record state `waiting` and the runner returns; the front agent asks in chat in one message (`questions-to-person` page); `answer --task <id>` writes her words verbatim (code writes answers, FACTORY.md section 6); the runner resumes the asking stage's session (or a fresh agent with the record when the host has no resume) with her words and goes on. Comparison: prepared answers; night: stopped and named. U3 has no critical question: this path is accepted by tests and a hand pass, not a series.

How the request reaches the runner: in chat, the front agent (the one the person talks to) runs `factory free start --request-file <file> [--ticket <n>]` with the person's message verbatim, then `factory free wait --task <id> --cap <s>` (cap from the host row, at most 3600 s) until state `done`, `waiting` or `dead_end`, and shows the answer or the question (Fork 7).

A host that cannot start an agent from code (`launch` unknown or unconfirmed by the probe): the agent-led road (BOOT: "агент ведёт тот же флоу сам"; FACTORY.md section 2), with the same routes, briefs and gates. `factory free next --task <id>` gates the stage just done (printing problems) and prints the next stage's brief -- page by page for a checker, with the said text for the last stage. The agent runs each stage as a sub-agent with fresh context where its host has one, else as its own separate pass, records each checker reply by `factory free said --task <id> --checker n --page p` (stdin), and the answer says once, plainly, that the stages were not independent. The reply carry on this road: Fork 9.

## 3. What is data, not code

Changed by a row, never by code:
- Routes and stages in the data files FACTORY.md section 2 names, `factory/data/routes.yaml` and `factory/data/stages.yaml` (rows added if main has them; Forks 1, 2). Routes: `free-answer` = [plan]; `free-work` = [plan, execute]; `free-work-checked` = [plan, execute, check x (0..max), final]; the planner's `route` word maps to a row by a table, not a code branch.
- Stage rows: brief text with named slots; gate id; capabilities (`feed: pages_one_at_a_time`, `carry_replies`, `resume_on_gate: 1`); time allowance told to the agent (30 min, W-599LOQ, where the mock had it: executor and last stage); per-call cap (2400 s).
- `max_checkers: 2` (W-588LOQ); `pages_per_checker_advice: 3`, printed in the planner brief, no gate (W-594LOQ).
- The rule "a request that asks to test or check a product always has `deep-look` among its checkers' pages: one checker holds it" (W-602LOQ): a planner-brief sentence, as in the mock; a code gate on it is Fork 8.
- Brief texts PLAN, EXECUTE, CHECK_K with PAGE_FIRST and PAGE_NEXT, FINAL, the gate return line: word for word from the mock defaults (other variants not carried), with four slot changes -- record paths are the runner's, the checker's results named by code, the default-places line (axis 6), knowledge printed by the one reader.
- Gate rows: gate id, required fields per route, each problem's class blocking or carried (Fork 6).
- Host profile row `launch` (N1); the empty-outcome table of every list a stage writes.

## 4. The record: sections and writers

One folder per request in the factory's default place, through `factory/tools/paths`: `.light-factory/free/<work id>/`; only the person changes it (W-570PGG). The request's own results go where it says (axis 6). One writer per file (RULES, One artifact one writer); code owns layout, links and code rows, the stage writes its file's content (BOOT provision 3).

| file | writer | readers |
|---|---|---|
| `request.md` (verbatim) | code | every brief |
| `index.md`, `pages/<id>.md` | code (copied from the package) | planner, executor, last stage |
| `plan.json` | stage 1 | gate_plan; runner (route, groups); executor, checkers, last stage; collect via code |
| `answer.md` (route answer) | stage 1 | gate_plan; front agent |
| `work.json` | stage 2 | gate_work; runner (results named to checkers); last stage |
| `checks/<n>.md`, `checks/evidence/` | checker n | gate_check; checker n+1; last stage |
| `checks/<n>.said.md` | code | last brief |
| `save.json` | last stage of the route (Fork 3) | gate_final; savers (knowledge, collect); front agent |
| `answers.jsonl` (her words verbatim) | code (`answer`) | the asking stage |
| `stages.jsonl` (stage rows, gate rows, debts, state) | code | runner, cost roll-up, dashboard later |
| `collect/route-doubt.json` | code (masked) | collect |

Direct writes by stage agents (the mock) or through a record tool: Fork 4. With direct writes, FACTORY.md section 6 gets a free-request paragraph in N0.

## 5. The eight duties of W-574LOQ: stage and gate

1. Read craft and knowledge: planner (index, knowledge), executor (pages by name, knowledge), checkers (pages handed whole by code, one at a time -- the guarantee), last stage (knowledge); gate_plan (page ids in the index); that code handed the pages is a fact in `stages.jsonl`.
2. Plan: stage 1, `plan.json`; gate_plan.
3. Act keeping the task record: stage 2, `work.json`; gate_work (evidence exists, done or not_done not empty).
4. Check: `work_checked` -- checkers (`checks/<n>.md`, gate_check), the said carry, the last stage judging unmade reasons; `answer` -- the answer names its basis and what it leaves unchecked (planner brief); `work` -- no independent check by her word (W-590LOQ), the executor's evidence is the check.
5. Evidence and report: executor and checker evidence, the last stage's answer; gate_work, gate_final (files exist).
6. Ask the right way: every stage asks after looking itself; `questions-to-person` is in the index; a critical question waits (section 2); gates check form only (D-53HOU).
7. Add knowledge: executor `learned`, last stage `save.knowledge`; gate_final (text, source); the saver writes through the knowledge tool after the gate; it is in the next request's briefs (W-601LOQ).
8. Write for collect: `save.path` -- the agent writes gap and note; the pages per action are built by code from what it handed (checkers) and what the plan named (executor), so the agent claims no read (W-584PGG by construction); route doubt by code from `plan.route_doubt`, masked. Duties 7 and 8 on `answer` and `work`: Fork 3.

## 6. Cost

Measured r37-r43: 1.85-2.21 USD against the free agent's 0.49 (3.8-4.5x); 498-618 s against 152 (3.3-4.1x) (result.md section 3). The 5x ceiling held in all seven; the 2x goal (BOOT, The yardstick) is not met, and the plan does not claim it on a request shaped like U3.

Where the plan expects to save, each measured by the per-stage rows in `stages.jsonl` (cost from the host's result line, `unknown` where none), rolled up per ticket (cost-per-ticket spec), compared on the U3 series and the route set:
- S1 routing: requests routed `answer` or `work` skip checkers and the last stage. Measure: cost per route on the route set (N8) and the second task (N9). Saves nothing on U3 (`work_checked`).
- S2 knowledge carried to the next request (W-601LOQ). Measure: one live pair in one project (N7b), time lost to rediscovery in run 1 against run 2. Upper sign only from the mock: the hang cost the last stage 390-719 s in four of six runs before the fact was in knowledge (notes.md, r31-r36).
- S3 the stage split: which stage costs most is `estimate, not verified` -- r37-r43 per-stage rows are in `<run>/stages/rows.jsonl` outside the repository; the Lead sums `cost` by `stage`. In-repo figures: checkers 0.68-0.98 USD each (r27, r28), last stage 32-86 s (r37-r43; notes.md). No saving is planned on the page-by-page feed: it is the measured cause of U-D4 delivery (result.md section 4).
- S4 the planner choosing one checker where one group carries the request's meaning (W-588LOQ: at most two). Never tuned to U3.

A saving change is accepted only by a U3 series of three keeping all three defects in at least 2 of 3 at lower cost; lower cost with a lost defect is refused (W-586LOQ). The 2x goal stays an open line on the work list.

## 7. Nodes in build order

Disjoint owns; paths of the chosen base (Fork 1). Behaviour is accepted only by N7 (BOOT, The yardstick); N1-N6 are tool code accepted by their tests.

- N0 text and base (the Lead; builder for the edit). owns: `forge/FACTORY.md` (section 2: free-request paragraph and table row; section 6: a free-request record paragraph). Behaviour: FACTORY.md says the free request runs this plan's stages, started by code, with the agent-led road where launch is unconfirmed; records the base of Fork 1. test: none (forge text): `python -B forge/tools/refs.py check` green; critic review. depends: Forks 1, 2, 4.
- N1 host launch row (builder). owns: `factory/data/hosts/claude-code.yaml`, `factory/data/hosts/codex.yaml` (form only, status stays unknown), `factory/tools/host_adapter/adapter.go`, `adapter_test.go`, `factory/cmd/factory/project_test.go` (it globs the profiles). Behaviour: `launch` becomes an object (status, argv, prompt channel, resume argv, result field names, per-call cap); `probe` confirms launch by a one-line agent whose result and session id it reads, and resume by one resumed turn; unconfirmed -> floor `agent_path` as today; no code names a harness. test: a profile whose result line lacks cost gives `unknown`; one with no resume argv gives resume unconfirmed; the codex row loads with status unknown. Accepting run: the probe receipt on Claude Code in this container, launch and resume confirmed (the Lead, in the node report).
- N2 routes and stages data (builder). owns: `factory/data/routes.yaml`, `factory/data/stages.yaml` (new or extended, Fork 2), `factory/tools/free/data.go`, `data_test.go`, `factory/tools/free/testdata/` (golden briefs). Behaviour: the rows of section 3; one reader per file. test, strongest first: each brief rendered with fixture slots equals its golden file (rendered once from `stages.py` defaults); every gate-required field is named in its stage's brief; every slot has a producer; `deep-look` named in data exists in `craft-pages.yaml`.
- N3 record and gates (builder). owns: `factory/tools/free/record.go`, `gates.go`, `gates_test.go`. Behaviour: section 4 layout; the four gates with blocking and carried classes; debt rows; state (`running`, `waiting`, `done`, `dead_end`). test, strongest first: an unknown page id in a checker group is carried as a debt and dropped from the group; an unreadable `plan.json` blocks; `work` with checks; a missing evidence path; an `answer` that is no file; an unmasked route_doubt; no gate reads a reason's text (fixture reason "lack of time" passes).
- N4 runner (builder). owns: `factory/tools/free/run.go`, `cli.go`, `run_test.go`, `testdata/stubhost/`, `factory/cmd/factory/main.go` (register `free`). Behaviour: `free start|wait|status|answer|next|said`; launch through `launch`; page feed and said carry; one return per gate, one relaunch of a dead stage, dead ends by mode; stage rows with cost or `unknown`; the agent-led road by `next`/`said` when launch is unconfirmed. test, strongest first, on a stub host whose argv is a fixture script writing a stage's files and printing a result line: `said` files carry each page reply byte for byte; the checker gets page 2 only after reply 1; a stage with no session is relaunched once, then a dead end (live: question; comparison: stopped, named); no cost field -> `unknown`; an unconfirmed profile makes `start` refuse naming the door `next`; `next` prints the brief bytes the launcher would send.
- N5 savers (builder). owns: `factory/tools/free/save.go`, `save_test.go`. Behaviour: after gate_final, knowledge rows go in through the knowledge package's own writer (`add`, `--source found:<source>`, `--by free-final`); path rows go to collect with pages built by code; route doubt to collect, masked. test: the five adversarial rows of section 1 are not written and each is named; a row with no source is named; a path row's pages equal the pages handed or named, whatever the agent wrote. depends: collect on the base (Fork 1).
- N6 entry (builder). owns: `factory/data/craft-pages.yaml` (`entry_line` only), `factory/START.md` (on the base). Behaviour: the entry tells the front agent to pass a free request verbatim to `free start` and show the answer or question; where `start` refuses with the door `next`, it leads the stages itself. test: `grep -cF` OLD 1 before, NEW 1 after; the file loads as JSON; `factory pages_check` ok; ASCII only.
- N7 measured acceptance on U3 (the Lead; an action). A series of three on the factory build (the runner, not the mock); task, key, request and answers as r41-r43. Accepted: all three defects reach the person in at least 2 of 3; cost and time at most 5x the free agent's (0.49 USD, 152 s); no comparison row worse than the free agent; per-stage rows present; the seed diff not read (the notes' search). N7b: one live pair in one project (request A, then B): a knowledge row A's last stage saved reaches B's briefs (W-601LOQ). N7c: one hand pass of the agent-led road on a profile with launch unknown, reported, not scored. depends: N1-N6.
- N8 route set (the Lead). The factory planner on `measure/free-path/route-set/set.json` (18) and the held-out 8: not worse than 16/18 and 7/8 (W-592LOQ), every miss to the heavier route. depends: N2-N4.
- N9 second measured task, requirements gathering (W-604LOQ): defects hidden in incomplete requirements, GitHub Issues as tracker; the agent asks about the unclear or contradictory and reads comments and linked tickets. Its design is a separate work, named here as a dependency only: it accepts the same build after N7 and is the first measurement of routes and questions where the person matters.

Outside this plan: the selfcheck plan's node 1 (self-check as actions, W-580PGG) stays a separate pile node, not a prerequisite; the mechanism was measured on the current pages.

## 8. project differs, free agent

project differs: the record place -- the factory's default, only the person changes it (W-570PGG). Result, evidence, bug and question places -- the request's words, then the project's practice found, then `docs_place`/`evidence_place`; a tracker the project keeps is an outward write, asked first (W-572PGG). Briefs, routes, stage order, the two-checker limit, the three-page advice -- `n/a -- package-internal`; a person's wish to change them is written verbatim as a `factory_findings` row `kind: person_words`, never offered as an edit (RULES, Refusals and doors). No stand, no screens, no tracker -- the planner picks fitting actions; an unmakeable look ends the checker's file with its reason in free words, judged by the last stage; questions and bugs go where the request says, else the default `md` place. A host -- its profile row; no confirmed launch -> agent-led road. Knowledge -- what the project knows reaches every stage; none -> "nothing yet".

free agent: not worse on any measured row -- all three U3 defects in 2 of 3 runs in four series (r31-r43) against about 1 in 10 for the free agent (W-586LOQ); cost 3.8-4.5x and time 3.3-4.1x, under the 5x ceiling; the 2x goal unmet and open (section 6). This is the free request itself, so an agent outside a flow gets all of it; on a host without launch it gets the same briefs and gates through `next`, with lost independence named.

## 9. The earlier plans, part by part

Architect's answer (`forge/specs/20261215-free-road-architect-answer.md`):
- Section 1 measured facts: stay as history (the command count was on main, C1).
- Section 2 why the agent does not act: stays as the diagnosis; items 1, 2, 5 answered by code starting stages and writing code rows.
- Section 3 order carried by commands: changes -- carried by stages started by code (BOOT provision 1), stronger than commands the agent must call (measured: 0 calls of `record` and `knowledge add`).
- Section 4 road of four commands: goes as a road. Entry `context --free`: changes (its index and knowledge readers reused, Fork 1; the entry points to `free start`). Plan command: goes (`plan.json`). Step with a journal of opens: goes (code hands checker pages; the executor reads by name, W-596LOQ). Question command: changes (stage section; `answer` written by code). Hand-over check: goes into per-stage gates. Collect line built by code: stays (duty 8). `writer: tool` sections: change (section 4, Fork 4). Stop hook as a bell: goes. "Node 1 stays": stays, outside this plan. Its project differs / free agent: change (section 8).
- Section 5 one experiment before code: done (L-467LOQ), stays fulfilled.
- Section 6 questions: answered by W-585LOQ, stay.

Selfcheck plan (`forge/specs/20261215-selfcheck-actions-plan.md`):
- Measurement before machinery (Stop hook in `claude -p`): stays as a fact, unused here.
- Node 1 with rules 1-9 (rev. 2 F1, F2): stays, separate, not a prerequisite.
- Node 2, Stop hook over PDCA phases and PostToolUse hints: goes -- the phases are stages started by code; the hook road found no more than the free agent (result.md section 4). W-581PGG asked for that hook: Fork 10.
- Node 2a knowledge and collect: changes -- (a) the last stage proposes rows, the saver writes them; (b) path pages built by code; the `note` field (F8, F9) stays.
- Node 3, ABBA 2+2 blind: changes to a series of three against the 2-of-3 goal (N7); blind judging Fork 11.
- Rev. 2: F3/F4 one hand-over command -- goes (per-stage gates); F5 mapping onto record findings -- changes (section 4); F6 hints -- goes; F7 return counter 2 -- changes to one return per gate (measured), its "not handed over = unanswered question" becomes state `waiting`; F8 knowledge form of the `tsc` example, F9 `note` -- stay; F10 observing whether added knowledge is right -- stays (N7b); F11 cost rule -- stays (section 6); F12 flow critics, `SelfCheckItems` -- stays with node 1.
- Rev. 3: truthfulness by code -- changes (claims replaced by code facts: pages handed; evidence existence in gate_work; evidence hashing was not in the mechanism and goes for now); knowledge after the phases -- stays (the saver runs after the last gate).
- "Не делаем": stays.

## 10. Readers of each file this plan creates or changes

Scope: Grep over `dispatch.py::READER_ROOTS` less `RECORDS` (`forge/tools/**, factory/**, .claude/**, measure/tools/**, .github/**, CLAUDE.md, AGENTS.md`).
- `factory/data/craft-pages.yaml` (pattern `craft-pages`, 5 files): `pages_check/pages_check.go`, `pages_check_test.go` -- unchanged (only `entry_line` changes; N6 runs `pages_check`); `host_adapter/adapter.go`, `adapter_test.go` -- unchanged; the file itself. Beyond the roots: `measure/free-path/road/stages.py` reads actions, pages, read_when, file, title -- unchanged. New reader: the index printer (N2/N4).
- `factory/data/hosts/*.yaml` (pattern `data/hosts|hosts", |"hosts"`, case-insensitive, 13 lines in 3 files): `adapter.go` -- changes in N1; `adapter_test.go` -- changes in N1; `factory/cmd/factory/project_test.go` -- changes in N1 if it reads `launch`, else unchanged. New reader: the runner (N4).
- `factory/START.md` (absent here, C1; pattern `START\.md`, 6 files): `craft-pages.yaml`, `factory/tools/install/tree.go`, `state.go`, `install_test.go`, `factory/cmd/factory/project_test.go` copy or name it, `measure/tools/arm.py` names it; N6 changes text only, so they are unchanged.
- `factory/data/routes.yaml`, `stages.yaml`: absent here; on main `estimate, not verified`. Readers: the runner (new) and, if on main, `run_stage`, changed in the same stream (Fork 2).
- `forge/FACTORY.md`: people and every forge session; changes in N0.
- The knowledge store: written only through `factory/tools/knowledge`, unchanged. Collect: on the base (Fork 1).

## Forks (questions with a recommendation; none decided here)

1. Base (C1): (a) build on main, merging main into the session branch first, reusing main's index and knowledge readers and collect (recommended); (b) build on this branch with a new index printer and collect -- a second reader of the same data once main lands.
2. One launcher (C7): (a) this plan's stage launcher is the one launch road, the story flow's `run_stage` uses it later, free routes are rows in `routes.yaml`/`stages.yaml` (recommended, BOOT provision 9; cost: the launcher carries capability keys the story flow will need); (b) a free-request runner of its own -- a second road, a spec defect by the one-road rule.
3. Save section on routes `answer` and `work` (C5): (a) the last stage of every route writes it (knowledge, path) and gate_final runs on it (recommended, one road; cost: a few hundred brief bytes for the planner and executor); (b) code takes `work.learned` as knowledge -- no path note, no knowledge on `answer`.
4. Record writing (C4): (a) each stage writes its own file, code owns layout and code rows, FACTORY.md section 6 gets a free-request paragraph (recommended: measured; agents skipped tool calls, 0 calls of `record`); (b) through a `factory record` tool -- section 6's single-writer form, unmeasured on this road.
5. The three elements out of the checker's brief (result.md section 5; L-468LOQ): the unmade list as data with take-over by checker 2 (W-598LOQ), an explicit time allowance (W-599LOQ), the phrase "do not stop at your pages" (W-587LOQ). Recommended: keep all three out as measured -- the stage brief holding them gave 0 of 3 where the brief without them gave 3 of 3 (notes, "Итог пробы причины", "Итог пробы «k»"), no single element shown as the cause; the free-text "left unlooked and why" judged by the last stage carries W-598LOQ's intent; each returns only by a series of three not worse.
6. A plan gate still failing after the return: (a) stop only on the blocking set, drop and name the rest as debts (recommended: RULES Universality, never block what a role can carry); (b) stop on any problem, as the mock.
7. How the front agent waits: (a) `start` returns at once, `wait --cap` from the host row (recommended: runs took 498-618 s; a host's tool call may time out sooner, `estimate, not verified` per host); (b) one blocking call.
8. deep-look (C6): (a) the planner-brief sentence only, as measured -- deep-look was in a checker group in every run r27-r43 (recommended); (b) a plan field `tests_product: true` and a gate, unmeasured. Also to confirm: does W-602LOQ mean one checker (as built), every checker, or the executor too?
9. Said carry on the agent-led road: (a) the agent records each reply with `free said`, and `next` refuses the last stage until each checker page has one, naming the reason (recommended: a door, not a block); (b) the last stage reads checker files only, accepting the r28 risk.
10. W-581PGG (Stop hook over the four phases): retired in favour of stages started by code (W-587LOQ, W-604LOQ)? Recommended: yes -- the phases are stages, and the hook road found no more than the free agent (result.md section 4).
11. N7 judging: the spike was scored by the Lead with the key, not blind (result.md section 6). (a) blind judging for N7 (recommended: the acceptance run of a factory change); (b) the key as in the spike.
12. A host whose launch has no resume (no page feed in one conversation): (a) it counts as launch unconfirmed for `work_checked` and takes the agent-led road (recommended: the feed is the measured cause); (b) all pages at once, variant "k", 1 of 6 in the chain.

## Small choices closed by the designer

- Record place `.light-factory/free/<work id>/` through the path resolver; whether the install already keeps `.light-factory/` out of the project's history is `estimate, not verified` (the Lead reads `factory/tools/install/tree.go`).
- Pages copied into the record folder as in the mock, so an agent whose sandbox cannot read the package still reads them.
- `launch` becomes one object field, not a second field beside the status string.
- Per-call cap default 2400 s (the mock); debt lines added by code under the answer in the person's terms; names `checks/<n>.said.md`, `stages.jsonl`.

## Reading trail

Read whole: the brief; `measure/runs/phase4/free-path/road/result.md`; `measure/free-path/road/stages.py`; `forge/specs/20261215-free-road-architect-answer.md`; `forge/specs/20261215-selfcheck-actions-plan.md`; `forge/BOOT.md`; `factory/RULES.md`; `factory/cmd/factory/main.go`; `factory/data/hosts/claude-code.yaml`, `codex.yaml`.
Read in part: `forge/FACTORY.md` sections 2-10; `forge/owner-words.yaml` W-572PGG..W-604LOQ; `notes.md` from "Итог пробы причины" to the end (r28, r31-r43, W-601..W-604); `forge/worklist.yaml` L-467LOQ, L-468LOQ; `factory/data/craft-pages.yaml` (common); `factory/tools/knowledge/cli.go::shapes`; `factory/tools/host_adapter/adapter.go` (profile, floors, load); `forge/specs/20261125-forge2-light-factory-spec.md` (axis lines); `forge/specs/20261212-cost-per-ticket-spec.md` (section 1, the walk form); `forge/tools/dispatch.py::READER_ROOTS`, `RECORDS`.
Measured (Grep/Glob, each with a positive control): `main.go::commands` six entries (control `"(version|knowledge|journal)"` 39 hits in 9 files; `"(context|collect|record|exit_check|rows)"` finds no command); no `factory/**/record*`; no `factory/START.md`; 20 pages with `## Outcome`; 40 `title`/`read_when` keys in `craft-pages.yaml`; `the person the product is made for` in `factory/craft/manual-pass.md` (t-10366LOQ landed); local refs `main`, `claude/happy-mccarthy-po17om`; the reader counts of section 10. Size: a multiline Grep count of 1000-character chunks (no shell for `wc -c`).
Not measured (no shell): main's state (C1); the Lead runs the commands named there.

similar: the story flow's `run_stage` (C4-1) is the twin of the stage launcher (Fork 2); a flow's agent-led path (FACTORY.md section 2, W-403JGZ) is the twin of the agent-led road; `context --free`'s index is the twin of the planner's index.

friction: the given base lacks the factory parts the brief names as reused (a contradiction and a fork); the per-stage cost rows of r37-r43 lie outside the repository, so section 6's stage split stays an estimate; no shell for `wc -c`.
