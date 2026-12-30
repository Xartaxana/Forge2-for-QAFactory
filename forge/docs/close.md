# How a session ends, and how the forge learns from it

Here "the session" is the one you talk to. What the next one reads is on [the session page](session.md), and what is kept is on [what the forge remembers](memory.md). The other pages start at [README.md](README.md).

## What starts a close

Your words do: say that you are stopping for the day or pausing, or ask the session to close. By rule, talk of a compaction (the shortening of a long conversation to a summary), a compaction you start by hand and the end of a phase of work call for it too. No program of the forge runs when a session ends.

If you just shut the window, what already stands in files stays there. What only the chat held, such as why something was done, stands in no file of the project. The conversation itself is still saved by Claude Code or Codex on your computer, and the forge can search it only if you have [a memory folder](memory.md).

## The steps of a close

The full checklist is [the handoff skill](../../.claude/skills/session-handoff/SKILL.md). In its order:

| Step | What the session does | How it is held |
|---|---|---|
| 1 | Commits and pushes its own work | rule; the next start prints how far `main` is from `origin/main` |
| 2 | Leaves no task of its own unjudged, and checks that accepted work is committed | rule; `journal.py open` lists the unjudged tasks |
| | Lists for you the commits that no critic read and no outside check covers | rule; the weekly reading takes them up |
| 3 | Writes into files what only the chat knows | rule |
| 4 | Checks size limits, and that the files named by `forge/BOOT.md` and the start text exist | rule; `size_ratchet.py` checks sizes when run |
| 5 | Stops its own background processes or names them, copies the conversation if you have a memory folder, and sends the token counts if you have [named a repository for them](spend-devices.md) | rule |
| 6 | Writes the retro; a session of a few turns may skip it and say why | rule; `retro.py` counts part of it |
| 7 | Reports to you, commits and pushes what steps 2 to 6 changed, adds the `session_end` line to the journal, with the token counts of a Claude Code session unless [`journal_tokens`](journal.md) is false, then commits and pushes the journal and the retro | rule; `journal.py` refuses a `session_end` with no note or no name of who closed |

The `session_end` line proves little. In a trial `journal.py` accepted it from a session with a task still unjudged, and from one with no retro file.

## When the close was missed

```mermaid
flowchart TD
  ended{"Is the session's last journal line, a hook's model and token marks aside, a session_end?"}
  ended -- "yes" --> quiet["The next start does not list it as a neighbour"]
  ended -- "no" --> wrote{"Did it write any other journal line?"}
  wrote -- "no" --> unseen["The neighbour lines do not name it"]
  wrote -- "yes" --> day{"Was the last one within 24 hours?"}
  day -- "yes" --> row["The next start lists it: five rows by default, then a count"]
  day -- "no" --> count["The next start only counts it among older sessions"]
```

Lines from a scratch project, shortened, where a session `monday` stopped without a close:

```text
now: ... | last: <time> return <task> by lead | ... | open: <task>@monday RESULT PENDING
main: ahead 1, behind 0 of origin/main (no fetch)
neighbours: 1 live in the last 24 h
- monday last <time>: open <task>; takes none
dirty hand files: forge/BOOT.md; unknown -- not there: forge/specs
```

`RESULT PENDING` means a worker handed back and nobody judged the result. "Takes" are work-list cards the session holds. "Dirty hand files" are hand-written files of the forge with changes not committed. The `main` and dirty-file lines are printed after a clean close too.

## The retro

The retro is a short look back at what got in the agents' way. It is written in one file, `logs/retro/<session>.md`, while the reasons are still in the conversation. See [its skill](../../.claude/skills/session-retro/SKILL.md).

- **Code counts** from the journal, for example, tasks handed out, accepted, rejected and retried, warnings and cuts at a worker's limit, and refusals by hooks. Where Claude Code's transcript of the conversation is on the computer, it also reads from it, for example, commands that discard what git cannot bring back.
- **The session writes** a reason for each count above zero and answers five questions: what it had to find out itself, what it read and never needed, whether refusals were right, which decisions it is unsure of, and which questions to you are open.

| Command (after `python -B forge/tools/`) | What it does |
|---|---|
| `retro.py write <session>` | makes the file, or refreshes its counts and keeps the text |
| `retro.py check <file>` | recounts what this computer can count; fails if those counts differ, and only prints missing reasons and answers |
| `retro.py missing` | lists sessions with journal lines and no retro file |
| `retro.py sum --since <date>` | adds up the retros whose first day is that day or later |

By rule, a point that asks for a fix says whether a work-list card asks for it, a commit already made it, or neither. It is not fixed from the retro, unless it blocks the current work. The weekly reading groups the points and decides.

By rule, you are told one short list: at most five important points, and every open question to you.

## The weekly calibration

The calibration is a weekly reading of how the work went, to find broken rules and mistakes that repeat. By rule the Architect, the session on the strongest model, does it.

The start text says when it last ran:

```mermaid
flowchart TD
  journal{"Is there a journal yet?"}
  journal -- "no" --> unknown["calibration: unknown"]
  journal -- "yes" --> ever{"Was a reading ever recorded?"}
  ever -- "no" --> overdue["Marked overdue"]
  ever -- "yes" --> old{"Is the newest more than 7 times 24 hours old?"}
  old -- "yes" --> overdue
  old -- "no" --> fine["Its time and age, with no mark"]
```

In a trial, a reading five minutes short of seven days showed as `6 days ago`; five minutes past, as `7 days ago -- overdue`. By rule, when it is overdue the session tells you once and opens a work-list card for the Architect, if none is open.

The [list of checks](../calibration.md) looks, for example, at:

- results accepted without the check or critic they needed, and tasks never judged;
- tasks rejected twice and not moved to a stronger level;
- whether the models that ran are the ones set;
- what the retros say got in the way.

A new project names a counting tool: `python -B forge/tools/calibration.py --since <date>` prints counts for some checks, and the rest are read by hand. If the key `calibration_tool` in `forge/project/project.json` is `null`, all are counted by hand. A new project also has no page of earlier readings; by rule the first reading makes `forge/project/calibration-history.md`.

At the end, by rule, the Architect writes down what it found and adds a `calibrated` line with `journal.py`. That line is what resets the date.

## What you do

1. Say that the session ends.
2. Read the list it gives you and answer its questions.
3. When it says the calibration is due, [switch to the Architect](roles.md).

## What no code holds

- Nothing starts a close, and nothing runs the steps for you.
- No program writes the retro by itself, and the start text does not list missing retros.
- A `session_end` line does not show that the steps were done.
- No schedule starts the calibration, and no program checks that anything was read before a `calibrated` line: a note of one letter was accepted in a trial.
- Telling you, and opening the card for the Architect, are left to the session.
