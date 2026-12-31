# Who does the work, and on which model

The session you talk to coordinates the work. It hands tasks to four kinds of worker, each started for one task. Words
such as rule, code, worktree and journal are explained in [the overview](README.md).

## The roles

By rule the session reads its role from the model it actually runs on. The **Lead** plans, hands out tasks and accepts
the results. The **Architect** is the same session on the strongest model. On a model weaker than the Lead's the
session is, by the same rule, neither of the two.

| Role | What it does | What it may write | What it never does | Claude Code | Codex |
|---|---|---|---|---|---|
| Lead | splits work, writes specs, hands out tasks, accepts | its own changes, in your main checkout | certify its own work | `opus` | `gpt-6.2-sol` |
| Architect | new ideas, hard cases, the weekly calibration | the same | run as a worker | `fable` | `gpt-6.3-astra` |
| Scout | searches the repository and reports | nothing | judge or recommend | `haiku` | `gpt-6-luna` |
| Designer | drafts a spec | its one draft | decide an open choice | `opus` | `gpt-6.2-sol` |
| Builder | writes code and tests | the files its task claims, in its own worktree | merge or push | `sonnet` | `gpt-6.1-terra` |
| Critic | reviews work against its spec | its one verdict file | take the decision | `opus` | `gpt-6.2-sol` |

The last two columns are the default model names. What a role may write and never does is a rule; so is that no
worker accepts or rejects a result, or starts another agent. In Claude Code each worker's role file also lists its
tools: the scout's, for example, are Read, Glob and Grep.

## Changing a model

One file, `forge/project/models.json`, names the model of every role. Change a line in it, then run:

```sh
python -B forge/tools/models.py apply
```

It writes the names into the files that Claude Code and Codex read, and changes nothing else in them. `show` in place of
`apply` prints each role, its model and its file. `check` is red when one differs; it runs before a push and in CI.

| In the file | What it holds |
|---|---|
| `claude` | the models of Claude Code on your subscription or on Anthropic's own API key: a family such as `opus`, or an exact id |
| `codex` | the models of Codex |
| `api` | the models of a session over other services, each as `<service>/<model id>`; `{}` for none. It needs the part `api` |
| `services` | the address of each service and the name of the variable that holds its key; never a key |
| `in_use` | `claude` or `api`: which of the two Claude Code uses now |

`null` for a role leaves its file as it is. If you use `api`, write it in both `claude` and `api`.

| Where `apply` writes | Claude Code | Codex |
|---|---|---|
| The Lead's | `model` in `.claude/settings.json` | `model` in `.codex/config.toml` |
| Any other role's | the `model:` line in `.claude/agents/<role>.md` | `model` in `.codex/agents/<role>.toml` |

The Architect's model does not switch your session. By rule it says which model counts as the Architect; you switch to it
yourself.

A running session keeps the old definition of a role, the rules say, so start a new session after a change. A
worker launched on another model is not refused; comparing what ran with what is set is part of the weekly calibration,
a rule. A cloud session takes its own model from none of these files: see [forge/CLOUD.md](../CLOUD.md).

## Optional parts with another model

An install with `--part other-vendor` sets the key `other_vendor_adapter` in `forge/project/project.json`. It names the program that runs a critic from another vendor, Codex.

The optional part `api` runs a Claude Code session on another model, paid by an API key. A copy that has it explains it
in `forge/api.md`, including what was not measured.

## When to switch to the strongest model

Switch the model of your session when you bring a new idea, when the weekly calibration is due, or when the Lead says
that a question has gone up to the Architect, for example a conflict between two rules. By rule the Lead writes it into
the work list, goes on with other work and tells you. The Architect, by rule too, takes what needs it first, then says
that the rest is better done as the Lead.

## How a task reaches a worker

```mermaid
flowchart TD
  lead["The session asks dispatch.py for a task"] --> ok{"Is the request complete, and are its files free?"}
  ok -- "no" --> refuse["Refused: no task is issued"]
  refuse --> lead
  ok -- "yes" --> number["A numbered task and its launch text"]
  number --> kind{"Is the worker a builder?"}
  kind -- "yes" --> tree["The session makes a worktree on branch w/task"]
  kind -- "no" --> start["The session starts the worker with the launch text"]
  tree --> start
  start --> back["The worker hands back"]
  back --> judge{"Is the result accepted?"}
  judge -- "yes" --> accept["accept in the journal"]
  judge -- "no" --> reject["reject in the journal, with a cause"]
```

In a new project, a request for a builder looks like this:

```text
python -B forge/tools/dispatch.py new --session first --role builder --given README.md --owns "src/app.py (new)" --non-goals "no other file" --handoff report.md --edges "empty input" --dod "python -B src/app.py" --siblings none --test "none: a trial"
```

`--owns` lists the files the task claims. `--dod` is the command that shows the work is done. Once the work list holds an
unfinished card, the request also names the card it moves, `--work L-<n>`, or says why there is none:
`--work "none -- <why>"`. The launch text it prints,
with lines left out and `...` for shortened text:

```text
task: t-1ABC
role: builder
caps: limits tokens 250000/400000, wall 2880/3600 s ...
given:
README.md
owns:
`src/app.py (new)`
non-goals: no other file
handoff: report.md
edges: empty input
DoD: `python -B src/app.py`; ...
duties: one verification run after your last edit, ...
```

By rule these lines go into the launch itself, and the launch label starts with the role and names the task, as in
`builder: t-1ABC ...`. In Claude Code a hook reads that label and records the launch in the journal. In
Codex the session writes that line itself, with `journal.py --event dispatch`.

A request for a designer also needs `--memory`: the line with what a search of [the memory](memory.md) found, or `not searched: <why>`. Without it the request is refused. The refusal prints the search command and the least that the brief, the text a designer works from, should hold. For a builder, `dispatch.py` prints a reminder when the edges name no order of events; it refuses nothing for that.

## Two builders at once

Give each its own files. While one task is open, `dispatch.py new` refuses another that claims one of its files:

```text
held: src/app.py by t-1ABC (open) -- accept or reject t-1ABC if it is done or dead ...
```

The check happens when the task is issued. In a new project a builder that writes into another file is not stopped at
that moment. When the branch is accepted, `journal.py` prints the changed paths beyond them, as a warning. A worktree
of its own for each builder is a rule. So is the goal of six builders writing at once when there is parallel work.

## A worker's limits

By default a worker is warned at 250,000 tokens of context (a designer at 330,000) or 48 minutes, and cut at 400,000
tokens or 60 minutes. The numbers stand in `forge/caps.json`; [the session page](session.md) says what a cut worker can still do. By rule it hands
back what is done and what is not, a fresh worker gets the rest, and unfinished work is not accepted as done. By rule, a task too large for
the limits, or made of independent parts, comes back with a proposal of how to split it.

## Your project's own lines for a role

Write one rule per line in `forge/project/ROLES.md`, under `## scout`, `## builder`, `## critic` or `## designer`.
`dispatch.py new` prints that role's section into the launch text, up to 6,000 bytes. Lines under `## Worker duties` are
not printed; the worker rules send agents to read them. Lines for the coordinating session go into
`forge/project/COORDINATOR.md`.
