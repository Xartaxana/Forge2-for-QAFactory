# Code review: PR 101 piece 4 fix round (t-10342PGG, critic)

Diff `b7891280..09a43b6c` in /home/user/wt/piece4-int (read only, status clean), against plan forge/specs/20261215-pr101-piece4-fix-draft.md (r1, section 8 rulings) and its companion. This is a proposal; the Lead decides.

overall: blocker -- 5 blocking findings (F1-F5), all small; failure_class: capability (F1, F2, F3, F5), spec (F4)

## Verdict lines
- node A (local, journal, install): fit -- FreeTicket/SessionTicket as carded; ValidTicket a rename; nextTicket skips past the 64-byte edge and refuses with `--story` only when nothing fits; `LOCAL` literal gone, empty prefix refused; every row of A's test list present and killing (by reading: dropping the length clause in highestFitting breaks the `named` row, dropping `taken` breaks `none fits`)
- node B (context, rows, data, knowledge, Proven): blocker -- behaviour as carded (lines in the free row, one not-recorded form with the journal's door, ValidTicket the only named-value refusal, pointer through paths.Rel, pending mark gone); F1 (a deleted test left the session ticket unchecked, probe survived), F3a, F3b, F5
- node B rest, F-h (88f25970): fit -- `guidance` list in knowledge-keys.yaml read by loadTable, printed by ContextWithIDs after the fence for context, applicable and list; no lines[6]; checkGuidance refusal has 3 rows that kill its removal (by reading; the red-before was a build failure, which is not a red)
- node C (collect): blocker -- one parser, SessionTicket before stdin, launch reads cut, paths.Rel resolver, 1 MiB edge and growth rows, F-d message; F2 (probe survived), F3c
- node D (cmd, START, FACTORY.md): fit_with_fixes -- wiring, pagesArgs/rowsArgs, prefix fallback, SessionTicket in record, START and Status texts as carded; F4 (cmd half), F6a
- F-a: fit. F-b: fit (keys null, `bytes.Count(b, "null") == 4` row). F-c: fit (lines[3]). F-d: fit. F-e: fit (A refusal, B DefaultPrefix, D prepare; rows in all three). F-f: fit. F-g(a): fit. F-g(b): fit (store builders left). F-h: fit
- edge every card item done as ruled: fit_with_fixes -- all items present; the gaps are tests (F1-F3)
- edge each new refusal has a killing row: blocker -- F3 (three refusals without a row), F2
- edge a test row that kills nothing is named for removal: F6
- edge no stage, route or rule-ID literal added in Go: fit -- added literals are usage forms, doors and the `(C3-2)` file tag the plan's own text gives (`assignments.yaml (C3-2): the free row needs host_unproven and lines`), same form as the base line; `UNPROVEN` in Proven is the token state() writes
- edge RULES by heading per node, C's included: see section RULES pass; C's gap filled there
- edge one FACTORY_STORY reader: fit -- non-test Go: local/caller.go:22 only (base control: context.go 2 hits)
- edge START names only shipped verbs: fit -- verbs_test.go::TestNamedVerbsAreShipped scans host_unproven, lines and every backticked START span
- Q1 fit to spec: fit_with_fixes -- F1-F3 are rows the card's edges demand
- Q2 silent decisions: fit -- builder choices (pagesArgs returns write=true on a bad shape, read only after the gate) go the safe way
- Q3 seams: fit -- S1-S11 kept; shared files one writer each; keys.go entered by the F-h continuation under B's task
- Q5 tests: blocker -- F1, F2, F3; duplicates F6
- Q6 DUPLICATION AND CONSISTENCY: blocker -- F4; analog F8
- Q7 CODE QUALITY: blocker -- F5; no production function over 60 lines (collect.go::path 50, knowledge.go::ContextWithIDs 46) or 3 levels
- Q8 ratchets: fit -- no ratchet row in the diff; CI run 49555678534 on 09a43b6c: success
- Q9 claims verified: fit -- builder notes checked (Spot-checks); "TestShapeRefusalsComeFirst kills nothing" is half right (F6a)
- Q10 architecture / VARIETY: fit_with_fixes -- AR-1, AR-3, AR-4, AR-5 kept; naming gaps F7. VARIETY: fit -- a broken knowledge.yaml, a `stories` file, a held lock and exhaustion all print with the journal's door and exit 0 (rows in TestProjectStateNeverWithholds); only the caller's own value refuses
- Q11 judgment into code: fit -- the F-c and refile lines leave the choice to the agent, asked in one chat line; Proven is typed, no phrase read
- Q12 one road: fit -- project knowledge reaches context, `knowledge applicable` and `list` through one printer; no language, project or case branch
- factory node: fit -- every card answers `project differs:` and `free agent:`
- Q4 class completeness: fit_with_fixes -- surface: argument shape and its refusal text; walked every `len(args)` parse in cmd and tools, every fence printer, every prefix literal; one sibling left (F4), analog F8
- probe: 3 runs -- 1 survived (F1), 1 invalid (build), 1 survived (F2); control green beside them

## Findings
F1. **Blocks: the session ticket reaching the start is unchecked** (B; context_test.go::TestProjectStateNeverWithholds; context.go::ticket). B deleted TestTicketOptionsAndBusy. Its rows `FACTORY_STORY=TASK-7` + `--free` -> `ticket: TASK-7 (named)`, and `--request r-00000000` with no marker -> refused, have no replacement (grep `(named)` and `"--request"` over context and cmd tests). Probe 1: `journal.Start(s, story)` -> `journal.Start(s, o.story)`. With FACTORY_STORY=QA-1, a plain `context --free` then records an assigned LOCAL-1, not QA-1, which is L-459PGG's own point, and context plus cmd stay green: survived. Fix: two table rows, env QA-1 with `--free` -> `ticket: QA-1 (named)`, and env unset with `--request r-00000000` -> refused, out empty.

F2. **Blocks: a path below a page resolves to the page** (C; collect_test.go::TestPageResolution; collect.go::resolvePage). Probe 3: `same && rel == "."` -> `same && rel != ""`. Input `read:["package/craft/test-code.md/x"]` is then stored as `test-code`; collect and cmd stay green: survived. Fix: a row `{"below a page", "package/craft/test-code.md/x"}` that is refused, and an explicit `refused bool` column. The outcome now comes from name prefixes (`old`, `other`, `package`), so "project-relative from root" passes only because its name does not start with `package`.

F3. **Blocks: new refusals without a row** (edge as written):
   a. rows/assignments.go::validatedAssignment `strings.ContainsAny(a.HostUnproven, "\r\n")`: assignments_test.go covers a staged host_unproven and bad lines only. Add `{Kind:"free", Stage:null, Text, HostUnproven:"a\nb"}`.
   b. context.go::readAssignment `|| len(assignment.Lines) == 0`: the only row ("free row without host_unproven") carries lines. Add a free row with `host_unproven` and no `lines`.
   c. collect.go::path `the work root lies outside the project; reinstall with factory install`: no row. A Store whose Work is a separate t.TempDir reaches it. Add one row that asserts the refusal and that nothing was printed.
   The Rel-error refusals in indexPagePaths and resolvePage are unreachable, because both arguments are absolute and Abs fails only through Getwd on a relative path. No row is owed for them.

F4. **Blocks: one shape, two refusal texts** (C and D; context.go::Run vs main.go::checkContextArgs; collect.go::Run vs main.go::checkCollectArgs). The context reason is copied verbatim into both packages. The collect reason differs between them: "collect takes path [--story <ticket>] or words" against "choose words or path, path alone or with --story <ticket>". The repo's form is a tool's `CheckArgs(args) error` on its one parser, named directly in commands(): install.go::CheckArgs, journal/commands.go::CheckArgs, knowledge/cli.go::CheckArgs, host_adapter/adapter.go::CheckArgs (its Run calls it first). Fix (about -15 lines): context and collect export CheckArgs built on parseArgs; Run calls it; commands() names them; checkContextArgs, checkCollectArgs and both ValidArgs go. failure_class spec: card D prescribed ValidArgs plus a cmd refusal.

F5. **Blocks (code quality): TestProjectStateNeverWithholds is 68 lines at 4 levels** (context_test.go:323-390; for > t.Run closure > for > if). F1 adds rows. Fix: move the table to a package var or the case body to a helper.

F6. **Non-blocking: duplicate rows** (Q5, weakest first):
   a. version_test.go::TestShapeRefusalsComeFirst:
      - `pages_check --x` = project_test.go::TestUsageBeforeStore row `{"pages_check","--x"}`.
      - `rows walk --x` = rows_test.go::TestRowsWalkCLI `{"rows","walk","--wrong"}`.
      - `collect paths` = TestUsageBeforeStore's `--bogus` row per command plus collect_test.go::TestRunUsage `"paths": false`.
      - Only `context --free --story a --request b` kills a mutant nothing else kills (parseArgs `len(args) == 3` -> `>= 3`, by reading).
      - Move that row into TestCommands' table and delete the test.
   b. context_test.go::TestFreeRejectsUnavailableInputs "blank line in lines" = assignments_test.go row `Lines: {"x"," "}` (same branch). Cut it.
   c. knowledge_test.go::TestGuidanceFromTable runs Context and ContextWithIDs, and Context is a 2-line wrapper, so it checks one world twice. TestFreeShippedData's guidance block repeats it with literal role text (a pin). Cut the wrapper call and the literals.
   d. project_test.go::TestPrefixFallsBackWhenKnowledgeFails and TestApprovedStoreAndPrepare's rewritten assertion kill the same prepare mutant. The cmd row is the plan's D test 2, so it stays: noted only.

F7. **Non-blocking: AR naming.** f5d096f7 (A) names no AR, although it touches AR-3 (the prefix default). 30113c41 (C) names none, although it touches AR-4 (paths.Rel). b213897f (B) omits AR-2 (the F-c and refile lines). No reader is starved. Fix: name them in the PR text.

F8. **Non-blocking analog:** context.go::redact (nil-safe s.Redact) is used only in context. The same inline pattern stands at knowledge.go::ContextWithIDs (`if s.Redact != nil`) and twice in knowledge/cli.go (150, 204). Proposed node for the Lead: one `local.Store` method as the survivor, owner the local/knowledge zone.

## RULES pass by heading
- Refusals and doors: A: each new refusal names `--story` or unset, and rows open both. B: not-recorded carries the journal's door (lock `delete`, `--story`), with rows. C: 1 MiB `send a shorter`, growth `send shorter words`, the F-d kept-path door, with rows; work-root refusal unrowed (F3c). D: usage exit 2, with rows.
- Text shown to a person: none added; code checks no wording. Identity, Measurement: n/a.
- Contracts: usage and collect warnings on stderr; collect stdout is the path file only.
- Delivery: pointer, pathFile and resolvePage through paths.Rel; absolute only outside the project (F-f).
- Writing factory code: every fix has a case, except F1-F3. No heredoc escapes. The F-c line keeps a missing route off a silent free request.
- Universality: closed text moved to data (free row, guidance), and the prefix default lives in the data row. A broken project file prints and proceeds.
- One action, one way: FACTORY_STORY has one reader, each tool one parser, ticket choice one function (context, collect, record). F4 is the leftover.
- Continuity: the new columns are read by rows.ReadAssignments; guidance by loadTable; the context pending mark is removed with its walk change; stage, group and kind are written null (declared, F-b).
- Changing the factory: each node commit names its headings except C's partial list (filled here); F7.

## Seam and class notes
- Parsers walked: every `len(args)` site in cmd and tools non-test. host_adapter::profileArg reads after CheckArgs, which is the model F4 asks for. record_cli::parseRecord is one parser.
- Fence printers: knowledge.go::dataFence through ContextWithIDs only; callers context.render and cli.go::Run.
- Prefix literals: `"LOCAL` and `LOCAL-` in non-test Go: 0 (positive control: 3 test files hit `"LOCAL"`).

## Spot-checks
- Section 1 checks, head vs base control: `Fprint(f|ln)?\(&?b, "[A-Z]` in context.go 1 (`Untrusted project task data:`); the -i role-phrase grep 0 (base 7); `filepath\.(Abs|Rel)\(|os\.Getwd` in context.go and collect.go 0 (base 4 + 2); `freeTicket|collectUsage|contextUsage` 0 (base main.go 6); `verify observations|write it with --area` in non-test Go 0.
- Control: `go test -count=1` on tools/context, collect, rows, knowledge, journal, local and cmd/factory in the copy: all ok.
- `go run ./cmd/factory rows walk` in the copy: exit status 3, 11 `W1 not built` lines, no `context` line. This matches the Lead's witness.
- Builder notes: D's prepare assertion change is required by F-e; TestShapeRefusalsComeFirst has no base red because the gates pre-existed (F6a); F-h's red-before is a build failure (killing power by reading).

## Trail
- Read: notes.md, draft, companion, plan review, RULES.md (whole); the whole diff, production and tests; head: paths.go::Rel, record_cli.go::parseRecord, project.go::prepare, knowledge.go::ContextWithIDs, keys.go::checkKeys, tickets.go::fold, adapter.go::CheckArgs/profileArg, TestCommands, TestUsageBeforeStore, TestRowsWalkCLI.
- Commands: git log/diff/stat; the greps above; `gh run list --branch w/piece4-int` -> 49555678534 success at 09a43b6c.
- Probe: runner /tmp/claude-0/s/994208489731/scratchpad/t-10342PGG-2/mutate.py `--root /tmp/claude-0/s/994208489731/scratchpad/t-10342PGG-1` (a byte copy of the tree, per the dispatch). It takes a byte backup, applies the mutant, runs the test, restores, and compares sha256. `git status --porcelain` printed 0 lines before and after each run. The control was green as above. Runs:
  1. context.go::ticket `Start(s, story)` -> `Start(s, o.story)`, ./tools/context and ./cmd/factory ok -> `outcome: survived`.
  2. collect.go::resolvePage `same && rel == "."` -> `same`: build failed (rel unused) -> invalid.
  3. Same site, `-> same && rel != ""`, ./tools/collect and ./cmd/factory ok -> `outcome: survived`.
