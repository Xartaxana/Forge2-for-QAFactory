# The story

This page is for whoever runs the factory on a project. The overview of the product is [here](../README.md); the ordinary request is on [The free request](free-request.md).

## What a story is

A free request takes any task and lets a planning step choose how much of the work it needs. A story is for testing a story, a task or a feature as a whole: its requirements, a check plan, the testing and a report. It takes the steps of its own fixed route, with no planning step, and it stops for you on the way. Expect it to take longer and cost more than a free request. Against one agent given the same task in one prompt, a story took 2.4 to 3.5 times as long and cost 3.9 to 4.9 times as much on one measured project, and 2.3 to 3.2 times as long and 8.3 to 9.5 times as much on another. For anything smaller, use a free request.

## Starting one

`factory free start --request-file <file> --flow story [--ticket <n>] [--new]`

In chat, call the command `qa-story` (see [Setting up the chat command](install.md)); where your agent's program has no commands, begin your message with `qa-story:`. A request through `qa-factory` is a free request, whatever it asks for.

The request is created as a free request is, with the same record folder and the same rules about unfinished requests, the ticket name and git. The program also creates the story's record, `record.yaml`, in that folder. The word after `--flow` stays with the request: `next` and `status` take the same commands as for a free request.

The program does not start one in these cases.

- **The word is no flow of this package.** The refusal names the known words. Without `--flow` the request is an ordinary one.
- **`--flow` with `--onboard`.** The onboarding has its own route.
- **The project is not known yet.** Run the onboarding the refusal names, then start your request again with the same request file and the same flags.
- The other refusals of a free request apply too.

A request started as a flow that the installed package no longer has is refused by `next`: go on with the version that started it, or end it with `factory free resume --task <id> --choice stop`.

## The six steps

| Step (name in the data) | Who works and what it leaves |
|---|---|
| sources and understanding (`story_sources`) | a requirements analyst reads the sources and records what was read, what the story is for, the requirements, and what the sources say that was left out and why |
| the check plan (`story_plan`) | a test lead records the targets, what the change lacks or adds against the requirements, where it can be read, the checks with their expected results and who does each (an autotest for what later stories need as regression, for a bug and for what is cheaper as code; the agent by hand for one look; you for what only you can judge, judge quicker or can see on your stand), the new autotests proposed for them, and where each result goes |
| the second reading of the plan (`story_plan_check`) | a second reader, who did not write the plan, holds each source against the requirements and the plan against the code, joins tests that can be one, judging the runs and not the names, puts right what would let a failure through, and records each change with why |
| testing (`story_test`) | a tester walks and writes the tests, runs them and records runs, evidence, results, causes of failures and bugs |
| checking (`story_check`) | two checkers in turn, a second tester on the product and a critic of the work, record findings |
| the report (`story_report`) | the report writer brings the results together and gives one verdict; it may add a bug it found while reading, and a requirement you added when the testing was over: it looks at it once on the product and says that nobody else did and that no test holds it; it changes no other step's rows but the place of a result, when the list of requirements gets a file of its own or a place holds no file |

Every step's brief tells its performer the aim of the whole work and what the step is for. The factory sets no time limit on a step; one your request sets reaches every step with your words, and the program does not enforce it. The whole request keeps its own [ceilings](free-request.md#ceilings).

Each step is handed over as in a free request: `factory free next --task <id>` checks the step that has just run and writes the brief of the next one, and your chat's agent gives it to a subagent. A step that has checkers gets one brief for each of them in turn. What the steps find and decide is kept in the record, and the form of the record says which step may write which kind of row. A gate checks what a step's row asks of the record; what is missing is handed back once, and what is still missing is recorded as a debt.

**Pages in parts.** A step or a checker may get its craft pages in several parts. After a part that is not the last, the agent writes the worker's reply to a file and passes it: `factory free said --task <id> --page <p> --file <file>`, or for a checker with `--checker <n>` before `--page`. `next` refuses to hand the next part until the reply is there. No reply is asked for the last part. The plan may add pages to a later step; they come with its first part. A page the package does not have is left out and recorded as a debt. `factory free status --task <id>` shows which part of how many is out.

