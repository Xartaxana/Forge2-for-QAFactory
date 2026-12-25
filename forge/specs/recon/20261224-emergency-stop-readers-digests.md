# Emergency stop, phase 1: the scouts' digests of the readers re-check (24.12.2026)

Card L-589NRG. Brief: `forge/specs/recon/20261224-emergency-stop-readers-brief.md`. The final messages of the three scouts, verbatim, in the order they came back. Tree read: main c6b645a.

## List B, scout t-10955XKW

Digest t-10955XKW, list B of forge/specs/recon/20261224-emergency-stop-readers-brief.md, read-only re-check of the spec's readers. Tree: /home/user/Forge2-for-QAFactory, branch claude/beautiful-franklin-32vbzn, commit c6b645a (read from .git/refs/heads). All paths below are under factory/ unless marked forge/.

B1: holds. factory/data/free-stages.yaml: top is `"schema": "free-stages/1",` then `"rows": [`; top-level keys are schema and rows only, no `ceilings` key. Rows: free_onboard `"questions_max":10,"onboarding_version":1`; free_check `"groups_max":2`.
B2: holds. factory/tools/rows/free_stages.go::FreeStages: `func FreeStages(r *os.Root) ([]FreeStage, error)`; decodes via `table[freeRow](r, "free-stages")` into struct `freeRow` (fields id, label, runs_on, exit, groups_max, test_page, view_page, page, onboarding, questions_max, onboarding_version). Error text: `"free-stages.yaml (W-608LOQ): row %d (%s): %s"`.
B3: differs. factory/tools/rows/rows.go::table exists: `func table[T any](r *os.Root, name string) ([]T, error)`, but its body has no unknown-key check; it calls `local.PackageData(r, "data/"+name+".yaml", &t)`. The refusal is one call down: factory/tools/local/package_data.go::PackageData calls `DecodeJSON(data, into)`; factory/tools/local/json.go::DecodeJSON contains `dec.DisallowUnknownFields()`.
B4: gone -- factory/tools/rows/package.go, no such file. Search: Glob `**/package*.go` under factory/tools/rows: No files found. Positive control, same tool and `**` form: Glob `**/*.go` under factory/tools/rows: 9 files (assignments.go, rows.go, brief.go, free_stages.go, ...). Also Grep `free-stages` over factory: hits only in free_stages.go, free_stages_test.go, walk_check_test.go, walk_test.go and data/free-stages.yaml.
B5: every file under factory/ naming free-stages.yaml or calling FreeStages (Grep `free-stages|FreeStages\(`, output_mode content, unfiltered, about 40 hits):
- factory/tools/free/brief.go::freeTable: `return rows.FreeStages(r)` (calls FreeStages).
- factory/tools/free/gates_test.go (test helper): `tbl, err := rows.FreeStages(r)` (calls FreeStages).
- factory/tools/free/onboard_test.go, test of version 2: reads the file bytes, `strings.Replace(string(b), "\"onboarding_version\":1", "\"onboarding_version\":2", 1)`, writes it back (text edit).
- factory/tools/free/run_test.go::TestRenamedReorderedTablesSameRuns: names the file in a list and reads its bytes (text rename in test); a second test near `bytes.Replace(b, []byte(c.old), []byte(c.new), 1)` edits text.
- factory/tools/rows/free_stages.go::FreeStages: the reader.
- factory/tools/rows/free_stages_test.go, TestFreeStages: writes text bodies to data/free-stages.yaml and calls `FreeStages(r)`; TestOnboardingVersionReads / TestShippedFreeStages call FreeStages.
- factory/tools/rows/walk_check_test.go: `free, err := FreeStages(r)` (calls FreeStages); map entry `"free-stages.yaml": "rows"`.
- factory/tools/rows/walk_test.go, walkCases: `file: "free-stages"` with `old`/`replacement` text edits (text edit in test).
- Strings or comments only, no read: factory/tools/free/gates.go (message "the free-stages table has no rows"), free/brief_test.go comment, free/run_test.go comment at the TestRenamedReorderedTablesSameRuns header.
B6: holds. factory/tools/opened/opened.go::Read: `func Read(s local.Store) (rows []Row, skipped int, err error)`. The line reader is inside Read, no separate helper: BOM via `strings.TrimPrefix(string(data), "\uFEFF")`; lines via `strings.Split(..., "\n")` then `line = strings.TrimSpace(line)` (CRLF); a torn or unusable line: `if json.Unmarshal([]byte(line), &r) != nil || !usable(current(r)) { skipped++ }` (the code says "skipped", not "unread"). `func Add(s local.Store, r Row) error`. Constants: `File = "opened.jsonl"`, `Max  = 1 << 20`.
B7: holds. factory/tools/free/free.go::Usage (const): "...free said --task <id> --question <n> (--file <file> | --option <allow|deny|keep|undo>) | free said --task <id> --checker <n> --page <p> --file <file> | ... free resume --task <id> --choice <retry|without|stop> | ...".
B8: appendRow holds; refuseRunnerLed differs. factory/tools/free/state.go::appendRow: `func appendRow(s local.Store, rec Record, row Row) error`; it refuses through `mayWrite`: `func mayWrite(rows []Row, id string) error` with `if word := lastState(rows); journal.StateClosed(word) { return refusal(word, id) }` and doc "no writer writes after the request ended". state.go::refuseRunnerLed: `func refuseRunnerLed(s local.Store, rec Record, rs []Row) error`, refuses when `runnerLed(rs)`; runnerLed reads row shape only (`!journal.StateClosed(state) && (state == "running" || j >= 0 && str(rs[j]["brief"]) == "")`), its doc says "version 1.0.0's runner led this request". No version value is read; the refusal is by row shape, not by version 1.0.0.
B9: holds. forge/FACTORY.md, section "## 11. Числа и где они записаны", two rows verbatim:
`| Групп проверки в свободном запросе, не больше | 2 (проверяющие идут по очереди, не параллельно) | `free-stages.yaml`, `groups_max` на стадии проверки |`
`| Вопросов в онбординге | не больше 10 за всё знакомство с проектом (W-651LOQ); повторное знакомство только когда новая версия фабрики поднимает `onboarding_version` (W-652LOQ) | `factory/data/free-stages.yaml`, строка `free_onboard`, поля `questions_max` и `onboarding_version` |`
B10: gone -- factory/tools/free/ceiling.go, text ceilings.jsonl, key "ceilings": none under factory/. Searches: Glob `**/ceiling*` under factory: No files found. Grep `ceilings\.jsonl|"ceilings"|ceilings:|ceiling\.go` -i over factory: 0 matches. Positive control, same tool and filters with `-i`: Grep `ceiling` over factory: 1 hit, factory/craft/levels.md ("no case ceiling by story size applies"), prose only.
B11: holds. factory/tools/opened/opened.go::Add: `return s.Locked(File, func() error { return s.Append(File, append(line, '\n')) })`. The method: factory/tools/local/store.go::Store.Locked: `func (s Store) Locked(name string, change func() error) error`.
B12: holds. factory/tools/local/package_data.go::ReadText: `func ReadText(path string, limit int64, noun, shorten string) (string, error)`. factory/tools/paths/paths.go: `const ReplyFile = Marker + "/reply.md"` (a constant, not a function; Marker is ".light-factory").
B13: holds. factory/tools/rows/free_stages_test.go test functions: `TestFreeStages`, `TestShippedFreeStages`, `TestOnboardingVersionReads` (Grep `^func Test` gave these 3; the three heads were confirmed by Read).

