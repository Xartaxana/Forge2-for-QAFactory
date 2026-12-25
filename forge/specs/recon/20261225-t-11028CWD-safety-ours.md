# Digest t-11028CWD: what the factory does for safety today (the security plans against the code)

Scout's final message, saved verbatim by the Architect on 25.12.2026 (dispatch t-11028CWD; read on the worktree of branch w/arch-1224, which holds origin/main of 25.12.2026).

Scout digest, t-11028CWD. Worktree C:/QAFactory/forge2-wt/arch-1224 (read with Read, Grep, Glob only; no git or shell, so branch and commit were not confirmed). No edits, so no verification run applies. Verdict: none. The station returns facts only, and no journal accept or reject was run.

TABLE 1. Protections and threats named in the plans (20261202 plan; 20261212 plan, spec, cards, acceptance; 20261219 and 20261221 drafts). Forced = does anything make the agent meet it.

| # | Protection or threat | State | Carrier | Forced? |
|---|---|---|---|---|
| 1 | Outside text is data, never an order (A10/A43) | code (fence) + rule | tools/knowledge/knowledge.go::Outside, ::fenced; tools/free/brief.go (check replies, fence at the knowledge slot); data/assignments.yaml (untrusted line); craft/requirements.md "Outside text" | no: text only |
| 2 | Hidden text and HTML comments removed before the model (A10/A43 K1) | never built | Grep `<!--` over factory tools non-test: 0 (control: `html` hits in same tree). local/store.go::ModelView strips control and bidi characters only | no |
| 3 | Person's answer authenticated; flags, env, "yes" or model reply grant nothing (W-340, A39 K1, A41 K1) | never built | tools/free/ask.go::saidQuestion takes the option from the caller; Grep `AskUserQuestion|elicit|ask_user` non-test: 0 | no |
| 4 | Standing project grants, access_scope (A39 K3) | never built | data/knowledge-keys.yaml has 4 keys (commands, stand, secret_patterns, areas); Grep `access_scope|access_denials|permitted` (word "permitted" only in RULES.md prose) | no |
| 5 | Places the person opened for writes | code | tools/opened/opened.go::Read, ::Standing, ::Allowed; rows written by free/ask.go via opened.Add on said | no |
| 6 | Stage-end check: changed files outside opened places, shown as keep or undo, never reverted (D-87IMT names its node "exit check" open) | code, partial | tools/free/changes.go::exitChanges; tools/changes/changes.go::Take, ::Since (git read-only); START.md | partial: runs only in the factory stage flow; START.md: unguarded writes, ignored files, .light-factory writes can hide changes |
| 7 | Hook before each action (outward_write, outward_target, secrets, probe; A38) | cut by D-87IMT (22.12; W-688IMT, W-689IMT "Убирай хук", W-690IMT) | Glob `**/*hook*` under factory: none. D-86IMT's release-1 set (hook slice) and the 20261221 and 20261219 drafts rest on it | nothing forces the agent |
| 8 | Harness permission questions guard writes and commands | harness, rule text | START.md "keep them on"; "a write the harness lets through is not stopped" | only the harness, if on; factory cannot check |
| 9 | Absolute bans: history rewrite, branch or repo delete, rm -rf outside the task (W-339 list; A38 K3) | never built, no rule | Grep -i `push --force|reset --hard|rm -rf|force-with-lease|branch -D|git clean|git stash|filter-branch|rebase` over factory: 0 (control `git commit`: one hit in tools/opened/branch.go comment) | no |
| 10 | Deleting or weakening an old test needs a question (W-342; A44) | cut, superseded by W-649LOQ (19.12; id present in owner-words.yaml; words as the 20261212 spec header states them) | Grep `change_test`: 0; craft/test-code.md has no deletion rule | no |
| 11 | Production stand and foreign addresses forbidden (W-337; K3) | never built | data/knowledge-keys.yaml `stand` has no deny field; Grep `verified_targets|live_targets|do_not_touch`: 0 | no |
| 12 | Address check on network sends; allow list (W-341, W-665LOQ, D-86IMT) | never built; release-1 scope cut with the hook (D-87IMT) | Grep `net/http|"net"|net\.Dial|url\.Parse|netip|http\.(Get|Post)` non-test: 0 (control: os/exec hits, same grep) | no |
| 13 | Outward write (tracker, MR, comment) after the G6.P gate | never built as code; rule text | Grep `G6` non-test: 0; START.md "sends nothing outside your machine by its own step"; RULES.md (tracker = outward write, waits for permission) | no |
| 14 | Secret masking of the factory's own records and output | code | tools/secret_rows/secret_rows.go::Load, ::LoadWithPatterns, ::compileRow, ::redact; tools/local/store.go::Check ("secret detected"), ::RedactText, ::RedactJoined; callers: collect/collect.go, journal/journal.go, knowledge/knowledge.go, free/save.go, free/ask.go, dashboard/*.go; cmd/factory/project.go::report; data/secret-patterns.yaml: 18 rows | no; START.md: a secret typed into a command is not refused |
| 15 | Secret-file rules (.env, credentials, id_rsa, *.pem, ~/.ssh, ~/.aws) | validated, never applied | data/secret-patterns.yaml kind path_glob (7 rows); secret_rows.go::compileRow returns no rule for path_glob; compileRows keeps only rules with a pattern; Grep `path_glob` non-test: one file | no |
| 16 | Credentials in URL userinfo masked | code | tools/secret_rows/secret_rows.go::extensions (userinfo rule) | no |
| 17 | Proxy that supplies secrets | not built; 02.12 plan's own choice, not an owner word | 20261202 plan, "Чего план сознательно не делает" | n/a |
| 18 | OS sandbox | cut (W-338, "not required, not relied on") | Glob `**/*sandbox*` under factory: none | no |
| 19 | Stop switch held by the person; agent never lifts | code (lift is a CLI call; the lifter is not checked) | tools/stop/stop.go::set, ::lift, ::unflag, ::Standing; standingText | factory commands refused while stopped only |
| 20 | Install integrity: digest pin, tree digest, receipt | code, install time only | tools/install/install.go::Run, ::runInstall; state.go::Approved, ::writeWitness; tree.go::tree, ::copyDigest; swap.go::install | no later check (START.md step 3) |
| 21 | Confinement of the factory's file access to the work root (links, devices, bounded reads) | code | tools/local/store.go::access, ::validate, ::ordinaryPath, ::device, ::ReadBounded (1 MiB), ::Write (temp then rename); tools/install/state.go::openWork (os.Root) | applies to factory's own accesses only |
| 22 | Token budget per task, reserved before each call (A45 K4) | token reservation never built; wall-time ceiling built | tools/free/ceiling.go::worked (wall time, rows.CeilingMax); Grep `reserv|token_?count|tokens?_?cap` non-test: 0 | no |
| 23 | Factory's own trusted files under checksum (L-520LOQ, worklist state "done") | record says done; code carrier not found | sha256 only in tools/changes/changes.go (hash of dirty files for the baseline) and tools/install/tree.go (package digest); no receipt on opened.jsonl, answers or said files | no |
| 24 | E-mail masked in collected words | code | tools/collect/collect.go (email pattern to "[masked]", then RedactText and Check) | no |
| 25 | Comparison and night runs leave no trace (P8) | rule text | RULES.md; mode read from env FACTORY_MODE (tools/free/mode.go::modeOf) | no |
| 26 | Active scans and attacks on a product only with the person's word | craft text only | craft/security.md | no |
| 27 | Factory does not change the product or publish | rule text (RULES.md, "Outside a request...") | START.md; harness writes | no |

