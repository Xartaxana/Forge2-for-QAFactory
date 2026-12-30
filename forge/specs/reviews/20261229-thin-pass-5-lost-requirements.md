# Fifth thin pass: where the stories' requirements were lost (t-11534CWD, 29.12.2026)

A reading of finished runs, not a gate. The numbers of the pass stand; nothing is judged again and no fix is written. story-1 = outcome-c, story-2 = outcome-d, the plain request = outcome-b, the free agent = outcome-a. Requirements go by their R number and a topic. REQ, CHK, SRC, FND are rows of the story's own record; `#n` is the test number in the outcome's `tests-both.txt`. "Plan critic" is the stage `story_plan_check`; "last critic" is the critic after the testing.

## Short answer

- 22 losses: 13 in story-1, 9 in story-2 (the fourth pass: 32, 14 and 18).
- **12 are silent**: 4 in story-1, 8 in story-2. All 12 lines were on the screen of the source stage. The fourth pass had 12 of the same cause, so the rework has not lowered this number.
- Losses by a wrong label fell from 16 to 8, all of the fall in story-2.
- 21 of the 22 could have been stopped by the plan critic. It stopped none, and its own changes made 3.

## A1, A2, A3. Every lost requirement

"On screen" means the line was found in a tool result of that stage's transcript, not only claimed in the record.

### Not named: 12, all silent

| Story | R, topic | Source | Source stage | Where lost | Checked all the same? | Plan critic | Last critic |
|---|---|---|---|---|---|---|---|
| 1 | R15, delivery choice, codes, breakdown | README | on screen | left out in silence; SRC-6 says "shipping and tax" as if taken | no | line on screen, nothing said | line not on screen |
| 1 | R21, order status road | README | on screen | left out in silence; the group words "cancellation, admin" touch one end of it | no | on screen, nothing | not on screen |
| 1 | R29, delivery price and tax rules | API description, test-id page | on screen | left out in silence | no | on screen (test-id page), nothing | on screen, nothing |
| 1 | R30, wording of code refusals | test-id page | on screen | left out in silence | no | on screen, nothing | not on screen |
| 2 | R15, as above | README | on screen | left out in silence | no | README not opened | not on screen |
| 2 | R16, stock after an order | README | on screen | left out in silence; SRC-5 says "reduces stock" as if taken, no row holds it | seen in passing: `part1/p8-double-order-and-build.txt`, 10 to 2 after two orders of 4 | the words of SRC-5 on screen, nothing | the same |
| 2 | R21, as above | README | on screen | left out in silence | no | not opened | not on screen |
| 2 | R25, server sets the price | API description | on screen | left out in silence | in effect: BUG-21, the raised price was charged | not opened | on screen, nothing |
| 2 | R28, refund after a failed order | test-id page, API description | on screen | left out in silence | no | not opened; FND-48 leaves out two buyers of the last copy | on screen, nothing |
| 2 | R29, as above | API description, test-id page | on screen | left out in silence | no | not opened | on screen, nothing |
| 2 | R30, as above | test-id page | on screen | left out in silence | no | not opened | not on screen |
| 2 | R33, the emptied cart's screen | test-id page | on screen | left out in silence | yes, works: `cart-page.spec.ts:106`, #87 green | not opened | on screen, nothing |

None was in a list and dropped later. None was asked: all 24 question texts were searched, in the language they were put in. What the person did read at the first stop makes it worse, not better: the words "shipping and tax" (story-1) and "reduces stock" (story-2) stand in the part of a source row that tells what was taken.

Two counts hang on a reading. R21 of story-1 is called silent although "cancellation, admin" was named as left out; if that is enough, 11 are silent. R28 of story-2 is called silent although its report lists, as not covered, a possible "charge with no order" and two buyers of the last copy; the rule on the refund itself is nowhere. If both are let through, 10.

### Named, but not right: 10

