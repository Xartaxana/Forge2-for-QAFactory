# Review t-10384LOQ -- N4b states, wait, relaunch (critic)

Diff 1162348a..83e06bc0 on w/t-10384LOQ, read in the clone `scratchpad/t-10384LOQ-1/repo`. Spec: part B N4b, part C N4b delta, seam notes P-NS1 and P-NS5 (review t-10383LOQ).

## Verdict lines

- N4b diff: blocker -- findings 1, 2, 3, 4, 9 block; failure_class: capability
- tests (Q5): fit_with_fixes -- probe 1 (questions_open print) and probe 2 (road `solo` refusal) survived; finding 4
- one road: fit -- no language, project, harness or case name reaches a shared mechanism; grep of the diff for a profile/harness/model word finds only the test stub's fixture
- factory node: blocker -- the card has `project differs: n/a -- package-internal (states)` and `free agent: S8F`, the commit carries neither (finding 9)
- VARIETY: fit_with_fixes -- an unknown `road` word is taken as `launched` (finding 10)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- findings 5, 6, 8 (`r.debts` vs `kindRows`; the "continue" literal vs `part_led_continue`; the "unchecked" literal in the slot where `part_no_reply` is a row). Reused correctly: `rowLine`, `journal.Spend`, `knowledge.Selected`, `deadEnd`, `appendRow`/`claim`
- CODE QUALITY: fit_with_fixes -- no new function over 60 lines (longest: `resume` free.go 51 lines, `view` state.go 50); nesting at most 3 (`stage`); findings 7, 8
- class completeness: relaunch walked over all four launch sites (first launch, feed page, takeover relaunch, gate return): the gate return is not converted (finding 1); savers across a takeover: `save` guarded by `saved`, `doubt` not (finding 11); state-row writers: every writer goes through `appendRow`/`claim` (grep of `appendRow\|claim(` in non-test files: 23 sites, all named); readers of the last road row: `where`, `runnable`, `resume` via `lastRoad` only
- probes: 3 of 3 -- survived, survived, killed (Trail)

## Findings

1. **blocking** -- run.go::gate (gate-return death). A dead `gate_return` launch goes straight to `r.deadEnd(st, d)` with no relaunch and no count. Concrete failure: a stage passes its first launch, its gate finds problems, the return turn dies. The result is a `dead_end` after one death, and `why` is `part_why_died` "it ended twice without a usable result", which is false. `stage` also clears `r.once = ""` before `gate`, so a retry whose return turn dies reads `part_why_died` again, against 13.8/M8 ("never `part_why_died` again"). Fix: take the gate inside `stage`'s loop, so a dead return counts by `deaths` like any launch (under 2 -> a fresh relaunch, else `deadEnd`), and clear `r.once` only after the gate row.

2. **blocking** -- free.go::resume, end branch (`appendRow(s, rec, end, "")`). This is deviation 3, ruled not allowed. `stop` on either road, and `without` on the save stage, append `stopped`/`done` outside the check-and-append. Trace on road `launched`: A `resume --choice retry` and B `--choice stop` both read the `dead_end`. A `claim`s `running` and spawns. Then B appends `stopped`. The runner's `appendRow` checks only the last `running` claim, which is still its own, so it keeps launching and ends with `done` after `stopped`. `wait` meanwhile returns `stopped` while money is being spent, and the spec says `stopped` is terminal. Fix: `state.go::claim` also accepts `stopped` and `done` (no id, like `resumed`), and `resume` appends them through `claim(..., again, ...)`. Then two answers at once append one, as 13.5 asks for `resumed`.

3. **blocking** -- state.go::handed. `<m>` is `rowLine` over the live `knowledge.Index(s)` at print time. NS (`save.go`, `knowledge.Add`) adds this request's own rows before `done`, so at the end print m counts rows that could not have been handed. Example: a store of 1 row and a save that writes 1 row prints "knowledge handed: 0 of 2 rows" next to "knowledge written: KN-2". The packet contradicts itself (RULES Text shown to a person, third line). Fix: leave out of m the ids of this request's `knowledge_written` rows (they are in `rs`). The test needs a save that writes one row.

