# CI: where the time of the go-windows and go-race jobs goes, 25.12.2026

Work-list record L-669CWD (owner's word W-820CWD). The two jobs were the longest of every CI run, so they set how long a
landing waits. This file holds the numbers; the decisions are in `forge/specs/20261225-ci-go-speed-lead-decisions.md`.

Carriers. Job and step times: `gh api repos/Xartaxana/Forge2-for-QAFactory/actions/runs/<run>/jobs` (the `started_at`
and `completed_at` of a job and of its steps). Package and test times: the job's log, `gh api
repos/Xartaxana/Forge2-for-QAFactory/actions/jobs/<job>/logs`. The probe: `probe.py` beside this file, run by the job's
row of `forge/ci-jobs.json` in the two measuring runs (commits 17cef5cd and cecc34dc; their heads judged nothing in the
probed rows and were never for landing). Local numbers: this session's cloud container, 4 cores, go1.27.5 linux/amd64.

## 1. Before: six runs of 25.12.2026, seconds

| run | go-windows job | its test step | go-race job | its test step |
|---|---|---|---|---|
| 51787322269 | 237 | 199 | 211 | 196 |
| 51828480495 | 257 | 214 | 256 | 235 |
| 51829105418 (branch w/story-failed-rows, more tests) | 251 | 222 | 315 | 297 |
| 51829959981 | 181 | 151 | 213 | 194 |
| 51830879360 | 502 | 198 | 202 | 188 |
| 51831629732 | 181 | 149 | 213 | 199 |

Every other job of these runs took at most 144 s, but for one `install-smoke` of 289 s (run 51828480495).

The steps around the test step, in the same six runs: job set-up 1 to 2 s; checkout 3 to 7 s on Linux and 11 to 17 s
on Windows (280 s once, run 51830879360: the host's, not seen again in the three runs of this branch); Python set-up
under 1 s; Go set-up 5 to 8 s on Linux and 12 to 19 s on Windows; the post steps 0 to 3 s. So the test step is 82 to 94
per cent of both jobs (39 per cent in the one Windows job with the slow checkout).

The Go build cache of `actions/setup-go` is off in the workflow (`cache: false`): each job starts with an empty build
cache. Go 1.26.0 itself is downloaded in every job (the log: `Successfully extracted go`, then `Adding to the cache`);
that is inside the Go set-up seconds above.

## 2. go-race: one package, and inside it one second of sleep per child process

The test step by package, job 160241679262 of run 51831629732 (198.1 s): `factory/tools/free` 171.1 s,
`tools/knowledge` 43.0 s, `tools/secret_rows` 16.2 s, `tools/dashboard` 14.9 s, the other twelve under 5 s each.
Packages run side by side, so the step is the build plus the longest package.

Probe, job 160249974963 of run 51834231522 (Linux runner, one job, three arms):

| arm | seconds |
|---|---|
| build and link of every test binary on an empty cache, no test run (`go test -race -count=1 -run '^$' ./...`) | 23.0 (cache: 1394 files, 117 MiB) |
| the tests as on that day, on the now warm cache (`go test -race -count=1 -json ./...`) | 171.2, `tools/free` 169.2 |
| the same with `GORACE=atexit_sleep_ms=0` in the environment | 77.4, `tools/free` 76.3, `tools/knowledge` 63.7 |

The cause: every stage of the stub subagent in the `free` tests is the test binary started again
(`factory/tools/free/stub_test.go::turn`), and a process built with `-race` sleeps one second at its exit unless
`GORACE` says `atexit_sleep_ms=0`. The tests had switched that sleep off for their child processes since 18.12.2026
(L-501LOQ: 595 s down to 66 s); the lines that did it were deleted on 22.12.2026 with the rewrite of the stub (commit
cb8b3440), and nothing noticed. Slowest tests with the sleep: `TestCutAtAFailingGate` 59.7 s,
`TestCutAtAKnowledgeOnlyGate` 47.1 s; without it 13.7 s and 12.7 s.

The same locally (container, warm cache, `-count=1`): 183.7 s as it was, 90.8 s with the variable given from outside,
90.4 s with the lines back in `stub_test.go` (commit 6aa755e1). A whole cold run was 204.5 s, a build-and-link-only run
on the warm cache 5.5 s: the build cache is worth at most about 20 s of this job, the tests the rest.

What is left after the fix is processor time: `tools/knowledge::TestRedactedNeverShowsMore` (20,000 random texts
through the redaction, one thread: 37.7 s alone, 62.6 s when `free` no longer sleeps beside it) and `free` itself,
whose tests already run in parallel. Nothing cheap is left there.

## 3. go-windows

The test step by package, job 160241679406 of run 51831629732 (147.4 s): `tools/free` 63.1 s, `tools/changes` 12.5 s,
`tools/dashboard` 9.2 s, `tools/opened` 7.9 s, `cmd/factory` 6.0 s, the rest under 4 s each. The longest package
explains less than half of the step, so the step was probed twice. Runner image windows-2025; its antivirus real-time
protection is off (the probe asked `Get-MpComputerStatus`); the checkout and the runner's temp folder are on drive D,
the system temp folder and Go's default build cache on drive C.

First probe, job 160249974948 of run 51834231522 (arms one after another on one runner, order not rotated):

| arm | seconds |
|---|---|
| build and link only, empty cache in Go's default folder (drive C) | 15.8 (cache: 1626 files, 108 MiB) |
| build and link only, empty cache and Go's temp folder on drive D | 12.7 |
| build and link only again, empty cache on drive C | 13.6 |
| the tests on the warm cache, `go test -count=1 -json ./...` | 68.2, `tools/free` 66.9 |
| the same with the cache, Go's temp folder and the tests' temp folder (TMP, TEMP) on drive D | 40.2, `tools/free` 39.4 |
| the tests as in the fourth row, 12 parallel tests in a package (`-parallel 12`) | 55.6, `tools/free` 54.6; the sum of test times rose from 208 to 427 s |

Build 16 s and tests 68 s do not make the 147 to 222 s of the real step. The real command has no `-count=1`; every arm
above had it. Hence the second probe, the whole command on an empty cache each time, job 160252877095 of run
51835066239 (a slower runner: `tools/free` alone took 94 s where the first probe's took 67 s):

| arm, in the order run | seconds | `tools/free` by its own line | build cache after |
|---|---|---|---|
| `go test ./...`, the command as it was | 271.7 | 115.4 | 1706 files, 181 MiB |
| `go test -count=1 ./...`, cache on drive C | 115.2 | 94.5 | 1648 files, 108 MiB |
| `go test -count=1 ./...`, cache, Go's temp and the tests' temp on drive D | 93.8 | 75.2 | 1648 files, 108 MiB |
| `go test ./...` again, cache on drive C | 282.3 | 113.2 | 1744 files, 181 MiB |

The first `go` command of the job, inside `factory/`, took 16.5 s: it fetches the toolchain (below).

What it says:
- Without `-count=1` the go command prepares a result cache: each test binary logs every file and variable it reads,
  and after the package the go command walks that log and stats the files to build the cache key
  (`cmd/go/internal/test/test.go::computeTestInputsID` in the Go source; read there, its share not measured apart).
  The `free` tests copy the package's data for every test, so the log is long. On Windows this cost about 160 s of
  272 to 282 s. A CI runner starts with an empty cache and throws it away, so nothing ever reads that result cache.
  On Linux the same pair differs by 2 to 3 s (container, plain suite, empty cache: 35.8 and 34.0 s without the flag,
  32.4 s with it), so the Linux rows are left as they are.
- Drive D is faster than drive C on this runner: the tests' temp folders and the test binaries standing there took
  another fifth off (115.2 to 93.8 s; in the first probe 68.2 to 40.2 s for the tests alone). The arms moved three
  things at once (the build cache, Go's temp folder, the tests' TMP and TEMP), so they do not say which of them gave
  the gain. The change keeps only the first two on drive D: the tests' temp path on drive C has a short 8.3 name
  (`RUNNER~1`), a path form that showed a real product fault on 21.12.2026 (review t-11077VOP, F1), and it stays.
- More parallel tests in a package do not help: the tests wait on each other, not on a free slot.

## 3a. Every job that uses Go fetched Go twice

`actions/setup-go` was given `go-version-file: factory/go.mod` and took the `go 1.26.0` line (the log: `Setup go
version spec 1.26.0`, then a download and `go version go1.26.0`). The module also says `toolchain go1.26.12`, so the
first `go` command inside `factory/` fetched that toolchain: the line `go: downloading go1.26.12` stands in the test
step of every job log read (160236536866, 160236536905, 160241679262, 160241679406, 160252877100). On Windows that
first command took 16.5 s (second probe). The tests therefore already ran on go1.26.12; only the first download was
wasted.

## 4. After: the pull request's own runs (pull request 287), seconds

| run | head | go-windows job | its test step | go-race job | its test step | the whole run |
|---|---|---|---|---|---|---|
| 51835066239 | cecc34dc: the race fix alone, the Windows row still on the probe | -- | -- | 116 | 101 | -- |
| 51837362765 | 0da08e38: the whole change, the tests' TMP and TEMP on drive D too (withdrawn after review) | 121 | 93 | 114 | 99 | 161 |
| 51839169529 | 49bf3656: the change as it stands (only Go's temp folder and build cache on drive D), main merged in | 95 | 72 | 164 | 153 | 203 |
| 51840046229 | 07d7776c: the same code, records only added | 105 | 80 | 139 | 129 | 170 |

The whole run is `run_started_at` to `updated_at` of `gh api repos/Xartaxana/Forge2-for-QAFactory/actions/runs/<run>`;
before, the six runs of section 1 took 251 to 366 s (571 s with the slow checkout).

In run 51837362765: `Setup go version spec 1.26.12`, `Found in cache`, `go version go1.26.12` on both runners, and no
`go: downloading` line; Go set-up 5 s on Windows (before 12 to 19 s) and 2 s on Linux (before 5 to 8 s). By package:
go-windows `tools/free` 65.2 s, `tools/changes` 14.6 s; go-race `tools/free` 76.2 s, `tools/knowledge` 68.2 s. The
longest job of the run was go-windows, 121 s; the next ones are the forge suite (107 s) and the Windows install smoke
(96 s).

Windows runners differ: with the tests' temp folders on drive D (the withdrawn form) `tools/free` alone took 39 s (first
probe), 65 s (run 51837362765) and 75 s (second probe) on three runners. With them on drive C, where the change leaves
them, the two probes took 67 s and 94 s, but there the build cache and Go's temp folder stood on drive C too. So these
numbers give no forecast for the landed form; its own runs do.

In run 51839169529 (the change as it stands): go-windows 95 s, `tools/free` 48.1 s, `tools/changes` 11.3 s, Go set-up
5 s, no `go: downloading` line. go-race 164 s, above the goal of 150 s: `tools/free` 118.4 s, `tools/knowledge` 107.0 s,
`tools/secret_rows` 38.1 s, `tools/dashboard` 21.9 s. Every package there is 1.55 to 1.7 times its time in run
51837362765 (76.2, 68.2, 24.6, 12.8 s), the packages main did not touch included, so the runner was slower, not the
tests heavier. Checked from the other side too: the merge of main between the two heads changed 14 files under
`factory/` (`git diff 0da08e38 49bf3656 --stat -- factory/`), and the same race command in the container took 90.4 s
before that merge and 87.2 s at the merged head (warm build cache both times, `free` 79.3 s, `knowledge` 75.1 s).

The floor of go-race: its test step is processor time of two packages that run side by side, `tools/free` (each stub
stage starts a race-built process) and `tools/knowledge::TestRedactedNeverShowsMore` (20,000 random texts, one
thread), plus about 23 s of build. On the four runners seen that is 99, 101, 153 and 129 s of test step, a job of 114,
116, 164 and 139 s (run 51840046229: `tools/free` 102.0 s, `tools/knowledge` 95.1 s; go-windows there `tools/free`
51.2 s). Under 150 s in three runs of four, over it on the slowest runner; the means left is `tools/free` in a job
of its own (the decisions file, Findings handed on).

The red runs of the speed probes, read on 30.12.2026 (row F21 of the retro sweep): 51741878448, 51741894122 (sha a27f4dd1b)
and 51744802536 (sha 6896cb0af) are defects of tests met under load, none of the probe itself, and each is mended in main:
`test_scan_one_process_for_odd_blobs` (a broken pipe) by f40c79cf4 (L-663XHI); two tests that met git's `maintenance.lock`
and one that read a start time left by an earlier test by L-662XHI.
