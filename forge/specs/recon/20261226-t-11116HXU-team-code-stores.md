# Scout digest t-11116HXU: the factory code's stores, locks, id issuers and identity reads (26.12.2026)

The scout's final message, verbatim, taken from its transcript by a script. The Architect's spot check stands at the end.

DIGEST t-11116HXU (recon, read-only, no edits). Verdict: none; facts only.

SCOPE KEYS: project = one .light-factory store (W below). request = free/<id>. session = host session id from env. person = OS account name (only in stopped.json). machine = none. area and stand are knowledge.yaml entry scopes (knowledge/knowledge.go constants scopeArea "area:", scopeStand "stand:"), not paths. story = a ticket inside journal events, not a folder. W = `<project>/.light-factory/` (paths/paths.go::Find, Root.Work).

A. WRITES AND STATE UNDER W (path pattern | writer path::symbol | scope | identified by)
1. W/requests/journal.jsonl | tools/journal/journal.go::appendEvent (Store.Append; Store.Write replaces the file) | project | event fields request, session, ticket, story; lock W/requests/journal.lock
2. W/requests/journal.lock | tools/journal/journal.go::locked (Store.Locked "requests/journal") | project | constant
3. W/free-start.lock | tools/free/free.go, the caller of startLocked (Locked "free-start") | project | constant
4. W/free/<id>/ request.md, knowledge.md, index.md, pages/<pageid>.md, checks/evidence/.keep | tools/free/record.go::Open (Create each file); craftFiles copies package craft pages | request | id r-<8hex>
5. W/free/<id>/stages.jsonl | tools/free/state.go::writeRow (Append), called by appendRow and claimRows | request | id r-; lock W/free-<id>-rows.lock (state.go Record.lock)
6. W/free/<id>/baseline.json | tools/free/changes.go::takeBaseline (Create) | request | id
7. W/free/<id>/briefs/<n>-<stageID>.md | tools/free/next.go::handOut (Write); n = count of stage_start rows + 1 | request | n from rows
8. W/free/<id>/questions/<n>.json | tools/free/ask.go::ask (Create, n from 1 up, ErrExist means next) | request | question n
9. W/free/<id>/questions/<n>.answer.md | tools/free/feed.go, the function holding the name "questions/%d.answer.md" (Write; name not traced) | request | question n
10. W/free/<id>/checks/<k>.said.md | tools/free/feed.go::writeSaid | request | checker k, page
11. W/free/<id>/checks/<k>.md, plan.json, work.json, save.json, onboard.json, answer.md, checks/evidence/* | written by the host stage agent, not by Go code (no Go writer found); read via tools/free/gates.go::ownFile and readRecord, tools/free/state.go, onboard.go, save.go | request | id
12. W/free/<id>/runs.jsonl | read only: tools/dashboard/testing.go (launch count); no writer in factory non-test code | request
13. W/ceilings.jsonl | tools/free/ceiling.go::keepForProject (Locked ceilingsFile, Append); lock W/ceilings.jsonl.lock | project | row fields name, counter, at
14. W/opened.jsonl | tools/opened/opened.go::Add (Locked File, Append); caller tools/free/ask.go (Task = request id) | project | glob, branch, task, question, option; lock W/opened.jsonl.lock
15. W/knowledge.yaml | tools/knowledge/knowledge.go::save (Locked file, Write); lock W/knowledge.yaml.lock | project | entries KN-<seq>, seq = len(events)+1; scope project | stand:<name> | area:<name>; by = constant "session" or "factory"; source text
16. W/collect/findings/<stamp>-<n>.json | tools/collect/collect.go::writeRow("findings") via create; caller finding | project | UTC stamp %Y%m%dT%H%M%SZ plus n
17. W/collect/return/<stamp>-<n>.json | tools/collect/collect.go::writeRow("return"), inside Doubt | project | stamp plus n
18. W/collect/words/<stamp>-<n>-request.txt | tools/collect/collect.go::words (create "words", suffix request.txt) | project | stamp plus n
19. W/dashboard/.gitignore ("*" line) | tools/dashboard/page.go::place (Create) | project | folder
20. W/dashboard/index.html | tools/dashboard/cmd.go::placePage (Write inside Locked wordsLock) | project
21. W/dashboard/build-error.txt | tools/dashboard/cmd.go::pageEnd; tools/dashboard/end.go::writeBuildError | project
22. W/dashboard/build.log | tools/dashboard/end.go::StartEnd, via openLog; child process "factory dashboard page --end", cwd project | project
23. W/dashboard/archive.json | tools/dashboard/archive.go::keepWords (Write); lock W/dashboard/archive.lock (archive.go::move, cmd.go::placePage) | project | request id keys
24. W/dashboard/weeks.json | tools/dashboard/trends.go::keepWeeks (Write); read readWeeks | project | ISO week key
25. W/dashboard/rates.yaml (correction, read only) | tools/dashboard/price.go::Load, called from page.go | project
26. W/stopped.json | tools/stop/stop.go::set (Create, O_EXCL); read Standing and whoAndWhen; removed by unflag | project | fields at, by; by = accountName(user.Current()) | person
27. W/install.json | tools/install/state.go::writeWitness (via factory.incoming/receipt, then rename); read receiptTree and Approved; removed in tools/install/swap.go::lockedInstall | project | tree digest
28. W/factory/ (installed package: bin/<goos>-<goarch>/factory, data/, craft/, START.md) | tools/install/swap.go::stageCopy and swap | project
29. W/factory.incoming/ (Mkdir = installation lock; holds package, old, receipt) | tools/install/swap.go::lockedInstall; prepare for --after-cut | project | constant
30. W/.gitignore, the only .gitignore the code writes, in W not the project root | tools/install/swap.go::createIgnore, called by ignoreFile when first install and hasGit | project | content "/factory/", "/factory.*/", "/install.json*", "/request.md", "/reply.md", "/stopped.json*"
31. W/reply.md (paths.ReplyFile) | written by the leading agent (no Go writer); read via tools/free/next.go::readReply | project | single slot
32. W folder itself | tools/install/state.go::openWork (Mkdir marker in the project folder) | project
33. Store scratch names: W/<name>.<rand>.tmp (tools/local/store.go::Store.Write), W/<name>.<rand>.retired (releaseLock), W/<name>.lock with body "<pid> <time>" (Store.Locked) | by name

