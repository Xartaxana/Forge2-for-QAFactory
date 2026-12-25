# Plan review: forge/specs/20261225-safety-package-check-spec.md (critic t-11042OKF, 25.12.2026)

**Verdict: blocker** (failure_class: `capability`). 1 blocker, 7 fix, 4 note. Every fix is a small text edit and the architecture stands. I propose no second plan review if the fixes are taken as written; that decision is the coordinator's.

The spec was read at 2b0a9e47. HEAD moved to 17159663 during the review; the spec and `factory/` did not change. I built the spec's snippet and words in a scratch copy, so "measured" below means run there.

## Findings

**F1. blocker. The refusal passes through the redactor of the package it has just called changed, and can vanish (E9, AR-9, I3).**
- Path: the snippet in 2.2 falls through to `report(err, s.Redact)`, and `s.Redact` was compiled from the installed `data/secret-patterns.yaml`.
- Input: that table replaced by a valid one with one row, pattern `.+`. Measured: exit 1, nothing written, stderr is `<secret>`. There are no words A and no door. A narrower pattern can cut out only the door.
- E9 covers only a table that no longer loads. T1 plants only `{`, where the redactor is nil, so it stays green on this defect.
- `project.go::stopFactory` already has the right precedent: "no redactor: the package that holds the secret table may be broken".

Fix, section 2.2. Replace the snippet with:
```go
s, err := openStore(root)
if s.ApprovedDigest != "" && startsRequest(args) {
	if changed := install.Unchanged(s.Package, s.ApprovedDigest); changed != nil {
		return report(changed, nil) // no redactor: its table is one of the files that may have changed
	}
}
```
- Replace the sentence that begins "`cmp.Or` lets the package refusal win" with: "The package refusal returns first, because it names the door; when the package is intact, the error of `openStore` stands as it was. `cmp` is not imported."
- Replace "`report(err, s.Redact)` already takes a nil redactor." with: "The refusal is printed with no redactor; it holds only the factory's own words and, in words B, a file name or a system error."
- Row E9 becomes: "the secret table changed, whether or not it still loads | words A in full, never masked and never "invalid table" | AR-9".

**F2. fix. The printed door leads to the wrong program (2.1, AR-9, P15).** `START.md` step 4 defines `factory` as the installed executable, so an agent that follows "factory install --project ..." runs the program just reported as changed. An honest installed copy only answers "package digest differs from the approved digest" (measured). An altered one can do anything. "A copy they trust" also leaves the agent free to choose the copy.

Fix. Replace the exact text in 2.1 with:

> no request was started: the installed factory files in .light-factory/factory `<WHAT>`. Tell the person, and ask them for a release copy they trust, outside this project, and for its digest. Install it with the program of that copy, never with the installed one: <release copy>/bin/<os>-<arch>/factory install --project <folder> --trust-sha256 <digest>; the project's requests and answers are kept. Then start the request again. If they prefer, do the work without the factory. Do not repair these files or .light-factory/install.json yourself, and never take the digest from them.

**F3. fix. `TestUnchanged` (T2) is a test `forge/TESTING.md` tells the reviewer to refuse, and both tests do not fit the volume rule.**
- Rule 2 refuses a table "for an unlisted function; for a function that does I/O" and "a row per spec edge". `Unchanged` is all three.
- Section 2.5 says to drop rows that do not fit, while the DoD demands all six. The first to go would be "not readable whole", the only row that guards I3.
- Link, added and removed files are already properties of `tree`, held by `TestInstallProhibitsLinks` and `TestStagedCopyRequiresApprovedBytes`.

Fix. Delete T2, and delete `unchanged_test.go` from `owns:`. Replace T1 with:

"`test: T1` `package_check_test.go::TestStartRefusesAChangedPackage`, one story at the command. Uses `fixture`, `onboarded`, `freeStart`, `invoke`. Copy the installed package to a temporary folder with `os.CopyFS`: this is the release copy. For each change below:
1. Make the change and take `testpkg.Snapshot(t, ".light-factory")`.
2. Run `freeStart(t, pkg, 1, ...)` with nothing more, with `--new` and with `--onboard`. The output begins with `no request was started`, holds the expected words and has exactly one line (so stdout is empty); the snapshot is equal.
3. Open the door: `install --project . --trust-sha256 <digest>` run from the release copy exits 0, and `freeStart(t, pkg, 0)` succeeds.

| change | expected words |
|---|---|
| `data/secret-patterns.yaml` is `{` | `was changed, added or removed` |
| `data/secret-patterns.yaml` is a valid table whose one `token_regex` row has the pattern `.+` | the same, unmasked |
| `bin` is replaced by a file | `could not all be read (a package must contain START.md and bin/)` |

Last, change `START.md`: `free status` still exits 0 (I1). E4 and E7 are properties of `tree`: a link is held by `TestInstallProhibitsLinks`; E7 has no row because CI may run as root. E6 has no new row: `main.go` is not edited and `TestStopHoldsEveryCommand` holds the order."

