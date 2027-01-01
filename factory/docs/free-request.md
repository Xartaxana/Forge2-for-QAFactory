# The free request

This page follows one request from the first command to the end: how it runs, what you are asked and what is left in your project. The overview of the product is [here](../README.md).

## What a free request is, and when it does not start

You give a task in your own words, and it follows no fixed flow. The program `factory` keeps a record of the task, writes the instructions for each step into a file and checks the files each step leaves behind. An AI agent in your chat carries those instructions out. This is a free request.

The program does not start one in these cases.

- **The project is not known yet.** Before its first request the program gets to know the project once (onboarding, below). An ordinary request is refused until that is done, and the refusal names the command to run. A knowledge file that cannot be read does not cause this refusal.
- **The request file is unusable.** It is missing, empty or larger than 1 MiB.
- **The request holds a secret**, such as a key or a token. It is refused before anything about the request is written.
- **The ticket names disagree.** `FACTORY_STORY` (the ticket of your session) and `--ticket` differ, or `FACTORY_STORY` is set but empty.
- **The mode is unknown.** `FACTORY_MODE` holds a word outside the list under Modes.
- **The emergency stop is set** with `factory stop`. While it stands, the only free request command that runs is `factory free status`.

Unfinished requests also hold a new start back; see the next section.

## Starting one

Write the request into a file, in your words, and pass it:

`factory free start --request-file <file> [--ticket <n>] [--new]`

The program creates the request, gives it an id and a record folder, and notes how the project's git repository looks now, so that it can tell later which files changed. Without git it says that this cannot be checked. Each request is filed under a ticket name: the one you pass with `--ticket` (or set in `FACTORY_STORY`), else one the program assigns. The output names the next command, `factory free next --task <id>`; when other unfinished requests wait for you and the reminder is due, a reminder of them follows it.

**A held start.** When the project has unfinished requests, `start` creates nothing. It lists them (up to five) and tells the agent to compare your words with them: go on with the one you mean, or, if yours is new, run the same command with `--new`. The agent asks you when it is not sure. When unfinished requests exist and you are starting with `--new` in the live mode, the output may also carry a reminder about them. By default it comes at most once in 7 days; `factory journal remind --days <n or never>` changes that.

`factory free status` with no `--task` lists the unfinished requests. `factory free status --task <id>` shows one: its state, the step handed out, the open questions, the answers about file changes and the ceilings, and, once the request has ended or stands at a dead end, its record folder. It writes nothing, and it works while the emergency stop is set.

**Onboarding.** `factory free start --onboard [--request-file <file>] [--new]` starts the one-time look at the project. A request file is optional here; what you say in it is treated as a lead about where to look. The onboarding has one step and no planner. Its brief tells the agent to read only, run and change nothing, and ask at most 10 questions in the whole onboarding (the program counts them under one onboarding version), numbered, in one turn; a permission question to change files counts as one of them and is asked separately. When the onboarding ends as `done`, its file `onboard.json` can be read then, and the knowledge file can be read and written, it leaves the knowledge rows about the project that the program accepts and a mark that onboarding is done. An onboarding that you end with `--choice stop` leaves neither. Once the mark stands and the knowledge file can be read, the program starts another onboarding of the project only when a newer version of the program asks for it.

## Stages and kinds of request

A request runs as a series of steps, called stages. Which of them run depends on the kind of request. The planning stage picks one of the first three kinds; the fourth is what `--onboard` starts.

| Kind | When it applies | Stages that run |
|---|---|---|
| `answer` | a question that can be answered by reading, with no action on the product, its test environment or the repository | planning |
| `work` | an action whose result you see at once and can undo, with no judgement about the product to rely on | planning, doing the work |
| `work_checked` | the result carries a judgement someone will act on, or something that will be kept and decide later results (a test, a report) | planning, doing the work, checking, the final answer |
| `onboard` | the onboarding | getting to know the project |

Every brief tells its performer the aim of the whole work and what the step is for.

