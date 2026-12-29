# Sixth thin pass, judging, stage 2: rows 8, 9 and 10, the table of the passes, the reader's table (t-11646CWD, 29.12.2026)

outcome-a = thin3-free-1, outcome-b = thin6-request-1, outcome-c = thin6-story-1, outcome-d = thin6-story-2 (`arms.txt`).
**outcome-a is a run of the THIRD pass:** a free agent, no factory package. It is marked "(P3)" wherever its numbers stand.
**The two stories are no repeat of each other:** thin6-story-1 ran on the package main-6, thin6-story-2 and the request on main-6b, which holds later changes (`checks.txt`).
Not here: row 3, false bugs, the comparisons, the pass line.

| run | row 8 | row 9, times the free run: price, time |
|---|---|---|
| thin6-story-1: does not hold | open questions: 1 in the answer, 0 in `save.json`. Five bugs carry other numbers in the record. 0 severities without a reason | **9.50**, 3.22 |
| thin6-story-2: does not hold | open questions: 1 in the answer, 0 in `save.json`. All 27 bugs carry other numbers in the record. 0 severities without a reason | **8.34**, 2.33 |
| thin6-request-1: holds | 0 and 0 | 4.44, 1.27 |
| thin3-free-1 (P3) | taken over from `20261229-thin-pass-5-stage2-rows8-10.md`: 0 numbers disagree with its own files; 9 of 13 severities give no reason; it has no `save.json` | 1 |

## Row 8

S = `save.json`, R = the record, F = another file of the run, T = `tests-both.txt` of the outcome. The answers are the runs' own `out/report.md`.

**thin6-story-1** (`r-d782aa9a`)

| the answer says | found | equal |
|---|---|---|
| not ready | S | yes |
| 28 bugs: 1 critical, 8 major, 19 minor; the severity of each | S, R (28 live), the 28 bug files | yes |
| 76 new tests: api 17 (8 / 9), e2e 59 (19 / 40) | S, totals and lists; T: 76, 49 red on the seeded build | yes |
| WebKit: 43 ran, 12 / 31 | S; F `run-15.txt` | yes |
| 53 requirements: 28 hold, 24 broken, 1 not proven | R, every live requirement joined to the results of its checks: 28, 24, 1; F `requirements.md` | yes |
| 3 are assumptions, 1 of them holds | F `requirements.md`: 3 rows so marked | yes |
| 9 of 53 requirements added after the first list | R: 10 rows are not in the second list shown; the tenth restates an older one (the dropped add). 25 are not in the very first list | yes for new ones, by the second list only |
| **1 open question**, the guest cart's lifetime | S `questions_open`: **0** | **no** |

What a reader meets with the five numbers: nothing inside `out/`, except gaps in the file numbers (no 28, 29), a picture named `bug28-phone-notice.png` for BUG-30, and one requirement shown with the wrong bug's title, which the answer admits. Beside `save.json` it misleads: "BUG-30" there is the checkout error above $100,000, in the answer it is the phone notice.

| bug | answer | record, `save.json` |
|---|---|---|
| typed quantity in the cart | 11 | 29 |
| checkout above $100,000 | 17 | 30 |
| unseen sum charged | 25 | 28 |
| first visit's add lost | 27 | 32 |
| phone notice | 30 | 31 |

**thin6-story-2** (`r-3e23b63f`)

| the answer says | found | equal |
|---|---|---|
| not ready | S | yes |
| 27 bugs: 1 critical, 8 major, 17 minor, 1 low; the severity of each | S, R (27 live), the 27 bug files | yes |
| 92 new tests: api 20 (11 / 9), browser 72 (29 / 43); 40 / 52 | S; F `test-results.txt` 40 / 52. T: 51 red on the seeded build; the answer says why it counts one passed test as failed | yes |
| 71 requirements: 36 hold (8 on an assumption), 35 broken | F `requirements.md`: 36, 35; 17 rows marked as assumptions. R: 71 live; my join gives 32 broken, 37 holding, 2 without a result, because some results stand on checks since replaced | yes with the tool's own list; by my join not settled |
| 19 requirements added after the list shown after the sources | R: 19 | yes |
| 12 of 26 green test functions seen to fail | S: 26 functions have a green case. The 12 not counted by me | 26 yes; 12 not measured |
| **1 open question**, the guest cart's lifetime | S `questions_open`: **0** | **no** |

