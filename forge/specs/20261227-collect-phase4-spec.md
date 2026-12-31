# Spec: collect skill, phase 4: the numbers of each request in the pack (27.12.2026)

designer: resubmission t-11154JHC (revision r1 after the plan review `forge/specs/reviews/20261227-collect-phase4-spec-review.md`; draft for Lead acceptance; no dispatch uses it before). Card of the work list: L-379JGZ.
Idea: `forge/specs/20261226-collect-skill-plan.md`, table of phases, row 4. Room reserved: `forge/specs/20261226-collect-skill-spec.md` (part A) section 2, "Room for phase 4 (R5a)"; brief R5a.
Owner's words that bind it (read in `forge/owner-words.yaml`): W-850CWD «Да, с ценой»; W-848CWD (collect data never gets into the project's repository); W-561AMX (money never gets into the project's repository); W-844CWD «Человек шлёт сам»; W-794CWD (little code).
Out: phase 3 (a critic's return on the story route, `w/story-flow`), phase 5 (the paid live run); no field of collect-pack/1 changes beyond the added section `requests`.
decomposable: P4A (factory: pack and counter) | P4B (forge: reader), owns disjoint; one branch, one pull request, one merge (F13, the Lead's direction), two builders in order, P4B's after P4A's commit: about 231 code and 224 test lines over Go and Python are past one dispatch (case: retro 01ef0c08, 255 lines); `estimate, not verified`.

## Revision r1

Full rewrite (section 1 changes). `<id> -> change -> section`:
- F1 -> `rates` is `rateList`; same class: `dashboard/factory_test.go` has `func rows`, so `rows` is imported as `freerows` -> 3 items 2, 4; 7; 9.
- F2 -> invalid lines and no request read: counter error, section left out -> 2.2; 3 item 2; E11.
- F3 -> amounts only of the form `[0-9]+(\.[0-9]+)?` (`fullmatch`), counts only `type(v) is int and v >= 0` -> 4 item 1; E14.
- F4 -> no gap list in the reader; `(known part)` on a sum over rows with gaps -> 3 otherwise; 4 item 3; 7.
- F5 -> keep list gains table, gap words, `unknown`; amounts skip the hider; a stage outside the table is `other` -> 2.1; 3 items 1, 2; E10.
- F6 -> route: a read plan first, the onboarding word only with no plan -> 2.1; 3 item 2; E9.
- F7 -> `price_incomplete` only with `Loaded.Why` empty -> 2.1; E3.
- F8 -> `stageRows`, `found`, `journal.ValidRequest`; `transcript.go::printedID` replaced too -> 3 items 1, 2, 8; 7.
- F9 -> `Requests` and `requestRow` -> 3 item 2.
- F10 -> (a) recounted; (b) section 1 table; (c) fixture on the test side; (d) `records:` unchanged -> 1; 3; 4 item 2; 9.
- F11 -> reader lines `go_checks.py`, `test_dispatch_paths.py`, `mechanisms.json`, K23 (Q5); `init` outside `commands()`, T3 new; base -> 3 item 6; T3; 7; Q5.
- F12 -> gap word `rates_uncorrected` (Q4, drafted under (a)) -> 2.1; 3 item 2; E3; Q4.
- F13 -> one branch, one merge, two builders in order -> header; 1.

Revision r2 (the Lead, after the re-review `reviews/20261227-collect-phase4-spec-rereview.md`): N1, N10 -> `FreeStagesIn` over the package root, an error leaves the section out -> 2.2; 3 items 1, 2, 9; owns; E12. N2 -> 2.1 gap words. N3 -> 4 item 1; E14. N4 -> 2.1 stages. N5 -> 2.1 route; E9. N6 -> 3 item 1; E10. N7 -> 3 estimate. N8 -> Q5; 7. N9 -> 7 seam.

## 1. Scope, invariants, variety

| card | gives | waits for |
|---|---|---|
| P4A | `dashboard.Requests`, the counter; the pack's section `requests`; up to two print lines; the fixture; part A rewritten in three places (2.4); `journal.ValidRequest` | nothing |
| P4B | `measure/tools/collect_rank.py` reads `requests` and prints a block REQUESTS | P4A's commit on the same branch |

**Contradictions of the brief, found by reading (designer's report).**
- C1. The dispatch says "the count of returns from collect/return". A `collect/return` file names no request (`collect.go::returnRow`: stage, group, problems, version, at). The same call `free/run.go::giveBack` writes, just before `collect.Return`, a `gate_return` row into the request's stage record, which the dashboard already counts (`factory.go::found`). This spec counts those rows: fork Q1.
- C2. `collect` cannot import `dashboard` (`blocks.go`, `factory.go` import `collect`). The counter lives in `dashboard` and reaches the pack through a function variable wired in `cmd/factory/main.go` (precedent `dashboard.Start = dashboard.StartEnd`).
- C3. Part A section 1 and brief R5 say the pack carries no money; W-850CWD lifts that for the price of requests; part A is rewritten (2.4) by P4A.

**Invariants touched, and the check each puts into a DoD**

| invariant | how kept | DoD check |
|---|---|---|
| W-848CWD, W-561AMX: no collect data and no money in the project's repository | the price goes only into the pack file under `collect/`, whose ignore file `*` is made before any write (`collect.go::create`, `ignore`); the print carries counts, never an amount | `TestCollectStaysOutOfGit` green unchanged; P4A T1: no amount in the print |
| W-850CWD: the price is in the pack | `price` of each row | P4A T2 |
| never a second pricing | the counter calls `Load`, `Capture`, `groups(…, ticketKeys)`, `total`, `Amount`, `stageRows`, `found` and `unread` of the dashboard itself; no rate, token or money arithmetic is written anew | P4A T2 row "same as the page" |
| AR-27: an unknown is never reported as none | every figure is its known part; `gaps` names what keeps it from being whole; a list that cannot be counted at all (journal unreadable, or invalid lines and no request read) leaves the section out (fork Q2); the reader marks a sum over rows with gaps `(known part)` | P4A T1, T2; P4B R1 |
| no project text in the pack | ids only of `journal.ValidRequest`'s form; route and stage words only of `free-stages.yaml`, else `other`; gap words only of the closed list; every string but the id, a decimal amount and a three-capital currency (3 item 1) through `g.clean`, whose keep list holds those words | P4A T1 |
| W-844CWD: the person sends | no network code; the print's last line unchanged | `TestPack` unchanged |
| one reader per fact (RULES One action) | `rows.FreeStages` for route and stage words, `journal.StageRows` through `Capture`, `Load` for rates, `journal.ValidRequest` for the id form | review |
| a producer and its readers in one commit (RULES Continuity) | P4A and P4B land on one branch in one merge (F13); the reader's tests read P4A's fixture | P4A T4, P4B R2 |

**Variety walk** (axes of the frame spec's section 1). Axes 1, 2, 3, 4, 5, 7, 11, 12, 13: not touched; no project code, tests, sources or stand read. Axis 6: the pack stays under `<work>/collect`, as in phase 1. Axis 8 (harness): transcripts come through `hostadapter.Transcripts` (every shipped profile); on a harness no package file names, or with no transcript here, the session is an `Unmeasured` row: route, stages, returns still come from the stage record, the price carries `unmeasured` (W-662LOQ: it works, partial and saying so). Axis 9: no question added. Axis 10: the words of the section are the factory's own English words.

**Owners of the checks** (class): id form, word form, keep list -- data, safety (P13); the section's field list and the reader's row form -- data, shape; whole or not (`gaps`) -- data, presence; whether to send a pack that shows prices -- the person, intent (W-844CWD, W-850CWD).

## 2. The section `requests`

### 2.1 Shape

A top-level list after `return`, one object per free request, in journal order. In the fixture `factory/tools/collect/testdata/pack.json` byte for byte (indent one space, as `encode` writes):

```json
 "requests": [
  {
   "request": "r-0123abcd",
   "route": "work_checked",
   "stages": [
    {
     "stage": "free_plan",
     "handed": 2,
     "seconds": 300,
     "open": 0
    },
    {
     "stage": "free_execute",
     "handed": 1,
     "seconds": 1200,
     "open": 0
    }
   ],
   "returns": 1,
   "price": [
    {
     "currency": "USD",
     "from": "0.4213",
     "to": "0.4213"
    }
   ],
   "gaps": []
  }
 ]
```

| field | meaning | when not known whole |
|---|---|---|
| `request` | the request's id, only of the factory's form (`journal.ValidRequest`: `r-` and 8 hex) | a row with another id is left out and counted on the print line (2.3) |
| `route` | the request's own flow word when a flow of the table bears it, a flow the table does not know `other` (since the flows of `free-stages.yaml`); with no flow, a read plan (`free/<id>/plan.json`): its route when a string in the first row's `runs_on` of `free-stages.yaml`; a string outside it `other`; no route string `unknown`; no plan read: for an onboarding request (start row `onboard: true`) the onboarding rows' `runs_on` word when exactly one, else `unknown` | `unknown`; `other` (a planner's word may hold project text: RULES Every choice has an otherwise) |
| `stages` | per stage in first hand-out order (`stageRows`): `handed`, `seconds` of the ended hand-outs (rounded), `open` those with no end | a stage id not in `free-stages.yaml` is `other`; record not read: `stage_record_unread` |
| `returns` | the `gate_return` and `check_return` rows of the stage record (Q1; the second kind came with a story's check, a return with nothing handed in), `len(b.found(sp).returns)` | record not read whole: the rows read, and the gap |
| `price` | per currency, the known part, decimals as `dashboard.Amount` writes them: `from` off-peak or 5-minute writes, `to` the other end (the page's range) | `[]` with gaps: nothing could be priced; never 0 |
| `gaps` | a closed list: `no_rates`, `rates_uncorrected`, `unmeasured`, `price_incomplete`, `stage_record_unread`, `stage_open`, `journal_partly_read` | `[]`: the row is whole |

The gap words, each from one source, never from parsing a text: `no_rates` -- `Loaded.Why` set (no list, or a broken row refusing the whole list, as the page); `rates_uncorrected` -- a row with a price when the person's correction could not be used (`Loaded.Notes` set, or the dashboard folder a link or not a folder: `rateList`'s `corrected` false; Q4); no folder is no correction, never a gap; `unmeasured` -- the request's group holds an unmeasured unit (an unfound session, no transcript here, a file not read whole, a child not found, launches of 1.0.0); `price_incomplete` -- a row's `Part.Why` when `Loaded.Why` is empty (the page's price cell); `stage_record_unread` -- `sp.Unreadable != nil || unread(sp)`; `stage_open` -- a stage with `open > 0`; `journal_partly_read` -- `Captured.Partial` (requests may be missing).

**No price can be counted** (the dispatch's otherwise): the row still carries its id, route, stages and returns, with `price: []` and its gap words; the pack never fails for it.

### 2.2 When the list itself cannot be counted (fork Q2, option a)

- No request journal: `requests: []` (a known none).
- Journal unreadable, the stage table unreadable, a counter error, or no counter wired: the section is left out, as in a phase 1 pack or a hand-made file; the print says why (2.3). The reader takes an absent section as "not counted", never as none.
- Invalid journal lines and no request read: the counter's error `journal lines unreadable and no request read`, the section left out (never `[]`); with requests read: `journal_partly_read` on each row.
- Archived requests are included: the archive is the person's view of the page.

### 2.3 The print

One line after `Packed: …`, before the `Left out:` lines, in one of three forms (cause through `g.shown`):

```
Requests: 3, with the route, stage times, returns and price of each; 1 of them not measured whole.
Requests: 3, with the route, stage times, returns and price of each; 1 of them not measured whole; 1 left out: an id the factory did not write.
Requests: not counted (<cause>).
```

The tail `; <k> of them not measured whole` stands only for `k > 0`. With the counter's note set: one more line, `Prices use the package's rates alone: the rate correction file of the dashboard could not be read.` No amount is printed.

### 2.4 Part A rewritten in three places (P4A applies them in `forge/specs/20261226-collect-skill-spec.md`, word for word)

- Section 1, the invariant row `W-561AMX: no money in the pack` becomes: `| W-561AMX, W-848CWD: no money and no collect data in the project's repository; the price of requests is in the pack (W-850CWD, phase 4) | the pack lies under collect/, kept out of git by the folder's own ignore file; the price is read from the dashboard's own counting (dashboard.Requests: Load of data/rates.yaml and <work>/dashboard/rates.yaml, Capture, total, Amount), never priced a second time; with no price countable the row says so in gaps, never 0 | CS1 T1; phase 4 P4A T1, T2 |`
- Section 1, line `Out:`: the word `prices` is replaced by `prices (phase 4: forge/specs/20261227-collect-phase4-spec.md)`.
- Section 2, paragraph `Room for phase 4 (R5a)` becomes: `**Phase 4 (R5a)**: the section requests, its fields and its print line stand in forge/specs/20261227-collect-phase4-spec.md section 2. Adding it changed no field above and keeps collect-pack/1.`

## 3. Card P4A: the counter and the section

owns: `factory/tools/collect/pack.go`, `factory/tools/collect/pack_test.go`, `factory/tools/collect/testdata/pack.json`, `factory/tools/dashboard/numbers.go` (new), `factory/tools/dashboard/numbers_test.go` (new), `factory/tools/dashboard/capture.go`, `factory/tools/dashboard/page.go`, `factory/tools/dashboard/factory.go`, `factory/tools/journal/journal.go`, `factory/tools/host_adapter/transcript.go`, `factory/cmd/factory/main.go`, `factory/cmd/factory/project_test.go`, `factory/tools/rows/free_stages.go`, `forge/specs/20261226-collect-skill-spec.md` (the three places of 2.4 only)
given: `factory/RULES.md`; this spec; part A sections 2, 3.4; `pack.go`, `hide.go`, `collect.go`, `capture.go`, `price.go`, `page.go`, `factory.go`, `testing.go` (`plan`), `rows/free_stages.go`, `journal.go`, `transcript.go`, `cmd/factory/main.go`, `project_test.go`
test target, from `factory/`: `go test ./tools/collect ./tools/dashboard ./tools/journal ./tools/host_adapter ./cmd/factory`
estimate: 174 nonblank code lines (`grep -c .`, comments included): `numbers.go` 75, `pack.go` +75, `capture.go` +4, `page.go` +3, `factory.go` +2, `main.go` +3, `journal.go` +3, `transcript.go` 1, `free_stages.go` +8 (item 9; `numbers.go` and `pack.go` lose their own openers) (`estimate, not verified`). The fixture's 28 lines are test data (read by tests alone): test side of forge/TESTING.md rule 5. The branch carries about 239 code lines; tests are written top-down to that; P4A writes at most 166 test lines with the fixture, P4B at most 65; when they do not fit, cut first T2's E9 onboarding row (a read plan covers it, F6), then E5 (E4 shows `unmeasured`), reported as not written.

1. `collect/pack.go`: types `RequestRow{Request, Route string; Stages []StageTime; Returns int; Price []Money; Gaps []string}`, `StageTime{Stage string; Handed int; Seconds int64; Open int}`, `Money{Currency, From, To string}` with the JSON names of 2.1; `packFile` gains `Requests *[]RequestRow `json:"requests,omitempty"`` last. The seven gap words stand here once, exported constants listed in `var RequestGaps`; `numbers.go` uses them. `var Requests func(local.Store) (rows []RequestRow, note string, err error)`: nil means not wired. `ownWords` also keeps the ids and `runs_on` words of `freerows.FreeStagesIn(s.Package)` (item 9; an error: without them, as for the pages index), `RequestGaps`, `unknown`. In `pack`, after `g.records()`: nil or an error -> the field stays nil, the print's third form (`no counter in this program` for nil); else per row: an id failing `journal.ValidRequest` is counted as left out and dropped; `Route`, `Stage` not matching `^[a-z][a-z0-9_]{0,39}$` and a gap word not in `RequestGaps` become `other`; a `Money` whose `Currency` fails `^[A-Z]{3}$` or whose `From` or `To` fails `^[0-9]+(\.[0-9]+)?$` is dropped, the row gets `price_incomplete` once; then `g.clean` over the row with `Request`, `Currency`, `From`, `To` set aside and put back (an id of `ValidRequest`'s form, a currency of the three-letter form and an amount of the decimal form hold no name, path or secret; the hider makes a currency `USD` `<project>` for a project folder `usd`, which would merge currencies, `0.2026` `0.<project>` and, for a project folder `12345`, `r-12345abc` `r-<project>abc`), so a nil list is `[]`; the list is set even when empty. The print lines of 2.3.
2. `dashboard/numbers.go` (imports `freerows "factory/tools/rows"`: the package has a test helper `func rows`):
   - `func Requests(s local.Store) ([]collect.RequestRow, string, error)`: `loaded, corrected := rateList(s)`; `b := &builder{s: s, loaded: loaded}`; `b.captured = Capture(s, loaded.Rates)`; `JournalErr` set -> return it; `Partial` with no span -> return the error `journal lines unreadable and no request read`; `b.cap = b.captured`; `b.index()`; `by := groups(b.members, b.ticketKeys)`; `table, err := freerows.FreeStagesIn(s.Package)` (item 9); an error -> return `free-stages.yaml: <cause>` (the section left out with its cause, 2.2; never every route `other`); per span in order `b.requestRow(sp, by[sp.Journal.ID], table, uncorrected)`, `uncorrected` = `!corrected || len(loaded.Notes) > 0`; the note of 2.3 when `uncorrected` and a rate list was read (`Loaded.Why` empty; with none there is no price the note could speak of).
   - `func (b *builder) requestRow(sp *Span, g group, table []freerows.FreeStage, uncorrected bool) collect.RequestRow`: `Route` by 2.1 (the request's flow first, then `b.plan(id)`; no plan read: `onboarding(sp)` and the onboarding rows' `runs_on`); `Stages` from `b.stageRows([]*Span{sp}, nil)`: `r.handed`, `r.time` rounded to seconds, `len(r.noEnd)`, a name no `table` id `other`; `Returns` `len(b.found(sp).returns)`; `t := b.total(g)`, one `Money` per currency of `t.Money`, sorted, `Amount(lo)`, `Amount(hi)`; the gap words of 2.1, each once, in their order.
3. `dashboard/capture.go`: `Captured` gains `JournalErr error` (set in the unreadable branch) and `Partial bool` (`len(acc.Invalid) > 0`); `shownPart` copies them.
4. `dashboard/page.go`: `func rateList(s local.Store) (l Loaded, corrected bool)` holds the one `Load(…"data", "rates.yaml"), …folder, "rates.yaml")` call; when `folderState(s)` errs it calls `Load(list, "")` (the list alone) and `corrected` is false. `Build` calls it after its own `folderState` refusal (no change of behaviour).
5. `dashboard/factory.go`: `func onboarding(sp *Span) bool`, the start-row test of `factoryTab`, which calls it.
6. `cmd/factory/main.go`: a new top-level `func init() { collect.Requests = dashboard.Requests }` (comment: dashboard imports collect), outside `commands()`, which `origin/w/story-flow` edits; an `init` so `run()` in tests is wired too; it starts nothing.
7. `testdata/pack.json`: the section of 2.1 after `return`. Part A's three places of 2.4.
8. `journal/journal.go`: `func ValidRequest(id string) bool { return validID(id, "r-") }`; `host_adapter/transcript.go`: `printedID` goes, `validSession` calls `journal.ValidRequest(id)` (same result; it already imports `journal`).
9. `rows/free_stages.go`: `func FreeStagesIn(pkg string) ([]FreeStage, error)`: `os.OpenRoot(pkg)`, `FreeStages(root)` (it reads `data/free-stages.yaml` under the package root, `rows.go`), the root closed; called by `pack.go` and `numbers.go`, the one opener (`free/brief.go::packageTable` is its analog, which `collect` and `dashboard` cannot import).

project differs:
- the harness: any, through the shipped profiles; one no package file names, or no transcript here: price `[]` or partial with `unmeasured`; route, stages, returns from the record (axis 8).
- currency and rates: `data/rates.yaml` and the person's `<work>/dashboard/rates.yaml`, the dashboard's road; each currency a `Money` of its own.
- version control: as part A (CS1): the ignore file under git, the page's step elsewhere.
- tickets and request texts: never read into the section.
- route and stage words: the factory's own (`free-stages.yaml`); a word outside is `other`.
- the limits (id form, word form, 40 characters, decimal form): `n/a -- package-internal`.

free agent: no worse: it would read the journal, transcripts and rate table by hand and price by a rule of its own; here the dashboard's rule does it. Outside a flow the same: `collect pack` needs no open request; no free request gives `requests: []`.

otherwise:

| choice | known cases | any other case |
|---|---|---|
| request id | `journal.ValidRequest` | left out, counted on the print line |
| route word | a flow of the table; with no flow, a read plan's word in the first row's `runs_on`; no plan, onboarding with one word | `other` (a flow or a word outside the list), `unknown` (no plan, no single onboarding word) |
| stage id | an id of `free-stages.yaml` | `other`, its numbers kept |
| gap source | the seven words of `RequestGaps` | none other exists (each one code path); the pack makes any other word `other`; the reader shows every word under its own name |
| amount text | `Amount`'s decimal form | the `Money` dropped, `price_incomplete` |
| rate list | read; absent; broken; correction unreadable or a link | price `[]` + `no_rates`, or the list alone + the note + `rates_uncorrected`; never refused |
| session | found and read | `unmeasured`, the known part kept |
| stage record | read; missing; torn; out of order | `stage_record_unread`; the rows read give the count of returns, and no stage time is given: with a line missing the end of a hand-out is not known (words of 30.12.2026, as the code does) |
| journal | absent; read; lines invalid with requests; lines invalid and none read; unreadable | `[]`; rows; `journal_partly_read`; section left out with its cause; section left out with its cause |
| counter | wired | left out, `Requests: not counted (no counter in this program).` |

## 4. Card P4B: the reader

owns: `measure/tools/collect_rank.py`, `measure/tests/test_collect_rank.py`
given: this spec sections 2 and 4; `collect_rank.py`; `test_collect_rank.py`; the fixture of P4A (on the same branch)
test target: `python -B -m pytest measure/tests/test_collect_rank.py -q`
estimate: 65 nonblank lines (`estimate, not verified`).

1. `KNOWN` takes `requests`. `read_pack` keeps `pack["requests"]`: `None` when absent or null, and when every row of a list that is not empty was refused (the note stands, the pack is counted as `not counted`, never as `none`); not a list -> one note `requests of <file>: not a list, not read` and `None`; a row of the right form is a dict with `request` of the form `r-` and 8 hex and `route`, both of `type(v) is str`; `stages` a list of dicts with `stage` a str and `handed`, `seconds`, `open` each passing `type(v) is int and 0 <= v < 2 ** 63` (`true`, a float, a negative and a count of `2 ** 63` or more fail: the writer's int64, so every sum prints; a bare `NaN` or `Infinity` never reaches a row: the file is not JSON, `parse_constant=int`); `returns` the same; `price` a list of dicts with `currency` of three capital letters and `from`, `to` str passing `re.fullmatch(r"[0-9]+(\.[0-9]+)?", v)` (`Amount`'s form; `$` would let a newline through), only then `decimal.Decimal` (`sNaN`, `NaN`, `Infinity`, `-1`, `1e5`, a JSON number fail); `gaps` a list of str; other rows -> `rows not read: <n> in <file> (requests)`.
2. Count: packs in name order (the name begins with its stamp); a row counts once by (joined project, `request`), the later pack's row replacing the earlier (an open request may have ended by then). A row with gaps is counted and marked not whole. `records:` of the head line keeps counting the five kinds alone.
3. Print, a block `REQUESTS` after `WORDS` (last of `BLOCKS`, so every other block keeps its place):

```
REQUESTS
  work_checked: 2 of 3 projects, 5 requests, 1 not whole; returns 3; price USD 1.2345 (known part); gaps: unmeasured 1
    - free_plan: 6 hand-outs, 1:02:03, 1 open
  not counted in 1 pack
```

   Routes by requests, most first, then by name; `--top` cuts routes; under each route its stages in first-seen order, sums of `handed`, `seconds` (`H:MM:SS`), `open`; price per currency the sum of `from`, and ` to ` the sum of `to` when they differ, then ` (known part)` when a counted row of the route has a gap; every gap word on the route's line with its count (`gaps: no_rates 1, unmeasured 2`), the reader holding no list of them; `not counted in <n> pack(s)` for packs with no section; no row and no such pack: `  none`. Every text through `shown`.

## 5. Edges, each with its invariant

| id | case | expected | keeps |
|---|---|---|---|
| E1 | the pack with prices in a git project with no ignore rule | `git status --porcelain -uall` names no collect path (part A E1 holds for the same file) | W-848CWD, W-561AMX |
| E2 | the print | counts only; no amount, no currency sign | W-561AMX |
| E3 | rates absent; a broken row; a correction file broken; a correction that is a link; the dashboard folder a link | `price: []`, `no_rates` alone; `no_rates` alone; the list alone, the note, `rates_uncorrected` on each priced row (three times) | never a guess, never a second pricing |
| E4 | a session with no transcript here; a harness no profile names | `unmeasured`, route, stages and returns kept | AR-27, W-662LOQ |
| E5 | a request with priced rows and one unmeasured child | the known part in `price`, `unmeasured` | the page's incomplete rule |
| E6 | two currencies | two `Money` entries, sorted, never added | price.go Total |
| E7 | stage record missing, torn, out of order; a stage still running | `stage_record_unread`; `stage_open` with `open` counted, `seconds` of the ended ones | AR-27 |
| E8 | three `gate_return` rows; none | `returns` 3; 0 | Q1 |
| E9 | plan route in the list; outside it (`acme_checkout`); a plan with no route; no plan.json; onboarding with a plan; onboarding with no plan | the word; `other`; `unknown`; `unknown`; the plan's word; the onboarding row's one word | no project text |
| E10 | a journal id `QA-7 secret`; a stage id with a path; a stage id of word form outside the table; a gap word with the user name; project folders named `work`, `plan`, `2026`, `12345` (id `r-12345abc`) | id: left out and counted; stage: `other`; `other`; `other`; `work_checked`, `free_plan`, `0.2026`, `r-12345abc` kept, and no planted value in the bytes | no project text, R7 |
| E11 | no journal; journal unreadable; one invalid line and a request; invalid lines only | `[]`; section absent + cause; `journal_partly_read` on each row; section absent + cause | AR-27 |
| E12 | counter not wired; counter error; stage table unreadable | section absent, the third print form | AR-27 |
| E13 | the same request in two packs of one folder, open then ended | counted once, the later row | R4 |
| E14 | a pack with no section; a section that is not a list; a bad row; `"from": 0.1`; `"from": "sNaN"`; `"handed": true`; `"seconds": 1.5` | `not counted in 1 pack`; one note; `rows not read: 1` for each of the last five; the ranking printed whole | report, not halt |

## 6. Tests (strongest first; `expected from:` this spec's edges and the words named)

P4A:
- T1 `TestPackRequests` (pack_test.go, the counter stubbed through `Requests`): E10, E12, E2, the print forms of 2.3: a bad id, a planted user name in the route, a stage with a path, an unknown gap word, a bad amount; project folders `work`, then `2026`, with `work_checked` and `0.2026` kept; bytes and print searched for each planted value, case ignored; nil and an error give no `"requests"` key and the third line; an empty list gives `"requests": []`. (W-848CWD, W-561AMX)
- T2 `TestRequestNumbers` (numbers_test.go, the capture test's world builders): E3 to E9, E11, one table, a row per class; "same as the page": on one store the row's `from`/`to` equal `Amount` of the page builder's `b.total(group)` for that request, shown in By ticket's price cell. (W-850CWD; never a second pricing)
- T3 `TestPackCarriesRequests`, a new function in project_test.go (`fixture`, `onboarded`, `freeStart`, `collect pack` through `run`; no existing function edited, `origin/w/story-flow` edits 20 lines there): the pack holds the started request's id and route word; proves item 6.
- T4 `TestPackShape`, unchanged code, the fixture of 2.1. Item 8: the existing journal and transcript tests stay green; no new row.

P4B:
- R1 `test_requests_ranked`: E13, E14, the block of section 4 item 3 with two projects, a pack with no section, two currencies, a gap row (`(known part)` and its gap count), a gap word no code names.
- R2 `test_reads_the_shipped_shape` updated: the fixture now gives `REQUESTS: 1` row, `records: 5` unchanged, and the block list ends with `REQUESTS`; `test_folder_and_call` counts 8 `  none`; `test_unknown_section_is_ignored` uses the name `later` in place of `requests`.

Battery rows. record-file: stage record absent, torn, out of order (E7); plan.json absent, not JSON, not an object (E9); rate list absent, broken, correction broken or a link (E3); large: no new limit. generic: zero requests (E11), one, two currencies (E6), one open (E7, E13). cli-args: no new flag.

## 7. Readers

| file | who else reads it, and the answer |
|---|---|
| `collect/pack.go` | `collect.go::Run` calls `pack`: unchanged; `pack_test.go`: changes in P4A (T1; `TestPack`'s line checks stand: the new line comes second, `File:` and the last line keep their places); `hide.go` (`newHider` takes `ownWords`): unchanged code, a longer keep list; `dashboard` (blocks.go, factory.go) imports `collect` for `Findings`/`Found`: unchanged; `cmd/factory/main.go`: wires `Requests` in P4A |
| `collect/testdata/pack.json` | `TestPackShape`: changes in P4A; `measure/tests/test_collect_rank.py::test_reads_the_shipped_shape`: changes in P4B |
| `dashboard/capture.go` (`Captured`) | `page.go`, `archive.go::shownPart` (copies the struct whole), `factory.go`, `testing.go`, `trends.go`, `capture_test.go`: unchanged, the two fields are read by `numbers.go` alone |
| `dashboard/page.go` (`rateList`) | `Build` alone: unchanged behaviour; `page_test.go`: unchanged |
| `dashboard/factory.go` (`onboarding`) | `factoryTab`: calls it, same result; `factory_test.go`: unchanged |
| `journal/journal.go` (`ValidRequest`) | every importer: unchanged (one added function); `collect/pack.go` and `host_adapter/transcript.go` call it in P4A |
| `host_adapter/transcript.go` (`printedID` gone) | `validSession` alone used it (Grep `printedID` over `factory/tools/host_adapter`: 2 hits, both in `transcript.go`); `transcript_test.go`: unchanged |
| `cmd/factory/main.go` | `project_test.go`: T3 in P4A; `forge/tools/go_checks.py` (deadcode roots at `./cmd/factory -test`): unchanged, the `init` keeps `dashboard.Requests` reachable; `forge/tests/test_dispatch_paths.py` (`go run ./cmd/factory pages_check`): unchanged, the `init` only assigns; `test_budgets.py`, `test_factory_build.py`, `test_rule_cuts.py`, `test_go_checks.py` write their own `main.go`: unchanged; `forge/factory-build.json` / `factory_build.py`: rebuilt by the Lead's usual road: unchanged |
| `measure/tools/collect_rank.py` | `test_collect_rank.py`: changes in P4B; nothing imports it; `forge/mechanisms.json` row `measure/tools/collect_rank.py` ("each record once"): holds, a request once by (project, request): unchanged; its "reaches the weekly reading as counts over projects": unchanged, the sums stay on the reader's screen (Q5), what the reading writes stays counts; `forge/calibration.md` K23 ("only counts and our own words go into this repository"): unchanged by the ruling (Q5) |
| `forge/specs/20261226-collect-skill-spec.md` | a record: the three places of 2.4 in P4A |
| the skill page `qa-collect` (`craft-pages.yaml`) | step 5 tells what is inside and every print line: it now names the requests line; a hand-made file has no `requests`, read as not counted: unchanged |
| `forge/mechanisms.json` row `factory/tools/collect` | "the one pack file of it, kept out of the project's git": still true: unchanged |

Blind spots. Transitive: `free` imports `collect` (unchanged API) and `dashboard`; `collect` and `dashboard` gain an import of `rows` (no cycle: `rows` imports `local` only, reproduced by the review). New names, Grep `^(func|var|const|type) (\([^)]*\) )?(rateList|onboarding|Requests|requestRow|RequestRow|StageTime|Money|RequestGaps|ValidRequest)\b` over `collect`, `dashboard`, `journal` `*.go`, tests included: no collision; positive control: it finds `dashboard/capture.go::Money` (a function; collect's type is qualified) and `journal/commands.go::Requests` (another package); `^func rows\(` finds `dashboard/factory_test.go` (hence the alias). Built names: the gap words stand once in `pack.go`; the reader holds none. Pinned values: `section requests of p.json: unknown to this reader, ignored` is rewritten in P4B; `records: 5` stays. Prose: part A and brief R5 say "no money" (C3; R5 stays as its day's record). Seam: `origin/w/story-flow` adds two lines inside `commands()` and 20 lines of `project_test.go` (review, `git diff --stat`): item 6 and T3 touch neither. It also changes `transcript.go` (+42: `checkUnknown`, `Transcript.check`; item 8 edits `printedID` and `validSession` only, no overlap, story-flow adds no `printedID` use), `journal/journal_test.go` (+3; item 8 edits `journal.go` alone) and refactors `rows/free_stages.go` (`FreeStages(r *os.Root)`, `RunsOn`, `Onboarding` unchanged; item 9 only appends). Base: `a4066f11`; `origin/main` (`467757e8`) is its ancestor, the two commits between touch only the plan and `forge/worklist.yaml` (the critic's measure).

Grep by the designer over the worktree (no shell, so not cut to READER_ROOTS less RECORDS by a tool): `collect-pack|testdata/pack\.json|collect pack|packFile`, case ignored: 32 files; outside `forge/specs/`, `logs/`, `forge/worklist.yaml`, `forge/owner-words.yaml`: 11 (`collect_rank.py`, `test_collect_rank.py`, `local/store.go`, `host_adapter/adapter_test.go`, `testdata/pack.json`, `collect.go`, `pack_test.go`, `pack.go`, `craft-pages.yaml`, `cmd/factory/project_test.go`, `START.md`), each answered above or naming the verb only (`store.go`, `adapter_test.go`, `START.md`). Positive control: it finds `pack.go`. `Capture\(|Load\(` in `factory/**/*.go`: `Capture` called by `page.go`, `capture_test.go` alone; the dashboard's `Load` by `page.go`, `price_test.go`.

## 8. Forks (questions, each with a recommendation)

Ruled by the Lead, 27.12.2026 (technical, decided by the Lead until the owner's word): Q1 (a), Q2 (a), Q3 (a), Q4 (a). Q5: (a) for the tool, the REQUESTS block prints the sums on the reader's screen; K23 is not changed: what the weekly reading writes into this public repository stays counts only, never a sum of another project's money (the safer reading, until the owner's word).

- **Q1. Where the count of returns comes from.** (a) the `gate_return` rows of the request's own stage record: written by the same `giveBack` call just before `collect.Return`, counted already by the dashboard (`factory.go::found`), a row per request; a return that `collect` refused (a `save_note`) still counts, since it happened. (b) `collect/return` gains a field `request`: `collect.Return` and its caller in `free/run.go` change, phase 3's caller on `w/story-flow` too, the pack's `return` rows gain a field (against this phase's non-goal), and every record written before has none (its request's count unknown). (c) match a return file to a request by time: a guess when two requests run at once; not offered. Recommended: (a). Consequence for phase 3: a critic's return on the story route reaches this count only when its stage record gets a row the count reads; phase 3's spec should write a `gate_return` row (or name the kind) beside its `collect.Return` call -- a line for the phase 3 card, not this one.
- **Q2. A request list that cannot be counted at all.** (a) the section stays a list (R5a, the dispatch); an unreadable journal, invalid lines with no request read, a counter error or none wired leaves it out (as in a phase 1 pack: "not counted"); unreadable journal lines beside read requests put `journal_partly_read` on each row. (b) the section becomes an object `{"rows": [...], "gaps": [...]}`: whole state in the file, against R5a's "a list" and part A section 2. (c) a second top-level key `requests_gaps`: against "no change beyond the section requests". Recommended: (a). Its limit: the cause of a left-out section stands in the print alone, never in the file.
- **Q3. Route words of a later flow.** The story flow, when merged, may bring requests whose routes are not in `free-stages.yaml`. (a) they read `other` now; the merge of the story flow adds its table's route words to the known list in its own commit (RULES A change finds its twins). (b) carry any word of the word form: a planner's word may hold project text. Recommended: (a).
- **Q4. A pack priced without the person's rate correction (F12).** (a) a seventh gap word `rates_uncorrected` on each priced row: the file says it, as the page does; about 3 lines. (b) the print line alone: a later reader of the file cannot tell list prices from corrected ones. Recommended: (a); drafted under it (2.1, E3).
- **Q5. Price sums of other projects in the forge's output (F11, calibration K23: only counts and our own words go into this repository).** (a) the REQUESTS block prints the sums (section 4): a sum carries no project name, text or pack; K23 unchanged by the ruling. (b) no amount, only `priced <k> of <n>` per route; amounts stay in the packs; the forge cannot rank routes by cost, what W-850CWD asked the price for. Recommended: (a); drafted under it; under (b) P4B item 3 loses the price clause and R1 its currency rows.

## 9. Small choices closed by the designer

- The counter is `dashboard.Requests`, wired by an `init` (precedent `dashboard.Start`).
- Amounts are decimal texts, not JSON numbers (Python would read a float and lose digits); the reader sums them with `Decimal` after the form check.
- No tariff date or request time in a row: `factory_version` and `made_at` carry the period.
- Archived requests are included (2.2); a left-out request is not added to `left_out` (entries of `collect/`).
- The print shows no amount: the person reads prices in the file, the agent's transcript gets no money.
- The reader's later pack wins by name order (the stamp leads), not by `made_at`, which a hand edit may change.
- The alias `freerows` in both `numbers.go` and `pack.go` (one form).
- The gap words are constants of `collect`, the file's producer: the pack's keep list and `other` rule need them, and `collect` cannot import `dashboard`.
- The counter maps words by the table; the pack keeps its word-form regex as the boundary's safety check (P13).
- `records:` keeps counting the five kinds (the pinned `records: 5` stays).

## 10. Reading trail

Read whole: the plan, part A, `pack.go`, `collect.go`, `capture.go`, `price.go`, `page.go`, `rows/free_stages.go`, `collect_rank.py`, `factory/RULES.md`, `cmd/factory/main.go`, `cmd/factory/project.go`, `free-stages.yaml`, `.claude/agents/designer.md`, the plan review. In part: the brief (R1 to R8, R5a, D5), `pack_test.go` (`TestPack`, `TestPackLeavesOut`, `TestPackShape`), `test_collect_rank.py` (from `test_reads_the_shipped_shape` to `test_hostile_text`), `factory.go` (`row`, `unread`, `found`, `factoryTab`), `archive.go` (`cutArchived`, `shownPart`), `testing.go` (`jsonFile`, `object`, `plan`, `full`), `free/gates.go` (`Plan`, `readPlan`), `free/state.go` (`place`), `free/onboard.go` (`onboardRoute`), `journal.go` (`Request`, `randomID`, `validID`, `StageRows`, `Account`), `host_adapter` (`Transcripts`, `active`, `shipped`, `printedID`, `validSession`), `craft-pages.yaml` (the `qa-collect` page), `project_test.go` (`TestStopHoldsEveryCommand`), `owner-words.yaml` (the five words). In r1: `page.go` (`folderState`, `total`, `stageRow`, `stageRows`, `outside`), `price.go` (`Load`, `withCorrection`, `Amount`), `capture.go::Capture` (journal branches), `pack.go::ownWords`, `collect_rank.py` (`KNOWN`, `BLOCKS`, `left_out`, `report`'s `except`, head line), TESTING rule 5, calibration K23 (search). By search only: `forge/mechanisms.json` (two rows), `forge/budgets.json` (no row of these files), `forge/tests` for `main.go`. Not read: part B, `dashboard/end.go` beyond `Start`.

The unknowns of the dispatch, settled by reading: `Capture` needs from the store `Package` (`data/hosts` through `hostadapter.shipped`/`active`) and `Work` (the journal, `free/<id>/stages.jsonl`), and the environment's profile variable and the harness's transcript place; not `Session`; the collect command's store carries all of them (`project.go::openStore`). A session with no transcript on this machine is an `Unmeasured` row whose `Why` comes from `Transcripts`, never 0 (`capture.go::callers`).

Load-bearing facts added: `dashboard` imports `collect` (`blocks.go`, `factory.go`), so `collect` cannot import `dashboard`; `returnRow` has no request field; `giveBack` writes the `gate_return` row before `collect.Return`; the route is only in `free/<id>/plan.json` (`readPlan`) or the onboarding row; the first row of `free-stages.yaml` (`free_plan`) runs on `answer`, `work`, `work_checked`, `onboard`, and one row carries `onboarding` (`FreeStages` refuses a second); request ids are `r-` plus 8 hex (`journal.validID`); `g.clean` makes a nil list `[]`, so a nil list cannot mean unknown inside a row. In r1: `Load(list, "")` reads the list alone (`withCorrection`); `Capture` returns before any span on an unreadable or absent journal, invalid lines in `acc.Invalid`; `stageRows` with no members gives `handed`, `time`, `noEnd`; `found` needs no label table (`text.f` shows a missing key); `transcript.go` and `collect` import `journal`; `dashboard/factory_test.go` declares `func rows`.

Not measured (no shell): the line estimates; this file's size in bytes (`wc -c`; a Grep count of 100-character runs gives 38,800 to 38,900 characters); whether `go vet ./tools/dashboard ./tools/collect` passes (the builder runs it).
