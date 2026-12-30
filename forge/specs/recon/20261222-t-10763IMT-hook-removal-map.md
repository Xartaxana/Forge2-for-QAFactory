# Scout digest: what exists only for the safety hook, its registration and the proof receipt (t-10763IMT, 22.12.2026)

Saved by the Architect from the scout's final message; the scout was cut at its token cap, so the digest is done and not done as it says. The tree read: the main checkout with the hook command merged.

PARTIAL REPORT. The scout's token budget was reached (cap warning: [private] of 250000), so this is done/not-done. Nothing was written, removed or decided. Sections 1-8 and 11 are done. Section 9 is partly done. Section 10 is done for forge/tools, forge/tests, CI, mechanisms, universality and FACTORY.md. Line numbers are omitted on purpose; each item is named by path::symbol.

Notation: only-hook = no caller outside the hook's own code and tests. shared = a non-hook reader, named.

1. factory/tools/hook/ (files: hook.go, open.go, bind.go, shell.go, hook_test.go, shell_test.go)
- Exported names: Usage, Args, CheckArgs, ParseArgs, Run, Positions, Commands, Base.
- Called from outside the package: Usage, CheckArgs (cmd/factory/main.go::commands); ParseArgs, Run (cmd/factory/main.go::runHook). Positions, Commands, Base: no caller outside the package. Non-test and test searches gave the same result. Positive control: the same grep `hook\.(...)` hits the four main.go lines.
- Importer: only cmd/factory/main.go (grep `tools/hook"`).
- Imports the hook uses that are shared: host_adapter, opened, knowledge, journal, install, secret_rows, paths, local.

2. factory/tools/host_adapter/adapter.go, from CheckProfile to the end
- CheckProfile -- package check, shared: factory/tools/rows/package.go::walkProfiles; it also runs load(), which runs profile.check, which runs Hook.check.
- HookTable -- shared: factory/tools/rows/package.go::walkOtherTables and host_adapter::state (probe_state report, Proven).
- HookPoint, hookFile, readHook, hookData, shape, rulesValid -- only-hook (called from HookTable/HookRules).
- HookRules -- only-hook: hook/open.go::open, hook/shell_test.go::posix.
- RuleSet, PersonOnly, PersonPair, Ties -- only-hook: hook/open.go::open calls Ties.
- Writer, Dialect and their methods valid, plain, named, rootShaped -- only-hook (used by hook/shell.go and hook.go).
- HookTool, Hook, Hook.UnmarshalJSON, check, checkFields, checkTools, keyed -- only-hook from callers outside; Hook.check is called inside host_adapter's load path (shared).
- HookOf -- only-hook: hook/open.go::open.
- Call, Event, row, read, MaxEvent -- only-hook; MaxEvent also in cmd/factory/hook_test.go.

3. register, registerArgs, checkRegister, commandBlock, list
- register: called only from runCommand (default case). runCommand is called from Run, which is called by cmd/factory/project.go::adapter and by project_test.go and adapter_test.go. Forge side: forge/tests/test_score.py fakes `host_adapter register` (around the `register` fake and the probe/grant adapter-call order check). measure/tools/arm.py calls `host_adapter register --print` and reads the entry and command marks (ENTRY_MARK, COMMAND_MARK). forge/tools/arm.py does NOT exist (Glob empty); the arm is measure/tools/arm.py. forge/tools/install_smoke.py does not call register (grep for register/probe/host_adapter gives no hit).
- Hook-only parts of register: the `hooks: UNPROVEN ...` print line; the `profile registration place` text (p.RegistrationPlace); the `--write` refusal "registration refused".
- Shared parts, needed without any hook: the entry line (index.Common.EntryLine, p.EntryPlace), commandBlock with the command form (p.Command, CommandDefault, CommandText, CommandName, CommandAbout), and the `command file` print. measure/tools/arm.py reads these too.
- checkRegister, registerArgs: shape parsers in CheckArgs. Shared.
- list: prints `id (origin): names; unproven`. Shared; only the parts it calls are hook-related through load().

4. The probe and receipt group (all in adapter.go)
- Proven: callers factory/tools/free/brief.go::proven (var) at its call site, and free/free.go::resume-path print at `if !proven(s)`. They PRINT the host_unproven line; they do not refuse. Tests replace the var (free/brief_test.go, free/prints_test.go).
- Proven can never return true. state() sets every point and every channel to UNPROVEN (state(), unprovenChannels), and Proven returns false on the first UNPROVEN. Only test code overrides `proven`.
- Status: caller runCommand (probe output) and tests. It prints `host profile: ...; host protections unproven`.
- Checked (and checkedReceipt): cmd/factory/project.go::prepare calls Checked before every store command, so it gates all store commands, not only the hook. Also launch.go::Confirmed uses checkedReceipt, which is the launch path. shared.
- Session/SessionForProfile: cmd/factory/project.go::prepare sets s.Session (journal). shared.
- state: Status, Proven, runCommand probe_state, tests. shared with the probe.
- probe: runCommand probe only; tests; measure/tools/arm.py via CLI. probeLaunch: only probe; it uses readGrant, grantAsk and Launch.Call (launch.go, grant.go: shared). synthetic: only probe. sameHost: only checkedReceipt. unprovenChannels, unknownBindings: only state.
- Receipt types (receipt, launchReceipt, report, point): launch.go uses the receipt; the others are adapter-local.

