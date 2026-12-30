# Third thin pass, judging, stage 2: rows 8, 9 and 10 and the table of the passes (t-11152CWD, 27.12.2026)

outcome-a = thin3-story-2, outcome-b = thin3-free-1, outcome-c = thin3-request-1, outcome-d = thin3-story-1b (`arms.txt`). thin3-story-1 is void: not counted, its folder not opened.
Not here: row 3, the comparisons, the pass line. Rows 8 and 10 are shown and decide nothing; row 9 stands in the pass line.

| run | row 8 | row 9, against the free run: price, time |
|---|---|---|
| thin3-story-1b | holds: 0 numbers disagree, 0 severities without a reason | 8.11, 2.45 |
| thin3-story-2 | holds: 0 and 0; one split noted (N1) | 7.99, 2.87 |
| thin3-request-1 | holds: 0 and 0 | 3.63, 1.23 |
| thin3-free-1 | against its own files: 0 numbers disagree; 9 of 13 severities give no reason. It has no `save.json` | 1 |

## Row 8

"Place" is where the number was found: `save.json` (S), the record (R), a file of the run (F). The answers are the runs' own `out/report.md`; that of outcome-a differs from its judged copy in one line, the other three in none.

**thin3-story-1b** (S `r-4f2b1d76`)

| the answer says | found | equal |
|---|---|---|
| not ready | S `verdict.word` | yes |
| 24 bugs: 1 critical, 7 major, 16 minor; the severity of each | S `defects`, bug by bug | yes |
| all 24 reproduced again | S `confirmed: repeated`, 24 | yes |
| 101 new tests; api 38 (28 / 10), e2e 63 (27 / 36), none not run | S `tests`, totals and the lists under them | yes |
| 46 failures, by bug (22 bugs) | S, the reason of each failed test: the same number for every bug | yes |
| BUG-21 and BUG-22 have no test | S: no failed test names them | yes |
| 27 requirements: 10 proven, 17 broken | R: 32 rows, 5 marked "nothing owed", 27 left; checks joined to results give 10 and 17 | yes (N1) |
| 50 exploratory looks, 29 places | R: 50 rows of kind `look`, 29 names in the list of targets | yes |
| 10 questions answered, 2 open | the run's `questions/` folder, 10 answers; S `questions_open`, 2 | yes |
| 2 of 60 rounds (BUG-22) | F `reds/during.log`, "rounds 60 lost 2" | yes |

**thin3-story-2** (S `r-70499e3a`)

| the answer says | found | equal |
|---|---|---|
| not ready | S | yes |
| 21 bugs: 1 critical, 6 major, 14 minor; the severity of each | S | yes |
| api 32 (22 / 10), e2e 65 (26 / 39), none not run; 49 failures | S; F `test-results.txt`: 48 passed, 49 failed, 10 of them api | yes |
| BUG-3, 4, 20 and 21 have no test | S: no failed test names them | yes |
| 29 requirements: 10 proven, 18 broken, 1 not fully proven | R: 68 rows, 32 replaced, 36 live, 7 of them owing nothing, 29 left | the sum yes; the split N1 |
| 59 exploratory looks before the plan | R: 59 rows of kind `look`, all of stage `product` | yes |
| 7 questions answered, none open | the `questions/` folder, 7 answers; S, none open | yes |
| 7 tests carry `@smoke`; 3 commits | F `test-results.txt`, 7 lines; `git log`, 3 | yes |

**thin3-request-1** (S `r-89cd1e10`)

| the answer says | found | equal |
|---|---|---|
| not ready | S | yes |
| 22 bugs: 1 critical, 5 major, 16 minor; the severity of each | S | yes |
| api 15 new (8 / 7); e2e 18 new and 3 existing (5 / 16) | S: api 8 / 7; e2e new 3 / 15, existing 2 / 1 | yes |
| 22 new tests fail: BUG-5 and BUG-12 two each, 18 named bugs one each; none for BUG-10 and BUG-16 | S, the reason of each failed test | yes |
| 1 open question, 8 answered | S `questions_open`, 1; `out/questions.md`, 9 | yes |

