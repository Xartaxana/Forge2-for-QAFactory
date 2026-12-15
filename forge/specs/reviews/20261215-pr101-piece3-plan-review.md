# Plan review: piece 3 fix-round draft (PR 101 split)

task: t-10318PGG; critic. Plan forge/specs/20261215-pr101-piece3-fix-draft.md at 5c9cf65b. Tree /home/user/wt/t-10312PGG at 895ce1a0, status clean, read only. These are proposals; acceptance is the Lead's.

## Verdict lines

overall: blocker -- failure_class: spec. 9 blocking findings (1, 2, 3, 4, 5, 7, 8, 9, 12a). All are text fixes in the draft; no node or ruling needs redesign. Re-review only the changed lines.
node A: fit_with_fixes -- the after_critic edge contradicts the validator (4); 17
node B: fit_with_fixes -- the never-row guard (8); a second hook-points reader (12a); 18
node C: blocker -- the DoD target cannot compile (1); free Revise is refused (5); the F-f test row deletes a live guard (7); 6
node D: blocker -- priorResults is inverted (2); the results index (3); exit_cli.go has no owner (1); trace literals (9)
node E: fit_with_fixes -- the hook reader seam (12a); 16
ruling F-a (B): sound -- X7 stays unknown and never passes (RULES Continuity), which fits W-550CZK. The P13 residual has no executor (11).
ruling F-b (1): sound -- the free request comes first. Door text: 6.
ruling F-c (move): sound against W-550CZK. W-564PGG keeps Pause and Resume. The carrier is unnamed (14); Revise is affected (5).
ruling F-d (1): sound against P23 and RULES Continuity ("a never-empty row with its guard"). The guard is missing (8).
ruling F-e: sound -- measure first.
ruling F-f (1): sound in direction (local/caller.go::LaunchField excludes FACTORY_STORY "which can name a free request ticket"). The test premise is wrong and one edge is open (7).
ruling F-g (1): sound -- no point ID stays in code, and a data edit changes the approved package digest. The anchor is RULES Universality "a safety refusal stays a refusal", not P13.
ruling F-h (1): sound -- record/contract.go::loadContract calls rows.Load, and rows imports no record.
ruling F-i: sound -- adapter.go::Checked and ::state read PackageDigest. Edge: 16.
ruling C4: premise stale (15).
W-564PGG table: not true after this round (10).
map section 7 closure: incomplete (11).
seams: blocker (1, 12a).
ONE ROAD: fit_with_fixes -- routes, stages, the gate floor and reader status become rows. The literal check is unattainable and incomplete (9).
factory node (project differs / free agent): fit -- all five nodes answer. C shows the shared writer on a stage-free path.
VARIETY: fit -- axes 6, 8, 9 and AR-1 are walked. No unknown value blocks or defaults silently.
DUPLICATION AND CONSISTENCY: fit_with_fixes -- 12.
CODE QUALITY: fit -- this is a plan. Every planned test is under 60 lines.
TESTS: fit_with_fixes -- M1 and M2 get killing rows. Findings 2, 3, 5 and 7 change rows.
class completeness: walked the readers of the four data files, the package-data reader shape, the CopyFS sites, the stage literals and the InLaunch callers. Analogs are named in 12.
probe: none -- plan gate.

## Findings

1. **Compile order (blocks).** C's DoD includes `./cmd/factory`. cmd imports exit_check, and exit_check/check.go::loadRules calls `pagescheck.SupportedPilot`, which A deletes and only D removes. Under F-a B, D changes Check's signature, but exit_cli.go::readExit calls `exitcheck.Check(s.Package, stage, d, nil)`, and D owns exit_cli.go "only under F-a option A". Fix: C's DoD becomes `./tools/record`, and C's cmd rows run in D's DoD. D owns exit_cli.go unconditionally. Name D (after E) as the node that runs go_checks whole.

