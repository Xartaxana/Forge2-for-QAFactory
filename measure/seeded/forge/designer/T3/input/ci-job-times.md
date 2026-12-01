# Spec: ci.py prints the wall time of every job (r0)

## 1. Frame

Goal: every job line of `ci.py` in the run path ends with the job's wall time `(<s> s)`, one decimal, so a slow job is seen without a stopwatch. The job list, `matrix` and `check` stay as they are.
variety: none -- one tool, one output line shape; no language, project or case reaches it by another road.

## 2. Cards

### C1. job lines carry the wall time
owns: forge/tools/ci.py::run_all, forge/tests/test_ratchets.py
Change: `run_all` takes the time before and after each job's `subprocess.run` and prints `ok   <id> (<s> s)` and `FAIL <id> (exit <n>) (<s> s)`; the closing `failed:` and `not built:` lines are unchanged.
test:
1. an `ok` line of a passing job ends with ` (<s> s)`, one decimal.
2. a `FAIL` line of a failing job keeps `(exit <n>)` and then carries ` (<s> s)`.

## Forks

forks: none

## Readers

ci.py's run output is read by people; by pre-push::run_ci, which reads only the exit code; by .github/workflows/ci.yml, which runs `ci.py --only` and reads no line; and by forge/tests/test_ratchets.py, whose run-path test calls `ci.main` and matches job lines as substrings of the output (`h in o`) and whose check test matches only the text before the first ` (`, so a time tail in parentheses is safe.