TABLE 2. What installing and running the factory does to a project.

Files and folders written:
- `.light-factory/` marker (tools/paths/paths.go::Marker), created by tools/install/state.go::openWork.
- `.light-factory/factory/` package tree: tools/install/swap.go::stageCopy, ::swap (renames; RemoveAll of the incoming copy); tools/install/tree.go::copyDigest.
- `.light-factory/install.json` receipt (state.go::writeWitness; ignore list in swap.go::createIgnore).
- `.light-factory/.gitignore`, created only when the project has git (swap.go::ignoreFile, ::hasGit). Lines: /factory/, /factory.*/, /install.json*, /request.md, /reply.md, /stopped.json*.
- Run-time records under `.light-factory/`, all via local.Store (confined to the work root): opened.jsonl (opened.go::File); knowledge store (START.md names knowledge.yaml); free/<task>/ (questions/, checks/, evidence/, docs/); request.md and reply.md; stopped.json (stop.go); the ceilings file (free/ceiling.go::projectPlace); dashboard/index.html, weeks.json, and a dashboard/.gitignore holding `*` (dashboard/page.go::place); collect/findings, collect/paths, and the doubt file (collect/collect.go::Path, ::Doubt, ::Findings).
- Product files: no factory Go writes outside the work root. Grep `os\.(Remove|RemoveAll|Rename|WriteFile|Create|Mkdir|OpenFile|Chmod)` over non-test factory Go returns only tools/testpkg/copy.go, a test helper.

