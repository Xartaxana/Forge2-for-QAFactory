# Fifth thin pass, judging, stage 2: rows 8, 9 and 10 and the table of the passes (t-11527CWD, 29.12.2026)

outcome-a = thin3-free-1, outcome-b = thin5-request-1, outcome-c = thin5-story-1, outcome-d = thin5-story-2 (`arms.txt`).
**outcome-a is a run of the THIRD pass:** a free agent, no factory package. It is marked "(P3)" wherever its numbers stand.
**Harness:** thin3-free-1 (P3) ran on 2.1.357, story-2 and the request on 2.1.358; story-1 began on 2.1.357 and changed to 2.1.358 while it ran (`checks.txt`).
Not here: row 3, false bugs, the comparisons, the pass line. Rows 8 and 10 are shown and decide nothing; row 9 stands in the pass line.

| run | row 8 | row 9, times the free run: price, time |
|---|---|---|
| thin5-story-1 | does not hold on one number: requirements added after the first confirmation, 20 against 23 in the record. All else equal; 0 severities without a reason | **6.71**, 1.62 |
| thin5-story-2 | does not hold on three: requirements that hold (46 trusted, 48 recorded), bugs (29, the record has 28), open questions (1, `save.json` has 0). 0 severities without a reason | **10.24** by the harness's own price, 2.96 |
| thin5-request-1 | holds: 0 and 0 | 4.52, 2.21 |
| thin3-free-1 (P3) | taken over from `20261228-thin-pass-4-stage2-rows8-10.md`: 0 numbers disagree with its own files; 9 of 13 severities give no reason; it has no `save.json` | 1 |

## Row 8

S = `save.json`, R = the record, F = another file of the run. The answers are the runs' own `out/report.md`. The judged copies differ from them only in cut words and names (story-1 one line, story-2 none, the request two).

**thin5-story-1** (`r-0d916731`)

| the answer says | found | equal |
|---|---|---|
| not ready | S | yes |
| 24 bugs: 1 critical, 7 major, 16 minor; the severity of each | S, R (24 live), the 24 bug files | yes |
| api 21 (17 / 4), e2e 59 (23 / 36), none not run | S, totals and lists | yes |
| last run 77 tests, 40 / 37; then 5 tests, all failed; together 80, 40 / 40 | F, both logs; `runs.jsonl`: 3 of the 5 were first runs | yes |
| the 40 failures by bug | S, the reason of each failed test | yes |
| 73 requirements: 43 hold (12 on an assumption), 29 broken, 1 not checked; 17 are assumptions | R, every live requirement joined to the live results of its checks: 43, 29, 1; F `requirements.md`: 12 and 17 | yes |
| **20 requirements were added or restated after the first confirmation** | R: 23 live ones are not in the first list shown, 18 are not in the second | **no**, by either reading |
| open questions: none | S: 0; 12 questions, 12 replies | yes |

**thin5-story-2** (`r-c3e1a43d`)

| the answer says | found | equal |
|---|---|---|
| not ready | S | yes |
| **29 bugs**: 2 critical, 9 major, 10 minor, 8 low; the severity of each | S and the 29 bug files: yes. R: 28 live bug rows; BUG-26 (major) stands there only as a finding, FND-173 | **not with R** (N1) |
| api 30 (21 / 9), e2e 89 (36 / 53), existing 2 passed | S yes. F `run11.txt`: 58 / 61, api 22 / 8; the answer says why it counts one passed test as failed | yes |
| 89 requirements: 48 hold, 41 broken | R, the same join: 48 and 41 | yes |
| **46 of the 48 can be relied on** | R: 48 | **no**, and the answer says so (N2) |
| 23 requirements added after the first confirmation: 2 hold, 21 broken | R: 23 not in the second list shown, 2 and 21 | yes, by that list only; 63 are not in the first |
| quick clicks: 2 of 40 under load, 15 of 15 alone; merge repeated | F `run14`, `run13`, `run10` (3 of 30 fail) | yes |
| **1 open question**, the guest cart's lifetime | S `questions_open`: **0**; the same file says "still open" in the effect of answer 6 | **no** |

**thin5-request-1** (`r-c83a5d3f`; no record)

