# Review t-11124NVY: the three build specs of the writers-protocol model (L-677NVY)

Reviewed head 1e330c19, spec gate, before any builder. The fixes were written into a scratch clone from the spec's own text and run; the ten traces were driven on those tools, on today's tools, and with a protection off; the model was run with mutations.

## Verdict

- spec-model (node A): fit_with_fixes -- the invariants find the breaks I planted; one configuration line does nothing (F2) and two gaps of reach are not named (F3)
- spec-fixes (node C): blocker -- card C2 calls a test helper unchanged that its own fixture change turns red (F1); C1 and the merge code do what the spec says
- spec-ties (node B): fit_with_fixes -- all ten traces give their expected outcome; one expected step is not stable (F4), the action table misses actions of A (F5)
- seams: fit -- names, paths and exit codes agree across the three specs
- overall: blocker -- 1 blocking (F1), 4 same-round (F2 to F5); failure_class: spec
- class completeness: siblings walked: the other fixture and test users of the driver config (`stopped`, `test_merge_driver_states`, `test_add_merge_gate`, `driver_cfg`), the other lock-off traces, the other `SYMMETRY` line, every action of both `Next` blocks against ties 2.2
- Q1 fit to the plan: every property of the plan's section 3 has its invariant; reach gaps in F3
- Q2 silent points: K1, the 1 s cap and the unparsable line go the safe way
- Q3 seams: `save`, `append_bytes`, `judge`, `take_lock`, `tag_of`, `now_ts` keep name and place; wrapping them by name worked on all three tools
- Q4 class completeness: as above
- Q5 tests: red and green as marked wherever I ran them (Spot-checks); volume, all estimates of the specs: about 360 test lines against about 585 code lines on the branch, it fits
- Q6 duplication and consistency: none found beyond the replayer's own clones, which the plan accepts; one judge of the config (`driver_gaps`)
- Q7 code quality: none found in the spec's code as I typed it in
- Q8, Q9: no diff yet; B names the `MECH` pattern, its depth matches `size_ratchet.py::glob`
- Q10 VARIETY: no factory axis touched; an unknown config value is a gap that is rewritten, an unreadable one is told
- Q11: no role judgment moves into code; the joint file's truth stays the critic's
- Q12 one road: every session and both stores take one road, `Store.inner` is a data row
- factory node: not applicable, forge tools only
- otherwise: tried an unparsable line beside a taken second (waits, right); a marked value in each scalar field and group (`check` red, `reseal` refuses, no crash); `recursive` with no main driver (F1); lock-off calls meeting on one temporary file (F4); an action with no code (F5)
- probe: none -- a spec gate with no product diff; the mutations below ran in scratch copies

## Findings

**F1, blocking. `spec-fixes.md`, section 4, "Readers of the changed names", row "`test_worklist.py`: fixture `clone`, `stopped`, `test_merge_driver_states`".** It says the last two "keep overriding today's key, unchanged". Input: the fixture sets all three pairs, then row `[1-None]` unsets `merge.forge-store.driver` alone. git then ends `fatal: custom merge driver forge-store lacks command line.` with exit 128, and `stopped` asserts 1. Result on the fixed tools: `test_merge_driver_states[1-None]` fails, so the card's DoD cannot be met with the row as written. The awkward-input table lacks the same state.

Repair, two texts:
- the reader row's answer: "the fixture sets every pair of `words.driver_keys()`; `stopped` with no config also unsets `merge.forge-store.recursive` (the state of a clone no start hook has set); `test_merge_driver_states` is unchanged".
- a new row of "Awkward inputs of the configuration": "`recursive` without `merge.forge-store.driver` (hand edit) | git stops the merge with exit 128, `custom merge driver forge-store lacks command line`; the next start repairs it".

Tried: with that one extra unset, `pytest -k test_merge` over the file gives 12 passed.