Verification run: none. This run edited nothing (read-only), so no verification run was due. Verdict on journal.py: not run, none sent.
Memory: consulted the snapshot only; no memory fact bore on this task, nothing taken from it.

Trail:
Files read (Read): forge/specs/recon/20261224-emergency-stop-readers-brief.md; forge/specs/20261223-emergency-stop-spec.md (read whole, for context); factory/data/free-stages.yaml; factory/tools/rows/free_stages.go; factory/tools/rows/rows.go (1-60); factory/tools/free/onboard_test.go (110-134); factory/tools/free/run_test.go (66-80, 893-909); factory/tools/free/brief.go (290-300); factory/tools/free/gates_test.go (30-40); factory/tools/local/package_data.go (1-35); factory/tools/local/json.go; factory/tools/local/store.go (1-140, 258-270, 303-345); factory/tools/opened/opened.go; factory/tools/free/free.go (1-60); factory/tools/free/state.go (134-250); factory/tools/paths/paths.go (1-30); factory/tools/rows/walk_test.go (50-62); factory/tools/rows/walk_check_test.go (34-42); factory/tools/rows/free_stages_test.go (14-18, 44-57, 64-82); forge/FACTORY.md (298-316); .git/refs/heads/claude/beautiful-franklin-32vbzn.
Searches (Grep, Glob): Grep `func table|DisallowUnknownFields|func |unknown` on rows/rows.go (1 hit area, table at line 14); Grep `free-stages|FreeStages\(` over factory (about 40 hits, content); Grep `Ceiling|ceiling|ceilings` -i files_with_matches over factory (1 file: craft/levels.md); Grep `ceilings\.jsonl|"ceilings"|ceilings:|ceiling\.go` -i over factory: 0 (count); same over repo root: 19 hits in 10 files, all under forge/ (not in scope); Grep `ceiling` -i content over factory: 1 hit (control); Grep `"groups_max"|free-stages\.yaml` -i over factory: 26 occurrences in 7 files (control for the quoted-key shape); Grep `^func (appendRow|refuseRunnerLed|Usage|subcommands|status|said)\b...` on tools/free: 6 hits; Grep `^func Test` on free_stages_test.go: 3 hits; Grep `ReplyFile` over factory: 7 hits; Grep for mayWrite/refusal/timing and related on tools/free: definitions only; Glob `free*.go` and `*.go` on tools/free (control); Glob `**/ceiling*` on factory: 0; Glob `**/*.go` on tools/rows: 9 (control); Glob `**/package*.go` on tools/rows: 0; Glob `**/stage*.go` on factory/tools: 0 (no positive value; not relied on); Glob `**/*.go` on tools/rows, control for `**`: 9 files.

Not done: (1) Not checked: the rest of run_test.go's TestRenamedReorderedTablesSameRuns body after line 80, and free_stages_test.go beyond the three test heads and the body near FreeStages(r) calls, because the B5 claim needs only how the file is read. (2) Not checked: factory/tools/free/gates.go is named only in a message string (Grep), not read in full; the claim that it does not call FreeStages rests on the Grep `FreeStages\(` hit list. (3) Not checked: the complete body of the walk test table in walk_test.go beyond the first 12 cases. (4) Not checked: whether the spec's "ceilings" key appears in any file outside factory/ (only forge/ hits were listed by Grep, out of scope). (5) Lists A and C were out of this dispatch's scope and were not read. (6) Commit identity of c6b645a was read from the branch ref file, not with git log.

The Lead's spot check (24.12.2026): `sed -n 1,40p factory/tools/rows/rows.go` shows `table[T any]` decoding into an inline struct of `schema` and `rows` through `local.PackageData`; `grep -n DisallowUnknownFields factory/tools/local/*.go` gives `json.go:32`; `ls factory/tools/rows/*.go` shows no `package.go`. B3 and B4 confirmed.

## List A, scout t-10954XKW

