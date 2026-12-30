# What a cloud session leaves behind: the measurement and the Architect's decision, 28.12.2026

The owner's word that opens this work is recorded in forge/owner-words.yaml (the record this file's work-list task names in `owner_ids`). She asked it after the Architect could not split the weekly limit between her computer and the cloud sessions: the journal names no model and nothing in the repository holds a cloud session's tokens.

## What was measured

Carrier: inline scripts of session fd592104 over `logs/journal/*.jsonl` and `logs/retro/*.md` of the main checkout, 28.12.2026; a cloud session is a journal with no transcript under `~/.claude/projects` on the owner's computer (45 journals).

| question | answer | carrier |
|---|---|---|
| does a journal event name a model | no: the keys of 3,002 events of the week are ts, task, event, by, note, role, dod, issued, owns, cause, attempt, witness | the journals |
| does anything name it | the retro block's line `requests by role and model`: 33 cloud retro files have it, 8 have no such line, the other cloud journals have no retro file | logs/retro |
| are tokens kept | no. A budget mark is written only at a cap warning (139 marks in the cloud journals); `logs/budget/` is ignored by git; `archive.py` does nothing on a cloud host by its own text; the transcript stays in the container | forge/hooks/budget.py, .gitignore, forge/tools/archive.py |
| does every session close | 36 of the 45 cloud journals hold a `session_end` | the journals |
| which model led the cloud sessions of the limit week 21.12 to 28.12.2026 | coordinator requests: 5,539 on the Architect's model, 445 on the Lead's | the retro lines of the sessions that hold 639 of the week's 644 cloud dispatches |

The week's cloud requests by role and model, 13,922 in all: coordinator on the Architect's model 5,539, builder on Sonnet 3,633, critic on Opus 2,452, scout on Haiku 1,090, designer on Opus 448, coordinator on Opus 445, scout on Sonnet 182, builder on Opus 133. Priced at what a local request of the same role and model cost over 30 days (`C:\Users\i_mas\token-usage\detail.json`), about 54% of those tokens fall on the Architect's model: an estimate, not verified, it assumes a cloud request costs what a local one does. The sums themselves are the owner's usage and are not written in this repository.

## What is not fitted to a cloud session

Not recorded at all:
1. the model of a session and of its workers, in the journal;
2. the tokens of a session, anywhere in the repository;
3. the close of a session that ended with no `session_end` (9 of 45).

Held only by a rule line with no code (forge/CLOUD.md says `discipline; no detector` itself):
4. the Lead's model at a cloud start: the measured outcome is the last row of the table;
5. the take of the brief's records and their landing on `origin/main` before the start, and the ownership a `cloud:` note gives.

Done by hand at every start or every pull request (as forge/CLOUD.md tells it; not measured again here):
6. the Python 3.12 environment and its PATH prefix before every command;
7. the three stores, which GitHub cannot merge;
8. one branch and one pull request per session, no branch deletion;
9. no search of past conversations, no message to the Architect on the owner's computer, retros left on session branches.

## Decision

This task covers rows 1 to 3 and the detector of row 4. Rows 5 to 9 stay as they are until a measurement shows what they cost; they are listed so that the next reading of forge/CLOUD.md starts from them.

1. One home: the journal. `journal.py --event session_end` folds the session's own transcripts by the one transcript road (band.py) and writes into its event the tokens by role and model, split into input, output, cache write and cache read, with the request count. No transcript on the host: the fields are absent, never zero.
2. The model is known from the first tool call: the budget hook, which already reads the transcript then, writes one `session_model` event per session and per worker, naming role and model. On a cloud host, when the role is `main` and the model is the Architect's while the brief is a Lead's track, the same line is shown to the session: that is the detector of row 4. It refuses nothing.
3. A session that never reaches `session_end` loses at most one step: the budget hook writes a spend mark of the same form as its cap mark each time the session's spend passes a step; the step is a data row beside the caps.
4. The retro keeps its request line; it gains no token line (one home).

## Acceptance

By the next cloud session that lands: the repository alone answers which model each role ran on and how many tokens of each kind it spent. For one local session the journal's figures agree with a count of its transcript by `C:\Users\i_mas\token-usage\window.py` within 5%. The executor copies that script into the repository's measure tree first, so the count has a carrier inside the repository.

## The text of a cloud session for the memory search (added the same day)

The owner's second word of the day on cloud sessions (the record the second task of this file names in `owner_ids`): the memory is a search over all sessions, and a cloud session's text is not among them.