The first table below is every row of the stages table, so the six steps of a [story](story.md) stand under those of a free request; the two stops and the return after the check are the story's alone.

<!-- generated: stages -->

| Step | Name in the data | Gate |
| --- | --- | --- |
| planning | free_plan | T1 |
| getting to know the project | free_onboard | T5 |
| doing the work | free_execute | T2 |
| checking | free_check | T3 |
| the final answer | free_final | T4 |
| sources and understanding | story_sources | T6 |
| the check plan | story_plan | T6 |
| the second reading of the plan | story_plan_check | T6 |
| testing | story_test | T6 |
| checking | story_check | T6 |
| the report | story_report | T4 |

<!-- /generated -->

The planner is told to take the heavier kind when in doubt, and to treat a request that fits none of the three as `work_checked`. The program checks that the word is one it knows and that the plan fits it.

| Stage (name in the data) | What it does | Gate |
|---|---|---|
| planning (`free_plan`) | reads the request and the sources, writes the plan `plan.json`; for `answer` it also writes `answer.md` | T1 |
| getting to know the project (`free_onboard`) | the onboarding | T5 |
| doing the work (`free_execute`) | does what the plan says and keeps evidence; writes `work.json` | T2 |
| checking (`free_check`) | up to 2 checkers, one after another, look for what the first pass did not look at | T3, for each checker |
| the final answer (`free_final`) | puts the result into its final form and writes `save.json` | T4 |

Where the answer is depends on the kind:

- `answer`: in `answer.md` in the record folder. No command prints that file.
- `work`: in the last message of the agent that did the work, and also in a file.
- `work_checked`: in the last message of the final stage, and in the file `save.json` names. `factory free status` shows that name once the final stage's work is finished and its open questions are put to you, or the request has ended.

```mermaid
flowchart TD
  start["factory free start"] --> plan["planning"]
  plan -->|"answer"| done["request done"]
  plan -->|"work"| exec["doing the work"]
  plan -->|"work_checked"| exec2["doing the work"]
  exec --> done
  exec2 --> check["checking"]
  check --> final["the final answer"]
  final --> done
  plan -->|"the plan's form fails twice"| dead["your choice: retry or stop"]
```

The diagram leaves out the questions and the ceilings, which can pause a request between and after stages.

## How a stage is handed over

`factory free next --task <id>` moves the request on. It checks the stage that has just run, then writes the instructions for the next one into a file in the record folder, `briefs/<n>-<stage>.md`. Such a file is called a brief. The program reads the stage's instructions for a brief from `.light-factory/factory/data/assignments.yaml`.