Digest for t-10954XKW (list A only, read-only). Root: /home/user/Forge2-for-QAFactory, working tree as checked out. This tier has no shell, so I could not check the tree's git HEAD against c6b645a or run any tests. No file was edited, so no verification run applies.

**List A, one line per item**

A1: holds | /home/user/Forge2-for-QAFactory/factory/cmd/factory/main.go::command | `type command struct { name string; usage string; run func(string, []string, io.Writer) int; check func([]string) error // the tool's own parser of the arguments; never nil, runs before any project opens }`. Four fields; no whileStopped or stoppedExit field.

A2: holds | /home/user/Forge2-for-QAFactory/factory/cmd/factory/main.go::commands | returns `[]command{...}` of positional four-value rows, e.g. `{"version", "version", version, checkVersion},`. Verbs in order: version, install, host_adapter, knowledge, journal, collect, free, dashboard (8 rows). No stop row.

A3: holds | /home/user/Forge2-for-QAFactory/factory/cmd/factory/main.go::run | `func run(root string, args []string, out io.Writer) int { for _, c := range commands() { if len(args) > 0 && args[0] == c.name { if err := c.check(args[1:]); err != nil { return report(err, nil) }; return c.run(root, args[1:], out) } }; return usage() }`. Calls c.check then c.run; reads no project between them.

A4: differs | main.go::commands; /home/user/Forge2-for-QAFactory/factory/cmd/factory/project.go::project | host_adapter is a row (`{"host_adapter", hostadapter.Usage, adapter, hostadapter.CheckArgs},`), but its runner `adapter` calls `openStore(root)` directly, not `project`. exit_check is not a row of commands() (see A5). `project` is `func project(fn action, records bool) func(string, []string, io.Writer) int`: it calls openStore, then prepare, then fn, then report. Its callers are the commands() rows knowledge (records false), journal (true), collect (true), free (true), dashboard (false).

A5: gone | /home/user/Forge2-for-QAFactory/factory/tools/exit_check/ (folder) and result.go::ExitCode | no such folder, no such package and no ExitCode there. Searches: Glob `factory/tools/exit*/**` = 0 files; Glob `factory/tools/**/*.go` lists no exit_check package; Grep `exit_check` over factory/ = 1 hit, project_test.go::TestUsageBeforeStore, the row `{[]string{"exit_check", "--story", "S-1"}, "usage: factory version"}`. Positive controls: Glob `factory/tools/paths/**` = 3 files; Grep `exit_check` found its one real hit.

A6: holds | factory/tools/paths/paths.go::Find | `func Find(start string) (Root, error)`. No-root error: `fmt.Errorf("no root: walked %s .. %s; run inside the project or install with factory install --project <folder>", first, dir)`.

A7: holds | factory/tools/local/store.go::Store, ::Create, ::ReadBounded | `type Store struct { ApprovedDigest string; WorkInfo os.FileInfo; Package, Project, Work, Version, Session string; Request string // ...; Redact func(string) string; Wait time.Duration }`. `func (s Store) Create(name string, data []byte) error` (body: `return s.access(name, true, func(r *os.Root, p string) error { return fresh(r, p, data) })`). `func (s Store) ReadBounded(name string, limit int64) (data []byte, err error)`. Create on an existing file: `fresh` opens with `os.O_CREATE|os.O_EXCL|os.O_WRONLY` and returns that open error; the existing file is not overwritten. Create has no doc comment.

A8: holds | factory/tools/local/json.go::DecodeJSON; factory/tools/local/store.go::ModelView | `func DecodeJSON(data []byte, target any) error`, doc: "DecodeJSON reads one record with the lowercase field names of the local schemas. encoding/json alone accepts repeated keys and case aliases." `func ModelView(text string) string`, doc: "ModelView is the text as a model reads it: line ends made "\n"; the bidi controls (U+200E, U+200F, U+202A-U+202E, U+2066-U+2069), the tag characters (U+E0000-U+E007F) and the control characters (a terminal obeys ESC) dropped; U+200C and U+200D stay, a Persian word needs them." Second doc line: "The one home: Check here and the knowledge view call it (local cannot import knowledge)."

