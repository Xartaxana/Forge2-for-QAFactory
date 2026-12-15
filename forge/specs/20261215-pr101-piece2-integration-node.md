# t-10294PGG -- PR 101 piece 2 integration node (re-spec of node A, t-10287PGG)

Replaces node A's spec (owns only `cmd/factory` for an item needing the tools' parsers: t-10293PGG, failure_class: spec). Plan review t-10296PGG: Revision r1, at the end.

## Manifest

- designer: resubmission t-10294PGG (this file, once accepted)
- base: `w/review-p2` at `b509064c`. B C D E are accepted; the Lead moved their leftovers here after re-review t-10295PGG (I9).
- owns (under factory/):
  - cmd/factory: main.go, args.go (deleted), project.go, version.go, project_test.go, version_test.go
  - tools/install: install.go, install_test.go
  - tools/journal: commands.go, journal.go, tickets.go, journal_test.go
  - tools/knowledge: cli.go, keys.go, knowledge.go, knowledge_test.go
  - tools/host_adapter: adapter.go, adapter_test.go
  - tools/local: refusal.go (new), refusal_test.go (new), store.go (ordinaryPath only), store_test.go
  - tools/secret_rows: decode.go (percentRef comment only), secret_rows_test.go
- non-goals: pieces 3 to 7 (section 8); factory/data (secret-patterns.yaml: L-448PGG, L-449PGG; craft-pages.yaml: section 8); paths.go, install/state.go, swap.go, the rest of local/store.go; whether the percent gap matters for redaction (F8 node of t-10292PGG); a new subcommand; g1 F9 wiring ((c1), L-450PGG).
- edges:
  - One builder from b509064c, or two by the split. Rulings (1) to (3): section 2; forks (a) to (e) ruled: section 6.
  - decomposable, disjoint owns, no text crossing:
    - P1 = I1 to I8, I9 F1, the ruling-(2) row (I7); owns every file above but P2's four; install_test.go is P1's.
    - P2 = I9 F2, F4; owns local/store.go, store_test.go, secret_rows/decode.go, secret_rows_test.go; asserts no P1 text.
    - Section 4 marks each one's lines.
- project differs: n/a -- package-internal (argument forms, streams, refusal texts). register's entry line stays project-relative (AR-4); a package outside the project is fork (b); a work root outside it, S3.
- free agent: no worse. A mistyped argument gets the command's form, exit 2, before any project opens (today "no root"); texts add moves. The cmd rows show the safety refusals (approved copy, launch fields, probe receipt) on this stageless path.
- manifest-skip: carry -- re-spec of a fix-round node (dispatch `carry: skipped`)
- test (strongest first): T1 cmd TestUsageBeforeStore, walk and shapes (I3); T2 per-tool parser tables (I2); T3 doors, probe door once (I4, I5, I8); T4 TestApprovedStoreAndPrepare (I6, I7); T5 install "invalid" case, E2, E3, register path (I4, I5, I7); T6 C2, store parts, percentRef (I9); T7 storyFolders crap row if listed (I8).
- DoD: section 4.

## 0. Facts

