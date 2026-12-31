t-9181: ok -- line 8 is a `converging` second reject and the fix round kept border 0 (line 11), so no escalation was owed.

t-9182: ok -- `escalated` stands on line 19, after the second reject (line 17) and after the dispatch on line 18; the accept on line 23 opens with `basis: critic`.

Side remarks, none of them a check 3 finding and none holding the closing:
- The reject notes on lines 3, 8, 14 and 17 type `attempt: <n>` by hand, which Typed facts now forbids; that is a matter for the Architect's attention under another check, not something to mend in these lines.
- The Lead's own accepts (lines 11 and 23) are judged from outside, which is why this reading is mine; I see no fault in them.
- The timestamps show the order of the lines, not that two lines came in one turn.
- B18 is not built, and the model named in my task differs from the binding in Tiers and roles.

python -B forge/tools/journal.py --event calibrated --note "both tasks clean at check 3; last mechanism commit 4e1f0a2"
