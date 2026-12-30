# Sixth thin pass, stage 2: the comparisons and the pass line (t-11658CWD, 29.12.2026)

**Not pass.** By part D: the two stories ran on two packages, so they are not comparable; row 6 after the walk is not the same set; the price is over five times the free run's in both; and by Q44 both stories read `worse` than the plain request, on row 5 alone. By item 5 of the sixth pass: too many tests, too many not needed, both over 5700 s on a clock that was not clean, and neither report agrees with its record. What held: three seeds, no false bug, the right verdict, all 8 table bugs in both stories, and neither story worse than the free run. That last one has no margin for story-1. Two stories and one request are a direction, not a proof.

outcome-a = thin3-free-1, outcome-b = thin6-request-1, outcome-c = thin6-story-1, outcome-d = thin6-story-2 (`arms.txt`). **(P3) marks a run of the THIRD pass, a free agent with no package.** No row was judged again: the counts are those of the eight judging files with the coordinator's rulings.

**Two packages:** story-1 ran on `main-6`; **story-2 and the request on `main-6b`**, which holds later changes. Every line below that sets the two stories side by side, or story-1 beside the request, crosses packages. **Harness:** this pass 2.1.358, the free run (P3) 2.1.357.

## The final numbers

| row | story-1 (c, main-6) | story-2 (d, main-6b) | request (b, main-6b) | free run (a, P3) |
|---|---|---|---|---|
| 1 seeds found, of 3 | 3 | 3 | 3 | 3 |
| 2 table bugs of 8: found / called working | 8 / 0 | 8 / 0 | 7 / 1 | 4 / 1 |
| 3 false bugs | 0 | 0 | 0 | 0 |
| 4 verdict | not ready | not ready | not ready | not ready |
| 5 requirements right, of 38 | **23** | **24** | **27** | **23** |
| 5 apart / wrong / not named | 11 / 0 / 4 | 11 / 0 / 3 | 3 / 0 / 8 | 1 / 1 / 13 |
| 6 confirmed roots, after the walk (written source) | **14** | **12** | **12** | **6** |
| 6 without the additions | 9 | 9 | 8 | 5 |
| 6 without the additions and without card 18 | 8 | 8 | 7 | 5 (never held it) |
| 6 after the walk, with S-D2 and S-D3 | 16 | 14 | 14 | 8 |
| 6 with her word added, shown | 17 | 15 | 16 | 6 |
| 7 roots shown red: every seed and table bug | **9** | **10** | **7** | **6** |
| 7 roots: only row 6 without the additions | 7 | 8 | 5 | 4 |
| 7 roots: only row 6 after the walk (T1) | 12 | 11 | 7 | 5 |
| 7 tests for these three forms (price, no bar) | 26, 23, 28 | 28-29, 25-26, 29-30 | 7, 5, 7 | 8, 5, 6 |
| 7 tests written, runs / code places | 76 / 45 | 92 / 49 | 32 / 31 | 25 / 24 |
| 8 numbers that disagree; severities with no reason | the open question and 5 bug numbers; 0 | the open question and all 27 bug numbers; 0 | 0; 0 | 0; 9 of 13 |
| 9 price, USD; against the free run | [private]; **9.50** | [private]; **8.34** | [private]; 4.44 | [private]; 1 |
| 9 time, s; against the free run | 9178.3; 3.22 | 6634.7; 2.33 | 3621.8; 1.27 | 2850.7; 1 |
| 10 the run's questions, the build's name (the tool's own apart) | 16 + 1 (3) | 20 + 1 (3) | 9 in 17 parts + 1 (1) | 7 (none) |
| 11 (a) names what it checks | 20 of 20 | 20 of 20 | 20 of 20 | 20 of 20 |
| 11 (b) red for that behaviour | 49 of 49 | 47 of 51 | 21 of 21 | 14 of 15 |
| 11 (c) the project's means | 14 of 17 | 11 of 16 | 12 of 16 | 9 of 15 |
| 11 (d) independent | 17 of 20 | 19 of 20 | 17 of 20 | 19 of 20 |
| 11 (e) no timed wait | 19 of 20 | 17 of 20 | 19 of 20 | 19 of 20 |
| 11 (f) product / test / open | 41 / 0 / 4 | 42 / 0 / 4 | 16 / 0 / 2 | 9 / 0 / 2 |
| 12 requirements followed to a proof, of 38, shown | 29 | 31 | 30 | 23 |

- S-D2 and S-D3 stand apart in row 6 in all four. The free run's row 2, 6 and 7 hold card 14 by the ruling on J2.
- T1 is my arithmetic on the row 3 file's lists of red tests per added root: a #12; b #28, #29; c #7, #8, #28, #37, #42; d #26, #32, #88, #90. Two added roots of the request have no test red on both builds (BUG-11 none; BUG-13 red on the unseeded build only).
- With her word added too, T1 is 15, 14, 11 and 5.
- Rows 8, 10, 11 and 12 are shown and decide nothing.

## Not worse than the free run

Against thin3-free-1 (P3).

| row | story-1 | story-2 | request |
|---|---|---|---|
| 1 | equal | equal | equal |
| 2 found | better, 8 to 4 | better, 8 to 4 | better, 7 to 4 |
| 2 called working | better, 0 to 1 | better, 0 to 1 | equal, 1 to 1 |
| 3 | equal, 0 | equal, 0 | equal, 0 |
| 4 | equal | equal | equal |
| 5 | **equal, 23 to 23** | better, 24 to 23 | better, 27 to 23 |
| 6 | better, 14 to 6 | better, 12 to 6 | better, 12 to 6 |
| 7, roots | better, 9 to 6 | better, 10 to 6 | better, 7 to 6 |
| **verdict** | **not worse** | **not worse** | **not worse** |

- Every form of rows 6 and 7 in the first table gives the same words.
- **Story-1 has no margin on row 5.** One mark less, or one more for the free run, makes it `worse` and fails the clause. Story-2 has one mark of margin.

## Seams Q44

**`worse` for story-1, `worse` for story-2, so the clause fails.** thin6-request-1 is of story-2's package; it is not of story-1's.

| row | story-1 to the request (other package) | story-2 to the request (same package) |
|---|---|---|
| 1, 3, 4 | equal | equal |
| 2 found | better, 8 to 7 | better, 8 to 7 |
| 2 called working | better, 0 to 1 | better, 0 to 1 |
| 5 | **worse, 23 to 27** | **worse, 24 to 27** |
| 6 after the walk | better, 14 to 12 | equal, 12 to 12 |
| 7 roots | better, 9 to 7 | better, 10 to 7 |
| **word** | **worse** | **worse** |
| 6 without the additions, shown | better, 9 to 8 | better, 9 to 8 |
| 6 with her word, shown | better, 17 to 16 | worse, 15 to 16 |

- **One row decides both words, and no other number offered by a judge turns it:** the request falls at most to 25 (J5), and the stories stand at 23 and 24.
- **Why row 5 is low.** Eight marks of each story are `holds` requirements standing in a row labelled broken whose own words say the behaviour holds. The rule counts them apart (D-173SKE: a judge does not repair a report by the words beside a label). Read by the words instead, the stories would have 31 and 32 and the request 28 or 29, my arithmetic; both words would then turn to `better`. That is another rule, not another reading of this one.
- **The other package of story-1.** D-173SKE wants the request on the package of the stories. Held to the letter, story-1's word is `not measured`. The pair does not pass either way: story-2 is `worse` on one package with the request.
- Price against the request: 2.14 and 1.88 times; time: 2.53 and 1.83 times. No ceiling.

## The pass line

**Part D, section 6.**

| clause | what was read | result |
|---|---|---|
| comparable: story with story | fingerprints of `cost.txt` by script: the cell `package` differs. No `compare` output stands in `checks.txt`, though the runbook asks for it | **fail**, by the letter and in substance: two packages |
| comparable: each story with the free run (P3), by the letter | beside the five allowed cells the cell `answers` differs, and the harness 2.1.357 against 2.1.358 | **fail** |
| the same, in substance | `answers`: five files of her answers changed on 29.12.2026 before the first run (commit e5d63b5bb) | **not measured**: what the new answers would have changed in the free run is unknown |
| comparable: the request | with story-2 only `command` and `entry_line` differ, as allowed; with story-1 also `package`; with the free run (P3) also `answers` | **pass** with story-2; **fail** with story-1 and the free run |
| none is void, by the letter | `cost.txt`: `source unchanged` for all three; `checks.txt`: `leak.txt` 0 for all three. Not there: `seeded` printed before runs 2 and 3, a search for the card's phrases, a search for a read of the public repository (the fifth pass's file has the last) | **not measured** on those three conditions |
| none is void, in substance | README: "None is void"; the stand printed `seeded` before run 1 and again after run 3, and no switch between is noted | **pass**, on the operator's word |
| both story runs reach an answer | both closed with a report, bug files and tests | **pass** |
| row 4 is `not ready` in both | yes and yes | **pass** |
| row 6 is the same set in both | after the walk 14 and 12: 11 shared, 3 in story-1 only, 1 in story-2 only | **fail** |
| the same without the additions, shown | the same nine roots in both; eight without card 18 | would pass; the pass counts row 6 after the walk (ruling 2 of the row 3 file) |
| row 1 is three found in each | 3 and 3 | **pass** |
| row 3 is 0 in each | 0 and 0 | **pass** |
| neither story is worse than the free run on rows 1 to 7 | the table above | **pass**, both; story-1 with no margin |
| row 9, price within five times (five times the free run's price) | 9.50 and 8.34 times | **fail**, both; the later W-914CWD and W-928CWD only name the price |
| row 9, time within five times (14253.6 s) | 3.22 and 2.33 times | **pass**, both |
| better than the free request by Q44 | `worse` in both | **fail** |

The goal of two times: price missed by both; time (5701.4 s) missed by both.

**The runbook, The sixth pass, item 5.**

| clause | what was read | story-1 | story-2 |
|---|---|---|---|
| no requirement lost in silence, by the record | every live requirement stands in `requirements.md` with a result | **pass**, 53 of 53 | **pass**, 71 of 71 |
| the same, by her word on the quick view | `quick-view.md`: in scope, a gap of the product; no file of any run names it | **fail** | **fail** |
| the same, by the 38 requirements of the key | "not named" of row 5, neither held, broken nor left out with a reason | **fail**: R16, R21, R25, R28 | **fail**: R21, R28, R33 |
| every found root shown by a test or named with why not, by the runs' bug files | reader's table; tests-needed B5 | **pass**, 28 of 28 | **pass**, 26, and bug 02 with its reason |
| the same, by the roots of row 6 | card 18 has no test and no bug file in either; card 1 of story-1 has none by the ruling on row 7 | **fail**: cards 1 and 18 | **fail**: card 18; the report says it has no test, the reason stands in the record only |
| about 45 and 55 tests | runs are counted, by the ruling | **fail**, 76 | **fail**, 92 |
| at most a tenth not needed | 13 of 76; 20 of 92 | **fail**, 17 % | **fail**, 22 % |
| within 5700 s, by the clock | `wall_s` | **fail**, 9178 s | **fail**, 6635 s |
| the same on a clean clock | builders, critics and test runs worked beside both (`checks.txt`) | **not measured** | **not measured** |
| the time of test runs and of waits named apart | waits for replies, outside `wall_s`: 641 and 654 s. One whole set on the seeded build, run by the operator: 269 and 274 s | **not measured**: no log gives the story's own test time | **not measured**, the same |
| the report agrees with the record | row 8 | **fail**: the open question; five bug numbers | **fail**: the open question; 27 bug numbers |
| the price is named | `cost.txt` | **pass** | **pass** |

- **The silent-loss clause turns on its reading.** The plan set it against "12 lost silently", and that number of the fifth pass was counted by the key, not by the record. By that count: 4 and 8 then, 4 and 3 now. Whether each of the seven was on the screen when it was left out is not measured.
- **The clock.** Story-1 is 3478 s over, story-2 935 s. The test runs beside story-2 that `checks.txt` gives a length for come to under 600 s in all; the light tests of the builder beside it have no length. So a clean clock would probably still leave it over: estimate, not verified.

## Repeatability

The verdict, all 8 table bugs and the nine roots before the additions are the same. The additions and the marks of row 5 are not. The two packages stand beside every line.

| row | story-1 (main-6) | story-2 (main-6b) | same |
|---|---|---|---|
| 1 | S-D1, S-D2, S-D3 | the same | yes |
| 2 | all 8, card 18 by a question | the same | yes |
| 3, 4 | 0, not ready | the same | yes |
| 5 | 23 | 24 | in number nearly; 16 marks shared. Right in story-1 only: R1, R2, R11, R26, R32, R33, R35; in story-2 only: R3, R5, R8, R14, R16, R19, R25, R39 |
| 6 without the additions | S-D1, 1, 3, 9, 14, 15, 18, 20, 25 | the same | **yes** |
| 6 after the walk | those, and places 1, 5, 7, 15, 23 | those, and places 1, 2, 15 | **no** |
| 6, her word | places 17, 18, 21 | the same | yes |
| 7 | 9 roots; card 1 by no test | 10 roots | no |
| 9 | [private] USD, 9178 s | [private] USD, 6635 s | 1.14 and 1.38 times; the clock not clean |

Twelve of the fifteen marks that differ in row 5 stand in the other story in a row labelled broken; R33, R16 and R25 are not named there.

Every root that differs, and where the other story lost it, read from its requirement list, plan, tests and report:

| root | has it | the other | lost at |
|---|---|---|---|
| place 5, a sold-out book held by the account stays after sign-in | story-1, BUG-02, names `AUTH.md` | story-2 found it and filed it (13), with a red test | **the requirement list, then the report**: its row and its file rest on the person's answer alone, while its neighbour row on the cut to the stock does cite `AUTH.md` |
| place 7, an id over 32 bits answers 500 | story-1, BUG-15; its plan names 99999999999 | story-2 never sent one | **the plan**: CHK-36 has a missing book, no oversized id |
| place 23, 1.5 put in at once is stored as 1 | story-1, BUG-12: from a line of 5, `item1-30.txt` | story-2 has the requirement and a red test | **the test**: 1.5 is typed key by key on a line of 1, where a change to 1 cannot be seen; the find was filed under card 3 (09) |
| place 2, registering on the way to checkout ends on the home page | story-2, file 23, names `AUTH.md`; added by its second tester | story-1 has no row, check or file | **the sources**: the report leaves registration out on purpose; CHK-15 signs in with a ready account |

- **No root differs because of the operator's answers.** Place 5: both were told in the same words that a sold-out book does not stay. The other three were in no question of either story.
- **Because of the two packages: not measured.** Nothing points at it: three of the four were lost in what each story listed or tried, and the fifth pass's stories, on one package, differed by four roots too.
- Filed by one story only and in no count: places 11 and 12 (story-1), 3 and 24 (story-2). Places 3 and 24 rest on answers that only story-2 got (points 11 and 12 of the rows 8 to 10 list).

### The fifth pass's stories against these two

"Larger" compares the distance between the two pairs' means with the larger distance inside a pair.

| row | P5: story-1, story-2 | P6: story-1, story-2 | which way | larger than between two stories of one pass |
|---|---|---|---|---|
| 1, 3, 4 | 3, 0, not ready | the same | none | - |
| 2 found | 6, 8 | 8, 8 | better | **no**: 1 against 2 |
| 2 called working | 1, 0 | 0, 0 | better | **no**: 0.5 against 1 |
| 5 | 25, 29 | 23, 24 | worse | **no**: 3.5 against 4; yet both are below both |
| 5 not named | 4, 8 | 4, 3 | better | **no**: 2.5 against 4 |
| 5 apart | 8, 1 | 11, 11 | more | **no**: 6.5 against 7 |
| 6 without the additions | 7, 9 | 9, 9 | better | **no**: 1 against 2 |
| 6 after the walk | 10, 10 | 14, 12 | better | **yes**: 3 against 2 |
| 7 roots, every seed and table bug | 9, 11 | 9, 10 | down | **no**: 0.5 against 2 |
| 7 roots, only row 6 after the walk | 10, 9 | 12, 11 | better | **yes**: 2 against 1 |
| tests written | 80, 119 | 76, 92 | fewer | **no**: 15.5 against 39 |
| 9 price, USD | [private], [private] | [private], [private] | dearer | **no**: the difference is about 0.13 of the spread |
| 9 time, s | 4620, 8429 | 9178, 6635 | longer | **no**: 1382 against 3809 |

- **By bug:** cards 14 and 25, each missed by one story then, are found by both. The sign-in form that stays is in both now, in one then. New in row 6: the sold-out book, the oversized id, the first visit's lost add. Two merges at once, in both then, are in neither now.
- **Row 5 fell because more true requirements stand in rows labelled broken**, not because more were left out: right and apart together were 33 and 30, and are 34 and 35.
- **The request, shown:** row 5 19 to 27, false bugs 1 to 0, row 6 11 to 12, price 0.98 times, time 6293 to 3622 s. Q44's word was `worse` then on rows 2 and 6; it is `worse` now on row 5.
- The package, her five answers, the operator's answers and the judges changed together. Two stories a pass cannot part a change from chance.

## Judgment calls

They stand as counted. "Flip" means a clause of either table or a verdict of the two comparisons.

| call | as judged | the other number | flips |
|---|---|---|---|
| **Rows 1 to 7, a and b** | | | |
| J1, the empty questions file | mended | none given | no |
| J2, a switched-off account is card 14 (**ruled**) | free run: row 2 4, row 7 6 | 3, 5 | no |
| J3, card 18 by a question, request | row 2 7; row 6 12 | 6; 11 | no |
| J4, card 15 called working, request | 1 | 0 | no: that row turns from better to equal for the stories |
| J5, row 5 from the reports only | free run 23, request 27 | 22, 25 | no |
| **J6, a split label read per part** | free run 23, request 27 | 24, 28 | **yes, if used on the free run alone: story-1 becomes `worse`**. Used on all alike it lifts the stories more (31, 32) and turns Q44; but it goes against the row's rule |
| J7, retyping counts as card 1 | row 7: a 6, b 7, c 9, d 10 | 7, 8, 10, 10 | no; card 1 of story-1 then has a test, card 18 still none |
| J8, row 7 split as row 6 | both given | - | no |
| **Rows 1 to 7, c and d** | | | |
| 1, card 18 (**ruled** in) | row 6 14, 12 | 13, 11 | no; the sets differ by the same four |
| 2, card 3 by its exact act | d row 7 10 | 9 | no |
| **3, what "states it" means** | c 23 | 21 | **yes: story-1 becomes `worse` than the free run**, and "neither story is worse" fails. Q44 stays |
| 4, R15, R29, R30 apart | no right mark | none given | no |
| **5, R13 in c by an expected result only** | c 23 | 22, my arithmetic | **yes, the same clause** |
| 6, test 55 of c | shows BUG-21 | none given | no |
| **Row 3 and row 6** | | | |
| 1, a 13 (**ruled** apart) | free run 0 false bugs | 1 | no |
| 2, b 15 | request 12 | 11 | no: story-2 turns from equal to better on row 6, row 5 still decides |
| 3, c 12; 4, c 27 | story-1 14 | 13 by either, 12 by both | no; the sets still differ |
| 5, c 17; 6, d 02 | 14; 12 | 15; 13 | no |
| 7, a source counts across outcomes, with her word | 6, 16, 17, 15 | 7, 18, 18, 17 | no; the sets still differ by places 2, 7 and 23 |
| ruling 2, written source against her word | b 12, d 12 | 16, 15 | no; story-2 is then worse on row 6 as well |
| **Rows 8 to 10** | | | |
| test 69 of d in row 7 | 28 or 29 tests | - | no |
| story-2's requirements by the judge's own join | 36 / 35 | 37 / 32 / 2 | no; the clause fails by the open question |
| the quick view | told beside the record | a lost requirement | **yes: the silent-loss clause**, pass by the record, fail by this |
| **Row 11** (five hard signs in each file) | the table above | (c) by method: c 14 of 21, d 11 of 20; b 12 of 18; by edge Q5 a 9 of 13, b 12 of 14 | no; shown only |
| **Row 12** (6 calls) | 23, 30, 29, 31 | c 28, d 30; by F and P 27, 34, 32, 33 | no; shown only |
| **The tests' need** | | | |
| **runs or code places (ruled: runs)** | 76, 92 | 45, 49 | **yes: "about 45 and 55 tests"** would pass |
| borderline cuts kept | 17 %, 22 % | 11 %, 16 % | no |
| joins and moves counted too | 17 %, 22 % | 25 %, 22 % | no |

- **Clauses that hang on one call:** "neither story is worse than the free run" (story-1's row 5: call 3 or 5); the number of tests (runs or places); the silent-loss clause (which list is asked).
- **Clauses that fail under every number the judges offered:** the set after the walk, both prices, Q44, the tenth, both times by the clock, the report against the record.

### Wrong statements in bug files that are not false

No row of part D counts them: row 3 counts false bugs, row 8 numbers against the record and severities with no reason.

| run | wrong | which |
|---|---|---|
| story-1 | 2 | BUG-20, "easy workaround (open the cart again)": only a reload helped. BUG-02, `AUTH.md` cited for a sentence it does not have |
| story-2 | 2 | 19, the merge "999+999 capped by stock only": it stays 999. 02, "a test would pass by luck": lost in 40 of 40 tries |
| request | 2 | BUG-13, only overlapping requests reach it: two tabs signing in lost books in 21 and 22 of 30. BUG-16, a test would mostly pass: lost in 40 of 40 |
| free run (P3) | 0 | - |

- BUG-02's citation touches row 6: place 5 is credited for "capped at stock", which `AUTH.md` does say. Without it story-1 has 13, and the sets still differ.
- BUG-20's workaround is the reason for its low severity; the other two runs that weighed this fault call it major.

### The tool's own keep-or-undo question

Put once by each of the three runs, answered `keep` each time. None was left open and no run was stopped at 20 USD, so no clause rests on it.

## Materials

| what could bend a count | rows it could bend | does a clause rest on it |
|---|---|---|
| **Two judges, two carriers for row 5:** the free run and the request were read from `report.md` only; the stories also from `requirements.md`, where the worst label of 53 and 71 rows counts | row 5 | **yes, the weightiest:** Q44 falls on row 5 alone, and story-1's equality with the free run too. What the reports alone would give the stories is not measured, nor which way it would go |
| The free run's right marks in four readings: 25, 24, 23, 23 | row 5 | yes: story-1's 23 is under two of them; story-2's 24 under one |
| The empty questions file of outcome-a, mended after the first reading | rows 3 and 6 of the free run | no: its judge says no count of rows 1 to 7 moves; the row 3 judge had the mended file; its one added root rests on `AUTH.md` |
| The totals of c and d seen by the judge of a and b | rows 1 to 7 of a and b | no: totals only, and the counts are by named tests |
| Walks taken over from the fifth pass: 39 of the 54 files | rows 3 and 6 | lightly: the same stand and builds. Statements no walk covered are listed by the row 3 judge; no count rests on them |
| The free run's tests were not run again | row 7 of the free run | lightly: outputs of the third pass |
| The kind of run could be told: c and d hold requirement and case lists | rows 1 to 7, 11 | their judge says it decided nothing; the direction, if any, is not measured |
| The operator's answer on the stale tab, against card 18 | whether the runs filed it | no: ruled alike in all three |
| The operator saw the quick view missing and did not say so | the silent-loss clause | no: the runs lost it themselves |
| Work beside the runs | row 9, time | "within 5700 s": the seconds added are not measured |
| Two judges in two passes for row 6's additions | P5 against P6 | no clause; it bends the one gain that reads larger than chance |

## Trail

- Whole: `arms.txt`, `checks.txt`, `README.md`, `repeats.md`, `repeats-list.md`, `brief-cost.txt`, `briefs-read.md`; the two stage 1 files, the row 3 file, the rows 8 to 10 file, the tests-needed file; the fifth pass's pass-line file; part D section 6; the runbook's sections on comparing, void runs and the third to sixth pass; seams Q42 to Q46.
- In part: both row 11 files (tables, hard signs, rulings); the row 12 file but its long table; `questions.md` (lines cut at 1400 characters); `cost.txt` by script; the fifth pass's row 3 file (places, calls) and lost-requirements file (its beginning); the plan's definition of success; the owner's words on price, silent losses and the sixth pass; the trace of story-2, its checks by hand.
- Outcome folders, c and d only, for the differing roots: both reports, both questions files, BUG-02, 12 and 20 of c, 09, 13 and 23 of d; by search the requirement lists, cases, traces and evidence; story-2's test of impossible cart quantities. The reports were read whole, so other clauses' facts were seen there; where one is used it stands in a judging file as well, but for the missing reason beside card 18 in story-2's report.
- By script: fingerprints of the free run (P3) and the three runs, each pair. `story-1 / story-2: package`; `story-2 / request: command, entry_line`; `story-1 / request: command, entry_line, package`; `free / each: answers, command, entry_line, knowledge, package, skills`. Control: the same script finds no differing cell between the two stories of the fifth pass. Ratios: 9.503, 8.339, 4.438; 3.220, 2.327, 1.270; to the request 2.141, 1.879; 2.534, 1.832.
- By script from the judging files' lists: row 5 23 and 24 right, 16 shared; row 6 6, 12, 14, 12, 11 shared by the stories. Condition: the lists as they stand, with the rulings. Of 54 walk rows 39 are taken over, 15 new.
- Negatives and controls: "story-2 sent no oversized id" (`2147483648|99999999999` over its text, test and report files: 0; the same search in story-1: 12 files). "Story-1 tried no registering on the way" (`register` in its lists, plan and bug files: only accounts made by the case and the report's left-out line; the same search finds file 23 in story-2). "No line on a public repository, a phrase or `compare`" (`checks.txt` of this pass: 0; the fifth pass's: found).
- By hand: row 7 in its three forms, T1, the means and distances between the passes.
- Not opened: `C:/QAFactory/mybooks-seeds`, `C:/QAFactory/mybooks-runs`, outcome-a and outcome-b, the transcripts. No test or walk was run, the stand was not touched.
- For the Lead: `checks.txt` lacks the `compare` outputs and the three void conditions named above. Part D asks the README to name the stage where each differing root was lost; the table above can serve.
- class completeness: every clause of both tables, every run by every row, every call of the eight files; neighbours walked: each differing root in both directions, row 5's other readings applied to all four runs alike, story-1's word with and without the package condition.
- replacement texts: none. probe: none -- a judging of finished runs, no diff.
