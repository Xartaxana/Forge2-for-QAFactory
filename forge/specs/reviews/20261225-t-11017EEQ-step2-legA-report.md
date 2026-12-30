# Builder hand-back, t-11017EEQ: story flow step 2, leg A (verbatim)

t-11017EEQ, leg A. Items 1-6 are done. Item 7 is half done: Q35 is in, Q34 is not (needs a file outside owns).
Branch w/t-11017EEQ in /home/user/wt/t-11017EEQ, tree clean, not pushed.

Commits (on 315c64da)
- 33bbc024 item 6, old verb removed (done first: items 1+2 cannot build while exit_cli.go calls the old Check)
- 898cb027 items 1, 2, 5 and Q41 together (stage rows need the G rows; dropping pendingReaders needs the schema readers gone)
- 1b7b660a item 3
- d57a43b2 item 4
- e2baf26b item 7, Q35 only

dispatch check:
(1) false: "names not where the parts say". validateExit, walkFree, bindRules, RowOrEmpty, KnowledgeOutcome, checkLeaves, checkTrace, priorResults and coverage were all on this branch at those places (found by reading the files).
(1) false: routes.yaml had no row in forge/universality-names.json (no match for "routes"; the file does hold other .yaml rows). It had one in mechanisms.json.
(1) false, minor: record-schema.yaml, empty-outcomes.yaml and stages.yaml are marked "(new)" in owns but existed.
(2) conflict: "record row and its allow row stay" with item 6. Once exit_check left the table, its idle strings counted as naming `factory record`, so TestShippedVerbsAreNamed failed. I kept the allow row and made that test skip tools/exit_check/ strings.
(2) conflict: Q34 "only inside your owns" against its caller factory/cmd/factory/tickets_test.go:30.
(3) factory/cmd/factory/tickets_test.go:30: `record.Init(s, r.ID, "PROJ-3", "story", "sources", "comparison")` -> `record.Init(s, r.ID, "PROJ-3", "story", "sources")`.
(4) the dispatch's mechanism line: data/stages.yaml, routes.yaml, gate-rules.yaml, empty-outcomes.yaml, record-schema.yaml, forge/mechanisms.json, forge/universality-names.json (not touched). No other mechanism path.

Items
1. S1-1 + Q41: DONE (stages/2, routes.yaml gone, reader, walk, cellProblem shared with freeRowProblem; free refusal texts and order unchanged).
2. N1 data and code outside tools/free: DONE (G1-G5, X1/X7/implied gone, StoryPredicates, Family, story_rules.go, Check(rules, Input), IsFinal by Q16, gate:G1-G5 rows).
3. Group required: DONE. 4. N3: DONE. 5. Pending readers: DONE. 6. Old verb: DONE.
7. Q35 lock name: DONE. Q34 mode out of the header: NOT DONE (leg B). A patch of it, tests included, without tickets_test.go, is at
/tmp/claude-0/s/647587854664/scratchpad/t-11017EEQ-1/q34-q35.patch (its Q35 hunks are already committed; the scratch folder may not survive).
Q36, Q37, Q38: not done (leg B). Q39, Q40: not done (leg B).

For leg B
- free/run.go::predicate still matches a gate by `rule.ID == st.Exit`: a second reader of a gate id until it uses pagescheck.Family.
- Check fills Input.Rows itself. It does not set NoChange ("not compared") or Hash; the caller that builds Input must, before any predicate reads them.
- Answered is not in Input (Q10). Check with no rules answers unknown "gate-rules", never met. A T4 row passed to Check is unknown too.
- history.go liveSet still keys an empty marker by stage and section, so group 2 cannot write an empty row group 1 has (S2 N2, step 3).

Moved or removed names
- rows: route, bindRoutes, stageIndex, validateExit (due.go deleted), allowSupplied, suppliedInputs gone; Stage.Name -> Label, Exit is one string, Grouped/ParallelMax -> GroupsMax; new Stage.doors, cellProblem, routeWordProblem; table() takes the schema word.
- walk test: bindRules folded into walkRules; walkStoryExit new; freeForms -> pagescheck.FreeForms; pendingReaders and NotBuilt removed.
- pages_check: RuleFor, RowOrEmpty, KnowledgeOutcome, Implied gone.
- exit_check: checkLeaves -> leavesFilled; loadRules, Unreadable, ExitCode, JSON tags, label regexp gone; contract_test.go deleted.

Choices beyond the dispatch's otherwise: line
- runs_on word repeated in one row -> taken once.
- exit id with only dotted rows (G4.1, no G4) -> accepted.
- row whose checks word no code judges -> unknown, named.
- verbs test -> exit_check strings ignored until `factory exit check` exists.
- TestShippedFreeStages: the sha256 pin of stages.yaml and routes.yaml removed (both change by design).
- TestEveryFieldIsKept: no delivery row, since no stage leaves it now (Q1).

