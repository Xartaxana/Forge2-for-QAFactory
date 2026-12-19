# Code review: PR 101 piece 3 fix round, nodes A, E, B (t-10325PGG)

critic: t-10325PGG. Diff: `git diff 94e64dcf 82608276` in /home/user/wt/t-10324PGG (A 2c95691c, E eda0c6a2, B 82608276). A, E and B files are the same at 93489af5 (`git diff 82608276 93489af5 --stat` touches none of them). Spec: forge/specs/20261215-pr101-piece3-fix-draft.md, sections 1-4, 12, 13.

## Verdict

overall: blocker -- failure_class: capability (go_checks reds, three surviving probes, test rows dropped without a carrier) and spec (B's validPair premise, already ruled as Q1)
node A: blocker -- the work is done as written; it is blocking only on go_checks reds (errcheck x3, cognitive checkGateRows) and one surviving probe (A2, A3)
node E: blocker -- done as written; it is blocking on go_checks reds in LoadWithPatterns and a surviving probe on the F-g guard (E1, E2)
node B: blocker -- validPair stage literals (Q1), no stale pending-mark refusal (Q2), no free-route writer refusal (spec section 1), go_checks reds, a surviving probe, dropped rows (B1-B6)
tests: blocker -- 3 probes, 3 survived; 6 rows deleted with unchanged production and no carrier; 1 duplicate row; 1 test function over 60 lines
class completeness: walked the package-data reader axis (every `data/*.yaml` read in factory/tools, cmd: host_adapter::load is left, E4), the hand copy of package data in tests (adapter_test.go::store, E5), stage, route and rule-ID literals in rows, pages_check, host_adapter, knowledge, record and exit_check (only validPair is left, B1), and the sibling validators moved out of walk.go and contract.go (their rows: B6)
one road: fit -- no language, project or case reaches these mechanisms. Routes, stages, gate predicates, hook points, empty outcomes and reader status are rows. The free path gets `notes` and `free_route` from the same ReadSchema the routed path uses. The one gap is B3, the one-schema-reader path the free record needs.
factory node: fit -- the spec carries `project differs:` and `free agent:` for A, E and B; the diff fixes no project-held form
VARIETY: fit -- an unknown predicate, phase, hook need or failure word, or an unknown section, is a package-data defect. It is refused with a door: PackageDefect names `factory install`, and exit_check gives `unknown`, never a pass. No silent default was added.
DUPLICATION AND CONSISTENCY: E3, E4, E5, B9. The `found && err==nil -> missing` wrapper appears 6 times with 3 wordings (pages_check.go::ReadIndex, due.go::ReadGateRules, schema.go::ReadSchema, rows.go::table, adapter.go::HookTable, walk_data.go::walkLaunches). The spec sanctioned this ("its existing missing-file error"), so it is not a finding. A `local.RequiredPackageData` convergence is the Lead's call. The clone ratchet is rc 0 (notes.md).
CODE QUALITY: A2, E1, B4, B7, B8
ratchets: none raised; forge/mechanisms.json gained the testpkg row (seam note 1)
AR-n: AR-1 is touched (spec section 1) but none of the three commits names it. Low: name it in the squash commit.
probe: 3 run through forge/tools/mutate_once.py --root /home/user/wt/t-10324PGG; the control is green in each; all 3 survived (Trail)

## RULES headings touched

- Minimal code: pass. SupportedPilot, knownRule, DueLines, dueHead, Implied(id), floors, CheckHookTable, optional, readSchema/recordSchema, checkRule, checkFloor and the deferred map are gone; their callers were grepped to 0.
- Refusals and doors: pass with E2. New refusals name the file and rule; package defects carry the `factory install` door (local/refusal.go::PackageDefect). The null-outcome table keeps one home per required section (bindEmpty), but a repeated never row survives (B5).
- One action, one way: fail on B6 and E4. Each of record-schema, empty-outcomes, gate-rules, hook-points and knowledge-keys has one reader, measured (Spot-checks). There is one gate validator. host profiles are still read raw (E4).
- Universality across projects: fail, B1 (4 stage literals in validPair) and B3.
- Continuity between stages: fail, B2 and B3. Today every pending reader has a namer (measured), but nothing refuses a stale one.
- Writing factory code: fail. Three of the new refusal branches have no case that fails without them (A3, E2, B5).
- Changing the factory: AR-1 is not named in the commits (low).

## Findings

A1. pages_check/due.go::checkGateRows -- deviation judged sound: the owner field is no longer pinned to `data`, and the spec's declaration list asks only for nonblank and one line. testpkg/copy.go::Package uses runtime.Caller. `-trimpath` appears only in forge/factory-build.json build flags, never in go_checks' `test` rows, so that deviation stands. No fix.

A2. Blocking (go_checks). Smallest fixes:
- go-cognitive 23, pages_check/due.go::checkGateRows: move the per-rule checks (id, declaration, phase/pair, implied) into `func (r GateRule) problems() []error` and leave the floor count loop.
- errcheck, local/package_data_test.go::TestPackageData `defer r.Close()`: use `t.Cleanup(func(){ if err := r.Close(); err != nil { t.Error(err) } })`.
- errcheck, pages_check_test.go::TestGateRules `raw, _ = json.Marshal(table)`: check the error and t.Fatal on it.
- errcheck, pages_check_test.go::TestDueRuleLines `lines, _ = DueRuleLines(...)`: check the error.

A3. Blocking (probe P1 survived). pages_check/due.go::checkGateRows `if len(rule.Over) == 0` mutated to `< 0`, and TestGateRules stays green. A rule with `"over": []` passes the declaration loop, because the loop only walks Over. Fix: add a TestGateRules row `"empty over": {set(0, "over", []string{}), "over is empty"}`.

E1. Blocking (go_checks). secret_rows/secret_rows.go::LoadWithPatterns has cyclomatic 17 and an errcheck at line 87 (`defer root.Close()`). Fix: extract `readTable(pkg string) (value table, err error)` holding OpenRoot, PackageData and the schema test, with `defer func(){ err = errors.Join(err, root.Close()) }()`. LoadWithPatterns keeps the limits and rows.

E2. Blocking (probe P2 survived; safety P13). host_adapter/adapter.go::HookPoint.valid with `&& p.Need == "observe"` dropped, and TestHookTable stays green. That clause is what keeps a `refuse` point failing closed when a data edit sets `required: false`, which is F-g's named direction of error. With the mutant, outward_write `{"required":false,"on_hook_failure":"open"}` loads. Fix: add a row `"optional refuse open": {mk("a","refuse","open","false"), false}`.

E3. Low, fix before merge. secret_rows.go::LoadWithPatterns tells a read failure from bad JSON with `errors.As(err, *fs.PathError)`, which relies on wrapping that local/package_data.go::PackageData does not promise. Fix: one comment line on PackageData stating that read failures wrap the `*fs.PathError`.

E4. Low, class sibling. host_adapter/adapter.go::load reads `data/hosts/<id>.yaml` with os.ReadFile. That follows a link and has no regular-file check, unlike every other package-data read after this round. It needs the bytes for the sha256, so PackageData does not fit as is. Fix: in E's fix round (adapter.go is E's file), use os.Root Lstat-regular plus ReadFile. Alternatively, the Lead opens a node for a bytes-returning PackageData variant.

