# Build of section 5, "The checkers' time" (L-767CWD, t-11810CWD)

Commit a113309f5 on w/t-11810CWD (worktree C:/QAFactory/forge2-wt/t-11810CWD), not pushed.

## Items
1. DONE: `factory/data/assignments.yaml`, `story_test`, `second_tester`, `critic`: the spec's sentence; slot `minutes` gone.
2. DONE: same file, `critic` question 3: "then others, as far as the risk is worth it".
3. DONE: `factory/tools/rows/brief.go`, comment over `STAGE_MINUTES` names the seven told steps; value and filling code unchanged.
4. DONE: `factory/docs/story.md`, one sentence under the six steps, linking to the ceilings of free-request.md.
Tests and golden files: not red, not touched. No new test (dispatch), no carry row, no new config key.

## dispatch check
1. Claims: "one JSON row a line" false: rows are multi-line objects, each `text` on one line (seen at the three rows); the edit was anchored on kind, stage and text. "The code fills the slot" holds: `flow.go::flowSlots` fills it and `onlyNamed` drops it for a row that does not name it.
2. fit. No edge needing a decision: a request-set limit is covered by the spec's text, the request ceilings are unchanged.
3. Outside owns: none.
4. Mechanism: not printed in the dispatch; `dispatch.py::mechanism_paths` gives `factory/data/assignments.yaml (MECH)`, commit a113309f5.

## Verification
- `go -C factory test -count=1 ./tools/rows ./tools/pages_check`: ok, ok.
- `go -C factory test -count=1 -run "Brief|Return|Flow|Story" ./tools/free`: ok, 68.9 s, rc 0.
- `python -B forge/tools/universality.py`: rc 0.
- `python -B forge/tools/ci.py --local --head HEAD` after the commit: rc 0, "not built: 0"; jobs with local false not run here.
- `go_checks.py staticcheck`: 0 findings. `universality.py text` on the commit message: 0 Cyrillic.
- `%(minutes)` in factory/data: 7 (free_onboard, free_execute, free_final, story_sources, story_plan, story_plan_check, story_report).

## Effect
- Claim: the three briefs state no factory time limit and still render; the seven others print 30 minutes.
- Least refuting check: render the three story briefs and search for "30 minutes" or "while time lasts".
- Unproven: that the checkers now walk every target; story price and time (the spec's "passes five" is an estimate); only the next story run shows it. No test renders the changed sentence by its words.

## factory/RULES.md, by heading touched
- Writing factory code: text a run reads, about as long as before; no escapes, no code line.
- Universality: project differs: a limit the project or the request sets holds. free agent: none outside a flow, these are briefs of the story. The limit dropped was the builders' own.
- Continuity between stages: the slot's producer stays for seven readers; three readers removed in the same commit.
- Delivery / Measurement: not changed; spend before and after not measured.
- Changing the factory: this walk. No new choice, list, state or answer is added.
Other headings: not touched.

## Card lines
Against 9e8429349, the command of ROLES.md: 5 added, 2 removed (all comment lines). Dispatch estimate: 0; the spec's card estimate: 14 lines of Go (sections 1 to 4 counted there).

## Siblings
Time limits on these three steps elsewhere: 0 in shipped briefs, pages and docs apart from what was mended. Related and left: 7 briefs keep their minutes (non-goal); `flow_test.go` synthetic story rows carry `%(minutes)s` (fixture, not shipped, green); `run_test.go` comment on the slot speaks of free rows.
axis 1: covered (three rows, comment, page in one commit).

similar: n/a -- no code (comment and texts).
friction: n/a -- no tool a role calls.

Beyond given: factory/tools/rows/brief.go, free/flow.go, free/brief.go, golden.json, forge/tools/dispatch.py, forge/siblings.md, ROLES.md.
No process left running. Temp files: %TEMP%/t-11810CWD.
