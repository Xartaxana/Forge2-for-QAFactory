# Re-review B: entry command fix round (t-10413LOQ, critic)

Scope: the fix diffs only (N3 `0a1cf5b2..4080879d`, N5 `3ad92f65..806fe9e8 -- measure forge`, N6 `c7e903c8..1b2d4175`), against review B (`20261217-t-entry-command-code-review-b.md`) fixes 1-5.

## Verdict lines

- verdict: blocker -- 1 blocking finding (fix 3 partial); failure_class: capability
- fix 1: fixed: `factory/tools/free/entry.go::otherState` case `waiting` (continue door from `continueDoor(rs, "run")`, the reader `ask.go::saidQuestion` uses; `entry_test.go::TestSecondStartRefusedWithItsDoor` "third" row asserts `factory free next --task <id>` and no `<n>`); the asked rename of the inner `open` slice was not done (finding 2)
- fix 2: fixed: `factory/tools/journal/commands.go::Requests` (the tie branch is gone; `activity.newer` alone)
- fix 3: not fixed: the two rows exist, but they assert only `Count("is still open") == 1`, so the mutant review B named, `open(state)`, still survives (finding 1); the lock row is in (`TestStartTakesTheFreeStartLock`)
- fix 4: fixed: `forge/tests/test_score.py` REG/LINE/CMDTAIL/CMD are derived from `factory/tools/host_adapter/testdata/register-claude-code.golden`, which `factory/cmd/factory/project_test.go` checks against the shipped package's stdout; the `section 4` comments are in `arm.py::compare` and `test_compare_reads_a_missing_command_cell_as_none`; commit 806fe9e8 names the Contracts invariant
- fix 5: fixed: `forge/FACTORY.md` section 2, both the sentence ("сообщение в чате без команды до фабрики не доходит") and the table cell ("просьбой, поданной командой фабрики"); the flow-fit sentence and the table's flow row stay part B's
- new logic beyond the verdict: none. The waiting refusal names `said --question <first open>` when questions are open (the pre-fix branch, unchanged) and the continue door otherwise. That is review B fix 1 as written ("with no open number, name that continue door"). The `amend-rows.txt` line is a data row: at 0a1cf5b2, `assignments.yaml` had `part_open_request` but `amend-rows.txt` did not (`TestPartRows` reads both)
- class completeness: walked every door N3's refusals print (`wait --cap 600`, `said --question n`, the continue door, `resume --choice stop`, the `free-start` busy text `local/store.go` ErrBusy) and found each one usable. Walked every hand-copied factory print in test_score.py and found two analogs outside the fix diffs (note A)
- tests: one row per fix where the fix has a door (1, 3); fix 2 removes a dead branch (no row owed); 4 is a fixture; 5 is prose. The 10 s per file holds (rows 0.32 s, 0.21 s)
- probe: none -- no mutation runner with `--root` exists (tool: none yet); mutant survival in finding 1 is shown by tracing

## Findings

1. **blocks** -- `factory/tools/free/entry_test.go::TestOtherRequestsNeverBlockBeyondTheTable`, the new `start_road_no_claim` / `start_only` loop. Trace: `stateKinds` (state.go) has no `start` or `road`, so `lastState` returns `""` for both rows, and `otherState` falls through to `open(cmp.Or(state, road, "no state row"))`. That prints `request <id> is still open (launched): ...` and `... (no state row): ...`. The mutant `open(state)` prints `... is still open (): ...`. `strings.Count(out, "is still open") == 1` still holds, so the mutant survives, and so does `open(cmp.Or(state, "no state row"))`. Review B fix 3 asked for rows whose lines are `launched` and `no state row`. Fix: give each map entry its expected state and assert the whole line the way the table above it does (`"request "+rec.ID+" is still open ("+want+"): factory free status --task "+rec.ID`). Same row, weaker point, not blocking on its own: `TestStartTakesTheFreeStartLock` accepts any error (`inner == nil`). Review B asked for `local.ErrBusy`. Use `!errors.Is(inner, local.ErrBusy)` so that a fixture failure does not pass as the lock.
2. **fix before merge** -- `factory/tools/free/entry.go::otherState`, the line `if open, err := waitingOpen(...)`. The slice still shadows the closure `open` declared at the top of the same function. Review B fix 1 asked for the rename. A later edit that calls `open(...)` inside that `if` would get a compile error at best. Fix: `if nums, err := ...`.

## Seam and class notes

- A. Hand-copied factory prints in `forge/tests/test_score.py` that no golden checks, outside the fix diffs: `CTX` (the `knowledge applicable` stdout; reader `measure/tools/arm.py` `FENCE, COMMON`) and FAKE's `launch: confirmed; harness fake` (reader `arm.py` `"launch: confirmed" not in out`). A rename on the factory side would pass both suites, which is the review B finding 4 class. Both date from C0-4, not this node. They should go to the Lead as a node for N5's owner (proposed: derive both from the factory's own output, as REG now is) and are not this round's blocker.
- The waiting refusal's error branch (`waitingOpen` fails) names the continue door. `state.go` status prints no door on that error. The refusal still refuses (the safe direction), so I note it and do not count it as a finding.

## Spot-checks

- S1 golden producer: `project_test.go` compares `register --print` stdout with the golden byte for byte (`UPDATE_GOLDEN` rewrites). `cmp` of the golden in t-10405LOQ and in t-10407LOQ: same.
- S2 `LINE = REG.split("\n")[2]`: golden line 0 is `hooks:`, line 1 is `entry place:`, line 2 is the entry line (read with `cat -A`).
- S3 FACTORY.md: `grep -n -i "в чат\|из чата"` hit 5 lines, so the positive control holds. Lines 276 and 384 are unrelated. Line 56 is part B's.

## Trail

- Read: review B (Verdict lines, Findings); the three diffs; `entry.go` 1-80; `state.go` 34, 102-120, 245-262, 425-445; `ask.go` 236-272; `journal/commands.go` 82-84; `assignments.yaml` part_open_request; `rows/brief_test.go` 72-90; `project_test.go` 188-198; `test_score.py` 440-480, 609-616; golden (`cat -A`); commit messages 4080879d, 806fe9e8.
- `git status --porcelain` printed nothing in all three trees.
- `go test -count=1 ./tools/free/... ./tools/journal/... ./tools/rows/...` (t-10404LOQ/factory): `ok factory/tools/free 32.262s`, `ok factory/tools/journal 3.083s`, `ok factory/tools/rows 0.574s`; the touched rows with `-v`: all PASS.
- `python -B -m pytest -q forge/tests/test_score.py` (t-10407LOQ): `228 passed in 20.99s`.
