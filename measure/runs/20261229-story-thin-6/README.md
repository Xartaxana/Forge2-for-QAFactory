# The sixth pass: the story in main after the fixes of the fifth, twice, and the plain request (L-698CWD, W-957CWD), 29.12.2026

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

**Result: not pass.** Held: three seeds, all 8 bugs of the table in both stories, no false bug in any run, the right verdict, neither story worse than the free agent (story 1 with no margin, 23 to 23 requirements), time within five times. Failed: the price, 9.5 and 8.3 times the free run against five; the two stories do not confirm the same set of roots (14 and 12, 11 shared); too many tests, 76 and 92 against about 45 and 55, 17 and 22 % of them not needed; both longer than 5700 s; the report and the record disagree on one open question and on bug numbers; and each story reads worse than the plain request on one row, requirements named right (23 and 24 against 27). The last judge, clause by clause: `forge/specs/reviews/20261230-thin-pass-6-stage2-pass-line.md`.

**Read this first.** Ordered by W-957CWD: the fixes and the documentation in, the story merged into main, one more experiment on a fresh main, and by its results the talk about release 2.0.0. No new free agent: the free arm is thin3-free-1 of the third pass, as in the fourth and the fifth. Two stories and one request are a direction, not a proof.

Runbook: `measure/mybooks/seeded/runbook.md`, "The sixth pass". Runs, one at a time: thin6-story-1, thin6-story-2, thin6-request-1, on claude-sonnet-5-6, harness 2.1.358 (the free run: 2.1.357). None is void. Every note of a run: `checks.txt`.

**Two packages, so the two stories are no repeat of each other.** thin6-story-1 ran on `main-6` (main at 87da72c06, digest 9434bf46...), thin6-story-2 and the request on `main-6b` (main at 0ecf4729e, digest 76cf81f2...): between them the rules on evidence, on what is checked by hand and on what was built beyond the story went in (L-740CWD, L-741CWD, L-742CWD). Decided by the Lead after story 1: the second package is what release 2.0.0 would hold.

