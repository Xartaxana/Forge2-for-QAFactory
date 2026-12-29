# Re-review t-11633CWD: dd25d20c3..93d898502, `measure`

`second-project-run fix diff: blocker -- the story's own record reaches the judge, and a sound Kotlin test is half renamed, both unnamed; failure_class: capability`

Patch for A to D (`git apply --check` passes on 93d898502):
`C:/Users/i_mas/AppData/Local/Temp/claude/s/836300341564/scratchpad/t-11633CWD-1/fixes.patch` (sha256 dd68c8f2...).

## The five findings
1. Endings, UTF-16: closed. Own record: open (A).
2. `X.Factory`, `factory = {`: closed. Bare name: open (B).
3. Proxy lines: closed; the block sets all three.
4. Closed: step 15 pasted gives the three lists; step 16 writes to the full path and comes back; `$clean` is its own; results are masked. Rest: D.
5. Closed: grep, then `curl` 40 lines later: both printed, any case.

## New findings
**A. `outcomes.py:18`, blocks.** `OWN` lacks `record.yaml`, which only a story has (`"schema":"story-record/1"`). A report naming it -> `evidence-more/1-record.yaml`, not named. Patch adds it and `plan.json`, `work.json`, `save.json`.

**B. `outcomes.py:31,36`, blocks.** `val factory = BrowserViewModel.Factory(repo)`, then `ViewModelProvider(store, factory)` -> `ViewModelProvider(store, tool)`: cannot compile, not named. In `check.sh`, `factory="$PWD/tools"` now stays unmasked and unnamed. Patch: `.kt`, `.java`, `.kts` keep the word and are named (exit 1); elsewhere only `X.Factory` and `factory = {` stay.

**C. `outcomes.py:99`, fix before merge.** `OWN` goes by name alone: an arm's `.light-factory/free/<id>/evidence/index.md` is not carried, its report points nowhere. Patch: `evidence/` is exempt.

**D. `runbook.md:82,181-185`, fix before merge.** Only `launch` and `answer` are called new windows. Step 16 in a second call has no `$t` (output goes to `/output.txt`, reproduced on a made drive) and no `$began`. The exit code never reaches `output.txt`: a silent red script leaves the judge nothing. Patch: steps named, `$began` printed, exit code written.

## Verdict lines
- Q1: blocker -- A
- Q2: fit_with_fixes -- C, D
- Q5 tests: fit_with_fixes -- no row held `record.yaml` or a bare `factory`; the patch extends two rows, both red on the old script
- Q6 duplication, Q7 quality: none found: diff read whole
- Q3, Q8 to Q12: fit
- class completeness: record files (`factory/tools/free`, `record`), word forms (product grep), variables of steps 5 to 18
- replacement texts: A to D re-read; not re-read: none. Run: Kotlin, shell, UTF-16, evidence, results; step 16's line

## Limits
Not run: emulator, gradle, `clean.ps1`. No CI run read.

## Trail
- `test_ao3_run.py`: 6 passed; patched in a scratch clone: 6 passed.
- probe: none -- the runner refuses targets under `measure/ao3-wrapper` (`outcome: invalid`).
