# The fourth pass: the story on the request's road (L-698CWD, W-888CWD, W-889CWD), 28.12.2026

Runbook: `measure/mybooks/seeded/runbook.md`, "The fourth pass". Runs, one at a time: thin4-story-1, thin4-story-2, thin4-request-1, on claude-sonnet-5-6.

**Package:** built from d90cc67d7 (`w/story-road`, pull request 344, 17 of 17 checks green), digest `6a6bc94945ebe5f60c397b8a153643a37e437c822f35f0f5662de9d6b1f9d5ce`.

**The free baseline:** the free agent's run is not made again (ruling 1 of the Architect): prompt, model, stand and harness version (2.1.357) are those of the third pass, so thin3-free-1 is the free arm. Its prepared cells against a preparation of today: see `checks.txt`.

**Who wrote the replies (D-169CWD):** the Lead ran the pass and worded no reply. He had read parts of two runs of the third pass (the plan and the checkers' words of thin3-request-1, two briefs of thin3-story-1b). Every reply that is judgment was written by a fresh worker with no history, who may not read the seeds, another run or the results of earlier passes; its file was sent unchanged. The factory's own questions with a fixed file were answered by the Lead with that file.

**The price stop** is 20 USD a story (W-889CWD); the bar of row 9 stays 9.8 USD, five times the free agent.

**Price and time** (`cost.txt`, `brief-cost.txt`; the free baseline thin3-free-1: 1.967 USD, 2851 s)

| run | price, USD | against 9.8 (row 9) | wall, s | times the free run: price, time |
|---|---|---|---|---|
| thin4-story-1 | 11.079 | over: the row fails | 4001.9 | 5.6, 1.4 |
| thin4-story-2 | 11.141 | over: the row fails | 4392.3 | 5.7, 1.5 |

The tester's four first parts (estimate of D-163CWD: 60 to 120 turns in all): thin4-story-1: 23, 6, 20 and 3 calls, 52 in all; largest context 140, 199, 281 and 297 thousand tokens; thin4-story-2: 17, 7, 17 and 6 calls, 47 in all; 133, 185, 242 and 262 thousand.

**Seen on the way** (facts, no score):
- thin4-story-1, question 2: the corrected list was ready 48 s after the reply to the first stop, and the leading agent closed that question itself with `go_on` six seconds later, on the person's words "go on" of the reply before; the person was told of it in one line and saw the changed list only with the next stop. (`stages.jsonl`, 01:44:29 to 01:44:35 UTC)
- thin4-story-1 was asked again after its last questions: the answers led to five more tests, and those to one more question of the report and the factory's second question on changed files. So the sentence on the standing word went out twice. Replies: 4.
- thin4-story-1, the reply writer's least certain answer: question 5.4 (notices over the Cart link on a phone screen), called a bug although the accepted plan leaves the mobile layout out.
- thin4-story-2, question 2: the leading agent did show the corrected list and waited for the person, where that of thin4-story-1 passed it himself. The same package, two behaviours.
- thin4-story-2 asked its tester's `npx playwright install chromium` of the project's own playwright, and that call removed Firefox and WebKit from the user's browser folder; the report says so. No newer playwright was run. (`checks.txt`)
- Both stories ended the same way: the last answers led to a further test step and a second question on changed files. Replies: 4 and 6.
