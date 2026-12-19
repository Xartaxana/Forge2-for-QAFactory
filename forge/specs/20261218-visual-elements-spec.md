# Spec: a planner field for what a person sees, tied to the manual-pass page (L-504LOQ)

Author: the Lead, session 81af7cf6, 18.12.2026. Card: L-504LOQ (source owner W-637LOQ, shape W-638LOQ, discovered from L-497LOQ). Drafted by the Lead with a `dispatch_skipped` (`designer: `) line: same shape as L-497LOQ/L-502LOQ, whose texts and code the Lead already holds.

## 1. Why

The owner's words W-637LOQ (verbatim): «У нас есть вопрос при планировании «тестирование ши это» и он закреплён кодом. Давай сделаем вопрос про то есть ли визуальные элементы которые увидит человек. Если есть то должна быть страница ручного прохода.»

Shape accepted by her (W-638LOQ, «Да, делай так»):
- a second planner field, held by code like `tests_product`;
- when BOTH `tests_product` and the new field are true, the plan gives the manual-pass page to the executor AND to one checker group, the same tie `deep-look` has now;
- the rule does not apply to "write autotests" requests (`tests_product` false);
- then: this spec, a plan critic, a planner-only check, a U3 series of three.

Measured premise (the nine plans of the U3 series n7-17..25, `.light-factory/free/r-*/plan.json` under `/home/user/mybooks-runs/<id>/free+factory/test-automation-framework/`, read by a one-line python over `executor_pages` and `checks[].pages`):
- all nine answered `tests_product` true;
- `manual-pass` was in `executor_pages` in 0 of 9;
- `manual-pass` was in some checker group in 6 of 9; no group held it in n7-17, n7-23, n7-24.

The product under test has screens in every one of these requests, so under this card all nine would have held `manual-pass` in both places.

## 2. The change

### 2.1 Data: `factory/data/free-stages.yaml`

The first row gains one key next to `test_page`:
`{"id":"free_plan",...,"test_page":"deep-look","view_page":"manual-pass"},`
No other row changes. Like `test_page`, `view_page` lives on the first row only, so no page id is a literal in code.

### 2.2 Rows: `factory/tools/rows/free_stages.go`

- `FreeStage` gains `ViewPage string` (first row only: the craft page a plan holds when it answers `tests_product` and `person_sees` true, W-637LOQ); `freeRow` gains `ViewPage *string` with json key `view_page`.
- `testPageRowProblem` checks both keys by the same rule: the first row needs each (non-empty, no whitespace); a later row must not carry either. One helper takes the key name and the pointer, so the two keys share one code path. Messages:
  - "the first row needs view_page: the craft page a plan holds when the plan answers `tests_product` and `person_sees` true"
  - "view_page belongs to the first row only"
  - the `test_page` messages stay byte-equal.
- `FreeStages` copies `ViewPage` like `TestPage`.
- `TestPageProblem` checks both pages against the craft ids, `test_page` first; the view message is "free-stages.yaml: view_page %s is not a page of craft-pages.yaml". The function keeps its name and its two callers (walk.go, run.go) need no change.

### 2.3 Plan reading and gate T1: `factory/tools/free/gates.go`

- `Plan` gains `PersonSees, PersonSeesOK bool` (OK false when the field is absent, null or not a boolean), read next to `tests_product`: `pl.PersonSees, pl.PersonSeesOK = m["person_sees"].(bool)`.
- `testingProblems(p Plan, test, view string, grouped bool)`; the call site in `checkPlan` passes `table[0].TestPage, table[0].ViewPage`.
- Order of checks, all on a route with checkers only:
  1. `tests_product` not a boolean: the current message, byte-equal; nothing else is checked.
  2. `tests_product` false: nothing (the autotest case, W-638LOQ; `person_sees` is not read at all, whatever it holds).
  3. `tests_product` true: the current two `test_page` messages, byte-equal, as now.
  4. and `person_sees` not a boolean: "`person_sees` must be true or false when `tests_product` is true: true when what the request asks to test includes something a person sees or reads (a screen, a page, a message, an email, a document), otherwise false".
  5. and `person_sees` true: the same two checks for `view`, with messages
     - "`tests_product` and `person_sees` are true: page %s goes in `executor_pages`, and it also stays among the pages of one checker in `checks`"
     - "`tests_product` and `person_sees` are true: page %s goes among the pages of one checker in `checks`, and it also stays in `executor_pages`"
- The two held-page checks are one helper called twice (page, lead-in), so the rule lives once; it may share the group with `test_page` or sit in the other group.
- The doc comment of `checkPlan` names the new checks (27) and (28) after (26); the comment of `testingProblems` says what each part is and cites W-637LOQ.

### 2.4 Planner brief: `factory/data/assignments.yaml`, row free_plan

