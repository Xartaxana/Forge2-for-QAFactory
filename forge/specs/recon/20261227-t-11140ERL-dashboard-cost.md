<!-- scout t-11140ERL, final message verbatim, saved by the coordinator of session 1e5c3234 on 27.12.2026 -->

Digest for t-11140ERL (dashboard and cost). Read-only recon; no files written, no journal accept or reject run.

(1) What a person can do
- Build the one-page HTML dashboard of requests, model requests, list price, tokens, waits and warnings: `factory dashboard page` (factory/tools/dashboard/cmd.go::Run, `page`).
- Build it detached after a request ends: `factory dashboard page --end` (cmd.go::pageEnd, started by end.go::StartEnd).
- Move a request, or a ticket's requests, into or out of the page's archive view: `factory dashboard archive <id>...` and `factory dashboard show <id>...` (archive.go::move, keepWords).
- Read the 10 view rows, the Cost cards and weekly trends, and the Archive, Testing and Factory tabs (page.go::Build, Page.Tabs).
- Correct a model's rate with a person-written file (price.go::Load, withCorrection).

(2) Commands and flags
- Exact forms accepted (cmd.go::CheckArgs, usage string cmd.go::Usage): `page`; `page --end`; `archive <id>...`; `show <id>...`. Any other verb or argument count gets a usage error before the project opens.
- The only flag is `--end`, read as the second argument of `page` (cmd.go::Run, len(args)==2).
- `<id>` is a request id, or a ticket resolved by journal.ResolveTicket (archive.go::named). An unknown one is refused with `no request or ticket "<arg>"`.
- Registration: factory/cmd/factory/main.go command table, entry `dashboard`, wrapped with project(dashboard.Run, false).

(3) What is stored and where
- Work root is <project>/.light-factory, from the constant paths.go::Marker. All dashboard writes go under <work>/dashboard/, fixed by page.go::folder = "dashboard". place (page.go::place) writes a .gitignore containing `*`.
- The page is <work>/dashboard/index.html, written by rename (cmd.go::placePage, s.Write(folder+"/index.html")). Shown to the person as .light-factory/dashboard/index.html (page.go::ShownPlace, relative to the project root).
- <work>/dashboard/weeks.json (trends.go::weeksFile, keepWeeks): finished weeks of the Cost cards, with model_requests, day, money, caller, of_requests, n, m. It holds money amounts as exact fractions.
- <work>/dashboard/archive.json (archive.go::wordsFile, lock wordsLock): request id to `archive` or `show`. No money, no request content.
- <work>/dashboard/build-error.txt: one line naming a failed or over-cap end build (cmd.go::writeBuildError). Empty after a good one.
- <work>/dashboard/build.log: the detached child's output (end.go::StartEnd, openLog).
- <work>/dashboard/rates.yaml (optional, person-written): a correction, read by page.go::Build. Its rows replace every list row of their model (price.go::withCorrection).
- Inputs read, not written: the request journal <work>/requests/journal.jsonl (journal.go::journalPath), read through journal.Accounting. The package factory/data/dashboard.yaml and factory/data/rates.yaml.
- Money in project files: yes. weeks.json and index.html (both under .light-factory/dashboard/) hold money. factory/data/rates.yaml holds list-price rates, not spend.
- Archive words and page state are never written into any request record (archive.go header).

(4) Where the product stops and asks the person
- It never prompts interactively. It stops with a message, and the page tells the person what to run: labels refresh_note and archive_how in dashboard.yaml.
- Refused before any work: a wrong verb or argument (CheckArgs); an unknown id or ticket (archive.go::named).
- Not built, with `dashboard: not built: ...`: dashboard.yaml missing or a required limit not positive (page.go::loadConfig, readLimits, cmd.go::pageEnd); the dashboard folder is a link or a file (page.go::folderState).
- archive.json unusable: archive.go::keepWords refuses and says "mend or delete it". The page shows the archive_damaged line and is built as if there were none.
- weeks.json unusable: not written over (trends.go::keepWeeks, label weeks_damaged).
- End build over end_build_cap_s, or an error: the previous page stays; build-error.txt names why (cmd.go::pageEnd).
- No rate list: the page is still built; money cells read `unmeasured: no rate list: ...` and tokens still show (page.go::price, tariff).
- A model with no rate row: `unmeasured`, never a number (price.go::Compute).