**Where results go.** The record names the places of the results. The check of changed files does not ask you about files in those places, nor about files the record names as evidence or as the output of a run; of all these, a deleted file, or one in a place where you answered `deny`, is still asked about. While `.light-factory/opened.jsonl` cannot be read whole, all of these outside `.light-factory/` are asked about.

If the record cannot be read, `next` refuses and writes nothing. Restore the file and run `next` again, or end the request with `--choice stop`.

## The two stops

The story is designed to stop for you twice: after the sources, and after the check plan has been read a second time. A stop is a question of the request. Its list shows, part by part, what the step recorded; a part with nothing in it says so. The second stop does not repeat what you agreed to at the first: of the requirements and assumptions it shows those that are new, changed or ended since. With each check it shows the autotests proposed; the tester may join them further and records why. It names what the gate still found missing, if anything, and the path of the record, where you can read it all. If the step also asked you a question and you have not answered it yet, you get both in one message. An answer given before the stop goes to the step first; while another question of the step is still open, it may reach the step only after the stop. Your words at the second stop go to that reader. You see the plan as that reader left it; what was changed in it, and why, stands in the record. A doubt about something you agreed to comes to you as a question.

The stop's print orders the agent that leads the request not to paste that list to you but to write you a digest of it in your language, aiming at one screen: what you are asked, the content in groups with the numbers of their rows, by name what was not read, assumed or left unchecked, and how to answer. The whole list lies beside the question as `questions/<n>.txt` in the request's record folder, in the words of the record, and the digest names its path. Your `go_on` agrees to that whole list, not to the digest alone. When you cannot open the file, or ask for the list, the agent shows it in the chat, in your language. A list shown again gets its own file and a digest of a few lines. No code checks what a digest says.

You answer a stop in one of two ways.

- **You agree and add nothing:** `factory free said --task <id> --question <n> --option go_on`, then `next`.
- **Anything else:** your words, with `--file <file>` in place of `--option go_on`, then `next`. They go back to the step that stopped, it takes them in, and you are shown what changed, and the work goes on. The step is told not to ask you a question of its own about whether it wrote your answers down as you meant.

Your agreement holds for the whole list of that stop. When, before the work goes past the stop, a row of it or of a list you agreed to before gets other words or is ended, or a new row appears in those parts, other than your own answer taken in as a source, the program shows the new rows, each with the row it stands in place of, and the ended ones, and goes on without waiting; what you say while a step works is passed to it at once where your harness allows, and otherwise before that step is closed. A row that only names another source is not shown again; one that became an assumption, or is one no more, is. A later step can still change such a row, for example a requirement, and that opens no stop. An older stop that was asked again is no longer answered: the refusal names the new number. Words said after `go_on`, before the work goes past the stop, take the agreement back. Words said after it has gone past open no stop again: the step at work takes them in, and every later brief carries them. A requirement you add while the report is written gets one look by the report's author, and the list of open questions then offers to have it tested in full. An older requirement it goes against, or one you take back, is named as such and does not weigh in the verdict.

A source that could not be read whole is put to you before the first step ends, and you accept the gap in your own words; no gate checks this. When you go on without an answer, or where nobody is asked, the gap is recorded as accepted by nobody, and what rests on it stays unproven. As for any question, `factory free resume --task <id> --choice without` goes on with no answer, and you are not asked at the second stop or by a later step either; `--choice stop` ends the request. In the `comparison` and `night` modes nobody is asked: the stop is written to the record folder and carried along.

You can lift a stop for good: say in an answer that stories should run without it, and the report step records it for the next story (by hand: see [project knowledge](knowledge.md)). To get the stop back, say so in an answer, or in a request and agree when you are asked: on that answer the row ends, and the next story stops again. For one story alone, ask for the look in its request: the step puts it to you as a question. A lifted stop is still written to the record folder and carried along; a question a step asks you, a ceiling of the request and the questions before a write outward still stop.

## The check, the return and the second reading

