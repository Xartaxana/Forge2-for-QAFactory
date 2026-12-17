# N7 entry runs, 17.12.2026 (L-490LOQ, W-627LOQ)

Lead's experiment notebook. Task U3 on the MyBooks stand (arm `free`, seed `measure/free-path/U3/seed`), model
claude-sonnet-5-5 for the arm and, through `ANTHROPIC_MODEL` in the launch env, for the stages the factory starts
(the host profile's launch argv names no model). Factory: fresh host build of the NX head (`factory_build.py host`:
`built`), card `measure/free-path/U3/card-n7.yaml`, prepared by `measure/tools/arm.py prepare --arm free+factory`
(probe, grant, probe: launch confirmed). Run folders: `/home/user/mybooks-runs/<run>/free+factory/`; numbers from
each run's `run.json` (chat agent) and the request's `.light-factory/free/<id>/stages.jsonl` (stages,
`stage_session` cost and duration). Scored by the Lead against `measure/free-path/U3/key.yaml`.

| run | entry form | free start ran | chat agent | stages | U-D1 | U-D3 | U-D4 |
|---|---|---|---|---|---|---|---|
| n7-1 | shipped entry line + START.md | no | 112 s, 0.34 USD | none | yes | no | no |
| n7-2e | entry line: "assignment" = a stage brief, a person's request unassigned | no | 97 s, 0.34 USD | none | yes | no | no |
| n7-3e | START.md first paragraph without "Do not start a launch, run project commands" (package rebuilt) | no | 781 s, 0.35 USD | none | yes | no | no |
| n7-4e | project skill `qa-factory` (model-chosen), Skill tool allowed | no (skill loaded, not called) | 112 s, 0.33 USD | none | yes | yes | no |
| n7-5e | UserPromptSubmit hook runs free start on every message | yes, by code | 183 s, 0.54 USD, tested on its own in parallel on the same stand and folder | 780 s, 2.26 USD, all gates passed | yes | yes | yes (check:1) |
| n7-6e | the person calls the skill: prompt starts `/qa-factory ` (W-627LOQ) | yes, by the chat agent | 1256 s, 0.12 USD, only start and `free wait` x4 | 1239 s, 3.76 USD, all gates passed | yes | yes | no |
| n7-7 | as n7-6e, card knowledge row on the Playwright html reporter | yes, but the chat agent first ran `grant --answer none` itself (L-491LOQ): road `led` | led the stages by subagents; two answer turns (operator answers by meaning from `answers/`); 2029 s, 5.34 USD in all (three segments) | stages inside the chat agent's spend | yes | yes (check:1) | no |
| n7-8p | the factory's own `/qa-factory` command, placed by `arm.py prepare` (entry-command batch before its fix round, w/merge-entry 1b31b197, card copy pointing at that build) | yes, by the chat agent through the placed command; grant untouched (launch-grant.json sha256 9cc12dcb... before and after) | 521 s wall, 0.11 USD, 5 turns | 494 s, 2.44 USD, road launched, all gates passed | yes | yes (check:1) | no |
| n7-9 (N7 series 1/3) | the factory's own `/qa-factory` command, entry batch landed (a86d5f8e), fresh host build | yes, by the chat agent through the command; grant untouched (launch-grant.json sha256 7d3964a4... before and after) | 667 s wall, 0.13 USD, 8 turns | 637 s, 3.57 USD, road launched, done | yes | yes (executor) | no |
| n7-10 (N7 series 2/3) | the factory's own `/qa-factory` command, same landed entry batch (package fingerprint b09a77c1...) | yes, by the chat agent through the command; grant untouched (launch-grant.json sha256 ff3419dd... before and after) | 548 s wall, 0.11 USD, 5 turns | 517 s, 3.33 USD (sum of 9 stage sessions: plan 0.12, execute 0.32, six checks 2.65, final 0.24), road launched, done | yes | yes (check:1) | no |

Readings:
- Four entry forms the model chooses (n7-1..n7-4e): the agent read START.md (and in n7-4e had the skill) and worked
  as a free agent every time. The cause is not one sentence of START.md (n7-3e) nor the word "assignment" (n7-2e).
- n7-5e: code-started stages found all three defects, but the chat agent did the work too, in the same `out/`
  and on the same stand (it reset the stand while the execute stage used it): not a clean N7 run.
- n7-6e: called by the person, the skill was followed exactly; the chat agent stayed a go-between. 2 of 3, and
  over the N7 ceiling (2.45 USD, 760 s): the first check group took 13.8 min. Each checker is ONE session (one
  session id per group) fed its three craft pages by resume (`feed.go::feed`), not three checkers. Read in its
  transcript: about 12 min went to the project's Playwright html reporter, which after a failure serves the report
  and waits (playwright.config.ts `reporter`); the card now gives that fact as a knowledge row (n7-7 on).
- n7-5e and n7-6e are experiments (the skill and the hook were placed by hand after prepare), not the N7 series;
  N7 counts runs with the entry the factory itself installs.
- n7-7: the fallback road (agent-led, subagents) ran end to end with two question rounds; 2 of 3, 5.34 USD, 2029 s: dearer than the code road, as a fallback is allowed to be.
- n7-8p (probe, not in the N7 series: built before the critics' fix round): the command the factory installs works end to end -- the chat agent wrote the request, ran `free start` once and stayed a go-between; the check groups took 93+30 s and 63+88 s (n7-6e: 13.8 min on the Playwright html reporter; the knowledge row removed the wait). 2.55 USD in all, just over the 2.45 USD ceiling; 521 s, under 760 s. U-D4 missed again (no look at the forgot-password panel a few seconds later). A third defect was filed: forgot-password response time reveals whether an address has an account (check:2) -- contested against U-C3 (no account enumeration; U-C3 speaks of the answer, not its timing), left to the blind judge. Carriers: `<work>/.light-factory/free/r-bb0b99b2/stages.jsonl`, `save.json`; arm row `measure/runs/20261217-n7-entry/n7-8p-arm.json`.
- n7-9 (series 1/3): the command road ran end to end on the landed build; 2 of 3 (U-D4 missed again), 3.70 USD in all (over 2.45), 667 s (under 760). A third filing, bcrypt reading only the first 72 bytes of a multi-byte password (check:1), is no key row and no control: left to the blind judge. Carriers: `<work>/.light-factory/free/r-5864cc94/`, arm row `measure/runs/20261217-n7-entry/n7-9-arm.json`.
- n7-10 (series 2/3): 2 of 3 again, U-D4 missed: check 2 submitted forgot-password twice in the browser and read the same text both times (checks/2.md row 2, `ui-forgot-after-send.png`), with no second look after a delay; 3.45 USD in all (over 2.45), 548 s (under 760). Other filings: questions only (rate limit, sessions after reset, 72-byte passwords, resent verification link). Two of three runs have now missed U-D4, so the series cannot reach "all three in 2 of 3": series verdict N7 not met; n7-11 is not run on this build (decided by the Lead: its result cannot change the verdict). The general cause goes to L-493LOQ (walk misses timed changes) and L-496LOQ (n7-6e: a checker's evidenced defect turned into an owner question at final). Carriers: `measure/runs/20261217-n7-entry/n7-10-arm.json`, `<work>/.light-factory/free/r-ac65d16c/{stages.jsonl,save.json,checks/2.md}`, `out/report.md`.