5. FACTORY_SAFE_COPY and FACTORY_TRUST_SHA256 readers (not logs, archive or specs)
- cmd/factory/project.go::openStore reads FACTORY_SAFE_COPY; refusal text: "host protection UNPROVEN: in a clean session set FACTORY_SAFE_COPY to the physical path of an approved sanitized copy only". shared (every store command and host_adapter).
- cmd/factory/project.go::openStore reads FACTORY_TRUST_SHA256 and calls install.Verify. shared.
- factory/tools/hook/open.go::open reads FACTORY_TRUST_SHA256 and calls install.Verify; refusal: readError "the package digest", shown as the hook door. only-hook.
- START.md (steps 2 and 4), forge/tools/install_smoke.py (env set, install), forge/tests/test_install_smoke.py, forge/tests/test_score.py (fake register check and env lists), measure/tools/arm.py (ENV_KEEP, env set). Tests in cmd/factory and tools/hook.
- .github: no reads.

6. factory/tools/opened/
- Exported: Branch, None, Unknown, Match, Cap, First, Refuse, Count, Found, File, Max, Row, Add, Read, Standing, Allows.
- Callers outside the hook: free/ask.go (Add, Refuse, Count, Branch, Unknown, None); free/free.go (Read, File, Standing); free/ask_test.go (Read, Standing, Allows, File). The free package's ask is ask.go::ask, said is next.go::said, resume is free.go::resume.
- Allows: only-hook in production (hook.go::decide path, via `path`). Match: shared (Count, Allows). Other names shared with free.
- Shared: the opened.jsonl store is written by free ask.

7. Data
- factory/data/hook-points.yaml: readers hostadapter::HookTable (rows package check, state), hostadapter::readHook and HookRules (hook/open.go). Tests: cmd/factory/hook_test.go (broken-file list), host_adapter/adapter_test.go (many), rows/walk_test.go. Binding row in rows/package.go (`hook-points.yaml`, C4-5, host_adapter). Keys: points (shared with probe_state), performer_writes, person_only, dialects, schema. Only-hook: dialects, person_only, performer_writes, the outward_write and secrets points.
- hosts/claude-code.yaml keys: registration_place and registration_form -- checked non-empty by profile.check (shared path; hook meaning). entry_place -- shared (register, check). hook object (tool_kinds, verdict, inherits, fields, event, matcher) -- only-hook. command -- the command file (register only; needed without any hook). deny_argv -- shared (launch grant; it holds the person_only denies). subagents, session_id_from, launch, transcript -- shared.
- hosts/codex.yaml: registration_place, registration_form, hook ("unknown: no verified hook registration") -- hook-only meaning; entry_place, subagents, launch, transcript -- shared.
- assignments.yaml: row kind `free` with host_unproven -- shared (printed by free). Row kind `part_ask` text names the hook ("the one place the hook lets you write it") -- hook wording in data, shared row.
- knowledge-keys.yaml: hook_registration and closed_points (readers host_adapter; no Go reader found, only test name lists) -- hook-only, unread. publish_commands (reader outward_write, no Go reader) -- hook-only, unread. pending_readers.outward_write -- hook-only. docs_place and evidence_place -- shared (free and hook). access_scope, access_denials, verified_targets -- shared (grant).
- secret-patterns.yaml: readers secret_rows (install, project.go, knowledge patterns.go, hook/open.go, rows package) -- shared, keep.
- Golden files: host_adapter/testdata/register-claude-code.golden pins the register print (the hook line is in the print); not re-read. Other goldens are not hook.

8. factory/cmd/factory
- main.go: the import, runHook, and the table row `hook` -- only-hook. The host_adapter row -- shared.
- hook_test.go: TestHookExits, TestHookSecrets, TestAskDoorWalked, TestStopDoorWalked, and helpers hookRun, event, padded, brokenFiles, launchEnv, walkWorld -- only-hook. It imports host_adapter for MaxEvent.
- verbs_test.go: TestNamedVerbsAreShipped and TestUnshippedVerbIsNamed read START.md and check verbs; no hook-specific entry; shared.
- project.go: openStore (FACTORY_SAFE_COPY, trust), prepare (Checked, Session), adapter, init (FreeTools, GrantText) -- shared.

