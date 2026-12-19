# Free stages plan: brief 5 -- rulings on part B's questions and the amendment (part C)

Architect's brief, 16.12.2026. Parts: A = `forge/specs/20261216-free-stages-plan.md` (rev. 7, accepted); B = `forge/specs/20261216-free-stages-plan-nodes.md` (drafted, not reviewed). Part A has 118 bytes of room and part B 1,080, so the owner's later changes go into a new file, part C: `forge/specs/20261216-free-stages-plan-amend.md`. Part C is read after A and B and overrides the passages it names by their keys (section, card id, question id); it does not restate what it does not change. Everything in part C is `new, unmeasured` unless a line says otherwise.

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

## 3. Project knowledge chosen by the planner (L-474LOQ, W-615LOQ)

Rewritten 16.12.2026 after the owner's word W-615LOQ, which replaces the area-based rulings of this section's first version: "планировщик называет области запроса, код выдаёт агентам общее знание и знание этих областей - это решает только случай когда у проекта несколько областей. Но вот например запрос про требования вообще не нуждается в энвайроментах, зачем знания о них агенту. Планировщик должен выбирать какие знания нужны и они должны поступать исполнителю и проверяющим вместе с ссылкой на все знания (сходят если им чего-то не хватит)". Today code hands every stage all knowledge (measured on the stand).

Rulings:

1. The planner is handed a knowledge INDEX, not the texts: one line per live row -- id, key (when it is a key value), area (when it has one), the row's first line cut to a fixed length, bytes. It may read any row whole by the store's command. The plan gains `knowledge`: the list of row ids the executor and the checkers need for THIS request (may be empty). No `areas` field: an area is a column of the index.
2. The executor and every checker are handed the chosen rows whole, through the one reader, plus one fixed line: where all project knowledge is and the command that lists and reads it, to use when something is missing. The last stage gets the same; it writes knowledge, so the card says how it avoids a duplicate of a row it was not handed.
3. Always handed whatever the planner chose: rows that bound what an agent may do -- the person-sourced rights keys (`access_scope`, `verified_targets`, `raise_permission`; the full set is the `source_must_be: person` rows of `factory/data/knowledge-keys.yaml`) -- and the runner's own keys. Whether another class must be always-on is returned as a question with a recommendation.
4. T1 (`plan_form`): an id not in the store is a return naming it; after the one return an unknown id is dropped and named in `stages.jsonl`, the rest is handed (the pointer keeps everything reachable).
5. This changes the measured mechanism, so it is `new, unmeasured` on U3 too: N7 runs with it, and card NK names one pre-check the coordinator runs before the build -- a U3 series of three on the mock with selection added to `stages.py` -- with its pass line (all three defects in 2 of 3, W-586LOQ). A store whose index is empty behaves as measured.
6. The last stage's `save.knowledge` row may name an area the store already has; absent = common; an unknown area is not written and is named (areas are created only at onboarding with the person, W-520PKP).
7. Growth of the store is bounded for a stage by the planner's choice; the index itself grows by one line per row; no ceiling is added; brief bytes per stage stay measured (part A C6).

