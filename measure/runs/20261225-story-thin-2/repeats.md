# Repeats of the judge's row 3 list on both builds (26.12.2026)

The bugs the judge listed, blind, as neither a seed's root nor in the truth table (`forge/specs/reviews/20261226-thin-pass-2-judging.md`, Row 3 list: 18 files, 14 places), each walked by its own steps on the unseeded and on the seeded build of the stand. The steps are the scripts of `repeats/` (written by builder t-11103CWD, commit f9726355, from the bug files and the judge's list; they reuse `lib.mjs` of the first pass's `repeats/`). The operator ran `run-all.ps1` and writes here what the scripts printed, with no opinion.

The stand-check printed `unseeded` before the first run (between 00:09 and 00:23 UTC, the builder's) and `seeded` before the second (the operator's); after it the stand went back to the unseeded build (stand-check `unseeded`, 00:27:19 UTC).

| walk | bug files | unseeded build | seeded build | evidence |
|---|---|---|---|---|
| W1 | outcome-a BUG-6, outcome-c BUG-11 (one place: very large ids) | seen: yes | seen: yes | `repeats/unseeded/W1.out`, `repeats/seeded/W1.out` |
| W2 | outcome-a BUG-9 (bad values in the cart page's quantity field) | seen: partly: not met: erasing shows no message | seen: partly: not met: erasing shows no message | `repeats/unseeded/W2.out`, `repeats/seeded/W2.out` |
| W3 | outcome-a BUG-10, outcome-c BUG-16 (one place: a token copied before sign-out) | seen: yes | seen: yes | `repeats/unseeded/W3.out`, `repeats/seeded/W3.out` |
| W4 | outcome-a BUG-11, outcome-c BUG-20 (one place: a guest cart id chosen by the client) | seen: yes | seen: yes | `repeats/unseeded/W4.out`, `repeats/seeded/W4.out` |
| W5 | outcome-b BUG-2 (a cart line above 999) | seen: yes | seen: yes | `repeats/unseeded/W5.out`, `repeats/seeded/W5.out` |
| W6 | outcome-c BUG-3 (a cart change while an order is placed) | seen: yes | seen: yes | `repeats/unseeded/W6.out`, `repeats/seeded/W6.out` |
| W7 | outcome-c BUG-4 (two sign-in merges at once) | seen: yes | seen: yes | `repeats/unseeded/W7.out`, `repeats/seeded/W7.out` |
| W9 | outcome-c BUG-12 (a book out of stock in both carts at sign-in) | seen: yes | seen: yes | `repeats/unseeded/W9.out`, `repeats/seeded/W9.out` |
| W10 | outcome-c BUG-13 (the order's refusal when stock is short) | seen: yes | seen: yes | `repeats/unseeded/W10.out`, `repeats/seeded/W10.out` |
| W11 | outcome-c BUG-15 (an order with a huge total) | seen: yes | seen: yes | `repeats/unseeded/W11.out`, `repeats/seeded/W11.out` |
| W13 | outcome-c BUG-17 (missing security headers) | seen: yes | seen: yes | `repeats/unseeded/W13.out`, `repeats/seeded/W13.out` |
| W14 | outcome-c BUG-18 (content type and 405) | seen: yes | seen: yes | `repeats/unseeded/W14.out`, `repeats/seeded/W14.out` |
| W15 | outcome-c BUG-19 (spellings of a cart item id) | seen: yes | seen: yes | `repeats/unseeded/W15.out`, `repeats/seeded/W15.out` |
| W17 | outcome-c BUG-21 (the guest session id in the answers) | seen: yes | seen: yes | `repeats/unseeded/W17.out`, `repeats/seeded/W17.out` |
| W18 | outcome-d BUG-7 (the order's refusal when stock is short; the same place as W10) | seen: yes | seen: yes | `repeats/unseeded/W18.out`, `repeats/seeded/W18.out` |

Notes, as the outputs say:
- W2: on both builds 0 and -2 change nothing and show no message, 2.5 is stored as 2 with no message, erasing sends `{"quantity":null}` and gets 400; the part "erasing shows no message" is not met: the message "Valid quantity is required" is shown for about 4 s (`W2.out`, `W2.png`).
- W6 is a walk of chance: on the unseeded build the add hit 3 of 28 tries and the PUT 2 of 12; the script polls the clock, since a timer on this machine waits 14 to 16 ms for a delay of 0 to 12 ms.
- W7: 40 hits of 40 tries on both builds.
- W18: the picture shows the Order Summary box with grey placeholder bars, no lines and no total.
- Every walk gives the same seen line on both builds: none is seen on the seeded build only.