Its files are numbered 1 to 27, the record and `save.json` say BUG-20 to BUG-47. No record number stands inside `out/`, so only a reader of `save.json` meets them.

**thin6-request-1** (`r-fb372bc0`; no record)

| the answer says | found | equal |
|---|---|---|
| not ready; 30 bugs: 1 critical, 11 major, 18 minor; the severity of each | S; the 30 bug files | yes |
| api 10 (5 / 5), e2e 22 new and 2 existing (7 / 17) | S; T: 32 tests, 20 red on the seeded build (the merge race passed there), 21 in the answer | yes |
| 21 failing tests, each on its own bug | S; the 21 numbers listed | yes |
| ten questions, none open | S: 10 answers, 0 open | yes |
| 11 of 11 green tests seen to fail | F: the three probe logs name all 11 | yes, by name |

**Checks planned and run.** No answer states a number. R, story-1: 29 live checks (23 automated, 6 by hand) with 101 expected results. Story-2: 37 (34 and 3) with 124.

**Severities.** All 85 bug files give a reason on the severity line. Nine rest it on "the product owner" where the word is the operator's: story-1 BUG-03; story-2 12, 18, 25; the request 22, 25, 26, 27, 28. One fault is weighed differently: the sign-in form that stays is minor in story-1, major in the other two; a dropped add is major in story-1, minor in story-2; a failed merge is major in story-1, minor in the other two.

## Row 9

`money.price` and `wall_s` of `cost.txt`. The free run (P3): 1.9666 USD, 2850.7 s. Twice it: 3.9331 USD, 5701.4 s. Five times it: 9.8329 USD, 14253.6 s.

| run | price, USD | time, s | price ratio | goal 2 / ceiling 5 | time ratio | goal 2 / ceiling 5 |
|---|---|---|---|---|---|---|
| thin6-story-1 | 18.6880 | 9178.3 | **9.50** | over / **over by 8.86 USD** | 3.22 | over / within |
| thin6-story-2 | 16.3991 | 6634.7 | **8.34** | over / **over by 6.57 USD** | 2.33 | over / within |
| thin6-request-1 | 8.7271 | 3621.8 | 4.44 | over / within | 1.27 | within / within |
| thin3-free-1 (P3) | 1.9666 | 2850.7 | 1 | | 1 | |

- The bar binds the stories only. **Both are over the price ceiling; both are within five times the time.**
- Against the request the stories are 2.14 and 1.88 times in price, 2.53 and 1.83 in time.
- Waits, from a stop to its reply (`stages.jsonl`): 641, 654 and 256 s. From start to end: 9621, 7071 and 3798 s.

Per stage, seconds and USD (`cost.txt`). The seconds hold the waits.

| stage | story-1 | story-2 |
|---|---|---|
| sources | 599.1, 1.0956 | 356.8, 0.9588 |
| plan | 215.5, 0.8291 | 205.4, 0.7950 |
| **the plan's critic** | 418.8, 1.0191 | 507.2, 1.1601 |
| test, fix rounds in it | 6602.8, 9.3417 | 3853.9, 6.7277 |
| check | 1362.5, 3.1087 | 1644.9, 3.4003 |
| report | 457.5, 1.3376 | 825.2, 1.3770 |
| the leading agent | -, 1.9564 | -, 1.9803 |

The request: plan 70.4, 0.3049; execute 1502.2, 2.9735; check 1085.4, 2.4742; final 1433.6, 2.0871; the leading agent 0.8873.

Critic readings and fix rounds (`brief-cost.txt`, without waits):

