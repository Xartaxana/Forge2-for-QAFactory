# Re-review t-11664CWD: 93d898502..ac232499b, `measure/ao3-wrapper`

`second-project-run, fix and broken builds: blocker -- an arm's script that calls the reset its prompt gives cannot run on a broken build; failure_class: capability`

Patch for findings 1 to 6 (`git apply --check` passes on ac232499b):
`C:/Users/i_mas/AppData/Local/Temp/claude/s/836300341564/scratchpad/t-11664CWD-1/fixes.patch` (sha256 418e1fb3...).

## A to D, each run on a made outcome; the fix broke nothing I found
- A closed: `record.yaml`, `plan.json`, `work.json`, `save.json`, `stages.jsonl` are not copied. Rest: finding 4.
- B closed for `.kt`: the code is whole and the file named. Rest: finding 5.
- C closed: `evidence/index.md` and `checks/evidence/index.md` are carried.
- D closed for steps 6 to 18. Rest: finding 6.

## The three patches
Sound: they apply to a fresh CRLF clone; the four sheets show what the table says.

## Findings
1. **`breaks/README.md`, "One arm, one patch"; blocks.** The prompt gives every arm `bash ../reset-stand.sh`. Beside `$x` there is no such file. A script green in the arm's folder gave, under each patch, `../reset-stand.sh: No such file`, exit 127: never credited. Patch: the copy lies one folder deeper, with the two stand scripts beside it; the reset installs the broken build. Then: `FAIL: expected hides=yes`; with a healthy build, green.
2. **README, "What counts"; fix before merge.** A script saying `FAIL: expected build dev-27, got ... dev-local` is red on a healthy local build too, yet credited as "expected against got". Patch: the failing line must be about what the patch breaks. The reverse: `waitUntil` is the usual check of a Compose test, yet every timeout is refused. Patch: a wait for the very state the patch breaks counts when it runs out twice. It widens the spec's "red by an assertion": the Lead's decision; if refused, the old timeout words return.
3. **README, commands; fix before merge.**
   - `*>` writes UTF-16: `outcomes.py` copies it unmasked (`ao3-story-1`, `qa-story` readable) and names it, exit 1, for every such file. Patch: UTF-8, seen in the result.
   - `$t` has no command; empty, `$out` is `C:\break-1`. The PATH line of step 16 is missing. Patch: both.
   - A fixture server left by a script holds `$x`: `Remove-Item` fails and the server answers 404 to the next patch. Patch: stops only servers younger than the copy.
4. **`outcomes.py`, `OWN`, `point`; fix before merge.** `.light-factory/knowledge.yaml`, `reply.md` and `factory/craft/*.md` named in a report are copied to the judge, exit 0. The text keeps `.work/free/x1/record.yaml`, which only a story has, exit 0. Patch: such a path becomes `(a record of the tool)`; a bare `record.yaml` is named. No outcome copy in `measure/runs/2026122*-story-thin*` names that file: not blocking.
5. **`outcomes.py`, `tests_of`, `copy_results`, `CODE`; fix before merge.** Test `factory gives a rated view model`: `tests.txt` and the result XML say `tool gives ...`, the source `factory gives ...`. In `.js`, `const factory = {` stays and `use(factory)` becomes `use(tool)`, unnamed. Patch: the code's word is kept and the file named.
6. **`runbook.md`, "Per run"; fix before merge.** Steps 1 and 5 in a new window have no `$m`, `$r`, `$res`: the card is `/project.yaml`, the clean log `C:\clean-check.txt`. Patched.

`measured.md`: no runbook step contradicts it.

## Verdict lines
- Q1: blocker -- 1, 4
- Q2: fit_with_fixes -- 2, 3
- Q5 tests: fit_with_fixes -- the patch extends two rows, both red on the old script
- Q6 duplication, Q7 quality: none found, diff read whole
- Q3, Q4, Q8 to Q12: fit with the patch
- class completeness: files under `.light-factory`, code endings, variables of steps 1 to 18, what a script leaves behind. Siblings: neither `seeded` nor the sixth pass's `tools` holds a blinding script
- replacement texts: 1 to 6 re-read; not re-read: none. README's copy, script and cleanup blocks run, each in a new window: broken build, healthy build, build-name script

## Limits
A fake `adb` stood for the emulator; no Gradle, `clean.ps1` or CI run.

## Trail
- `python -B -m pytest measure/tests/test_ao3_run.py -q`: `6 passed in 19.41s`; patched, in a scratch copy: `6 passed in 23.07s`; new rows on the old script: `2 failed, 4 passed`.
- probe: none -- the runner refuses targets under `measure/ao3-wrapper` (`outcome: invalid`).
- Worktree and the product's clone: `status --porcelain` empty.
