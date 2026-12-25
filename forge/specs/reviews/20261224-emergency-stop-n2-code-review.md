# Code review: emergency stop, node N2, dispatches Y and Z1 (t-10966XKW)

Reviewed: 0d6c2fbc (Y, t-10963XKW) and 7b53519a (Z1, t-10965XKW) at f8465703. Spec: `forge/specs/20261224-emergency-stop-spec-r4-n23.md` ("the spec"). Paths without a root are under `factory/tools/`.

## Verdict lines

- node N2, both commits: fit_with_fixes -- 0 blockers, 1 major, 4 minor; the behaviour is right, the fixes are one test gap, one duplicate, one order, one refusal text and test cuts
- Y, `rows` and `opened` and the data: fit -- every item as written
- Z1, `free/ceiling.go` and its row: fit_with_fixes -- findings 1 to 5
- 1, fail-safe direction: fit -- no bytes found that lower or lift a ceiling, lose a good word or go unsaid; no bad package row reads as "no ceiling"
- 2, `ceilingWord` and `ceilingSet`: fit -- the pair `ParseUint`, `CeilingNumber` accepts exactly the spec's set
- 3, order in `ceilingSet` with and without `--task`: fit_with_fixes -- a word can be kept and an error printed (finding 3)
- 4, audit: fit_with_fixes -- net 8 nonblank code lines and 17 test lines can go; the rest is the behaviour the spec asks for
- 5, names for Z2: fit -- all as the spec fixes them
- 6, texts: fit -- compared by script: `text` and all 14 lines equal, name in `amend-rows.txt`, `Usage` as written
- 7, CI-only checks: fit -- run here, no hit from this node
- 8, silent choices, `otherwise`, FACTORY.md: fit -- all the safe way
- tests: fit_with_fixes -- findings 1 and 4
- one road: fit -- no language, harness, project or case is named; `universality.py` under python3.12 printed no finding, and no `default:` row for these files
- factory node: fit -- `project differs:`, `free agent:` and the harness answer stand in the spec's `otherwise` section; the package number is a default and the person's word replaces it
- otherwise: fit -- cases tried: a line of another kind, a wrong-case key, `"Default"`, a nested object, JSON `null` (each counted, holds nothing, said); unit `days` (package defect); a folder as the file (refused, finding 5); an unknown counter word (accepted by `Ceilings`, as the spec leaves it to N3)
- VARIETY: fit -- no axis value is read
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- `ceilingTable` copies `freeTable` (finding 2)
- CODE QUALITY: fit -- longest function 40 lines, highest cognitive complexity 10 of 15, no dead branch, every result read
- architecture: fit -- one decode (`freeData`), one range check (`CeilingNumber`), one line walk (`opened.Lines`), one row writer (`appendRow`); each has a producer and a reader
- ratchets, exclusions, `remains:` doors: none added or raised in the diff
- class completeness: walked magnitude, sign, fraction, type, nesting, encoding, torn, empty, over the bound and folder, in both places a word lives; the neighbour is `opened.go::Add` (finding 5 fixes both at the survivor)
- probe: 3 runs -- 2 killed, 1 survived (finding 1)

## Findings

All five go into this node's fix round, before Z2 starts. "Logic" = a new function, branch, state or write path.

**1. Major, fix before merge. `free/ceiling_test.go::TestCeilingLinesThatCannotBeUsed`: no row holds the good word when the unreadable line comes after it.** Probe 2 made an unusable line delete the word for that name (`skipped++` followed by `delete(said, name)`), and the test stayed green. The input is a good `50`, then `"max":0`; the mutant gives 110, so a typo lifts the person's ceiling. The code today is right (scratch run below). The spec's row 6 ordered "then a good row", the weaker order.
Fix, one line replaced:
```go
		{"good row first", good + "\n" + bad, 50, ceilingProject, eight},
```
in place of `{"good row last", bad + good, 50, ceilingProject, eight},`. In the spec's row 6 write "a good row, then a torn line, ...". Logic: no.

**2. Minor, fix before merge. `free/ceiling.go::ceilingTable` is `free/brief.go::freeTable` with one word changed.** `dupl` at threshold 40 names the pair (`brief.go:293-300`, `ceiling.go:46-53`); the clone gate at 100 does not. The fix dispatch must own `free/brief.go`.
Fix, in `brief.go`:
```go
func freeTable(s local.Store) ([]rows.FreeStage, error) { return packageTable(s, rows.FreeStages) }

// packageTable opens the package for one reader of its data.
func packageTable[T any](s local.Store, read func(*os.Root) ([]T, error)) (table []T, err error) {
	r, err := os.OpenRoot(s.Package)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	return read(r)
}
```
In `ceiling.go` delete `ceilingTable` with its comment and the imports `errors` and `os`; both calls become `packageTable(s, rows.Ceilings)`. Net -8 nonblank lines. Logic: one function replaces another and the count of functions stays; the Lead rules whether that is inside the border.