A9: differs (the line's place and form) | factory/tools/free/free.go::status, ::subcommands, ::Usage | `func status(s local.Store, a map[string]string, out io.Writer) error`. Row type: `map[string]struct { flags map[string]bool; need []string; run func(local.Store, map[string]string, io.Writer) error }`; one row: `"status": {map[string]bool{"task": true}, nil, status},`. No printed line starts with `continue: factory free next`. The words sit mid-line: via status to view (factory/tools/free/state.go::view) to doorLine (state.go::doorLine), which for a running request prints `m.part("part_led_continue", ...)`; the row's text (factory/data/assignments.yaml, kind `part_led_continue`) is "This request goes on step by step; continue: factory free next --task %(task_id)s". Other mid-line forms: state.go::waitingNotes `"answers in; continue: factory free next --task %s\n"`; ask.go::listNext `"recorded; when they said the rest comes later, wait for it; else: factory free next --task " + id`.

A10: differs | factory/tools/journal/commands.go::allowed | `var allowed = map[string]map[string]bool{"tickets": {"ticket": true}, "refile": {"request": true, "to": true, "about": true}, "remind": {"days": true}}`. Keys are tickets, refile and remind (remind has runRemind). factory/tools/journal/account.go adds no verb and no entry to allowed or commands(); it adds StateKinds, StateClosed, FirstWords, SameTarget, AccountEntries, Looked, Question, Steps, Count, NamedBlock.

A11: holds | factory/tools/install/swap.go::createIgnore, ::ignoreFile | text written: `f.WriteString("/factory/\n/factory.*/\n/install.json*\n/request.md\n/reply.md\n")`. ignoreFile: `info, err := work.Lstat(name); if err == nil && info != nil { return "kept", nil }`; then `if !first || !hasGit(project) { return "absent", nil }`; else createIgnore. createIgnore opens with `os.O_WRONLY|os.O_CREATE|os.O_EXCL` and `if errors.Is(err, os.ErrExist) { return "kept", nil }`. No stopped.json line.

A12: differs (second heading) | factory/START.md, headings "## Recover the assignment" and "## Work on one request" | both headings hold. "Work on one request" holds the `free said` line: "pass their answer on with `factory free said --task <id> --question <n> --file .light-factory/reply.md`". "Recover the assignment" does not name `factory journal tickets --ticket <ticket>`; its text: "When the id is lost, `factory free status` with no `--task` lists every request that is not finished, with its first words, and the way to go on with it or to end it." The string `journal tickets` occurs once in START.md, under "Work on one request": "Use `factory journal tickets` to find previous work"; `tickets --ticket` occurs 0 times.

A13: holds | factory/cmd/factory/verbs_test.go::TestNamedVerbsAreShipped, ::TestShippedVerbsAreNamed; factory/cmd/factory/project_test.go::TestUsageBeforeStore; factory/tools/free/run_test.go::TestStatusWritesNothingAndNamesABigRowsFile | all four found by Grep `^func Test...`. TestUsageBeforeStore walk: for each row of commands() it runs `[c.name, "--bogus"]` and expects exit 2, empty stdout and stderr containing `"use factory " + c.usage`, plus a fixed list of extra shapes; then three largest accepted shapes must reach the store (stderr "no root").

A14: holds | factory/tools/install/install_test.go::TestInstallLifecycle | assertion: `if got := read(t, filepath.Join(work, ".gitignore")); !strings.Contains(got, "/install.json*") || !strings.Contains(got, "/request.md\n/reply.md\n") { t.Fatal(got) }`.

A15: holds | /home/user/Forge2-for-QAFactory/forge/mechanisms.json, the row for factory/tools/opened: `{"id": "factory/tools/opened", "protects": "her recorded option is stored for one glob and one branch and listed by `free status`; the exit check reads it", "origin": "L-343JGZ, hook draft N2 (W-648LOQ, D-54HOU)", "cost": "one store read per `free status`, a count walk of at most 10000 entries per ban question", "pays": "Local operator and package maintainer", "detector": "Go tests in factory/tools/opened and factory/tools/free (the other-branch rows) fail when a row opens another branch or a free word opens a place; the exit check's row in factory/tools/free/changes_test.go fails when a place opened on another branch hides a change", "skip": "The go-test and go-windows jobs run on pushes and pull requests."}`. Keys: id, protects, origin, cost, pays, detector, skip.

A16: holds | factory/tools/stop (absent), factory/cmd/factory/main.go::commands, factory/ (text `stopped.json`) | no folder tools/stop; commands() has no `stop` verb (its rows are the eight in A2); no `stopped.json` anywhere under factory/. Searches: Glob `factory/tools/stop/**` = 0 files; Grep `stopped\.json` case-insensitive over factory/ = 0 hits; Grep `"(stop|version)"` over factory/cmd/factory = 1 hit, main.go's version row. Positive controls: Glob `factory/tools/paths/**` = 3 files; Grep `"(stop|version)"` found the version row; Grep `install\.json` case-insensitive over factory/ = 6 occurrences in 5 files. Note for the main session, not a verdict: the word `stop` exists as a `free resume --choice` value (factory/tools/free/free.go::Usage, `--choice <retry|without|stop>`).

A17: holds (question answered) | factory/START.md; factory/tools/paths/paths.go; factory/tools/install/install.go, ::tree.go::packageShape | the literal path `.light-factory/factory/bin/<os>-<arch>/factory` is in START.md (the step "From the project folder use the installed executable `.light-factory/factory/bin/<os>-<arch>/factory`"); START.md also has `bin/<os>-<arch>/` and "`bin/` holds no executable for this system". tools/paths names neither: its only constant is `const Marker = ".light-factory"`. tools/install builds it from constants: `marker = paths.Marker`, `current = "factory"`, `incoming = "factory.incoming"`; packageShape refuses a package without bin/: `errors.New("a package must contain START.md and bin/")`.

A18: holds (question answered) | factory/cmd/factory/main.go::commands (row `{"dashboard", dashboard.Usage, project(dashboard.Run, false), dashboard.CheckArgs},`); factory/tools/dashboard/end.go::StartEnd, ::EndBuild; factory/tools/free/save.go::closeEnded, ::closeAnswer, ::pathLine | the detached build is the child `dashboard page --end`, run by the dashboard row (cmd.go::pageEnd, which runs placePage in a goroutine under the cap). It is started by `StartEnd` (`exec.Command(exe, "dashboard", "page", "--end")`, then cmd.Start and Process.Release), wired in main.go::main (`dashboard.Start = dashboard.StartEnd`) and reached through `EndBuild` (`if err := Start(s); err != nil {...}`). The callers of EndBuild are free's save.go::closeEnded, ::closeAnswer and ::pathLine (one call each).

**Trail**

Files read (under /home/user/Forge2-for-QAFactory): forge/specs/recon/20261224-emergency-stop-readers-brief.md (whole); forge/specs/20261223-emergency-stop-spec.md (whole); factory/cmd/factory/main.go (whole); factory/cmd/factory/project.go (whole); factory/cmd/factory/project_test.go (the TestUsageBeforeStore area); factory/tools/paths/paths.go (whole); factory/tools/local/store.go (whole); factory/tools/local/json.go (whole); factory/tools/free/free.go (whole); factory/tools/free/state.go (view area, doorLine area, waitingNotes area); factory/tools/journal/commands.go (whole); factory/tools/journal/account.go (whole); factory/tools/install/swap.go (whole); factory/tools/install/tree.go (packageShape); factory/tools/install/install.go (constants, by Grep); factory/tools/install/install_test.go (TestInstallLifecycle area); factory/START.md (lines 1 to 36); factory/data/assignments.yaml (the part_led_continue row); forge/mechanisms.json (the factory/tools/opened row); factory/tools/dashboard/end.go (whole); factory/tools/dashboard/cmd.go (CheckArgs, Run, pageEnd); factory/tools/free/ask.go (listNext, by Grep).

Searches (hit counts; Grep unless noted):
- Glob `factory/tools/{stop,paths,local,exit_check,free,journal,install,opened,rows}/*.go`: no stop or exit_check files.
- Glob `factory/tools/**/*.go`: no exit_check or stop package.
- Glob `factory/tools/stop/**`: 0 (control: Glob `factory/tools/paths/**`: 3).
- Glob `factory/tools/exit*/**`: 0.
- `exit_check|ExitCode` over factory/: exit_check 1 (project_test.go); ExitCode in local/refusal.go, free/free.go, host_adapter/adapter.go and test files (control: non-zero).
- `stopped\.json` (-i) over factory/: 0 (control `install\.json` (-i): 6 in 5 files).
- `"(stop|version)"` over factory/cmd/factory: 1 (main.go version row).
- `continue: |factory free next` (non-test) over factory/: 11 hits; the words appear mid-line, see A9.
- `gitignore` over factory/tools/install: 4.
- `Work on one request|Recover the assignment|free said` over START.md: 3.
- `journal tickets` over START.md: 1; `tickets --ticket` over START.md: 0.
- `^func Test(...)` over factory/: the 4 named tests found, plus 3 more install tests.
- `func DecodeJSON|func ModelView|func ReadText|ReplyFile =` over factory/: one definition each.
- `dashboard.Start|StartEnd|EndBuild` over factory/: main.go (1), end.go (2), save.go (3 calls).
- `factory/bin|bin/` over START.md and tools/paths, tools/install: 7 hits.

**Not done**
- No shell in this tier: git HEAD and the claim that the tree is today's main (c6b645a) were not checked; no test run; no verification run (no edits).
- List B and C are not in scope and were not read beyond what A needed.
- A9 and A18 are answered by reading code paths; the printed output was not executed.
- No item was left unreached: A1 to A18 each have a line.

The Lead's spot check (24.12.2026): `grep -rn exit_check factory --include='*.go'` gives one hit, `cmd/factory/project_test.go` (the usage row); `ls factory/tools` shows no `exit_check` and no `stop`; `grep -n '"remind"' factory/tools/journal/commands.go` shows the key in `allowed`; `sed -n '/^func commands/,/^}/p' factory/cmd/factory/main.go` prints the eight rows the digest lists. A2, A5, A10 confirmed.