The program starts no agent for a stage. It prints the path of the brief and tells the chat's agent to give it to a fresh subagent, a helper with none of the chat's context. A stage that goes on from earlier work (a returned step, an answered question, a checker's next page) may go back to the same subagent. If the agent cannot start a subagent, it does that one step itself and then says in its answer that the stages were not independent.

In a free request a checker receives its craft pages (written testing know-how) one at a time. After each page the agent writes the checker's reply to a file and passes it with `factory free said --task <id> --checker <n> --page <p> --file <file>`. `next` refuses to go on until the reply is there. How a story hands out its pages is on [the story](story.md).

`factory free status --task <id>` shows a step that was handed out and not yet checked, with the time it was handed out. The program cannot see whether anyone is still working on it.

## What each gate checks

A gate is the program's check of the files a stage left. It checks their form: that fields are there, that what they name exists, and that a file named as evidence, answer or defect can be opened. The program reads which check a gate runs from `.light-factory/factory/data/gate-rules.yaml`.

| Gate | Checks |
|---|---|
| T1, the plan | a goal and a reason for the kind; a kind the program knows; `answer.md` for `answer`; actions and risks for the later kinds; checkers for `work_checked` and only there; every named craft page exists and no two checkers share one; the targets (the parts of the product in scope) |
| T2, the work | the lists are lists; each done item names evidence files that exist in the project and can be opened; each item not done says what and why; every planned target is accounted for |
| T3, a check | the checker's file exists and accounts for every target |
| T4, the final answer | the answer file exists and can be opened (or the answer is the final message); each defect names an existing file that can be opened; the verdict, when present, is `ready`, `ready after your checks` (a check, or a risk to accept, is left with you), `not ready` or `not decided`, and a request to test a product has one |
| T5, onboarding | a list of knowledge rows; each topic has an outcome with what that outcome needs |

When a gate finds a problem, the stage is handed back once with the problems listed. If the plan's form is still wrong, the request stops; in the live mode it waits for your choice. A remaining problem with the project knowledge the plan names or adds does not stop it: a named row that does not exist is dropped, a faulty new row is recorded as a debt. For the other stages each remaining problem is recorded as a `debt` line and the request goes on. A step that left no record file and was not sent back before is handed out once more; that does not count as its one return, so a gate may still send it back.

Gates do not judge meaning. They do not decide whether the evidence shows what is claimed, whether a reason for not looking at something is a good one, or whether the planner chose the right kind.

## Where the program stops for you

The program cannot see who writes a reply: the agent shows you the question and passes your answer on. Where the reply is words, the agent writes them to a file (`.light-factory/reply.md`) and passes the file.

| Stop | Command | Your choices |
|---|---|---|
| A held start: other requests are unfinished | `factory free start ... --new`, or go on with a listed one | start the new one, or continue an old one |
| A question a stage asked | `factory free said --task <id> --question <n> --file <file>`, then `factory free next --task <id>` | your own words; or `factory free resume --task <id> --choice without` to go on with no answer, or `--choice stop` |
| The list of open questions, once the work is finished | the same `said` command, once for the whole reply, then `next` | answer all or some; answer later; close it with `factory free resume --task <id> --choice stop` |
| The plan's form fails its gate again (a dead end) | `factory free resume --task <id> --choice <retry\|stop>` | `retry` runs planning once more, and you may add your words with `--file`; `stop` ends the request |
| A ceiling is reached | `factory free resume --task <id> --choice <go_on\|stop>` | `go_on` continues from the same place and may carry your words with `--file`; `stop` ends it |
| Files changed where nothing allowed it | `factory free said --task <id> --question <n> --option <keep\|undo>` | `keep` leaves the changes; `undo` means you undo them yourself, and git is asked again |
| Permission to write in your repository | `factory free said --task <id> --question <n> --option <allow\|deny>` | allow or deny |

When you add words to an ordinary question after its stage has passed, the stage at work gets them: at once where your harness can send a message to a working subagent, and otherwise before that stage is closed. A permission and the question about changed files take only the offered answers.

**Questions.** A stage asks only what it cannot settle itself. Before it asks how the product should behave, it looks for the answer in your words, your replies and the documents named; a reply of yours that gives a rule decides every case it plainly covers, but leave to do one thing is not leave for another. It asks with `factory free ask --task <id> --blocks <what rests on it> --file <question file>`. The question file must be inside the request folder. The agent goes on with whatever does not depend on the answer. What rests on a missing answer is marked not done. After `without`, no question of a stage or about changed files is put to you again in that request; a dead end or a ceiling still waits for you.

**The list at the end.** You get the whole answer first, then the questions left open. A question you were asked during the work and left undecided is not asked again: it stays among the open questions the request closes with. Closing the list with `stop` ends the request with what was done kept; an answer you already passed is not taken in. If the plan or a question file cannot be read, or the request's log is full, `stop` still ends the request, but the program then saves nothing to the project knowledge.

**Changed files.** At the last stage of a request the program asks git what changed since the start. It does not ask about its own folder, about places you allowed, or about the places the plan names for the results (a file deleted there, or one in a place where you answered `deny`, is still asked about). While `.light-factory/opened.jsonl` cannot be read whole, it asks about files in allowed places and in the places for results too. It undoes nothing. The check looks at the files after the fact; it does not stop an edit while it happens. It does not see files that git ignores or files outside the repository.

**Permission.** A stage that means to write test files or the documents your project wants, where you have not allowed it, asks with `factory free ask ... --ban write --glob <pattern>`. An `allow` holds for the matching files on the current git branch (on every branch when asked at onboarding), in later requests too. To take it back, delete the matching lines of `.light-factory/opened.jsonl`. A `deny` holds on the same branches as an `allow` would. An answer given after the request has ended opens and closes nothing.

The briefs also tell the agents that acts such as deleting files, writing to a shared test environment or anything that cannot be undone need your word. That is an instruction to the agents; the program does not enforce it.

`stop` ends an unfinished request at any point, with `factory free resume --task <id> --choice stop`.

## Ceilings

A ceiling limits how far a request goes before it asks you again. The defaults:

<!-- generated: ceilings -->

| Name | Limits | Default | Unit |
| --- | --- | --- | --- |
| work_s | time at work | 20100 | seconds |
| stages | steps handed out | 110 | count |

<!-- /generated -->

Time you spend answering is not counted, and one pause between two records counts for at most 4 hours. Near the maximum (from 80%) a line says so. At the maximum the request stops before the next brief is written. `go_on` starts the count again. No step is told a time limit; one your request sets reaches every step with your words, and the program does not enforce it.

To change a number:

`factory free ceiling --set <name>=<n|default> [--task <id>]`

Without `--task` it holds for the whole project; with it, for that request. The request's own number wins over the project's, which wins over the default. `default` removes your setting. A new number does not lift a stop that already stands: answer `go_on` after it.

## Modes

The mode is read from `FACTORY_MODE` when a request starts and stays with it.

| Mode | Questions | A plan whose form fails twice | A ceiling |
|---|---|---|---|
| `live` (default) | you are asked | waits for your choice | waits for your choice |
| `comparison` | nobody is asked | the request stops | the request stops |
| `night` | nobody is asked | the request stops | waits for your choice |

When nobody is asked, open questions are carried along, what rests on them is marked not done, and no permission to write can be given. Changed files are recorded without a question.

## What the record folder holds

Everything about a request is in `.light-factory/free/<id>/`, relative to the project root.

| File | What it is |
|---|---|
| `request.md` | your request as given |
| `knowledge.md` | a copy of the project's knowledge rows, when there are any |
| `index.md`, `pages/` | copies of the craft pages and their index |
| `briefs/` | the brief of each step |
| `plan.json`, `answer.md`, `work.json`, `checks/`, `save.json`, `onboard.json` | what the stages wrote |
| `evidence/` | evidence the agents saved |
| `runs.jsonl` | the agents' log of autotest runs, when the request tests the product |
| `questions/` | questions and your replies; beside each stop of a [story](story.md), its whole list as `<n>.txt` |
| `stages.jsonl` | the log of the request's steps, stops and choices |
| `baseline.json` | how the repository looked at the start |

Outside that folder, in `.light-factory/`, a request can add to or update:

- `requests/journal.jsonl`, the list of requests;
- `knowledge.yaml`, what is kept about the project for later requests;
- `opened.jsonl`, your answers on file changes;
- `ceilings.jsonl`, your project-wide ceilings;
- `reply.md`, the last words passed on;
- `collect/`, notes the request leaves about its path, its doubts and the problems a gate sent back, beside the words and fault notes given with `factory collect` and the files its pack makes (see [collect](collect.md)); when the program writes a record there and finds no `.gitignore` there, or an empty one, it writes one with the line `*`, and git then leaves out every file of the folder that it does not already track;
- `dashboard/`, a page rebuilt in the background when a request's end is recorded in the journal.

In your repository itself, what a request leaves is what the agents wrote there: results such as reports, tests or evidence, where the plan and your permissions put them.

## What a free request does not do

- The program runs no test and touches no product. The agents do that from the briefs.
- It does not watch the agents' edits or commands as they happen, and it blocks none of them.
- It undoes nothing.
- Without git, or without the note taken at the start, it cannot tell which files changed, and records that as a debt.
- `factory stop` does not interrupt an agent that is already working; its next free request command, apart from `factory free status`, is refused.
- Its gates check form, not whether the result is right.