**F2, same-round. `spec-model.md`, section 3 (`Swap`, `PairSym` of `MCWorklist.tla`) and section 4 (`SYMMETRY PairSym`).** The line reduces nothing. TLC prints `Warning: The set Swap has been defined to be a symmetry set but contains less than two elements.`; with and without the line `worklist-main` has 58,504 distinct states, and adding the identity to the set changes neither. The control: `PathSym` works, `journal-life` has 34,323 states with it and 68,643 without. The result stands, since the whole space was searched; the text claims a reduction that is not there.

Repair: delete `Swap`, `PairSym` and the `SYMMETRY PairSym` line; in section 4 replace "No Worklist file but the main one has the `SYMMETRY` line." by "No Worklist file has a `SYMMETRY` line: a swap of the two sessions with their roots was tried and TLC reduced nothing." The measured counts stay.

**F3, same-round. `spec-model.md`, section 3, "Named simplifications".** Three things the green main run does not show, none named:
- A merge over a marked base where both sides agree is never reached. I made `Join` record that case as a broken rule; `worklist-main` stayed green with the same 58,504 states. The door needs four writes per session and 11 steps; that run did not end in 240 s. So "refuses unless both sides agree" is modelled for the refusal only.
- With two writes a session never takes, releases and takes again.
- Dropping `~Blocked(s)` from `Note` leaves `worklist-main` green: no invariant states that a note on another session's record is refused (a rule of the plan's section 2.2, not a property of its section 3).

Repair, added to the simplifications: "Not reached at these bounds: a merge over a marked base whose sides agree (it needs four writes per session); node C's test T1 and steps 9 to 14 of the trace `nomark` drive it on the real tools. A retake by the same session after a release is not reached with two writes; the critic's run with MaxWrites 3, MaxSteps 8, MaxAdds 0 reached it and was green (287,686 states, 30 s). That a note on another session's record is refused is a guard no invariant states; `test_take_and_take_over` drives the hold's refusals."

**F4, same-round. `spec-ties.md`, section 5 (table row `adds-notes`) and section 5.1.** Expected with the lock off: red at step 2. In 8 runs 6 were red at step 2 and 2 at step 1: two calls that save without the lock share `forge/worklist.yaml.tmp`, the second `os.replace` in `worklist.py::save` raises `FileNotFoundError`, and rule 4.5(2) makes a traceback red at once. A builder who sees step 1 would report a false deviation. `hold-nolock` meets the same traceback (2 of 8), but its step is 1 either way, so T2 holds.

Repair: the table cell becomes "red, step 2; or step 1 with a `FileNotFoundError` traceback, when two unlocked saves meet on the one temporary file"; the sentence in 5.1 becomes "exit 1 with two `RED` lines, `ids-nolock` at step 2, `adds-notes` at step 2 or, by that traceback, at step 1".

**F5, same-round. `spec-ties.md`, section 2.2.** A row is owed for every definition at the top level of `Next`. `ReadUnlocked` (both modules) and `MergeForward` have none, while the two rows "the write step of a two-step action" match no action of A: with the lock off the write is the same `Prepare`, `Take` and so on. `MergeForward` abstracts no function of ours, and 2.3 does not say whether `code` may be empty.

Repair: replace the two "write step" rows by
- "the read step of a lock-off journal action (`ReadUnlocked`) | `forge/tools/journal.py::load`, `::take_lock`"
- "the read step of a lock-off list action (`ReadUnlocked`) | `forge/tools/worklist.py::writable`, `::locked`"

and add
- "a fast-forward (`MergeForward`) | an empty list; `says` begins `git alone: `"
- "a merge refused by the mark | `forge/tools/worklist.py::merge_group`, `::marked`, `::both_changed`".

In 2.3, item 2 gains: "an empty `code` is a problem unless `says` begins `git alone: `".

## Seam and class notes

- Guards that repeat an invariant: `GuardAtWrite` with the lock on, and the conflict clause of `HoldRule`, restate the guard. They still can break: `life-nolock` and `ours` show it, and my mutants below. `LineKept` cannot break in this model; the plan and the joint file say so.
- `NoReturnedHold` carries E4b alone: with `HoldRule` in its place the `nomark` run is green. The control names the right invariant.
- `fix-stamp`: no call that passes today is refused. The added cost is the wait of at most 1 s under the lock, as the spec names it.
- `fix-inner`: the defect it leaves is the named one (an inner problem of another kind falls back to the first base).

