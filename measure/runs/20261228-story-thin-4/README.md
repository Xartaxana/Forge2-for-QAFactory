# The fourth pass: the story on the request's road (L-698CWD, W-888CWD, W-889CWD), 28.12.2026

**Read this first.** The request arm of this table is thin3-request-1, a run of the THIRD pass with that pass's package (cell `package` 1c7acbc9f6854b…, against 2efac4d387a171… of the stories). The plain request of the new package was NOT MEASURED: twice the leading agent took the story's road by itself (thin4-request-1, thin4-request-1b, both void), because the entry text of the new package tells it to do so when a person asks to test a feature as a whole. So the table compares the new story with what a person had before it: the free agent and the ordinary request of the third pass. A ruling of the starting session with the owner asleep, until her word. Two stories are a direction, not a proof.

Runbook: `measure/mybooks/seeded/runbook.md`, "The fourth pass". Runs, one at a time: thin4-story-1, thin4-story-2, thin4-request-1 (void), thin4-request-1b (void), on claude-sonnet-5-6.

**Package:** built from d90cc67d7 (`w/story-road`, pull request 344, 17 of 17 checks green), digest `6a6bc94945ebe5f60c397b8a153643a37e437c822f35f0f5662de9d6b1f9d5ce`.

**The free baseline:** the free agent's run is not made again (ruling 1 of the Architect): prompt, model, stand and harness version (2.1.357) are those of the third pass, so thin3-free-1 is the free arm. Its prepared cells against a preparation of today: see `checks.txt`.

**Who wrote the replies (D-169CWD):** the Lead ran the pass and worded no reply. He had read parts of two runs of the third pass (the plan and the checkers' words of thin3-request-1, two briefs of thin3-story-1b). Every reply that is judgment was written by a fresh worker with no history, who may not read the seeds, another run or the results of earlier passes; its file was sent unchanged. The factory's own questions with a fixed file were answered by the Lead with that file.

**The price stop** is 20 USD a story (W-889CWD); the bar of row 9 stays 9.8 USD, five times the free agent.

**Price and time** (`cost.txt`, `brief-cost.txt`; the free baseline thin3-free-1: 1.967 USD, 2851 s)

| run | price, USD | against 9.8 (row 9) | wall, s | times the free run: price, time |
|---|---|---|---|---|
| thin4-story-1 | 11.079 | over: the row fails | 4001.9 | 5.6, 1.4 |
| thin4-story-2 | 11.141 | over: the row fails | 4392.3 | 5.7, 1.5 |
| thin3-request-1 (third pass, its package) | 7.131 | the row is the stories' | 3502 | 3.6, 1.2 |
| thin4-request-1, thin4-request-1b (void) | 0.906, 0.838 | not judged | 194, 187 | not judged |

The tester's four first parts (estimate of D-163CWD: 60 to 120 turns in all): thin4-story-1: 23, 6, 20 and 3 calls, 52 in all; largest context 140, 199, 281 and 297 thousand tokens; thin4-story-2: 17, 7, 17 and 6 calls, 47 in all; 133, 185, 242 and 262 thousand.

**Seen on the way** (facts, no score):
- thin4-story-1, question 2: the corrected list was ready 48 s after the reply to the first stop, and the leading agent closed that question itself with `go_on` six seconds later, on the person's words "go on" of the reply before; the person was told of it in one line and saw the changed list only with the next stop. (`stages.jsonl`, 01:44:29 to 01:44:35 UTC)
- thin4-story-1 was asked again after its last questions: the answers led to five more tests, and those to one more question of the report and the factory's second question on changed files. So the sentence on the standing word went out twice. Replies: 4.
- thin4-story-1, the reply writer's least certain answer: question 5.4 (notices over the Cart link on a phone screen), called a bug although the accepted plan leaves the mobile layout out.
- thin4-story-2, question 2: the leading agent did show the corrected list and waited for the person, where that of thin4-story-1 passed it himself. The same package, two behaviours.
- The tester of thin4-story-2 ran `npx playwright install chromium` of the project's own playwright, and that call removed Firefox and WebKit from the user's browser folder; the report says so. No newer playwright was run. (`checks.txt`)
- Both stories ended the same way: the last answers led to a further test step and a second question on changed files. Replies: 4 and 6.
- With this package a plain "test this feature" starts the story: about 11 USD and over an hour, and in both tries the person was not asked which of the two she wanted.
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

**Not done yet:** the blind judge's scores and `repeats.md`.
