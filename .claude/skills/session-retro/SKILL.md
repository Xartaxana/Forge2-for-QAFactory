---
name: session-retro
description: End-of-session retro of a coordinator session (the Lead or the Architect) -- what got in the agents' way and where the forge or the product can be optimised. Counts come from forge/tools/retro.py, the reasons from the session's own context; the result is ONE file logs/retro/<session>.md plus a short list of its important points said in chat, never a node. Use before a compaction, from session-handoff step 6, or when the owner says "retro".
---

# session-retro: what got in the way, written while the reasons are in context

Goal (the owner's word 17.11.2026): find what hinders the agents and where the forge or the product can be optimised.
The reasons live only in this session's context, so the retro runs HERE, before a compaction and before the session
closes; a week later the transcript still shows what happened but not why. A retro entry is raw material, not a task:
nodes are opened only after the weekly reduction has merged the repeats and chosen a SYSTEMIC fix.

## 1. Counts by code

- `python -B forge/tools/retro.py write <session>` creates or refreshes logs/retro/<session>.md with its counts block; never count by reading the transcript; `retro.py check <file>` recounts the block byte for byte.

## 2. Reasons and answers

- A reason per non-zero counter and an answer per question of the file (Q1-Q5); every item carries a NUMBER where one exists (turns, tokens, repeats -- from step 1, or `not measured`; with `journal_tokens` of `forge/project/project.json` false, a share in place of a sum of tokens used), the CARRIER (file and line, hook, tool, dispatch id) and where the fix belongs: code / rule text / spec / tool / nothing. An empty answer is `nothing: <why>`, not left out. (partner: forge/COORDINATOR.md, Journal, sessions and retro, the "Before `session_end`" line)
- The reason of `destructive commands` says, per detail line or per group of like lines, what was discarded and where it still exists (a commit, a branch, a copy) or why it was throwaway;
  work that was lost is an item of its own; a line that destroyed nothing is named `false finding: <form>`; lines past the `[cut` marker are named by their number and what the session knows
  of them.
- An item whose fix belongs to code, a rule text, a spec or a tool ends with one of three: `-> L-<n>, <state>` when a work-list record asks for the same fix (the state as the list prints it: open, in_work, held, done, dropped; several such records are all named); `-> fixed: <commit>` when this session already fixed it and no record carries it; `-> no record` when neither is true.
- Search with `python -B forge/tools/worklist.py list --all --grep <text>`. It finds one exact piece of text, so try at least two different words, in English as well as in the entry's language, before writing `-> no record`. When it prints many records, use a rarer word and read the texts: a record that only shares the word is not a match.
- The ending only links. A retro point does not become a task by being written here; the weekly reduction decides that (step 5). (case: the owner's question of 02.12.2026)

## 3. One file

- One file per session, no money figures.
- The entry is written in the language of the session's chat, the project's `chat_language` (a key of `forge/project/project.json`) or English.

## 4. Say it in chat

- The file alone does not reach the owner: say ONE short list in plain words, each item one line with its number, where the fix belongs and, when it has one, its step 2 ending -- at most five IMPORTANT points, and every open question to the owner, none dropped. (partner: forge/COORDINATOR.md, Journal, sessions and retro, the "Before `session_end`" line)
- The important points are picked by these marks, in this order: what stopped the work or cost a rejected attempt; the largest counts of step 1; a gate or hook that refused wrongly (Q3); a decision the session took itself and is not sure about (Q4).
- No item under these marks is said as `retro: nothing important -- <why>`; everything else stays in the file.

## 5. Nothing is fixed from the entry

- Do not open findings or nodes, edit rules, or fix anything from the entry in this session: a patch per entry per session is exactly what this skill must not produce.
- One exception: a defect that blocks the session's own current work is fixed on the usual road, and the entry says so.

## 6. Commit

- The retro file is committed with the session's last journal commit, after `session_end` (session-handoff step 7).

## Weekly reduction

- The Architect reduces the entries at the weekly calibration (forge/calibration.md B9: `retro.py sum --since <last reading>`, `retro.py missing`): items grouped by class of the product or the forge, not by session or file; per class one line `fix: <node>` / `already fixing: <node>` / `not fixing: <reason>`. The ending is a pointer, not a decision: every item is read and counted in its class, whatever its ending. A record that is `open`, `in_work` or `held` gives `already fixing: L-<n>`. A `done` record settles the class only if the item happened before that fix; if it happened after, the fix did not hold and the class is decided again. A `dropped` record or `-> no record` means nobody is fixing it: the class is decided here.
- A `not fixing` class stays on record between readings, so that the next entry of the class raises its count instead of reopening the analysis. The class lines persist in the `B9 classes` list of the project's page that forge/calibration.md names (row B9).
- A class with one entry gets no node until it repeats, unless the entry names a defect that stopped the work.
- The questions to the owner that the entries left unanswered go to the owner in one list at that reading.

## Detector

- A skipped retro shows as session-handoff step 6's `retro: skipped -- <reason>` line, and as a session on the `retro.py missing` line written in the B9 reading.
- An item whose fix place is not `nothing` and that has no `->` ending shows at the weekly reduction, which reads every item (discipline; no code check).