- In the invariant table: the AR-9 row reads "row T1", and the AR-27, AR-28 row reads "row T1, the change of `bin`".
- In section 6, "T2 opens the install" becomes "T1 opens the install".
- In section 8, the new row is `TestStartRefusesAChangedPackage` alone.

Measured: this test is 36 nonblank lines against 36 code lines. It is green on the F1 form. It turns red with the block off, with the redactor put back, and with hashing on every command.

**F4. fix. Words B print an absolute path when the folder itself does not open (2.1 step 3, E7).** The error of `os.OpenRoot(pkg)` carries the absolute package path. So "names the file by its path inside the package" is false for step 1, and section 6's "every printed path is relative" breaks (FR rule on delivered paths; AR-4). An install that is moving the folder reaches this case.

Fix, step 3: "An error from step 2 -> words B, `<cause>` is the error's own text, which names the file by its path inside the package. An error from step 1 -> words B, `<cause>` is `the folder itself: ` and `local.Cause(err)`, because the system's text holds an absolute path."

**F5. fix. "Bad arguments first (exit 2)" is false for one form (I5, 2.3).** Bare `free start` passes `free.CheckArgs`, because `start` has no required flags. Its usage refusal is inside `free/onboard.go::startRequest`, after the check. Measured: exit 2 on an intact package; exit 1 with words A on a changed one. The behaviour is safe, the statement is wrong.

Fix.
- Row of 2.3: "`free start` with arguments the parser refuses | no | exit 2 comes first".
- New row: "`free start` with neither `--request-file` nor `--onboard` | yes | the parser accepts it; on a changed package the package refusal comes first (exit 1), otherwise the usage refusal as today (exit 2)".
- I5: "arguments the parser refuses first (exit 2)".

**F6. fix. The new mechanisms row would delete the story-flow branch's words (2.7).** That branch changes `protects` to "... of the probe receipt and the story records", and its `tools/record/storage.go` does read `ApprovedDigest`. The proposed text drops the identity clause, so whoever lands second erases a true statement.

Fix, append to the proposed `protects`: "; the install receipt carries the digest as the package identity of the story records". Add below it: "Land that clause only when the story-flow branch is on `main`."

**F7. fix. Nodes N1 to N5 name no executor (section 5).** Only M1 does. The places are real (checked below).

Fix, add under the table: "Executor: N1 to N3, one designer for the text, then one builder, opened by the coordinator of L-120 when the wait ends; N4, one builder; N5, one builder, only after the measured need. The coordinator writes each as a work-list record that names L-120 and this section before the pull request of this spec lands."

**F8. fix. Three edges are undecided (2.4).** Add:
- "E14 a file changed and changed back before the start | the start goes on: the bytes are the installed ones | none, correct".
- "E15 `.light-factory/factory` itself replaced by a link to a folder with equal files | not noticed: `os.OpenRoot` follows it and the bytes are equal; changed bytes behind it are refused as E2 | none, stated here only". Measured on Linux: such a start succeeds.
- "E16 an install in flight | no receipt: the existing refusal; old receipt with new files: words A; the folder away for a moment: words B; nothing is written, and the start is repeated after the install ends. On Windows the open files of a check may make the install's rename fail (`estimate, not verified`); its refusal already names the rerun | I2, I3".

**F9. note. The person's own passage is not named (Q2, P13, AR-9).** "Without the factory" is a way round, not a passage.

Fix, append to Q2: "A person who made the change and wants to keep it has the install as their passage: they copy the changed package outside the project, take its digest with `install --digest` there, and install that copy. The refusal does not print this, because the agent that met it could take it alone."

**F10. note. A comment becomes untrue.** `project.go::openStore` says "nothing is hashed per command".

Fix, add to 2.2: "The comment of `openStore` ends: `openStore` hashes nothing; only a start compares the files, in `project`."

**F11. note. Item 3, journal row: "every command rewrites it" is false.** `free status` and `journal tickets` do not write it.

Fix: "the same; each recorded event rewrites the whole file (`local/store.go::Append`), so each would owe a new sum, and a cut between the two would refuse an honest project".

**F12. note. Section 7, "base is origin/main: not checked".**

Fix: "base 1a9a0474 is origin/main and an ancestor of the reviewed commit; `git diff --stat origin/main HEAD -- factory` prints nothing (critic, 25.12.2026)".

## Verdict lines

