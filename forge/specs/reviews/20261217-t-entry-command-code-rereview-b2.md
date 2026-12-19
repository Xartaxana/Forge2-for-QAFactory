# Re-review B2: N3 fix round 3 (t-10416LOQ, critic)

Scope: only the fix diff `git -C /home/user/wt/t-10404LOQ diff 4080879d 28236038` (commits 55c467f0, 28236038), checked against re-review B (`20261217-t-entry-command-code-rereview-b.md`) findings 1 and 2.

## Verdict lines

- verdict: fit -- 0 blocking findings
- finding 1 (open lines): fixed: `factory/tools/free/entry_test.go::TestOtherRequestsNeverBlockBeyondTheTable`. In the `start_road_no_claim` / `start_only` map, each row now carries its expected state (`launched`, `no state row`) and asserts the whole line `request <id> is still open (<state>): factory free status --task <id>`. Traced: the mutant `open(state)` prints `()` and fails both rows. The mutant `open(cmp.Or(state, "no state row"))` prints `(no state row)` for the road row and fails it.
- finding 1 (ErrBusy point): fixed: `entry_test.go::TestStartTakesTheFreeStartLock` checks `!errors.Is(inner, local.ErrBusy)`. The row passes, so the busy error reaches `try` wrapped with `%w` (`local/store.go` ErrBusy `%w`).
- finding 2: fixed: `factory/tools/free/entry.go::otherState`, waiting branch. The slice is renamed to `nums`, so the `open` closure is no longer shadowed. This is a pure rename, with no change in behaviour.
- new logic beyond the verdict: none in product code. The diff also tightens two test rows, both siblings of the finding 1 class that the dispatch's `siblings:` line asks for. (a) `done`/`stopped` now require exactly 0 open lines. Before, `> 1` let one wrong open line pass. (b) The five-open row now asserts the three newest whole lines, newest first, followed by `2 more open requests`. Before, it only counted 3. Ordering is deterministic: `journal/commands.go::activity.newer` breaks a time tie by journal line, and each `staged` call writes a later line. The row passed 3 of 3 runs with `-count=3`.
- class completeness: walked every `strings.Count(... "is still open")` in `tools/free/*_test.go`, 4 sites (lines 89, 111, 120, 131). All of them now pair the count with a whole-line or state-word assertion. The unreadable row (line 120) asserts `is still open (could not be read)` without the door suffix. The suffix comes from the same `part_open_request` template that the other rows assert whole, so no mutant survives there. Other `strings.Count` sites in free/journal/rows count rows in files, not open lines, so they are outside this class.
- tests: one row per finding where there is a door (finding 1). Finding 2 is a rename and owes no row. Time is 0.34 s and 0.21 s per row, within the file budget.
- probe: none -- no mutation runner with `--root` exists (tool: none yet). The mutant kills above are shown by tracing.

## For the work list (not defects of this diff)

- Re-review B note A is still open: `forge/tests/test_score.py` `CTX` and FAKE's `launch: confirmed` are hand-copied factory prints that no golden checks (proposed node for N5's owner; not opened by this verdict).

## Trail

- Read: re-review B (all); the fix diff; commit messages 55c467f0, 28236038; `entry.go` 18-72; `entry_test.go` 60-146; `run_test.go::staged`; `journal/commands.go` 75-112, 195-210; grep of `strings.Count` and `ErrBusy` over the touched packages.
- `git status --porcelain` (t-10404LOQ): empty; HEAD 28236038.
- DoD `go test -count=1 ./tools/free/... ./tools/journal/... ./tools/rows/...`: `ok factory/tools/free 33.118s`, `ok factory/tools/journal 2.070s`, `ok factory/tools/rows 0.551s`.
- `go test -count=3 -run 'TestOtherRequestsNeverBlockBeyondTheTable|TestStartTakesTheFreeStartLock' -v ./tools/free/`: 3/3 PASS each.