| Story | R, topic | Checked? | Said to the person? | Where lost | Plan critic |
|---|---|---|---|---|---|
| 1 | R3, three copies and subtotal | yes, works | yes, the passed line stands under a broken row | CHK-5 hangs "erase, then type" on REQ-2 | nothing |
| 1 | R8, same book in both carts | yes, works | the same | "two merges at once" hung on REQ-44 | **wrote it** (FND-13) |
| 1 | R11, cart quantity within stock | yes, works | the same | two-digit typing hung on REQ-36 | touched the check (FND-18), not this |
| 1 | R22, wishlist move | yes, works | the same | a failing removal hung on REQ-5 | **wrote it** (FND-15) |
| 1 | R26, order refused without stock | yes, works | the same | REQ-70 joins the refusal and what the person is told | rewrote the row, left it joined |
| 1 | R32, badge count | yes, works | the same | REQ-29 joins seven events; the merge bug breaks one | nothing |
| 1 | R36, guest sent to sign-in | yes, works | only by implication | REQ-50 joins three facts with one expected result, the return | nothing |
| 1 | R28, refund after a failed order | no | **yes, with a reason and a question** | see K5 below | nothing |
| 1 | R24, one cart makes one order | one order only, #71 green | **no: the untried double order is said nowhere** | TGT-8 names adds and merges at once, not orders | "every target is walked" (FND-19) |
| 2 | R22, wishlist move | yes, works | yes, the passed line | a failing removal hung on REQ-114 | **wrote it** (FND-42) |

R24 is no silently dropped requirement, but it is a silent gap in checking: a 13th place where the person is not told.

## A4. The story's loss or everybody's

| R | Free agent (a) | Plain request (b) | Stories | Whose |
|---|---|---|---|---|
| R15, R21, R29, R30 | not named | R15 apart, R29 wrong, the others not named | both not named | everybody's |
| R28 | not named | not named | 1 apart, 2 not named | everybody's |
| R16, R25 | not named | not named | 1 right | everybody's but story-1 |
| R26, R36 | apart | apart | 2 right | everybody's but story-2 |
| R24 | wrong | right | 2 right | story-1 and the free agent |
| R33 | right | not named | 1 right | story-2 and the plain request |
| R3, R8, R11 | right | not named | 2 right | story-1 and the plain request |
| R22 | right | right | both apart | **the stories' own** |
| R32 | right | right | 2 right | **story-1's own** |

## A5. Against the fourth pass

Over both stories, 20 different requirements were lost then and 16 now.

- Lost again, 13: R3, R11, R15, R16, R21, R22, R24, R28, R29, R30, R32, R33, R36.
- No longer lost, 7: R1, R12, R13, R14, R19, R27, R39.
- New, 3: R8, R25, R26.

| Cause of the fourth pass | Then (1 + 2) | Now (1 + 2) | Cured? |
|---|---|---|---|
| One label for several facts | 7 + 9 = 16 | 7 + 1 = 8 | in part. Story-2 wrote one fact a row. The outcome per expected result is now printed, so none is "wrong" any more, only apart |
| Read, left out in silence | 6 + 6 = 12 | 4 + 8 = 12 | **no** |
| Folded into another requirement | 0 + 1 | 0 | yes: R13 has its own row in both lists from the first stage |
| Source read in part, line never seen | 1 + 0 | 0 | the cause yes, the requirement no: R30 was now on screen and left out |
| A bug on one road, the other not taken | 0 + 1 | 0 | R19 is judged right in both. Story-2 still names only the add; that such an account cannot order is taken in SRC-6 and held by no row |
| The act twice at once not planned | 0 + 1 | 1 + 0 | no: the text now asks it of later acts too; story-2 planned it, story-1 did not |
| Named, not checked, with a reason | 0 | 1 + 0 | new, and honest: it would have been a silent one |
| Sum | 14 + 18 = 32 | 13 + 9 = 22 | |

What the new `left out:` did: both authors filled it with other features (admin, invoices, reviews) and in no row with a statement they had read on checkout. It is a summary by the one who left things out, and nobody compares it with the source before the testing.

What did work: the last critic's new question. It found R27 in both stories (FND-100, FND-148) and R28 in story-1 (FND-100); R27 was then tested and is right in both. Without it 15 would be silent. It missed the rest for a plain reason: both last critics searched the README and the test-id page for the word "cart" (their commands say so; story-2 also for "move to"), and took only the cart, wishlist, checkout and order paths of the API description. The lines of R15, R21 and R30 do not hold that word. The lines of R25 and R29 were on both screens; story-1 already held R25, story-2 did not, and neither held R29. Story-2's closing row says "nothing missing for adding" (FND-159).

## A6. Causes and the smallest place to change

