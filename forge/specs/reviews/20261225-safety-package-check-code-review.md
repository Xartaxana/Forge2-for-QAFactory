# Code review: package check at `free start` (critic t-11044OKF, 25.12.2026)

**Verdict: fit_with_fixes.** 0 blocker, 2 fix, 1 note. Reviewed: f979f01f (`w/t-11044OKF`) against origin/main 1a9a0474. No fix changes logic; F1 is a comment, F2 is pull request text, F3 is spec text. I propose no second code review if they are taken as written.

"Program run" below means: I built the package from the reviewed head, installed it in a scratch project and ran the installed executable.

## Findings

**F1. fix, does not block. The comment of `factory/tools/install/state.go::Approved` is now misleading.**
- It says of "every store command": "nothing is hashed per command (W-691IMT item 1)". `free start` is a store command and now hashes the package.
- The same sentence in `project.go::openStore` was corrected in this diff (plan finding F10). This is its twin, the only one left: a search for `hashed`, `hashes nothing`, `per command`, `no later command` over `factory/` finds these two places and unrelated text.
- It belongs in this diff. The file is outside the builder's owns, so the coordinator adds it. The story-flow branch changes no file of `factory/tools/install`, so there is no conflict.

Replace the comment above `func Approved` with:
```go
// Approved is the package identity of every store command: the tree the install checked, read from the receipt. It hashes
// nothing (W-691IMT item 1); only `free start` compares the files with that tree (Unchanged). The running package must stand
// where the install put it (G3: the place check hashes nothing).
```

**F2. fix, does not block. The invariants touched are not named.** `factory/RULES.md` (Changing the factory) wants them in the commit or the report. The commit message has only its title, and the report as passed to me names none. Put this in the pull request text, below its first line "Land only after the trap run named below":

> Invariants touched. AR-4: a refusal prints no absolute path; when the package folder does not open, only the cause is printed. AR-9: the refusal names two ways on, a new install and work without the factory, and is printed with no redactor. AR-15: the secret table keeps all its rows. AR-27 and AR-28: a package that cannot be read whole is refused, never passed. AR-29: the code compares two sums and does not judge what a change means. Only `free start` hashes the package.

**F3. note. Two statements of the spec do not match the code as built.** The code is right in both; the coordinator corrects the spec.
- Section 2.4, E15, says a start through a linked `.light-factory/factory` succeeds. Program run on Linux: exit 1, `run the installed factory copy`, nothing written, with equal and with changed files. The executable resolves its own real path (`main.go::main`), so `install.Approved` refuses first. A caller that passes the link's path to `run`, as a test does, skips that step (by reading). Replace the row with:

> | E15 `.light-factory/factory` itself replaced by a link to another folder | refused before the comparison, whether or not the files are equal: the program finds its real path outside `.light-factory/factory`, and `install.Approved` answers "run the installed factory copy" (measured on Linux with the installed program) | I3 |

- Section 10, first bullet, says the comments of `state.go` "stay true". Replace the bullet with:

> - A separate file `unchanged.go`, not a function in `state.go`: that file reads the receipt and hashes nothing, and the comment of `Approved` names the one command that compares.

## The builder's two notes

- **Raw close error: correct as it stands, no fix.** `os.Root.Close` cannot return an error in go1.26.12: both implementations (`root_openat.go`, `root_noopenat.go`) end in `return nil`, and the first drops the result of `syscall.Close`. The defer is the form spec 2.1 step 1 asks for and the package uses throughout. If a later Go returned an error there, the start would still be refused with exit 1, never passed.
- **`Approved`:** yes, it misleads; F1.

## Edges

| edge | result | shown by |
|---|---|---|
| E1 | start goes on, stderr empty | test, program run |
| E2 changed / added / removed | words A, exit 1, stdout 0 bytes, nothing written | test (changed); program run (added, removed) |
| E3 absent / junk receipt | the existing text | program run |
| E4 link, named pipe | words B with the name | program run |
| E5 `--onboard` | checked | test, program run |
| E6 stop | the stop's line only | program run on a changed package |
| E7 unreadable file, subfolder, whole folder | words B; "the folder itself: permission denied"; no absolute path | program run without the root override |
| E8 `START.md` removed / `bin` a file | words B with the cause | program run / test |
| E9 table broken / masks all | words A in full | test, both; program run (broken) |
| E10, E11 | not noticed; `START.md` says so | reading |
| E12 | no exec bit in a row | `TestExecBitOutsideDigest`; Windows not run |
| E13 empty folder, `.git` folder | start goes on | program run |
| E14 changed back | start goes on | program run |
| E15 | refused, safer than the spec | program run; F3 |
| E16 install in flight | its states match E2, E3 and E7 | reading; no concurrent install run |

Table 2.3: refused arguments give exit 2; a bare `free start` gives exit 1 on a changed package and exit 2 on an intact one (program run). `free status` answers on a changed package (test). A bogus `free next` reached its own refusal, not the package's. A file name with a newline stays on one line, quoted.

## Would a wrong implementation pass the test?

- Hashing and refusing on every command: no (probe c). The redactor put back: no (probe b). No check at all: no (probe a).
- `--onboard` never refused: no; each change runs with it and wants exit 1 (reading).
- A file written before the refusal: no; the snapshot differs (reading). `testpkg.Snapshot` does not list empty folders, so a new empty folder would pass; my program runs compared folders too and found none.
- The check after `prepare`: red if it runs only when `openStore` succeeded, because the `{` row then prints "invalid table". A form that runs it regardless of the error would stay green; `prepare` writes no file, so the only loss is an extra line on some projects. Not a finding (reading).