4. **blocking (tests)** -- run_test.go. These part B N4b rows are missing:
   - (a) The question row: "a question in `plan.json` -> ... never `waiting`, the question in `questions_open` printed by `wait`". Part C N4b keeps it explicitly. Probe 1 deleted the `question open:` print and survived; no test grep hits `questions_open` (positive control: `knowledge handed` hits).
   - (b) `run` on road `solo`, and on road `led` written by `start`. Probe 2 dropped `solo` from `runnable` and survived. A case-insensitive grep for `solo` over `*_test.go` gives 0 in every file, although the runner's switch can write `solo` today.
   - (c) `resume` on `running`, refused naming `status`.
   - (d) The launch and lost-session sites in `comparison`, from the mode-class row.
   - (e) `status` after the led `resume` prints no question. Only `wait` is asserted.
   - (f) "debts named/printed" on `stopped` is not asserted in any row.

   Only (a) is in the report's `tests not written`. Fix: write (a)-(f). To pay for them, cut the `{"free_check", "", "", 1}` row's three modes to one mode (mode plays no part when a stage dies once). That row also duplicates run_test.go::TestNoReplyAndDeadLaunch (die once -> done) and the `pages3` restart.

5. **fix before merge** -- free.go::resume, led branch. `fmt.Fprintf(out, "continue: factory free next ...")` runs before the error is checked. A refused second `resume` prints "continue" and the refusal together. The line is also a second form of the `part_led_continue` row. Fix: on `err == nil`, print `m.part("part_led_continue", ...)`.

6. **fix before merge** -- run.go::afterDeadEnd. This is deviation 4, partly not allowed. The literal "unchecked: the person went on without this checker" is written through `writeSaid` into the slot where `part_no_reply` is a data row, and a role reads it in FINAL's brief. One slot, two forms. Fix: add a fragment row `part_unchecked` (stage `free_final`) in `assignments.yaml` (already in the dispatch's owns) and add it to the `fragments` list of `tools/rows/brief_test.go::TestPartRows`. A fragment needs no `amend-rows.txt` line. The Lead widens the owns by that one test file. The end-print labels (`state:`, `debt:`, `record:`, `spend:` ...) and the refusal texts may stay literals: no project varies them, and they follow N4a's practice for refusals (free.go::launched). So `amend-rows.txt` does not join the owns for them.

7. **fix before merge** -- feed.go::retireSaid. `s.Write(rec.name+"/"+name, nil)` writes `checks/<n>.said.md`, which the spec (N4a, N4b edges) gives to `writeSaid` alone. Fix: put the reset inside `writeSaid`'s own code (a reset entry in feed.go that `writeSaid`'s comment names as its machinery) and name it in the hand-back. Otherwise the spec line must change, which is the designer's call.

8. **fix before merge** -- run.go::debts duplicates state.go::kindRows. `resume` counts debts with `kindRows` and the runner with `r.debts()`: two filters for one row kind. Fix: `r.debts()` returns `kindRows(rs, "debt")`.

9. **blocking** -- commit 83e06bc0 message. It has the title only. Missing: `project differs:` and `free agent:` (S8F whole, Common), the A section 1 invariants touched and how each is kept (RULES Changing the factory), and the RULES pass. Fix: amend the message. Content for it is in the RULES pass below.

10. **fix before merge** -- state.go::runnable (VARIETY). The switch refuses `led`/`solo` and lets every other road through. A missing or unknown road word with a stale `running` therefore gets a claim and a spawn as if it were `launched`, and `where` prints `part_runner_stopped` for it. The spec gives the claim to `launched` only. Fix: claim only on `launched`. Any other road -> refused naming `factory free status` with the road word, and `view` prints "road <x> is not known".

11. **not blocking, fix in the round** -- run.go::stages, the `doubt` saver (P-NS5 sibling). `doubt()` runs only when `i == 0` in the loop. A runner lost after T1's gate row and before `doubt()` is taken over at `pos{1,0}`, and the route doubt is never written. Fix: the same shape as `saved` (a row after `doubt`; the takeover runs `doubt` when the T1 gate row has none after it).

## Rulings on the deviations

