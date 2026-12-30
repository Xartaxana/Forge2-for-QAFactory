# Review of L-669CWD (go-windows and go-race faster): plan and code, head 0da08e38, task t-11077VOP

verdict: blocker -- one blocking finding (F1): moving TMP and TEMP takes from the Windows job the path form that showed a real product fault on 21.12.2026
failure_class: recon (D6 says no test names the case; a test and a product comment both name it)

The rest is fit. The two questions of the task: every package still runs under both jobs (yes); a red test can pass unseen (not through the exit road; but a class of product fault the Windows job used to turn red would now stay green, F1).

## Findings

F1 (blocks). `.github/workflows/ci.yml`, step `if: runner.os == 'Windows'`; decision D6; surface: the path form of the temp folder the factory tests build their worlds in.
- D6 says the short 8.3 name and the drive were "accidents of the runner, not cases any test names". Not so. `factory/tools/free/ask_test.go::TestAskFileThroughALinkedWorkRoot` says "a Windows temp folder behind a junction or a short name was 40 red tests on CI of t-10755IMT", and `factory/tools/free/ask.go::questionFile` says the same of "a short 8.3 name on Windows". The fix is commit a2bfecbe.
- That fault was found because ordinary tests ran under `RUNNER~1`. The test that names it was written afterwards, with the fix.
- Reproduced here with a link in place of the short name (both make a temp path differ from its resolved form). Tree of a2bfecbe^ (the fault present), `go test -count=1 -v ./tools/free/`: plain temp folder, exit 0, 134 passed, 0 failed; temp folder reached through a link, exit 1, first failures `--file must be a file inside the request's folder`. So with a temp path already in its resolved form the fault is green.
- The remaining explicit rows use junctions, another form, and cover the ask road only. 117 `TempDir` lines in 35 test files used the short form; 4 of those lines resolve it at once, the others passed it raw. No other Windows job replaces this: `install_smoke.py` applies `realpath` to its temp folder.
- Fix: leave TMP and TEMP as the runner gives them; keep GOTMPDIR and GOCACHE on the work drive. The step's `run:` line becomes:
```
        run: python -B -c "import os; e = os.environ; t = os.path.join(e['RUNNER_TEMP'], 'go-tmp'); os.makedirs(t, exist_ok=True); open(e['GITHUB_ENV'], 'a').write('GOTMPDIR=%s\nGOCACHE=%s\n' % (t, os.path.join(e['RUNNER_TEMP'], 'go-build')))"
```
  and the last sentence of the workflow's head comment becomes:
```
On a Windows runner Go's own temp folder and build
# cache stand on the runner's work drive, faster there than the system drive (same record); TMP and TEMP stay the runner's:
# their short 8.3 form (RUNNER~1) is a path form that showed a real fault on 21.12.2026 (t-10755IMT).
```
- Cost: the goal should still hold. The second probe has `-count=1` alone at 115.2 s of test step on a slow runner; with about 28 s of other steps (run 51837362765: 121 - 93) that is about 143 s. Estimate, not verified: GOTMPDIR and GOCACHE without TMP were never measured; the next CI run measures it.
- D6, its paragraph under (c) and the README's drive D sentences need the same correction.

F2 (does not block; fix in this round). `forge/specs/20261225-ci-go-speed-lead-decisions.md`, D3, last sentence: "Go's toolchain switch still fetches the pinned one: slower, never another toolchain" is false. The toolchain line is a minimum (`forge/tools/factory_build.py::toolchain` says so). Input: an empty version on a runner whose own Go is newer. Output: the newer Go runs. Seen here: go1.27.5 is installed and `go env GOVERSION` inside `factory/` prints go1.27.5, not go1.26.12. And with both lines absent there is no pin to fetch. Replace the sentence with: "The lines give nothing only when `factory/go.mod` has neither line; then no version is pinned and the job runs the runner's own Go." No code change is needed: the state is not reachable from the present file, and `factory_build.py::toolchain` refuses a go.mod without exactly one toolchain line in the factory-build row.

