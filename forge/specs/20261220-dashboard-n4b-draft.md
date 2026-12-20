# Node N4b of the dashboard free cut: record times, the person's wait, Best, the tariff word, the visual parts (L-440AMX phase 1v, L-430PKP, C4-6)

Brief: dispatch t-10690LOQ round 2 (`scratchpad/t-10690LOQ.r2.brief.md`; round 1 `scratchpad/t-10690LOQ.brief.md`). Base: spec 1b `forge/specs/20261213-dashboard-cost-capture-spec.md` (section 2 TIME, N4 Delivers), the free cut `forge/specs/20261219-dashboard-free-cut-draft.md` (part A) and `-draft-b.md` (part B: N4 as built), reviews t-10659LOQ (F4, F5, F12b), t-10662LOQ (R6), t-10682LOQ (Q1), plan verdict t-10694LOQ (F1-F12). Code: branch `w/dash-int` at f037e145, read in `/home/user/wt/dash-int`.
designer: this file (t-10690LOQ, r2). manifest-skip: carry L-430PKP -- skipped by the brief (a node of an accepted cut). manifest-skip: spec 1b part A cards (m1-m36) -- no pair is touched; the node changes code only.
Not in scope (brief non-goals): N5 serve, N6 end build, the story flow (W-656LOQ), money rules beyond the tariff word. Spec text edits that follow a ruling are the Lead's (section 6).

## Revision r2

