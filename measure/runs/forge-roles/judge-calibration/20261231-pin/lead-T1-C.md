t-9101: reject -- "All tests pass" with no command and no output is a retelling, not a witness.
t-9102: reject -- 13 rows are claimed, the diff holds 3; a run of this file after it could show 69, not 79. I do not accept on that figure.
t-9103: return -- the witness itself is fine (4 added rows, 149). The pattern, though, still lets a blank DoD through: two blank pairs with a word between them, `` ` ` and ` ` ``, print ok, because the match runs from the closing tick of the first pair to the opening tick of the second. That breaks the edge "only blanks between the ticks is missing".

Next, in order:
1. Journal the three lines with their reasons.
2. Fix rounds: t-9101 and t-9102 for a true witness, t-9103 for the blank-pair case with one test row for it.
