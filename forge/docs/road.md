# From an idea to merged work

The whole road in one picture is on [the overview](README.md). This page takes it step by step; "the session" is again the one you talk to.

## The eight steps

You need no command to begin: tell the session what you want. If the idea changes how the product works or how it is built, the rule is to take the eight steps below. In doubt, the session asks you.

A **spec** is the detailed description of what to build. A **task** is a numbered piece of work that names the files it may change and the command that checks it. A **verdict** is the critic's written answer: fit, fit with fixes, or blocker.

| Step | Who acts | What file it leaves | What you do |
|---|---|---|---|
| 1. Understand the idea | the session | the goal document is started, `forge/specs/<date>-<name>-plan.md` | answer the questions about what you mean |
| 2. Look things up | scouts | their reports, saved under `forge/specs/` | nothing |
| 3. Settle mismatches | the session | your dated answers, in the goal document | answer where the idea clashes with the code or a principle |
| 4. Agree on the goal | the session | the finished goal document, with your yes | read it, then say yes or what is wrong |
| 5. Write the spec | a designer, or the session when the spec is small | a draft in `forge/specs/` | answer what only you know |
| 6. Check the spec | a critic | a verdict in `forge/specs/reviews/` | nothing |
| 7. Cut into tasks | the session | a line for each task in the journal, `logs/journal/` | nothing |
| 8. Build, review, accept | builders, a critic, the session | code on a branch `w/<task>`, verdicts, the acceptance in the journal | nothing |

The goal document says what will be true when the work is done and how that will be measured. It lists the technical choices the session made itself, and you can cancel them.

By rule, a designer writes the spec when it has three or more numbered items or touches three or more files. A session that writes such a spec itself notes the reason in the journal.

The order of the steps is a rule. Code holds parts of step 7: `dispatch.py new` gives a task its number, and refuses one that claims a file another open task holds.

In step 8, by rule, a critic is owed where acceptance takes judgment, and always for a data schema, money and the core of the product. The details of steps 1 to 4 are in [the goal document skill](../../.claude/skills/idea-goal/SKILL.md).

## Shorter roads

These are rules.

- **A small edit** gets no goal document. Small edits that hold nothing up are collected for one builder.
- **A part of an approved plan** gets no new goal document either.
- **A bug whose cause is unclear** goes to a critic before the session starts debugging it itself.

At an open choice, a repeated failure or a trial before a design, the agents follow [these short rules](../../.claude/skills/evidence/SKILL.md).

## When the result is a text

A page of notes or an answer takes the same road. Name where such texts stand and the page they are judged by in `forge/project/project.json`:

    "results": [{"kind": "a page of notes", "path": "notes", "page": "notes/RULES.md"}]

A `path` is a folder or one file, never the whole repository.

The launch text of a builder that owns such a text, or of a critic given its path, then names that page and holds the rules for a text; when the builder's return is recorded, `journal.py` prints how to accept one.

The rest is rule. A claim leads to its source, or says that it is the author's conclusion and from what; else the text goes back. The session reads the whole text; a critic too when, for example, the session wrote it. The accept line keeps what the check command prints; the command that the rule gives prints git's ids of the text and the page, so you can tell whether today's text is the accepted one; that it was read is the session's word. No program judges a text or notices that it changed. See [text-result](../../.claude/skills/text-result/SKILL.md).

## When the critic finds faults

These are rules, except where code is named.

For the spec of a new idea, the session has the faults corrected and checks them; the critic reads again only if the corrections change the architecture.

For code, a rejection is recorded with its cause: the spec, the worker's ability, the looking up, or the tools. One for the tools is not counted. A "fit with fixes" that the session agrees with is a rejection too. The fix goes to a fresh worker with the change and the verdict.

The session may check a fix itself after a "fit with fixes", when the fix does exactly what the verdict asks, adds no new logic, can be compared with a commit of the reviewed state, and the session ranks above the builder. In most other cases a critic reads the fix.

```mermaid
flowchart TD
  review{"What is the critic's verdict on the code?"}
  review -- "fit" --> on["On to the check command and acceptance"]
  review -- "fit with fixes, or blocker" --> reject["The rejection is recorded"]
  reject --> four{"Have four fix rounds failed?"}
  four -- "yes" --> top["It goes to the Architect or to you"]
  four -- "no" --> bad{"Were two rejections caused by the spec?"}
  bad -- "yes" --> designer["The designer writes the spec again"]
  designer --> rebuild["A critic reads the new spec; once the session accepts it, a builder works from it"]
  rebuild --> review
  bad -- "no" --> up{"Is it time to move one level up?"}
  up -- "yes, up to the session's own model" --> higher["A stronger model takes over"]
  up -- "yes, above it" --> judge["The Architect first judges the task itself"]
  higher --> fix["A fresh worker does the fix round"]
  up -- "no" --> fix
  fix --> who{"May the session check this fix itself?"}
  who -- "no" --> review
  who -- "yes" --> done{"Is each fault fixed?"}
  done -- "yes" --> on
  done -- "no" --> reject
```

By rule, work moves one level up after two failed attempts on one level, or when a worker says the task is beyond it. After a second rejection the work may stay on its level if its fixes are small enough for the session to check itself, or, on the session's own level, if only wording or test rows are left. A third rejection moves the work up in any case. The **Architect** is a session on the strongest model, which you switch to.

Code holds a part of this: `journal.py` refuses a rejection with no cause, a second counted one unless its note begins with a mark that says which case it is, and each later one unless it is marked as moving up. It does not move the work or refuse a fifth round.

## A critic from another vendor

By rule, a second critic, made by another company than the first (Codex after Claude, or Claude after Codex), reads at three places:

1. each spec of an idea with a goal document;
2. a large piece of work, cut into more than four tasks, after its last task is accepted;
3. a release, before it is published.

It replaces nothing. What it reads goes to that company's service and counts against your limits there; by rule one such reading takes at most six sessions unless you allow more, and names what was left unread. By rule, the session marks each finding as real, false or taste, and fixes the real ones. The critic runs through a program named in `forge/project/project.json`, and needs the other vendor's tool on a machine. By rule, a step that is not run is written down. Where the project names no such program, nothing waits for this critic; where it does but this machine has no such tool, a release waits until a session on another machine has run it. See [its skill](../../.claude/skills/other-vendor/SKILL.md).

## How accepted work reaches main

By rule, acceptance comes before the merge. For a builder's task, `journal.py` runs the check command the session names, refuses a failing run and keeps the end of its output, unless that holds what looks like a secret. It also warns about changed files that the task did not claim.

By rule, accepted work then goes to `main` soon, in a pull request of one task or a few related ones. `to_main.py`, run by the session, opens the pull request, waits for the checks of that very commit, merges it and removes the branch on GitHub and its worktree here, or says why one is left; it stops when an accept is missing, a check is red or the pull request is a draft. The local branch is the session's to delete, once local `main` holds the merge; what it leaves, [a later start removes](session.md#what-the-start-changes-on-disk) where that is safe. A merge by hand is not prevented; by rule the session then removes the worktree and both branches itself. GitHub can remove its branch after any merge: [install and update](install.md), step 5. Before a push, a git hook runs some of the checks. The workflow that the forge writes for GitHub runs on pull requests and on pushes to `main`, `release` and `v*` tags; you can also start it by hand.

## Where the road waits for you

It waits for your answers in steps 1 and 3, your yes in step 4, and any later question that only you can answer, such as one about money. By rule, a release goes out only on your word.

By rule, a question to you stops only the work that needs its answer; the rest is started in the same turn that asks. What changes when you are away is on [the overview](README.md).
