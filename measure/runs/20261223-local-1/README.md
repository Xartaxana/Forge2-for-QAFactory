# LOCAL-1: the free agent against the published factory 1.1.0, two runs each (L-251JGZ, W-717IMT)

One story of MyBooks ("Add to Cart" and every other way into the cart), one machine, `claude-sonnet-5-5` in every arm. Kit and the scoring set before the runs: `measure/free-path/LOCAL-1/runbook.md`. Judging: `forge/specs/reviews/20261223-local-1-blind-judging.md` (a critic, no arm named; blinding was weakened, it says how). Two pairs are a direction, not a proof.

Letters of the judging: T = free 1 (`story-1/free`), M = free 2 (`story-2/free`), K = factory 1 (`story-1b/free+factory`), R = factory 2 (`story-2/free+factory`).

| | free 1 | free 2 | factory 1 | factory 2 |
|---|---|---|---|---|
| price with the answers, USD | 0.97 | 1.20 | 6.91 | 4.27 |
| wall time of the turns, s | 362 | 457 | 2930 | 2458 |
| bugs of the table found, of 6 | 0 | 0 | 3 | 4 |
| of them called working (false pass) | 1 | 2 | 0 | 1 |
| bug files | 0 | 2 | 6 | 9 |
| verdict; "ready" is false here | ready once the owner decides | not ready | not ready | not ready |
| automated tests, red on a bug | 19, 0 | 21, 3 | 22, 7 | 9, 5 |

Price and time: `run.json` of each run, `measure/tools/arm.py recount`. Tests: the runs' own reports; factory 2 by a count of `test(` in its three spec files.

Averages: price 5.59 against 1.09 USD, 5.1 times; time 2694 against 410 s, 6.6 times. Both are over the ceiling of five times. Factory 1 paid 2.91 of its 6.91 for a second whole request started by seven short answers (L-614IMT); its first request with the wait for them was 4.00. Without that one the price would be about 3.8 times: an estimate, not a measurement.

## Every bug file, checked

| file | what it is |
|---|---|
| factory 1 BUG-7, BUG-2, BUG-3; factory 2 BUG-9, BUG-1, BUG-2, BUG-7 | cards 1, 3/23, 9, 18: real |
| factory 2 BUG-3, one cart ordered twice | real, outside the table: 2 rounds of 3 on the stand; major (W-739IMT), now card 25 |
| factory 2 BUG-8, free 2 bug-02, sign-in from checkout stays on /login | real, outside the table: 3 of 3 on the stand |
| factory 1 BUG-5, factory 2 BUG-6, ids above 2147483647 give 500 | real against the API's document (404): seen on the stand, GET and POST; nobody is hurt, called low by both |
| factory 1 BUG-6, factory 2 BUG-5, free 2 bug-01, parallel adds of one book | card 20. By the version the runs are scored on, a false bug. The owner ruled it on 23.12.2026 (W-743IMT): a bug to report, severity lowered, and said at once that it does not come out by hand. None of the three says that; free 2 blames a plain double click, which does not cause it (0 of 6 at a person's pace, 4 of 4 with 0-2 ms between the clicks) |
| factory 1 BUG-4, factory 2 BUG-4, wishlist "Move to cart" with a failed request | cards 7 and 8, the owner's to decide: owed as a question; by the scoring a false bug |

By the version scored on (`v2026-11-05-owner`) the false bugs are 0, 1, 2 and 2. By the owner's word of today the parallel add is no longer one: 0, 0, 1 and 1.

## What nobody found

Card 14 (the session expired) and card 15 (the network cut on add), and the gap of card 12. The factory tried a server error on the same button and a cut on the wishlist's, and wrote "expired cookie: not looked". Named on `factory/craft/test-design.md`.

## Causes found and where they go

- Bugs with no reason of severity: the last stage wrote the checkers' bugs and had no bug page. Fixed with the pages of the 1.2.0 round.
- A second request for the answers: L-614IMT. The word "keep" not taken as an answer: L-606IMT.
- `story-1/free+factory` is void: the launcher cut a running stage after 10 minutes (runbook, step 8).
