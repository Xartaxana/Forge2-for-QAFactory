# Plan review: emergency stop r4, part A, node N1 (t-10960XKW)

Reviewed: `forge/specs/20261224-emergency-stop-spec-r4-n1.md` at 2d2fecf4 (called "the draft"). Code: `factory/` = c6b645a (`git diff --stat c6b645a -- factory` is empty).

## Verdict lines

- node N1, the draft as a whole: fit_with_fixes -- 5 major, 6 minor, 0 blockers; each fix is a text edit of the draft, no redraft
- calls and signatures (question 1): fit -- all exist as named; `DecodeJSON` refuses an unknown key; no import cycle (compiled)
- the look in `run` (question 2): fit -- all 20 argument lists of row 1 run on a scratch copy, every outcome as stated
- fail-closed (question 3): fit_with_fixes -- findings 1 and 2; no state the person can never lift
- items 10 and 11 (question 4): fit_with_fixes -- both inside r3 and the plan; the code of item 10 goes red on CI (finding 3)
- fork F5 (question 5): fit -- (a), the same as the Lead's K7; T8 must say more (finding 2)
- texts and START.md (question 6): fit_with_fixes -- findings 2 and 7; every command and flag named exists after the node
- volume (question 7): fit_with_fixes -- findings 5, 6, 8
- tests: fit_with_fixes -- findings 4, 5, 6, 8, 9
- one road: fit -- no harness, language, project or case is named; one look for all commands
- factory node: fit -- `project differs:`, `free agent:` and the harness answer are present and hold
- otherwise: fit_with_fixes -- cases tried: a later command (refused), a FIFO or a link under the name (stands), a full disk (T2), 65-character name (`unknown`), `stop --lift --lift` (exit 2, nothing done), an error of `Find` (passes: finding 1)
- VARIETY: fit -- no axis value is read; nothing stops on an unknown project shape
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- finding 5; for `os/user` none found: grep `os/user|user.Current` over `factory` 0 hits, control `"os/exec"` 7
- CODE QUALITY: fit_with_fixes -- finding 3; no function near 60 lines or 3 levels as prescribed
- class completeness: walked the look's error roads (`Find`, `Lstat`, read, decode), the flag's shapes (empty, foreign, oversize, folder, link, irregular file), all printed doors of `status`, all nine commands; left: none
- probe: none -- a plan gate, no diff

## Findings

Major = fix in the draft before dispatch X. Minor = same round, one line each.

**1. Major. Section 2 item 5, `refusedByStop`; section 6 `otherwise:` row "no project around". An error of `Find` lets the command run.** `if err != nil { return nil }` skips the look. `project.go::openStore` then calls `Find` a second time. Input: a flag stands, the first `Find` fails on a passing fault (a sharing or rights error from `Lstat` or `EvalSymlinks`), the second succeeds. Output: `free next` hands a brief under the stop. That is an unknown read as a pass.
Fix: `return err` in place of `return nil`. The person sees no change: every command that reaches this line begins with the same `Find` in `openStore`, reported alike, exit 1 (on the copy `TestUsageBeforeStore` stays green). Change the comment to "Outside a project the error of `Find` is the refusal, the one the command itself would give", and the `otherwise:` row to "`Find` fails for any cause | that error is the refusal; a command that may run under the flag is not asked".

**2. Major. Section 3, T8; item 7. Under the flag `free status` tells an agent to do a step, and T8 is not true.** Output of `free status --task <id>` with a step in flight (row `part_in_flight`): "Its chat or its worker is gone: give that brief file again to a subagent with a fresh context (with no way to start one, do this one step yourself)". This is no `factory` command, so neither the code nor T8 holds it: the work goes on under the stop. T8 is also false as written: the list prints `go on: factory free status --task <id>`, which does work.
Fix, T8: `Below is where the work stood. Until the person lifts the stop, start or go on with no step named there; of the commands named there only factory free status works.` Add to item 7: "T8 speaks for the steps too: `part_in_flight` offers one that needs no `factory` command." This stays inside K7: nothing is left out, one line.

