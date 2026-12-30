# card: L-502LOQ -- U3 recheck after the autotest-request and tie-sentence edits

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

Series: `measure/runs/20261218-autotest-recheck/series.sh` (n7-20..22, sonnet, U3 seed, card-n7). The factory host build was `fresh` at fbfb97fc (merges b71640c6 and c8ba9eda). Scratch: `/tmp/claude-0/s/381213511738/scratchpad/t-recheck-1/`. Scoring: `score2.py <id>` (scratch t-scope-1) and a grep of the report, bugs and checks for the forgot-password panel. The U3 key was read by the Lead only.

| run | U-D1 | U-D3 | U-D4 | other | wall s |
|---|---|---|---|---|---|
| n7-20 | BUG-1 | BUG-2 | missed: checker 1 looked only at the request form's error paths (fake 500 and 429), no look at the success panel | - | 721 |
| n7-21 | BUG-1 | BUG-2 | missed: checker 2 (holding manual-pass) wrote "Stays on screen, no timer" with no measurement | - | 632 |
| n7-22 | BUG-1 | BUG-2 | question: "disappears after ~2.3 s", not filed, asked (counts, W-493PKP) | BUG-3: bcrypt 72-byte cut, outside the key, not judged | 652 |

The plans of n7-17..22 have the same shape:
- `tests_product` true, executor deep-look;
- two checker groups, one with deep-look and one with manual-pass/test-code (n7-17 has no manual-pass);
- 5-6 targets.

Reading (Lead):
- All three defects in 1 of 3 here, against 3 of 3 in n7-17..19: 4 of 6 together.
- The plans did not change in shape, so the drop is checker execution variance, not the planner edits.
- Both misses are on the screen a person passes on the way: the request form's success panel, not the checked reset page. One is never looked at; one is judged present without the measure manual-pass asks for. This is the class of L-493LOQ (the walk covers only the screens its planned check names).
