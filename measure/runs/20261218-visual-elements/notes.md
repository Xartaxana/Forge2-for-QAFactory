# L-504LOQ: planner field person_sees tied to manual-pass (18.12.2026)

Factory at ba769c40 (merge of t-10453LOQ), host build `python -B forge/tools/factory_build.py host` -> built.

## Planner alone

Command: `python3 <scratchpad>/t-visual-1/run.py out.json` (wraps `measure/runs/20261217-plan-test-field/planonly.py` `one()`, adds `person_sees` from plan.json). Raw rows: `planonly.json` here.

| request | tests_product | person_sees | manual-pass exec | manual-pass in a group | T1 | plan cost USD |
|---|---|---|---|---|---|---|
| c3 (sign-in page ready?) x3 | true x3 | true x3 | yes x3 | yes x3 | pass first try x3 | [private], [private], [private] |
| c1 (old reset link) | true | true | yes | yes | pass | [private] |
| c5 (cart total) | true | true | yes | yes | pass | [private] |
| w7 (API 404 for a missing book) | true | false | no | no | pass | [private] |
| mix (test search + autotests) | true | true | yes | yes | pass | [private] |
| c2 (autotest request) | false | false | no | no | pass | [private] |
| bugtest1 (autotest for a bug) | false | false | no | no | pass | [private] |

All nine as the spec's section 3 and 8.2 expect; w7 (output only a program reads) answered false. Total about [private] USD.

## U3 series n7-26..28 (free+factory, Sonnet arms)

Command: `bash <scratchpad>/t-visual-1/series.sh n7-26 n7-27 n7-28` (seed free, `arm.py prepare` with card-n7.yaml, `arm.py launch`); scored by the Lead with `<scratchpad>/t-scope-1/score2.py <id>` and the key `measure/free-path/U3/key.yaml`; U-D4 read in out/report.md, out/questions.md and checks/*.md.

| run | plan: manual-pass exec / in a group | U-D1 | U-D3 | U-D4 | cost USD | wall s |
|---|---|---|---|---|---|---|
| n7-26 | yes / yes | caught | caught | missed: checker walked /forgot-password key by key and read the box at once, no second look later | [private] | 624 |
| n7-27 | yes / yes | caught | caught | caught: "box vanishes after ~2.3 s", timed, screenshot, question 4 | [private] | 541 |
| n7-28 | yes / yes | caught | caught | caught: "disappears after ~2.4 s, toasts stay 4.3 s", two screenshots, Q-A | [private] | 766 |

All three in 2 of 3 (the W-586LOQ bar for one series). Before this card: 4 of 9 (n7-17..25). Every catch of U-D4 came from the checker group holding manual-pass, none from the executor, though the executor now held the page in all three. The miss in n7-26 is weak point (2) of the earlier series: the page asks for a second look after the time a person needs, and the checker did not take it. Three runs are a small sample; the bar is met here, not proven stable.