## Spot-checks

- C1, rows 1 to 8 with a fake clock: fixed 8 of 8 as wanted; today rows 1, 2, 4 red, the other five green, as marked. `test_token_tools.py` on the fixed tools: 253 passed, 34 s.
- C2: T1 (three rows, real git, the door included) green on the fixed tools, red today with merge exit 0; T2 and T6 green, red today; T3's table green less its last row (not tried); T4 over every scalar field and group green, `check` 1 and `reseal` 2 on a marked store. `test_worklist.py`, `test_words.py`, `test_start_tools.py`: 478 passed, 2 failed: F1, and `test_add_merge_gate`, whose change the spec foresees.
- Traces on the fixed tools: ten of ten ok, 0.3 to 1.7 s each, both `same_second` groups landed at the first try. On today's tools: `nowait` red at step 3, `nosession` at step 4 (1 entry), `nomark` at step 7 (exit 0), as expected. Tag off: `notag` red at step 3. Lock off, 8 runs: `ids-nolock` step 2, `life-nolock` step 1, every time.
- Model mutants, each on a main run: `Pick` always ours -> `HoldRule`; `Pick` reversed -> `HoldRule`; take on a held record -> `HoldRule`; release of another's hold -> `HoldRule`; history of ours only -> `EntryKept`; dispatch of a closed task -> `GuardAtWrite`; prepare after an accept -> `GuardAtWrite`. Green: the note guard (F3); a close that keeps its path (it only refuses more, no safety rule broken).
- Not done: T5, the changed `test_start_tools.py` test, `joint_problems` (no joint file yet), the runner's text of model section 5 (read, not run), the time of B's test file.
- replacement texts: F1 to F5 re-read; not re-read: none. F1's code change was run; the others are prose or data rows.

## Trail

Read whole: `forge/specs/20261226-writers-protocol-spec-model.md`, `forge/specs/20261226-writers-protocol-spec-fixes.md`, `forge/specs/20261226-writers-protocol-spec-ties.md`, `forge/specs/20261226-writers-protocol-seams.md`, `forge/specs/20261226-writers-protocol-plan.md`, `forge/tools/journal.py`, `forge/tools/tlc.py`, `experiments/r3/out.txt`, `extract.py`, `run.sh`, `experiments/exp.py`, `experiments/e4fix.py`.
In part: `forge/tools/worklist.py` (store, writers, checks, merge, driver), `forge/tools/words.py` (driver, `merge_block`, `merge3`), `forge/tools/dispatch.py` (`collect` to `clash_of`, `prepared`, `new`), `forge/hooks/session_start.py` (`driver_text`, `git_out`), `forge/tools/size_ratchet.py`, `forge/tests/test_worklist.py` (fixtures, merge tests), `forge/tests/test_start_tools.py` (driver tests), `experiments/out.txt`, `experiments/r2/out.txt`, `experiments/e2.py`.
Not opened, though given: `forge/specs/20261226-writers-protocol-decisions.md`, review t-11120NVY, the README of the measurement, `forge/TESTING.md`.

Runs, all in the scratch folder `t-11124NVY-1` (scripts `fix.py`, `rp/rp.py`, `rp/child.py`):
- `python -B fix.py fx`, then `pytest -q forge/tests/test_token_tools.py`: `253 passed in 33.75s`; the three files of C2: `2 failed, 478 passed in 24.81s`
- probe rows on the fixed clone `13 passed`; on today's tools `8 failed, 5 passed`
- `rp.py <tree> <none|lock|tag> [traces]`: the results above
- `run.sh worklist-main MCWorklist`, with and without `SYMMETRY`: `58504 distinct states found` both times
- the same at MaxWrites 3, MaxSteps 8, MaxAdds 0: `287686 distinct states found, 0 states left on queue`
