# CI, the go-windows and go-race jobs faster: decisions of the cloud coordinator, 25.12.2026

Session 457aa655 (cloud; the Architect's model on a Lead-class track). Work-list record L-669CWD, opened by the owner's
word W-820CWD. Goal: each of the two jobs under 2.5 minutes of wall time on a usual run, with no check weakened. The
numbers and their carriers are in `measure/runs/20261225-ci-go-speed/README.md`; this file holds what was decided and
why. Every item marked `decided` is a reversible technical decision of this session, until the Architect's or the
owner's word.

## What the measurement showed

- Both jobs are their test step (82 to 94 per cent of the job). The build is small: 23 s for the race build on Linux,
  13 to 16 s on Windows, on an empty cache.
- go-race: one package, `factory/tools/free`, took 171 s of the 190 to 235 s, and most of that was sleep. Each stage of
  the stub subagent in its tests is the test binary started again; a process built with `-race` sleeps one second at
  its exit by default. The tests had switched the sleep off for their child processes (L-501LOQ, 18.12.2026); the lines
  were deleted with the stub's rewrite on 22.12.2026 (commit cb8b3440) and no check noticed.
- Every Go job downloaded Go twice: `actions/setup-go` read the `go 1.26.0` line of `factory/go.mod` and installed
  1.26.0, then the first `go` command inside `factory/` saw `toolchain go1.26.12` and fetched that toolchain
  (the log line `go: downloading go1.26.12`, in every Go job read).
- go-windows: the command had no `-count=1`, so the go command prepared a result cache: it logs every file a test
  reads and stats them all after the package. On Windows that was about 160 s of a 272 to 282 s run of the whole
  command (115 s with the flag, same runner). A CI runner throws the cache away, so the work was for nothing. The
  runner's system drive is also slower than its work drive: with the tests' temp folders, Go's temp folder and the
  build cache all on the work drive the same run took 94 s. Only Go's two folders were moved in the end (D6).

## The means of the brief, in its order of preference

- (a) A build cache that hits. Not built. decided: the whole build is 13 to 23 s, a restored cache (117 MiB, about 1,400
  files for the race build) would have to be fetched and unpacked first, and a cache needs `-count=1` everywhere and a
  key that stays honest; the gain is a few seconds at best for a new mechanism in the workflow.
- (b) The same work not done twice. Done for the Go download: the workflow hands `actions/setup-go` the toolchain
  version of `factory/go.mod`, so the second download is gone in every job that uses Go. The tests run on the same
  toolchain as before, go1.26.12 (before: by Go's own switch; now: installed directly).
- (c) Slow tests repaired. Done for go-race: the sleep is off again for the stub's stages, in
  `factory/tools/free/stub_test.go`, and `TestStagesSkipTheRaceExitSleep` in the same file fails when it is lost.
  Done for go-windows: `-count=1` in its command (`forge/tools/go_checks.py`), and on a Windows runner Go's own temp
  folder and build cache on the runner's work drive (one step of the workflow, every Windows job). The tests' temp
  folders (TMP, TEMP) stay where the runner puts them (D6).
  More parallel tests in a package were tried and gave nothing (55.6 s against 40.2 s).
- (d) Splitting a job's packages into two jobs. Not needed, not built.

## Decisions

- decided (D1): the sleep is switched off in the test file, for the child processes only, not in `go_checks.py` for
  the whole race run. A variable given to the whole `go test -race` would also take the one-second wait from each test
  binary itself, where it lets goroutines a test left behind still show a race; the child processes are the stub
  subagent, and that is the state a critic accepted on 18.12.2026. It also makes a local race run of the package fast.
- decided (D2): the edit under `factory/` is confined to `stub_test.go`, which no neighbour branch touches (checked:
  `git diff --name-only origin/main...origin/<branch>` for `claude/great-archimedes-7y3ajg`, `w/story-flow`,
  `w/story-failed-rows`). No product code and no other test file is changed.
- decided (D3): the version for `actions/setup-go` is read from `factory/go.mod` by two `sed` lines in the workflow
  (the `toolchain` line, else the `go` line), not written as a number: one home for the version. The lines give
  nothing only when `factory/go.mod` has neither line; then no version is pinned and the job runs the runner's own
  Go. (Corrected after review t-11077VOP, F2: the first text said Go's switch would still fetch the pinned
  toolchain; the toolchain line is a minimum, a newer installed Go wins.)
- decided (D4): `.github/workflows/release.yml` keeps its `go-version-file` line. It has the same double download, but
  it is the release road (card C1-8), it is not on the path of a landing's required check, and its build is held to
  the pinned toolchain by `factory_build.py::toolchain` either way. dropped: the release workflow's double download --
  no landing waits for it.
- decided (D5): `-count=1` goes to the Windows command only. On Linux the same pair differs by 2 to 3 s of about 35
  (measured in the container), so the rows `test`, `race` and the coverage run of `crap` keep their commands: no
  change without a measured gain. The flag changes nothing about which tests run: with an empty cache no result was
  ever reused, and with the flag none can be.
- decided (D6, overturned in part by review t-11077VOP, F1): Go's own temp folder (GOTMPDIR) and build cache (GOCACHE)
  move by a step of the workflow, for every job on a Windows runner, not by code in `go_checks.py`: where a runner's
  fast drive is, is the runner's fact, and the tools stay free of it; the other Windows job (the install smoke) gains
  too. The step names no drive: it uses the runner's own temp folder (`RUNNER_TEMP`), so on a runner whose temp is on
  the system drive it changes nothing. The tests' temp folders (TMP, TEMP) are NOT moved. The first form of this
  decision moved them too and called the short 8.3 name of the runner's temp path (`RUNNER~1`) an accident no test
  names. That was false: `factory/tools/free/ask_test.go::TestAskFileThroughALinkedWorkRoot` and
  `ask.go::questionFile` name it; on 21.12.2026 it turned 40 tests red on CI and showed a real product fault (fixed in
  a2bfecbe), and most tests still build their worlds under that raw path. A temp path already in its resolved form
  would have left that class of fault green, so the move was a weakened check and is withdrawn; its price was not measured apart: the probes moved all the folders at once
  (README, section 3), and two CI runs stand on different runners.
- decided (D7): the two measuring heads (17cef5cd, cecc34dc) stay in the branch's history: the branch may not be
  rewritten, and their probe is the carrier of the numbers. The job list is byte-equal to main's again at the head.

## Walk of factory/RULES.md for the edit of `factory/tools/free/stub_test.go`

- Writing factory code, "every fix goes to the root cause, with a case that fails without it": the cause is named in
  the commit and in the comment above the `init`; the case is `TestStagesSkipTheRaceExitSleep` (checked on a copy with
  the `init` removed: it fails there and passes in the tree). No timeout was widened and nothing is retried.
- Minimal code: 5 lines of set-up and one test of 5 lines; no product code.
- Every other heading (Refusals and doors, Text shown to a person, Contracts between code and roles, Identity and
  evidence, Delivery and reporting, Measurement and money, Universality across projects, One action one way,
  Continuity between stages): not applicable, the edit is test set-up and changes no behaviour of the factory.
  `project differs:` n/a -- package-internal (a test file). `free agent:` n/a -- nothing an agent runs changes.
- Changing the factory, invariants touched: none of the frame's; the test binary's own race detection is unchanged
  (the variable is set after this process read it, for its children).

## Findings handed on (not changed in this round)

- The goal (each job under 150 s) holds for go-windows in every run after the change (95 and 105 s) and for go-race on a usual
  runner (114, 116 and 139 s), not on a slow one: run 51839169529 gave 164 s, every package 1.55 to 1.7 times slower than
  in the run before it (README, section 4). The next two items are that job's floor; work-list record L-671VOP
  carries them. Not split here: the brief allows a split only when the cheaper means give under a third, and they
  gave over 40 per cent.

- `tools/knowledge::TestRedactedNeverShowsMore` (20,000 random texts, one thread) is 38 to 70 s under `-race` and is
  now the second longest thing in go-race, close behind `free` (77 s). Fewer texts would weaken it, so it was left; if
  go-race must go lower, this test and the processor time of the `free` stages are the floor (about 100 s of test
  step: 23 s build, 77 s tests).
- `free` under `-race` is processor time now: each stub stage starts a race-built process. It grew from 66 s
  (18.12.2026) to 77 s (25.12.2026) without the sleeps as tests were added; the story-flow branches add more
  (run 51829105418, branch `w/story-failed-rows`: 297 s of test step before this change). When it passes about two
  minutes again, the means left is (d), `free` in a job of its own.
- The `go-cover` entry runs the plain Linux suite twice in one job (the `test` row with `-cover`, then the `crap` row
  with `-coverprofile`): 83 to 144 s, under the goal, outside this record. A feed like the one between the forge
  suite and its `crap` row would make it one run.
- `.github/workflows/release.yml` still fetches Go twice (D4).
- The workflow log warns that `actions/checkout@v4`, `actions/setup-go@v5` and `actions/setup-python@v5` target
  Node.js 20 and are forced onto Node.js 24. Not touched here.