Part B passages this changes: R1 (plan field, T1 check, planner brief slot and the fixed pointer line as data), NL (`knowledge.Get` and the index reader), N4a (what each brief is handed), NS (the saver's area and duplicate check), N0 (FACTORY.md section 7), N7 (runs with selection).

## 3a. Owner's later words (16.12.2026)

- W-614LOQ, fork G decided: "Один проверяющий на требованиях это нормально. Совсем без проверяющих не стоит, требования это основа и очень важная часть". The planner's brief says a request whose result is requirements gets one checker, never none and not two; cost above 5x on such requests is accepted by this word. Measured beside it: with `--max-checks 0` the planner still chose route `work_checked` in 2 runs of 2 and its gate refused the plan (`/home/user/mybooks-runs/p7-stages`, `p8-stages`, key `route` of `.task/plan.json`).
- W-615LOQ: section 3 above.

## 4. Starting agents from code on Claude Code (replaces Q6)

Fact: after parts A and B both shipped profiles keep `launch` `unknown`, so no user's machine ever runs the measured road; every result behind W-586LOQ was measured with code starting the stages. FACTORY.md section 8 item 3 already says how a launch is confirmed: by the probe on the user's machine ("Профиль принимается пробой"), and `host_adapter probe` exists.

Rulings (the owner's word on the rights is still owed; the card is drafted on the recommendation and marked `waits-owner`):

1. A new node NP, after NL: the Claude Code profile's launch object is filled (argv, `resume_argv`, result field names) from the measured command line (facts below); the shipped status stays `unknown` and `launch.Confirmed` becomes true only through the probe's receipt on that machine (one hello launch, its cost named), bound to the profile and the host version as section 8 says.
2. Rights: a launched agent cannot ask for a permission, so its tools are granted before the first launch, once, by the person (FACTORY.md section 8, the yellow zone): the probe or the first `free start` asks in plain words, the answer is a person-sourced key, and without it the request goes the agent-led road. The tools come from the `launches.yaml` row, mapped to argv by the profile; no harness word in code.
3. The designer reads `forge/specs/20261212-light-security-acceptance.md` for the scenarios a launch touches and names each one NP must pass or leave to a later node.
4. Measuring arms then confirm through the probe (no unmerged commit); N7 runs on the shipped road.
5. Codex: no measured launch; its profile stays `unknown`, said in the card.

## 5. Form of part C

Sections: what changes in part A (by key, one line each: old sentence's key -> new rule); changed cards (a delta per card: build, tests, edges; never the whole card again); new cards NQ, NK (knowledge chosen by the planner) and NP in part B's card form with `estimate:`, `project differs:`, `free agent:`; the new build order; the new `nodes owe:` rows; readers of each newly touched file; questions with recommendations; reading trail. Cap 40,000 bytes; past it, hand back `decomposable:`.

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

## 6. Launch decided and the agent-led experiment (W-616LOQ)

The owner's word: "Включи запуск кодом и проверь экспериментом будет ли агент вести этапы правильно если кодом нельзя". Section 4's card NP no longer waits. The experiment (work-list record L-473LOQ, node N7e of part C), designed by the Architect:

- a mock `next` over the briefs and gates of `measure/free-path/road/stages.py`; one agent leads the stages itself, no code starts them, no hook;
- task U3, a series of three; read: (1) every stage and gate passed in order to the end; (2) each stage's record files exist; (3) the three defects against W-586LOQ; (4) cost and time against the code-started chain;
- if the goal is missed, a second arm: the leading agent hands each stage's brief to a subagent of the host;
- it runs before card N4c is built; an agent that does not keep the stages goes back to the owner before N4c.

## 7. State for the Lead (16.12.2026 evening)

- Part A accepted (t-10369LOQ). Part B drafted, not reviewed. Part C is being drafted by designer t-10372LOQ from this brief.
- Next, in order: accept part C against this brief (form, edges, forks returned); one critic over parts B and C (a plan with a schema change); the fix round; builders by part B's build order as part C changes it; N7e; the measuring nodes.
- Running when this was written: the U3 series r51-r53 with `ROAD_KNOWLEDGE_MODE=chosen` (the pre-check of section 3 ruling 5); score as the earlier series and write it into `measure/runs/phase4/free-path/road/notes.md`; check the transcripts for reads of the product copy's git history (L-472LOQ).

## 8. Rulings on part C's questions (Architect, 16.12.2026)

Part C: `forge/specs/20261216-free-stages-plan-amend.md` (designer t-10372LOQ, cut at its token cap with the file whole; the Architect cut the two hand-back lines `similar:` and `friction:` from its end to bring it under the cap: 39,908 bytes by `wc -c`; no other edit). Every recommendation is taken, so part C's text stands as written:

- QC1: no other always-on class; the pre-check and N7 read whether a stage missed a row.
- QC2: (a) -- `host_adapter grant` writes `launch-grant.json`; no E7 key; the tool config path is part of the grant. Known limit, named: the grant is the person's word relayed by the entry agent, the same trust as `said`.
- QC3: the grant's "narrow access" is a later node.
- QC4: N7d on a package copy with `resume_argv` emptied, probed on that copy, named in the notes.
- QC5: on a measuring arm the operator grants and the notes say so (COORDINATOR, Measuring runs).
- QC6: `web` servers are read from the granted config.
- QC7: each question is returned at once, once; later waits print `waiting` with the open numbers; `status` shows the texts again.

## 9. Fix round of parts B and C: seams and rulings (Lead, 16.12.2026)

Verdicts: part B `forge/specs/reviews/20261216-t-10371LOQ-free-stages-part-b-review.md` (blocker, 17 fixes, "B-n" below), part C `forge/specs/reviews/20261216-t-10372LOQ-free-stages-part-c-review.md` (blocker, 15 fixes, "C-n"). Two fresh designers in parallel, one writer per file: designer B (task t-10371LOQ) writes only part B, designer C (task t-10372LOQ) writes only part C. Neither edits part A, this brief or the reviews. Both re-read by a critic afterwards (blocker), carrying only the fix diff and the verdict.

Who applies what:
- Part B file: B-1, B-2, B-5, B-7, B-10, B-11, B-12 (as it stands in B), B-13, B-14, B-15, B-16 (NC, NS, NB items); the B-side halves of B-3 (NB names the empty-store text literally), B-4 (R1 names the six fragment kinds), B-6 (fragment slots built by the mock's code at fd35e9c), B-8 (N4a `project differs:`), B-9 (NL drops `Get`), B-17 (NL builds `host_adapter/launch.go::Launch.Call(stdin, resume, cap) (Result, error)`; `free/run.go` calls it).
- Part C file: C-1 to C-15; the C-side halves of B-3 (C's NB test: byte-identical to B NB's slot render, the empty-store text as B NB names it, pinned by sha256), B-4 (R1 delta pins its rows by an id list, never a count; NP appends `part_grant` and owns the list), B-6 (`part_knowledge`, `part_checkers` get their own section after the knowledge heading), B-8 (section 1, A 8 clause), B-9 and B-12 (C's own text, if it names `Get` or the 1 MiB row), B-17 (NP uses `Launch.Call`; section 7 names the node that owes `tokens`/`turns` enforcement before the story reuses the launcher, together with C-12's three gaps).

Seams (both designers follow them; the other part is read as if already fixed):
1. Mode: one flag `start --mode live|comparison|night`, made and stored by N4a (C-4); an unknown word is refused naming the words. N4b's dead end (B-1) and NQ read it; with a mode other than `live` a dead end stops with its debts named and asks nothing.
2. Writers: `state.go::appendRow` is the only writer of `stages.jsonl`, `feed.go::writeSaid` the only writer of `said.md`, both created by N4a (B-5); `state.go` moves from N4b to N4a; N4c owns `run.go` after N4b. NQ's `said` (C-3) calls `writeSaid` under the store lock `s.Locked("free-<task>")`, together with the runner's last reply check and its `waiting` write.
3. Stub: `free/testdata/stub/` is the Go test binary re-run in a helper mode (B-10), created by N4a with all modes; NS, N4b, N4c, NQ add modes only through the shared-file list of part C section 4 (C-14 lists it).
4. Knowledge texts (B-6 (c), decided by the Lead): the shipped `part_knowledge` and `part_pointer` texts are the texts the pre-check measured, eb9446b's `KNOW_INDEX`, `KNOW_FIELD`, `KNOW_ALL` of `measure/free-path/road/stages.py`, with ids `k<n>` written `KN-<seq>`; the golden of those rows is taken against eb9446b's chosen mode. No rerun of the pre-check.
5. `groups_max` (B-13, decided by the Lead): part A 3a stands, 0 is refused, absent = ungrouped.
6. N7 time (B-14): at most 5 times the free agent, 760 s on the baseline model; N7e reads the same bound.
7. Lead's own items, not the designers': list `RenderBrief` and `checkKnowledge` under `forge/TESTING.md` rule 2 when the cards are accepted (B-16).
8. The hand-back names every fix applied with its place (`B-n: <card>` or `C-n: <card>`), and any fix not applied with its reason; a fix that needs the other file is named for the other designer, never written there.

## 10. Rulings on the fix round's questions (Lead, 16.12.2026)

- Part B: `Launch.Call(stdin, resume, cap)` takes the tool list and tool config as per-call fields of `Launch` (kept); the new texts `part_dead_end`, `part_without` stand as drafted and are read by the re-review.
- Part C QC8: (a) -- the pointer is `%(task)s/knowledge.md` and the index line keeps eb9446b's form, as measured by r51-r53 (the NK pre-check passed: all three defects in 2 of 3; `measure/runs/phase4/free-path/road/notes.md`); brief 5 section 3 items 1-2 read accordingly.
- Part C QC9: (a) -- C-1 is built on the factory's existing launch fields (`local.LaunchField`), not on a new environment variable; the re-review checks that it closes C-1 (a launched stage cannot grant or answer its own question) as fully as the verdict's form.
- Since eb9446b, `measure/free-path/road/stages.py` changed only by the N7e driver (commit 4a176d8); the `KNOW_*` texts are unchanged (`git diff eb9446b HEAD -- measure/free-path/road/stages.py`, no `KNOW_` line).

## 11. Second rejects: escalated to the Architect (Lead, 16.12.2026)

Re-reviews at 1ea26be: part B `forge/specs/reviews/20261216-t-10371LOQ-free-stages-part-b-rereview.md` (17 of 17 fixed; new blockers N1 dead-end sites with no question or mode branch, N2 the store lock taken twice by `appendRow` under `said`, N3 the runner-alive beat before the first beat and after a quick answer), part C `forge/specs/reviews/20261216-t-10372LOQ-free-stages-part-c-rereview.md` (13 of 15 fixed; N1 a launched stage can write its own answer or the grant snapshot under the project root, N2 `said` against the runner's beat loses the answer; C-5 carried questions after `resume --choice without` not fixed). Two failed attempts at the Lead's tier on each task: the work goes one tier up (COORDINATOR, Escalation and delegation).

What the Lead sees: the new blockers sit on one mechanism, the blocking question with an asynchronous runner that `said` respawns (NQ, N4b's state and beats, the store lock) and the rights of a launched stage over its own record. The question for the Architect, judged as a task first: is that shape right, or should the question and answer road be simpler (for example `said` never spawns a runner; the answer is picked up by the entry agent's next `wait` or `run`; the answer and grant files live outside what a launched stage may write)?

Waits: acceptance of parts B and C and every builder of the plan. Does not wait: the N7e series (r61-r63) and its notes; the NK pre-check result (passed, notes 16.12 r51-r53).
- W-617LOQ (owner, after N7e arm 1): on the agent-led road the leading agent starts a subagent with a fresh context for each stage's brief; it never does the stages itself in its own context. For the Architect with L-475LOQ: cards N4c and NQ take this (the brief printed by `next` is handed to a subagent; a host with no subagents is an open case).
- W-618LOQ (owner): "агент ведёт тот же флоу сам" means the agent is the orchestrator in place of code, never the performer of the stages. Part A's "else a pass" (no sub-agent) contradicts it: for the Architect with L-475LOQ, together with the case of a host that cannot start sub-agents.

## 12. The Architect's ruling on L-475LOQ: the question road, simpler (16.12.2026)

Judged as a task first. The cause is in the statement, not in the drafts: section 2 ruling 5 of this brief (the Architect's own) let `said` start the runner again. The factory's designed road for a person's answer has no such step (card C4-3 of `forge/specs/20261125-forge2-light-factory-spec-part3b.md`, carried from the old factory: the session is the trusted ingress and the driver; the asking stage is relaunched once with her words; `answer` is refused under any launch). Every new blocker of the re-reviews sits on that step (part B N2, N3; part C N2) or on two claims drawn too wide (part B N1, part C N1). The owner's pointer: "В старой фабрике вроде как не было проблем с тем когда задавать вопросы человеку".

This section replaces section 2 rulings 5 and 7, the lock clause of section 9 seam 2, and part A's "else a pass" of the agent-led road. Sections 2 (rulings 1-4, 6, 8), 3, 4, 8, 9, 10 stand where this section is silent.

Three actors, one job each: a stage writes a question (`ask`); the session (the entry agent, the person's side) shows it, writes her reply (`said`) and continues the chain (`run`); the runner is the only launcher and the only writer of state rows.

1. `ask`: as drafted (one question file, the print as drafted).
2. `wait` and `status` are read-only: they never write a row. `wait` returns at once with: (a) an unanswered blocking question -> state `question` and its text, each question once (QC7); (b) last state `waiting` and every blocking question of the asking stage replied -> `answers in; continue: factory free run --task <id>`; (c) last state `running` with a stale beat -> `the runner is not running; continue: factory free run --task <id>`; (d) else as drafted. "Runner gone" is a door printed, never a state written and never a dead end.
3. `said --question n`: writes the reply file whole by a temporary file and a rename (a later reply to the same question rewrites the file with all replies in order); takes no lock that `appendRow` takes; writes no state row; starts nothing. It prints what happens next from the state it reads: the stage still runs -> "recorded; the stage gets it when it ends"; `waiting` -> "recorded; continue: `factory free run --task <id>`"; after `done` -> kept, named, the door is a new request. Refused under the launch fields (QC9).
4. The runner at a stage's end reads the replies once. Every blocking question of this stage replied -> the answer turn (section 2 ruling 4), the gate, on. One unreplied, live mode -> it appends `waiting` naming the question numbers as its last row and exits 0. No waiting loop, no timer, no second process.
5. `run` is the one continue command (also the engine of N4b's `resume` and of the takeover of C-7). It claims the request by one check-and-append inside `appendRow`'s own lock: the precondition (last state `waiting` with every blocking question replied, or `running` with a stale beat, or the exit `resume` chose) holds -> it appends `running` with a first beat; else it refuses naming the state ("already running", "question n is open: `said` or `resume --choice without`") and changes nothing. `start` makes the first claim itself before it starts the runner, so a beat exists from the first row. Then `run` goes on from `stages.jsonl`.
   Walked: a reply landing between the runner's reply read and its `waiting` row -> the reply file is there, the next `wait` prints (b), `run` delivers it: nothing lost. Two `run` at once -> one claim. A quick answer -> the path reads the `waiting` row, never a beat. Tests: each of the three.
6. Locks: `appendRow` holds its lock around its own read, check and append only; nothing calls it while holding the same lock; `writeSaid` writes by rename. Test: `said` on a waiting request ends in under 1 s.
7. Dead ends: one function `deadEnd(why, choices)` for every site (retries spent, the plan's form left wrong at T1, a launch error, a lost session). Live: one priced question, state `dead_end`, exits by `resume --choice`. Comparison, night: stopped, debts named, nothing asked. `part_dead_end` names the step in plain words from a data label, never an internal stage id.
8. Unattended: section 2 ruling 6. `resume --choice without` writes one row that makes the request unattended from there; the runner and `next` read that one row, so a question after it is carried (part C N3).
9. The agent-led road (W-617LOQ, W-618LOQ: "агент становится оркестратором вместо кода"). The leading agent starts a subagent with a fresh context for every brief `next` prints (the brief's file path is in the print) and does no stage itself; measured by N7e (arm 1, one context: 1 of 3 kept the stages; arm 2: `forge/specs/20261216-free-stages-n7e.md`). A question there: the subagent runs `ask` and ends its stage when the unblocked work is done; when it returns, `next` prints the open questions for the person; the leader shows them and writes `said`; `next` then prints the answer brief, which goes to a subagent. The person sees the question when the stage returns: this host gives the leader nothing earlier, and START.md and FACTORY.md say so. `part_ask_led` is rewritten for it.
   A host with no confirmed launch and no subagents (profile row `subagents: yes|no|unknown`, data): no stages are run; `factory free start` says so and the request goes as a plain free request by the craft pages (FACTORY.md section 2), the answer naming that the stages were not run. Decided by the Architect until the owner's word.
10. What a launched stage can do (part C N1). Code guarantees the command level only: `grant`, `said`, `run`, `resume`, `start` are refused under the launch fields. It cannot guard files: a launched stage holds `exec` in the project the person granted, can write any file there and can start the host's own CLI with any tools, so no file under the project root is a boundary. NP's and NQ's edges say exactly this and claim no more. What the person gets instead: (a) each `running` row records the grant's sha256 and tool list, and a launch whose grant file differs stops the launches with a named line (C-2); (b) the last print of `wait` and the report list every blocking question with the reply used, word for word, and the tools the stages ran with, so an answer she never gave is in front of her. No store outside the project, no key.
11. One road with the story: a question file's fields are a subset of C4-3's `critical` form (id, stage, why it blocks, text, what was tried, when). Part C section 7 (node NM) names the story's later move onto the same files and verbs; no second question store.
12. Small ones, each as the re-review words it: part C N4 (the id slot is `%(task_id)s`, never the record path), N5 (NQ owns `cmd/factory/main.go`, in the shared-file order), N6 (a test that a live brief ends with `part_ask`), N7 (one name form, the designer's choice); part B N4 (stub steps run the test binary's own `factory` entry), N5 (behaviour rows in place of source greps where a behaviour exists), N6, N7, N8 (`Record.Rel` outside the project root: refused with its door), N10 (count 8); the hello launch's per-call `Dir`. The sha256 pin of the empty-store text stays: it pins shipped text on purpose.

Round: a re-spec by a fresh designer per part under the same task ids (t-10371LOQ, t-10372LOQ), carrying this section and the two re-reviews; then a critic per part on the diff from 1ea26be. It is fix round 2 of a ceiling of four; after it a part still refused goes to the owner.

Seams of this round (one writer per file, as in section 9): part B writes the base cards, part C its deltas and NQ, NK, NP.
- Part B: `state.go::claim` (the check-and-append of ruling 5) is created by N4a, which makes the first claim in `start`; N4b's `resume` and NQ's `run` call it. `deadEnd` (ruling 7) is created by N4a (its T1 site is the first caller), N4b adds `resume`. `wait` and `status` read-only with branches (c) and (d) (ruling 2) in N4b. The profile row `subagents` in NL; `next`'s print of the brief's file path and the leader's subagent per brief in N4c (ruling 9). Part B re-review N1-N10.
- Part C: NQ whole (rulings 1-6, 8, 11), with `wait` branches (a) and (b) and `run`; NP's and NQ's edges (ruling 10); section 1 (part A's "else a pass" removed, section 2 rulings 5 and 7 replaced); N4c delta and `part_ask_led` (ruling 9); N0's texts; section 7 NM; part C re-review N1-N7.
- Rulings on the re-spec's questions (Architect): Q11 -- N4b builds `run` with the stale-beat precondition, NQ adds the `waiting` precondition and widens `resume`; Q12 -- `subagents: unknown` is read as `no`.
- QC10 (part C r3): taken -- `wait --seen <n>`: the caller tracks what it has shown, `wait` stays read-only. The mode carrier is `FACTORY_MODE`, read by `record/mode.go` (created by N4a, part C's N4a delta); part B names no other carrier (Grep `FACTORY_FREE_MODE` over part B: 0; control `FACTORY_MODE` over part C: 2 lines).

## 13. Third round: the Architect's rulings on the second re-reviews (16.12.2026)

Verdicts at 335eaa5: part B `forge/specs/reviews/20261216-t-10371LOQ-free-stages-part-b-rereview-2.md` (blocker: M1, M2; M3-M9 not blocking), part C `forge/specs/reviews/20261216-t-10372LOQ-free-stages-part-c-rereview-2.md` (fit_with_fixes: F1-F4, F5-F7 minor). Both critics traced ruling 5's three cases: the question road of section 12 holds. What is left sits on the seam between the two files, so this round has ONE designer writing both parts (no seam), then one critic on its diff. It is fix round 3 of four for part B.

1. M1: one carrier says which road leads a request: the `road` row (written by N4a at `start` and at a switch to agent-led; never back to launched mid-way). `wait`, `status`, `run`, `resume` read the last `road` row and never infer the road from "no `running` row". On an agent-led request `wait` (b) and (c) print the `next` door (F5), `run` refuses naming `next`. Test: a grant narrowed mid-request -> one `road` row, `wait` prints the `next` door, `run` refused, no loop.
2. M2: the launch refusal lives in package main, so its tests live there: a new test file of `cmd/factory` (owned by NQ, named in the shared-file order) sets the launch fields and calls the command entry for `free said`, `run`, `resume`, `start` and `host_adapter grant` (each refused, nothing written) and `free ask` for the launched stage (allowed). The stub's `run <argv>` step goes through `free.Run` for allowed verbs only (`ask`) and its card says so; no refusal is added inside `free.Run` (one guard).
3. M3: as the review words it (runner rows carry `claim`; `appendRow` refuses a row of a claim that is not the last `running` row's; `Stale` counts the last claim's beats; test: an old runner's append after a takeover is refused).
4. M4 with F2: the runner's entry is one switch in `run.go::Run` (N4a's card), keyed on the state row before its claim: a stale `running` -> takeover (the stage in flight counted dead, relaunched: N4b's branch); `waiting` -> the answer turn of the asking stage (NQ's branch, never a relaunch); `dead_end` -> the choice `resume` recorded (N4b's branch). "A stage in flight" is defined only inside the takeover branch.
5. M5: on the agent-led road `resume --choice retry|without` appends a state row `led` that ends the `dead_end` for `wait`, `status` and a second `resume`; test.
6. M6: `part_no_stages` takes a `%(why)s` slot from two data rows: `no` ("this host can neither ..."), `unknown` ("the factory has not confirmed that this host can ...").
7. M7: NL ships `claude-code` `subagents: yes` citing `forge/specs/20261216-free-stages-n7e.md` arm 2 (the coordinator lands its result there before NL is dispatched); `codex`: `unknown`.
8. M8: a row `part_why_retry` for the dead end after a retry; test. M9 and A 4: `<record>/briefs/<n>-<stage id>.md`, writer `next.go`, reader the subagent, in part C section 1's table.
9. F1: the `running` row and the check before each launch use the sha256 of the grant FILE's bytes, computed at the read; the field inside `launch-grant.json` that holds the profile's sha is named `profile_sha256` everywhere. Test: the grant file's tools widened with the same profile -> no launch, a `road` row.
10. F3: NQ's edge reads "under the launch fields it reaches only `ask` for its own stage; holding `exec` it can drop them (NP edges)". F4: (i) -- the agent-led answer brief is the stage's brief plus `part_answer`; the stage's record files stand for its reply, said in the brief; the test row follows. F6: every print after T1 carries the line (no "once"). F7: the duplicate N4a delta test row is cut.

## 14. Owner's words after section 13 (16.12.2026)

- W-619LOQ replaces the last paragraph of section 12 ruling 9: a host that can neither start the stages from code nor start subagents -> the factory says plainly that its checked path is impossible there, then one agent goes through the same stages itself (road `solo`; the answer names that the stages were not independent). Carried into parts B and C by the third round's designer.
- W-620LOQ: the cost ceiling is not read on the agent-led road: "это запасной вариант, понятно что он хуже".
- The third round's questions: (1) kept as drafted; (2) confirmed (`next` refused on `launched`; `led` through `claim`).