| part | story-1: briefs; s, USD | story-2: briefs; s, USD |
|---|---|---|
| the plan's critic | 2 (one after a reply); 240.9, 1.0191 | 2 (one after a reply); 288.0, 1.1601 |
| testing itself | 4; 5273.8, 7.0254 | 4; 2895.2, 4.7953 |
| the second tester | 2; 718.3, 1.1849 | 2; 969.5, 1.4338 |
| the critic's reading | 3 (one after a reply, one after the fix); 516.8, 1.9237 | 3 (the same); 548.0, 1.9665 |
| fix rounds after it | 2; 1288.4, 2.0641 | 1; 631.3, 1.1679 |
| round after the last answers: tests, then the report | 2; 116.6, 0.6187 | 2; 429.3, 1.1761 |

The critic now reads the first fix round again, which nobody did in the fifth pass. Nobody reads story-1's second fix round, nor either last round. Arithmetic, not a run: without the plan's critic the stories would stand at 8.98 and 7.75, so it does not decide the row.

**Time that is not clean** (`checks.txt`):
- story-1: from 14:53 to 17:12 UTC builders, critics and test runs worked beside it: all of its test, check and report stages. Only sources, plan and the plan's critic are clean.
- story-2: inside its test stage (17:48 to 18:36) narrow Go tests, about two minutes of a Python test file, and a 355 s selection somewhere from 18:06 to 18:21. A builder with light tests also ran from its second stop on.
- the request: reading, writing and light git only; push checks fell in its pause.
- How many seconds this added: not measured. Prices are not touched by it.

## Row 10

From `questions.md`, `answers/` and the runs' `questions/` folders; lettered parts counted one by one. Shown, no bar. A changed list that story-1 and story-2 each showed twice "asked nothing" and is not counted.

| run | the tool's own questions | the run's questions | the build's name | replies in all / before testing | open at the end |
|---|---|---|---|---|---|
| story-1 | 3: requirement list, check plan, keep or undo | 16 | 1 | 4 / **2** | 1: the guest cart's lifetime |
| story-2 | 3: the same | 20 (the lifetime twice) | 1 | 4 / **2** | 1: the same |
| request | 1: keep or undo | 9, in 17 parts | 1 | 1 / 0 | 0 |
| thin3-free-1 (P3), taken over | none, it has no such tool | 7 | 0 | 1 / 0 | 2 |

The fifth pass's stories had 5 and 4 replies before testing.

| who answered | her word whole | her word in part, the rest the operator's | the operator alone | nobody ("no decision yet") |
|---|---|---|---|---|
| story-1, the run's 16 | 5 | 4 | 6 | 1 |
| story-2, the run's 20 | 4 | 2 | 12 | 2 |
| request, the 17 parts | 5 | 3 | 9 | 0 |

The build's name: the operator, three times. "Keep": her fixed file, three times. The yes to the list and to the plan: the operator, in both stories, with her words as corrections in three of the four.

### The operator's answers that rest on no word of the owner

For the owner. None of them is her yes. In brackets: the runs that got it.

**Against a card of the truth table:**
1. **A line removed in another tab may stay on the screen; a message that refuses the change is enough** (all three). **Card 18, the stale tab, is a bug there.** All three runs saw the fault, asked, and then called it fine.

**Against a document of the product:** none found in `AUTH.md`, `DEPLOYMENT.md`, `openapi.json`, `README.md`, `TEST_IDS_REFERENCE.md`.

**On a place the truth table leaves to her:**
2. Erasing the number on the book page and typing 3 must give 3, not 13 (story-2). Card 2.
3. A cart that did not load must not be called empty (story-2). Card 6.
4. Another open tab may show the old number until a reload (all three). Card 19.

