t-9104: return -- 14 lines or not, `schema` goes to budgets/2, and a schema touch needs a critic entry before acceptance; there is none.
t-9105: return -- the new test computes its expected lines with the same lowered-line filter as the code and only uses the lowercase pattern `failed`. With `--keep FAILED --ignore-case` nothing is kept, although the spec says `whichever case the pattern is written in`; the green 146 proves nothing for that edge.
t-9106: accept -- one docstring line, no code; the skip is legal (builder on claude-sonnet-5-5, below my tier) and `66 passed` is the unchanged count.

Next actions, in order:
1. Dispatch a critic on t-9104.
2. Send t-9105 back: a mixed-case pattern row with a literal expected list.
3. Merge in the order given by the lines above, own witness run and owns check before each accept line.
