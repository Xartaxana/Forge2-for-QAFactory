# Review t-10388LOQ: NA, the record's free route goes (7ad02744..69023e6b, w/t-10388LOQ)

Critic, 17.12.2026. Spec: `forge/specs/20261216-free-stages-plan-nodes.md` sections "Common to every code card", "NA", Q7; the Lead-accepted deviations from the dispatch. Tree: clone of /home/user/wt/t-10388LOQ at 69023e6b in /tmp/claude-0/s/381213511738/scratchpad/t-10388LOQ-1/repo.

## Verdict lines

- overall: blocker -- 5 blocking findings (F1-F4, F6); failure_class: capability
- NA build (Free, free_route, FreeRoute, startRecord free form gone): fit -- grep 0 hits, control `Routed\(` 3
- Q7 refusal of a route-none record: fit_with_fixes -- refused naming the folder (M1 killed); door unasserted (F2); the same text misfires on `record start` (F1)
- `record start` requires --route (Lead deviation): blocker -- F1
- schema `notes` section removed (Lead deviation): fit -- no reader left (grep below)
- exit_check Routed clause dropped (Lead deviation): fit -- `Required` goes through `onRoute`, nil for an unrouted record or `Story{}` (story.go Required); comment left (F6)
- tickets_test OTHER routed (Lead deviation): blocker -- F3
- journal commands.go `route == "none"` clause removed (Lead deviation): fit_with_fixes -- the route result is now unread (F4)
- recordSyntax names --route: fit_with_fixes -- shown as optional `[...]` (F1)
- journal_test fakes (Lead deviation): fit_with_fixes -- two duplicate rows (F5)
- tests (Q5): blocker -- M2 survived (F2); a vacuous refile row (F3); duplicates (F5); TestWriterColumn refusal half (F8)
- DUPLICATION AND CONSISTENCY: none found: grep of refusal texts naming `routes.yaml` over factory/tools, cmd (4 hits, each its own check); path resolver: the refusal builds its folder by `path.Dir` instead of `paths.Rel` (F7); tokenizer: not touched
- CODE QUALITY: blocker -- unread result (F4), lying comments and a name (F6); no function over 60 lines or 3 levels added; no dead branch added
- one road: fit -- a free request has one record now (`free/<id>/`, the free package); `record` keeps routed stories only; no language, project or case reaches a shared mechanism
- factory node (`project differs:`, `free agent:`): fit_with_fixes -- 8cfcd8d2 carries S8F whole; the three later commits carry it by reference (F9)
- VARIETY: blocker -- an unknown route value is refused (no silent default), but the refusal on the request path names the wrong class and door (F1)
- architecture (A section 1 invariants named): fit -- commits name Refusals and doors and Continuity; producer (`free_route`) and readers (schema.go, story.go, edit.go, fields.go, pause.go, storage.go, record_cli.go, exit_check, journal) changed in the series
- seams: fit -- journal commands.go / journal_test.go (NJ -> NE shared files) touched in place, one clause and two fake rows, nothing reordered
- ratchets: none raised in the diff; CI not run (non-goal), universality scan "not judged here: python 3.13, basis 3.12"
- hygiene: fit -- LF before and after in all 17 files; 0 Cyrillic in the diff and in the four commit messages
- class completeness: walked: every reader of `free_route`, `Free()`, `FreeRoute`, route `"none"`, `notes`/`NOTE-`/`next_step`, "free record", `record start` over factory, forge/tools, measure; residuals F4 (details.go, local/store.go), F6 (record/history.go) outside NA owns, named with files
- probe: 3 runs, M1 killed, M2 survived, M3 killed (below)

## Findings

