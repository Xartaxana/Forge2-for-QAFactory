<!-- scout t-11141ERL, final message verbatim, saved by the coordinator of session 1e5c3234 on 27.12.2026 -->

RECON DIGEST: factory request journal and collect (commands `journal tickets|refile|remind`, `collect words|finding`). Read-only; code and data only. Repo root: /home/user/Forge2-for-QAFactory. Paths below are repo-relative; keys are path::symbol.

## 1. What a person can do
- See the tickets and their last activity: `journal tickets` (factory/tools/journal/commands.go::runTickets, OpenTickets in journal.go).
- See the requests on one ticket: `journal tickets --ticket <t>` (commands.go::printRequests).
- Move a request to another ticket, or add a few words about it: `journal refile` (commands.go::runRefile, ::refile, journal.go::refileLocked).
- Set how often the reminder of unfinished requests fires: `journal remind` (commands.go::runRemind).
- Store words the person typed, redacted, as a file: `collect words` (factory/tools/collect/collect.go::words).
- Store a fault note ("finding") with a kind and a task: `collect finding` (collect.go::finding).
- Requests are begun by `free start`; the journal only records them (factory/tools/free/free.go::startRecord calls journal.Start). Not this capability.

What a "ticket" is here: a plain name string on a request (field Ticket). No tracker is queried; no code reads an external system. A group of requests = all requests whose current Ticket is that name. Two origins (ticket_by): "named" (a `--ticket` given to free start, or `refile --to`) or "assigned" (factory-made, LOCAL-<n>: tickets.go::nextTicket, const ticketPrefix = "LOCAL"; the number is the highest held LOCAL- number + 1). Name rule: tickets.go::ValidTicket (at most 64 bytes, not "." or "..", no control characters, none of / \ : * ? " < > |, plus local.Component). tickets.go::resolve matches an existing ticket name case-insensitively (ASCII fold); two folded matches are refused as ambiguous; no match means the name as typed becomes a new ticket.

What `tickets` prints (journal.go::Ticket.String, OpenTickets): one line per ticket, newest last activity first, "<ticket> <YYYY-MM-DD>: <about>", where about is the words of the newest `refile --about` among the ticket's requests, or "no words recorded"; a line over 100 bytes is cut to 97 bytes plus "...". The date is the day (UTC) of the last activity; free_on rows do not count (journal.go::projectRequests, ::apply).
What `tickets --ticket <t>` prints (commands.go::printRequests): the name is resolved as above, then one line per request currently on that ticket, in journal order: "<request id> <start time, RFC3339Nano UTC> <status>[ <request's about>]". Status: "unknown" when the start's session starts with "printed:" (no host session id); "open" when the request is the last start of its session and has no path_end yet; otherwise "ended". "ended" also covers a request whose session started a later request (the map h.open is overwritten, journal.go::apply). A ticket with no requests prints nothing and exits 0 (resolve returns the name as typed).

## 2. Commands and flags
Usage strings: factory/tools/journal/commands.go::Usage and factory/tools/collect/collect.go::Usage; the real output is in forge/specs/recon/20261227-factory-inventory.md (lines for `factory journal` and `factory collect`, lines 27-28 and 391-398).
- `journal tickets [--ticket <t>]`. Allowed options: commands.go::allowed.
- `journal refile --request <id> (--to <ticket> | --about <words>)`. --request is required; at least one of --to, --about is required; both may be given together (commands.go::parseArgs).
  - --to: ValidTicket, then resolve; a new row is written only when the ticket changes or --about is given. Output: "request <id> filed under <ticket>".
  - --about: after trim non-empty, at most 200 bytes, valid UTF-8, no control characters, and the secret check (journal.go::refileLocked, refile in commands.go); a secret is refused, not masked.
- `journal remind --days <n or never>`. n is a whole number 1 to 3650 with no leading zero, or "never" (commands.go::checkRemind, journal.go::termDays, const maxRemindDays). Output: "reminders of unfinished requests: days between two, at least: <n>", or "...: off" for never (commands.go::runRemind). runRemind's comment: "What their words mean as a number is the agent's reading, never the code's."
- `collect words --file <file>`: --file only (collect.go::parse).
- `collect finding [--kind <word>] [--task <id>] --file <file>`: --kind and --task are accepted only with finding.
- Refusals of a bad shape exit 2, other errors exit 1 (factory/cmd/factory/project.go::report).
- Stop flag: while it stands, `journal tickets` alone runs; journal refile and remind are refused; every collect command is refused (factory/cmd/factory/main.go::commands, whileStopped = journal.ReadOnly for journal, none for collect; ::refusedByStop; journal.go::ReadOnly is true only for args[0] == "tickets"; test factory/tools/journal/readonly_test.go::TestReadOnlyVerbs).

## 3. What is stored, and where
Work root = <project>/.light-factory (factory/tools/paths/paths.go::Find, const Marker). Store paths are relative to the work root (factory/tools/local/store.go::Store.access).
- Journal: .light-factory/requests/journal.jsonl (journal.go const journalPath). Lock: .light-factory/requests/journal.lock (journal.go::locked, store.go::Store.Locked). Store.Append (store.go) rewrites the whole file through a temp file and rename, keeping earlier bytes. So the file keeps every row; no command prints the history of tickets.
- Row fields (journal.go::event, JSON keys): kind, at (UTC, RFC3339Nano), session, request, ticket, ticket_by, about, end, story, path_file, remind.
- Kinds and writers:
  - free_start: journal.go::Start, called by free/free.go::startRecord. Request id "r-" plus 8 hex (randomID). session: the host session id from the environment (host_adapter/adapter.go::Session), or "printed:<request id>" when there is none (journal.go::session).
  - free_refile: refileLocked, only from the `refile` command. TicketBy is empty on the row.
  - free_on: journal.go::GoOn, called from free/free.go::goOn. Written only when the session has an id, the request is held and not ended, and the session's last mark names another request.
  - path_end: journal.go::PathEnd, called from three sites in free/save.go (one in pathLine). id "e-" plus 8 hex; path_file holds the path file written by collect.Path.
  - remind: runRemind, only from the `remind` command. It has no request id; the last row holds (journal.go::RemindDays).
- Collect words: .light-factory/collect/words/<YYYYMMDDTHHMMSSZ>-<n>-request.txt (collect.go::create with dir "words"; Store.Create uses exclusive create, so n counts up on a clash).
- Collect findings: .light-factory/collect/findings/<YYYYMMDDTHHMMSSZ>-<n>.json (collect.go::create, dir "findings", suffix "json", written by writeRow). The row keys: kind, text, task, factory_version, at (collect.go::Found). No journal lock is taken.
- Neither collect command prints the written path.
- The free road also writes collect/paths, collect/doubt and collect/return files (collect.go::Path, ::Doubt, ::Return, called from free/save.go and free/run.go). Not part of the two commands.
- "authorized paths": the package comment of factory/tools/collect/collect.go says "Package collect stores authorized free-request paths and words locally." The term "authorized" is defined nowhere in code (search `(?i)authori[sz]` in factory/tools/collect: 1 hit, the comment). The code gate for path steps is collect.go::normalize, resolveAction and resolvePage: an action or page must be in the shipped page index (pagescheck.ReadIndex), except an action text "other: <words>". `not established` as a meaning of the word.
- collect words: the file the person names is read with os.Open relative to the process working directory (local/package_data.go::readGiven) and limited to 1 MiB (collect.go::maxInput); a leading byte-order mark is removed, empty input is refused (local/package_data.go::ReadText).
- collect finding: the kind is cleaned with collect.go::word (fields joined, lower-cased). Known kinds: broken, poor_result, no_page, missing. Any other kind is kept as written, cleaned, cut to 40 runes; an empty kind becomes "other" (cmp.Or in finding). Task: checked for shape with journal.ValidTicket in parse; not checked against any request.

## 4. Where the product stops and asks the person
- Refusals that name the person's next step: "refused: sensitive input; remove the secret and retry" (journal.go::check, used by refile); "name --to <ticket> or --about <words>"; "name --request <id>"; "refused: request not found; factory journal tickets lists the tickets ..." (refileLocked); ambiguous ticket: "repeat with one of them, spelled exactly" (tickets.go::resolve); "refused: ticket number exhausted; name a ticket with --ticket" (tickets.go::nextTicket).
- Input size: words "send shorter words" (collect.go::words, via readInput); finding "send a shorter sentence" (collect.go::finding).
- Secret removal is a notice, not a question: "A secret was removed from your words." (words) and "A secret or a mail address was removed from your sentence." (finding).
- A busy or stale lock: local/store.go::Store.Locked waits 10 s by default (const via Store.Wait), then refuses with "lock ... is held; no factory command running? delete <lock>".
- An unwritable journal: journal.go::unwritable, "check that requests in the work root is a writable folder, then rerun".
- The reminder: the code stores the term as given; it does not ask the person. Who is reminded: see section 5 below.
- Stop flag: main.go::refusedByStop prints the standing line from factory/tools/stop/stop.go::standingText, which tells the person to lift the stop themselves.

## 5. What it does not do
- Remind: the reminder fires only inside `free start`, in mode "live" (free/free.go::startLocked: remind := mode == "live" && days > 0 && !reminded && readable > 0; mode from FACTORY_MODE, default "live", free/mode.go). A start with unfinished requests and no --new is held and prints the list instead (free.go::startLocked, sayHeld), so the reminder appears only with `free start --new` while other readable unfinished requests exist. Its text lists up to 3 waiting requests and counts the rest (free/entry.go::sayReminder, const shownWaiting = 3). At most one reminder per term across the project: any start row marked reminded within the term (entry.go::remindedWithin). The default term is 7 days (journal.go const remindDays); `journal remind --days` changes it. The `journal remind` command itself prints only its one acknowledgement line.
- Send anything: no network. Search: `net/http|\bhttp\.|net\.Dial|net\.Listen` in non-test *.go under factory/: 0 hits. Positive control, same tool, glob and pattern shape: `os/exec|exec\.Command` in the same tree gave hits (tools/changes/changes.go, tools/dashboard/end.go, tests). Broader control `(?i)http|https://|smtp|websocket|upload|developers`: in non-test code one hit, dashboard/page.go (a CSP meta tag string); the rest in *_test.go. The code says nothing about sending rows to the developers. What a person would have to do is not in code: the rows are plain files that could leave only by a manual copy (inference, not established).
- Show history: tickets and --ticket show only current state (see section 1).
- Check --task against requests: `collect finding --task` only checks the shape. The dashboard matches it to a request id (dashboard/blocks.go::asked compares sp.Journal.ID with task), so the shape rule (a ticket name) and the matching rule (a request id) differ. Recorded as observed.
- Mask names or personal data in words: collect.go::words uses only RedactText and Check. Mail addresses are masked only in clean (collect.go::emailRe), used by finding, doubt, return.
- Read or edit collect rows: no `collect` read command. Readers: dashboard/factory.go::factoryPage calls collect.Findings; dashboard/blocks.go::faults and findingsBlock show them. No caller found for collect/words, paths, doubt or return (search `collect/(words|findings|paths|doubt|return)` and `collect\.` in non-test factory/tools: writers only, plus the dashboard reader).
- Journal readers: dashboard/capture.go and archive.go (journal.Accounting); free/entry.go, onboard.go (journal.Requests); free/free.go (journal.RemindDays).
- Accept or reject: none run; no verdict is given on the digest. No edits were made, so no verification run after an edit exists (the scout has no write duty).

## Trail
Files read (in full or in the range named): factory/tools/journal/commands.go, journal.go, tickets.go, account.go, readonly_test.go; factory/tools/collect/collect.go; factory/tools/local/store.go (lines 1-150 and 430-560); factory/tools/local/package_data.go (grep-selected 33-56); factory/cmd/factory/main.go (25-115); factory/cmd/factory/project.go (all); factory/tools/free/free.go (lines 128-190 and grep hits); factory/tools/free/entry.go (15-194); factory/tools/dashboard/factory.go (205-234); factory/tools/dashboard/blocks.go (118-217); factory/tools/paths/paths.go (14-44, 218-230); forge/specs/recon/20261227-factory-inventory.md (grep and lines 27-28, 391-398).
Globs: factory/tools/journal/** (7 files); factory/tools/collect/** (2 files); factory/tools/local/** not globbed.
Greps (pattern / path / filter: hits):
1. `journal|collect`, factory/cmd/factory/main.go, -i: 4.
2. `(?i)(remind|RemindDays|journal\.Accounting|journal\.Requests|journal\.OpenTickets|journal\.Ended|collect\.)`, factory, *.go: 80 (capped).
3. `func (Store|\bstore\b)|type Store|func \(s Store\)...`, factory/tools/local, -i: 6.
4. `whileStopped|stopped|stop flag|ErrStopped`, factory/cmd/factory, -i: 8.
5. `(?i)authori[sz]`, factory/tools/collect, -i: 1.
6. `func readGiven` etc. in factory/tools/local: 4 and 1.
7. `(?i)Session\s*[:=]|FACTORY_SESSION|...`, factory/cmd/factory, -i: 1 non-test (project.go:98).
8. `net/http|\bhttp\.|net\.Dial|net\.Listen|exec\.Command|os/exec`, factory, *.go: 0 network hits; exec hits as above.
9. `(?i)http|https://|\bcurl\b|smtp|websocket|upload|developers`, factory, *.go: 1 non-test hit, rest in tests.
10. `collect/words|collect/findings|collect/paths|collect/doubt|collect/return|"words"|request\.txt`, factory, non-test: collect.go only for the writers; dashboard and free hits are other "words" fields.
11. `collect\.|collect/`, factory/tools, non-test: 22 hits; readers: dashboard/blocks.go 122, 131, 197; dashboard/factory.go 214.
12. `journal\.(GoOn|PathEnd|Start)\(`, factory/tools, non-test: 5 hits (free.go 160, 234; save.go 357, 374, 552).
13. `(?i)journal|collect|remind|ticket` in free/free.go: about 15 hits.
14. `"live"|mode...`, factory/tools/free, non-test: 6 hits (ask.go, free.go, run.go, mode.go).
15. `const Usage|"new"|anyway:|--new`, factory/tools/free, non-test: 5 hits.
16. `Work:|Work = |...`, factory/tools/paths/paths.go: 0 hits; the return line of Find (paths.go line 44) was read directly, so the work-root claim rests on it.
17. `func access|Join\(s\.Work|s\.Work`, factory/tools/local/store.go: 3 hits.
18. `func ReadText|func RegularFile|func Usage\(|func Options`, factory/tools/local, non-test: 4 hits.
19. `journal|collect` in the inventory file, -i: about 20 hits.
20. `findingHues|func hueOf|func \(b \*builder\) kindWord`, dashboard, non-test: 3 hits (blocks.go 23, 78, 87).
21. `(?i)collect\.Words|collect\.Findings|journal\.Requests|journal\.Accounting|journal\.OpenTickets|journal\.RemindDays`, factory, count mode: 7 occurrences in 6 files.
Memory: no memory fact was used.

Not done
- Not run: the factory binary, the tests (read-only role; no write, and no verification run is owed because no edit was made).
- Not read in full: free/mode.go, free/free.go lines outside 128-190 (goOn body, the free start parse), free/save.go lines 357-374 (the PathEnd callers' function names), dashboard/capture.go and archive.go bodies, pagescheck.ReadIndex, secret-row replacement text (local.RedactText), stop/stop.go body beyond standingText, host_adapter/adapter.go beyond Session. Not confirmed: how a free start's ticket gets from the --ticket option and the session marker (free.go line ~114 names local.SessionTicket, not read).
- Not checked: whether the git calls in tools/changes do any network operation (not needed for the claim; the search found no net import).
- No sentence of forge/FACTORY.md, README.md, factory/START.md, a craft page or a release note was used as fact.
- Named in text, not found in code: none of the required words; "authorized" is named in the collect package comment and not defined in code (see section 3).