1. builder without a question: fit_with_fixes -- F3 (rows against the DoD), F4 (error wrap). Signature, exit code, file names and card style are clear.
2. call site: blocker -- F1. The rest holds: `openStore` returns `s` with `ApprovedDigest` set on the later error paths; other commands do not hash; the stop check runs before `c.run`; nothing is written before the refusal (snapshot equal).
3. which starts: fit_with_fixes -- F5. The parser takes the verb only as the first word. `resume` and `next` continue a request. Story-flow's `free start --flow` is the same verb.
4. edges: blocker -- E9 wrong (F1); E7 (F4); E14 to E16 missing (F8). E1 to E6, E8 and E10 to E13 are decided correctly, and E10, E11 and E13 say openly what is not caught.
5. refusal text: blocker -- F1, F2. English, plain, no Cyrillic.
6. tests: fit_with_fixes -- F3.
7. item 2, the seven rows: fit -- the evidence is real, the comment is true.
8. item 3, L-520LOQ: fit_with_fixes -- F11; honest about what no code holds.
9. nodes: fit_with_fixes -- F7; no code smuggled in.
10. forks: fit -- Q1 (a) and Q2 (a) agree with the evidence; Q2 needs F9.
11. estimate: fit -- 32 claimed, 36 measured with F1 and F4, under the plan's 50.
12. one road: fit -- one verb, one sum reader, one receipt reader; no project, language or harness branch.
13. factory node: fit -- `project differs:`, `free agent:` and the harness answer are present; no profile is read.
14. otherwise: fit_with_fixes -- tried: a device file (words B), an unloadable and a loadable changed table (F1), a bare `start` (F5), an unknown verb (exit 2), a linked folder (F8).
15. VARIETY: fit -- the check meets no project value; an unknown package state is refused with a door, a safety limit.
16. DUPLICATION AND CONSISTENCY: fit -- none found: `tree(` and `receiptTree(` in `tools/install`; the new function reuses the first and receives the second's value.
17. CODE QUALITY: fit -- short functions, no nesting over 3.
18. readers: fit_with_fixes -- F6, F12.

Keys touched: AR-4 (unnamed in the spec, F4), AR-5, AR-9, AR-15, AR-27, AR-28, AR-29, FR-33; P1, P7, P13, P15, P31; the RULES headings of section 6. P1: the refusal stops only a start and leaves work without the factory. P7, P31: no model or project form is involved.

class completeness: surface of F1 is "a text printed through data of the changed package". Neighbours walked: the table broken, masking everything, intact; `prepare` (runs after the check); `stop` and `install` (already print with no redactor). Surface of F2 is "a door that says `factory`": `state.go::receiptTree` and `local/refusal.go::PackageDefect` use the short form too, but they do not report a changed program, and the installed copy's own answer sends the reader to the release copy; no change needed.

replacement texts: F1 to F12 re-read; not re-read: none. The code of F1 and F4, the wording of F2 and the test of F3 were compiled and run together, green.

## Spot-checks

- `path_glob` readers: `git grep -l path_glob` over `*.py *.go *.yml` gives `secret_rows.go`, its test, `secret_scan.py`, `test_hooks.py`. `scan` matches names by `fnmatch`; `test_table_real_seed_rows` asserts the five names on the real table; job `secrets` is `built`; `pre-commit`, `pre-push` and `journal.py` name the scanner.
- F19: 79 files; neither `project.go`, `START.md` nor `tools/install` is among them; `main.go`, `project_test.go` and `free.go` are (control).
- `"start"` as a verb: `free.go::subcommands` only, on `main`. Story-flow's `record_cli_test.go` lists `start` among the removed `record` verbs.
- Node places exist: `rows.FreeLineUntrusted`, `opened.Standing`, stages `free_onboard` and `free_final`, keys `commands` and `stand`, `Store.Check`, the `questions/<n>.answer.md` reader in `ask.go`.
- "No existing test should turn red": true, both packages stayed green with the change in place.
- Not checked: hashing time on Windows or a slow disk; the hit counts of section 7; the coordinator's `dispatch.py context` output.

probe: none -- plan gate, no new behaviour in the reviewed tree. The three variants named in F3 ran on my own prototype in scratch, not through `mutate_once.py`.

## Trail

Read whole: the spec, `.claude/agents/critic.md`, `factory/RULES.md`, `factory/START.md`, `forge/TESTING.md`, the brief, the decisions file, the digest rulings; `tools/install/*.go`, `cmd/factory/main.go`, `project.go`, `project_test.go`, `secret_rows.go`, `secret_scan.py`. In part: the plan and `PRINCIPLES.md` (long lines cut), the frame spec (Grep on the named invariants), `verbs_test.go`, `free/free.go`.

Beyond the given: `free/entry.go`, `onboard.go`, `readonly.go`; `knowledge/patterns.go`; `local/refusal.go`, `store.go` (parts); `testpkg`; `data/secret-patterns.yaml`; `mechanisms.json`, `worklist.yaml`, `ci-jobs.json`, `test_hooks.py` (Grep); `origin/w/story-flow` (Grep, diff); the trap-run spec (Grep).

Git: one `git fetch -q origin` was run, which updates remote-tracking refs only; no add, commit, checkout or stash.

Baseline on the untouched tree, `cd factory && GOTOOLCHAIN=go1.26.12 go test ./tools/install/ ./cmd/factory/ -count=1`:
```
ok  	factory/tools/install	0.044s
ok  	factory/cmd/factory	0.447s
```
Scratch prototype: `/tmp/claude-0/s/877197350660/scratchpad/t-11042OKF-1/factory`.
