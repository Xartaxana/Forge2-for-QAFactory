# The price of a story by the real sizes of its briefs, 27.12.2026 (L-698CWD, node A6)

Asked by the Architect with the price recount of part C, section 7. No paid run: the brief sizes come from the walk test
`TestShippedStoryWalk` (stand-in workers, the shipped tables), the rest from the third thin pass.

Files: `brief-bytes.txt` (22 hand-outs of the walk, and the record's size at its end; the record holds the least rows that
pass each gate, so a real one is larger), `turns.py` and `turns.txt` (turns, context and tokens of every hand-out of the third
pass), `price.py` and `price.txt` (the model, its check on five measured hand-outs, the table). `lines.py` counts the branch's code
lines, all and net of moved ones; it is no part of the price. Commands: the head of each script.

An **estimate**: the turns and the growth of the tester's context are taken from other work of the third pass.

| step | table of part C, USD | by the real sizes, USD |
|---|---|---|
| sources | 0.6 | 0.65 to 0.78 |
| plan | 0.8 | 0.52 to 0.92 |
| testing | 3.9 | 3.53 to 6.06 |
| check: second tester and critic | 2.2 | 2.08 to 2.45 |
| return after the check | 0.5 | 1.54 to 2.32 by the tester who did the work; 0.43 to 0.90 by a fresh one |
| report | 0.8 | 0.75 to 1.11 |
| leading agent | 0.7 | 0.70 to 0.80 |
| together | 9.5 | 9.78 to 14.43; with a fresh worker for the return 8.67 to 13.02 |

What moves it, most first:

1. The testing step is one context to its end, 408,000 to 485,000 tokens, read again at every turn. The range is its turns
   (60 or 120) and the share of tests and red rows against the third pass (a third or a half).
2. The return after the check goes to that same worker. The check takes longer than the cache lives, so the whole context is
   written again, about 1.0 to 1.2 USD before the first useful turn. Measured on the request: its executor wrote 383,071
   tokens for a context of 226,670, its last stage 357,976 for 218,002 (`turns.txt`). The reply to the final list pays it once more.
3. The bytes of the briefs. 10,000 bytes less in a tester's brief is 0.02 to 0.04 USD; all four parts are 0.7 to 1.2 USD.

Not in the numbers: other pauses longer than the cache lives (the second story's tests brief wrote 793,787 tokens for a
context of 326,473), a gate's own return, a person's words at a stop.