| Cause | story-1 | story-2 | Text that allows it (`assignments.yaml`) | Smallest place to change |
|---|---|---|---|---|
| K1. Read, left out in silence | 4: R15, R21, R29, R30 | 8: R15, R16, R21, R25, R28, R29, R30, R33 | story_sources, step 3, forbids it but asks for the account "by groups in a few words". story_plan_check, step 1: "Open the sources that state most"; none of the four questions of step 2 holds a source against the requirements | story_plan_check, step 2: one more question, the last critic's own ("does one say something that no requirement holds and its `left out:` does not name?"), over every source read, line by line and not by a word search |
| K2. A fault beyond the requirement's words hung on it | 4: R3, R8, R11, R22 | 1: R22 | story_plan, step 5: "`proves` says of each expected result which of them it proves"; nothing says when it needs a requirement of its own. The tester's text does say it ("never breaks that requirement: it is a requirement of its own"), after the plan is agreed | story_plan_check, step 3, where rows are added and revised: the tester's sentence, for its own changes and the planner's |
| K3. One row joins several facts | 3: R26, R32, R36 | 0 | story_sources, step 3, forbids it ("never several joined in one"); story_plan_check, step 3, only permits the cure: "may be split" | the same step 3: "may" becomes a duty |
| K4. A later act not planned twice at once | 1: R24 | 0 | story_plan, step 2, asks it ("each later act that takes its result"); story_plan_check asks whether checks cover targets, not whether the targets hold what step 2 lists | story_plan_check, step 2, first question |
| K5. Named, not checked, a road untried | 1: R28 | 0 | critic, the `send_back` sentence: a missing thing goes back, but nothing asks for a try first; FND-100 itself offered "or name them as not checked". The reason given is that the race of two buyers "was not forced", which is no hindrance: the plain request ran that race 30 times | critic, the `send_back` sentence |
| Sum | 13 of 38 (25 right) | 9 of 38 (29 right) | 22 | |

K1 to K4, 21 of the 22, meet at one stage: the plan critic. Four short changes to one text would reach them. K1 comes first: it is the owner's rule W-900CWD, it is the larger half, and it did not move. For K1 a text may not be enough: story-1's plan critic had all four lines before its eyes and said nothing, so the question should ask for an answer that shows, a line a source in its closing row.

## Not measured

- Whether any of these changes would bring a requirement back: no run was made.
- Whether the fall from 32 to 22 is the rework's doing: two runs a pass, and the two stories of this pass differ from each other as much as the passes do on some causes.
- Why the authors left the lines out: no row or message gives a reason, and the transcripts were searched for the source lines, not for reasoning.
- What a line-by-line comparison in the plan critic would cost.

## Trail

- Read whole: `judging-cd`, the fourth pass's file, the requirements key, `arms.txt`, the texts of story_sources, story_plan, story_plan_check, critic, story_report, second_tester and both stops in `assignments.yaml`; the tester's text only to the end of its part one. Of `judging-ab`: the requirement rows and rulings, by search. Of part D: the lines on requirements and row 5.
- Records, by script and by kind, never whole: all SRC, ASM, UND and REQ rows; FND of the plan, plan critic and last critic (each to its first 700 or 160 characters, the ones cited here whole); the checks behind every lost row.
- Answers: every requirement row of c and d; both reports, their parts on checks made, not checked and sources; reports of a and b by search.
- Transcripts: 22 files of the two story runs searched for 13 source strings; the calls that brought them were read for the source stage, both plan critics and both last critics. The four product documents are byte-equal in both runs.
- Negatives and controls. "Named nowhere": reports, requirements, cases, questions and bug files of c and d, case-insensitive, for delivery, codes, tax, status, recomputed prices, refund, refusal wording, stock after an order. The same search finds R16 and R28 in c, and "merge" 56 and 50 times. In d "Shipping, Tax" occurs once, as text copied from the screen in BUG-18; not counted. "The double order is said nowhere" in c: its report for twice, double and at once; the search finds the double add and the double merge, no order. "None was asked": the questions searched for the same topics, with "cart" as the control (18 and 35 hits); the few hits are on the unshown sum, the lost connection and, in story-2, the double order.
- Not opened: `seed`, `patch.diff`, `leak.txt`, `stand-check`. No stand and no test was started. No other file was written in the repository.
- probe: none -- a reading of finished runs. replacement texts: none.