(5) What it does not do
- No network and no server. Search for net/http|http\. in non-test *.go under factory/tools/dashboard: 0 hits. Positive control, same tool, glob *.go, -i: os\.OpenRoot gave 3 hits (end.go, page.go, price.go). The page is a file; the detached end build is a local child process (exec.Command, end.go::StartEnd).
- It does not show a subscription bill. The tariff label says "reference list price, not your subscription bill" (dashboard.yaml labels tariff).
- It does not count idle time between model requests as waiting (label wait_note, page.go::wait).
- It does not price server-tool uses: each adds a named gap, "<n> server tool uses with no rate" (price.go::Price).
- It does not change request records or the journal (archive.go header).
- It does not guess a price: a missing piece is named as a word (price.go::Compute, Part.Why).

Section 2 details
- What page builds and the path as the code builds it: cmd.go::page calls placePage, which calls Build and writes index.html by rename into <work>/dashboard/. The built line shows ShownPlace.
- What --end means: cmd.go::pageEnd runs placePage in a goroutine under a timeout of limits.end_build_cap_s seconds (default 60, set in dashboard.yaml limits). Over the cap, or on error, the previous page stays and build-error.txt names why. Exit is 1, read by nobody, since the starter released the child.
- Sections of the page (dashboard.yaml rows, one phrase each):
  - trends: six weekly cards over the whole capture, archive included (trends.go; label trends_note).
  - summary: free requests, model requests, active time, waiting, token totals, list price, tariff dates, whether the three groupings agree or differ (page.go::summary).
  - by_request: an All tab plus one tab per request, each with its stage table (page.go::byRequest, stageTable).
  - by_ticket: one row per ticket in journal order, then "no ticket" (page.go::byTicket, walkTickets).
  - by_model: model requests grouped by model (page.go::byModel).
  - by_day: model requests grouped by the day of request time (page.go::byDay, dayOf).
  - token_composition: counts per token kind with share of the known total, hot-cache share, and a ring (page.go::composition, ring).
  - top_tools: up to 10 tool names by number of requests that used them (page.go::topTools).
  - human_wait: waiting for the person, a gap ending at the person's message: count, time, complete (page.go::wait, waitCells).
  - warnings: groupings that differ, the page's own build-error line, missing rate list, correction notes, unmatched journal ends, capture warnings, unmeasured items (page.go::warnings).
- Other keys of dashboard.yaml:
  - limits: active_gap_s 120 (cap on the active gap, page.go::timelines); shown_closed 5 (closed requests shown per group, archive.go::archived); trend_weeks 12 (trends.go); end_build_cap_s 60 (cmd.go). All four are defaults changed in factory/data/dashboard.yaml.
  - signs: usd is "$" (page.go::signOf).
  - scales: severity and level word lists, default_of entry:team_rules; read by page.go::Scales for free's form check.
  - labels.en: all label strings (page.go::Build, text(c.Labels["en"])).
- What the numbers are built from: the request journal (journal.Accounting), then each request's transcript through host_adapter. Claude Code profile factory/data/hosts/claude-code.yaml: transcript.place `~/.claude/projects/*/{session}.jsonl`; children `{stem}/subagents/*.jsonl`; session_id_from env:CLAUDE_CODE_SESSION_ID; form.kinds maps the usage JSON paths (message.usage.input_tokens, output_tokens, cache_read_input_tokens, cache_creation.ephemeral_5m_input_tokens, ephemeral_1h_input_tokens); spawn_tools ["Task","Agent"]. The active profile comes from FACTORY_HOST_PROFILE (host_adapter/adapter.go::hostProfileVar). Read by host_adapter/transcript.go::ReadTranscript, used from capture.go::Capture, readOne.
- How a price is computed (price.go, factory/data/rates.yaml):
  - A rate row holds model, speed (default "standard"; id suffix @fast), prompt_over (tier; id suffix >N), per-million prices for in, out, cache_read, cache_write (5-minute only), cache_write_1h, plus currency, tariff_date, off_peak (share above 0 and below 1), source, basis. Numbers are exact decimals of at most 12 digits per side (rowJSON.rate).
  - Row for a date: pick takes the latest row of the bucket whose tariff_date is on or before the request's day; with none earlier, the earliest row (price.go::pick). Day is dayOf(q.At) (capture.go::priced); no valid day gives the gap "no date".
  - Tier chosen by prompt tokens against prompt_over (Bucket).
  - Cost is tokens times row, per million, exact (Compute); off peak multiplied by off_peak. An unknown 5m/1h cache-write split gives a from-to range (Price).
  - Model with no row: Compute returns "no rate for <bucket>"; the money cell shows `unmeasured: no rate for <key>`, never a number (page.go::price, label unmeasured).
