# Does Gobra take the factory's Go packages as they are? No: 0 of 17

Record L-678YTF. The owner asked on 26.12.2026 whether the check of `githubnext/pdd-kit` would be useful for our code and
said yes to this measurement. Gobra is the Go verifier that kit uses; it proves Go "in place for self-contained Go packages".

## The run

- GitHub Actions run 52013517263 of this repository, 26.12.2026, branch `w/probe-gobra-1226` at commit 4a2ce44f (cut from
  main at b099aec3), about 6 minutes. The branch held one workflow that ran on a push to it and was removed after the run.
- The command: `bash measure/runs/20261226-gobra-probe/probe.sh "$RUNNER_TEMP/gobra-probe"`, the script kept beside this file
  as run. It starts Gobra from its makers' container image, the repository mounted read-only.
- Image: `ghcr.io/viperproject/gobra@sha256:75b509bddc95d31953335de568f3cb91e9d66f361835595b4890197518c2eb92`
  (tag `latest`; it prints its version as `Gobra 0.1.0-SNAPSHOT`).
- Every number below is a line of the run's `results.txt`, printed at the end of the job log
  (`gh run view 52013517263 --log`).

## Controls (same tool, same flags, same shapes as the measured runs)

| Control | Expected | Got |
|---|---|---|
| a function with a true contract, verified | exit 0 | exit 0 |
| the same function with a false contract, verified | a failure | exit 1, "Postcondition might not hold" |
| a module of two packages, one importing the other, `--noVerify --module --include` | exit 0 | exit 0 |

## Results

- **Taken as they are (`--noVerify`: parse and type check only): 0 of 17 packages.**
- A full verification of `paths`, `pages_check` and `rows` with no contract added: all three stop at the same parse errors.
- Imports from outside the module that Gobra knows: 6 of 32 (`bytes`, `errors`, `fmt`, `strconv`, `strings`, `time`).
  Not known, among others: `os`, `io`, `io/fs`, `path/filepath`, `encoding/json`, `regexp`, `slices`, `maps`, `sort`,
  `unicode`, `crypto/sha256`. (Secondary: a one-import file each.)

What stopped each package first:

| First error | Packages |
|---|---|
| `paths.go`: "Unexpected reserved word in" (a variable named `in`; Gobra keeps the word for its contracts) | 11: `paths` and the 10 that import it, directly or through another: `cmd/factory`, `changes`, `collect`, `dashboard`, `free`, `install`, `journal`, `knowledge`, `opened`, `stop` |
| the import `io/fs`, for which Gobra has no stub ("Explicit qualifier could not be derived") | 2: `pages_check`, `host_adapter` |
| a number written with digit separators (`1_000_000_000`) | 1: `rows` |
| "no viable alternative at input": a variable named `before` (`secret_rows`), a result named `set` (`local`), a generic function (`testpkg`) | 3 |

The first error only: a package that got past it would meet the next class. Each source line was read after the run.

## What it means

Gobra's grammar and library stubs are behind the Go the factory is written in (go 1.26: generics, digit separators, the
`slices` and `maps` packages), and three ordinary names (`in`, `before`, `set`) collide with its contract words. To prove
even the smallest package one would rename variables, write library stubs for 26 imports and rewrite generic code. With pdd-kit installed,
every unit of the factory would be reported "trusted, with tests", which is what CI already says. Not adopted.

The idea worth keeping from that kit does not need Gobra; see
`forge/specs/recon/20261226-pdd-kit-sabotage-finder-second-pass.md`.
