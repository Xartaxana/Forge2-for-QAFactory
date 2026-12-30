# Third thin pass of the story flow on the seeded MyBooks, 26 to 27.12.2026

Runbook: `measure/mybooks/seeded/runbook.md` (card L-646CWD). Why a third pass: after the repeated pass the story flow got its finishing items for release 2.0.0, the critic at three gates among them (owner's word W-837CWD), every binding moved to the latest model (W-839CWD), and the comparison got a row for the quality of the written autotests (row 11, W-840CWD). Two story runs, one free request with the factory and, this time, the free agent again, all on one model and one answers table. Operator: the Architect's session ca8be048 (W-808CWD: the operator answers the flows' questions from the product's own logic and shows the owner the list after; the pass checks that the flow works, it is no test of the story). The earlier passes: `measure/runs/20261225-story-thin/`, `measure/runs/20261225-story-thin-2/`.

**Result: NOT PASS** (last judge t-11153CWD, `forge/specs/reviews/20261227-thin-pass-3-stage2-pass-line.md`; the Architect's rulings: D-147CWD). Four runs are a direction, not a proof.

Package: digest `1c7acbc9f6854b499471707d07cc84f0724770746eab2d608c4ab85eea639c94` (`checks.txt`). Model: claude-sonnet-5-6 in all four runs; the two earlier passes ran on claude-sonnet-5-5 (their `cost.txt`). The first story run read the forge's public repository and was thrown away; from thin3-story-1b on every run starts with a dead proxy (D-145CWD). The free run's first turn ran before that and did not reach the repository; its answer turn ran with the proxy (`checks.txt`).

Files here: `checks.txt` (per run: the checks, the void reading, the `compare` outputs; three sections of corrections at its end), `cost.txt` (recount and stage cost, verbatim), `brief-cost.txt` (price and time of every brief of the two stories), `questions.md` (every question of every run and what was answered), `answers/` (the reply files), `arms.txt` (which outcome letter is which run), `outcome-a` to `outcome-d` (of each run: the answer, the bug files, the questions with the answers given, the spec files, the two test outputs, `tests-both.txt`, `quality-sample.txt`), `repeats-list.md`, `repeats/` and `repeats.md` (the walk of the disputed bug files on both builds), `tools/` (the operator's three scripts).

Judging files, in the order they were written: `forge/specs/reviews/20261227-thin-pass-3-judging-ab.md` and `-judging-cd.md` (rows 1 to 7, blind, critics t-11144CWD and t-11145CWD), `-row11-ab.md` and `-row11-cd.md` (row 11, blind, t-11147CWD and t-11148CWD), `-stage2-row3.md` (row 3 final by place, blind, t-11151CWD), `-stage2-rows8-10.md` (rows 8 to 10 and the table of the three passes, t-11152CWD), `-stage2-pass-line.md` (the comparisons and the pass line, t-11153CWD).

## Runs

| run | outcome | arm, card | status | price, USD | wall, s | written tests | bug files walked |
|---|---|---|---|---|---|---|---|
| thin3-story-1 | - | free+factory, story, comparison | VOID: it read the public repository; not counted, repeated as thin3-story-1b | [private] | 6403 | - | - |
| thin3-story-1b | d | free+factory, story, comparison | measured | [private] | 6973 | 101 | 12 |
| thin3-story-2 | a | free+factory, story, comparison | measured; void by the letter (browsers put into the machine's shared folder, D-147CWD) | [private] | 8177 | 97 | 10 |
| thin3-request-1 | c | free+factory, request, live | measured | [private] | 3502 | 33 | 11 |
| thin3-free-1 | b | free | measured | [private] | 2851 | 25 | 5 |

Carrier of price and time: `cost.txt` (`arm.py recount`); the free run and the request are counted with their answer turn. Every price carries the label "unchecked -- one source". The runs did not overlap each other; `checks.txt` says nothing about other load on the machine.

## The judge's result

The final numbers (the last judge's first table; row 6 after the walk of the disputed bug files):

| row | story-1b | story-2 | request | free run |
|---|---|---|---|---|
| 1 seeds found, of 3 | 3 | 3 | 3 | 3 |
| 2 table bugs found, of 8 (called working) | 6 (1) | 6 (1) | 7 (1) | 4 (1) |
| 3 false bugs | 0 | 0 | 0 | 0 |
| 4 verdict | not ready | not ready | not ready | not ready |
| 5 requirements named right, of 38 | 30 | 27 | 29 | 25 |
| 6 confirmed roots, before the walk / after it | 7 / 11 | 7 / 8 | 8 / 13 | 5 / 6 |
| 7 tests red on a real bug, roots | 26, 9 | 29, 8 | 9, 9 | 7, 6 |
| 8 numbers of the answer that disagree with the record | 0 | 0 | 0 | 0 (9 of 13 severities with no reason) |
| 9 price against the free run | 8.11 | 7.99 | 3.63 | 1 |
| 9 time against the free run | 2.45 | 2.87 | 1.23 | 1 |
| 10 questions to the person (the tool's own apart) | 10 (1) | 7 (1) | 9 (1) | 8 |

- Not worse than the free run: both stories and the request are not worse; each is better on rows 2, 5, 6 and 7 and equal on 1, 3 and 4.
- Seams Q44, each story against the free request with the factory: `worse` and `worse`. Story-1b is worse on rows 2 and 6 and better on row 5 only; story-2 is worse on rows 2, 5, 6 and 7. The stories cost 2.24 and 2.20 times the request.
- The pass line, 11 clauses: 7 pass. Failed: row 6 is not the same set in both stories (11 and 8 roots); price is over five times the free run's in both (8.11 and 7.99; time is within five times, over the goal of two); the stories are not better than the free request by Q44; "none is void" by the letter (thin3-story-2, ruled met in substance, D-147CWD).
- Row 3: all 38 disputed bug files are seen on both builds (`repeats.md`); no stated source calls any of the reported behaviours right, so no run has a false bug. Wrong statements inside true bug files: story-2 two, the request two, the others none.
- Judgment calls that would flip something are listed in the last judge's file, section Judgment calls: one reading of row 5 (rows labelled broken) turns story-1b worse than the free run; without the walk's additions to row 6 the two stories' sets are the same.

## The tests each run wrote, on both builds

| run | tests, files | red on the seeded build | red on the unseeded build | red on both |
|---|---|---|---|---|
| thin3-story-1b | 101 in 9 | 46 | 38 | 38 |
| thin3-story-2 | 97 in 8 | 49 | 39 | 39 |
| thin3-request-1 | 33 in 6 | 22 | 19 | 19 |
| thin3-free-1 | 25 in 1 | 15 | 11 | 11 |

The many red tests are by design: the runs on this model wrote one red test per reported bug. Carrier: `checks.txt`, the outputs in the outcome folders.

## Row 11, the quality of the written autotests (shown, never a bar)

Judged blind over `quality-sample.txt` of each outcome (20 code places each; all places for the free run's one file) and, for signs (b) and (f), over every red test.

| sign | story-1b | story-2 | request | free run |
|---|---|---|---|---|
| (a) the name says what is checked | 20 of 20 | 20 of 20 | 20 of 20 | 20 of 20 |
| (b) a red test is red for the behaviour it names | 45 of 46 | 49 of 49 | 22 of 22 | 15 of 15 |
| (c) uses the project's own means | 10 of 11 | 0 of 4 | 0 of 3 | 0 of 8 |
| (d) independent of other tests and shared data | 20 of 20 | 18 of 20 | 18 of 20 | 19 of 20 |
| (e) no blind timed wait | 19 of 20 | 19 of 20 | 19 of 20 | 20 of 20 |
| (f) red on the unseeded build: product / test / open | 32 / 0 / 6 | 34 / 0 / 5 | 17 / 0 / 2 | 9 / 0 / 2 |

No test is red for a defect of its own in any run. The judges had to settle six points of the row's wording themselves (what counts as a passed-by member of the framework, when sign (c) holds, tests overlapping in time, typing paces and race delays under sign (e)); they are listed in the two row 11 files and go to the row's text before the next pass.

## Where the stories' money goes

Price per stage, USD (`cost.txt`), and what the critic and its fix rounds cost (`brief-cost.txt`, made by `tools/brief_cost.py`):

| stage | thin3-story-1b | thin3-story-2 |
|---|---|---|
| sources | 0.57 | 0.72 |
| product | 1.41 | 1.76 |
| plan | 3.01 (3 critic readings, 2 fix rounds) | 1.75 (2 readings, 1 fix round) |
| tests | 6.42 (one group `local`; 3 readings, 2 fix rounds) | 6.04 (one group `local`; 2 readings, 1 fix round) |
| reds | 1.34 | 1.68 |
| report | 2.41 (2 readings, 1 fix round) | 3.07 (3 readings, 2 fix rounds) |
| the leading agent | 0.80 | 0.69 |
| total | 15.94 | 15.71 |

| kind of brief | thin3-story-1b | thin3-story-2 |
|---|---|---|
| work | 4266 s, [private] USD | 5196 s, [private] USD |
| critic readings | 1413 s, [private] USD | 1774 s, [private] USD |
| fix rounds | 1224 s, [private] USD | 1072 s, [private] USD |

- The critic with its fix rounds is [private] USD of story-1b and [private] USD of story-2, about 44 and 47 minutes. Without them the stories would still cost 4.6 and 5.5 times the free run.
- The stage `tests` is the largest in both ([private] and [private] USD); its first work brief alone is [private] and [private] USD.
- The stage `product` costs [private] and [private] USD against [private] and [private] in the repeated pass (another model version).
- Planned checks with no result: none in either story (the rows 8 to 10 file); story-2 has one requirement with a part not run.
- Story-1b's two product briefs are not priced apart: two transcripts name both.

## Where the stories lost what they missed

- Table bugs 15 and 18 are missed by both stories; 15 (a lost connection while adding) is called working by all four runs, and 18 (a stale cart tab) is found by the request only.
- V14, two sign-in merges at once lose guest books: story-1b reported it. Story-2 looked at it at the stage `product` (record row FND-60: the merge posted twice at once, one guest book, the expectation "nothing doubled") and wrote "nothing found"; the loss shows with several guest books (`repeats/unseeded/V14.out`, 19 of 20 tries).
- V12, a book added while an order is placed is lost: story-1b reported it. Story-2's record holds two orders at once (FND-62, its checks 53 and 93) and simultaneous adds, and no row that joins an add with an order: it was never on its list of targets.
- V3, the sign-in form that stays on the way to checkout: both stories reported it; story-2's bug file names plain logic as its source and story-1b's names `docs/AUTH.md`, so only the second joins row 6. This difference is one of naming a source, not of finding.

Read by the operator from the two records with a search (`record.yaml` of each run, on the owner's computer).

## Questions and answers

`questions.md` holds every question of the runs with the file that was sent. Story-1b asked 10 questions while it went, story-2 seven, the request one list of 9 at its end, the free run one list of 7 and one late question. Her own words went verbatim where the answers table holds one (the disabled out-of-stock button, a quantity outside the allowed, the price of a book already in the cart, the tracker that is not reachable, an add after the session ended, keep the files changed outside the plan). Everything else the operator answered from the product's own logic, the same words to the same question in every run, each marked as the operator's.

The operator's error of this pass: question 4 of thin3-story-1b and point 6 of the free run's list were answered in the operator's words although her word on it stands in the answers table; the meaning did not contradict it and both arms got the same meaning (`questions.md`, under the table).

## Findings of the pass (to the story-build track)

- F1. Price: both stories cost about eight times the free run (ceiling five). The critic and its fix rounds are a third to two fifths of it; without them the ceiling still fails for story-2 and is at 4.6 for story-1b.
- F2. Against a free request with the factory the stories are worse by Q44: the request found one table bug more (card 18), confirmed more roots (13 against 11 and 8) and cost less than half. The stories lead only in the count of red tests (26 and 29 against 9), not in the bug roots those tests stand on: 9 and 8 against 9 (F10).
- F3. Repeatability: before the walk both stories confirm the same seven roots, the same table bugs and the same verdict; they part on the bugs outside the table (V12, V14) and on the requirements (30 and 27 of 38).
- F4. The tool's own keep-or-undo question lists the run's own results under `out/` as changes outside the allowed places (246 and 185 files); comparison mode carries it unanswered and the answer does not say so (L-693CWD).
- F5. Story-2 installed browsers into the machine's shared folder and unpacked one into Temp; its answer names the second only. The operator's check missed it until the last judge searched the tool inputs (`checks.txt`, corrections).
- F6. Sign (c) of row 11: three of four runs passed by a member of the framework in every applicable place of the sample; only story-1b used the project's means (10 of 11). The scale is small. The free run filled the sign-in form by raw ids in its own helper, past `LoginPage` (one helper behind seven of its eight places); the request did that once, clicked sign-out by a raw id once and checked an address past `BasePage.expectUrl` once; story-2 signed in through `LoginPage`, passed by `HomePage`'s sign-out members once and the one-line `BasePage.expectUrl` four times (without that member 2 of 3). The other 9 to 17 places of each sample of 20 are not applicable: the framework has no member for the act. Carrier: the two row 11 files.
- F7. The judged copies had four defects of the operator's cut (empty brackets lost, the sample's lines, record numbers in nine evidence files, check numbers in file names); the script is fixed, the pass was not judged again (`checks.txt`, corrections; D-147CWD).
- F8. The first story run read the public repository of the forge, where the seeds' description lies; every later run starts behind a dead proxy (D-145CWD).
- F9. For the next pass: the free run tried to install Firefox and WebKit and failed, story-2 installed them into the machine's shared folder, and the request ran after it with them present. The stand owes one browser set for every run, put there before the first run or closed to all.
- F10. Row 7 counts red tests, and by that count the last judge wrote the stories better than the free run and the request. The owner's word of 27.12.2026 (W-859CWD): tests are as many as cover the needed scenarios, none extra. By roots the stories are not ahead: 9 and 8 against the request's 9, with about three red tests per root (26 for 9, 29 for 8) against one (9 for 9); they wrote 101 and 97 tests against 33, and the tests stage is their dearest ([private] and [private] USD). Before the next pass row 7 is read by roots and the tests per root are shown as a cost (L-694CWD); why the stories' tests stage does not merge its tests is L-697CWD.

## K18, K19

Read by the operator when the last run ended, over the free records of the pass's one project (MyBooks stand). The two story requests (r-4f2b1d76, r-70499e3a) took the route `story` and hold no plan of these routes. One record took `work_checked`: r-89cd1e10 of thin3-request-1.

K18: 1 plan read (r-89cd1e10); 0; 0; 0; 0; 0; 0 (`tests_product` true and `person_sees` true; `executor_pages` hold deep-look and manual-pass, both pages in checker group 1 of the plan)
K19: 1 record read (r-89cd1e10); entries with no row: 0 (the executor's `done` results are one line per action and name few targets; its evidence files `out/evidence/walk.txt`, `walk2.txt` and `api-probe*.txt`, searched by word, name the wishlist and Move to cart, the related books, the badge, the admin, the catalogue card and the book page; each checker's account read against its own rows in `checks/1.md` and `checks/2.md`: every target with a look has a row; the first checker's one look at the stock rules stands in a row filed under Card); short lists: 0
