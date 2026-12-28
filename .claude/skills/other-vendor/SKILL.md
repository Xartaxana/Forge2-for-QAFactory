---
name: other-vendor
description: The planned review by a critic of another vendor than the one that gave our verdict (for work our Claude critic reviewed, the model the Codex host binds to the critic), owed at three places and no others -- each spec of an idea with a goal document, a large piece (a spec or plan cut into more than four nodes) after its last node, and a release before publication (W-853YTF). Use when one of those three is planned, reviewed or closed, when asked how to run the Codex critic on a commit, or when a verdict `*-other-vendor-review.md` has to be read and marked. Never for a builder dispatch, a single node, a fix round or a re-review.
---

# other-vendor: a planned review by a critic of another vendor

Asked by the owner (W-842YTF, W-846YTF) under the condition W-853YTF: planned on large pieces, ideas or releases, never
on each builder. Ground: one measurement, made in the forge's own repository. On one accepted plan
and one accepted diff the Codex critic named 8 real points our critic had not, one of them a defect on a money path
that stood in main; a blind second pass of our own critic named 4 of the 8; the Codex critic missed our
plan review's most serious finding and all five of our code review. So it adds, and it replaces nothing. One sample:
a direction, not a rate.

## Where it is owed

Three places and no others. Each is planned: a step of its own, written with its budget in sessions in the file that
plans the work.

1. An idea with a goal document: each spec drafted from it, once, at the commit our plan critic reads, so both
   verdicts enter one fix round (a spec written in parts is one spec). The step stands at the head of that spec,
   written by the Lead before the spec goes to the critics.
2. A large piece: a spec or plan cut into more than four nodes, an idea's or not. Once, after its last node is
   accepted and before the piece is closed (its record; with none, its spec or plan marked built), on the diff of its
   nodes' paths since the commit before its first node, with its spec. Nodes land one by one as Parallel writers
   says; none is held back for this step. The step stands in that spec or plan, where it is cut into nodes.
3. A release: the package diff since the last published release, before publication. The step stands in the release
   notes file (`forge/specs/<date>-<version>-release-notes.md`).

An idea's spec and its piece are two places. Never a builder dispatch, a single node, a fix round or a re-review.
What passed its moment before this page landed owes nothing, place by place: a spec our plan critic had read, a piece
already closed, a release already published. A piece still open owes its own step even when its spec was reviewed
earlier.

## What it is not

No critic input in the sense of Acceptance: our critic stays owed where Acceptance says, and calibration check 2
does not count this verdict. Its severity is not taken over (measured: it called 12 of its 13 findings blocking, and
3 of the 11 points only it made were false or taste).

The other vendor is counted from the critic that gave our verdict. The road below is for work our Claude critic
reviewed. Where our critic ran in Codex, the Codex critic is no other vendor: the Lead leaves a work-list record
`--for lead` naming the commit and the spec, and a Claude Code session dispatches its own critic on them; that
verdict is saved and marked as steps 3 and 4 say. Work reviewed on both hosts goes to the vendor that read less of it.

## Budget

Counted in sessions. One session, measured on a 36,000-byte plan and on a 230-line diff: about 3 minutes, 5 to 7
points of one five-hour Codex window, under 1 point of the weekly window. A diff too large for one
session is cut by area, money, schema and core paths first; the step names the parts, and a part not read is named.
The reading order and the ceiling are the Architect's, until the owner's word: more than six sessions for one step
need the owner's word (six are at most 42 points of one five-hour window at the measured 5 to 7; the owner's Codex limits are small,
W-798CWD, and the project's exam of its roles, where it has one, shares them). Until the owner answers, the six run and the step names the parts left unread; for a
release they are named to the owner when the word to publish is asked. One release's diff was about 20 times the
measured one, so a release will usually meet this. One session at a time, the cheaper model first (W-798CWD): the
cheaper one was measured, one real point a review, so the step starts at the bound model. None runs while an exam
runs.

## How one use goes

1. The given, built by the command of step 2: the reviewed commit exported into a scratch folder
   (`git archive <sha>`), `task.md` and `input/` added, the folder committed locally. `task.md` at place 1 is the
   text our plan critic got; at places 2 and 3 it is a critic dispatch over that diff and its spec, its lines printed by `dispatch.py` as for our critic (the id it issues is
   journaled like our critic's: `dispatch` before the session, `return` after it, `accept` once the marks stand, each
   note naming `other-vendor`). No class of defect is named in it. The session has Read, Glob and Grep only, so four
   things change: the worktree path becomes "this folder"; "write and commit the review file" becomes "your final
   answer is the review"; a diff command becomes its verbatim output under `input/`; the commands of the given are
   run by the Lead and their output attached.
2. The session. One session through the project's adapter (`other_vendor_adapter` in `forge/project/project.json`), on the model
   `.codex/agents/critic.toml` binds, in the home that adapter is signed in to: the sandbox flag is the adapter's own `read-only`, nothing
   wider, no approval flag, AGENTS.md kept out, the home checked before and after. The command is
   `forge/tools/other_vendor.py` (its docstring holds the flags and exits): it builds the folder of step 1 from the
   commit, the spec path, the task text and the inputs, refuses an unclean folder before the session, writes the
   verdict file of step 3, and after a failed session names the vendor's session file. The program and the home are
   its arguments; how to prepare them: the page `other-vendor.md` in the `forge` folder, in a copy that has the part
   (a project's own paths: forge/project/PAGES.md, where it exists).
3. The verdict. One file a step, the parts one after another,
   `forge/specs/reviews/<date>-<slug>-other-vendor-review.md`; its first line names the model, the reviewed commit,
   the sessions spent and the parts not read (`none` when all were).
4. The marks. The Lead rereads each finding at its source and writes under the verdict one line per finding: `real`,
   `false` or `taste`, with the check. A real one enters the fix round like a finding of our critic; on work already
   accepted it is a `defect_found` line and a fix.

## When it is not run

- A step not run leaves, where it stands, the line `other-vendor: skipped -- <reason>`, whatever the reason; for a
  failed session or a spent window the reason says what was tried. After a limit look into the adapter's home: a
  `paused.json` whose reset is `unknown` refuses every later session, an exam's there too, until the Lead removes it once
  the window has reset.
- Look at the project's setting first. With no adapter (`other_vendor_adapter` is `null`) no Lead of the project can run
  one, on any machine: the command says so and exits 2, the step leaves the line above with that reason, no record is
  queued and a release does not wait.
- After exit 4, exit 5 or a traceback of the command the answer is looked for before a new session is spent: in the
  file the tool names, else in the newest `sessions/*/*/*/rollout-*.jsonl` of that home. The Lead adds it to the
  verdict by hand and counts the session; after exit 4 the part's heading line says `unproved: exit <n>`.
- With an adapter set, a Lead whose machine has no such harness (Codex is signed in on the owner's computer only, so every cloud Lead)
  leaves a work-list record `--for lead` naming the commit and the spec, not a skip line; a local Lead runs it.
  Neither an idea's fix round nor a piece's close waits for it; a release does, since its moment is before
  publication.

## State

(tool: `forge/tools/other_vendor.py` launches the session and writes the verdict; whether a planned review is run and
marked: discipline; detector: calibration row K22)
(case: a diff accepted 26.12.2026 after two reviews of ours with the resume defect in it; the other vendor's
critic named it, a run reproduced it: `defect_found` of 26.12.2026)