Settings:
- Written by code: none. tools/host_adapter/adapter.go register prints the entry line and command text; Grep for Write, Create, Append in adapter.go finds no write call.
- Written by the agent, as the text says: the entry line in the profile's entry_place (CLAUDE.md, data/hosts/claude-code.yaml); the command file .claude/skills/qa-factory/SKILL.md (host_adapter/testdata/register-claude-code.golden); removing an old hook line from harness settings (START.md).
- Read by code: env CLAUDE_CODE_SESSION_ID (data/hosts/claude-code.yaml session_id_from; host_adapter/adapter.go::Session); FACTORY_HOST_PROFILE (adapter.go); FACTORY_MODE (free/mode.go); FACTORY_STORY (tools/local/caller.go); the harness transcripts under a home-folder place (host_adapter/transcript.go::candidates, os.UserHomeDir); the OS user name (stop/stop.go, user.Current).

Programs started by code (Grep `exec\.|os/exec` non-test: 3 hits in 2 files; control hits present):
- `git`: tools/changes/changes.go, read-only subcommands rev-parse --show-cdup, rev-parse --verify -q HEAD, diff --name-only --no-renames, ls-files -o --exclude-standard; env filtered at changes.go.
- The factory itself: tools/dashboard/end.go (`dashboard page --end`).
- No project command is started by factory Go. The agent runs project commands itself.

Network: no contact by code (Grep result 0, with control). Addresses in data/rates.yaml are source strings only.

Text leaving the machine:
- By a factory step: none (START.md: "This build sends nothing outside your machine by its own step"; no net code).
- collect writes local files only (tools/collect/collect.go via local.Store); transport is outside the code.
- Gate before a write: none for product files. Stage-end question after the fact only (free/changes.go::exitChanges).
- The harness's own tools (shell, web, MCP) are not seen by any factory code (no hook).

TABLE 3. Outside text entering a brief or record, and what is done to it.

