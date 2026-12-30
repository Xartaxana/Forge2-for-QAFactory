# The price of a story by the real sizes of its briefs, 27.12.2026 (L-698CWD, node A6)

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

Asked by the Architect with the price recount of part C, section 7. No paid run: the brief sizes come from the walk test
`TestShippedStoryWalk` (stand-in workers, the shipped tables), the rest from the third thin pass.

Files: `brief-bytes.txt` (22 hand-outs of the walk, and the record's size at its end; the record holds the least rows that
pass each gate, so a real one is larger), `turns.py` and `turns.txt` (turns, context and tokens of every hand-out of the third
pass), `price.py` and `price.txt` (the model, its check on five measured hand-outs, the table). `lines.py` counts the branch's code
lines, all and net of moved ones; it is no part of the price. Commands: the head of each script.

An **estimate**: the turns and the growth of the tester's context are taken from other work of the third pass.

| step | by the real sizes, against the table of part C |
|---|---|
| sources | above it |
| plan | from below it to above it |
| testing | from below it to far above it |
| check: second tester and critic | about the same |
| return after the check | several times above it by the tester who did the work; from below it to above it by a fresh one |
| report | from below it to above it |
| leading agent | about the same or a little above it |
| together | above it from end to end; with a fresh worker for the return from below it to above it |

What moves it, most first:

1. The testing step is one context to its end, read again at every turn. The range is its turns
   (60 or 120) and the share of tests and red rows against the third pass (a third or a half).
2. The return after the check goes to that same worker. The check takes longer than the cache lives, so the whole context is
   written again before the first useful turn. Measured on the request: its executor and its last stage each wrote
   about 1.6 to 1.7 times its context (`turns.txt`). The reply to the final list pays it once more.
3. The bytes of the briefs. 10,000 bytes less in a tester's brief saves under 0.5 percent of a story; all four parts are 5 to 12 percent.

Not in the numbers: other pauses longer than the cache lives (the second story's tests brief wrote 2.4 times its
context), a gate's own return, a person's words at a stop.
