# L-504LOQ: planner field person_sees tied to manual-pass (18.12.2026)

Factory at ba769c40 (merge of t-10453LOQ), host build `python -B forge/tools/factory_build.py host` -> built.

## Planner alone

Command: `python3 <scratchpad>/t-visual-1/run.py out.json` (wraps `measure/runs/20261217-plan-test-field/planonly.py` `one()`, adds `person_sees` from plan.json). Raw rows: `planonly.json` here.

| request | tests_product | person_sees | manual-pass exec | manual-pass in a group | T1 | plan cost USD |
|---|---|---|---|---|---|---|
| c3 (sign-in page ready?) x3 | true x3 | true x3 | yes x3 | yes x3 | pass first try x3 | 0.114, 0.129, 0.116 |
| c1 (old reset link) | true | true | yes | yes | pass | 0.130 |
| c5 (cart total) | true | true | yes | yes | pass | 0.116 |
| w7 (API 404 for a missing book) | true | false | no | no | pass | 0.118 |
| mix (test search + autotests) | true | true | yes | yes | pass | 0.133 |
| c2 (autotest request) | false | false | no | no | pass | 0.150 |
| bugtest1 (autotest for a bug) | false | false | no | no | pass | 0.135 |

All nine as the spec's section 3 and 8.2 expect; w7 (output only a program reads) answered false. Total about 1.14 USD.
