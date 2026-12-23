# Cards after the one road: reader A (t-10827IMT)

Proposals. `f/` = `C:/QAFactory/forge2-wt/t-10817IMT/factory/`. "The mover" = `factory free next`; today it leads only `f/data/free-stages.yaml`, the story rows of `f/data/stages.yaml` have no mover yet.

L-324JGZ C3-4 | part | Name files a stage changed that no record row mentions | Gone: the hook's observe log, the snapshot per launch, byte copies for the delivery launch. Stands: the changed files compared with the record's paths; the git list exists (`f/tools/changes/changes.go`), the comparison does not.
L-325JGZ C3-5 | part | Table of documents due per stage, default forms, facts from the record | Gone: report lines on writes without permission and unproved protections, launcher as reader. Stands: which document is due when, and numbers counted from the record. Default forms are mostly on the pages (`requirements`, `check-selection`, `manual-pass`, `report`).
L-327JGZ C3-7 | part | Default place for cases, bugs, report; state of each delivered item | Gone: the delivery launch by code and the permission bound to each send before it. Stands: place row, a state per item and destination, look before sending again. 1.1.0 sends nothing outside (`f/START.md`).
L-328JGZ C3-8 | stands | Data table of expected-result sources and mock-answer sources | Nothing rests on what left. No such file in `f/data/`, while `f/craft/test-doubles.md` already sends the reader to it. The page `requirements` uses other words (requirement, spec, precedent, person, unknown): one vocabulary to choose.
L-329JGZ A3 | part | Requirement added at any stage; person confirms; its check gap shown | Gone: the launcher asking at exit and relaunching the plan stage. Stands: a late requirement gets its question, its plan and test work, and an "unconfirmed" mark in the report. The field `found_while` exists (`f/data/record-schema.yaml`).
L-330JGZ A7 | part | Project's mock base as knowledge; every mock answer has a source | Gone: the refusal of a write into a base before it happens. Stands: key `mock_base`, real or substituted side on tests and evidence, the exit check. Craft is done (`f/craft/test-doubles.md`); no key, field or check in data or code.
L-331JGZ A8 | stands | List every hunk of the change; each tied to a requirement | Rests on git only. The section `diff_hunks` exists in the record; the list and the check that none is missed do not. `f/tools/changes/changes.go` lists files changed since the request began, not the change under test.
L-332JGZ A15 | merge | Reference product as an optional source of the expected result | Into C3-8, which holds its keys K4-K6 (kind `reference`, field `reference_from`). The rule itself is written: `f/craft/check-selection.md`, the line "A reference (an etalon)".
L-333JGZ A23 | done | Check the link to the requirement, never the order of writing | `f/tools/exit_check/trace.go` (`gap`, `executionGap`) asks for a live requirement and reads no sequence number.
L-334JGZ C4-1 | part | Lead the story: next stage, gate, rework, reopen, resume, stop | Gone: child process, launch line, launch environment and rows, launch errors, the separate agent-led road, the delivery launch. Stands: the moves over the story's stages and groups, done by the mover printing briefs; direct entry at a stage; reopening a stage; resume after a pause.
L-335JGZ C4-2 | part | Independent critic, one probe per autotest, rework rounds | Gone: starting the critic by code, proving it by a launch row, restoring after a cut launch. Stands: critic briefs at plan, tests, report; findings and probes in the record; the rework loop. Briefs are in `f/data/assignments.yaml`; `f/tools/rows/rows.go` still refuses a critic in a live stage row.
L-336JGZ C4-3 | part | Approval stops, bug-or-not question, answers that move the work | Gone: permission grants for sends, writes and secrets; answers proved by launch environment. Exists: ask and answer (`f/tools/free/ask.go`, `next.go`). Stands: approval of understanding, plan and report, the bug decision, the move by the kind of answer.
L-337JGZ C4-4 | part | Run tests keeping raw output; capture evidence tied to attempt and build | Gone: attempt id from the launch, test time taken off the launch budget, judging a command before it runs, critic re-run proved by a launch row. Stands: raw output kept, unknown never green, evidence with build and stand. `f/craft/automate.md` already names "the factory's test runner".
L-338JGZ C4-5 | gone | Hook points, publication refusals, launch line, first host profile | Hooks left by W-689IMT, the launch line by W-699IMT. The remaining profile is done: `f/data/hosts/claude-code.yaml`, `codex.yaml`, `f/tools/host_adapter/`. The row's note (E2, parts A and B) waits for the same hook.
L-340JGZ C4-7 | part | Measure the story route against a free agent on two projects | Gone: the arm started by the launcher, the separate agent-led arm, scenarios of refused sends. Stands: blind comparison of the led story route with a free agent, once the story flow is built. The free-path half has runs in `measure/runs/phase4/free-path/`.
L-341JGZ C4-8 | merge | Delivery contract: item states; case ids written into tests | Into C3-7 (same rows, receipts, re-check before resend). Gone: the refusal of a merge request before it is sent. Carry over: when ids are written into tests, nothing else in them changes; git can show that afterwards.
L-342JGZ A1 | gone | Token, time and turn caps; cut; relaunch; raise | Budget and wall of a launch left. Going on after a break is done by `free status` and `free next`. `f/data/launches.yaml` still ships: only the package's own data check reads its caps.
L-344JGZ A5 | merge | First stop: understanding and assumptions in the person's language | Into C4-3, whose approval stop this is. Gone: the chat language as an argument of the launcher. The form and the rule for assumptions are written (`f/craft/requirements.md`, `questions-to-person.md`).
L-345JGZ A9 | part | Probe the stand; record build per run; compare greens by build | Gone: attempt id from the launch, relaunch blocks on resume. Stands: the stand check with secrets masked, the build of every run and capture, a green on another build not counted. Knowledge fields `build_identity` and `variants` exist; no code uses them for a run.
L-347JGZ A11 | done | Factory never changes harness settings | `f/tools/host_adapter/adapter.go`: `register` only prints, the package has no writer; `f/data/knowledge-keys.yaml` guidance: ask before changing protected settings. Its exception for writing a hook left.
L-348JGZ A12 | gone | Tool set and write scope per launch, in launch line and hook | Both carriers left; the harness gives a subagent its tools. What a stage may write stands in its brief and is seen by the git check at its end (`f/tools/free/changes.go`).
L-349JGZ A13 | merge | Limit critic rounds; mark each finding; send leftovers to report | Into C4-2 (its rework rounds). Gone: raising the critic's model through the launch line.
L-350JGZ A14 | merge | Second test-run timeout: stop and ask | Into C4-4: one line of its timeout rule. It is a test run's timeout, not a launch's, so the need stands; the "stopped, choose" question exists (`part_dead_end` in `f/data/assignments.yaml`).
L-351JGZ A16 | part | After a red, each change to its test needs a named ground | Gone: the observe log and a snapshot at each launch. Stands: test files at the red compared with now, each change with its entry. Craft is done (`f/craft/red-analysis.md`, "After a red, each change"); the check is not.
L-352JGZ A18 | gone | Hook reminding of the story after context compaction | It is a hook. The way back is in `f/START.md` "Recover the assignment" and `factory free status`.
L-353JGZ A19 | part | Entry page: run the program, install, or work without it | Gone: profile probe step, second agent-led road, passing the first words to the launcher. Done: install and the road with no program (`f/START.md`). Left: one question when the system blocks the program (allow it, or go on without it).
L-354JGZ A20 | done | Manual report with steps as performed and kept evidence | `f/craft/manual-pass.md` (steps from a stated start, each observation with its capture, example) and `f/craft/report.md` item 5. Its forms belong to C3-5, the capture tool to C4-4.
L-355JGZ A22 | merge | Probe puts a broken value into the test, never the product | Into C4-2 (its probe). The ladder and the ban are in `f/craft/test-code.md`. Gone: the refusal of a probe's write before it happens. Carry over: the probe's method in the record, inverted checks counted apart.
L-357JGZ A28 | part | Answers move work; cite old answers; testless breach becomes a bug | Gone: journal of the launcher's moves, question causes for cuts and launch errors. Written in craft: cite or follow up, own ways first (`questions-to-person.md`), breach with no test (`bug.md`). Stands: these in the story's record, and a suspicion handed to the red analysis until answered.
L-358JGZ A29 | part | One worker per task; one run on a shared stand | Gone: claims and leases tied to process ids, locks between launches, torn-launch marks. Stands: groups that share a stand go one after another, and a broken run means reset first. Knowledge fields `sharing` and `reset` exist; no code reads them for this.
L-359JGZ A36 | part | One bounded look beyond the plan during red analysis | Gone: the launch by code, its caps, its own write refusal. Stands: a separate brief when the analyst names a goal, each look a row, shown in the report. Its brief exists (`explore`, `f/data/assignments.yaml`).

