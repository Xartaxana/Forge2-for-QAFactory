reviewed:77dea95b
verdict: fit_with_fixes

The code decides all eight edges correctly. No finding blocks. Three new behaviours have no test that fails when they break (F1 to F3), one refusal gives the executor no usable move (F4), and the load accepts two states no writer can make (F5). All five are fixes before the merge of the step.

## Findings

**F1. The empty marker beside live rows is not tested (dispatch item 5 asks for it).** `tool_rows_test.go:10-21` adds a data row beside a live marker, never a marker beside live rows. Mutant `history.go:74` `had && (wasEmpty || row.Empty != "")` -> `had && wasEmpty` survives the whole package. With it, an executor's `no_questions` stands live beside the factory's open question. This is also the builder's own edge (b), so that edge has no test.
Fix: `tool_rows_test.go::TestToolRows`: after a factory question in tests/g1, `Add` of `no_questions` in tests/g1 is refused with nothing written. Tried: green on the code, red on the mutant. Before merge, not blocking.

**F2. `AddTool` leaving another group's marker live is not tested (the gap the builder names).** Mutant `edit.go:81` without `row.Group == group` survives. The code is right; a slip here would end group 1's "no questions" because group 2 asked one.
Fix: same test: markers in g1 and g2, `AddTool` in g2, g1's marker stays live. Tried: green on the code, red on the mutant. Before merge, not blocking.

**F3. The test row for `from` passes for another reason.** `tool_rows_test.go:30` uses `From: ["Q-1"]`, but Q-1 is an empty marker, and `rowIndex.ref` refuses that anyway. The mutant that drops the `from` case at `fields.go:33` survives. With that mutant and `from: SRC-1`, `Stale(SRC-1)` succeeds and leaves 0 live questions: the exact loss the rule prevents.
Fix: name a live data row in `From`. Tried: green on the code, red on the mutant. Before merge, not blocking.

**F4. The refusal at `history.go:75` gives no move beside factory rows, and overstates.** Real output: `Q-4: revise the empty outcome or stale the existing rows first; a row the factory wrote stays, so its section takes no empty outcome`. Both moves in the first half are refused there (`errFactoryRow`); the one that works, leaving the marker out, is not said. "Its section takes no empty outcome" is wider than the check, which holds for one stage and group. The clause is also printed on sections the factory never writes (`TST-2` in the mutant output).
Fix: end the text with a move and its scope, e.g. `...; if the factory wrote them, leave the empty outcome out for this stage and group`. Before merge, not blocking.

**F5. The load accepts a withdrawn factory row.** On a resealed record both of these load without an error: a factory question with `state: stale`, and a performer's `no_questions` with `supersedes: Q-1` over a factory question. No writer can make either, and the comment at `fields.go:25` says no cascade can withdraw such a row. It needs a hand edit with a recomputed digest, and the digest is not authentication, so the weight is low. The dispatch asks load refusal only for the author pair, so this is an addition to its letter.
Fix: refuse a stale factory row in `history.go::checkItem` and a `supersedes` naming a factory row in `checkLinks`, with two rows in `TestRecordValidators`. Before merge, not blocking.

## Edges

1. `AddTool` writes only tool sections: fit. Held (mutant 1 killed).
2. Author pair, one rule at write and load: fit. Held (2a to 2d killed). Both half pairs and a factory marker are refused at load.
3. Admitted at every stage, group on a grouped stage: fit. Held (3 killed). Probe: `exits` taken at all five ungrouped stages; a group on `report` refused.
4. `Stale` and `Revise` refuse a factory row: fit. Held (4a, 4b killed). Load side: F5.
5. The marker goes stale in the same step: fit. Held for its presence and stage (5a, 5b killed); its group is not held (F2).
6. Key by stage, group and section: fit. Held (6a, 6b killed); marker beside rows is not held (F1).
7. An executor's own row is refused through `Add`: fit. Held (2c killed, `TestWriterColumn`).
8. An empty list is refused: fit. Held by the existing `TestProtectedBatch` (8 killed); probe with `options: []` through `AddTool` refused.

## The builder's own edges

- (a) `AddTool` refuses `from`: right and safe. The F3 run shows the loss it prevents. The design's `mirror` names other rows by `holds` and `answers`, so it loses nothing. Test: F3.
- (b) Performer's marker beside factory rows refused: right decision. Text: F4. Test: F1.

## Seam and class notes

- old record: fit -- a record written by the code of e2baf26b (4 rows: a stale marker, a grouped marker, data rows) loads and takes a new row. The new key only admits more.
- class completeness: siblings Add, Revise, Stale and the load walked. `exit_check/predicates.go::leavesFilled` already filters by stage and group. `trace.go` prints a revise/stale advice, but `gap` returns nothing for `questions` and `exits`, so it never reaches a factory row.
- tests: fit_with_fixes -- F1 to F3; expected values come from S2 N2; no duplicate row; the builder's red line is a real refusal, not an import error.
- one road: fit -- `append` stays the one writer; sections come from the schema's `writer` column; no language, project or case name.
- factory node: fit -- `project differs:` and `free agent:` are answered in the dispatch; package-internal and bound to no harness. Probe: a question with an unlisted `form` is kept.
- otherwise: fit -- section not marked: refused; unknown pair: refused naming the row; unknown `form`: kept.
- VARIETY: fit -- no stage requires `questions` or `exits`, so no refusal here stops a stage.
- architecture: fit -- producer `AddTool`, reader the load, walked both ways. No production caller yet: known, no finding.
- DUPLICATION AND CONSISTENCY: none found: grepped `liveSet`, `[2]string`, `.Empty`, `obtained_by` and `local:performer` over `factory/`; no second marker key and no second author pair outside `tools/record`.
- CODE QUALITY: none found: longest function in the three files is 25 lines; no dead branch.
- ratchets: no row raised in the diff. CI not read: the branch is not pushed.
- similar / friction: `similar:` matches the diff; the digest carries no `friction:` line.

## Trail

- Read: both dispatches, the report, the diff; `edit.go`, `fields.go`, `history.go`, `story.go` whole; `storage.go` from line 50; `record_cli.go` to line 150; `predicates.go`, `trace.go` in part; the schema, stages and empty outcomes; S2 node N2; seams R6, Q4, Q9, Q20 and section 4; `factory/RULES.md` with long lines cut at 1,500 characters. The frame plan was not opened.
- Mutants: 16 plus an unmutated control (green), by `go test -overlay` over copies as the dispatch orders, instead of `mutate_once.py` and its limit of 3. 13 killed, 3 survived (F1 to F3), none invalid. The three fix rows ran green on the control, and each failed on its own mutant.
- Scripts and copies: `/tmp/claude-0/s/647587854664/scratchpad/t-11022EEQ-1` (`mut.py`, `probe_test.go`, `old_test.go`, `fix_test.go`).
- DoD, last run, on 77dea95b, worktree clean after it:

```
ok  	factory/tools/record	2.080s
ok  	factory/tools/exit_check	0.729s
ok  	factory/cmd/factory	1.299s
ok  	factory/tools/free	16.391s
exit 0
```