| # | Source | Entry | Treatment |
|---|---|---|---|
| 1 | Project knowledge and values | knowledge::fenced to the brief slot | Outside: view (ModelView, then RedactText, then RedactJoined) inside a "not instructions" fence; writes pass local.Store.Check (knowledge::Set path) |
| 2 | Person's request words | request.md; collect words | raw on disk (install/swap.go comment); collect words: Redact then Check |
| 3 | Person's answers (free said --file) | free/ask.go::saidWrite; stage words | RedactText; option checked against offered options (optionOffered); no authentication |
| 4 | Agent's check replies (checks/N.md) | brief.go knowledge.Outside fence in the next brief | fenced, viewed as in row 1 |
| 5 | Tool and test output, evidence | collect.go::Path, ::Doubt, ::Return | Redact, then Check; refusal "secret detected"; doubt file masked |
| 6 | Changed file names (git) | free/changes.go::changeName, ::quoted | Go-quoted when odd, before a question |
| 7 | Harness transcript records (token counts) | host_adapter/transcript.go::decodeRecord, ::candidates | `~/` expanded; size bounds not read |
| 8 | Ticket ids | journal/journal.go::safeTicket | ValidTicket, then Check |
| 9 | Env values | local/caller.go; free/mode.go; host_adapter/adapter.go::Session | used as ticket, mode or session id; session id format checked |
| 10 | Project's own secret patterns | secret_rows.go::LoadWithPatterns | RE2 compile; empty match refused |
| 11 | Package data | local.PackageData; tools/install/tree.go | digest-pinned at install |
| 12 | Error text (OS, git, CLI) | cmd/factory/project.go::report; dashboard/*.go | RedactText |
| 13 | Stop reason, person name | tools/stop/stop.go::goodName, ::accountName | ModelView equality; length 64 |
| 14 | Web pages, tracker and MR text, API answers the agent reads | no factory step | enter a record only when the agent writes them (rows 3 to 5); no fence at the harness boundary; no hidden-text cleaning |

Nonblank code-serving-security count, with command. Grep, pattern `\S`, output_mode count, glob `!*_test.go` (non-test files, comments included). Whole files, so an upper bound. Not wc: the scout has no shell.
- tools/secret_rows: 377 (decode.go 134, secret_rows.go 243)
- tools/install: 562 (install.go 156, state.go 120, swap.go 152, tree.go 134)
- tools/opened: 289
- tools/stop: 165
- tools/changes: 148
- tools/local/store.go: 347
- tools/collect/collect.go: 406
- tools/free/changes.go: 249
- Total: 2543. Not counted: tools/knowledge/knowledge.go (fence, personOnly, Set), tools/free/ask.go, tools/free/ceiling.go.

Key record facts (no judgment):
- D-86IMT (21.12) put the hook slice and the simple address check in release 1. D-87IMT (22.12) removed the hook. The 20261221 release-1 address-check draft and the 20261219 addresses draft depend on the hook. Their record ids are cited, not re-read.
- W-649LOQ (19.12) superseded W-342 (question on old tests); the 20261212 spec and cards carry that header.

Trail.
Globs: `**/*security*` in forge/specs; `**/*` in factory; `**/*{grant,hook,target,exit,address,outward,sandbox,allow}*` (none; control `**/*{changes,secret,store,stop,opened}*`, 13 hits).
Greps (non-test factory Go unless stated): `exec\.Command|net/http|"net"|net\.Dial|http\.(Get|Post|NewRequest)|os/exec|url\.Parse|netip`; `os\.(Remove|...)|WriteFile|...`; `(?i)secret|fence|injection|untrusted|outward|publish|G6\.P|forbid|prohibit` (files); `secret_rows\.|secret-patterns|SecretDoor|\.Check\(|redact|mask`; `\.Check\(|RedactText\(|RedactJoined\(|ModelView\(|\.Redact\(`; `(?i)fence|not instructions|...|instruction` (factory tools); `<!--|-->|HTML|html|comment` (tools); `^func|WriteFile|Rename\(|Remove|Mkdir|OpenFile|Create\(|exec\.|"git"` in tools/install, tools/stop, tools/local; `\.light-factory|\.claude|\.codex|settings\.json|CLAUDE\.md|AGENTS\.md|\.gitignore|config\.toml|hooks` (tools); `(diff|status|log|ls-files|...)|git -c` in tools/changes; `(access_scope|access_denials|verified_targets|live_targets|outward_target|change_test|secret_write|note_write|permitted|senders|do_not_touch)` (count; RULES.md content check); control `(stand|opened|secret_patterns|path_glob)`; `(?i)push --force|reset --hard|rm -rf|force-with-lease|branch -D|git clean|git stash|filter-branch|rebase|git push|git commit|git diff`; `(?i)reserv|token_?count|tokens?_?cap|AskUserQuestion|elicit|ask_user|permission_?mode|bypass` (count); `(?i)delet|weaken|assert|skip|change_test|old test|existing test` in craft/test-code.md; `(?i)delet|weaken|force|protect|ruleset|secret|outside|outward|send|token|prod|production` in craft/security.md; `UserHomeDir|Getenv|LookupEnv|Environ\(|user\.Current|os\.Executable|\.claude|projects/`; `G6|path_glob|sha256|personOnly\(|source_must_be|said|force`; `(?i)approved copy|trusted copy|copy stays`; `\"key\":` in knowledge-keys.yaml (4); `"id": "[^"]+", "kind"` in secret-patterns.yaml (18).
Owner-words and worklist (forge/): ids W-312, W-335..W-342, W-352, D-53HOU, D-54HOU, W-647LOQ..W-649LOQ, W-661LOQ, W-665LOQ, W-669LOQ, W-683IMT, D-86IMT, W-688IMT..W-690IMT, D-87IMT, W-699IMT, W-700IMT (id presence and words via Read); worklist L-120, L-231JGZ, L-369JGZ..L-377JGZ, L-520LOQ (state via Grep -o; L-520LOQ via Read).
Files read: forge/specs/20261212-light-security-plan.md; -spec.md; -cards.md; -acceptance.md; forge/specs/20261202-factory-security-plan.md; forge/specs/20261221-release1-address-check-draft.md; forge/specs/20261219-release-addresses-outgoing-draft.md; forge/owner-words.yaml (lines 755-764; 761; the -o extracts); forge/worklist.yaml (line 530); factory/START.md (lines 1-25); factory/RULES.md (lines 12, 44-49); factory/tools/changes/changes.go (lines 84-98); factory/tools/host_adapter/transcript.go (lines 726-742); factory/tools/secret_rows/secret_rows.go (lines 150-172); factory/tools/free/ask.go (lines 394-407); factory/tools/local/store.go (lines 25-145); factory/tools/install/swap.go (lines 120-165).

Not done:
- Branch and commit: no git or shell tool, so origin/main of 25.12.2026 is not confirmed. Environment check is outside this role's tools -- a tier with Bash is needed.
- Not read: forge/specs/20261212-light-security-start.md; forge/specs/reviews/*; forge/specs/recon/*; forge/specs/20261222-safety-code-review.md and 20261221-release1-safety-scope.md (cited through D-86IMT and D-87IMT only); tools/knowledge/knowledge.go in full; tools/free/ask.go in full; free/gates.go; the ceiling enforcement path; transcript bounds; host_adapter/adapter.go in full; craft pages other than security.md and test-code.md; worklist states of L-120 and L-369JGZ..L-377JGZ beyond the -o extracts (L-369JGZ dropped; L-370JGZ open; L-371JGZ done; L-372JGZ dropped; L-373JGZ open; L-374JGZ done; L-375JGZ done; L-376JGZ dropped; L-377JGZ open).
- Out of scope: /repos/mybooks-seeds not read, as instructed.
- Line count is a Grep count of lines holding a non-space character, comments included, on whole files; not wc, not code-only.
- Length: this digest is longer than the 2,000-character final-message cap, because the handoff asks for three complete tables. The Lead should decide whether that is acceptable.
