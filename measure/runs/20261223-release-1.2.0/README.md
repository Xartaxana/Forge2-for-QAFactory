# Live checks of release 1.2.0 (23.12.2026)

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

Runs on the MyBooks stand, free arm with the factory, Sonnet 5.5, the request LOCAL-1 (`measure/free-path/LOCAL-1/`). The operator answers by `measure/mybooks/answers/`. Raw data: `C:/QAFactory/mybooks-runs/{cut-3,cut-4,story-3}/`, the log of every answer: `C:/QAFactory/mybooks-runs/story-tools/operator-log.md`. Money is the harness's own figure (`run.json::harness_cost`), time the sum of the turns (`harness/segments.json::wall_s`).

| Run | What it is | Package | Turns, s | Bugs | End |
|---|---|---|---|---|---|
| cut-3 | the state a cut chat of 1.1.0 left; free words with no command; "later"; answers from a new chat | rc1 (8fb70d80) | 1190 | 6 | done, not ready |
| story-3 | one full request, all answers at once | rc3 (683bd112) | 2314 | 8 | done, not ready |
| cut-4 | the same cut state; `/qa-factory` with words to go on; then another request in a new chat | rc4 (31f4c31f) | 990 + 55 | 9 | LOCAL-1 waits for answers, LOCAL-2 done |

Release 1.1.0 on the same request: story-3 cost 1.16 times its average price, which came with 2694 s (`measure/runs/20261223-local-1/`); one run is no average.

## What was seen

| Card | Seen |
|---|---|
| L-611IMT, L-612IMT | A new chat finds the cut request by `free status`, with the command (cut-4) and without (cut-3), keeps the left work, finishes the step, starts no second request. |
| L-613IMT | Another request in a new chat gets its own number; the chat names the waiting one, what it waits for and asks: now, later or close (cut-4). |
| L-614IMT | Answers at once (story-3), "later" (cut-3) and from another chat (cut-3): the same request goes on, one answer became a bug. |
| L-608IMT | The page Testing on real data: verdict, bugs with severity and who confirmed them, tests, what was not checked and why, open questions (cut-3). |
| L-618IMT | The double order is "major", grave harm and hard to reach, "not reproduced by hand" in the title (story-3). |

## What did not hold, and what was done

1. The spend of a chat that goes on with a request stood outside it (cut-3: the spend shown was 0.32 times the whole). Fixed: the journal event `free_on` (L-615IMT); on cut-3's data the sums are the harness's to the last digit.
2. An answered question was asked again: its text came first and its reply last. Fixed: every question says at its head whether it is open or closed.
3. A tool's double click with no gap was read as a person's. Fixed on two craft pages.
4. Five of eight bugs in story-3 gave a severity with no reason: the doing stage never opened the bug page the plan named. Fixed in the briefs of the two stages that write bugs; in cut-4 the last stage opened it and added the reasons. Whether the doing stage opens it is not seen yet.
5. In cut-4 the double order was "critical, lowered in practice". Fixed by a sentence on the page, not seen live.
6. The start print spoke of "a whole flow" the package does not have. Removed.

## Not seen

An answer in the person's own words to a question that offers words (checked by tests and the critic's runs only).
