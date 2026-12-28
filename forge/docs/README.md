# The forge

## What it is for, and for whom

The forge is a set of rules and small programs for building a product with AI coding agents. It is for a person who
has a product to build, wants agents to plan, write and review it, and wants to keep the say over what is meant and
over what cannot be undone.

It is written in Python and keeps its records as files beside your code, in a git repository. It is wired into
Claude Code (`.claude/`) and, in part, into Codex (`.codex/`).

Two words used below. A **rule** is something the agents are told to do, and no code checks it. **Code holds** means
that a program refuses or records it. Much of the road below is rules. They are in
[the worker rules](../../CLAUDE.md) and [the coordinator rules](../COORDINATOR.md).

## What stands where

The session you talk to coordinates: it asks, plans, hands out tasks and accepts the results. It hands work to
workers. A scout looks things up, a designer drafts a spec, a builder writes the code, a critic reviews.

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
  hooks["Hooks of the coding host and of git"] --> lead
  hooks --> builder
```

What a new session reads and is told is on [the session page](session.md).

## How an idea becomes merged work

```mermaid
flowchart TD
  idea["You bring an idea"] --> big{"Does it change how the product works or how it is built?"}
  big -- "yes" --> ask["The session asks you what you mean"]
  ask --> goal["It writes a short goal document"]
  goal --> yes{"Do you say yes?"}
  yes -- "no, correct it" --> goal
  yes -- "yes" --> spec["A spec is written, by a designer when it is large"]
  spec --> plancritic["A critic reads the spec"]
  plancritic --> task["A task is issued"]
  big -- "no: a small edit, or a part of an approved plan" --> task
  task --> build["A builder writes the code in its own worktree"]
  build --> judge{"Does accepting it need judgment?"}
  judge -- "yes" --> review["A critic reviews it"]
  review --> fit{"Is it fit?"}
  fit -- "no" --> fix["A fix round"]
  fix --> judge
  fit -- "yes" --> accept["The session accepts it"]
  judge -- "no" --> accept
  accept --> merge["It is merged into main"]
```

The steps up to your yes are described in [the goal document skill](../../.claude/skills/idea-goal/SKILL.md).
The order of this road is a rule. These points are held by code:

- A task gets its number from `dispatch.py`. It refuses a task that claims a file another open task already holds.
- A builder's task is accepted with a check command. `journal.py` runs it, refuses a failing run, and records the
  command and the end of its output. It does not judge whether that was the right command.
- A rejected result is recorded with a cause.

That a worker does not accept its own work, and when a critic is owed, are rules. `journal.py` asks for the
acceptor's name and does not check who that is.

## Where you decide

| You decide | How it is held |
|---|---|
| What an idea means | rule: the session asks before it designs |
| Whether the goal is right | rule: your yes is written into the goal document |
| Priority of work | code: `worklist.py set` does not overwrite a priority recorded as yours |
| A release | rule: published only on your word |
| Spending money, changing host settings, narrowing what you asked | rule |

Code also stops a push of a release tag or release branch, and a push to a remote other than `origin`, when the
commit carries no line `owner-word: «your words» YYYY-MM-DD`. It checks that the line is there, not who typed it.

When you are away, the rule is that the session takes a reversible choice, writes it down for later, and leaves
what cannot be undone to you.

## What is kept, and where

| What | Where |
|---|---|
| The page a coordinating session is shown at its start: what you build and why | `forge/BOOT.md` |
| Tasks, bugs, ideas, open questions | `forge/worklist.yaml`, written by `worklist.py` |
| Your words and the decisions taken | `forge/owner-words.yaml`, written by `words.py` |
| Records that come with the forge itself | `forge/forge-words.yaml` |
| Tasks handed out, accepted and rejected | `logs/journal/` |
| A snapshot taken before a session's memory is compacted | `logs/journal/snapshots/` |
| Goal documents, specs, reviews | `forge/specs/`, by rule |
| Past conversations | a folder `memory-archive` beside your checkout, outside git |

A new answer that replaces an old one is a new record naming the old one. Past conversations are kept once you make
the `memory-archive` folder. Passwords and keys said in them are not removed.
`memory.py find` searches the records and the conversations.

The board shows the work list: run `python -B forge/board/serve.py` and open the address it prints. There you can
set priority, order and milestones, and answer a question. An answer does not close its card. The board's screen
text is in Russian.

## What happens around the work

These three are rules; the programs only help with them.

- **When you stop for the day**, the session writes down what only the chat knows, commits and pushes its work, closes
  its tasks in the journal and writes a short look back at what got in the way. `retro.py` counts part of it from the
  journal. No program runs at the end of a session: you say that you are stopping, or ask it to close.
- **Once a week** a session on the strongest model reads how the work went: results accepted without a check, repeated
  rejects, defects found late. The list of questions is in [the weekly reading](../calibration.md). The start text says
  when the last one was more than seven days ago.
- **After a large piece of work** a critic from another vendor can read it too, when your project has such a program set up.

## What it does not do

- Copy itself into your project (not built).
- Update a copy already in your project (not built).
- Build a release of itself (not built).
- Open or merge a pull request.
- Stop a builder from writing outside its task's files at the moment of writing. Acceptance of the task's branch prints such files.
- Come with a CI workflow for your repository. The check before a push leaves out some jobs, the test job among them.

Where the forge's files already stand in a git repository, `start_project.py` writes your project's data file, its
pages and its empty records, and refuses when one of them is already there. Before the first commit you bring a
table of secret patterns, and before the first push you write `forge/remote.json`.
