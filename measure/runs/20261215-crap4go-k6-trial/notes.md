# crap4go against our go_metrics on the factory profile (card C1-9, key K6; W-566PGG)

Measured 2026-12-15 by the Lead session b7dfdfe3 on a byte copy of `factory/` from the review tree `w/review-fix1` at cf8bde308e1a9150e0ea7f9739134f223e2b9999. Go go1.26.12 (`GOTOOLCHAIN`), `GOFLAGS=""`, `GOWORK=off`, `GOENV=off`.

## Commands

- crap4go: module `github.com/unclebob/crap4go` at `v0.0.0-20260521190544-bee16dbdadb4` (the proxy's latest on 15.12.2026, no releases), `go install .../cmd/crap4go@<that version>` with a scratch GOPATH; run with no arguments inside the factory copy. It runs `go test ./... -coverprofile=target/coverage/coverage.out` itself. Output: `crap4go-report.txt`.
- go_metrics: built from `forge/tools/go_metrics` of the same tree; run inside the factory copy with `-profile target/coverage/coverage.out` (the same profile crap4go wrote) and a budgets copy with `crap_limit` and `go_cyclomatic` ceilings set to 0, so that every function is printed as a finding with its scores. Output: `go_metrics-limit0.txt`.
- The comparison: a Python parse of both outputs, joined by function name (crap4go prints `Recv.name`, go_metrics prints `file::Recv.name`).

## Result

| what | result |
|---|---|
| functions reported | crap4go 31, go_metrics 31 |
| same complexity and same CRAP (within 0.05) | 31 of 31 (one pair, `pageChecker.checkFile`, joined by hand: CC 10, 25/28 = 89.3 %, CRAP 10.1 in both) |
| differences | 0 |
| hand count, three functions of `factory/cmd/factory/main.go` | `checkPages`: 1 + if + `&&` = 3, covered 4/4, CRAP 3; `usage`: 1 + range + if = 3, covered 4/4, CRAP 3; `main`: 1 + if + if = 3, covered 0/7, CRAP 3^2 * 1 + 3 = 12. Both tools print these numbers. |

Reading: K6's premise holds for both tools on the factory: the scores equal CRAP = c^2 (1 - p)^3 + c, with the cyclomatic count checked by hand on three functions. go_metrics needs no change for a per-function list: the zero-limit budgets copy gives one.

## Not settled here

- crap4go carries no licence file; its README ends "Copyright (c) Robert C. Martin. All rights reserved." Whether the forge may download and run it in its CI is the owner's call (a work-list record `--for owner`); until her word it is not added to CI.
- Not measured: forge/tools/go_metrics as a measured module (L-446PGG); run time of crap4go on CI.