E5. Low. host_adapter/adapter_test.go::store hand-copies hook-points.yaml with `os.ReadFile(filepath.Join("..","..","data","hook-points.yaml"))`, while testpkg.Package exists. Fix: build `pkg` from testpkg.Package(t) and overwrite craft-pages.yaml.

B1. Blocking (universality; spec failure, ruled Q1). rows/walk_data.go::launch.validPair still compares `row.Stage == "plan"|"tests"|"report"|"reds"`. The spec's grep finds 4 lines there and 0 elsewhere. go-crap gives 24.1 (covered 3/7). The premise is reproduced: rows/assignments.go::FindAssignment returns the null-stage fallback, so deleting validPair alone would admit free and agent_led launches. Ruling Q1 is sound. Fix: Q1 (`launch_at` in assignments.yaml, validPair deleted). Its row replaces the dropped "wrong case author".

B2. Blocking (spec section 2 B, ruled Q2). knowledge/keys.go::PackageReaders merges `Pending` into the result (`maps.Copy`), so rows/walk_data.go::walkReaders reports a pending reader that no key or field names as NotBuilt, never as a finding. Measured: all 12 marks are named today, so there is no live defect. Fix per Q2: return the named set and have walkReaders refuse a pending-only name. Add one row.

B3. Blocking (spec section 1 adversarial input; W-564PGG). rows/schema.go::Schema.check accepts `"writer": "tool"` on `notes`. Then the free record's only home for evidence and next_step rows refuses every caller row, and nothing in the tree writes it. The builder reported this ("A writer tool section on the free route is not refused"). Fix: in check, refuse `section.Writer == "tool"` when every field's FromStage equals s.FreeRoute. Add one TestReadSchema row.

