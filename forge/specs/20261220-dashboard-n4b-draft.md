# Node N4b of the dashboard free cut: record times, the person's wait, Best, the tariff word, the visual parts (L-440AMX phase 1v, L-430PKP, C4-6)

Brief: dispatch t-10690LOQ (`scratchpad/t-10690LOQ.brief.md`). Base: spec 1b `forge/specs/20261213-dashboard-cost-capture-spec.md` (section 2 TIME, N4 Delivers), the free cut `forge/specs/20261219-dashboard-free-cut-draft.md` (part A) and `-draft-b.md` (part B: N4 as built, NM), reviews t-10659LOQ (F4, F5, F12b), t-10662LOQ (R6), t-10682LOQ (Q1). Code: branch `w/dash-int` at f037e145 (the ref file), read in its worktree `/home/user/wt/dash-int`.
designer: this file (t-10690LOQ). manifest-skip: carry L-430PKP -- skipped by the brief (a node of an accepted cut; its pieces are named by the reviews). manifest-skip: spec 1b part A cards (m1-m36) -- no pair is touched; the node changes code only.
Not in scope (brief non-goals): N5 serve, N6 end build, the story flow (W-656LOQ), money rules beyond the tariff word. Spec text edits that follow a fork ruling are the Lead's (named in section 6), not this node's.

## 0. Contradictions found in the brief and its carriers

1. The brief's `owns:` line is blank. Read as: the designer writes only the `handoff:` file; N4b's owns are drafted in section 2.
2. 1b TIME: "gap to the previous record of the same file". R6 and the brief narrow it: "record times (person messages, tool calls)". The transcript reader hands neither tool results nor other user-type records (`host_adapter/transcript.go::Read` holds `Requests`, `Humans`, `ToolAt` only). Fork Q1.
3. Draft-b NM edges say "N2's harness-cost column reads `not recorded` for new lines", while draft-b N4 Delivers lists no such column and the built page has none (F12b). `journal.Stage.Cost` and `journal.Account.Best` are also produced for the dashboard and read by nothing outside tests (Grep in section 5). Fork Q3.
4. `forge/mechanisms.json` row `view:human_wait` says "Idle gaps between model requests are shown apart from active time and named as idle". That has been stale since the F4 fix (the view reads `unmeasured`). N4b rewrites it.
5. 1b READ: an unread line makes "that session's sums and all above `incomplete: <n> unread lines`". Built: `capture.go::read` puts it on the warnings line only. No row, sum or `Complete` cell carries it, so a file with a torn middle line reads `complete`. This is the F1 class (AR-27, AR-28), found in this node's reach: fixed here (item 5).
6. `capture.go::spawnLabel` reads `ToolAt[id]`. A spawn call whose record has no time gives `lab("")`, an empty label, so the child's rows land under `no ticket` with no word anywhere. The accepted direction of error is toward `no ticket` (part A section 3), but it is never silent. Fixed here (item 5).
7. 1b N4 Delivers asks for "pill tabs, donut", while the built page's CSP is `default-src 'none'; style-src 'unsafe-inline'`, which allows no script. So the tabs are CSS-only and the donut is inline SVG. N5 adds its own nonce script (1b N5): the tabs must not depend on it.
8. Success 9 asks for a look "beside the old snapshots". Review t-10659LOQ could not find them. The look is judged against the old map's palette list (`forge/specs/recon/20261213-t-10248AMX-old-dashboard-map.md`, Q5) only.
9. The brief asks for `git show w/dash-int:<path>`. This role has no shell, so the files were read in the worktree whose HEAD is `ref: refs/heads/w/dash-int`. Any uncommitted change there was not measured (`estimate, not verified`). The Lead can check with `git -C /home/user/wt/dash-int status --porcelain`.

## 1. Frame

**Goal.** Close the four pieces the reviews named on the built page (N4), on the same capture and the same grouping road, with no new view row, subcommand or file. Also fix two defects of the same class found in the node's reach (section 0 items 5, 6).

