# Re-review: story road, the fix round of nodes A3 and N3 (t-11194JHC)

`git diff 3f03f9150..ea631c8f9`, against F1 to F13 of t-11193JHC. R1 and R2 block. One patch closes R1 to R3: `C:/Users/i_mas/AppData/Local/Temp/claude/s/236103067267/scratchpad/t-11194JHC-1-fix.diff` (sha256 6db73e9b...), over ea631c8f9.

## Verdict

node A3 (the stop): fit_with_fixes -- R3; F1 and F8 to F11 hold
node N3 (the trace and the gate): blocker -- R1, R2; fit with the patch
class completeness: callers of the changed functions; every order of rows (`Outcomes`, `Account`, `ByExpected`); both users of `behind`; the free request's questions
tests (Q5): fit_with_fixes -- 3 mutants killed; no row for R1 to R3
duplication (Q6): none found -- `clone` 0 findings
code quality (Q7): fit -- `cognitive`, `staticcheck` 0 findings
one road (Q12), factory node: fit -- no route or project named
otherwise: fit_with_fixes -- narrowed correction (R1), step handed again (R3), step not on the route (no panic), checker 0 (package defect)
replacement texts: R1, R3 re-read; not re-read: none

## Each fix

- F1: holds (run: cognitive 0)
- F2: holds for chains, not for a narrowed row (R1) (run)
- F3: holds; the report step may write `delivery` (row, schema)
- F4: holds; with targets the checker is held as before (run)
- F5: holds; first step: itself refused, later ones judged (run)
- F6: holds; part C names the same folder for the copy (row, line)
- F7: holds (line)
- F8: holds (row)
- F9: holds, but for R3 (run)
- F10: holds; option, word in a file, plain words, before and after the gate row; no new stop (run)
- F11: holds; dead end, ceiling and end each have their door (line, row)
- F12: holds; the three rows stand (line)
- F13: holds, in part C (line)

For a question that is no stop, `optionOffered` and `behind` reduce to the old conditions; `ask` differs only in two refusal texts.

## Findings

**R1. `record/trace.go:36`: a correction that names fewer results brings an old pass back. Blocks. failure_class: spec.** Run: RES-1 passed, RES-2 failed, both on CHK-1.1 and CHK-1.2; revise RES-2 to name CHK-1.2 alone. CHK-1.1 reads `passed RES-1` and no ask speaks; had RES-2 been ended, it would read open. Part B section 4: "an older pass never comes back by itself". F2's class. Patch: each row of a chain opens what it named, its live end sets what it names. Price: after a slip in the list the older result is recorded again. Section 4 gains: "so is a result its correction no longer names".

**R2. `record/trace.go:130`: CI is red beyond go-dead. Blocks. failure_class: tooling.** Run 52143262824, go-cover: `Dangling crap 42 > 20 (complexity 6, covered 0/9)`. Only tests of `free` call it, and coverage counts per package. The patch adds a row: 100%.

**R3. `free/stop.go:46`: `behind` takes any gate row, however old. Fix before merge. failure_class: capability.** A step handed again after its gate stops anew; words to that stop print "not taken in" though `partition` hands them on (run). No shipped row has both a stop and a return; the reader accepts one. Patch: the step's last row, gate or `stage_start`, decides.

## The gate row and `openStop` (for A2)

A2 writes the `gate` row after `openStop`, last: `openStop`, `openList`, `changes`, `asked`, the row. Part A section 5 says so; no line changes.

- Live wait: no gate row yet, so words wait for the step and reach it. Written earlier, the row would end `inFlight`; `next` would skip `gateHanded`, and the step would never get them.
- Carried: `asked` carries and returns, the row follows in the same call; later words are late. The label reads `Carried` first; `said`'s sentence needs the row.

## Trail

- Clean clone of ea631c8f9: DoD run ok, `./tools/record` ok.
- `mutate_once.py`, controls green, tree clean: chain start in `Outcomes`, `in.k > 0`, `!q.behind(rs)`: killed.
- Patch: its rows for R1 and R3 are red on ea631c8f9; with it `record` ok, the DoD run ok, `gofmt`, `vet` clean; chains of three, ended and widened rows unchanged.
- CI finished: red are go-dead (expected), go-crap (R2), all-green.
- Read whole: the diff, `stop.go`, `story_gate.go`, `trace.go`, `edit.go`; in part `ask.go`, `run.go`, `next.go`, parts A, B, C.
