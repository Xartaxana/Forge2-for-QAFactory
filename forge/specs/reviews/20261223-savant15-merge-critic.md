# Critic: merge of the Savant 1.5 exam branch into main (t-10826PUV)

Merge 28641201, parents 283ecf12 (main) and 0a2f2458 (branch), base 77057666. Scope: what the merge decided. Overall: fit_with_fixes, 0 blocking, 3 fixes before merge (F1 to F3).

## Verdicts

1 run_cmd effort env: fit_with_fixes -- the code does what the decision says (measured with a gateway env and both names set in the parent), but no test holds it (F1), and the name test is case-sensitive (F2)
2 fingerprint: fit -- `effort` always, `endpoint` only when the spec has one; the mutant that drops `endpoint` is killed
3 launch fields and load_arms: fit -- the three tables are the union of both parents; endpoints and effort are independent checks, so their order only picks which refusal prints first; the real arms.yaml loads
4 test_seeded.py: fit -- both refusal tables are whole; the only lines not from a parent are the changed key list and its comment, and the new expected value follows from decision 2
5 refs.json: fit -- the 12 allow rows the branch added and all of main's changes are in; no duplicate row, no row invented
6 EXAMS.md 10.3 line: fit_with_fixes -- true that effort does not reach the model; the default `high` has no carrier and "result.md says so" is no instruction (F3)
lost lines of either parent: fit -- none in the 7 files both parents changed; every other file equals its one changed side
silent merge, effort x endpoint x --jobs: fit -- every exam launch path goes through spec_for, fingerprint and run_cmd; see the walk
TESTS: fit_with_fixes -- the merge's one new behaviour, effort names removed from a given env, survives its mutant (F1)
ONE ROAD: fit -- the merge adds no provider, model or project name to a branch; gateway models are data rows of arms.yaml
FACTORY NODE: fit -- not a factory node: the merge's own decisions are all in measure/ and forge/
VARIETY: fit -- the merge adds no block and no silent default; an unknown effort level is refused at load, as in main
DUPLICATION AND CONSISTENCY: fit -- none found: grepped `EFFORT`, `arm.run_cmd|fingerprint|child_env|fill(` and `LAUNCH_REQ` over *.py; one place removes effort names, one builds the fingerprint
CODE QUALITY: fit -- no new function, no added nesting, no dead branch
ratchets: fit -- refs.json allow 19 -> 31, all 12 from the branch and accepted there; legacy 9 -> 10 is main's own; the merge raises nothing itself
class completeness: walked: env source (parent, given), name case, judge / version / examinee calls, dry probe, reuse, score compare, snapshot line, threads, the prepared road (N1)

## Findings

F1. Fix before merge, not blocking. forge/tests/test_seeded.py:1413 (`test_child_env_has_no_effort_override`), measure/tools/arm.py:374. The row calls run_cmd with no env, which is main's old behaviour. Mutant: a given env keeps the effort names (`if env is not None or k not in ...`). It survives this row and `test_endpoint_env_reaches_the_examinee_only`. Failure it lets through: CLAUDE_CODE_EFFORT_LEVEL=max in the shell, a gateway run, child_env copies it, the examinee's harness runs with an override while the fingerprint says `medium`.
Fix: run the same assertion for both sources, `env=None` and `env=dict(os.environ)`, in the same test. No new test is needed.

F2. Fix before merge, not blocking. measure/tools/arm.py:374. Surface: comparing environment names. child_env compares names case-insensitively (arm.py:330, `k.upper() not in gone`; P13 in the tests); run_cmd compares exact case. Measured on Windows: an endpoint row with env `claude_effort` reaches the child as CLAUDE_EFFORT. The parent env is safe, since os.environ upper-cases names on Windows. Only a hand-written arms.yaml row can trigger it, so the risk is small.
Fix: `k.upper() not in (...)`.