F3 (does not block; fix before the landing). `measure/runs/20261225-ci-go-speed/README.md`, section 4, in the working tree (after the reviewed head): the literal placeholder line `AFTER_ROWS` stands under the table. Replace it with the next run's row or delete it. The rows of 51837362765 describe the TMP form; after F1 they need a new run beside them.

## Edges

E1: fit -- `./...` is kept in both commands and the race command is unchanged; no build tag, skip or package list is touched. `go list ./...` gives 17 packages, 16 with tests; only the two `unix` files are tagged, as before.
E2: fit -- `-count=1` forbids reuse of a result. A failing `go test` still gives exit 1 through `tool_result` and `report`; the probe that swallows the exit code is killed. The race row has no `-count=1`, but its cache starts empty in its own job.
E3: fit -- the race runtime reads GORACE before any Go `init`. Checked with a late race (200 ms after the test ends), three runs each: no variable, 3 of 3 red; set by `init`, 3 of 3 red; set outside the process, 0 of 3 red. A caller's own `atexit_sleep_ms` is kept, other GORACE options are kept and appended to.
E4: fit -- the coordinator's red line is a real assertion failure, not a build error. Limit: the test reads this process's environment, not a stage's; `turn` passes `os.Environ()`, so the two agree today. A caller that sets the option itself hides the loss; CI does not.
E5: fit, with F2 -- run on scratch files: toolchain present `1.26.12`; absent `1.26.0`; both absent, empty; `toolchain default`, `1.26.0`; a trailing comment gives `1.26.12 // pinned`, which should stop the set-up step red rather than run another Go (estimate, not verified). The file is held to LF by `.gitattributes`.
E6: blocker -- F1. The rest holds: the step is limited to Windows, a failure in it fails the job before any check, it creates the folder and it writes four well-formed lines (run here with a `D:\a\_temp` value). Same drive as the checkout: no test names two drives.
E7: fit -- the parts from `permissions` to `jobs` and from `all-green` to the end are equal to origin/main's (diff empty).
E8: fit -- `git diff origin/main 0da08e38 -- forge/ci-jobs.json` is 0 bytes.
E9: fit -- `test_ci_setup_steps_in_workflow` is green; the replacement text of F1 was put through the same expression, 0 names found.

## Decisions

D1: kept -- the measurement under E3 confirms its reason: the outer variable really hides a late race, the `init` does not.
D2: kept -- none of the three neighbour branches touches `stub_test.go`, `ci.yml` or `go_checks.py` (searched).
D3: kept, its last sentence corrected (F2).
D4: kept -- the release build compares GOVERSION with the pin exactly, so the double download costs time only.
D5: kept -- 2 to 3 s is no reason to change the Linux rows.
D6: overturned in part -- TMP and TEMP stay (F1); GOTMPDIR, GOCACHE and the place (a workflow step, `RUNNER_TEMP`) are kept.
D7: kept -- the history may not be rewritten and the head restores the job list.

## The four questions

1. Decisions: only D6 (in part) is overturned; D3 needs a sentence.
2. "The tests ran on go1.26.12 before and still do": supported. Before: the log line `go: downloading go1.26.12` from inside `factory/` appears only when Go switches to that toolchain. Now: the exact version is installed, equal to the pin, so no switch is needed; the README quotes `go version go1.26.12` on both runners. A second carrier: `factory_build.py::toolchain` compares GOVERSION with the pin, and `install_smoke.py` calls that build on Windows too. Unproven from here: I read no log; no test step prints its own version.
3. The temp move: a drive, no test names two (`paths_test.go::TestRelVolumeRoot` takes whatever volume the temp has; `opened_test.go` uses a literal `C:/x`). A short 8.3 name: yes, lost (F1).
4. `factory/RULES.md` and commit 6aa755e1: no breach found. The root cause is named, a case fails without the fix, no timeout or retry was widened, no product code changed.

## Standing lines

