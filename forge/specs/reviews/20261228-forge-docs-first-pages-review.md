forge docs first pages: blocker -- README.md says code stops a push of a release tag or release branch; the tag `1.0` was pushed with no owner's line. Two more README sentences tell a rule otherwise than the rule files do. Every fix is ready below.

forge/docs/README.md: blocker -- F1, F2, F3 block; F4 to F8 are fixed before merge. failure_class: capability
forge/docs/session.md: fit_with_fixes -- no blocking finding; F5 (its half) and F9 to F12 are fixed before merge.
forge/forge-docs.json: fit_with_fixes -- F13, before merge.
forge/project/project.json, forge/project/mechanisms.json: fit -- one row each; "99 lines" matches the file.
Tests (Q5): fit -- no test in the diff and none owed: text and a data file, no new behaviour of a program.
probe: none -- a docs-only diff, no new behaviour.
class completeness: axis 1 walked over both pages: calibration (F5), snapshot, BOOT.md, memory-archive, what only the chat knows (F11), Codex, limits. F5 and F11 differed; the others agree. Neighbours walked: all rows of both tables, all arrows of three diagrams, all bullets.
replacement texts: F1 to F13 re-read in place in a patched copy of both pages; not re-read: none

Reviewed: 2cfcd19e0 against b80528ca8. "Run" means the scratch project `Orchard`, made by `start_project.py` from an export of that head.

## Findings

**F1, README.md:83, blocks.** "Code also stops a push of a release tag or release branch". The pattern is `refs/tags/v.*|refs/heads/release` (pre-push, `RELEASE_REF`). Run: tag `v1.0` refused; `git push origin 1.0` printed `[new tag] 1.0 -> 1.0`. In the hook's release step, tag `release-1.0` and branch `release/1.0` exit 0 and branch `release` is refused. Also "a remote other than `origin`" is judged by address: a remote named `origin` with another address was refused, one named `backup` with the origin's address passed. Replace the paragraph:

```text
Code also stops a push of a tag whose name begins with `v`, of a branch named `release`, and of anything to another
address than the `origin` in `forge/remote.json`, when the pushed commit carries no line
`owner-word: «your words» YYYY-MM-DD`. A release under another name, a tag `1.0` for example, is not stopped. The
check is that the line is there, not who typed it.
```

**F2, README.md:120, blocks.** A rule is told as an option, and two of its three places are missing. `.claude/skills/other-vendor/SKILL.md`: "owed at three places and no others" (each spec of an idea with a goal document, a piece of more than four nodes, a release). Run: with the new project's `other_vendor_adapter: null` the command exits 2, and the skill then asks for a line `other-vendor: skipped`. Replace the bullet:

```text
- **At three points** a critic from another vendor reads too: the spec of a new idea, a piece of work cut into more
  than four tasks, and a release. This needs a program for it, named in `forge/project/project.json`; a new project
  names none, and then the session writes down that the step was skipped.
```

**F3, README.md:79, blocks.** "You decide: Priority of work". forge/COORDINATOR.md, Owner's words and questions: "agents set priorities"; calibration row PR1 watches an agent's priority. Run: `worklist.py add` by a session stored P3; after P1 was set on the board, `worklist.py set --priority P3` was refused. The code half is true, the division is not. Replace the row:

```text
| Priority of a task, when you want to set it | otherwise the agents set it; code: `worklist.py set` does not overwrite a priority recorded as yours |
```

**F4, README.md:48-58, before merge.** Two choices have no arrow. The critic of the spec always leads to a task, while the rule has a fix round and, if the architecture changed, a second reading (COORDINATOR, Critic gate). Nor is there an arrow for a failing check command, which the list below the diagram says is refused (run: exit 2). Replace the two `plancritic` lines:

```text
  spec --> plancritic{"A critic reads the spec: is it fit?"}
  plancritic -- "yes" --> task["A task is issued"]
  plancritic -- "no" --> respec["The spec is corrected"]
  respec --> again{"Did the corrections change the design?"}
  again -- "yes" --> plancritic
  again -- "no" --> task
```

and the lines `fit -- "yes"` and `judge -- "no"`:

```text
  fit -- "yes" --> check{"Does the check command pass?"}
  judge -- "no" --> check
  check -- "no" --> fix
  check -- "yes" --> accept["The session accepts it"]
```

**F5, README.md:117-119 and session.md:13, before merge.** One thing under two names. README: "the weekly reading" of how the work went; session.md: "calibration (a periodic check of the forge's own work)". A reader cannot tell they are the same. README's list is also off: "results accepted without a check" contradicts its own line 66 (code refuses a builder's result with no run), and "defects found late" is no row of the list it links (`defect_found` stands there once, in K8, for new logic slipped into a fix round). "Says when the last one was more than seven days ago" reads two ways. Run: 6 days ago, a plain date; 7 days and some hours, `overdue`. README bullet:

