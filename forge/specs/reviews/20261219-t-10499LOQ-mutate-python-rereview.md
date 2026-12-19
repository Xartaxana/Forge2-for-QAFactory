# Re-review t-10514LOQ: t-10499LOQ mutate_once Python road, fix round 2, head b9e9bd50

critic: t-10514LOQ; reviewed: `git diff 85e51c2a..b9e9bd50` (w/t-10499LOQ) against fixes 1-6 of forge/specs/reviews/20261219-t-10499LOQ-mutate-python-review.md; tree /home/user/wt/t-10499LOQ; brief pk-1/c15.brief.md. Scope: the fix diff only (non-goal: the refs red on test_arm_prepare.py comes from the base).

## Verdict lines

- forge/tools/mutate_once.py: fit -- fix 1 is done: `target.suffix != ".py"` now sits in the PY_DIRS refusal (:108), and probe P2 kills it. Fix 2 is done: only the part before the first `::` is path-checked (:112-113), and probe P3 kills a re-added `"::" in func`. Fix 3 is done as the Lead called it: the last non-empty stdout line must fullmatch a pytest summary, or the result is `invalid`. pass = rc 0, passed >= 1 and failed 0; fail = rc 1 and failed >= 1; everything else is invalid (:73-82).
- .claude/agents/critic.md: fit -- fix 4 is done: "at least 300000 ms, which covers control plus mutant". No other carrier of the old 120000 ms probe timeout remains in .claude or forge md (grep below).
- forge/tests/test_mutate_once.py: fit_with_fixes -- fix 5 is done: six refusal rows, each asserting its message and the absence of `control:`, so no control phase ran. Three new probe rows cover a whole parametrized function and a `[a::b]` param id. Fix A: the summary-line rule of fix 3 has no row, and probe P1 survived.
- tests (Q5): fit_with_fixes -- killing power: 2 of 3 mutants were killed (P2, P3). P1, in the load-bearing new behaviour of fix 3, survived, and it is not an equivalent mutant (see A). Every expected value has its source: the refusal table carries `expected from: L-116 edges 1-2`. There is a row per behaviour and no duplicate row: the `test_params` rows differ in selection (whole function vs one param id) and outcome. The world is built once (module fixture `pytree`). There is one new table and no new file. The file runs 17 rows in 3.66 s. On the builder's `tests not written` lines, the timeout row stays dropped (allowed: it needs a 120 s wait). The "1 error with nested prose" row was dropped with the reason "control fails first", and that reason does not hold (see A). That row is stronger than any written row for fix 3, because it guards the one door fix 3 exists for.
- one road: fit -- unchanged from the first verdict. There is one runner and one restore for both languages, and no language, project or case is branched in the fix diff. Exclusions that stay: none.
- factory node: n/a -- this is a forge tool.
- VARIETY: fit -- an unknown suffix is now refused (`invalid`, exit 2), not defaulted to the Python road. An unrecognised last line (an interrupt, an internal error, "no tests ran") is `invalid`, never a pass. No stage is stopped.
- architecture: fit -- no AR-n is touched. Producer and reader of the outcome line, and of the timeout clause, stay in step.
- DUPLICATION AND CONSISTENCY: fit -- none found. Grep for a second pytest summary parser: `[0-9]+ passed|1 passed` over forge/tools and forge/hooks hit only mutate_once.py (as in the first verdict, the diff adds no parser elsewhere). The path resolver `inside` is still the one resolver for target and `--test`.
- CODE QUALITY: fit -- py_test is 23 lines with nesting 1. Every new branch is reachable: an empty stdout gives `""`, which fails the fullmatch. There is no unread result. `not counts.get("failed")` on the pass branch is redundant when rc is 0, but it is the Lead's literal rule and not a lying name.
- ratchet rows: none added or raised. CI: the branch is not pushed, so there is no CI run to read.
- similar:/friction: not attached to this dispatch, so I cannot check them against the diff (request below).
- class completeness: I walked the summary-line surface: last line vs nested prose, mixed counts ("1 failed, 1 error", "1 passed, 1 warning"), the long-duration suffix `(0:01:10)`, "no tests ran", empty stdout, and fixture error vs failure. I walked the node-id surface (`[a::b]`, `Class::method`, outside path via `../`), the target surface (suffix, roots, test-file names, untracked or ignored), and the neighbour sentence in critic.md (timeout). Commit-message fix 6 is done: "axis 1: covered (one runner and one restore for Go and Python; crap is CI's ...)". The leftover is fix A.
- probe: 3 runs through the runner with `--root /home/user/wt/t-10499LOQ`. P1 survived (finding A). P2 and P3 were killed (assertion lines, not import). The tree was clean before and after, and the sha256 equals HEAD (704d6c355c72768c...).

blocking findings: 0. failure_class: n/a (not a blocker).

## Findings