## List C, scout t-10956XKW

DIGEST t-10956XKW: list C (C1 to C19) of /home/user/Forge2-for-QAFactory/forge/specs/recon/20261224-emergency-stop-readers-brief.md, checked against the tree as it stands (main). Read-only: no edits, so no verification run was due; journal.py was not run. Lists A and B were not answered (the dispatch says no list other than C). Paths below are repo-root paths; the prefix /home/user/Forge2-for-QAFactory/ is omitted. `factory/` and `forge/` are the repo's own folders.

C1: differs. factory/tools/free/next.go::hand: `func (r *runner) hand(st rows.FreeStage, k, page int, text string, returned bool) error`. It writes the brief (`r.s.Write(r.rec.name+"/"+name, []byte(text))`, name = `briefs/%d-%s.md`) and the stage_start row (`appendRow(r.s, r.rec, r.startRow(rs, st, k, page, name, returned))`). No other non-test writer of `briefs/` or kind `stage_start` exists in tools/free. The door: next.go::door chooses `kind, slots := "part_next_led", ...` and `if same || r.reopened(rs) { kind, slots["stage"] = "part_next_same", st.Label }`. Differs on errStop: on the hand-out path hand returns `errHanded` (`return errHanded`, next.go:206), never errStop. Callers, each returning hand's result unchanged: next.go::handCut (`return r.hand(st, k, r.lastPage(k), brief+"\n\n"+cut, false)`, :171), next.go::handOut (:254), next.go::sendBack (:263), next.go::handPage (:284), ask.go::answerTurn (:672).

C2: holds. `func (r *runner) lead(rs []Row) error` (next.go:73; a method on *runner). Doc: "lead takes the request from its rows: a stage handed and returned is gated, then the stages go on from the row after the last gate row." `func agentLed(rs []Row, id string) error` (next.go:64). Doc: "agentLed is the one state precondition of `next` and `said` alike: the request is running, resumed or waiting for an answer." Its body refuses other states with refusal(state, id).

C3: holds. `func deadEnd(s local.Store, rec Record, st rows.FreeStage, why string) error` (run.go:627). Body whole (run.go:627-651):
```
func deadEnd(s local.Store, rec Record, st rows.FreeStage, why string) error {
	rs, err := readRows(s, rec)
	if err != nil {
		return err
	}
	items, err := rows.ReadAssignments(s.Package)
	if err != nil {
		return err
	}
	if modeOf(rs) != "live" {
		if err = appendRow(s, rec, Row{"kind": "stopped", "stage": st.ID, "why": why}); err != nil {
			return err
		}
		return errStop
	}
	m := &maker{items: items}
	question := m.part("part_dead_end", "", map[string]string{"step": st.Label, "why": why, "task": rec.Rel, "task_id": rec.ID})
	if m.err != nil {
		return m.err
	}
	if err = appendRow(s, rec, Row{"kind": "dead_end", "stage": st.ID, "why": why, "question": question}); err != nil {
		return err
	}
	return errStop
}
```
Callers (non-test): only run.go::planLeft (`return deadEnd(r.s, r.rec, st, why)`, run.go:554). The only non-test `"kind": "dead_end"` writer is run.go:647. Non-live modes write `stopped` (run.go:637).

