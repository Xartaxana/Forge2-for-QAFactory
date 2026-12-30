# Code review t-11632CWD: second-project run (L-745CWD), e29457513..dd25d20c3

`second-project-run diff: blocker -- the judge's copies name the arm with exit 0, and three runbook steps fail or lose data as written; failure_class: capability`

Ready patch for all five findings, 4 files, `git apply --check` passes on dd25d20c3:
`C:/Users/i_mas/AppData/Local/Temp/claude/s/836300341564/scratchpad/t-11632CWD-1/fixes.patch` (sha256 37261569...).

## Findings (all block the merge)

**1. `outcomes.py:17,105,184`: a file whose ending is not in `TEXT` is neither masked nor named.** Made run, exit 0, "files still holding a masked word: 0":
- `out/report.md` names `.light-factory/free/r-0a1b2c3d/stages.jsonl` -> `evidence-more/1-stages.jsonl` holds `"flow":"story","run":"ao3-story-1","cmd":"/qa-story"`;
- `out/run.diff` holds "made by qa-story in ao3-story-1"; `out/steps` (no ending) holds the run's path; a UTF-16 `out/ps.txt` holds `qa-story`.

The twin names every file it does not cut. Patch: text is told by content, not by ending; what cannot be read and is no picture is named, exit 1; the factory's own record files (`stages.jsonl`, `index.md` and four more) are never carried as evidence.

**2. `outcomes.py:31,36`: the product's own `Factory` is renamed.** `BrowserViewModel.Factory(repo)` and `AndroidView(factory = {` (both in the product) reach the judge as `BrowserViewModel.tool(repo)`, `tool = {`: a sound test reads as one that cannot compile. Patch: `X.Factory` and `factory =` stay, in the masking and in the last search alike.

**3. `runbook.md`, proxy lines only in step 2.** A window opened later (the spec foresees one after midnight), or a `launch` or `answer` sent as a tool call of its own, runs "Once" and has no proxy: the arm can fetch the product's public repository, a void paid run. The spec has them in "Once". Patch: they stand in the per-run block too, with one sentence on new windows.

**4. `runbook.md`, steps 15 and 16 on PowerShell 5.1.**
- Step 15: pasted as it stands, the indented `'@` gives `WhitespaceBeforeHereStringFooter`. Patch: the block starts at column 0.
- Step 16 works in `$w`, but `$s` and `$res` are relative: `-File $s -Action reset` finds no file (reproduced), and `$res/tests-<run>/` would be made inside the clone.
- Step 16 reuses step 8 with stale `$run`, `$since`: `clean-ao3-story-1.txt`, the proof that the story began on a clean stand, is overwritten.
- `$res/tests-<run>/` carries the run's name and no step masks it, yet row 7 needs it (the spec is silent). Patch: `outcomes.py` puts a masked copy into `outcome-<letter>/tests-run/` and prints the count.

**5. `after.ps1:36-40`: only the first place of each word in a tool input is shown.** Input `grep -rn archiveofourown app/`, 40 lines later `curl https://archiveofourown.org/works/1`: the grep alone is printed, and a void run passes. Patch: every place, any letter case.

## The builder's questions
- `--res` required: right. A guess could take another pass's questions.
- Tests: none must go. By TESTING.md item 1, 112 test lines stand against 9 code lines, since `measure/ao3-wrapper` is no `rule-code` folder; against all new scripts (about 380) they fit. The Lead rules which count holds. If rows are cut, weakest first: `clash`, then `who` (both the builder's own choices), then `full`, `inside`. Keep `rows:\n`: it alone kills the mutant below.

## Runbook against the spec
Steps 2, 15, 16: above; 5 and 8 gain `$clean`; the others, the void list and the judge's rows: as the spec. Variables set in another step, walked: `$run`, `$since`, `$d`, `$w`, `$s`, `$res`.

## Verdict lines
- Q1 fit to spec: fit_with_fixes -- 1, 3
- Q2 silent points: fit_with_fixes -- 4; `has_events` goes the safe way
- Q4 class completeness: file endings, encodings, own record, product words, every step's variables walked
- Q5 tests: fit_with_fixes -- no row held an ending outside `TEXT`
- Q3 seams, Q6 duplication: fit -- the spec orders the twin
- Q7 code quality: none found: new code read whole
- Q8, Q9, Q10, Q12: fit -- LF kept, no ratchet row, no `factory/` file
- Cards, prompts, answers: fit -- no known bug and no other arm named. A factory card with an empty store prepares too: M5 needs it, N6 step 5 guards it.
- `clean.ps1`: fit -- a foreign process is printed, exit 3
- replacement texts: 1-5 re-read; not re-read: none. Inputs run: five endings, UTF-16, both `Factory` forms, a results file; the search block, the `$cells` block and step 16's wrapper on PowerShell 5.1

## Limits
- `evidence-more/` itself hints at a factory arm, not which one; the spec orders it.
- Not run: `clean.ps1`, the stand lines of `after.ps1`, a real arm. The branch is on no remote, so no CI run was read.

## Trail
- `test_ao3_run.py`: 6 passed; `test_arm_prepare.py -k "ao3 or no_events"`: 10 passed, 155 deselected.
- probe: `arm.py`, `has_events`, `except Unreadable` returning False: killed (`rows:\n`).
- probe: `outcomes.py`: invalid, the runner takes no target under `measure/ao3-wrapper`. In scratch copies the extended test fails on the old script and passes on the patched one (6 passed).
