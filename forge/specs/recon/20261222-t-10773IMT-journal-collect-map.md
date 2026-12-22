# Scout digest: the journal, collect, secret_rows and paths packages (t-10773IMT, 22.12.2026)

Saved verbatim by the Architect from the scout's final message.

DIGEST t-10773IMT: factory/tools/journal, collect, secret_rows, paths (non-test Go, read only, no edits, so no verification run)

1. Files and code lines (method: Grep count, `\S` lines minus `^\s*//` lines; read in full, no /* */ blocks seen)
| file | code | what it does |
| C:/QAFactory/forge2-repo/factory/tools/journal/journal.go | 517 (571-54) | event type, journal read/parse/validate (readReport, parseLines, safe*), Start, PathEnd, StageSession, Spend, SumLaunches, Accounting, Tokens, TokenKinds |
| C:/QAFactory/forge2-repo/factory/tools/journal/commands.go | 327 (343-16) | CLI `tickets`/`refile` (Run, CheckArgs, parseArgs), refile, projection history, OpenTickets, Ticket.String, printRequests |
| C:/QAFactory/forge2-repo/factory/tools/journal/tickets.go | 188 (195-7) | ticket names: ValidTicket, held (reads work-root `stories/` folders), resolve, ResolveTicket, nextTicket |
| C:/QAFactory/forge2-repo/factory/tools/collect/collect.go | 371 (398-27) | CLI `path|words|doubt` (Run), Path, Doubt, Return, clean (mask+redact+check), create, normalize, ValidGap |
| C:/QAFactory/forge2-repo/factory/tools/secret_rows/secret_rows.go | 218 (243-25) | secret table load/compile (Load, LoadWithPatterns, Pattern), rules, redact |
| C:/QAFactory/forge2-repo/factory/tools/secret_rows/decode.go | 127 (134-7) | percent and JSON escape decoding before matching (decodedLine, decodeWord, percentRef) |
| C:/QAFactory/forge2-repo/factory/tools/paths/paths.go | 185 (226-41) | root discovery Find, link resolution Canon/Resolve, Rel/Same/IsMarker/Place/WorkRel |
Total code 1933 (journal 1032, collect 371, secret_rows 345, paths 185).

2. Exported names and non-test callers outside the package
- journal: Usage, Run, CheckArgs <- cmd/factory/main.go:57. ErrUnwritable, StageSession, Spend, Used, Start, PathEnd, Ended, EndedWithFile, Requests, Tokens, ValidTicket <- tools/free (run.go, state.go, free.go, save.go, entry.go, onboard.go). Request <- dashboard/capture.go, free/free.go. Stage, Mark, Account, Accounting, SumLaunches, MaxTokens <- dashboard. OpenRequest <- hook/bind.go:24. ResolveTicket <- collect/collect.go:283 and record/storage.go:48. PathEnd, Ended <- collect/collect.go:301.
- NO non-test caller outside the package: journal::Ticket (type, never named outside); journal::TokenKinds (only dashboard/price_test.go:157, a test); journal::OpenTickets (only journal::runTickets in commands.go, and journal tests).
- collect: Usage, Run, CheckArgs <- main.go:60; Step, Path, Doubt, Return, ValidGap <- tools/free (save.go, run.go). All used.
- secret_rows (import alias secretrows): Load <- cmd/factory/project.go, hook/open.go:77, rows/package.go:82; LoadWithPatterns <- knowledge/patterns.go:46; Pattern <- knowledge/knowledge.go:1174. All used.
- paths: Find <- cmd/factory/project.go:79, hook/open.go:45; Canon, Resolve, Rel, Same, IsMarker, Place, WorkRel, ErrDotDot, Marker <- many packages. Type Root: never named outside (only returned by Find).

