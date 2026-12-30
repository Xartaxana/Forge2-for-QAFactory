# Review: factory/docs/dashboard.md and factory/docs/journal.md (t-11167ERL)

Reviewed head 1ef61512. HEAD moved to 883f5d4b during the review; `git diff --stat 1ef61512 HEAD -- factory` shows only the new `factory/docs/knowledge.md`, so both pages and the code are the reviewed ones.

## Verdict lines

- factory/docs/dashboard.md: blocker -- 6 sentences are false, or true only under a condition the page does not state (D1-D6); 2 non-blocking (D7, D8)
- factory/docs/journal.md: blocker -- 4 sentences are false, or true only under a condition the page does not state (J1-J4); 1 non-blocking (J5)
- failure_class: capability (the dispatch was right; every fix is one or two sentences, given ready below)
- E1, fit to the bar: blocker -- D1-D6, J1-J4
- E2, universal words: blocker -- J3, J4, D2, D6; the other universals held (list in Spot-checks)
- E3, instruction or form told as fact: fit -- the refile, reminder and "ask you" sentences say that a text tells the agent
- E4, quoted texts and paths: fit -- the quoted strings I met match the output or the code
- E5, commands: fit -- all spelled as in the usage output
- E6, against README.md and free-request.md: fit -- no contradiction; one sentence of free-request.md shares the condition of D3 (Seam notes)
- E7, missing: fit_with_fixes -- J5; no command, option or stored file of the two capabilities is unnamed
- E9, English and secrets: fit
- E10, reader: fit_with_fixes -- D7
- the builders' five program findings, stated as they are: fit -- all five reproduced or read in code
- tests: none -- a docs-only change; no test is added or changed
- duplication and consistency: none found -- the overlap with free-request.md (held start, reminder) is a short summary with a link
- code quality: none -- no code in the change
- one road: fit -- host names stand only as the two shipped profiles, which is what `factory/data/hosts` holds
- factory node: fit -- the pages say what happens when the host gives no session id; the wrong parts of that are J1, J2, D3
- otherwise: blocker -- cases tried: a chat with no session id (D3, J2), the same chat returning to an older request (J1), a name that cannot be a ticket (D6, J4), the folder itself unusable (D5), a start that fails half way (J3)
- VARIETY: fit -- the change stops no stage
- class completeness: axes walked: who runs the command (same chat, another chat, no id); where the failure sits (journal, record folder, dashboard folder); archive on, off and everything archived; name form
- probe: none -- docs only, no new behaviour
- replacement texts: D1-D8, J1-J5 re-read; not re-read: none

## Findings: factory/docs/dashboard.md

**D1 (blocks), line 26.** "spend per week and the share of it that the main chat agent used"
The share is not of the week's spend. `trends.go::costRows.count` and `trendSet.share` take only requests with every row priced and measured, and leave out work under `no ticket`. Run: the week's spend hover was `$50.12 to $56.12`, the share hover `50 %, $10.02; over 1 of 3 requests`; the main agent had made 5 of the 6 model requests.
Replacement: `spend per week, and the share of the spend on requests that the main chat agent used, counted over the requests whose cost that week is known in full`

**D2 (blocks), line 49.** "A model request in those sessions that falls outside the factory's requests is counted under `no ticket`."
False once something is archived: `archive.go::shownPart` drops such work from before the earliest shown request. Run: one unticketed model request, `$10.02`; after `dashboard archive r-00000001` the line became `no ticket since 2026-12-15 | 0 | 0s`. With every request archived the line counted it again.
Replacement, added after that sentence: `When some requests are archived and others are shown, the Cost cards and sections count such work only from the start of the earliest request shown, and the line reads "no ticket since" with that date; the weekly trends still count it all.`

**D3 (blocks), line 80.** "... and in the background when a request's end is recorded in the journal. That includes a request you stop."
A stop from a chat whose host gives no session id records no end (`journal.go::PathEnd`, closing form), so `save.go::closeEnded` starts no build. Run: `index.html` kept its time 12:34:22.34 three seconds after such a stop; a stop with an id rebuilt it.
Replacement for the last sentence: `That includes a request you stop, unless your agent host gave the chat that stops it no session id: then no end is recorded and the page is not rebuilt.`

