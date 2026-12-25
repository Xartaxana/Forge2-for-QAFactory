# Code review: emergency stop, node N1, the stop flag (t-10964XKW)

Reviewed: `git diff 896a1da1..afb14d3d` (builder t-10962XKW, card L-589NRG) against `forge/specs/20261224-emergency-stop-spec-r4-n1.md` ("the spec", the Lead's copy). Verdict: **fit_with_fixes** -- 0 blockers, 1 major, 3 minor.

"The built program" below is `cmd/factory` built from the diff and from 896a1da1, each installed into a scratch git project.

## Verdict lines

- node N1, the diff as a whole: fit_with_fixes -- one false "stopped" of the `stop` command itself (finding 1, fix before merge); no command was found that runs under a flag it should obey
- fail-closed (question 1): fit -- 19 refused argument lists tried under a flag: each exit 1, stdout empty, the bytes of `.light-factory` (package left out) unchanged; the look stands before the only `c.run`
- the way out (question 2): fit -- every state either lifts or names the way by hand
- no flag (question 3): fit -- 26 calls of the old and the new program compared: only the usage line and the `.gitignore` line differ
- rows 3, 4, 5, 11 (question 4): fit -- each fails when its behaviour is killed (Probes)
- rows 6, 8, 14, 15 (question 5): fit_with_fixes -- N1 may ship without all four; row 15's work needs an owner (finding 3)
- CI-only checks (question 6): fit -- errcheck, cognitive, dead, clone, staticcheck: 0 findings each
- texts, START.md, `mechanisms.json` (question 7): fit -- T1 to T8, the START item and the row equal the spec byte for byte, each in its place
- `factory/RULES.md` pass (question 7): not judged in full -- the dispatch quotes no pass; the negative claims it does quote hold (Spot-checks)
- silent choices, Windows estimate (question 8): fit_with_fixes -- both choices are the safe way; the estimate is right, the spec's row is not (finding 4)
- tests: fit_with_fixes -- findings 1 and 2; the expected values come from the spec; no duplicate row; no row to cut
- fit to the spec: fit_with_fixes -- the spec contradicts itself at the point of finding 1
- seams: fit -- one call at the start of `free.go::status`; `Usage` and `subcommands` untouched; the eight keyed table rows keep their order and values
- one road: fit -- no language, project, harness or case is named; one look for all commands
- factory node: fit -- `project differs:`, `free agent:` and the harness answer stand in the spec and hold for the code; no host profile is read
- otherwise: fit_with_fixes -- cases tried: a FIFO, a link to a real file, a dangling link, 4097 bytes, a folder with a file (all stand); a work folder with mode 000 or 444 (stands); eight `stop` at once (one sets, seven print the standing line); `stop --lift=false`, `--lift --lift`, `stop x` (exit 2, nothing done); a failed look while setting (wrong: finding 1)
- VARIETY: fit -- no axis value is read; nothing stops on an unknown project shape
- DUPLICATION AND CONSISTENCY: fit -- one known twin: `dashboard/page_test.go::snapshot` and `testpkg.Snapshot`, its move already in L-641XKW; otherwise none found: grepped `user\.Current`, `LastIndex\(`, `Lstat\(filepath.Join`, `stopped\.json` over `factory`; dupl gives 0
- CODE QUALITY: fit -- no function near 60 lines or 3 nesting levels, no dead branch
- volume: fit -- 241 code lines, 166 of them in `stop.go` (imports, texts and comments included); the only spare code is the first look in `set`, which finding 1 removes
- invariants: fit -- frame section 1: refusal has a usable door (row 1 opens it), every state has a way out (row 4), an unknown is never a pass (row 3; broken only by finding 1), a normal request reads the same (row 13). The commit names axis 1 alone, not these
- exclusions that stay: `version`, `install`, `stop` (`whileStopped: always`), `free status`, `journal tickets` (`ReadOnly`) -- carrier: spec item 6. No ratchet row is raised
- hygiene: fit -- no CR, no non-ASCII character in the added lines
- class completeness: walked every caller of `Standing` (`refusedByStop`, `installPackage`, `sayStopped`, `set`, `lift`, `unflag`) on a look that fails; only `set` turns it into a false success

## Findings

**1. Major, fix before merge. `factory/tools/stop/stop.go::set`. `factory stop` says "stopped" with exit 0 when no flag was written.** Failure class: `spec`.
`set` first asks `Standing`, which answers yes on ANY failed look. That is right for a command that must be refused and wrong for the command that sets the flag.
Input, on the built program as a non-root user: no flag, `.light-factory` with mode 000, `factory stop`. Output: `The factory is stopped in this project (who and when: not readable)...`, exit 0, no file. When the folder can be read again, `factory` commands work, and the person was told they would not. The second look after a failed `Create` has the same hole.
The spec contradicts itself here: item 1a and item 4 lead to this, while its `otherwise:` row "setting the flag" says "any other failure: T2".
No row tests a failed set; the coverage profile shows T2's line never runs.

Fix, code. No new function, state or write path; one condition replaces another and one branch goes. In `set`:
- delete the first block, `if line, stands := Standing(root.Work); stands { return say(out, line) }`. `Create` opens with `O_EXCL` and changes nothing that stands, so the first stop still keeps its time;
- replace the comment and the block after the successful `Create` with:

```go
	// judged by what stands there now, not by the kind of the error: another stop may have been first.
	// Only a look that succeeds counts: a look that fails would tell the person of a stop that was never set.
	if _, look := os.Lstat(filepath.Join(root.Work, name)); look == nil {
		line, _ := Standing(root.Work)
		return say(out, line)
	}
```

Fix, test. In `stop_test.go::TestEveryShapeStandsAndLifts`, replace the last block (from `work, _ := project(t) // a path the system refuses`) with the lines below, and import `factory/tools/paths`. It is red on afb14d3d, because `set` returns nil there:

```go
	work, _ := project(t) // a path the system refuses to look at is not "no flag", and a stop there is not set
	refused := paths.Root{Project: work, Work: work + string(rune(0))}
	line, stands := Standing(refused.Work)
	if err := set(refused, &strings.Builder{}); !stands || !strings.Contains(line, unread) || err == nil || !strings.HasPrefix(err.Error(), "the factory is not stopped: ") {
		t.Fatalf("refused look: %v %q %v", stands, line, err)
	}
```

Fix, room for it (tests 240, code 241 now). In `project_test.go::TestStopHoldsEveryCommand`:
- flatten the switch: `case l.works && (code != 0 || c.name == "free" && !strings.Contains(out, id)):`, then `case !l.works && (code != 1 || out != "" || errs != line+"\n"):`, then `case !l.works && !maps.Equal(...)`. This drops the inner `if` (2 lines);
- drop the `door :=` line and put its expression in place of `door` in the `invoke` below it (1 line).

By my count this gives 240 test and 240 code lines; recount with `git diff -U0`.

Fix, spec (the Lead). Item 1: drop step a; step d becomes "When `Create` fails, look at the name by `os.Lstat`. The look succeeds: item 2. It fails: error T2, exit 1."
I traced this fix by reading and did not run it: my three probe runs were spent.

**2. Minor, same round. `stop_test.go::TestEveryShapeStandsAndLifts`, the line `if err := put(flag); err != nil { t.Skip(err) }`.** It skips ANY shape that cannot be made, so a file or folder shape that fails to be written shows as a skip, not a red. The spec allows a skip for links alone.
Fix: `if err := put(flag); err != nil && shape == "dangling link" {`. Any other failed `put` then fails at the next assertion, where nothing stands. No line added, no product logic.

**3. Minor, before dispatch Z1 is cut. `forge/specs/20261224-emergency-stop-spec-r4-n23.md`, Z1. Nothing walks the later verb `free ceiling` under the flag.** The spec of N1 says row 15 walks it, and row 15 is not written. The code is safe today, because `free.ReadOnly` allows the one word `status`. The walk fails for a new command with no lists, not for a new verb.
Fix (owner: the Lead, inside L-589NRG): add `factory/cmd/factory/project_test.go` to Z1's files, with the row "in `TestStopHoldsEveryCommand`, the list of `free` gains `to(false, "ceiling", "--set", "stages=50", "--task", id)`". One test line, no logic. In N1's spec, change "(row 15 walks it)" to "(row 1 walks it, added by Z1)".

**4. Minor, spec text only. The spec, section 6, `otherwise:` row "the install target's work folder".** It says a plain file in the folder's place gives the standing line. That holds on Linux. On Windows Go counts `ERROR_PATH_NOT_FOUND` as `fs.ErrNotExist` (`syscall_windows.go::Errno.Is`), so nothing is said, as the builder estimated. This is the safe side: no flag can stand under a plain file, and the installer gives its own refusal.
Fix: add to the row "(on Windows nothing is said: no flag can stand there)". No code.

## The four rows not written

| row | held elsewhere | ship without it |
|---|---|---|
| 6, stopped twice | not by a test. By `O_EXCL` in `local.Store.Create`: overwriting needs another writer call. Built program: same bytes, exit 0 | yes |
| 8, none to lift; outside a project | not by a test. Built program: T3 and exit 0; the "no root" error and exit 1 | yes: a fault here is a wrong sentence, not a command let through |
| 14, `accountName` | in part: `goodName` is held by row 5. By reading, `HOST\ann` gives `ann`; a bad name can only spoil the bracket, the stop still stands | yes |
| 15, `ReadOnly` | all of today's verbs by row 1; the empty list is refused earlier by `c.check` | yes, with finding 3 |

No written row is weaker than these; none should be cut for them. The untested failed set was a stronger gap than any of the four; finding 1 closes it.

## Probes

`python3 -B forge/tools/mutate_once.py --root <copy t-10964XKW-1>`, target `factory/tools/stop/stop.go`, package `tools/stop`. Status was clean before and after each run; each control was green. The role's cap is three runs, so the first carries two kills at separate assertions.

| run | mutant | control | result |
|---|---|---|---|
| 1, row 3 | `Standing`: `errors.Is(err, fs.ErrNotExist)` -> `err != nil` | PASS | killed: `stop_test.go:68: refused look: false ""` |
| 1, row 4 | `fullFolder`: `len(entries) > 0` -> `< 0` | PASS | killed: `stop_test.go:59: full folder: ... cannot be removed (directory not empty)` |
| 2, row 11 | `unflag`: the look after the removal ignored | PASS | killed: `stop_test.go:81: (it is still there): true <nil>` |
| 3, row 5 | `goodName`: bound 65 and no line-end check | PASS | killed: `stop_test.go:98`, for `a\nb` and for 65 characters |

## Spot-checks

| claim | check | result |
|---|---|---|
| every row of the table passes the look | `run` read; 19 refused lists on the built program, `register --print`, `knowledge add/set/stale` and `dashboard show` beyond the test's lists | true |
| unreadable states | non-root: flag 000; folder 555, 444, 000; parent 000 | commands refused in each; a failed lift gives T6 and exit 1; parent 000 gives `Find`'s error |
| `stop` depends on nothing | receipt removed, `knowledge.yaml` broken | both forms exit 0 |
| nothing in a folder or behind a link is deleted | a folder with a file; a link to `/etc/passwd` | the file stays; only the link goes |
| unparsable install arguments say nothing | `install.CheckArgs` is the same `parse` and refuses first | true, unreachable by `run` |
| an unknown command, `--help`, no arguments under a stop: exit 2 | read, run | usage only, nothing runs |

Considered, no finding: on Windows `Errno.Is` also counts a lost network path as "no such name". For a command to run, a network share must drop between `Find` and `Standing` and return before `openStore` calls `Find` again. Read in Go's source, not run.

## Trail

Read whole: the diff, the spec, `factory/RULES.md`; r3 sections 1, 2, 9, 10, 11; `project.go`, `verbs_test.go`; `local/store.go`, `options.go`, `refusal.go`; `paths.go`.
In part: the plan review of N1 (its middle was cut in my output), the spec of N2 and N3, `main.go`, `project_test.go`, `install.go`, `swap.go`, `journal/commands.go`, `free.go`, `json.go`, `dashboard/end.go`, `page_test.go`, `go_checks.py`, `budgets.json`, L-641XKW, Go's `os/user` and `syscall`.
Run: `go_checks.py errcheck|cognitive|dead|clone|staticcheck --root <copy>`; the narrow set (four packages ok); `go vet` for Windows (clean); the probes; both programs in scratch projects (`t-10964XKW-1` to `-4`, `-bin`).
Not run: `go-crap` (its metric needs the whole test set's coverage) and the universality scan (it refuses Python 3.13 here); CI judges both.