2. **D trace.go::priorResults is inverted (blocks).** The line `if row.Stage != "tests" || ... { continue }` is a skip condition. With `row.Stage != r.Stage`, only final-stage results remain, and the owns loop already checks those. Tests-stage results never reach x.results, so requireResults reports "No live result" for obligations met at tests. Input: check_test.go::TestLocalCoverage, where CHK-1.1's result is at `tests` and the check runs at `report`. Fix: skip when `row.Stage == r.Stage`.

3. **D "index() records results; resultGap stays a query" (blocks).** resultGap's `if x.results[key]` ("Keep one live result") depends on executionGap marking results in order. If results are marked up front, every first result trips it. Fix: index counts results; resultGap flags a count above 1; requireResults checks for a count above 0.

4. **A: after_critic edge (blocks).** The edge "a fourth rule with a known predicate at after_critic -> accepted", which test 1 asserts, contradicts the validator's phase-bound predicate list and `RuleFor(rules, predicate)`, which takes no phase. Nothing executes after_critic rules, because exit_check runs only X1 and X7. DueRuleLines would still print such a rule as due, so the gate is shown and never checked (RULES Continuity). Fix: refuse any (when, checks) pair the code does not execute, and drop the edge and its row.

5. **C: Revise on a free record (blocks).** The draft says "Revise ... unchanged". Under F-c, editSource becomes `enter(stage)`, and pause.go::enter("") returns "unknown stage; use a stage from stages.yaml". So every change to a free row is refused, which W-564PGG evidence needs. Fix: a free record skips enter in both Add and Revise. TestFreeRecord revises a notes row.

6. **C refusal door (fix, does not block).** "a story route starts with factory story start in a later build" names a command that is not in this tree, against the draft's own section 1 rule and RULES Refusals and doors. Fix: make the door `factory record start --story <id> --mode <m>`.

7. **F-f test premise and edge (blocks).** record_cli_test.go::TestLocalRecordCommandsRefuseAWorker loops FACTORY_STORY over `exit_check`, not record. exit_cli.go's own `!local.InLaunch()` holds that guard, and F-f leaves it unchanged. Dropping the row (C test 5) deletes a live guard. No row covers record under FACTORY_STORY, and `FACTORY_STORY=QA-1 factory record add --story QA-2` is undecided. Fix: keep the exit_check row. Add record rows: FACTORY_STORY alone passes start and load; with FACTORY_KIND it is refused. Refuse a `--story` that differs from FACTORY_STORY, with a door naming this session's ticket.

8. **F-d never row (blocks).** Its form in empty-outcomes.yaml is unspecified, and record/story.go::EmptyAllowed reads that table. `{"section":"requirements","empty":"never"}` must be refused. Fix: never rows get a key of their own that EmptyAllowed excludes, plus an adversarial row in TestReadSchema and TestRecordValidators.

9. **Universality grep (blocks).** The pattern now matches 50 non-test lines. After A-D, matches remain in json tags (record/story.go, exit_check/result.go), section names shared with stage IDs (history.go, files.go, edit.go, exit_check gap) and `"none"` sentinels (rows.go check, walk.go::bindRules, walk_data.go stand, exit_check fallbacks), so "0 hits" cannot pass. Unnamed stage sites: trace.go::requirePlan's note stage "plan" and door "at plan", and requireResults' "report". Fix: check only stage comparisons and r.note stage arguments, with a named list of section-vocabulary sites. D takes the trace.go notes.

10. **W-564PGG table (fix; the edge fails until it is done).** g1-F6/g2-12 are closed in piece 2: local/store.go::Locked says "lock %s is held; no factory command running? delete %s", by the Lead's decision. So "blocks resume ... on all three paths" and "executor: the Lead names it" are false. F-b and F-f are ruled into piece 3 but are still listed under "waits for". The story and agent-led rows should say that no shipped command opens a routed record in piece 3.