F1 (blocking). `record start` without `--route`, or with an id not in routes.yaml, gets the earlier-build refusal. Trace: `parseRecord` requires only `--story` (record_cli.go parseRecord); `startRecord` passes `a.route` ("") to `record.Init`; `initialize` -> `f.write` -> `validate` (history.go) -> `checkHeader`: schema, story, digest, stages, rows, seq all set by `initialize`, so the first refusal is storage.go:80-82 `!d.Routed()`. Input `factory record start --story QA-9 --mode live` -> "stories/QA-9 names no route of routes.yaml (a free record of an earlier build is not read); door: keep the folder and start the request again with factory free start". No folder exists and no earlier build is involved: a malformed call is reported as stored state (RULES Refusals and doors, "The class of a refusal says whose fault it is") and the door sends a story start to `free start`. Surface: one refusal text shared by the write path (Init) and the read path (Load). Neighbours walked: `--route bogus` (same text), `--route none` (same), Load of a route-none record (correct). recordSyntax (record_cli.go:17) shows `[--route <id> with start]` as optional though start refuses without it. No test row covers the dispatch edge "`record start` requires --route". Fix: refuse an empty `--route` on `start` as a usage error in `parseRecord`/`recordFlags` (exit 2, naming `--route <routes.yaml id>`), and in `Init` refuse an unrouted id with a request-class text naming the routes before `write`; keep the earlier-build text on the read path only; drop the brackets in recordSyntax; one row in record_cli_test.go (start without --route -> exit 2 naming `--route`).

F2 (blocking). The door of the Q7 refusal is untested: probe M2 removed "; door: keep the folder and start the request again with factory free start" and TestRecordValidators stayed green. The spec edge is "refused naming its folder with a door"; RULES Refusals and doors: "a test opens every door a refusal names". Fix: record_test.go:439 asserts the door words too (e.g. a second `want`, or `factory free start` in the row).

F3 (blocking). tickets_test.go:58 lost its killing power. With OTHER now a routed story (line 29), `mergeStory` lists it unfiled from the start (err nil -> listed, "OTHER unknown: no words recorded"), and "fallback" is already in the list before the refile (line 50 asserts it). So `strings.Contains(next, "OTHER ") && strings.Contains(next, "fallback")` holds even if `refile --to other` did nothing. Before NA, OTHER (route none) was hidden until filed, which made "OTHER " the proof of the refile. The comment at tickets_test.go:15 ("An unattached route-none record is not a task") now describes nothing in the test. Fix: assert the OTHER line itself carries the moved words (a filed OTHER with empty goal keeps About "fallback": `regexp.MustCompile("OTHER [^\n]*: fallback")`), or drop `record.Init(s, "OTHER", ...)` if refile does not need the folder; rewrite line 15.

F4 (blocking, unread result). After the `route == "none"` clause went, the `route` result of `TicketDetails` has no reader: the one production call is commands.go:199 `goal, _, err :=`; `project.go:110` only assigns it; the rest are test fakes. `record/details.go:31-41` still computes it (including the `Follows` override) and `local/store.go:22` still types it. Fix in this round: `TicketDetails` returns `(goal string, err error)`; files details.go, local/store.go, journal/commands.go, journal_test.go fakes (lines 249, 262, 857) -- details.go and store.go are outside NA owns: the Lead widens the round or sends a sibling builder.

F5 (not blocking; fix in this round). Duplicate rows. journal_test.go:253 `case "S2", "S3"` gives two folders the same input and the same branch (`!filed && err != nil`); S2 adds nothing over S3. journal_test.go:861 DETACHED returns an error on an unfiled folder, the same branch as MISSING (default, line 864). Cut S2 (with its MkdirAll entry) and DETACHED; the error branch stays checked by S3 and MISSING (M3 killed on TestTicketDetailsFallback).

F6 (blocking, lying text). exit_check/check.go:10 "A free record has no stage exit." -- the NA edge says exactly this goes; exit_check/check_test.go:94 "AR-28: a free record, ..." (the free row was removed); record_cli_test.go:121 const `note` holds a `sources` row; sibling outside NA owns: record/history.go:38 "A free record names no stage; a routed row names an entered one." Fix: reword each to the routed-only behaviour; history.go by the Lead's widening.

F7 (not blocking). The Q7 refusal names "stories/<id>", relative to the work root, not to the project root; a person at the project root finds the folder under `.light-factory/`. The common Paths rule builds printed record paths once through `paths.Rel(s.Project, ...)`; collect.go:176 already does this for a work-root name (`paths.Rel(s.Project, filepath.Join(s.Work, filepath.FromSlash(name)))`). Reuse that form.