**3. Minor, fix before merge. `free/ceiling.go::ceilingSet`: the word is written before the text row is checked.** With `part_why_ceiling` one line short, `--set stages=7` wrote the line to `ceilings.jsonl`, then printed only `assignments.yaml (C3-2): the part_why_ceiling row needs its 14 lines`. The person reads a failure while 7 holds. It needs a damaged package, hence minor.
Fix: move the block
```go
	text, err := linesRow(items, "part_why_ceiling", ceilingLines)
	if err != nil {
		return err
	}
```
from after the call of `ceilings` to just before `var rec Record`. Then `ceilings` cannot fail on that row, because `items` is the same slice. Net 0 lines. Logic: no.
Left as is after the write: the second `readRows` can fail only when this row takes the record over 1 MiB, which any `appendRow` can do; `m.fill` only on a package line with a foreign slot; the print only on a closed output.

**4. Minor, fix before merge. Test rows that repeat another, weakest first.** Together -17 nonblank lines. Logic: no.
- `TestCeilingRecordRowsAreNotWords`, whole (8 lines): a request always has a `start` row, and `TestCeilingWordOrder` compares the whole print. Probe 1, which gives `words` every row, is killed there. In the spec write row 9 as "merged into row 2".
- `TestCeilingRefusedWords`, the map `cases` and its loop (10 lines become 2). The empty value, the repeated flag and the stray word are rows of `local/options_test.go::TestOptions`. In place of the loop:
```go
	refused(unknown, []string{"--set", "nope=5"})
	refused("a required flag is missing: --set;", nil)
```
- The same test, the words `stages= 5`, `stages="5"`, `stages={"max":5}`, `stages=$(x)` and the full-width digit: the same `ParseUint` error as `stages=ten`. The list becomes `"stages", "stages=", "stages=0", "stages=-1", "stages=+5", "stages=1.5", "stages=ten", "stages=1000000001", "stages=18446744073709551616"` (-1 line).

**5. Minor, fix before merge. `local/store.go::ordinaryPath`: the refusal does not say which path.** With a folder in place of `ceilings.jsonl`, `free ceiling --set stages=7` answers `work path requires ordinary directories and a regular file`: no name, so no move for the person. `opened.go::Add` has the same hole; the fix at the survivor covers both.
Fix, one line replaced, `local/store.go` added to the owns:
```go
			return fmt.Errorf("work path %q requires ordinary directories and a regular file", strings.Join(parts[:i+1], "/"))
```
A grep of the sentence over `factory` and `forge` (specs and archive left out) finds this line alone, so no test pins it. Logic: no.

## The audit in full

Z1 adds 217 nonblank lines in `ceiling.go`: 17 of comment, 200 of code, about 15 of them package and imports. The estimate of 95 was too low, not the code twice too long: it covers two write roads, four refusals, two notes and two places a word is read from. After the cuts `ceiling.go` holds 206, its test 135. Expect the same of N3's estimate of 163.

Looked at and kept:
- `ceilingTable` called twice: `ceilingSet` checks the name before the write, `ceilings` has the signature the spec fixed and reads for itself.
- `linesRow` twice: after finding 3 the first call is the check before the write.
- `lookup` then `readRows`: the same pair stands in `status`, `resume`, `next` and `ask`; a helper would be a new function. The second `readRows` in `keepForRequest` is needed: `words` takes numbers as JSON gives them (`float64`), and the row in memory holds an `int`.
- `isCeiling`: two callers, one rule. `amount`, `projectWords`, `keepForProject`: one job each; Z2 needs `amount`.
- Y: `read`, `whole`, `freeFile`, `freeData` and the split of `Lines` are the spec's items 1 and 4. No cut; the rows of `TestCeilings` are one literal each and follow tests 5, 11, 12 and 14.

## Answers with their evidence