## What could become one

1. The story led by the mover: C4-1 (stages, groups, moves) + C4-2 (critic, probe, rounds) + A13 + A22 + A36: a critic, a rework and a deep look are each one more brief, so mostly data rows.
2. Stops and answers: C4-3 + A5 + A3 + A28.
3. A run and its proof: C4-4 + A9 + A14 + A29.
4. What changed, by git: C3-4 + A16 + A8, one reader of git (`f/tools/changes/`), three questions put to it.
5. Where an expected value comes from: C3-8 + A15 + A7.
6. Documents and delivery: C3-5 + C3-7 + C4-8.
7. C4-7 last, after 1-6; A19's question is a line in `f/START.md`.

## trail

- Brief, whole. `forge/worklist.yaml`: the 31 rows and their history; only C4-5 has a note of substance (20.12.2026). Owner's words W-688..W-699 IMT, in part.
- Specs, the section headed by each key; long lines (most of C4-1, C4-3, C4-4, C4-5, C4-7, A9, A29) read to a cut, not to their end: part3 (C3-4, C3-5, C3-7, C3-8), part3b (C4-1..C4-5, C4-7, C4-8), part4 (A1, A3, A5), part4-2 (A7, A8, A9, A11-A16, A18-A20, A22, A23), part4-3 (A36), part8 (A28, A29).
- Code read: `f/tools/free/next.go`, `brief.go`; `f/tools/exit_check/trace.go`, `check.go`, `predicates.go`; other named files in part.
- Data files of `f/data/` named above, `assignments` in part; `f/START.md` whole; craft pages by search and the lines cited.
- Searches with a control of the same form: `mock_base`, `delivery-targets`, `expectation-sources`, `person-docs`, `reference_from`, `FACTORY_ATTEMPT` in non-test Go: 0 each; `secret`: 81, `launches`: 71. Writers in `host_adapter`: 0; in `free`: found. `Seq` in `exit_check`: 0; in `record/history.go`: 1.
- The factory tree had its owner's uncommitted edits at the start and none at the end of this reading.
- probe: none -- a reading, no diff. class completeness: none -- a reading.

## unsure

- A8: `stands` by the brief's rule, yet craft already asks to lay the changed branches beside the checks (`check-selection`); whether a hunk list by code is worth its code under W-688IMT is the Lead's call.
- A20: closed by craft pages, no code enforces the attachment.
- C4-7: whether the free-path comparison is already closed by the runs on disk was not checked.
- A29: whether the mover will ever hand out two groups at once is undecided; if not, only the reset after a broken run is left.
- C4-8: whether ids written into tests are still wanted while nothing is sent outside.