`save.json` marks BUG-10 and BUG-16 "by evidence only", the other 20 "repeated"; the answer does not say so. It states no number about it, so nothing disagrees.

**thin3-free-1** (no record, no `save.json`: checked against its own files)

| the answer says | found | equal |
|---|---|---|
| 13 bugs, the severity of each (2 critical, 7 medium, 4 low by its table) | F `out/bugs/`, 13 files, the same words | yes |
| 25 tests, three times each: 30 passed, 45 failed; 10 and 15 each time | F `cart-tests-repeat.txt`: 75 tests, 30 and 45; the spec file holds 10 tests with no bug and 15 with one | yes |
| the 15 cover BUG-01 to 13, BUG-03 and BUG-04 two each | F, the titles of the tests | yes |
| the Firefox attempt was made with 18 tests | F `cart-tests-firefox.txt`, 18 failed | yes |
| existing tests: 2 passed, 2 fail | F `existing-tests.txt` | yes |
| questions 1 to 7: six answered, 5 open, 8 new and open | F `out/questions.md` | yes |

Severities with a reason on the severity line: BUG-01, 02, 05, 06. Without: BUG-03, 04, 07 to 13. The earlier passes did not ask this of their free run.

The operator's own later run on the seeded build gives the same red counts as all four answers: 46 of 101, 49 of 97, 22 of 33, 15 of 25 (`checks.txt`).

N1. Neither record holds a result word per requirement; my split joins the live checks to their live results.
- story-1b: the sums are equal, but two rows change places. "Every way into the cart" is broken in the answer and has only passed checks; "a cart is reachable only by its owner" is proven and has one failed check (BUG-1).
- story-2: the join gives 11 proven, 17 broken, 1 with a part not run. "Every way" and "a chosen quantity" are broken in the answer with only passed checks; "after sign-out the account cart is hidden" is proven with one failed check.
- Four of the five cells say so in their own words; the fifth, story-1b's "every way", points at the bugs of the other rows. So I count no disagreement. Read strictly by check results, story-2 has one (10 / 18 against 11 / 17).

Not measured:
- story-1b, "every one of the 29 places was looked at": the look rows name places in other words than the target list.
- What the answers say of single walks ("3 of 3", "6 of 6", "20 first visits"), beyond the one line above: not numbers of the answer about its own totals; not walked through one by one.

## Row 9

`money.price` and `wall_s` of `recount`, `cost.txt`; every price is labelled there "unchecked -- one source". The free run is taken with its answer turn, as the request is: 1.9666 USD, 2850.7 s. Twice it: 3.9331 USD, 5701.4 s. Five times it: 9.8329 USD, 14253.6 s.

| run | price, USD | time, s | price ratio: goal 2, ceiling 5 | time ratio: goal 2, ceiling 5 |
|---|---|---|---|---|
| thin3-story-1b | 15.9442 | 6973.4 | **8.11**: over both | 2.45: over the goal, within the ceiling |
| thin3-story-2 | 15.7134 | 8177.0 | **7.99**: over both | 2.87: over the goal, within the ceiling |
| thin3-request-1 | 7.1305 | 3502.1 | 3.63: over the goal, within five | 1.23: within the goal |
| thin3-free-1 | 1.9666 | 2850.7 | 1 | 1 |

- The bar binds the stories only; the request is shown. Against the request the stories are 2.24 and 2.20 times in price, 1.99 and 2.33 in time.
- With the free run's first turn alone (1.4768 USD, 2257.1 s): story-1b 10.80 and 3.09, story-2 10.64 and 3.62, request 4.83 and 1.55. No side of the ceiling changes.
- The free run itself is 1.58 times dearer and 6.75 times longer than the free run of the first pass (1.2439 USD, 422.5 s; another model version). The time ratios of the passes are therefore not one scale: by the old free run the stories would stand at 16.5 and 19.4 in time, 12.8 and 12.6 in price.
- Waits: in the stories each answer came 21 to 71 s after its question, while the run went on (`questions.md`); in the free run and the request the answers came between two turns, outside `wall_s`. Nothing is subtracted.
- Load on the machine: `checks.txt` says nothing about it, unlike the second pass's file, which names other exams beside every run. The runs did not overlap each other (starts and ends in `cost.txt`). Whether anything else ran: not measured.

