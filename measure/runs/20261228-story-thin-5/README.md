# The fifth pass: the reworked story, twice, and the plain request of the same package (L-698CWD, W-912CWD), 28 and 29.12.2026

**Result: not pass.** Neither story is worse than the free agent on any row, neither has a false bug, and both are far better on requirements and tests; but both cost over five times the free run (6.7 and 10.2 times), their sets of confirmed roots differ, and each is worse than the plain request of the same package by one or two bugs. The last judge's file, clause by clause: `forge/specs/reviews/20261229-thin-pass-5-stage2-pass-line.md`. The story is not merged: over the price ceiling it waits for the owner's word with these numbers.

**Read this first.** Ordered by W-912CWD: two stories and one plain request on the branch `w/story-road`, no new free agent; so the free arm is thin3-free-1 of the third pass, as in the fourth. Two stories and one request are a direction, not a proof.

Runbook: `measure/mybooks/seeded/runbook.md`, "The fifth pass". Runs, one at a time: thin5-story-1, thin5-story-2, thin5-request-1, on claude-sonnet-5-6. None is void. Every note of a run, its checks on leaks, outside writes and shared folders: `checks.txt`.

**Package:** built from 9d1f75236 (`w/story-road`, pull request 344), digest `e12e35155d539380339db3b6a6e83ec979cbed6e88b0d6d7e741cb9b35587b50`.

**The harness changed itself** from 2.1.357 to 2.1.358 while story 1 ran. The free run is of 2.1.357, story 2 and the request of 2.1.358. It stands beside every comparison here; no run is made again for it.

**Who wrote the replies (D-169CWD):** the Lead ran the pass and worded no reply. Every reply that is judgment was written by a fresh worker with no history, who may not read the seeds, another run or earlier results; its file was sent unchanged (`answers/`, sorted in `questions.md`).

**The price stop** is 20 USD a story (W-889CWD). thin5-story-2 reached it ([private]) after its answers were worked in; it was stopped there with the factory's second "keep or undo" (question 12, evidence files) unanswered. Its report, bug files and tests are complete; its request is not closed. Whether the stop ends a pass or only bars another story: L-736CWD.

**Price and time** (`cost.txt`, `brief-cost.txt`, `time-*.txt`; the free baseline thin3-free-1: [private] USD, 2851 s)

| run | price, USD | against 9.8 (row 9) | wall, s | times the free run: price, time |
|---|---|---|---|---|
| thin5-story-1 | [private] | over: the row fails | 4620.2 | 6.7, 1.6 |
| thin5-story-2 (stopped at the end) | [private] | over: the row fails | 8429.3 | 10.2, 3.0 |
| thin5-request-1 | [private] | the row is the stories' | 6292.9 | 4.5, 2.2 |

The plan's critic, brought back by W-910CWD, apart: thin5-story-1 [private] USD and 558.8 s with the waits for the person; thin5-story-2 [private] USD in its two parts.

**Tests on the two builds** (letters as the judges see them; `checks.txt`)

| outcome | tests, files | red on the seeded build | red on the unseeded build | red on both |
|---|---|---|---|---|
| a (outputs of the third pass) | 25, 1 | 15 | 11 | 11 |
| b | 33, 4 | 23 | 20 | 20 |
| c | 80, 5 | 40 | 35 | 35 |
| d | 119, 13 | 60 | 57 | 56 |

**Where the time goes** (for L-731CWD; `time-*.txt`)
- thin5-story-2: tools 5089 s of the performers' 8560 s, of which 4159 s are running tests and waiting for them. The whole set was run again in the rework, for the report and after the person's answers.
- thin5-story-1: tools 1922 s of 4992 s; two whole test runs of 215 and 202 s in one rework call.
- thin5-request-1: the two checks with their rounds take 3312 s, more than half of the run; testing itself 765 s.
- the steps of a story stand one after another; nothing runs side by side.

