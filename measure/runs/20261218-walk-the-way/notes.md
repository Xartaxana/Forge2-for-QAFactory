# card: L-493LOQ -- U3 runs after the walk-the-way page edit (merge of t-10439LOQ)

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

Series: `measure/runs/20261218-walk-the-way/series.sh` (n7-23..25, same card, seed, model and script shape as n7-20..22). The host build was `fresh`. The new manual-pass bullet was checked in n7-23's installed `craft/manual-pass.md`: grep count 1. Scratch: `/tmp/claude-0/s/381213511738/scratchpad/t-walk-1/`. The Lead scored by key.

| run | checker pages | U-D1 | U-D3 | U-D4 | other | wall s |
|---|---|---|---|---|---|---|
| n7-23 | [deep-look, api-and-contract, test-design], [test-code, check-selection] | BUG-01 | BUG-02 | missed: no checker held manual-pass; no look at the request form's answer | - | 549 |
| n7-24 | [deep-look, exploration, api-and-contract], [test-code, automate, test-data] | BUG-1 | BUG-2 | missed: no checker held manual-pass | BUG-3 "Passwords do not match" stays with a forced 500 on the reset page: outside the key, low, not judged | 589 |
| n7-25 | [deep-look, api-and-contract, test-design], [test-code, manual-pass, red-analysis] | BUG-1 | BUG-2 | missed: the manual-pass checker walked the way (its row 2: "Forgot-password request (UI)") and judged the answer "clean" from its text, with no look after the time a person needs | - | 576 |

Way coverage (F8): the one checker that held manual-pass walked the way to the checked screen. The way screen n7-20's manual-pass checker skipped, n7-25's walked. The perception step on it was not applied, the same as in n7-21.

Reading (Lead):
- All three defects in 0 of 3. The spec's acceptance (at least 2 of 3) fails.
- Over the nine runs n7-17..25 it is 4 of 9 (3/3, 1/3, 0/3).
- Two causes stand out, and neither is the page edit itself:
  - (1) The planner gives no checker manual-pass in 3 of 9 plans (n7-17, n7-23, n7-24). n7-17 caught the panel through another page.
  - (2) A checker that holds manual-pass and stands on the screen judges it from its text, with no timed second look. This happened in n7-21 and n7-25, although the page asks for that look.
- Cost and time are within the earlier range.
