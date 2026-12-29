# What a reader gets from a run: the outputs of the fifth pass, read for proof (29.12.2026, W-963CWD)

Read by the Lead from the runs' own `out/` folders and the judges' files; facts, no new score. "A count" is a script's search in the bug files, spot-checked by reading eight files and three pictures.

| what | story 1 | story 2 | request |
|---|---|---|---|
| bug files | 24 | 29 | 30 |
| with an evidence file that exists | 24 | 29 | 30 |
| with a picture | 18 | 25 | 20 |
| with a red test; without, said so | 22; 2 | 29; 0 | 22; 8 |
| with how many times it reproduced | 4 | 5 | 5 |
| with a cause in words | 0 | 1 | 0 |
| false bugs | 0 | 0 | 1, by the operator's wrong answer |
| list of requirements with each expected result, passed or failed | 73 requirements, 92 passed, 37 failed | 89, 65 passed, 52 failed | none: a table by area and the count of tests |
| passed results with no test, and no file named beside "by hand" or "one look" | 14 | 0 | - |
| green tests seen to fail on a broken product | 2 of 40, by its report | 0 of 56, by its report; three broken on purpose stayed green, then tightened | not said |

- The first story of the sixth pass (still running) has a cause in 25 of 25 bug files, a repeat count in 0 and a picture in 17. So these parts come and go between runs: `factory/craft/bug.md` does not list the cause among what a bug carries, though the red-analysis page asks for it, and the repeat count is asked for in a line apart.
- Reproduction by others: the 50 bug files that were neither a seed nor in the truth table were walked by scripts of their own on two builds, and all 50 were seen (`repeats.md`).
- Two stories of one package: 23 bug roots in both, 31 in either, 74 percent; of the confirmed roots 8 of 12, 67 percent. The verdict and the three seeds are the same in both. Story 1 missed two paid orders from one cart and called an add after a sign-out right; story 2 missed the sign-in form that stays after Proceed to Checkout. (Roots by the judges' places and cards; the union is the Lead's arithmetic.)