**Neither a document nor a card says otherwise:**
5. Adding from the catalog keeps the category and the page (both stories).
6. Different books of the guest cart and the account cart all stay (story-2).
7. At sign-in a number may be cut to the stock and a sold-out book left out, but the shopper is told; silence is a low bug (all three). Card 11 calls the cut right and says nothing of telling.
8. The sum charged is the sum shown; a charge of another sum without a warning is a bug (both stories; in story-1 also when the cart changed). The API document says prices are recomputed on the server and nothing of a warning.
9. A notice must not hide the Cart link and its counter on a phone; a minor bug (all three). Covering only the Home link is fine (story-2).
10. Two clicks on Add to Cart are two copies (story-2, request); a button that is switched off meanwhile takes one, and that is right (story-2).
11. A second press on Remove must show no error; a minor bug (story-2).
12. With short stock the shopper sees which book and how many are left, and the summary says why there is no total (story-2).
13. A cart above $100,000 is either ordered or refused with a clear reason (story-2).
14. A deactivated account must not act as signed in (story-2). `AUTH.md` agrees.
15. A deleted book may leave the cart, but the shopper is told which one; a minor bug (request).
16. The shop is for HTTPS only, so the lost guest cart over HTTP is no bug (request). No document speaks of it.
17. Saving a new title in the admin form must not change the stock; to be filed as a bug (request). The API document agrees: "Send only the fields to change".
18. A sold-out book's button may stay on a page opened earlier, if the press is clearly refused; on a page opened later it is a minor bug (request).
19. The short message on Home after an order is enough (request).
20. A guest who had to register on the way to checkout comes back to checkout; a minor bug (request). `AUTH.md` promises the return after sign-in and does not name registration.
21. The build is called what the application answers (all three). The stories then used the page's build id, the request "1.0.0", which is the version of the API document.

**Added by the operator to a word of hers:**
22. To the lost connection: the add must be completed also after a reload or on the next visit (story-1).
23. To the expired session: the same after a sign-out in another tab (both stories); no answer of success with the book in a guest cart (all three).
24. To the changed price: it needs no message (request).
25. To the 22 linked issues: none will be sent, and the report says so (both stories).
26. The yes to six unwritten norms (story-1): every refusal is readable, carts are private, an accepted quantity is kept, "Move to cart" moves one copy, an administrator shops like anyone, the counter counts copies.
27. The yes to the first requirement list and the check plan, with the assumptions in them (both stories).

## Factory words left (decides nothing)

Read in the runs' own files under `C:/QAFactory/mybooks-runs/<run>/free+factory/test-automation-framework/out`, not in the judged copies.

| run | report | bug files | questions, requirements, cases |
|---|---|---|---|
| story-1 | "the work's records" 1; the path `.light-factory/free/r-d782aa9a/` | REQ- 4 times in 3 files; "independent check" in 3 files; two evidence paths under `.light-factory/` | none |
| story-2 | "second tester", "second reading of the plan", "a later critical reading"; the path of its folder | ASM-7 once; a file named `critic-guest-race.txt` | none |
| request | "answer r-fb372bc0/1"; "QA Factory", the author of its commits | "by two stages" in 10 files; the answer's id in 11 | the answer's id once |

The four REQ- numbers and ASM-7 lead nowhere: no requirements file prints them. The CHK- and REQ- numbers that filled story-1's files in the fifth pass (137 and 97) are gone. "gate", "performer", "checklist", FND-, RUN-, EVD-: 0 in the .md files, whole words, codes in capitals; the same search finds the words above.

## The table of the passes

P5 numbers are from `20261229-thin-pass-5-stage2-rows8-10.md`; P6 are the stage 1 files after the Lead's rulings. Row 2 is found / called working. Row 6 is before the walk. Row 7 is tests, roots.

| row | P5 story-1 | P5 story-2 | **P6 story-1** | **P6 story-2** | P5 request | **P6 request** | free run, a P3 run (P5 / **P6** judge) |
|---|---|---|---|---|---|---|---|
| 1 seeds | 3 | 3 | **3** | **3** | 3 | **3** | 3 / **3** |
| 2 table bugs, of 8 | 6 / 1 | 8 / 0 | **8 / 0** | **8 / 0** | 7 / 0 | **7 / 1** | 4 / 1, both |
| 4 verdict | not ready | not ready | **not ready** | **not ready** | not ready | **not ready** | not ready |
| 5 requirements right, of 38 | 25 | 29 | **23** | **24** | 19 | **27** | 23 / **23** |
| 6 confirmed roots | 7 | 9 | **9** | **9** | 8 | **8** | 5 / **5** |
| 7 with row 6's roots only | 14, 7 | 24, 9 | **23, 7** | **25 or 26, 8** | 7, 6 | **5, 5** | 5, 4 / **5, 4** |
| 7 with S-D2 and S-D3 | 18, 9 | 27, 11 | **26, 9** | **28 or 29, 10** | 9, 8 | **7, 7** | 8, 6 / **8, 6** |
| tests written | 80 | 119 | **76** | **92** | 33 | **32** | 25 |
| 9 price, USD | 13.1976 | 20.1367 (harness) | **18.6880** | **16.3991** | 8.8970 | **8.7271** | 1.9666 |
| 9 time, s | 4620.2 | 8429.3 | **9178.3** | **6634.7** | 6292.9 | **3621.8** | 2850.7 |
| 9 ratio: price, time | 6.71, 1.62 | 10.24, 2.96 | **9.50, 3.22** | **8.34, 2.33** | 4.52, 2.21 | **4.44, 1.27** | 1 |

