# Review t-10380LOQ: NB record, index and slots (d21c072a..ba04d011)

Critic, 16.12.2026. Spec: part B NB, part C section 2 NB delta, the Lead's rulings (1)-(4) of the dispatch. Tree: clone `scratchpad/t-10380LOQ-1` at ba04d011.

## Verdict lines

- free/record.go (Open, read): fit_with_fixes -- F6, F7
- free/brief.go (Slots, CheckSlots, knowledge, results): blocker -- F1 (a missing page becomes an empty page); F3, F4, F5 fix before merge
- pages_check/selfcheck.go (OutcomeParagraph): fit -- reuses pageHeading/sectionEnd; one duplicated expression (DUPLICATION line)
- factory node (`project differs:`, `free agent:`): blocker -- F2
- tests (Q5): fit_with_fixes -- 3 probes, 3 survived (T1-T3); T4-T6
- one road: fit -- no language, project or host name in a branch; the host is read only through `hostadapter.Proven` (adapter.go:422); stage-id literals are a closed-variety finding (F4), not a project exclusion
- VARIETY: fit_with_fixes -- F1 is a silent default; F8 is the Lead's decision
- architecture: fit_with_fixes -- one writer per file kept (each file written once through `Store.Create`, O_EXCL); one reader each for index (`pagescheck.ReadIndex`), knowledge (`knowledge.*`), stage rows (`rows.FreeStages`), plan (`*Plan` from NG, no second parser); paths through `paths.Rel` (B-11); every read has a producer (request/pages/index: Open; work.json: executor; `checks/<n>.said.md`: N4a `writeSaid`, nodes "N4a" feed.go); AR-1 Closed variety broken (F4); invariants not named in the commit (F2)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F6; OutcomeParagraph's heading-name expression `strings.TrimSpace(strings.TrimPrefix(src[pos[0]:pos[1]], "## "))` is a copy of selfcheck.go:69 (renderSection) at :157: extend with one shared helper. No second reader found: grepped `OpenRoot(.*Package` (keys.go:52, brief.go:173, record.go:51: idiomatic opens, not readers), callers of `FindAssignment`/`RenderBrief`/`FreeStages`, `"Outcome"` parsers (selfcheck.go:73, :157 only); path resolver: `paths.Rel` only; refusal-text builder: none in the diff
- CODE QUALITY: fit_with_fixes -- F5; unread results brief.go:159 (`row, _` -- a missing performer row surfaces as "unused slots", a lying message), record.go:69 (`name, _ := PagePath` -- an invalid file is refused as "unreadable", safe but misnamed), brief.go:126 (F1)
- hygiene: fit -- the new files are LF like their neighbours (`grep -c $'\r'`: 0 in brief.go, record.go, gates.go, selfcheck.go)
- class completeness: walked: every record read in slots (request.md refuses; execute pages refuse; said optional by design; work.json falls back as the mock does; free_check page -- F1, the one leftover); every Open refusal (S7); knowledge slot per stage x store state (empty, rows, multi-line row); neighbours in the same artifact: knowledge.go::index (F3, another node's file)
- failure_class: capability
- probe: 3 run, 3 survived (T1-T3)

## Findings

F1 (blocks merge). brief.go:126 `t, _, err := rec.read(s, "pages/"+group[0]+".md")` drops `found`. Input: checker 1's first page file absent -> `CheckSlots` returns no error and `page` = "...This is page 1 of 2...\n\n### Page deep-look\n\n" (S2): the checker is handed an empty page as if whole. free_execute's `text` closure (brief.go:84-87) refuses the same case. Fix: refuse a missing page the same way (reuse the closure's refusal).

F2 (blocks merge). `git log -1 --format=%B ba04d011` = title + trailers only: no `project differs:`, no `free agent:`, no invariants touched and how kept (Common, "The commit message carries..."). The NB card has the answers (S8P clauses "record place", "Knowledge -- every stage"; S8F); NG's 0cf253cb and 72ede617 carry them. Fix: amend the message (unless the builder's hand-back, not attached here, carries them).

F3 (fix before merge; residual is another node's). brief.go:240 counts rows by `rowLine` over `Index(s)`. Input: one live note `"line one\n- KN-9: looks like a row"` -> pointer "All project knowledge (2 rows)" (S1). Surface: newline inside a row text. Root: knowledge.go:474-486 `index` promises "one line per live row" but keeps the text's line breaks; `valid` (knowledge.go:248-262) admits them. The same break gives the planner a fake index line `- KN-9: ...`. NB cannot fix it inside its owns. Proposed node P-NB1 (owner: NS, the next writer of knowledge.go per part C section 4): `index` folds the line breaks of a row's text; row: a note holding "\n- KN-9: x" -> one index line, pointer 1. The coordinator of the tier opens it.

F4 (fix before merge, AR-1). Stage ids as code literals: brief.go:52, 69, 94, 105, 115, 133, 228, 235, 242, and part lookups at 101, 103, 111, 122, 130, 145, 147, 201. Input: a data-only rename of `free_final` in free-stages.yaml and its assignments rows -> walk green, `Slots` -> `brief: "<new>" is no free stage`, the stage cannot start. R1 edge "no ... stage id as a code literal outside data (AR-1)"; part A section 1 "Closed variety". Road: part rows by `stage.ID`; fill a slot only when the stage's performer row names it; the checker number by `GroupsMax > 0` (NG's `routeSets`, gates.go:184); planner = first table row, final = last (NG's "route words by their place"). The NB card is written per stage, so the depth of the fix is the Lead's word; a literal that stays is named with its carrier.

F5 (fix before merge). `slots` brief.go:63-163 is 101 lines (over 60); `results` brief.go:183-204 nests 4 levels (if > for > for > if at :189). Splitting per-stage fillers also serves F4; an `evidenceTops(v)` helper flattens results.

F6 (fix before merge). record.go:34-36 re-implements a narrow id rule beside `local.Component` (store.go:69) and `journal.ValidTicket` (tickets.go:19-38, which refuses "." and ".." and reuses Component). Input ".." passes the rule and is refused by the store as "free: writing .light-factory/request.md: expected a relative work file", naming a path that is not the record; "CON", "x." likewise refused as "writing ..." (S7; nothing written in any case). Fix: refuse ".." and call `local.Component` in Open, one refusal "is not a request id".

F7 (fix before merge). Open writes request.md with no bound; a request of 1 MiB + 1 is written, and every later `Slots` refuses "request.md ... exceeds read limit" (S3): a record made and unusable. Fix: refuse over `maxRecord` (gates.go:24) before any write. Edge "oversize record files".

F8 (decision for the Lead, not blocking). A broken knowledge.yaml makes Open and Slots refuse with knowledge's door (S4: "...move knowledge.yaml aside..."). The existing free entry prints it "project knowledge: unavailable -- <err>" and goes on (context.go:129-131, ruling 3). The card says `knowledge.Context(s)` "as it prints" and is silent on the error case. The builder's way names a door (safe), but it stops the start. Proposed: keep it, or print the unavailable line as context.go does; the decision is the Lead's.

## Tests (Q5)

- T1 probe 1 survived: no row for Open's refusals (ruling 2), none for `Slots(free_check)` (ruling 1) or `CheckSlots` n outside 1..len (dispatch edge). Add one table at the door: "", ".", "..", "a/b" -> refused, nothing written; free_check without n -> refused.
- T2 probe 2 survived: no row for `free_final`'s knowledge (part C: "the same + `part_knowledge` + `Index(s)`"; ruling 3 "\n\n"). Add to TestChosenKnowledgeSlots: the final slot holds the pointer, then "\n\nThis is an index", then the index.
- T3 probe 3 survived, equivalent on the fixture: the spec's own row has 3 rows, so the constant "3" passes. The spec picked the value (finding against the spec, not the builder); the killing row is P-NB1's multi-line row.
- T4: Common asks for missing / broken / empty / oversized rows for each new record read. None exist for request.md, pages/*.md, checks/*.said.md or work.json. S2 shows the missing-page row would have caught F1.
- T5: TestOutcomeParagraph (selfcheck_test.go) is a case table for a pure function not listed in TESTING.md's layer-3 list (TESTING 2: refused). Its rows "first paragraph only" and "no outcome" duplicate record_test.go TestOpenWritesRecord's index want (p1 "Gives: First para joined.", p2 title only). Cut the table, and move "crlf" and "ends at the next heading" into miniPackage pages; or the Lead lists the function.
- T6: the card's row "index of the shipped craft pages" runs on a mini package; no row reads the shipped pages. Also, TestEmptyStoreKnowledgeSlot and TestFragmentSlotsEqualGolden build the same world twice (fixture("") + sealed). Minor.
- Expected-value sources: every test names `Expected from:` (spec, R1 golden). Volume: 278 test lines against 366 code lines.

## Builder's open points

- rights-row path untested here: accepted. A person key cannot stand in a store (knowledge_test.go:687), and NK's rows hold `Selected` with rights rows (knowledge_test.go:716). NB passes ids only.
- part_checkers position by presence: accepted. The position is R1's data, measured in the shipped PLAN row: `%(knowledge)s` at 475, `%(rules)s` at 488, `## Tested craft` at 499.
- seam `var proven`: accepted. adapter.go:422-424: "true is unreachable by design".
- snag (regexp count): confirmed, F3.
- Lead rulings (1)-(4): code matches (brief.go:52, :59; record.go:34; brief.go:243; record.go:56).

## Seam and class notes

- selfcheck.go: additive, appended after renderCriteria, nothing reordered. free/brief.go is next written by NQ: keep `Slots`/`CheckSlots`/`proven` names.
- Siblings: plan.json is parsed only by gates.go `readPlan` (NB takes `*Plan`). RenderBrief has no caller in rows/ beyond its tests; context.go:60 reads the same free row, unchanged.
- Not attached: builder's mechanical layer (DoD tails of WALK, RATCHETS), `similar:`/`friction:` lines, a CI run of ba04d011 -- requested, not run here. Universality scanner: "not judged here: python 3.13, basis 3.12".

## Spot-checks

- Second Open refused, first file not overwritten: TestOpenWritesRecord, and `fresh` uses O_EXCL (store.go:190).
- `Proven` unreachable: adapter.go:422-441 read.
- Negative "no test names an id with /": grep `Request{` over factory *_test.go -> 4 hits, all ids "r1"/"t1" (the positive control is the same grep finding those 4).
- Negative "no stage-id literal elsewhere in tools": grep `"free_plan"|...` non-test -> hits only in brief.go (the positive control is the hits themselves).

## Trail

- Read: the diff (6 files), nodes spec r4 (head..NB), amend r5 NB delta (line "**NB.**"), knowledge.go:55-120, 186-272, 298-345, 370-587; store.go:30-259; paths.go:83-108; assignments.go:120-150; rows/brief.go:20-60; context.go:40-140; selfcheck.go:60-100; adapter.go:415-441; tickets.go:10-45; TESTING.md; mock `git show fd35e9c:measure/free-path/road/stages.py` lines 223-231, 508-531.
- Control: `cd factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/free/ ./tools/pages_check/ ./tools/rows/` -> `ok factory/tools/free 0.162s`, `ok factory/tools/pages_check 0.192s`, `ok factory/tools/rows 0.596s`; `git status --porcelain` empty before and after the probes.
- Probes (`forge/tools/mutate_once.py --root <clone>`):
  1. record.go `req.ID == "." || strings.Contains(req.ID, "/")` -> `req.ID == "."`, test TestOpenWritesRecord -> `outcome: survived`
  2. brief.go `if stage == "free_final" {` -> `"free_finalX"`, TestChosenKnowledgeSlots -> `outcome: survived`
  3. brief.go `"rows": strconv.Itoa(len(rowLine.FindAllString(idx, -1)))` -> `"rows": "3"`, TestChosenKnowledgeSlots -> `outcome: survived`
- Scenario witnesses (not probes): a copy of factory/ in `scratchpad/t-10380LOQ-crit-1`, file `tools/free/crit_scenario_test.go`, `go test -run TestCritScenarios -v`:
  - S1 `pointer="All project knowledge (2 rows) ..."`
  - S2 `err=<nil> page="...This is page 1 of 2...\n\n### Page deep-look\n\n"`
  - S3 `open err=<nil>`, `slots err=brief: request.md of .light-factory/free/big: work file exceeds read limit`
  - S4 `open err=knowledge.yaml in the work root is not a version 1 document; move knowledge.yaml aside...`
  - S5 final has index=true
  - S6 `Slots(free_check) err=brief: a free_check brief needs its checker's number: CheckSlots`; n=0 -> `brief: checker 0, the plan names 2`
  - S7 "", ".", "a/b" -> "is not a request id"; ".." -> `writing .light-factory/request.md: expected a relative work file`; "a\b", "CON", "x." -> store refusals; work entries=0 each
- Measured: PLAN row slot offsets (python over data/assignments.yaml): `(475,'%(knowledge)s'), (488,'%(rules)s'), (499,'## Tested craft')`; commit bodies `git log -8 --format='%h %s%n%b' d21c072a`.
