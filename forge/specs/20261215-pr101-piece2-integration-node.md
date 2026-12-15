# t-10294PGG -- PR 101 piece 2 integration node (re-spec of node A, t-10287PGG)

One builder node. It replaces node A's spec. Node A failed twice on spec grounds: its owns were only `cmd/factory`, but its item needed the tools' own argument parsers (t-10293PGG, failure_class: spec).

## Manifest

- designer: forge/specs/20261215-pr101-piece2-integration-node.md (once accepted)
- base: `w/review-p2` at `b509064c`. B C D E are accepted; the Lead's message after re-review t-10295PGG moved their leftovers here (I9).
- owns:
  - cmd/factory: main.go, args.go (deleted), project.go, version.go, project_test.go, version_test.go
  - tools/install: install.go, install_test.go
  - tools/journal: commands.go, journal.go, tickets.go, journal_test.go
  - tools/knowledge: cli.go, keys.go, knowledge.go, knowledge_test.go
  - tools/host_adapter: adapter.go, adapter_test.go
  - tools/local: refusal.go (new), refusal_test.go (new), store.go (ordinaryPath only), store_test.go
  - tools/secret_rows: decode.go (percentRef only), secret_rows_test.go

  All paths are under factory/.
- non-goals:
  - Pieces 3 to 7. S1 is named in section 8, not specced.
  - factory/data/secret-patterns.yaml (L-448PGG, L-449PGG).
  - paths.go, install/state.go and swap.go; other parts of local/store.go.
  - Whether the percent-decoding gap matters for redaction (the F8 node of t-10292PGG).
  - A new subcommand.
  - g1 F9 wiring, unless fork (c) rules it in.
- edges:
  - One builder, starting from b509064c.
  - The Lead's rulings (1) to (3) are mapped in section 2.
  - Forks (a) to (e) are ruled before dispatch. Each item names the text that depends on a fork.
  - decomposable if the Lead wants two builders:
    - P1 = I1 to I8, owns everything except install_test.go, local/store.go, store_test.go, decode.go and secret_rows_test.go;
    - P2 = I9 F1, F2 and F4 plus the Lead ruling (2) row, owns those five files.