**1.** Scratch test, not kept: 21 unusable lines, each before and after a good `50` in the project file (torn, `null`, `[]`, `5`, NUL bytes, `0`, `-3`, `1.5`, `1000000001`, `1e400`, `"9"`, `true`, a list, an object, `"Default"`, a list as the name, `Stages`, another kind, `KIND`, `MAX`, two objects on one line). All 42 gave 50, the project's word, one counted line. Eight bad rows after a good one in a request gave 50, the request's word, one note. Over the bound: the default holds and the cause is printed, also by the `--set` that follows; a folder reads the same way. After a torn tail `--set` starts a new line, and the new word holds. A torn line in a request's own record is refused whole by `readRows`, as before this node.
Package: `max` absent, `null`, 0, negative, a string, a fraction, too large; a repeated name; `gap_max` absent or 0 on a seconds row, present on a count row; no list: all refused by `Ceilings`, which `ceilings` returns as an error. Repeated JSON keys are refused by `local.DecodeJSON`.

**2.** `ParseUint` in base 10 takes digits alone (no sign, space, underscore or full-width digit); leading zeros pass, and `007` is 7. `float64(n)` is exact up to 2^53, far above the largest allowed number, and above that it still exceeds it, so rounding never brings a value into the range. A range error is caught by `err`. Ended and runner-led requests: refused, the record's bytes unchanged (test 7 of the spec).

**5.** `Ceilings(*os.Root) ([]Ceiling, error)`, `Ceiling{Name, Counter, Label, Unit string; Max, GapMax int}`, `CeilingNumber(any) (int, bool)`, `CeilingMax`, `Lines(s, name, take)`, `ceilingSet`, `words(rs, table) (said, skipped)`, `ceilings(s, items, rec, rs) (list, notes, err)`, `held{rows.Ceiling; whose int}`: equal to the spec's text.

**7.** On a scratch copy, versions of `forge/tools/go_checks.py`: `gocognit` over 15: none (`ceilings` 10, `FreeStages` 10, `ceilingSet` 9, `ceilingOf` 8); `errcheck -blank` and `staticcheck` on `free`, `rows`, `opened`: none; `deadcode -test ./cmd/factory`: only `testpkg/copy.go::Profile`, which `go_checks.py` exempts. Nothing of this node is dead until Z2. The crap ratchet and the whole package `free` were not run: CI.

**8.** `gap_max: null` reads as absent, so a seconds row is refused and a count row is lawful. `gap_max` above `max` lets one gap stop a request, which a person's low number does too. A wrong type outside `max` and `gap_max` fails the whole file: a package defect is said, never a missing ceiling. Digits for an unknown unit cannot be reached. A foreign line in `ceilings.jsonl` is counted, as item 5 of the spec says. The two rows of `forge/FACTORY.md` equal the spec's; "stops and asks you" comes true with Z2, by fork F6.

## Probes

`python3 -B forge/tools/mutate_once.py --root <scratch clone of f8465703>`, clean before and after, each control green:
1. `ceiling.go`: `words(kindRows(rs, ceilingKind), table)` to `words(rs, table)`; `TestCeilingWordOrder`: control pass, `outcome: killed`.
2. `ceiling.go`: `skipped++` to `skipped++` and `delete(said, name)`; `TestCeilingLinesThatCannotBeUsed`: control pass, `outcome: survived`.
3. `free_stages.go`: `if len(file.Ceilings) == 0 {` to `if false {`; `TestCeilings`: control pass, `outcome: killed`.

## Trail

- Read whole: both diffs, `free/ceiling.go`, `ceiling_test.go`, `readonly.go`, `local/options.go`, `options_test.go`, the spec, the plan review, `factory/RULES.md`; the frame spec sections 1, 2, 9, 10, 11. In part: `free/state.go`, `free.go`, `brief.go`, `entry.go`, `run_test.go`, `opened.go`, `local/store.go`, `json.go`, `journal.go`, `project_test.go`, `go_checks.py`, `mutate_once.py`.
- Narrow set on the clone: `ok` for `free`, `rows`, `opened`.
- Findings 1 to 5 applied as written on a second clone: `go vet`, `gofmt`, `errcheck`, `staticcheck` clean, `go test -run 'Ceiling|PartRows|Stage|Table|Brief|Walk' ./tools/free ./tools/rows` ok, narrow sets of `local` and `opened` ok, `dupl` at 40 no longer names `ceiling.go`; `ceiling.go` +6 -18, `brief.go` +5 -2, the test +4 -22 (blank lines counted).
- The stop flag refuses `free ceiling`: `readonly.go::ReadOnly` lets `status` alone through; the walk's row is Z2's.
- No CR in either diff. The worktree was clean at the start and at the end.
- Not seen: the full text of Z1's pass of `factory/RULES.md`, quoted to me only in part. Sampled: "similar" (finding 2 answers `freeTable`; `Lines`, `linesRow`, `appendRow` are reused as claimed).
- Scratch: `scratchpad/t-10966XKW-1`, `-2`, `-bin`.