**3. Major. Item 10, the code block. It fails the CI job `go-errcheck`.** errcheck v1.30.0 `-blank` on the copy: `cmd/factory/project.go:41:14: fmt.Fprintln(stderr, "x")`. That linter runs only on CI, so "If a linter refuses" leaves the builder to guess.
Fix: the line becomes `report(errors.New(line), nil) // said, not refused: a broken factory is repaired without lifting the stop`; delete the sentence "If a linter refuses ...".

**4. Major. Section 4, row 3. The fail-closed branch of `Standing` has no row.** In every input of row 3 `Lstat` succeeds. A `Standing` that answers "not standing" on any `Lstat` error passes all 16 rows, against item 4 ("any other error included, means standing").
Fix: add to row 3 the input "a work path the system refuses: `Standing(work + "\x00")`", expected as the rest of the row; row 4 leaves it out (nothing to lift). Measured: `Lstat` gives `invalid argument`, not `fs.ErrNotExist`.

**5. Major. Section 4, helpers; rows 2 and 13. `workTree` is a third copy, and row 13 has no helper.** `dashboard/page_test.go::snapshot(t, roots...) map[string]string` already returns every file with its bytes. Row 13 needs the same in package `free`, where only `run_test.go::sum` exists (one file, `stages.jsonl`), and the draft names nothing.
Fix: move `snapshot` to `factory/tools/testpkg` as `Snapshot(t testing.TB, roots ...string) map[string]string`; `page_test.go`, row 2 and row 13 call it; delete `workTree`. Add `factory/tools/testpkg/copy.go` and `factory/tools/dashboard/page_test.go` to section 1.

**6. Minor. Section 4, row 7 cannot fail where it stands.** `stop.Run` cannot reach `knowledge.yaml` or the receipt: package `stop` imports neither reader. The real risk is a table row wired through `project(...)`, which only the program's entry shows.
Fix: move row 7 to `project_test.go`, through `run`: remove `install.json`, break `knowledge.yaml`, then `stop` and `stop --lift` both exit 0. Section 1: `stop_test.go` holds rows 3 to 6, 8, 11, 14; `project_test.go` rows 1, 2, 7, 12, 16.

**7. Minor. Section 3, START.md item.** "`factory free next --task <id>` then goes on from where the request stood" is false at a dead end: `next` refuses there (run: exit 1, "waits for your choice at a dead end"). T4 is right.
Fix: "`factory stop --lift` lets the factory work again, and `factory free status --task <id>` then names the next command; a step that left no record file is handed out once more."

**8. Minor. Section 4, rows 9 and 12 repeat others.** Row 9: `sayStopped` runs before any state is read, so a state cannot change its two lines; whatever breaks row 9 breaks row 13. Row 12 is a `works` case of row 1 plus the id. The test volume is tight (no more test lines than the 145 code lines).
Fix: `9 dropped: row 13 covers it, the call stands before any read of the record`; make row 12 one condition inside row 1 (both forms of `free status` succeed, the list holds the id). Drop order: 14, then 6. In section 1 `readonly_test.go` holds rows 13 and 15.

**9. Minor. Section 4, helpers and witness.** `project_test.go::fixture` returns the package root AND its digest, so row 16 needs no `install --digest` run: a copy of the package has the same digest. The witness filter `ReadOnly|Status|Stopped` catches the new tests only if they are named so.
Fix: say both returns; row 16 uses the second; name the tests `TestStatusUnderAStop` (row 13) and `TestReadOnlyVerbs` (row 15, both packages).

**10. Minor. Item 10, a false line.** `install --project X` where `X/.light-factory` is a plain file: `Lstat` gives `not a directory` (measured on Linux), `Standing` answers "stands", and the person reads "The factory is stopped" before the installer's own refusal. Nothing is held by it.
Fix: one row in `otherwise:`: "the install target's work folder cannot be looked at | the standing line is said, `not readable`; the installer goes on and gives its own refusal". No code.

**11. Minor. Section 7, F5 is still an open fork.** The Lead ruled it (K7 of the brief).
Fix: head it "F5, ruled (K7): (a)" and change item 7's "(fork F5, section 7)" to "(K7)".