B4. Blocking (go_checks). Smallest fixes:
- rows/schema.go::bindEmpty (cyclomatic 21, crap 21.03, cognitive 28): split into `emptyRows(rows) (never map[string]bool, err error)` and `checkHomes(stages, never) error`.
- schema.go::check (cyclomatic 17): extract `checkSection(name, section, seen, stages) error`.
- rows.go::readRoutes (cognitive 19): extract `stageIndex(definitions) (map[string]Stage, error)`.
- rows.go::load (cognitive 18): extract the per-route loop into `checkRouteStages(stages, files, preview) error`.
- walk_data.go::walkReaders (cognitive 17; the field loop nests 4 deep, for/for/for/if): extract the pending loop as `walkPending`.
- errcheck, walk_test.go::build line 36 `_ = os.RemoveAll(dir)`: use `if err := os.RemoveAll(dir); err != nil { t.Error(err) }`.

B5. Blocking (probe P3 survived). rows/schema.go::bindEmpty with `|| never[row.Section]` dropped, and TestReadSchema stays green. A second never row for one section is then accepted, which leaves the "exactly one home" of RULES Continuity unpinned. Fix: add a row duplicating the requirements never row, expecting "invalid or repeated never row".

B6. Blocking (tests deleted without a carrier). Rows were deleted from TestWalkStory while the production code stayed. The hand-back names no carrier, and grep finds none (Spot-checks). Coverage in /tmp/claude-0/s/994208489731/scratchpad/t-10325PGG-1/rows.cov shows 0 on:
- rows/package.go::packageFiles broken-file loop (was "required <file>" x7)
- walk.go::walkCraft no-page branch (was "unavailable page")
- walk.go::bindRules stop branch (was "no stop form")
- walk_data.go::checkDeclaration `before` (was "invalid prerequisite")
- schema.go::ReadSchema `empty-outcomes/1` (was "empty contract")
- schema.go::bindEmpty "missing section" (was "schema hole")

Fix: restore one row each (6 rows; one required-file row is enough for packageFiles).

B7. Low, fix before merge. rows/walk_test.go::TestWalkStory is 86 lines (its func line to its closing brace). Fix: move the case table into a package-level `walkCases` var, or move "shipped profile" into its own test.

B8. Low. knowledge/keys.go::loadTable reports an absent, link or undecodable table as "not a version 1 key table", which is a lying message (the old code passed on the read error). Fix: `keysDefect(err.Error())` when err is set, and "missing" when !found.

B9. Low (duplicate row). rows_test.go::TestLoadRefusesBrokenStory "writer other" uses the same edit and validator as schema_test.go::TestReadSchema "writer other". Fix: cut the rows_test copy. Keep "free route is a route" there as the Routes->ReadSchema seam row.

## Seam and class notes

