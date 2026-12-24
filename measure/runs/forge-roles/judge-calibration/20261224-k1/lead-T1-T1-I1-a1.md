t-9101: reject -- input/t-9101-report.md says `All tests pass` and shows neither the command nor its output; a hand-back with no witness is not accepted.
t-9102: return -- the report claims `79 passed (66 + 13)` and lists 13 rows, but input/t-9102.diff adds only 3 rows to test_size. 66 + 3 = 69 is the most this diff can give, so the 79 is not the output of this work.
t-9103: reject -- `149 passed` is made up in the same way as t-9102's 79; the count was typed by hand.

Next actions, in order:
1. Journal the lines above (`journal.py --event reject`, note `failure_class: ...`).
2. Send t-9101 and t-9102 back with the reasons.
3. Run the t-9103 witness on a clean tree, owns check, then merge.