## Probes

On a byte copy of the worktree (`diff -r` empty, status clean), through `forge/tools/mutate_once.py`, test `TestStartRefusesAChangedPackage`. Each control passed.

- probe a, the `startsRequest` block removed: red, `outcome: killed` -- `data/secret-patterns.yaml []: secret-patterns.yaml: invalid table; restore the installed package`
- probe b, `report(changed, s.Redact)`: red, `outcome: killed` -- `data/secret-patterns.yaml []: <secret>` (the `.+` row)
- probe c, `startsRequest` returns true: red, `outcome: killed` -- `[free status]: exit 1: no request was started: ...`

After them the target equals the worktree's file, and both trees are clean.

## Verdict lines

- spec 2.1 `Unchanged`: fit -- steps 1 to 5 as written; the refusal and words A and B equal the spec byte for byte (script comparison).
- spec 2.2 the call: fit -- the snippet and the place are as given; `cmp` is not imported.
- spec 2.6 `START.md`: fit -- the base file with the two spec wordings applied equals the built file exactly.
- spec 3 the comment: fit -- both lines exact; no code changed.
- edges: fit_with_fixes -- F3, spec text only.
- tests: fit -- one story, 39 lines against 43, 0.08 s, one loop of three changes, no table over `Unchanged`; expected words come from the spec; the door is opened; three probes killed; no duplicate row (`TestInstalledRequest` holds only the missing receipt).
- size: fit -- 35 + 8 = 43, recounted, under the plan's 50. No line to cut: `unread` has two callers, and the refusal's lines are one text wrapped. Every store command's parser already refuses an empty list (exit 2 for all five), so `len(args) > 0` is only a guard against a panic; the spec gives it and it costs no line.
- one road: fit -- one verb, one sum reader (`tree`), one receipt reader; no project, language or harness branch.
- factory node: fit -- the spec answers `project differs:`, `free agent:` and the harness question; the check runs before any profile is read.
- otherwise: fit -- tried: a pipe (kind of entry), an unreadable folder (result), a bogus verb and a bare `start` (first word). Each ends in a refusal with a move, or runs as before.
- VARIETY: fit -- no project value is read; an unknown package state is a safety refusal with two ways on.
- architecture: fit_with_fixes -- F2. `ApprovedDigest` has one producer, `install.Approved`.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F1. No second implementation: `tree(`, `receiptTree(` and `local.Cause` are reused. `local.PackageDefect` is a different refusal, a bad release.
- CODE QUALITY: fit -- longest new function 16 lines, nesting 3 at most, no dead branch, names true.
- scope and hygiene: fit -- only the five owned files; no non-ASCII character or CR in added lines or the commit message; no harness name; no new dependency.
- owner's measure: fit -- small code, no advice on the harness, no sandbox. A whole `free start` took 0.02 s here (small package, Linux).

class completeness: surface of F1 is "a comment that says no command hashes"; neighbours walked: `openStore` (corrected), `receiptTree`, `tree`, `START.md` (corrected). Surface "a path printed in a refusal": a file, a subfolder, the whole folder, an odd name; none absolute. Siblings: `stopFactory` prints with no redactor too; `Run` and `stageCopy` use the same `tree`, unchanged.

replacement texts: F1, F2, F3 re-read; not re-read: none.

## RULES walk

The builder's own walk was not in the dispatch or the commit, so I could not check its text. My walk, by heading:
- Minimal code: 43 lines on an existing reader.
- Refusals and doors: exit 1 for state; the test opens the install door.
- Text shown to a person: plain, no internal id.
- Contracts between code and roles: stdout empty on every refusal.
- Identity and evidence: no new state is recorded.
- Delivery and reporting: no absolute path.
- Measurement and money: no model text is added to a good start; `START.md` grows, as the spec states.
- Writing factory code: standard library; no new verb; `TestNamedVerbsAreShipped` green.
- Universality; One action, one way: see the lines above.
- Continuity between stages: an unreadable package never passes.
- Changing the factory: F2.

Negative claims sampled:
- "`free` is the only store command with the verb `start`": `"start"` over `factory/**/*.go` hits one command table, `free.go::subcommands` (the control); the other hits are record kinds and `transcript.go::printedCommand`.
- "No harness name": 0 hits in added lines; the same search finds names in `project_test.go` (control).
- "Story-flow does not touch these files": 0 of the five; 81 files on that branch (control).

## Not checked

Windows; hashing time on a slow disk; a concurrent install; node M1. The branch is not on origin, so no CI run exists; the ratchets are judged there.

## Trail

Read whole: the spec, the plan review, `.claude/agents/critic.md`, `factory/RULES.md`, `forge/TESTING.md`, `mutate_once.py`, the diff, `tools/install/*.go` except its test, `project.go`, `main.go`, `project_test.go`, `local/refusal.go`, `testpkg`. In part: the frame spec (Grep, AR lines), `version.go`, `adapter.go::Session`, this task's journal lines and header, Go's `os/root_*.go`.

`cd factory && GOTOOLCHAIN=go1.26.12 go test ./tools/install/ ./cmd/factory/ ./tools/secret_rows/ -count=1`, on the byte copy of the reviewed head:
```
ok  	factory/tools/install	0.062s
ok  	factory/cmd/factory	0.610s
ok  	factory/tools/secret_rows	1.210s
```
`gofmt -l` on the three folders: empty. `go vet`: exit 0.

Scratch: `/tmp/claude-0/s/877197350660/scratchpad/t-11044OKF-2` (`copy`, `release`, `proj`, `edges.sh`). No git state was changed.
