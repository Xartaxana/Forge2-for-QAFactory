# Re-review t-11666CWD: `0c97ca9fd`, `measure/ao3-wrapper`

`second-project-run, fix of review 3: fit_with_fixes -- all six findings closed; four new ones, fix before merge, none blocks`

Patch for 1 to 4 (`git apply --check` passes on 0c97ca9fd):
`C:/Users/i_mas/AppData/Local/Temp/claude/s/836300341564/scratchpad/t-11666CWD-1/fixes.patch` (sha256 3e21f475...).

## Review 3
1. Closed, run under patch 2: broken build `FAIL: expected hides=yes`, exit 1; healthy, exit 0; reset by a full path shows `dev-27`.
2. Closed by the line: a wait on another state is "any other timeout". Rest: finding 2.
3. Closed: UTF-8 seen; `$t` and PATH stand. Rest: finding 1.
4. Closed, run. Rest: finding 3.
5. Closed, run: source, `tests.txt` and XML keep the test's name; all three named, exit 1. Rest: finding 4.
6. Closed by the line, steps 1 to 18.

## Findings
1. **`breaks/README.md:74`, cleanup.** Block run again after the folder is gone: `CreationTime` is empty, so every `serve-fixtures` server is selected, an older one of another folder too. Folder present: another's younger server is selected. Patch: stops only a server that serves a word written into this copy. Run twice: own stopped, older and younger alive.
2. **`runbook.md:198`, `breaks/README.md:91`.** Step 17 still says "red by an assertion" only, against the Lead's decision; no line orders the repeat of such a wait. Patch: both.
3. **`outcomes.py:104`.** Report names `.light-factory/free/x1/checks/install.json` or `.../out/reply.md`, a stage's own file: not copied, called "(a record of the tool)", exit 0. Patch: records only where the tool writes them. Outside `.light-factory` such files reach the judge.
4. **`outcomes.py:21`.** `.py`: `factory = {'a': 1}` stays, `use(factory)` becomes `use(tool)`, exit 0. Patch: `.py` in `CODE`.

`Remove-Item` on the parent took only the copy, two neighbours stayed.

## Verdict lines
- Q1: fit_with_fixes -- 1, 3
- Q2: fit_with_fixes -- 2
- Q5 tests: fit
- Q6, Q7: none found, diff read whole
- Q3, Q4, Q8 to Q12: fit with the patch
- class completeness: servers by age, folder; record names by place; script endings; runbook steps
- replacement texts: 1 to 4 re-read; not re-read: none

## Limits
Fake `adb` and build; no Gradle, emulator, `clean.ps1` or CI. README run without its PATH line, stops only listed: a paid run goes on.

## Trail
- `python -B -m pytest measure/tests/test_ao3_run.py -q`: `6 passed in 21.89s`; patched scratch copy: `6 passed in 13.49s`.
- probe: none -- the runner refuses `measure/ao3-wrapper` (review 3).
- Worktree `status --porcelain`: empty.
