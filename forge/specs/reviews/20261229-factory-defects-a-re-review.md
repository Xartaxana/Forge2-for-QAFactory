# Re-review: factory defects, part A (t-11607CWD, critic, 29.12.2026)

part A fixes (`a3ee323ec..f40c0fc6b`): fit_with_fixes -- F1 to F6 are applied; the first review's text left two gaps (R1, R2), both before merge.

F1: fixed inside one line, else R1. F2: fixed, but R2. F3, F4, F6: fixed (read). F5: fixed (probe).

## Findings

**R1** (`factory/tools/free/next.go:395-398`). `Check` also joins a name with the value on the next line; the search does not.
- `password:`, next line a value: no line named.
- The same, then `Reset password: https://...` on line 4: "first at line 4".
- A secret on line 1, a bad byte on line 3: "expected UTF-8 ... (first at line 1)".

Replacement for `at` and its `if` (import `sort`; `%w%s;` becomes `%w (first at line %d);`):

```go
		lines := strings.Split(text, "\n")
		at := 1 + sort.Search(len(lines), func(i int) bool { // a value may stand on the line after its name
			e := s.Check(strings.Join(lines[:i+1], "\n"))
			return e != nil && e.Error() == err.Error()
		})
```
Price: 14 s on a 1 MiB reply.

**R2** (same refusal). "must first stand where the project keeps such values" names no actor: at night a leading agent may write the password there itself. Replace `must first stand where the project keeps such values, and the words name that place;` with `must first be put where the project keeps such values, by the person or with their word, and the words name that place; with nobody to ask, the words say that the value is not there;`

## Edges and class

CRLF: right line. Innocent first, secret later: each round names the next. The AWS secret key variable's bare name is refused; plain words pass.
Siblings: `ask` refuses nothing; `collect words` masks; `start` (`free.go:98`) refuses the same innocent words with no line, outside N1: proposed node, owner the Lead.
class completeness: line ends, two lines, order, encoding, zero-width, size; the doors above.
DUPLICATION AND CONSISTENCY: none found (grep `s.Check(`). CODE QUALITY: none beyond R1.
Tests: hold; the stub redactor cannot reach R1's two-line case.
replacement texts: R1, R2 re-read; not re-read: none. By `-overlay`, shipped table, 22 inputs: R1's cases name the right line, the rest unchanged.

## Trail

Control, three tests: ok, 11.633s. `mutate_once.py --root`: line number off by one: `outcome: killed`; marker branch, no end: `outcome: killed`. With R1 and R2, two reply tests: ok, 29.586s. Tree clean.
