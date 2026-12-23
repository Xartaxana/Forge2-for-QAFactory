# What the Testing page can show from free requests (L-608IMT)

Question of the owner, 23.12.2026: can the data of the two runs on LOCAL-1 (mybooks-runs story-1b: requests r-adcd3b37, r-7ae84bd1; story-2: r-f9b79448) feed the dashboard's Testing page, seen against the old factory's page (forge/specs/recon/20261213-t-10248AMX-old-dashboard-map.md) and ideal-test-factory's (`qa-factory/hooks/factory_dashboard.py::tab_automation`, `tab_testing`, read on GitHub).

## Recorded as data today

- `plan.json`: targets with a weight, route, risks, checks chosen. `work.json`: done with evidence, not_done with why, targets with looks. `checks/<n>.md`: the closing targets block, looks or not_looked. `save.json`: defects (title, file, found_by, confirmed), questions_open. `stages.jsonl`: stages, returns, waits.
- story-2, looks per tester: executor 34, checker 1 13, checker 2 8. Defects: 2 by the executor, 6 by the checkers.

## Written as prose only

Verdict; severity (free words, "low to medium" among them); tests by level and result (story-1b: 22 run, 15 passed, 7 failed); what waits for the environment, the person or was left by decision. A page may not read these out of prose; the last stage would give them as fields of `save.json`.

## Traps

- Two requests of one ticket name the same defects (6 and 6, not 12): count by the bug's file, the newest request wins.
- story-2: `save.json` holds 8 defects, the report 9; the ninth came from the owner's answers after the request had closed. L-614IMT keeps the request open for the answers.

## No source in a free request

Bug status over time (reopen, age, time to fix), flaky and retry rates, trends, ROI, coverage by requirement priority: they need a tracker, a run history or the story record.
