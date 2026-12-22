# Scout digest: the install road, the opening of a project and the FACTORY variables (t-10766IMT, 22.12.2026)

Saved verbatim by the Architect from the scout's final message.

t-10766IMT scout report: install road, open road, FACTORY_* variables, approved-copy and digest surfaces. Read only; nothing edited. Keys are path::symbol; no line numbers.

## 1. Per non-test Go file

Count method: Grep count mode, regex `^\s*[^\s/]` (a line whose first non-blank character is not `/`), run per file. Blank lines and `//` comment lines are excluded; block comments were not present in these files. Positive control: `.` on install.go gives 156 non-empty lines and the count gives 150, so the 6 comment lines are excluded as intended.

| File | Purpose (one line) | Non-blank, non-comment lines | Callers outside its package | Mark |
|---|---|---|---|---|
| factory/tools/install/install.go | Parses `install` flags, computes the package digest, compares it to the approved one, and drives the install into `.light-factory/` | 150 | cmd/factory main.go::commands (Usage, CheckArgs); cmd/factory project.go::installPackage (Run) | reached only by an operator verb (`install`) |
| factory/tools/install/state.go | Opens the work root, `Verify` (install.Verify) for the approved copy, `CheckWork`, receipt read/write, exclusive file writes | 177 | Verify: cmd/factory project.go::openStore, tools/hook/open.go::open. CheckWork: cmd/factory project.go::prepare. | mixed: Verify and CheckWork are reached in a person's request (every store verb, and the hook); openWork, regular, digestAt, readWitness, writeWitness, writeExclusive are reached only by the install verb |
| factory/tools/install/swap.go | Staging, swap of `factory` with `factory.previous`, lock directory `factory.incoming`, receipt, `.gitignore` creation | 240 | none (all unexported; Go visibility) | reached only by an operator verb |
| factory/tools/install/tree.go | Walks a package, hashes it (`tree`), copies it on install (`copyDigest`, bin/ forced to 0755) | 131 | none outside (all unexported); the digest is seen from outside only as the output of `install --digest` (used by forge scripts, see section 7) | mixed: reached in a person's request through Verify and digestAt; reached by the operator verb through Run and stageCopy |
| factory/tools/local/store.go | `Store`: secret check (`Store.Check`), redaction helpers, confined reads and writes under the work root, locks | 299 | many: 450 occurrences of `local.<Exported>` in 55 non-test files (grep count mode); `Store` methods are also called on values | reached in a person's request |
| factory/tools/local/caller.go | Launch-field and free-ticket readers: `InLaunch`, `FreeTicket`, `SessionTicket`, `LaunchField` | 36 | 18 hits of `FreeTicket\(|LaunchField\(|InLaunch\(` in 9 non-test files: cmd/factory project.go, exit_cli.go, install/install.go, hook/bind.go, journal/journal.go, dashboard/cmd.go, dashboard/end.go, free/ask.go | reached in a person's request |
| factory/tools/local/json.go | Strict JSON decoder (`DecodeJSON`): one object, lowercase keys, no duplicate keys, no unknown fields | 76 | many (e.g. collect/collect.go, dashboard/price.go, host_adapter/adapter.go, host_adapter/grant.go, journal/journal.go, knowledge/knowledge.go, record/storage.go, install/state.go) | reached in a person's request |
| factory/tools/local/package_data.go | `PackageData` (package data file read) and `RegularFile` (confined regular-file read, optional limit), `ErrNotRegular` | 39 | many (dashboard/page.go, knowledge/keys.go, pages_check/*, rows/rows.go, rows/schema.go, secret_rows/secret_rows.go, host_adapter/adapter.go, free/record.go, install/state.go) | reached in a person's request |
| factory/tools/local/refusal.go | Refusal builders: `Usage` (exit 2), `PackageDefect`, `Cause` | 22 | many (cmd/factory main.go, dashboard, free, host_adapter, secret_rows, rows, install) | reached in a person's request and by the install verb |
| factory/cmd/factory/project.go | The road from verb to opened store: `installPackage`, `installRedactor`, `approvedStore`, `openStore`, `prepare`, `storeAction`, `launchedFree`, `operatorProject`, `adapter`, and the grant table readers | 199 | used by cmd/factory main.go (the verb table) and exit_cli.go (approvedStore, prepare) | reached in a person's request (the store verbs) and by the operator (installPackage, adapter) |

No file has a no-caller mark. Positive control for the no-caller search: the exported-symbol search `SessionTicket\(|Cause\(|ModelView\(|Component\(|RedactJoined\(|RedactText\(|ErrBusy|ErrReadLimit|ErrNotRegular` hit 25 times in 9 test files and about 60 times in non-test files, which shows the pattern matches these names. The unexported functions in install were each seen called inside the read bodies; I did not grep each one.

## 2. The install road (verb `factory install`)

1. `factory/cmd/factory/main.go::commands` routes `install` to `installPackage` with `install.CheckArgs` as the shape check. `main.go::main` sets the package root by `packageRoot(exe)`: the directory above `bin/<os>-<arch>/`, so the package is the one that holds the running executable.
2. `project.go::installPackage`: refuses if `local.InLaunch()`: "run this command from your terminal outside a factory launch".
3. `install.go::parse` (called through CheckArgs and Run): accepts `--digest`, or `--project <folder> --trust-sha256 <64 hex>`, plus `--after-cut` (sets repair). Refusals: a repeated option gives "use each option once"; any other problem gives "<problem>; use factory install --digest | --project <folder> --trust-sha256 <approved digest> [--after-cut]"; a bad combination gives "name --digest, or --project and --trust-sha256 with a 64-digit hex digest".
4. `install.go::Run`: `os.OpenRoot(pkg)`, then `tree(source, nil)` (`tree.go::tree`, `packageShape`: a package needs START.md as a regular file and bin/ as a directory; `node` refuses links and special files). Failure: "factory package defect: package unreadable: ...". The digest is a SHA-256 over sorted rows of "relative-path content-sha256" for every file, skipping `.git` directories; file modes are not part of the digest (`tree.go::treeEntry` comment).
5. With `--digest`, `Run` prints the digest and returns. It does not read FACTORY_TRUST_SHA256.
6. Trust check in `Run`: `strings.EqualFold(o.trust, digest)` against the value of the `--trust-sha256` flag. Refusal: "package digest differs from the approved digest; use the independently verified release copy". The install reads no environment variable for the digest.
7. `Run`: if `local.FreeTicket()` reports FACTORY_STORY set (even empty): "install outside a launch, from a terminal".
8. `Run`: empty version or a version with CR/LF: "factory package defect: the executable has no version line ...".
9. `install.go::runInstall`: Canon of the project and of the source. Work path = `<project>/.light-factory`, installed path = `<work>/factory`. Refusal if the source is inside the work root, or the work root is inside the source and this is not the installed copy: "use a release copy outside the project's work root, or its installed copy".
10. `state.go::openWork`: creates `.light-factory` (mode 0755) if absent; refuses "`.light-factory` must be a real project directory" or "`.light-factory` changed during installation".
11. `swap.go::install`: `knowledge.CheckWork(work)` first (the project knowledge file must be an ordinary file under 1 MiB and parse; refusal texts from knowledge's wholeFile and parse). Then `prepare` (`swap.go::prepare`): if `factory.incoming` exists and no `--after-cut`: "factory.incoming exists; after confirming no installer is active, rerun with --after-cut". With `--after-cut`, it refuses entries other than `package` and `receipt` ("incoming directory contains unrelated files; move it aside manually"), then removes `factory.incoming`.
12. `swap.go::inspect` → `state.go::digestAt` for `factory` and `factory.previous`, and `state.go::readWitness` for `install.json`. A partial or non-directory copy refuses: "... is not a complete package; move .light-factory/<name> aside and rerun the approved install" or "... is not a package directory; move it aside".
13. If the current digest equals the package digest and not repair: `swap.go::unchanged`. A receipt that does not match refuses: "installation receipt does not match; retry approved install with --after-cut". Otherwise the status is "unchanged" (or "installed-here" when the running copy is the target), and `ignoreFile` runs.
14. If the running copy is the target and its digest differs: "the running installed package changed; use an approved release copy".
15. `swap.go::lockedInstall`: `work.Mkdir("factory.incoming", 0700)` is the install lock. Failure: "acquire installation lock: ...". Deferred removal of `factory.incoming` unless the swap keeps it.
16. If the current digest equals the package digest and repair: `repairReceipt` rewrites the receipt. Otherwise, if the current copy exists: `checkStories` refuses a non-empty or non-directory `.light-factory/stories` with "replacement held: existing stories need the verified header and answer reader; to install now, move .light-factory/stories aside, install, then move it back".
17. `stageCopy`: copies the package into `factory.incoming/package` (`tree.go::copyDigest`, bin/ files get 0755, others 0644), then hashes the copy and the source again. A mismatch refuses: "package changed during copy; retry from the approved release".
18. `swap.go::swap`: if no current copy, rename staged to `factory`. Otherwise remove `factory.previous` if present, rename `factory` to `factory.previous`, rename staged to `factory`. If the last rename fails, it renames `factory.previous` back; if that also fails: "swap and recovery failed; factory.previous and factory.incoming retained: ...".
19. `swap.go::recordInstall`: state is "new" (earlier "none") or "replaced". `state.go::writeWitness` writes `factory.incoming/receipt` exclusively (mode 0600), then renames it to `.light-factory/install.json`. A receipt failure does not fail the command: the report prints "receipt: not written: ...".
20. `swap.go::ignoreFile` writes `.light-factory/.gitignore` only on the first install in a project where `hasGit` finds a `.git` going up from the project (content `/factory/`, `/factory.*/`, `/install.json*`). If the file exists it is kept; otherwise the state is "absent".
21. `state.go::status.print` writes to stdout: "install: <state> <version> at .light-factory/factory", "previous: ..." (when replaced), the receipt line, "ignore: <kept|created|absent>", then "operator, in this clean terminal, for <project> (setup is not the chat's): follow .light-factory/factory/START.md".

Files the install touches: `.light-factory/` (created), `factory`, `factory.previous` (kept after a replacement), `factory.incoming` (lock and staging; removed at the end unless kept), `install.json`, `.gitignore` (first install in a git project only). Nothing outside `.light-factory/` is written; the project's `.git` is only read.

## 3. The opening road (any other verb)

Verb routing in `cmd/factory/main.go::commands`: `knowledge` → project(records=false); `journal`, `collect` → project(records=true); `record`, `dashboard` → operatorProject; `free` → launchedFree (records=true; the launch skip is for `free ask` only); `host_adapter` → adapter (no prepare); `exit_check` → checkExit; `hook` → runHook (its own open, section 5); `version`, `pages_check`, `rows` open no store.

`project.go::openStore(pkg, launched)`, in order:
a. `local.LaunchField()` (FACTORY_KIND, FACTORY_STAGE, FACTORY_GROUP, FACTORY_AGENT, FACTORY_ATTEMPT, present even if empty) unless `launched`: "<KEY> is present: use the assignment from the launch". Runs on every openStore command except `free ask`.
b. `paths.Find(".")` walks up from the current directory (not from the package path) to the nearest `.light-factory`. Refusals: "no root: walked X .. Y; run inside the project or install with factory install --project <folder>"; `paths.markerAt`: "linked work root: use an ordinary project directory" or "... is neither a directory nor a regular file ...".
c. FACTORY_SAFE_COPY: must be absolute and `paths.Rel(root.Project, approved)` must say inside with rel ".". Otherwise: "host protection UNPROVEN: in a clean session set FACTORY_SAFE_COPY to the physical path of an approved sanitized copy only". This runs on every openStore command.
d. `os.Lstat(work)`: an error passes through as-is.
e. `s.Package = filepath.Abs(pkg)`.
f. FACTORY_TRUST_SHA256 (lowercased) into `s.ApprovedDigest`, then `install.Verify` (`state.go::Verify` then `verify`). Order: the digest must be 64 hex ("an independently approved package SHA-256 digest is required"); the package must be `.light-factory/factory` ("run the installed factory copy"); `.light-factory/factory.incoming` must not exist ("installation incomplete; rerun the approved install after it stops"); the tree digest of `factory` must equal the approved digest ("installed package digest differs from the independently approved digest"); `install.json` must be a regular file with Tree equal to that digest and non-empty Source and At ("the installed package does not match an installation receipt; rerun the approved install"). The whole package is hashed on every store command.
g. `secretrows.Load(s.Package)` reads `data/secret-patterns.yaml` from the package through `local.PackageData`. Failures: "secret-patterns.yaml: cannot read the file (...); restore the installed package", or a `PackageDefect` text ending "install another approved release (factory install --project <folder> --trust-sha256 <digest>)".
h. `knowledge.JoinSecretPatterns(&s)` adds the project's answered patterns to the table (knowledge/patterns.go; not read in full).

Then `project.go::prepare(s, records)`:
i. `hostadapter.Checked(s)` (host_adapter/adapter.go::checkedReceipt) reads `.light-factory/host-probe.json`. Missing: "no probe receipt" with the door "run factory host_adapter probe --profile <id>". Invalid: "invalid probe receipt" with the same door. A profile that differs from FACTORY_HOST_PROFILE: "probe profile differs from the selected host" with the door. The rest of checkedReceipt (receipt profile hash, after the marker check) was not read. Runs for every store verb that calls prepare (all except `host_adapter`, `install`, `hook`).
j. `install.CheckWork(s.Work)` on the project knowledge file. With records=false (knowledge, record, dashboard) an error refuses the command. With records=true (journal, collect, free) the error is kept: the command continues and prints "project knowledge: unavailable -- ..." through `free.Unavailable` and uses the package's default prefix.
k. Only when records=true: `hostadapter.Session(s)` reads FACTORY_HOST_PROFILE (host_adapter/adapter.go::envProfile). Invalid id: "FACTORY_HOST_PROFILE is not a profile id; set it to one that factory host_adapter list prints". The session value from the env variable the shipped profile names: "the host's <NAME> value is not a session id; run from the host session, or unset FACTORY_HOST_PROFILE".
l. Only when records=true: `knowledge.Prefix` (with DefaultPrefix as fallback).

Before openStore, two verb-level checks:
- `project.go::operatorProject` (`record`, `dashboard`): refuses when LaunchField is set or FACTORY_STORY is set and empty: "run this command from your terminal outside a factory launch".
- `project.go::adapter` (`host_adapter`): refuses when `InLaunch()` with the same text, then `approvedStore` (= openStore), with no prepare.

Which steps run on every command: a–h run on every store verb that opens a store (all except install and hook). i and j run on every verb that calls prepare. k and l run only on journal, collect and free.

## 4. FACTORY_* variables (non-test Go plus START.md)

Grep: `FACTORY_[A-Z_]+` over factory/**/*.go (non-test) and factory/START.md. START.md hits are 4 lines (in the sections "Install from a trusted copy" step 2, "Check the local setup" two lines, and the last section), so START.md names only FACTORY_TRUST_SHA256, FACTORY_SAFE_COPY, FACTORY_HOST_PROFILE and FACTORY_STORY.

| Variable | Read by (path::symbol) | Absent | START.md |
|---|---|---|---|
| FACTORY_SAFE_COPY | cmd/factory project.go::openStore (the only non-test reader) | every store verb refuses: "host protection UNPROVEN: ... set FACTORY_SAFE_COPY ..." | install section, step 2 (clean terminal) |
| FACTORY_TRUST_SHA256 | cmd/factory project.go::openStore (then install.Verify); tools/hook/open.go::open | openStore refuses: "an independently approved package SHA-256 digest is required". The hook skips the digest check silently. The install verb does not read it at all. | install section, step 2 |
| FACTORY_HOST_PROFILE | tools/host_adapter/adapter.go::envProfile (used by Session, sameHost, and checkedReceipt) | no session is selected; `Session` returns "" and the journal cannot associate a path with a request | host-probe section, the optional line |
| FACTORY_STORY | tools/local/caller.go::FreeTicket (documented as the one reader in factory/) | free ticket absent; present but empty refuses in SessionTicket ("FACTORY_STORY is empty: unset the variable") and in operatorProject; install refuses any presence | last section ("an empty one is refused") |
| FACTORY_KIND, FACTORY_STAGE, FACTORY_GROUP, FACTORY_AGENT, FACTORY_ATTEMPT | tools/local/caller.go::LaunchField (presence only); tools/free/ask.go (the ask stage check, function not read); tools/free/run.go (sets KIND, STAGE, ATTEMPT for a launched agent, function not read) | normal operator path | not named as something to set; START says only "an empty launch field counts as present" |
| FACTORY_MODE | tools/record/mode.go::ModeWord (flag beats env; neither gives live) | live mode | not named |

Also: tools/dashboard/end.go and tools/dashboard/cmd.go call LaunchField (not an env read of their own); tools/journal/journal.go::launch calls LaunchField.

## 5. Approved-copy and digest surfaces

`FACTORY_SAFE_COPY` (approved copy): the non-test reader is only cmd/factory project.go::openStore. Tests: cmd/factory project_test.go::TestApprovedStoreAndPrepare (asserts the message), TestRegisterOnInstalledPackage, TestKnowledgeApplicableGolden, TestAnsweredSecretPatternReachesRedactor, and the fixture function near `fixture`. Also measure/tools/arm.py (ENV_KEEP, and the run env for the free+factory cell) and forge/tools/install_smoke.py::clean_env set it.

`FACTORY_TRUST_SHA256` (package digest): readers are project.go::openStore and tools/hook/open.go::open (only when set). Tests: install/install_test.go::TestVerifyRequiresIndependentApproval, TestInstallLifecycle, TestStagedCopyRequiresApprovedBytes; cmd/factory project_test.go::installed (sets it), TestInstalledRequest, TestInstallReportRedactsStoredKey; cmd/factory hook_test.go (sets zeros and empty; the test function was not read); tools/hook/hook_test.go clears it.

Install-side symbols: install.go::Run, parse, runInstall; state.go::Verify, verify, digestAt, CheckWork, writeWitness, readWitness; tree.go::tree, treeEntry, copyDigest, fileDigest, packageShape; swap.go::swap, stageCopy, prepare, lockedInstall, recordInstall, ignoreFile.

What the digest check protects (by the code): the digest covers every file and directory name under the package root except `.git` (tree.go::tree). A replaced executable under `bin/`, a changed data file, an added or removed file, or a partial copy changes it. `install` refuses a source whose digest differs from the given one; `Verify` refuses an installed copy whose digest differs from the approved one (state.go::verify), which catches a stale install that has another digest. `stageCopy` checks the copy against the source; `digestAt` refuses an incomplete copy.

What the code does not protect (only what the code shows):
- The receipt `install.json` is not authenticated: `verify` checks only that the receipt's Tree equals the recomputed digest and that Source and At are non-empty. Whoever can write `.light-factory` can rewrite the copy and the receipt together.
- `install --digest` prints the digest of the package around the running executable. The code checks equality with the value given, not that the value comes from a trusted release. That check is the operator's (START.md, step 1).
- The check runs when a store verb opens the store, not when a process starts. The hook checks only when FACTORY_TRUST_SHA256 is set.
- File modes are not in the digest (the comment in treeEntry). bin/ files are forced to 0755 on copy.
- Only `.light-factory/factory` is covered. Project files, the knowledge file, `stories`, `install.json`, `.gitignore` and `host-probe.json` are outside the digest.
- The approved-copy check (FACTORY_SAFE_COPY) compares the physical path of the project root only; the copy's content is not checked.

## 6. local/store.go: Store.Check and write confinement

`Store.Check(value)` (store.go): (1) the value must be valid UTF-8 without NUL, else "expected UTF-8 text without NUL"; (2) three forms are each run through `s.RedactText` (the secret table): the raw text, `ModelView` (line ends made `\n`, bidi controls and tag characters dropped), and `joined` (zero-width U+00AD, U+200B, U+2060, U+FEFF dropped). A form that the table changes refuses with "secret detected: mask the value before recording it". With a nil `Redact`, `RedactText` returns the text, so only the UTF-8 and NUL check remains. `record/record.go` calls `local.Store{}.Check` with a zero Store, so it runs only that check.

Callers of Check (non-test): collect/collect.go (several), free/free.go and free/save.go, journal/journal.go (valid, safeTicket, a line at 424), record/edit.go, record/fields.go, record/history.go, record/pause.go, record/storage.go, host_adapter/adapter.go (writeJSON and the probe and session paths), knowledge/knowledge.go, dashboard/rate_add.go, cmd/factory record_cli.go and exit_cli.go, tools/hook/hook.go. `Write`, `Create`, `Append` do not call Check themselves.

Confinement: `Store.access` (called by Read, ReadBounded, Create, Write, Append, Locked):
- `os.Lstat(s.Work)` must be a directory, and the same file as `WorkInfo` when that is set. Refusals: "work root is not an ordinary directory", "work root changed while opening".
- `os.OpenRoot(s.Work)`: Go's root confines all operations to that directory.
- `validate(name)`: `fs.ValidPath`, `filepath.IsLocal`, not ".", no `\` or `:`. A name that fails gets "expected a relative work file" (this is what a write outside the work directory meets, for `../`, an absolute path or a drive letter). A first part `factory` or `factory.*` (case-insensitive) gets "the installed package is read-only".
- `ordinaryPath`: `Component` on each part (a trailing dot or space: "the name ends in . or space; drop it"; a Windows device name: "the name is a Windows device name; rename it, for example CON-1"). Existing parts must be directories and the last must be a regular file, else "work path requires ordinary directories and a regular file".
- Write paths call `MkdirAll(parent, 0700)`.
- `Locked` waits up to 10 s by default and then refuses: "record busy: retry the operation" with "lock <path> is held; no factory command running? delete <path>". This is a by-hand step.

## 7. Forge-side users of the install road

- forge/tools/install_smoke.py::smoke: runs the steps named "digest" (`install --digest` in the package), "install" (`install --project <project> --trust-sha256 <digest>`) and "installed-version" (`version` of the installed copy). It does not run a store verb. Its clean_env sets FACTORY_SAFE_COPY to the project and FACTORY_TRUST_SHA256 to the digest. The steps were read from the grep output and from the main body (the smoke body itself was read at lines 53–89 only through the grep hits).
- forge/tools/install_smoke.py::main: builds the package with forge/tools/factory_build.py::package, then calls smoke with the assembler's digest as `expect`.
- forge/tools/factory_build.py::package: runs `install --digest` on the stage with factory_env (all FACTORY_* removed from the environment, line 63–64 comment and body). Does not run `--project`. factory_build.py::host runs `version` to compare the version line.
- measure/tools/arm.py::install_factory: runs `install --digest` (base env), then `install --project <work> --trust-sha256 <digest>`, then installed_exe. Module constant ENV_KEEP keeps FACTORY_SAFE_COPY and FACTORY_TRUST_SHA256; the run env for the free+factory cell sets both (the enclosing function was not read).
- CI: forge/ci-jobs.json rows `install-smoke` (ubuntu) and `install-smoke-windows` (windows-latest), command `python -B forge/tools/install_smoke.py`, `local: false`, setup go. .github/workflows/ci.yml names no job; it runs `python -B forge/tools/ci.py --only "$JOB_ID"`. .github/workflows/release.yml runs `factory_build.py package`, then re-runs `install --digest` on the downloaded tree and compares with `cmp`. It does not run `--project`.

## Facts that differ from START.md (reported, not judged)
- START.md install step 2 says to set FACTORY_TRUST_SHA256 in the clean terminal; `install.go::Run` takes the digest only from `--trust-sha256` and never reads the variable. The variable is read by openStore and by the hook only.
- The hook (`tools/hook/open.go::open`) does not read FACTORY_SAFE_COPY and skips the digest check when FACTORY_TRUST_SHA256 is empty.
- `openStore` finds the project from the current directory (`paths.Find(".")`), not from the package path.
- A receipt write failure during install is printed but does not change the exit result (`status.print`).

## Trail
Globs: factory/tools/install/*.go (5 files, 1 test), factory/tools/local/*.go (10 files, 5 test), factory/cmd/factory/*.go (15 files).
Greps:
- `^func |^type |^var |^const ` in factory/tools/install: about 60 hits.
- `^\s*[^\s/]` count in factory/tools/{install,local}/*.go (non-test): 150, 177, 240, 131, 299, 36, 76, 39, 22; 1981 total including tests.
- `^\s*[^\s/]` count in cmd/factory/project.go: 199. `.` count in install.go: 156.
- `FACTORY_[A-Z_]+` in factory/**/*.go: about 130 lines, the non-test subset listed in section 4.
- `FACTORY_[A-Z_]+` in factory/START.md: 4 lines (13, 19, 21, 23 by line number, not cited above).
- `installPackage|install\.|approvedStore|openStore|operatorProject|storeAction|launchedFree|project\(|adapter\(|\bprepare\(|InLaunch|LaunchField|FreeTicket|PackageData|RegularFile|DecodeJSON|\.Check\(|ReadBounded|\.Locked\(|\.Append\(|\.Create\(|\.Write\(` in factory/*.go: about 190 lines (persisted output, read in full).
- `local\.[A-Z]\w*` in factory/ non-test: 450 occurrences in 55 files.
- `SessionTicket\(|Cause\(|ModelView\(|Component\(|RedactJoined\(|RedactText\(|ErrBusy|ErrReadLimit|ErrNotRegular` non-test: about 60; test: 25 in 9 files.
- `FreeTicket\(|LaunchField\(|InLaunch\(` non-test: 18 in 9 files (positive control).
- `^func Test\w+|^func \w+\(` in cmd/factory/project_test.go: 25 hits; `^func Test\w+` in tools/local: 16 hits.
- `install|FACTORY_|SAFE_COPY|TRUST_SHA256|digest` over forge/tools/install_smoke.py, forge/tools/factory_build.py, measure/tools/arm.py, forge/ci-jobs.json, .github/workflows/*.yml: about 60 hits; `ci-jobs|install-smoke|pytest|python -B` over .github/workflows: 6 hits (ci.yml 5, release.yml 1).
- `errNoReceipt|errBadReceipt|withProbeDoor|unreadableReceipt` in host_adapter/adapter.go: 4 hits.
Reads: START.md (whole), tools/install/{install,state,swap,tree}.go (whole), cmd/factory/{main,project}.go (whole), tools/local/{store,caller,package_data,refusal,json}.go (whole), tools/hook/open.go (30–90), tools/paths/paths.go (20–75), tools/host_adapter/adapter.go (354–473), tools/knowledge/knowledge.go (120–150, 800–825), forge/tools/install_smoke.py (90–120).

## Not done
- Did not read the rest of host_adapter checkedReceipt (after the marker check), SessionForProfile's load, sameHost in full, or paths.Canon and paths.Rel bodies.
- Did not read knowledge.CheckWork's parse, the wholeFile texts, knowledge.JoinSecretPatterns, secret_rows.Load's table logic, cmd/factory exit_cli.go, the body of the hook test that sets FACTORY_TRUST_SHA256, or the bodies of the install tests (only names).
- Did not read the enclosing functions of several grep hits (free/ask.go line for FACTORY_KIND, free/run.go line for launch env, arm.py run-env builder, factory_build.py::package's enclosing def named by inference).
- Did not count test files, or the Go files outside the named packages (other scouts map those).
- Did not run the binary or any test; no live state was checked. The map is from source reading.
- The Go `install` package's unexported symbols were not each grepped; they were confirmed by reading their call sites in the read bodies.
