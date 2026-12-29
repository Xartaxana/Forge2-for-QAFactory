# Build report: models.json, node 3 (install, start, update), t-11560ZSB

Branch w/t-11560ZSB, commit fbebdf0fc, in C:/QAFactory/forge2-wt/t-11560ZSB. Not pushed.

Verdict (mine, not an accept): DONE, DoD green.

## dispatch check: clean, with one note under (2)

1. Claims. Held: the six Codex files have LF ends and were not in `lines` (`git ls-files --eol .codex`: i/lf w/lf; control: hooks.json is listed and was already in `lines`); `test_hook_files` used `model` as its clash sample; `test_start_project.py` had the four `9` places.
2. Fit. Silent edge, taken from the draft's code as it stands: "the release's new default is named once". It is one line per file, and a second run says no more for a file updated by lines. A file that stays `yours` (a Codex file changed before this release, a project's own role page) has no kept text, so the line comes again at every run. Only printed text differs.
3. Outside owns: none.
4. Mechanism line in the dispatch: not printed. Touched: forge/tools/install.py (MECHANISM, MECH), forge/tools/start_project.py (MECHANISM, MECH), forge/forge-build.json (MECH), all in fbebdf0fc.

## Plan

| Item | State | Files |
|---|---|---|
| 5.1 six Codex files in `lines` | DONE | forge/forge-build.json |
| 5.2 start makes models.json | DONE | forge/tools/start_project.py |
| 5.3 update keeps models, makes the file once | DONE | forge/tools/install.py |
| 5.4 texts | DONE | forge/docs/install.md, forge/docs/project.md |
| 5.5 tests 1 to 5 | DONE | forge/tests/test_install.py, forge/tests/test_start_project.py |

## Deviations from the draft

- `judge_file` with the code of 5.3 inline was complexity 26 (limit 20). The `replace` step and the default line moved into `replaced` and `note_default`; same behaviour.
- install.md has one clause more: "one that you had changed before they were stays yours". Without it "are updated line by line" is false for such a file.
- Tests 1, 2, 3, 5 are one table `test_models_stand` (file, no file, broken file); test 4 is a row of `REFUSED`. It also holds: a Codex file that first joins lines, an unreadable place, a broken models.json left as it is.
- test_start_project.py: with the new row (all targets but models.json) the literal `< 10` would red, so the assertion reads which targets are gone.

## Battery (record file)

Absent: tested (made). Present but broken: tested (left). Uncommitted: tested (refused). A key absent or null, wrong type, very large, duplicate or unknown key, out of range, a row no longer permitted: not applicable, install.py reads no value of models.json (models.py judges them).

## Verification (after the last edit)

- `python -B -m pytest forge/tests/test_install.py forge/tests/test_install_joins.py forge/tests/test_start_project.py -q -p no:cacheprovider`: `223 passed, 1 skipped in 251.41s`.
- `python -B forge/tools/ci.py --local --head HEAD`: exit 0, `ok   models`; `not judged here: crap` (coverage not importable).
- `python -B forge/tools/forge_build.py prove --no-tests` (57 s): `prove: green`.
- `python -B -m pytest forge/tests/test_forge_build.py`: `86 passed` (it names forge-build).
- Red before: the new tests over the code of 6f07f0f9d in a temp copy: 18 failed (`test_models_stand` x3, `models-uncommitted`, the standing-target rows, the data-file rows). The changed `test_hook_files` passes there, as it should.
- Test budget, whole branch from origin/main: 301 test lines, 417 code lines. No test left unwritten.
- Complexity (`crap_ratchet.py --local --list`): judge_file 19, replaced 3, note_default 6, model_in 3, carried 4, models_rows 7, rows_of 10, project_of 7, texts_of 2, look_problem 6. None above 20.

## Claimed effect, refuting check, unproven

Claim: an update changes no model a project runs on, and no model name makes a clash. Refuting check: `test_models_stand`.

Unproven or limits:
- No update from a real published release was run; `prove` installs and updates the current build only.
- A TOML joined by lines can get a duplicate key with no clash (both sides add the same key at different lines); no gate reads the joined TOML.
- A model value that `models.py` refuses (key-like) becomes `null` in the made file with no line said: the draft's note fires only where the place names no model.
- A release that adds a new place file whose default differs from a standing models.json would leave `check` red; not handled, none such exists.

## Lines asked for

- similar: `grep -rnE "def (carried|stayed|data_rows|workflow_rows|data_file|replaced|note_)|swapped\(" forge/tools` -> stayed, workflow_rows, data_rows, install_joins.data_file, models.swapped (control); each: stayed differs (manifest row, no bytes); workflow_rows differs (follows the shipped text only where untouched); data_rows reused as the pattern; data_file differs (keys of project.json); swapped reused.
- friction: n/a -- no tool a role calls.
- carry: skipped -- no rule text.
- docs: forge/docs/install.md, forge/docs/project.md.
- New config keys: none.
- Needed from integration: nothing. The changelog line of section 7 goes with the raise of forge/VERSION.
- Read beyond given: forge/TESTING.md, forge/siblings.md, the test files, the two docs, words.create_empty.
- Temp: my red-before copy under /tmp was removed; no process left running.
