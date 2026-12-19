# Fix brief, round 3: plan of the free request as stages started by code

For the designer who redrafts `forge/specs/20261216-free-stages-plan.md` (rev. 5 -> rev. 6).
The review it answers: `forge/specs/reviews/20261216-t-10367LOQ-free-stages-plan-rereview.md` (verdict: blocker, findings 1-8).
The earlier brief `forge/specs/20261216-free-stages-fix-brief.md` stays in force except its ruling on F1, which this file replaces.

## What was wrong with the task, not the draft

The second reject is on the brief: its F1 ruling said "design on the existing tables" and never put the alternative. The draft followed it. The owner has now decided the fork (W-608LOQ): the stages of the free request are described in a table of their own. Fork E is closed and is no longer a question.

## Rulings

1. Home of the stages (finding 1, W-608LOQ). The four free stages live in one table of the free request's own, schema `free-stages/1`, under `factory/data/`, read by the runner. Its columns are yours to set from what the mock needs (the re-review names: stage id, gate rule id, feed, group cap, route words). `free` stays off `routes.yaml`. No field is added to `stages/1`: E1, E2, E3 and E4 are dropped, and nothing in the story's checks learns about the free request. The joins to `launches.yaml` and `assignments.yaml` go by stage id; name each reader that changes (the re-review estimates one new reader, `walk_data.go::checkLaunches` and `walk.go::walkRules`: verify by your own search, with the command and the hit count).
2. Finding 2 falls away with the story tables. Do not carry a `craft` list on a free stage: gate rule T1 checks the plan's pages against the craft index, and a second list would go stale.
3. One carrier for the feed (finding 3): the `feed_first` / `feed_next` rows. No `feed` field beside them.
4. The order of the checkers belongs to the mechanism (finding 4): checker 2 starts after checker 1 has finished, whatever the project's `parallel_max` says. State where this order lives (it must not be a field a project key can override) and put a test in `nodes owe:` with the input `parallel_max: 2`.
5. The collect line (finding 5): a plan action `other` reaches collect as `other: <what>`. For an action id that is not in the index choose one behaviour (a T1 check or the same mapping), say which and why in one line, and put its test in `nodes owe:`.
6. `launch_tool_config` (finding 6) has `source_must_be: person`; `nodes owe:` holds the test that a `found:` row of this key is not used.
7. Section 10 (finding 7) is redone from fresh searches, each with its command and hit count: the `measure/tools` count that did not reproduce, the three missed readers of the `context` removal (`cmd/factory/project.go`, `journal/journal.go` with its refusal door, `host_adapter/adapter_test.go`), and the reader `context` on the keys of `knowledge-keys.yaml`.
8. RULES (finding 8): the lines of `factory/RULES.md` that define the free request as stageless are named with an edit proposal for the owner, as a node of its own. RULES is the owner's text: a proposal, never an edit.

## What stays

- Everything the re-review marks as fixed (F1-F13) and the extensions E6-E10 stay as they are, re-pointed to the new table where they named a `stages/1` row.
- The mechanism is the measured one: `measure/free-path/road/stages.py` at its defaults (`--checker second-led`, `--executor free`), the plan field `executor_pages`, and the owner's rulings W-586LOQ..W-606LOQ. A statement of the plan that differs from the mock is either removed or named as a deliberate change with its reason. The notebook is `measure/runs/phase4/free-path/road/notes.md`.
- Section 7 stays one line that names the nodes file `forge/specs/20261216-free-stages-plan-nodes.md` (part B, not yours), and the file ends with the list `nodes owe:`.

## Form

- At most 40,000 bytes (`wc -c`). The block `## Revision 5` is replaced by `## Revision 6`: one line per finding 1-8 (finding -> where fixed); the F1-F13 answers shrink to one line that names the re-review as their witness.
- The table `schema extensions` keeps only what is still added to an existing file; the new table gets its own section with every column, its reader and what an absent value means.
- Forks only as questions with a recommendation; none is expected on the home of the stages.
- Hand-back lines `similar:` and `friction:`.