C4: holds. `type runner struct` (run.go:24) fields, types as read (comments omitted): s local.Store; rec Record; table []rows.FreeStage; items []rows.Assignment; index []string; plan *Plan; onboard bool; live bool; answers []int; once string; returned bool; cut bool; out io.Writer. `func returnKept(rs []Row, stage string, k int) bool` (run.go:598). `func (r *runner) giveBack(st rows.FreeStage, k int, all []string) error` (run.go:572; giveBack is a method, not a plain function).

C5: holds. `func refusal(word, id string) error` (state.go:251). Callers: free.go::resume (`return refusal(word, rec.ID)`, free.go:308); next.go::agentLed (`return refusal(state, id)`, next.go:66); state.go::mayWrite (`return refusal(word, id)`, state.go:138). No other caller in tools/free non-test.

C6: holds. state.go::timing (state.go:648-660), whole:
```
func timing(rs []Row) string {
	var waited float64
	for i, r := range rs {
		if j := slices.IndexFunc(rs[i+1:], func(n Row) bool { return slices.Contains(stateKinds, kindOf(n)) }); kindOf(r) == "waiting" && j >= 0 {
			from, to := at(r), at(rs[i+1+j])
			if from.IsZero() || to.Before(from) { // no time, or the clock stepped back
				return "waiting for the person: unknown\n"
			}
			waited += to.Sub(from).Seconds()
		}
	}
	return fmt.Sprintf("waiting for the person: %.0f s\n", waited)
}
```
Its only caller is view (state.go:318).

C7: differs (2 of 3 hold). (a) holds: state.go::writeRow (state.go:121): `if row["at"] == nil {` / `row["at"] = time.Now().UTC().Format(time.RFC3339Nano)`. (b) holds: `func modeOf(rs []Row) string` is in state.go:98, not in mode.go; doc: "modeOf is the mode the `start` row recorded ("" for none): live, comparison or night."; it returns `""` when there is no start row (`return ""`, state.go:102). (c) differs: state.go::view (`func view(s local.Store, rec Record, rs []Row, out io.Writer, err error) error`, state.go:276) does not call openQuestions directly. It calls `lastQuestions(s, rec, p)` (state.go:311), and lastQuestions calls `openQuestions(s, p, d, rec.Rel+"/"+f)` (state.go:493).

C8: holds. `func saidQuestion(s local.Store, rec Record, rs []Row, n int, option, file string, out io.Writer) error` (ask.go:391). Its last print is `_, err = fmt.Fprintln(out, saidNext(state, open, answerGiven(rs), rec.ID))` (ask.go:429). The dead-end line from saidNext (ask.go:443-444): `case state == "dead_end":` / `return fmt.Sprintf("recorded; factory free resume --task %s --choice retry hands it to the stage when it runs again", id)`. `func saidWrite(s local.Store, rec Record, n int, option, file string) error` exists (ask.go:489).

C9: holds (the choice set holds plus extra values). `func offeredAt(row Row, choice, id string) ([]string, error)` (free.go:274). Body (free.go:274-289):
```
func offeredAt(row Row, choice, id string) ([]string, error) {
	switch kindOf(row) {
	case "dead_end":
		return []string{"retry", "stop"}, nil // an old row may list `without`, which no longer answers a dead end
	case "waiting":
	default: // none, running, resumed: only the stop is a way out of a request nobody has asked a question
		if choice != "stop" {
			return nil, fmt.Errorf("free: the request is not at a dead end or waiting for an answer; only --choice stop ends it now; see factory free status --task %s", id)
		}
		return []string{"stop"}, nil
	}
	if choice == "retry" {
		return nil, fmt.Errorf("free: a waiting request is answered, not retried: factory free said --task %s --question <n> --file %s", id, paths.ReplyFile)
	}
	return []string{"without", "stop"}, nil
}
```
free.go::resume (free.go:294) reaches the write through answerAt (`return answerAt(s, rec, i, row, choice, out)`, free.go:327) or closeList (free.go:325). answerAt writes the row by `claim(s, rec, again, Row{"choice": choice, "stage": stage}, before...)` (free.go:380). claim calls claimRows with kind "resumed" (state.go:168-169), and claimRows writes `row["kind"] = kind` (state.go:178). The field holding the choice is `"choice"`. Choices: offeredAt gives retry, without, stop; ask.go::endWaiting also writes a resumed row with `"choice": "answered"` (ask.go:578); closeList writes `"without"` (free.go:349). `stop` ends the request as a `stopped` row (free.go:398, claimRows(s, rec, "stopped", ...)), not as `resumed`.

C10: gone -- factory/tools/free/entry.go::otherState: no such symbol under factory/. Search: Grep `otherState|func openPlaces|func debt\(|func wayOut|func modeWord` over factory/ with `openOthers` in the same pattern set; result: 0 hits for otherState. Positive control, same query: `openOthers` hit at entry.go:58. The nearest current symbol: `func openOthers(s local.Store, m *maker, term time.Duration) (o others, err error) {` (entry.go:58); doc: "openOthers reads every request of the project before this one is recorded (W-627LOQ, n7-5e: a second command while a request is open must not put two workers on one stand). The caller of a start holds `free-start`." The start check is free.go:144: `if open.readable > 0 && !as.anyway {`. The word otherState occurs only in forge/specs/ files.