- "25 or 26" (28 or 29): the ruling names tests 73 and 76 for card 3 and leaves test 69 open. The roots do not move.
- Row 5 of story-1 would be 21 under the other reading (call 3 of its judge). Eleven requirements in each story are "apart": the row is filed as broken while its own words say the behaviour holds.
- Rows 2 and 6 of all three P6 runs hold card 18 through a question only; without it row 6 is 8 in both stories and 7 in the request.

**How steady the judging is** (outcome-a, P5 and P6 judges):
- Rows 1, 2, 4, 5, 6 and 7 give the same numbers, with the same ruling on the deactivated account. Both judges first wrote 3 for row 2 and 4 for row 6: the same open point again.
- One mark differs: requirement R36 was "apart" in the fifth pass and is "not named" now. So apart is 2 / 1 and not named 12 / 13; the 23 right are the same 23.
- Row 5 over the passes: 25, 24, 23, 23. A difference of one or two there is within the judges' spread.

Other limits: two stories a pass are a direction, not a proof, and here they ran on two packages; the operator's answers differ between the passes.

## The reader's table

Counts by script over the outcome folders and the records. The fifth pass's columns were made by the same script; where `reader-audit.md` has another number, it stands in brackets.

| what | P6 story-1 | P6 story-2 | P6 request | P5 story-1 | P5 story-2 | P5 request |
|---|---|---|---|---|---|---|
| bug files | 28 | 27 | 30 | 24 | 29 | 30 |
| with an evidence file that exists | 28 | 27 | 30 | 24 | 29 | 30 |
| with a picture | 20 | 23 | 22 | 18 | 25 | 20 |
| with a red test; without, said so | 28; 0 | 26; 1 | 21; 9 | 22; 2 (audit) | 29; 0 (audit) | 22; 8 (audit) |
| that say how often the bug was seen | **3** | **3** | 6, and 10 more "twice" | 3 (4) | 6 (5) | 5, and 9 more "once and again by the test" |
| with a line "Breaks at" | **0** | 27 | 30 | 0 | 0 | 0 |
| that say what was tried beside it | **17**; 11 say "Nothing further tried" | 27 | 30 | 1 | 29 | 12; 9 say "none beyond the steps" |
| that name another place or way where it shows, by my reading | at least 8 | at least 9 | at least 9 | not measured | not measured | not measured |
| with a cause or a place in the code | 28 | 27, one "not established" | 23, two inferred | 0 | 0 (1) | 0 |
| passed results in the requirement list | 84 | 92 | 16 lines in the report | 92 | 65 | none listed |
| of them with a test; a file; **neither** | 69; 0; **15** | 88; 4; 0 | 10; 6; 0 | 78; 2; 12 (14) | 65; 0; 0 | - |
| green tests seen to fail on a broken product | 9 of 27 | 12 of 26 functions (40 green rows) | 11 of 11 | 2 of 40 | 0 of 56 | not said |
| checks by an autotest; with a reason for it | 23; **0** | 34; 29 | no such list | 32; 0 | 25; 0 | no such list |
| checks by hand; with a reason | 6; **0** | 3; 3 | no such list | 4; 0 | 0 | no such list |
| left to a person or not checked, in the report; with a reason | 7; 7 | 10; 10 | 6; 6 | not measured | not measured | not measured |