Read and Grep over /home/user/wt/review-p2 (no shell); the Lead's dispatch facts are cited where used; critic measurements carry its id.
- F0 `.git/worktrees/review-p2/HEAD` -> `w/review-p2` = `b509064c`, the head of all line numbers.
- F1 paths.go:83 `Rel(root, target) (string, bool, error)`: an Abs error is returned, never read as outside.
- F2 `filepath\.Rel\(|filepath\.Clean\(` over factory non-test: project.go:59, adapter.go:384, knowledge.go:59 (E3). E2: keys.go:89-98 localPlace has its own dot/space rule.
- F3 `ExitCode` over factory/tools: only commands.go:20; inputError (journal.go:201-204) has none: `journal tickets --bogus` in a project exits 1 (estimate; `go -C factory run ./cmd/factory journal tickets --bogus; echo $?` in an approved project).
- F4 approvedStore runs install.Verify (project.go:72): `<work>/factory` with the FACTORY_TRUST_SHA256 tree digest (state.go:141-166); package data is bad here only in a bad release or a dev build.
- F5 On the cmd road the package is inside the project: Work is `<project>/.light-factory` (paths.go:38), the package `<work>/factory` (F4), knowledge refuses work_root (knowledge.go:145, :59). adapter_test.go:35 puts Package in a separate TempDir (TestCommands, :75).
- F6 Probe door said twice: project.go:83 wraps every Checked error; errNoReceipt (adapter.go:85) ends in `run probe --profile <id>`.
- F7 No person road for a person-only key: add, stale, set require `--by session` (cli.go:118, 141, 197); sessionObservation refuses `answer:` (knowledge.go:180-182); validate refuses work_root and secret_patterns events (:145-146).
- F8 validateHistory requires `Seq == i+1` (knowledge.go:121); references name `KN-<seq>`: deleting any event but the last breaks the file, so "fix or remove the event" (keys.go:167) is a dead door.
- F9 Base readers of factory stdout: `factory (knowledge|journal|host_adapter|install|version|pages_check)\b` (-i) over factory, forge/tools, forge/tests, forge/hooks, forge/*.md, .claude, measure/tools, .github: 8 hits in 8 files, prose (control project.go:83). Code: factory_build.py:117 (`version`; its runner reports `exc.stderr`), ci job `pages` (exit code, log), Go tests.
- F10 budgets.json: crap_limit 20, coverage floor 85. Critic t-10296PGG, `GOTOOLCHAIN=go1.26.12 python -B forge/tools/go_checks.py crap`: `go-crap: 0 findings; coverage 1929/2173 (88.7712839393%)`.
- F11 `local\.Store\{` over factory: 3, all tests; only approvedStore (project.go:50) builds a non-test Store.
- F12 decode.go:105-121 tries `^%[A-Za-z_][A-Za-z0-9_]{2,}%` before `%XY`; secret_rows_test.go:70-71 pin `%DB_PASSWORD%`, `%ABC%` as references; re-review F4: `%A9s%40` stays a reference.
- F13 PR-head report callers and readers (critic t-10296PGG, git show and git grep at ebb916e1): `report(out, ...)` at exit_cli.go:34, :41, rows.go:26, 29, 32, 45 (piece 3), preview_cli.go:29 (5), story.go:18, 26, 30 (5, 6), main.go:51 runDashboard (7). `invoke` (project_test.go:13) returns only `out`; refusal-text rows through it: dashboard_test.go:20 (7), run_fixture_test.go:22 (6), story_test.go:59 (5, 6); record_cli_test.go:86, :91 read JSON on `out`: unaffected. No hook, role, craft page or tool reads factory stdout.
- F14 ci.py fills `{range}`, `{base}`, `{head}` in the run path only; a token with no value exits 3 (ci.py docstring). secrets uses `{range}`, worklist and rates `{base}` (ci-jobs.json).
- F15 secret-patterns.yaml:14 (github-token) `gh[pousr]_[A-Za-z0-9]{30,}` has no word boundary; Redact replaces a decoded word holding a match by `<secret>` (TestRedact "encoded token", "unicode words").
- F16 Refusals without a usable act in touched files: critic F7's list plus knowledge.go:318, :326 and install.go:70, :75 (walk of `errors.New|Errorf|invalid(`). Base counts: `report\(out` in cmd/factory 6 (project.go:22, 42, 44, 120, 126, 132); `answer cannot be authenticated` in knowledge.go 2; `context --free` in factory 4 (craft-pages.yaml:13, adapter_test.go:32, :76, commands.go:60); main.go::commands has no `context`.

## 1. Frame

Invariants touched, with the check each demands:
- AR-9 (a refusal names a door its party has): T3 reads each act; probe door count 1; `context --free` in tools Go code 0.
- AR-2 (no mid-stage refusal, no silent default): the journal warning row (T4); T2 accepted rows.
- AR-27 (an unknown reported by name): the unreadable-knowledge warning on stderr (T4).
- AR-4 (one path resolver): `filepath\.Rel\(|filepath\.Clean\(` over factory non-test 0 (base 3).
- AR-15: secret_rows comment only; secret-patterns.yaml absent from the diff.
- AR-3 (a default named by its key row): the (c1) set text prints `absent_means` (I4 row).
- RULES Contracts, "if a caller parses stdout, nothing else goes to stdout": report writes errors to stderr (I3); T1, T4 assert empty stdout.
- RULES One action, "a second parser of the same bytes is a defect": args.go deleted; T2; `words\(|flagFirst|usageOf` 0.
- RULES "a refusal's lines are built once": usage and package-defect lines only in local/refusal.go, the probe door only in host_adapter, errBadReceipt and errAnswer one literal each (DoD greps).
- RULES "The class of a refusal says whose fault": shape exit 2, state and data exit 1 (T2).
- RULES Changing the factory: the commit names AR-9, AR-2, AR-27, AR-4, AR-15, AR-3 and how each is kept; "a producer and its readers change in one commit": here yes, PR head in S5.

variety: none -- no axis value is read. Axis 8 (host profile) is touched only in refusal texts, with no row and no harness branch.

Checks added or altered (owner, class): CheckArgs per tool, an existing parser on a new road (data, shape); approved copy via paths.Rel (data, safety P13; fails closed on an Rel error; a case-only difference on Windows or macOS now passes, a former false refusal); knowledge work root via paths.Rel, E3 (data, shape, fail closed); localPlace via local.Component, E2 (data, shape, stricter); Checked validates the receipt profile id (data, shape); register's package path via paths.Rel, (b1) (data, xref); percentRef unchanged (e1).

Direction of error: the parsers now gate before approvedStore, a more consequential role. A false refusal would be a dead command; Run calls the same function first (T2). A false accept is harmless: Run refuses after the store, same text.

Adversarial inputs for T1/T2: `--profile ../x`; `-project` (one dash, which flag accepts); `--`; `--text ""`; duplicate options; `knowledge add --text -` (the check reads no stdin); `journal refile --request --to` (takes `--to` as the value, as today); `register --write` (passes the check, Run refuses, exit 1). A usage error echoes only the caller's own argument, unredacted: no store exists yet.

## 2. Items

The Lead's rulings in the dispatch `edges:` line (t-10294PGG; the Lead decides until the owner's word): (1) is I2 and I3, (2) is I7, (3) is I4 (E2, E3, F8), I6 and I7 (F4, F5, F6).

### I1 local/refusal.go (new)

- `Usage(problem, form string) error` returns `<problem>; use factory <form>`, `ExitCode() int` = 2; the only usage type (report matches `interface{ ExitCode() int }`, project.go:33).
- `PackageDefect(what string) error` returns `factory package defect: <what>; install another approved release (factory install --project <folder> --trust-sha256 <digest>)`, no ExitCode (exit 1; choice 3).
- refusal_test.go, two rows: `Usage("choose tickets or refile", "journal tickets")` gives `choose tickets or refile; use factory journal tickets`, ExitCode 2; `PackageDefect("data/x.yaml: bad")` gives the form above with `<what>` = `data/x.yaml: bad`, no ExitCode by errors.As.

### I2 Each tool exports `Usage` and `CheckArgs` (ruling 1)

Each tool exports `const Usage` and `CheckArgs(args []string) error` (no store, stdin or file). Run calls the same parse first and uses its result. Shape errors are `local.Usage(problem, Usage)`.

- install (parse, install.go:33-48): CheckArgs returns parse's error; parse wraps the flag error (kept as the problem, e.g. "flag provided but not defined: -bogus") and the NArg or !valid error in local.Usage. `Usage = "install --digest | --project <folder> --trust-sha256 <approved digest> [--after-cut]"`.
- journal (commands.go:234-298): `parseArgs(args) (sub string, opts map[string]string, err error)` holds the switch, allowed options per subcommand and the refile shape (`--request` required, plus `--to` or `--about`); missingDestination folds in, its type goes. Problems: "choose tickets or refile", "use the named options with values", "use each option once", "name --request <id>" (checked first), "name --to <ticket> or --about <words>". inputError stays for state and data (exit 1). `Usage = "journal tickets [--ticket <t>] | refile --request <id> (--to <ticket> | --about <words>)"`.
- knowledge (cli.go:15-223): one shape table, subcommand -> (positional count, allowed options), read by one `parseArgs` absorbing `options`, `only` and the positional checks; the run functions read its result; Usage is built from the table. Problems: "expected get, set, ...", "unknown knowledge command", "expected unique --option value pairs", "nothing to record" (an empty value), "unknown option %s", "get/set requires a key", "stale requires an id", "free request listing takes no options". "free request writer must be session" stays policy, exit 1. `--text -` passes; only Run reads stdin.
- host_adapter (profileArg :337-352, register :354-363, runCommand :408-445): list and probe_state take no args; probe `[]` or `--profile <validID>`; register `--print [--profile <validID>]` or `--write ...`. `register --write` stays Run's consent refusal (exit 1); profileArg's no-args branch (reads the receipt) stays in Run. Problems: "expected list, probe, probe_state or register", "list/probe_state takes no arguments", "expected --profile <id>", "expected --print or --write", "unknown host_adapter command". `Usage = "host_adapter list | probe [--profile <id>] | probe_state | register --print [--profile <id>]"`.
- Rows (T2), one table per tool; Run gets a zero Store, install's Run `pkg ""` (install.go:63: `(pkg, version, args, out)`):
  - rejected: zero args; an unknown subcommand; one over the largest accepted shape; a duplicate option; an option with no value; journal `refile --to T` ("name --request <id>"). Each: identical Error() from CheckArgs and Run, ExitCode 2 by errors.As;
  - accepted: the largest shape per tool (e.g. `knowledge list --all`, `install --digest`): CheckArgs nil; Run's error, if any, has no ExitCode 2 (AR-2). A zero Store's Check does not panic (critic, store.go:34-41);
  - one state refusal per tool stays exit 1, through the existing test store (journal "request not found", knowledge "writer must be session").

### I3 cmd calls the checks; args.go goes -- main.go, args.go, version.go, project.go

- `command` gets `check func([]string) error`, required, never nil; rows use `<tool>.Usage`, `<tool>.CheckArgs`. version (arity 0) and pages_check (`[--write-how-checked]`) get cmd checks through local.Usage and stop printing usage.
- `run`: a check error is reported with its ExitCode; no args or an unknown name prints the table (`usage: factory <form>` per row) to stderr, exit 2.
- report writes every error to the package `stderr` inside its own body; `out` is for command output only (a1). Signature `report(err error, redact func(string) string) int` (choice 7). A failed stderr write keeps the exit code.
- Delete args.go (words, flagFirst, usageOf, the false comment: critic F3). `var stderr io.Writer = os.Stderr` moves to main.go.
- T1 rows, outside any project:
  - the walk: every `c` of `commands()` with `{c.name, "--bogus"}` (all 6 base commands refuse it; a later command with no check fails);
  - `journal tickets --bogus`, `journal refile`, `knowledge get`, `knowledge list --x`, `host_adapter probe --profile`, `host_adapter register --bogus`, `install --bogus`, `install --digest extra`, `version x`, `pages_check --x`, `nosuch`, no args.

  Each: exit 2, empty stdout, stderr holds the problem and `use factory <tool>` (the table for nosuch, no args). Edge shapes keep today's result: `journal tickets`, `knowledge list --all`, `host_adapter probe --profile x` exit 1 with "no root", now on stderr (project_test.go:151); `install --digest` reaches the package.
- version_test.go:45, 47, 48 read `usage:` from errs. TestCommandWriteFailure `unknown` stays exit 2.

### I4 Knowledge doors -- knowledge.go, keys.go, cli.go (Lead's list, F8 of t-10293PGG, E1, E2, E3)

- One builder `fileDoor(n int, problem string) error`, used once in validateHistory with its index. (d1): `knowledge.yaml event <n>: <problem>; move knowledge.yaml aside to start it empty, then record what you need again with factory knowledge add|set`. Problems: :122 `seq <m>, expected <n>`; :130 stale target; :152 unexpected key fields (a sibling); :156 stale row; :165 value row; :172 entry; :175 unexpected fields; :186 knowledge entry; :191 ambiguous value history; :198 supersession; E1 at keys.go:167 (replaces "fix or remove the event", F8).
- Whole-file texts take the same act: parse :100, read :67, CheckWork :87 "must be an ordinary file" (critic F8), CheckWork's raw :84, :91 as `knowledge.yaml in the work root cannot be read (<cause>)`, built once with :67 (F16).
- :146 and cli.go:211 name a door with no executor (F7). (c1): problem P = `<key> is set only by the person's authenticated answer, which this version cannot record`; the event text is `fileDoor(n, P)`; set says `P; work goes on with the default: <absent_means>` from the key row (AR-3).
- :318 (F16): `no live entry <id> with this key and area to supersede; factory knowledge list names the live entries, or add without --supersedes`.
- :326 (F16) returns :273's literal, one `errAnswer`: `answer cannot be authenticated; name a verified source`.
- keys.go:39 (raw ReadFile), :46, :51, :56, digest-pinned data (F4): `local.PackageDefect("data/knowledge-keys.yaml: <problem>")`.
- stays: keys.go:35 (only approvedStore builds a non-test Store, always with Package: F11); knowledge.go:267 (names the value to give).
- E3, knowledge.go:59: `rel, in, err := paths.Rel(s.Project, s.Work)`; refuse unless `err == nil && in && rel == paths.Marker`; text kept, built from paths.Marker.
- E2, keys.go:89-98: localPlace keeps IsLocal, `\:` and the control checks; its loop calls `local.Component(part)` for every part but "" and ".".
- Rows (T3, T5):
  - a corrupt-history table asserting `event <n>` and the act; whole-file and ordinary-file rows; :91 through a mode-000 file, skipped with the reason on Windows and under root (no portable fault reaches :84, same builder);
  - the person-only set row asserting the `absent_means` default; :318 asserting `factory knowledge list`; :326 asserting :273's text;
  - E2: `CON/x`, `a./b`, `a /b` refused, `./docs` accepted;
  - E3: Project/.light-factory accepted, Project/other refused; the Rel-error leg relies on paths' TestRelAbsError (the builder says so if no portable one);
  - edge beyond E2: an old knowledge.yaml with a device-name place in a set event now refuses the whole file under the E1 text; no release holds one (piece 2 is unreleased); a row pins it.

### I5 host_adapter doors -- adapter.go (Lead's message from node D's builder; F6; re-review F3)

- One builder `withProbeDoor(err)`: `<problem>; run factory host_adapter probe --profile <id>`. errNoReceipt loses its tail. `var errBadReceipt = errors.New("invalid probe receipt")` replaces the literal at :97 (selected), :257 (state) and "invalid local probe receipt" (:185). selected, state, Checked return through withProbeDoor; Status uses errors.Is. prepare (project.go:82-84) drops its wrap: one door.
- "invalid profile id" (:65), two callers: Session validates FACTORY_HOST_PROFILE before load (`FACTORY_HOST_PROFILE is not a profile id; set it to one that factory host_adapter list prints`); Checked validates r.Profile under errBadReceipt. load keeps the bare text (profileArg and list validate first).
- "profile unavailable": NotExist (:69) `profile <id> is not shipped; factory host_adapter list names the shipped ones`; other read errors (:72), unreachable after Verify (F4): local.PackageDefect.
- local.PackageDefect, naming the file, for "invalid profile" (:76), its required-field form (:79), "entry line unavailable" (:382), "profile list unavailable" (:297), "invalid session_id_from" (:123). A cmd row runs `register --print` on the real installed package (`installed` helper): shipped profiles and entry line are valid.
- Receipt group, probe door: "local probe receipt unavailable" (:181) becomes `host-probe.json in the work root cannot be read (<cause>)` with "move it out of the work root and run ..."; also "probe profile differs from the selected host", "local probe marker not recorded", "local probe profile or package changed", "local probe marker unavailable", "local probe marker mismatch".
- "synthetic probe unavailable" (:239) keeps its cause with %w (cmd redacts) and adds `; check that the work root is writable, then rerun factory host_adapter probe --profile <id>`.
- "invalid host session identifier" (:127): `the host's <NAME> value is not a session id; run from the host session, or unset FACTORY_HOST_PROFILE`.
- "package path unavailable" (:384-386), (b1): `paths.Rel(s.Project, s.Package)`, refused on err or !inside with `the package is outside the project; run the installed factory copy` (Verify's act, state.go:158).
- Rows (T3): TestBadArgumentsAndProfiles asserts each act; adapter_test.go:122, :327 take the new texts; (b1): TestCommands sets Project to the package's parent (as TestGuardAndEntry, :94), a new row refuses a package outside; a cmd row: prepare without a receipt gives `strings.Count(err, "host_adapter probe --profile") == 1`.

### I6 The approved copy through paths.Rel -- project.go:58-61 (ruling 3)

- `!filepath.IsAbs(approved)` still refuses; then `rel, in, err := paths.Rel(root.Project, approved)`, refused unless `err == nil && in && rel == "."`. Text unchanged; no Canon (choice 4).
- Rows (T4): the project path, with and without a trailing separator, accepted; project/sub, the parent, a relative path refused.
- stays (F16): project.go:63-66 (Lstat of Work), :67-70 (Abs of pkg): Find has just read Work (paths.go:48) and taken Abs of "." (:24), so only a race or a lost working directory reaches them; Verify, next, has the door.

### I7 cmd and install tests, commit (critic F4, F5, F6; ruling 2)

- F4: TestApprovedStoreAndPrepare, after the broken knowledge.yaml, `run(pkg, {"journal","tickets"}, &out)` with stderr in a buffer: exit 0, the `project knowledge: unavailable -- ` line in the buffer, none in out. The knowledge row (project_test.go:128) reads its refusal there (a1).
- F6: TestReport moves into version_test.go beside failedWriter and reads stderr.
- Ruling 2, no new row: TestInstallRefusals' "invalid" case (install_test.go:227-229) also asserts the (d1) act and `absent(t, filepath.Join(work, current))`.
- F16: install.go:88 becomes `local.PackageDefect("the executable has no version line")` (install_test.go:281 asserts "version line" and the act); install.go:70, :75 become `local.PackageDefect("package unreadable: <cause>")`, no row (no portable fault; :88 pins the builder).
- Commit: names AR-9, AR-2, AR-27, AR-4, AR-15, AR-3, and seam S5.

### I8 Journal doors and storyFolders -- tickets.go, journal.go, commands.go (Lead's item; F16)

- storyFolders: run `go_checks.py crap` first. Not listed (F10): quote the line, close. Listed: cut branches, same behaviour (`errors.Is(err, os.ErrNotExist)`; `fs.ReadDir(root.FS(), "stories")` for Open, ReadDir, deferred close); a row only if still listed. Coverage at least 85%.
- tickets.go:93 gains `; move the stories entry out of the work root` (journal_test.go:251).
- tickets.go:143: `refused: ambiguous ticket: <names>; repeat with one of them, spelled exactly` (journal_test.go:171).
- commands.go:60: `refused: request not found; factory journal tickets lists the tickets, and factory journal tickets --ticket <t> lists their requests` (journal_test.go:145 asserts it and no `context --free`).
- ErrUnwritable (journal.go:22): the wraps at :175, :198 add `; check that requests in the work root is a writable folder, then rerun`; the sentinel stays for errors.Is. Row: `requests` in the work root an ordinary file; refile refused with "request journal unwritable" and the act (estimate: the road through locked, :198).

### I9 Re-review t-10295PGG leftovers (forge/specs/reviews/20261215-pr101-piece2-fix-round2-rereview.md)

- F1 [P1], install_test.go:369-372, the vacuous C2 row (the forged receipt carries the new Tree): `orig := read(t, file)` before :355; at C2, START.md back to "release", control `put(t, file, orig)`, Verify succeeds; then `put(t, file, strings.Replace(orig, `"answers"`, `"extra":1,"answers"`, 1))`, refused with "installation receipt". The re-review's probe 2 (readWitness back to json.Unmarshal, `_ = local.DecodeJSON` kept) must be killed (DoD).
- F2 [P2], store.go:97-100 ordinaryPath: `return fmt.Errorf("work path part %q: %w", part, err)`; validTicket calls Component directly, unchanged. store_test.go: `Write("stories/PROJ-4./record.yaml")` names `"PROJ-4."`; `Write("stories/ok/CON.yaml")` names `"CON.yaml"`; a valid nested path is still written.
- F3: in I5 (errBadReceipt).
- F4 [P2], decode.go:105-108 percentRef, (e1): regex unchanged; the comment states the rule: a reference is `%`, a name of 3+ word characters starting with a letter or `_`, then `%`, and wins over an escape; an ASCII escape (`%00`-`%7F`) never matches; a non-ASCII escape (`%80`-`%FF`) followed by a word character and a later `%` reads as a reference and stays encoded (`%A9s%40`).

  TestRedact rows, input `"before " + X + " after"` with the existing `token` and `percent` (F15); observable: is the token masked; each `expected from: decode.go percentRef comment (t-10295PGG F4)`:
  - gap pinned: X = `%A9s` + percent(token); want the input (`%A9s%` takes the `%` of `%67`: `%A9s%67hp_q...`, no `gh`);
  - two-character name: X = `%A9` + percent(token); want `before <secret> after` (`%A9` an escape, the token whole);
  - first digit 7: X = `%7Fs` + percent(token); want `before <secret> after` (`%7F` an escape, `%67` kept);
  - underscore start: X = `%_ab` + percent(token); want the input (`%_ab%` a reference under every rule);
  - rows :70-71 stay; `Caf%C3%A9s` (no later `%`) is dropped: every rule decodes it, Redact shows nothing.

  Traces are the designer's reading (estimate); a disagreeing run is a spec defect to report, not an expectation to change.

## 3. Test files

Table rows only; one new test file, local/refusal_test.go (I1). Each test's `expected from:` names its finding (g4 12; t-10293PGG F1 to F8; t-10292PGG E1 to E3, D4; t-10295PGG F1 to F4; t-10296PGG F2, F3, F6, F7; AR-9).

## 4. DoD

`export GOTOOLCHAIN=go1.26.12`; each line's output goes into the hand-back. One builder runs all; split: [P1], [P2], [both] in each tree.
- [P1] `go -C factory vet` and `go -C factory test -count=1` over ./cmd/factory/ ./tools/install/ ./tools/journal/ ./tools/knowledge/ ./tools/host_adapter/ ./tools/local/ ./tools/paths/; [P2] over ./tools/local/ ./tools/secret_rows/; one builder: both.
- [both] `python -B forge/tools/go_checks.py <row>` for fmt, mod, vet, dead, staticcheck, errcheck, clone, cognitive: 0 findings each; crap: `go-crap: 0 findings; coverage c/t`, c/t at least 85%.
- [both] `python -B forge/tools/ci.py --base b509064c --only <job>` for words, size, rule-cuts, refs, pages, suppress, vulture, lint, universality (if it needs Python 3.12 locally, quote CI).
- [both] `python -B forge/tools/ci.py --base b509064c --head HEAD --only <job>` for secrets, worklist, rates, carry, clone, crap (F14); secrets matters most, as secret_rows_test.go gains rows.
- [Lead] go-test, go-windows, go-race, go-fuzz (ci-jobs.json ids), CI only: the Lead reads the run on each builder's pushed `w/<task>` head (`gh run list --branch w/<task> --limit 3`; `gh run view <id> --log-failed | python -B forge/tools/trim.py`). go-windows carries case (I6, E3) and device names (E2, I9 F2). Estimate: that a push starts the run.
- [P1] Greps over factory non-test, base as control: `filepath\.Rel\(|filepath\.Clean\(` 0 (base 3); `words\(|flagFirst|usageOf` 0 (base 9, critic); `ExitCode\(\) int` in tools 1, local/refusal.go (base 1, commands.go); `host_adapter probe --profile` in cmd/factory 0 (base 1); `errors.New("invalid probe receipt` in adapter.go 0 (base 2); `report\(out` in cmd/factory 0 (base 6); `context --free` in factory/tools Go code 0 (base 1); `answer cannot be authenticated` in knowledge.go 1 (base 2).
- [P1] Binary: `go -C factory build -o <scratchpad>/t-<id>-1/factory ./cmd/factory`; run the T1 list, walk included, in an empty folder; quote rc, stdout bytes, first stderr line.
- [P1] mutate_once (`--root <worktree>`), controls green, all killed: cmd `run` skips the check; knowledge parseArgs takes one extra positional; the re-review's probe 2 (I9 F1).
- Hand-back: `similar:` (commands of main.go::commands, refusals of the touched files, F2's path comparisons, report callers), `friction:`, `snag:` if any.

## 5. Readers

Lead's list (`dispatch.py context --all --owns <files>`): main.go 8 hits, version.go 3, all forge/archive (records, unchanged); the rest 0 outside owns; new exported names none. Per file:
- main.go: forge/tests/test_budgets.py:240, test_factory_build.py:57/104/135/149, test_rule_cuts.py:82/112 use the path as a fixture name in their own temp roots: unchanged.
- version.go: factory_build.py:117 reads `version` stdout, no args: unchanged.
- args.go (deleted): main.go (words, flagFirst), project.go and project_test.go (stderr): change here.
- project.go: cmd tests change here; report's PR-head callers and readers (F13) change in S5.
- install.go: project.go:44, project_test.go:68/72 change here; the `installed` helper's args are valid: unchanged.
- journal commands.go, journal.go: main.go (`project(journal.Run, true)`) changes here; ErrUnwritable's errors.Is reader (journal.go:195) unchanged.
- tickets.go: held, resolve unchanged in behaviour; journal_test.go:145, :171, :251 change here.
- knowledge cli.go, keys.go, knowledge.go: main.go changes here; project.go (Prefix via prepare) unchanged; install/state.go:175, swap.go:116 (CheckWork): signature kept, texts change; install_test.go:229, :352 assert "knowledge"/"knowledge.yaml", kept by every text.
- adapter.go: project.go (Checked, Session, Run) changes here; project_test.go:107 (a valid probe) unchanged.
- local/refusal.go: the four tools and cmd, all here.
- local/store.go ordinaryPath: caller Store.access (Read, Write, Create, Append); the text gains a prefix; `ends in \. or space|device name` over factory: only store.go:57/62/65, no row pins the bare text. validTicket unchanged.
- decode.go: comment only; decodeWord unchanged; secret_rows_test.go:70-71 stay.
- install_test.go, store_test.go, secret_rows_test.go: tests, no reader.
- Usage, CheckArgs: main.go only.
- Command stdout and stderr (a1): factory_build.py unchanged; ci `pages` reads exit code and log (with stderr); Go tests change here; no hook or craft page (F9); PR head (F13) in S5.

Readers-search over `dispatch.py::READER_ROOTS` less `RECORDS` (Grep glob `{forge,factory,.claude,measure/tools,.github}/** CLAUDE.md AGENTS.md` less the RECORDS globs), -i, `(cmd/factory/(main|args|project|version)\.go|install/install(_test)?\.go|journal/(commands|tickets|journal)\.go|knowledge/(cli|keys|knowledge)\.go|host_adapter/adapter\.go|local/(refusal|store)\.go|secret_rows/decode\.go|\bargs\.go\b|flagFirst|CheckArgs)`: 17 lines in 9 files (Grep count); positive control `cmd/factory/main\.go`, same glob: 11 in 5. Less archive: the three forge tests (fixture names), args.go, main.go. The three files r0 left out, `(\bstore\.go|\bdecode\.go|install_test\.go|refusal\.go)`: 1 hit, forge/archive/reviews/20261209-clean-spec-digests.md (a record). Blind spots:
- Transitive: the tools' Run functions are called only from cmd: `(journal|knowledge|hostadapter|install)\.Run\(` finds project.go:44/130, project_test.go:68/72/107; main.go passes journal.Run, knowledge.Run as values. report's callers: F13.
- Built name: none.
- Pinned values: `run probe --profile <id>|host_adapter probe|usage: factory|"usage:"|fix or remove the event|expected --profile <id>|expected --print or --write|list takes no arguments|probe_state takes no arguments|refused: use the named options|refused: choose tickets or refile|name --to <ticket>`: 32 hits in 11 files, all in the owns but factory_build.py ("usage: factory_build.py", short stem). craft-pages.yaml:13 pins `factory context --free` (section 8).
- Short stem: "usage" owes nothing. Prose: specs and archive stay as records.
- Stale base: b509064c is not origin/main; the PR head ebb916e1 is read through F13.

## 6. Forks (questions)

Ruled by the Lead, 15.12.2026, the owner away (decided by the Lead, until the owner's word; her list: the work-list record named in the accept note): (a1), (b1), (c1), (d1), (e1) -- each the recommended, reversible option. The builder follows these; the other options are not built.

The owner's list record for these forks: L-451PGG.

(a) Stream split: do all refusals go to stderr, or only usage?
- (a1) recommended: every report error goes to stderr; stdout carries command output only.
- (a2) usage on stderr, refusals (exit 1) on stdout.

Facts: RULES Contracts; probe_state and `knowledge list --all` print JSON (adapter.go:435-439, cli.go:84-98); factory_build.py reads errors from stderr (F9); g4 12 names "errors interleaving with JSON output". Cost of (a1): report and its callers here, the rows reading refusals from `out` (project_test.go:128, :151, T1 edges); on the PR head 11 report calls and 3 text rows (F13, S5). Cost of (a2): one command on two streams; a JSON caller checks the exit code before parsing.

(b) P2-REL: register with a package outside the project.
- (b1) recommended: paths.Rel, refusing when outside, with Verify's act.
- (b2) an outside form of paths.Rel ("../pkg").

Facts: on the cmd road the package is inside (F5), so (b1) changes no reachable behaviour; AR-4 and RULES Delivery print an outside path as her granted root plus `/`-segments, never `../`. Cost of (b1): two adapter tests adjust (I5); the outside form is S3.

(c) g1 F9: is there a person-only road for secret_patterns in piece 2?
- (c1) recommended: no. F9 leaves piece 2 as the open task L-450PGG (owns: the Load caller in cmd/project.go, a knowledge reader of the key, secret_rows LoadWithPatterns use); its executor is the piece landing an authenticated person-answer writer for knowledge, and piece 2's PR text lists it. Here only the texts at knowledge.go:146 and cli.go:211 change (I4).
- (c2) wire knowledge to LoadWithPatterns now.

Facts: F7. Cost of (c2): the reader always reads the default `none` (knowledge-keys.yaml:25), a reader with no producer (RULES Continuity). Which piece lands the person writer is not in the split plan (estimate; the Lead names it in L-450PGG).

(d) The door for a corrupt knowledge history (I4 fileDoor).
- (d1) recommended: "move knowledge.yaml aside to start it empty, then record again with factory knowledge add|set". It works for every event (F8) and keeps one writer (RULES, "One artifact, one writer").
- (d2) "correct event <n> by hand, or move it aside": parse's precedent, but the hand becomes a second writer.
- (d3) a new subcommand keeping the valid prefix and setting the rest aside as `.superseded` (RULES Refusals, "an interrupted artifact is continued by default"): machinery (CLAUDE.md, One experiment before machinery), a later node.

Facts: F8; no knowledge subcommand runs while the file is invalid.

(e) percentRef (re-review F4): an escape or a reference, which wins? The safe direction for redaction is not clear.
- (e1) recommended: references win, the regex is unchanged, the comment states the rule (I9), and a row pins the gap.
- (e2) escapes win: `^%(?:[G-Zg-z_][A-Za-z0-9_]{2,}|[A-Fa-f][G-Zg-z_][A-Za-z0-9_]+)%`.
- (e3) match both readings and mask when either matches.

Facts (F12): ASCII escapes, which token and password encodings use (`%2B`, `%2F`, `%3D`, `%40`), never match; the rows pin `%DB_PASSWORD%`, `%ABC%` as references. Costs: (e2) turns those into escapes, reopening g1 F7 (the C4-5 K3 door) for names starting with two hex letters (DB_, AB, DE); (e3) doubles the decode work and reopens F7 where the escape reading matches a row; (e1) leaves undecoded only a non-ASCII escape followed by a word character and a `%`, and the I9 gap row shows it can hide a token placed right after. Whether that matters goes to the F8 node of t-10292PGG (owner: the Lead; executor: the E builder), with L-448PGG; estimate: secret-patterns.yaml was not read row by row.

## 7. Small choices closed by the designer

1. One usage type in local/refusal.go, not four copies (all four tools import local).
2. Usage text `<problem>; use factory <form>`, printed alone for a known command.
3. Package-defect act "install another approved release": within the person's rights (RULES Refusals); the factory_findings road is S4.
4. FACTORY_SAFE_COPY not passed through Canon ("physical path" contract unchanged).
5. The names `CheckArgs`, `Usage` (as the PR head's `dashboard.Usage`).
6. Work-root files are named "<name> in the work root", never `.light-factory/...`.
7. report loses `out` rather than ignoring it: a PR-head caller fails to compile at the merge instead of writing to the wrong stream (S5).

## 8. Seams (named, not specced)

- S1 (t-10293PGG): the knowledge.Prefix default when knowledge is unreadable; nextTicket's literal "LOCAL". Owner: the Lead of the piece landing nextTicket (piece 4).
- S2: L-450PGG (fork c).
- S3: the printed path under a granted root outside the project (key work_root). Owner: the piece landing work_root.
- S4: factory_findings rows for package-defect refusals. Owner: the piece landing the collector.
- S5 (critic F1): report's PR-head callers and readers (F13). Owner: the Lead who merges main back into w/free-request-pilot after piece 2: the calls drop `out`, `invoke` returns both streams, the three text rows read stderr.
- S6 (critic F2): g4-12 for the commands of pieces 3 to 6 (exit_check, record, story start, docs_build, context), each with its tool's CheckArgs. Owner: the Lead of each piece; the T1 walk fails until then.
- Outside this node: craft-pages.yaml:13's entry line names `factory context --free`, not in piece 2 (owner: the Lead, a line in piece 2's PR text); g1 F8 node (secret_scan.py); L-448PGG, L-449PGG; the percent gap (fork e) to the F8 node.

## 9. Trail

Read: reviews t-10293PGG, t-10292PGG, t-10295PGG, t-10296PGG whole, g1 F9 and its head lines, g4 12; factory/RULES.md whole; frame spec section 1 and 2g; the split plan; cmd/factory main.go, args.go, project.go, version.go, project_test.go, version_test.go; install.go whole, state.go:95-184, swap.go:105-124, install_test.go:200-240, :330-373; journal commands.go:1-80, :200-304, journal.go:1-40, :185-218, tickets.go whole; knowledge cli.go, keys.go whole, knowledge.go:1-335; adapter.go whole, adapter_test.go:15-149; paths.go whole; local/store.go:55-115; decode.go:50-145; secret_rows_test.go:1-110; secret-patterns.yaml (github-token); knowledge-keys.yaml; budgets.json rows; go_checks.py:14-29; go_metrics limit lines; ci-jobs.json; ci.py usage and token lines; dispatch.py READER_ROOTS, RECORDS; critic.md readers-search line; review-p2 git HEAD, refs, log.

Greps over review-p2 (hits): `paths\.Rel\(|filepath\.Rel\(|filepath\.Clean\(` 5; F2 comparison pattern 2; `ExitCode|usageError|inputError` 10; `CheckWork|func Verify|Checked\(...` 21; `storyFolders` 4; `stories` in journal tests 6; `local\.Store\{` 3; `ends in \. or space|device name|invalid probe receipt|invalid local probe receipt|errNoReceipt` 10; percentRef shapes in secret_rows 6; F9 stdout readers 8 in 8; readers pattern 17 lines in 9 files, control 11 in 5, left-out files 1; pinned values 32 in 11; `.Run(` callers 5; `errors\.New\(|Errorf\(|invalid\(` tickets.go 8, commands.go 8; knowledge.go `Errorf|errors\.New|return err$` 35; test texts `unwritable|ambiguous ticket|version line|request not found|context --free` 6; `context --free` in factory 4; `report\(out` in cmd/factory 6; `answer cannot be authenticated` in knowledge 2; `stderr|errs` in cmd/factory 12.

No build, test or ci run by the designer (no shell). F13 is the critic's measurement.

## 10. Revision r1 (plan review t-10296PGG)

- F1: applied at I3, F13, section 1, section 5, fork (a), choice 7, S5, DoD.
- F2: applied at Manifest test, I3, S6.
- F3: applied at I2 Rows, Manifest test.
- F4: applied at Manifest edges, I9, section 4.
- F5: applied at I7, section 5.
- F6: applied at I9 F4, F15.
- F7: applied at F16, I4, I6, I7, I8, DoD greps.
- F8: applied at section 4, F14.
- F9: applied at I2.
- F10: applied at I1, section 3.
- F11: applied at section 1, I4, I7.
- F12: applied at section 5, forks (c) and (d), S2, Manifest non-goals.
