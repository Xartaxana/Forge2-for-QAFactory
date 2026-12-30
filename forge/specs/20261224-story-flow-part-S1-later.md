# The story flow, part S1: the later nodes (L-579IMT)

The nodes S1-7 to S1-12, moved word for word from `forge/specs/20261224-story-flow-part-S1.md` (revision r2), which keeps the thin nodes and what they need (seams file, section 9); at the end, the sections of the part file no builder builds from. No later node is built from this text: each node is redrafted before it is built. R, A, F and Q ids are those of `forge/specs/20261224-story-flow-seams.md`, which wins over this file. Lines of S1-7 to S1-12, `estimate, not verified`: 0, 70, 35, 40, 40, 20.

### S1-7 Lasting knowledge (later)

`owns:` data/assignments.yaml (`part_story`, `part_answer`, `report`). No code and no second saver (R7). A stage that learns a lasting fact writes a `findings` row with `kind: learned`, `about: knowledge:<topic>` and in `text` one row of the free `learned` form as JSON. The report's brief lists the live ones; the report copies them into `save.json::knowledge`, which the end of S1-4 saves.
- test: two such rows, one withdrawn -> the brief lists the live one; from `save.json` it is in the store once.

### S1-8 Two performers per group (later; W-415JGZ)

`owns:` data/stages.yaml, data/assignments.yaml, rows.go, story.go. The `tests` row gets `"steps": ["cases", "performer"]` (absent: the performer alone) and `"case_returns_max": 2`; `stage_start` carries `step`. The author, then the automator, no gate between; no author when no case is missing. A live finding `returns: case` gives each one more turn after the automator ends (F-S1-4), within that maximum; then the gate. C's lines on `cases` enter here.
- test: {no return, one fixed, returns after two, all cases present} -> `c p`, `c p c p`, `c p c p c p`, `p`.

### S1-9 Starting from ready cases (later; FACTORY.md section 6)

`owns:` free.go, story.go, data/stages.yaml. `free start --flow story --from <stage>`: a stage of the route, else refused with the list. The header's `entry` holds it; the leader starts there; earlier stages owe nothing, and the brief says so. A supplied case gets a check, and an expectation when it states its result; else it stays open with S2's reason.
- test: `--from tests` -> the first brief is `tests`, nothing owed of `plan`.

### S1-10 The deep look (later; card A36 rewritten)

`owns:` story.go, data/assignments.yaml. On a finding `kind: goal` of the analyst, `next` hands the `explore` brief once per story, before the gate of `reds`, to a fresh agent. Each look is a finding `kind: look`; `returns: analyst` gives the analyst one finishing brief. A second goal and a cut look are named in the report.
- test: {no goal, clean looks, a returned look, two goals} -> `r`, `r e`, `r e r`, `r e`; one gate each.

### S1-11 The choice and the skill (later; W-628LOQ, L-495LOQ, W-627LOQ)

`owns:` tools/host_adapter/adapter.go, the command form in tools/pages_check, START.md (one line on `--flow`). `factory host_adapter register` prints a second command, `qa-factory-story`, also for a harness with no profile. The chat's agent chooses by the command text (F-S1-6): the whole testing of one change is a story; when both fit, one question; with nobody to ask, a free request.
- test: `register --print` per profile and with none -> two commands with existing verbs.

### S1-12 Who did the step (later)

`owns:` free.go, story.go. `factory free next --task <id> --self` says that the leading agent did the step in flight itself (row `self_done`, R12); the brief of `report` lists those stages.
- test: `--self` on a step -> the report's brief names it.

## Moved from the part file for its size, word for word; true of the thin nodes too

### 4. Differs from the free request

| what | free request | story | reason |
|---|---|---|---|
| start; stage table | `free-stages.yaml` | also `--flow story`; `stages.yaml` | W-608LOQ |
| between stages; groups | one JSON file per stage; the plan's list | `record.yaml`; the group word of its `checks` | provision 3 |
| pages | a planner picks them | the row's `craft` | fixed stages |
| work of a group | a page per `next`, replies by `said` | one brief | replies would repeat the record |
| a cut step | no record file | no new record row | the same rule, the other store |
| a problem left after the return | a debt, then `done`; the planner's a dead end | a dead end at every stage | the next stage would read an empty section (R1) |
| reply to the open list | to the work stage, then the last | to the last stage | no work stage |
| lasting knowledge | `learned` lists and `save.json` | `save.json` alone | the same saver (R7) |

