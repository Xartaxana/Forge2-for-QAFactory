# t-10914IMT builder report: the run metrics of the Testing page (L-626IMT)

Commit 2c529803 on w/t-10914IMT, not pushed. Card DONE, except the spec's live run on MyBooks (NOT DONE, not in this dispatch).

## dispatch check
1. Claims. `percent` rounding: holds. mechanisms.json holds bytes and rows of assignments.yaml: holds. One reader of stages.jsonl (`journal.StageRows`, limit `journal.MaxRecord`): holds. `%(language)s` slot: holds. `go test ./tools/free` about 95 s: 147 s here.
2. Parts: **conflict** -- the free_check row says "You write nothing outside `%(task)s/checks/` but the file of a question", while R1 has the checker add to `%(task)s/runs.jsonl`. I did not stop: part_runs itself says "this file is yours to add to also where you are told to write only in a folder of your own"; the checker's sentence is unchanged. Lead to confirm.
3. Outside owns: none.
4. Mechanism: the dispatch's line was not printed. Touched, in 2c529803: factory/data/assignments.yaml, factory/data/dashboard.yaml, forge/mechanisms.json.

## What changed
- `part_runs` row; `%(runs)s` after `%(language)s` in free_execute, free_check, free_final. brief.go fills the slot for a row that names it.
- testing.go: `runRates` reads runs.jsonl (`ReadBounded`, `MaxRecord`), shows none of its text. Card order: First-attempt, Current, Duplicate, Flaky.
- Labels, golden.json, amend-rows.txt, the testing_test.go table, mechanisms.json (54 rows, 61195 bytes).

## Deviations and open points
- `by` is filled with the stage id, not `<your stage>`. Added: "`both` is [] when there is no such test".
- A line whose `both` is null or absent does not count for Flaky (unknown is not none).
- A "not recorded" card does not say how many launches were not counted.
- Open: Flaky can pass 100 % if `both` names more tests than sum(first); the spec gives no rule.

## Lines
Go without tests: +75 nonblank, -4; estimate 60, **15 over**. Tests +39.
`git diff -U0 -- 'factory/tools/*.go' ':!*_test.go' | grep '^+[^+]' | grep -vc '^+\s*$'` (and `^-` for removed).

## Witness
Red before code: `TestTestingRunMetrics` FAIL; `TestFragmentSlotsEqualGolden`: `unfilled slots [runs]`.
After the last edit: gofmt and vet silent; dashboard, rows, cmd/factory ok; `ok factory/tools/free 146.773s`; cognitive, errcheck, dead, clone 0 findings; size_ratchet exit 0; universality exit 0 (its `default:` lines are in rows I did not edit).

## Least refuting check, and unproven
Put a two-line runs.jsonl into a request and build the page: the three cards must match R2. Unproven: that agents write the lines, and truthfully (no live run); a first line with a UTF-8 BOM would count as not counted (not tried).

## RULES
Invariants: one reader and `percent`/`why` reused; unknown is never 0; producer and reader in one commit. project differs: n/a, package-internal file. free agent: not worse, one line per launch; no gate.

similar: `grep -rnE "Split(Seq)?\(string\(|bufio.NewScanner" factory/tools --include=*.go` (control: finds StageRows) -> price.go, account.go, journal.go x2, testing.go; each: differs: `StageRows` stops at the first bad line, `parseLines` reads typed journal events, the others are not JSON lines. `percent`, `why`, `journal.Count`: reused. `addOnce` for unique names: differs: quadratic on a 1 MiB file.
friction: n/a -- no tool a role calls
carry: L-626IMT -> skipped as the dispatch says
Beyond given: testing_test.go, free/brief_test.go, free-stages.yaml, journal.go.
