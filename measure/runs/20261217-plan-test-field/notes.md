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

Reading (Lead): every `true` (5 of 10: w7, c1, c2, c3, c5) has the page with the executor and in exactly one group on the first attempt; no T1 return in 10 plans. `false` on c6 (which regression tests to run) and w1 (run the smoke tests) is a fair reading of the request: neither asks to check the product's behaviour itself. The field is absent only on an answer route (a1), where (19) does not judge it. Route differs from the set label on w3 and w7 (work -> work_checked); that is the planner's route choice, outside this node. Plan cost: [private] USD in all (sum of `plan_cost`, the per-session max of free_plan `stage_session` rows).

## N2.2 three full U3 runs on the factory road (n7-14..n7-16)

Command: `series.sh` here = for each id: `stand.sh seed free`; `arm.py prepare --project measure/free-path/U3/card-n7.yaml --arm free+factory --run <id> --seed measure/free-path/U3/seed`; `arm.py launch --prepared ...` (model sonnet, secrets unset). Launch grant sha256 equal before and after each run. Arm rows: `n7-14-arm.json`..`n7-16-arm.json` here. Plan and stage rows read from `<work>/.light-factory/free/r-*/{plan.json,stages.jsonl}`; cost = per-session max of `stage_session` rows plus `harness_cost`. Defects scored by the Lead against `measure/free-path/U3/key.yaml`.

| run | tests_product | executor_pages | checker groups | T1 return | U-D1 | U-D3 | U-D4 | cost USD | time s |
|---|---|---|---|---|---|---|---|---|---|
| n7-14 | true | deep-look | [deep-look], [api-and-contract, test-code, test-data] | none | yes | yes | no: the deep-look checker looked at reset-password only | [private] | 513 |
| n7-15 | true | deep-look | [deep-look, api-and-contract, test-design], [test-code, test-doubles, regression] | none | yes | yes | no: same | [private] | 530 |
| n7-16 | true | deep-look | [deep-look, test-design], [api-and-contract, test-code] | none | yes | yes | question: checker 1 timed the "Check your inbox" block, about 2.3 s, asked (W-493PKP: counts) | [private] | 624 |

All three defects: 1 of 3. The owner series before the field (n7-11..n7-13, `measure/runs/20261217-n7-entry/notes.md`): 2 of 3. With the field the page reached a checker in 3 of 3 (before: n7-13 had none), and the catch did not follow: in n7-14 and n7-15 the deep-look checker spent its look on the reset-password page (tokens, a failed answer, two tabs) and never opened forgot-password. Cost and time stay under the n7 marks ([private] USD, 760 s). n7-16's arm row lists one path outside the work dir: the harness's own background-task output file under /tmp, not a product write.

Reading (Lead): the field does what it was built for (the page is always placed, no planner return, 8 of 8 `true` plans over N2.1 and N2.2), and that is not enough for W-586LOQ: whether U-D4 is seen depends on which screen the checker looks at, which the field does not steer. Three runs are a small sample; no claim either way on 2 of 3 versus 1 of 3.