C11: gone for openPlaces; debt and wayOut hold. gone -- factory/tools/free/changes.go::openPlaces: no `func openPlaces` under factory/. Search: Grep `openPlaces` over factory/ gives only `openPlacesOf` (ask_test.go:582-583, 594, 648). Positive control: that same query returns the openPlacesOf hits. The work-folder exclusion sits in changes.go::exitChanges (changes.go:85): `work, perr := paths.WorkRel(s.Project, s.Work, "")` (:94) and `if !slices.ContainsFunc(qs, answered) && !opened.Match(work+"/**", c.Rel) && !opened.Allowed(places, c.Rel) {` (:103). holds: `func (r *runner) debt(st rows.FreeStage, k int, problem string) error` (changes.go:239). holds: `const wayOut = "; way out: "` (gates.go:531); it is a const, not a function.

C12: differs. assignments.yaml row part_dead_end (data/assignments.yaml:94-98), keys: "kind": "part_dead_end", "stage": null, "text": "The step \"%(step)s\" stopped, so the request waits for your choice. Why: %(why)s.\n(retry) Run the step \"%(step)s\" once more as a fresh agent. The factory: one more run of this step and its cost. You: nothing more. The result: as planned, if this run succeeds.\n(stop) End the request here. The factory: nothing more. You: the record %(task)s and the debts below. The result: only what is done so far.\nAnswer with one word: retry or stop.\nFor the agent only: factory free resume --task %(task_id)s --choice <the word>". No key `lines` in part_dead_end. Rows with a key `lines`: part_ask (:163), part_ask_list (:188), part_open_request (:236), part_remind (:257), ban_question (:284), changes_question (:298), free (:315). Rows part_next_same (:120), part_next_led (:140), gate_return (:40) and part_ask_led (:170) are present and have no `lines`. The `common` block with `command_text` is gone: Grep `command_text` over factory/ gives 7 hits in 5 files (data/craft-pages.yaml:1, host_adapter/adapter_test.go:1, pages_check/pages_check_test.go:1, pages_check/run_test.go:3, pages_check/selfcheck.go:1); none in data/assignments.yaml. Positive control: the craft-pages.yaml hit in that query. The only `common` in assignments.yaml is prose (in the free_final text).

C13: holds. factory/tools/rows/testdata/briefs/amend-rows.txt, all 35 names, one per line: part_dead_end, part_why_form, part_why_retry, part_old_runner, part_led_continue, part_next_led, part_next_same, part_cut, part_cut_door, part_in_flight, part_ask, part_onboard_request, part_onboard_words, part_ask_led, part_ask_list, part_answer, part_answer_words, part_answer_list, part_final_again, part_knowledge, part_knowledge_field, part_knowledge_none, part_pointer, part_knowledge_nocopy, part_checkers, part_ticket, part_done_led, part_open_request, part_open_list, part_remind, part_remind_waiting, part_scope, part_account, part_language, part_runs. TestPartRows (rows/brief_test.go:76) reads it at :81: `raw, err := os.ReadFile("testdata/briefs/amend-rows.txt")`, then :82 `listed := strings.Fields(string(raw))`. golden.json holds no part_ceiling: Grep -i `ceiling` over factory/ gives one hit, craft/levels.md:12 (prose); the same query covers golden.json.

C14: holds. tools/dashboard/capture.go:660: `var stageEnds = []string{"gate", "gate_return", "waiting", "stage_start", "done", "stopped", "dead_end"}`. Read by capture.go::windows (`func windows(s local.Store, sp *Span) (out []Window, launched bool, err error)`, capture.go:709) at :726: `if !slices.Contains(stageEnds, kind) {`.

C15: holds, with one note. next_test.go::TestRunnerLedRequestOnlyStops (next_test.go:330; body to :375) asserts at :364: `strings.Contains(err.Error(), "--choice <retry|stop>")`; the text is produced by state.go::refusal (state.go:254). next_test.go::TestNextReturnsOnceThenDeadEndsDebtsAndDrops (next_test.go:179). stub_test.go::host (stub_test.go:128): `func host(t *testing.T, mode string) (s local.Store, logFile string)`. stub_test.go::walk (stub_test.go:208): `func walk(t *testing.T, s local.Store, rec Record) (out string)`. Note: `happy` is no Go identifier. It is the mode string passed as `host(t, "happy")` (for example next_test.go:341), which loads `filepath.Join(data, "stub", mode+".json")` (stub_test.go:151), i.e. testdata/stub/happy.json.

C16: holds. Every non-test writer of "kind" in tools/free, with its writer:
- start: free.go::startRecord (`row := Row{"kind": "start", ...}`, free.go:169)
- stage_start: next.go::startRow (next.go:221)
- gate: run.go::gate (run.go:521)
- gate_return: run.go::giveBack (run.go:585)
- waiting: ask.go::park (ask.go:594)
- dead_end: run.go::deadEnd (run.go:647)
- stopped: run.go::deadEnd (run.go:637, non-live modes); also claimRows kind "stopped" via free.go::endRequest (free.go:398)
- resumed: state.go::claimRows (state.go:178), reached through state.go::claim (state.go:169) from free.go::answerAt (:380), free.go::closeList (:349), ask.go::endWaiting (:578)
- done: run.go::stages (run.go:104)
- saved: run.go::saveOnce (run.go:153)
- doubted: run.go::doubtOnce (run.go:184)
- knowledge_dropped: run.go::planLeft (run.go:560)
- debt: changes.go::runner.debt (changes.go:240); state.go::gateFinds builds unstored debt rows (state.go:363)
- carried: ask.go::carriedRow (ask.go:564)
- unattended: free.go::unattendedFirst (free.go:359)
- save_note: save.go::noteRow (save.go:42)
- knowledge_written, knowledge_staled: save.go::writeFact (save.go:433, :435)
- knowledge_not_written: save.go::reject (save.go:498)
The spec's kinds start, stage_start, gate, gate_return, waiting, dead_end, done, stopped, resumed, and the marks doubted and saved, all have writers. Search: Grep `"kind":|kind:|Row\{"kind"` over tools/free, excluding tests (about 45 lines). Function names from Grep `^func ` in save.go.