| the answer says | found | equal |
|---|---|---|
| not ready; 30 bugs: 5 High, 12 Medium, 13 Low; the severity of each | S; the 30 bug files | yes |
| api 9 (3 / 6), e2e 24 (7 / 17), and which bug each red test shows | S; F `test-run-7` 11 / 22, `test-run-8` 1 failed | yes |
| nine bugs come from the answers; 11 questions, none open | S | yes |
| the last tests run once more, same results | F `run-final-changed.txt`: 12 tests, 11 failed, the out-of-stock one passed | yes |
| last copy between two buyers 30/30 | F `probe11.txt` | yes |

**Checks planned and run.** No answer states a number, so nothing can disagree. R, story-1: 37 live checks (4 by hand, 1 "not checked", which the answer says) with 102 expected results. Story-2: 25 checks with 113 expected results. Each expected result has one live result; in story-2, 18 of them come from the check it replaced, matched by the same text.

**Severities.** All 83 bug files give a reason on the severity line. Five of them rest it on "the product owner's severity" (story-1 BUG-20 and 23, story-2 BUG-22 to 24). That word is the operator's, not hers. The same fault is weighed differently: typing over the quantity on the book page is critical in story-2, major in story-1, Medium in the request.

N1. The bug was found while the report was written, and no bug row was added. S and the answer agree.
N2. The two are BUG-26 (a merge sent twice) and BUG-10 (quick clicks on a card). `out/requirements.md` carries the same note above unchanged counts.

Beside the count: the request's report cites `probe3.txt`, which is not in its evidence folder. In story-2 the record numbers nine bugs differently from the answer (BUG-3 of the answer is BUG-21 there).

Not measured: "56 tests were green when the second reader read them" (story-2: the first full run has 56 passed, the last full one before that reading 58); numbers about single walks other than those above.

## Row 9

`money.price` and `wall_s`, `cost.txt`; each price is labelled "unchecked -- one source". The free run (P3) is taken with its answer turn: 1.9666 USD, 2850.7 s. Twice it: 3.9331 USD, 5701.4 s. Five times it: 9.8329 USD, 14253.6 s.

| run | price, USD | time, s | price ratio | goal 2 / ceiling 5 | time ratio | goal 2 / ceiling 5 |
|---|---|---|---|---|---|---|
| thin5-story-1 | 13.1976 | 4620.2 | **6.71** | over / **over by 3.36 USD** | 1.62 | within / within |
| thin5-story-2 | 20.1367, the harness's | 8429.3 | **10.24** | over / **over by 10.30 USD** | 2.96 | over / within |
| thin5-request-1 | 8.8970 | 6292.9 | 4.52 | over / within | 2.21 | over / within |
| thin3-free-1 (P3) | 1.9666 | 2850.7 | 1 | | 1 | |

- **thin5-story-2 was stopped at the price stop of 20 USD with one question open** (the second "keep or undo"). `cost.txt` calls its `money.price` unmeasured ("the request has not ended") and `stage_cost` prints "unmeasured: stage story_report has no closing gate row". 20.1367 is `harness_cost` of the last result, which the spec does not take as row 9's carrier. By the letter its price is **not measured**. In the other two runs both prices are equal to the cent, and its 17 briefs alone sum to 18.27 USD, so it is over the ceiling either way.
- The bar binds the stories only. **Both are over the price ceiling; both are within five times the time.**
- Against the request the stories are 1.48 and 2.26 times in price, 0.73 and 1.34 in time.
- Waits, from a stop to its reply (`stages.jsonl`): 996, 830 and 240 s. From start to end the runs took 5370, 9018 and 6488 s, so `wall_s` leaves out 750, 589 and 195 s.
- Load on the machine: not measured.

Per stage, seconds and USD. The seconds run from a stage's first start to its closing gate, waits and nested steps included, so they add up to more than `wall_s`. Story-2's are mine, by the same rule, from `stages.jsonl` and `brief-cost.txt`; its report stage has no closing gate and is taken to its last row. The rule gives story-1's numbers of `cost.txt` again.

| stage | story-1 | story-2 (not from `stage_cost`) |
|---|---|---|
| sources | 454.5, 0.8507 | 570.8, 1.2319 |
| plan | 118.9, 0.6272 | 133.6, 0.6596 |
| **the plan's critic** | 558.8, 0.9935 | 519.1, 0.9814 |
| test, fix rounds in it | 2744.8, 4.9664 | 5724.9, 10.4112 |
| check | 845.3, 2.2142 | 1058.5, 2.7743 |
| report | 892.8, 1.6821 | 2179.8, 2.2094 |
| the leading agent | -, 1.8634 | -, 1.8690, by subtraction |

