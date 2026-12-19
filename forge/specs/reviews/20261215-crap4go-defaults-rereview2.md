# Re-review 2: crap4go defaults, fixes F5 and F6 (t-10317PGG)

Tree /home/user/wt/t-10313PGG, head 2b922426, diff 78913c7f..2b922426 (2 commits, main.go 1+/1-, main_test.go 17+/5-).

## Verdict lines

- overall: fit -- 0 blocking findings; F5 and F6 fixed; no new finding
- F5: fixed -- TestDefaultsFlag reads the crap line's whole tail and wants ` defaults <n> crap4go-crap <c+n>`. The mutant in judgeFile at main.go:352, `crapSuffix(fn, hit, all)` -> `defaultsSuffix(fn)`, run on a byte copy, is killed by an assertion at main_test.go:221, not by a compile error (T2)
- F6: fixed -- main.go:406 usage now reads "append the default-clause count, and crap4go's CRAP at c+n on crap lines, to each finding line". This matches crapSuffix (main.go:173-177) and defaultsSuffix on the cyclomatic line (main.go:349)
- edge "the diff adds no code logic": holds. The only change to main.go is the flag's usage string. The test gains a third table column and one tail assertion
- Q5 tests: fit. The row is the existing door table, not a new file, a new world or a duplicate row. The expected values come from score(c, 1, 1) = c^2*0^3 + c = c at 1/1 coverage, with c = gocyclo c + defaults n: 2+1=3 for the three default cases, 1+1=2 for the nested literal (its switch has only a default), 2+0=2 for the no-default case. The killed mutant prints `crap 2 ... defaults 1` against the expected `... crap4go-crap 3`, which confirms the first row's arithmetic
- DUPLICATION AND CONSISTENCY: none found. Grepped `-defaults|showDefaults` over forge/tools and forge/tests (positive control: the hits at go_checks.py:233 and main.go:406). No second description of the flag is left stale. The comment at main.go:44 states why the flag exists, not what it prints, so it makes no false claim
- CODE QUALITY: none found. The tail loop is 5 lines at depth 2 inside the existing table loop. An empty crapLine fails HasSuffix, so a missing crap line goes red, never silently green
- hygiene: no CRLF in the diff or the base main.go (count 0, 0). The diff adds no non-ASCII line (grep rc 1). The one non-ASCII line in main.go predates the base (1 at 78913c7f). The commit messages have no non-ASCII (rc 1; positive control `é` hits 1)
- class completeness: siblings none, per the dispatch. Neighbours walked: the cyclomatic line keeps defaultsSuffix only, which is correct because crap4go's CRAP is not a cyclomatic figure. The usage text and the doc comment were both read
- probe: 1 mutant on a byte copy under scratchpad/t-10317PGG-1 (the dispatch's road), not a runner with `--root`. Control on the copy was green with the same sha256 as the tree's main.go, and the mutant was killed (T2)

## Findings

None.

## Spot-checks

- The mutant hit exactly one site (the assert on count == 1). After the mutation, grep shows main.go:352 ending in `defaultsSuffix(fn)))`.
- The review tree's `git status --porcelain` printed nothing before and after. The copy was taken with `cp -p`.

## Trail

- T1: `git diff 78913c7f 2b922426` read whole. Read main_test.go:160-225 and main.go:42-47, 164-177, 349-352, 406. Read the prior review's F5/F6 entries in 20261215-crap4go-defaults-rereview.md.
- T2: control in the tree, `GOTOOLCHAIN=go1.26.12 go test -count=1 .` -> `ok forge-go-metrics 0.009s`. Copy sha256 4ef3cdc7...9d0f equals the tree's. Control on the copy -> `ok`. Mutant -> `--- FAIL: TestDefaultsFlag`, `main_test.go:221: switch 1 { case 1: default: }: crap line "new: main.go::f crap 2 > 0 (complexity 2, covered 1/1) defaults 1\n", want tail " defaults 1 crap4go-crap 3\n"`, `FAIL forge-go-metrics`.
- T3: hygiene greps as stated in the verdict lines.