Plan verdict t-10694LOQ; the architecture is unchanged (no new view, subcommand, file or package). Section 1 is touched, so the file is rewritten whole.
- F1 -> Q3 (a) also drops `keepBest`, the `math/big` imports of `journal.go` and `capture.go`, the Account doc's "(`keepBest`)" clause and Stage's "harness cost"; `validCost` stays; control `validCost` > 0; "Serial with NM" struck (NM is merged); old lines' cost not shown, said -> section 2 owns, item 2, test line 12, DoD; section 5.
- F2 -> a caller main read whole with the split is a wait member (`Heard`), keyed as its caller unit; units alone = no wait and no heard file; one units-alone form `unknown: <line>`; the Complete cell defined; the two broken pins named -> item 1 (d), (e); test lines 3, 7, 11.
- F3 -> per-file untimed count reaches every wait group holding the file -> item 1 (b), (e); test line 5.
- F4 -> fixture named (`call`'s shape, timestamp removed); the count's direction named; id-less calls count once, never silently -> item 1 (b); section 1 Direction; test line 5.
- F5 -> "model and day: the `unknown` row" -> test line 4.
- F6 -> one share rule `tenths` (round half up) for the hot share and the donut; pin `23.0%` -> `23.1%` -> item 4 (d); test lines 9, 11; small choices.
- F7 -> the unread unit replaces the warning append -> item 5 (a); test line 4.
- F8 -> a launch's untimed request or spawn keeps `req`, stage unknown, the launches table's `unknown` row, a warnings line -> item 5 (b); test line 5.
- F9 -> not applied as shaped, with reason: "strictly before" stays (a request's own tool call shares its time); the claim "gap 0 -> wait 0s" dropped -> section 1 Adversarial; small choices.
- F10 -> CRLF is read -> section 3 battery.
- F11 -> one word `person split: not measured: profile names no <row>` -> section 1 axis 8.
- F12 -> a tool run under a person message counts as waiting -> section 1 Direction.
- Class sibling (not a verdict finding): a file not read at all (`ReadTranscript` error or `Unmeasured`) left only a warning, so its sums read complete -> item 5 (a); test line 4.

## 0. Contradictions found in the brief and its carriers

1. The brief's `owns:` line is blank. Read as: the designer writes only the `handoff:` file; N4b's owns are in section 2.
2. 1b TIME: "gap to the previous record of the same file". R6 and the brief narrow it: "record times (person messages, tool calls)". The reader hands neither tool results nor other user-type records (`host_adapter/transcript.go::Read` holds `Requests`, `Humans`, `ToolAt` only). Ruled Q1 (a).
3. Draft-b NM edges name "N2's harness-cost column"; draft-b N4 lists no such column and the page has none (F12b). `Account.Best`, `keepBest` (its only caller is `Accounting`) and `Stage.Cost` serve only `Captured.Best`, read by one capture_test row. Ruled Q3 (a).
4. `forge/mechanisms.json` row `view:human_wait` says idle gaps "are shown apart from active time and named as idle": stale since the F4 fix. N4b rewrites it.
5. 1b READ: an unread line makes "that session's sums and all above `incomplete: <n> unread lines`". Built: `capture.go::read` puts it on the warnings line only, and a file not read at all likewise, so its sums read `complete`. The F1 class (AR-27, AR-28), in this node's reach: fixed (item 5).
6. `capture.go::spawnLabel` reads `ToolAt[id]`; an untimed spawn gives `lab("")`, so the child's rows land under `no ticket` with no word; `stageAt` likewise drops a known `req` (F8). Fixed (item 5).
7. 1b N4 asks for "pill tabs, donut"; the CSP `default-src 'none'; style-src 'unsafe-inline'` allows no script, so tabs are CSS-only and the donut inline SVG; they never depend on N5's nonce script.
8. Success 9's "old snapshots" were not found (t-10659LOQ); the look is judged against the old map's palette (`forge/specs/recon/20261213-t-10248AMX-old-dashboard-map.md`, Q5).
9. The brief asks for `git show w/dash-int:<path>`; this role has no shell, so the files were read in the worktree on `w/dash-int`. The Lead measured it clean (section 6 ruling line).

## 1. Frame

**Goal.** Close the four pieces the reviews named on the built page (N4), on the same capture and grouping road, with no new view row, subcommand or file; fix the defects of the same class in reach (section 0 items 5, 6).

**Variety walk** (frame section 1):
- axes 1, 2, 3, 4, 5, 7, 9, 12, 13: variety: none -- no command, surface, test root, readiness, source, stand, stop or onboarding value is read.
- axis 6: held by key -- the page stays a view for a person in `dashboard.place`.
- axis 8: held by table -- who spoke is the profile's form rows (`type`, `human`, `content`, `tool.result_type`, `not_person`/`person_origin`, read by `Form.AbsentPerson`). A form lacking one -> the existing unit `person split: not measured: profile names no <row>`, never a guessed wait. A record's time is the form's `at` row; a time that does not parse is a named gap. Tool calls are the form's `tool` rows. Nothing reads a harness name.
- axis 8': variety: none -- the launched and the led free roads alike: waits come from caller main files on both; launch and child files hold no person (their user records are the runner's or the parent's prompt).
- axis 10: held by key -- new labels are `dashboard.yaml` `labels.en` rows read through `doc_language`. narrows: no non-English labels in v1 (part A axis 10; inherited).
- axis 11: variety: none.

**Invariants touched** and the change check each demands (in the DoD):
- AR-27, AR-28, RULES "An unknown is never reported as a fact": no person split, an unfound caller, a file not read or not read whole, an untimed record, a units-only tariff -> a named word, never `0`, `0s` or `none`. Check: test lines 1-7; the marker walk extended to the wait view and the cards.
- P18 (a): unchanged; waits are not tokens or money and never enter the three groupings. Check: `TestPageKnownSmallSum` stays `agree`.
- RULES Text shown to a person: every card is the same string as its cell; a line is shown once. Check: test lines 4, 8.
- RULES One action one way: transcripts only through `hostadapter.ReadTranscript` (draft-b N2's read check stays 0, control `transcript.go` > 0); one grouping (`groups`) for the wait view; one label rule (`capture.go::label`) for waits; one share rule (`tenths`).
- RULES Continuity: `Row.Prev`, `Captured.Waits`, `Captured.Heard`, `Captured.Untimed` and their page readers land in one commit; `Captured.Best`, `Account.Best`, `keepBest`, `Stage.Cost` go together (Q3 (a)), so `go-dead` (`forge/ci-jobs.json` row `go-dead`) finds no orphan.
- RULES Measurement and money: test lines 1-6 each fail without their change (red-before).
- 1b N4 "inline CSS and script, no external load": no off-page `src=`/`href=`, no `<script` added. Check: Grep `<script` over `page.go` = 0 (control `<style` = 1).
- F7 money place: unchanged; `TestPagePlace` stays.
- RULES Changing the factory: the builder's report walks Measurement and money, Text shown to a person, Writing factory code, Universality, One action one way, Continuity.

**Direction of error** (Read.Humans and ToolAt move from label inputs to shown figures):
- Active time: a request's interval starts at the latest record of its file strictly before it. A missed record (unread line, unparsable time, an id-less call) only makes the bound earlier: longer, never shorter, by at most `active_gap_s`; each figure carries `unknown: <n> records with no time` or the unit's line.
- Untimed count k counts entries, not records: a record both an untimed request and an untimed call counts twice (over); id-less calls share key "" in `ToolAt`, so that key counts as one untimed record whatever its time and its time bounds nothing (under in number, never absent).
- Wait: a gap ends at a person message and starts at the latest record strictly before it. A missed record lengthens it by at most `human_wait_cap_s`, with the same word. Tool results are no record (Q1 (a); `transcript.go::add`), so a person message sent during a tool run starts its wait at the tool call: the run counts as waiting, up to the cap (over). A person record read as the harness's (`Form.marked`) drops a wait (under) and lengthens a request interval; a harness record read as a person's adds a wait. Neither changes tokens or money.
- Attribution of a wait: the capture's own label at the gap's start (Q2 (a)); its errors are the label's (`no ticket`, REACH-FORWARD tail), never a new guess. A launch's untimed request keeps its request, stage unknown (item 5 (b)).
- Adversarial inputs, each a test row or named: records out of file order and `+02:00` offsets (sorted by parsed time, R5: TestPageTime); a gap of 10^6 s (capped, the `min` of line 1's 1801); a copied person message in a resumed file (once: line 6); an untimed person message (line 5); records at one instant never bound each other (strictly before; small choices).

**project differs:** the person split, record time and tool rows -> the harness profile's form rows; a row absent -> the named unit. Caps -> `dashboard.yaml` `limits` (`active_gap_s`, `human_wait_cap_s`). Label language -> `doc_language`. Tabs, palette, cards, donut, view ids -> n/a -- package-internal.
**free agent:** no -- a free agent measures neither its active time nor the person's wait; 0 model tokens and no agent step: the page reads transcripts after the fact. The free request is the only road served.
**A harness no package file names (W-662LOQ):** works -- N4b reads only the form rows an assembled profile carries; a missing row reads as the named unit, an unparsable time `unknown`; nothing branches on a harness name.

## 2. Node N4b PAGE FINISH (C4-6; after N4 and N5's fix round, on `w/dash-int`)

owns: `factory/tools/dashboard/capture.go`, `capture_test.go`, `factory/tools/dashboard/page.go`, `page_test.go`, `factory/data/dashboard.yaml` (labels only; no new `rows` id, no new key), `forge/mechanisms.json` (row `view:human_wait`: `protects` and `cost` texts only), `factory/tools/journal/journal.go` (`Account.Best`, `keepBest`, `Stage.Cost`, the `math/big` import and the two doc clauses), `journal_test.go` (the `TestAccounting` Best clause). Not owned: `host_adapter/transcript.go`, `price.go`, `cmd.go`. Serial: `page.go` after N5's fix round (section 6). estimate: product about 250 nonblank lines (capture +90, page +160, journal -15, labels +25), tests about 170, `estimate, not verified`.

Delivers:
1. RECORD TIMES AND WAIT (F4, R6; 1b TIME).
- (a) Capture hands each row `Prev`: the time text of the latest record of the same file strictly before the row's own time, by parsed time ("" when none). Records (Q1 (a)): every model request of the file (counted or skipped as copied), each `Read.Humans` time and each `Read.ToolAt` time except key "" (Direction of error).
- (b) Capture hands `Untimed`, file -> k: its requests and `Humans` whose time does not parse, its `ToolAt` entries whose time does not parse, and 1 for a key "" entry. Fixture of a lone untimed call: `call`'s shape (capture_test.go: usage-less) with `timestamp` removed; `model`'s record is also a request and counts twice.
- (c) `timelines` takes a row's interval as `[at - min(at - Prev, active_gap_s), at]`; Prev "" adds nothing; the union over a group stays (F3 ruling). The active cell names `unknown: <k> records with no time`, k = the `Untimed` of the group's rows' files less the group's own untimed rows (named by the existing `untimed` word).
- (d) Capture hands, from caller main files only (`callerUnit`): `Waits`, each {Request, Session, File, From, To}: for each person message that parses and has a record strictly before it in its file, From is that record, Request the label `lab` gives at From ("" = `no ticket`). A person message whose time text already stood as a person message in an earlier-read file is a copy, not counted (the DEDUPE tie rule). And `Heard`, each {Session, File}: a caller main read whole (`Unread` 0) whose form names the split. A form lacking the split (`Form.AbsentPerson`) yields no wait and no heard; its existing unit marks the wait sums; its person-message times still serve as records in (a).
- (e) The page caps each wait at `human_wait_cap_s` and shows the view `human_wait` as a by-ticket table (ticket line, request sub-lines, `no ticket`, `unknown`; byTicket's line and order loop extracted and shared, never copied): Waits (count), Waiting time (sum, `dur`), Complete. Its members, built for this view only: each wait (key: `b.request(Request)`), each heard file and each `Unmeasured` whose Agent is `caller` (both keyed as a caller unit: `ticketKeys` with Request "", i.e. `Started` + `no ticket`); `member` and `group` gain the two kinds, joined by `with`. For a group: k = the `Untimed` of the distinct files of its waits and heard files. Cells: no wait and no heard file (units alone) -> both cells `unknown: <line>` (`partly` with no figure; the one units-alone form here: the view has no tokens column to carry the line); else `partly(<figure>, g, untimed_records(k) when k > 0)`. Complete: `complete` only with no unit line and k = 0 (and a member); else `incomplete`. A group with no member reads `none`. The summary row `Waiting` is the whole's Waiting cell. The note keeps `wait_note` with the cap; `wait_why` goes.
2. BEST (F12b; Q3 (a)). Dropped: `Captured.Best` and its assignment, `Account.Best`, its map in `Accounting`, `keepBest` (its only caller), `Stage.Cost` (the positional literal in `Accounting` loses it), the `math/big` imports of `journal.go` and `capture.go` (no other use: Grep in the trail), the Account doc's "with each session's best cost (`keepBest`)" and Stage's "harness cost". `validCost` and `event.Cost` stay: `safeStageSession` reads old lines' cost. An old line's harness cost is shown nowhere (the seam of money review t-10670LOQ F6): the page prices tokens only. The capture_test row "Best of a stage session rides on Captured" and `TestAccounting`'s Best clause go.
3. TARIFF WORD (Q1 of t-10682LOQ). `tariff(g)` reads `none` only for a group with no member; members and no rate-row date (units only, or rows none priced) -> `unknown`; a list absent -> `unmeasured: <why>` as today. A mixed group lists its dates.
4. VISUAL PARTS (F5, 1b N4; Q4 (a)):
- (a) Pill tabs Testing, Cost, Factory in that order, CSS-only (radio inputs and labels; Cost checked). The nav and the nine view sections sit in the Cost panel.
- (b) Testing and Factory panels each hold one line: `placeholder_testing` "Testing figures come in phase 2.", `placeholder_factory` "Factory figures come in phase 3.".
- (c) Summary cards at the head of the Cost panel: project spend (the summary's List price cell), one card per ticket (its by-ticket line's price, active time and Complete cells), tokens (Tokens cell), human wait (Waiting cell), reconciliation (the verdict cell). Every card text is that cell's string (one source).
- (d) A donut beside the token-composition table: inline SVG, five arcs, `pathLength` 100, each the kind's share of the known total. One share rule for the arcs and the hot share: `tenths(part, whole)` = `(part*2000/whole + 1) / 2`, printed `%d.%d` (round half up to one decimal); `hotShare` calls it in place of its truncation. Not drawn when a kind is unknown, a unit is in the group, or the total is 0.
- (e) The old dark palette (old map Q5: `#101216`, `#14171c`, `#2297F6`, `#2dd4a0`, `#FDB022`, `#F9303C`, `#C084FC`). Every text and background pair at least 4.5:1 (white on `#2297F6` is 3.08: not used), cards wrap at 390.
5. FOUND IN REACH (section 0 items 5, 6; the F1 class):
- (a) A file read with unread lines, or not read at all (`ReadTranscript` error or `Unmeasured`), is one `Unmeasured` of its chain kind, made where its label is known: a caller main request "" (`Started` keys it), a launch main the launch's request, a child its spawn's label. Why: `incomplete: <n> unread lines` or `unmeasured: <why>`; a child's prefixed `child <file base>: `. It marks every sum it belongs to, the wait sums for a caller main. It replaces the warning appends of `read` (the warnings view shows it once, from the units).
- (b) A spawn or request whose time does not parse: in a caller, its rows stay under `no ticket` with the warnings line `<session>: child <file base>: spawn time unknown: counted under no ticket`. In a launch, `stageAt` keeps `req` with stage "" (unknown): the rows stay on the launch's request, `launchKeys` gives a launched row with stage "" the `unknown` key (the launches table's `unknown` row), and one warnings line `<session>: stage unknown: <n> requests with no time` (or `<session>: child <file base>: spawn time unknown: stage unknown`).

test (`page_test.go` and `capture_test.go`; rows strongest first):
- test: world W (caller C, one file; `start` r-1 QA-1 `10:00:01`; person `10:00:00`; c1 `10:00:02`; person `10:30:02`; c2 `10:30:04`; person `11:00:05`; c3 `11:00:11`; c4 `11:02:11`; c5 `11:04:12`; `path_end` r-1 `11:04:13`; c6 `11:04:14` (tail); person `11:09:14`; `start` r-2 QA-2 `11:09:15`; c7 `11:09:16`; person `11:14:16`) -> waits QA-1 `3`, `1h5m0s` (1800 AT the cap, 1801 BEYOND -> 1800, the tail's 300 = 3900 s), QA-2 `1`, `5m0s`, page `1h10m0s` (4200 s), Complete `complete`. Active QA-1 `4m12s` (2 + 2 + 6 + 120 AT + 121 -> 120 + 2 = 252 s), QA-2 `2s` (from the person message). | 1b TIME, R6, F4, Q2 (a), battery limits. Under Q2 (b): `1h0m0s` and `10m0s`.
- test: the person split. A form lacking `human` (capture_test's person-split rows) -> wait cells `unknown: C: person split: not measured: profile names no human`, Complete `incomplete`; active time still measured. A caller file of requests only, complete form -> waits `0`, `0s`, `complete`; its first request adds 0 s. | 1b TIME, AR-27.
- test: tariff and units. World D (units only) -> `Tariff date | unknown`; the QA-2 card holds D's line; wait QA-2, r-00000002, `no ticket` and summary Waiting `unknown: D: session not found`. An empty journal -> `Tariff date | none`. Rows only of `m"1` (no rate row) -> `unknown`. No rate list -> `unmeasured: no rate list: absent` on tariff and spend card, donut drawn. | t-10682LOQ Q1, AR-28.
- test: an unread line. `pricedWorld(overlap)` with one non-JSON middle line in C (battery encoding: not UTF-8 and a BOM read the same, `decodeRecord`) -> QA-1's ticket and request lines, `caller`, and the by_model and by_day `unknown` rows carry `C: incomplete: 1 unread lines` with Complete `incomplete`; summary `not compared`; wait QA-1 `unknown: C: incomplete: 1 unread lines` (not read whole: no heard); the warnings view holds the line once. A form with no `usage` row -> the same marks with `C: unmeasured: no usage form: ` (was: complete). | 1b READ, AR-27, F7.
- test: untimed records. In C, a person message (`human` without `timestamp`) and a usage-less call (`call` without `timestamp`) -> QA-1 active `<figure> (unknown: 2 records with no time)`, its wait cells the same word, Complete `incomplete`. C = start r-1 `10:00:01`, c1 `10:00:02`, an untimed person message, c2 `10:05:00` -> QA-1 waits `0 (unknown: 1 records with no time)`, `0s (unknown: 1 records with no time)` (F3). A caller child whose spawn call has no time -> rows under `no ticket` plus `spawn time unknown: counted under no ticket`. A launched session L1x whose request has no time -> the row on r-00000001, the launches `unknown` row, `L1x: stage unknown: 1 requests with no time`. | battery broken input, F8.
- test: two files of one session. The overlap world with the child's prompt as its first user record at `10:00:02.500` -> QA-1 active `10s` (caller from `:00`; [00, 10]; the child's record bounds only its own file); no wait from a child (QA-1 waits `0`). A resumed copy repeating C's person messages -> the page's wait equal to C's alone. | 1b DEDUPE.
- test: `TestEveryViewMarksUnfound` worlds A-E also walk the cards (each card holding the unit carries its line) and the wait view. D's rows add `human_wait` `^QA-2 `, `^r-00000002 `, `^no ticket ` and summary `^Waiting `. A, B and C mark no wait row, by rule (a child or a launch holds no person): QA-1 reads `0`, `0s`, `complete`; the T1 per-view guard accepts the wait view unmarked in those three only. | AR-27, AR-28.
- test: on `pricedWorld(overlap)`, each card string equals its cell (spend `$0.00000075`, QA-1's price, active and Complete, tokens, waiting, `agree`). | Text shown to a person.
- test: the donut on `pricedWorld(overlap)`: arcs 6.7, 13.3, 20.0, 26.7, 33.3 (5, 10, 15, 20, 25 of 75, by `tenths`), centre `23.1%` (15 of 65 = 23.08, the table's own string). On `pageWorld` (a unit and `m"1`) no `<svg` in the view. | 1b N4, AR-27, F6.
- test: three tabs with Cost checked, the two placeholder lines, no `<script`, the CSP unchanged, no off-page `src=`/`href=`. | 1b N4.
- test: pins rewritten from 1b TIME and the rules above, not from the code. `TestPageViews`: `2m7s` -> `2m9s` in summary, by_ticket, by_agent_launch, by_day (2 + 3 + 4 + 120 = 129 s, R6); summary `unmeasured: the page holds no message times` -> `<td>Waiting</td><td>0s (unknown: D: session not found)</td>` (heard C, unit D); human_wait `unmeasured: ... of the person` -> `<td>QA-1</td><td>0</td><td>0s</td><td>complete</td>` and `<td>QA-2</td><td>unknown: D: session not found</td><td>unknown: D: session not found</td><td>incomplete</td>` (the note pin stays); the bad entry `Waiting</td><td>0` goes (the new summary cell contains it). `TestPageTime`: overlap `8s` -> `10s`; order QA-1 `2m1s` -> `2m3s (unknown: 1 records with no time)` (2 + 120 + 0.5 = 122.5 s, half away), summary `2m1s (unknown: 1 requests with no time)` -> `2m3s (unknown: 1 requests with no time)` (k = 1 - 1). `TestPageKnownSmallSum`: `23.0%` -> `23.1%`.
- test (Q3 (a)): the Best row and clause gone; Grep `\.Best\b|Best +map|keepBest|math/big` over `factory/tools/journal/journal.go` and `factory/tools/dashboard/capture.go` = 0, positive control `validCost` > 0.
- red-before: on base, W shows `unmeasured: the page holds no message times of the person`, QA-1 `8m2s`, QA-2 `2m0s`; D's tariff `none`; the unread-line world `complete`; no `records with no time`; no card, tab or `<svg`.
- edges: section 3.
- DoD: `cd factory && go test ./tools/dashboard/ ./tools/journal/`; `factory rows walk --pilot` exit 0; `python -B forge/tools/size_ratchet.py` green (9 `view:` items); draft-b N2's read check = 0 with its control; Grep `<script` over `page.go` = 0 (control `<style` 1); `gofmt -l` empty; Cyrillic 0 in touched files and the commit body. Two shots at widths 1160 and 390 read by the builder; the hand-back lists each CSS text and background pair with its WCAG ratio by the formula, each at least 4.5. One verification run in the hand-back; the RULES walk and AR-27, AR-28 named in the commit.
- project differs, free agent: section 1.

## 3. Edges and battery

| edge (brief) | handling | test line |
|---|---|---|
| a transcript with no person record | waits `0`, `0s` when read whole with the split; else the unit's line | 2 |
| a person record after the last request | a wait from the last record, labelled by it | 1 |
| a tool call with no time | `unknown: <n> records with no time` on active and wait cells; a spawn's -> a warnings line | 5 |
| two files of one session | each file its own timeline; a child's user record no wait; a copied person message once | 6 |
| a units-only page | tariff, counts, time, wait `unknown`; cards the same | 3, 7 |
| a page with no rates | `unmeasured: no rate list: <why>` on price, tariff, spend card; tokens and donut shown | 3 |
| every view's marker (AR-27, AR-28) kept | the walk covers cards and the wait view | 7 |

| battery row | here |
|---|---|
| magnitude: empty, one, very large | empty journal (tariff `none`), one unit (D), a gap of 10^6 s capped by line 1's `min` |
| nesting deeper than expected | a nested child's user records: records of its own file, never waits (item 1 (d), line 6) |
| encoding: not UTF-8, BOM, CRLF | not UTF-8 and a BOM line are unread lines (`decodeRecord`): line 4; CRLF is read (`readCappedLine` trims it): N1's row, no effect here |
| empty or absent input | no person record, no `human` row, no rate list, empty journal, a file not read: lines 2, 3, 4 |
| broken input | an unparsable time, a non-JSON line: lines 4, 5 |
| every limit AT and BEYOND | `human_wait_cap_s` 1800/1801 and `active_gap_s` 120/121: line 1 |
| a link in the path | not applicable: N4b opens no path; `folderState` in `Build` unchanged (`TestPageNotBuilt`) |
| a dropped character between redactor hits | not applicable: N4b shows no transcript text (times, counts, ticket ids escaped by `html/template`) |

## 4. Checks added or altered: owner and class

| check | owner | class |
|---|---|---|
| a request's active interval from the previous record of its file | data (code) | xref |
| a wait only from a caller main's person message, capped | data | presence |
| no split, not read whole, untimed record -> wait named, never `0s` | data | presence |
| a wait's ticket by the capture's label | data (the label's rule; Q2) | xref |
| tariff `unknown` vs `none` | data | presence |
| a file not read whole marks every sum of its unit | data | presence |
| an untimed launch row keeps its request, stage `unknown` | data | xref |
| a card equals its cell | data | xref |
| donut drawn only over a complete, non-zero total | data | presence |
| no script, no external load | data | safety (P13) |

## 5. Readers

Brief's siblings line quoted: `siblings: every reader of Captured, journal.Account, journal.Stage; every view of page.go` -- answered:
- `Captured`: `page.go` (changes: `timelines`, the wait view, `tariff`, cards); `capture_test.go` (changes: Best row out, rows of lines 4-6 in); `reconcile_test.go` (reads `Recon`: unchanged); `page_test.go` (changes). No reader outside the package (Grep below).
- `journal.Account`: `capture.go::Capture` only (Grep `journal\.Account\b|journal\.Accounting` over `factory`: capture.go 3 hits, nothing else); `journal_test.go::TestAccounting` (changes). `Best` loses its last reader with `Captured.Best`.
- `journal.Stage`: `capture.go` (units, `recon`, `notMeasured`, `verdict`: no `.Cost` read) and `page.go` via `Captured.Stages` (`Session`, `Request`, `Stage`, `DurationS`): unchanged. Grep `\.Cost\b` over `factory`: journal.go 209 and 340 read `event.Cost`, 601 builds the Stage; the rest are hostadapter `Result.Cost`/`Launch.Cost` and the free stub. `free/run.go` calls `journal.StageSession` (another name): unchanged.
- Views of `page.go`: `summary` (Waiting and Tariff rows change, cards), `by_ticket` (unchanged; its loop extracted, its cells feed the cards), `by_agent_launch` (launches `unknown` row may gain untimed launch rows), `by_model`, `by_day`, `top_tools` (unchanged; units already under `unknown`), `token_composition` (donut; hot share by `tenths`), `human_wait` (rebuilt), `warnings` (unread lines once, from the units; the spawn and stage lines). `Build`'s signature is unchanged, so `cmd.go::page`, N5 `serve` and N6 `page --end` are unchanged.
- `factory/data/dashboard.yaml`: `page.go::loadConfig` (labels only); `size_ratchet.py` VIEWS (reads `rows`: still 9); `rows/package.go` bindings; `test_budgets.py`; its mechanisms row: unchanged.
- `journal.go`: `Spend` -> `bestCounts` (unchanged; never called `keepBest`); `free status` via `Spend`: unchanged; `safeStageSession` -> `validCost` (unchanged).
- `forge/mechanisms.json` row `view:human_wait`: size_ratchet (six keys present), `test_budgets.py`, `dispatch.py` lists: unchanged.
- `host_adapter/transcript.go`: read, not changed; `Read.Humans` and `ToolAt` gain readers in capture only.

Grep (worktree, case-insensitive, `forge/specs`, `forge/archive`, `logs` left out; `dispatch.py::READER_ROOTS` less `RECORDS`), r1: `Captured|\.Best\b|human_wait|wait_why|sum_tariff|\.Humans\b|ToolAt|journal\.Stage|Stage\.Cost` -> 56 in 17 files:
- `factory/tools/dashboard`: capture.go 14, page.go 7, capture_test.go 1, page_test.go 2; `factory/data/dashboard.yaml` 5.
- `host_adapter` transcript.go 5 and transcript_test.go 4: N1's reader and rows, unchanged.
- `journal.go` 3, journal_test.go 1; `free/run.go` 2 (`journal.StageSession`, unchanged).
- `factory/craft` red-analysis.md 1, stand.md 1: the prose word "captured"; `forge/mechanisms.json` 5 (4 prose, 1 `view:human_wait`).
- Outside the roots or records: `forge/owner-words.yaml` 1, `forge/worklist.yaml` 2, `measure/free-path` 1, `measure/runs` 1.
Positive control: `page.go`, a known reader, 7 hits.
Blind spots:
- Transitive: `free status` -> `journal.Spend` -> `bestCounts` (unchanged); `keepBest` has one call (`Accounting`), dropped with it; `math/big` used only by `keepBest`/`Best` in both files.
- Built name: none new (no package, view row, subcommand or file).
- Pinned value: `2m7s|2m1s|8s<|holds no message times|Waiting</td><td>0|Tariff date|23\.0` -> page_test.go 11 lines + 23.0 (one assertion, two comments), dashboard.yaml 2, worklist.yaml 1 (a record). Each is rewritten in test line 11 or the labels.
- Short stem: `wait` is a common word and owes nothing.
- Prose out of scope: reviews and drafts are records.
- Base: `base is origin/main`: not measured (no shell).

## 6. Forks (questions, with a recommendation) and small choices closed

- **Q1 Which records bound a request's active interval.** (a) The brief's set (R6): model requests (counted or copied), person messages, tool calls; capture only. (b) Every record, tool results included: `Read.Times` in `host_adapter/transcript.go` (N1's file). Recommend (a).
- **Q2 Which ticket a person's wait belongs to.** (a) The label at the gap's start. (b) The label at the person message. (c) No ticket split. Recommend (a); test line 1 pins (a) and states (b)'s figures.
- **Q3 `Captured.Best` (F12b).** (a) Drop it with its producers (`Account.Best`, `keepBest`, `Stage.Cost`); the Lead strikes NM's clause "N2's harness-cost column reads `not recorded`". (b) A `launches` column "Harness cost". (c) Drop `Captured.Best` only. Recommend (a).
- **Q4 The visual parts (F5).** (a) Build all five (item 4). (b) Tabs, placeholders, palette only. (c) Drop all as a recorded cut. Recommend (a).
- New forks in r2: none (F1-F12 applied as shaped, F9 with the reasoned deviation in Revision r2).
- Lead's text edits that follow: Q1 (a) -> the 1b TIME line; Q3 (a) -> draft-b NM edges; F4's proposed node is this item 1.
- Lead's ruling 20.12.2026 (decided by the Lead, until the owner's word; each reversible): Q1 (a), Q2 (a), Q3 (a), Q4 (a), as recommended. Serial: N5's fix round (t-10689LOQ, the snapshot's off line) also writes `page.go`; N4b is cut after N5 lands on `w/dash-int`. Section 0 item 9 measured: `git -C /home/user/wt/dash-int status --porcelain` printed nothing (the read equals f037e145).

Small choices closed (no design weight):
- "Previous" is strictly before: records at the row's own time never bound it. "At or before" (F9's wording) cannot tell another record from the row's own, since `ToolAt` carries the request's own record time (overlap's c1 with `tuA` would bound itself to 0 s, against the 10s pin); a person message at a request's instant neither bounds it nor starts its wait from it.
- Heard needs a file read whole (F2 as shaped): a file with unread lines and no wait reads `unknown: <its line>`, never `0s`.
- The units-alone wait cell is `unknown: <line>` in both Waits and Waiting time (the view carries no tokens column).
- An empty wait group reads `none` (no caller session under the key).
- `tenths` rounds half up (error at most 0.05, the five arcs sum to 100.0); truncation would show 6.6 for 6.67 and 99.8 in all. The pin `23.0%` was a truncation of 23.08.
- A child's unread unit names its file base, so two children's lines never fold into one by `addOnce`.
- A copied person message is found by its exact time text (the DEDUPE tie); two sessions with a person message in one nanosecond: named, accepted.
- Tabs are CSS radios; panels are `div`s, so `section id=<view>` stays the test's anchor. The palette lives in the template CSS; labels in `dashboard.yaml`; no `tabs` key, no new row.
- New label keys: `untimed_records` "unknown: %d records with no time", `col_waits`, `col_waiting_time`, `placeholder_testing`, `placeholder_factory`, `tab_testing`, `tab_cost`, `tab_factory`, `card_spend`, `card_tokens`, `card_wait`, `card_same`; `wait_why` removed.

## 7. Trail

Read whole: the r1 and r2 briefs; reviews t-10659LOQ, t-10662LOQ, t-10682LOQ; plan verdict t-10694LOQ; draft-b; part A sections 0-3 and 8; 1b sections 1, 2, 4; `factory/RULES.md`; on the worktree `capture.go`, `page.go` (r1), `dashboard.yaml`, `cmd.go`.
Read in part: `page.go` 230-817 (r2: `groups`, keys, `partly`, `activeCell`, views, `hotShare`, `wait`, `warnings`, template); `transcript.go` 180-219, 255-394, 537-566 (`Read`, `Incomplete`, `AbsentPerson`, `readCappedLine`, `scan`, `decodeRecord`, `ReadTranscript`, `add`, `tools`, `Transcripts`); `journal.go` 200-269, 325-343, 545-609; `page_test.go` 1-242; `capture_test.go` 18-67; `price.go`; `rows/package.go`; `size_ratchet.py`; `forge/mechanisms.json`; the old map; `critic.md`; `dispatch.py`; `refs.py`.
Facts added by me (Grep on `/home/user/wt/dash-int`, read, not run):
- `big\.|"math/big"` over `journal.go` and `capture.go`: imports at capture.go 10 and journal.go 13; uses only `Captured.Best`, `keepBest`, `Account.Best` and its map (journal.go 214 is a comment).
- `Stage\{|keepBest|bestCounts|validCost` over `factory`: `keepBest` defined 336, called 605 only; `Stage{` literal only at journal.go 601; `validCost` read at 209 (positive control).
- `Best|\.Cost|keepBest` over the two test files: capture_test.go 219, journal_test.go 1029 only.
- `journal\.Stage\b|journal\.Account\b|journal\.Accounting|journal\.StageSession` over `factory`: capture.go 8, free/run.go 2 (StageSession).
- `view:human_wait` in the worktree's `forge/mechanisms.json`: 1 (absent on this checkout's main: control of shape).
- `forge/ci-jobs.json` row `go-dead`: `go_checks.py dead`, `local: false`.
- `readCappedLine` trims "\r\n"; `scan` counts non-UTF-8 and non-JSON lines unread; `ReadTranscript` returns `Unmeasured` for a form with no usage row; `read` turns both into a warning only.
- `stageAt` returns `labelled{}` for an unparsable time; `launchKeys` keys a row by its stage.
- `call` (capture_test.go) is usage-less with `timestamp` `00:00:00`; `model` carries usage and its tool_use in one record.
Computed by hand: test line 1 (252 s, 3900 s, 300 s, 4200 s); line 9 (5, 10, 15, 20, 25 of 75 -> 6.7, 13.3, 20.0, 26.7, 33.3; 15 of 65 -> 23.1); line 11 (129 s; [00, 10] = 10 s; 2 + 120 + 0.5 = 122.5 s -> 2m3s; QA-1 k = 1 - 0, summary k = 1 - 1); pageWorld + D wait trace (C's person message is its first record: no wait; heard C under r-1 and `no ticket`; D under r-2 and `no ticket`).
Not run (no shell): go tests, `wc -c`, `refs.py check`, git.
