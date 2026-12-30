# The two launch roads on task U3, three seeded defects (L-569IMT, 22.12.2026)

By the owner's words W-697IMT and W-698IMT: measured the way of the run of 15.12.2026 (`../three-seeds/result.md`); the second round without the free agent, on her word. Runbook `measure/free-path/U3/runbook-win.md`; package = the published 1.0.0, digest e7c820b4...; harness 2.1.322, model claude-sonnet-5-5; order free, led, launched, launched, led; the data reset before each run. Rows: the run.json copies beside this file. `led`: the agent in the chat leads the stages; `launched`: code starts them.

| | free | led 1 | led 2 | launched 1 | launched 2 |
|---|---|---|---|---|---|
| U-D1 older link works | caught | caught | caught | caught | caught |
| U-D3 a link of any kind accepted | missed | caught | caught | caught | caught |
| U-D4 the confirmation vanishes | missed | missed | missed | caught, as a question with a timed look | missed |
| false bugs | 0 | 0 | 0 | 0 | 0 |
| verdict | not ready | not ready | not ready | not ready | not ready |
| price, USD | [private] | [private] | [private] | [private] | [private] |
| against the free run | 1 | 4.5 | 6.2 | 4.9 | 5.5 |
| wall, s | 207 | 581 | 1123 | 725 | 800 |

- Mean price: led 2.63, launched 2.55; the gap is 1.03 times, under the threshold of 1.3 set before the first run: the roads cost the same.
- Mean time: led 852 s, launched 762 s; under two times, no conclusion.
- Defects: led 2 and 2, launched 3 and 2. One catch of difference in two pairs; the same free agent differed by as much between two runs of 15.12.2026. No conclusion between the roads. Every factory run caught more than today's one free run.
- The ceiling of five times the free agent: both roads stand about at it (5.4 and 5.2 on the mean), against one free run.
- Both roads ended `done` in every run, with no failed launch and no abandoned request.

## Validity

- `arm.py compare` says comparable for both pairs; `money.tokens` of all five rows names claude-sonnet-5-5 alone (an unused `advisor` tool row in the transcripts names another model); playwright connected.
- Leak lines read: most are relative imports printed from the arm's own files. One is real: led 2 ran a grep for `RATE_LIMIT` over the stand's root and saw the lines of its environment files. No key, no seed and no clean source in it: not voided.
- Launched wall time: from `start` of run.json to the `done` row, plus the answer turns.
- Scored by the Lead by key.yaml from the reports, bug files and questions; no blind judge.
- Answers given: free `other`; led 1 `other-links`, `other`; launched 1 `other-links`, `other`, `success-message`; launched 2 and led 2 `other`.

## What it says for the decision (D-88IMT item 5)

Launching by code gives no gain in money. It works on one harness only; a second needs new reading code (`../codex-launch.md`). By the owner's own condition its removal is put to her.
