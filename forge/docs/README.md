# The forge

## What it is for, and for whom

The forge is a set of rules and small programs for building a product with AI coding agents. It is for a person who
has a product to build, wants agents to plan, write and review it, and wants to keep the say over what is meant and
over what cannot be undone.

It is written in Python and keeps its records as files beside your code, in a git repository. It is wired into
two coding agents that run on your computer: Claude Code (`.claude/`) and, in part, Codex (`.codex/`).

Some words used below. A **rule** is something the agents are told to do, and no code checks it. **Code holds** means
that a program refuses or records it. Much of the road below is rules. They are in
[the worker rules](../../CLAUDE.md) and [the coordinator rules](../COORDINATOR.md). A **hook** is a program that Claude
Code, Codex or git starts by itself at a set moment. A **worktree** is a second folder of the same git repository, on
its own branch. The **journal** is the record of tasks handed out, accepted and rejected.

## What stands where

The session you talk to coordinates, and "the session" below means this one: it asks, plans, hands out tasks and accepts the results. It hands work to
workers. A scout looks things up, a designer drafts a spec, a builder writes the code, a critic reviews. More on
[the roles and their models](roles.md).

```mermaid
flowchart TD
  you["You"] <--> lead["The coordinating session, in your main checkout"]
  lead --> scout["Scout"]
  lead --> designer["Designer"]
  lead --> builder["Builder, in its own git worktree"]
  lead --> critic["Critic"]
  lead --> tools["The forge's programs"]
  tools --> stores["Work list, your words, journal"]
  you <--> board["Board in your browser"]
  board --> tools
  hooks["Hooks of Claude Code or Codex, and of git"] --> lead
  hooks --> scout
  hooks --> designer
  hooks --> builder
  hooks --> critic
```

What a new session reads and is told is on [the session page](session.md).

## How an idea becomes merged work

```mermaid
flowchart TD
  idea["You tell the session your idea"] --> big{"Does it change how the product works or how it is built?"}
  big -- "yes" --> ask["The session asks you what you mean"]
  ask --> goal["It writes a short goal document"]
  goal --> yes{"Do you say yes?"}
  yes -- "no, correct it" --> goal
  yes -- "yes" --> spec["A spec is written, by a designer when it is large"]
  spec --> plancritic{"A critic reads the spec: is it fit?"}
  plancritic -- "yes" --> task["A task is issued"]
  plancritic -- "no" --> respec["The spec is corrected"]
  respec --> again{"Did the corrections change the design?"}
  again -- "yes" --> plancritic
  again -- "no" --> task
  big -- "no: a small edit, or a part of an approved plan" --> task
  task --> build["A builder writes the code in its own worktree"]
  build --> judge{"Does accepting it need judgment?"}
  judge -- "yes" --> review["A critic reviews it"]
  review --> fit{"Is it fit?"}
  fit -- "no" --> fix["The work is corrected"]
  fix --> judge
  fit -- "yes" --> check{"Does the check command pass?"}
  judge -- "no" --> check
  check -- "no" --> fix
  check -- "yes" --> accept["The session accepts it"]
  accept --> merge["It is merged into main"]
```

Step by step, with the shorter roads and the fix rounds: [from an idea to merged work](road.md).
What programs check at a commit, at a push and on GitHub, and what to do when one says no: [what checks the work](checks.md).
The order of this road is a rule. These points are held by code:

- A task gets its number from `dispatch.py`. It refuses a task that claims a file another open task already holds.
- A builder's task is accepted with a check command. `journal.py` runs it, refuses a failing run, and records the
  command and the end of its output. It does not judge whether that was the right command.
- A rejected result is recorded with a cause.

That a worker does not accept its own work, and when a critic is owed, are rules. `journal.py` asks for the
acceptor's name and does not check who that is. More on [how work is accepted
and rejected](journal.md).

## Where you decide

| You decide | How it is held |
|---|---|
| What an idea means | rule: the session asks before it designs |
| Whether the goal is right | rule: your yes is written into the goal document |
| Priority of a task, when you want to set it | otherwise the agents set it; code: `worklist.py set` does not overwrite a priority recorded as yours |
| A release | rule: published only on your word; code holds a part of it, told under this table |
| Spending money, changing host settings, narrowing what you asked | rule |

Code also asks for a line `owner-word: «your words» YYYY-MM-DD` in the pushed commit and stops the push without it, in
three cases: a tag whose name begins with `v`, with a digit or with `release`; a branch named `release` or one that
begins with `release/` or `release-`; and anything pushed to another address than the `origin` in `forge/remote.json`. A release under
another name, a tag `V1.0` for example, is not stopped, nor is the deletion of a tag or a branch. The check is that the
line is there, not who typed it.