A. test_mutate_once.py:107-116 (test_python_probe table) has no row that reaches the summary-line rule (mutate_once.py:73-77). Probe P1 replaced `summary.split(" in ")[0]` with `result.stdout` in the counts line. That restores the first round's whole-stdout reading, and all 6 test_python_probe rows still pass (`6 passed` at control and mutant, `outcome: survived`). The mutant is not equivalent. Witness, in scratchpad t-10514LOQ-1: a fixture that prints `1 failed in 0.01s` and then asserts `gate.allowed()` gives `1 passed`, rc 0 at control. With `return False` it gives rc 1, line 15 of stdout `1 failed in 0.01s` (captured setup stdout) and last line `1 error in 0.01s`. The head code calls that `invalid`. The P1 mutant and the first-round code both call it `killed`, which is a fixture error counted as a kill. So the builder's reason "control fails first" is refuted: the control passes. Fix: add to the pytree test_gate.py a fixture `guarded` that prints `"1 failed in 0.01s"` then `assert gate.allowed()`, plus `def test_fixture(guarded): pass`. Add the row `("forge/tests/test_gate.py::test_fixture", "return False", "invalid", 2)`. This is one row in the existing table and one world, so the budget is unchanged. Blocks merge: no. Fix in this round, or the Lead records the gap; the decision is the Lead's.

## Seam and class notes

- The refusal row for an ignored target asserts `"probe: Command"`, which is any CalledProcessError text. Its killing power comes from `"control:" not in output`: dropping the `ls-files --error-unmatch` check would reach control. So the row holds, and its message part is generic. This is not a finding.
- The `.git/info/exclude` row for ignored.py keeps `git status --porcelain` empty for the probe rows' clean-tree assertion. I checked it: 17 rows are green, and the tree is clean after.
- The OUTSIDE row builds `os.path.relpath(RUNNER, pytree)`. On a host where tmp and the repo sit on different drives, relpath raises ValueError at the test. On the owner's Windows host both are on C:, so this is not a finding.
- Mechanical layer: the brief carries no builder DoD tails and no `similar:`/`friction:` lines. I ran the DoD's own pytest (below). Request to the Lead: attach the builder's tails before acceptance.

## Spot-checks

- pytest 9.1.1 accepts the node id `test_params[a::b]` (row green). The whole function `test_params` gives `2 passed` / `2 failed`, so the Lead's ">=1 passed" rule takes it.
- No other carrier of the probe timeout: `grep -rn "120000" .claude forge --include=*.md` (excluding reviews and recon) gave 0 hits. Positive control, the same shape for `300000`, hit .claude/agents/critic.md:66.
- No reader of the old message "--target must be a file under": a grep over *.py and *.md gave 0 hits. The new text hit mutate_once.py:109 and test rows :131-132 (positive control).

## Trail

- Read: brief c15; the first verdict (whole); `git diff 85e51c2a..b9e9bd50` (3 files, +40/-11); mutate_once.py 1-179 at head; commit messages of 85e51c2a and b9e9bd50.
- Control: `git status --porcelain` empty; `python -B -m pytest forge/tests/test_mutate_once.py -q -p no:cacheprovider` -> `17 passed in 3.66s`; status empty after.
- Witness for A (scratch tree, not the review tree): control `1 passed in 0.00s rc=0`; mutant rc=1, `7: print("1 failed in 0.01s")`, `15:1 failed in 0.01s`, `18:1 error in 0.01s`.
- P1: `--target forge/tools/mutate_once.py --old 'summary.split(" in ")[0])}' --new 'result.stdout)}' --test forge/tests/test_mutate_once.py::test_python_probe` -> control `6 passed in 3.40s`, mutant `6 passed in 3.42s`, `outcome: survived`, exit 0.
- P2: `--old 'if target.suffix != ".py" or not target.is_file()' --new 'if not target.is_file()' --test forge/tests/test_mutate_once.py::test_python_refuses` -> mutant `forge/tests/test_mutate_once.py:141: AssertionError` (`assert 0 == 2`, the notes.txt row probed to `survived`), `1 failed, 5 passed in 0.75s`, `outcome: killed`.
- P3: `--old 'if not sep or not func or not inside' --new 'if not sep or not func or "::" in func or not inside' --test forge/tests/test_mutate_once.py::test_python_probe` -> control `6 passed in 3.30s`, mutant `:122: AssertionError` (`assert 2 == 0`, `probe: --test must be path::name ...`, the `[a::b]` row), `1 failed, 5 passed in 2.89s`, `outcome: killed`.
- Process note: P2 and P3 went out in one message and may have overlapped in the same tree. The runner's clean check, post-control check and sha256 restore all held. The final status is empty and the sha256 of mutate_once.py equals `git show HEAD:` (704d6c355c72768c...). Each outcome is independent of the other mutant: no refusal row has `::` in its function part, and every probe row targets a `.py` file. Next time I run them in sequence.
- Hygiene: CR count 0 in all three files at 85e51c2a and b9e9bd50; `git diff --check 85e51c2a..b9e9bd50` exit 0.
