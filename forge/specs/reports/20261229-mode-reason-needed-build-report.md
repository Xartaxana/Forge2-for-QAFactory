# Build report: a check says why it is automated, walked or left to a person (t-11626CWD, L-744CWD)

dispatch check: clean
1. Claims hold: `needs` of `checks` and `mode_why` outside it (schema); `fields.go::needs` knows no field by name; only
   `judge` calls `needs` and `tied`, only `Add` and `Revise` call `judge` (grep `\.judge(|\.Needs\b|\.tied(`).
2. Fit. Edge the spec is silent on: a revise that restates the same `mode` with no `mode_why` is refused, as a restated
   `then` is asked for `proves` (same file, same reader); taken that way.
3. Outside owns: none.
4. Mechanism: the dispatch's line is not printed. `mechanism_paths` lists `factory/data/assignments.yaml` and
   `factory/data/record-schema.yaml` (MECH), in this commit: main only by the Lead's merge after the critic.

## Plan items
- DONE: `needs` takes `mode_why`; `says` of the field (factory/data/record-schema.yaml).
- DONE: a revise of `mode` without its reason is refused (factory/tools/record/fields.go::reasoned).
- DONE: the second reader's brief (factory/data/assignments.yaml); one sentence in factory/docs/story.md.
- DONE: test rows (factory/tools/record/record_test.go); `mode_why` in the check rows of the Go tests.

## Deviation
The refusal stands in its own `reasoned`, in the same chain of `judge`, not inside `tied`: inside, `tied` was
cyclomatic 18 > 15 (measured by go_checks cyclomatic). Code is 8 nonblank lines added, 1 removed, against estimate 4.

## Verification (after the last edit)
- `go test -count=1 -p 2 ./tools/record ./tools/rows ./tools/pages_check`: record ok 10.4s, rows ok, pages_check ok.
- `go vet -p 2 ./tools/record ./tools/free`: rc 0 (the free tests compile).
- `go_checks.py cyclomatic`: 0 findings. `universality.py`: rc 0. `gofmt -l factory/tools factory/cmd`: empty.
- Red before the code: `TestTiedAndBlocked` failed at the row without `mode_why` (got the `proves` refusal).
- golden.json unchanged: ./tools/rows passed with it.

NOT run by me (the Lead's, after the measured story): `go test ./tools/free`, `./cmd/factory`, `ci.py --local`,
go_checks cognitive, errcheck, staticcheck (the builder's ROLES line; the dispatch hands it to you), clone, dead.

## Places that add a check by hand (search: `"mode"`, `draft("checks"`, `row("checks"`, `recOf(` over test files)
Given `mode_why`: record_test.go (the `story` fixture, the `check` helper of TestTiedAndBlocked); trace_test.go
(`check` helper); free/back_test.go (`ends`); free/stop_test.go (two: part E1, TestPlannedTestsAreCounted);
free/story_gate_test.go (`check` of `telling`, TestBlockedGate); free/story_walk_test.go (the walk's `recOf`).
Not given: every `row("checks", ...not_checked...)` and story_gate_test.go `draft("checks", ... "not_checked")` (none
needed); `"checks"` in ask, gates, save, next, brief, run, state, dashboard and pages_check tests are plan forms,
folders or predicates, not record rows.
Revises of a check there change `level`, `risk`, `then`, `what`, `proves` or `requirements`, not `mode`, and each revised
check comes from a row above that now has its reason (stop_test `CHK-1`, story_gate_test `CHK-1`).

## Counts
Code (factory/tools and cmd, non-test, from the merge base): 8 nonblank added, 1 removed. estimate: 4 (tests ~3).
Test lines added: 3 new; other changed test lines are reworded in place.

## otherwise
- `mode` of an unknown word -> any reason passes, as before.
- A `not_checked` row, with or without `mode` -> no reason asked.

## Invariants (factory/RULES.md, by heading)
- Refusals and doors: the refusal names the field and what to write beside it; any text passes, no dead end.
- Contracts between code and roles: the field is written by `record add/revise`, which the writing roles hold.
- Universality: no list of values read; the reason is free text in the project's language.
- Continuity between stages: old rows are read as they are (`Load` calls no `needs`); a later revise of one meets the
  reason in the same call. Deviation from "a story in flight is never refused" as the spec states it.
- One action, one way: one place judges a row (`judge`). Writing factory code: standard library only.
- Changing the factory: producer (brief, `says`) and reader (`judge`) in one commit.
- Not touched: Minimal code, Text shown to a person, Identity and evidence, Delivery, Measurement.

carry: L-744CWD -- none
similar: `grep -rnE 'changed\["' factory/tools --include=*.go` -> fields.go only (`runs.output`, `reasoned`, `tied`
twice); each: differs (`then`/`proves` is the sibling of this shape and is already in `tied`). `results.why`,
`checks.risk`: dropped by the Lead (non-goals).
friction: `factory record add`/`revise`: a check with no reason is now one more refusal; live run not measured: the
machine is timed by a measured story.
Read beyond given: fields.go, edit.go, the record and free tests, assignments.yaml, TESTING.md, project.json.
Left running: nothing.
