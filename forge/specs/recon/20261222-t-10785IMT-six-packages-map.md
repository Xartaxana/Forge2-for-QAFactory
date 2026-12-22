# Scout t-10785IMT: map of local, record, opened, host_adapter, exit_check, testpkg (final message, verbatim)

Map for t-10785IMT (scout, read-only, main checkout C:/QAFactory/forge2-repo). Keys are relative to C:/QAFactory/forge2-repo/. Nothing written; no edits, so no verification run; journal not touched.

Counting: nonblank non-test Go lines = Grep pattern `\S`, output_mode count, glob `!*_test.go`, per package dir. host_adapter: 659+206+529+652 (adapter, grant, launch, transcript; its testdata is excluded). Total 4366. No shell was available; all counts are Grep.

## factory/tools/local -- 555 lines; exported 25 read (12 funcs, 3 vars, 1 type, 9 Store methods), listed 0. Store fields (11) all read by callers.
- (1) none: every exported name has a non-test caller (`local\.(Name)` and `\.(Method)\(` searches).
- (2) `Component` and unexported `device` (store.go) vs `record/fields.go::availablePath` + `record/storage.go::deviceID`: same steps (trailing dot/space refusal, Windows device names). Also `package_data.go::RegularFile` and `ReadBounded`/`readLimited` vs `host_adapter/adapter.go::readHost` and `host_adapter/launch.go::readCapped` (open, LimitReader, 1 MiB refusal, outside the confined reader).
- (3) none. (4) none: callers in journal, free, host_adapter, collect, dashboard, knowledge, install, cmd.
- (5) none (no verbs or flags). `LaunchField` env names are named by other packages' code.

## factory/tools/record -- 1088 lines; exported 27 read (11 funcs, 1 var, 4 types, 11 methods), listed 2 under heads.
- (1) `Story.Sections` (story.go): only its definition matches `\.Sections\(\)|\bSections\(\)`. Control `\.(Sections\(\)|Routed\(\))` returns the Routed hits. Data keys with no producer: `Item.Group` (`group`; checkItem refuses non-empty, nothing sets it); `Story.ApprovedPlanSeq` (`approved_plan_seq`; refused unless nil). `goal.Status`/`goal.ID` (details.go) are written and never read.
- (2) `storyID` regex = `exit_check/result.go::label` (same set). `ModeWord` (mode.go), `local.FreeTicket` and `host_adapter::envProfile` share the env-read-and-check shape (partial). `storage.go::storyFile.write`/`encode` vs `host_adapter::writeJSON` (marshal, Check, Write; partial).
- (3) `openFile` path `stories/<id>/record.yaml` and `availablePath` (rejects `record.yaml`, `facts`): a folder layout in code; not checked against data.
- (4) Reached only from `factory record` (cmd record_cli.go, `recordCommand`): Add, Revise, Stale, Pause, Resume, Init (startRecord) and helpers appendBatch, validation.append, rowIndex.revision, cascade, initialize, change, mutate, Story.enter, editable. Reached only from `factory exit_check` (exit_cli.go checkExit): ObligationID, LinkedTest. Data key `follows` (Init param, always "" from startRecord, refused in checkHeader) and `local_checkpoints` (never set, refused). Not story-only: Load and the read path (validate, body, EmptyAllowed, Live, Required). `TicketDetails` is wired in cmd project.go:117 for journal and collect, so Load is reached from them. `ModeWord` (free) and `Digest` (also files.go) are non-story.
- (5) none in record. Its verbs are named by cmd record_cli.go (another package); START.md and data do not name `factory record`.

## factory/tools/opened -- 259 lines; exported 15 read (consts File, Max, None, Unknown, Cap, First; types Row, Found; funcs Add, Read, Standing, Branch, Match, Refuse, Count), listed 1 under heads.
- (1) `Row.Task` (`task`) and `Row.At` (`at`): written in free/ask.go:363, never read in factory non-test Go (control: the same search finds that literal).
- (2) `opened/branch.go::headOf` ref parsing is the only `ref: refs/heads/` in factory. `install/swap.go:236` Lstat of `.git` is partial. Read and firstLine both strip the BOM (same package).
- (3) none. (4) none: callers in free (ask.go, free.go, `factory free`).
- (5) none (no verbs or flags).
- Package-internal only (no outside caller): Match, Max, Cap, First, Found. Used outside: 10 of 15.