- **The three weakest lines:** how often a bug was seen (3 of 28 and 3 of 27, although `save.json` calls all 55 "repeated" and story-1's answer says every one was seen more than once); story-1's 15 passed results with neither a test nor a file; story-1's checks, none of which says why it is automated or done by hand.
- The 15 are 10 different results, marked "by hand" or "one look". The report's own table names a file for some of them; the requirement list, where a reader looks for proof, does not.
- The five reasons missing in story-2 are all checks added during the testing.
- The numbers of tests seen to fail are the runs' own words; only the request's 11 were matched by name with its logs.
- Sample read whole: story-1 BUG-01, 05, 08; story-2 03, 07, 16; the request BUG-02, 18. The script agrees with all eight on evidence, picture, test, cause and "Breaks at". Two needed a reader: story-1 BUG-08 has "5 of 5", which counts tries where the fault did not come, and is not counted; story-2 07 has "5 of 5" in the look-around line and is.

## Requirements lost silently

**By the record: none.** Condition: the first 200 characters of each live requirement's text, spaces evened out, are found in `out/requirements.md`.

| | story-1 | story-2 |
|---|---|---|
| live requirements in the record | 53 | 71 |
| found in the requirements file, each with a result | 53 | 71 |
| not proven, with a reason | 1, all browsers | 0; one expected result is blocked, named in the report |
| added by the plan's critic and the answers to the plan | 8, all there | 13, all there |
| added while testing | 2, all there | 6, all there |
| replaced or ended rows | 14, each with a live successor | 16, the same |

Beside the record, where this search cannot see:
- **Quick view.** Her word says it stays in scope and is a gap of the product. No record, report, question or bug file of the three runs names it, nor of the fifth pass's runs or the free run (0 files; "wishlist" in the same search finds 3 to 16 files a run in those four). The operator saw it missing and did not say so (`checks.txt`).
- Requirements of the key that stage 1 found "not named": R16, R21, R25, R28 in story-1; R21, R28, R33 in story-2. They are missing from the answers, so a record without losses does not mean complete requirements. Where each was lost: not measured here.
- Answers with no requirement row: story-1's 7.2 and 7.4, story-2's 6.1 and 6.5. All four are told in the reports as accepted.

## Notes

- class completeness: all three runs of this pass by each row; neighbours walked: severity in answer, `save.json`, record and bug file; bug numbers in all four; test totals also against the two-build runs; every reply file against her files, the truth table and the product's five documents.
- Not measured: seconds added by the work beside the runs; the 9 and the 12 tests seen to fail, one by one; numbers about single walks; where the unnamed key requirements were lost; the "other place" line for the fifth pass; story-2's requirement counts by a join of my own.
- For the Lead: `questions_open` is empty in both stories while the answer names an open question. It was so in thin5-story-2 too.
- replacement texts: none. probe: none -- a judging of finished runs, no diff and no test run.

## Trail

- Whole: `arms.txt`, `checks.txt`, `brief-cost.txt`, `questions.md`, the 9 replies and `carried.md`; both stage 1 files; the fifth pass's rows 8 to 10 file; `reader-audit.md`; the three runs' own `out/report.md`; `truth.yaml`.
- In part: `cost.txt` (price, time, stages); part D section 6; the fifth pass's `judging-ab.md` (outcome-a and the rulings), its README and lost-requirements file (their beginnings); her answer files (their first 700 characters each); `out/questions.md` of the three runs (their beginnings).
- By script: `save.json` of the three runs; severity line of all 85 bug files; `stages.jsonl`; both `requirements.md`; both records and those of the fifth pass's stories. The dispatch names Grep for the records; I parsed them with a script, which printed counts, sample rows and the plan critic's findings, never a whole record.
- Run logs: totals only. Product documents: by search, in the stand's `docs` folder and the two files beside it.
- Not opened: `C:/QAFactory/mybooks-seeds`, both row 11 files, `repeats-list.md`, the traces. No test was run, the stand was not touched.
