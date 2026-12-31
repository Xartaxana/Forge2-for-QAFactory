# The project's calibration: its own checks, readings and history

Read with forge/calibration.md at every weekly reading, down to the readings; the last section is history. Each reading adds a line of its own under Readings (`4 on <date> (window ...): ...`), and brings the classes and their `read through` date up to it.

## The project's own checks

| check | caught case (path:line) | outcome protected | how it runs now |
|---|---|---|---|
| K16 | L-19 acceptance (t-10029XPQ): the CI runner has no old-forge source root, so the `carry` job never judges headings | the `carry` CI job stays green while a carry row cites an old heading that is not there | first catcher: none in CI (`headings not judged: no source root`); weekly, on the machine that holds the old forge: `python -B forge/tools/carry.py check --source-root C:/QAFactory/forge-repo`; a red line or a `source not judged` line for a ledger whose head `root:` names that path is a finding |
| K18 | n7-13 (17.12.2026): no checker held deep-look or manual-pass and U-D4 was missed; checker groups held deep-look in 4 of 9 n7 plans (L-497LOQ); measured for L-504LOQ: manual-pass with the executor in 0 of 9 n7-17..25 plans, in some checker group in 6 of 9 | a free request the planner calls testing (`tests_product` true) is checked with the `test_page` look; a request to test or check how a product behaves answered `false` is the leak T1 cannot see | the window's free records on route `work_checked` are read by the operator of each measuring run, that run's own when it ends (`.light-factory/free/r-*/plan.json` in the run's project): count plans with `true` lacking `test_page` in `executor_pages` or in every group (0 while T1 holds), plans with the field absent, and plans with `false` whose request asks to test or check how a product behaves, judged by the operator against `request.md` (a request only to write or fix automated tests is rightly false, L-502LOQ); a non-zero third count is a finding against L-497LOQ; also count plans with `tests_product` and `person_sees` true lacking `view_page` in `executor_pages` or in every group (0 while T1 holds), plans with `tests_product` true and `person_sees` absent, and plans with `person_sees` false whose request's subject has a screen, page, message or document a person sees (a request whose words name only a server answer or another output a program reads is counted only when its subject shows that answer or its outcome to a person), judged against `request.md` (a finding against L-504LOQ), and last plans with an action that writes or changes autotests, judged by its `id` and `what` and not by its `pages`, and no checker group that holds `test-code` (a finding against L-697CWD: r-89cd1e10 of 27.12.2026 had none, and no checker read its 33 tests); the run's `measure/runs/<date>-<run>/README.md` (made when absent) gets one line `K18: <plans read>; <the seven counts in this order>` (six in lines before 28.12.2026), over all projects of the run, each non-zero count with its request ids, an unreadable plan named, zeros when no plan took the route; weekly reading: `ls -d measure/runs/*/` for the folders dated in the window, with the earlier ones whose `README.md` was added after the last reading (`git log --since=<last reading> --diff-filter=A --name-only --format= -- measure/runs`), and `grep -H '^K18:' measure/runs/*/README.md` for their lines: the lines are cited and their findings taken; a folder whose notes tell of a free request done by the factory and which has no such line is a finding (a run that ended on or before 24.12.2026, the day of this row's commit, is only named); no measuring run of the factory in the window is said in one line and is no finding |
| K19 | n7-14, n7-15 (17.12.2026): the deep-look checker spent its whole pass on one screen of the asked scope and never opened another (L-500LOQ) | each tester of a free request covers the plan's list of targets, the main one about half of the looks, and its account closes by the list (looked, or not looked with why); T1-T3 hold the list's and the accounts' form, never whether a look was made or the list is whole | the window's free records on routes `work` and `work_checked` are read by the operator of each measuring run, that run's own when it ends (`.light-factory/free/r-*/{plan.json,work.json,checks/*.md}` in the run's project, with the evidence files the rows name and those in the record's `evidence/` and `checks/evidence/`): count account entries with `looks` 1 or more whose target no row of that tester names (a row's own words count, a file name in it too, not what stands inside the file: `result` and `evidence` of `done` in `work.json`, the rows of `checks/<n>.md`; an entry whose target a look in an evidence file of that tester in the same record shows is not counted; it is given beside the count as `in evidence only: <n>`, with its request ids), and judge each plan's `targets` against `request.md` for parts of the asked scope the list lacks; a non-zero count or a short list is a finding against L-500LOQ; the run's `measure/runs/<date>-<run>/README.md` (made when absent) gets one line `K19: <records read>; <entries with no row>; in evidence only: <n>; <short lists>` (an older line has no third part: what it says of evidence files stands in its own words, and its count can hold such entries), over all projects of the run, each entry and short list with its request id and what it lacks, an unreadable record named, zeros when no record took the routes; weekly reading: `ls -d measure/runs/*/` for the folders dated in the window, with the earlier ones whose `README.md` was added after the last reading (`git log --since=<last reading> --diff-filter=A --name-only --format= -- measure/runs`), and `grep -H '^K19:' measure/runs/*/README.md` for their lines: the lines are cited and their findings taken; a folder whose notes tell of a free request done by the factory and which has no such line is a finding (a run that ended on or before 24.12.2026, the day of this row's commit, is only named); no measuring run of the factory in the window is said in one line and is no finding |
| K23 | W-843CWD, W-522PKP; none caught yet | what other projects tell us of the factory is never read, or one loud project is taken for many | first catcher: the person who receives a pack puts it into the folder of packs outside this repository; weekly reading, the Architect: the ranking is run and read, packs read plus skipped in its head line equal the entries of the folder without same-projects.json, findings alike in meaning are joined by judgment, each cause gets a work-list record or a reason; only counts and our own words go into this repository, never a pack, its texts or a project's name; no pack in the folder is said in one line and is no finding; a last reading with no K23 line is a finding (tool: python -B measure/tools/collect_rank.py <folder>) |
| K25 | W-793CWD; third thin pass, 27.12.2026: both stories worse than a free request and over twice its price | a story is dearer than a request and must give more: no row worse, requirements and tracing better | the operator of a run with a story and a request on one task writes into its `README.md` a line a story, from the judge's table: `K25: <run>; worse on <rows or none>; better on <rows or none>; <price and time against the free run>; <red tests a root>; <results there, of 6>`; a worse row, rows 5 and 12 not better, a price or a time above five, or a result missing with no why is a finding against L-698CWD; first catcher: the Lead, who looks for the line when the judge hands back; weekly reading: `git log --since=<last reading> --name-only --format= -- measure/runs` names the window's folders, `grep -H '^K25:' measure/runs/*/README.md` the lines; such a run with no line is a finding, no such run is none (tool: none yet) |

## What the project adds to the general rows

| check | what stands here |
|---|---|
| 3 | baseline, window 08..15.12.2026 by this count, measured 2026-12-15T16:46:59Z UTC: 25 builder, 26 designer, 16 other, of 67 |
| 18 | the baseline of old check 18(e), 17-23.11.2026 (one-call turns: coordinator 85 %, builder 77 %, critic 95 %, designer 66 %, scout 22 %) |
| B9 | which commands destroy: the table of `forge/specs/20261226-retro-destructive.md`, section 1 |
| R1 | the list of the roles due: `python -B measure/tools/seeded.py due`. When the owner asks for one, the roles it prints as `due:` are run as participants of set `main` by Part B of `measure/seeded/EXAMS.md` (its steps 3 to 5 hold the commands, section 6 the rules of a run) |
| R2 | the live count: `python -B measure/tools/seeded.py live`; its baseline is the old forge's |
| K6 | 11 of 141 on 02.12.2026 |
| K24 | the first reading takes `--since f3683ee4`, the merge that brought the `docs:` line into main |
| K26 | each untrue one is named with its cause (the five of section 1 of `forge/specs/20261227-board-freshness-spec.md`); baseline 54 of 96 on 27.12.2026 |
| K29 | baseline, five weeks to 30.12.2026, before the hint: 16,759 foreground shell calls; 322 long holds (19 per 1,000); 900 holds of 60 s or longer with any timeout (54 per 1,000) (`forge/specs/reviews/20261230-notes-into-rules-plan-review.md`, N4 and its Trail) |

## Classes of entries (row B9)

B9 classes (read through 2026-12-30; reading 1: forge/specs/reports/20261208-calibration-1.md, reading 2: forge/specs/reports/20261215-calibration-2.md, reading 3: forge/specs/reports/20261223-calibration-3.md, reading 4: forge/specs/reports/20261230-calibration-4.md; the classes of the window's retro entries stand, each with its decision, in forge/specs/20261228-retro-sweep-decisions.md and forge/specs/20261230-retro-sweep-decisions.md):
- a skill names a thing by a name the spec does not use (1) -- fix: idea-goal says `variety walk` since reading 1
- a store tool's refusal is not in the retro counts (1) -- already fixing: L-88
- a superseded id reds `words.py check` wherever history cites it (1) -- already fixing: L-119, L-85
- the sealed shared stores carry a live neighbour's records (2) -- fix: L-118, forge/COORDINATOR.md Parallel writers (4)
- the dispatch hook prints `line NOT written` for a web-fetch agent (1) -- fixed: L-75
- an ended session wrote no retro (4 of 6; reading 2: 7 sessions with no file; reading 4: 2 of the window's 42 sessions, 12 in all) -- not fixing: the session-handoff skill already asks for it; counted again at reading 2
- the one-call share of turns does not fall (2; reading 1: coordinator 93 %, builder 82 %, critic 96 %; reading 2: 90 %, 93 %, 96 %; one session each; reading 4, all local sessions of the window: coordinator 80 %, builder 71 %, critic 51 %, designer 21 %, scout 32 %) -- not fixing: the measure cannot tell a dependent step from an independent one; since 29.12.2026 the budget hook's one-call line is on trial (L-729ZSB), judged at 30 firings: 20 so far, 3 followed by a reply of several calls
- a form refusal of a store tool reports one error per call, and `done` wants `--commit` (3 files) -- fix: L-458WAS
- forge/COORDINATOR.md is read whole after each compaction (4 files) -- fix: L-459WAS
- spec and draft rework rounds; 66 of 220 rejects are of cause spec (3 files and the reader's session) -- fix: L-460WAS (reading 4: 233 of 453, and row R2 says `worse` on spec rejects per builder accept, 0.59 against the line 0.39; the dear ones are statements silent on the order of events -- fix: rows F16 and F19 of the sweep of 30.12.2026; the exam of the designer and the Lead waits for the owner's word; counted again at reading 5)
- a local gate run without the base judges less than CI (2 files) -- fix: L-461WAS
- cross-repository and cloud reach is written nowhere a cloud session reads it (3 files) -- fix: L-462WAS
- dispatch lines with no role (2 files; 132 of 977 lines) -- fix: L-463WAS
- foreign_write and commit or checkout refusals (5 files) -- not fixing: every file calls them right
- the main session's context cap before a compaction (4 files) -- not fixing: the warning is the mechanism working
- journal.py refuses a note over 300 (3 files) -- not fixing: the cap is the typed-facts rule
- id-shaped text read as a card id reds CI (2 files) -- not fixing: both fixed by renaming the heading
- an accept recorded late, batched or ahead of the critic (2 files and the reader's session) -- not fixing: the rule exists; counted again at reading 3 (reading 3: seven critic results RESULT PENDING after a compaction in one session; `journal.py open` prints them at every start)
- an accept refused for a `--run` path in the `/c/` form (1 file) -- fix: L-584NRG
- the secret scan timed out and refused a clean push (1 file) -- fix: L-583NRG
- a merge with marker lines passed every gate (reading 3, forge/calibration.md) -- fix: L-583NRG
- a critic's own patch closes a blocker with no other critic (reading 4: six of 36 sampled spec rejects, three Leads; 2 retro files) -- fix: D-177EIN and row F5 of the sweep of 30.12.2026
- `escalating:` in a reject note with no `escalated` line after it (reading 4: four tasks of one Lead; 6 of 108 second rejects with no line next, reading 3: 27 of 73) -- fix: row F14 of that sweep
- the form of a registry record is found by refusals (3 files: 24, 2 and 1 refusals of `words.py`) -- fix: row F1 of that sweep
- a dispatch, an accept or a commit before the rule files are read again after a compaction (19 times in one session) -- fix: row F4 of that sweep, the reminder at the move it speaks of; a gate only if the leak outlives it
- a designer's cap warning at nearly every launch (31 at 29 launches; median peak [private] against the warn of 250K) -- fix: row F6 of that sweep
- a question asked through the app's window leaves no `ask_owner` line (2 files; dropped on 28.12.2026, taken back) -- fix: row F9 of that sweep
- an idea the owner asked to look for is rated by its size (reading 4, PR1: three of three moved by her from P3 to P1) -- fix: row F15 of that sweep
- a builder's hand-back without the claimed effect, its refuting check or what stays unproven, and a verdict silent on that check (reading 4, K15: 3 of 5) -- fix: row F19 of that sweep
- a count of `calibration.py` or `retro.py` reads a word and not the fact (reading 4: 56 accepts counted with no critic, none real of 14 read; a role named in words split in two) -- fix: rows F17 and F18 of that sweep

## Readings

Readings: 1 on 2026-12-08 (window 2026-11-27 .. 2026-12-08): check 34 median 1 of 39 dispatches; K6 20 of 201. Read on a cloud host: the transcript rows (4, 5, 18(e), 34, K5) cover one session of seven, K2 and B1 are not read; the rest is owed on the owner's computer (L-148). 2 on 2026-12-15 (window 2026-12-08 .. 2026-12-15, a cloud host again, transcript rows on one session of eight): check 34 median 11.5 of 12 dispatches; K6 33 of 349; row 8 23 of 83; K1 6 of 21; second rejects with no `escalated` next 15 of 44 tasks; K17 not counted for 5 of 5 sessions (the counter lands with PR 110). 3 on 2026-12-23 (window 2026-12-15 .. 2026-12-23, the owner's computer; transcript rows on the four local sessions of eight, a cloud session leaves no transcript here): check 34 median 12 of 86 dispatches in the largest local session; K6 62 of 352; row 8 3 of 83; K1 1 of 5; second rejects with no mark and no `escalated` 27 of 73 tasks; spec rejects 49 builder, 29 designer; K17 2 reads against 59 retried tasks; rows K2, K5 (transcript half), K8, K18, K19, PR1 not read (L-585NRG). 4 on 2026-12-30 (window 2026-12-23 .. 2026-12-30, the owner's computer, 42 sessions, 1,236 tasks, 2,490 commits; every row read but K23, with no pack; R1 only on a third run of its tool: all six roles due, 23 to 115 edits since the exam of 2026-12-25, no exam run by the owner's word W-988EIN): check 34 median 5 of 1,102 dispatches; K6 118 of 664; row 8 16 of 760; K1 1 of 5; K15 3 of 5; second rejects with no `escalated` next 6 of 108; spec rejects 233 of 453 (builder 123, designer 40, critic 47); R2 `worse`, spec rejects per builder accept 0.59; K17 5 reads against 91 retried tasks; K20 38 of 130 with the memory line; K22 three places owed; K24: number 3 0, number 4 6 of 6, number 5 216, false sentences 11 on 5 pages of ten; K25 four stories at 6.7 to 10.2 times a request; K26 2 of 10; K27 6 of 18 since the tool.

## Checks dropped, not kept, or read in another row

One row per old weekly calibration check (PROCESS/WEEKLY_CALIBRATION_PROTOCOL.md, 52 measured by `grep -cE '^[0-9]+\. \*\*' PROCESS/WEEKLY_CALIBRATION_PROTOCOL.md`; sub-letters stay inside the row). Carried = a caught case opens to a journal line or a retro file. Journal = `C:/QAFactory/forge-repo/logs/journal/dev1.jsonl`.

Rows K1 to K14 (the owner's word W-285, L-96): what the old forge held by code and forge 2 keeps as words, class 3 of forge/specs/recon/code-held-decisions-20261201.md; K15, K16, K17, PR1, K20, K21, K22, K23, K24 and K25 are new rows, not carry (walk t-9681 item 3; L-19; W-573WAS; W-578MQX; L-97; L-76; L-681YTF; L-379JGZ; L-686DJU; L-698CWD); each names who catches non-compliance first, and the weekly reading is the detector behind that catcher.

| check | why | outcome protected | how it runs now |
|---|---|---|---|
| 1 | dropped: machinery -- routing/journal check on the coordinator itself (recon C: checks 1-7) | - | - |
| 7 | dropped: machinery -- routing check on the coordinator itself (recon C: 1-7) | - | - |
| 9 | dropped: machinery -- the map polices its own maintenance (recon C: 8, 9, 12) | - | - |
| 10 | dropped: machinery -- size of the machinery (recon C: 10, 11, 17, 18(e)) | - | - |
| 11 | dropped: machinery -- size of the machinery (recon C: 10, 11, 17, 18(e)) | - | - |
| 12 | dropped: machinery -- the map polices its own maintenance (recon C: 8, 9, 12) | - | - |
| 14 | dropped: no caught case -- search `grep -ciE 'role-prompt edit|exam run' <journal>` found no line naming a catch (positive control, same shape: grep -ciE 'second road|duplicate row' <journal> (finds journal line 4721, count 4)). | - | - |
| 15 | dropped: no caught case -- search `grep -ciE 'recurring critic|repeated critic finding' <journal>` found no line naming a catch (positive control, same shape: grep -ciE 'second road|duplicate row' <journal> (finds journal line 4721, count 4)). The one hit (line 3286) is a Lead re-check of a finding, not a codification catch. | - | - |
| 16 | dropped: no caught case -- search `grep -ciE 'two-pass|external recon' <journal>` found no line naming a catch (positive control, same shape: grep -ciE 'second road|duplicate row' <journal> (finds journal line 4721, count 4)). Hits 221 and 4725 are the calibration run itself and a path note, not catches. | - | - |
| 17 | dropped: machinery -- size and cost of the machinery (recon C) | - | - |
| 19 | dropped: machinery -- hook list and liveness probe (recon C) | - | - |
| 20 | dropped: machinery -- judge, dormant, not used (recon C) | - | - |
| 21 | dropped: no caught case -- search `grep -ciE 'not in HEAD|never reached main|accepted work missing' <journal>` found no line naming a catch (positive control, same shape: grep -ciE 'second road|duplicate row' <journal> (finds journal line 4721, count 4)). | - | - |
| 22 | dropped: machinery -- ledger and kit snapshot (recon C) | - | - |
| 23 | dropped: no caught case -- search `grep -ciE 'previous run not closed|closing out the previous' <journal>` found no line naming a catch (positive control, same shape: grep -ciE 'second road|duplicate row' <journal> (finds journal line 4721, count 4)). | - | - |
| 25 | dropped: no caught case -- search `grep -ciE 'crossover' <journal>` found no line naming a catch (positive control, same shape: grep -ciE 'second road|duplicate row' <journal> (finds journal line 4721, count 4)). | - | - |
| 26 | dropped: machinery -- hand-back and digest form (recon C: 26, 28, 34) | - | - |
| 27 | dropped: no caught case -- search `grep -ciE 'permission audit found|hygiene audit found' <journal>` found no line naming a catch (positive control, same shape: grep -ciE 'second road|duplicate row' <journal> (finds journal line 4721, count 4)). | - | - |
| 28 | dropped: machinery -- hand-back and digest form (recon C: 26, 28, 34) | - | - |
| 29 | dropped: machinery -- kit snapshot, not applicable here (recon C) | - | - |
| 30 | dropped: no caught case -- search `grep -ciE 'opportunity scan' <journal>` found no line naming a catch (positive control, same shape: grep -ciE 'second road|duplicate row' <journal> (finds journal line 4721, count 4)). | - | - |
| 31 | dropped: machinery -- features and attribution (recon C: 31, 32, 33, 37, 39, 45, 49, 52) | - | - |
| 32 | dropped: machinery -- compact snapshots (recon C) | - | - |
| 35 | dropped: the catch lives only in the frozen package (A27 detectors; no package code in forge 2) | - | - |
| 36 | dropped: no caught case -- search `grep -ciE 'architecture kept|AR-[0-9]+ broken' <journal>` found no line naming a catch (positive control, same shape: grep -ciE 'second road|duplicate row' <journal> (finds journal line 4721, count 4)). | - | - |
| 37 | dropped: machinery -- worktree sweep (recon C) | - | - |
| 38 | dropped: no caught case -- search `grep -ciE 'asked a person before|investigate before ask' <journal>` found no line naming a catch (positive control, same shape: grep -ciE 'second road|duplicate row' <journal> (finds journal line 4721, count 4)). | - | - |
| 39 | dropped: machinery -- remainder executor (recon C) | - | - |
| 41 | dropped: machinery -- the judgment census is old-package machinery; forge 2 has no census test (ci-jobs.json carries none) | - | - |
| 43 | dropped: machinery -- no old tests in forge 2 (C1-1 carry map, fp:A17) | - | - |
| 44 | dropped: no caught case -- search `grep -ciE 'delivered as .yes|non-real side' <journal>` found no line naming a catch (positive control, same shape: grep -ciE 'second road|duplicate row' <journal> (finds journal line 4721, count 4)). | - | - |
| 45 | dropped: machinery -- worktree base mismatch (recon C) | - | - |
| 46 | dropped: machinery -- task id race, routing ids (recon C: 46, 48) | - | - |
| 47 | dropped: no caught case -- search `grep -ciE 'scoreboard missing|scoreboard' <journal>` found no line naming a catch (positive control, same shape: grep -ciE 'second road|duplicate row' <journal> (finds journal line 4721, count 4)). The 8 hits place or draft the scoreboard carrier; none is a defect it caught. | - | - |
| 48 | dropped: machinery -- journal by code, merge road (recon C: 46, 48) | - | - |
| 49 | dropped: machinery -- Architect tier (recon C) | - | - |
| 52 | dropped: machinery -- retro reduction (recon C) | - | - |
| K7 | covered by check 4 (old tier_echo.py: the worker's actual model) | - | check 4 |
| K9 | covered by check 2 (old r3_integration_check.py: a commit with no critic where one was owed) | - | check 2 |
| K14 | not kept: no rule today (old pi_run_guard.py: a foreign worker's launch with a trail check) | - | returns as a rule and a row when a foreign worker is launched |
| 18(a)-(d) | dropped: machinery -- economic trend (recon C) | - | - |
| 33(a)-(g) | dropped: machinery -- piles and batches (recon C) | - | - |