- Commands in free that start the build (factory/tools/free): save.go calls dashboard.EndBuild(s) in closeEnded, closeAnswer, and the saver's path-line write, only when journal.PathEnd returned a non-empty id. end.go::EndBuild calls Start; cmd/factory/main.go sets dashboard.Start = dashboard.StartEnd, so only the executable starts it. StartEnd runs `<this executable> dashboard page --end`, cwd the project root, output to <work>/dashboard/build.log, released at once. free/state.go prints `cost: see <place>` with "factory dashboard page builds it again" when status is asked.

Verdict: not run; no accept or reject. The digest is complete for the capability named. No edits were made, so the verification duty has no run to report. This role has no Bash tool, so no go build or go test was run.

Memory: nothing in the memory snapshot bore on this task; none of the facts above came from memory.

Trail
- Files read in full or part: factory/tools/dashboard/cmd.go, price.go, end.go; archive.go (1-60, 86-113, 269-365); trends.go (1-60, 355-398); page.go (1-400, 579-600, 815-846, 1017-1031, 1053-1066, 1159-1181, 1243-1260, 1321-1354); capture.go (580-587); factory/data/dashboard.yaml; factory/data/rates.yaml; factory/data/hosts/claude-code.yaml; factory/tools/free/save.go (340-390, 540-560).
- Named by grep only, not read: factory/tools/dashboard/factory.go, testing.go, blocks.go, factory_test.go, page_test.go; factory/tools/host_adapter/adapter.go, transcript.go (bodies); factory/data/hosts/codex.yaml.
- Globs: factory/tools/dashboard/** (21 files); factory/tools/host_adapter/** (9 files); factory/data/hosts/*.yaml (2 files); factory/**/*profile* (1 test file).
- Greps (pattern, scope, hits):
  - dashboard in factory/cmd/factory/main.go: 2.
  - dashboard in forge/specs/recon/20261227-factory-inventory.md, -i: 17 lines.
  - net/http|http\. in non-test *.go under factory/tools/dashboard: 0. Also net/http|http\.|os\.OpenRoot, -i, *.go, count: 3 files. Also net/http|http\.(Get|Post|NewRequest|Client|Serve|ListenAndServe|Handle): 0.
  - EndBuild|dashboard\. in factory/**/*.go: cmd/factory/main.go 2, tools/dashboard several, tools/free 6.
  - dashboard|archive|weeks in factory/tools/host_adapter, -i: 1 file plus transcript_test.go.
  - light-factory in non-test *.go under factory: 0. \.light|Work:|Work = |Work= in factory/cmd/factory non-test: 0. const Marker in factory/tools/paths/paths.go: 1.
  - journal\.jsonl|requests/ in factory/tools/journal non-test: 1.
  - shown_closed|active_gap_s|end_build_cap_s|trend_weeks in factory/tools non-test: 9.
  - "light|light"|Work\b.*:?= in factory non-test: 6.

Not done
- host_adapter transcript and adapter bodies: grepped, not read in full; codex profile not read.
- factory.go, testing.go, blocks.go: not read; they back the Testing and Factory tabs, which are tabs, not rows of dashboard.yaml.
- page.go lines 400-815 and 1100-1160: not read in full.
- Whether the installer copies factory/data/dashboard.yaml into the installed package: not checked; the edit place is stated as the repository's package file.
- Whether the factory reads stdin: not searched; no claim made.
- The Work root is derived from paths.Marker, but the function joining Project and Marker was not located in non-test code; the claim rests on knowledge.go checking rel == paths.Marker and on test fixtures.
- Nothing run: no build, no test, no journal call.