C17: holds in value, differs in location. The 15 is in forge/budgets.json:17: `"go_cognitive": {"unit": "limit", "ceiling": 15},`. Reader: forge/tools/go_checks.py:80 `row = data["rows"]["go_cognitive"]`. Tool: forge/tools/go_checks.py:23 `"cognitive": ("github.com/uudashr/gocognit/cmd/gocognit@v1.3.0", [], ("factory", OWN)),`. Searched roots: .github/ (3 workflow files, globbed), forge/ci-jobs.json, factory/, for gocognit|gocyclo|cognitive|cyclop|cyclo: no gocognit/gocyclo/cyclop anywhere in them. forge/ci-jobs.json:17 `{"id": "go-cognitive", ..., "command": "python -B forge/tools/go_checks.py cognitive", ...}` is the only cognitive hit outside comments (positive control for this query). factory/ hits are comments only (ask.go:81, free.go:386, save.go:138, free_stages.go:138 and others).

C18: holds. tools/free/mode.go has one function: `func modeWord() (string, error)` (mode.go:19). Its doc: "modeWord is the one reading of a run's mode (C-4, N7): FACTORY_MODE (the one carrier both roads share, set by the arm), else live." A var `modeWords` (mode.go:15) is not a function.

C19: differs. gates.go does not read the row key `groups_max`; it has no such literal (its only hit is the comment at gates.go:230). It reads the struct field: routeSets (gates.go:231): `if st.GroupsMax > 0 {` / `grouped[w], max = true, st.GroupsMax` (gates.go:236-237). The ceiling is applied in checkerProblems (gates.go:246-249): `if max > 0 && len(p.Checks) > max {` / `out = append(out, fmt.Sprintf("`checks` holds %d checkers, at most %d", len(p.Checks), max))`. The key is decoded at rows/free_stages.go:37 (`GroupsMax  *int     `json:"groups_max"``) and copied at :141-142 (`if row.GroupsMax != nil {` / `stage.GroupsMax = *row.GroupsMax`).

TRAIL
Files read (Read tool): tools/free/next.go (whole), run.go (whole), state.go (whole), ask.go (whole), free.go (whole), entry.go (whole), mode.go (whole), changes.go (whole), gates.go (225-274, 526-535), save.go (30-49, 336-365, 536-539); tools/free/next_test.go (179-180, 326-375); tools/free/stub_test.go (100-229); tools/free/run_test.go (72-74, 441-442); tools/rows/free_stages.go (whole); tools/rows/free_stages_test.go (14-18, 64-68, 77-81); tools/rows/brief_test.go (72-101); tools/rows/testdata/briefs/amend-rows.txt (whole); tools/dashboard/capture.go (655-740); tools/dashboard/end.go (1-60); data/assignments.yaml (1-321, two reads); forge/budgets.json (13-18); forge/tools/go_checks.py (21-24, 76-82); forge/specs/recon/20261224-emergency-stop-readers-brief.md (whole).

Searches (Grep unless marked Glob; hits as counted in output):
- tools/free: `deadEnd\(|"dead_end"|\bhand\(|errStop|briefs/` (all hits; non-test callers as above).
- tools/free non-test: `"kind":|kind:|Row\{"kind"` (writer list above).
- factory/: `refusal\(`, `modeOf\(`, `func modeWord` (refusal: free.go:308, next.go:66, state.go:138, state.go:251; modeOf: ask.go:133, run.go:636, state.go:98).
- repo: `openPlaces|groups_max|GroupsMax|otherState|openOthers` (control hits: openOthers entry.go:58 and openPlacesOf ask_test.go:583; otherState 0 in factory/; GroupsMax hits: free_stages.go:18,37,57-58,85,128,141-142; gates.go:236-237; run.go:127,130,269; brief.go:71).
- factory/: `command_text` (7 hits, 5 files; control craft-pages.yaml:1); assignments.yaml: `"common"|common` (1 hit, prose).
- factory/: `part_ceiling|ceiling` with -i (1 hit, craft/levels.md:12; none in golden.json).
- factory/: `stageEnds` (capture.go:660, 726).
- factory/: `TestRunnerLedRequestOnlyStops|TestNextReturnsOnceThenDeadEndsDebtsAndDrops|func host\(|func walk\(` and `func TestPartRows|amend-rows|golden\.json|part_ceiling` (brief_test.go:76, 81; next_test.go:179, 330; stub_test.go:128, 208).
- forge/: `go_cognitive|go_cyclomatic` (budgets.json:16-17; go_checks.py:80; tests).
- factory/ + .github + ci-jobs: `gocognit|gocyclo|cognitive|cyclop|cyclo` (ci-jobs.json:15-17; comments in factory; 0 gocognit).
- Glob .github/**/*.yml (3 files, control for the .github scope); Glob factory/tools/free/testdata/stub/happy.json (exists).

Not done
- Lists A and B: not answered (out of this dispatch's scope).
- The whole text of rows/walk_test.go walkRoot, and install.go/tree.go beyond the lines cited: not needed for list C.
- C16 kinds written from packages other than tools/free (journal, dashboard) were not checked; the item asks for package free only.
- Hit counts are as printed by the search tool; several long greps (`deadEnd|hand|errStop`, `"kind"`) were read as lists, not tallied.
- No test was run (read-only dispatch).
- Length: the digest exceeds the 2,000-character final-message cap in CLAUDE.md Worker duties, because the brief requires verbatim quotes for 19 items. The Lead should decide whether to accept this or ask for a shorter form.
- Memory: none of the memory notes were used for this answer.