- project differs: n/a -- package-internal. The node changes argument forms, streams and refusal texts of package commands, and a project holds none of these. The one printed path (register's entry line) stays project-relative (AR-4). A package outside the project is fork (b). A work root outside the project (key work_root) is seam S3.
- free agent: no worse. A mistyped argument now gets the command's own form, exit 2, before any project opens; today it gets "no root". Changed texts give a move where there was none. These are free-path commands with no stages, so the cmd rows show the safety refusals (approved copy, launch fields, probe receipt) working on a path with no stages.
- manifest-skip: carry -- re-spec of a fix-round node (dispatch `carry: skipped`)
- test (strongest first):
  - T1 cmd TestUsageBeforeStore. Every command of main.go::commands, given bad shapes outside any project: exit 2, the tool's own text on stderr, stdout empty. Edge shapes reach the store.
  - T2 one parser per tool: CheckArgs and Run return the identical error for the same bad args, and every CheckArgs error has ExitCode 2. State refusals stay exit 1.
  - T3 doors: each refusal in I4/I5/I8 carries its act, and the probe door appears exactly once through cmd prepare.
  - T4 TestApprovedStoreAndPrepare: the F4 row through `run`; FACTORY_SAFE_COPY edges.
  - T5 install keeps its knowledge.yaml refusal (ruling 2); E2 and E3 rows; the register package-path row.
  - T6 I9: the C2 row with a control; store texts name the part; percentRef edge rows.
  - T7 the storyFolders crap row, only if go_checks names it (I8).
- DoD: section 4.

## 0. Facts

The Lead's dispatch facts (secretrows.Load at project.go:75, knowledge.go:146, the Run entries, project.go:59) are cited where used; adapter.go's Run is at :400 at this head. Designer's facts come from Read and Grep only, with no shell; any red or green is an estimate.
- F0 `.git/worktrees/review-p2/HEAD` points to `w/review-p2` = `b509064c`. The ref log shows d463e3a5, then merges of t-10290, t-10288, t-10289 and t-10291. The tree changed while I read: install.go turned from the 2-return to the 3-return paths.Rel. Line numbers are at b509064c.
- F1 paths.go:83 is `Rel(root, target) (string, bool, error)`. An Abs error is returned, never read as outside.
- F2 Path comparisons outside paths.Rel, factory non-test:
  - project.go:59 (`filepath.Clean(approved) != root.Project`);
  - adapter.go:384 (`filepath.Rel(s.Project, s.Package)`);
  - knowledge.go:59 (`filepath.Clean(s.Work) != filepath.Join(... ".light-factory")`), which is E3, still open.

  E2 is still open too: keys.go:89-98 localPlace keeps its own dot/space rule. Greps: `(==|!=)\s*[a-zA-Z.]*(Project|Work|Package|...)` gave 2 hits, project.go:59 (the control) and version_test.go:33. `filepath\.Rel\(|filepath\.Clean\(` adds the other two.
- F3 Grep `ExitCode` over factory/tools gives only commands.go:20 (missingDestination), and journal's inputError (journal.go:201-204) has none. So `journal tickets --bogus` inside a project exits 1 here. t-10293PGG F3 says exit 2, measured at d463e3a5. Estimate; command: `go -C factory run ./cmd/factory journal tickets --bogus; echo $?` in an approved project.
- F4 approvedStore runs install.Verify (project.go:72). Verify demands the installed copy `<work>/factory` and a tree digest equal to FACTORY_TRUST_SHA256 (state.go:141-166). So package data (data/hosts, craft-pages.yaml, knowledge-keys.yaml) is bad on the cmd road only if the approved release ships it bad, or in a dev build.
- F5 On the cmd road the package lies inside the project:
  - Work is `<project>/.light-factory` (paths.go:38), and Verify requires the package to be `<work>/factory`.
  - knowledge refuses key work_root (knowledge.go:145, :59).
  - The test store at adapter_test.go:35 puts Package in a separate TempDir, and TestCommands calls `register --print` on it (:75).
- F6 The door is said twice. project.go:83 wraps every Checked error as `run factory host_adapter probe --profile <id> on the approved copy: %w`, and errNoReceipt (adapter.go:85) already ends in `run probe --profile <id>`.
- F7 There is no person road for a person-only key:
  - add, stale and set require `--by session` (cli.go:118, 141, 197);
  - sessionObservation refuses `answer:` sources (knowledge.go:180-182);
  - validate refuses any work_root or secret_patterns event (:145-146).
- F8 A removal door is broken. validateHistory requires `Seq == i+1` (knowledge.go:121), and supersedes and stale targets name `KN-<seq>`. So deleting any event except the last invalidates the whole file, which makes E1's "fix or remove the event" (keys.go:167) a door that does not work.
- F9 Readers of factory command stdout. Grep `factory (knowledge|journal|host_adapter|install|version|pages_check)\b` (-i), over factory, forge/tools, forge/tests, forge/hooks, forge/*.md, .claude, measure/tools and .github, gives 8 hits in 8 files, all prose or refusal texts (control: project.go:83). Glob shows factory/hooks is absent and craft pages run nothing. Code readers:
  - factory_build.py:117 reads `version` stdout. Its runner (:19-24) pipes both streams with check=True and reports `exc.stderr`.
  - ci-jobs.json:8, job `pages`, runs `pages_check` for its exit code and log.
  - The Go tests.

  PR-head readers (pieces 3 to 7) are unmeasured. Estimate; command: `git grep -nE "factory (knowledge|journal|host_adapter|install)" origin/w/free-request-pilot -- factory forge/tools forge/hooks`.
- F10 budgets.json: crap_limit 20, go_coverage floor 85. storyFolders (tickets.go:79-111) has complexity 9 by reading (1 + 7 if + 1 for), so it exceeds CRAP 20 only below about 48.6% statement coverage. Rows reach it at journal_test.go:164-251 (absent, file, dirs and a stray file). Red is an estimate; command: `python -B forge/tools/go_checks.py crap`.
- F11 local.Store literals: Grep `local\.Store\{` over factory gives 3 hits, all tests (adapter_test.go:35, journal_test.go:19, knowledge_test.go:21). No non-test code builds a Store except approvedStore (`var s local.Store`, project.go:50).
- F12 The percent decoder (decode.go:105-121) tries `^%[A-Za-z_][A-Za-z0-9_]{2,}%` before the `%XY` escape. secret_rows_test.go:70-71 pins `%DB_PASSWORD%` and `%ABC%` as unmasked references, and both start with two hex letters. Re-review F4 witness: `%A9s%40` is kept as a reference.

## 1. Frame

Invariants touched, and the check each demands:
- AR-9 (a refusal names a door its party has). Rows read each changed act (T3); the probe door count is 1.
- AR-2 (no mid-stage refusal, no silent default): the journal warning row (T4), and no shape refused that Run accepts (T2).
- AR-27 (an unknown reported by name): the unreadable-knowledge warning, by name, on stderr (T4).
- AR-4 (one path resolver): grep `filepath\.Rel\(|filepath\.Clean\(` over factory non-test gives 0 (base 3).
- AR-15: secret_rows comment only, with the table untouched. Check: secret-patterns.yaml is absent from the diff.
- RULES Contracts, "if a caller parses stdout, nothing else goes to stdout": T1 asserts empty stdout (refusals per fork a).
- RULES One action, "a second parser of the same bytes is a defect": args.go is deleted, T2 shows CheckArgs and Run agree, and grep `words\(|flagFirst|usageOf` gives 0.
- RULES "a refusal's lines are built once": the usage and package-defect lines come only from local/refusal.go, the probe door only from host_adapter, and errBadReceipt is one literal (DoD greps).
- RULES "The class of a refusal says whose fault": shape errors exit 2, state and data refusals exit 1 (T2).
- RULES Changing the factory: the commit names AR-9, AR-2, AR-27 and AR-4 and how each is kept (critic F5).

variety: none -- no axis value is read. Axis 8 (host profile) is touched only in refusal texts, with no row and no harness branch.

Checks added or altered, with owner and class:
- CheckArgs per tool (the existing parser on a new road): data, shape.
- The approved copy through paths.Rel: data, safety (P13). It fails closed on an Rel error, and a case-only difference on Windows or macOS now passes (it was a false refusal).
- The knowledge work root through paths.Rel (E3): data, shape, fail closed.
- localPlace through local.Component (E2): data, shape, stricter.
- Checked validates the receipt profile id: data, shape.
- register's package path through paths.Rel (fork b): data, xref.
- percentRef: the rule is unchanged under (e1); only its comment changes.

Direction of error: the tools' parsers now gate before approvedStore, a more consequential role. A false refusal (CheckArgs refuses what Run accepts) would be a dead command. Run calls the same function first, so they cannot disagree (T2). A false accept is harmless: Run still refuses after the store, with the same text.

Adversarial inputs for T1/T2:
- `--profile ../x`, `-project` (one dash, which the flag package accepts), `--`, `--text ""`, duplicate options.
- `knowledge add --text -`: the check reads no stdin.
- `journal refile --request --to` takes `--to` as the value, as today.
- `register --write` passes the shape check and is refused by Run, exit 1.
- A usage error echoes only the caller's own argument, unredacted, because no store exists yet.

## 2. Items

The Lead's rulings in the dispatch `edges:` line (t-10294PGG; the Lead decides until the owner's word) map onto the items: (1) is I2 and I3, (2) is I7, and (3) is I4 (E2, E3, F8), I6 and I7 (F4, F5, F6).

### I1 local/refusal.go (new)

- `Usage(problem, form string) error` returns `<problem>; use factory <form>`, with `ExitCode() int` = 2. It is the only usage type. cmd's report already matches `interface{ ExitCode() int }` (project.go:33).
- `PackageDefect(what string) error` returns `factory package defect: <what>; install another approved release (factory install --project <folder> --trust-sha256 <digest>)`, exit 1 (section 7, choice 3).
- Rows: an empty problem; errors.As through a %w wrap.

### I2 Each tool exports `Usage` and `CheckArgs` (ruling 1)

Each tool exports `const Usage` and `CheckArgs(args []string) error`. CheckArgs never touches a store, stdin or files. Run calls the same parse first and goes on with its result. Shape errors become `local.Usage(problem, Usage)`.

- install (parse, install.go:33-48):
  - `CheckArgs` returns parse's error. parse wraps both the flag error (kept as the problem, for example "flag provided but not defined: -bogus") and the NArg or !valid error in local.Usage.
  - `Usage = "install --digest | --project <folder> --trust-sha256 <approved digest> [--after-cut]"`.
- journal (commands.go:234-298):
  - `parseArgs(args) (sub string, opts map[string]string, err error)` holds the switch, the allowed options per subcommand, and the refile shape: `--request` required, plus `--to` or `--about`.
  - missingDestination folds into parseArgs, and its type goes.
  - These become the problems: "choose tickets or refile", "use the named options with values", "use each option once", "name --to <ticket> or --about <words>".
  - inputError stays for state and data refusals (exit 1).
  - `Usage = "journal tickets [--ticket <t>] | refile --request <id> (--to <ticket> | --about <words>)"`.
- knowledge (cli.go:15-223):
  - One shape table, subcommand -> (positional count, allowed options), read by one `parseArgs` that absorbs `options`, `only` and the positional checks. runAdd, runStale, runGet, runSet and list read its result.
  - These become the problems: "expected get, set, ...", "unknown knowledge command", "expected unique --option value pairs", "nothing to record" (an empty value), "unknown option %s", "get/set requires a key", "stale requires an id", "free request listing takes no options".
  - "free request writer must be session" stays a policy refusal, exit 1.
  - `--text -` passes the check, and only Run reads stdin.
  - Usage is built from the table, not typed twice.
- host_adapter (profileArg :337-352, register :354-363, runCommand :408-445):
  - The shape: list and probe_state take no args; probe takes `[]` or `--profile <validID>`; register takes `--print [--profile <validID>]` or `--write ...`.
  - `register --write` stays Run's consent refusal, exit 1.
  - profileArg's no-args branch (it reads the receipt) stays in Run.
  - These become the problems: "expected list, probe, probe_state or register", "list/probe_state takes no arguments", "expected --profile <id>", "expected --print or --write", "unknown host_adapter command".
  - `Usage = "host_adapter list | probe [--profile <id>] | probe_state | register --print [--profile <id>]"`.
- Rows (T2), one table per tool: zero args; an unknown subcommand; the largest accepted shape; one over it; a duplicate option; an option with no value. Each row asserts that CheckArgs and Run (with a zero Store; Run fails on the shape first) return an identical Error() and that errors.As finds ExitCode 2. One state refusal per tool stays exit 1 (journal "request not found", knowledge "writer must be session").

### I3 cmd calls the checks; args.go goes -- main.go, args.go, version.go, project.go

- The `command` field becomes `check func([]string) error`. The rows use `<tool>.Usage` and `<tool>.CheckArgs`. version (arity 0) and pages_check (`[--write-how-checked]`) get cmd's own checks through local.Usage, and checkPages and version stop printing usage.
- `run`:
  - On a check error, print only that error text and return its ExitCode. The tool's text already holds the form.
  - With no args or an unknown name, print the table (`usage: factory <form>` per row) and return 2.
- Delete args.go (words, flagFirst, usageOf, and the false comment, critic F3). `var stderr io.Writer = os.Stderr` moves to main.go.
- Streams: usage and the table always go to stderr. Refusals from report follow fork (a). Under (a1), report writes to stderr at installPackage, project and adapter.
- T1 rows, run outside any project:
  - `journal tickets --bogus`, `journal refile`, `knowledge get`, `knowledge list --x`, `host_adapter probe --profile`, `host_adapter register --bogus`, `install --bogus`, `install --digest extra`;
  - `version x`, `pages_check --x`, `nosuch`, and no args.

  Each gives exit 2, empty stdout, and on stderr the tool's problem with `use factory <tool>` (the table for nosuch and no args). Edge shapes keep today's result: `journal tickets`, `knowledge list --all` and `host_adapter probe --profile x` exit 1 with "no root"; `install --digest` reaches the package.
- version_test.go:45, 47, 48 read `usage:` from an errs buffer. TestCommandWriteFailure `unknown` stays exit 2.

### I4 Knowledge doors -- knowledge.go, keys.go, cli.go (Lead's list, F8 of t-10293PGG, E1, E2, E3)

- One builder, `fileDoor(n int, problem string) error`, used once in validateHistory with the index it already has. Its text follows fork (d); under (d1) it reads `knowledge.yaml event <n>: <problem>; move knowledge.yaml aside to start it empty, then record what you need again with factory knowledge add|set`. The problems behind it:
  - :122 `seq <m>, expected <n>`;
  - :130 stale target;
  - :152 unexpected key fields (a sibling);
  - :156 stale row;
  - :165 value row;
  - :172 entry;
  - :175 unexpected fields;
  - :186 knowledge entry;
  - :191 ambiguous value history;
  - :198 supersession;
  - E1 at keys.go:167 (replaces "fix or remove the event", F8).
- The whole-file texts take the same act: parse :100, read :67, and CheckWork :87 "must be an ordinary file" (critic F8).
- :146 and cli.go:211 ("ask the person about knowledge:<key>") name a door with no executor (F7), so their text follows fork (c). Under (c1):
  - the event text is `fileDoor(n, "<key> is set only by the person's authenticated answer, which this version cannot record")`;
  - set says `<key> is set only by the person's authenticated answer, which this version cannot record; work goes on with the default: <absent_means>`, from the key row.
- keys.go:39 (a raw ReadFile error), :46, :51 and :56 are package data pinned by the digest (F4). Each becomes `local.PackageDefect("data/knowledge-keys.yaml: <problem>")`.
- keys.go:35 "missing package for knowledge defaults" stays without a door. Only approvedStore builds a non-test Store, and it always sets Package (F11).
- E3, knowledge.go:59: `rel, in, err := paths.Rel(s.Project, s.Work)`; refuse unless `err == nil && in && rel == paths.Marker`. The text is kept, built from paths.Marker.
- E2, keys.go:89-98: localPlace keeps IsLocal, `\:` and the control checks, and its loop calls `local.Component(part)` for every part except "" and ".".
- Rows (T3, T5):
  - one corrupt-history table asserting `event <n>` and the act;
  - the whole-file and ordinary-file rows;
  - E2: `CON/x`, `a./b`, `a /b` refused, `./docs` accepted;
  - E3: Project/.light-factory accepted, Project/other refused. The Rel-error leg relies on paths' own TestRelAbsError, and the builder says so if it cannot build one portably.
  - Edge beyond E2: an old knowledge.yaml whose set event holds a device-name place now refuses the whole file under the E1 text. No release holds such a file (piece 2 is unreleased). A row pins the text.

### I5 host_adapter doors -- adapter.go (Lead's message from node D's builder; F6; re-review F3)

- One door builder, `withProbeDoor(err)`, gives `<problem>; run factory host_adapter probe --profile <id>`.
  - errNoReceipt loses its tail.
  - `var errBadReceipt = errors.New("invalid probe receipt")` sits next to it and replaces the literal at :97 (selected) and :257 (state), and "invalid local probe receipt" (:185). One literal for one fact.
  - selected, state and Checked return them through withProbeDoor, and Status matches with errors.Is.
  - cmd prepare (project.go:82-84) drops its wrap, so the door appears once.
- "invalid profile id" (:65) has two callers:
  - Session validates FACTORY_HOST_PROFILE before load: `FACTORY_HOST_PROFILE is not a profile id; set it to one that factory host_adapter list prints`.
  - Checked validates r.Profile under errBadReceipt.

  load keeps the bare text (profileArg and list validate first).
- "profile unavailable":
  - On NotExist (:69): `profile <id> is not shipped; factory host_adapter list names the shipped ones`.
  - Other read errors (:72) are unreachable after Verify read every file (F4), so they use local.PackageDefect.
- local.PackageDefect, naming the file, for "invalid profile" (:76), its required-field form (:79), "entry line unavailable" (:382), "profile list unavailable" (:297) and "invalid session_id_from" (:123). A cmd row runs `register --print` through the real installed package (the `installed` helper), which pins the shipped profiles and the entry line as valid.
- The receipt group gets the probe door:
  - "local probe receipt unavailable" (:181) becomes `host-probe.json in the work root cannot be read (<cause>)`, with the act "move it out of the work root and run ...";
  - "probe profile differs from the selected host", "local probe marker not recorded", "local probe profile or package changed", "local probe marker unavailable" and "local probe marker mismatch".
- "synthetic probe unavailable" (:239) keeps its cause with %w (store texts; cmd redacts) and adds `; check that the work root is writable, then rerun factory host_adapter probe --profile <id>`.
- "invalid host session identifier" (:127): `the host's <NAME> value is not a session id; run from the host session, or unset FACTORY_HOST_PROFILE`.
- "package path unavailable" (:384-386) follows fork (b). Under (b1): `paths.Rel(s.Project, s.Package)`, refused on err or !inside with `the package is outside the project; run the installed factory copy`, the act of Verify at state.go:158.
- Rows (T3):
  - TestBadArgumentsAndProfiles asserts each act above.
  - adapter_test.go:122 and :327 take the new texts.
  - Under (b1), TestCommands sets Project to the package's parent (as TestGuardAndEntry does at :94), and a new row refuses a package outside the project.
  - A cmd row asserts prepare without a receipt gives `strings.Count(err, "host_adapter probe --profile") == 1`.

### I6 The approved copy through paths.Rel -- project.go:58-61 (ruling 3)

- `!filepath.IsAbs(approved)` still refuses. Then `rel, in, err := paths.Rel(root.Project, approved)`; refuse unless `err == nil && in && rel == "."`.
- The text is unchanged, and `approved` is not passed through Canon (section 7, choice 4).
- Rows (T4): the project path and the project path with a trailing separator are accepted; project/sub, the parent and a relative path are refused.

### I7 cmd tests and commit (critic F4, F5, F6; ruling 2)

- F4: in TestApprovedStoreAndPrepare, after the broken knowledge.yaml, run `run(pkg, {"journal","tickets"}, &out)` with stderr swapped for a buffer. Expect exit 0, the `project knowledge: unavailable -- ` line in the buffer, and none in out. The knowledge row (project_test.go:128) reads the stream fork (a) names.
- F6: TestReport moves into version_test.go beside failedWriter.
- Ruling 2: in install_test.go, `Run --project` over a project whose knowledge.yaml is broken is refused with "knowledge.yaml" and its act, and the installed tree stays unchanged.
- F5: the commit names AR-9, AR-2, AR-27 and AR-4.

### I8 storyFolders, tickets.go (Lead's item)

- Run `go_checks.py crap` first.
  - If storyFolders is not listed, quote the line and close.
  - If it is listed, cut branches without changing behaviour: `errors.Is(err, os.ErrNotExist)`, and `fs.ReadDir(root.FS(), "stories")` instead of Open plus ReadDir plus a deferred close. Add a row only if it is still listed.
- Sibling: "stories must be an ordinary directory" (:93) gains `; move the stories entry out of the work root`. A file or a link holds no story folder. journal_test.go:251 asserts the act.
- Coverage stays at or above 85%; the DoD quotes the go-crap line.

### I9 Re-review t-10295PGG leftovers (forge/specs/reviews/20261215-pr101-piece2-fix-round2-rereview.md)

- F1, install_test.go:369-372. The C2 row is vacuous: the forged receipt carries the substituted Tree.
  - Take `orig := read(t, file)` before :355.
  - At C2, with START.md back to "release": control `put(t, file, orig)`, after which Verify succeeds; then `put(t, file, strings.Replace(orig, `"answers"`, `"extra":1,"answers"`, 1))`, which is refused with "installation receipt".
  - The re-review's probe 2 (readWitness back to json.Unmarshal, with `_ = local.DecodeJSON` kept) must be killed (DoD).
- F2, store.go:97-100 ordinaryPath: `return fmt.Errorf("work path part %q: %w", part, err)`. journal validTicket calls Component directly and stays unchanged. Rows in store_test.go:
  - `Write("stories/PROJ-4./record.yaml")` names `"PROJ-4."`;
  - `Write("stories/ok/CON.yaml")` names `"CON.yaml"`;
  - a valid nested path is still written.
- F3: in I5 (errBadReceipt).
- F4, decode.go:105-108 percentRef, by fork (e). Under (e1) the regex is unchanged and the comment states the rule:
  - a reference is `%`, a name of at least three word characters starting with a letter or `_`, then `%`, and it wins over an escape;
  - an ASCII escape (`%00` to `%7F`, first digit 0-7) never matches;
  - a non-ASCII escape (`%80` to `%FF`) followed by a word character and a later `%` is read as a reference and stays encoded (`%A9s%40`).

  Rows in secret_rows_test.go, at and beyond the edge:
  - `%A9s%40` kept (pins the gap);
  - `%A9%40` decoded (a 2-character name);
  - `%7Fab%` decoded (first digit 7);
  - `Caf%C3%A9s` with no later `%` decoded to `Cafés`;
  - `%_ab%` a reference;
  - rows :70-71 stay.

## 3. Test files

Table rows only. The one new test file is local/refusal_test.go. Each test carries an `expected from:` comment naming its finding (g4 12; t-10293PGG F1 to F8; t-10292PGG E1 to E3 and D4; t-10295PGG F1 to F4; AR-9).

## 4. DoD

Run with `export GOTOOLCHAIN=go1.26.12`. Every line's output goes into the hand-back.
- `go -C factory vet` and `go -C factory test -count=1` over ./cmd/factory/ ./tools/install/ ./tools/journal/ ./tools/knowledge/ ./tools/host_adapter/ ./tools/local/ ./tools/paths/ ./tools/secret_rows/
- `python -B forge/tools/go_checks.py <row>` for fmt, mod, vet, dead, staticcheck, errcheck, clone and cognitive: 0 findings each. crap: `go-crap: 0 findings; coverage c/t` with c/t at least 85%. test, windows, race and fuzz run on CI (CLAUDE.md: narrow local runs only).
- `python -B forge/tools/ci.py --base b509064c --only <job>` for words, size, rule-cuts, refs, pages, suppress, vulture, lint and universality. If universality needs Python 3.12 locally, quote the CI result instead.
- Greps over factory, non-test, each with its base count as the control:
  - `filepath\.Rel\(|filepath\.Clean\(`: 0 (base 3);
  - `words\(|flagFirst|usageOf`: 0 (base 4 or more);
  - `ExitCode\(\) int` in tools: 1, local/refusal.go (base 1, commands.go);
  - `host_adapter probe --profile` in cmd/factory: 0 (base 1);
  - `errors.New("invalid probe receipt` in adapter.go: 0 (base 2).
- Binary: `go -C factory build -o <scratchpad>/t-<id>-1/factory ./cmd/factory`. Run the T1 list in an empty folder and quote rc, stdout bytes and the first stderr line of each.
- mutate_once (`--root <worktree>`), each with its control green, all killed:
  - cmd `run` skips the check;
  - knowledge parseArgs takes one extra positional;
  - the re-review's probe 2 (I9 F1).
- Hand-back: `similar:` (every command of main.go::commands, every refusal of the four Run paths, every path comparison in F2), `friction:`, and `snag:` if any.

## 5. Readers

Lead's list, from `dispatch.py context --all --owns <files>`:
- main.go: 8 hits, all forge/archive.
- version.go: 3 hits, all forge/archive.
- The rest: 0 outside owns.
- The new exported names: no readers.

Per file:
- main.go: forge/archive (8) is unchanged (records). forge/tests/test_budgets.py:240, test_factory_build.py:57/104/135/149 and test_rule_cuts.py:82/112 use the path as a fixture name in their own temp roots: unchanged.
- version.go: archive (3) unchanged. factory_build.py:117 reads `version` stdout with no args: unchanged.
- args.go (deleted): its readers are main.go (words, flagFirst) and project.go (stderr); both change here.
- project.go: the cmd tests change here.
- install.go: project.go:44 and project_test.go:68/72 change here. The `installed` helper's args are valid, so its behaviour is unchanged.
- journal commands.go and journal.go: main.go (`project(journal.Run, true)`) changes here.
- tickets.go: held and resolve are unchanged in behaviour.
- knowledge cli.go, keys.go, knowledge.go:
  - main.go changes here;
  - project.go (Prefix through prepare) is unchanged;
  - install/state.go:175 and swap.go:116 (CheckWork) keep the signature, only the texts change;
  - install_test.go:352 asserts "knowledge.yaml", which every new text keeps.
- adapter.go: project.go (Checked, Session, Run) changes here. project_test.go:107 (a valid probe) is unchanged.
- local/refusal.go: the four tools and cmd, all in this node.
- local/store.go ordinaryPath: its caller is Store.access (Read, Write, Create, Append), and the text gains a prefix. Grep `ends in \. or space|device name` over factory finds only store.go:57/62/65, so no row pins the bare text. validTicket calls Component directly and is unchanged.
- decode.go: decodeWord is unchanged. Under (e1) secret_rows_test.go:70-71 stays.
- install_test.go: a test, no reader.
- Exported Usage and CheckArgs: main.go only.
- Command stdout and stderr (fork a):
  - factory_build.py (version) is unchanged;
  - the ci `pages` job reads the exit code and log, and the log holds stderr as well;
  - the Go tests change here;
  - no hook or craft page reads it (F9);
  - PR-head readers are an estimate.

Readers-search over `dispatch.py::READER_ROOTS` less `RECORDS`. Pattern: `(cmd/factory/(main|args|project|version)\.go|install/install\.go|journal/(commands|tickets|journal)\.go|knowledge/(cli|keys|knowledge)\.go|host_adapter/adapter\.go|local/usage\.go|\bargs\.go\b|flagFirst|CheckArgs)`, -i: 42 hits in 19 files. Less specs and archive, the readers are the three forge tests above plus cmd's own args.go and main.go. Blind spots:
- Transitive: the tools' Run functions are called only from cmd. Grep `(journal|knowledge|hostadapter|install)\.Run\(` finds project.go:44/130 and project_test.go:68/72/107, and main.go passes journal.Run and knowledge.Run as values.
- Built name: none.
- Pinned values. The pattern `run probe --profile <id>|host_adapter probe|usage: factory|"usage:"|fix or remove the event|expected --profile <id>|expected --print or --write|list takes no arguments|probe_state takes no arguments|refused: use the named options|refused: choose tickets or refile|name --to <ticket>` gives 32 hits in 11 files. All are in the owns except factory_build.py ("usage: factory_build.py", a short-stem match).
- Short stem: "usage" owes nothing.
- Prose: specs and archive quote the forms and stay as records.
- Stale base: base b509064c is origin/main: no.

## 6. Forks (questions)

Ruled by the Lead, 15.12.2026, the owner away (decided by the Lead, until the owner's word; her list: the work-list record named in the accept note): (a1), (b1), (c1), (d1), (e1) -- each the recommended, reversible option. The builder follows these; the other options are not built.

(a) Stream split: do all refusals go to stderr, or only usage?
- (a1) recommended: every report error goes to stderr, and stdout carries command output only.
- (a2) usage on stderr, refusals (exit 1) on stdout.

Facts:
- RULES Contracts: "if a caller parses stdout, nothing else goes to stdout".
- probe_state and `knowledge list --all` print JSON (adapter.go:435-439, cli.go:84-98).
- The one code reader of stdout, factory_build.py, already reads errors from stderr (F9).
- Agents and terminals see both streams.
- g4 12 names "errors interleaving with JSON output".

Cost of (a1): report at three callers, and the rows reading refusals from `out` (project_test.go:128 and the T1 edge rows). Any PR-head reader that parses a refusal from stdout changes with its own piece. Cost of (a2): one command answers on two streams, and a JSON caller must check the exit code before parsing.

(b) P2-REL: register with a package outside the project.
- (b1) recommended: paths.Rel, refusing when outside, with Verify's act.
- (b2) an outside form of paths.Rel ("../pkg").

Facts:
- On the cmd road the package is always inside (F5), so (b1) changes no reachable behaviour.
- AR-4 and RULES Delivery print an outside path as her granted root plus `/`-segments, never `../`, so (b2) adds a forbidden form.

Cost of (b1): two adapter tests adjust (I5). The outside form belongs to seam S3.

(c) g1 F9: is there a person-only road for secret_patterns in piece 2?
- (c1) recommended: no. F9 leaves piece 2 as node N-p2-F9 (owns: the Load caller in cmd/project.go, a knowledge reader of the key, secret_rows LoadWithPatterns use). Its executor is the piece that lands an authenticated person-answer writer for knowledge, and piece 2's PR text lists it. Here only the texts at knowledge.go:146 and cli.go:211 change (I4).
- (c2) wire knowledge to LoadWithPatterns now.

Facts: F7, no writer can set the key. Cost of (c2): the reader always reads the default `none` ("shipped patterns only", knowledge-keys.yaml:25). That is a reader with no producer (RULES Continuity). Which piece lands the person writer is not in the split plan's piece list (estimate; the Lead names it).

(d) The door for a corrupt knowledge history (I4 fileDoor).
- (d1) recommended: "move knowledge.yaml aside to start it empty, then record again with factory knowledge add|set". It works for every event (F8) and keeps one writer (AR-14).
- (d2) "correct event <n> by hand, or move it aside". This follows the precedent of parse's "fix or remove it", but it makes the hand a second writer.
- (d3) a new subcommand that keeps the valid prefix and sets the rest aside as `.superseded` (RULES Refusals, "an interrupted artifact is continued by default"). It is machinery (CLAUDE.md, One experiment before machinery), so it would be a later node.

Facts: F8; no knowledge subcommand runs while the file is invalid.

(e) percentRef (re-review F4): an escape or a reference, which wins? The safe direction for redaction is not clear.
- (e1) recommended: references win, the regex is unchanged, the comment states the rule (I9), and a row pins the gap.
- (e2) escapes win: `^%(?:[G-Zg-z_][A-Za-z0-9_]{2,}|[A-Fa-f][G-Zg-z_][A-Za-z0-9_]+)%`.
- (e3) match both readings and mask when either matches.

Facts (F12):
- ASCII escapes, the form token and password encodings use (`%2B`, `%2F`, `%3D`, `%40`), start with 0-7 and never match the reference regex.
- The rows pin `%DB_PASSWORD%` and `%ABC%` as references.

Costs:
- (e2) turns those into escapes. That reopens g1 F7 (the references masked, the C4-5 K3 door) for names that start with two hex letters (DB_, AB, DE).
- (e3) doubles the decode work and reopens F7 wherever the escape reading matches a row.
- (e1) leaves undecoded only a non-ASCII escape that a word character and a `%` follow, which is text such as `Caf%C3%A9s`, not a token alphabet. That is an estimate: secret-patterns.yaml was not read row by row.

Whether the gap matters goes to the F8 node of t-10292PGG (owner: the Lead; executor: the E builder), with L-448PGG.

## 7. Small choices closed by the designer

1. One usage type, in a new local/refusal.go, rather than four tool copies. All four tools already import local.
2. The usage text is `<problem>; use factory <form>`. cmd prints only that text for a known command.
3. The package-defect act is "install another approved release". It is a move within the person's rights, and it asks nothing about the factory's own defect (RULES Refusals). The factory_findings road is S4.
4. FACTORY_SAFE_COPY is not passed through Canon. The "physical path" contract is unchanged on the safety side.
5. The names `CheckArgs` and `Usage`.
6. Texts name work-root files as "<name> in the work root", never as a hand-written `.light-factory/...` path.

## 8. Seams (named, not specced)

- S1 (t-10293PGG): the knowledge.Prefix default when knowledge is unreadable, and nextTicket's literal "LOCAL". Owner: the Lead of the piece that lands tools/journal/tickets.go::nextTicket (piece 4 per the split plan).
- S2: N-p2-F9 (fork c).
- S3: the printed path under a granted root outside the project (key work_root). Owner: the piece that lands work_root.
- S4: factory_findings rows for package-defect refusals. Owner: the piece that lands the collector.
- Outside this node: g1 F8 node (secret_scan.py); L-448PGG and L-449PGG; the percent gap (fork e) to the F8 node.

## 9. Trail

Read:
- the reviews: t-10293PGG whole; t-10292PGG whole; t-10295PGG whole; g1 F9 and its head lines; g4 12;
- factory/RULES.md whole; frame spec section 1 and 2g; the split plan;
- cmd/factory main.go, args.go, project.go, version.go, project_test.go, version_test.go;
- install.go whole, state.go:95-184, swap.go:105-124, install_test.go:330-373;
- journal commands.go:1-40 and :200-298, journal.go:190-214, tickets.go whole;
- knowledge cli.go and keys.go whole, knowledge.go:1-250;
- adapter.go whole, adapter_test.go:15-149;
- paths.go whole; local/store.go:55-115; secret_rows/decode.go:55-145;
- knowledge-keys.yaml; budgets.json rows; go_checks.py:14-29; go_metrics limit lines;
- dispatch.py READER_ROOTS and RECORDS; critic.md readers-search line;
- the review-p2 git HEAD, refs and log.

Greps, over review-p2, with hit counts:
- `paths\.Rel\(|filepath\.Rel\(|filepath\.Clean\(`: 5
- the F2 comparison pattern: 2
- `ExitCode|usageError|inputError`: 10
- `CheckWork|func Verify|Checked\(...`: 21
- `storyFolders`: 4
- `stories` in journal tests: 6
- `local\.Store\{`: 3, all tests
- `ends in \. or space|device name|invalid probe receipt|invalid local probe receipt|errNoReceipt`: 10
- `percentRef|percentEscape|%NAME%` shape in secret_rows: 6
- F9 stdout readers: 8 in 8, plus 22 files with matches
- the readers pattern: 42 in 19
- pinned values: 32 in 11
- `.Run(` callers: 5
- history texts in tests: 1

No build, test or ci run by the designer, which has no shell.
