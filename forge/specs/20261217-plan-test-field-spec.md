# Spec: the plan answers "does the request ask to test a product", T1 holds the page (W-630LOQ, L-497LOQ)

Designer draft r1, t-10420LOQ, 17.12.2026, for Lead acceptance. Brief: `forge/specs/20261217-plan-test-field-brief.md`. Owner's word W-630LOQ (forge/owner-words.yaml, kind `word`, scope `factory`, scope_by `owner`), verbatim: «Да, строй и проверяй вариант 2»; the variant it answers (its `asked`, verbatim): «при «да» на маршруте с проверяющими ворота плана требуют страницу из строки данных (сейчас deep-look) у исполнителя и ровно у одного проверяющего». W-598LOQ (kind `word`, scope `factory`): code never judges a reason, an agent does.

Manifest lines: `designer: forge/specs/20261217-plan-test-field-spec.md` (once accepted). `manifest-skip: carry -- a design node; no old-forge card carries it`.

The spec runs on the recommendation of every fork (section 6).

## Revision r2 (Lead, after plan review t-10421LOQ `forge/specs/reviews/20261217-t-plan-test-field-plan-review.md`; overrides any earlier line)

- F1 -> DoD (d) greps Go files only. F2 -> DoD (c) by a byte script. F3 -> line D keeps the rule for every testing request ("in two places, whatever else you choose"); T1 holds it on grouped routes only. F7 -> 4 of 9 with names. F12 -> step 8 replaces the 12 stub anchors exactly.
- F6 ruled (A): (19)-(21) apply on `known && grouped[route]` only; on `work` and `answer` the field is not read (RULES Universality: a mechanism one route needs limits its demands to that route). E1, E2, step 6, test 1 row "19 absent, work" -> "" changed in place.
- F4: N2 item 1 runs the FACTORY build, not `route-set/run.py` (which runs the mock): per route-set request the Lead starts a free request on a copy of a prepared U3 work dir and reads `plan.json` and the rows up to T1's gate row and, if returned, the planner's second plan; then stops the request (`free resume --choice stop` or the runner's process). Recorded per request: route, `tests_product`, `executor_pages`, groups, T1 return, fixed or not. Readers table: `measure/free-path/route-set/run.py` reads the mock only, unchanged.
- F5: no new id `gate:T1:test-page`; the existing `forge/mechanisms.json` row `gate:T1` gains the clauses of section 5 in protects, origin, cost and detector, so `size_ratchet.py` checks it; DoD (f) stands.
- F8: 1.3 axis 9, 1.6 and the cost read "at most one return turn where the host profile can resume (`resume_argv` non-empty); without resume the first miss is the T1 dead end (retry, stop)".
- F9: the calibration row (F5 ruling (A), written by the Lead) counts, over the window's free records on `work_checked`: plans with `true` lacking the page (0 while T1 holds), plans with the field absent, and plans with `false` judged by the calibrating agent against `request.md` (the leak T1 cannot see, E8).
- F10: one helper in rows, `rows.TestPageProblem(free []FreeStage, ids []string) string` (empty when `free[0].TestPage` is in `ids`, else `"free-stages.yaml: test_page <id> is not a page of craft-pages.yaml"`), called by `walk.go` (craft-pages ids) and by `run.go::newRunner` (`r.index`, wrapped as `local.PackageDefect`); one problem text; steps 3 and 7 use it.
- F11: tests cut: test 7's second half (keep the slot-equals-table half as a clause of the planner assertion in TestChosenKnowledgeSlots); test 6 whole; test 3's `Gates[CheckForm]` half (keep `readPlan` "no Malformed entry"); `TestShippedFreeStages` TestPage assert; test 2 "T1 valid" is the unchanged row. New rows (19)-(21) of TestCheckPlan name W-630LOQ and this spec in their `Expected from:`.
- F13: not in this node; opened as a work-list question for the owner (part_checkers rule held by nothing).

## 1. Frame

### 1.1 What changes

The planner writes a boolean `tests_product` in `plan.json`; the free_plan text gains its line and ties the `deep-look` sentence to it, the page id rendered from data by a slot. `free-stages.yaml`'s first row gains `test_page` (today `deep-look`), read by `rows.FreeStages`. T1 (`checkPlan`) gains (19)-(21): the field present and boolean on a route running later stages; on `true` and a route with checkers, the page in `executor_pages` and in a `checks` group (shipped (14) refuses two groups, so "exactly one" holds). T1 never reads what the answer means. The walk and the runner's start refuse a `test_page` that is no craft page. Both roads reach it through `runner.gate`.

### 1.2 Invariants touched (factory/RULES.md, frame spec section 1)

| invariant (RULES heading: line) | where kept | change check (DoD) |
|---|---|---|
| Minimal code: the gate boundary (code checks presence and links, never sufficiency) | (19)-(21) check presence of a field and a page in two lists | N1 tests 1-2; DoD (a) |
| Contracts: a required field has a producer in the role's permitted set | the planner writes `plan.json` (its own Write); the text asks for the field in the same commit | DoD (c) |
| Contracts: no phrase-list detector; meaning is the owning role's | code triggers on a boolean; `false` on a testing request passes (W-598LOQ) | N1 test 1 row "false not judged"; stubs carry `false` |
| Refusals and doors: the door is one the refused party can use | the planner fixes `plan.json`; the page it is told to add is in the index (walk + start check); a package defect names `factory install` | N1 tests 4, 5 |
| Universality: closed variety lives in data | the page id is the `test_page` row; the text gets it by slot; no page literal in Go | N1 test 1 row "page from data"; DoD (d), (e) |
| Universality: project differs / free agent | 1.4 | critic walks 1.4 |
| Universality: a story in flight is never refused because an earlier artifact lacks a new field | a plan that passed T1 is not gated again (`run.go::afterGate` resumes past the gate row); `readPlan` adds nothing to `Malformed` for the field | N1 test 3 |
| Continuity: every field read has a producer, every field produced has a reader | `tests_product`: planner -> T1; `test_page`: data -> T1, planner brief, walk, runner start | DoD (c) |
| Continuity: every required field declares its empty outcome | `tests_product`: `false` is the null outcome (no page required); `test_page`: a never-empty row with its guard (reader refusal) | N1 test 4 |
| Continuity: a gate does not decide on an unknown | field absent, null, non-boolean -> a problem, never a pass; unknown page -> start refused, never a pass | N1 tests 1, 2, 5 |
| One action, one way: one reader per fact; one problem list | `readPlan` reads the field, `FreeStages` the column; problems join T1's one list and its one return | N1 test 6 (led road) |
| One action, one way: a change finds its twins | twins named in 9.4 (`similar:`) | report |
| Writing code: Go stdlib, data in JSON syntax, function bound | helper `testingProblems`; `checkPlan` gains one line | ci:crap, go-test |
| Changing the factory: invariants named in the commit; producer and readers in one commit | N1 is one commit | DoD (g) |

### 1.3 Variety walk (frame spec section 1)

axis 1: none -- no project command or language is read. axis 2: none -- the field asks whether a product is tested, whatever its surface; the planner judges. axes 3, 4: none. axis 5: none -- the request is her words, judged by the planner. axis 6: none -- no destination or form. axis 7: none. axis 8: none -- both roads pass one gate (`runner.gate`) and one brief (`Slots`). axis 9: none -- no stop or person question is added; T1's return goes to the planner, the existing dead end follows a second miss. axis 10: held by key -- package text English; a request in any language is judged by the planner, no phrase list. axis 11: held by role -- the planner composes the groups and chooses which group holds the page. axis 12: held by table -- which page a testing request holds is the `test_page` row of `free-stages.yaml`. axis 13: none.

### 1.4 `project differs:` and `free agent:`

- `project differs:` `tests_product`, its two places, the problem texts: `n/a -- package-internal` (the free record's plan form, read by the planner and T1, never a project file). `test_page`: `n/a -- package-internal` (the package's craft index; a project's own way of looking is followed by the performer per craft-pages.yaml `common.rule`; the page fixes no project document, field, level or place).
- `free agent:` worse than a free agent? No: the page puts the deep look in a second tester's hand only when the planner says the request tests a product (n7-13: no checker held it and U-D4 was missed; checker placement 4 of 9 n7 plans (n7-12, n7-5e, n7-8p, n7-9), brief facts). Cost: one field, at most one return turn. Outside a flow: this is the free request's own T1 on both roads, code-started (`free run`) and agent-led (`free next`, N1 test 6); a non-testing request (`false`) and the routes without checkers bear no page.

### 1.5 Owners and classes of the checks added or altered

| check | owner it serves | class |
|---|---|---|
| (19) `tests_product` present and boolean on a route running later stages | data (code) | shape |
| (20) on `true` and a route with checkers: `test_page` in `executor_pages` | intent (the person, W-630LOQ); the answer is the planner's judgment | xref |
| (21) same: `test_page` in a `checks` group (two groups: existing (14)) | intent (W-630LOQ) | xref |
| `FreeStages`: `test_page` on the first row, non-blank, on no other row | data (code) | shape (presence) |
| walk: `test_page` is a page of craft-pages.yaml | data (code) | xref |
| runner start (`newRunner`): same, at run time | data (code) | xref |
| the answer's truth (`true`/`false` for this request) | judgment: the planner, accepted by W-630LOQ / W-598LOQ | judgment (P27), no code check |

### 1.6 Direction of error and adversarial inputs (`checkPlan` takes a more consequential role)

- `false` on a testing request: T1 passes, today's behaviour; seen only by N2. Never worse than today.
- `true` on a non-testing request with checkers: the page is forced on the executor and one checker; cost, never a block.
- Field missing twice (return, same miss): the existing T1 dead end (`part_why_form`, retry/stop), as any form problem.
- `test_page` no craft page: walk finding (CI); at run time `newRunner` refuses with `local.PackageDefect` before any launch, both roads; never a pass, never a planner problem it cannot fix.
- Adversarial: `"tests_product": "true"`, `1`, `null`, `{}` -> (19); `true` with `"Deep-Look"` or `" deep-look"` -> (20)/(21) (exact ids; (13)/(17) also name the id); page only in an action's `pages` -> (20)/(21); two groups -> (14); `true` on `answer` or an unknown route -> no (19)-(21) ((3) names the route); `true` on `work` -> no page (W-630LOQ).

## 2. Edges (every brief edge, its decision and the invariant it protects)

| # | edge | decision | invariant |
|---|---|---|---|
| E1 | field absent or not boolean | on a route with checkers (`grouped[route]`, today `work_checked`; F6 ruling r2): problem (19) `` `tests_product` must be true or false: does the request ask to test or check a product ``; JSON `null` reads as absent; on `answer` not read | a gate does not decide on an unknown; required field has a producer |
| E2 | `true` on route `work` | field not read (r2, F6), no page required: the route has no checker (W-630LOQ: on a route with checkers) | the gate holds only the work that depends on it (gate boundary) |
| E2' | `true` on route `answer` | not read: the answer route's plan holds only goal, route, route_why and sources (free_plan text, unchanged) and no stage follows | a mechanism one route needs limits its demands to that route (Universality) |
| E3 | `true` with groups_max 0 | unreachable: `rows.FreeStages` refuses `groups_max` < 1 and a table with no `groups_max` row (shipped tests `groups_max 0`, `no groups_max row`); a route with no grouped row is "no checkers" -> as E2 | one reader per fact; never-empty row with its guard |
| E4 | the page absent from the craft index | build: walk finding `free-stages.yaml: test_page <id> is not a page of craft-pages.yaml` (CI W1 walk, go-test); run: `newRunner` returns `local.PackageDefect(...)` naming `factory install`; never a problem to the planner (F4) | refusals and doors; a stage never requires what nothing can produce |
| E5 | the pair with part_checkers "Checkers on requirements" | no conflict and no text change: one group allowed, (21) needs one group holding the page, so on `true` that one group holds it; T1 does not check "requirements" (meaning) | no phrase-list detector; the role judges meaning |
| E6 | the led road (`free next`) | the same T1: `next.go` -> `newRunner` -> `gateHanded` -> `runner.gate` -> `Gates[plan_form]`; the same brief via `Slots`; N1 test 6 | one action, one way |
| E7 | a plan that passed T1 before the package update | not judged again: a takeover after a T1 gate row resumes at the next row (`run.go::afterGate`, unchanged), and no later reader checks the field; `readPlan` records it without a `Malformed` entry; a `retry` after a T1 dead end relaunches the planner on the new text, whose plan T1 gates (correct) | a story in flight is never refused for an earlier artifact lacking a new field |
| E8 | `false` on a testing request | passes; not judged (W-598LOQ); N2 reads it | code never decides meaning |

## 3. Nodes

### N1 builder: field, column, T1, brief slot, walk, start check (one commit)

owns: `factory/data/free-stages.yaml`, `factory/data/assignments.yaml` (the free_plan performer row only), `factory/tools/rows/free_stages.go`, `factory/tools/rows/free_stages_test.go`, `factory/tools/rows/walk.go`, `factory/tools/rows/walk_test.go`, `factory/tools/rows/brief_test.go` (comment only), `factory/tools/rows/testdata/briefs/golden.json`, `factory/tools/free/gates.go`, `factory/tools/free/gates_test.go`, `factory/tools/free/brief.go`, `factory/tools/free/brief_test.go`, `factory/tools/free/run.go` (`newRunner` only), `factory/tools/free/run_test.go`, `factory/tools/free/next_test.go`, `factory/tools/free/testdata/gates/ok/rec/plan.json`, `factory/tools/free/testdata/stub/*.json`, any other `factory/tools/free/*_test.go` holding a plan T1 now refuses, `forge/mechanisms.json` (two rows).
given: `factory/RULES.md` whole, this spec, the brief.

Steps (in this order; one commit, so producer and readers land together):

1. `factory/data/free-stages.yaml`: the first row becomes
   `{"id":"free_plan","label":"planning","runs_on":["answer","work","work_checked"],"exit":"T1","test_page":"deep-look"},`
   (other rows byte-equal).
2. `rows/free_stages.go`: `FreeStage` gains `TestPage string` (comment: the first row only: the craft page a plan holds when the request tests a product, W-630LOQ); `freeRow` gains `TestPage *string `json:"test_page"``. `freeRowProblem` gains a parameter `first bool` and two cases: `first` and (`TestPage` nil or blank or holding whitespace) -> `"the first row needs test_page: the craft page a plan holds when the request tests a product"`; not `first` and `TestPage != nil` -> `"test_page belongs to the first row only"`. `FreeStages` passes `i == 0` and copies the value to `stage.TestPage`. Errors keep the existing wrap `free-stages.yaml (W-608LOQ): row %d (%s): %s`.
3. `rows/walk.go`: a method `walkTestPage(free []FreeStage, pages craftFiles)`, called in `Walk` after `walkFree`: when `pages` has no key `free[0].TestPage` -> `w.miss("free-stages.yaml: test_page %s is not a page of craft-pages.yaml", free[0].TestPage)`.
4. `factory/data/assignments.yaml`, the row `"kind": "performer", "stage": "free_plan"` (the file is JSON; edit with the Edit tool, never a heredoc or sed; the backslashes below are the file's own bytes):
   - insert, right after the bytes of line A, the bytes of line B (B starts with one space):
```
A: \"route_why\": \"<one sentence: what in the request decides the route>\",\n
B:  \"tests_product\": <true or false: does the request ask to test or check a product>,\n
```
   - replace the bytes of line C with those of line D:
```
C: A request that asks to test or check a product always has the page `deep-look` in two places, whatever else you choose:
D: A request that asks to test or check a product (`tests_product` true) always has the page `%(test_page)s` in two places, whatever else you choose:
```
   (the `A: `..`D: ` prefixes are labels, not bytes).
   Nothing else in the row changes; the rest of the sentence (`with the executor (in `executor_pages`) and among the pages of one checker, not both.`) stays.
5. `free/brief.go::planner`: `f.out["test_page"] = table[0].TestPage` (with the existing slot lines). `RenderBrief` already refuses an unfilled or unused slot, so step 4 and step 5 fail apart and pass together.
6. `free/gates.go`:
   - `Plan` gains `TestsProduct, TestsProductOK bool` (comment: the planner's answer; OK false when absent, null or not a boolean).
   - `readPlan`: `pl.TestsProduct, pl.TestsProductOK = m["tests_product"].(bool)`; nothing is added to `Malformed`.
   - new helper, comment `// testingProblems are (19)-(21): the planner's answer whether the request tests a product, and on true and a route with checkers the table's test page with the executor and in a checker group (W-630LOQ); the answer's meaning is the planner's (W-598LOQ). Two groups are (14).`
     `func testingProblems(p Plan, page string, grouped bool) []string`: not `grouped` -> nil; not `TestsProductOK` -> `` "`tests_product` must be true or false: does the request ask to test or check a product" ``; not `TestsProduct` -> nil; else, in order, page not in `p.ExecutorPages` -> `fmt.Sprintf("`tests_product` is true: page %s goes in `executor_pages`", pyq(page))`; page in no `p.Checks[k].Pages` -> `fmt.Sprintf("`tests_product` is true: page %s goes among the pages of one checker in `checks`", pyq(page))`.
   - `checkPlan`: one line, `out = append(out, testingProblems(p, table[0].TestPage, known && grouped[p.Route])...)`, placed before the `executor_pages` loop; its comment says checks (1)-(17) and (19)-(21).
7. `free/run.go::newRunner`, after `r.index` is built: if `!slices.Contains(r.index, r.table[0].TestPage)` return `nil, local.PackageDefect(fmt.Sprintf("data/free-stages.yaml: test_page %q is not a page of data/craft-pages.yaml", r.table[0].TestPage))`. (Imports as needed; `local` is already imported in the package.)
8. Fixtures: `testdata/gates/ok/rec/plan.json` gains `"tests_product":true` and its `executor_pages` becomes `["deep-look"]` (read only by `gates_test.go::project`: Grep `ok/rec/plan\.json` over `factory/` 0 hits, control `ok/rec/work\.json` 9). Each stub plan on route `work_checked` in `testdata/stub/*.json` (12; answer.json, ask.json, sleep.json keep none): replace `\"route_why\": \"a result needs a checker\", ` with the same bytes plus `\"tests_product\": false, `. Then run `go test ./tools/free/ ./tools/rows/` from `factory/` and give the same field to every other plan fixture on a later route that now fails with (19) (inline plans in `gates_test.go` "T1 null lists ..." and any in `run_test.go`, `next_test.go`, `state_test.go`); name each in the report. `false` there is the run-level witness of E8.
9. `rows/testdata/briefs/golden.json`: each free_plan case (3; Grep `in two places, whatever else` finds 3) gains the slot `"test_page": [{"text": "deep-look"}]` and its `want` changes in exactly the two places of step 4. `rows/brief_test.go`'s comment over `TestGoldenBriefs` gains: free_plan cases are the mock's text with W-630LOQ's two edits (spec 20261217-plan-test-field).
10. `forge/mechanisms.json`: the row `factory/data/free-stages.yaml` gets in `protects` "..., and the craft page a plan holds when the request tests a product (`test_page`, W-630LOQ)"; a new row as section 5.

test: (strongest first; the builder writes them top down until its test lines reach its code lines)
1. `gates_test.go::TestCheckPlan`: `base()` gains `TestsProductOK: true` (`TestsProduct` false, so every existing row keeps its result) and `ExecutorPages: []string{"deep-look"}`; new rows: "19 absent, work_checked" (`TestsProductOK=false`) -> `` `tests_product` must be true or false``; "19 absent, work" (`Route="work"`, `Checks=nil`) -> "" (F6: the field is read on grouped routes only); "19 absent, answer" (`Route="answer"`, `Checks=nil`, answer "text") -> ""; "false not judged" (base) -> ""; "true valid" -> ""; "20 true, page not with the executor" (`ExecutorPages=["forms"]`) -> ``page 'deep-look' goes in `executor_pages` ``; "21 true, page in no group" (`Checks=[{forms}]`) -> `goes among the pages of one checker`; "14 true, page in two groups" -> `page 'deep-look' is given to two checkers`; "true on work, no page" (`Route="work"`, `Checks=nil`, `ExecutorPages=nil`) -> ""; "page from data" (a copy of the shipped table with `[0].TestPage="forms"`, `true`, base plan: deep-look with the executor, forms only in group 2) -> ``page 'forms' goes in `executor_pages` `` and no problem naming deep-look.
2. `gates_test.go::TestGates`: "T1 tests_product a string" (`{"goal":"g","route":"work","route_why":"w","risks":["r"],"actions":[{"id":"a1"}],"tests_product":"true"}`) -> `` `tests_product` must be true or false``; "T1 tests_product null" (same, `null`) -> same; "T1 valid" (the ok fixture, now `true`) -> "".
3. `gates_test.go`: a plan written before the update (`plan.json` of the ok fixture without `tests_product`): `readPlan` returns no problem and no `Malformed` entry, and `Gates[CheckForm]` (T3, a later stage's gate) returns nothing (E7; the resume past the gate row is `afterGate`, unchanged).
4. `free_stages_test.go::TestFreeStages`: the first row of every case carries `"test_page":"p"` except: "test_page absent on the first row" -> error `the first row needs test_page`; "test_page on a later row" -> error `belongs to the first row only`; the valid case also asserts `got[0].TestPage == "p"`. `TestShippedFreeStages` asserts `got[0].TestPage != ""`.
5. `walk_test.go::walkCases`: "test page outside the index" (`"test_page":"deep-look"` -> `"test_page":"nope"`) -> finding `test_page nope is not a page`; "test page absent" (`,"test_page":"deep-look"` -> ``) -> refused, `needs test_page`. `run_test.go`: a host package whose free-stages.yaml names `"test_page":"nope"` -> `newRunner` error holds `factory package defect` and `test_page`.
6. `next_test.go`: the led road gates the same field: the `patched` helper removes the stub bytes `\"tests_product\": false, ` from `happy` (as the existing `\"risks\":` patch does); three turns -> the last row is `dead_end` and its `why` holds `` `tests_product` must be true or false``.
7. `free/brief_test.go`: the planner's slots hold `test_page` equal to `shipped(t)[0].TestPage`; the free_plan performer row's text holds `%(test_page)s` and no `` `deep-look` `` literal.

### N2 measurement (the Lead or a measurer; after N1 merges)

owns: `measure/runs/20261217-plan-test-field/notes.md` (new). Behaviour is accepted only by these runs (BOOT); the brief's section "Check by measurement" is the plan:
1. Cheap: the planner alone on each request of `measure/free-path/route-set/`: per request the route, `tests_product`, `executor_pages`, the groups, T1 return or not, and whether the return was fixed. Read: field answered as the request reads; no page forced on a request the planner calls non-testing; a return fires on a missing page and the planner fixes it.
2. Three full U3 runs as n7-11..n7-13 on the new build: field value, `executor_pages`, groups, T1 return, U-D1/U-D3/U-D4, cost per session plus chat, time; against five times the free run's price and 760 s (brief). Each number carries its carrier (file or command).

## 4. Readers of every touched file

The Lead's context lines, each answered, then the ones the search added.

| file | reader | answer |
|---|---|---|
| assignments.yaml | `factory/START.md` | unchanged: names the file once (Grep `free_plan\|deep-look\|executor_pages\|assignments` -> line 8 `assignments` only) |
| | `cmd/factory/project.go` | unchanged: reads `part_grant` |
| | `free/brief.go` | changes in N1 step 5 (slot) |
| | `free/free.go` | unchanged: reads the `free` row |
| | tests: `rows/brief_test.go` + `golden.json` | changes in N1 step 9 |
| | tests: `free/brief_test.go` | changes in N1 test 7 |
| | `free/feed.go`, `free/run.go` (render via `Slots`), `free/state.go`, `rows/walk.go`, `rows/walk_data.go`, `rows/rows.go` | unchanged: other rows, or the row rendered through `Slots` |
| gates.go | `free/brief.go` (`routeSets`, `Plan`) | unchanged symbols; brief.go changes only for the slot |
| | `free/record.go` (`fault`, `maxRecord`) | unchanged |
| | `free/run.go` (`Gates`, `readPlan`, `droppedKnowledge`), `free/next.go`, `free/state.go`, `free/save.go`, `free/feed.go` (`Plan`) | unchanged: `Plan` gains two fields nobody else reads |
| | `free/gates_test.go`, its ok fixture | changes in N1 |
| free-stages.yaml | `rows/free_stages.go` | changes in N1 step 2 |
| | `rows/package.go` | unchanged: lists the file with W-608LOQ and reader `rows` |
| | `rows/walk.go` | changes in N1 step 3 |
| | `forge/FACTORY.md` | unchanged: its section 11 table lists numbers (groups_max) and section 3 describes the stages; a page id is no number and T1's checks are not described there |
| | `forge/mechanisms.json` | changes in N1 step 10 |
| | `rows/walk_data.go::walkLaunches`, `cmd/factory/project.go::freeToolWords` (`FreeStages`) | unchanged code; a table without `test_page` now refuses there too (`project.go` wraps it as `PackageDefect`) |
| | `free/brief.go::freeTable`, `free/run.go::newRunner` | change in N1 steps 5, 7 |
| | `free/run_test.go::TestRenamedReorderedTablesSameRuns` (copies and renames `"free_` ids) | unchanged: `test_page` value holds no `"free_` |
| | `rows/free_stages_test.go`, `rows/walk_test.go` | change in N1 tests 4, 5 |
| stub fixtures | the stub host of `run_test`, `next_test`, `stub_test` | changes in N1 step 8 (the field only) |
| mechanisms.json | `forge/tools/size_ratchet.py` (`ci:size`) | reads the new row: complete six answers required |

Blind spots (critic.md, Review form and plan gate), searched over `dispatch.py::READER_ROOTS` less `RECORDS` (`forge/`, `factory/`, `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md`; less `forge/specs/`, `forge/owner-words.yaml`, `forge/worklist.yaml`, `logs/journal/`), Grep, case-insensitive:
- Pattern `free-stages|FreeStages\(|FreeStage\{`: `factory/` 43 hits in 13 files (all in the table above); `forge/` less records: FACTORY.md 2, mechanisms.json 1. Pattern `free-stages|in two places|not both|checkPlan|tests_product|test_page` over `.claude/`: 0 (control: adding `readers search` -> critic.md 1). Over `.github/`: 0 (control `all-green` -> ci.yml 2). `measure/tools/` for `plan\.json|executor_pages|deep-look`: 0 (control: `import` -> arm.py, chat_gateway.py, price.py hits): no measure tool parses `plan.json`.
- Transitive readers: `Plan` consumers (run, next, state, save, feed, brief) and `FreeStage` consumers (`routeSets`, `roleOf`, run.go, `checkLaunches`): listed above, unchanged.
- A built name: `table[freeRow](r, "free-stages")` builds the file name; the stem `free-stages` was searched.
- A pinned VALUE the plan changes: the sentence. Grep `in two places, whatever else` over the repo: assignments.yaml 1, golden.json 3 (changes, step 9), `measure/free-path/road/stages.py` 1 (the mock at fd35e9c, outside READER_ROOTS: unchanged by design, the golden's comment says so), the brief 1 (a record). The id `deep-look` in assignments.yaml: 1 line (Grep count), replaced by the slot.
- Short stem: none used. Prose out of scope: `forge/specs/20261216-free-stages-plan.md` section 2 lists T1 (1)-(17) -- a record, not edited; this spec is the carrier of (19)-(21).
- Stale base: `base <sha8> is origin/main` -- environment check is outside this role's tools -- a tier with Bash is needed.

## 5. Mechanism row (forge/mechanisms.json, Cost of a mechanism)

`{"id": "gate:T1:test-page", "protects": "a free plan that answers tests_product true on a route with checkers holds the craft page of free-stages.yaml's first row (test_page, today deep-look) with the executor and in exactly one checker group, so a request to test a product is not checked without that look (W-630LOQ); the answer's meaning stays the planner's (W-598LOQ)", "origin": "n7-13: no checker held deep-look or manual-pass and U-D4 was missed; deep-look in a checker group in 4 of 9 n7 plans (n7-12, n7-5e, n7-8p, n7-9); road mock r30, r32, r44-r46, r50 (forge/specs/20261217-plan-test-field-brief.md)", "cost": "one boolean per plan from the planner; at most one T1 return turn when the page is missing; on a second miss the existing T1 dead end (retry, stop)", "pays": "the planner (one field, at most one return turn); the person waits for that turn", "detector": "<per F5>", "skip": "T1 runs at the planner's exit on both roads: free run and free next call runner.gate -> Gates[plan_form] -> checkPlan -> testingProblems; TestCheckPlan rows (19)-(21) run in the go-test and go-windows jobs on pushes and pull requests"}`

Commit axis block (forge/siblings.md): `axis 1: covered -- one road: run and next reach T1 through runner.gate; the brief through Slots`.

## 6. Forks (questions; the spec runs on each recommendation)

- F1 where the page row lives. (A) `free-stages.yaml` first row, column `test_page` -- recommended: T1 (`Gate` already takes the table), the planner brief (`planner(table)`) and the walk read it with no signature change; one reader `rows.FreeStages`. (B) a flag on the page's row in `craft-pages.yaml`: T1 receives only page ids, so `Gate`'s signature changes; craft-pages has many readers (collect, save, record, pages_check). (C) a field on the free_plan performer row of `assignments.yaml`: T1 does not read assignments. The places (executor and exactly one checker) are not data: W-630LOQ's `asked` fixes them; the brief's item 3 ("and where") reads wider than the owner's variant -- reported, decided by the owner's text.
- F2 the page id in the planner text. (A) slot `%(test_page)s` filled from the same row -- recommended: one source; `RenderBrief` refuses a slot left unfilled or unused, so text and code cannot drift. (B) keep the literal `deep-look` and add a walk check that the text names `test_page`: two carriers of one fact.
- F3 `test_page` absent. (A) the reader refuses the table (a never-empty row with its guard, as "no row has groups_max") -- recommended. Cost: every test table's first row carries the column (N1 test 4). (B) optional, absent = no page required, said in the gate row: a silent weakening when the column is lost.
- F4 a `test_page` the craft index lacks. (A) walk finding at build plus `newRunner` refusing with `PackageDefect` at start, both roads -- recommended. (B) walk only: an edited install would make T1 demand a page that (13)/(17) refuse, a loop to a dead end. (C) a T1 problem to the planner: a refusal with no door the planner can use (RULES Refusals and doors), not offered.
- F5 the detector the new row names (COORDINATOR Cost of a mechanism: a row with none is a wish). (A) one calibration row in `forge/calibration.md` (the Lead's file; caught case n7-13): weekly, over the window's free records, count plans with `tests_product` true on `work_checked` whose page is missing from `executor_pages` or from every group (0 while T1 holds) and plans with the field absent -- recommended. (B) `detector: none -- ...` said plainly until N2 shows a leak. The builder writes the row as the Lead rules; unruled, (B)'s text with "calibration row: F5 open".
- F6 a gap met in reading, outside this node's scope (`siblings: T2-T4 not touched`): `run.go::takeover` -> `afterGate` resumes past the last gate row whatever its `problems`; a runner that dies between T1's gate row and its dead end lets a failing plan go on, and T2-T4 lose their debt rows the same way (read in code, not reproduced by a run: estimate, not verified). (A) a separate node for all four gates (afterGate reads the gate row's problems and re-enters the leftover handling) -- recommended. (B) fix T1's half in N1: splits a twin across two changes.

## 7. Small choices closed by the designer

- Names `tests_product`, `test_page`; checks numbered (19)-(21) after (18) `droppedKnowledge`; `Plan` fields `TestsProduct`, `TestsProductOK` (the `Knowledge`/`KnowledgeOK` pattern), read by a type assertion, so `null` and a string read as absent.
- Scopes: the field on `known && later[route]` (the scope of (6), (7)); the page on `known && grouped[route]` (the scope of (9)).
- Exactly one group: (21) checks "at least one", (14) already refuses two; no second check of one fact.
- The field's line goes right after `route_why`; its description names no route.
- "not both" stays: the text's own idiom ("no page goes to both" one sentence earlier); (21)'s text says "one checker".
- Problem texts as in N1 step 6: field and page by id, no file path.
- The ok fixture carries `true` (a file-level valid plan); stub plans carry `false` (the run-level E8 witness; their pages and groups untouched).

## 8. DoD

(a) from `factory/`: `go test ./tools/free/ ./tools/rows/` green (the narrow target; the full sets run on CI); go-test and go-windows green on the PR.
(b) the W1 walk (forge/ci-jobs.json row, run as it says) has no finding on the shipped tree.
(c) one commit holds steps 1-10; a one-off script (output in the report) shows the new assignments.yaml equals the base with A->A+B and C->D applied, each anchor found once; the same for each free_plan `want` of golden.json, plus its added slot.
(d) `grep -rn deep-look --include=*.go factory/tools factory/cmd | grep -v _test.go` -> 0 lines (positive control: the same without `grep -v _test.go` -> hits in gates_test.go).
(e) Grep `deep-look` in `factory/data/assignments.yaml` -> 0; Grep `%\(test_page\)s` there -> 1; Grep `test_page` in `factory/data/free-stages.yaml` -> 1.
(f) `python -B forge/tools/size_ratchet.py` green with the new row and the edited one.
(g) the commit names the invariants of 1.2 and how each is kept, the axis block of section 5, the fixtures changed (N1 step 8), and no Cyrillic in `factory/` or the commit text.
(h) N2 notes written with the brief's two checks; the change is accepted on them.

## 9. Trail

### 9.1 Read

The brief; `factory/RULES.md` whole; `factory/tools/free/gates.go` whole; `free/brief.go` whole; `rows/free_stages.go` whole; `free/gates_test.go` whole; `rows/free_stages_test.go` whole; `rows/brief_test.go` (TestGoldenBriefs); `rows/walk.go` (Walk, walkFree, walkFreeBriefs); `rows/walk_test.go` (walkCases); `rows/pages.go::readPages`; `free/run.go` (newRunner, stages, takeover, afterGate, afterDeadEnd, readPlan, predicate, problems, gate, planLeft); `free/next.go::gateHanded`; `free/next_test.go` (TestNextReturnsOnceThenDeadEndsDebtsAndDrops); `free/run_test.go::TestRenamedReorderedTablesSameRuns`; `free/state.go::handed`; `cmd/factory/project.go::freeToolWords`; `rows/walk_data.go::walkLaunches`; `rows/rows.go::checkPlanData`; `rows/brief.go::RenderBrief`; `local/refusal.go::PackageDefect`; `factory/data/free-stages.yaml`; `assignments.yaml` (the free_plan performer row, `part_checkers`); `craft-pages.yaml` (`deep-look` row); `golden.json` (a free_plan case); `testdata/gates/ok/rec/plan.json`; `forge/specs/20261216-free-stages-plan.md` (section 2 T1 list, section 3a, fork F); `forge/specs/20261217-entry-command-spec.md` (form); frame spec `forge/specs/20261125-forge2-light-factory-spec.md` variety walk; `forge/mechanisms.json` (rows free-stages.yaml, gate:T1, header rows); `forge/COORDINATOR.md` (Cost of a mechanism); `forge/siblings.md`; `forge/calibration.md` (rows 40-58); `forge/FACTORY.md` (sections 3, 11); `forge/owner-words.yaml` (W-630LOQ, W-598LOQ, W-586LOQ, W-600LOQ heads); `.claude/agents/critic.md` (readers lines); `forge/tools/dispatch.py::READER_ROOTS`.

### 9.2 Facts added by the designer (Grep or Read; no shell)

- The free_plan sentence and the field template: `assignments.yaml` row `"kind": "performer", "stage": "free_plan"` (Read).
- Sentence copies: Grep `in two places, whatever else` -> assignments.yaml 1, golden.json 3, measure/free-path/road/stages.py 1, the brief 1.
- `deep-look` in assignments.yaml: Grep count 1 line.
- ok plan fixture readers: Grep `ok/rec/plan\.json` over `factory/` -> 0; control `ok/rec/work\.json` -> 9 files.
- Plan fixtures with a route: Grep `\\?"route\\?":` over `factory/` -> 33 hits in 21 files (gates_test 6, run_test 1, save_test 6, 13 stubs, ok plan, rows briefs record plan and golden 3, assignments 1, record-schema 1 (the story record, not the free plan)).
- Schema literal `free-stages/1`: free-stages.yaml 1, free_stages.go 1, free_stages_test.go 7.
- Both roads build through `newRunner`: Grep `newRunner\(` (non-test) -> `next.go::next` and `run.go::runStages` (one call each).
- Page ids are not `identifier`s: `rows.go` `identifier` is `^[a-z][a-z0-9_]*$`; `deep-look` holds a hyphen, so `test_page` is checked for non-blank and no whitespace, and against the index by the walk.
- `wc -c` of this file: not measured (no shell) -- estimate under 40,000 bytes; the Lead runs `wc -c forge/specs/20261217-plan-test-field-spec.md`.

### 9.3 Contradictions in the brief

- "row kind free_plan": the carrier has kind `performer`, stage `free_plan` (and `part_knowledge_field`, `part_checkers` with stage `free_plan`); the edit is the performer row.
- Item 3 "which page ..., and where, is a package data row" against item 2 and W-630LOQ's `asked`, which fix the places: decided by the owner's text (F1).
- The golden test's contract "must equal the mock's text": the three free_plan cases now differ from the mock (fd35e9c) by the two edits, by design; said in its comment.

### 9.4 Similar (twins and analogs, not widened)

- `part_checkers` ("A request whose result is requirements gets one checker group: never none, never two."): a planner rule nothing holds, the same class as this brief's cause; not in this scope (owner decision).
- "one page as a rule" for `executor_pages` and "About %(pages)d pages a checker": advice by design (W-594LOQ), not holes.
- F6: `afterGate` past a failing gate row, T1-T4 alike.

## 10. Lead's rulings on the forks (17.12.2026)

F1 (A), F2 (A), F3 (A), F4 (A): as recommended. F5 (A): one calibration row in `forge/calibration.md`, written by the Lead in the commit that lands N1; the mechanism row's `detector` names it. F6 (A): a separate work-list node for `afterGate` over T1-T4, not in N1. The brief's "and where" is read as W-630LOQ's text: executor and exactly one checker are fixed, only the page id is data.