```text
- **Once a week** a session on the strongest model reads how the work went. This reading is called the calibration. It
  looks, for example, for results accepted without the critic they needed and for tasks rejected again and again. Its
  list of checks is in [forge/calibration.md](../calibration.md). The start text shows when the last one ran, and marks
  it overdue after seven days.
```

session.md, item 5:

```text
5. When the last calibration (the weekly reading of how the work went) ran, and the session's id.
```

**F6, README.md:32-33, before merge.** Hooks are drawn to the coordinating session and the builder only. The budget hook has no matcher and judges every worker role (caps.json: builder, scout, critic, designer). "Coding host" is said nowhere. Replace both lines:

```text
  hooks["Hooks of Claude Code or Codex, and of git"] --> lead
  hooks --> scout
  hooks --> designer
  hooks --> builder
  hooks --> critic
```

**F7, README.md:12-14, before merge.** Hook, worktree and journal are used and never said. Replace the paragraph:

```text
Some words used below. A **rule** is something the agents are told to do, and no code checks it. **Code holds** means
that a program refuses or records it. Much of the road below is rules. They are in
[the worker rules](../../CLAUDE.md) and [the coordinator rules](../COORDINATOR.md). A **hook** is a program that Claude
Code, Codex or git starts by itself at a set moment. A **worktree** is a second folder of the same git repository, on
its own branch. The **journal** is the record of tasks handed out, accepted and rejected.
```

**F8, README.md:132-133, before merge.** "You bring a table of secret patterns" does not say where. Replace the last sentence:

```text
Before the first commit you bring a table of secret patterns, `forge/project/secret-patterns.yaml`, and before the
first push you write `forge/remote.json`.
```

**F9, session.md:7, 11, 12, before merge.** "Compaction" and "snapshot" are used before they are said; compaction is never said. "In order, it prints" reads as the whole list, while the run also printed `dirty hand files:`. Replacements, line by line:

```text
`.claude/settings.json` runs `forge/hooks/session_start.py` when a session starts. In this order it prints, among other lines:
```

```text
3. After a compaction only (the coding host shortens a long conversation to a summary): the list of where to write down what so far only the chat knows.
4. The time, the last journal line, the name of the newest snapshot (the file written before a compaction) and the unfinished tasks.
```

**F10, session.md:30, 37, 80, before merge.**
- Line 30: `lines 1-149` is a length of today's rule file, retyped. Write `lines 1-<n>`.
- Line 37: "a reminder is printed. Its last section" reads as the reminder's section. Replace that last sentence:

```text
The last section of `forge/COORDINATOR.md`, about launching workers, is printed by a hook when the session first runs `dispatch.py new`, the command that issues a task.
```

- Line 80: "commands need `--session`" is too wide. Run with no id: `journal.py open` answered, `journal.py --event accept` refused. Replace the end of the sentence:

```text
the session line says the id was not saved, and commands that write a record, such as `journal.py --event`, need `--session`.
```

**F11, session.md:74, before merge.** "Write what only the chat knows into files" orders the reader; README gives the same duty to the session, as the rule does. Replace the sentence:

```text
What only the chat knows is not in the snapshot: by rule the session writes it into files, and you can ask for that before a compaction.
```

**F12, session.md:49, before merge.** "A linked worktree is removed ... when" its conditions hold: a run with every condition met and a start budget of 5 s printed `removable (not swept: start budget)`; the next start, at the default 30 s, removed it. Append to the paragraph:

```text
It can also stay until a later start, for example when this start runs out of its time.
```

**F13, forge/forge-docs.json, kind `tools`, before merge.** The glob is `*.py` of forge/tools. It misses `forge/tools/cloud_start.sh`, which the start text orders a cloud session to run, and `forge/board/serve.py`, which README tells the reader to run; so `complete` can say 100 % without them. Replace two values. Run in place: exit 0, 32 items, both named, no line unread. The last element of `command`:

```json
"import sys; sys.path.insert(0, 'forge/tools'); import glob, project; own = project.load('.')[0].get('project_files', []); [print('item ' + p.rsplit('/', 1)[1]) for p in sorted(x.replace(chr(92), '/') for g in ('forge/tools/*.py', 'forge/tools/*.sh', 'forge/board/serve.py') for x in glob.glob(g)) if not project.covers(own, p)]"
```

and `line`:

```json
"^item (\\S+?)(?:\\.(?:py|sh))?$"
```

## Standing questions

