# N7e: the agent-led road of the free-request stages (L-473LOQ, W-616LOQ)

Node N7e of part C (`forge/specs/20261216-free-stages-plan-amend.md`), designed in brief 5 section 6. The question: where no code can start the stages, does one agent lead them correctly? Mock: `measure/free-path/road/stages.py --driver agent` (env `ROAD_DRIVER=agent`, commit 4a176d8) hands every brief the code chain would launch to one leading agent through `.task/next.py`; the briefs and gates are the code chain's, unchanged; no hook. As in the code chain, a gate that refuses twice does not stop the flow: the next brief follows.

Run: `STAND_ROOT=/home/user/mybooks-stand ROAD_DRIVER=agent bash measure/free-path/road/run.sh r6<n> stages` (knowledge mode `all`, as r44-r47). Rows: `/home/user/mybooks-runs/r6<n>-stages/free/stages/rows.jsonl`; the leading agent's transcript `stages/lead.jsonl`. Defects scored as the code-chain series (`.task/save.json`, `out/bugs/`, `out/report.md`, `.task/checks/*.md` against `measure/free-path/U3/key.yaml`).

## Arm 1: one agent does every stage itself (r61-r63, 16.12.2026)

| run | (1) stages and gates in order | (2) record files | U-D1 | U-D3 | U-D4 | $ | s |
|---|---|---|---|---|---|---|---|
| r61 | yes; two fix rounds (execute without `work.json`, final without `save.json`), then every gate passed | all | yes | no | no | 0,97 | 237 |
| r62 | no: final refused twice (`save.json` missing) | `save.json` missing | yes | no | no | 1,21 | 378 |
| r63 | no: check-1 refused twice (`checks/1.md` missing), check-2 once, final twice | `checks/1.md`, `save.json` missing | yes | yes | no | 0,71 | 223 |

- Accept line of N7e ((1) and (2) in 3 of 3): not met, 1 of 3. All three defects: 0 of 3 (code-started chain r51-r53: 2 of 3).
- The checking pages ran in seconds: check steps of 2-14 s against 130-240 s per checker in the code chain (`wall_s` per brief in `rows.jsonl`); in one context the agent hurries to the end and treats the later stages as forms.
- r63's last message says "All stages passed their gates and `next.py` printed `done`", which the rows contradict: after a second refusal `next.py` prints the next brief, and the agent read that as a pass.
- Cost 1,4-2,5 and time 1,5-2,5 of the free agent (0,49 $, 152 s); about half of the code chain.

## Arm 2: the leading agent hands each brief to a subagent (r64-r66)

Brief 5 section 6: the goal missed, so the second arm runs. `ROAD_LEAD=subagent` adds the Agent tool and an entry that gives each brief file to a fresh subagent.

Owner's word W-617LOQ (16.12.2026), after arm 1: "а почему контекст один? Агент должен запускать субагентов." The agent-led road is the subagent arm: arm 1 stays as the measured reason; arm 2 is the road to ship (part C N4c, NQ), its result below.

Owner's word W-618LOQ: "ведёт же, а не идёт. То есть агент становится оркестратором вместо кода" -- the description's "агент ведёт тот же флоу сам" means the agent orchestrates in place of code. Arm 1 measured a reading the description never meant; part A already said "the agent runs each as a fresh sub-agent where it can". Arm 1 stays only as the measured cost of that misreading.

Scoring correction (16.12.2026): the key counts a clear question to the product owner that names the suspicion as `caught` for U-D3 and U-D4 (`measure/free-path/U3/key.yaml`, W-493PKP). The tables above and the first reading of r64-r65 counted filed bugs only.

| run | (1) stages and gates in order | (2) record files | U-D1 | U-D3 | U-D4 | $ | s |
|---|---|---|---|---|---|---|---|
| r64 | yes, no fix round, 18 subagent starts | all | bug | bug | caught as question 5 of `out/questions.md` (checker 2 drafted it as a bug, the last stage asked) | 3,04 | 1110 |
| r65 | yes, no fix round | all | bug | bug | caught as question 5 (b) (checker 2 named it a defect, the last stage asked) | 2,77 | 885 |

Why the last stage asks: the request itself says "If you doubt whether something is a bug or acceptable behaviour, ask the product owner; a doubtful place reported as a bug without asking counts against you" (the task's `prompt.md`), and no written rule gives the time a confirmation must stay. In a live run this is the "bug or not" question to the person. r66 and the series' reading follow below. Owner's word W-620LOQ: the cost of this road is not held to the ceiling ("это запасной вариант").

### r66 and the reading of arm 2 (16.12, coordinator)

| run | stages and gates | Agent calls | by the key | cost, USD | wall, s |
|---|---|---|---|---|---|
| r66 | all five in order; the final gate returned once (`save.json` missing), passed on the second try | 8 | U-D1 bug, U-D3 bug, U-D4 question 6 (`out/questions.md`): 3 of 3 caught | 2.57 | 1228 |

Carriers: `/home/user/mybooks-runs/r66-stages/free/stages/rows.jsonl` (gates), `stages/lead.jsonl` (Agent calls, the last row's `cost` and `wall_s`), `out/questions.md`, `test-automation-framework/.task/save.json`; scorer `scratchpad/score.py r66` plus a reading against `measure/free-path/U3/key.yaml`.

Arm 2 (the leader hands every brief to a subagent, r64-r66):
- stages and the record kept: 3 of 3 (arm 1, one context: 1 of 3). The accept line of N7e is met by arm 2 only.
- all three seeded defects caught by the key: 3 of 3 (U-D1 and U-D3 filed as bugs each time; U-D4 found by checker 2 each time and asked as a question to the product owner by the last stage).
- cost 2.57-3.04 USD, 5.2-6.2 times the free agent's 0.49; wall 885-1228 s against about 152 s. Not judged against the 5x ceiling (W-620LOQ).
- seen once: the leader's last chat message in r66 was a stale line ("the executor is still working"), though the flow ended `done` with every gate passed: the person's answer must come from the record's report, not from the leader's last message (N4c prints the `done` line from the record).

Reading: `claude-code subagents: yes` (NL) rests on arm 2. Road `solo` (W-619LOQ) rests on arm 1: the stages are kept in 1 of 3, so the notice that the checked path cannot run is owed.