Measured 28.12.2026 from the owner's computer:
- the app's tool that reads a cloud session (`list_events` of the cloud-sessions connector) returned the text of a cloud session that ended on 25.12.2026: the coordinator's messages, its tool calls and their output, each with its time; by its own description it gives no subagent's text and cuts a long row at about 15,000 characters, a page is at most 100 events. Only a model session can call it, no script;
- the id it needs stands in the commit messages the cloud host writes (a `claude.ai/code/session_...` line);
- the archive holds no cloud session (the manifest's stores: claude-projects, codex-sessions, claude-app-sessions);
- the repository is public, and the archive is not for git by the owner's word W-265: a cloud session never commits its transcript.

Read in the host's documentation the same day by a subagent, not measured: `claude --teleport <session id>` loads a cloud session's conversation into the terminal of a clean checkout of the same repository whose session branch is still on the remote; whether a transcript file appears on the computer is not said; no interface is documented that lists cloud sessions or reads their events from a script; the host keeps a transcript for a limited time and a deleted session's events are gone. Two `claude/` branches stood on origin at the measurement, so the teleport road is closed for most ended sessions.

Decision:
1. The text is pulled to the owner's computer and lands in the archive; it never travels through git.
2. First the one experiment: teleport one session whose branch still stands, in a clean clone, and look for its transcript under the host's projects folder. If a file appears, the archive takes it with no new code and the road is teleport at the end of each cloud track, before its branch is removed.
3. Otherwise the road is the reading tool: a light local session pages each cloud session not yet in the archive, the ids from the commit messages, once a week and before a cloud session is deleted; the executor measures whether the search reads tool output of a local transcript and adds a source if it does not.
4. The other half: a cloud session cannot search the memory at all. The starter runs `memory.py find` for the brief's subject on the owner's computer and puts what it found into the brief; a cloud designer's `not searched: cloud host` line then names what the starter searched.

## The memory section after two experiments and the owner's two cases (added late the same day)

The owner named when she works in the cloud (the record W-921SKE): to spare her computer, which is then at hand, and on a trip, when it is not; a pull after every session and a search by the starter both need the computer.

Experiment 1, teleport, run by the owner in a clean clone (`claude --teleport` of the session whose branch is `claude/friendly-bohr-y5t9ea`): the branch was checked out, and no transcript appeared: no project folder for the clone under the host's projects folder, none of the five transcripts changed in the 90 minutes around it came from it, no journal in the clone. The teleport road is closed.

Experiment 2, the reading tool in a subagent on the lightest model: the tool was available after one load by name; six calls of 100 events read the whole session (19 minutes of work, 141,150 characters of rows, 91 rows cut at their start) in 68 seconds for [private] tokens with cache, a few cents at list prices (measure/rates.yaml). The text then stood in the subagent's transcript. `memory.py find` for the session's first words did not find it: the search reads no tool output of a subagent's transcript.

Decision, replacing items 2 and 3 above:
1. The road is the reading tool. A model session only pages; a script with no model takes the rows out of the pulling subagent's transcript and writes one text per cloud session into the archive folder as a new store, which the search reads. A long session is paged by several subagents, each from the cursor the one before ended on. The rows cut at their start stay cut: the coordinator's own messages are whole, and they are what the search is for.
2. A pull is a catch-up, not an end-of-track step: it takes every cloud session whose id stands in a commit message and whose text is not in the archive. After a trip one run takes them all. It must run before the host drops the text; the host's limit is not measured, so the first run after a trip reports any session it could no longer read.
3. The procedure is a skill, and its worker is a light agent that has the reading tool; the scout has Read, Glob and Grep only and stays as it is.
4. On a trip a cloud session searches the registries, which travel in the repository; the conversations it cannot search. Two things could change that and neither is decided here: a tool inside a cloud session that reads another cloud session (the next cloud session checks whether it has one, one call), and a private repository of the memory's texts attached read only, which the owner's word W-265 forbids today and only she can allow.

## The private repository of the memory's texts (added 28.12.2026, late)

Item 4 above left a private repository of the texts undecided; the owner said yes (W-925SKE), and D-175SKE amends D-35 for the texts alone. Measured before her word (carrier: the archive folder on her computer, 28.12.2026): the texts the search reads are 10.8 MB in 61 files, the earliest from 27.11.2026, about 2.6 MB when compressed as git does; a search over all of them took 2.1 seconds; the largest text, a four-day session, is 2.3 MB. The originals (694 MB of xz) and the index and models (1.86 GB) are not needed for the search and stay on the computer.

Order of the work: one experiment first, whether a cloud session can read a second private repository of the owner (not measured; the docs were not read for it); then a credential scan with redaction before every push, the push as part of the memory tool's refresh, and the cloud road of the search. What the repository cannot give: on a trip it holds what was pushed before she left, and a cloud session's own text reaches it only through the catch-up pull of item 2.
