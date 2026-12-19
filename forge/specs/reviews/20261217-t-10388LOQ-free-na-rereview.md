# Re-review t-10388LOQ: NA fix round (69023e6b..68da4563, w/t-10388LOQ)

Critic, 17.12.2026. Under re-review: `forge/specs/reviews/20261217-t-10388LOQ-free-na-review.md` F1-F8 (F9 left to node NX). Spec: `forge/specs/20261216-free-stages-plan-nodes.md` node NA, Q7; dispatch edges. Tree: clone of /home/user/wt/t-10388LOQ at 68da4563 in /tmp/claude-0/s/381213511738/scratchpad/t-10388LOQ-r2/repo.

## Earlier findings

- F1: fixed: record_cli.go parseRecord (`a.action == "start" && a.route == ""` -> usage, exit 2), recordSyntax names `--route <routes.yaml id>, required with start`; storage.go initialize refuses an unrouted id before any write with a request-class text listing the route ids; the read path keeps the Q7 earlier-build text. Row record_cli_test.go TestRecordFreeSession (probe M2 killed). The Init half has no row (R1).
- F2: fixed: record_test.go TestRecordValidators row "route none door" asserts `start the request again with factory free start`.
- F3: fixed: tickets_test.go asserts `OTHER [^\n]*: fallback`; comment rewritten (probe M1 killed: with refile a no-op the line stays `OTHER unknown: no words recorded`).
- F4: fixed: TicketDetails returns `(goal, err)` in details.go, local/store.go, journal/commands.go mergeStory, journal_test.go fakes; project.go assignment compiles unchanged.
- F5: fixed: S2 and DETACHED cut; the error branch stays checked by S3 (journal_test.go TestOpenTicketsStories) and MISSING (TestTicketDetailsFallback default branch).
- F6: fixed: exit_check/check.go, check_test.go, record_cli_test.go (`sourcesRow`), record/history.go. A class neighbour stays: record/contract.go (notes).
- F7: fixed: the Q7 folder goes through `paths.Rel(f.s.Project, filepath.Join(f.s.Work, ...))`; the `inside` result is discarded and the form copies collect.go projectRel (R2).
- F8: fixed: record_test.go TestWriterColumn asserts `a tool writer is required` (fields.go:22).

## Verdict lines

- overall: blocker -- 1 blocking finding (R1); failure_class: capability
- `record start` without --route (edge 1): fit -- exit 2, usage names `--route <routes.yaml id>`; M2 killed
- record.Init refuses an unrouted id (edge 2): fit_with_fixes -- behaviour traced and seen in M2 output (`route "" is not a route of routes.yaml; start again with --route <routes.yaml id>, one of story`); no row (R1); predicate duplicated (R3)
- read path keeps the earlier-build text (edge 3): fit -- storage.go checkHeader unchanged in class and door
- Q7 names the folder through paths.Rel (edge 4): fit_with_fixes -- R2
- tests (Q5): blocker -- R1 (a new refusal with a door and no row); M1, M2 killed; no duplicate row (the two "route none" rows check two parts of one refusal: folder and door); cut rows' behaviour named above; the test regex is shown to match (green) and to miss the unfiled line (M1)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- R2 (collect.go projectRel, collect.go:175-185, copied with a weaker `inside` branch), R3 (story.go Routed, story.go:128-130, restated in Init); grep `paths.Rel(` over factory non-test: 13 sites, only collect.go:176 builds a work-root name; refusal texts listing ids: mode.go:35 (same shape, consistent), free/gates.go:245 (own data); tokenizer: not touched
- CODE QUALITY: fit_with_fixes -- unread result `_` of paths.Rel (R2); no function over 60 lines or 3 levels added; no dead branch; no lying name (TestRecordFreeSession is about a session holding a free ticket, which stays)
- one road: fit -- the route check reads routes.yaml rows through the record contract; no language, project or case named in code
- factory node: fit -- NA `project differs: n/a -- package-internal` holds (the printed path follows the one resolver); S8F by reference is F9 (NX)
- VARIETY: fit -- an unknown route value is refused with a door the caller can take (`--route` and the listed ids), no silent default, nothing handed to a person
- architecture: fit_with_fixes -- touched: Refusals and doors (class of a refusal), Delivery and reporting (printed path relative to the project root through the one resolver), Continuity (TicketDetails producer and every reader in one commit, walked: details.go, store.go, commands.go, project.go, journal_test fakes); commit 68da4563 names none (R4)
- seams: fit -- local/store.go field type narrowed (not additive) with all readers in the same commit; a parallel branch assigning a 3-result function fails at compile, visible at merge
- ratchets: none touched in the diff; CI: no run named, not read
- hygiene: fit -- 0 CR in the 12 files before (storage.go at 69023e6b) and after; Cyrillic 0 in diff and commit message (control: 8 on a Cyrillic word)
- class completeness: walked: stale free-record text in record, exit_check, journal, local, cmd record files (`grep -i free`); all record.Init callers (8 test sites, record_cli.go:123); all TicketDetails callers; residual record/contract.go:8-9 (notes)
- probe: 3 runs, P0 invalid (runner refused `--test XXX`, no mutant applied), M1 killed, M2 killed

