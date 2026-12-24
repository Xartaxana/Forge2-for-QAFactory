# The dashboard's archive: a long life of the factory stays readable (L-638IMT)

Owner's words: W-766IMT, W-767IMT, W-769IMT and W-771IMT as named below; W-764IMT (the sums are over what is shown, only the trends over the whole project); W-763IMT (every request not closed and the last 3-5 closed ones are shown, the rest goes to an archive; a person can send any request there and take it back; no average price; how the factory does over time is the trends' matter, L-440AMX). Her numbers leave 3-5 open: five, a data row.

Measured 24.12.2026 on a made project of 500 requests: each of the three tabs begins with 500 buttons, `index.html` is 9 MB, the Testing table has 501 rows, the Cost cards one card a ticket.

project differs: nothing of a project is read but the factory's own record.
harness: none is named; the same on every harness.
free agent: it keeps no record; no page.

## 1. Which requests are shown

A request has two properties that do not touch each other (W-766IMT): closed or not, and in the archive of the dashboard or not. The person's word closes a request in any state (`factory free resume --task <id> --choice stop`, exists); no command of the dashboard closes one, and closing moves nothing by itself but through rules 2 and 3.

One function splits the capture into the shown and the archived part before any view is built; no view sorts by itself.

1. A person's word on the request, if there is one (section 4): `archive` or `show`. It wins over 2 and 3.
2. A request not closed is shown. Closed: the last state row of its stage record is `done` or `stopped`; or, when the record was not read whole (`unread(sp)`), the request journal holds its end (`Ends`). A readable record with no such row is shown even when the journal has an end. The rule "`done` or `stopped`" moves from `free/state.go::requestEnded` to `journal/account.go` beside `StateKinds` (not under the name `Ended`: `journal.Ended` is the journal's end line), and both packages call it there.
3. Of the closed ones left, two groups, each `limits.shown_closed` (5) latest: those that tested the product (the rule of the Testing view), and the rest (questions, project setup), so that five questions do not empty the Testing tab. Latest by the time of the last row of the record, else of the journal's end; no usable time is the oldest; the same time: the later in the journal first. Requests held by `show` take no place; one archived by a word keeps its place, so sending one away never brings another back (A1).

A request whose state is unknown is shown with the word the page has for it today.

## 2. One page and a list of names (W-767IMT)

There is one page, `index.html`. The archive is its fourth tab, "Archive", after Factory: only the names of the archived requests. No cards, tables, sums or marks there; who wants to look at a request takes it out of the archive.

- A line of the list: ticket, short name of the request, its id, the day it closed. The name function of the Factory tab (it says "project setup"); the day is blank for one not closed.
- Native `details` blocks: "Not closed: n" first when there is one, then one a month of closing, newest first, "November 2026: 42", the first open, the rest closed; "Date unknown" last. Inside newest first. Months, not epics: the factory records no epic.
- Nothing archived: the tab says "The archive is empty".
- Under the list, always: "To move a request, ask the agent, or run factory dashboard archive <id> or factory dashboard show <id>."

The three other tabs are built from the capture without the archived requests, so every list, card, sum and chart there is over the shown requests (W-764IMT); only the trends read the capture before that cut. When something is archived, the line under the title says "43 requests are in the archive and are not counted here."

What is cut with an archived request:

- its rows, waits, windows, record notes and its unmeasured lines. A line or a `Heard` file with a session and no request: kept when that session started a shown request or no request at all, and while a counted row of "no ticket" is that session's; cut when it started archived ones only and none of its rows is counted (review F2). Of a session of archived requests only, a line is never cut while a file may hold work that was not read: found and not read whole, one of several, or with a person's record that has no time (second and third review, N1, N3, R2, R3); it goes when the harness deletes the file. A session no file was met of (deleted, or a harness that names no place) is cut: its line says nothing of the later chat, and of a harness with no place any shown request carries the same word (fourth review, S1, S2).
- With nothing archived nothing at all is cut: every sum is today's. Else work under no request, a wait by the time it starts, is counted from the start of the earliest shown request; all of it when none is shown or the time is not usable. The rest is not counted, and the "no ticket" row says "since <day>".
- Warnings: the line of an unreadable record of an archived request is cut; all others stay. The page's own lines (a damaged `archive.json`, rates) come first.
- "No readable journal" of the Testing and Factory views is asked of the whole capture, so a page whose requests are all archived keeps its cards and trends.
- A ticket with a shown and an archived request: its row and card end with "(part in the archive)".

Words that spoke of the whole project change in `data/dashboard.yaml`: "Project spend" -> "Spend"; the tariff line -> "%s (reference list price, not your subscription bill; work before the first date is priced by it)" (20261224-rates-spec.md, section 3); "Bugs of the project" (card and table) -> "Bugs of these requests"; "no request has tested the product yet" -> "none of these requests tested the product"; "Let through with a gap" (card and kind) -> "Let through with something missing" (the owner asked what the gap is); the builder walks the other labels for the same fault and names those changed. "By request and stage" lists its buttons newest first (oldest first today).

Left for the trends (the next card): `Build` calls `Capture` once and takes the archived requests out of a copy; the whole capture stays at hand. One function gives a request's "closed" and its end time, one "tested the product"; both cards call them.

The card "The three groupings" of the Cost tab goes (W-771IMT). It is a check of the page itself, not the tickets' "Data" mark: the same sum taken by request, by agent and by session. Its row in Summary stays; when the sums differ, a line stands first in Warnings.

## 3. Tables and notes that grow

"By day" and the rest follow the shown requests and need no limit. "Warnings", and the notes "not read whole" on the All tab of Factory, end at 200 through `rest`.

## 4. The person's word

`factory dashboard archive <id>...` and `factory dashboard show <id>...`; an id is a request id or a ticket, a ticket stands for every request filed under it (`journal.ResolveTicket` is the one reader of a spelled ticket). The choice is kept in `<work>/dashboard/archive.json`, a map from the request id to `archive` or `show`. A word is stored only when rules 2 and 3 alone would say otherwise; else the entry is dropped, so nothing is pinned for good by a mistake taken back.

Order: `place(s)`; under the store's lock read the map, check every id, write the map, unlock; build the page with no lock held; under the lock again read the map: the same as the build used - place the page, changed - unlock and build again, until they agree (review F1, N4). `dashboard page` and the end build do the last two steps alike. A build ended at its cap holds no lock, so it never stops a later command (A2).

- One unknown id: exit 2, it is named, nothing is written. A journal that cannot be read: exit 1 with its error.
- The same word twice is no error.
- The build fails after the map is written: exit 1, the line says that the choice is kept and the page is not built.
- A request put into the archive while open stays there when it goes on. It runs, waits and is reminded of as before: the archive is about the page only.
- `archive.json` damaged, a link or over `journal.MaxRecord`: the page is built as if there were none and the first warning says so; the command refuses to write over it and names it. An unknown key or word is passed over and named in Warnings.
- It prints one line: what was moved where, and the page's place.
- `shown_closed` is read by `readLimits`: a missing or bad one is an error of the package, never 0. The refusal of a wrong verb keeps `dashboard page [--end]`.

## 5. No boxes on the page (W-769IMT)

A request is moved by telling the agent or by the command. No box, no button, no script on the page, no column for it.

## 6. The build stays inside its cap

Each session's transcript is looked for by listing all project folders again (`host_adapter/transcript.go`, `candidates`): 500 sessions took 42-125 s in a home with 804 folders, the end build has 60 s. The listing is made once a build. Measured after: the same 500 sessions, the same home, three runs, the median. The archived requests are still read: the trends need them.

## Edges

- 0 requests; all open; 5 and 6 closed in a group; all archived by hand.
- One old request that never closed keeps the start of "no ticket" far back: it is on the page, and sending it to the archive is the way out.
- A record not read whole is closed by the journal's end alone: what followed the last line read is unknown (review F4).
- The journal cannot be read: the Archive tab shows that note, not "the archive is empty" (review F5).
- `show` or `archive` that makes the rules send another request away names it on its line: "also in the archive now: <id>" (review F7).
- "The three groupings agree" holds over the shown part.
- Two builds at once: the page that stays was built from the map on disk.
- `archive.json` survives an install, as `rates.yaml` beside it does.

## Tests

Rows in the existing files: each rule of section 1; the page of a project with archived requests equals the page of the same project without them, the trends and the warnings aside (sums, lists, lost sessions, work under no request on both sides of the edge, a split ticket), but for the archive's own words; the list with its months; each case of section 4, a process that ends in the middle of a build, a ticket with the fifth and sixth closed request sent to the archive; the Archive tab by a look in a browser (a picture in the hand-back). Scratch, not committed: the made project of 500 requests, 490 of them with a `done` row, some tickets with two requests, an empty home folder, median of three: `index.html` under 500 KB, the build not slower than today's.

## Not in this card

The trends (their own spec); sizes S, M and L and an average price (W-763IMT).
