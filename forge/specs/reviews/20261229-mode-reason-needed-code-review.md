mode-reason-needed diff ae8508cf7..5bcfa56e7: fit_with_fixes -- the rule holds on the main road; an unchanged mode is refused with a false sentence, and one road leaves the old reason under a new mode

## Findings (fix before merge; none blocks; one patch, `factory/tools/record/fields.go`)

1. **Restated mode refused** (`reasoned`, line 108). `{"level":"narrow","mode":"auto"}` on an `auto` check -> "mode changed", which is false. The spec refuses a revise that changes `mode`; "another field needs nothing". It costs a call.
2. **Old reason under a new mode, through `not_checked`** (same line). CHK `auto` with a reason; revise `{"not_checked":"no time","mode":"person"}`, then `{"not_checked":null}` -> a live `person` check with the `auto` reason. Rare.

Patch, in `judge`:
```go
	def, was := d.table.Sections[row.section], row.Fields["mode"]
	...
	if err := cmp.Or(needs(def, row), reasoned(was, *row, changed), d.tied(*row, changed)); err != nil {
```
```go
func reasoned(was any, row Item, changed map[string]any) error {
	if row.section == "checks" && changed["mode"] != nil && row.Fields["mode"] != was && row.Fields["mode_why"] != nil && changed["mode_why"] == nil {
```
Test, `TestTiedAndBlocked`: after line 439 `refused(t, revise("CHK-2", f{"mode": "manual", "not_checked": "."}), "mode_why: mode changed")`; in the next loop `f{"level": "narrow", "mode": "auto"}`.

## Edges, run

- `mode_why`, then `mode`, in two calls: second refused; in one call they pass. Two patches of one row in a batch: refused.
- To `not_checked` and back: passes; with another mode the reason is asked.
- Blank: "an empty text"; null: the `needs` list.
- Old check: read and traced; a requirement-only revise gets the `needs` list, which names `mode_why` among six (accepted at the plan gate); with it, passes.

## Lines

requirements and edges (Q1): fit_with_fixes -- 1, 2
silent points (Q2): fit_with_fixes -- 1 was the builder's choice
seams (Q3): fit
class (Q4): fit_with_fixes -- 2
tests (Q5): fit -- both mutants killed; 3 new lines; no row for an old record (I ran it)
duplication and consistency (Q6): none found: grepped `mode_why`, `changed["`, `.Needs`
code quality (Q7): fit
hygiene (Q8): fit -- no CR in the diff
ratchets (Q9): none raised; CI not seen
architecture (Q10): fit -- `judge` is the one place
VARIETY: fit -- unknown mode passes with any reason
judgment in code (Q11): fit -- presence only
one road (Q12): fit
factory node: fit -- all three answers in the spec
otherwise: fit -- mode "pair session" with a reason passes
docs: fit -- the sentence is true
staticcheck: not attached (the Lead's)
class completeness: restated, null, blank, split calls, batch, `not_checked` both ways, old row

## Siblings: briefs and pages

Planner's asks the reason; second reader's now does at a flip; the tester's, the send-back's and the answers' add or revise checks without naming it, but the form (tester) or the refusal does. `automate.md` is copied into every record folder (`record.go`), so `says` holds.

## tools/free tests that would fail

None, by reading. Every check row with a `mode` has `mode_why` (back 60, stop 229 and 242, story_gate 42 and 328, story_walk 113); no revise there touches `mode`. With the patch: the same.

probe: `mutate_once.py`, own copy, control green: `changed["mode"] != nil` to `false` -> killed (record_test 439); `not_checked` guard dropped -> killed (449); restored by hash
replacement texts: 1, 2 re-read and run: ./tools/record ok 15.9s; inputs: add, restated, changed, `not_checked` both ways, old row; the first new row is red on the built code

## Trail

Read: spec, plan review, report, diff, fields.go, edit.go, storage.go, story_gate.go, the story briefs, automate.md, the free tests above.
Run: `go test -count=1 -p 2 ./tools/record` -> `ok factory/tools/record 15.020s` as built; edge test in the copy, old schema from ae8508cf7.
Not run: ./tools/free, ci.py (dispatch).
