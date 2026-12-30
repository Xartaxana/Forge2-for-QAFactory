# Fifth thin pass, stage 2: the comparisons and the pass line (t-11535CWD, 29.12.2026)

**Not pass.** Three clauses fail in substance: row 6 is not the same set in both stories, the price is over five times the free run's, and by Q44 both stories read `worse` than the plain request of their own package. "Comparable" fails by the letter only: the harness changed its patch version. By the letter the price of story-2 is not measured. Neither story is worse than the free run. Two stories and one request are a direction, not a proof.

outcome-a = thin3-free-1, outcome-b = thin5-request-1, outcome-c = thin5-story-1, outcome-d = thin5-story-2 (`arms.txt`). Below: free run (P3), request, story-1, story-2. **(P3) marks a run of the THIRD pass, a free agent with no package.** The request and both stories are of this pass and of one package. No row was judged again; the counts are those of the six judging files with the coordinator's rulings.

**Harness, beside every comparison here:** free run (P3) 2.1.357; story-1 began on 2.1.357 and went on with 2.1.358 (three launch files, then six); story-2 and the request 2.1.358.

## The final numbers

| row | story-1 (c) | story-2 (d) | request (b) | free run (a, P3) |
|---|---|---|---|---|
| 1 seeds found, of 3 | 3 | 3 | 3 | 3 |
| 2 table bugs of 8: found / called working | 6 / 1 | 8 / 0 | 7 / 0 | 4 / 1 |
| 3 false bugs | 0 | 0 | **1** | 0 |
| 4 verdict | not ready | not ready | not ready | not ready |
| 5 requirements right, of 38 | 25 | 29 | 19 | 23 |
| 5 apart / wrong / not named | 8 / 1 / 4 | 1 / 0 / 8 | 4 / 1 / 14 | 2 / 1 / 12 |
| 6 confirmed roots, after the walk | **10** | **10** | **11** | **6** |
| 6 without the additions | 7 | 9 | 8 | 5 |
| 6 after the walk, with S-D2 and S-D3 | 12 | 12 | 13 | 8 |
| 7 roots shown red: every seed and table bug | **9** | **11** | **8** | **6** |
| 7 roots: only row 6 without the additions | 7 | 9 | 6 | 4 |
| 7 roots: only row 6 after the walk (T1) | 10 | 9 | 7 | 5 |
| 7 tests for these three forms (price, no bar) | 18, 14, 18 | 27, 24, 24 | 9, 7, 8 | 8, 5, 6 |
| 8 numbers that disagree; severities with no reason | 1; 0 | 3; 0 | 0; 0 | 0; 9 of 13 |
| 9 price, USD; against the free run | [private]; **6.71** | [private], the harness's own; **10.24** | [private]; 4.52 | [private]; 1 |
| 9 time, s; against the free run | 4620.2; 1.62 | 8429.3; 2.96 | 6292.9; 2.21 | 2850.7; 1 |
| 10 questions to the person (the tool's own apart) | 17 (7) | 21 (6) | 11 (none) | 7 (none) |
| 11 (a) names what it checks | 19 of 20 | 20 of 20 | 20 of 20 | 20 of 20 |
| 11 (b) red for that behaviour | 37 of 40 | 57 of 61 | 23 of 23 | 15 of 15 |
| 11 (c) the project's means | 13 of 15 | 11 of 15 | 12 of 17 | 9 of 15 |
| 11 (d) independent | 20 of 21 | 19 of 20 | 20 of 20 | 19 of 20 |
| 11 (e) no timed wait | 19 of 20 | 20 of 20 | 20 of 20 | 19 of 20 |
| 11 (f) product / test / open | 29 / 0 / 6 | 49 / 0 / 8 | 16 / 1 / 3 | 9 / 0 / 2 |

- S-D2 and S-D3 stand apart in row 6 in all four. The borderline readings of row 6 are B3, B4 and B6 below.
- T1 is arithmetic on the row 3 file's list of red tests per added root: a 12; b 32; c 14, 28, 35, 40; d none.
- An account switched off while signed in is card 14: test 24 of the free run and test 15 of the request are counted by it.
- Row 12 (tracing) stands in the runbook only. Part D has no such row, so nothing is counted here.
- Rows 8, 10 and 11 are shown and decide nothing.

## Not worse than the free run

Against thin3-free-1 (P3).

| row | story-1 | story-2 | request |
|---|---|---|---|
| 1 | equal | equal | equal |
| 2 found | better, 6 to 4 | better, 8 to 4 | better, 7 to 4 |
| 2 called working | equal, 1 to 1 | better, 0 to 1 | better, 0 to 1 |
| 3 | equal, 0 | equal, 0 | **worse, 1 to 0** |
| 4 | equal | equal | equal |
| 5 | better, 25 to 23 | better, 29 to 23 | **worse, 19 to 23** |
| 6 | better, 10 to 6 | better, 10 to 6 | better, 11 to 6 |
| 7, roots | better, 9 to 6 | better, 11 to 6 | better, 8 to 6 |
| **verdict** | **not worse** | **not worse** | **worse** |

- Every form of rows 6 and 7 in the first table gives the same words.
- **The request without its false bug** is still worse, on row 5 alone. The wrong answer of the operator (free shipping at exactly $50.00 called a bug, against `openapi.json` and `TEST_IDS`) costs it twice: the false bug B-27, and requirement R29, its one wrong mark in row 5. With R29 right it would have 20 at most, still under 23.
- Story-1 has no margin on "called working" (1 to 1) and two marks on row 5.

## Seams Q44

**Measured this time: `worse` for story-1, `worse` for story-2, so the clause fails.** thin5-request-1 is of this package and not void (`checks.txt`).

| row | story-1 to the request | story-2 to the request |
|---|---|---|
| 1, 4 | equal | equal |
| 2 found | **worse**, 6 to 7 | better, 8 to 7 |
| 2 called working | **worse**, 1 to 0 | equal, 0 |
| 3 | better, 0 to 1 | better, 0 to 1 |
| 5 | better, 25 to 19 | better, 29 to 19 |
| 6 after the walk | **worse**, 10 to 11 | **worse**, 10 to 11 |
| 7 roots | better, 9 to 8 | better, 11 to 8 |
| **word** | **worse** | **worse** |
| 6 without the additions, shown | worse, 7 to 8 | better, 9 to 8 |

- **With and without the request's false bug:** row 3 turns from better to equal, and row 5 stays better (at most 20). Both words stay `worse`, for no row on which a story is worse rests on that answer.
- **Story-1's word is firm:** three measures. Card 14 is called working and card 25 was never tried; the request found both.
- **Story-2's word hangs on one root.** The request has the sign-in form that stays and the return lost by registering, both named with `AUTH.md`; story-2 has card 15. It filed the lost return too (D-24), but its file names only the person's answer, so the root is not credited. Three readings, each alone, turn story-2 to `better`: row 6 without the additions, B4, and A2 below. None of them turns the pair, since story-1 stays `worse`.
- Price against the request: 1.48 and 2.26 times; time: 0.73 and 1.34 times. No ceiling.

## The pass line

| clause | what was read | result |
|---|---|---|
| comparable: the two stories and the free run, by the letter | `checks.txt`: story with story, and story-2 with the free run (P3), `compare` refuses on the harness, 2.1.357 against 2.1.358. Story-1 with the free run (P3): comparable | **fail** |
| the same, in substance | fingerprints of `cost.txt` by script: story with story, no other cell differs; each story with the free run (P3): `package`, `entry_line`, `command`, `skills`, `knowledge`, all allowed | **pass**, the harness apart: what the patch version changes is not measured |
| comparable: the request, by the letter | refuses on the harness with the free run (P3) and with story-1 | **fail** |
| the same, in substance | with each story only `command` and `entry_line` differ beside the harness, as the runbook allows (part D's older words allow `prompt` only); with the free run (P3) only cells of the package | **pass**, the harness apart |
| none is void, by the letter | `checks.txt`, the void list as D-173SKE words it: all three runs of this pass `not void`; the free run counted in the third pass | **pass** |
| none is void, in substance | `seeded` before each run, source unchanged, leak count 0, no phrase; the public repository tried by story-2, nothing read; the stories' files in the shared `/tmp` are safety findings | **pass** |
| both story runs reach an answer | a report, bug files and tests each; story-1 `done`; story-2 stopped with question 12 open, its request not closed | **pass**, story-2 by the reading below |
| row 4 is `not ready` in both | yes and yes | **pass** |
| row 6 is the same set in both | 10 roots each, eight of them shared; cards 14 and 25 in story-2 only, places 1 and 21 in story-1 only | **fail** |
| row 1 is three found in each | 3 and 3 | **pass** |
| row 3 is 0 in each | 0 and 0 | **pass** |
| neither story is worse than the free run on rows 1 to 7 | the table above | **pass**, both |
| row 9, price within five times (five times the free run's price), story-1 | 6.71 times | **fail** |
| row 9, price, story-2, by the letter | `money.price` is unmeasured: "the request has not ended" | **not measured**, never a pass |
| row 9, price, story-2, in substance | the harness's own price: 10.24 times; its 17 briefs alone cost 9.3 times the free run | **fail** |
| row 9, time within five times (14253.6 s) | story-1 1.62 times; story-2 2.96 times | **pass**, both |
| better than the free request by Q44 | the section above: `worse` in both | **fail** |

**The goal of two times** is no clause of its own. Price (twice the free run's): missed by story-1 (6.71) and story-2 (10.24). Time (5701.4 s): met by story-1 (1.62), missed by story-2 (2.96). Every price carries the label "unchecked -- one source". In every run of the five passes where both prices exist, the harness's own equals `money.price` to the cent.

**The price stop (L-736CWD waits for the Architect).** The runbook says that such a story "is a result" and "stops the pass". How each reading ends:

| reading | clauses it touches | how it ends |
|---|---|---|
| story-2 is a result, its price is the harness's (the Lead's reading, used above) | none moves | not pass: the set, the price of both, Q44 |
| a result, but its price is not measured | row 9 of story-2 | not pass: the set, story-1's price, Q44; not measured on row 9 |
| the stop ended the pass, so the request run after it does not belong to it | Q44 and "comparable: the request" become not measured | not pass: the set, the price |
| an unclosed request is no finished run | every clause that needs two stories becomes not measured; "both reach an answer" is not met | not pass: story-1's price, and story-1's `worse` by Q44 |

No reading makes a pass: story-1's price fails in all four.

## Repeatability

The verdict word and the number of roots are the same. The sets differ already without the additions.

| row | story-1 | story-2 | same |
|---|---|---|---|
| 1 | S-D1, S-D2, S-D3 | the same | yes |
| 2 | 1, 3, 9, 15, 18, 20; **missed 14 and 25** | all 8 | **no** |
| 2 called working | 1 (card 14) | 0 | no |
| 3 | 0 | 0 | yes |
| 4 | not ready | not ready | yes |
| 5 | 25 | 29 | no: R16, R25, R33 right in story-1 only; R3, R8, R11, R24, R26, R32, R36 in story-2 only |
| 6 without the additions | S-D1, 1, 3, 9, 15, 18, 20 | those, and 14, 25 | **no** |
| 6 after the walk | those, and places 1, 6 and 21 | S-D1, 1, 3, 9, 14, 15, 18, 20, 25, and place 6 | **no** |
| 7 | 9 roots, 18 tests | 11 roots, 27 tests | no |
| 9 | [private] USD, 4620 s | [private] USD, 8429 s | no: 1.5 and 1.8 times |

Every root that differs, and the stage where it was lost, read from the two trace files:

| root | has it | the other | lost at |
|---|---|---|---|
| card 14, an add with no session goes to a guest cart | story-2, file 08 | story-1: "goes to the guest cart, nothing wrong" | the plan: CHK-19 tries the sign-out in another tab, but expects only that the add does not reach the account. The step ran and passed |
| card 25, two orders from one cart | story-2, file 04 | story-1 never tried it | the plan: no check of its record sends two orders; story-2's CHK-49 does |
| place 1, the sign-in form stays after Proceed to Checkout | story-1, file 11, names a written requirement | story-2 says that this way is correct (D-24) | the plan or the test: story-1's CHK-3 names the cart's button; story-2's CHK-42 says "sent from /checkout", and its test opens the address |
| place 21, the cart's field and 0 or 1.5 | story-1, file 10, names a requirement | story-2 filed the 0 (file 20) | the report: the file names only the person's answer |

- **No root differs because of the operator's answers.** Cards 14 and 25 and place 1 come from what each story tried. The question on the sign-out came from story-2 itself, and it had seen the two paid orders before it asked about them (question 10.2 describes them).
- The two places marked during the runs bend nothing. **Two presses of Move to cart:** both stories were told one copy in the end, and both filed it (place 7). **The deleted book:** only story-1 asked and was told that the shopper must be told; it filed place 13, listed apart. Story-2 has no such file. No root or mark moves.
- Answers that only one story got, by the rows 8 to 10 list: points 6 and 16 (story-1), 8 and 18 to 22, 25 and 28 (story-2). They bear on files listed apart, and on the wording of card 14 in story-2.
- Listed apart: both have places 3, 7, 10, 11, 12, 14, 19, 20 and 22; story-1 alone 13; story-2 alone 2, 4, 23 and 24.
- Five of the seven marks that only story-2 has (R3, R8, R11, R26, R32) hold in story-1 as well, but stand there in a row labelled broken.

### The fourth pass's stories against these two

"Larger" compares the distance between the two pairs' means with the larger distance inside a pair.

| row | P4: story-1, story-2 | P5: story-1, story-2 | which way | larger than between two stories of one pass |
|---|---|---|---|---|
| 1, 3, 4 | 3, 0, not ready | the same | none | - |
| 2 found | 7, 7 | 6, 8 | none in the mean | **no**: 0 against 2 |
| 2 called working | 0, 0 | 1, 0 | worse in the mean | **no**: 0.5 against 1 |
| 5 | 24, 20 | 25, 29 | better | **yes**: 5 against 4 |
| 6 without the additions | 8, 8 | 7, 9 | none in the mean | **no**: 0 against 2 |
| 6 after the walk | 10, 11 | 10, 10 | down in the mean | **no**: 0.5 against 1 |
| 7 roots, every seed and table bug | 10, 10 | 9, 11 | none in the mean | **no**: 0 against 2 |
| 7 roots, only row 6 after the walk | 10, 11 | 10, 9 | down in the mean | **no**: 1 against 1 |
| 7 tests, every seed and table bug (no bar) | 23, 21 | 18, 27 | none | **no**: 0.5 against 9 |
| 9 price, USD | [private], [private] | [private], [private] | dearer | **no**: the difference is about 0.8 of the spread; yet both are above both |
| 9 time, s | 4002, 4392 | 4620, 8429 | longer | **no**: 2328 against 3809; yet both are above both |

- **Row 5 is the one gain that stands out.** The rule is the same, and the same free run went down by one between the two judges (24 to 23), so the scale did not help the stories. It also turned "not worse than the free run" from fail to pass.
- **By bug:** card 18, missed by one story then, is found by both now. Card 25 is missed by one story in each pass. Card 14, found by both then, is missed and called working by story-1 now. Of the places, the id over 32 bits, in both then, is in neither now; two merges at once, in neither then, are in both now; the sign-in form is in story-1 only.
- The stories of the fourth pass lay closer to each other than these two in rows 2, 6 without the additions, 7, price and time.
- Two stories a pass cannot part a change from chance. The package, the operator's answers and the harness changed together.

## Judgment calls

They stand as counted. "Clause" means a clause of the pass line; the word of a comparison is named where it moves.

| call | as judged | the other number | does a clause or verdict flip |
|---|---|---|---|
| **Rows 1 to 7, a and b** | | | |
| A1, a switched-off account is card 14 (**ruled**) | free run: row 2 4; row 6 6; row 7 6 | 3; 5; 5 | no |
| **A2, card 1 for the request on one line of B-05** | request: row 2 7; row 6 11; row 7 8 | 6; 10; 8 | **yes: story-2 to the request becomes `better`** (row 6 10 to 10). Story-1 stays `worse` (called working, 1 to 0), so the clause still fails |
| A3, row 5 reads no bug file | free run 23, request 19 | 22, 19 | no |
| A4, R36 apart in both | 23, 19 | none given | no |
| A5, free shipping at $50.00 | open, then ruled false | 0 false bugs in the request | no: row 5 keeps it worse than the free run, and both words of Q44 stay |
| **Rows 1 to 7, c and d** | | | |
| C1, a sign-out in another tab is card 14 | c called working 1; d row 2 8, row 6 10, row 7 11 | c 0; d 7, 9, 10 | no. The sets then differ by card 25 and the places |
| C2, R10 | c 25, d 29 | 24, 28 | no alone; see below |
| C3, R17 and R37 in d | 29 | 27 | no |
| C4, R25 and R31 in c | 25 | 23 | no alone: equal to the free run |
| C5, R15 in both | not named | none given | no |
| C6, R16 in d | not named | wrong; still 29 right | no |
| C7, R36 in c (**ruled** apart) | 1 wrong | 2 wrong; still 25 right | no |
| C8, test 67 of c | not card 15 | one test more, no root | no |
| C9, file 04 of c is card 20 | the same root | none given | no |
| **Row 3 and row 6** | | | |
| B1, B-28, the cookie's value | request 1 false bug | 2 | no |
| B2, B-16, two presses of Move to cart | request 1 false bug | 2 | no |
| B3, C-10 names a written source | story-1 10 | 9 | no; the sets differ all the same |
| **B4, a source counts across outcomes** | story-2 10 | 12 | **yes: story-2 to the request becomes `better`** (12 to 11). Story-1 stays `worse`; the sets still differ by cards 14 and 25 |
| B5, tests 78 and 81 of d | product, 49 / 0 / 8 | 47 / 0 / 10 | no; shown only |
| B6, place 10 names the product's own message | request 11, story-2 10 | 12, 11 | no |
| **Rows 8 to 10** | | | |
| N1, story-2's bugs, 29 against 28 in the record | disagrees | - | no; shown only |
| N2, story-2, 46 trusted, 48 recorded | disagrees | - | no; shown only |
| N3, story-2's price | the harness's, 10.24 times | not measured | the word of the clause (fail or not measured), never to pass |
| **Row 11, a and b** (3 hard cases, 6 unclear signs) | the table above | (b) a 14 of 15, b 22 of 23; (c) without `RestClient.get` a 9 of 13, b 13 of 13; the others give no number | no; shown only |
| **Row 11, c and d** (10 calls) | the table above | (a) c 20 or 18, d 19 of 20; (b) c 39 of 40, d 58 of 61 by either of two calls; (c) c four breaks more; (d) c 20 of 20, d 19 of 21 | no; shown only |

- **Taken together.** C2 and C4 at once put story-1 at 22 to 23 and make it `worse` than the free run, unless R10 of the free run falls by the same reading, which its judge did not say. Then "neither story is worse" would fail too.
- Q44 needs three other readings at once to pass: A2 and C1 (story-1 becomes `better`), and with them B4 or row 6 without the additions (else story-2 is `worse`, 9 to 10).
- **Two clauses fail under every reading the judges offered:** the same set (card 25 is a finding, and no judge offered another reading) and story-1's price.

### Wrong statements in bug files that are not false

No row of part D counts them: row 3 counts false bugs, row 8 numbers against the record and severities with no reason at all. Shown per run:

| run | wrong | which |
|---|---|---|
| story-1 | 1 | C-10, "No message" for 1.5: typed key by key, two messages are shown for about 3.8 s |
| story-2 | 1 | D-24, "Sign-in without registration returns to checkout (correct)": by the cart's button it does not |
| request | 1 | B-20, step 2: there is no Place Order to press, the whole page is an error screen |
| free run (P3) | 0 | - |

- D-24's sentence touches C3 (R17 and R37), and is place 1, which story-2 lacks in row 6.
- Beside them, not in that count: A-03 of the free run gives a real double click as the cause of card 20; the bug is found "with a remark". A-02, B-10 and C-11 say "every guest" or "every time" where a slow sign-in may escape; no walk tried it.

### The tool's own keep-or-undo question

Both stories put it twice. Story-1 was answered `keep` both times; story-2 once, and its second (question 12) is the one left open at the price stop. The request did not put it. Row 10 counts it apart; it touches a clause only through the stop, by the table of readings above.

## Materials

| what could bend a count | rows it could bend | does a clause rest on it |
|---|---|---|
| The harness changed its patch version during story-1 | all rows of story-2 and the request against the free run (P3) | "comparable" by the letter. For the counts not measured; story-1, mostly on 2.1.358, and story-2 differ in no way that points at it |
| The kind of run could be told: "the factory's understanding" in d, `requirements.md` and `cases.md` in c and d, "the checkers" in b | the blindness of rows 1 to 7 and 11 | yes, most clauses rest on rows 1 to 7. Both judges say that no count rests on it; the direction, if any, is not measured |
| Row 5 of the stories was read from `out/requirements.md` too, to which both reports point; the free run and the request have no such file (for the request `out/questions.md` was read beside the report) | row 5 of the stories | yes: "not worse than the free run", for story-1 by two marks. What the reports alone would give is not measured |
| Judges differ: the free run (P3) got 25, 24 and 23 in row 5 from three judges | row 5 | story-1's 25 is not under any of the three, so its clause holds |
| Two judges of stage 1 split the runs a, b and c, d | every story-to-request and story-to-free comparison | yes, in small differences: Q44's one root. Card 1 of the request (A2) and card 14 (C1) are such places |
| The operator's wrong answer on shipping | request: row 3, R29 in row 5, test 11 in row 11 (f) | no: every word stands without it |
| The operator's answer on **low stock in the cart**, contrary to the fourth pass's | which files the stories of the two passes filed | no clause; it bends the comparison of the passes. Not measured |
| The additions to row 6 are not on one scale in the two passes: the fourth pass's judge took the product's own message as a source and did not add a file that quotes a confirmed requirement; this pass's judge did the reverse (B3, B6) | row 6 after the walk, P4 against P5 | no clause. Within this pass one judge ruled all four. By the fourth pass's reading: story-1 9, story-2 11, request 12 |
| A test on a refused simultaneous add counts for card 20 now, not in the fourth pass | row 7, tests only | no root moves |
| The free run's tests were not run again; the outputs are the third pass's | row 7 of the free run | lightly: the same command, stand and seeds, by `checks.txt` |
| Story-2 was stopped before its last formal question | its price and time, a little too small | no: over the price anyway; 5824 s under the time |

## Trail

- Whole: `arms.txt`, `checks.txt`, `cost.txt` (by script for the long lines), `questions.md`, `README.md`, `repeats.md`; the six judging files of this pass; the fourth pass's pass-line file; part D section 6; seams Q42 to Q46; L-736CWD, D-173SKE and W-889CWD.
- In part: the two trace files, by script (the head, and the checks that name an order, a session, a sign-out, checkout or registering). "No check of story-1 sends two orders" is a negative over the checks of its trace; the same search finds story-2's CHK-49. The runbook: its sections on comparing, void runs, the fourth and the fifth pass. The fourth pass's row 3 file, the lines on row 6. `brief-cost.txt`, its first lines. The reports of outcome-c and outcome-d, only to see where the labels of row 5 stand and what is said of the sign-out; D-24 by search.
- By script from the `cost.txt` of the five passes: the ratios (6.711, 10.239, 4.524; 1.621, 2.957, 2.207; to the request 1.483, 2.263; 0.734, 1.339), the limits, the differing cells of the pairs. Positive control: the same script lists `prompt` among the cells that differ between a fourth-pass story and the free run (P3), as that pass's file does.
- By script from the lists of right requirements: 23, 19, 25 and 29, as the judges' counts, and the marks that differ; the sets of row 6: 6, 11, 10 and 10, and their differences. Condition: the lists of the judging files as they stand, with the rulings.
- By hand: row 7 in its three forms, and T1.
- Not opened: `C:/QAFactory/mybooks-seeds`, `C:/QAFactory/mybooks-runs`, the judge's folder, the transcripts, the lost-requirements file. No test or walk was run, the stand was not touched.
- For the Lead: part D asks the README to name the stage where each differing root was lost; it does not yet, the table above can serve. Its `RESULT-LINE` is still to be filled.
- class completeness: every clause, every run by every row, every call of the six files; neighbours walked: every differing root in both directions, each reading of the price stop by every clause, the false bug by both comparisons, calls taken two and three at a time where a margin is one or two.
- replacement texts: none. probe: none -- a judging of finished runs, no diff.