1. forge/mechanisms.json: B added the `factory/tools/testpkg` row. That file is in no node's owns, and spec section 8 said "unchanged". The size ratchet needed the row because of A's new directory. The row is right; its place in owns is the Lead's ruling.
2. A -> B, D, E: PackageData, testpkg.Package, GateRule.Implied, RuleFor and ReadGateRules are present. SupportedPilot, DueLines and Implied(id) have 0 callers. E -> B: rows/package.go::walkOtherTables calls only hostadapter.HookTable. B -> C: Routes, ReadSchema, Schema.FreeRoute, Sections[].Writer and Empty are present. rows.Load and readStory are gone (grep: 0 production hits; exit_check's `readStory` is a test helper).
3. Lines (nonblank, non-test, under factory/, data included; command in Trail): A +124/-80 (estimate 45/50), E +54/-38 (30/30), B +368/-263 (120/150). A's overrun is the collected-problems validator plus PackageData and testpkg. B's is schema.go's 185 lines moved from record (C removed them). Q1 and Q2 are still unbuilt, so B will grow.
4. Section 13 rulings Q1 and Q2 are sound (Q1 premise reproduced above). The 12 pending_readers cards are verified against the frame spec card table: C3-2 context, C3-5 docs_build, C4-1 run_stage, C4-6 dashboard; A8 in spec part4-2 "A8 Change grounding". The other seven are the old walk.go deferred map.

## Spot-checks

- Universality grep `(?i)(stage|route)\w*\s*[!=]=\s*"[^"]` over the non-test files of rows, record, exit_check, pages_check, host_adapter, knowledge, secret_rows, local and testpkg: 4 hits, all in walk_data.go::validPair. `.note(` pattern: 0. Control on 895ce1a0 exit_check/trace.go: 6.
- Rule-ID literal `"(X[0-9]|W1|D[0-9])"` in non-test tools and cmd: 0. Control on 94e64dcf pages_check/due.go: 4.
- Data-file readers grep over tools and cmd: one reader each (rows for record-schema, empty-outcomes, routes, stages, launches and assignments; pages_check for gate-rules and craft-pages, with rows/pages.go calling ReadIndex; host_adapter for hook-points; knowledge for knowledge-keys; secret_rows for secret-patterns). There is no raw ReadFile of these, and the class's one remaining raw read is the hosts profiles (E4).
- Pending names: each of the 12 is named by a key or a field (control: docs_build, 84 schema hits).
- `go run ./cmd/factory rows walk`: exit status 3, 12 "W1 not built" lines, 0 findings.
- `synthetic` readers outside host_adapter: 0. Control: adapter.go, 7.
- Dropped-row behaviours in any test: 0. Control: the same grep hits pages_check_test.go "missing section".
- Cyrillic in the factory diff: 0 (control: split plan, 63). CR bytes in the diff: 0.

## Trail

Read: spec sections 1-4, 12, 13; notes.md and the go-*.txt files; factory/RULES.md whole; the full diffs of A, E and B; base record/contract.go; schema.go, walk.go, walk_data.go, package.go, rows.go, assignments.go::FindAssignment; mutate_once.py.

Ran (GOTOOLCHAIN=go1.26.12):
- `go test -count=1 -coverprofile=... ./tools/rows ./tools/pages_check ./tools/local ./tools/host_adapter ./tools/secret_rows ./tools/knowledge ./tools/testpkg`: all ok (rows 88.3%, pages_check 89.2%, host_adapter 91.2%)
- `git status --porcelain`: empty, before and after the probes
- Line counts: `git diff -U0 <a> <b> -- factory ':!*_test.go' | awk` (nonblank + and - lines)

Probes (`python3 -B forge/tools/mutate_once.py --root /home/user/wt/t-10324PGG ...`):
- P1: due.go `if len(rule.Over) == 0 {` -> `< 0`, TestGateRules: control pass, outcome: survived
- P2: adapter.go `!*p.Required && p.Need == "observe")` -> `!*p.Required)`, TestHookTable: control pass, outcome: survived
- P3: schema.go `row.Kind != "" || row.Words != "" || never[row.Section] {` -> without `never[...]`, TestReadSchema: control pass, outcome: survived

Decisions are the Lead's; this verdict proposes.
