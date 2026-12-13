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

## Rulings after the critics r1 (13.12.2026)

Reviews: `forge/specs/reviews/20261213-free-request-ticket-review-r1.md` (1a), `forge/specs/reviews/20261213-dashboard-cost-capture-review-r1.md` (1b).

| finding | ruling | why |
|---|---|---|
| 1a r1 F5 = 1b r1 F1: two session identities (1a `session_id_from` + `journal.session_identity()`, 1b `session_env` + `host_adapter.session_id()`) | ONE: the profile row `session_id_from` (written by 1a) and the one function `journal.session_identity()` (1a). 1b drops `session_env` and `host_adapter.session_id()` and calls `journal.session_identity()` everywhere, its exit-check line included | AR-5 one road; seams 1a F3, 1a F4 |
| 1a r1 F2 = 1b r1 F2: no session id from the profile | the value is never a bare `unknown`: with no profile id, `journal.session_identity()` returns `printed:<id>`, a unique id the free-start command prints once (plan S2), and the same process passes it on; two sessions never share it. 1b's charset admits the `printed:` form, and the W-546PKP fallback searches the transcript for that printed id | two sessions with no id must not close each other's requests; the fallback must be reachable |
| 1b r1 F5: the dashboard folder created by more than one node | one function creates `<work_root>/dashboard/` and writes its `.gitignore` `*` in the same move; every node (`rate add`, the end build, the page build, serve) calls it, none creates the folder itself | the ignore file must exist whenever the folder does (seams 1b F3) |
| 1b r1 fix G1: `dearest_stage` when money is present | (a) rank by tokens, show money beside | tokens are always measured, money only where a rate is known |
| 1b r1 fix G2: the start bound of an agent-led stage | (a) one `story_start` journal line on C4-1, identity from `journal.session_identity()` | a bound written by code the agent already calls, no agent-carried mark |
| 1b size | spec split by the Lead: part A `forge/specs/20261213-dashboard-cost-capture-spec-cards.md` (card pairs m1-m34, readers), part B the rest; text unchanged | the 40,000-byte draft cap; owns disjoint |
| 1a r1 fix F9: the 300 B bound and a long ticket | (a) at most 300 B for a named ticket up to 25 B and an assigned one up to 22 B; a longer number she named adds its own bytes, never refused | her form stands (RULES, Every form a default) |
| 1a r1 fix F10: start-load offset (RULES, Writing factory code) | (a) the addition stands without an offset: the owner approved adding this text with a bound (plan success 4, W-559AMX, W-560AMX); named to her in the PR | nothing in the `--free` output was found to remove; the bound replaces the offset |
| 1a r1 fix F11: reach of `printed:<id>` | (a) per process: a line-writing process with no profile id stores the id it prints; 1b's exit-check line prints its one id only when the profile has none | no id carried on later commands (D-69AMX) |
| 1a size | spec split by the Lead: part A `forge/specs/20261213-free-request-ticket-spec-cards.md` (part3b pairs d1-a2), part B the rest; text unchanged | the 40,000-byte draft cap |
| joint re-review r3 B1: a flow begun from a free request never got a stage 1 row | the critic's replacements (a)-(d) applied verbatim by the Lead to 1b (BOUNDS, m35, N6 and N2 tests); each OLD hit once | `story_start` becomes the start of the flow's stages on its timeline |
| joint re-review r3 B2: the transcript search matches a bare id | dropped: the error is in the safe direction (a reprint in another session leaves the request `unmeasured: ambiguous`, never wrong), and the replacement would fix printed key forms for five commands the specs do not define; the N1 builder settles the printed form under its own test | no wrong figure is possible; a key form chosen here would be a second design |

## Still true from the plan

S2 (fields: ticket, UTC time, session identity; never a join by time alone), S4 (a rewrite is an appended line, last wins), S5 (the ticket is a measurement no gate reads, D-41) stand as written.