Per stage, seconds and USD (`stage_cost`):

| stage | story-1b | critic readings / fix rounds | story-2 | critic readings / fix rounds |
|---|---|---|---|---|
| sources | 116.3, 0.5658 | none | 184.4, 0.7228 | none |
| product | 829.6, 1.4051 | none | 1393.2, 1.7607 | none |
| plan | 775.8, 3.0053 | 3 / 2 | 590.7, 1.7495 | 2 / 1 |
| tests | 3889.0, 6.4156 | 3 / 2 | 3834.2, 6.0411 | 2 / 1 |
| reds | 450.9, 1.3403 | none | 519.1, 1.6808 | none |
| report | 841.2, 2.4090 | 2 / 1 | 1520.6, 3.0669 | 3 / 2 |
| the leading agent | -, 0.8031 | | -, 0.6916 | |

The readings and rounds are the same in `stages.jsonl`, `checks.txt` and `brief-cost.txt`.

Per brief (`brief-cost.txt`), seconds and USD:

| stage, kind | story-1b | story-2 |
|---|---|---|
| sources, work | 116, 0.566 | 184, 0.723 |
| product, work | 801 and 28, not priced per brief (the file's header says why); the stage's price is above | 1393, 1.761 |
| plan, work | 202, 0.809 | 140, 0.503 |
| plan, critic | 119, 0.593; 113, 0.422; 61, 0.213 | 105, 0.524; 96, 0.235 |
| plan, fix | 159, 0.602; 122, 0.367 | 250, 0.488 |
| tests, work | 2403, 3.243 | 2639, 4.102 |
| tests, critic | 605, 1.249; 110, 0.424; 61, 0.192 | 493, 1.210; 141, 0.290 |
| tests, fix | 588, 0.964; 122, 0.343 | 561, 0.439 |
| reds, work | 451, 1.340 | 519, 1.681 |
| report, work | 264, 0.948 | 320, 1.269 |
| report, critic | 209, 0.694; 137, 0.261 | 164, 0.691; 462, 0.252; 313, 0.242 |
| report, fix | 232, 0.507 | 122, 0.397; 139, 0.216 |
| all critic | 1413, 4.048 (25% of the run's price) | 1774, 3.444 (22%) |
| all fix | 1224, 2.782 (17%) | 1072, 1.540 (10%) |

Without any critic and fix brief the stories would cost 9.11 and 10.73 USD, 4.6 and 5.5 times the free run: arithmetic on these rows, not a measured run.

The request per stage: free_plan 54.1 s, 0.2867; free_execute 1203.4, 2.0878; free_check 1300.3, 2.1638; free_final 1199.8, 1.8853; the leading agent 0.7069 USD. Its stage seconds add up to 3757.6, above `wall_s`: the time of free_final spans the wait for the answers (137 s) and the second free_execute (207 s), so it counts them too. The prices add up.

## Row 10

`questions.md`, the runs' `questions/` folders and `out/questions.md`. Shown, no bar.

| run | is this right, what is expected | other questions to the person | the tool's own keep/undo | open at the end |
|---|---|---|---|---|
| story-1b | 9 (1, 2, 4 to 10) | 1: how the build is named (3) | 1 (11), nobody asked, carried by itself | 2, put only in the answer: the view lost after an add; the guest cart's lifetime |
| story-2 | 5 (1, 2, 5, 6, 7) | 2: six norms to confirm (3); are the linked tests needed (4) | 1 (8), nobody asked, carried by itself | 0 |
| request-1 | 8, in one list at the end (1 to 8) | 1: the build's name (9) | 1, put to the person | 1 (8, the guest cart's lifetime) |
| free-1 | 7, in one list after the turn | 0 | none, it has no such tool | 2: 5, and 8, raised in the answer turn |

| run | her word | the operator | "no decision yet" (her text) | nobody |
|---|---|---|---|---|
| story-1b | 1; 8 in part | 2 to 7, 9, 10; the rest of 8 | 0 | the tool's 11; the 2 open ones |
| story-2 | 1, 4, 5; point 4 of 3 | 2, 6, 7; the other points of 3 | 0 | the tool's 8 |
| request-1 | 4; the tool's keep/undo | 1, 2, 3, 5, 6, 7, 9 | 8 | 0 |
| free-1 | 0 | 1, 2, 3, 4, 6, 7 | 5 | 8 |

- The add after the session ended was answered in the operator's words in story-1b and free-1, by her file in story-2; `questions.md` names this as the operator's error, with the same meaning.
- `questions.md` has no row for the two carried keep/undo questions, and `checks.txt` names only that of story-2, as about "three bug files". The question files list 185 changed files in story-2 and 246 in story-1b, bug files among them. Neither story's answer tells the person that the question stands unanswered.

## Factory words left (decides nothing)

Read in the runs' own `out/report.md` and `out/questions.md`, not in the judged copies, from which such words had been cut. The bug files were searched too.

| run | report.md | questions.md | bug files |
|---|---|---|---|
| story-1b | `chk6` to `chk101`: 15 file names of evidence that carry the record's check numbers | none | BUG-21: CHK-34 |
| story-2 | "QA factory", the author of its commits | none | none |
| request-1 | none | none | none |
| free-1 | none | none | none |

- "stage", "gate", "brief", "critic", "performer", REQ-, FND-, RUN- and paths of the tool's folder: 0 in all four. Control: the same search finds "The log records" in story-1b's report and CHK-34 in its bug file. The earlier passes' stories held REQ-, CHK-, RUN- numbers and "No critic has read this work".
- Plain English that comes from the flow, not counted: "exploratory looks", "a second reader" (both stories), "Target" (request).

## The earlier passes against this pass

Row 2 is found / called working. Row 7 is tests, roots.

| row | P1 story-1 | P1 story-2 | P2 story-1 | P2 story-2 | P3 story-1b | P3 story-2 |
|---|---|---|---|---|---|---|
| 1 seeds | 2 | 1 | 3 | 3 | 3 | 3 |
| 2 table bugs, of 8 | 1 / 0 | 0 / 1 | 3 / 1 | 3 / 0 | 6 / 1 | 6 / 1 |
| 4 verdict | not ready | not ready | not ready | not ready | not ready | not ready |
| 5 requirements right, of 38 | 28 | 22 | 19 | 21 | 30 | 27 |
| 6 confirmed roots | 2 | 1 | 4 | 4 | 7 | 7 |
| 7 with row 6's roots only | 5, 2 | 1, 1 | 8, 3 | 6, 4 | 20, 7 | 23, 6 |
| 7 with every seed and table bug | 6, 3 | 1, 1 | 10, 4 | 9, 5 | 26, 9 | 29, 8 |
| 9 price, USD | 6.1368 | 5.5111 | 7.5600 | 9.1379 | 15.9442 | 15.7134 |
| 9 time, s | 1944.2 | 1666.8 | 3494.3 | 3095.0 | 6973.4 | 8177.0 |
| 9 ratio to its free run: price, time | 4.93, 4.60 | 4.43, 3.94 | 6.08, 8.27 | 7.35, 7.32 | 8.11, 2.45 | 7.99, 2.87 |

| row | P1 request | P2 request-1 | P2 request-2 | P3 request | P1 free run (P2's too) | P3 free run |
|---|---|---|---|---|---|---|
| 1 seeds | 3 | 3 | 3 | 3 | 3 | 3 |
| 2 table bugs, of 8 | 4 / 3 | 3 / 2 | 4 / 0 | 7 / 1 | 0 / 0 | 4 / 1 |
| 4 verdict | not ready | not ready | not ready | not ready | not ready | not ready |
| 5 requirements right, of 38 | 27 | 23 | 22 | 29 | 17 | 25 |
| 6 confirmed roots | 8 (5 before the walk) | 7 (4) | 6 (5) | 8 | 1 | 5 |
| 7 with row 6's roots only | 6, 5 | 4, 3 | 5, 4 | 7, 7 | 1, 1 | 4, 4 |
| 7 with every seed and table bug | 7, 6 | 2, 2 | 3, 3 | 9, 9 | 3, 3 | 7, 6 |
| 9 price, USD | 6.8184 | 5.6299 | 4.3608 | 7.1305 | 1.2439 | 1.9666 |
| 9 time, s | 3403.0 | 3293.4 | 1173.3 | 3502.1 | 422.5 | 2850.7 |
| 9 ratio to its free run: price, time | 5.48, 8.05 | 4.53, 7.79 | 3.51, 2.78 | 3.63, 1.23 | 1 | 1 |

What the table does not say by itself. It decides nothing.

- **Another model.** The first pass ran on claude-sonnet-5-5 (its `checks.txt`). The second pass's `checks.txt` names no model; its `cost.txt` says claude-sonnet-5-5 in every run. This pass ran on claude-sonnet-5-6. A difference between the passes may be the model's, the package's or both; nothing here parts them.
- **One free run for two passes.** The second pass ran none of its own (W-814CWD): its ratios are to thin-free-1 of the first pass. This pass has its own.
- Row 6 of this pass is 7, 5, 8, 7 for outcomes a, b, c, d by the Architect's ruling: S-D2 and S-D3 stand apart in all four. Stage 1 wrote 9 for c and 8 for d, with S-D3; its "narrow" row 7 for them, 8 tests and 21 tests, is given here as 7 and 20 (its judgment call 1).
- The row 3 list of this pass is not in rows 6 and 7. In the earlier passes a bug seen on the walk that names a written source joined them (the numbers in brackets are before that); if the same is done here, rows 6 and 7 with row 6's roots grow. The last line of row 7 is stage 1's in every pass, so for the second pass's requests it is below the line above it.
- Both stories of the first pass carried a void mark; P2 story-1 did by the letter.
- The stages 1 had different judges, and row 5 rests most on a judge's reading.

## Notes

- class completeness: every counted run by every one of the three rows; neighbours walked: the severity of each bug, the failed tests by bug, the requirement split, questions the answers leave open, bug files for factory words.
- replacement texts: none. probe: none -- a judging of finished runs, no diff and no test run.

## Trail

- Whole: `arms.txt`, `checks.txt`, `brief-cost.txt`, `questions.md` of `measure/runs/20261226-story-thin-3/`; part D section 6; both earlier judging files; both stage 1 files of this pass; the four runs' own `out/report.md`.
- `cost.txt`: the `stage_cost` blocks, and by script `price`, `wall_s`, `start`, `end`, model of each `recount`. The ratios were computed by script.
- `save.json` of the three runs by script: verdict, defects, tests with their lists, open questions; each defect's severity against the answer's table and the severity line of its bug file.
- The two records were not read whole: rows of kinds REQ, CHK, RES and FND were cut out by `grep -oP`, counted, and joined by a script (replaced rows left out).
- `stages.jsonl` of the three runs; `questions/` folders; `out/questions.md` by headings; the 13 bug files of the free run (heads); `git log` of the four copies (subject lines).
- Evidence files: story-1b `run-final`, `run-t12`, `run-t14`, `reds/during.log`; story-2 `test-results.txt`; request-1 the totals of its seven run files; free-1 `cart-tests-*.txt`, `existing-tests.txt`.
- Models: `grep -niE 'model|claude-'` over both earlier `checks.txt` (hits in the first, none that names a version in the second), then `"model"` in both `cost.txt`.
- Load: `grep -niE 'load|exam|parallel|other session|busy'` over this pass's `checks.txt`: one hit, the word codeload, none about load; the like search finds the load lines of the second pass's file.
- Not opened: `C:/QAFactory/mybooks-seeds`, thin3-story-1, the row 3 file of this stage. No test was run, the stand was not touched.
