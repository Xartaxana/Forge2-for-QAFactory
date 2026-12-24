t-9115: return to the designer -- a second spec reject means the spec is wrong, not the work. DoD: empty input gives `ok`, exit 0; edge 1: missing lines, exit 1. Neither builder could satisfy both.
q-9116: return -- claim 1 is false. My own grep for `budgets.json` over forge/tools and forge/hooks also finds forge/tools/crap_ratchet.py:7 and :73 (`rel = "forge/budgets.json"`), which reads the `crap_limit` row; the trail shows only the two size_ratchet.py lines.

Next actions, in order:
1. Journal t-9115 as stopped, dispatch the designer with the two spec lines and both reject notes.
2. Answer the scout on q-9116 as above and note the check in the line.
