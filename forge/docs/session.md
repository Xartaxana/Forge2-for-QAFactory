# What a new session knows

A new session of the agent does not remember the last one. It gets what the project's files hold: a hook prints a start text, and rules send the session to read more. This page is about the session you talk to; workers are covered near the end. The other pages start at [README.md](README.md).

## What is printed before the first turn

`.claude/settings.json` runs `forge/hooks/session_start.py` when a session starts. In this order it prints, among other lines:

1. `forge/BOOT.md`, your page about what you build and how.
2. The state of the hooks that `.claude/settings.json` wires and of git's, then a fixed list of actions the forge refuses.
3. After a compaction only (the coding host shortens a long conversation to a summary): the list of where to write down what so far only the chat knows.
4. The time, the last journal line, the name of the newest snapshot (the file written before a compaction) and the unfinished tasks.
5. When the last calibration (the weekly reading of how the work went) ran, and the session's id.
6. A count of the work list, and how far local `main` is from `origin/main`, without a fetch.
7. Old processes, worktrees, merged branches, work-list milestones to close, and other sessions.
8. A short "where to look" table, then project lines if you set them, such as the path of a product design.
9. Last, the files to re-read.

If you have [named a repository for your token counts](spend-devices.md), the start in your main checkout also says when they were never sent or were last sent over a day ago; a cloud session says nothing and sends at its close.

An excerpt from a scratch project, with names invented and lines shortened:

```text
now: 2026-12-28 Mon 11:08 +01:00 | last: ... accept t-12ABC by architect | snapshot: none yet ... | open: t-10ABC@monday RESULT PENDING, t-11ABC@monday
session: tuesday
work list: 0 open (P1 0, P2 0, P3 0), 0 to re-decide, architect: 0, owner: 0
old processes: 1 started from this tree, older than 7200 s: <pid> ... python.exe ...
worktrees: 2 linked
- removed: <path> (w/t-12ABC); task closed
- <path> (w/t-11ABC) -- task open@monday
neighbours: 1 live in the last 24 h
re-read now, whole, before the first dispatch, accept or commit: forge/BOOT.md, forge/COORDINATOR.md lines 1-<n>, ...
```

Long lists are shortened to keep the text under 9,500 bytes, and a `[cut: ...]` mark says where the rest is. `forge/BOOT.md` in UTF-8 is not shortened, even when that pushes the text past the limit, so keep it short.

## What the session must read itself

The last line names `forge/BOOT.md`, `forge/COORDINATOR.md` (the rules of the coordinating session, called the Lead or the Architect) and, where it exists, `forge/project/COORDINATOR.md`. Reading them is a rule. Code only helps: until `forge/COORDINATOR.md` is read, a reminder is printed at the first shell command, at each worker launch, and at each shell command that names `dispatch.py`, `journal.py` or a git commit. A shell command that prints the page counts as reading it, and one line then says that the host may have cut the print. The last section of `forge/COORDINATOR.md`, about launching workers, is printed by a hook when the session first runs `dispatch.py new`, the command that issues a task.

The snapshot is named, and its contents are not printed. If no start text appears, or it says `session_start not checked`, the rules say to read `forge/BOOT.md` and `forge/COORDINATOR.md` by hand.

## Unfinished work, other sessions, old processes

- An open task was issued and is not yet accepted or rejected. `RESULT PENDING` means the worker's return is journaled and nobody has judged it. `PREPARED` means an id was issued and no launch is recorded.
- Other sessions are those whose journal does not end with a `session_end` line. Those active in the last 24 hours get a row with their open tasks, five rows by default (`rows_max` in `forge/hooks/limits.json`); the rest are counted.
- An old process is one whose command names a folder of the project and that is more than two hours old (by default; `forge/hooks/limits.json`). The start lists them, says what to do about them, and stops nothing.
- During the work, in Claude Code and in the Codex app on Windows, a hook looks from time to time for a command of the session (in the Codex app, of any of its chats) that has run for more than an hour (`hung_after_s` in the same file) and names it in a line `hung?:`. It stops nothing; by rule the session looks at the process and then ends it or says why it stays.

## What the start changes on disk

At a fresh start (not a resume, clear or compaction) in the main checkout, a linked worktree is removed, and its branch too unless git refuses to delete it, when its branch is `w/<task>`, the journal shows the task launched and then accepted or rejected, local `main` holds the branch's last commit, and git agrees to remove it without force. Uncommitted or untracked files, a lock, or another worktree in its folder keep it; ignored files are deleted with it. With a broken journal line it is kept. It can also stay until a later start, for example when this start runs out of its time.

The start also points git at the forge's commit and push checks when no hooks path is set and `.git/hooks` holds no hook of yours (a path you set is left as it is), and sets the merge rule for the work list and owner-word files. If a `memory-archive` folder stands beside the project, or `FORGE_MEMORY` names a folder, it starts a background archiver of session transcripts.

## Limits

The session you talk to is never cut off. At 300,000 tokens of context it is told to keep a snapshot current and to tell you it can compact, and is told again as the context grows. A worker has two limits, on context tokens and on time: by default a warning at 250,000 tokens (a designer at 330,000) or 48 minutes, and a cut at 400,000 tokens or 60 minutes (`forge/caps.json`). After the cut it can still hand back, write its report file and run a plain git command: add, commit, status or diff --stat. Time is checked when it calls a tool.

In Claude Code, when several replies in a row each carried a single read-only call, the hook says so once and asks for the next reads in one message; the number of replies is in `forge/caps.json`.

`.claude/settings.json` also carries `autoCompactWindow`, Claude Code's setting for when to compact.

## Compaction

```mermaid
flowchart TD
    A["A session starts, resumes or is cleared"] --> B["The start text is printed"]
    B --> C{"A fresh start in the main checkout?"}
    C -->|"yes"| D["Finished worktrees are removed where safe"]
    C -->|"no"| E["No worktree is removed"]
    D --> F["The session reads the named files and works"]
    E --> F
    F -->|"a compaction is coming"| G["A snapshot file is written"]
    G --> H["The host compacts"]
    H --> B
```

Before a compaction, a hook writes a file in `logs/journal/snapshots/`: open tasks, the last 20 journal lines, `git status` and the branch. If that fails, compaction still goes ahead, and the start text names an older snapshot, or none: look at the age printed beside the name. Afterwards the start text is printed again with the snapshot's name, and the reading reminder is armed again. The session has to open the snapshot itself. What only the chat knows is not in the snapshot: by rule the session writes it into files, and you can ask for that before a compaction.

## Where it differs

- **A worker** reads `CLAUDE.md` and its role file in `.claude/agents/` by rule. Its launch text carries the task, its limits and the lines your `forge/project/ROLES.md` holds for its role. The limits are shown again at its first tool call.
- **A cloud session** (`CLAUDE_CODE_REMOTE=true`) gets extra lines on how to attach another repository and which script to run first. `forge/CLOUD.md` holds the rest. By rule, whoever starts a cloud session first runs `worklist.py take` in your main checkout. It reserves the cards of that session and pushes them to your repository in a branch whose name begins with `cloud-take/`; the cloud session starts only after that branch has landed in `main`.
- **Codex** takes its wiring from `.codex/hooks.json`: the start text, the check before a tool call and the snapshot. `AGENTS.md` says they are registered after you review the hooks. The count of wired hooks in the start text does not cover them. There is no hook after a worker launch, so the launch is not journaled by itself. Where the host gives no environment file, the session line says the id was not saved, and commands that write a record, such as `journal.py --event`, need `--session`.
