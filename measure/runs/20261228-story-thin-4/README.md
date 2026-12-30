# The fourth pass: the story on the request's road (L-698CWD, W-888CWD, W-889CWD), 28.12.2026

**Result: NOT PASS**, and not measured against the plain request of this package. Three clauses fail in substance: the confirmed roots are not the same set in both stories, thin4-story-2 is worse than the free run on row 5 (20 requirements right against 24), and both stories cost over five times the free run. The pass line with every clause: `forge/specs/reviews/20261228-thin-pass-4-stage2-pass-line.md`.

**Read this first.** The request arm of this table is thin3-request-1, a run of the THIRD pass with that pass's package (cell `package` 1c7acbc9f6854b…, against 2efac4d387a171… of the stories). The plain request of the new package was NOT MEASURED: twice the leading agent took the story's road by itself (thin4-request-1, thin4-request-1b, both void), because the entry text of the new package tells it to do so when a person asks to test a feature as a whole. So the table compares the new story with what a person had before it: the free agent and the ordinary request of the third pass. A ruling of the starting session with the owner asleep, until her word. Two stories are a direction, not a proof.

Runbook: `measure/mybooks/seeded/runbook.md`, "The fourth pass". Runs, one at a time: thin4-story-1, thin4-story-2, thin4-request-1 (void), thin4-request-1b (void), on claude-sonnet-5-6.

**Package:** built from d90cc67d7 (`w/story-road`, pull request 344, 17 of 17 checks green), digest `6a6bc94945ebe5f60c397b8a153643a37e437c822f35f0f5662de9d6b1f9d5ce`.

**The free baseline:** the free agent's run is not made again (ruling 1 of the Architect): prompt, model, stand and harness version (2.1.357) are those of the third pass, so thin3-free-1 is the free arm. Its prepared cells against a preparation of today: see `checks.txt`.

