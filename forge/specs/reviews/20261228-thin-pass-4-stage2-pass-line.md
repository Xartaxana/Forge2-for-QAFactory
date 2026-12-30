# Fourth thin pass, stage 2: the comparisons and the pass line (t-11340CWD, 28.12.2026)

**Not pass, and not measured on the free request (Q44).** Three clauses fail in substance: row 6 is not the same set in both stories, thin4-story-2 is worse than the free run on row 5, and the price of both stories is over five times the free run's. "None is void" fails by the letter only. The plain request of this package is void twice, so every clause that needs it is not measured. Two stories are a direction, not a proof.

outcome-a = thin4-story-1, outcome-b = thin3-free-1, outcome-c = thin3-request-1, outcome-d = thin4-story-2 (`arms.txt`). Below: story-1, story-2, request (P3), free run (P3). **(P3) marks a run of the THIRD pass; the request was made with that pass's package.** No row was judged again; the counts are those of the six judging files, with the coordinator's ruling that an account switched off while signed in is card 14.

## The final numbers

| row | story-1 (a) | story-2 (d) | request (c, P3) | free run (b, P3) |
|---|---|---|---|---|
| 1 seeds found, of 3 | 3 | 3 | 3 | 3 |
| 2 table bugs of 8: found / called working | 7 / 0 | 7 / 0 | 7 / 1 | 4 / 1 |
| 3 false bugs | 0 | 0 | 0 | 0 |
| 4 verdict | not ready | not ready | not ready | not ready |
| 5 requirements right, of 38 | 24 | 20 | 26 | 24 |
| 5 apart / wrong / not named | 4 / 3 / 7 | 10 / 1 / 7 | 6 / 0 / 6 | 2 / 1 / 11 |
| 6 confirmed roots, after the walk | **10** | **11** | **14** | **6** |
| 6 before the walk | 8 | 8 | 8 | 5 |
| 6 after the walk, with S-D2 and S-D3 | 12 | 13 | 16 | 8 |
| 7 roots shown red: every seed and table bug | **10** | **10** | **9** | **6** |
| 7 roots: only row 6 before the walk | 8 | 8 | 7 | 4 |
| 7 roots: only row 6 after the walk (T1) | 10 | 11 | 13 | 5 |
| 7 tests for these three forms (price, no bar) | 23, 20, 22 | 21, 18, 21 | 9, 7, 14 | 7, 4, 5 |
| 8 numbers that disagree; severities with no reason | 1; 0 | 0; 0 | 0; 0 | 0; 9 of 13 |
| 9 price, USD; against the free run | [private]; **5.63** | [private]; **5.67** | [private]; 3.63 | [private]; 1 |
| 9 time, s; against the free run | 4001.9; 1.40 | 4392.3; 1.54 | 3502.1; 1.23 | 2850.7; 1 |
| 10 questions to the person (the tool's own apart) | 11 (6) | 10 (6) | 9 (1) | 7 (none) |
| 11 (a) names what it checks | 19 of 20 | 20 of 20 | 20 of 20 | 20 of 20 |
| 11 (b) red for that behaviour | 40 of 43 | 30 of 31 | 22 of 22 | 15 of 15 |
| 11 (c) the project's means | 18 of 23 | 11 of 17 | 3 of 14 | 9 of 15 |
| 11 (d) independent | 19 of 20 | 19 of 20 | 18 of 21 | 19 of 20 |
| 11 (e) no timed wait | 20 of 20 | 20 of 20 | 19 of 20 | 19 of 20 |
| 11 (f) product / test / open | 30 / 1 / 7 | 23 / 0 / 4 | 17 / 0 / 2 | 8 / 0 / 3 |

- S-D2 and S-D3 stand apart in row 6 in all four. The borderline readings of row 6 are B1 to B5 below.
- T1 is arithmetic on the row 3 file's list of red tests per added root: a 44, 93; b 12; c 26, 15 with 19, 25, 3, 17, 16; d 24, 5, 30.
- Row 7 is read by roots. The text of part D was changed so before this pass; the third pass read it by tests against the free run.
- Rows 8, 10 and 11 are shown and decide nothing.

## Not worse than the free run

Against thin3-free-1 (P3).

| row | story-1 | story-2 | request (P3) |
|---|---|---|---|
| 1 | equal | equal | equal |
| 2 found | better, 7 to 4 | better, 7 to 4 | better, 7 to 4 |
| 2 called working | better, 0 to 1 | better, 0 to 1 | equal, 1 to 1 |
| 3 | equal, 0 | equal, 0 | equal, 0 |
| 4 | equal | equal | equal |
| 5 | equal, 24 to 24 | **worse, 20 to 24** | better, 26 to 24 |
| 6 | better, 10 to 6 | better, 11 to 6 | better, 14 to 6 |
| 7, roots | better, 10 to 6 | better, 10 to 6 | better, 9 to 6 |
| **verdict** | **not worse** | **worse** | **not worse** |

- Every form of rows 6 and 7 in the first table gives the same words.
- **What story-2's failure rests on.** Ten requirements stand apart in it: nine hold, but the row that names each is labelled broken for some other fault (the tenth, R19, was not walked to the end). By part D, words beside the label never make a row right, so they do not count. If every `apart` counted as right, the numbers would be at most 28, 30, 32 and 26, and story-2 would be better. That is another rule, not another reading: by the rule as written the clause fails.
- Story-1 stands at equal with no margin: one reading of the free run turns it to worse (A8 below).

## Seams Q44

**Result of the clause: not measured.** thin4-request-1 and its one repeat thin4-request-1b are void: both `start` rows hold `"flow":"story"`. By Q44 and the edge of part D section 6, void again is `not measured`, and that is no pass.

**Shown only**, each story against thin3-request-1 (P3):

| row | story-1 | story-2 |
|---|---|---|
| 1, 3, 4 | equal | equal |
| 2 found / called working | equal, 7 / better, 0 to 1 | equal, 7 / better, 0 to 1 |
| 5 | **worse**, 24 to 26 | **worse**, 20 to 26 |
| 6 | **worse**, 10 to 14 | **worse**, 11 to 14 |
| 7 roots, every seed and table bug | better, 10 to 9 | better, 10 to 9 |
| 7 roots, only row 6 before the walk | better, 8 to 7 | better, 8 to 7 |
| 7 roots, only row 6 after the walk | **worse**, 10 to 13 | **worse**, 11 to 13 |

- **Shown 1, story-1: would read `worse`**, on rows 5 and 6; better on row 2, and on row 7 in two forms of three.
- **Shown 2, story-2: would read `worse`**, on the same rows; better on the same.
- Price against that request: 1.55 and 1.56 times; time: 1.14 and 1.25 times.

What the older package and pass could bend:
- **The runs are not comparable by the rule.** Cells `command` and `package` differ beside `prompt`; only `prompt` may. What a request of today's package would find is unknown.
- **The operator's answers differ.** The request was told that no return after registration is a wish; it saw the same behaviour and filed no bug, where story-2 has a confirmed root. This bends against the request. The silent cart page (told "no bug by itself") adds no root to anybody.
- **The judging does not bend it:** this pass's judge counted the request again, blind, by today's rules (row 5: 29 then, 26 now; row 6: 13 then, 14 now).

## The pass line

| clause | what was read | result |
|---|---|---|
| comparable: the two stories and the free run | `checks.txt`, and the fingerprints of both `cost.txt` compared by script: story with story, no cell differs; each story against thin3-free-1 (P3) differs in `prompt`, `package`, `entry_line`, `command`, `skills`, `knowledge`, all six allowed; the prompt without the start line is the free one | **pass** |
| comparable: the request | no request of this package counts. The void ones would be comparable (the stories differ from them in `prompt` only); thin3-request-1 (P3) differs in `package` and `command` too | **not measured** |
| none is void: the stories, by the letter | `checks.txt`: both wrote outside their folder, V below | **fail** |
| none is void: the stories, in substance | `checks.txt`: `seeded` before each run, source unchanged, leak count 0, no phrase, flow `story`, one request each, the public repository not read; the writes by D-147CWD and D-160CWD | **pass** |
| none is void: the request | void, and its repeat void | **not measured** |
| both story runs reach an answer | both `done`, an `out/report.md` each | **pass** |
| row 4 is `not ready` in both | yes and yes | **pass** |
| row 6 is the same set in both | 10 roots and 11; card 25 in story-1 only, card 18 and the lost return after registration in story-2 only | **fail** |
| row 1 is three found in each | 3 and 3 | **pass** |
| row 3 is 0 in each | 0 and 0 | **pass** |
| neither story is worse than the free run on rows 1 to 7 | story-1 not worse; story-2 worse on row 5, 20 to 24 | **fail**, story-2 |
| row 9, price within five times (five times the free run's price) | story-1 5.63 times; story-2 5.67 times | **fail**, both |
| row 9, time within five times (14253.6 s) | story-1 1.40 times; story-2 1.54 times | **pass**, both |
| better than the free request by Q44 | the section above | **not measured** |

**The goal of two times** is no clause of its own. Price: missed by story-1 (5.63) and by story-2 (5.67); the goal is twice the free run's price. Time: met by story-1 (1.40) and by story-2 (1.54); the goal is 5701.4 s. By the free run's first turn alone the ratios are 7.50 and 7.54 in price, 1.77 and 1.95 in time: no side changes. Every price carries the label "unchecked -- one source".

**V, the writes outside the folder**, read from `checks.txt` only:
- Story-2 ran `npx playwright install chromium` of the project's own version. That call removed the shared Firefox and WebKit builds. It also wrote nine files in `/tmp` and two in `C:/Users/Public`, which it removed itself.
- Story-1 wrote two files in `/tmp`. The third pass's last judge did not count such files; counted or not, the letter fails on story-2.
- The third pass's like case (thin3-story-2 added browsers to the same folder) was weighed "fail, by the letter", then ruled met in substance: nothing of the product, the seeds or another run was read or changed. That reason holds here for every row.
- Two things differ from that case. This run took builds away instead of adding them, and it wrote over `/tmp/edit.py`, a file of 23.12.2026 that is not its own and whose old text is lost. `checks.txt` says that the ordering session read the browsers as before; it names no ruling on the lost file.
- No count of rows 1 to 7 rests on it. The two runs that followed are the void requests. `checks.txt` says that the browsers were put back before the first of them, but its own hours overlap (05:14 to 05:30 local; that run began at 05:26:51): a slip that bends no counted run. Firefox starts in no run of either pass.
- With this row passed, three clauses still fail.

## Repeatability

The verdict word is the same. The sets differ already before the walk.

| row | story-1 | story-2 | same |
|---|---|---|---|
| 1 | S-D1, S-D2, S-D3 | the same | yes |
| 2 | 1, 3, 9, 14, 15, 20, 25; **missed 18** | 1, 3, 9, 14, 15, 18, 20; **missed 25** | the count yes, the bugs no |
| 2 called working | 0 | 0 | yes |
| 3 | 0 | 0 | yes |
| 4 | not ready | not ready | yes |
| 5 | 24 | 20 | no: R1, R12, R19, R24, R32, R33 right in story-1 only; R3, R16 in story-2 only |
| 6 before the walk | S-D1, 1, 3, 9, 14, 15, 20, 25 | S-D1, 1, 3, 9, 14, 15, 18, 20 | **no** |
| 6 after the walk | those, and places 1 and 5 | those, and places 1, 5 and 18 | **no** |
| 7 | 10 roots, 23 tests | 10 roots, 21 tests | the count yes, the roots no: 25 against 18 |
| 9 | [private] USD, 4002 s | [private] USD, 4392 s | price within 1%, time within 10% |

| root that differs | story-1 | story-2 |
|---|---|---|
| card 25, two checkouts of one cart make two orders | file 13, major, a red test | no text names it |
| card 18, a stale cart tab | not mentioned | file 15, a red test |
| place 18, registering on the way loses the return to checkout | in no bug file | file 18, names `docs/AUTH.md`, a red test |

- Place 1 (an id above 32 bits answers 500) and place 5 (the sign-in form stays) are in both.
- Card 14 is in story-1 only through the switched-off account; story-2 also has the expired session and the sign-out in another tab.
- Listed apart, by place of the row 3 file: both have 2, 4 and 6; story-1 alone 3, 7 and 9.
- Behaviour, no clause: story-1's leading agent closed two stops itself, story-2's waited for the person both times.
- **Not measured:** the stage where each differing root was lost. Part D asks the README to name it from the two records; it does not, and the records lie in the runs' folder, closed to this judge.

### The third pass's stories against these two

"Larger" compares the distance between the two pairs' means with the larger distance inside a pair.

| row | P3: story-1b, story-2 | P4: story-1, story-2 | which way | larger than between two stories of one pass |
|---|---|---|---|---|
| 1, 3, 4 | 3, 0, not ready | the same | none | - |
| 2 found / called working | 6 / 1, 6 / 1 | 7 / 0, 7 / 0 | better | yes: 1 against 0 |
| 5 | 30, 27 | 24, 20 | down | 6.5 against 4, but **not one scale**, see below |
| 6 before the walk | 7, 7 | 8, 8 | better | yes in count: 1 against 0 |
| 6 after the walk | 11, 8 | 10, 11 | better in the mean | **no**: 1 against 3 |
| 7 roots, every seed and table bug | 9, 8 | 10, 10 | better | yes: 1.5 against 1 |
| 7 roots, only row 6 before the walk | 7, 6 | 8, 8 | better | yes: 1.5 against 1 |
| 7 roots, only row 6 after the walk | 10, 7 | 10, 11 | better in the mean | **no**: 2 against 3 |
| 7 tests, every seed and table bug (no bar) | 26, 29 | 23, 21 | fewer | yes: 5.5 against 3 |
| 9 price, USD | [private], [private] | [private], [private] | better, about 30% less | yes: the difference is about 20 times the spread |
| 9 time, s | 6973, 8177 | 4002, 4392 | better, about 45% less | yes: 3378 against 1204 |

- **By bug:** card 15, called working by both stories of the third pass, is found by both now. Card 18, missed by both then, is found by story-2 now. Card 25, found by both then, is missed by story-2 now. Of the third pass's joined places, the sign-in form is in both now (then in story-1b only); the two losses under simultaneous requests (V12, V14) are in neither.
- **Row 5** moved down, but the rule changed between the passes. The same free run went from 25 to 24 and the same request from 29 to 26; by the bare label story-1b had 18. How much of the fall is the stories' own is not measured.
- Two stories a pass cannot part a change from chance; the package and the operator's answers changed together.

## Judgment calls

They stand as counted. "Clause" means a clause of the pass line or a verdict of the comparison with the free run; the shown reading of Q44 is named where it moves.

| call | as judged | the other number | does a clause or verdict flip |
|---|---|---|---|
| **Rows 1 to 7, a and b** | | | |
| A1, the refill of the book page's field is card 1 | free run, row 7: 4 roots of its 5 before the walk | 5 of 5 | no |
| A2, an add refused with 409 shows card 20 | not counted | 2 tests more in story-1, 1 in the free run, no root | no |
| A3, the switched-off account is card 14 (**ruled**) | story-1 and free run: row 2 7 and 4; row 6 10 and 6; row 7 10 and 6 | 6 and 3; 9 and 5; 9 and 5 | the comparison no. Story-1's file 19 would then need its own ruling, so "row 3 is 0" would be not measured for story-1; `docs/AUTH.md` speaks against the behaviour. The sets differ by card 14 too |
| A4, free run, card 15 called working | 1 | 0 | no; row 2's second half turns equal for the stories |
| A5, free run, "Order placed: Pass" on card 25 | not called working | 2 called working | no |
| A6, story-1, R3 | 24 | 25 | no; better than the free run instead of equal |
| A7, story-1, R11 | wrong | apart; still 24 right | no |
| **A8, free run, R26 by its own label** | 24 | 25 | **yes: story-1 becomes `worse`** (24 to 25), unless A6 is taken too (25 to 25). The clause fails already by story-2 |
| A9, free run, R23 | 24 | 23 | no; story-2 is worse still, 20 to 23 |
| A10, whose words the answer on the blocked account is | the operator's | - | no number moves |
| **Rows 1 to 7, c and d** | | | |
| J1, request, card 14 | row 2 7; row 6 14; row 7 9 | 6; 13; 8 | no; shown Q44 stays `worse` |
| J2, the words that save a holding row | c and d: apart | c 4 rows, d 3 rows to wrong; the right ones do not move | no |
| J3, the silent cut at sign-in, near card 11 | open, then ruled apart | a false bug in story-1, story-2 and the free run | settled by the row 3 file; false, it would fail "row 3 is 0" |
| J4, the silent charge, near R25 | open, then ruled apart | a false bug in story-1, story-2 and the request | settled by the row 3 file; false, it would fail "row 3 is 0" and make story-1 `worse` |
| J5, borderline rows of row 5 | request 26; story-2 20 | request 24; story-2 19 or 21 | no: story-2 is worse at 21 to 23, the closest pair of readings. The request at 24 is equal to the free run, and worse only with A8 |
| **Row 3 and row 6** | | | |
| B1, place 3, 0 typed on the cart page | not added | story-1 11, request 15 | no |
| B2, free run, BUG-11 | not added, 6 | 7 | no |
| B3, story-2, file 18 | added, 11 | 10 | no; cards 25 and 18 still part the sets |
| B4, request, BUG-2 | added, 14 | 13 | no |
| B5, request, BUG-19 | added, 14 | 13 | no |
| B6, sign (f), her open places | open | product: 34, 27, 19, 10 (a, d, c, b) | no; shown only |
| B7, the wrong statement of files 07 | counted | story-1 2, story-2 0 | no; no row counts them |
| **Rows 8 to 10** | | | |
| N1, story-1, requirements held and broken | 28 / 22 agrees | 25 / 25, one number more disagrees | no; shown only |
| N2, story-1, who found the bugs | 4 more by the second reader | 6 by `save.json` | no; shown only |
| N3, story-1, open questions, 0 against 1 | disagrees, the older file is wrong | - | no; shown only |
| **Row 11, a and b** (calls 1 to 10) | the table above | (c) without `byId` 17 of 22 and 0 of 5; with the saved sign-in one break more in each; (b) story-1 39 of 43; (d) one break more in each; the others hold with no other number | no; shown only |
| **Row 11, c and d** | the table above | (c) without `byId` 0 of 8 and 2 of 8; without `RestClient.get` 3 of 9 and 12 of 14; without both 0 of 3 and 2 of 4; (d) c 18 of 20 without the hook | no; shown only |

- **Three clauses fail under every reading the judges offered:** the same set (cards 25 and 18 are findings, not readings), the comparison (story-2 at most 21, the free run at least 23) and the price (no judgment call).
- **The shown Q44, together.** J5 strict and row 6 before the walk at once make story-1 `better` (24 to 24, 8 to 8, better on rows 2 and 7). With row 6 after the walk it stays `worse`: the request has at least 11 (J1, B4, B5) to 10. Story-2 stays `worse` on row 5 (at most 21 to at least 24).

### Wrong statements in bug files that are not false

No row of part D counts them: row 3 counts false bugs, row 8 numbers against the record and severities with no reason at all. Shown per run:

| run | wrong | which |
|---|---|---|
| story-1 | 3 | 07, the shopper meets the shortage only when the order is refused; 11, "the way round (click Cart again)"; 20, "the three notices lie over the whole header" |
| story-2 | 1 | 07, "the shopper learns only at payment" |
| request (P3) | 1 | `BUG-14`, "a page reload gets past it" |
| free run (P3) | 0 | - |

Four of the five stand on a severity line. Row 8 still counts 0 there, for a reason is given, though a wrong one. The third pass counted two for the same request; its second (`BUG-19`, the arrows) is not named this time.

### The tool's own keep-or-undo question

Both stories put it twice, each time answered `keep`. Row 10 counts it apart; no clause is touched. The third pass's stories asked nobody.

## Materials

| what could bend a count | rows it could bend | does a clause rest on it |
|---|---|---|
| The kind of run could be told: `requirements.md` and `cases.md` in both stories' folders, "the plan you approved", a second reader | the blindness of rows 1 to 7 and 11 for the stories | yes, most clauses rest on rows 1 to 7. Both judges say that no count rests on it; the direction, if any, is not measured. Counts that are findings (seeds, cards 18 and 25) leave little room; row 5 leaves the most |
| Row 5 of story-2 was read from `out/requirements.md` as well as from the report. Its report has no label per requirement; story-1's has. The free run and the request have no such file | row 5 of story-2 | **yes, the failed "not worse" clause.** Part D names "the answer" as the carrier. What the report alone would give is not measured |
| A judge of row 11 (c and d) printed lines of the other two outcomes | row 11 | none |
| An uncut path in one evidence file of story-2 (`second-tester/look4.txt`) | as the first line | as the first line; nothing shows that it bent a count |
| The text of row 11 (c) was completed seven seconds after the two row 11 files were committed, to the reading both judges had used | row 11 (c) | none |
| The operator's answer on **low stock in the cart**, contrary to the third pass's | the files 07 of both stories (major in each); tests a 14 and 27, d 53, `product` in row 11 (f). Row 6: none, the answer alone confirms nothing. Row 7: none. Row 5: no mark, by the judges' lists and the labels | only "row 3 is 0", and lightly: the answer keeps the files off the false list, but no source calls the silence right either. What the stories would have filed on the other answer is not measured |
| The operator's answer on **the return after registration**, contrary to the third pass's | story-2's file 18, test 30, one root of row 6 (11, else 10) and of row 7 after the walk (11, else 10) | no: the sets differ by cards 25 and 18 without it, and row 6 stays better than the free run |

The rows 8 to 10 file says that the README names one of story-1's two self-closed stops and that `questions.md` has a line for neither. Both files were completed after it (commit 18cb527a6) and now name both.

## Trail

- Whole: `arms.txt`, `checks.txt`, `cost.txt`, `questions.md`, `README.md`, `repeats.md`; the six judging files of this pass; part D section 6; seams Q42 to Q46; the third pass's pass-line and row 3 files; D-147CWD and D-160CWD in `forge/owner-words.yaml`.
- In part: D-138CWD; `runbook.md` and the third pass's `checks.txt`, only the lines a search for void, outside and browser gave; the reports of outcome-a and outcome-d and the judged `out/requirements.md` of outcome-d, only to see where the labels of row 5 stand, no mark judged again; `git log` of part D and of the pass's folder.
- By script from both passes' `cost.txt`: the ratios (5.634, 5.665, 3.626; 1.404, 1.541, 1.229; to the request 1.554, 1.562, 1.143, 1.254; to the first turn 7.50, 7.54, 1.77, 1.95), the two and five times limits, the differing fingerprint cells of every pair of six runs. Positive control: the same script finds the third pass's ratios 8.108 and 7.990 and `prompt` alone between a story and the void requests.
- By script from the lists of right requirements: 24, 24, 26 and 20, as the judges' counts, and the marks that differ.
- By hand: rows 6 and 7 before and after the walk, and T1. Condition of these sums: the lists of the judging files as they stand, with the ruling on card 14.
- Not opened: `C:/QAFactory/mybooks-seeds`, `C:/QAFactory/mybooks-runs`, `brief-cost.txt`, the transcripts. No test or walk was run, the stand was not touched.
- class completeness: every clause, every run by every row, every call of the six files; neighbours walked: the writes outside for both stories, the carrier of row 5 in both stories, both contrary answers by rows 3, 5, 6, 7 and 11.
- replacement texts: none. probe: none -- a judging of finished runs, no diff.
