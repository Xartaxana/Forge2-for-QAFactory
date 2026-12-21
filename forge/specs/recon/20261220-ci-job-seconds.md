# CI job seconds, run 50680364172 (main 1cfd1426, push, 20.12.2026)

Measured by the Lead for t-10741LOQ (L-443PGG, W-681LOQ). Command: gh api repos/<owner>/<repo>/actions/runs/50680364172/jobs?per_page=100, step started_at/completed_at per job; setup = from the first step to the start of the ci.py step (checkout, setup-python, setup-go, pip install); work = the ci.py step. Branch protection: gh api .../branches/main/protection -> 403 Resource not accessible by integration (unknown from this session: which checks are required is outside the repo).

```
all-green | 0 | (no ci.py step)
job | total s | setup s (before the ci.py step) | ci.py step s | after s
list | 6 | (no ci.py step)
suppress | 14 | 13 (setup-go 6, pip 3) | 1 | 0
go-fmt | 15 | 15 (setup-go 7, pip 4) | 0 | 0
factory-build | 16 | 16 (setup-go 7, pip 4) | 0 | 0
go-mod | 16 | 16 (setup-go 7, pip 4) | 0 | 0
landing | 16 | 15 (setup-go 7, pip 3) | 0 | 1
rates | 17 | 16 (setup-go 6, pip 4) | 0 | 1
rule-cuts | 17 | 16 (setup-go 7, pip 3) | 0 | 1
universality | 17 | 15 (setup-go 6, pip 3) | 1 | 1
clone | 18 | 16 (setup-go 7, pip 4) | 1 | 1
vulture | 18 | 17 (setup-go 8, pip 3) | 1 | 0
words | 18 | 16 (setup-go 7, pip 4) | 2 | 0
worklist | 18 | 16 (setup-go 6, pip 5) | 1 | 1
carry | 19 | 17 (setup-go 7, pip 4) | 2 | 0
refs | 19 | 16 (setup-go 7, pip 4) | 3 | 0
size | 19 | 18 (setup-go 7, pip 4) | 0 | 1
secrets | 20 | 18 (setup-go 9, pip 3) | 1 | 1
lint | 21 | 18 (setup-go 6, pip 6) | 2 | 1
go-clone | 26 | 18 (setup-go 8, pip 5) | 8 | 0
go-dead | 30 | 13 (setup-go 6, pip 3) | 16 | 1
pages | 32 | 15 (setup-go 8, pip 3) | 17 | 0
go-vet | 33 | 15 (setup-go 8, pip 3) | 17 | 1
go-cognitive | 34 | 16 (setup-go 7, pip 4) | 18 | 0
go-fuzz | 49 | 21 (setup-go 7, pip 7) | 28 | 0
go-errcheck | 54 | 18 (setup-go 8, pip 5) | 35 | 1
go-staticcheck | 74 | 17 (setup-go 8, pip 3) | 57 | 0
install-smoke | 87 | 16 (setup-go 7, pip 3) | 70 | 1
go-crap | 91 | 18 (setup-go 6, pip 7) | 73 | 0
go-test | 97 | 15 (setup-go 6, pip 4) | 82 | 0
go-crap4go | 113 | 17 (setup-go 8, pip 4) | 95 | 1
go-race | 142 | 18 (setup-go 6, pip 6) | 124 | 0
tests | 149 | 17 (setup-go 8, pip 4) | 132 | 0
install-smoke-windows | 184 | 45 (setup-go 20, pip 11) | 137 | 2
go-windows | 264 | 47 (setup-go 23, pip 11) | 214 | 3
crap | 455 | 16 (setup-go 8, pip 3) | 438 | 1
```

Sum over 36 jobs: 2316 runner-s and 26 jobs under 60 s: 627 s, both by the job API's started_at..completed_at (includes the runner's own start); the table's step sums are lower (2218 s, 556 s for the 24 grouped rows, the designer's count). A pull request today also runs the same matrix on push (two runs per commit).

## After the groups: first PR run (L-443PGG)

Run 50697406942 (PR #124, head c86c3313), 14 jobs, seconds from the job API
(`gh api repos/<owner>/<repo>/actions/runs/50697406942/jobs --jq '.jobs[]|[.name,((.completed_at|fromdate)-(.started_at|fromdate))]'`):
all-green 3, list 8, quick-b 51, quick-c 51, go-staticcheck 62, quick-a 66, install-smoke 82, go-crap4go 103,
tests 117, go-race 161, install-smoke-windows 165, go-cover 189, go-windows 246, crap 397; total 1701 s
(before: 36 jobs, 2316 s, run 50680364172). crap ran red on that head (ci.py::run_all complexity 21), fixed in 887d6c41.
A push to the claude/ branch started no run; the PR alone did.

## crap: coverage core (owner's question 21.12.2026, why crap takes over 7 minutes)

The crap job re-runs the whole forge suite under `coverage run` with COVERAGE_CORE=pytrace (crap_ratchet.py::step; no
recorded reason). Measured in a scratch venv with forge/ci-requirements.txt (python 3.12, coverage 7.17.5), tests
test_ratchets.py, test_hooks.py, test_worklist.py (840 passed in every arm), one run each:
no coverage 42.0 s; pytrace 104.6 s; ctrace 85.9 s; sysmon 73.1 s. The json reports of ctrace and sysmon equal
pytrace's: 26 files, executed_lines and missing_lines identical (set compare). Command per arm:
`COVERAGE_CORE=<core> python -B -m coverage run --rcfile=<rc: source forge, relative_files, patch subprocess> -m pytest -q
-p no:cacheprovider <the three files>`, then `coverage combine` (when more than one data file) and `coverage json`.
On CI (PR #125, run 50703182770, job API seconds): crap 213 s with sysmon, against 397 s with pytrace on PR #124
(run 50697406942); tests 158 s in the same run.