Fit to the spec (Q1): blocker -- F1 against "no check weakened".
Silent points (Q2): fit_with_fixes -- F2.
Seams (Q3): fit -- additive; the init stands before TestMain, nothing reordered.
class completeness (Q4): walked the temp path's form (short name, link, junction, drive, length), the version line's form (present, absent, default, comment, CRLF), the other `go test` commands, release.yml, the other test packages that start their own binary (only `free` does). Left on purpose: release.yml (D4) and the Linux rows (D5), both right.
Tests (Q5): fit -- one new behaviour, one test, 6 lines; no duplicate (GORACE occurs nowhere else in factory/). The Windows flag needs no test: it is a constant.
Duplication and consistency (Q6): none found: grep of GORACE, atexit_sleep, toolchain. The workflow's `sed` is a second reader of the toolchain line beside `factory_build.py::toolchain`, but it runs before Go exists and a wrong value is caught by that comparison; accepted.
Code quality (Q7): fit -- none found: read every changed line; no function over the limits.
Hygiene (Q8): fit -- no CR in the added lines; no Cyrillic in the branch's commit messages.
Ratchets (Q9): fit -- no ratchet row is added or raised.
Architecture (Q10): fit -- no AR invariant is touched; job list and its reader unchanged. VARIETY: fit -- an unknown version neither blocks nor is hidden, after F2's text.
Judgment into code (Q11): fit -- none.
One road (Q12): fit -- the Windows step is keyed on the runner, not on a project or a language.
Factory node: fit -- a test file only; `project differs:` and `free agent:` are answered n/a with a reason, harness: any, nothing shipped changes.
otherwise: fit_with_fixes -- version neither line: F2; GORACE set with other options: appended to, kept; a runner with no second drive: RUNNER_TEMP is used and nothing breaks; temp under a short name: F1.
residuals: none left for anyone to pass on; F1 to F3 are fixes of this round.
replacement texts: F1 (step line, comment), F2 (sentence) re-read; not re-read: none. The F1 step was run in bash here (exit 0, two lines written, folder made, `go env` reads both, one `free` test passes) and parses as YAML to the same text; not run on Windows.

## Probe

Runner `forge/tools/mutate_once.py --root <scratch clone of 0da08e38>`; the session's tree was dirty and no tree was named, so a clone was used and never edited by hand. Three runs, the cap:
- `go_checks.py::tool_result`, `if proc.returncode:` to `if False:`, test `test_go_checks.py::test_checks`: outcome killed (5 failed, 39 passed); control green.
- `ask.go::questionFile`, `paths.Canon(rec.Dir)` to `filepath.Abs(rec.Dir)`, twice (plain and linked temp): outcome invalid both times (my mutant did not compile, `undefined: filepath`); they prove nothing. F1 rests on the run of the historic trees instead.

## Trail

- Read: the diff of the three files; the decisions file; the README and probe.py; go_checks.py; ci.yml; release.yml; ci-jobs.json; TESTING.md items 1 to 8; RULES.md by search and its heading Writing factory code; stub_test.go whole; paths.go; ask.go::questionFile; ask_test.go, paths_test.go and project_test.go in part; commits a2bfecbe, cb8b3440, 6aa755e1, 2422dd20.
- `git diff origin/main...0da08e38 --stat -- forge/ci-jobs.json | wc -l` -> 0
- `python -B -m pytest forge/tests/test_ratchets.py forge/tests/test_go_checks.py -q -p no:cacheprovider` -> `323 passed in 9.67s`
- `go vet ./tools/free/` -> clean; `go test -count=1 -run TestStagesSkipTheRaceExitSleep ./tools/free/` -> ok, also with `GORACE=halt_on_error=1`
- Historic trees (`git archive`, package `free` only), top-level tests:

| tree | plain temp | temp through a link |
|---|---|---|
| a2bfecbe^ (fault present) | exit 0, 134 pass, 0 fail | exit 1, 0 pass, 8 fail lines |
| a2bfecbe (fault fixed) | exit 0, 135 pass, 0 fail | exit 1, 134 pass, 1 fail (`TestGroupsMinutesAndSubfolder`, cause not looked into) |

- The search for a drive, a volume or a short name in the tests of factory/: the hits are named above; positive control, a seeded file with `RUNNER~1` and `VolumeName`, 2 of 2 lines found.
- One command was refused by the hook foreign_write (`git checkout` inside a scratch clone, read as the main checkout); it was dropped, the clone already stood at the head.
- Not judged: Windows itself, any job log, the CI run's result.