### S1-4, helpers where only the type changes

run.go `gate`, `problems`, `exitProblems`, `predicate`, `left`, `planLeft`, `takenProblems`, `giveBack`, `attempt`; next.go `handCut`, `sendBack`, `door`, `hand`; ask.go `asked`, `carry`, `park`, `askText`, `answerTurn`, `takerOf` (it keeps the stage when there is no plan); changes.go `changes`, `debt`, `debtLine`.

### 6. Who reads the changed files

No readers list came with the brief. A Grep for `stages\.yaml|routes\.yaml|record-schema|assignments\.yaml` gave 25 files under `factory/tools/`; the Lead repeats it over `forge/tools/dispatch.py::READER_ROOTS`.
- `data/stages.yaml`, `data/routes.yaml`: rows.go, rows/package.go, the walk tests (S1-1); record/contract.go, unchanged; fixtures of record and exit_check (S1-2).
- `data/record-schema.yaml`: rows/schema.go, record. `record.yaml`: record, exit_check, now free.
- The old folder `stories/`: record/details.go with cmd/factory/project.go, journal/commands.go and local/store.go (step 1, S1-2); install/swap.go, journal/tickets.go, unchanged.
- `data/assignments.yaml`: free/, rows/; free rows unchanged but for `free_final`'s slot (S1-5) and `part_answer` (S1-7).
- `save.json` of a story: free/{gates,save,state}.go, dashboard, unchanged.
- `forge/mechanisms.json` and `forge/universality-names.json` name these data files (13 hits, not read): a row of `routes.yaml` goes with the file.
- The start row and `stage_start`: free/{state,entry}.go; dashboard/capture.go; that it ignores unknown fields is `estimate` (command: a dashboard test over a request with `flow`).

### 7. Edges of the later nodes

| edge | behaviour | invariant |
|---|---|---|
| ready cases | `--from tests`; earlier stages owe nothing | no debt of a stage that did not run |
| two performers | author, automator, at most two rounds of returns | the loop is bounded |

### Other later points

- S1-3: one printed line per earlier record on the ticket, to be read as a source.
- S1-5, with D-6: the default file of a document due at the stage.
- S1-6, P's: `runs.failed`, `runs.test_files`.
- Section 10, `otherwise:`:

| choice | known cases | any other |
|---|---|---|
| an answer at a stop | S2's closed options | the stop stands |

### 8. What it costs

Section 7 of the seams file sums it, the later nodes too. S1's thin share, at 460 s and [private] USD a step: six steps, 2800 s and six times that price, **about seven times the free agent, over the ceiling** (F-S1-5); a further group is one step more.

### 9. Forks, the small choices closed

`--flow <route id>`, so code holds no route's name; no migration, as no `record/1` shipped; groups told by names; `fileStore` on the file's folder, one higher for a file named `factory.*`; known words as a key of the schema's field.

### 11. Trail

The first draft's trail is in git history. For r2, in the checkout `C:/QAFactory/forge2-wt/story-flow-read` (779925c7; the re-review read 70f772a5), whole: free/{run,next,save,state,ask,changes,gates,feed,brief}.go, rows/{rows,schema,due,walk_check_test}.go, record/ but details, trace and record.go, exit_check/{check,trace}.go, record_cli.go; in part free/{free,entry}.go, local/store.go, verbs_test.go; of the other parts N1 to N4, P1 to P3, C1, D-1, D section 4.

For r3: the five part reviews and the seams file v5 whole; the code by the reviews' reading of the merged head; by Grep in the old checkout only the uses of `TicketDetails`, the importers of `pages_check` (`rows` is one, so `Family` can be called there) and the words of the branch's `data/record-schema.yaml`.

Not read: main's bodies where they differ; the test bodies. For the Lead before the build: `git diff --stat 779925c7 origin/w/story-flow -- factory`.