3. Verbs and flags named by which instruction (START.md = factory/START.md; data = factory/data/*.yaml; craft = factory/craft/*.md)
- journal tickets: START.md:30. Flag --ticket: named by NONE (START.md:27 `--ticket <n>` belongs to `free start`).
- journal refile: START.md:30 and data/assignments.yaml:379. Flags --request, --to, --about: START.md:30 and assignments.yaml:379.
- collect path: data/craft-pages.yaml:12 ("the collect tool's path command", no literal flag). Flag --story: NONE.
- collect words: START.md:31. Verb doubt: NONE.
- craft/*.md: none names the journal or collect tool.
- START.md:23 names env FACTORY_STORY for "free start, record and collect" (an input, not a flag).

4. Reached only by the story flow (code level; "story flow" = the --story commands in cmd/factory: record, exit_check, project)
- journal::OpenTickets -> mergeStory -> s.TicketDetails. The field is set to record.TicketDetails at cmd/factory/project.go::prepare (line 128) when records=true; journal and collect run with records=true (main.go:57, 60). Reached only from `journal tickets`; no free package code calls OpenTickets.
- journal::Run, CheckArgs, parseArgs, runRefile, refile, runTickets, printRequests, Ticket.String: CLI only; no free code calls them (START.md:30 names them for a free session).
- collect::Run, CheckArgs, words, doubt, and path's --story branch: CLI only; free calls Path, Doubt and Return directly.
- Not story-only: ResolveTicket (also collect.storyForFile), held/storyFolders (reached via nextTicket from journal::Start, which free calls).

5. Near-duplicates (by reading)
- TokenKinds list: journal/journal.go::TokenKinds, dashboard/price.go::kinds (same five strings; price_test.go:157 asserts equality), journal.go::Tokens.byKind literal map, dashboard/rate_add.go:90 literal, host_adapter/transcript.go::kindNames (adds cache_write_total).
- Two sum rules: journal::SumLaunches (its comment calls it "the one rule ... of the dashboard's second sum") and dashboard/capture.go::addKinds / SumTokens.
- collect::Doubt and collect::Return have the same tail (build row, clean each text, json.Marshal, create(dir,"json"), paths.WorkRel); collect::Path has the same tail.
- Three loops over s.Check: collect::checkMetadata, collect::checkStep, Return's inline loop; journal::check, safeText, safeTicket wrap s.Check again.
- Case folding: journal/tickets.go::fold (ASCII only) vs paths::same (strings.EqualFold on Windows/macOS).
- paths: Same and same have the same body; IsMarker -> isMarker and Rel -> rel are wrapper pairs.
- Variable reference defined twice in secret_rows: decode.go::percentRef `^%[A-Za-z_][A-Za-z0-9_]{2,}%` vs secret_rows.go::varRef `%[A-Za-z_][A-Za-z0-9_]*%`. They differ on a one-character name (%a%): varRef matches it, percentRef does not. The varRef text is also in the table ref (AR-15, TestRefFormsInTable, by design).
- Exact-then-fold-then-ambiguity resolver shape: journal::resolve; similar in collect::resolveAction and resolvePage. Name-only: rows/pages.go::craftFiles.resolve, hook/shell.go::scanner.resolve.
- Name-only, not read: dashboard place (page.go), placePage (cmd.go), canon (page.go), serve.go same; free::place (state.go) uses journal.ValidTicket and paths.Rel; knowledge::PlaceProblem and placed; install::samePath wraps paths.Rel.

Trail
Globs: factory/tools/{journal,collect,secret_rows,paths}/*.go (with test files listed by the same glob, then excluded); factory/tools/*/*.go; factory/data/*.yaml; factory/craft/*.md; factory/START.md; {START.md,data/*.yaml,craft/*.md}.
Greps (content mode unless noted): `"factory/tools/(journal|collect|secret_rows|paths)"` (go; count and content); `\bjournal\.[A-Z]\w*`, `\bcollect\.[A-Z]\w*`, `\b(secretrows|secret_rows)\.[A-Z]\w*`, `\bpaths\.[A-Z]\w*` (factory, glob !*_test.go, -o); `\b(TokenKinds|OpenTickets|Ticket)\b` (go, whole repo; 40+ hits, incl. one test caller); `(journal|collect)\b` -i over START/data/craft (START:21,23,30,31; craft-pages:12; knowledge-keys:2; English "collect" in craft); `--story|--ticket|...|doubt|refile` -i over START/data/craft (START:23,27,30,31; assignments:379; craft-pages:18); `collect` -i over START/data/craft (positive control); `TicketDetails` (whole factory); `"factory/tools/(knowledge|record|dashboard|local)"` (non-test); `prepare\(|cache_write_1h"|Marker\b` (non-test); `\S` and `^\s*//` count per package dir (glob !*_test.go); a func-name grep over factory (non-test) for ~30 name stems.
Reads: the 7 non-test Go files above in full; factory/START.md in full; factory/data/assignments.yaml lines 78-79; cmd/factory/project.go 110-165; dashboard/capture.go 660-690; free/state.go 44-58; install/install.go 164-170.
Positive controls: `\bjournal\.[A-Z]\w*` returned journal.Run at main.go:57 and the other cross-package journal references, so the form fires. `\b(TokenKinds|OpenTickets|Ticket)\b` matched their definitions and price_test.go:157. The `collect` -i grep over the same globs matched START:23, START:31, craft-pages:12, and craft English uses. The `--ticket` alternation matched START:27, so the flag form fires on START.md.
Verdict: none issued (scout: facts only).

Not done
- Test files: not counted or read (only their callers were grepped).
- Packages mapped by other scouts (free, dashboard, host_adapter, install, local, rows, pages_check, exit_check): not re-mapped; their functions above are name-level or read only at the lines given.
- factory/tools/local (Store.Check, RedactText, SessionTicket, Component, Usage) not read.
- record.TicketDetails body, cmd/factory/main.go route table, free's exact call sites (save.go:537, 603) and which free stage runs `journal`/`collect` CLI not traced.
- Craft pages and data rows read by grep only, not in full; 'named by none' holds for the terms searched (--ticket, --story, doubt, path/words/tickets/refile).
- hook/bind.go OpenRequest callers and dashboard's capture/page logic not read.
- No Bash: line counts come from Grep count, not from a script; the method is stated above.