**Variety walk** (frame section 1):
- axes 1, 2, 3, 4, 5, 7, 9, 12, 13: variety: none -- no command, surface, test root, readiness, source, stand, stop or onboarding value is read.
- axis 6: held by key -- the page stays a view for a person in `dashboard.place`, never a project document.
- axis 8: held by table -- who spoke is the profile's form rows (`type`, `human`, `content`, `tool.result_type`, `not_person`/`person_origin`, read by `Form.AbsentPerson`). A form that lacks one -> `human wait: unmeasured: profile names no <row>`, never a guessed wait. A record's time is the form's `at` row; a time that does not parse is a named gap. Tool calls are the form's `tool` rows. Nothing reads a harness name.
- axis 8': variety: none -- the launched and the led free roads alike: waits come from caller main files on both roads; launch and child files never hold a person (their user-type records are the runner's or the parent's prompt).
- axis 10: held by key -- the new labels are `dashboard.yaml` `labels.en` rows read through `doc_language` as today. narrows: no non-English labels in v1 (the cut's ruling, part A axis 10; inherited, not new).
- axis 11: variety: none.

**Invariants touched** and the change check each demands (in the DoD):
- AR-27, AR-28, RULES "An unknown is never reported as a fact": a wait with no person split, an unfound caller, an unread line, an untimed record, a units-only tariff -> a named word, never `0`, `0s` or `none`. Check: test lines 1-7; the marker walk extended to the wait view and the cards.
- P18 (a) (request rows + `no ticket` = by agent = by session): unchanged. Waits are not tokens or money and never enter the three groupings. Check: `TestPageKnownSmallSum` stays `agree`.
- RULES Text shown to a person, "One packet ... does not contradict itself": every card is built from the same cell strings as its table line. Check: test line 8.
- RULES One action one way: transcripts only through `hostadapter.ReadTranscript` (the capture read check of draft-b N2 stays 0, positive control `transcript.go` > 0). One grouping (`groups`) for the wait view, no second matcher. One label rule (`capture.go::label`) for waits.
- RULES Continuity ("every field produced has a reader"): `Row.Prev`, `Captured.Waits`, `Captured.Untimed` and their page readers land in one commit. `Captured.Best` is dropped, or gets its reader, by Q3.
- RULES Measurement and money ("a measurer is code and gets a test"): test lines 1-6 each fail without their change (red-before).
- 1b N4 Delivers "inline CSS and script, no external load": no `src=`/`href=` off the page, no `<script` added. Check: the existing escape and href test, plus Grep `<script` over `page.go` = 0 (control `<style` = 1).
- F7 money place: unchanged. The cards hold money only inside `index.html`, and `TestPagePlace` stays.
- RULES Changing the factory: the builder's report walks Measurement and money, Text shown to a person, Writing factory code, Universality, One action one way, Continuity.

**Direction of error** (Read.Humans moves from a label input to a shown figure, so its error is now on the page):
- Active time: a request's interval starts at the latest record of its file before it. A record the read misses (an unread line, a time that does not parse, a tool call with no id) can only make that record earlier, so the interval is longer, never shorter, by at most `active_gap_s`. Every such figure carries `unknown: <n> records with no time` or the unread unit's line.
- Wait: a gap ends at a person message and starts at the latest record before it. A missed record lengthens it by at most `human_wait_cap_s`, and the same word is shown. A person's record read as the harness's (`Form.marked`) drops one wait (under) and lengthens one request interval. A harness record read as a person's adds a wait. Neither changes tokens or money (`transcript.go::marked` doc).
- Attribution of a wait: by the capture's own label at the gap's start (Q2 (a)). Its errors are the label's: `no ticket` or the REACH-FORWARD tail, never a new guess.
- Adversarial inputs, each a test row or named: a person message at the same instant as a request (gap 0 -> wait 0s); records out of file order and `+02:00` offsets (sorted by parsed time, R5); a gap of 10^6 s (capped); a copied person message in a resumed file (counted once); an id-less tool call (its time is the record's, already a record).

**project differs:** the person split, the record time and tool rows -> the harness profile's form rows (shipped or assembled at the profile step); a row absent -> `unmeasured: profile names no <row>`. Caps -> `dashboard.yaml` `limits` (`active_gap_s`, `human_wait_cap_s`, the rows a project's word replaces, ruling K). Label language -> `doc_language` (English shown, said). Tabs, palette, cards, donut, view ids -> n/a -- package-internal.
**free agent:** no -- a free agent measures neither its own active time nor the person's wait. This adds 0 model tokens and no step to any agent: the page reads transcripts after the fact. The free request is the only road served.
**A harness no package file names (W-662LOQ):** works -- N4b reads only the form rows an assembled profile carries (`at`, `type`, `human`, `content`, `tool`, `not_person`/`person_origin`). A missing row reads `unmeasured`, a time that does not parse reads `unknown`, and nothing branches on a harness name.

## 2. Node N4b PAGE FINISH (C4-6; after N4, on `w/dash-int`)

owns: `factory/tools/dashboard/capture.go`, `capture_test.go`, `factory/tools/dashboard/page.go`, `page_test.go`, `factory/data/dashboard.yaml` (labels only; no new `rows` id, no new key), `forge/mechanisms.json` (row `view:human_wait`: `protects` and `cost` texts only). Under Q3 (a) also: `factory/tools/journal/journal.go` (`Account.Best`, `Stage.Cost` dropped; `keepBest` and `bestCosts` stay for `Spend`), `journal_test.go` (the `TestAccounting` clause). Not owned: `host_adapter/transcript.go` (only under Q1 (b)), `price.go`, `cmd.go`. Serial: `journal.go` with NM (whichever lands second rebases). estimate: product about 220 nonblank lines (capture +60, page +140, journal -6, labels +25), tests about 150, `estimate, not verified`.

Delivers:
1. RECORD TIMES AND WAIT (F4, R6; 1b TIME).
- (a) Capture hands each row `Prev`: the time text of the latest record of the same file strictly before the row's own time, by parsed time ("" when none). Records are Q1 (a): every model request record of the file (counted or skipped as copied history), each `Read.Humans` time and each `Read.ToolAt` time.
- (b) Capture hands `Untimed`, per file: its records of that set whose time does not parse.
- (c) The page's `timelines` takes a row's interval as `[at - min(at - Prev, active_gap_s), at]`, and Prev "" adds nothing. The union over a group stays (F3 ruling). The cell names `unknown: <k> records with no time`, where k is the untimed records of the group's files less the group's own untimed rows (the existing `untimed` count names those).
- (d) Capture hands `Waits`, read from caller main files only (`callerUnit`). For each person message that parses and has an earlier record in its file, the wait is {Request: the label `lab` gives at that earlier record's time ("" = `no ticket`), Session, From, To}. A person message whose time text already stood as a person message in an earlier-read file is a copy, not counted (the DEDUPE tie rule). A caller unit whose form lacks the person split (`Form.AbsentPerson`) yields no wait: its existing `person split: not measured: ...` unit marks the wait sums. Its person-message times still serve as record times in (a): a record is a record whoever wrote it.
- (e) The page caps each wait at `human_wait_cap_s` and shows the view `human_wait` as a by-ticket table (ticket line, request sub-lines, `no ticket`, `unknown`): Waits (count), Waiting time (sum, `dur`), Complete. Grouping goes through `groups` and `ticketKeys`: a wait is keyed by its Request. A unit marks a wait group only when its agent is `caller`, because a launch or child file holds no person. Every cell follows `partly`: `<figure> (unknown: <line>)`, and a group of units alone reads `unknown`. The summary row `Waiting` is the whole's cell. The note keeps `wait_note` with the cap. `wait_why` and the stale view title text go.
2. BEST (F12b). Drafted on Q3 (a): `Captured.Best` and its assignment are dropped, along with `Account.Best` and `Stage.Cost` in `journal.Accounting`. `keepBest` stays (`Spend` reads it). The capture_test row "Best of a stage session rides on Captured" and `TestAccounting`'s Best clause go. Under (b) the field stays and `launches` gains a column instead (section 6).
3. TARIFF WORD (Q1 of t-10682LOQ). `tariff(g)` reads `none` only for a group with no member at all. A group with members and no rate-row date (units only, or rows none of which was priced) reads `unknown`. With a list absent it reads `unmeasured: <why>` as today. A mixed group lists its dates (the builder's call, judged fit).
4. VISUAL PARTS (F5, 1b N4 Delivers; drafted on Q4 (a)):
- (a) Pill tabs Testing, Cost, Factory in that order, CSS-only (radio inputs and labels; Cost checked). The nav and the nine view sections sit in the Cost panel.
- (b) The Testing and Factory panels each hold one line, `placeholder_testing` "Testing figures come in phase 2." and `placeholder_factory` "Factory figures come in phase 3.".
- (c) Summary cards at the head of the Cost panel: project spend (the summary's List price cell), one card per ticket (its by-ticket ticket line's price, active time and Complete cells), tokens (the summary's Tokens cell), human wait (the summary's Waiting cell), reconciliation (the summary's verdict cell). Every card text is the same string as that cell (one source).
- (d) A donut beside the token-composition table: inline SVG, five arcs with `pathLength` 100, each the kind's share of the known total to one decimal, with the hot-cache share string at its centre. It is not drawn when a kind is unknown, when a unit is in the group, or when the total is 0; the table's words stand alone then.
- (e) The old dark palette (old map Q5: `#101216`, `#14171c`, `#2297F6`, `#2dd4a0`, `#FDB022`, `#F9303C`, `#C084FC`). Every text and background pair is at least 4.5:1 (old acceptance), and cards wrap at 390.
5. FOUND IN REACH (section 0 items 5, 6; the F1 class):
- (a) A file read with unread lines is one `Unmeasured` of its chain kind: a caller main gets request "" (so `Started` keys it), a launch main gets the launch's request, a child gets its spawn's label. Its why is `incomplete: <n> unread lines`, so it marks every sum it belongs to, the wait sums included for a caller main. The warnings line keeps its line.
- (b) A spawn whose call has no time puts the line `<session>: child <file base>: spawn time unknown: counted under no ticket` on the warnings line. Its rows stay under `no ticket` (the accepted direction), never silent.

test (`page_test.go` and `capture_test.go`; rows strongest first):
- test: world W (caller C, one file; `start` r-1 QA-1 at `10:00:01`; person `10:00:00`; c1 `10:00:02`; person `10:30:02`; c2 `10:30:04`; person `11:00:05`; c3 `11:00:11`; c4 `11:02:11`; c5 `11:04:12`; `path_end` r-1 `11:04:13`; c6 `11:04:14` (tail); person `11:09:14`; `start` r-2 QA-2 `11:09:15`; c7 `11:09:16`; person `11:14:16`, after the last request) -> wait QA-1 `1h5m0s` (gaps 1800 AT the cap -> 1800, 1801 BEYOND -> 1800, the tail's 300), QA-2 `5m0s` (the person record after the last request), page `1h10m0s`. Active time QA-1 `4m12s` (2 + 2 + 6 + 120 AT + 121 BEYOND -> 120 + 2), QA-2 `2s` (from the person message, not the previous request). | 1b TIME, R6, F4, Q2 (a), battery limits. Under Q2 (b) the person `11:09:14` goes to QA-2: `1h0m0s` and `10m0s`.
- test: the person split. A form lacking `human` (built as capture_test's person-split rows) gives wait cells `unknown: C: person split: not measured: profile names no human` and Complete `incomplete`; active time is still measured. A caller file of requests only with a complete form gives wait `0s` with no marker, and its first request adds 0 s. | 1b TIME ("a form with no human flag -> unmeasured"), AR-27.
- test: tariff and units. World D (units only) -> `Tariff date | unknown`; the QA-2 card reads `unknown` with D's line; wait QA-2 `unknown: D: session not found`. A work root with an empty journal -> `Tariff date | none`. Rows of a model with no rate row (only `m"1`) -> `unknown`. No rate list -> `unmeasured: no rate list: absent` on the tariff row and the spend card, and the donut drawn (tokens known). | t-10682LOQ Q1, AR-28.
- test: an unread line. A caller main file with one non-JSON middle line (the one-row form of the battery's encoding rows: not UTF-8 and a BOM read the same way, `transcript.go::decodeRecord`) -> QA-1's request, ticket, `caller`, model and day rows `incomplete` with `incomplete: 1 unread lines`, the summary `not compared`, the wait of QA-1 marked. | 1b READ, AR-27.
- test: untimed records. In C, a person message and a tool call with no `timestamp` -> QA-1 active `<figure> (unknown: 2 records with no time)`, its wait cell the same word. A child whose spawn call has no time -> its rows under `no ticket`, plus the warnings line `spawn time unknown`. | battery broken input, brief edge "a tool call with no time".
- test: two files of one session. The overlap world with the child's prompt as its first user record at `10:00:02.500` -> QA-1 active `10s` (caller from its person message at `:00`; the child's record bounds only its own file); the child's user record is no wait (QA-1 wait `0s`). A resumed copy repeating C's person messages -> the page's wait equal to C's alone. | brief edge, 1b DEDUPE.
- test: `TestEveryViewMarksUnfound` worlds A-E also walk the cards (each card holding the unit carries its line) and the wait view. In the wait view, D marks QA-2, r-00000002, `no ticket` and the summary's Waiting. A, B and C mark no wait row, by rule (a child or a launch holds no person). The T1 per-view guard accepts the wait view unmarked only in those three. | AR-27, AR-28, brief edge "every view's marker kept".
- test: on `pricedWorld(overlap)`, each card string equals its cell (spend `$0.00000075`, QA-1's price, active and Complete, tokens, waiting, `agree`). | RULES Text shown to a person.
- test: the donut on `pricedWorld(overlap)`: five arcs of 6.7, 13.3, 20.0, 26.7, 33.3 (in 5, out 10, cache_read 15, writes 20 and 25, of 75) and centre `23.0%`, the table's own string. On `pageWorld` (a unit and `m"1`) no `<svg` appears in the view. | 1b N4 Delivers, AR-27.
- test: the page has three tabs with Cost checked, the two placeholder lines, no `<script`, the CSP unchanged, and no `src=`/`href=` off the page (the existing check). | 1b N4 Delivers.
- test: pins rewritten from 1b TIME, not from the code. `TestPageViews`: `2m7s` -> `2m9s` (+2 s from the person message at `10:00:00`, R6's hand count). Its bad-list entry `Waiting</td><td>0` gives way to the expected `0s (unknown: D: session not found)`. `TestPageTime`: overlap `8s` -> `10s`, order `2m1s` -> `2m3s` (122.5 s, rounded half away) with `unknown: 1 records with no time`.
- test (Q3 (a)): the Best row and clause gone; Grep `\.Best\b|Best +map` over `factory/tools` = 0, positive control `keepBest` > 0.
- red-before: on base, W shows `unmeasured: the page holds no message times of the person`, QA-1 `8m2s`, QA-2 `2m0s`. D's tariff reads `none`. The unread-line world reads `complete`. No `records with no time` appears. No card, tab or `<svg`.
- edges: section 3.
- DoD: `cd factory && go test ./tools/dashboard/ ./tools/journal/`; `factory rows walk --pilot` exit 0; `python -B forge/tools/size_ratchet.py` green (9 `view:` items, unchanged); the capture read check of draft-b N2 = 0 with its control; Grep `<script` over `page.go` = 0 (control `<style` 1); `gofmt -l` empty; Cyrillic 0 in touched files and the commit body. Two shots at widths 1160 and 390 read by the builder. The hand-back lists each CSS text and background pair with its WCAG ratio, computed by the formula, each at least 4.5. One verification run in the hand-back; the RULES walk and the invariants named in the commit (AR-27, AR-28).
- project differs, free agent: section 1.

## 3. Edges and battery

| edge (brief) | handling | test line |
|---|---|---|
| a transcript with no person record | wait `0s` known when the form names the split and the file read whole; else unmeasured or incomplete | 2 |
| a person record after the last request | a wait from the last record, labelled by it | 1 |
| a tool call with no time | `unknown: <n> records with no time` on the active and wait cells; a spawn's -> the warnings line | 5 |
| two files of one session | each file its own timeline; a child's user record no wait; a copied person message once | 6 |
| a units-only page | tariff, counts, time, wait `unknown`; cards the same | 3, 7 |
| a page with no rates | `unmeasured: no rate list: <why>` on price, tariff, spend card; tokens and donut shown | 3 |
| every view's marker (AR-27, AR-28) kept | the walk covers cards and the wait view | 7 |

| battery row | here |
|---|---|
| magnitude: empty, one, very large | empty journal (tariff `none`), one unit (D), a gap of 10^6 s capped by the same `min` as line 1's 1801 |
| nesting deeper than expected | a nested child's user records: records of its own file, never waits (rule of 1 (d), line 6) |
| encoding: not UTF-8, BOM, CRLF | each is an unread line in `transcript.go` (N1's rows); here its effect: the unit of line 4 |
| empty or absent input | no person record, no `human` row, no rate list, empty journal: lines 2, 3 |
| broken input | a time that does not parse, a non-JSON line: lines 4, 5 |
| every limit AT and BEYOND | `human_wait_cap_s` 1800/1801 and `active_gap_s` 120/121: line 1 |
| a link in the path | not applicable: N4b opens no path; `folderState` in `Build` unchanged (`TestPageNotBuilt`) |
| a dropped character between redactor hits | not applicable: N4b shows no text of a transcript or a value (times only; ticket ids as stored, escaped by `html/template`) |

## 4. Checks added or altered: owner and class

| check | owner | class |
|---|---|---|
| a request's active interval from the previous record of its file | data (code) | xref |
| a wait only from a caller main's person message, capped | data | presence |
| no person split -> wait unmeasured; untimed record named | data | presence |
| a wait's ticket by the capture's label | data (rule: the label's; Q2) | xref |
| tariff `unknown` vs `none` | data | presence |
| unread lines mark every sum of their file's unit | data | presence |
| a card equals its cell | data | xref |
| donut drawn only over a complete, non-zero total | data | presence |
| no script, no external load | data | safety (P13) |

## 5. Readers

Brief's siblings line quoted: `siblings: every reader of Captured; every view of page.go` -- answered:
- `Captured` (capture.go): `page.go` (changes here: `timelines`, `wait`, `tariff`, cards); `capture_test.go` (changes: the Best row out, rows of lines 4-6 in); `reconcile_test.go` (reads `Recon`: unchanged); `page_test.go` (changes). No reader outside the package (Grep below).
- Views of `page.go`: `summary` (Waiting and Tariff rows change, cards added), `by_ticket` (unchanged; its cells feed the cards), `by_agent_launch` (unchanged; under Q3 (b) a column), `by_model`, `by_day`, `top_tools` (unchanged), `token_composition` (donut added), `human_wait` (rebuilt), `warnings` (the unread and spawn lines). `Build`'s signature is unchanged, so `cmd.go::page`, N5 `serve` and N6 `page --end` are unchanged.
- `factory/data/dashboard.yaml`: `page.go::loadConfig` (labels only: unchanged struct); `size_ratchet.py` VIEWS (reads `rows`: unchanged, still 9); `rows/package.go` bindings (presence: unchanged); `test_budgets.py` (its own fixtures: unchanged); its mechanisms row (unchanged text holds).
- `journal.go` (Q3 (a)): `capture.go` (changes); `journal_test.go::TestAccounting` (changes); `Spend`, `free status` (`keepBest` unchanged); `free/run.go` (`StageSession`: unchanged); NM (shares the file: serial).
- `forge/mechanisms.json` row `view:human_wait`: size_ratchet (six keys present: unchanged), `test_budgets.py`, `dispatch.py` lists: unchanged.
- `host_adapter/transcript.go`: read, not changed (Q1 (a)); `Read.Humans` and `ToolAt` gain a reader in capture only.

Grep (worktree `/home/user/wt/dash-int`, case-insensitive, `forge/specs`, `forge/archive`, `logs` left out; `dispatch.py::READER_ROOTS` less `RECORDS`): `Captured|\.Best\b|human_wait|wait_why|sum_tariff|\.Humans\b|ToolAt|journal\.Stage|Stage\.Cost` -> 56 in 17 files. Each hit is answered:
- `factory/tools/dashboard`: capture.go 14, page.go 7, capture_test.go 1, page_test.go 2.
- `factory/data/dashboard.yaml` 5.
- `host_adapter` transcript.go 5 and transcript_test.go 4: N1's own reader and rows, unchanged.
- `journal.go` 3 and journal_test.go 1.
- `free/run.go` 2: `journal.StageSession`, another name, unchanged.
- `factory/craft` red-analysis.md 1 and stand.md 1: the prose word "captured".
- `forge/mechanisms.json` 5: 4 prose "captured", 1 `view:human_wait`.
- Outside the roots or records: `forge/owner-words.yaml` 1, `forge/worklist.yaml` 2, `measure/free-path` 1, `measure/runs` 1.
Positive control: the same search hits `page.go`, a known reader, 7 times.
Blind spots:
- Transitive: `free status` -> `journal.Spend` -> `keepBest` (unchanged).
- Built name: none new (no package, view row, subcommand or file).
- Pinned value: `2m7s|2m1s|8s<|holds no message times|Waiting</td><td>0|Tariff date` -> page_test.go 11, dashboard.yaml 2, worklist.yaml 1 (a record). Each is rewritten in test line 11 or in the labels.
- Short stem: `wait` is a common word and owes nothing.
- Prose out of scope: reviews and drafts are records.
- Base: `base is origin/main`: not measured (no shell).

## 6. Forks (questions, with a recommendation) and small choices closed

- **Q1 Which records bound a request's active interval.**
  - (a) The brief's set (R6): model request records (counted or copied), person messages, tool calls. Capture only, with no `host_adapter` change. A tool's run counts as active up to the cap. Then the Lead amends the TIME line of 1b ("previous record" -> "previous request, person message or tool call").
  - (b) 1b as written, every record, tool results included. This needs a `Read.Times` field in `host_adapter/transcript.go` (N1's file, owns widen, about 15 lines plus a row). A tool's run is then not active time.
  - Recommend (a): it is the brief's wording, and an agent waiting on its own tool is working, not idle. Section 2 is drafted on (a).
- **Q2 Which ticket a person's wait belongs to.**
  - (a) The label at the gap's start (the turn that waited), by `capture.go::label`.
  - (b) The label at the person message (the request it leads to; via REACH-BACK it is often the next request).
  - (c) No ticket split: the page total and per session only.
  - Recommend (a): the work was waiting on the person, and the label rule is the capture's own. Test line 1 pins (a) and states (b)'s figures.
- **Q3 `Captured.Best` (F12b).**
  - (a) Drop it, with `Account.Best` and `Stage.Cost`, the producers whose only reader it was (fix the class). Under it the Lead strikes NM's clause "N2's harness-cost column reads `not recorded`".
  - (b) Give it a reader: a `launches` column "Harness cost" (the journal's USD cost, labelled the harness's own figure; `not recorded` when absent; under NM always so). About 15 lines and one test row. It is a second money figure beside the list price, so RULES Measurement ("two records disagree: name the method behind each") binds it.
  - (c) Drop `Captured.Best` only and keep `Account.Best` for a later reader.
  - Recommend (a): Q2 (a) of the cut made the second sum a token comparison, draft-b dropped the column, and Q3 of the cut (NM) would empty it.
- **Q4 The visual parts (F5): build or drop each.**
  - (a) Build all five as item 4, about 90 of the 140 page lines: tabs, placeholders, cards, donut, palette.
  - (b) Build tabs, placeholders and palette (about 35 lines); drop the cards and the donut as repeats of the summary and the composition table.
  - (c) Drop all as a recorded cut; success 9's "old look" is then not met.
  - Recommend (a): the plan's goal is "one page of the old look", and success 9 judges it. The cards and the donut add no figure, only a second form of the same strings, pinned by test lines 8 and 9.
- Lead's text edits that follow: Q1 (a) -> the 1b TIME line; Q3 (a) -> draft-b NM edges; F4's proposed node is this item 1.
- Lead's ruling 20.12.2026 (decided by the Lead, until the owner's word; each reversible): Q1 (a), Q2 (a), Q3 (a), Q4 (a), as recommended. Serial: N5's fix round (t-10689LOQ, the snapshot's off line) also writes `page.go`; N4b is cut after N5 lands on `w/dash-int`. Section 0 item 9 measured: `git -C /home/user/wt/dash-int status --porcelain` printed nothing (the read equals f037e145).

Small choices closed (no design weight):
- "Previous" means strictly before: records at the row's own time (its streamed chunks) never bound it.
- A copied person message is found by its exact time text, as the DEDUPE tie keeps the earliest file. The risk of two sessions with a person message in the same nanosecond is named and accepted.
- Tabs are CSS radios. Tab panels are `div`s, so `section id=<view>` stays the test's anchor.
- The palette lives in the template CSS (package-internal look); the labels live in `dashboard.yaml`. No `tabs` key and no new row (size_ratchet counts `rows` only).
- The wait view reuses the by-ticket layout.
- The new label keys: `untimed_records` "unknown: %d records with no time", `col_waits`, `col_waiting_time`, `placeholder_testing`, `placeholder_factory`, `tab_testing`, `tab_cost`, `tab_factory`, `card_spend`, `card_tokens`, `card_wait`, `card_same`.

## 7. Trail

Read whole:
- the brief; reviews t-10659LOQ, t-10662LOQ, t-10682LOQ;
- draft-b; part A sections 0-3 and 8; 1b sections 1, 2, 4;
- `factory/RULES.md`;
- on the worktree: `capture.go`, `page.go`, `dashboard.yaml`, `cmd.go`.

Read in part:
- `price.go` (`Loaded`, `Load`, `Compute`, `Price`, `Total`, `Sum`);
- `transcript.go` (`Form`, `Read`, `AbsentPerson`, `ReadTranscript`, `add`, `tools`, `marked`);
- `journal.go` (`keepBest`, `Mark`, `Stage`, `Account`, `Accounting`);
- `page_test.go` (fixtures, `TestPageViews`, `TestPageKnownSmallSum`, `TestEveryViewMarksUnfound`, `TestPageTime`);
- `capture_test.go` (fixtures);
- `rows/package.go` (bindings);
- `size_ratchet.py` (VIEWS);
- `forge/mechanisms.json` view rows;
- the old map (Q1, Q2, Q5, unknowns);
- `critic.md` (the readers line); `dispatch.py` (READER_ROOTS, RECORDS);
- `refs.py` and `forge/refs.json` (what the DoD check judges).

Facts added by me (read, not run):
- the branch ref is f037e145;
- `Read` holds no tool-result or other record times;
- `Humans` keeps a time that does not parse as "", and `ToolAt` keeps it per id;
- `read` puts unread lines only on warnings;
- `spawnLabel` gives `lab("")` for an untimed call;
- `Account.Best` and `Stage.Cost` have no reader outside tests;
- the CSP allows no script;
- size_ratchet reads only `rows`;
- the L ids cited stand in `forge/worklist.yaml`; C4-6 and C4-13 have one heading each.

Computed by hand: test lines 1, 6, 9, 11.
Not run (no shell): go tests, `wc -c`, `refs.py check`, git.