F3. Fix before merge, not blocking. measure/seeded/EXAMS.md:230.
- "SubQ runs at its own default (`high`)": the only carrier found is one sentence of the exam's own result.md:24, which names no source. The line also covers the 1.4 and latest rows. Name the source, or label it `estimate, not verified`.
- "result.md says so" reads as a fact about one report. The list a future runner follows, EXAMS.md:256 ("result.md of a Savant exam adds: ..."), does not name effort, so the next report can print `effort medium` for Savant with no note.
Fix: add to the list at :256 "that the effort of the Savant rows is the flag passed, not the effort run", and let :230 point there.

## Seam and class notes

Walk of the places where the two sides meet:
- spec_for (seeded.py:618-635): `effort` goes into every spec, `env`/`unset`/`endpoint` only into the examinee's. Measured on the real arms.yaml for subq-savant-1.5: command spec has effort medium and an endpoint; judge spec has effort medium and none.
- Dry probe and reuse (arm_rows, matches): the probe uses the same spec_for, so both fields are compared. Rows written before the merge have no effort and are never reused; that is W-363's intent and includes the Savant bare runs of 20261222.
- judged_now compares the judge's model, not its effort. No gap: run and judge take the one launch.effort, and an arm row at another effort is already refused.
- score's mismatch allows only rules_bundle to differ, so effort and endpoint both count.
- --jobs: main's changes add no shared state. check_effort runs once at load, before the pool; ex.endpoint is set before the pool; run_cmd builds a new dict per call and never writes os.environ.
- version_command holds no `{effort}`; it runs on the parent env less the effort names.

N1. Outside this merge (main's own code, accepted apart; a non-goal here). `arm.py launch --prepared` does not go through run_cmd: arm_env (arm.py:718) drops only the three token names, harness_argv (:1212) passes no `--effort`, and draft_print's fingerprint (:1095) has no effort field. Two arms launched from shells with different effort overrides compare equal. Proposed node for the Lead to open: effort on the prepared road (W-363's class, topic measure). The merge neither made nor widened it.

## Spot-checks

- No line lost: a count of every line in base, both parents and the result, for the 7 files both sides changed (refs.json, test_score.py, test_seeded.py, EXAMS.md, arms.yaml, arm.py, seeded.py). Every deviation is a line of the conflict places shown by `show --cc`. Positive control: the same count prints the changed fingerprint lines and the new EXAMS line. The other files of the 5767 paths: 0 differ from their changed side.
- refs.json: branch rows missing from the result are 6 allow and 8 legacy, all base rows that main removed; real losses 0.
- The gateway drops effort: KEPT (chat_gateway.py:29) has no `output_config`; the exam log has 2285 calls with `output_config` in `dropped` and 351 side calls with `metadata` only.
- Line ends of the five files: LF in index and worktree, as attributes ask.

## Probe

Tree clean before and after (`git status --porcelain` empty). Control: `test_seeded.py -k "effort or endpoint or fingerprint"`: 17 passed, 327 deselected. Runner: `forge/tools/mutate_once.py --root <tree> --target measure/tools/arm.py`.
1. run_cmd keeps effort names of a given env, test_child_env_has_no_effort_override: control 1 passed, mutant 1 passed, `outcome: survived` (F1).
2. The same mutant, test_endpoint_env_reaches_the_examinee_only: control 1 passed, mutant 1 passed, `outcome: survived` (F1).
3. fingerprint without endpoint, test_fingerprint_carries_the_endpoint_only_when_there_is_one: FAILED on the assertion `(None, None) == ('endpoint', 'endpoint')`, `outcome: killed`.

## Trail

Read: `show --cc 28641201` for the five files; both parents' diffs of seeded.py, arms.yaml and test_score.py, and the branch's of arm.py; arm.py 217-400, 445-495, 718-721, 1094-1125, 1195-1228, 1395-1481; seeded.py 68-80, 205-262, 535-720, 785-1000, 1155-1210, 1245-1275, 1440-1460; test_seeded.py 410-460, 517-570, 1359-1417; EXAMS.md 110-120, 222-256; chat_gateway.py 29, 195-212.
Not rerun: the full files and CI (the builder's layer: test_seeded.py 343 passed, 1 failed, the failure fixed since; the Windows-only failures of test_score.py and test_refs.py are taken from the dispatch, not checked). The pull request's CI run was not read.
