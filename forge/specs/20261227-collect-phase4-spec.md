# Spec: collect skill, phase 4: the numbers of each request in the pack (27.12.2026)

designer: t-11154JHC (draft for Lead acceptance; no dispatch uses it before). Card of the work list: L-379JGZ.
Idea: `forge/specs/20261226-collect-skill-plan.md`, table of phases, row 4. Room reserved: `forge/specs/20261226-collect-skill-spec.md` (part A) section 2, "Room for phase 4 (R5a)"; brief R5a.
Owner's words that bind it (read in `forge/owner-words.yaml`): W-850CWD «Да, с ценой»; W-848CWD (collect data never gets into the project's repository); W-561AMX (money never gets into the project's repository); W-844CWD «Человек шлёт сам»; W-794CWD (little code).
Out: phase 3 (a critic's return on the story route, `w/story-flow`), phase 5 (the paid live run); no field of collect-pack/1 changes beyond the added section `requests`.
decomposable: P4A (factory: the pack and the counter) | P4B (forge: the reader). Owns disjoint; P4B starts after P4A is merged (one test row of P4B reads P4A's fixture), as CS3 followed CS1.

## 1. Scope, invariants, variety

| card | gives | waits for |
|---|---|---|
| P4A | `dashboard.Requests`, the counter; the pack's section `requests`; one print line; the fixture; the two rewritten rows of part A | nothing |
| P4B | `measure/tools/collect_rank.py` reads `requests` and prints a block REQUESTS | P4A merged |

**Contradictions of the brief, found by reading (designer's report).**
- C1. The dispatch says "the count of returns from collect/return". A file of `collect/return` names no request (`collect.go::returnRow`: stage, group, problems, version, at), so it cannot be counted per request. The same call `free/run.go::giveBack` writes, just before `collect.Return`, a `gate_return` row into the request's own stage record, and the dashboard already counts returns from those rows (`dashboard/factory.go::found`). This spec counts those rows: fork Q1.
- C2. `collect` cannot import `dashboard`: `dashboard/blocks.go` and `dashboard/factory.go` import `collect` (a cycle). The counter lives in `dashboard` and reaches the pack through one function variable wired in `cmd/factory/main.go`, the precedent being `dashboard.Start = dashboard.StartEnd` there.
- C3. Part A, brief R5 and part A section 1 say the pack carries no money. W-850CWD lifts that for the price of requests; the rows are rewritten in section 2.4 and P4A applies them.

**Invariants touched, and the check each puts into a DoD**

| invariant | how kept | DoD check |
|---|---|---|
| W-848CWD, W-561AMX: no collect data and no money in the project's repository | the price is written only into the pack file, under `collect/`, whose own ignore file `*` is made before any write (`collect.go::create`, `ignore`); the print carries counts, never an amount; nothing else is written | `TestCollectStaysOutOfGit` green unchanged; P4A T1 asserts no amount in the print |
| W-850CWD: the price is in the pack | `price` of each row | P4A T2 |
| never a second pricing | the counter calls `Load`, `Capture`, `groups(…, ticketKeys)`, `total`, `Amount`, `stageRow.add` and `unread` of the dashboard itself; no rate, token or money arithmetic is written anew | P4A T2 row "same as the page" |
| AR-27: an unknown is never reported as none | every figure is its known part; `gaps` names what keeps it from being whole; a list that cannot be counted at all leaves the section out (fork Q2) | P4A T1, T2 |
| no project text in the pack | ids only of the factory's form; route, stage and gap words only of the word form; every string through the second cleaning (`g.clean`) | P4A T1 |
| W-844CWD: the person sends | no network code; the print's last line unchanged | `TestPack` unchanged |
| one reader per fact (RULES One action) | `rows.FreeStages` for route words, `journal.StageRows` through `Capture`, `Load` for rates | review |
| a producer and its readers in one commit (RULES Continuity) | the field list in Go, the fixture and part A's rows change in P4A; the reader in P4B, whose tests read the same fixture | P4A T4, P4B R2 |

**Variety walk** (axes of the frame spec's section 1). Axes 1, 2, 3, 4, 5, 7, 11, 12, 13: not touched; nothing of the project's code, tests, sources or stand is read. Axis 6 (where a result lands): the pack stays under `<work>/collect`, as in phase 1. Axis 8 (harness): the counter reads transcripts through `hostadapter.Transcripts`, which asks every shipped profile; on a harness no package file names, or with no transcript on this machine, the session is an `Unmeasured` row of the capture: route, stages and returns still come from the stage record, and the price carries the gap `unmeasured` (W-662LOQ answered: it works, the price is partial and says so). Axis 9: no question added. Axis 10: the words of the section are the factory's own English words.

**Owners of the checks** (class): id form, word form -- data, safety (P13); the section's field list -- data, shape; whole or not (`gaps`) -- data, presence; whether to send a pack that shows prices -- the person, intent (W-844CWD, W-850CWD).

## 2. The section `requests`

### 2.1 Shape

A top-level list after `return`, one object per free request of the journal, oldest first (journal order). It is in the fixture `factory/tools/collect/testdata/pack.json` byte for byte (indent of one space, as `encode` writes it):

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
| `request` | the request's id, only in the factory's form `^r-[0-9a-f]{8}$` (`journal.randomID`) | a row with another id is left out and counted on the print line (2.3) |
| `route` | the plan's route when it is a word of the first row's `runs_on` of `free-stages.yaml`; for an onboarding request (its start row has `onboard: true`) the `runs_on` word of the row that carries `onboarding` | `unknown`: no plan.json, or it cannot be read; `other`: a route word outside that list (a planner's word may hold project text: a safety limit, RULES Every choice has an otherwise) |
| `stages` | per stage id, in the order of first hand-out: `handed` hand-outs, `seconds` the sum of the hand-outs that ended (whole seconds, rounded), `open` how many have no end yet (the dashboard's stage time, `page.go::stageRow.add`) | a stage id not of the word form is `other`; record not read: the gap `stage_record_unread` |
| `returns` | the `gate_return` rows of the request's stage record (Q1) | record not read whole: the rows read, and the gap |
| `price` | per currency, the known part, exact decimals as `dashboard.Amount` writes them: `from` off-peak or 5-minute writes, `to` the other end (the page's range) | `[]` with gaps: nothing could be priced; never 0 |
| `gaps` | the words that keep this row from being whole, from a closed list of the factory's own words: `no_rates`, `unmeasured`, `price_incomplete`, `stage_record_unread`, `stage_open`, `journal_partly_read` | `[]`: the row is whole |

The gap words, each from one source and never from parsing a text: `no_rates` -- `Loaded.Why` set (no list, or a broken row, which refuses the whole list as the page does); `unmeasured` -- the request's group holds an unmeasured unit (an unfound session, no transcript on this machine, a file not read whole, a child not found, launches of version 1.0.0); `price_incomplete` -- a row's `Part.Why` (a token kind unknown, no rate for a model, no date, server tool uses); `stage_record_unread` -- `sp.Unreadable != nil || unread(sp)`; `stage_open` -- a stage with `open > 0`; `journal_partly_read` -- the journal had lines it could not read (requests may be missing from the list).

**No price can be counted** (the dispatch's otherwise): the row still carries its id, route, stages and returns, with `price: []` and its gap words; the pack never fails for it.

### 2.2 When the list itself cannot be counted (fork Q2, option a)

- No request journal: `requests: []` (no free request ever ran: a known none).
- Journal unreadable, the counter returns an error, or no counter is wired: the section is left out, as in a pack of phase 1 or a file made by hand; the print says why (2.3). The reader takes an absent section as "not counted", never as none.
- Journal with unreadable lines and no request read: left out, as above; with requests read: each row carries `journal_partly_read`.
- Archived requests (the dashboard's archive words) are included: the archive is the person's view of the page.

### 2.3 The print

One line after `Packed: …`, before the `Left out:` lines, in one of three forms (the cause through `g.shown`):

```
Requests: 3, with the route, stage times, returns and price of each; 1 of them not measured whole.
Requests: 3, with the route, stage times, returns and price of each; 1 of them not measured whole; 1 left out: an id the factory did not write.
Requests: not counted (<cause>).
```

The tail `; <k> of them not measured whole` stands only for `k > 0`. When the counter's note is set (the correction file could not be read): one more line, `Prices use the package's rates alone: the rate correction file of the dashboard could not be read.` No amount is printed. `left_out` keeps its meaning (entries of `collect/`): a left-out request is not in it.

### 2.4 Rows of part A rewritten (P4A applies them in `forge/specs/20261226-collect-skill-spec.md`, word for word)

- Section 1, the invariant row `W-561AMX: no money in the pack` becomes: `| W-561AMX, W-848CWD: no money and no collect data in the project's repository; the price of requests is in the pack (W-850CWD, phase 4) | the pack lies under collect/, kept out of git by the folder's own ignore file; the price is read from the dashboard's own counting (dashboard.Requests: Load of data/rates.yaml and <work>/dashboard/rates.yaml, Capture, total, Amount), never priced a second time; with no price countable the row says so in gaps, never 0 | CS1 T1; phase 4 P4A T1, T2 |`
- Section 1, line `Out:`: the word `prices` is replaced by `prices (phase 4: forge/specs/20261227-collect-phase4-spec.md)`.
- Section 2, paragraph `Room for phase 4 (R5a)` becomes: `**Phase 4 (R5a)**: the section requests, its fields and its print line stand in forge/specs/20261227-collect-phase4-spec.md section 2. Adding it changed no field above and keeps collect-pack/1.`

## 3. Card P4A: the counter and the section

owns: `factory/tools/collect/pack.go`, `factory/tools/collect/pack_test.go`, `factory/tools/collect/testdata/pack.json`, `factory/tools/dashboard/numbers.go` (new), `factory/tools/dashboard/numbers_test.go` (new), `factory/tools/dashboard/capture.go`, `factory/tools/dashboard/page.go`, `factory/tools/dashboard/factory.go`, `factory/cmd/factory/main.go`, `factory/cmd/factory/project_test.go`, `forge/specs/20261226-collect-skill-spec.md` (the rows of 2.4 only)
given: `factory/RULES.md` whole; this spec; part A sections 2 and 3.4; `pack.go`, `collect.go`, `capture.go`, `price.go`, `page.go` (`Build`, `groups`, `ticketKeys`, `total`, `stageRow`, `stageNames`), `factory.go` (`found`, `unread`, `factoryTab`), `testing.go` (`plan`, `object`), `rows/free_stages.go`, `cmd/factory/main.go`, `project_test.go` (`fixture`, `onboarded`, `freeStart`, `split`)
test target, from the folder `factory/`: `go test ./tools/collect ./tools/dashboard ./cmd/factory`
estimate: 185 nonblank lines (counted as `grep -c .` counts them, comments included): `numbers.go` 85, `pack.go` +65, `capture.go` +4, `page.go` +3, `factory.go` +2, `main.go` +3, fixture +28 data lines (`estimate, not verified`). Test lines no more than that (forge/TESTING.md rule 5): write the test rows top-down.

1. `collect/pack.go`: types `RequestRow{Request, Route string; Stages []StageTime; Returns int; Price []Money; Gaps []string}`, `StageTime{Stage string; Handed int; Seconds int64; Open int}`, `Money{Currency, From, To string}` with the JSON names of 2.1; `packFile` gains `Requests *[]RequestRow `json:"requests,omitempty"`` as its last field. `var Requests func(local.Store) (rows []RequestRow, note string, err error)`: nil means not wired. In `pack`, after `g.records()`: nil or an error -> the field stays nil and the print line's third form (`no counter in this program` for nil); else each row: an id not matching `^r-[0-9a-f]{8}$` is counted as left out and dropped; `Route`, each `Stage` and each gap word not matching `^[a-z][a-z0-9_]{0,39}$` becomes `other`; then `g.clean(reflect.ValueOf(&row).Elem())` as every record (so a nil list is `[]`); the list is set even when empty. The print line of 2.3 and the note line.
2. `dashboard/numbers.go`: `func Requests(s local.Store) ([]collect.RequestRow, string, error)`:
   - `loaded := rates(s)`, the helper that `Build` now calls too (`page.go`, item 4); when `folderState(s)` gives an error, `Load` is called with the list alone and the note is set.
   - `b := &builder{s: s, loaded: loaded}`; `b.captured = Capture(s, loaded.Rates)`; `Captured.JournalErr` set -> return it; `b.cap = b.captured`; `b.index()`; `by := groups(b.members, b.ticketKeys)`.
   - route words: `rows.FreeStages` over `os.OpenRoot(<package>/data)`; an error leaves the lists empty, so every route reads `unknown` or `other`.
   - per span in order: `Route` by 2.1 (`b.plan(id)`, `onboarding(sp)`); `Stages` by `stageRow.add` over `sp.Windows` in first-hand-out order; `Returns` the count of `kind == "gate_return"` in `sp.Record`; `t := b.total(by[id])`, one `Money` per currency of `t.Money`, sorted, with `Amount(lo)`, `Amount(hi)`; the gap words of 2.1, each once, in the order listed there; `journal_partly_read` when `Captured.Partial`.
   - the note `Prices use the package's rates alone: the rate correction file of the dashboard could not be read.` when `loaded.Notes` is not empty or the folder check failed.
3. `dashboard/capture.go`: `Captured` gains `JournalErr error` (set in `Capture`'s unreadable branch) and `Partial bool` (`len(acc.Invalid) > 0`). No other change; `shownPart` copies them.
4. `dashboard/page.go`: `func rates(s local.Store) Loaded` holds the one `Load(…"data", "rates.yaml"), …folder, "rates.yaml")` call; `Build` calls it (no change of behaviour: `Build` refused a linked folder before).
5. `dashboard/factory.go`: `func onboarding(sp *Span) bool`, the start-row test of `factoryTab`, which calls it (one road with the counter).
6. `cmd/factory/main.go`: `func init() { collect.Requests = dashboard.Requests }` (comment: the counter lives in dashboard, which imports collect). An `init`, not a line of `main`, so `run()` in tests is wired too; it starts nothing.
7. `testdata/pack.json`: the section of 2.1 after `return`. Part A's rows of 2.4.

project differs:
- the harness: any, through the shipped profiles; one no package file names, or no transcript on this machine (the request ran on another computer): price `[]` or partial with `unmeasured`; route, stages and returns from the record (axis 8).
- currency and rates: the package's `data/rates.yaml` and the person's correction `<work>/dashboard/rates.yaml`, the dashboard's own road; any currency a row names is a `Money` of its own, never added to another.
- version control: as part A (`project differs:` of CS1): the ignore file under git, the skill page's step under another system.
- the project's tickets and request texts: never read into the section; the ticket stays out.
- route and stage words: the factory's own (data, `free-stages.yaml`); a word outside is `other` by the safety limit.
- the limits (regex forms, 40 characters): `n/a -- package-internal`.

free agent: no worse: a free agent would read the journal, the transcripts and the rate table by hand and price by a rule of its own; here the dashboard's rule does it. Outside a flow it works the same: `collect pack` needs no open request; a project with no free request gets `requests: []`.

otherwise:

| choice | known cases | any other case |
|---|---|---|
| request id | `r-` and 8 hex | left out, counted on the print line, nothing else lost |
| route word | a word of the first row's `runs_on`; onboarding | `other` (a word outside the list), `unknown` (no plan read) |
| stage id | word form | `other`, its numbers kept |
| gap source | the six words | none other exists: each is one code path; the reader shows any word it does not know under its own name (P4B) |
| rate list | read; absent; broken; correction unreadable | price `[]` + `no_rates`, or the list alone + the note; never refused |
| session | found and read | `unmeasured`, the known part kept |
| stage record | read; missing; torn; out of order | `stage_record_unread`, the rows read kept |
| journal | absent; read; lines invalid; unreadable | `[]`; rows; `journal_partly_read`; section left out with its cause |
| counter | wired | left out, `Requests: not counted (no counter in this program).` |

## 4. Card P4B: the reader

owns: `measure/tools/collect_rank.py`, `forge/tests/test_collect_rank.py`
given: this spec sections 2 and 4; `collect_rank.py`; `test_collect_rank.py`; the fixture of P4A
test target: `python -B -m pytest forge/tests/test_collect_rank.py -q`
estimate: 60 nonblank lines (`estimate, not verified`).

1. `KNOWN` takes `requests` (no more "unknown section" line for it). `read_pack` keeps `pack["requests"]`: `None` when the key is absent or null; a value that is not a list -> one note `requests of <file>: not a list, not read` and `None`; a row of the right form is a dict with `request` a string, `route` a string, `stages` a list of dicts with `stage` a string and `handed`, `seconds`, `open` non-negative ints, `returns` a non-negative int, `price` a list of dicts whose `currency` is a string and `from`, `to` read by `decimal.Decimal` (a `bool`, a float or a bad text: not the form), `gaps` a list of strings; other rows -> `rows not read: <n> in <file> (requests)`.
2. Count: packs in name order (a pack's name begins with its stamp); a row counts once by (joined project, `request`), the later pack's row replacing the earlier one's (a request still open in the first pack may have ended by the second). A row with gaps is counted and marked not whole.
3. Print, a block `REQUESTS` after `WORDS` (the last of `BLOCKS`, so every other block keeps its place):

```
REQUESTS
  work_checked: 2 of 3 projects, 5 requests, 1 not whole; returns 3; price USD 1.2345
    - free_plan: 6 hand-outs, 1:02:03, 1 open
  not counted in 1 pack
```

   Routes by requests, most first, then by name; `--top` cuts routes as other blocks; under each route its stages in first-seen order with the sums of `handed`, `seconds` (as `H:MM:SS`), `open`; the price per currency is the sum of `from` and, when the sums differ, ` to ` the sum of `to`; a gap word the reader does not know is listed under its own name on the route's line (`gaps: <word> 2`); `not counted in <n> pack(s)` for the packs with no section; with no row and no such pack: `  none`. Every text through `shown`.

## 5. Edges, each with its invariant

| id | case | expected | keeps |
|---|---|---|---|
| E1 | the pack with prices in a git project with no ignore rule | `git status --porcelain -uall` names no collect path (part A E1 holds for the same file) | W-848CWD, W-561AMX |
| E2 | the print | counts only; no amount, no currency sign | W-561AMX |
| E3 | rates absent; a broken row; a correction file broken; a correction that is a link | `price: []`, `no_rates`; `no_rates`; the list alone and the note; the list alone and the note | never a guess, never a second pricing |
| E4 | a session with no transcript here; a harness no profile names | `unmeasured`, route, stages and returns kept | AR-27, W-662LOQ |
| E5 | a request with priced rows and one unmeasured child | the known part in `price`, `unmeasured` | the page's incomplete rule |
| E6 | two currencies | two `Money` entries, sorted, never added | price.go Total |
| E7 | stage record missing, torn, out of order; a stage still running | `stage_record_unread`; `stage_open` with `open` counted, `seconds` of the ended ones | AR-27 |
| E8 | three `gate_return` rows; none | `returns` 3; 0 | Q1 |
| E9 | plan route in the list; outside it (`acme_checkout`); no plan.json; onboarding | the word; `other`; `unknown`; the onboarding row's word | no project text |
| E10 | a journal id `QA-7 secret`, a stage id with a path, a gap word with the user name | id: left out and counted; stage: `other`; every string after `g.clean` holds no planted value | no project text, R7 |
| E11 | no journal; journal unreadable; one invalid line | `[]`; section absent + cause; `journal_partly_read` on each row | AR-27 |
| E12 | counter not wired; counter error | section absent, the third print form | AR-27 |
| E13 | the same request in two packs of one folder, open then ended | counted once, the later row | R4 |
| E14 | a pack with no section; a section that is not a list; a bad row; `"from": 0.1` (a float) | `not counted in 1 pack`; one note; `rows not read: 1`; not the form | report, not halt |

## 6. Tests (strongest first; `expected from:` this spec's edges and the words named)

P4A:
- T1 `TestPackRequests` (pack_test.go, the counter stubbed through `Requests`): E10, E12, E2 and the print forms of 2.3: one row with a bad id, one with a planted user name in the route, a stage with a path, an unknown gap word; the bytes and the print searched for each planted value, case ignored; nil and an error give no `"requests"` key and the third line; an empty list gives `"requests": []`. (W-848CWD, W-561AMX)
- T2 `TestRequestNumbers` (numbers_test.go, the capture test's world builders): E3 to E9, E11 as one table, one row per class; the row "same as the page": on one store the `from`/`to` of the row equal `Amount` of `b.total(group)` of the page's own builder for that request, and the price cell of By ticket shows them. (W-850CWD; never a second pricing)
- T3 `TestPackCarriesRequests` (project_test.go: `fixture`, `onboarded`, `freeStart`, then `collect pack` through `run`): the pack holds the started request's id and its route word; proves the wiring of item 6.
- T4 `TestPackShape`, unchanged code, the fixture of 2.1.

P4B:
- R1 `test_requests_ranked`: E13, E14, the block of section 4 item 3 with two projects, a pack with no section, two currencies, a gap row, an unknown gap word.
- R2 `test_reads_the_shipped_shape` updated: the fixture now gives `REQUESTS: 1` row and the block list ends with `REQUESTS`; `test_folder_and_call` counts 8 `  none`; `test_unknown_section_is_ignored` uses the name `later` in place of `requests`.

Battery rows. record-file: the stage record absent, torn, out of order (E7); a plan.json absent, not JSON, not an object (E9 `unknown`); the rate list absent, broken, a correction broken or a link (E3); large: no new limit, the readers keep theirs. generic: zero requests (E11), one, two currencies (E6); a request open (E7, E13). cli-args: no new flag: not applicable.

## 7. Readers

| file | who else reads it, and the answer |
|---|---|
| `collect/pack.go` | `collect.go::Run` calls `pack`: unchanged; `pack_test.go`: changes in P4A (T1; `TestPack`'s line checks stand: the new line comes second, `File:` and the last line keep their places); `dashboard` (blocks.go, factory.go) imports `collect` for `Findings`/`Found`: unchanged; `cmd/factory/main.go`: wires `Requests` in P4A |
| `collect/testdata/pack.json` | `TestPackShape`: changes in P4A; `forge/tests/test_collect_rank.py::test_reads_the_shipped_shape`: changes in P4B |
| `dashboard/capture.go` (`Captured`) | `page.go`, `archive.go::shownPart` (copies the struct whole), `factory.go`, `testing.go`, `trends.go`, `capture_test.go`: unchanged, the two fields are read by `numbers.go` alone |
| `dashboard/page.go` (`rates`) | `Build` alone: unchanged behaviour; `page_test.go`: unchanged |
| `dashboard/factory.go` (`onboarding`) | `factoryTab`: calls it, same result; `factory_test.go`: unchanged |
| `cmd/factory/main.go` | `project_test.go`: T3 in P4A; `forge/tests/test_budgets.py`, `test_factory_build.py`, `test_rule_cuts.py`, `test_go_checks.py` write their own fixture `main.go`, never this one: unchanged; `forge/factory-build.json` / `factory_build.py`: the shipped build is remade by the Lead's usual road: unchanged |
| `measure/tools/collect_rank.py` | `test_collect_rank.py`: changes in P4B; nothing else imports it |
| `forge/specs/20261226-collect-skill-spec.md` | a record: the rows of 2.4 in P4A |
| the skill page `qa-collect` (`craft-pages.yaml`) | step 5 tells the person what is inside and every line of the print: it now names the requests line; a file made by hand (last step) has no `requests`, which the reader takes as not counted: unchanged |
| `forge/mechanisms.json` row `factory/tools/collect` | "the one pack file of it, kept out of the project's git": still true: unchanged |

Blind spots. Transitive: `free` imports `collect` (unchanged API) and `dashboard`; `dashboard` gains an import of `rows` (no cycle: `rows` imports `local` only, measured by Grep over `factory/tools/rows`, non-test files: 1 hit). Built names: the gap words stand in `numbers.go` alone and the reader shows any of them under its own name. Pinned values: `section requests of p.json: unknown to this reader, ignored` in `test_collect_rank.py` is rewritten in P4B. Prose: part A and brief R5 say "no money" (C3; R5 stays as the record of its day). Base: the worktree `t-11154JHC` at main as the dispatch names it; not measured against origin (no shell).

Grep, by the designer, over the worktree (no shell, so not limited to READER_ROOTS less RECORDS by a tool): `collect-pack|testdata/pack\.json|collect pack|packFile`, case ignored: 32 files; outside `forge/specs/`, `logs/`, `forge/worklist.yaml`, `forge/owner-words.yaml`: 11 (`collect_rank.py`, `test_collect_rank.py`, `local/store.go`, `host_adapter/adapter_test.go`, `testdata/pack.json`, `collect.go`, `pack_test.go`, `pack.go`, `craft-pages.yaml`, `cmd/factory/project_test.go`, `START.md`), each answered above or by name only (`store.go`, `adapter_test.go`, `START.md` name the verb). Positive control: the same search finds `pack.go`. `Capture\(|Load\(` in `factory/**/*.go`: `Capture` is called by `page.go` and `capture_test.go` alone; the dashboard's `Load` by `page.go` and `price_test.go`.

## 8. Forks (questions, each with a recommendation)

Ruled by the Lead, 27.12.2026 (technical, decided by the Lead until the owner's word): Q1 (a), Q2 (a), Q3 (a).

- **Q1. Where the count of returns comes from.** (a) the `gate_return` rows of the request's own stage record: written by the same `giveBack` call just before `collect.Return`, counted already by the dashboard (`factory.go::found`), a row per request; a return that `collect` refused (a `save_note`) still counts, since it happened. (b) `collect/return` gains a field `request`: `collect.Return` and its caller in `free/run.go` change, phase 3's caller on `w/story-flow` too, the pack's `return` rows gain a field (against this phase's non-goal), and every record written before has none (its request's count unknown). (c) match a return file to a request by time: a guess when two requests run at once; not offered. Recommended: (a). Consequence for phase 3: a critic's return on the story route reaches this count only when its stage record gets a row the count reads; phase 3's spec should write a `gate_return` row (or name the kind) beside its `collect.Return` call -- a line for the phase 3 card, not this one.
- **Q2. A request list that cannot be counted at all.** (a) the section stays a list (R5a, the dispatch); an unreadable journal, a counter error or none wired leaves it out (as in a phase 1 pack: "not counted"); unreadable journal lines put `journal_partly_read` on each row. (b) the section becomes an object `{"rows": [...], "gaps": [...]}`: whole state in the file, against R5a's "a list" and part A section 2. (c) a second top-level key `requests_gaps`: against "no change beyond the section requests". Recommended: (a). Its limit: a journal with invalid lines and no readable request gives no section, which the reader shows as not counted.
- **Q3. Route words of a later flow.** The story flow, when merged, may bring requests whose routes are not in `free-stages.yaml`. (a) they read `other` now; the merge of the story flow adds its table's route words to the known list in its own commit (RULES A change finds its twins). (b) carry any word of the word form: a planner's word may hold project text. Recommended: (a).

## 9. Small choices closed by the designer

- The counter is `dashboard.Requests`, wired by an `init` of `cmd/factory/main.go` (precedent `dashboard.Start`; an `init` so tests of `run` are wired and nothing starts).
- Amounts are decimal texts as `Amount` writes them, not JSON numbers: Python would read a float and lose digits; the reader sums them with `Decimal`.
- No tariff date and no request time in a row: the pack's `factory_version` and `made_at` carry the period; fewer fields.
- Archived requests are included (2.2).
- A left-out request is not added to `left_out`, whose meaning (entries of `collect/`) stays.
- The print shows no amount: the person reads the prices in the file (part A step 5 of the page), and the agent's transcript gets no money.
- The reader's later pack wins by name order (the stamp leads the name), not by `made_at`, which a hand edit may change.

## 10. Reading trail

Read whole: the plan, part A, `pack.go`, `collect.go`, `capture.go`, `price.go`, `page.go`, `rows/free_stages.go`, `collect_rank.py`, `factory/RULES.md`, `cmd/factory/main.go`, `cmd/factory/project.go`, `free-stages.yaml`, `.claude/agents/designer.md`. In part: the brief (R1 to R8, R5a, D5), `pack_test.go` (`TestPack`, `TestPackLeavesOut`, `TestPackShape`), `test_collect_rank.py` (from `test_reads_the_shipped_shape` to `test_hostile_text`), `factory.go` (`row`, `found`, `factoryTab`), `archive.go` (`cutArchived`, `shownPart`), `testing.go` (`jsonFile`, `object`, `plan`), `free/gates.go` (`Plan`, `readPlan`), `free/state.go` (`place`), `journal.go` (`Request`, `randomID`, `StageRows`, `Account`), `host_adapter` (`Transcripts`, `active`, `shipped`), `craft-pages.yaml` (the `qa-collect` page), `project_test.go` (`TestStopHoldsEveryCommand`), `owner-words.yaml` (the five words). By search only: `forge/TESTING.md` (rule 5), `forge/mechanisms.json` (one row), `forge/budgets.json` (no row of these files), `forge/tests` for `main.go`. Not read: part B, `forge/calibration.md` (one hit for `collect`, not opened: token cap), `dashboard/end.go` beyond `Start`.

The unknowns of the dispatch, settled by reading: `Capture` needs from the store `Package` (`data/hosts` through `hostadapter.shipped`/`active`) and `Work` (the journal, `free/<id>/stages.jsonl`), and the environment's profile variable and the harness's transcript place; not `Session`; the collect command's store carries all of them (`project.go::openStore`). A session with no transcript on this machine is an `Unmeasured` row whose `Why` comes from `Transcripts`, never 0 (`capture.go::callers`).

Load-bearing facts added: `dashboard` imports `collect` (`blocks.go`, `factory.go`), so `collect` cannot import `dashboard`; `returnRow` has no request field; `giveBack` writes the `gate_return` row before `collect.Return`; the route is only in `free/<id>/plan.json` (`readPlan`) or the onboarding row; request ids are `r-` plus 8 hex (`journal.randomID`); `g.clean` makes a nil list `[]`, so a nil list cannot mean unknown inside a row.

Not measured (no shell): the line estimates; the size of this file (`wc -c forge/specs/20261227-collect-phase4-spec.md`, expected under 40,000); whether the base is origin/main.
