# Build report t-10180PKP (free-path blocks: N1, N2, N2b)

dispatch check: clean (OLDs each hit once before at 4565239a; pairs, E keys and owns fit; pointer NEW text not needed as OLD).
mechanism: not printed; mechanism path touched: forge/mechanisms.json (commit a80ea6e2), axes: not a mechanism (cost text of existing rows), tier: builder.

Commits: a80ea6e2 N1 data; 787e949f N2 (c1, part2b); 711c6d48 N2b (p, k, x, b, a, e, g pairs, part3, part3b, part4-2).

Items: N1 DONE (craft-pages.yaml, assignments.yaml, mechanisms.json); N2 DONE (part2b); N2b DONE (39 pair edits, g1 two places).
Bytes: craft-pages.yaml 25087 -> 26390 (579 -> 581 nonblank); assignments.yaml 8331 -> 9132 (15 -> 16 rows, 80 -> 85 nonblank). Both json.load, ASCII, no CR. mechanisms.json costs updated to these (d3).
Own fix: my pairs script dropped one backtick in g6 (part3b line 146); the witness caught it, fixed before hand-back (amended commit 711c6d48).

Verification (final tree): witness over the blocks spec PASS; over the card-edits spec PASS. Negative control on 4565239a (git archive): both specs fail (missing/still there keys). ci.py --only refs, size, carry, words: each green. git diff --stat 4565239a...HEAD: the 7 owned files plus this report.
Unproven: RULES lines walk (RULES Changing the factory) not done in prose; estimate, not verified: the 0.8 KB / 0.5 KB sizes.
similar: grep -rn 'count(old)==1' /tmp/.../scratchpad/*.py -> many one-off apply scripts; each: differs (throwaway, in scratchpad, not committed); control: this script's own hit.
friction: Bash/Edit: 12 calls, 0 refusals (pair parsing by script, 1 re-run for g6).
carry: skipped -- spec-edit and data nodes, no card carry rows.
Left: no loops or processes running. Scratch in scratchpad: t-10180-*.