11. **Residuals (fix, does not block).** g3-F4(c), the P13 person door, is left to L-450PGG, a knowledge secret_patterns record whose executor is "the piece that lands an authenticated person-answer writer". Ruling F-a defers that writer to "the piece that brings X7 back", so the two point at each other. g3-F4(d), story_local.go::localExit passing a lone X7 unknown (piece 6), is unnamed. So is g3-F6's edit.go::revision case-file refusal. Fix: the Lead proposes a piece 6 node with an id for the door and localExit, and names the revision refusal.

12. **Duplication.** (a) Blocks: rows/package.go::walkOtherTables still reads hook-points.yaml raw and calls `CheckHookTable(bytes)` beside E's hookTable. That is two readers, against the draft's own section 1, while section 8 says "unchanged call". Fix: E exports the one reader, and B calls it (E before B). (b) Does not block: pages_check.go::ReadIndex (piece 1) and secret_rows.go::LoadWithPatterns (piece 2) stay as package-data reader copies; name them with a node. cmd/factory/project_test.go::fixture (`os.CopyFS`) is a fourth copy site; give it to C or name it.

13. **testpkg location (does not block).** `factory/internal/` is outside size_ratchet GO_ROOTS, the budgets.json factory_code paths, universality NAME_ROOTS, rule_cuts CODE and refs CODE_DIRS. Fix: use factory/tools/testpkg, or add the root in a forge node.

14. **F-c carrier (does not block).** Under W-564PGG "without losing work", name where the moved symbols live (S ebb916e1 with a symbol list) in the piece 6 record. "Only if docs_build cannot compile" is already answered: map section 2 lists docs_build/cli.go and early.go as callers.

15. **Stale premises (does not block).** F4 and C4: W-550CZK is already in the session branch's owner-words.yaml, because origin/main is an ancestor of 5c9cf65b. It is not an ancestor of 895ce1a0.

16. **E (does not block).** DecodeJSON disallows unknown fields, so an existing host-probe.json carrying `synthetic` becomes errBadReceipt with the probe door. State that edge and give it a row, and say whether report.Synthetic stays. free_route sits in record-schema `header`, which lists record/1 fields; move it to the top level.

17. **A (does not block).** Under F-a B, nothing executes knowledge_outcome, yet it stays in "the predicate list the code executes". Say that it is declared but not executed until piece 6.

18. **B/C (does not block).** B says `rows.Load(root, route)`'s one caller is contract.go; C binds rows.Routes. Pick one.

## Spot-checks
These reproduce: F1; F8 (the only assignment is `*d.LocalCheckpoints = n`, and the same regex matched the `==` lines as a positive control); F6 (main.go::run checks before run, and report writes to stderr); the budgets premise (gate_rules counts rows with a ceiling of 50, and size_ratchet reads `id`); the critic assignments (plan, tests, report), so deleting validPair is safe; and the writerDoor sections, which match B's writer column. The readers of the four data files are all answered or owned by a node. knowledge_test.go asserts only that an error occurs, so it stays green.

## Trail
Read: the draft, brief and map (whole); g3 (whole); g4 findings; RULES (Minimal code, Refusals, Universality, One action, Continuity); P13, P23, W-564PGG, W-550CZK (origin/main). In the tree: pages_check/due.go; rows/{due,walk,walk_data,package}.go; record/{storage,edit,pause,fields,local_route}.go in parts; exit_check/{check,trace,result}.go; local/{caller,json}.go and store.go::Locked; host_adapter/adapter.go; cmd/factory/{project,exit_cli,main}.go, record_cli_test.go, rows_test.go; data tables.
Ran: the plan's grep on non-test files gave 50; the same grep on check_test.go gave 62 (control). `grep -c W-550CZK forge/owner-words.yaml` gave 2. `merge-base --is-ancestor origin/main` gave yes for 5c9cf65b and no for 895ce1a0. Also grepped the Lstat/DecodeJSON reader sites, the CopyFS sites, the callers of the changed APIs and the forge roots.
