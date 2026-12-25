reviewed:a320f834
verdict: fit_with_fixes

All five fixes are in and do what their Fix lines say. No writer of today can produce a state the two new load checks refuse. One new finding, not blocking: the F5 check now answers a plain hand edit with a move that cannot be made.

## Findings

**R1. A load refusal of a row advises a move the unreadable record blocks (the builder's sibling: a defect).** `history.go:41`, `history.go:60` and `fields.go:30` end "record a finding instead", but every write reads the record first (`storage.go::change`), so the finding is refused with the same text.
It does not need a recomputed digest: `checkItem` runs before the digest check. Probe: `state` of a factory question changed to `stale` by hand, digest left alone.
- 77dea95b: `record changed; restore the original record.yaml`
- a320f834: `record row 1: a row the factory wrote stays as written; record a finding instead`; `Add` of a finding then gives the same line.

So F5, as the first verdict asked for it, replaced a usable move with an unusable one. The older `fields.go:30` refusal already had the trait.
Surface: row rules shared by the write and the load, worded for the write. Neighbours with the same trait at load: `fields.go:34`, `173`, `194`, and the live-set refusals `history.go:82` (the F4 text) and `86`. The header refusals in `storage.go::checkHeader` name their own doors and stay.
Fix, one place for the class, `history.go::validate`: line 17 becomes `record row %d: %w; nothing can be recorded until the original record.yaml is restored`, and the error returned at lines 21-22 gets the same ending. The write refusals keep their words. Tried by overlay: the four DoD packages stay green. Before merge, not blocking.

## The five fixes

- F1: fixed -- `tool_rows_test.go:59-60`, marker beside the factory's question in tests/g1. Its mutant is killed at line 60.
- F2: fixed -- `tool_rows_test.go:29-32, 41, 46`: markers in g1 and g2, `AddTool` in g2, g1's marker stays live. Its mutant is killed at line 47. Swapping the groups changes nothing in what is held.
- F3: fixed -- `tool_rows_test.go:33-35`: `from` names SRC-1, a live data row. Its mutant is killed at line 38.
- F4: fixed -- `history.go:82`. The move works: the same group takes its other row without the marker, and another group still takes its own marker. The scope named is the scope checked; the section shows in the row id. That no test walks the move is no finding: it is an ordinary `Add`.
- F5: fixed -- `history.go:40-42` and `59-61`, one test row each; each check dropped alone is killed by its own row. Its text at load: R1.

Nothing beyond the five fixes is in the diff.

## Can a writer make a refused state: no

- `Add`: refuses a data row in a tool section and never sets `Supersedes`.
- `AddTool`: factory rows are born live, without `from`: `writerDoor` refuses one, and `primaryRef` derives one only for `expectations` and `cases`. `staleEmpty` takes only rows with an empty outcome, which a factory row cannot have.
- `Revise`: the only setter of `Supersedes`; `revision` refuses a factory row before it.
- `Stale`: refuses a factory id among its roots.
- `cascade`: follows `from` alone, so `holds` and `answers` carry nothing.
- Probe: a question that holds SRC-1, its answer, and a finding from both; SRC-1 revised, then it and its successor staled, and the superseded markers too. The finding went stale, both factory rows stayed live, the record loaded.

## Class notes

- class completeness: both withdrawal forms (stale, superseded) at both doors (write, load) are covered; R1 walks the text axis.
- tests: fit -- all five mutants killed, control green, no duplicate row. The 71 test lines against 68 of code: no row to cut, each added row is the only one that kills its mutant.
- one road: fit -- no language, project or case name.
- factory node: fit -- answers unchanged by this diff.
- otherwise: fit -- a `supersedes` naming no row falls to the old refusal.
- VARIETY: fit -- no reachable state is stopped.
- DUPLICATION AND CONSISTENCY: none found: grepped `errFactoryRow` and `.By ==` over `factory/`; four doors, one text.
- CODE QUALITY: none found: read `history.go` and `edit.go` whole.
- ratchets: no row raised in the diff; CI not read.

## Trail

- Read: dispatch, first verdict, fix diff (equal to `git diff 77dea95b a320f834`); `history.go`, `edit.go`, `fields.go`, `storage.go`, `tool_rows_test.go` whole; `TestRecordValidators`; the `questions` schema. `factory/RULES.md` and the frame plan were not opened.
- Mutants: control plus 5, by `go test -overlay` over copies as the dispatch orders, not `mutate_once.py` with its limit of 3; none invalid.
- Scripts: `/tmp/claude-0/s/647587854664/scratchpad/t-11031EEQ-1` (`run.py`, `probe_test.go`, `fix.py`).
- DoD on a320f834, worktree clean after it:

```
ok  	factory/tools/record	2.688s
ok  	factory/tools/exit_check	0.758s
ok  	factory/cmd/factory	1.749s
ok  	factory/tools/free	23.452s
exit 0
```
