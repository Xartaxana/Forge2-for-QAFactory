# Review: mask doors CI fix (t-11109GFU, of t-11108GFU)

Head f0bf4407, base a6859cce.

H2 (D25): fit -- the literal's body stands byte for byte in `lineEndFolder` (145 bytes, `cmp` equal); `toLF` has the same value.
nothing beyond H2: fit -- one file, +3 -2, all in the `toLF` declaration.
crap4go: fit -- `crap4go: 0 findings` on f0bf4407, my run.
class completeness: fit -- syntax-tree scan of 69 non-test Go files in `factory/`: 0 package-level function literals, nested ones included; control: the base `store.go` gives 131:12.
tests: fit -- no new behaviour, no new test owed; an existing test guards the fold (probe).
one road, factory node, VARIETY, otherwise: fit -- no choice, branch, text or data row added.
duplication and consistency: none found: `lineEnds|toLF|lineEndFolder` over `factory/` shows one builder, one list.
code quality: none found: 7-line function, one loop, no CRLF in the file.

verdict: fit
failure_class: none
blocking: 0

## Findings
None. replacement texts: none

## Spot-checks
- Value: on my copy a temporary test compared `toLF` with the old literal: each of the 9 runes of `lineEnds` and CR LF gives one LF; every code point between two letters, every 3-rune string over `lineEnds`, LF, `a`, `b`, and invalid bytes give equal output. PASS.
- Probe (`mutate_once.py --root <copy>`, `store.go`, `string(r), "\n"` to `string(r), " "`, `TestCheckJudgesModelView`): control PASS; mutant FAIL (`CR accepted`, `LS accepted`, `VT accepted`); `outcome: killed`; status clean after.

## Not checked
- CI job `go-crap` (`go_checks.py crap`) was not run here; its CI result on this head is still to be read. The literal it named is gone.

## Trail
Read: decisions file, D25; `store.go` 95-175; the commit message; `forge/ci-jobs.json` go rows. Not opened: `factory/RULES.md` and the light factory spec (no rule or design text is touched).
Run (copy: scratchpad `t-11109GFU-1/tree`, a clone at f0bf4407; Go 1.26.12):
- `git diff a6859cce..f0bf4407`
- `python -B forge/tools/go_checks.py crap4go` in the worktree, without GOTOOLCHAIN: `crap4go: 0 findings`
- `go run main.go ../tree/factory`: `files 69 package-level literals 0`; on the base file: `store.go:131:12`, 1
- `go test -count=1 ./tools/local ./tools/secret_rows`: `ok factory/tools/local`, `ok factory/tools/secret_rows`
- the comparison test and the probe above
- `git status --porcelain` in the worktree: empty before and after
