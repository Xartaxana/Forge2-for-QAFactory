# Craft pages

A craft page is written testing know-how on one topic, shipped with the program `factory`. A request puts pages into the instructions the program writes for the agents, so that the agent doing a step has the guidance in front of it. This page says what the program does with these pages and what it leaves to the agents. The overview of the product is [here](../README.md).

## What a page is, and what an action is

A craft page is two things.

- A file with a lowercase name in the folder `craft/` of the package. In your project the installed copy is `.light-factory/factory/craft/`.
- A row of the table `.light-factory/factory/data/craft-pages.yaml`, with the page's id, its file, its title and the actions it is for.

The same table lists the actions. An action is something a tester does, with an id and a line of text, such as `write-bug`, writing a bug report. A page's row names the actions the page is for. One action can have several pages, and one page can serve several actions.

In this release each action has at least one page. The shipped page files have a section headed Outcome and a section headed How checked. The second holds questions for the author of a piece of work and criteria for whoever reviews it. The program hands a page over whole, with both sections.

The row also holds review criteria. The page file carries its own copy of them, and the program that runs your request does not read them from the table.

The pages of that table:

<!-- generated: craft-pages -->

| Page | Title |
| --- | --- |
| requirements | Requirements: find every source, give each sentence a home, ask what the text leaves open |
| questions-to-person | Questions: ask a person only what only a person can decide |
| report | Report: one report a person can decide from |
| impact-analysis | Impact analysis: what a change touches, by what evidence, and what it could break |
| check-selection | Choosing checks: ground the change, a hypothesis per check, techniques, reuse |
| test-design | Test design: choose the examples by technique, for a reason the story gives |
| levels | Levels: check at the lowest level where the behaviour shows |
| automate | Automate: what earns test code, how many tests, mocks, where tests go |
| api-and-contract | API and contract: check what an interface answers, and that a change keeps faith with those who use it |
| regression | Regression: find it and hand it over |
| test-case | Test case: a case anyone can follow, in the project's form, kept current |
| test-code | Test code: tests that can fail, reuse first, the project's way |
| test-doubles | Test doubles: the real side first, a sourced double where it cannot serve, the substituted side named |
| manual-pass | Manual pass: walk as a user, evidence of this attempt, what a person must perceive |
| exploration | Exploration: the first look |
| deep-look | Deep look: breaking the flow the way the world breaks it |
| stand | Stand: where the checks run, its data and its blocks |
| test-data | Test data: make it for the check, keep it apart, remove it, keep real data out |
| red-analysis | Red analysis: root cause, look around, one bug per cause |
| bug | Bug: write one; verify a filed bug's fix |
| onboarding | Onboarding: get to know the project once |
| performance | Performance: measure many times against a stated number, and say where |
| security | Security: look for a way around the rules, within what is allowed, and stop at the first proof |
| accessibility | Accessibility: walk the flow by keyboard, screen reader and zoom; a clean scan is only a part |
| privacy | Privacy: follow personal data from where it is asked to where it ends |
| localization | Localization: check the flow in another language, script, format and time zone |
| compatibility | Compatibility: the same flow on the browsers, devices and versions the project supports |
| event-driven | Event-driven systems: judge the outcome when messages repeat, swap, stall or get lost |
| command-line | Command-line programs: check what a person and a script each get back |
| concurrency | Concurrency: overlap two actions on one thing and read what is left |
| background-processes | Background processes: check the work nobody is watching |
| no-environment | No environment at hand: show what can be shown, and name what was never seen running |
| data-migrations | Data migrations: account for every record before, during and after the move |

<!-- /generated -->

You can open the page files and read them. The program has no command that prints or lists pages.

## How a page reaches an agent

### The chat command

`factory host_adapter register --print` prints the text that sets up the chat command in your agent host. The output has these parts:

- the file your agent reads at its start, and a line to put there;
- the file the command text goes in, and the words that call it;
- the command text itself.

The command text and the entry line come from the same table as the pages. The printed text holds no craft page. It tells the agent how to start a request and to do what the program prints. Running the command writes no file. You or your agent put the text in place; see [install](install.md).

You can name the host with `factory host_adapter register --print --profile <id>`. When you name none and no shipped profile fits your session, the output says so and prints a default form.

The command refuses in these cases:

- `--print` is left out: the message begins "expected --print" and shows the command's form;
- the profile id is not a shipped one: "profile ... is not shipped";
- the command name given with `--command` is not in the package: "no command ... in this package", followed by the names it has.

### The copy in the request record

`factory free start --request-file <file>` makes a record folder for the request and copies the pages into it. An onboarding request gets the same copy.

| In the record folder | What it holds |
|---|---|
| `pages/<page id>.md` | a copy of each page the table lists |
| `index.md` | the actions with their pages, then each page's title and the first paragraph of its Outcome section, where it has one |

The record folder is `.light-factory/free/<id>/`. The briefs are filled from these copies, so a request keeps the text it started with when the installed copy is replaced later. The list of page ids that the gates accept is read from the installed table.

If a listed page file cannot be read, the start is refused with a message that begins "free: craft page ... is unreadable; restore the trusted package".

