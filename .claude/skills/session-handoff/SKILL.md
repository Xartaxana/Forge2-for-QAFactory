---
name: session-handoff
description: Close-out check before a session ends -- every repo the session touched is committed and pushed, the journal is closed, accepted work stands in the committed HEAD, what only this chat knows is in its carrier, background processes are named, the retro is written, and the journal and retro are committed and pushed after `session_end` as the very last act. Use on a session-end trigger (forge/COORDINATOR.md, Journal, sessions and retro) or when the owner asks to check the handoff.
---

# session-handoff: checking a session's close-out

Goal: the next session recovers from the files alone, without this chat. The check is symmetric to boot: what the next
start reads, the close-out verifies. The outcome is a short report against points 1-6 (step 7).

## 1. Git, every repo the session touched

- In every repo this session touched (this repository, its worktrees, and any other repo under the same deployment edited this session, not only this one) `git status --short` shows no path of this session left uncommitted: commit it now; another session's dirty paths are named in the report, not committed (forge/COORDINATOR.md, Parallel writers); which repo gets no commit at all: forge/project/PAGES.md, where it exists.
- `git log origin/main..main --oneline` is empty, otherwise push.
- Unfamiliar untracked files are never swept into a commit silently: find out what they are first.

## 2. Journal closed

- `python -B forge/tools/journal.py open` lists no task of this session left without its accept or reject; a `return` alone is RESULT PENDING: the worker stopped and the acceptance is still owed. (tool: journal.py open marks it RESULT PENDING)
- A session that ends below Lead rank (degradation or mid-tier mode, .claude/agents/critic.md) says so in its `session_end` note, the journal's last event: what was done below Lead rank and what waits for a Lead. (tool: `journal.py --event lead_degraded` and `lead_restored`; detector: calibration check 5)

## 2a. Accepted work is in the committed HEAD

- For every builder `accept` of this session, the entity the witness names (a test, a function, a file, read from the accept note or the hand-back) exists in the COMMITTED HEAD of main (`git show HEAD:<path>` or a grep against HEAD), not merely in a working tree; checked BEFORE pushing.
- A divergence found is fixed the same evening: re-commit from the working tree if the diff still exists, or a `defect_found` line against the task of the original accept if it does not (`journal.py --event defect_found`, forge/COORDINATOR.md, Acceptance); never a silent re-run passed off as if nothing happened.

## 2b. Critic-trail candidates

- The handoff report lists the session's commits with no critic trail in the journal and no check from outside the builder that covers their named edges (none named: a candidate) as CANDIDATES, not a verdict, and the count of such commits by topic; the listing only reads git and the journal. The candidates and the count are read by the weekly reading of acceptances with no critic input, which reads the commits of a topic as one diff (forge/COORDINATOR.md, Acceptance; forge/calibration.md row 2). (tool: the project's `calibration_tool` (a key of `forge/project/project.json`), run as `python -B <calibration_tool> --since <session start> journal`, lists the builder accepts with no critic, of every session (none: by hand); other accepts, the Lead's own commits, the check and the topics are read by hand)

## 3. What only this chat knows

- The trigger question is answered: "is everything only I know now written down in a file?"; each item is in its carrier (forge/carriers.json or its twin in forge/project/), the state line of forge/BOOT.md is current. (partner: forge/COORDINATOR.md, Journal, sessions and retro, the "On a trigger" line)
- Every note this session saved in the app's own memory names its carrier in the repository (a record id or a file), or holds only machine paths and local processes; a note with neither gets its carrier now. (discipline; no detector) (partner: forge/COORDINATOR.md, Journal, sessions and retro, the "Knowledge lives in repo files" line)

## 4. Size and the boot chain

- `python -B forge/tools/size_ratchet.py` is green; a red row runs the boot-diet skill the same evening (it owns the reaction order; a rule line is never cut to fit without the owner's word).
- Every file forge/BOOT.md and the session-start print name still exists: a rename that does not update them breaks the next session's start. (the `refs` job checks the backticked paths of forge/BOOT.md; the names in the start print: discipline; no detector)

## 5. Background processes

- The project's own steps at a close: forge/project/PAGES.md, where it exists.
- A process tree of this session still running is stopped by pid after its command is checked, or named in the report with the reason it stays; a deliberate long run is started detached.
- Before the close run `python -B forge/tools/archive.py` in the background and wait for its last line, an hour at most, then the report says it had not ended and the close goes on (a foreground command is cut at 2 minutes),
  so the last session is in the archive. `holds the lock`: wait and repeat. No archive folder: it refuses, skip.
- Run `python -B forge/tools/spend_share.py` in the background too and wait for its last line, 30 minutes at most, then the report says it had not ended and the close goes on: it sends the token counts when
  `~/.forge/spend/setting.json` names a repository, else does nothing. Exit not 0: its last line goes into the report in
  the chat, with `<private repository>` in place of the address, never into a tracked file, and the close goes on.
  On a cloud host with that setting, first open the repository it names to the session with the `add_repo` tool, access
  push, no clone; refused: the command is run all the same and its line is reported. The owner's setting names the
  repository for this use, so naming it in that call is allowed whatever the brief says of addresses; its address still
  goes into no file, commit, pull request or message, the report in the chat included.
- A cloud card this session proposed and nobody started: withdraw it, set its records `--state open` and land that; a card the owner is to start stays
  with its takes, and the closing message to the owner names it. (partner: forge/CLOUD.md, Before the start)

## 6. Retro

- A coordinator session runs the session-retro skill now, before step 7's commit and before any compaction if one is near. (partner: forge/COORDINATOR.md, Journal, sessions and retro, the "Before `session_end`" line)
- The report line is `retro: written <path>` or `retro: skipped -- <reason>` (a worker session, or a session of a few turns). (discipline; detector: `retro.py missing`, which lists a skipped session too)
- Under a `written` line the report prints in chat the session-retro step-4 list (the important points and the owner questions); a report with the path alone is a FAIL of this point.

## 7. Outcome and the last act

- Outcome: a short report against points 1-6 (OK or FAIL for each, and what was done).
- A FAIL is fixed BEFORE the session closes, never written down as "later".
- What points 2 to 6 changed (a carrier, a fix) came after the commit of point 1: `git status --short` once more, commit and push it before the `session_end` line; the journal file and the retro file wait for the next step.
- Then `journal.py --event session_end --by <lead|architect>`, and after it the commit (`git commit -m <msg> -- <paths>`) and push of the session's journal file and retro file (logs/journal/*.jsonl and logs/retro/*.md are not git-ignored): that commit and push is the session's very last act.

## Detector

- A dirty tree or a divergence from origin at the next start means the previous session closed without this check; it is recorded as a finding, not silently absorbed. (forge/hooks/session_start.py prints `main: ahead/behind` and `neighbours: <n> live in the last 24 h` (a session with no session_end, last seen within a day) or `older sessions without session_end: <n>` (longer ago), and `dirty hand files: ...` for the hand-written carriers; any other dirty path: discipline; no detector)