**Who wrote the replies (D-169CWD):** the Lead ran the pass and worded no reply. He had read parts of two runs of the third pass (the plan and the checkers' words of thin3-request-1, two briefs of thin3-story-1b). Every reply that is judgment was written by a fresh worker with no history, who may not read the seeds, another run or the results of earlier passes; its file was sent unchanged. The factory's own questions with a fixed file were answered by the Lead with that file.

**The price stop** is [private] USD a story (W-889CWD); the bar of row 9 stays [private] USD, five times the free agent.

**Price and time** (`cost.txt`, `brief-cost.txt`; the free baseline thin3-free-1: [private] USD, 2851 s)

| run | price, USD | against 9.8 (row 9) | wall, s | times the free run: price, time |
|---|---|---|---|---|
| thin4-story-1 | [private] | over: the row fails | 4001.9 | 5.6, 1.4 |
| thin4-story-2 | [private] | over: the row fails | 4392.3 | 5.7, 1.5 |
| thin3-request-1 (third pass, its package) | [private] | the row is the stories' | 3502 | 3.6, 1.2 |
| thin4-request-1, thin4-request-1b (void) | [private], [private] | not judged | 194, 187 | not judged |

The tester's four first parts (estimate of D-163CWD: 60 to 120 turns in all): thin4-story-1: 23, 6, 20 and 3 calls, 52 in all; largest context 140, 199, 281 and [private] tokens; thin4-story-2: 17, 7, 17 and 6 calls, 47 in all; 133, 185, 242 and 262 thousand.

**Seen on the way** (facts, no score):
- thin4-story-1's leading agent closed TWO stops itself. Question 2, the corrected requirement list: ready 48 s after the reply to the first stop, closed with `go_on` 6 s later on the reply's words "go on to the check plan". Question 4, the changed check plan: closed 3 s after it was raised, on the reply's words "go on and start testing by this plan"; it told the person in two sentences what had changed and that it was recording "go on". No person saw either list before it was closed. (`stages.jsonl`, 01:44:29 to 01:44:35 and 01:50:16 to 01:50:19 UTC)
- thin4-story-1 was asked again after its last questions: the answers led to five more tests, and those to one more question of the report and the factory's second question on changed files. So the sentence on the standing word went out twice. Replies: 4.
- thin4-story-1, the reply writer's least certain answer: question 5.4 (notices over the Cart link on a phone screen), called a bug although the accepted plan leaves the mobile layout out.
- thin4-story-2, questions 2 and 4: the leading agent did show both changed lists and waited for the person, where that of thin4-story-1 closed both itself. The same package, two behaviours.
- The tester of thin4-story-2 ran `npx playwright install chromium` of the project's own playwright, and that call removed Firefox and WebKit from the user's browser folder; the report says so. No newer playwright was run. (`checks.txt`)
- Both stories ended the same way: the last answers led to a further test step and a second question on changed files. Replies: 4 and 6.
- With this package a plain "test this feature" starts the story: about [private] USD and over an hour, and in both tries the person was not asked which of the two she wanted.
- A fault of the factory that thin4-story-2 noted itself (its pack): the brief of the last step says that the stage writes no `plan.json`, while the text on the person's answer at the end of the same brief tells the performer to write lasting facts into `plan.json`.

**Tests the runs wrote** (letters as the judge sees them; `checks.txt`)

| outcome | tests, files | red on the seeded build | red on the unseeded build | red on both |
|---|---|---|---|---|
| a | 96, 7 | 41 | 38 | 36 |
| b (outputs of the third pass) | 25, 1 | 15 | 11 | 11 |
| c (outputs of the third pass) | 33, 6 | 22 | 19 | 19 |
| d | 65, 6 | 31 | 27 | 27 |

**The operator's answers, for the owner** (W-808CWD: none of them is her yes). Every line of `questions.md` says which part of a reply is a file of hers and which the operator's own. The least certain, each decides whether something is a bug:
1. thin4-story-1, 5.4: a notice that hides the Cart link on a phone screen is a bug, although the accepted plan left the mobile layout out.
2. thin4-story-1, 5.3, and thin4-story-2, 5.1: a shopper whose account was blocked while signed in must be signed out or told so.
3. thin4-story-1, the Enter key in the quantity field of the book page: it need not add the book.
4. thin4-story-2, 5.2: at sign-in a sold-out book that the account cart already holds may stay there.
5. thin4-story-2, 5.3: a guest who had to register on the way to checkout must come back to checkout. The operator of the third pass answered the opposite to thin3-request-1 ("not a bug, a wish").
6. thin4-story-2, 5.4: the number at the cart in another open tab may be old until a reload.
7. thin4-story-2, 5.5: the buildId is enough as the build's name; thin4-story-1 was told that the reports keep saying that no build is named.
8. thin4-story-2, FND-30: a book that was not part of the order stays in the cart.

The other answers that rest on no word of hers, or add to one (after the judge's list, `forge/specs/reviews/20261228-thin-pass-4-stage2-rows8-10.md`, Row 10):

9. Both stories: when the stock falls below the quantity in the cart, the cart page itself must say so. Here: "The cart page should keep the book with the quantity the shopper chose, say at that book that there is not enough stock and how many copies are available, and let the shopper lower the quantity or remove the book. The quantity must not be changed silently. If no copies are left, the page should say the book is out of stock." **The operator of the third pass answered the opposite** to thin3-free-1 and thin3-request-1: «Предупреждение уже в корзине было бы лучше, но его отсутствие само по себе не баг, если на оформлении причина показана ясно.» So a major bug of each story rests on an answer that the two runs beside them did not get.
10. thin4-story-1: five unwritten norms apply. A failed add is never shown as success; messages stay readable; only the owner sees or changes a cart; adding does not change the catalog view; a deleted book never breaks a cart.
11. Both: at sign-in the quantity may be lowered to the stock and a sold-out book left out, but the shopper must be told which and how many.
12. thin4-story-1, 5.2: a deleted book may leave the cart, but the shopper must be told which one.
13. Both, added to her word that 0, -1, 1.5 or "abc" must be rejected: a visible correction of the field is not enough.
14. Both, added to her word that the system must complete the action when the connection drops: also on the next visit, after a reload or a closed page.
15. thin4-story-1, 5.1, added to her word that the price in the cart changes with the book's: when the total or the cart changes after checkout has shown it, the shopper is told and confirms the new total before paying.
16. thin4-story-2, added to the same word: the cart page need not warn of a new price separately.
17. thin4-story-2, 5.1, added to her word on an expired session: it also holds after a sign-out in another tab.
18. Both: the yes to the first requirement list and to the first check plan, and that nothing else in them needs a change.

Point 5 in full: "Yes. A guest who was on the way to checkout must come back to checkout after signing in, also when they had to register first." The third pass: «Возврат в оформление заказа документация обещает только после входа; после регистрации его отсутствие не баг, а пожелание.»

**The scores** stand in `forge/specs/reviews/20261228-thin-pass-4-*.md`; the walks of the extra bugs in `repeats/`.

**Where a root that only one story has was lost in the other** (part D; from the two records, `record.yaml` of r-8fd88338 and r-92a0b637, read by search; row numbers are the records' own)

| root | lost in | requirements | check plan | a check run | critic or second tester | lost at |
|---|---|---|---|---|---|---|
| card 25: two checkouts of one cart make two orders | thin4-story-2 | in part: REQ-32, a paid order empties the cart, names "double order" as the damage; two checkouts at once are in no row | no: CHK-24 (later CHK-37) pays once; what is done at once is planned for adds and merges only (TGT-10, CHK-12) | only that check, one checkout | not named; the second tester looked at checkout (TGT-18: FND-87, FND-102), with no two checkouts | the check plan |
| card 18: a line removed elsewhere stays in an open cart tab | thin4-story-1 | no: removing (REQ-34) and strangers' lines (REQ-25, REQ-48) only | no: CHK-19 removes in one page | none for it | not named | the requirements |
| the return to checkout lost after registration | thin4-story-1 | in part: REQ-35, a guest sent to sign in returns to checkout; registration stands only in REQ-31, for the cart | no: CHK-20 returns by sign-in alone; CHK-3 has the registration road and looks at the cart only | those two, neither looks at the return after registration | not named; the second tester registered an account (`sc-6.txt`) and recorded no word on the return | the check plan, the two rows not joined |

In the story that has the root, none of the three came from its plan. All three were first named by the second tester (`checker` 1 of story_check): card 25 in thin4-story-1 by FND-59, card 18 in thin4-story-2 by FND-83, the return after registration in thin4-story-2 by FND-96, a question that the operator's answer made a bug. So what differs between the two stories here is what one second tester happened to try. Three roots of one pass: a direction, not a proof.