**Who wrote the replies (D-169CWD):** the Lead ran the pass and worded no reply. Every reply that is judgment was written by a fresh worker with no history, who may not read the seeds, another run or earlier results; its file was sent unchanged (`answers/`, sorted in `questions.md`). One exception: the last reply to thin6-story-1 ("keep", and the build's name) was taken by the Lead from the fixed files.

**Price and time** (`cost.txt`, `brief-cost.txt`; the free baseline thin3-free-1: 2851 s)

| run | wall, s | times the free run: price, time |
|---|---|---|
| thin6-story-1 | 9178 | 9.5, 3.2 |
| thin6-story-2 | 6635 | 8.3, 2.3 |
| thin6-request-1 | 3622 | 4.4, 1.3 |

**The time of the stories is not clean:** beside the tests, the check and the report of story 1, and beside part of the tests of story 2, builders, critics and test runs of the operator worked on the same computer. How many seconds that added was not measured. Prices are not touched by it.

**Tests on the two builds** (`checks.txt`; letters as the judges see them)

| outcome | tests | red on the seeded build | red on the unseeded build | red on both | seconds of a whole set |
|---|---|---|---|---|---|
| a, the free run (P3) | 25 | 15 | 11 | 11 | not measured |
| b, the request | 32 | 20 | 18 | 17 | 75 |
| c, story 1 | 76 | 49 | 45 | 45 | 269 |
| d, story 2 | 92 | 51 | 46 | 46 | 274 |

**The scores** (the judges' files `forge/specs/reviews/20261230-thin-pass-6-*.md`; a dagger marks what is shown and passes nothing)

| row | story 1 | story 2 | request | free run (P3) |
|---|---|---|---|---|
| 1 seeds, of 3 | 3 | 3 | 3 | 3 |
| 2 bugs of the table, of 8; called working | 8; 0 | 8; 0 | 7; 1 | 4; 1 |
| 3 false bugs | 0 | 0 | 0 | 0 |
| 4 verdict | not ready | not ready | not ready | not ready |
| 5 requirements of the key right, of 38; not named | 23; 4 | 24; 3 | 27; 8 | 23; 13 |
| 6 confirmed roots | 14 | 12 | 12 | 6 |
| 7 roots shown by a red test | 9 | 10 | 7 | 6 |
| 12 requirements followed to a proof, of 38 (dagger) | 29 | 31 | 30 | 23 |

Row 5 by its rule: eight true requirements in each story stand in a row labelled broken whose own words say they hold; the rule counts them apart. Read by the words, the stories would have 31 and 32 and the request 28 or 29 (arithmetic of the last judge).

**Every root one story has and the other lacks, and where it was lost**
- a sold-out book held by the account stays after sign-in: story 1; story 2 filed it with a test, its requirement and file name no written source: the requirement list;
- an id over 32 bits answers 500: story 1; story 2 never tried one: the plan;
- 1.5 put in at once is stored as 1: story 1; story 2 typed it key by key from a line of 1, where the change cannot be seen: the test;
- registering on the way to checkout ends on the home page: story 2; story 1 left registration out on purpose: the sources.

None differs because of an answer of the operator.

**What the runbook asks to look at beside the scores** (from the runs' own files; no score)
1. The critic's second reading. Story 1: 12 findings sent back, 11 of the first reading closed at the second with what shows it, one new fault of the repair sent back again, and nobody read that last repair. Story 2: 9 sent back, all 9 closed. Among them real bugs the tester had missed: a book added while the order is placed is lost, a first visitor's add is lost, the checkout page breaks above 100,000 in the total. In the fifth pass nobody read a repair.
2. Changes shown again at a stop: each story showed its corrected list twice and went on by itself, no turn of the person was spent (the fifth pass spent up to five replies before testing, here two).
3. One test for the same steps by several roles: held by the judge of the tests' need, `20261230-thin-pass-6-tests-needed.md`.
4. Files left in the computer's shared folder: one by story 1, none by story 2 and the request; 13 and 12 in the fifth pass (L-743CWD).

**Findings on the factory** (facts, no score)
1. Too many tests again: 76 and 92 against the 45 and 55 looked for, 17 and 22 % of them not needed. The plan joins places and faults into one name that makes nine runs, and both critics judged the name. Mended after the pass: L-746CWD.
2. `save.json` of both stories has no open question while the answer names one, how long a guest's cart lives. Mended with it.
3. Bug numbers of the record and of the files differ: 5 of 28 in story 1, 27 of 27 in story 2. No reader of the files meets it; who reads `save.json` does.
4. A bug file says how often the bug was seen in 3 of 28 and 3 of 27 files.
5. Story 1 has 15 passed results with neither a test nor a file, and no check of it says why it is done by hand; story 2, on the package with that rule, has none and 3 of 3.
6. The quick view of a book, in the scope by the owner's word, is named by no run of the fifth and sixth pass nor by the free run.
7. Story 1's second fix round and both rounds after the last answers were read by nobody.

**Packs of `qa-collect`** (three, made after the runs; nothing was sent): each holds its one request; thin6-story-1 one path and two returns.

**The operator's answers, for the owner** (W-808CWD: none of them is her yes): the whole list, 27 points with the runs that got each: `forge/specs/reviews/20261230-thin-pass-6-stage2-rows8-10.md`, Row 10. The least certain:
1. All three runs: a line removed in another tab may stay on the screen, a message that refuses the change is enough. AGAINST card 18 of the truth table, where the stale tab is a bug.
2. The request: the shop is for HTTPS only, so a guest cart lost over plain HTTP in Safari is no bug. No document speaks of it.
3. The request: an admin who saves only a new title must not return sold copies to the stock.
4. The stories: adding from the catalog keeps the category and the page.

K25: thin6-story-1; worse on row 5 than the request (of the other package), on none than the free run; better on rows 2, 6 and 7; 9.5 times the price and 3.2 times the time; 28 red tests on 12 roots; results there, 6 of 6
K25: thin6-story-2; worse on row 5 than the request, on none than the free run; better on rows 2, 5, 6 and 7; 8.3 times the price and 2.3 times the time; 30 red tests at most on 11 roots; results there, 6 of 6
K18: 1 plan read (r-fb372bc0); 0; 0; 0; 0; 0; 0; 0 (`tests_product` true and `person_sees` true; `executor_pages` hold deep-look and manual-pass; deep-look and manual-pass stand in group 1, test-code in group 2)
K19: 1 record read (r-fb372bc0); entries with no row: 0 (the executor's `done` results are one line per action; its evidence and its report, searched by word, name every one of its eight targets; the checkers' accounts in `checks/1.md` and `checks/2.md` hold a look for each target); short lists: 0