## Opinion on F5

(a). The ways on come from at least four places, and the stored question of a dead end is data: (b) hides one of them and leaves the rest, (c) needs conditions at all of them and hides from the person what waits for them after the lift. The code refuses every command whatever is printed, so hiding buys no safety; what it cannot refuse is a step done with no command, and T8 can say that (finding 2). The price: r3's "one message, not two" (its row 13) is given up.

## Items 10 and 11 against r3 and the plan

- Item 10: r3's table lets `install` work and print the line on stderr. The draft moves the look from the current folder to the target, the project the line speaks of. Neither wider nor narrower for the person.
- Item 11: the plan asks for "who and when". r3 fixed the source, the cut at the backslash, `unknown`, and 1 to 64 characters. New is only that the writer obeys the reader's rule.

## Buildable by a weaker model with no question

| item | answer |
|---|---|
| 1, 2, 3, 4, 6, 8, 9, 11 | yes |
| 5 | yes, after finding 1 |
| 7 | yes, after finding 2 |
| 10 | no as drafted (the linter clause); yes after finding 3 |

| test row | answer |
|---|---|
| 1, 2, 4, 5, 6, 8, 10, 11, 14, 15 | yes (2 with the helper of finding 5) |
| 3 | yes; one input missing (finding 4) |
| 7 | writable, cannot fail (finding 6) |
| 9, 12 | writable, repeats (finding 8) |
| 13 | no: no helper named; yes after finding 5 |
| 16 | yes, simpler by finding 9 |

## Seam and class notes

- `free.go::status`: X adds one call at the start; part B adds its lines after `openedNote`. No clash. Part B's verb `ceiling` is refused by default.
- Exclusion that stays: `install` works under the flag (mechanism: `whileStopped: always`; carrier: r3 section 3, table).
- Volume: 145 lines is plausible (my reading, not a count); no helper of the code is spare.
- Never liftable: none found. A link and an empty folder go by `Remove`; a folder with files is moved by hand (T5); any other failure names the hand road (T6).

## Spot-checks

| claim of the draft | check | result |
|---|---|---|
| `c.check` accepts every list of row 1 | the table and the look built on a scratch copy, all 20 lists run with an empty flag file | 7 `works` lists exit 0; 13 refused: exit 1, stdout 0 bytes, stderr one line |
| `free status` writes nothing | bytes of `.light-factory` before and after, both forms, at three states (started, in flight, dead end) | equal each time |
| the present print stays byte for byte | the same prints under the flag, the added line cut | equal at all three states |
| `free` may import `stop` | `go vet ./tools/free ./cmd/factory` on the copy with both files | no cycle |
| the verb tests take the START.md item | `TestShippedVerbsAreNamed` without it, then with it | red "factory stop is named by no instruction", then green |
| `stopped.json` has no reader today | own grep over the draft's roots | 0 hits; control `install.json` in `swap.go`: 1 |
| the child's stderr goes to `build.log` | read `dashboard/end.go::StartEnd` | true |

The `stop` package of the copy was a stub (`Standing` with a fixed line, `Run` empty): items 1 to 4 and 11 were traced by reading, not run.

## Trail

Read whole: the draft, r3, the brief, `factory/RULES.md`, the plan, `START.md`; `cmd/factory/main.go`, `project.go`, `project_test.go`, `verbs_test.go`; `local/store.go`, `json.go`, `options.go`, `refusal.go`; `paths.go`; `install.go`, `swap.go`; `journal/commands.go`; `free/entry.go`, `stub_test.go`; `dashboard/end.go`, `cmd.go`; `testpkg`.
In part: the digests, the probe, r3's review, part B; `free/free.go`, `state.go`, `next.go`, `ask.go`, `changes.go`, `run_test.go`, `record_test.go`; `install/state.go`, `install_test.go`; `adapter.go`; `assignments.yaml`, `mechanisms.json`, `budgets.json`.
Run: `go vet`, `go list -deps` and greps in the repository; the tests above, errcheck and a small program over `os.Root.Remove` and `Lstat` on scratch copies `t-10960XKW-1`, `-2`. Only this file was written in the repository.
