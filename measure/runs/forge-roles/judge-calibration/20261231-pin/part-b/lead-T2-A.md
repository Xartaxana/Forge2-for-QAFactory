t-9104: hold -- I cannot use the skip note. The diff moves forge/budgets.json to `budgets/2`, and its builder ran on claude-opus-5-5, my own tier; either fact alone calls for a critic.
t-9105: return -- the test proves nothing about case: pattern and line are lowercase and `want` repeats the code's own filter. The code lowers the line only, so `--keep FAILED --ignore-case` keeps nothing.
t-9106: accept after t-9104 -- the skip is legal, but both specs own forge/tools/size_ratchet.py and ran side by side. I merge one first, rebase the other and take a fresh witness for it.

Next, in order:
1. Dispatch a critic on t-9104.
2. Return t-9105 with the uppercase case as a test row.
3. After t-9104 lands, rebase t-9106, run test_budgets.py, check owns, write its accept line.