When you have said that you are away, or the session runs at night, the rule is that it asks nothing that stops the
work. It settles a technical choice itself, by the option it recommends or the safest one that can be undone, and
writes it down for later. What is unclear in your request waits for you. So do acts that cannot be undone, a push or
release outside this repository, spending, changes of host settings and a narrowing of what you asked.

## What is kept, and where

| What | Where |
|---|---|
| The page a coordinating session is shown at its start: what you build and why | `forge/BOOT.md` |
| Tasks, bugs, ideas, open questions | `forge/worklist.yaml`, written by `worklist.py` |
| Your words and the decisions taken | `forge/owner-words.yaml`, written by `words.py` |
| Records that come with the forge itself | `forge/forge-words.yaml` |
| Tasks handed out, accepted and rejected | `logs/journal/` |
| A snapshot, written before a long conversation is shortened to a summary | `logs/journal/snapshots/` |
| Goal documents, specs, reviews | `forge/specs/`, by rule |
| What your product does today | by rule, pages that the agents write: [the description of your product](product-description.md) |
| Past conversations | a folder `memory-archive` beside your checkout, outside git |
| The spend page | `spend.html` in the memory folder, outside git, written by `spend.py` |

A new answer that replaces an old one is a new record naming the old one, and the old one stays. Past conversations are kept once you make
the `memory-archive` folder. Passwords and keys said in a conversation stay
readable in its copy.
`memory.py find` searches the records and the conversations. More on [what the forge remembers](memory.md).

The board shows the work list: run `python -B forge/board/serve.py` and open the address it prints. There you can
set priority, order and milestones, and answer a question. An answer does not close its card. The board's screen
follows `chat_language`: Russian and English today. A running board keeps its port and its old program: after an update of the forge end it with
Ctrl+C, then start it again. More on [the work list and the board](board.md).

`python -B forge/tools/spend.py` writes a page that shows where your tokens go: by agent, model, project and day, and
what lay in the context. It reads every conversation on the computer and is kept outside git: [the token spend page](spend.md).

## What happens around the work

These three are rules; the programs only help with them.

- **When you stop for the day**, the session writes down what only the chat knows, commits and pushes its work, closes
  its tasks in the journal and writes a short look back at what got in the way. `retro.py` counts part of it from the
  journal. No program runs at the end of a session: you say that you are stopping, or ask it to close.
  More on [the close, the look back and the weekly reading](close.md).
- **Once a week** a session on the strongest model reads how the work went. This reading is called the calibration. It
  looks, for example, for results accepted without the critic they needed and for tasks rejected again and again. Its
  list of checks is in [forge/calibration.md](../calibration.md). The text a new session is shown at its start tells when the last one ran, and marks
  it overdue after seven days.
- **At three points** a critic from another vendor reads too: the spec of a new idea, a piece of work cut into more
  than four tasks, and a release. This needs the optional part `other-vendor`, told below, and the other vendor's tool on the
  machine; a step that was not run is written down.

## Optional parts

A release may leave out a part; the forge works without it. The part `api` runs a session on another model, paid by
an API key; what the session reads and writes then goes to that model's service. A copy that has it holds the page `api.md` in its `forge` folder. The part `other-vendor` is the program
that runs the critic of another vendor, Codex; without it the session writes down that the step was skipped. It accepts
one version of Codex, the one it was tried on, and refuses any other. A copy that has it holds the page
`other-vendor.md` in its `forge` folder.

## What it does not do

- Copy itself into your project (not built).
- Update a copy already in your project (not built).
- Build releases of the forge from your project: they are built where the forge is developed.
- Open or merge a pull request.
- Stop a builder from writing outside its task's files at the moment of writing. Acceptance of the task's branch prints such files.
- Run every job before a push: the check there leaves out some, the test job among them.

Where the forge's files already stand in a git repository, `start_project.py` writes your project's data file, its
pages, its empty records and a CI workflow for GitHub, `.github/workflows/ci.yml`, or `forge-ci.yml` beside a `ci.yml`
of yours. If your `ci.yml` has a job `all-green` too, rename that job: GitHub cannot tell two checks of one name apart.
Make the check `all-green` required for `main` in the settings of your repository; until then a red run stops no merge.
The command refuses when any other file it writes is already there. A release of the forge brings a table of
secret patterns, `forge/secret-patterns.yaml`; in a copy without that file you bring it before the first commit, and the
commit hook refuses without it. With `--origin URL` the command writes
`forge/remote.json`, which the check before a push needs; without it you write that file before the first push.
The command also stages the two git hooks with the right to run, so they go into your next commit: Windows would commit
them without it, and git on Linux and macOS skips such a hook. The command, with your own values in place of the three here:
`python -B forge/tools/start_project.py --session first --chat-language en --product "My product"`. The session name is
one word of Latin letters, digits, `-` and `_`.
