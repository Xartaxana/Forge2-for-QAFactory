# Free stages plan: brief 5 -- rulings on part B's questions and the amendment (part C)

Architect's brief, 16.12.2026. Parts: A = `forge/specs/20261216-free-stages-plan.md` (rev. 7, accepted); B = `forge/specs/20261216-free-stages-plan-nodes.md` (drafted, not reviewed). Part A has 118 bytes of room and part B 1,080, so the owner's three later changes go into a new file, part C: `forge/specs/20261216-free-stages-plan-amend.md`. Part C is read after A and B and overrides the passages it names by their keys (section, card id, question id); it does not restate what it does not change. Everything in part C is `new, unmeasured` unless a line says otherwise.

## 1. Rulings on part B's questions

Q1 rec taken (`part_<name>` rows of `assignments.yaml`). Q2 rec taken (the `lines` order is a pinned contract). Q3 rec taken (series squash through NX). Q4 rec taken. Q5 rec taken, with one sentence added to card NC: masking firm names, people's names and other personal data in a doubt row is the planner's work, said in its brief (W-593LOQ); the regexp is only a backstop for an e-mail the planner left in. Q7, Q8, Q9, Q10 recs taken. Q6 is replaced by section 4 below.

Part B is not rewritten for these: each card already runs on the recommendation. Part C carries the one NC sentence and the Q6 replacement.

## 2. A blocking question is asked at once (W-611LOQ)

The owner's words: "Про вопросы правило всегда одно и то же. Что не блокируется идёт дальше. Блокирующий вопрос задаётся сразу, не ждёт итогов". They replace part A section 2 "Questions" ("in this build a question never stops the request") and make node NQ a build node. No measurement is owed for it ("замерять не надо").

Rulings (the designer drafts on them; a point it cannot hold is returned as a question with a recommendation):

