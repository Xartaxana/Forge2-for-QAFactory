# Build report t-11631CWD: N1, N2, N3 of the second-project run (L-745CWD)

Commit aaa835e52 on w/t-11631CWD, not pushed. Builder wrote this at the token limit (250k).

## Plan
- N1 cards, prompts, answers, arm.py, tests: DONE (`measure/ao3-wrapper/`, `measure/tools/arm.py`, `measure/tests/`).
- N2 scripts: DONE as code; `clean.ps1` and `after.ps1` are parsed, never run.
- N3 runbook: DONE (`measure/ao3-wrapper/runbook.md`).

## dispatch check
1. Claims. Free dry run exit 0, story dry run exit 2 naming knowledge_store: hold. "arm.py changes in one line" (spec 3.9):
   false: that line parses the store, and `test_score.py`'s STORE (`rows:`, not JSON) would give a traceback. "Four tests of N1":
   the spec has three `test:` lines and two data rows.
2. conflict: spec 4.1 "two devices -> exit 1" against section 10 (anything else found: exit 3). Section 10 followed: with two
   devices `adb emu avd name` gives nothing, so NOT OUR EMULATOR, exit 3 (estimate, not verified).
   silent: 4.4 gives no way to pass `$res` to `outcomes.py`: taken as a required `--res <folder>`. To confirm.
   test budget: TESTING.md item 1 folders hold only `measure/tools` of this work (9 added code lines) against about 111 added
   test lines. Counting the `measure/ao3-wrapper` scripts (spec: "170 lines of code, tests apart") 380. The DoD names the tests,
   so none was taken out: question for the Lead.
3. needs outside owns: none.
4. mechanism: not printed; other: measure/tools/arm.py (MECH), commit aaa835e52.

## Verification
- `pytest -q measure/tests/test_ao3_run.py measure/tests/test_prompt_templates.py`: 17 passed.
- `pytest -q measure/tests/test_arm_prepare.py -k "ao3 or no_events"`: 10 passed, 155 deselected.
- `pytest -q measure/tests/test_score.py -k "knowledge or prepare or factory"`: 44 passed, 262 deselected, 355 s. It was not in
  the dispatch's list and ran on this computer about 6 minutes; a story timed in that window may be affected.
- free dry run exit 0; story dry run exit 2 `knowledge_store ... is not an existing file`; both ps1 files parse.
- Red before: with arm.py's line reverted (byte copy, restored, cmp equal) the empty-store row fails, 1 failed 2 passed.
- after.ps1, parts only: `Invoke-Check` cut out of the file: a failing program and a failing cmdlet are written FAILED, the next
  check runs; item 4's script on an arm folder with no transcript exits 2.
- NOT run, the Lead's: `ci.py --local`, the whole of `test_arm_prepare.py`.

## Unproven
- `clean.ps1` and `after.ps1` on a real stand or arm; the `Start-Process` line of runbook step 8; steps 5, 9, 16.
- `outcomes.py` on a real arm. It masks the word `factory` in Kotlin too (Compose `factory =`), as the twin's rule does; a
  `.light-factory` path with a space in it is not followed to `evidence-more/`.
- Package absent: not run for these cards (the store is refused first).

## Decided differently
- arm.py: helper `has_events`; a store that does not read, or has no `events` key, expects the fence as before.
- outcomes.py: `--res`; refuses (exit 2) a questions.md row without 8 columns, a `who` that is not owner or operator, a missing
  reply file or questions.md, two files that become one name; writes `arms.txt`; the last search is wider than the masking.
- clean.ps1: 'NOT OUR EMULATOR' also prints the device lines (section 10: found is printed).
- runbook: proxy lines moved from "Once" to step 2, after the package; "Once" makes `questions.md` with its header.
- SOURCES.md got no rows for the three byte copies `factory-*.md` (not asked).

## Conflicts with section 10
Only the one in 2 (F3 (a) still says six broken builds; the ruling and N5 say three: runbook says three).

## Duties
- Complexity (`crap_ratchet.py --local --list`, 4 s; coverage not importable): has_events 2, install_factory 12; the
  `measure/ao3-wrapper` scripts are outside its folders.
- similar: `grep -rn "def .*scrub|def outcome_files|def has_events|def changed_lines|def added_lines|def questions" forge measure`
  -> thin_outcomes3.py scrub, added_lines; chat_gateway.scrub; each: differs (twin tied to Playwright and run at import; the
  gateway one cuts keys). `has_events` reuses `arm.parsed`. `outcomes.git` differs from `arm.git` (keeps stderr for the refusal).
  `ls-files --others` -> forge_build, trap_scan, thin_outcomes3: differs (other sets). Start-Process in stand.ps1: clean.ps1 is
  the spec's text. after.ps1's two searches copy the runbooks' blocks, as the spec orders.
- friction: not measured: no real run; by the text `after.ps1` replaces about ten commands with one.
- New config keys: none (cards use existing arm.py fields). Script parameters: clean.ps1 `-BootSeconds` (420), `-Since`;
  after.ps1 `-Run`, `-Arm`, `-Res`; outcomes.py `--res`.
- carry: L-745CWD -- none.
- Needed beyond `given`: story/LOCAL-1.md, answers/, stand.ps1, SOURCES.md (owned or cited), free-path U3 runbook,
  test_prompt_templates.py, test_score.py, the product's two .gitignore files (read only).
