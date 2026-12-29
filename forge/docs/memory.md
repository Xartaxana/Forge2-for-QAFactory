# What the forge remembers

A new session of the agent does not remember the last one. What carries over stands in files. Here "the session" is the one you talk to; what it is shown at its start is on [the session page](session.md). The other pages start at [README.md](README.md).

| What | Where | Who writes it |
|---|---|---|
| Your words and the decisions | `forge/owner-words.yaml` | the session, and the board when you answer there, both with `words.py` |
| Tasks, bugs, ideas, open questions | `forge/worklist.yaml` | the agents and you, with `worklist.py` or the board |
| General principles | [forge/PRINCIPLES.md](../PRINCIPLES.md) | the forge's authors |
| Your project's principles | `forge/project/PRINCIPLES.md` | edited as a text file |
| Goal documents and specs | `forge/specs/` | the session; a designer for a large spec |
| Copies of past conversations | a `memory-archive` folder | `archive.py` |
| Their searchable text | `memory-archive/text/` | `memory.py` |

## Your words and the decisions

A record of kind `word` holds your own words, with the date, what was asked and where it was said. A record of kind `decision` holds what was decided, who decided it, and the words or the other basis it rests on. Both say which files carry it out, or what is still open.

By rule, the session writes your words down as you said them, then the decision. A yes to one act, such as one push, gets no record; a no, a condition or "from now on" does.

`words.py add` is how a record gets in. Code checks its form and gives it a number, and refuses, for example, a date in the future, a missing session id or a run in a linked worktree (a second folder of the repository, on its own branch). It cannot tell whether the words are really yours.

A new answer is a new record that names the old one in `supersedes`. The old one stays, and search marks it as replaced. A second replacement of the same record is refused.

Each record names its scope, what it is about, and by rule one of another scope is listed, not applied.

## Principles, goal documents and specs

A principle is one line with a number, such as `P101`. The general ones come with the forge; by rule yours start at 101. `words.py check` fails when `forge/BOOT.md`, for example, cites a number that neither file has.

By rule, goal documents (a short plan of a new idea, which you approve) and specs (what exactly to build) stand in `forge/specs/`. See [the goal document skill](../../.claude/skills/idea-goal/SKILL.md). By rule, history such as an old plan or an applied draft moves to `forge/archive/`.

## Past conversations

Claude Code and Codex write each conversation into a file on your computer. The forge keeps its own copies only when it finds a folder for them: `memory-archive` beside your checkout (in the same parent folder), or the folder that the environment variable `FORGE_MEMORY` names. The folder must be outside any git repository.

**To switch it on**, make that folder. A later session start in your main checkout then copies the transcripts in the background, unless a copy run finished less than 20 hours ago.

What goes in:

- The copies are compressed transcripts of Claude Code and Codex on this computer, **of other projects too**. Tool output is in them; some of the host program's service lines are dropped. On Windows the Claude desktop app's own records of its sessions are copied too; the search does not read those.
- The text in `text/` is made when you search, and by `memory.py contents` and `memory.py refresh`. It holds what you and the agent said, without tool calls and their output. It covers conversations you held in your checkout's parent folder or in a git repository standing directly in it, so a neighbouring project can turn up.
- **A password or key stays readable**: one said in a talk, in the copy and in the text, where a search can print it; one that a command printed, in the copy. Nothing masks it.

A copy stays when the original transcript is removed. When a transcript was rewritten, the copy from before stays beside the new one.

**To leave it off**, make no folder and set no `FORGE_MEMORY`. Check both: a folder made for a neighbouring project in the same parent counts too. Without one, search reads the records and no conversations. When `FORGE_MEMORY` names a folder that is not there, the search refuses.

## How a word reaches a later session

```mermaid
flowchart TD
  said["You say something in the chat"] -- "a decision, a no, a condition" --> record["By rule the session writes a record"]
  said --> transcript["Claude Code or Codex saves the conversation"]
  record --> words["forge/owner-words.yaml, a file in git"]
  words --> find["A later session searches with memory.py find"]
  transcript --> folder{"Is there a memory folder?"}
  folder -- "yes" --> find
  folder -- "no" --> none["The conversation is not searched"]
  find --> later["It sees the records and talks that match"]
```

## The search

By rule, the session searches before it relies on "you decided", starts a new idea or writes a spec:

```text
python -B forge/tools/memory.py find --ru none --en "water trees; frost"
```

Both flags are needed: `--en` takes English terms, `--ru` Russian ones, and `none` skips a language. Terms are separated by `;`. It searches the records, the work list and the conversations, not the specs.

From a scratch project, with names invented and lines shortened:

```text
== records
W-<second> | 2026-12-28 | word | Water the trees on Fridays, not Mondays. ... | <folder>/text/<session>.txt
W-<first> | 2026-12-28 | word | Water the trees on Mondays. ... | replaced by W-<second> | <folder>/text/<session>.txt
== conversations
2026-12-28..2026-12-28 | <session> | Water the trees on Fridays, not Mondays. ... | 2 messages, terms: water trees
  <folder>/text/<session>.txt:3 2026-12-28 user: Water the trees on Fridays, not Mondays. ...
== nothing found for: frost
```

A line of a record ends with the text file of the conversation the record names, or says `conversation not on this machine` when the search finds none. A long result is cut, and a `cut:` line says by how much. A miss is not proof that a thing was never said.

## What a worker is told

A worker (scout, designer, builder or critic) gets the text of its task and, by rule, reads [the worker rules](../../CLAUDE.md) and its role file. The search is the coordinating session's tool. A worker can read the record files like any other. By rule a decision is never taken for your own words.

## What is not kept

- What was only said, when no record was written and there is no memory folder.
- A conversation whose transcript was removed before any copy or text of it was made.
- In the searchable text: tool calls, their output, and the conversations of workers.

By rule, what a session learns about the work goes into a project file, not into one machine's private memory.
