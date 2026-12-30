# Review: mask doors CI fix 2 (t-11111GFU, of t-11110GFU)

Head 704dc67f, base 34dbb1fb.

H3 (D26), same answers: fit -- the conditions are unchanged, `own != last` is passed as `quoted`, `default` became the last return.
the 20 rows: fit -- each expected value follows from A1 item 4 or the comment of `bare`.
nothing beyond H3: fit -- two files: the split and one test.
go-crap: fit -- `go-crap: 0 findings` on the head; siblings: none.
the 20 limit (open finding): fit_with_fixes -- F1; an exact pin costs no line.
tests: fit_with_fixes -- F1; volume 331 test lines to 331 code lines.
class completeness: fit_with_fixes -- walked by reading: 8, 16, 20, padding count, multiple of 4, both cases, path, comma, scheme word; only 20 has no exact pin.
one road, factory node, VARIETY: fit -- no name, branch, data row or role text added; behaviour is unchanged.
otherwise: fit -- tried a non-ASCII letter, an invalid byte, three fields, an empty value: answers as before.
duplication and consistency: none found: grep of `func (shaped|bare|mixed|only)(` over `factory/`: one each in this package.
code quality: none found: `shaped` is 14 lines, one switch.

verdict: fit_with_fixes
failure_class: none
blocking: 0

## Findings
F1 (not blocking, fix in this round). `factory/tools/local/store_test.go`, `TestValueLineShapes`; surface: the length limits of `shaped`. With `len(w) >= 19`, `Authorization:` LF `Basic` and 19 characters is masked against A1 item 4 (iv) (the table hides that pair on one line), and `secret_rows` stays green. By reading, no row has 20 characters, so 21 passes too. Replace

```go
		{"long with a digit after another word line", long, false, true},
		{"a dot after another word line", long + ".sig", false, true},
```
with
```go
		{"19 characters after another word line", strings.Repeat("aB3", 6) + "a", false, false},
		{"20 characters with a dot after another word line", strings.Repeat("aB3", 6) + ".s", false, true},
```
The dropped row's behaviour stays checked by the `Bearer` rows of `TestRedactTextPairs`.

replacement texts: F1 re-read, run; not re-read: none

For the coordinator: D26 says 19 rows; the head has 20.

## Spot-checks
- Differential test: the old function from 34dbb1fb beside the new one, random lines plus a grid of prefixes, endings and lengths 0 to 40, both values of `open`: 6,095,940 calls, 60,779 value lines, 0 differences.
- Probes (`mutate_once.py`, `len(w) >= 20`, controls PASS):
  - to 19, head, `TestRedactTextPairs`: `outcome: survived`
  - to 19, with F1, `TestValueLineShapes`: `outcome: killed`
  - to 21, with F1, `TestValueLineShapes`: `outcome: killed`
- With F1: both packages `ok`, `go-crap: 0 findings`, gofmt clean.

## Not checked
The coordinator's four mutants, crap4go, cognitive, staticcheck, CI.

## Trail
Read: D26; brief A1; TESTING.md item 5; `store.go` 165-330; `secret_rows_test.go` 250-335; the earlier CI-fix review. Not opened: `factory/RULES.md`, the light spec.
Run (copies `t-11111GFU-1` head, `t-11111GFU-2` with F1; Go 1.26.12):
- `git diff` of the range, and against origin/main
- `go_checks.py --root <copy> crap`, both copies
- `go test -count=1 ./tools/local ./tools/secret_rows`, both copies: `ok`
- worktree `git status --porcelain`: empty before and after