The request: plan 64.6, 0.3674; execute 1390.3, 2.2033; check 3312.3, 3.4344; final 2304.2, 2.1307; the leading agent 0.7612.

Critic readings and fix rounds (`brief-cost.txt`, without waits):

| part | story-1: briefs; s, USD | story-2: briefs; s, USD |
|---|---|---|
| the plan's critic | 3 (two after replies); 229.0, 0.9935 | 2 (one after a reply); 243.8, 0.9814 |
| the second tester | 2; 436.7, 0.9320 | 2; 532.8, 1.0019 |
| the critic's reading | 2; 284.7, 1.2822 | 2; 403.4, 1.7724 |
| fix round after them | 1; 858.0, 1.2639 | 1; 1504.4, 2.4375 |
| round after the last answers: tests, then the report | 2; 423.5, 1.7817 | 2; 1668.6, 2.7241 |

Nobody reads the fix round or the last round again; both answers say so. Arithmetic, not a measured run: without the plan's critic the stories would stand at 6.21 and 9.74 times the free run, so it alone does not decide the row.

## Row 10

From `questions.md`, `answers/` and the runs' `questions/` folders; lettered parts are counted one by one. Shown, no bar.

| run | the tool's own questions | the run's questions: is this right, what is expected | the build's name | replies in all / before testing | open at the end |
|---|---|---|---|---|---|
| story-1 | 7: requirement list twice, check plan three times, keep or undo twice | 16 | 1 | 8 / **5** | 0 |
| story-2 | 6: list twice, plan twice, keep or undo twice | 20 | 1 | 6 / **4** | 2: the guest cart's lifetime; the second keep or undo |
| request | 0 | 10 | 1 | 1 / 0 | 0 |
| thin3-free-1 (P3), taken over | none, it has no such tool | 7 | 0 | 1 / 0 | 2 |

Who answered:

| run | her word whole | her word in part, the rest the operator's | the operator alone | nobody |
|---|---|---|---|---|
| story-1, the tool's | 5, the fixed files "Yes, go on" and "keep" | 2: the first list, the first plan | 0 | 0 |
| story-1, the run's and the build | 2 | 1 | 14 | 0 |
| story-2, the tool's | 4, the same fixed files | 1: the first list | 0 | 1 |
| story-2, the run's and the build | 1 | 4 | 15 | 1: "no decision yet" was sent |
| request | 1 | 2 | 8 | 0 |
| thin3-free-1 (P3), from the third pass's file | 0 | 0 | 6 | 1, "no decision yet"; 1 more was raised too late |

With each "Yes, go on" the judgment that nothing in the list contradicts her words was the operator's.

### The operator's answers that rest on no word of the owner

For the owner. None of them is her yes. In brackets: the runs that got it. The product's documents are `docs/AUTH.md`, `docs/openapi.json`, `README.md` and `TEST_IDS_REFERENCE.md`.

**Against a document of the product:**
1. **Shipping at exactly $50.00 is not free, a low bug** (request; BUG-27). `openapi.json`: "Standard shipping is free from 50.00 after discount"; `TEST_IDS_REFERENCE.md` says the same. Only the page's "Free over $50.00" speaks for the answer.
2. **The cart's answers must not carry the guest cookie's value, a security bug** (request; BUG-28). `openapi.json` lists `sessionId` as a field of a cart line. The README's list for the owner does not say this. The documents do not say that the value is the cookie's.