- Q1 fit to the spec: not fit -- the bar "no false sentence" fails at F1, F2, F3.
- Q2 silent points: fit -- `docs_data` still names the product's file, and mechanisms.json says that no job reads the new one.
- Q3 seams: fit -- one path added to a list, one row appended.
- Q4 class: every finding was walked in both pages (see class completeness).
- Q6 DUPLICATION AND CONSISTENCY: F5 and F11. The five list commands of forge-docs.json repeat one line (grep `project.covers(own, p)`: 5, all in this file); the reader is shared (`project.load`, `project.covers`), no second implementation.
- Q7 CODE QUALITY: none found: no function in the diff.
- Q8: line ends are LF, attribute `-text`; nothing converted.
- Q9: no ratchet row raised.
- Q10: no frame invariant touched; the only reader of the new file is `product_docs.py --data`.
- Q11: no judgment moved into code.
- Q12 One road: fit -- the commands read the key `project_files`, no project named. `ties.py --home`: `boundary: project_files + forge/forge-docs.json`, right for a file about this repository's own description. Every link and path of the two pages stands in a started export, but `forge/specs/` and `logs/journal/snapshots/`, which first use makes.

## Defects of the code, named for the Lead (proposed work-list records, owner: Lead)

1. pre-push `RELEASE_REF` lets a release tag not beginning with `v`, and a branch `release/<x>`, go out with no owner's line.
2. The shipped forge/carriers.json has no `writer` column, so every new project's start prints `dirty hand files: unknown`.
3. The start's worktree rows cut a path at 60 characters: five worktrees printed one identical path.
4. `start_project.py` prints "the commit hook refuses without it". A commit made before the first session start passed with no table (exit 0): `core.hooksPath` is not set yet.
5. The export has no sample of the secret table, and the refusal's door is "restore ... from git", where a new project never had it.

## Sentences that could not be checked

- Whether Claude Code or Codex fires the hooks, and what each does with the start text; the hooks were fed their JSON by hand.
- That Claude Code shows the excerpt's text before the first turn; that `autoCompactWindow` does what the page says; that `CLAUDE_CODE_REMOTE` is set on a cloud host (the hook's answer to it was run).
- "`AGENTS.md` says they are registered after you review the hooks": the file says so; Codex was not run.
- The archiver (README "Past conversations are kept", session.md:51): read in archive.py and memory.py, not run, since it would copy this machine's real conversations.
- That the Mermaid renders, F4 and F6 included: arrows were traced by hand.
- What sessions do by rule (the evening close, the weekly reading, the questions to the owner): read in the rule files only.
- Linux and macOS.

## Spot-checks that held

- Second `start_project.py`: exit 2, 8 of 8 targets named. Commit with no pattern table, after a session start, and push with no remote.json: refused.
- Two tasks on one file: `held: ... (open)`. An invented id: refused.
- Accept: a failing run, no run, no `--by`: each exit 2. `--by builder` with another command: accepted, "run differs" printed. Reject with no cause: exit 2.
- A write outside the owns passed the write hook; the accept printed `beyond the owns ... other.py`.
- Worktrees: resume, clear and compact removed none. A startup removed the closed, merged one with its ignored file and branch; it kept the untracked, locked, unmerged and open ones. A broken journal line kept all.
- `core.hooksPath`: unset is set; `.husky` is left.
- A 16 KB BOOT.md is printed whole (19,817 bytes); the lists are cut with marks.
- Budget hook: reminder at the first shell call and at a worker launch; the section printed at `dispatch.py new`; the main session told at 300,000 and 350,001, not at 320,000, never cut; a worker warned at 250,000, cut at 400,000; after it git status, git diff --stat, the report file and the hand-back pass, git push and another file do not.
- Compaction hook: a snapshot of four sections; with snapshot.py taken away, exit 0.
- Board: it prints its address; priority and an answer were saved, and the question's card stayed open.
- Negatives, each with a control: no `gh pr` or `pulls` in forge/tools, forge/hooks, forge/board (the same grep form finds `defect_found`); no hook at session end in settings.json (its SessionStart is there); no workflow in the export.

## Trail

- Read whole: both pages, the diff, session_start.py, start_project.py, forge/COORDINATOR.md, product-docs SKILL.md, .claude/settings.json, .codex/hooks.json, caps.json, limits.json.
- Read in part: budget.py, pre-push, pre_compact.py, journal.py, dispatch.py, worklist.py, archive.py, memory.py, retro.py, other_vendor.py, foreign_write.py, snapshot.py, serve.py; the skills idea-goal, session-handoff, other-vendor; calibration.md, CLOUD.md, AGENTS.md, the digests (lines 1-40).
- Run in the subject worktree, read only: `product_docs.py inventory --data` (exit 0; 30, 9, 2, 7, 5, 16), `ties.py --home`. After: status empty, head 2cfcd19e0.
- Run in C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11374ZSB-1: all else. The patched pages are in its `new/`, the patched data file is `fd.json`. The one server started was stopped by pid.
- `ci.py --local`: taken from the dispatch, not re-run. No CI run stood for the branch.
