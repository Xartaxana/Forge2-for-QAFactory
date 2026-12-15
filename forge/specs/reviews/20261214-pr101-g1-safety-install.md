# PR #101 g1 review: install, host_adapter, local, secret_rows, paths, collect (t-10267PGG, head ebb916e)

Critic verdict. Accept or reject is the Lead's call. The decisions below are proposals.

## Verdict lines

install: fit_with_fixes -- the digest, the staged copy and the swap with undo are sound. Fixes: the digest differs between Windows and POSIX (F1), the stories-held refusal and the partial-V refusal have no door (F2, F3), and the exec bit is never tested (probe 1 survived)
host_adapter: blocker -- shared code knows Claude Code's transcript schema with no host-profile row behind it (F4, provision 8), and Run replaces every refusal's door with one generic line (F5). failure_class: capability
local: fit_with_fixes -- a stale lock gives "retry" for ever, with no door (F6). The case-folding row is untested (probe 3 survived)
secret_rows: fit_with_fixes -- it masks the variable-reference form that C4-5 K3's door prescribes, and prose lines that start with a header name (F7). Its patterns live in code beside the table (F8). Project patterns have no road (F9)
paths: fit_with_fixes -- on Windows a junction `.light-factory` re-roots to an outer project (F10)
collect: fit_with_fixes -- its launch-env branches are unreachable through the only door (F11). It is a second path resolver (F12)
PRINCIPLES: blocker -- F4 breaches provision 8. F2, F3, F5 and F6 are refusals without a usable door (RULES "The door a refusal names"). F7 hinders correct work. The claims are honest: the probe text says "no host capability proved", and `local.InLaunch` says it is not authentication
ONE ROAD: blocker -- the usage format (F4) and the session-variable shape (`sessionName` regex, adapter.go) reach shared code outside a data row. Project `secret_patterns` reach no reader (F9)
TESTS: fit_with_fixes -- the tables are strong where they exist (TestRedact, TestUsageUnknowns, install lifecycle). All three probes survived. Two adapter rows are vacuous (F13). The limit rows lack the AT row (F14)
TEST OPTIMIZATION: fit_with_fixes -- see F13/F14: cut the vacuous rows, give Run an `io.Reader` instead of swapping the global os.Stdin (helper copied in 3 test files), and move collect's launch-env tests to the door or drop them
DUPLICATION AND CONSISTENCY: fit_with_fixes -- the `floors` map duplicates hook-points.yaml (F15); secret patterns live in two homes (F8); the path resolvers are install `canonical/within/samePath`, collect `resolvePage` and paths `Find` (F12); profile, craft-pages and secret table are read with plain `json.Unmarshal` beside `local.DecodeJSON` (F15)
CODE QUALITY: fit_with_fixes -- no function is over 60 lines and nothing nests deeper than 3 levels (awk scan, trail). Unread results: the receipt's Points/Channels/Bindings/Answers (F15). A one-element loop in `list`. Dead launch branches in collect (F11)
class completeness: fit_with_fixes -- link detection by ModeSymlink only (F10): walked install `node` (refuses irregular: ok), local `access`/`ordinaryPath` (needs IsDir: ok), paths `Find` (gap). Refusal without a door: walked all refusals in the six packages (F2, F3, F5, F6). Mode bits across OS (F1): walked install `copyDigest` (same root cause)

## Prior review in this zone

- Finding 9 (usage reading): fixed at head. TestUsageUnknowns has the row "new kind" (reasoning_tokens -> "unknown usage field"). TestUsageBoundaries has `response.completed` with top-level and nested usage -> unread. Both are in transcript_test.go.
- Finding 3 (launch boundary, local part): fixed at head. `local.LaunchField` treats a field as set even when its value is empty, and `approvedStore` checks it first. Witness: the built binary with `FACTORY_STAGE=` (empty) gives `FACTORY_STAGE is present: use the assignment from the launch`, exit 1.
- Finding 4, collect part (cwd at intake): still at head. `resolvePage` calls `filepath.Abs` (F12).

## Findings