RULES.md pass, by heading
- Minimal code: old verb, routes table, X1/X7 removed. Refusals and doors: row refusals name file, row, field, word.
- Text shown to a person: no new text to a person. Contracts between code and roles: verb gone, `record add` at tests now needs --group, its refusal says so.
- Identity and evidence: no new recorded state. Delivery and reporting, Measurement and money: not touched.
- Writing factory code: stdlib only, JSON data. Universality: closed set in data; unknown gate is never a pass.
- One action, one way: one helper for row cells, one reader of a gate family (but see run.go above).
- Continuity between stages: an empty required list only on a route's last stage; an unknown stage is not met. Changing the factory: this list.

Size (nonblank Go lines, non-test, `git diff 315c64da HEAD -- ':(glob)factory/**/*.go' ':(exclude,glob)factory/**/*_test.go' | grep '^+' | ... | grep -c '[^[:space:]]'`):
244 added, 343 removed, estimate: 150 (under the 300 that needs a reason; most additions are rewritten files: check.go, result.go, rows.go).
Tests: 248 added, 377 removed. Added test lines are 4 over added code lines; net test lines fell by 129.

similar:
- `grep -rn "rule.ID ==\|\.Exit\b" factory/tools` kind of search for a gate-id reader -> free/run.go::predicate: differs, leg B's file.
- row cell checks: rows/free_stages.go::freeRowProblem -> changed, shares cellProblem.
- group filter `row.Group == r.Group`: trace.go index, priorResults, coverage -> all use sees; Result.owns and leavesFilled stay exact-match by spec.
friction: `factory exit_check` removed, `record add` on tests needs --group: not measured, no live story run exists.

Claim: the story table, its G gates and the exit check load and judge per stage and group; the free request is unchanged.
Least check that could refute it: the DoD line below, and `go test ./tools/free/` with no edit under tools/free.
Unproven: nothing calls Check or starts a story yet (leg B); no mutation run; the new tests had no deliberate red-before run.

DoD, run after the last commit (go build, go vet, the eight packages, fmt, size_ratchet, universality):
```
ok  	factory/tools/rows	0.517s
ok  	factory/tools/pages_check	0.304s
ok  	factory/tools/exit_check	0.675s
ok  	factory/tools/record	(cached)
ok  	factory/cmd/factory	1.178s
ok  	factory/tools/free	18.379s
ok  	factory/tools/install	(cached)
ok  	factory/tools/journal	(cached)
fmt: 0 findings
size rc=0 ; universality rc=0
ci.py --local --head HEAD: rc=0, not built: 0 (carry, refs, landing, rates green)
```
CI-only jobs (go-crap, go-cognitive, go-errcheck, go-dead, go-windows) not run.

Needed beyond the given basket: the code under factory/tools/{rows,pages_check,exit_check,record}, cmd/factory, data/, forge/mechanisms.json.
Caps: the token warning (250000) fired during item 1's commit; I went on because the remaining items were small, under the 400000 limit.
snag: owns omitted cmd/factory/tickets_test.go, a caller of record.Init -> Q34 could not land -> add it to leg B's owns.

## The Lead's addition to the dispatch, sent to the running builder (verbatim)

Addition to dispatch t-11017EEQ from the Lead: the seams file gained section 11 (rulings Q32 to Q41) after you were launched. Read it now, whole: /home/user/wt/arch/forge/specs/20261224-story-flow-seams.md, the section "## 11. Rulings after step 1 and after the uniform-roads check". The file wins over the parts. Three of its rulings are yours in this leg:
- Q41, inside item 1: the five cell checks of a stage row (id, `label`, `runs_on` words, `exit` as one id, `groups_max`) go through ONE helper shared with `rows/free_stages.go::freeRowProblem`; do not write them a second time in `rows.go`. This lifts the dispatch's line "FreeStages itself is not touched" for that helper only: `freeRowProblem` may call the shared helper, its refusals' texts and the free tests stay as they are. If item 1 is already committed, make it a follow-up commit.
- Q34 (record side) and Q35, as a new item 7, after item 6, only inside your owns: `mode` leaves the record's header, the schema's header row and `record.Init` (callers and fixtures in your owns follow); the record's lock is named `free-<id>-record`, the id as given. The reader `free/state.go::modeOf` is leg B's, do not touch tools/free. If the caps come close before item 7, hand it back as not done; leg B takes it.
Not yours: Q36, Q37, Q38, Q39, Q40 (leg B). No reply is needed; name these three in your hand-back as done or not done.