## Findings

R1 (blocking, Q5). The new Init refusal (storage.go:195-198) has no row. Every Init call in tests passes a valid route (record_test.go:47, 388, 477; record_cli_test.go:26; tickets_test.go:27, 30; check_test.go:32), and the CLI start row stops at usage before Init. Scenario: delete the check; `factory record start --story QA-9 --route bogus` then writes, `validate` -> checkHeader `!d.Routed()` -> the earlier-build text with the `factory free start` door -- the F1 defect returns and the suite stays green. RULES Refusals and doors: "a test opens every door a refusal names". Fix: one row in the existing world of record_cli_test.go TestRecordFreeSession (record_cli_test.go:113): `record start --story QA-1 --route bogus --mode live` -> exit 1, text holds `is not a route of routes.yaml` and `one of story`, and no record file for QA-1. Blocks merge.

R2 (not blocking; fix in this round). storage.go:84 copies collect.go projectRel (collect.go:175-185) and discards its `inside` result, where projectRel refuses (fail closed). Input: a Store whose Work lies outside Project -> the Q7 text opens with an empty name (` names no route of routes.yaml ...`). Unreachable through approvedStore (project.go:74, Work = paths.Find's Project/.light-factory, paths.go:38, 47), so low. Fix: lift projectRel into a shared home (paths or local, both import-safe for record and collect) and call it from both sites; collect.go is outside NA owns -- the Lead widens the round or the builder at least refuses on `!inside` at storage.go:84.

R3 (not blocking; fix in this round). storage.go:196 `f.rules.routes[d.Route] == nil` restates `Story.Routed()` (story.go:128-130) as a second form of the one predicate. Fix: set `d.rules = f.rules` before the check and test `!d.Routed()`.

R4 (not blocking). Commit 68da4563 names no invariant it touches (RULES Changing the factory). Fix: the builder's hand-back of this round names Refusals and doors, Delivery and reporting (paths), Continuity (TicketDetails); the NX squash message carries them with S8F.

## Seam and class notes

- Outside the fix diff: record/contract.go:8-9 "rows.ReadSchema for sections, empty outcomes and the free route" -- the free route is gone (spec grep `free_route` 0); a lying comment of the F6 class, outside NA owns: the Lead widens the round (record/contract.go) or sends a sibling builder.
- Builder claims checked: work() sets Project and `.light-factory` Work (record_test.go:27-35) -- true, mirrors paths.Find; Q7 expected `.light-factory/stories/Fix_1 names no route` -- true; Windows form: paths.go:107 joins segments with `/` on every OS, so the expected slash form holds by reading (not run on Windows, estimate, not verified).
- `--route bogus`, `--route none` on start: Init text (traced); Load of a route-none record: Q7 text (row green).

## Spot-checks

- No test asserts the Init text: grep `is not a route of routes.yaml|--route <routes.yaml id>|"--route"` over `*_test.go` -> 2 hits, both record_cli_test.go:113/116 (usage row and valid start); the same grep is its own positive control (it found line 113).
- TicketDetails callers: grep -> project.go:110, commands.go:199, journal_test.go:249, 262, 857, store.go:22, details.go:31.
- Probe outputs: M1 FAIL shows `OTHER unknown: no words recorded`; M2 FAIL shows `exit 1: route "" is not a route of routes.yaml; start again with --route <routes.yaml id>, one of story`.

## Trail

- Read: earlier review whole; fix diff whole and commit message; factory/RULES.md whole; plan node NA and Q7 line; record_cli.go 17-60, 115-130; storage.go 62-92, 173-203; story.go 128-145; contract.go 1-35; paths.go 83-110 (and Marker, Find lines); collect.go 165-185; project.go 55-115; journal commands.go 46-75, 180-215; tickets_test.go 15-64; journal_test.go 225-265, 845-870; record_test.go 439-457; mutate_once.py option and control lines.
- `git status --porcelain | wc -l` -> 0 at clone, after P0, after M1, after M2.
- Probes (forge/tools/mutate_once.py --root clone; runner's own green control each): P0 journal commands.go, `--test XXX` -> "--test must name one Go test or subtest", outcome: invalid; M1 commands.go `r.move(target)` -> `_ = target`, cmd/factory TestTicketGoals -> outcome: killed; M2 record_cli.go ` || a.action == "start" && a.route == "" {` -> ` {`, cmd/factory TestRecordFreeSession -> outcome: killed.
- DoD run, clone at 68da4563: `cd factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/record/... ./tools/journal/... ./tools/exit_check/... ./cmd/factory/`:

```
ok  	factory/tools/record	1.151s
ok  	factory/tools/journal	2.694s
ok  	factory/tools/exit_check	0.703s
ok  	factory/cmd/factory	0.781s
```