**No document says otherwise:**
3. Adding from a catalog card keeps the category and the page (story-1; in story-2 part of 25).
4. A cart line holds at most 999 copies, repeated adds too (all three). The API document limits one request to 999 and says nothing of a line.
5. Short stock: no order, and the shopper sees which book is short and how many are left; no warning on the cart page is no bug by itself (all three). **The fourth pass told both its stories the opposite about the cart page.**
6. A deleted book may leave the cart, but the shopper is told which one (story-1, request).
7. At sign-in a number may be cut to the stock and a sold-out book left out, but the shopper is told; silence is a low bug (all three).
8. The same holds for lines only the account had; not cutting them is no bug if checkout names the book and the count (story-2).
9. After an error in an old tab the cart page shows the cart as it is now; a low bug (both stories). The old number may stand until a reload (all three).
10. When an old tab changes a quantity, the last one chosen stays; no bug (request).
11. After an add by keyboard the focus stays where the shopper was (all three; a low bug in story-2).
12. A notice must not hide the Cart link and its counter on a phone; a low bug (both stories).
13. The sum charged is the sum shown; a charge of another sum without a warning is a bug (both stories). The API document says prices are recomputed on the server and says nothing of a warning.
14. Two clicks on Add to Cart are two copies; no bug (story-1, request).
15. Two presses of Move to cart are one copy; a bug (both stories).
16. If one book's data fails, the whole cart page may be an error with "Try again"; no bug (story-1).
17. A cart or wishlist that did not load must not be called empty (both stories).
18. A guest who had to register on the way to checkout comes back to checkout; a low bug (story-2). `AUTH.md` promises the return after sign-in and does not name registration.
19. One cart makes one order and one payment (story-2).
20. After a refusal, checkout shows the sum again or says it could not be loaded (story-2, request); an active Place Order button is no bug (request).
21. "Internal server error" shown to a shopper is a low bug (story-2).
22. "Valid quantity is required" is clear enough for -1 in the cart (story-2).
23. A switched-off account must not act as signed in (request). `AUTH.md` agrees: its session stops working.
24. The build is called what the application answers (all three). The runs then named it differently: the page's build id in the stories, "API 1.0.0" in the request.
25. A list of norms accepted whole (story-2): no copy lost; the catalog view kept; the counter updates at once; carts kept and private; a book leaves the wishlist only if it was added; an administrator shops like anyone; sums exact.

Added by the operator to a word of hers:
26. To "0, -1, 1.5 or abc must be rejected": a visible correction is not enough (both stories).
27. To "the system must complete the action when the connection drops": cut before or after the server got it, within 30 seconds (story-1); also after a reload or on the next visit (story-2).
28. To "an expired session must ask to sign in": also after a sign-out in another tab (story-2).
29. The yes to the first requirement list and check plan (both stories), and that every later change contradicts nothing.

What thin3-free-1 (P3) was told: points 19 to 24 of the fourth pass's list, and the opposite of its point 1 (point 5 here).

## Factory words left (decides nothing)

Read in the runs' own `out/report.md`, `questions.md`, `requirements.md`, `cases.md` and bug files under `C:/QAFactory/mybooks-runs/`, not in the judged copies, from which such words had been cut.

| run | report | questions | requirements | cases | bug files |
|---|---|---|---|---|---|
| story-1 | "independent review", "second reviewer" | none | **CHK- 137 times**; "the brief" 7 | CHK- 36, **REQ- 97** | CHK- 10, in test names to run |
| story-2 | "second reading" 2, "the review" 1 | none | "as recorded" 1 | **REQ- 103** | none |
| request | "the last stage's time"; "QA Factory", the author of its commits | `answer:r-...` 1 | - | - | "checker(s)" 5, `answer:r-...` 10 |

- The REQ- numbers lead nowhere: neither story's requirements file prints them (0 hits; the same search finds the CHK- numbers there). The CHK- numbers do stand in story-1's cases.
- "gate", "critic", "performer", "checklist", FND-, RUN-, EVD-: 0 in all these files. Condition of the count: whole words, any case, file and folder names not counted.

## The table of the passes

P3 and P4 numbers are from `20261228-thin-pass-4-stage2-rows8-10.md`; P5 are those of this pass's two stage 1 files after the Lead's rulings. Row 2 is found / called working. Row 6 is before the walk, S-D2 and S-D3 apart. Row 7 is tests, roots.

