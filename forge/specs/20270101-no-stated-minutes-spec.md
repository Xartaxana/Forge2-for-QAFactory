# No brief states a number of minutes (L-768MOB, its second cause)

State: plan of 01.01.2027 by the Lead, built in the same change. estimate: 0 new lines of Go (lines go away).

## What is wrong, measured
In all three ordinary requests on the Android project the executor stopped after 16, 16 and 18 minutes (`stages.jsonl`, start and end of the first `free_execute`) and gave the stated limit (two runs) or only time (the third) as its reason in `not_done` of `work.json`:

| Run | Its words | What it left |
|---|---|---|
| ao3-request-1 | "the 30-minute limit of the stage", "time limit" | backup and restore, sorting, rotation, rapid taps, switches of three ratings, a deep reading of the design document |
| ao3-request-depth-2 | "not run within the 30-minute limit" | the planned security tests, actions at once, the panel's note and tags, other screen densities; it also left craft pages unopened "for time" |
| ao3-request-nf-depth-2 | "not run for time" | split screen, display size, keyboard on the panel and in the library |

No code ends a step at 30 minutes. The sentence was an experiment (W-599LOQ) against agents who invented a lack of time; it gave them one. Three steps of the story lost it on 31.12.2026 (W-1015CWD); seven rows kept it because "nothing they left was measured". Now it is.

## The change
In `factory/data/assignments.yaml` the sentence that names the minutes becomes, in the seven rows that hold it:
- `free_execute`, `free_final` (under "## Time"): `The factory sets no time limit on this stage; one the request sets holds. Short of such a limit, lack of time is no reason to leave anything undone.`
- `free_onboard`: the same, ending `to leave a topic undone.`
- `story_sources`, `story_plan`, `story_plan_check`, `story_report`: `The factory sets no time limit on this step; one the request sets holds. Short of such a limit, lack of time is no reason to leave anything undone.`

`STAGE_MINUTES`, the slot `minutes` and the code that fills it go (`rows/brief.go`, `free/brief.go`, `free/flow.go`), with what the tests and the golden file say of them. `forge/FACTORY.md` section 11: the row on the time told to a step. `factory/docs`: no page names the minutes.

## Edges
- E1 the request sets a limit ("you have an hour"): it holds, the sentence says so.
- E2 a step that runs on and on: unchanged, the ceilings of a request (steps and seconds of work) and the warning before them stay.
- E3 a request begun on the older version and continued on this one: a brief is rendered anew from the package at each step, no record holds the slot.
- E4 a planner told nothing of time (`free_plan`, `free_check` never were): no change.

otherwise: when the executor still stops early, its `not_done` names another reason, and the next run shows it.
project differs: a project or a person that wants a limit writes it in the request.
free agent: has no stated limit either, so this takes away a way in which the factory was worse.
harness: the sentence stands in the brief, the same on every harness, one no package file names included; no host form names a time. A harness that itself cuts a long step leaves an interrupted request, which goes on as `factory/START.md` says.
Price: an executor that does more costs more; the request stood at 2.33 times the free agent's price on this project, and the checkers did much of what it left (estimate, not verified: part of it moves, part is added). The next run of a request measures it.
Proof: a live run of a request; until then coded, not verified.
