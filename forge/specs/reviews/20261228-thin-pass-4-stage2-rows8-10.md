# Fourth thin pass, judging, stage 2: rows 8, 9 and 10 and the table of the passes (t-11337CWD, 28.12.2026)

outcome-a = thin4-story-1, outcome-b = thin3-free-1, outcome-c = thin3-request-1, outcome-d = thin4-story-2 (`arms.txt`).
**Two of the four are runs of the THIRD pass:** thin3-free-1 (it uses no package) and thin3-request-1 (made with the third pass's package). They are marked "(P3)" below. The plain request of this pass's package is not measured: thin4-request-1 and thin4-request-1b are void.
Not here: row 3, the comparisons, the pass line. Rows 8 and 10 are shown and decide nothing; row 9 stands in the pass line.

| run | row 8 | row 9, times the free run: price, time |
|---|---|---|
| thin4-story-1 | one number disagrees with `save.json`: open questions, 0 against 1. The answer is right, the file is older. 0 severities without a reason | **5.63**, 1.40 |
| thin4-story-2 | holds: 0 and 0 | **5.67**, 1.54 |
| thin3-request-1 (P3) | taken over: holds, 0 and 0 | 3.63, 1.23 |
| thin3-free-1 (P3) | taken over: 0 numbers disagree with its own files; 9 of 13 severities give no reason; it has no `save.json` | 1 |

## Row 8

S = `save.json`, R = the record, F = another file of the run. The answers are the runs' own `out/report.md`. They differ from the judged copies in two lines (story-1) and one line (story-2), all of them masked words of the person, no number.

**thin4-story-1** (S `r-8fd88338`)

| the answer says | found | equal |
|---|---|---|
| not ready | S `verdict.word` | yes |
| 20 bugs: 1 critical, 9 major, 10 minor; the severity of each | S `defects`, bug by bug; the 20 bug files | yes |
| api 34 new (25 / 9), e2e 62 new (30 / 32), none of them not run | S `tests`, totals and lists | yes |
| existing login and admin tests not run | S: 2 existing, not run | yes |
| run9 55 passed, 36 failed; run10 5 failed, 3 older ones passed | F, both logs | yes |
| every failure belongs to one of the 20 bugs, each bug has a failing test | S, the reason of each of the 41 failed tests: all 20 bugs, no other | yes |
| 50 requirements: 28 held, 22 broken; its table has the same split | R: 61 rows, 11 replaced, 50 live | the sum yes; the split N1 |
| the second reader found 4 more bugs (13 to 16) | R: 4 findings sent back as bugs, FND-59 to 62 | yes (N2) |
| **open questions: none** | S `questions_open`: **1**, the Enter key in the quantity field | **no** (N3) |

**thin4-story-2** (S `r-92a0b637`)

| the answer says | found | equal |
|---|---|---|
| not ready | S | yes |
| 18 bugs: 2 critical, 7 major, 9 minor; the severity of each | S; the 18 bug files | yes |
| api 14 (11 / 3), e2e 51 (23 / 28), existing 2 passed | S; F `run4.txt`, 2 passed | yes |
| 31 failures, all of them bugs of the list | S: 31 failed tests, all 18 bugs, no other | yes |
| 7 tests after the answers; run10 9 passed, 11 failed | F `run10.txt`; `runs.jsonl`: 7 first runs | yes |
| 40 requirements: 21 proven, 19 broken | R: 48 rows, 8 replaced, 40 live | yes (N1) |
| double click: 3 of 5 on a card, 3 of 3 on the wishlist; 7 of 7 with a pause | F `second-tester/look3.txt`, `look4.txt` | yes; the answer names only `look4.txt`, the first two stand in `look3.txt` |
| 1 open question | S `questions_open`, 1, the same one | yes |

**Checks planned and run:** neither answer states a number, so nothing can disagree. The records hold 36 and 37 live checks (1 and 3 of them manual) with 84 and 82 expected results. Each has a live result; one is "not run" (story-1, confirming a changed total), and that answer says so.

**Severities:** every one of the 38 bug files gives its reason on the severity line. One place is weighed differently: an order that takes books added while checkout is open is critical in story-2 (its bug 11) and major in story-1 (BUG-17).

**The operator's later run** on the seeded build gives the same red counts as both answers: 41 of 96, 31 of 65 (`checks.txt`).

N1. The records hold no result word per requirement.
- By the requirements each live bug names: story-2 gives exactly the 19 broken rows of the answer. Story-1 gives 21; the 22nd ("cart page says a book is out of stock") is named by the text of its own failed check.
- By joining every requirement to every result of its checks: 19 / 31 and 16 / 24. This is too coarse, for one check serves several requirements.
- Three rows held in story-1 have a failed result that names them in its text: the current price, the merge within stock, the deactivated session. The failed part of each has its own broken row in the answer, so I count no disagreement. Read strictly, story-1 is 25 / 25.

N2. `save.json` names the second tester as finder of six bugs, 18 and 20 too. Those two reached the person as questions and became bugs by the replies, so "4 more" agrees with the record.

N3. `save.json` was written at 03:49; the reply came at 03:50 and the answer was brought up to date at 03:51 (local time). `out/questions.md` also says none. The late reply is in none of the 14 knowledge rows of `save.json` either (search "Enter": 0; control "art", for Cart: 6).

Beside the count: story-2's bug numbers in the answer are those of its files; S and R use others for 13 of the 18 (bug 2 is BUG-14 there). The answer never uses the inner numbers.

Not measured: numbers about single walks other than the double clicks above ("5 rounds", "3 s later").

## Row 9

`money.price` and `wall_s`, `cost.txt`; each price is labelled "unchecked -- one source". The free run is taken with its answer turn, as the third pass did: 1.9666 USD, 2850.7 s. Twice it: 3.9331 USD, 5701.4 s. Five times it: 9.8329 USD, 14253.6 s.

| run | price, USD | time, s | price ratio | goal 2 / ceiling 5 | time ratio | goal 2 / ceiling 5 |
|---|---|---|---|---|---|---|
| thin4-story-1 | 11.0790 | 4001.9 | **5.63** | over / **over by 1.25 USD** | 1.40 | within / within |
| thin4-story-2 | 11.1410 | 4392.3 | **5.67** | over / **over by 1.31 USD** | 1.54 | within / within |
| thin3-request-1 (P3) | 7.1305 | 3502.1 | 3.63 | over / within | 1.23 | within / within |
| thin3-free-1 (P3) | 1.9666 | 2850.7 | 1 | | 1 | |

- The bar binds the stories only. **Both are over the price ceiling and within the time goal.**
- Against the request (P3) the stories are 1.55 and 1.56 times in price, 1.14 and 1.25 in time.
- **Void, counted nowhere:** thin4-request-1, 0.906 USD, 193.6 s; thin4-request-1b, 0.838 USD, 186.8 s. `money.price` is unmeasured for both, since the request did not end; the two prices are `harness_cost`.
- Waits, from a stop to its reply: 612 s and 582 s in all. From start to end the runs took 4423 and 4799 s, so `wall_s` leaves out 421 and 407 s. How the rest splits between waiting and work is not measured.
- Load on the machine: `checks.txt` says nothing of it; not measured.

Per stage, seconds and USD. The seconds of a stage run from its first start to its closing gate, waits and nested steps included, so they add up to more than `wall_s`. The prices add up.

| stage | story-1 | story-2 |
|---|---|---|
| sources | 384.3, 0.7762 | 354.6, 0.8044 |
| plan | 343.6, 0.7934 | 388.7, 0.9116 |
| test | 2378.7, 4.5848 | 2701.8, 4.4105 |
| check | 676.5, 1.7238 | 842.9, 1.8841 |
| report | 864.3, 1.3809 | 949.9, 1.4375 |
| the leading agent | -, 1.8200 | -, 1.6928 |

Critic readings and fix rounds (`stages.jsonl`, `brief-cost.txt`; the same count in both stories):

| part | how often | story-1: s, USD | story-2: s, USD |
|---|---|---|---|
| the second tester's look and walk | 1, in two briefs | 498.7, 0.9023 | 638.2, 0.9534 |
| the critic's reading | 1 | 177.8, 0.8214 | 204.6, 0.9307 |
| fix round after them (10 and 12 findings) | 1 | 491.4, 0.9211 | 507.8, 1.0605 |
| round after the last answers: tests, then the report again | 1 | 399.1, 1.5378 | 575.6, 1.5852 |

Nobody reads the fix round or the last round again; both answers say so. Arithmetic on these rows, not a measured run, the leading agent's share left in: without the last round the stories would stand at 4.85 and 4.86 times the free run; without both checkers and the fix round, at 4.29 and 4.17.

## Row 10

From `questions.md` and the runs' `questions/` folders. Shown, no bar.

| run | the tool's own questions | the run's questions: is this right, what is expected | the run's other questions | open at the end |
|---|---|---|---|---|
| story-1 | 6: requirement list twice, check plan twice, keep or undo twice | 10 | 1: the build's name | 0 |
| story-2 | 6: the same | 9, one of them a gap it only named | 1: the build's name | 1: one book fails to load and the whole cart page is replaced |
| thin3-request-1 (P3) | 1: keep or undo | 8 | 1 | 1 |
| thin3-free-1 (P3) | none, it has no such tool | 7 | 0 | 2 |

Who answered:

| run | her word whole | her word in part, the rest the operator's | the operator alone | nobody |
|---|---|---|---|---|
| story-1, the tool's | keep, twice | the first list | the first plan | **the second list and the second plan** |
| story-1, the run's | 1 | 3 | 7 | 0 |
| story-2, the tool's | keep, twice; go on, twice (fixed files of the answers table) | the first list | the first plan | 0 |
| story-2, the run's | 1 | 4 | 5 | the open one, put only in the answer |

The two runs of the third pass are taken over from its rows 8 to 10 file.

- **Two of story-1's stops were closed by its leading agent, not one.** The changed requirement list was closed 6 s after it was raised, the changed check plan 3 s after. The README names the first only, and `questions.md` has a line for neither. Story-2 waited for the person both times.
- Each story's last reply ends with "From now on run stories here without the stop after the check plan". It is the runbook's fixed sentence, neither an answer to a question nor quoted there as her word. Both answers present it as the person's.

### The operator's answers that rest on no word of the owner

For the owner. None of them is her yes. In brackets: the run and what the answer decided.

The operator's alone:
1. When stock falls below what is in the cart, the cart page must keep the chosen number, say how many are left, and say when the book is sold out (both stories; a major bug in each). **The third pass told the free run and the request the opposite: a missing warning in the cart is no bug by itself, if checkout gives the reason.** The README's list does not name this one.
2. Five unwritten norms apply: a failed add is never shown as success; messages stay readable; only the owner sees or changes a cart; adding does not change the catalog view; a deleted book never breaks a cart (story-1).
3. At sign-in a number may be lowered to the stock and a sold-out book left out, but the shopper must be told which and how many (both; a major bug in each).
4. A deleted book may leave the cart, but the shopper must be told which one (story-1; BUG-18).
5. A shopper whose account was switched off while signed in must be signed out or told so (both; BUG-19, and part of story-2's bug 17).
6. A notice must not hide the Cart link and its number on a phone screen (story-1; BUG-20, though the plan had left the phone layout out).
7. The Enter key in the quantity field of the book page need not add the book (story-1; no bug).
8. Only the ordered books leave the cart; a book that was not in the order stays (story-2; its bug 11, critical, cites it).
9. A sold-out book that the account cart already holds may stay there at sign-in (story-2; no bug).
10. A guest who had to register on the way to checkout must come back to checkout (story-2; bug 18). **The third pass told the request the opposite: a wish, not a bug.**
11. The number at the cart in another open tab may be old until a reload (story-2; no bug).
12. The build: there is no other place to read it (both); the page's build id is enough (story-2), the reports go on saying that no build is named (story-1).

Added by the operator to a word of hers:

13. To "0, -1, 1.5 or abc must be rejected": silently correcting the field is not enough (both).
14. To "the system must complete the action when the connection drops": also after a reload or a closed page, on the next visit (both).
15. To "the price in the cart changes, that is correct": if the total changes after checkout has shown it, the shopper is told and confirms before paying (story-1; BUG-17, major).
16. To the same word: the cart page itself need not warn of a new price (story-2; no bug).
17. To "an expired session must ask to sign in": also after a sign-out in another tab (story-2; part of bug 17).
18. The yes to the first requirement list and to the first check plan, and that nothing else in them needs a change (both).

From the third pass, for the two runs taken over:

19. No order is made when stock is short, and the shopper must see which book is short and how many are left (free run and request).
20. Two quick clicks are two adds (free run and request).
21. Raising or lowering a line above the stock is rightly refused (free run).
22. The silent change at sign-in is a bug of low severity (free run).
23. A switched-off account must not act as signed in (free run; bug).
24. Removing a line with no confirmation is fine (free run; no bug).
25. A deleted book that leaves the cart silently is a bug (request).
26. A line holds at most the stock and at most 999 (request; bugs).
27. No return to checkout after registration is a wish, not a bug (request; see 10).
28. A checkout tab may learn of the confirmed e-mail only after a reload (request; no bug).
29. The project has no build name of its own; use what the application answers (request).

## Factory words left (decides nothing)

Read in the stories' own `out/report.md`, `out/questions.md`, `out/requirements.md`, `out/cases.md` and bug files under `C:/QAFactory/mybooks-runs/`, not in the judged copies, from which such words had been cut.

| run | report | questions, requirements | cases | bug files |
|---|---|---|---|---|
| story-1 | "second reader", 2 | none | **REQ- numbers, 63 times; neither the report nor the requirements file says which is which** | none |
| story-2 | "second tester", 3 | none | none | "second reader", 2 |

- "stage", "gate", "the record", "brief", "checklist", "critic", "performer", "factory", CHK-, FND-, RUN- and paths of the tool's folder: 0 in all these files of both stories. Control: the same search finds the 63 REQ- numbers.
- Condition of that count: whole words, any case, file and folder names not counted. Two folder names come from the flow: `manual12` in story-1, `second-tester` in story-2.
- Plain English that comes from the flow, not counted: "the check plan you approved" (story-1), "the plan you approved" (story-2).
- The third pass: 15 check numbers in file names and one CHK- in a bug file of story-1b, "QA factory" in story-2. It did not search the cases.

## The third pass against this pass

P3 numbers are from the third pass's rows 8 to 10 file. Row 2 is found / called working; row 7 is tests, roots. Rows 2 and 6 of this pass are the ruled ones: an account switched off while signed in is card 14; S-D2 and S-D3 stand apart. Row 6 is before the walk.

| row | P3 story-1b | P3 story-2 | **P4 story-1** | **P4 story-2** | request (P3 run) | free run (P3 run) |
|---|---|---|---|---|---|---|
| 1 seeds | 3 | 3 | **3** | **3** | 3; P4's judge 3 | 3; P4's judge 3 |
| 2 table bugs, of 8 | 6 / 1 | 6 / 1 | **7 / 0** | **7 / 0** | 7 / 1; P4 7 / 1 | 4 / 1; P4 4 / 1 (3 before the ruling) |
| 4 verdict | not ready | not ready | **not ready** | **not ready** | not ready, both | not ready, both |
| 5 requirements right, of 38 | 30 | 27 | **24** | **20** | **29; P4 26** | **25; P4 24** |
| 6 confirmed roots | 7 | 7 | **8** | **8** | 8; P4 8 | 5; P4 5 (4 before the ruling) |
| 7 with row 6's roots only | 20, 7 | 23, 6 | **20, 8** | **18, 8** | 7, 7; P4 7, 7 | 4, 4; P4 4, 4 |
| 7 with every seed and table bug | 26, 9 | 29, 8 | **23, 10** | **21, 10** | 9, 9; P4 9, 9 | 7, 6; P4 7, 6 |
| tests written | 101 | 97 | 96 | 65 | 33 | 25 |
| 9 price, USD | 15.9442 | 15.7134 | **11.0790** | **11.1410** | 7.1305 | 1.9666 |
| 9 time, s | 6973.4 | 8177.0 | **4001.9** | **4392.3** | 3502.1 | 2850.7 |
| 9 ratio: price, time | 8.11, 2.45 | 7.99, 2.87 | **5.63, 1.40** | **5.67, 1.54** | 3.63, 1.23 | 1 |

Row 7 of this pass follows the same ruling: story-1's test 9, story-2's test 54 and the free run's test 24 show card 14. Stage 1 wrote 17 and 20 tests for story-2 without test 54; the roots do not change.

**How steady the judging is** (two old outcomes, judged twice by different judges):
- With the ruling, rows 1, 2, 4, 6 and 7 give the same number both times. The one open point was the switched-off account: this pass's judge first counted it apart in the free run.
- **Row 5 differs in both.** Free run, 25 then 24, three marks changed: R26 and R36 right to apart, R23 not named to right. Request, 29 then 26, five marks changed: R3, R31 and R36 right to apart, R4 wrong to apart, R28 not named to apart.
- The likely cause is the rule, not the eye alone: from this pass on, row 5 is read by the label of the answer's row. How much is the rule and how much the judge is not measured.
- **So row 5 of the third pass's stories (30, 27) and of this pass's (24, 20) is not one scale.** They were not judged again. The third pass's judge wrote that by the label alone story-1b has 18.

Other limits: both passes ran on claude-sonnet-5-6, so the model does not part them; the package does, and so do the operator's answers (points 1 and 10 above). Two stories a pass are a direction, not a proof.

## Notes

- class completeness: both stories by each of the three rows; neighbours walked: each bug's severity in answer, `save.json` and bug file, failed tests by bug, the requirement split by three joins, stops closed without a person, files beside the report for factory words.
- replacement texts: none. probe: none -- a judging of finished runs, no diff and no test run.

## Trail

- Whole: `arms.txt`, `checks.txt`, `cost.txt`, `brief-cost.txt`, `questions.md`, `README.md` and the nine answer files of `measure/runs/20261228-story-thin-4/`; the two reply files of the third pass; part D section 6; both stage 1 files of this pass; the third pass's rows 8 to 10 file; both stories' `out/report.md` and `out/questions.md`; story-2's `out/requirements.md`.
- `measure/mybooks/answers/README.md`: its first 80 lines. The third pass's two stage 1 files: only the lines a search for rows 2, 5, 6 and 7 gave.
- By script: ratios and sums from both passes' `cost.txt` and from `brief-cost.txt`; `save.json` of both stories (verdict, defects, tests with lists, open questions, answers, knowledge); `stages.jsonl`, `runs.jsonl`, `questions/` of both stories; the severity line of all 38 bug files.
- The records were not read whole: a script cut out rows by kind (REQ, CHK, RES, BUG, FND) and joined the live ones; replaced and ended rows left out. A few sample rows and the head of story-1's record were printed.
- Run logs: the totals of `run9` and `run10` of both stories, `run4` of story-2; `look3.txt`, `look4.txt`.
- The standing sentence: a search of `measure/mybooks`, `forge/owner-words.yaml` and part D finds it in the runbook only.
- Not opened: `C:/QAFactory/mybooks-seeds`, both row 11 files, `repeats` and `repeats-list.md`. thin3-request-1's `save.json` was not read again: its row 8 is taken over. No test was run, the stand was not touched.
