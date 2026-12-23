# Calibration 3 (the third reading), 2026-12-23

Reader: the Architect, session fb76fde5, the owner's computer. Rows: forge/calibration.md. Window: journal lines from 2026-12-15T15:04:21Z to 2026-12-23T00:40Z, 3081 lines of 9 journals (8 sessions and the git-hooks journal: `measure/runs/20261223-calibration-3/sessions.out`), 527 tasks. Every number below has its carrier in `measure/runs/20261223-calibration-3/` (the scripts of reading 2, run with the new window, and `extra_reading.out`); the two scout digests are in forge/specs/recon/20261223-calibration-3-scouts.md.

Not read, named once:
- Transcripts. Four of the eight sessions have a transcript on this computer; the largest (81af7cf6, 2173 of the 3081 lines) and three more ran on a cloud host and left none here. Rows 4, 5, 18(e), 34 are read on the four local ones. So the owner's computer does not give what L-148 waited for: finding 3.
- K2 (third reading in a row), K5's transcript half, K8's border sample, K18, K19, PR1: no script reads them and each needs an hour of reading by hand. Finding 4.
- R1 exam runs: not run, all six roles due.

## Findings and what happens to each

| # | row | finding | carrier | decision |
|---|---|---|---|---|
| 1 | 8, new | forge/calibration.md in main held the three marker lines of an unresolved merge (between rows K19 and PR1), in HEAD and in origin/main; no gate, hook or CI job saw it | `git show origin/main:forge/calibration.md` at db6253ae, lines 80, 83, 85 | fixed here (commit 95517d97, both sides kept); fix: one check for merge markers in the pre-commit gate and in CI, with the secret scan's timeout that refused a push wrongly (retro d1467a3b): L-583NRG |
| 2 | 3 | 73 tasks got two or more non-tooling rejects; the second reject is marked `converging` on 20, `last round` on 3, followed by an `escalated` line on 23, and carries no mark and no escalation on 27 (reading 2: 15 of 44). About eight of the 27 are last-round cases of 19 to 21.12, when that exception wrote a record and no mark | `extra_reading.out`, `check3_trails.out` | the rule leaks in a quarter of its cases for the second reading: by Cost of a mechanism it moves to code. fix: `journal.py` refuses a second non-tooling reject at one tier whose note names none of `converging`, `last round`, `escalating:`; with it the hint for a `--run` path in the `/c/` form (retro d1467a3b): L-584NRG |
| 3 | 4, 5, 18(e), 34, K5 | a cloud session's transcript is never on the owner's computer, so these rows will always miss the largest sessions | `sessions.out` | fix: `retro.py write` stores the session's own transcript counts (models by role, one-call share, prose lines of dispatches) in the retro file, as it already does for three counters; the reading sums the files: L-585NRG, with finding 4 |
| 4 | K2, K5, K8, K18, K19, PR1 | six rows unread; K2 for the third time. The five scripts of reading 2 ran unchanged for reading 3, so they are a tool by now; one counts sessions wrongly on Windows (prints 1 for 9) | `journal_reading.out` line 1 against `sessions.out` | fix: the scripts move to one kept script under measure/tools with the session count repaired and the row 3 marks of finding 2; a row no script and no scout reads by reading 4 is reworded or dropped there (K2 first: critics and designers make no commits in forge 2, so its reading as worded has nothing to read): L-585NRG |
| 5 | R1 | all six roles are due: 21 (scout) to 63 (Lead, Architect) edits of their texts since the last exam sha 1d371b22; the rule says three | `seeded_due.out` | the exams are owed and are a long measuring run: L-586NRG, for the Lead, after version 1.1.0 is released |
| 6 | R2 | `seeded.py live` prints `unmeasured: B18 not built` for the third reading; the tripwire is blind. The ratio it would read: 192 builder rejects of cause capability or spec to 181 builder accepts | `seeded_live.out`, `journal_reading.out` | already fixing: L-147, raised from P3 to P2 here |
| 7 | 3 | spec-class rejects: 78 (49 builder, 29 designer); the baseline of 08 to 15.12 was 25 builder and 26 designer. The builder stream doubled. The retro of 81af7cf6 names the cause itself: "спецификация (швы), не код" | `extra_reading.out`; logs/retro/81af7cf6-fd14-5e88-9c90-7ea94a74581d.md | already fixing: L-460WAS (the number goes to its note); the plan critic before code caught twelve such defects in one spec today (t-10831NRG), which is the rule working |
| 8 | K6 | 62 of 352 critic dispatches carry no `reviewed:` token (reading 2: 33 of 349). Plan reviews have no code base and are first reviews; the script cannot tell them apart | `journal_reading.out` | not a finding yet; the kept script of finding 4 splits plan reviews from code reviews |
| 9 | 34 | prose after the dispatch header: median 12 lines in the two large local sessions (86 and 9 dispatches), 3.5 and 4 in the two small ones; the target is 8; reading 2 had 11.5 | `transcript_reading.out` | not fixing: a target, not a gate; the briefs of a rush week explain seams the specs lacked (finding 7 is the cause) |
| 10 | 33(h) | eight duties stand in two files. Seven are the two sides of one duty (the worker's in CLAUDE.md, the acceptor's in forge/COORDINATOR.md) and are read by different roles. One is a true triple: "read the factory design first" in CLAUDE.md, the head of forge/COORDINATOR.md and forge/BOOT.md. No section is over 50 lines | scouts file, t-10834NRG | not fixing: three one-line pointers, each the first thing its reader meets; cutting a rule line needs the owner's word |
| 11 | K1 | one of five sampled negative claims names no control (a "none found" on code quality in the dashboard-serve r3 review) | scouts file, t-10833NRG | not fixing: one of five, inside the row's tolerance; reading 2 had 6 of 21 |
| 12 | K13, L-148 | 19 dispatches of three sessions dead since 03.12.2026 stood open; their 19 worktrees remain, 11 of them on branches with 3 to 51 commits that are not in origin/main (the preparation of the Savant exam, L-133, which landed by PR 138) | `dead_worktrees.out` | the dispatches are closed here (19 `reject` lines, cause tooling, in the dead sessions' journals); the worktrees are the Lead's to remove after one look that L-133's landed text holds theirs: L-587NRG |
| 13 | TESTING rule 5 | `go test ./tools/free` takes 291 s on this computer; it is every factory builder's narrow witness | one run, 23.12.2026 (architect-queue-5) | fix: find what the time goes to and cut it or split the package's tests: L-588NRG |
| 14 | B9 | 13 ended sessions have no retro file (reading 2: 7, reading 1: 4 of 6) | `retro_missing.out` | not fixing, counted again: the list is cumulative and holds dead and exam sessions; the three large sessions of the window wrote theirs |

Clean rows: 6 (two dispatches without accept or reject, both live today; one accept of 181 with no stored witness, a canon line), K3 (100 CI runs, none re-run, no sha red and then green), K4 (5 of 5 verdicts with a closed-word line and a trail), K11 (28 scout accepts, each names a spot check), K12 (longest CI run 8 minutes of 60), K15 (5 of 5 critic verdicts judge the builder's check; the builder half is unread), K16 (`carry.py check --source-root` green on this computer), K17 (2 reads of the evidence page against 59 retried tasks: read, so no finding), K10 (the start line named the overdue reading and L-576IMT was open).

Numbers kept for the next reading:
- Row 8: 83 commits on mechanism paths, 3 with no axis line, 5 with no tier line (reading 2: 23 of 83 with no axis line). The gate holds.
- Row 2: 36 commits over 100 non-test code lines, 34 name a task, card, review or PR in the message; 58 accepts of 181 on builder tasks have no critic dispatch on the task and say so with a basis (diffs under about 100 lines read by the Lead).
- 18(e), one-call share of turns with tools, the four local sessions: coordinator 71, 59, 50, 38 %; builder 81, 69 %; critic 80, 45, 26, 11 %; designer 69 %; scout 46 %.
- Rows 4, 5: in the local transcripts builders ran on the Sonnet family, critics and designers on the Opus family, scouts on Haiku, coordinators on Opus and Fable; no dispatch was reconciled one by one.
- B1: forge/BOOT.md is 6,068 bytes, 3,118 at its first commit e7ca670d.
- K5: cap warnings by role: unknown 19, critic 6, designer 4, builder 3, scout 1; no cut.

## B9: what got in the agents' way (retro files of 81af7cf6, aff20e1d, d1467a3b; `retro_sum.out`)

- journal.py refuses a note over 300 characters (three files and this session, twice) -- not fixing: the cap is the typed-facts rule; the refusal names the length.
- an accept refused for a `--run` path in the `/c/` form, which the command shell does not read (d1467a3b) -- fix: L-584NRG.
- the secret scan timed out and refused a clean push (d1467a3b) -- fix: L-583NRG.
- seven critic results stood RESULT PENDING after a compaction: the return written, the accept not (81af7cf6) -- not fixing: `journal.py open` prints them at every start.
- spec rework rounds, cause in the seams (81af7cf6) -- already fixing: L-460WAS, finding 7.
- foreign_write and git-hook refusals (72 and 31 in the window) -- not fixing: every file calls them right.

## Trail

- Run: the five scripts of measure/runs/20261215-calibration-2 with the window start as argument; `seeded.py due`, `seeded.py live`, `retro.py sum --since 2026-12-15`, `retro.py missing`, `carry.py check --source-root C:/QAFactory/forge-repo`, `gh run list --workflow ci.yml --limit 100`, `git branch -r --merged origin/main`; one script for the reject marks, the spec rejects by role and the open dispatches (`extra_reading.out`); one loop over the dead sessions' worktrees.
- Read: the three retro files' reasons and answers; forge/calibration.md whole; the two scout digests; the bodies of the two commits of row 2 that name no task.
- Scouts: t-10833NRG (K1, K4, K15), t-10834NRG (33(h)); one claim of each checked against its file.
- A slip of this reading: the first 19 closing lines went into this session's journal and closed nothing (the open list is keyed by task and session); they were repeated in the dead sessions' journals, and one `dispatch_skipped` line of this session is only the note about it.