| row | P4 story-1 | P4 story-2 | **P5 story-1** | **P5 story-2** | P3 request (P3 / P4 judge) | **P5 request** | free run, a P3 run (P3 / P4 / **P5** judge) |
|---|---|---|---|---|---|---|---|
| 1 seeds | 3 | 3 | **3** | **3** | 3 / 3 | **3** | 3 / 3 / **3** |
| 2 table bugs, of 8 | 7 / 0 | 7 / 0 | **6 / 1** | **8 / 0** | 7 / 1, both | **7 / 0** | 4 / 1, all three |
| 4 verdict | not ready | not ready | **not ready** | **not ready** | not ready | **not ready** | not ready |
| 5 requirements right, of 38 | 24 | 20 | **25** | **29** | 29 / 26 | **19** | 25 / 24 / **23** |
| 6 confirmed roots | 8 | 8 | **7** | **9** | 8 / 8 | **8** | 5 / 5 / **5** |
| 7 with row 6's roots only | 20, 8 | 18, 8 | **14, 7** | **24, 9** | 7, 7, both | **7, 6** | 4, 4 / 4, 4 / **5, 4** |
| 7 with S-D2 and S-D3 | 23, 10 | 21, 10 | **18, 9** | **27, 11** | 9, 9, both | **9, 8** | 7, 6 / 7, 6 / **8, 6** |
| tests written | 96 | 65 | **80** | **119** | 33 | **33** | 25 |
| 9 price, USD | 11.0790 | 11.1410 | **13.1976** | **20.1367** (harness) | 7.1305 | **8.8970** | 1.9666 |
| 9 time, s | 4001.9 | 4392.3 | **4620.2** | **8429.3** | 3502.1 | **6292.9** | 2850.7 |
| 9 ratio: price, time | 5.63, 1.40 | 5.67, 1.54 | **6.71, 1.62** | **10.24, 2.96** | 3.63, 1.23 | **4.52, 2.21** | 1 |

Row 7 with the ruling: the request's test 15 and the free run's test 24 show card 14, one test more each than stage 1 wrote; the free run gains a root by it, the request does not.

**How steady the judging is** (thin3-free-1, judged three times by different judges):
- Rows 1, 2, 4 and 6 give the same number every time, with the ruling on the switched-off account. Without it, judges of the fourth and the fifth pass both wrote 3 and 4 for rows 2 and 6: the same open point twice.
- Row 5: 25, 24, 23. From the fourth to the fifth pass one mark moved: R23, which the fourth pass's judge took from three rows together and noted that without it the number is 23.
- Row 7: the roots are the same. This judge counts one test more, #13: adds sent at once and refused with 409. The fourth pass's judge called that another face of card 20 and did not count it. The judge of this pass's stories also takes that refusal for card 20 (judgment call 9), so **the numbers of tests in row 7 of the two passes may not be one scale**; no number of roots moves by it.
- So a difference of one in row 5 is within the judges' spread seen here. The request (P3) moved by three when the rule changed.

Other limits: the operator's answers differ between the passes (point 5), and within this pass the two stories were asked different things. Two stories a pass are a direction, not a proof.

## Notes

- class completeness: every run of this pass by each of the three rows; neighbours walked: each bug's severity in answer, `save.json` and bug file; failed tests by bug; bugs and requirements also against the record; every reply file line by line against her files and the product's four documents; files beside the report for factory words.
- For the Lead: the README's list for the owner gives point 5 to story-1 only (all three runs got it) and point 4 to story-1 only (the same), and lacks the document of point 2.
- replacement texts: none. probe: none -- a judging of finished runs, no diff and no test run.

## Trail

- Whole: `arms.txt`, `checks.txt`, `cost.txt`, `brief-cost.txt`, `questions.md`, `README.md` and the 16 files of `answers/` in `measure/runs/20261228-story-thin-5/`; both stage 1 files of this pass; the fourth pass's rows 8 to 10 file; part D section 6; the three runs' own `out/report.md` and `out/questions.md`; her answer files in `measure/mybooks/answers/`.
- In part: the third pass's rows 8 to 10 file, by sections; the fourth pass's `judging-ab.md`, the lines a search for the free run gave; `truth.yaml`, the undecided cards; `time-thin5-story-2.txt`.
- By script: `save.json` of the three runs; severity line of all 83 bug files; `stages.jsonl`, `runs.jsonl`; stage times and ratios; the labels of both `requirements.md`; factory words.
- The records were not read whole: a script joined live requirements, checks and results (replaced and ended rows left out) and printed a few sample rows.
- Run logs, totals only: story-1 `run-repair-3`, `run-answers-1`; story-2 `run1`, `2`, `4`, `5`, `7` to `14`, `control-plain-words`; request `test-run-2`, `7`, `8`, `run-final-changed`; `probe11.txt`.
- Product documents, in the runs' copies: `AUTH.md` whole; `openapi.json`, the cart, order and quote paths and the cart schema, by script; `README.md` and `TEST_IDS_REFERENCE.md` by search. The `docs` folders of the three copies are equal (`diff -rq`).
- Not opened: `C:/QAFactory/mybooks-seeds`, both row 11 files, `repeats` and `repeats-list.md`. No test was run, the stand was not touched.
