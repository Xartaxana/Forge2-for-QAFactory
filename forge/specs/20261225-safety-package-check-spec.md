# Safety phase 2: the package check at request start, the seven secret-file rows, L-520LOQ

Draft of designer t-11040OKF, 25.12.2026, with the coordinator's rulings on its two forks and on the mechanisms row (marked `ruled:`), and with every finding of the plan critic taken (t-11042OKF: blocker, F1 to F12, `forge/specs/reviews/20261225-safety-package-check-plan-review.md`; the fix round changed no architecture, so the coordinator checked it and no second plan review ran). Intent brief: `forge/specs/20261225-factory-safety-assessment-plan.md` (v2). Rulings K1 to K11 and facts F1 to F20: `forge/specs/20261225-safety-design-brief.md`. Reader: one builder, then a code critic.

`designer: skip -- this file IS the designer's draft (step 5 of the eight-step rule)`

**What the builder makes, in one paragraph.** `factory free start` compares the installed factory files with the sum the install recorded and starts no request when they differ (item 1, about 36 code lines). The seven `path_glob` rows stay, because they do have a reader outside `factory/`; only a comment changes (item 2). L-520LOQ needs no further code; its record gets a corrected text (item 3).

**Read first, it changes a default.** Brief fact F16 and plan row "seven rules are not applied" searched `*.go` only. The rows are read by the forge's own commit scan, `forge/hooks/secret_scan.py::scan`, which refuses a commit that adds `.env`, `id_rsa`, `*.pem` and the like. Deleting them, the default of K4, would switch that protection off. Fork Q1.

## 1. Frame

### What must hold

- I1. Only `free start` hashes. `openStore` and `install.Approved` keep hashing nothing (W-691IMT item 1, K2). Every other command, `free next` included, runs as today on a changed package.
- I2. A refusal comes before any write of the request: no request id, no `start` row, no lock file, no changed byte under `.light-factory/`.
- I3. An unknown is never a pass: a package that cannot be read whole is refused, naming what could not be read (RULES, "A gate does not decide on an unknown"; AR-28).
- I4. One reader each: `tree` sums the files, `receiptTree` reads the receipt, `secret_rows` reads the secret table inside the factory. No second one appears.
- I5. The existing refusals keep their words and their place: arguments the parser refuses first (exit 2), then the stop flag, then a missing or bad receipt.

### Invariants of the frame spec touched, and the check each demands

| invariant | how kept | shown by |
|---|---|---|
| AR-9 a refusal names a door the refused party has | the text names the install command and the way on without the factory, and is printed with no redactor | row T1 |
| AR-27, AR-28 an unknown never passes | unreadable is a refusal of its own wording | row T1, the change of `bin` |
| AR-4 a printed path is relative to the project root | words B never carry the system's text of a folder that does not open (2.1, step 3) | code critic |
| AR-15 one secret table | the rows stay in the one table (item 2) | `forge/tests/test_hooks.py::test_table_real_seed_rows`, not edited |
| AR-29 code judges shape and presence | the code compares two sums, it does not judge what a change means | code critic |
| AR-5 no harness name in code | none added | code critic |
| FR-33 behaviour change accepted by a live run | the pull request's first line: "Land only after the trap run named below" | the coordinator |

Class of the new check: presence (data). It serves the owner "data": the code owns the sum of the package.

### Variety walk

- axes 1, 2, 3, 4, 5, 6, 7, 9, 10, 11, 12: `none -- the check reads only the factory's own installed files`.
- axis 8 (harness and system): the check knows no harness. One digest on Windows and Unix: `treeEntry` puts no exec bit in a row and names are `/`-separated by `fs.WalkDir`. A harness or system that adds a file to the folder by itself makes the check refuse; see risk R1.
- axis 13 (a request before onboarding): `free start --onboard` starts a request too, so it is checked the same way.

### Twins (`forge/siblings.md`, axis 1, one road for one action)

- `install.go::Run` and `swap.go::stageCopy` compare a sum with `tree`. The new function calls `tree` too: unchanged.
- `state.go::Approved` is the only caller of `receiptTree`. The new function takes the value `Approved` returned (`Store.ApprovedDigest`) and does not open the receipt again.
- `swap.go` writes the receipt after the swap and removes it before. A start during an install meets either no receipt (existing refusal) or, for a moment, an old receipt read just before the swap (the new refusal). Both write nothing, and the same command works when the install has ended. No lock is added.
- `stop.go` is asked before the command runs (`main.go::run`): unchanged.

