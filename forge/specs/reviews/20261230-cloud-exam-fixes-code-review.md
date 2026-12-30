# Code review: exams on a cloud host, five fixes (row F31), t-11752QAK

Reviewed: branch w/t-11747QAK, commits 5f4dd1df4 and 51196045f (`1d18fa6ba..51196045f`), against `forge/specs/20261230-cloud-exam-fixes-spec.md`. Work in scratch clones; no `claude` launch, no exam, no value of a real token read.

verdict: fit_with_fixes -- the code does what the spec orders on every edge; two mutants in the new drop survive, one test change closes both; nothing blocks

measure/tools/arm.py: fit -- one filter for examinee, `endpoints` row, judge, probe, version and prepared road; names go in any case, a sign-in variable stays
measure/tools/seeded.py: fit -- `placed` and the two refusal texts are the spec's; refused before any launch on a host with no folder named
measure/seeded/arms.yaml: fit -- five changed lines, as DoD 4 says; no `sha` and nothing in `launch` moved
measure/seeded/forge/sets.yaml: fit -- `cloud-check` is designer/T8 alone; its steps, packets and preflight pass
measure/seeded/EXAMS.md: fit -- items 3 to 5 equal the spec's block byte for byte; true to the code
measure/tests/test_seeded.py: fit_with_fixes -- G1

## Findings

**G1 (fix before the merge, does not block). `measure/tests/test_seeded.py::test_child_env_drops_effort_and_credentials`: the seven names are read from the code under test, and the prepared road has no check of the four new ones.**
Surface: the list of names, and the second caller of the filter.
- (a) The test sets and expects `arm.SECRETISH` + `arm.SESSION_KEYS`, so a wrong name in the code is wrong in the test too. Input: `CLAUDE_CODE_MESSAGING_SOCKET` misspelt in `arm.py` as `..._SOCK`. The real variable then reaches the examinee, and the test passes (mutant survived). The count of 7 catches a name taken out, not a name written wrong. The spec's T1 asks for this form, so the gap is the spec's; the names' source is spec 1.2 and 2.1.
- (b) `harness_env` (`arm.py`) is the prepared road's own way to the filter. With its call replaced by the old drop of the effort names alone, `test_harness_env_drops_the_effort_names` passes (mutant survived), and a prepared arm gets the four names back. Other tests of that road read GH_TOKEN only, which `arm_env` drops by itself.
- Neighbours walked: the `env -u` list of EXAMS.md 10.5 holds the same seven names as the code (compared by eye); a name in another case and an `endpoints` row's own environment are covered.

Fix. In that test, in place of the two lines `names = ...` and `assert len(set(...)) == 7`:

```python
    seven = ("GH_TOKEN", "GITHUB_TOKEN", "CLOUDSDK_AUTH_ACCESS_TOKEN", "AWS_ACCESS_KEY_ID", "AWS_SECRET_" + "ACCESS_KEY", "CLAUDE_CODE_MESSAGING_TOKEN", "CLAUDE_CODE_MESSAGING_SOCKET")
    names = (*arm.EFFORT_ENV, *seven, "CLAUDE_CODE_OAUTH_TOKEN")
```

and as the last line of the test, at the level of `for`:

```python
    assert set(names) & {k.upper() for k in arm.harness_env({"env_set": []})[0]} == {"CLAUDE_CODE_OAUTH_TOKEN"}  # a prepared arm's road
```

One line more: 27 added test lines against 27 added code lines, so the volume rule still holds, with no room left.

replacement texts: G1 re-read; not re-read: none. Run in a second clone on the unchanged code: 1 passed. That it kills (a) and (b) is read from the code, not run (the cap of three mutants is spent): in both cases a name of `seven` stays in the environment and the set is no longer the sign-in name alone.

## The builder's remark: who still inherits the names

fit -- no fix.
- `run_check` starts a key's own command, a text of this repository, and keeps its exit code only; no output reaches a file, a judge or an arm. The arms have read-only tools, so they cannot change what it runs. It is no harness session, so the edge does not cover it. No key uses it: 93 items in `measure/seeded/**/*.yaml`, all `"judged_by": "critic"` (the same search finds the 93, so it works).
- `arm.py launch`, `collect` and the git children are the exam's own programs. The Architect ruled (F2 = b) that `env -u` in the start line clears them, and item 3 says what is left. A filter there would be the second place the spec decided against.

## Questions of the gate

