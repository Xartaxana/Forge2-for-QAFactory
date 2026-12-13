# Seams file: specs 1a and 1b of the dashboard carry (L-440AMX), Lead's rulings 13.12.2026

Both drafts follow this file; a fork ruled here is not reopened by either draft (COORDINATOR, Delegation and roles: parallel designers).
Drafts: `forge/specs/20261213-free-request-ticket-spec.md` (1a, t-10257AMX), `forge/specs/20261213-dashboard-cost-capture-spec.md` (1b, t-10258AMX). Plan: `forge/specs/20261213-dashboard-carry-plan.md` v5, seam S1-S5.

## Rulings on the forks the drafts returned

| fork | ruling | why |
|---|---|---|
| 1a F1 / plan S3: where 1a's lines live | (a) one request journal `<work_root>/requests/journal.jsonl` for the three kinds | `collect.py path` finds the open request by session; a `LOCAL-<n>` needs no story folder; one file for 1b to read |
| 1a F2: what the 300 B bound (success 4) covers | (a) the TICKET block's two lines; the open-task list, printed only when a number is assigned, has its own cap (head + at most 10 x 100 B) | the list is the W-543PKP match's material, not accounting text |
| 1a F3 = 1b F1: the exit-check line of an agent-led stage | 1b adds one `exit_check` journal line on C3-3, its identity from `journal.session_identity()`, 0 tokens, nothing printed | success 2 is 1b's; plan S1 corrected: no card produced this line |
| 1a F4: owner of the profile row `session_id_from` | (a) 1a writes the row; 1b reads it | its writers read it at write time; one writer of one row |
| 1a F5: the N-R line | (a) 1a writes it whole | one writer of one line |
| 1a F6: the free PDCA spec cites r2 ids (R7, R10) | (a) its session re-points them to C3-2 K20, C4-9 K15 and spec 1a; a work-list record names it | another session's text (another node's zone) |
| 1a F7: `--new` on `run_stage.py start` | (a) dropped: a flow with no number starts with `--story LOCAL-<n>` of the free request it came from | one numbering road, no counter file |
| 1a F8: landing order on C4-5, C4-6 | the Lead applies both specs' card pairs in one move, 1a first, then 1b; every OLD re-grepped before its pair; a miss returns, never a guess | both edit the same cards |
| 1b F2: the end build clause in `collect.py path` | (a) 1b's node N6 owns one clause after 1a's `path_end` line; built after 1a | one writer per clause |
| 1b F3: how the page place is hidden from git | (a) the dashboard folder's own `.gitignore` holding `*`, written when the folder is created, never re-created; C4-14 Delivers 8 unchanged | covers installs of any age; plan v5 line on the install's ignore row corrected to this |
| 1b F4: ticket time | (a) union of the rows' intervals | parallel work is not counted twice |
| 1b F5: the plan's wait on a Codex transcript measurement | (a) 1b is accepted with Codex `unmeasured`; the measurement is node N8, before phase 1в | the plan's success 5 allows `не измерено`; the measurement needs a Codex host |

## Still true from the plan

S2 (fields: ticket, UTC time, session identity; never a join by time alone), S4 (a rewrite is an appended line, last wins), S5 (the ticket is a measurement no gate reads, D-41) stand as written.