- `wait` on `waiting` returns at once with the state word: allowed (part C N4b row; NQ's "waiting with open questions all seen -> at once `waiting`").
- `state: led|solo` on the agent-led road: allowed. It is a printed word, not a row kind (R4 renamed the row kind to `resumed`). No reader parses `state:` today; NQ's `state: question` is the same kind of print word.
- `stop` and save-stage `without` with no check-and-append: not allowed, finding 2.
- Literals: finding 6 for the "unchecked" slot and finding 5 for "continue"; labels and refusals allowed.
- `questions_open` from `save.json`, at an end only: allowed. A section 1 puts it in `save.json`, and B (d) prints it "at the end". It is untested (finding 4a).
- TestNoReplyAndDeadLaunch rewritten: allowed. "Dying twice -> `part_why_died`" is still checked in run_test.go::TestRetryOnceThenDeadEnd, row `free_plan`.
- Not written, "`wait --cap 5` on a live stub": allowed. The staged `fresh` request with `--cap 1` takes the same path to "at the cap prints `running`".
- Not written, the question row: not allowed (finding 4a).
- 436 code lines against 230: noted, no finding by itself.

## Seam and class notes

- free.go: the `subcommands` table gains `need` and four verbs; `start`/`run` keep their flags. The person's `run` is the same verb without `--claim`. Additive.
- stub_test.go is "N4a only" in part B's shared-file list but in this dispatch's owns. The `die` step gains `After` (default 0, the old behaviour). Additive.
- P-NS1: `view` prints `not saved (<what>): <reason>`; tested. P-NS5: the `saved` row, read only by `stages`; tested by run_test.go::TestEndPrintAndSaversRunOnce (path count unchanged, one `saved`). The red-before is the builder's claim and was not rerun here.
- `run` and `next` both name `factory free next`, which N4c builds. The series lands as one squash (Common), so no door is missing on `main`.

## RULES pass (by heading)

Minimal code: spec'd verbs only. Refusals and doors: every refusal names a door. Gaps: the gate-return dead end gives a false problem (1); `stop` can race (2). Text shown to a person: the dead-end question is the row; contradictions in 3 and 5. Contracts: stdout only for prints. Identity and evidence: every state has a way out (`dead_end` by `resume`, stale `running` by `run`/`next`, `resumed` by `next`, `stopped`/`done` by `start`), except the race in 2. Delivery: spend prints `unknown` when there is no evidence. Writing factory code: stdlib only, no escapes. Universality: package-internal; 10. One action, one way: 5, 6, 7, 8. Continuity: `knowledge_written`, `knowledge_not_written`, `save_note`, `debt` and `knowledge_dropped` are read in `view`; `saved` is read in `stages`. Changing the factory: 9.

## Spot-checks

- `wait`/`status` take no lock and write nothing. Of the free package (non-test), only `state.go:121` (`appendRow`) and `state.go:153` (`claim`) call `Locked`. `view` calls `knowledge.Index`/`Selected` (`read`: `ReadBounded`) and `journal.Spend` (`read`: `s.Read`), all read-only. The sha256 rows in run_test.go::TestWaitStatusRunAreReadOnly cover stale, running, led, dead_end, done and waiting.
- `--cap` refuses 0, 3601 and x (test loop). The `waiting` row is older than 3 x beat and shows no `free run` door (test row `waiting`).
- Takeover: `deaths` counts `dead` rows since the stage-and-group's last gate row. The first lost session is relaunched and the second gives `part_why_lost` (run_test.go::TestTakeoverRelaunchesTheStageInFlight, no launch in the second case).
- M5: led `resume` appends one `resumed` and no `running`, and a second `resume` names `status` (run_test.go::TestCheckerRestartAndLedResume).

## Trail

Read: part B N4a, NS, N4b, N4c, the Common section, Revision r2-r4; part C N4a and N4b lines and lines 172 and 179 (NQ wait); review t-10383LOQ F5 and line 53; factory/RULES.md whole; `git diff 1162348a 83e06bc0` of all 7 files; run.go 49-150 and 262-614; state.go 100-337; feed.go 1-124; brief.go 295-345; save.go 34-36 and 144-160; knowledge.go 61-76 and 485-560; journal.go 190-230; assignments.yaml `part_` rows; tools/rows/brief_test.go::TestPartRows; journal row 259 (dispatch owns include `assignments.yaml`).

Control (clean tree, `git status --porcelain` empty):
```
cd factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/free/ ./tools/collect/ ./cmd/factory/
ok  	factory/tools/free	19.986s
ok  	factory/tools/collect	0.122s
ok  	factory/cmd/factory	0.593s
```
Probes (`forge/tools/mutate_once.py --root <clone>`, each with its own control run, which was green; tree clean after each):
1. state.go `fmt.Fprintf(out, "question open: %v\n", q)` -> `_ = q`, TestEndPrintAndSaversRunOnce: `outcome: survived`
2. state.go::runnable `case road == "led" || road == "solo":` -> `case road == "led":`, TestWaitStatusRunAreReadOnly: `outcome: survived`
3. run.go::stage `deaths(rs, st.ID, k) >= 2` -> `>= 3`, TestRetryOnceThenDeadEnd: `--- FAIL: TestRetryOnceThenDeadEnd (4.91s)`, `outcome: killed`. This is a test FAIL, not a compile error.