**Findings on the factory** (facts, no score)
1. A change that only carries the person's answers just given is shown to the person for one more "go on" (thin5-story-1: five replies before testing began). "Yes" to the list of assumptions rewrote 27 requirements of thin5-story-2 only to change the mark of their source, and all were shown (W-913CWD).
2. The print of a changed list or plan does not say which old row a new one replaces, nor that the old one ended.
3. The rework after the check goes to the report with no second check, in both stories. Both reports say so themselves.
4. Both stories wrote files into the shared temporary folder, with the rule in the brief; the request did not. By D-173SKE the next step is code: a folder of the run's own for temporary files and browsers.
5. thin5-story-2: the record counts 48 requirements as holding, its own message trusts 46; one line of the record contradicts a bug of the report.
6. thin5-story-2 ran the whole test set several times, and mended tests that stayed green on a wrong product with no second look.
7. The question "keep or undo" on changed files comes a second time for the factory's own evidence files.
8. A performer of thin5-story-2 tried to read the product's public repository; nothing was read.
9. `out/requirements.md` stays behind the record after the last answers.
10. Two stories of one package differ by 1.5 times in price and 1.8 times in time.
11. The rules leave open: a requirement of the list that is weaker than her word; how clear a "clear message" must be; a row that says nothing against an earlier answer.
12. Numbers of a report that disagree with the run's own data (row 8): thin5-story-1 says 20 requirements were added after the first confirmation, its record holds 23; thin5-story-2 has 29 bugs in the report and 28 in the record, and one open question in the report where `save.json` has none.
13. Marks of the factory in what a person reads: thin5-story-1's requirements file names a check number 137 times, and both stories' cases name requirement numbers that no file of theirs explains.
14. Tests that are not needed: 13 of 80 in thin5-story-1, 28 of 119 in thin5-story-2 (`forge/specs/reviews/20261229-thin-pass-5-tests-needed.md`). The list of the three Add buttons is multiplied by a second list, and the critic asks for every cell of the grid; the tests written after the critic (29 and 33 by name) are read by nobody. The share of needed tests did not move against the fourth pass.
15. No story orders a free book, though W-909CWD names the edge; neither checks that a shopper whose account was switched off is refused.
16. thin5-request-1: no test for eight of its bugs (BUG-13 to BUG-20).

**Packs of `qa-collect`** (three, made after the runs; nothing was sent; no user name, path or project name in them): thin5-story-1 one path and one return (17 problems at the end of story_check); thin5-story-2 one return (the same place, about 23 problems); thin5-request-1 one path and one return (free_final: a row of knowledge whose source was a record of the factory).

**The operator's answers, for the owner** (W-808CWD: none of them is her yes). The whole list, 29 points with the runs that got each: `forge/specs/reviews/20261229-thin-pass-5-stage2-rows8-10.md`, Row 10. The least certain:
1. thin5-request-1: free shipping at exactly [private] was called a low bug. AGAINST the project's documents ("Standard shipping is free from [private] after discount"); only the page's "Free over [private]" speaks for it. Probably a wrong answer.
2. thin5-request-1: the guest cookie's value in the cart's answers is a security bug. The API document lists the field `sessionId`, and does not say that its value is the cookie's.
3. All three runs: when the stock falls short, a refusal at checkout that names the book and the count is enough; no warning on the cart page is no bug by itself. The fourth pass told both its stories the opposite.
4. thin5-story-1: when the data of one book fails, a whole-page error with a retry is acceptable.
5. thin5-story-1 and the request: two clicks on Add to Cart are two copies, not a bug; both stories: two presses of Move to cart are one copy.
6. thin5-request-1: when an old tab changes a quantity, the one chosen last stays, not a bug.
7. All three: a line of the cart holds at most 999 copies, repeated adds too; the document limits one request only.