- Q1 fit to the spec: fit -- each edge of the dispatch checked, see Spot-checks.
- Q2 silent points: fit -- no choice of the builder's own found beyond the spec.
- Q3 seams: fit -- additive; a trial merge with `origin/main` has no conflict.
- Q4 class: fit -- see class completeness.
- Q5 tests: fit_with_fixes -- G1. T2, T3 and T4 have their source in the row and the brief; no duplicate row; the old effort test lives on inside T1.
- Q5 volume: fit -- 26 added test lines, 27 added code lines (`git diff --numstat origin/main...HEAD`; two .py tools against one test file).
- Q6 DUPLICATION AND CONSISTENCY: fit -- the four names stand a third time (`measure/free-path/road/stages.py`, `lens.py`); the plan review accepted that. `placed` reuses `arm.resolve`. No reader of `copies_root` or `repo` is left on the raw value: `load_arms` is the one door.
- Q7 CODE QUALITY: fit -- none found: `placed` is 14 lines, one loop; no hit of `without_effort` is left in code (same search finds `session_env`).
- Q8 hygiene: fit -- EXAMS.md has LF line ends as before.
- Q9 ratchets: none raised in the diff. No CI run read: the branch is not on the remote and has no pull request yet (`git ls-remote`, `gh pr list`: empty), so that run is still owed.
- Q10 architecture: n/a -- no path of `factory/`, no AR-n touched. VARIETY: fit -- an unknown place is refused with the way out.
- Q11 judgment in code: fit -- the sign-in result stays read by the session.
- Q12 one road: fit -- one filter, no branch on a host name; a host is a value of one variable with a default.
- factory node: n/a -- the forge's own exam tool, so no `project differs:`, `free agent:` or harness answer is owed.
- otherwise: fit -- tried: FORGE_COPIES empty (the default), relative or in a repository (refused, tested), with `~` (not expanded, so relative, refused), with a brace (refused by `placed`); a host whose harness signs in by the AWS names (the family probe fails, the step is refused before the first arm; ruled in spec 1.3).
- docs lines: fit -- the first commit's `docs: none` holds: a search of `forge/docs` for the copies folder and the exams' environment finds nothing; the second names EXAMS.md, read against the diff.
- similar / friction: the dispatch quotes no such lines, not checked.

class completeness: launch roads walked: examinee, `endpoints` row, judge, probe, version, prepared road (`segment`, `launch_prepared`, `recount`), `run_check`, git children, `stages.py`, `lens.py`, `road.py` check, `make_run.py` (starts the factory's programs, no harness). Readers of `load_arms`: `run`, `judge`, the tests, the script of 22.12.2026 named in the spec.

## Spot-checks

- Fingerprint: with base and head loaded side by side, equal digests of `launch`, of `export.sha`, of the arms' rows and shas, and of the overlay of `new` and `bare` for the roles designer, critic, builder, scout, lead. Condition: this computer, FORGE_COPIES unset. So no earlier row changes its reuse.
- A host with no folder named: `os.path.isabs` replaced by the POSIX one, `run` and `judge` with the exact arguments of item 3: exit 2, the refusal with `set the variable`, 0 processes started. Not run on a real Linux host.
- EXAMS.md: the block of spec 1.2 is found whole and ends the file; the changed sentence above is there, the old one is gone.
- DoD 3 on my clone: the owner's folder and the clone's root.

## Trail

- Read: the dispatch header, the spec, the brief, the plan review, the whole diff; `arm.py` (`resolve` to `session`, `arm_env`, `harness_env`); `seeded.py` (`load_arms`, `placed`, `preflight`, `judge`, `run_check`, `sessions`, `run`); EXAMS.md 10.5; `make_run.py::make`; `stages.py::__init__`.
- Control on the clean clone: DoD 1 `98 passed, 338 deselected`; DoD 2 `2 passed, 469 deselected`; `git status --porcelain` empty before and after the probes.
- probe 1: `mutate_once.py`, `arm.py`, one name of SESSION_KEYS misspelt, `test_child_env_drops_effort_and_credentials` -> `outcome: survived` (G1 a)
- probe 2: `arm.py`, `harness_env` drops the effort names only, `test_harness_env_drops_the_effort_names` -> `outcome: survived` (G1 b)
- probe 3: `arm.py`, `run_cmd` filters only when no environment is given, `test_child_env_drops_effort_and_credentials` -> `outcome: killed`