F1 install::treeEntry/copyDigest. On Windows, Go never sets 0111 on regular files (GOROOT src/os/types_windows.go `mode()`: 0444/0666 only). Input: the same release copy, hashed with `--digest` on Linux (bin/*/factory 0755) and then on Windows. Wrong output: the rows read `true` and then `false`, so the digests differ. A digest published on one OS is refused on the other, and the door "use the independently verified release copy" points at the very copy in use. An extracted archive without exec bits fails the same way (build.md: "requires restoring executable bits"), and its installed binary is not executable. Severity: fix before merge. Smallest fix: drop the exec bit from the tree row, or derive it from the path (`bin/**`). On copy, set 0755 under `bin/`. Add a row per side.

F2 install::checkStories. Input: any file under `.light-factory/stories/` plus a newer approved release. Wrong output: "replacement held ... keep the installed copy" on every run, `--after-cut` included. The project can never upgrade. C4-14 K4 asks for the person's `install_over` road. The `answers` field is written as `[]` and never read. Severity: fix before merge (a refusal with no door). Smallest fix: name the door now ("move stories aside, install, move back", or the `install_over` question). Otherwise open the K4 node and name it in the refusal.

F3 install::digestAt via inspect. Input: a cut during `RemoveAll(previous)` that leaves `factory.previous/` without START.md. Wrong output: every install, `--after-cut` included, gives "a package must contain START.md and bin/" with no path and no act. K3/K8 ask for R9 with its door. Severity: fix before merge. Smallest fix: wrap the error in digestAt with "<name> is not a complete package; move .light-factory/<name> aside and rerun". Change TestNonPackagePaths row 3 to expect the door.

F4 host_adapter::parseUsage/readCounts/neutrality (transcript_fields.go). The shared parser hard-codes one harness's transcript schema: `sessionId`, `requestId`, `uuid`, `message.usage`, `<synthetic>`, `ephemeral_5m_input_tokens`, `service_tier`, `inference_geo` and `iterations`. Neither profile row names a usage source or format. Input: an export of the shipped `codex` profile. Wrong output: every line is unread ("incomplete: N unread lines"), and only a code change can measure it. Provision 8 and C4-6 ("usage source configured in its profile") are breached. Same class: the `sessionName` regex `_(SESSION_ID|THREAD_ID)$` only admits the two shipped names' shape. Severity: blocker (one road). Smallest fix: add a profile key `usage_format` (claude-code: `claude-jsonl`; others absent -> `unmeasured: no usage format in profile`). ReadUsage takes the profile and refuses one without a format. Move the field names into that row, or the parser behind the key. Widen the session check to any `[A-Z][A-Z0-9_]*` that is not a secret name.

F5 host_adapter::Run. Every error from runCommand becomes "host adapter operation failed; check command, profile and permissions". Input: `register --print` with no receipt. Witness: the generic line, so "no active profile; use --profile <id>" is lost. The same happens to "list takes no arguments", "record busy" and "invalid profile". Severity: blocker (cmd `prepare` sends every project command here first). Smallest fix: return the inner error, which already holds no profile text (TestHostileOutputCannotLeak guards that).

F6 local::Store.Locked. A lock left by a crash or a cut is never broken. Witness: a lock file with a dead pid gives `record busy: retry the operation` (busy=true), and it does so for ever for `requests/journal`, story records and `host-probe`. The pid and time are written but never read. Severity: fix before merge. Smallest fix: the busy error names the lock path and the act ("no factory command running? delete <path>"). Better: break a lock older than a data-row age whose pid is gone.

F7 secret_rows::extensions rules 2 and 4. Witness, from the shipped table: `password: ${DB_PASSWORD}` -> `<secret>`; `api_key = os.environ["API_KEY"]` -> `<secret>"API_KEY"]`; an `export` of the AWS secret key variable name -> `export <secret>` (table row aws-secret-name); `Authorization: only admins may delete users` -> `<secret>`; `Cookie: consent banner shows twice` -> `<secret>`. Through `Store.Check` (record/fields.go and the other record writers) such a requirement or reason is refused. C4-5 K3's own door says a needed value "is named by its variable", and that is the form refused here. Severity: fix before merge (the spec's error direction favours a false red, but not over its own door). Smallest fix: skip values that are only a variable reference (`$X`, `${X}`, `%X%`, `os.environ[...]`/`getenv(...)`). Make rule 2 require a header-shaped value (a scheme word plus a token, or `k=v` for cookies). Add these lines as negative rows.

F8 secret_rows::extensions. Eight patterns live in Go beside `secret-patterns.yaml`, whose reader `forge/hooks/secret_scan.py` says "no hook holds a pattern of its own". JWT and the private-key header sit in both homes. The forge scanner misses the Authorization/Cookie/Bearer/URL rows. Severity: fix before merge. Otherwise a proposed node, owner the C4-10 builder through the Lead: move the eight into table rows and let the forge hook read them via `factory secret_rows` (C4-10 K6).

F9 secret_rows::LoadWithPatterns. Only tests pass it patterns. cmd calls `Load` (no project rows), and knowledge refuses the `secret_patterns` key. The project's own secret formats therefore have no road ("project differs" of C4-5). Severity: fix before merge, or a proposed node (owner: C4-11/knowledge builder through the Lead) that wires the person-only key to `LoadWithPatterns`.

F10 paths::Find. Since Go 1.23 a Windows junction reports ModeIrregular: no ModeSymlink, no ModeDir (types_windows.go). Input: `C:\o\.light-factory\` real, `C:\o\i\.light-factory` a junction, start `C:\o\i\src`. Wrong output: the junction is skipped and the root becomes `C:\o`, the very redirect the doc comment forbids. This is an estimate: it was not run on a Windows host. Severity: fix before merge. Smallest fix: refuse any existing marker that is neither a directory nor a regular file.

F11 collect::storyForFile/finish/pathLine. The only door, `project(collect.Run, true)` in main.go, calls `approvedStore`, which refuses any launch field. Witness: `FACTORY_KIND=stage factory collect path` gives `FACTORY_KIND is present: ...`, exit 1. So the launched branches and the Stage/Group/Kind fields are dead, and C4-9 K15 "a launch env -> the file, no line" cannot be reached. Three tests (TestPath, TestPathFailuresAndRelativePage, TestStoryResolution) test that unreachable world. Severity: fix before merge. The seam is with cmd/factory/project.go. The Lead picks between opening `collect path` to launches and cutting the branches and rows.

F12 collect::resolvePage. It resolves relative to the cwd with `filepath.Abs` and compares strings case-sensitively. install has its own `canonical/within/samePath`. C4-15 asks for one resolver. Severity: fix before merge. Otherwise a node (owner C4-15) for `paths.Rel` that both call.

F13 host_adapter tests. TestBadArgumentsAndProfiles writes `hosts/bad.yaml` with `s.Write`, which goes to the work root. `load` reads the package, so both "accepted incomplete/malformed profile" rows pass because the file does not exist. TestHostileOutputCannotLeak's profile leg is vacuous for the same reason. Probe 2 (dropping `Origin != "shipped"`) survived. Severity: fix before merge. Smallest fix: cut the two rows (TestInvalidTrustedProfilesAndReceipt already covers them). Put the hostile and `origin: assembled` profiles in `s.Package`.

F14 Limits without an AT row. collect `maxInput`: TestStrictInput "oversize" is spaces only, so DecodeJSON refuses it without the limit and the row has no power. Only the words row kills it. No row checks exactly 1 MiB accepted. Likewise there is no row for `requestLimit` 65536/65537, `lineBytes` exactly 16 MiB, or session id 256/257 (only 257 is tested). Install has no exec-bit row (probe 1). local has no `Factory/x` row (probe 3). Severity: fix before merge (rows: 1 MiB accepted, exec bit kept, `Factory/x` refused, session id of 256 accepted).

F15 host_adapter consistency. `floors` (adapter.go) duplicates the `floor` column of hook-points.yaml, so a new point needs both. `probe` writes 70 Points/Channels/Bindings entries that `state` and `Checked` never read. `list` iterates a one-element slice. Profiles, craft-pages and the secret table use `json.Unmarshal`, which folds case and takes duplicate keys, beside `local.DecodeJSON`. Severity: fix before merge. Smallest fix: read floors from the table, write only profile/sha/marker, and use DecodeJSON.

Size (C4-5, estimated at 800 lines in D-52HOU): not earned. host_adapter's 801 lines do not include C4-5's hooks (K1 event translation, K2 path checks, K3 secret refusal). They hold a probe whose state is constant UNPROVEN, about 370 lines of usage parsing for one harness (C4-6's job), and the unread receipt. install (666) is earned against C4-14's K1-K14. secret_rows, local, paths and collect are proportionate.

## Probes

Run in byte copy /tmp/claude-0/s/994208489731/scratchpad/t-10267PGG-1. Before the first mutant `git status --porcelain` printed nothing. The control run of the six packages was green. Each mutant was restored from a byte copy and its sha256 compared. Status was empty after each.
- probe 1: install/tree.go `executable := ...&0111 != 0` -> `... && false`; `./tools/install` ok; outcome: survived
- probe 2: host_adapter/adapter.go drop `p.Origin != "shipped" ||`; `./tools/host_adapter` ok; outcome: survived
- probe 3: local/store.go `strings.EqualFold(parts[0], "factory")` -> `parts[0] == "factory"`; `./tools/local` ok; outcome: survived

## Spot-checks

- No harness, language or project name in the zone's code. Grep `claude|codex|anthropic|openai|python|npm` over the six packages' non-test files: 0 hits. Positive control: the same grep on hosts/claude-code.yaml: 5. F4 is a schema without a name, a form the scanner does not see. `forge/tools/universality.py --root .` printed "not judged here: python 3.13, basis 3.12".
- Function size: awk over all files; the longest functions are tests of 51-54 lines. Five-tab nesting grep: 0 hits.

## Trail

Read: install/{install,swap,state,tree}.go and install_test.go; host_adapter all five files; local all five; secret_rows all three; paths both; collect.go and collect_test.go (sections). Also cmd/factory/project.go:1-175; dashboard/capture.go:95-130; data/hosts/*.yaml; hook-points.yaml; secret-patterns.yaml (rows); craft-pages.yaml entry_line; part3b C4-5, C4-9, C4-10, C4-11, C4-14 and C4-15 (Delivers/keys/edges); ticket-spec-cards p1-p3; the prior report; BOOT.md; START.md:12-14; build.md:8-25; GOROOT os/types_windows.go:165-225.
Ran: `go test -count=1` on the six packages in the copy (all ok; secret_rows 1.380s). A scratch probe test in the copy (deleted afterwards) gave the F5, F6 and F7 witnesses quoted above. `go build ./cmd/factory` plus `collect path` with FACTORY_KIND and with an empty FACTORY_STAGE (both exit 1, refusal quoted). Three mutants (above).
