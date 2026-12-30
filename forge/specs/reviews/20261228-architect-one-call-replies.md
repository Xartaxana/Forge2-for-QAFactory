# One-call replies: the measurement and the Architect's decision, 28.12.2026

The owner's word that opens this work is recorded in forge/owner-words.yaml (the record this file's work-list task names in `owner_ids`). Her words answer the Architect's line that the rule "independent calls go out in one message" (CLAUDE.md, Worker duties) is not held.

## What was measured

Carrier of the numbers: `C:\Users\i_mas\token-usage\drill.py drill.json 2026-11-29`, run 28.12.2026 over the local Claude Code transcripts of this computer (`~/.claude/projects`), replies of 29.11.2026 to 28.12.2026, each reply counted once by its message id.

| | main sessions | subagents |
|---|---|---|
| share of the replies | 37% | 63% |
| replies with one tool call | 72% | 82% |
| replies with two or more | 15% | 17% |
| share of the input-side tokens paid | 57% | 43% |
| mean context a reply pays for | [private] | [private] |

Every reply pays for the whole context again, so a call that could have gone out with its neighbour costs one more context: about [private] tokens in a main session, about [private] in a subagent.

A second count, an inline script of session fd592104 over the same transcripts (not deduplicated, so shares only): a read-only call right after another read-only call, both alone in their replies, is 11% of main replies and 16% of subagent replies. The chains are searches, not the bundle the Architect first assumed (journal, work list, git): in main sessions the most frequent pairs are grep then sed, grep then grep, sed then grep, sed then sed; in subagents Grep then Grep, grep then grep, cat then cat, Grep then Read. 550 runs in main sessions are ten or more one-call replies long.

## Decision

1. No new rule line. The rule stands and is not held; rules_worker has 7 bytes left (size_ratchet.py, 28.12.2026). The hold is code.
2. The act-time detector. The pass that already reads the transcript before a tool call (forge/hooks/budget.py) also counts replies that carry exactly one read-only call (Read, Grep, Glob, or a shell command that only reads: grep, sed -n, cat, head, tail, ls, wc, git status, log, diff, show). At the third in a row it prints one line, once per streak: the next independent reads go out in one message, or the search goes to a scout. It never refuses a call.
3. The dispatch print. `dispatch.py new` prints the manifest's read list with the words "read in one message" as the first step of every brief. No role file grows.
4. The Lead's own searches. A search of more than two steps in a main session is a scout's work: the same search costs 2.2 times less a step there. This is the existing delegation, named here as the reaction the detector line points to.
5. The gatherer command for the Lead's start bundle is dropped: the measurement does not show that bundle among the chains.

## Acceptance

Not by tests alone: by the same count one working week after the change lands, on local transcripts of that week. The change holds if the share of one-call replies falls in both columns and the detector's line is followed by a multi-call reply in most of its firings; it is taken out if the shares do not move. The executor copies `drill.py` into the repository's measure tree first, so the count has a carrier inside the repository.

## What this does not cover

The largest loss the same measurement shows is the length of main sessions (55.7% of tokens in replies with a context of 200 K or more). That is a separate decision and is not opened here.
