# Third re-review: node N3 (t-11212JHC)

`d0fa6fc82`.

node N3: blocker -- R1, a red CI row; rule built right; fit with the patch. failure_class: capability
fit to the rule: fit -- each table row
tests: fit_with_fixes -- R2
class completeness: words, corrections, ended checks, runs, freed, kept, doubled places, `none`, readers
duplication: none found -- grep `Outcomes`, `ByExpected`, `Trace`
code quality: fit_with_fixes -- R3
one road, node answers, VARIETY, seams: fit -- none added
otherwise: fit -- `not run` beside `unknown`: the first word shows
replacement texts: R1-R4 re-read; not re-read: none

Patch, R1-R3: `C:/Users/i_mas/AppData/Local/Temp/claude/s/236103067267/scratchpad/t-11212JHC-1/t-11212JHC-fix.diff` (sha256 80ab87b3...).

## Findings

**R1. Blocks. `trace_test.go:84`, `:87`.** `go-errcheck` is red (run 52150253649): errors dropped into `_`. Patch: a refused step is skipped.

**R2. Before merge. Same file.** The property test always rewords `what` and never writes `not run`. Mutant "`was failed` prints the old name" survived TestTrace; by reading, "last open word" would too. Patch: the whole trace against an own count, checks revised three ways.

**R3. Before merge. `trace.go:101`.** `!stands ||` is dead: a freed name is no key of `outcomes`.

**R4. Before merge. Part B, section 6.** `ByExpected` (`links`, `reds`) becomes (`results`, `links`, `reds`).

## Cases, run through Add, Revise, Stale

CHK-1.1; "was" = its `was failed` line.

- two tests, regression: failed RES-2
- repeat passes: failed RES-1; ended: passed RES-2, was RES-1
- `not run`, pass: not run RES-1
- test fault, revised or ended: passed RES-2, was RES-1
- product twice: failed RES-1,RES-2 BUG-1
- one of several passes: passed RES-3, was RES-1; CHK-1.2 failed RES-2
- to `unknown`: unknown RES-2; one fewer: `-`; both was RES-1
- only row ended: `-`, was RES-1; gate asks
- reworded: CHK-2.1 `-`, was CHK-1.1
- freed and live: the same, CHK-2.2 failed RES-1
- check ended: only was
- `none`: `-`

A place named twice in a row prints `RES-1,RES-1`: harmless.

## Cuts, least useful first

1. `cells` loop: 1 line, in the patch.
2. `delivered`: 8 of 16, by `os.ReadDir`. Price: a folder of empty folders passes; changes F3.
3. `askRefs`, `Dangling`: 18. Not advised.

TestTrace's settled, `not run`, reworded steps repeat the property test: cut. File: 143 to 129.

## Trail

- Own model, 4,500 random traces: 0 differences.
- `mutate_once.py`: 1 killed (`unknown` hides a fail), 1 survived (R2), 1 invalid. Control ok.
- Patched: `record`, gate tests, errcheck, staticcheck ok.
- CI: `go-dead` red until N4, A6.
