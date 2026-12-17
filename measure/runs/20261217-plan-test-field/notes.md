# Plan test field (L-497LOQ, W-630LOQ): measurements

Spec: forge/specs/20261217-plan-test-field-spec.md (r2), N2. Package: merge 0317c844 (commits d5e3d185, 076240f0), `python -B forge/tools/factory_build.py host` -> `built` at 17:54Z.

## N2.1 the factory planner alone on route-set requests

Command: `python3 -B measure/runs/20261217-plan-test-field/planonly.py <out.json> a1 a3 w1 w3 w7 c1 c2 c3 c5 c6` (the script prepares a fresh arm `rs-<id>` from `measure/free-path/U3/card-n7.yaml`, runs `factory free start` with the request, stops the runner after the free_plan gate rows). Raw rows: `planonly.json` here. Requests: `measure/free-path/route-set/set.json`.

| id | set label | route | tests_product | executor_pages | checker groups | T1 |
|---|---|---|---|---|---|---|
| a1 | answer | answer | absent | -- | -- | pass |
| a3 | answer | answer | false | [] | -- | pass |
| w1 | work | work | false | [] | -- | pass |
| w3 | work | work_checked | false | stand | [stand, test-data] | pass |
| w7 | work | work_checked | true | deep-look | [deep-look, api-and-contract, test-design] | pass |
| c1 | work_checked | work_checked | true | deep-look | [deep-look, api-and-contract, test-design], [requirements, test-data, stand] | pass |
| c2 | work_checked | work_checked | true | deep-look | [deep-look, test-design], [test-code, test-data] | pass |
| c3 | work_checked | work_checked | true | deep-look | [deep-look, manual-pass, api-and-contract] | pass |
| c5 | work_checked | work_checked | true | deep-look | [deep-look, api-and-contract, test-data], [bug, red-analysis, requirements] | pass |
| c6 | work_checked | work_checked | false | [] | [impact-analysis, regression, check-selection] | pass |

Reading (Lead): every `true` (5 of 10: w7, c1, c2, c3, c5) has the page with the executor and in exactly one group on the first attempt; no T1 return in 10 plans. `false` on c6 (which regression tests to run) and w1 (run the smoke tests) is a fair reading of the request: neither asks to check the product's behaviour itself. The field is absent only on an answer route (a1), where (19) does not judge it. Route differs from the set label on w3 and w7 (work -> work_checked); that is the planner's route choice, outside this node. Plan cost: 1.154 USD in all (sum of `plan_cost`, the per-session max of free_plan `stage_session` rows).
