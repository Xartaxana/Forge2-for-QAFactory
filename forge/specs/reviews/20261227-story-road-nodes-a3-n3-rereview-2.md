# Second re-review: nodes A3 and N3 (t-11206JHC)

`git diff ea631c8f9..d44fa1893`.

node A3 (the stop): fit
node N3 (the trace): blocker -- R1; fit with the patch. failure_class: spec
class completeness: corrections in `Outcomes`, `Account`, `ByExpected`, `SendBacks`, `proof`
tests (Q5): fit -- 3 mutants killed
duplication (Q6), code quality (Q7): none found -- `cognitive` 0
one road (Q12): fit -- no project or language named
otherwise: blocker -- standing rows that contradict each other (R1)
replacement texts: R1 re-read; not re-read: none

## Finding

**R1. `record/trace.go:30`: a pass hides a standing fail of the same or a newer run. Blocks.** The code does what section 4 says; the sentence misses two cases, both run through the doors:

- One run: RES-1 failed CHK-1.1, RES-2 passed CHK-1.2. RES-1 is corrected to fail both, RES-2 is left. CHK-1.2 reads `passed RES-2`.
- RES-1 failed, RES-2 passed on RUN-4; RUN-5 fails, and RES-1 is revised to RUN-5. Still `passed RES-2`; nothing refuses this.

`askReds` reads the same outcome, so the gate is silent.

Patch: `C:/Users/i_mas/AppData/Local/Temp/claude/s/236103067267/scratchpad/t-11206JHC-1-fix.diff` (sha256 72f4a58e...). Section 4 gains, before "Links add up":

> When the row that counts is not `failed`, a standing `failed` row that names the result counts instead, if its run is the same or was recorded later (a corrected run keeps its first row's place). Rows with no run go by their chains alone.

Price: a pass added beside a wrong fail of the same run waits until that fail is revised or ended.

## Siblings

- `Account`: an older row, corrected, comes back over a newer one (run); harmless: its one reader, the gate, takes `looks` and `not_looked` alike.
- `ByExpected`, `SendBacks`: sets; order changes nothing.
- `proof`: no order.

`behind` is right for a step handed again, cut or returned; the table's reader refuses a stop on a step with checkers.

## Trail

- Random comparison, seed 20261227, 200,000 records in memory, against a separate reading: 0 differences. Control: the code of ea631c8f9 differs in 2,981.
- The same with runs, patched code and sentence: 0 differences; the new clause decided 3,757 results.
- Clean clone: `./tools/record` ok.
- `mutate_once.py`: the `delete` branch, the chain walk, `stage_start` in `behind`: killed.
- Patch: its test is red on the old code; with it `record`, `./tools/free -run 'TestStory|TestStop'`, `gofmt`, `vet` ok.
- CI run 52145606492 on d44fa1893: only go-dead red.
- Random test: `t-11206JHC-2/zz_random_test.go`.
