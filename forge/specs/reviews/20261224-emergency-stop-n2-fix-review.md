# Re-review: emergency stop, node N2, the fix round (t-10967XKW)

Reviewed: `git diff 7b53519a..5de72940` (t-10965XKW) against `20261224-emergency-stop-n2-code-review.md`. Paths are under `factory/tools/`.

## Verdict lines

- fix diff 5de72940: fit -- all five fixes stand as their verdict lines prescribe; 0 blockers, 0 major, 0 minor
- finding 1: fixed: `free/ceiling_test.go::TestCeilingLinesThatCannotBeUsed`, row "good row first" replaces "good row last"; the mutant that survived the first review is now killed (probe 2)
- finding 2: fixed: `free/brief.go::packageTable`, text equal to the verdict's; `ceilingTable`, its comment and the imports `errors` and `os` are gone; both calls in `ceiling.go` read `packageTable(s, rows.Ceilings)`
- finding 3: fixed: `free/ceiling.go::ceilingSet`, the `linesRow` block stands just before `var rec Record`, ahead of both writes
- finding 4: fixed: `free/ceiling_test.go`, the three cuts as listed; the word list equals the verdict's. The option errors stay checked in `local/options_test.go::TestOptions` (empty value, repeated option, odd word)
- finding 5: fixed: `local/store.go::ordinaryPath`, the line equals the verdict's
- the seven callers of `freeTable`: fit -- same table, same errors (below)
- tests: fit -- the 7 added lines can fail (probe 1) and repeat no row
- lines no finding asks for: none in the product code; in the tests, the 7 lines for finding 3, which the verdict did not order. Kept: they guard the order that finding 3 fixes, and no other row does
- DUPLICATION AND CONSISTENCY: none found: grep of `freeTable(`, `packageTable(`, `ceilingTable(` over `factory/**/*.go` gives one body, seven callers of `freeTable`, two direct calls, no `ceilingTable`
- CODE QUALITY: none found: read the diff whole; no new branch, no dead code, no unread result
- one road, factory node, otherwise, VARIETY: fit -- the diff adds no name, choice or value; the first verdict's answers stand
- architecture: fit -- one opener of the package for both tables; no producer or reader removed
- ratchets, exclusions, doors: none in the diff
- class completeness: a write before a check, both roads of `ceilingSet` (project and `--task`): the moved check precedes both; the refusal text has one site
- probe: 2 runs, 2 killed

## Findings

None.

## The seven callers

`next.go`, `run.go`, `brief.go`, `onboard.go`, `ask.go`, `state.go`, `entry.go` call `freeTable(s)` unchanged. It still returns `([]rows.FreeStage, error)`; `T` is inferred from `rows.FreeStages`, so a wrong type would not compile. The body is the old one with `read(r)` in place of `rows.FreeStages(r)`: a failed open returns `nil` and the same error. `err` is still the named result (`r, err :=` in the function's own scope reuses it), so the deferred `errors.Join` still adds the close error to what the caller gets.

## The 7 test lines

They remove one line of `part_why_ceiling` in a package copy, run `--set stages=7`, and ask for an error and an empty work root. `"no step yet",` occurs once in the package data, in that row, and an ineffective replacement would give no error and fail the test. Under probe 1 the test printed the written word and `the part_why_ceiling row needs its 14 lines`, so it fails for the right cause. The rows beside it cover a refused word or option on a whole package; this one covers a good word on a damaged one. It is not weaker than they are. The `--task` road is not run; the check stands before the fork, so one road is enough.

## Probes

`forge/tools/mutate_once.py --root <scratch clone at 5de72940>`, target `ceiling.go`, clean before and after, each control green:
1. In `ceilingSet` the error check after the moved `linesRow` dropped, so the word is written before `ceilings` refuses (the old behaviour); `TestCeilingRefusedWords`: `outcome: killed`.
2. In `words`, `skipped++` followed by `delete(said, name)`; `TestCeilingLinesThatCannotBeUsed`: `good row first: 110 0`, `outcome: killed`.

## Trail

- Read: the diff whole, the first verdict whole, `ceiling.go` whole; in part `ceiling_test.go`, `ask.go::linesRow`, `local/options_test.go`, `assignments.yaml`, the seven call sites, rows 4, 6 and 9 of the spec's test table (already changed as findings 1 and 4 ask).
- Run on the clone: `go test -count=1 -run Ceiling ./tools/free`: ok. The Lead's narrow set, `go vet` and `gofmt` are taken from the dispatch, not re-run. CI was not seen.
- No CR in the diff. The worktree was clean at the start and at the end.
- The hook `foreign_write` refused my first command, which had `git checkout 5de72940` inside the scratch clone ("the main checkout stays on main"). The checkout was not needed: a clone of the worktree starts at that commit. I ran none.
- Scratch: `/tmp/claude-0/s/609051796990/scratchpad/t-10967XKW-1` and `t-10967XKW-1.py`.