### The briefs

`factory free next --task <id>` writes the instructions for the next step into a file, called a brief. What a brief holds of the pages depends on the step. The table is for an ordinary request and the onboarding; a story is told of below it.

| Step | What it gets |
|---|---|
| planning | the path of `index.md` and of the pages, to open when the agent needs one; no page text |
| getting to know the project | the onboarding page, whole |
| doing the work | the pages the plan sets aside for this step and the page of each non-functional type its actions name, whole; the other pages of its actions by path |
| checking | the pages of one checker, whole, one page at a time |
| the final answer | no page whole; where its instructions rest on a page, they name its path |

In an ordinary request the planner, an agent, chooses the pages. Its brief tells it which pages the step that does the work gets whole and how to group pages for up to two checkers. The text tells the agent to give a checker about 3 pages; the program does not count them.

**In a story** no planner runs. A step gets the pages of its row of the stages table, whole: the report step, for one, gets the page `report`. Where the row has several parts, each part brings its own pages. When the step is given back, its brief names the files of the pages it already had instead. The check plan step and its second reader can also add a page for a later step to the story's record with `factory record add` (section `added_pages`), and the second stop lists what they added. [The story](story.md) says how the pages come in parts.

```mermaid
flowchart TD
  table["table and page files"] --> copy["copies in the request record"]
  copy --> plan["planning reads the index"]
  plan -->|"pages for the work"| work["brief for doing the work"]
  plan -->|"pages for a checker"| check["brief for checking"]
  check -->|"reply, then the next page"| check
```

The diagram leaves out stories, the onboarding, the final answer, and requests that end without a checker.

In an ordinary request a checker's pages come one at a time. After a page, `factory free next` tells the agent to write the checker's reply to a file and pass it with `factory free said --task <id> --checker <n> --page <p> --file <file>`. The program refuses in these cases:

- `next` while a reply is missing: "free: checker 1 page 1 has no reply yet", followed by the command that passes it;
- a reply for a page the plan does not give that checker: "said: checker 1 page 3 is not in the plan";
- a page copy gone from the record when a brief needs it: "brief: page ... of ...: is missing"; when the missing page is the one due to a checker as its second or later page, the message begins "feed: page"; in a story it begins "brief: page".

The numbers in these messages are examples.

### What the program checks in the plan

After the planning step of an ordinary request, the program checks the page ids written in the plan. It reports these problems:

- a page named for an action, for the step that does the work or for a checker that is not in the table;
- one page given to two checkers;
- a checker with no page.

Two pages are tied to the plan's own answers, in a plan that has checkers. When the plan says the request tests how the product behaves, the page `deep-look` must be among the pages of the step that does the work and among the pages of one checker. When it also says that a person sees what is tested, the same holds for `manual-pass`. The shipped table of stages names these two pages.

The planning step is handed back once with the problems listed. See [free-request](free-request.md) for the gates.

## What you decide, and where you are asked

In an ordinary request the program has no question about which pages to use, and no command to pick, add or swap them. You decide what you ask for in your request, and the planner picks the pages from that. For a story, see [The briefs](#the-briefs).

In an ordinary request one stop can come from pages. If the plan's form still fails after it was handed back, for a wrong page id among other things, the request is at a dead end. In the default mode, `live`, it waits for you to answer `retry` or `stop`, or to say what to do differently, and the question lists the problems the program found. In the other modes the request stops.

## The files it keeps

| Path under `.light-factory/` | What it is |
|---|---|
| `factory/craft/` | the installed page files |
| `factory/data/craft-pages.yaml` | the table of actions and pages, and of the chat commands' texts |
| `free/<id>/pages/`, `free/<id>/index.md` | one request's copy of the pages and their index |
| `free/<id>/briefs/` | the briefs, with the page text they handed over |
| `free/<id>/checks/<n>.said.md` | a checker's replies, page by page; the replies of a story's step are in `checks/<step>.said.md` |
| `collect/paths/` | notes about finished requests: the actions, and the pages handed over whole; a request answered in the planning step leaves none |

## Your project's own practice

The program takes its pages from the installed package. It has no step that reads a file of your project as a craft page, and none that merges your practice into a page.

Facts about your project are kept as project knowledge and put into briefs apart from the pages; see [knowledge](knowledge.md). The planner's brief tells the agent that, for a document your project wants, the plan's sources should hold its form, such as a template or a past one.

## What it does not do and does not guard

- The program does not judge whether an agent followed a page, or opened one that was given by path. It checks that the files a step left are complete and well formed.
- A checker's reply must be passed before the next page, but the program does not check what the reply says against the page.
- The plan's page ids are checked against the table. Whether they are the right pages for your request is not checked.
- Running a request does not compare the installed page files with what you approved at install. A page edited in `.light-factory/factory/craft/` is copied into the next request, with no notice.
- Installing the package again replaces the installed copy, and your edits to it are lost.
- A request's own page copies can be edited like other files. A brief written after the edit carries the edited text.
- The checks that the shipped table and the page files agree are tests run on the factory's source. The installed program does not run them.