B. READS OUTSIDE W IN THE PROJECT
- ancestor dirs, Lstat ".light-factory": tools/paths/paths.go::Find, markerAt
- ancestor dirs, Lstat ".git": tools/install/swap.go::hasGit; tools/opened/branch.go::Branch, headOf (reads .git, HEAD, gitdir pointer)
- project git repo (git rev-parse, diff, ls-files, hash-object; env filtered): tools/changes/changes.go::git, list, Take, Since; hash reads changed project files
- project file existence (os.Stat): tools/knowledge/knowledge.go::PlaceProblem; tools/free/gates.go::isFile and gate checks; tools/free/state.go (isFile(s.Project, rec.Rel+"/"+f))
- tools/collect/collect.go::resolvePage: path comparison only, no read

C. HOME READS (read only)
- ~/.claude/projects/*/{session}.jsonl and {stem}/subagents/*.jsonl with .meta.json (data/hosts/claude-code.yaml place, children)
- ~/.codex/sessions/*/*/*/rollout-*-{session}.jsonl (data/hosts/codex.yaml place)
- readers: tools/host_adapter/transcript.go::candidates (os.UserHomeDir), Listing.match (filepath.Glob), firstRecord, ReadTranscript, readCapped, readMeta; caller tools/dashboard/capture.go::readOne and callers. Key: session id from env.

D. PACKAGE READS (installed copy W/factory, or release copy for install)
- data/hosts/<id>.yaml: tools/host_adapter/adapter.go::hostFile, readHost, collectIDs
- data/craft-pages.yaml and craft/*.md: tools/pages_check/pages_check.go::PagePath; tools/free/record.go::craftFiles; adapter.go command defaults
- data/gate-rules.yaml: tools/pages_check/due.go
- data/free-stages.yaml and data/assignments.yaml: tools/rows/rows.go (data/<name>.yaml)
- data/knowledge-keys.yaml: tools/knowledge/keys.go
- data/secret-patterns.yaml: tools/secret_rows/secret_rows.go
- data/dashboard.yaml and data/rates.yaml: tools/dashboard/page.go
- bin/<goos>-<goarch>/factory path builder: tools/host_adapter/adapter.go (command form)
- install source (release copy outside W): tools/install/install.go::Run, runInstall; tools/install/tree.go::tree
- user-named files: free start --request-file (tools/free/free.go::readRequestFile, tools/free/onboard.go); collect --file (tools/collect/collect.go::readInput); said --file (tools/free/next.go::readReply); ask --file must be inside the request folder (tools/free/ask.go::questionFile, reader not traced)

E. ID ISSUERS, COUNTERS, LOCKS
ID issuers:
- request id r-<8 hex>: tools/journal/journal.go::randomID("r-"), called by journal.go::Start; crypto rand 4 bytes; unique only against journal events under the journal lock; scope project
- path end id e-<8 hex>: randomID("e-") in journal.go::PathEnd
- ticket LOCAL-<n>: tools/journal/tickets.go::nextTicket (max held LOCAL-number + 1; highestFitting); held = Ticket fields and Story values of events; named ticket (--ticket) via tickets.go::resolve, case-folded, ambiguous refused; called from journal.go::Start
- question n: tools/free/ask.go::ask loop with O_EXCL Create
- brief n: count of stage_start rows + 1 (free/next.go)
- checker k: count from plan.json (agent-written)
- knowledge KN-<seq>: knowledge/knowledge.go, e.Seq = len(d.Events)+1 at its write sites
- collect file: UTC stamp (to the second) plus "-" plus n, O_EXCL loop (collect.go::create)
- Store temp and retired names: rand.Text (local/store.go)
- session id: from host env; "printed:<request id>" when none (journal.go::session)
Locks (all Store.Locked; local/store.go::Store.Locked: default wait 10 s, poll 200 ms, no break by age or pid, error ErrBusy names the lock file):
- W/requests/journal.lock (journal.go::locked) keys whole journal, project
- W/free-start.lock (free/free.go) keys constant, project
- W/free-<id>-rows.lock (free/state.go::appendRow, claimRows) keys request
- W/ceilings.jsonl.lock (free/ceiling.go::keepForProject) project
- W/opened.jsonl.lock (opened/opened.go::Add) project
- W/knowledge.yaml.lock (knowledge/knowledge.go::save) project
- W/dashboard/archive.lock (dashboard/archive.go::move, cmd.go::placePage) project
- Mkdir-as-lock: W/factory.incoming (install/swap.go::lockedInstall) project
- O_EXCL one-shot creates: stopped.json, questions/<n>.json, baseline.json, request-folder files, collect files, install receipt tmp, .gitignore
Nothing found for: a lock keyed by machine, host or person.

F. IDENTITY AND ENVIRONMENT READS
- OS account: tools/stop/stop.go::accountName(user.Current()); domain prefix stripped; written into stopped.json "by". The only person identity read in non-test code.
- git identity: none (no user.name, user.email, GIT_AUTHOR or GIT_COMMITTER in non-test code; user.name appears only in tools/changes/changes_test.go and tools/free/run_test.go).
- host name: none (no os.Hostname, no hostname or machine word in non-test code).
- process: os.Getpid in local/store.go::Locked lock body; os.Executable in cmd/factory/main.go and tools/dashboard/end.go.
- session variables: CLAUDE_CODE_SESSION_ID (data/hosts/claude-code.yaml session_id_from) and CODEX_THREAD_ID (data/hosts/codex.yaml), read by tools/host_adapter/adapter.go::active and Session via os.Getenv.
- FACTORY_HOST_PROFILE: adapter.go::active.
- FACTORY_STORY: tools/local/caller.go::FreeTicket (LookupEnv), used by SessionTicket.
- FACTORY_MODE: tools/free/mode.go::modeWord (default "live").
- GIT_*: tools/changes/changes.go::git drops GIT_* except GIT_CONFIG_*, sets GIT_OPTIONAL_LOCKS=0 and GIT_TERMINAL_PROMPT=0, passes the rest of os.Environ to git.
- home dir: only tools/host_adapter/transcript.go::candidates.
- test-only env (*_test.go or test-only files): UPDATE_GOLDEN (cmd/factory/project_test.go), GORACE, FREE_STUB, FREE_STAGE, FREE_ATTEMPT, FREE_DATA, FREE_STORE, FREE_STUB_LOG (tools/free/stub_test.go); HOME and USERPROFILE set in tests. tools/testpkg/*.go have non-test names but are test helpers (copy.go writes a package copy's data/hosts yaml).

G. POSITIVE CONTROLS (same tool and form, non-test, hits found)
- Getenv form: os.Getenv hits in host_adapter/adapter.go, free/mode.go.
- user form: "user\." hit stop.go; "user.name" grep found only test files.
- write-form: os.(WriteFile|Create|Mkdir|OpenFile|Rename|Remove)\( hits only in install, local/store.go, dashboard/end.go (inside OpenRoot), testpkg; no os.Create or os.WriteFile in product code.
- .gitignore form: hits in install/swap.go and dashboard/page.go.
- rand form: hits in journal.go and local/store.go.
- Writes outside W: product-code writes all go through local.Store (rooted at W) or an os.Root under W, except install's Mkdir of W itself. No write under the project root was found.

Not done
- Did not read the bodies of tools/free/run.go, save.go, brief.go, feed.go, next.go and dashboard/page.go and archive.go; names taken from grep sites.
- The readers of ask --file and resume --file (answerAt) were not traced.
- Did not verify whether git writes .git/index during changes; code sets GIT_OPTIONAL_LOCKS=0 (intent only).
- Did not trace tools/install/tree.go or the test helpers in full.
- Did not read forge/specs or forge/archive (non-goal); journal.py not run.
- No Bash tool here: no test run, no verification command; no edits were made, so there was no edit to verify.

Trail
Searches (Grep, factory/ , non-test unless noted): os.Getenv|LookupEnv|Environ|Hostname|user.Current|UserHomeDir|Getuid|Getpid|user.name|GIT_AUTHOR; os file-op forms (WriteFile|Create|Mkdir|OpenFile|Rename|Remove|ReadFile|Open|ReadDir|Stat|Lstat|Symlink|Chmod|CreateTemp|MkdirTemp), filepath.Glob, exec.Command; .light-factory|.gitignore|.git/info; .Locked|.Write|.Create|.Append|.Read|.ReadBounded|RegularFile|PackageData|ReadText call sites; func-name listings for journal/journal.go, free/free.go, free/state.go, free/feed.go, free/ask.go, collect/collect.go, dashboard/cmd.go, dashboard/archive.go, dashboard/trends.go, dashboard/page.go; randomID|rand.|UnixNano|Counter; Session:|Session =|FACTORY_|Getwd; user.|area|machine|hostname|Username (-i, *.go); scopeArea|ScopeProject|By:|Seq =; runs.jsonl|register|Mkdir|s.Write(|s.Create(. Test-file searches: os.Getenv and HOME hits under *_test.go.
Files read: factory/tools/paths/paths.go; factory/tools/local/store.go (ranges 20-50, 405-565); factory/tools/local/caller.go; factory/tools/install/install.go (ranges 25-45, 94-160); factory/tools/install/swap.go; factory/tools/install/state.go (60-135); factory/tools/stop/stop.go (25-190); factory/tools/journal/journal.go (20-110, 280-430); factory/tools/journal/tickets.go; factory/tools/journal/account.go; factory/tools/free/state.go (1-70, 128-200); factory/tools/free/record.go (20-90); factory/tools/free/ceiling.go (420-435); factory/tools/free/gates.go (498-510); factory/tools/host_adapter/adapter.go (180-290); factory/tools/host_adapter/transcript.go (700-890); factory/tools/dashboard/end.go (25-80); factory/tools/dashboard/page.go (grep only); factory/tools/collect/collect.go (330-440 and grep); factory/tools/changes/changes.go (40-170); factory/tools/opened/branch.go; factory/tools/opened/opened.go (1-60); factory/tools/knowledge/knowledge.go (20-50, 300-335, 432-450); factory/cmd/factory/project.go; factory/data/hosts/claude-code.yaml; factory/data/hosts/codex.yaml.

## The Architect's spot check (26.12.2026)

Three load-bearing rows read at their source with Grep:

- row 30, the only ignore file: `factory/tools/install/swap.go` writes the lines `/factory/`, `/factory.*/`, `/install.json*`, `/request.md`, `/reply.md`, `/stopped.json*`. So `knowledge.yaml`, `requests/journal.jsonl`, `free/`, `ceilings.jsonl`, `opened.jsonl` and `collect/` are not hidden from the project's git by the factory.
- row 15, knowledge numbers and author: `factory/tools/knowledge/knowledge.go` has `e.Seq = len(d.Events) + 1` and the author values `"session"` and `"factory"` only.
- rows 19 and 24: `factory/tools/dashboard/page.go` creates the dashboard folder's own ignore file with `*`; `factory/tools/dashboard/trends.go` names `weeks.json` in that folder and keeps money in it.

Not re-read: the lock rows, the id issuers of requests and local tickets, the home reads of host transcripts.