Two substring edits; the rest of free_plan stays byte-equal.
1. After the `tests_product` field line, a new field line:
   `\n \"person_sees\": <true or false, needed when tests_product is true: true when what the request asks to test includes something a person sees or reads (a screen, a page, a message, an email, a document), otherwise false>,`
   (in the YAML's escaped form, same as the neighbouring lines).
2. After the tie sentence that ends "taking it out of either place fails the plan.", one sentence:
   ` A plan that answers both \`tests_product\` and \`person_sees\` true also has the page \`%(view_page)s\` in the same two places at once, by the same rule.`

### 2.5 Brief fill: `factory/tools/free/brief.go::planner`

`f.out["view_page"] = table[0].ViewPage`, next to `test_page`.

## 3. Error direction and awkward inputs

| request (product has) | tests_product | person_sees | manual-pass required |
|---|---|---|---|
| "test the password reset" (web pages, an email) | true | true | yes |
| "check the REST API of orders" (no screen named) | true | false | no |
| "check the PDF report export" (a document a person reads) | true | true | yes |
| "check that the nightly job writes the rows" | true | false | no |
| "write an autotest for this bug" | false | not read | no |
| "test feature X and cover it with autotests" (a web screen) | true | true | yes |
| ungrouped route (answer, work) | any | any | no (as for test_page) |

Directions:
- **A product with a screen answered false**: manual-pass is not required, and a defect only a person's look finds can be missed. This is the worse direction and the leak T1 cannot see; its detector is the K18 extension (section 4). The meaning text says "includes something", so one screen in the scope is enough for true.
- **No screen answered true**: manual-pass is held needlessly; extra cost, nothing missed.
- `person_sees` present but `tests_product` false: ignored, no message (an autotest request is not made to answer it).
- `person_sees` a string, null or absent while `tests_product` true: message (4), a T1 return turn, the same as a non-boolean `tests_product`.
- `view_page` equal to `test_page` in the data: legal; both checks pass on the one page.
- Page cap: "About %(pages)d pages a checker" stays as it is; the tie can add one page to a group; that is allowed by "more only when the group's meaning needs it".

Not tuned to the measured project: the text names no product, screen or defect; "something a person sees or reads" holds for any product with a user interface, a document or a message.

## 4. Siblings (fix the class)

- `forge/mechanisms.json`:
  - row `factory/data/free-stages.yaml`: the protects clause names `view_page` too (card L-504LOQ);
  - row `gate:T1`: the protects clause adds "and on `person_sees` true too, the craft page view_page (today manual-pass) the same way, so a product a person sees is not checked without a manual pass (card L-504LOQ)"; its cost adds "one more boolean when tests_product is true"; its detector names the K18 extension.
- `forge/calibration.md` K18: the detector also counts plans with `tests_product` and `person_sees` true lacking `view_page` in `executor_pages` or in every group (0 while T1 holds), plans with `tests_product` true and `person_sees` absent, and plans with `person_sees` false whose request's subject has a screen, page, message or document a person sees, judged against `request.md` (a finding against L-504LOQ). Column 1 cites the premise of section 1 (manual-pass with the executor in 0 of 9, in a group in 6 of 9).
- `factory/tools/rows/testdata/briefs/golden.json`: the three free_plan `want` strings take the two substring edits of 2.4; the comment in `factory/tools/rows/brief_test.go` naming the expected value's source gains "and L-504LOQ's edit (spec 20261218-visual-elements)".
- Fixtures with `tests_product` true must now answer `person_sees`, or T1 fails them: `factory/tools/free/testdata/gates/ok/rec/plan.json` and the plan helper of `factory/tools/free/gates_test.go` gain `"person_sees":false` (their meaning stays: they test other checks). Every stub under `factory/tools/free/testdata/stub/` answers `tests_product` false, so none changes (measured: 12 of 12 false by grep).
- Not siblings, no edit: `factory/data/gate-rules.yaml` T1 (names no field; checked by grep of `tests_product` over factory/data: only assignments.yaml and free-stages.yaml), craft-pages.yaml (both pages already listed), walk.go and run.go (they call `TestPageProblem`, which now checks both), history specs and reviews.

## 5. Tests

- `factory/tools/rows/free_stages_test.go`: rows for `view_page` absent on the first row, empty, with a space, and on a later row; the existing rows' row builder gains `"view_page":"q"` on the first row.
- `factory/tools/rows/walk_test.go`: "view page outside the index" (`"view_page":"manual-pass"` -> `"view_page":"nope"`, want "view_page nope is not a page") and "view page absent" (refused, want "needs view_page").
- `factory/tools/free/gates_test.go` TestCheckPlan rows:
  - (27) `tests_product` true, `person_sees` absent -> message (4); and `person_sees` a string -> the same; `tests_product` false with `person_sees` absent -> no message;
  - (28) both true, view page missing from `executor_pages` -> the first view message; missing from every group -> the second; present in both -> none; `person_sees` false with the view page nowhere -> none;
  - an ungrouped route with both true and no view page -> none.
- `factory/tools/free/brief_test.go`: the planner fill holds `view_page` equal to the table's.
- `factory/tools/free/run_test.go`: one row like the test_page one: a `view_page` the index lacks is a package defect at start.

## 6. Owns, DoD

- owns:
  - factory/data/free-stages.yaml
  - factory/data/assignments.yaml
  - factory/tools/rows/free_stages.go
  - factory/tools/rows/free_stages_test.go
  - factory/tools/rows/walk_test.go
  - factory/tools/rows/testdata/briefs/golden.json
  - factory/tools/rows/brief_test.go
  - factory/tools/free/gates.go
  - factory/tools/free/gates_test.go
  - factory/tools/free/testdata/gates/ok/rec/plan.json
  - factory/tools/free/brief.go
  - factory/tools/free/brief_test.go
  - factory/tools/free/run_test.go
  - forge/mechanisms.json
  - forge/calibration.md
- estimate: 60 nonblank code lines (non-test Go about 30, tests about 30).
- DoD:
  - the texts of section 2 as written, `test_page` texts byte-equal;
  - a short python check quoted in the hand-back: the old free_plan text with exactly the two substring edits of 2.4 equals the new one, and the same for each golden `want`;
  - `go test ./tools/rows/... ./tools/free/...` from factory/ passes (the race run stays on CI);
  - `python -B forge/tools/ci.py --only go-dead --base <base> --head HEAD`, the same for go-crap, go-errcheck, refs and pages, all pass;
  - no Cyrillic in factory/.
- Behaviour check, by the Lead after merge, planner alone (`measure/runs/20261217-plan-test-field/planonly.py` road): the U3 request three times, c1, c5, w7, the mixed request once each (expect `person_sees` true and manual-pass in both places, T1 passing with no stop), bugtest1 and c2 (expect `tests_product` false, no manual-pass required). Then a U3 series of three (about 7 USD), scored against the key by the Lead.

## 7. Readers of the touched files

- File readers: `python -B forge/tools/dispatch.py context --all --owns factory/data/free-stages.yaml factory/data/assignments.yaml factory/tools/rows/free_stages.go factory/tools/free/gates.go factory/tools/free/brief.go factory/tools/rows/testdata/briefs/golden.json forge/mechanisms.json forge/calibration.md` at fc1d633a:
  - free-stages.yaml: 5 (run_test.go, free_stages_test.go, rows/package.go, rows/walk.go, forge/FACTORY.md); FACTORY.md and package.go name neither test_page nor deep-look (grep -i, 0 hits), so no edit;
  - assignments.yaml: 14 (START.md, cmd/factory/project.go, collect_test, exit_check check_test, brief_test, free.go, run_test, state_test, rows/assignments.go and its test, rows/package.go, rows_test, walk.go, one archive review): they read the file as a table, not the free_plan text, except brief_test via golden.json;
  - free_stages.go: 0; gates.go: 1 (record.go: reads Plan, not the new fields); brief.go: 0;
  - golden.json: 2 (free/brief_test.go, rows/brief_test.go);
  - mechanisms.json: 53, calibration.md: 59 (rule files, tools that read the table form, archive); the edits keep the row form.
- Changed names, `grep -ril` over factory, forge, .claude less archive, specs and logs: test_page 13 files, tests_product 23, TestPageProblem 4, testingProblems 2 (the positive control); view_page 0, person_sees 0 (new names, no collision).

## 8. Revision r2 (plan review t-10452LOQ, `forge/specs/reviews/20261218-t-visual-elements-plan-review.md`)

This section overrides sections 1-6 where they differ.

### 8.1 F1: project differs, free agent

- `project differs:` n/a -- package-internal. `person_sees`, `view_page` and the new T1 messages live in the free record's plan form and the package's own table; no project format is read or imposed. Which page is tied is data (`view_page`), and whether a request's subject is shown to a person is the planner's judgment (W-598LOQ), never a list a project must fit.
- `free agent:` not worse. Cost: when both answers are true the executor brief takes manual-pass.md whole (12,798 bytes by `wc -c`, beside deep-look.md 9,651), and one checker group holds one more page. What it gives: a product a person sees is walked as its person walks it, by the executor and by one checker (the 0 of 9 executor premise of section 1). An agent-led free request reads the same planner text and passes the same T1, so it gets the same tie.

### 8.2 Meaning text (F7)

The one meaning, used in the brief's field line, in message (4) and in the section 3 table:
"true when what the request asks to test includes something shown to a person who uses the product (a screen, a page, a message, an email, a document); output only a program reads is false"

- Field line (2.4 edit 1): `"person_sees": <true or false, needed when tests_product is true: true when what the request asks to test includes something shown to a person who uses the product (a screen, a page, a message, an email, a document); output only a program reads is false>,`
- Message (4): "`person_sees` must be true or false when `tests_product` is true: true when what the request asks to test includes something shown to a person who uses the product (a screen, a page, a message, an email, a document); output only a program reads is false"
- Section 3 row "check the REST API of orders": false (its output is read by a program); "check the PDF report export": true.

### 8.3 Planner and executor texts (F6, F2)

Third and fourth substring edits in assignments.yaml; with the two of 2.4 these are all the edits:
3. free_plan `executor_pages` line: "one page as a rule, empty when none is needed" -> "one page as a rule beyond the pages the rule below requires, empty when none is needed".
4. part_exec_pages: "## Your page for the whole request, handed whole\n\nIts way of looking holds across every action" -> "## Your pages for the whole request, each handed whole\n\nEach page's way of looking holds across every action" (the `\n` as escaped in the YAML).

golden.json:
- each of the three free_plan cases gains the slot `"view_page":[{"text":"manual-pass"}]` beside `test_page` (RenderBrief refuses an unfilled slot);
- their `want` strings take edits 1-3, with `manual-pass` where the template has `%(view_page)s`;
- every case whose want holds the part_exec_pages text (4 hits) takes edit 4.
- The DoD python check: the old text with exactly these edits equals the new, for free_plan, part_exec_pages and each touched want (wants compared with the slot filled).

### 8.4 Rows code (F9)

- `TestPageProblem` is renamed `TiedPagesProblem`; its doc names both pages; it checks `test_page` then `view_page`. walk.go and run.go change only the call name (owns gain both).
- The shared first-row helper takes the key name, the pointer and the meaning tail, so both `test_page` messages stay byte-equal and the `view_page` message reads "the first row needs view_page: the craft page a plan holds when the plan answers `tests_product` and `person_sees` true".

### 8.5 Edges added (F8, F10)

- `view_page` equal to `test_page` and the page missing: the plan gets both message pairs for the one page; accepted (a data choice nobody ships; the messages are still true).
- A plan written before the field (an old record resumed under the new code) with `tests_product` true reaches message (4): one return turn, the safe way.
- Invariants touched and holding (frame spec): AR-9 (each new refusal names its door), AR-10 (the tie is in the planner's brief before work), AR-19 (the check stays inside T1 of gate-rules.yaml), AR-27 (an absent `person_sees` never passes). The commit names them.

### 8.6 Tests (F3, F4, F5), replacing section 5

- gates_test.go: `base()` gains `PersonSeesOK: true` (PersonSees false), so "true valid" stays green; `planWith` unchanged.
- (27) in TestCheckPlan: `tests_product` true, `person_sees` absent (PersonSeesOK false) -> message (4); `tests_product` false with `person_sees` absent -> none. The "a string" case is one TestGates JSON row at the readPlan door, like the existing "T1 tests_product a string" row.
- (28) in TestCheckPlan, on `alt` with `alt[0].ViewPage = "p3"` (the index stays `{"deep-look","forms","p3","p4"}`; this is also the page-from-data control): both true, p3 missing from `executor_pages` -> the first view message naming 'p3'; missing from every group -> the second; present in both -> none; `person_sees` false with p3 nowhere -> none; an ungrouped route with both true and p3 nowhere -> none. No want names 'manual-pass'.
- free_stages_test.go: rows for `view_page` absent on the first row and on a later row; the row builder gives the first row `"view_page":"q"`; the copy assertion also checks `got[0].ViewPage == "q"`. No "empty"/"with a space" rows (the shared helper's branch is held by the test_page rows).
- walk_test.go: "view page outside the index" and "view page absent", as in section 5.
- brief_test.go (free): the planner fill holds `view_page` equal to the table's.
- No run_test.go row (cut by F5: the call is proven by the test_page row and the walk row).

### 8.7 Owns (r2)

factory/data/free-stages.yaml, factory/data/assignments.yaml, factory/tools/rows/free_stages.go, factory/tools/rows/free_stages_test.go, factory/tools/rows/walk.go, factory/tools/rows/walk_test.go, factory/tools/rows/testdata/briefs/golden.json, factory/tools/rows/brief_test.go, factory/tools/free/gates.go, factory/tools/free/gates_test.go, factory/tools/free/testdata/gates/ok/rec/plan.json, factory/tools/free/brief.go, factory/tools/free/brief_test.go, factory/tools/free/run.go, forge/mechanisms.json, forge/calibration.md.

Not taken now (the critic's fork): a table of tied pages `{page, when: [fields]}`; with two tied pages it is not yet a class.