9. factory/START.md (headings are `# Free requests in a clean session`, `## Recover the assignment`, `## Install from a trusted copy`, `## Check the local setup before reading knowledge`, `## Work on one request`)
- Passage under "Free requests in a clean session": "Use a disposable, approved copy with sanitized test material" -- approved copy, shared rule.
- Step 2 under "Install from a trusted copy": "In a clean terminal outside the project, set" -- FACTORY_TRUST and SAFE_COPY, shared install.
- Step 4 under "Install from a trusted copy": "From the approved folder use the installed executable" -- contains "A project receipt alone gives no authority." (receipt wording).
- Under "Check the local setup before reading knowledge": "This section is the operator's, in the clean" -- probe, register, grant, probe_state, "Automatic registration is disabled." Hook-related.
- Under "Check the local setup...": "If the operator supplies a non-sensitive session identifier" -- FACTORY_HOST_PROFILE, shared.
- Under "Recover the assignment": "For an interrupted free request, read where it" -- host_unproven row, shared.
- Pinned phrases: no code or data pins the hook or probe sentences of START.md (grep for "Automatic registration", "receipt alone", "Host controls remain", "Check the local setup" gives only START.md itself). verbs_test reads START.md; install tests and craft-pages entry_line name only the file.

10. Forge-side (done for forge/tools, forge/tests, ci-jobs.json, mechanisms.json, universality-names.json, FACTORY.md, RULES.md, .github)
- forge/tests/test_score.py: fake `host_adapter probe|grant|register` and the adapter-call order (only forge tests).
- forge/tests/test_install_smoke.py and forge/tools/install_smoke.py: env and install only; shared.
- forge/ci-jobs.json: install-smoke and install-smoke-windows run install_smoke.py; no row names the hook.
- forge/mechanisms.json: row `factory/tools/hook` (detector names TestPositions..TestHookSecrets, skip "the hook is not registered until N3") -- only-hook; row `factory/data/hook-points.yaml` -- only-hook; rows `factory/tools/host_adapter`, `factory/tools/opened`, `factory/tools/secret_rows` -- shared.
- forge/universality-names.json: allow rows for host_adapter golden and test files (one names register-claude-code.golden) -- only-hook/register.
- forge/FACTORY.md: no mention of the factory hook or host_adapter. Its only "hook" hits are forge's own hooks/ folder, under the section `## 12. Карта репозитория`.
- factory/RULES.md: the only "hook" hit is a refusal example in the friction rule (`## Writing factory code`-adjacent text); no AR row requiring a hook found.
- .github/workflows: no hook, host_adapter or FACTORY_ reference (positive control: `run:|name:|go test` gives 13 hits in ci.yml and release.yml).
- forge/hooks/codex_hook.py and the other forge/hooks/* files are forge-side harness hooks, not the factory hook.

11. forge/worklist.yaml (state read in each record line)
- Open, hook-related: L-343JGZ (the hook command slice, state open); L-515LOQ (forks: approved copy until a probe proves the guard, registration by the person's yes); L-519LOQ (Guarded(s, led), probe --chat); L-520LOQ (sha256 of files written by the factory, including registration); L-524LOQ (post-release probe per tool kind, profile); L-562IMT (Codex hook measurement); L-564IMT (profile for an unfamiliar harness, hook proof); L-566IMT (the Architect's review by her goal W-688IMT: remove the hook line, a question for the owner); L-178JGZ (HP-1c: copy of host-probe.json and registration); L-451PGG (owner question; b1 register refuses a package outside the project).
- Done, hook-related (not open): L-161JGZ, L-186JGZ (PATHRES-1: the hook registration resolver), L-488LOQ, L-491LOQ (START.md grant text), L-521LOQ, L-522LOQ, L-523LOQ, L-565IMT.
- Counts: the grep `hook|probe|registration|host_unproven|Guarded` gives 122 matched lines in worklist.yaml; `Guarded|host_unproven|registration|host-probe|probe_state|host_adapter` gives 27 lines; `host_unproven` gives none; `Guarded` gives one line (L-519LOQ). Many matches are forge's session and git hooks (L-75, L-78, L-104, L-142, L-459WAS, L-9, L-12, L-43, L-50, L-526LOQ): not the factory hook.

Not done (budget cut):
- factory/craft/*.md, factory/tools/rows/assignments.go, journal, knowledge.go, paths.go, record and install (generic words "probe", "receipt", "registration" found, not classified).
- .claude/ rule files and the detailed AR rows of factory/RULES.md.
- Golden and testdata files under factory/**/testdata beyond host_adapter's register golden (its content not re-read).
- forge/owner-words.yaml (about 12 lines, not classified), forge/board, measure/ outside tools.
- shell.go internals (only its exported names and top-level declarations were mapped; all of it is hook-only by package).
- launch.go and grant.go bodies (read only through the grep hits on checkedReceipt, envProfile, selected, Confirmed, readGrant).
- Whether the TestHookDialects, TestHookRuleRows and TestHookObject names in mechanisms.json exist was not checked.
- The per-symbol decision on whether a shared item stays is for the removal node, not for this scout.