1. One rule for every stage and both roads, the craft page's own (`factory/craft/questions-to-person.md`: written at once, independent work goes on, what rests on the answer is marked). New in the launcher: a question that something rests on reaches the person when it is written, not with the final summary.
2. A stage writes such a question through one command (working name `factory free ask --task <id> --blocks "<what rests on it>" --file <question file>`), so code sees it without parsing a role's file. `--blocks` empty is refused. The question's text and form stay the role's (the page), never checked by code. A question nothing rests on is handled as measured: in the stage's file, carried to the last stage, shown at the end.
3. `factory free wait` returns at once with state `question` and the question word for word when an unanswered blocking question exists, also while the stage is still running. Several open ones come as one numbered list. The entry agent shows them to the person verbatim and passes each reply with `factory free said` (reply verbatim, source person, BOOT provision 7).
4. The asking stage goes on with everything that does not rest on the answer and ends. The answer goes to the asking stage, word for word: by a resume of its session when the profile has `resume_argv`, else by a fresh launch of the same stage with its brief, its earlier reply and the question with the answer.
5. A stage that ended with an unanswered blocking question: the next stage is not started (every later stage rests on this one's result); state `waiting`; the runner may exit and `said` starts it again. When the answer comes the asking stage finishes what was marked, then its gate, then the chain goes on.
6. Unattended modes (a measuring run, a run the person said to continue without her, `free resume --choice without` of Q10): a question never stops; what rests on it is marked not done with the question as the reason and carried to the last stage. This is the measured behaviour, so series N7 runs in it and stays valid.
7. The agent-led road: `next` prints the same ask line in each brief; `ask` there prints "show this to the person now, word for word, and pass the reply with `said`"; the leading agent goes on with the unblocked work.
8. Edges to decide in the cards, each with its invariant and a test: an answer to an unknown question number; an empty answer; an answer over 1 MiB; an answer after `done` (kept, named, not acted on; the door is a new request); two questions from one stage; a question from a checker and from the last stage; a stage killed by its wall cap with a question open; time spent in `waiting` is not stage time; `wait --cap` over a `waiting` run prints `waiting`; a gate return and a question open at the same exit.

Part B passages this changes (name each in part C): N4a edges "questions never stop"; N4b build and its test "state never `waiting`"; N4c; R1 briefs (the ask line is new brief text: say where it lives in data and that the golden test against the mock pins the briefs less that one line); NG if a gate reads the question state; N0 (FACTORY.md sections 4, 5); the `nodes owe:` row of NQ.

## 3. Project knowledge by area (L-474LOQ)

The owner's question: what if knowledge grows over years, or the project has several weakly related areas. Today code hands every stage all knowledge (measured on the stand, whose store has no area).

Rulings:

1. The store already carries areas (W-520PKP; `factory/tools/knowledge`, the `--area` flags; FACTORY.md section 7 "Области проекта"). The plan gains `areas`: the planner names the request's areas from an area index code gives it (per area: name, live entries, bytes; plus all common knowledge whole). A store with no area gives no index and behaves exactly as measured, so W-586LOQ's series stay valid.
2. Every later stage is handed common knowledge plus the plan's areas, through the one reader, and one line naming the other areas with the command that reads one: a stage is free to read more (context never limits the role).
3. T1 (`plan_form`): an area name outside the store's list is a return naming the valid ones. Direction of error is toward more knowledge: a plan still wrong after the one return is handed ALL knowledge, named in `stages.jsonl`.
4. `areas` empty on a store that has areas is legal (common only); the front line printed to the person names the areas the plan took, so she can correct it.
5. Key values (`launch_tool_config`, commands): the designer returns the rule for a plan with two areas whose values differ as a question with a recommendation; my lean: the runner's own keys take the area value only when the plan names exactly one area, else the common one, and a brief shows both values labelled.
6. The last stage's `save.knowledge` row may name one of the plan's areas; absent = common; an area the store does not have is not written and is named (areas are created only at onboarding with the person, W-520PKP).
7. Not solved here and said so in part C: growth inside one area. Brief bytes per stage are already measured (part A C6); no ceiling is added.

Part B passages this changes: R1 (plan field, T1 check, planner brief slot), NL (`knowledge.Get` and the index reader), N4a (what each brief is handed), NS (the saver's area), N0 (FACTORY.md section 7), N8 (the route set may carry an area column only if the designer shows it costs no new runs).

## 4. Starting agents from code on Claude Code (replaces Q6)

Fact: after parts A and B both shipped profiles keep `launch` `unknown`, so no user's machine ever runs the measured road; every result behind W-586LOQ was measured with code starting the stages. FACTORY.md section 8 item 3 already says how a launch is confirmed: by the probe on the user's machine ("Профиль принимается пробой"), and `host_adapter probe` exists.

Rulings (the owner's word on the rights is still owed; the card is drafted on the recommendation and marked `waits-owner`):

1. A new node NP, after NL: the Claude Code profile's launch object is filled (argv, `resume_argv`, result field names) from the measured command line (facts below); the shipped status stays `unknown` and `launch.Confirmed` becomes true only through the probe's receipt on that machine (one hello launch, its cost named), bound to the profile and the host version as section 8 says.
2. Rights: a launched agent cannot ask for a permission, so its tools are granted before the first launch, once, by the person (FACTORY.md section 8, the yellow zone): the probe or the first `free start` asks in plain words, the answer is a person-sourced key, and without it the request goes the agent-led road. The tools come from the `launches.yaml` row, mapped to argv by the profile; no harness word in code.
3. The designer reads `forge/specs/20261212-light-security-acceptance.md` for the scenarios a launch touches and names each one NP must pass or leave to a later node.
4. Measuring arms then confirm through the probe (no unmerged commit); N7 runs on the shipped road.
5. Codex: no measured launch; its profile stays `unknown`, said in the card.

## 5. Form of part C

Sections: what changes in part A (by key, one line each: old sentence's key -> new rule); changed cards (a delta per card: build, tests, edges; never the whole card again); new cards NQ, NK (knowledge by area) and NP in part B's card form with `estimate:`, `project differs:`, `free agent:`; the new build order; the new `nodes owe:` rows; readers of each newly touched file; questions with recommendations; reading trail. Cap 40,000 bytes; past it, hand back `decomposable:`.

## Facts

- part A size | `wc -c forge/specs/20261216-free-stages-plan.md` | 39882
- part B size | `wc -c forge/specs/20261216-free-stages-plan-nodes.md` | 38920
- the craft rule | `grep -n "never holds the work" factory/craft/questions-to-person.md` | 8:- A question never holds the work: it is written at once, independent work goes on, and what rests on the answer is marked until she answers. In an unattended run the question is carried to the repo(rt)
- area flags exist | `grep -c '"--area"' factory/tools/knowledge/cli.go` | 8
- the store prints its areas | `grep -n "func areaLine" factory/tools/knowledge/knowledge.go` | 444:func areaLine(areas map[string]bool) string {
- the stand's knowledge has no area | `grep -c '"area"' measure/free-path/road/knowledge.json` | 0
- both profiles | `grep -n '"launch"' factory/data/hosts/claude-code.yaml factory/data/hosts/codex.yaml` | 11:  "launch": "unknown: safe isolated launch not configured", (both files)
- the probe exists | `grep -n "const Usage" factory/tools/host_adapter/adapter.go` | 27:const Usage = "host_adapter list | probe [--profile <id>] | probe_state | register --print [--profile <id>]"
- the measured command line | key `harness` of `/home/user/mybooks-runs/p4-stages/free/prepare.json` | ['claude', '-p', '--output-format', 'stream-json', '--verbose', '--strict-mcp-config', '--permission-mode', 'acceptEdits', '--allowedTools', 'Bash', 'Edit', 'Write', 'mcp__playwright', '--disallowedTools', 'Bash(git push:*)']
- what the mock adds per launch | `measure/free-path/road/stages.py::Runner` | `--model`, `--mcp-config`, and `--resume <session>` on a later turn; drops `--settings` and any `.json` argument
