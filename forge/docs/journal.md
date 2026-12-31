# How you know a piece of work is done

The journal is the forge's record of who was given a task and what became of it. Words are explained in [the
overview](README.md) and [the road to merged work](road.md).

## What the journal is

It is a set of files in `logs/journal/`, one for each session, with one line for each event. A line holds the time
(UTC), the task, the event, a name in `by` and a note of at most 300 characters. Some events add fields, for example
a reject's cause or an accept's check run.

`journal.py` adds a line at the end of a file and has no command that changes or removes one, so a correction is a
new line. The files are not in `.gitignore`: once committed, they are in git.

On a cloud host a hook also writes which model the session and each worker ran on. With the key `journal_tokens` of
`forge/project/project.json` true, the hook also writes the tokens used so far from time to time, and the
`session_end` line holds them by role and model where the computer holds the conversation (the last such line is the
session's total up to it). With the key false or unreadable, neither is written and a cap warning or cut leaves out its
spend, though it still says how much of the limit is used. The journal is in git, so set the key false where others can
read the repository and you keep your token use to yourself.

`dispatch.py new` writes the line that issues a task. In Claude Code a hook writes the line for a launch, and
another the `ask_owner` line for a question put to you through the app's question window; its note holds the first
words of the question that have no digit and are no address or path, and a session already closed gets no line. These two lines say `hook` in `by`, and the line of
`dispatch.py new` says `dispatch`: neither is a role. By rule the session records the return, the acceptance and the
rejection with `journal.py`. By rule it also records, for example, a question to you in plain chat (`ask_owner`), a worker's
job it did itself (`dispatch_skipped`), a move one level up (`escalated`) and work on a model weaker than the Lead's (`lead_degraded`).

## The life of a task

```mermaid
flowchart TD
  issued["dispatch.py new issues the number: a prepare line"] --> launched["The worker is launched: a dispatch line"]
  launched --> back["The worker hands back: a return line"]
  back --> judge{"Does the session accept the result?"}
  judge -- "yes" --> check{"Where a check command is run, does it pass?"}
  check -- "yes" --> accepted["An accept line, with the run if one was made"]
  check -- "no" --> nothing["The accept is refused, no line is written"]
  nothing --> judge
  judge -- "no" --> rejected["A reject line with a cause"]
  rejected --> again{"Is there another attempt?"}
  again -- "yes" --> renew["dispatch.py new --task, with the same number"]
  renew --> launched
  again -- "no" --> closed["The task stays closed"]
```

## Acceptance and its proof

For a builder's task the session gives the command that shows the work is done:

```text
python -B forge/tools/journal.py --session <session> --event accept --by lead --task <task> --note "..." --run "<command>"
```

When the task was issued for a card of the work list, the command also takes `--done <card>` if nothing of the card is left,
or `--left "<what is left>"`, in the chat language and up to 200 characters. A builder's accept without one of the two
is refused while the card is unfinished, unless an earlier accept of the task said it and no rejection or new launch
came since. A rejection also takes back what an earlier `--done` said of other cards: the next accept prints those that
are unfinished and not named again.

The accept does not close the card by itself: after `--done` the card is done once the work is in the main version, and
the [board](board.md) says until then that the work was not found there.

The code runs the command in the task's worktree (the one on branch `w/<task>`) where there is one, and otherwise in
your main checkout. If the command fails, the accept is refused and nothing is written. If it passes, the line keeps
the command, its exit code, the end of its output (the last 20 lines, long lines cut), the folder and the commit
that folder was on. A scout's task, for example, can be accepted with no command.

The code also refuses, for example:

- a builder's accept with no `--run`, or with no word on its card as above;
- an accept with no `--by`, or a reject with no `--cause`;
- an accept of a task whose branch holds a secret in commits not pushed yet;
- a launch, an `accept`, a `reject`, a `return`, an `escalated` or a `defect_found` line for a number that was never
  issued;
- a line typed by hand, such as an `accept`, a `reject` or a `session_end`, with a value in its note that looks like a
  secret, or an `accept` with one in its command. A launch line, which a hook writes, is not checked for one;
- a new launch of an accepted task: accepted work is not reopened.

A second `accept` of a closed task is written, and the program says that the task was already closed. When the output of
a run holds what looks like a secret, the `accept` is written without that output and says so.

For a critic's or a scout's task the program compares the files its report says it read with the ones its conversation
shows, and names those it did not find (`trail_unbacked`) or says that it could not compare (`trail_unchecked`). This is a warning;
the session judges it.

These are rules only. A critic reads the work before acceptance where judging it takes judgment. Nobody accepts
their own work, and a worker writes neither accept nor reject. `by` is the text given after `--by`: an accept with
`--by builder` was written like any other.

An accept line from a trial project, shortened:

```text
{"ts": "...", "task": "t-1ABC", "event": "accept", "by": "lead", "note": "...",
 "witness": {"cmd": "python -B -c \"print('ok')\"", "exit": 0, "tail": "ok", "tree": "...", "head": "b6b1..."}}
```

## Rejects

A reject names one of four causes: `spec` (the task was described wrongly), `capability` (the worker was not up to
it), `recon` (the looking up was wrong) or `tooling` (a tool failed). Tooling rejects are not counted as attempts.

Of what repeated rejects lead to, code holds this much. A counted reject stores its attempt number. Counting from
the task's last accept or escalation, a second one is refused unless its note begins with a mark saying which case
it is, `converging`, `last round` or `escalating:`, and each later one unless it begins with `escalating:`. When `dispatch.py new --task` issues the task again,
it prints the causes of the earlier counted rejects. What happens next, such as a stronger model or a rewritten spec,
is rule: see [the road](road.md).

A written reject whose note begins `escalating:` ends its print with the `escalated` line that is still owed. The code
does not write it for you.

At the return of a designer's task it also prints whether the draft has its memory line: `memory line: present`,
`absent in <file>` (no line opens with the word) or `not judged: <why>`. The return is stored in every case.

## A defect found after acceptance

It gets a line under the accepted task's number:

```text
python -B forge/tools/journal.py --session <session> --event defect_found --task <task> --note "builder: empty input crashes"
```

The note begins with the role concerned and a colon. The old accept line stays. The code refuses a new launch
of the accepted task, so the fix is a new task.

## Looking for yourself

Run each with `python -B forge/tools/` in front.

| Command | What it prints |
|---|---|
| `journal.py open` | unfinished tasks, for example marked `RESULT PENDING` (handed back, not judged) or `PREPARED` (issued, no launch recorded), and how often an open builder task was rejected |
| `journal.py rejects <task>` | each reject of the task: file and line, cause, role of the worker |
| `journal.py read --last 20` | the latest 20 lines as they are stored |
| `retro.py missing` | sessions with journal lines and no written look back |
| `calibration.py --since <date> journal` | counts since that day, for example accepts with no stored command run, accepts with no critic seen, defects and reject causes |

## What the journal does not show

- That the command was the right one. Another command than the task named is pointed out on screen, and accepted.
- That the command ran on committed work. In a trial a file that was never committed passed, and the line held a
  commit without it.
- What the accept printed beside the line, for example changed files the task did not claim.
- What a critic said. By rule the verdict is a file of its own.
- That the work reached `main`: an accept merges nothing.
- That no line was edited by hand: the rules say such an edit is not refused.