**D4 (blocks), line 116.** "with other requests that the page's own rule has since moved there"
Not "since": `archive.go::keepWords` compares the split just before and just after this one call. A request held in view by `show` takes no place among the latest 5; when the call drops that word, it takes one and pushes another out. Run (with `archive.json` set by hand to `show` for the latest closed request): `dashboard archive r-3dc544e9` printed `moved to the archive: r-3dc544e9; also in the archive now: r-1b2d8c79`.
Replacement: `It can add "also in the archive now:" with other requests that the page's own rule moved there because of this call.` (keep the page's code span for the quoted words)

**D5 (blocks), lines 82 and 106.** "the earlier page stays, and `build-error.txt` in the dashboard folder says why" and "writes the reason to `build-error.txt` and ends with an error"
Not when the folder is the fault, which is the page's own example at line 94. Run with a file in the folder's place: `dashboard page --end` printed `dashboard: not built: dashboard is a link or not a folder`, then the reason again, and wrote no file (`end.go::writeBuildError` calls `place` first).
Replacements: line 82, `... says why, unless that folder itself cannot be used`; line 106, `When it cannot build, it prints "dashboard: not built: <reason>" and ends with an error. It also writes the reason to build-error.txt, unless the dashboard folder itself cannot be used.` (keep the code spans)

**D6 (blocks), line 118.** "An unknown id or ticket is refused with `no request or ticket "<name>"` and the usage line"
A name that cannot be a ticket gets other words. Run: `dashboard archive a/b` printed `"a/b": refused: name the number with - in place of '/'; use factory dashboard page ...`.
Replacement: `An id or ticket the journal does not hold is refused with "no request or ticket", the name and the usage line; a name that cannot be a ticket is refused with what is wrong in it. No choice from that call is saved.` (keep the code span)

**D7 (does not block), line 106.** "A missing or zero time limit in the package's settings is such a case: `limit end_build_cap_s is missing or not positive`."
True (run), but only somebody who edits the package can use it. Replacement: delete the sentence.

**D8 (does not block), line 142.** "The page then shows the kept figure with `kept from` and a date."
The words stand only in the hover text of the chart (`<title>`: `week of 14 Dec: $25.06 to $28.06; kept from 2026-12-27`). Replacement: `The page then shows the kept figure, and its hover text says "kept from" and a date.`

## Findings: factory/docs/journal.md

**J1 (blocks), line 105.** "another chat session goes on with an unfinished request, through `next`, `said` or `resume`, and the host gives a session id"
The same chat gets the row too, when it returns to a request after starting a second one (`journal.go::GoOn`, `lastMarked`). Run: session sess-aaaa started r-ed629770, then r-8d9132dd, then ran `free next` on the first; the journal got `free_on`, session sess-aaaa, request r-ed629770.
Replacement for the cell: `a chat session goes on, through next, said or resume, with an unfinished request that is not the one it last started, went on with or ended, and the host gives a session id` (keep the code spans)

**J2 (blocks), line 110.** "An end can leave no row: for example, a stop of a request that started with no session id."
What decides is the chat that stops it, not the one that started it. Runs: started without an id, stopped from sess-bbbb: a `path_end` row was written. Started in sess-cccc, stopped without an id: no row, and the listing still said `open`.
Replacement: `An end can leave no row: for example, a stop from a chat whose agent host gives no session id. The listing can then still show the stopped request as open.` (`open` in a code span)

**J3 (blocks), line 112.** "A start that is refused or held adds none."
The row is written before the record folder (`free.go::startRecord`). Run with a file in place of `.light-factory/free`: the start ended with an error, `free: writing .light-factory/free/r-40cbcd01/...`, and the journal grew from 16 to 17 lines with a `free_start` for that id.
Replacement: `A start that is held, or refused before the request is created, adds none; one that fails while its record folder is being written leaves its row.`

**J4 (blocks), line 40.** "A name the journal does not hold prints nothing."
Run: `journal tickets --ticket a/b` printed `refused: name the number with - in place of '/'` and ended with 1; `--ticket zzz` printed nothing and ended with 0.
Replacement: `A name the journal does not hold prints nothing; one that cannot be a ticket name, such as a name with a slash, is refused.`

**J5 (does not block, missing), line 82.** "The reminder is printed by `factory free start --request-file <file> [--ticket <n>] [--new]` when these hold"
The onboarding form prints it too. Run: `free start --onboard --new` with one unfinished request printed the reminder. Replacement: `The reminder is printed by factory free start, the onboarding form included, when these hold:` (code span on the command)

## Seam and class notes

- Surface of D3, J1, J2: which chat's session id the journal writes. Neighbours walked: `next`, `said`, `resume`, stop, normal end. A normal end that wrote a path file does leave a row without an id (code: `safeEnd`, `pathLine`), so the replacements speak of a stop only.
- `factory/docs/free-request.md`, last list of "What the record folder holds": "`dashboard/`, a page rebuilt in the background when a request ends" has the same unstated condition as D3. It is outside this review's pages. Proposed fix of this round, in that file: `a page rebuilt in the background when a request's end is recorded in the journal`. Proposed executor: the builder of the D3 fix, if the Lead widens its owns.
- `collect.md` does not exist yet; its links are not counted, as the dispatch says.

## Spot-checks

Sentences the builders marked as resting on code alone:

- Price date fallback: held by a run. Requests of 14-15 December, shipped row dated 2026-12-21: priced from that row.
- Low-to-high range: held by a run. A cache write with no split gave `$20.05 to $26.05`. The off-peak cause was read in `price.go::Price`, not run.
- Subagent files: held by a run (`S1/subagents/agent-1.jsonl` was counted).
- Codex path: the pattern was read in `codex.yaml`; a file at such a path ended `session not found` for its session. Codex token counts were not run.
- End-of-request builds: seen for a saved result (onboarding) and for a stop; the `answer` route was read (`save.go::closeAnswer`).
- 60-second overrun: read only (`cmd.go::pageEnd`).
- Reminder: `comparison` and `night` starts printed none and got no mark; the list of a waiting request was printed. The cut at 3 was read (`entry.go::shownWaiting`).
- `free_on`: seen through `next`, `said` and a stop by `resume`.
- `path_end` from a saved path and from a stop: seen. From the `answer` route: read.

The builders' five program findings: `Nothing unmeasured.` beside `unmeasured: no rate for unlisted-model` (run); `; free the folder` on a folder error (run) and on any build error (`cmd.go::page`); `ended` for an unfinished request (run); the request's own record kept `LOCAL-1` after the refile to `Other-7` (run); a mail address stored as typed (run).

Universal claims that held: `never` and 1 to 3650 with no leading zero; the 100-byte cut; the 200-byte and 64-byte refusals; both listing forms run under `factory stop` while `refile`, `remind` and the dashboard commands are refused; about 10 seconds on a held lock (10.04 s); a refused `archive` call saves nothing; `weeks.json` and `archive.json` that cannot be used are left as they were; currencies are not added (`EUR 5.01, $25.06 to $28.06`).

## Trail

Files read: both pages, free-request.md, `cmd/factory/main.go`, `tools/journal` (all code), `tools/dashboard` (cmd, end, archive, price, capture, trends whole; page, factory, testing in the parts the pages describe), `tools/free` (free, entry, and parts of state, save, next, onboard), `tools/stop/stop.go`, the session parts of `tools/host_adapter`, the ticket and lock parts of `tools/local`, both host profiles, `dashboard.yaml`. README.md, `rates.yaml` and `assignments.yaml` by search and in part. Not read: factory/RULES.md and the product-docs plan beyond their size, so nothing here rests on them.

Runs, all under `scratchpad/t-11167ERL-1` (three scratch projects, HOME set inside it):

- `journal tickets` with no journal: no output, exit 0; outside a project: `no root: walked ...`, exit 1
- `dashboard page` with no journal: `dashboard: built .light-factory/dashboard/index.html`, and `no request journal` on the page
- `journal remind --days 3`: `reminders of unfinished requests: days between two, at least: 3`; `never`: `... off`
- `journal remind` on a held lock: `record busy: retry the operation: lock ... is held; ...`
- journal with a broken line: `request journal: invalid line 14 skipped`
- journal path made a folder: `request journal unwritable: ...`
- `journal refile` with a secret-shaped value (masked here): `refused: sensitive input; remove the secret and retry`
- `dashboard page --end` with the limit removed: `dashboard: not built: limit end_build_cap_s is missing or not positive`; the line then stood under Warnings, and a good `--end` emptied `build-error.txt`
- session files moved away: `unmeasured: S1: session not found`; the finished week `kept from 2026-12-27`
- a rates file with a bad row: `correction unreadable, the list alone: row 1: rate row lacks model or currency`

For the price, trend and archive runs of the third project the journal, stage records and session files were written by hand in the program's own form; all other journals came from the program.