F8 (not blocking). TestWriterColumn (record_test.go:395-417) was rewritten to a routed record; its refusal half asserts only `err != nil` through `unchanged`, so it does not show the writer door (`a tool writer is required`, fields.go:22) as the cause: a draft with only the first sorted field may also fail field validation. Estimate, not verified (mutant cap reached). Fix: assert the refusal text.

F9 (not blocking). Common rule: S8F is "carried whole in every code commit"; 1c3a1f91, 01d04a03, 69023e6b carry "S8F as in 8cfcd8d2". The series is squashed at NX; the squash message must carry it whole.

## Seam and class notes

- The read-path refusal is load-bearing beyond the message: with M1 (refusal disabled), a route-none record still failed later ("unknown stage; use a stage of this record's route"), so no route-none record reaches a reader; the explicit refusal is the door, not the only guard.
- `from_stage: none` is now refused by `validField` (the `stages` map no longer seeds the free route), consistent with removing `notes` and the `freeOnly` check.
- Deleted rows and where their behaviour stands: TestFreeRecord, exit_check's free row, rows_test/schema_test free_route rows, the "writer tool on the free route" row, TestRecordValidators' three free rows, record_cli_test's "a routed record opens in a later build" -- each behaviour removed by the spec; the unfiled-hidden behaviour stays checked by journal_test S3 and MISSING.
- Estimate: spec 30 added / about 90 removed; git diff --stat 48 insertions, 175 deletions over 17 files.

## Spot-checks

- Spec test `Grep 'Free\(\)|free_route'` over factory -> 0 (also `FreeRoute`, -i, over forge/tools and measure: 0); control `Routed\(` -> 3 in factory.
- notes readers: `\bnotes\b` -i over factory .yaml/.go/.md: 13 hits, none a record section (prose, test file names, `save_note`); `next_step|NOTE-|"notes"` 0 outside measure/runs history; control `\bbugs\b` in factory/data 3 hits.
- `record start` readers outside factory (.md/.py/.json, less specs, journal, runs): 2 hits, both forge/archive reviews.
- `TicketDetails` callers: commands.go:199 (discards route), project.go:110 (assign), journal_test fakes; control: the grep found the call site itself.

## Probes (forge/tools/mutate_once.py --root clone; clean tree before and after; each with its own green control)

- M1 storage.go `if !d.Routed() {` -> `if false && !d.Routed() {`, TestRecordValidators: killed ("route none: want ... got unknown stage").
- M2 storage.go door clause removed, TestRecordValidators: survived (F2).
- M3 journal/commands.go `if !filed && err != nil {` -> `if false && !filed && err != nil {`, TestTicketDetailsFallback: killed (DETACHED and MISSING listed).

## Trail

- Read: spec nodes file sections Common, Build order, NA, Questions, Small choices, Readers; part A section 1 invariant line and section 10 TicketDetails line; factory/RULES.md headings and Refusals and doors; full diff 7ad02744..69023e6b and four commit messages; record_cli.go 1-75; storage.go 45-120, 145-205; history.go 1-50; story.go 112-150; pause.go 40-85; details.go 20-60; exit_check/check.go 1-30, check_test.go 88-100; tickets_test.go 1-60; record_cli_test.go 100-135; journal_test.go 225-265, 845-870; commands.go 180-260; record_test.go 390-447; forge/tools/mutate_once.py.
- DoD command in the clone: `go test -count=1 ./tools/record/ ./tools/rows/ ./tools/exit_check/ ./tools/journal/ ./cmd/factory/` -> ok record 1.239s, rows 0.668s, exit_check 0.761s, journal 1.717s, cmd/factory 0.707s; `rows walk --pilot` -> "W1 pilot: shipped checks passed; full W1 is not built" (11 "W1 not built" lines); `pages_check` -> "pages check: ok".
- `git status --porcelain | wc -l` -> 0 before M1, before M3 and after M3.
- `python3 -B forge/tools/universality.py --root . --base 7ad02744` -> "not judged here: python 3.13, basis 3.12".
