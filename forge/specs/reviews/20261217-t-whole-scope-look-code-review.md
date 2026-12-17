# Code review t-10428LOQ: whole-scope look N1 (w/t-10427LOQ, e3f53f94..2eb8ec20)

Critic, diff gate. Spec: forge/specs/20261217-whole-scope-look-spec.md, r2 (section 12) over r1. Tree: a byte copy of /home/user/wt/t-10427LOQ at 2eb8ec20 with its own git admin dir (scratchpad/t-10428LOQ-1/tree); the worktree was only read.

## Verdict lines

- factory/tools/free/gates.go: fit_with_fixes -- (22)-(26), T2-b/T3-b, blockAccount as spec step 1 and F5/F6; finding 2 (a list with no named target), finding 5 (tidy).
- factory/tools/free/brief.go: fit -- `scope` is "" without `TargetsSet` or targets; one home `part_scope`, `part_account` per stage, `task`/`id` filled so RenderBrief sees no unused slot.
- factory/tools/free/state.go: fit -- `leftNotes` only when `doc == nil`; reads through readObject, readPlan, readRecord, blockAccount, accountEntries, looked (F13); view stays 50 lines.
- factory/data/assignments.yaml: fit -- base plus exactly step 4 with F1, F2, F3, F12 (3 new rows, 4 changed rows; one-off decode in the trail). One reasoned wording change: the free_check `part_account` reads "Write yours last ... as this block. Keep the block current after each page." (spec "Write it last ... as this block:"); "yours" disambiguates after F2's sentence. Not a finding.
- factory/data/gate-rules.yaml: fit -- T2/T3 `over`, `debt`, `door` as step 8 and F9; `class: presence` kept.
- forge/mechanisms.json: fit_with_fixes -- finding 1.
- tests: fit_with_fixes -- findings 3, 4; the rest below.
- commit text: fit -- names AR-1, AR-2, AR-23 beside the 1.2 headings, the axis block of section 6, the fixtures of step 9; Cyrillic 0.
- ONE ROAD: fit -- run and next both reach `runner.gate` (next.go::gateHanded -> r.gate; run.go) and render briefs through Slots/CheckSlots (run.go only callers); no language, project or route name is branched on (`later[p.Route]` is the table's set; `main`/`ordinary` are the plan form's own words, F11).
- FACTORY NODE: fit -- spec 1.4 carries `project differs:` (n/a, package-internal forms) and `free agent:`; nothing here does worse than a free agent told the same.
- VARIETY: fit -- an unknown list or account is a problem (a return, then a debt), never a pass, a block or a person's question; T1's new problems join its existing one return and dead end (axis 9). One gap, finding 2.
- ARCHITECTURE: fit -- AR-1 (one reader per fact: readTargets, sameTarget, accountEntries, blockAccount shared by T2, T3, end print), AR-2, AR-23 named; producers (planner, executor, checker texts) and readers (T1, briefs, T2/T3, part_unmade, end print) land in one commit.
- DUPLICATION AND CONSISTENCY: none found -- grepped factory Go for fence/block readers (```` ``` ````, `fence`, `Block(`): knowledge.go::fenced/dataFence write a fence, pages_check/selfcheck.go::generatedBlock reads a bullet block, neither reads a fenced JSON list; blockAccount is the first. Name matching has one home (sameTarget). No second path builder for plan.json beyond `shown(...)` repeats (finding 5).
- CODE QUALITY: fit_with_fixes -- no new function over 60 lines (gateCheck 473-497, gateWork 442-468, view 355-404) or over 3 nesting levels (gateCheck and leftNotes reach 3); finding 5.
- TESTS: fit_with_fixes -- killing power: the one valid probe killed (leftNotes guard); rows read for the rest (below); findings 3, 4.
- class completeness: walked T2/T3 twins (one accountProblems, account read from work.json vs the last ```targets block), both roads (runner, led), the end print (executor and checker halves), the old world (briefs, T1, T2, T3, end print, part_unmade), the list's empty/broken shapes (absent, null, "x", [], [1], blank names) at T1 and at T2/T3; residuals: finding 2 (this round), finding 1 (this round).

## Findings

1. forge/mechanisms.json, rows gate:T2 and gate:T3, field `detector` -- fix before merge, non-blocking. Text: "TestGates account rows; next_test, run_test debt cases". Input: Grep `sign-up|accountProblems|"targets"` -i over free/run_test.go -> 0 (control: `|TestLeftovers` -> 1); run_test.go is not in the diff (F10 cut test 5). The sentence claims a run_test case the body lacks. Also F7 says gate:T1-gate:T3 name the calibration row in `detector`; T1 does, T2 and T3 do not. Fix: in both rows replace "next_test, run_test debt cases" with "next_test TestNextReturnsOnceThenDebtsAnOmittedTarget; the forge/calibration.md row of W-631LOQ counts account entries with looks of 1 or more whose target no row of that tester names".
2. factory/tools/free/gates.go accountProblems (the `len(p.Targets) == 0` branch and the per-target loop) -- fix before merge, non-blocking (reachable only when plan.json changes after T1; T1 (22)/(23) dead-ends these lists otherwise). Inputs at T2/T3 with a passed T1: plan `"targets": []` -> "`<plan>` holds `targets` that are no list of targets" (false: it is a list); plan `"targets": [{"name": " ", "weight": "main"}]` or `[1]` -> TargetsSet true, every name blank, the loop skips all -> no problem, T2/T3 pass with no account read: an unknown list passes, against 1.6/E13's direction. Fix (no new logic beyond one predicate): replace `if len(p.Targets) == 0 {` with `if !slices.ContainsFunc(p.Targets, func(t Target) bool { return t.Name != "" }) {` and its text with ``"`%s` holds no list of targets with a name, so no account can be read against it"`` (keeps the row "T2 plan list not a list" matching `no list of targets`). Optional row: TestGates "T2 plan list of blank names" `planWith(`[{"name":" ","weight":"main"}]`)` -> `no list of targets`.
3. factory/tools/free/next_test.go TestNextReturnsOnceThenDebtsAnOmittedTarget -- fix before merge, non-blocking. Its comment says "a debt each for T2 and T3"; it asserts `debts < 2` over all stages. With two checkers T3 alone gives 2 debts naming the target, so a mutant dropping the accountProblems call in gateWork survives this test (traced: T2 gives no return and no debt; T3 returns and debts twice; `back >= 0`, debts 2). The door stays covered by TestGates "T2 target missing", so not blocking. Fix: count per stage, `debts[str(r["stage"])]++`, and require `debts["free_execute"] >= 1 && debts["free_check"] >= 1`.
4. factory/tools/free/state_test.go TestEndPrintLeftOnlyWithoutSave -- fix before merge, non-blocking. leftNotes' checker half (`notLooked(p, "checker k", blockAccount(b))`) has no row: the happy run's checks/<k>.md carry `looks: 1`, so deleting the checks loop prints the same and survives (traced, not run: probe cap). Fix in the same test, same world: before the first status also write `checks/1.md` as "f\n```targets\n[{\"target\":\"t\",\"looks\":0,\"not_looked\":\"q\"}]\n```\n" and require `not looked by checker 1: t -- q\n`; the save.json half already asserts `not looked by` absent.
5. factory/tools/free/gates.go gateCheck (lines 479, 482, 493) and gateWork (line 467) -- fix before merge, non-blocking. `shown(root, filepath.Join(record, "plan.json"))` is built four times, the new one per checker inside the loop. Fix: one `planName := shown(root, filepath.Join(record, "plan.json"))` at the top of gateCheck used at 479, 482, 493.

## Seam and class notes

- Seam (Lead, F6 A): gate:T1's `detector` already names "the calibration row ... (W-631LOQ)"; forge/calibration.md has no such row yet (Grep `W-631|targets` over its row lines -> 0; control `K18` -> 1). The landing commit must add it, or the detector names a missing row.
- Seam L-498LOQ: `afterGate` untouched; E5 holds (T1 never re-run for an old plan).
- Old world, read and traced: executor/checker briefs byte-equal (golden EXECUTE x3, CHECK_K x2 `want` unchanged; brief_test old-plan rows); T1 not re-run; T2/T3 nil on `!TargetsSet`; free_final only the part_unmade clause (+68 B); the end print adds `not done:` lines for an old `work` record without save.json -- by F5 (A), not gated by `TargetsSet`, as the spec chose.
- T2 for a record with no plan.json: not a regression. T2 is reached only past T1 (readPlan dead-ends there; `without` is never offered for plan_form/work_form, run.go::choicesFor), and both roads read the plan before any later stage (run.go::readPlan errors "the plan cannot be read after its gate"; next.go::gateHanded `i > 0`). Only a plan.json removed or broken after T1 meets the new line, and a problem there is the safe direction (E13).
- Floor, not fence (W-632LOQ), every new sentence read: "the least you look at, never a limit", "A target you meet on the way is added and looked at", "going deeper ... is free", "Shares choose the next look; they cap nothing", "a target they added is on your list too", free_plan "never a limit: they add what they find"; code never reads an added target (row "T2 added target only"). Breadth-first sequencing is the owner-approved rule 2. Grep `only the listed|look only` -> 0 (control `the first one met` -> 1).
- No U3 tuning (W-586LOQ): banned pattern over the new and changed texts -> 0 (control over deep-look.md -> `message`); `covered` 0.
- No reason judged (W-598LOQ): `accounted` reads `not_looked` for blankness only; row "T2 any reason passes".

## Tests (Q5)

- Rows map to spec test 1-4, 6, 7 with F10 cuts done; sources named in each `Expected from:` (W-631LOQ, W-632LOQ, spec r2). No duplicate row found; no pin on role text or script source; the next_test world is one stub run, as its neighbours.
- Killing power by reading (cap reached): targetProblems -- each of (22)-(26) has a row matching its own text, and "22 not read on answer" kills an `onLater` always-true; scope slot -- TestFragmentSlotsEqualGolden compares byte-equal to golden `scope, executor`/`scope, checker` and requires "" with `TargetsSet=false`; accountProblems' `TargetsSet` guard -- "T2/T3 plan before the update"; blockAccount last-block -- "T3 last block counts" (a first-block reader reads `[]` -> 'the login page' missing).
- Missing rows: findings 3, 4. Invalid JSON in a block is an equivalent of "unclosed" (both nil), no row needed.
- probe 1: accountProblems `if !p.TargetsSet {` -> `if false {`, test TestGates/T2_plan_before_the_update: outcome invalid -- control "must pass" not met because TestGates has no t.Run subtests (my selector; the control run itself showed `--- PASS: TestGates`).
- probe 2: blockAccount `== "```targets" {` -> `== "```targets" && start < 0 {`, test TestGates/T3_last_block_counts: outcome invalid, same cause.
- probe 3: view `if doc == nil {` -> `if true {` (leftNotes guard), test TestEndPrintLeftOnlyWithoutSave: control PASS, mutant FAIL `state_test.go:256: save.json present:`, outcome killed.
- targetProblems and the scope slot: probe: none -- the hard cap of 3 mutant runs (invalid included) was spent; killing power read above. Snag: TestGates rows cannot be selected one by one by the runner (no t.Run), so a per-row probe of that table needs the whole TestGates as `--test`.

## Spot-checks

- Builder: `go test ./tools/free ./tools/rows` green -- reproduced (control below).
- Builder: +1581 B executor, +1831 B checker with two targets, 0 B without -- golden `scope, executor` 1581 B, `scope, checker` 1831 B; EXECUTE/CHECK_K wants unchanged.
- Builder: part_unmade +68 B, free_plan +608 B -- decode: part_unmade 217 -> 285, free_plan 5789 -> 6397; golden PLAN x3 +608, unmade x2 and FINAL +68.
- DoD (c)/(d) script output was not attached verbatim; I reproduced the content (trail). go-cognitive/go-crap: not re-run (ratchets are CI's); `gh run list --branch w/t-10427LOQ` printed nothing, so no CI result to read yet.
- CRLF: carriage-return counts equal at base and head for every changed factory file and mechanisms.json.
- Builder's `similar:`/`friction:` lines: not in the dispatch digest or the journal rows for t-10427LOQ; not checked.

## Trail

- Read: spec whole (r1 + r2); relay (W-631LOQ, W-632LOQ, the four rules); diff of gates.go, brief.go, state.go, gate-rules.yaml, tests, fixtures, happy stub, mechanisms rows, commit text; gates.go 95-190, 440-560; run.go 412-425, 546-640, 780-795; next.go 147-170; save.go 20-31; state.go 355-404; rows/walk.go 211-220; pages_check/selfcheck.go 139-157; run_test.go patched, TestLeftoversAreDebtsAndDroppedRows; forge/tools/mutate_once.py.
- `cd tree/factory && go test -count=1 ./tools/free/ ./tools/rows/` -> `ok factory/tools/free 32.517s`, `ok factory/tools/rows 0.472s`.
- `git --no-optional-locks status --porcelain --untracked-files=all` in the copy before probes and after: empty; worktree status empty.
- Probes: `python3 -B forge/tools/mutate_once.py --root <copy> ...` x3, outcomes above (invalid, invalid, killed); timeout 600000 ms.
- One-off decode of assignments.yaml rows base vs head: keys 64 -> 67, added part_scope/null, part_account/free_execute, part_account/free_check; changed free_plan, free_execute (+`%(scope)s`), free_check (+`%(scope)s`), part_unmade; banned pattern in new rows: [].
- Golden base vs head: 5 wants changed as step 6, 5 unchanged with the `scope` slot, 2 new scope cases.
- Cyrillic in the factory diff 0, commit text 0 (control: one Cyrillic letter -> 1).

## Lead check of the fix round (984eb9b3 on reviewed 2eb8ec20)

Border: 0 counted kinds (5 files, +19/-16; gates.go: one local variable, one existing branch's condition and text as finding 2 prescribes; no new function, branch, state or write path). Builder model below the Lead: the Lead checks.
- fixed: 1 mechanisms.json gate:T2, gate:T3 detector names TestNextReturnsOnceThenDebtsAnOmittedTarget and calibration row K19.
- fixed: 2 gates.go::accountProblems, `slices.ContainsFunc` on a non-blank name, new text; TestGates row "T2 plan list of blank names".
- fixed: 3 next_test.go per-stage debts, free_execute and free_check each >= 1.
- fixed: 4 state_test.go checker-block row `not looked by checker 1: t -- q`.
- fixed: 5 gates.go::gateCheck one planName.
Questions: spec fit and edges unchanged except finding 2's direction (an empty or blank list after T1 is now a problem, as 1.6 asks); duplication reduced (planName); code quality: no new function; tests: findings 3, 4 close the surviving mutants the critic traced; class completeness: T2/T3 share accountProblems, one fix covers both.