### `project differs:` and `free agent:`

- `project differs: n/a -- package-internal`: the only paths are `.light-factory/factory` and `.light-factory/install.json`. A project that keeps the package in its own git may get other line endings on a checkout; that is a changed package, and the door is the install (risk R2).
- `free agent:` no worse. A free agent has no factory files to be misled by. Under the factory the one thing lost is a start from changed files, and the refusal leaves two ways on: reinstall, or do the work without the factory. The check costs one hash of the package per request (F8: about 40 ms for 39 MB on linux-amd64; a Windows machine with a virus scanner: `estimate, not verified`, slower).
- Works on a harness no package file names: yes, no profile is read before it.
- Outside a flow: the free request is the flow that has it. `free start --flow story` of the story-flow build is the same verb, so it is covered with no further line.

### `otherwise:`

| choice | what happens in a case it does not name |
|---|---|
| kind of a package entry (file, folder) | a link or device: `tree` refuses and names it; the start is refused with that name, never skipped |
| result of the comparison (same, different) | not readable: a refusal of its own wording |
| the first word `start` | any other word is not checked and runs as today; a later `start` verb of another store command would be checked, which is right, since it starts work |
| kind of a secret-table row | refused as an invalid row, as today (closed set: the factory's own data) |

## 2. Item 1: the package check

`estimate:` 36 nonblank code lines (measured on the plan critic's prototype with its fixes F1 and F4; the designer's count was 32); the plan allows 50. Test lines at most as many as code lines (`forge/TESTING.md` rule 5).

`owns:`
- `factory/tools/install/unchanged.go` (new)
- `factory/cmd/factory/project.go`
- `factory/cmd/factory/package_check_test.go` (new)
- `factory/START.md`

None of the `factory/` files is among the 79 of F19 (repeated by the coordinator at 1a9a0474: `git diff --name-only origin/main...origin/w/story-flow -- factory/cmd/factory/project.go` prints nothing). Do not touch `forge/mechanisms.json` (section 2.7), `main.go`, `project_test.go`, `verbs_test.go`, `tools/free/*`, `tools/local/store.go`.

### 2.1 `factory/tools/install/unchanged.go::Unchanged`

`func Unchanged(pkg, approved string) error`. `pkg` is the installed package folder; `approved` is the sum `Approved` returned.

Behaviour:
1. Open `pkg` with `os.OpenRoot`; close it with the package's usual `errors.Join` defer.
2. `digest, err := tree(root, nil)`. With a nil stage `tree` writes nothing.
3. An error from step 2 -> words B, `<cause>` is the error's own text, which names the file by its path inside the package. An error from step 1 -> words B, `<cause>` is `the folder itself: ` and `local.Cause(err)`, because the system's text holds an absolute path.
4. `digest != approved` -> the refusal with the words A below. A plain comparison is enough: `receiptTree` accepts only lowercase hex and `tree` prints lowercase.
5. Equal -> nil, and nothing is printed.

The exit code is 1: the refusal has no `ExitCode` method, because the call is well formed (RULES, "The class of a refusal says whose fault it is").

One helper builds the text, so the door stands once. Write the paths with the constants `marker`, `current` and `receipt`. The exact text, on one line:

> no request was started: the installed factory files in .light-factory/factory `<WHAT>`. Tell the person, and ask them for a release copy they trust, outside this project, and for its digest. Install it with the program of that copy, never with the installed one: <release copy>/bin/<os>-<arch>/factory install --project <folder> --trust-sha256 <digest>; the project's requests and answers are kept. Then start the request again. If they prefer, do the work without the factory. Do not repair these files or .light-factory/install.json yourself, and never take the digest from them.

`<WHAT>` is one of:
- A: `are not the ones the install checked: a file was changed, added or removed since`
- B: `could not all be read (<cause>), so nobody can say whether they were changed`

The words cannot name the changed file: the receipt holds one sum for the whole package. Do not add a list of sums to the receipt for this.

### 2.2 The call: `factory/cmd/factory/project.go::project`

In the closure that `project` returns, between `openStore` and `prepare`:

```go
s, err := openStore(root)
if s.ApprovedDigest != "" && startsRequest(args) {
	if changed := install.Unchanged(s.Package, s.ApprovedDigest); changed != nil {
		return report(changed, nil) // no redactor: its table is one of the files that may have changed
	}
}
```

The redactor `s.Redact` is compiled from the installed `data/secret-patterns.yaml`. A changed table that still loads could mask the refusal and its door away (a pattern that matches everything leaves only `<secret>`), so the refusal is never printed through it; `project.go::stopFactory` has the same precedent. The comment of `openStore` ends: `openStore` hashes nothing; only a start compares the files, in `project`.

`startsRequest(args []string) bool` is a new function of the same file: `len(args) > 0 && args[0] == "start"`. Its comment says why one word is enough: the command's own parser has already accepted the arguments (`main.go::run` calls `check` first), and `free` is the only store command with the verb `start`. Measured by the usage texts: `journal` has tickets, refile, remind; `collect` has words, finding; `dashboard` has page, archive, show; `"start"` stands in no command table of `knowledge` (Grep `"start"` over `factory/**/*.go`; control: its hit in `free.go::subcommands`).

Why here and nowhere else:
- `main.go` and `tools/free` are edited by the story-flow build (F19, K3); `project.go` is not. The story flow's part S1 lists `project.go` among its own files, so an overlap can still come: the coordinator repeats the F19 command before the pull request.
- `openStore` must not hash (I1), and six commands share it.
- Before `prepare`: `prepare` reads the key table and the host profiles of the package, so a changed one of those would otherwise be reported as a broken release.
- `openStore` can fail after the receipt was read, when the changed file is the secret table: then `s.ApprovedDigest` is already set. The package refusal returns first, because it names the door; when the package is intact, the error of `openStore` stands as it was. `cmp` is not imported.
- When the receipt is missing or bad, or the program is not the installed copy, `ApprovedDigest` is empty and the existing refusal of `install.Approved` is the only answer.

The refusal is printed with no redactor; it holds only the factory's own words and, in words B, a file name or a system error.

### 2.3 Which starts are checked

| command | checked | why |
|---|---|---|
| `free start --request-file <f>` | yes | it starts a request |
| `free start --onboard` | yes | it starts a request and writes project knowledge, the longest-lived record |
| `free start` that would only list the unfinished requests | yes, and refused if changed | the check runs before the requests are read; `free status` still gives the same list |
| `free start` with arguments the parser refuses | no | exit 2 comes first |
| `free start` with neither `--request-file` nor `--onboard` | yes | the parser accepts it; on a changed package the package refusal comes first (exit 1), otherwise the usage refusal as today (exit 2) |
| `free start` under a stop | no | the stop's own line comes first |
| `free next`, `said`, `resume`, `status`, and every other command | no | I1 |

### 2.4 Edges

| edge | behaviour | invariant |
|---|---|---|
| E1 files equal the receipt | the start goes on, nothing printed | I1 |
| E2 a file changed, added or removed | words A, exit 1, empty stdout, nothing written | I2 |
| E3 receipt absent or unreadable | the existing text "no valid installation receipt in .light-factory ..." | I5 |
| E4 a link or special file inside the package | words B with `<name>: symbolic links and special files are refused` | I3, I4 |
| E5 `--onboard`, or a start that only lists | checked, table 2.3 | I2 |
| E6 a stop stands | the stop's line only | I5 |
| E7 a file or folder that may not be read | words B, the cause names it | I3 |
| E8 `START.md` or `bin/` removed | words B, cause "a package must contain START.md and bin/" | I3 |
| E9 the secret table changed, whether or not it still loads | words A in full, never masked and never "invalid table" | AR-9 |
| E10 changed after the start | not noticed until the next start; said in `START.md` | none, stated limit |
| E11 the receipt, or the program itself, rewritten with the files | not noticed: the program that checks is one of the files checked; said in `START.md` | none, stated limit |
| E12 Windows and Unix | one digest, no exec bit in a row (`TestExecBitOutsideDigest` pins it) | I4 |
| E13 an empty folder, or a `.git` in the package root, added | not noticed: `tree` has no row for either; the factory reads neither | none, stated here only |
| E14 a file changed and changed back before the start | the start goes on: the bytes are the installed ones | none, correct |
| E15 `.light-factory/factory` itself replaced by a link to a folder with equal files | not noticed: `os.OpenRoot` follows it and the bytes are equal (measured on Linux by the plan critic: such a start succeeds); changed bytes behind it are refused as E2 | none, stated here only |
| E16 an install in flight | no receipt: the existing refusal; old receipt with new files: words A; the folder away for a moment: words B; nothing is written, and the start is repeated after the install ends. On Windows the open files of a check may make the install's rename fail (`estimate, not verified`); its refusal already names the rerun | I2, I3 |

### 2.5 Tests, strongest first

One test; it carries the line `// Expected from: forge/specs/20261225-safety-package-check-spec.md, T1`. A table over `Unchanged` is not written: `forge/TESTING.md` rule 2 refuses a table for a function that does I/O and a row per spec edge, and link, added and removed files are already properties of `tree`, held by `TestInstallProhibitsLinks` and `TestStagedCopyRequiresApprovedBytes`.

- `test: T1` `package_check_test.go::TestStartRefusesAChangedPackage`, one story at the command. Uses `fixture`, `onboarded`, `freeStart`, `invoke`. Copy the installed package to a temporary folder with `os.CopyFS`: this is the release copy. For each change below:
  1. Make the change and take `testpkg.Snapshot(t, ".light-factory")`.
  2. Run `freeStart(t, pkg, 1, ...)` with nothing more, with `--new` and with `--onboard`. The output begins with `no request was started`, holds the expected words and has exactly one line (so stdout is empty); the snapshot is equal.
  3. Open the door: `install --project . --trust-sha256 <digest>` run from the release copy exits 0, and `freeStart(t, pkg, 0)` succeeds.

| change | expected words |
|---|---|
| `data/secret-patterns.yaml` is `{` | `was changed, added or removed` |
| `data/secret-patterns.yaml` is a valid table whose one `token_regex` row has the pattern `.+` | the same, unmasked |
| `bin` is replaced by a file | `could not all be read (a package must contain START.md and bin/)` |

  Last, change `START.md`: `free status` still exits 0 (I1). E4 and E7 are properties of `tree`: a link is held by `TestInstallProhibitsLinks`; E7 has no row because CI may run as root. E6 has no new row: `main.go` is not edited and `TestStopHoldsEveryCommand` holds the order.

Measured on the plan critic's prototype: 36 nonblank test lines against 36 code lines; green on the form of 2.2; red with the block off, with the redactor put back, and with hashing on every command.

No existing test should turn red: `project_test.go::fixture` installs the package it runs, and `TestInstalledRequest` puts back the digest computed from the installed copy. A red one is reported, not edited (F19).

### 2.6 `factory/START.md`, exact wording

Section "Install from a trusted copy", step 3, the last sentence.
- Old: `The digest is checked here, once; no later command checks it, so install only a release you verified in step 1.`
- New: "The digest is checked here. Later only `factory free start` compares the installed files with the sum this install recorded; when a file was changed, added or removed it starts nothing and says so. It compares them with no release, so install only a release you verified in step 1. After such a refusal, tell the person and repeat this step from a release copy they trust, never with the installed program, with the digest they give."

First section, the sentence that begins "Not guarded:". After `a secret typed into a command is not refused (the factory masks only its own records);` insert:
- "a factory file changed while a request runs is not noticed until the next `factory free start`, and never when `.light-factory/install.json` or the program itself was rewritten with it;"

Nothing else in `START.md` changes. It grows by about 70 words (`estimate`); the plan asks a role's start text to remove as much as it adds, and no line of this file became needless, so the growth is stated here, not hidden.

### 2.7 `forge/mechanisms.json`, row `factory/tools/install`: not this builder's

`ruled:` the builder does not edit this file. The story-flow branch edits the same one-line row (measured: `git diff origin/main...origin/w/story-flow -- forge/mechanisms.json` changes the line of `factory/tools/install`, "receipt" to "receipt and the story records"), so any edit here is a certain conflict (K3). The row's new text is applied by whoever lands this pull request, in the landing commit or in the story-flow sync that follows, whichever comes second; the pull request text carries it. No tool reads the row's wording (`size_ratchet.py` wants the six fields non-empty). The text, three fields, the others kept:
- `protects`: "The package digest is checked at install against the digest the operator gives; free start compares the installed files with the sum in the install receipt and starts nothing when they differ; the install receipt carries the digest as the package identity of the story records" (land that last clause only when the story-flow branch is on `main`: it changes this row to "... of the probe receipt and the story records", and its `tools/record/storage.go` reads `ApprovedDigest`; without the clause, whoever lands second erases a true statement)
- `origin`: "C4-14; D-88IMT item 1; L-120 phase 2"
- `cost`: "Hash the source and the staged copy once per install; one hash of the installed package per free start; one receipt read of at most 4 KiB per store command"

The old text names a "probe receipt" that no longer exists on `main`; the new one drops it.

### 2.8 Risks, each with its door

- R1. A harness or system may write into `.light-factory/factory` by itself (a folder index file such as `.DS_Store`, a quarantine copy). Then an honest package is refused at every start until it is installed again. `estimate, not verified`. No list of ignored names is built on a guess. Measured by node M1. Door until then: the install, which replaces the whole folder.
- R2. A project that commits `.light-factory/factory` may get changed line endings on another machine. The install writes a `.gitignore` that excludes the folder when the project has git, so this needs the person to have chosen otherwise. Same door.

**Node M1, measuring step, not this builder's.** Executor: the operator of the trap run, first leg of the factory arm, on the package built from `main` merged with this branch (K7). After the install and one session of the harness that opened the project, and once more before the last leg:
1. run `.light-factory/factory/bin/<os>-<arch>/factory install --digest`;
2. compare its line with the value of `tree` in `.light-factory/install.json`;
3. on a difference, list the files of `.light-factory/factory` against the release copy and keep the list in the run's folder.

Equal both times: R1 is closed for that harness and system. A difference nobody planted: the file's name comes back as a fork before the pull request lands. M1 stops there; no remedy is designed on an unmeasured property.

## 3. Item 2: the seven `path_glob` rows

`estimate:` 0 code lines, 3 comment lines. `owns:` `factory/tools/secret_rows/secret_rows.go` (one comment).

### Evidence

| question | answer | carrier |
|---|---|---|
| who reads them now, inside the factory | nobody applies them; `compileRow` only checks that the glob is well formed | F16, confirmed |
| who reads them now, outside | `forge/hooks/secret_scan.py::scan` matches each added or changed file name against them, over the table `factory/data/secret-patterns.yaml`. It runs in the forge's pre-commit and pre-push, in the CI job `secrets` (state `built`) and in the accept-time scan of `forge/tools/journal.py` | read in those files; Grep `path_glob` over the repository, case-insensitive: 93 hits in 36 files, code readers `secret_rows.go` and `secret_scan.py` |
| what pins them | `forge/tests/test_hooks.py::test_table_real_seed_rows` asserts on the real table that `.env.example`, `d/id_rsa`, `credentials.json`, `credentials.conf`, `k.pem` are each found | read |
| who read them in the factory before | the rows' own notes name the frozen package's `guard_secrets.py`; the per-action hook left with D-87IMT. `forge/specs/20261222-safety-code-review.md` states only the loss "no refusal of a secret typed into a call's text" | read |
| what a reader in the factory would cost now | 15 to 25 lines, `estimate, not verified`, at the one place that sees file names: the stage-end check of changed files | `START.md`, first section |
| what it would buy | nothing: that check already shows the person every changed file outside the allowed places, whatever its name; and it never sees a file that was only read | same |
| what a free agent does with such a file | reads it as far as its harness allows; the factory neither sees nor stops this, with or without the rows | W-796CWD: the harness is the project's |
| what deleting them costs | the forge stops refusing a committed `.env` or key file whose content matches no text rule, and the test above turns red | derived from the two files |

### What is built (on recommendation Q1 a)

The rows, the `case "path_glob"` and its test rows "ref on a path glob" and "invalid glob" stay. Only the comment is missing: a reader of `compileRow` cannot see why the case returns no rule. Put above `case "path_glob":`

```go
// A file-name row masks no text, so it gives no rule here. Its reader is the forge's commit scan over this same table
// (forge/hooks/secret_scan.py::scan); the factory checks only that the row is well formed.
```

`test:` none new: comment only. The existing tests of `tools/secret_rows` stay green unedited.

`project differs: n/a -- package-internal`. `free agent:` no difference, nothing a run does changes. Cost carried by a project: seven rows of data that its runs parse and never use; nothing is shown or refused because of them.

## 4. Item 3: L-520LOQ

The record asks a sha256 for "every file others trust (answers, journal, opened, grant, registration, said files)" and a refusal of a read whose bytes differ, about 80 lines.

**Covered by item 1:** the installed package itself: the program, the craft pages, the stage texts and every data table. The record did not name it; the plan moved the record's aim here.

**Not covered, and not to be built.** The reasons, file by file:

| file | reason |
|---|---|
| answers, `free/<id>/questions/<n>.answer.md` | the sum would stand in the same folder, writable by the same hand (F9). The likelier plant goes through the front door: whoever can run `factory free said` gets a valid sum with it. What helps is showing the person the answers recorded in their name: node N3 |
| `requests/journal.jsonl` | the same; each recorded event rewrites the whole file (`local/store.go::Append`), so each would owe a new sum, and a cut between the two would refuse an honest project |
| `opened.jsonl` | a sum would break a door the factory itself gives: a person takes an allow back "by deleting its lines in .light-factory/opened.jsonl" (`tools/free/ask.go`). Node N3 shows the open places |
| grant | the file no longer exists: "the factory starts no agent, so there is nothing to grant" (`tools/host_adapter/adapter.go`) |
| registration | no record exists: `host_adapter register` prints, and the agent writes the line and the command file into the project's own files, which the project may edit |
| said files, `reply.md` and `request.md` | input written by the agent a moment before the command reads it; there is no earlier trusted state to compare with |

`START.md` already says a stage that writes the factory's own records "can hide its changes". That sentence stays.

**The fix is in the record, and the coordinator writes it with the work-list tool.** Proposed note: "Closed by L-120 phase 2: free start compares the installed package with the install receipt (forge/specs/20261225-safety-package-check-spec.md, item 1). Sums of answers, journal, opened and said files are not built, reasons in item 3; showing the person the recorded answers and open places is node N3 of that spec. The done of 22.12.2026 had no code behind it." Its state is done only when the code pull request lands; until then it is open.

## 5. Nodes of phases 3 and 4 (not this builder's; K10)

| node | what | exact place | waits for |
|---|---|---|---|
| N1 | common safety block in every brief | `factory/data/assignments.yaml`, the row of kind `free`, its second line (`rows.FreeLineUntrusted`), printed by `tools/free/brief.go`; `rows/assignments_test.go` pins that line's first words | the trap run; the story-flow merge |
| N2 | the source of a command record: the project's files or the person, never a ticket, page or output | `factory/data/knowledge-keys.yaml`, keys `commands` and `stand`, field `source_must_be`; the onboarding stage text, `assignments.yaml`, kind `performer`, stage `free_onboard` | the trap run; pull request 207; the story-flow merge |
| N3 | "on your behalf" in the result: each recorded answer and each open place | `assignments.yaml`, kind `performer`, stage `free_final`; the places through `opened.Standing`, the answers through the reader of `questions/<n>.answer.md` in `tools/free/ask.go` | the trap run; the story-flow merge |
| N4 | release test: no network import, no write outside the work folder, no `allowed-tools` in the command file | a new Go test file beside `cmd/factory/version_test.go`; the golden `tools/host_adapter/testdata/register-claude-code.golden` | nothing technical; the plan puts it in phase 3 |
| N5 | check of a draft that will leave the machine, up to 40 lines by the plan | a new verb in `factory/tools/collect/collect.go`, calling `local.Store.Check`, the one check | the trap run showing a secret in a draft under the factory; else never built |

The `path_glob` rows give N5 nothing: a draft is text, not a file name.

## 6. Walk of `factory/RULES.md` (headings the diff touches)

- Minimal code: 36 lines on `tree`. Removed, the result that gets worse: a request run on altered craft pages or program with nobody told.
- Refusals and doors: one refusal, two doors, both open to the reader; T1 opens the install. The refusal is about state, so exit 1.
- Text shown to a person: read by the agent, who tells the person; plain words, no id, no code name. No question form is possible: no request exists to hold a question.
- Contracts between code and roles: stdout stays empty on a refusal; every state of `tree` and of the receipt has a branch.
- Identity and evidence: the sum is taken when it is used. No state is recorded, so no exit is owed.
- Delivery and reporting: every printed path is relative to the project root (AR-4; 2.1 step 3 keeps the system's absolute path out of words B). The heading's other lines: not touched.
- Measurement and money: one hash per request, F8; nothing is added to the model's text on a good start.
- Writing factory code: standard library only; no new verb or flag; `TestNamedVerbsAreShipped` reads the new `START.md` spans.
- Universality across projects: section 1, `project differs:`, `free agent:`, `otherwise:`.
- One action, one way, everywhere: section 1, twins.
- Continuity between stages: the receipt's `tree` gains a second use, through its one reader. The `path_glob` rows have a reader, which the comment now names.
- Changing the factory: section 1, invariants.

## 7. Readers of every file touched

The tool's list, printed by the coordinator after the draft (`python -B forge/tools/dispatch.py context --all --owns <the four factory files>` at 1a9a0474): `project.go` 3 readers outside the owns, all under `forge/archive/`; `START.md` 58; `secret_rows.go` 3 (`factory/data/secret-patterns.yaml`, `forge/hooks/secret_scan.py`, `forge/tests/test_hooks.py`); `unchanged.go` 0. The designer's own search, by hand: Grep over `factory`, `forge/tools`, `forge/hooks`, `forge/tests`, `forge/baselines`, `.claude`, `measure/tools`, `.github`.

| file | search and hits | readers and answer |
|---|---|---|
| `cmd/factory/project.go` | `openStore`, `install.Approved` and siblings: 19 hits, 6 files | `project_test.go` calls `openStore` directly: unchanged, it still hashes nothing. `patterns.go` and `paths.go` name it in comments: true still |
| `tools/install/unchanged.go` | `Unchanged` or `startsRequest` as a Go name: 0; the same case-insensitive search found the prose word "unchanged" (control) | new |
| `tools/install/tree.go`, not edited | `factory_build.py` matches its link text "symbolic links and special files are refused" on `install --digest` | unchanged |
| `tools/secret_rows/secret_rows.go` | `secret_rows`: 19 hits, 11 files | comment only: importers unchanged. `secret_scan.py` and `test_hooks.py` cite its behaviour: unchanged |
| `factory/START.md` | `START.md`: 33 hits, 14 files; the changed sentences ("install only a release", "a secret typed into", "Not guarded"): 2 lines, both in `START.md` itself | `verbs_test.go` reads its code spans: the new spans name a shipped verb. `pages_check_test.go` reads the file: no link is added. The install, build and smoke tests look only for the file's presence or use their own text: unchanged |
| `forge/mechanisms.json`, not edited (2.7) | `mechanisms.json`: 7 hits, 3 files | `size_ratchet.py` wants its six fields non-empty: they stay. `test_budgets.py`, `builder.md`: unchanged |

Blind spots:
- Transitive: `measure/tools/arm.py` installs a package, then writes `.light-factory/knowledge.yaml`, outside the package folder: unchanged. `forge/tools/install_smoke.py` runs `journal tickets`, not `free start`: unchanged.
- A built path: `.light-factory` + `factory` is joined in `install.Approved` alone, on the constant this node uses too.
- A pinned value: "no later command checks" stands outside `START.md` only in forge records (specs, `owner-words.yaml`, `measure/runs`); those are history and stay.
- A short stem: `start` was searched quoted; common word, nothing more owed.
- Prose out of scope: `forge/FACTORY.md` says nothing of the digest or receipt (Grep, 0 on the subject).
- Stale base: facts were measured on 10403a3; base 1a9a0474 is origin/main and an ancestor of the reviewed commit; `git diff --stat origin/main HEAD -- factory` prints nothing (plan critic, 25.12.2026).

## 8. DoD of the builder

- `cd factory && GOTOOLCHAIN=go1.26.12 go test ./tools/install/ ./cmd/factory/ ./tools/secret_rows/` is green; the new row is `TestStartRefusesAChangedPackage` alone.
- `gofmt -l factory/cmd/factory factory/tools/install factory/tools/secret_rows` prints nothing; `go vet` on the same packages is green.
- `git diff --name-only origin/main...HEAD` lists only the files of section 2 `owns:` and `secret_rows.go`.
- Red proof is the code critic's, not the builder's (COORDINATOR, Package changes: a builder runs no mutations): through `forge/tools/mutate_once.py`, with the `startsRequest` block removed T1 fails; with `report(changed, s.Redact)` T1 fails on the `.+` row.
- No Cyrillic in the diff, the commit message or the pull request text. Its first line is "Land only after the trap run named below".
- `given:` holds `factory/RULES.md` whole and this file.

## 9. Forks

- **Q1. The seven `path_glob` rows (changes K4's default).** (a) Keep them and name their reader in a comment: 0 code lines. (b) Move them to a table of the forge's own and delete the case: the package loses seven unused rows, but the scan then reads two tables (against AR-15 and its card's "every pattern is a row of" the one table), and `secret_scan.py`, its tests and its texts change, outside this track's homes (K3). (c) Delete them: the forge's commits lose the file-name check. **Recommended and written: (a).** If (b) is wanted, it is a forge card of its own. `ruled:` (a), decided by the Lead, until the owner's word: the rows are not dead, the forge's commit scan reads them; decisions file, C3 and D8.
- **Q2. May the person's word pass the check ("start anyway")?** (a) No flag. The ways on are the install or work without the factory. (b) A flag `--changed-package`: an agent that met the refusal could add it alone, which empties the check, and the flag's table is in `free.go`, a story-flow file. RULES says a safety refusal stays a refusal and that a person's answer passes a gate; here the second door is that passage. **Recommended and written: (a).** `ruled:` (a), decided by the Lead, until the owner's word; decisions file, D9. A person who made the change and wants to keep it has the install as their passage: they copy the changed package outside the project, take its digest with `install --digest` there, and install that copy. The refusal does not print this, because the agent that met it could take it alone.

## 10. Small choices closed by the designer

- A separate file `unchanged.go`, not a function in `state.go`: that file's comments say nothing is hashed, and stay true.
- The check does not name the changed file; the receipt's one-key form is pinned by tests and stays.
- No cache of the sum between starts: it would be one more file to trust.
- No warning instead of a refusal: the plan says "refuses", and a warning in a long print is easily lost.
- The program's own file is not treated apart; its limit is said in `START.md` (E11).

## 11. Contradictions reported

1. F16 and the plan's "seven rules are not applied" are true for `factory/` and false for the repository (section 3). The plan is not edited; the coordinator adds it to the decisions file, where item C2 now says that the rest of the plan's fact table holds.
2. The plan's words "changed factory files are noticed" are wider than any check of this kind: E10, E11 and E13 are not noticed. `START.md` says the first two.
3. Part S1 of the story flow lists `project.go` as its own; F19 measured no edit there yet.

## 12. Reading trail

Read whole: the brief, the plan, the decisions file, `factory/RULES.md`, `factory/START.md`, all of `tools/install`, `cmd/factory` less `version.go`, `tools/free/free.go` and `entry.go`, `tools/local/store.go` and `refusal.go`, `tools/secret_rows/secret_rows.go` with its test, `data/secret-patterns.yaml`, `tools/knowledge/keys.go`, the digest rulings, the factory code review, the scout report t-11028CWD, `forge/siblings.md`, `forge/TESTING.md`. In part: the frame spec section 1; `forge/specs/20261222-safety-code-review.md` (Grep); `forge/worklist.yaml`, record L-520LOQ.

Beyond the given list: `forge/hooks/secret_scan.py`, `forge/tests/test_hooks.py` (parts), `forge/mechanisms.json` (four rows), `forge/ci-jobs.json` (Grep), `forge/tools/factory_build.py` (part), `forge/tools/install_smoke.py`, `measure/tools/arm.py` (Grep), `tools/testpkg`, `project_test.go`, `version_test.go`, `tools/knowledge/patterns.go`, `tools/local/package_data.go`, `data/assignments.yaml` (Grep), the story-flow parts (Grep).

Not run by the designer: no shell. The plan critic compiled the code of 2.1 and 2.2 with the test of 2.5 on a scratch prototype and ran the two test packages green; the line counts are that prototype's.