A checker may send a finding back: it names what the testing is to put right. Before the return you are asked, in one message, the questions left open so far whose answer could change the result. After the last checker's gate the findings that name it go to the step that did the testing, in a fresh subagent that reads the record and the files it names: by then the first one's long context would have to be paid for again. `next` gates it as usual, and it has its own one return for what the gate finds missing. Then the critic reads what was repaired: the findings, the answers to them and the rows written since. He is also shown what the repair ended, with the reasons. He reads evidence and does not test, and the second tester does not look again. He also asks, run by run, whether each test the repair added earns its place or joins one that was there. Questions still open may be put to you once more here. What he sends back is repaired once more, and the report follows; nobody reads that last repair, and the report says which findings it was made for. When no finding is sent back, the report follows the check at once. The number of returns is `returns` of the row `story_check` in `factory/data/free-stages.yaml`; a request that sent findings back under an older version keeps its one return, and the report names what nobody read.

Your reply to the list of open questions at the end goes to the same step, and the report is then made again, both by fresh subagents. A question you left open before the report stays among the open questions the request closes with; you are not asked it again.

## The record and its links

`record.yaml` in the request's folder is the one record of the story. A step adds rows with `factory record add --task <id> --file <rows>`, changes them with `factory record revise`, ends them with `factory record stale`, and reads them with `factory record load`; the sections, their fields and which step may write each stand in `factory/data/record-schema.yaml`; `load --trace` prints a line per expected result and `load --open` what the gate would still ask. Each row has a number that later rows name, so a chain can be followed: a requirement names its sources or the assumption it rests on, a check names requirements and lists expected results, a link names an expected result, its test and the assert by its words, never by a line number, a result names the run or the evidence, a failure names its cause and its bug. Each expected result names the requirements it proves, and `load --chain` prints each requirement from its source, or the word assumption, through its cases to its outcome, and the evidence of each: the test and its assert where a test ran, then the files that show it (the output of the run, a picture), or `none`. Where a case row gives a reason in place of a file, the line says `case: none`, and the reason stands once, under the first line of the print, numbered when there are several. A check that leaves out why it is done this way is refused when it is written; for one walked by hand, "by hand" is enough. For each main target the plan also records the test that sees its ordinary path at the place itself (what is drawn, listed, hidden or answered there), or why there is none; where one is missing and tests belong to the work, the place earns one.

The gates hold the record to form and not to meaning. After the sources the step must have recorded sources, understanding and requirements; after the plan every requirement must have a check or a reason, and every result a place or a reason; after testing every expected result needs a result, and a cause when it failed; one that is not checked by hand also needs a link to a test, or the reason no test can prove it; every check needs a case or a reason, and every target an account; each checker must record findings, and the second reader of the plan and the critic must close their reading with a row that says what they opened; a check must name each requirement in its present words; a blocked result needs the failed one that stops it; the report needs a verdict, every place it names must hold a file or a reason, and its list of defects and the bugs of the record must name the same bugs. What is missing is handed back once, and after that recorded as a debt. No program reads whether a row is true.

## The six results

| Result | Written by |
|---|---|
| requirements | the report step |
| cases | the tester |
| autotests | the tester |
| bugs | the tester, one file a cause, named by what goes wrong; the record alone numbers the bugs |
| questions | the report step |
| report with one verdict | the report step |

The check plan records a place for each of the six, or why there is none. Its brief gives this order: the place you or your request give, else the one the project's own practice gives, else `results/` in the request's folder. Cases take the project's form; with none, one Markdown file of cases with steps. Where nobody gives the requirements a place, they get a file of their own beside the report, unless you ask for one file: the report says by targets what was checked, and names that file.

Where you, or what the project knows of your word, want screens, answers and logs in another place than the request's folder, the plan records one more row, `evidence`, with a folder for these alone, never one that holds product code; the tester adds it when the plan has none. New and changed files there are not asked about; a deleted one is, as is one in a place where you answered `deny`. With no such wish the evidence stays in the request's folder.

The report's author gets from the program the number of requirements added after the first list you agreed to, or were shown once corrected, with the question it is counted from. The words of the report are not read by the program. Where tests belong to the work, the report is told to name each main place that no test sees, with the reason recorded for it, or that there is none.

The project's own practice changes form and words. Writing into your repository still needs your permission, as in a free request.

## What it does not do

It sends nothing out on its own: no ticket, comment or merge request is posted. The report asks once whether to send what is ready; on your yes the tester sends what you named to the place you named, or says that you are to send it when it cannot. The plan is read a second time once, the second tester looks once, the critic reads the first repair, and a second repair is read by nobody. There are at most two returns after the check. The verdict speaks for the testing alone: whether to deliver is your decision.