## factory/tools/host_adapter -- 2046 lines; exported 44 read (12 funcs, 2 vars, 1 const, 4 errs, 10 methods, 15 types), listed 1 under heads, 13 package-internal only.
- (1) `Record.FileSHA256` (grant.go, `json:"-"`): written in readGrant, never read. Its comment names a `claim` writing grant_sha256; `FileSHA256|grant_sha256` matches only grant.go in host_adapter. No exported name has zero non-test caller.
- Package-internal only: SessionForProfile, Launch.Call, Launch.Command (free.go:264 is exec.Command), Launch.Cost, ResultFields, ResultUsage, ToolRow, Neutral, ToolForm, Transcript, Count, Child, Record.
- (2) `adapter.go::readHost` + `load` decode vs `local.PackageData` (RegularFile + DecodeJSON). `launch.go::readCapped` vs `local.ReadBounded`/`readLimited`. `grant.go::readGrant` vs `record/storage.go::storyFile.read` (partial). `transcript.go::strictObject` and `decodeRecord` vs `local.DecodeJSON` (partial). Inside: `transcript.go::scan` vs `launch.go::results`/`readLine` (both read capped JSON lines). `transcript.go::printedID` cites journal.validID; no `validID` declaration found in journal non-test (control: `TokenKinds\s*=` matches).
- (3) `transcript.go::readMeta`: `.meta.json` suffix and keys `toolUseId`, `spawnDepth` (Claude Code subagent layout in code; data/hosts/claude-code.yaml has only `children: "{stem}/subagents/*.jsonl"`). `transcript.go::kindNames` appends `cache_write_total` (journal.TokenKinds lacks it; only the claude-code row names it). `scopeLaunch`/`scopeKey` ("launch", "usage_scope_launch"): comment says measured on one harness version. `adapter.go::commandBlock` literal `(light-factory command)`. `sessionName` regex covers two hosts (Claude and Codex env names), so it is not one-harness. Harness names: none in host_adapter Go (control: the same search finds them in testdata golden).
- (4) none: no import of record or exit_check; callers are cmd, dashboard, free, rows.
- (5) flag `--replace`: named only in host_adapter (Usage, grant.go refusals). Over factory minus tools: 0 hits (control `--name`: 1 hit in START.md). Verbs list, probe, register, grant are named in START.md:19, not head 5. Names only host_adapter code uses: files `host-probe.json`, `launch-grant.json`, and their keys package_digest, harness_version, config_sha256, profile_sha256, servers, tool_config, source. Search files_with_matches: only adapter.go and grant.go. Verb `collect path` in printedCommands is named by collect's Usage (another package); `free start` is in START.md.

## factory/tools/exit_check -- 347 lines; exported 8 read (funcs Check, Unreadable; types Result, Debt, Diagnostic, Unknown, Provisional; method ExitCode), listed 3.
- (1) `Provisional` type and key `provisional`: only the empty literal in result(), never appended. `Result.Group` (`group`): never assigned, compared against rows' zero Group. ExitCode's `Verdict == "met"` branch is unreachable: no code sets "met" (control: `Verdict:` and `Verdict =` hits in result.go).
- (2) `label` regex = record.storyID.
- (3) none.
- (4) The whole package is reached only from `factory exit_check` (cmd exit_cli.go checkExit; main.go table). Shared dependency: record.Load.
- (5) output key `owed_by`: named only in result.go (factory non-tools search: no hits in data or START).

## factory/tools/testpkg -- 71 lines; exported 5 read (Package, Profile, Must, Ok, Panics), listed 5 under (1).
- (1) All five: no non-test importer. `testpkg\.(Package|Profile|Must|Ok|Panics)` gives 674 hits in 36 *_test.go files and 0 in non-test files. The package sits in the production tree and is test-only.
- (2)-(5): none found in the searched scope; test files were not searched for head 2.

Trail. Files read: local/store.go, caller.go, package_data.go, json.go, refusal.go; record/story.go, contract.go, storage.go, record.go, edit.go, fields.go, history.go, pause.go, mode.go, files.go, trace.go, details.go; opened/opened.go, branch.go, match.go; host_adapter/adapter.go (1-700 and 700-710), grant.go, launch.go (1-569), transcript.go (1-707); exit_check/result.go, check.go, predicates.go, trace.go; testpkg/copy.go, must.go; cmd/factory/main.go (25-85), record_cli.go (84-193), exit_cli.go (10-30), project.go (108-131); data/hosts/claude-code.yaml, codex.yaml; knowledge/keys.go (108-131); RULES.md (1-107). Searches (hits): `^(func|type|var|const)\s` per package dir (all); `\S` count per dir; `\blocal\.(…)` qualified over factory (non-test, ~90 hits); `\.(RedactJoined|RedactText|ReadBounded|Locked|Append|Create)\(` (~50); `\brecord\.[A-Z]\w*` (~30); `\bopened\.[A-Z]\w*` (13); `\bhostadapter\.[A-Z]\w*` (~60); `\.(CallCancel|Call|Granted|Command|Cost|…)\(` (~35); `\bDigest\(|\.(Text|List)\(` (~50); `\.Sections\(\)` (1, the definition); `FileSHA256|grant_sha256` (host_adapter, 4 lines); `"met"|Verdict` (result.go); `--replace|--name|--print` (START.md 2, host_adapter 14, none elsewhere); `host_adapter` in factory minus tools (~50); `factory (record|…) (verb)` (START 0 for record; data 0); `FACTORY_(KIND|…)` (START 2, names only FACTORY_HOST_PROFILE and FACTORY_STORY); `uFEFF|0xFEFF|0x200B|"CON"|…` (~10); `testpkg\.` (674 in tests, 0 non-test).

Not done: unexported functions were not checked one by one for callers (only the ones on the path I read); host_adapter field readers (Request, Read, Found) were checked only by the dashboard count, not per field; dashboard/end.go `.Command(` receiver not checked; `--when` in data only partly checked; head 2 across test files not searched; record and exit_check tests not read. Verdict on removal: none given (the map only).