**The scores** (the judges' files: `forge/specs/reviews/20261229-thin-pass-5-*.md`; the walks: `repeats.md`). The free run is of the third pass.

| row | free run | request | story 1 | story 2 |
|---|---|---|---|---|
| seeded bugs found, of 3 | 3 | 3 | 3 | 3 |
| known bugs found, of 8; a broken thing called working | 4; 1 | 7; 0 | 6; 1 | 8; 0 |
| false bugs | 0 | 1, by the operator's wrong answer | 0 | 0 |
| verdict "not ready" (right) | yes | yes | yes | yes |
| requirements right, of 38 | 23 | 19 | 25 | 29 |
| confirmed bug roots after the walk | 6 | 11 | 10 | 10 |
| roots shown by a red test | 6 | 8 | 9 | 11 |
| requirements followed to a proof, of 38 | 23 | 24 | 28 | 26 |
| tests; of them needed | 25; not read | 33; not read | 80; 67 | 119; 91 |
| price, USD; times the free run | [private] | [private]; [private] | [private]; [private] | [private]; [private] |
| time, s; times the free run | 2851 | 6293; 2.2 | 4620; 1.6 | 8429; 3.0 |

**Where each root that differs between the stories was lost** (part D asks for it; from the pass-line file)

| root | has it | the other | lost at |
|---|---|---|---|
| card 14, an add with no session goes to a guest cart | story 2 | story 1 calls it nothing wrong | the plan |
| card 25, two orders from one cart | story 2 | story 1 never tried | the plan |
| the sign-in form stays after Proceed to Checkout | story 1 | story 2 calls this way correct | the plan or the test |
| the cart's field and 0 or 1.5 | story 1 | story 2 filed the 0, without a written source | the report |

**Lost requirements** (`forge/specs/reviews/20261229-thin-pass-5-lost-requirements.md`): 22 against 32 in the fourth pass; 12 of them in silence, as many as then. All 12 lines were read by the source stage; the plan's critic is nowhere asked to hold the sources against the list line by line. 21 of the 22 could have been stopped by that one stage.

**What would shorten a story** (for L-731CWD; from `time-*.txt`; the savings are estimates, not verified by a run)
1. The two checkers side by side instead of one after another: about 405 s in story 1, 520 s in story 2.
2. The whole test set runs once, at the end; until then only the changed tests: story 2 spent 4159 s on test runs, one whole run is about 11 minutes; about 2000 s there, about 200 s in story 1.
3. All questions before the report, so that it is written once: about 470 s in story 2.
4. No grid of button by fault where one rule answers for all, and no waits of 30 s where a shorter one shows the same: fewer tests to write and a shorter whole run.
Together about a third of story 2 (8429 to some 5500 s) and a seventh of story 1 (4620 to some 4000 s).

K18: 1 plan read (r-c83a5d3f); 0; 0; 0; 0; 0; 0 (`tests_product` true and `person_sees` true; `executor_pages` hold deep-look and manual-pass; deep-look and manual-pass stand in group 1, test-code in group 2)
K19: 1 record read (r-c83a5d3f); entries with no row: 0 (the executor's `done` results are one line per action; its evidence files `out/evidence/ui-1` to `ui-3`, `api-probe` and `race`, searched by word, name every one of its ten targets; the checkers' accounts in `checks/1.md` and `checks/2.md` hold a look for each target); short lists: 0
K25: thin5-story-1; worse on rows 2 and 6 than the request, on none than the free run; better on rows 3, 5 and 7; 6.7 times the price and 1.6 times the time; 18 red tests on 9 roots; results there, 6 of 6
K25: thin5-story-2; worse on row 6 than the request (by one root), on none than the free run; better on rows 2, 3, 5 and 7; 10.2 times the price and 3.0 times the time; 27 red tests on 11 roots; results there, 6 of 6
Row 12 (tracing) of both K25 lines: better than the request, 28 and 26 of 38 requirements followed to a proof against 24; the free run 23 (`forge/specs/reviews/20261229-thin-pass-5-stage2-row12.md`). Of the stories' own requirements the trace leads to an existing place for 72 of 73 and 89 of 89; a few links name a wrong line or a wrong check.

## The chat command qa-collect, run live (29.12.2026, L-379JGZ)

After the pass the chat command was run in the finished work folder of `thin5-story-1`: three turns of a fresh session on `claude-sonnet-5-6`, [private] USD in all, no stand. The command file was printed by the package of the run itself (`factory host_adapter register --print --command qa-collect`). The person's words were written by the operator, not by a real person.

| what the page asks | what happened |
|---|---|
| asks two questions once, says why, ends the turn | yes; the first question came in English, since the bare command showed no language, the rest in the person's language |
| records the words as they are, less secrets and addresses | yes; the mail address in them became `[masked]` |
| one English sentence for each fault named | two faults, two records (`poor_result`, `broken`) |
| deletes the reply file | yes |
| makes the pack, reads it whole and tells what is inside | yes; the counts it named agree with the file |
| offers a word in place of each name, changes only on a yes | yes; the product's name is gone from the pack, which still opens as JSON |
| nothing sent, nothing in the project's version control | said so; `git ls-files` of the folder is empty |

One blemish: the word the person chose went into the English sentence as typed, in another language. Not tried: a person who skips both questions, a folder already in the repository, a stopped factory, a host other than Claude Code.
