# The story

This page is for whoever runs the factory on a project. The overview of the product is [here](../README.md); the ordinary request is on [The free request](free-request.md).

**This package does not ship this flow yet.** The program already has the walk of a request started by a flow, but the stages table holds no rows for the story, so `--flow story` is refused today. The page describes how such a request runs. The labels of its steps are not final.

## What a story is

A free request takes any task and lets a planning step choose how much of the work it needs. A story is for testing a story, a task or a feature as a whole: its requirements, a check plan, the testing and a report. It takes the steps of its own fixed route, with no planning step, and it stops for you on the way. Expect it to take longer and cost more than a free request; how much has not been measured. For anything smaller, use a free request.

## Starting one

`factory free start --request-file <file> --flow story [--ticket <n>] [--new]`

The request is created as a free request is, with the same record folder and the same rules about unfinished requests, the ticket name and git. The program also creates the story's record, `record.yaml`, in that folder. The word after `--flow` stays with the request: `next` and `status` take the same commands as for a free request.

The program does not start one in these cases.

- **The word is no flow of this package.** The refusal names the known words. Without `--flow` the request is an ordinary one.
- **`--flow` with `--onboard`.** The onboarding has its own route.
- **The project is not known yet.** Run the onboarding the refusal names, then start your request again with the same request file and the same flags.
- The other refusals of a free request apply too.

A request started as a flow that the installed package no longer has is refused by `next`: go on with the version that started it, or end it with `factory free resume --task <id> --choice stop`.

## The five steps

| Step (working name) | What it is for |
|---|---|
| `story_sources` | the sources and what was understood from them |
| `story_plan` | the check plan, and where each result goes |
| `story_test` | the testing |
| `story_check` | checkers, one after another, look at the testing |
| `story_report` | the report and the final answer |

Each step is handed over as in a free request: `factory free next --task <id>` checks the step that has just run and writes the brief of the next one, and your chat's agent gives it to a subagent. A step that has checkers gets one brief for each of them in turn. What the steps find and decide is kept in the record, and the form of the record says which step may write which kind of row. A gate checks what a step's row asks of the record; what is missing is handed back once, and what is still missing is recorded as a debt.

**Pages in parts.** A step or a checker may get its craft pages in several parts. After a part that is not the last, the agent writes the worker's reply to a file and passes it: `factory free said --task <id> --page <p> --file <file>`, or for a checker with `--checker <n>` before `--page`. `next` refuses to hand the next part until the reply is there. No reply is asked for the last part. The plan may add pages to a later step; they come with its first part. A page the package does not have is left out and recorded as a debt. `factory free status --task <id>` shows which part of how many is out.

**Where results go.** The record names the places of the results. The check of changed files does not ask you about files in those places; a file deleted there is still asked about.

If the record cannot be read, `next` refuses and writes nothing. Restore the file and run `next` again, or end the request with `--choice stop`.

## The two stops

The story is designed to stop for you twice: after the sources and after the check plan. A stop is a question of the request. It shows, part by part, what the step recorded; a part with nothing in it says so. It names what the gate still found missing, if anything, and the path of the record, where you can read it all. If the step also asked you a question and you have not answered it yet, you get both in one message. An answer given before the stop goes to the step first; while another question of the step is still open, it may reach the step only after the stop.

You answer a stop in one of two ways.

- **You agree and add nothing:** `factory free said --task <id> --question <n> --option go_on`, then `next`.
- **Anything else:** your words, with `--file <file>` in place of `--option go_on`, then `next`. They go back to the step that stopped, it takes them in, and you are asked again with what changed.

Your agreement holds for what you were shown. When, before the work goes past the stop, a row you saw is replaced or ended, or a new row other than a source appears in those parts, the program stops again and shows the new rows and the ended ones. A later step can still change such a row, for example a requirement, and that opens no stop. An older stop that was asked again is no longer answered: the refusal names the new number. Words said after `go_on`, before the work goes past the stop, take the agreement back. Words said after it has gone past open nothing again: every later brief carries them.

As for any question, `factory free resume --task <id> --choice without` goes on with no answer, and you are not asked at the second stop or by a later step either; `--choice stop` ends the request. In the `comparison` and `night` modes nobody is asked: the stop is written to the record folder and carried along.

## The check and the one return

A checker may send a finding back: it names what the testing is to put right. After the last checker's gate, the findings that name it go to the step that did the testing, once. That step gets them together, with the file names of the pages it already had, and goes on in the same subagent where your harness can reach it. `next` then gates it as usual, and it has its own one return for what the gate finds missing. The report follows. The checkers do not look again, so a finding that still stands after the repair brings no second return. When no finding is sent back, the report follows the check at once.

Your reply to the list of open questions at the end goes to the same step, and the report is then made again.
