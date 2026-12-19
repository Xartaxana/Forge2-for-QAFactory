# Re-review t-10516LOQ of t-10497LOQ fix round 2 (onboarding runs only the executor), head 5e57c5ee

critic: t-10516LOQ. Reviewed: w/t-10497LOQ `git diff 9d010b95..5e57c5ee` (4 files, +45 -13), tree /home/user/wt/t-10497LOQ. Node: L-512LOQ. Prior review: 20261219-t-10497LOQ-onboard-executor-review.md (F1-F4). Scope: the fix diff against F1-F4 only (non-goals).

## Verdict lines

- F1 (saver starved, request never ended): fit -- run.go onboardPlan seeds `ExecutorPages` from the onboarding row's `page`. pathSteps then writes one `other: across the request` step, so collect.Path and journal.PathEnd run. TestOnboardingRunsOnlyTheExecutor now runs under a real session and asserts `journal.Ended`. Probe 2 killed it: `the onboarding request is not ended: false <nil>`. onboard_test.go's `onboardPlan` now matches production. A residual on a valid table with no page is F5.
- F2 (agent road gate untested): fit -- the second `next` after onboard.json expects `done` and no free_plan stage_start. Probe 1 (the old probe 2 mutant) was killed: `the plan cannot be read after its gate`.
- F3 (duplicate world builder): fit -- `setupAs` is the one builder. `setup` and `onboarding` are one-line callers, and setupAs keeps setup's steps and order, including the `running` claim.
- F4 (silent `runs_on[0]`): fit -- `len(row.RunsOn) != 1` is a PackageDefect. TestOnboardingRowWithTwoRoutesRefuses edits the copied package table (1 match of `"runs_on":["onboard"]` in data/free-stages.yaml) and expects the defect text. Probe 3 was killed.
- tests (Q5): fit -- 3 of 3 probes killed. Every expected value comes from the prior review's F1/F2/F4 or from W-653LOQ. No duplicate row. No test was deleted; `onboarding` was rewritten onto setupAs with the same behaviour. Each added row reuses an existing world (host/setupAs). Red-before for F1: probe 2 shows the new assert fails when the seed is gone.
- VARIETY: fit_with_fixes -- F5 (does not block the merge).
- one road: fit -- the route and page are read from the table's onboarding row (data), with no name branch. The page is the row's own key, as brief.go already reads it (`stagePage`).
- factory node (project differs / free agent): fit -- unchanged from the prior review; the fix adds no project-facing form.
- DUPLICATION AND CONSISTENCY: fit -- F3 is resolved. none found: grepped `ExecutorPages` (readers brief.go:199, save.go:287, gates.go:292/350, and T1 only) and `func setup|func onboarding(` in tools/free tests. Positive control: the grep hit the diff's own run.go:104 and run_test.go setupAs.
- CODE QUALITY: fit -- onboardPlan is 15 lines with nesting 1; setupAs is 20 lines; no dead branch, no unread result.
- architecture: fit -- no AR-n applies to factory/tools/free (prior review, unchanged). Producer/reader walk: the new producer of `ExecutorPages` has readers brief.go:199 (deduped against stagePage at :200), save.go:287 (now fed) and gates.go (T1, which never runs for an onboarding).
- class completeness: walked F1's surface (pathLine returns without closing when steps are empty) over every way an onboarding plan can be empty. A shipped row with a page: fixed. A valid row with no page: F5. Two routes, or none: refused (F4). No other Plan field is newly read.
- hygiene: fit -- the diff and commit message have 0 Cyrillic matches (control `Ж` matched 1); the diff has 0 CR bytes and run.go is ASCII text.
- probe: 3 runs through forge/tools/mutate_once.py --root /home/user/wt/t-10497LOQ, each with a green control first: 3 killed.

## Findings

F5 -- VARIETY, does not block the merge; fix in this round recommended. run.go:103-105.
The new `if row.Page != ""` takes a silent road when the onboarding row has no `page`. The rows reader accepts such a row: tools/rows/free_stages.go makes `page` optional, and TestOnboardingVersionReads (rows/free_stages_test.go:118) loads an onboarding row with no page without error. In that case `ExecutorPages` stays nil, `planSteps` is empty (Actions nil), and pathLine returns at save.go:292 with no path line and no `path_end`. That is F1's exact effect: the request is listed `open`, and collect's CLI would later end it as the session's open one.
Input: a package table whose onboarding row drops `"page":"onboarding"`. Wrong output: a `done` onboarding with an unended journal request, and nothing logged.
The shipped row carries the page, so this does not block the merge, the same weighting as F4 had.
Fix (the shape is the Lead's decision):
- (a) In onboardPlan, refuse `row.Page == ""` with the same PackageDefect as the route count, symmetric with F4, inside owns. An onboarding executor with no craft page is a package defect anyway.
- (b) The prior review's fix (b): saveOnboard closes with a file-less PathEnd when there are no steps. This needs save.go in the owns.

## Seam and class notes

- newRunner/onboardPlan's error road is unchanged. The F4 refusal replaces the empty-route refusal with a superset (0 or more than 1 route). The PackageDefect text names both.
- With the page seeded, `free status` now prints the onboarding page in its `handed` line (state.go), and the brief lists the page once (brief.go:200 dedupe). Both are accurate, so neither is a finding.
- The brief's open edge remains: a live host `free start --onboard` is not proven (stub host only). This is named, not a finding against this diff.

## Spot-checks

1. The F1 premise was re-read at save.go:276-334. `handed` comes from `ExecutorPages`, `rest` becomes one `other: across the request` step, and PathEnd follows. Probe 2 confirms that the seed is what makes the request end.
2. F5 premise: free_stages.go newFieldProblem refuses only a blank or spaced `page` and never a missing one on an onboarding row. A grep for `"onboarding":true` rows without `"page"` gave 6 test sites, including the accepted one at free_stages_test.go:118. Positive control: the same grep with no filter gave 7 hits.
3. The F4 test edits the copy that `host` makes (stub_test.go hostOf walks pkgRoot data/craft into the store's package). The replace matches once, so a non-match would fail the test rather than pass silently.
4. Mechanical layer: the builder's DoD tails (gofmt, go-crap, errcheck, dead) did not reach this dispatch. This is a request to the Lead; I did not run them. Ratchets: no CI run was named, so none was read.

## Trail

- Read: c17.brief.md; the prior review (main repo); `git diff 9d010b95..5e57c5ee`; run.go:85-112; save.go:270-334; brief.go:190-210; gates.go:280-300, 340-356; onboard.go:122-143; rows/free_stages.go:70-175; rows/free_stages_test.go:105-130; onboard_test.go:14-70; run_test.go:160-192, 1380-1420; data/free-stages.yaml rows 4-5; commit 5e57c5ee message.
- `git status --porcelain`: empty before probe 1 and after probe 3.
- Changed tests, -v -count=1: TestNextOnboardingHandsTheExecutorFirst, TestOnboardRouteSaves, TestOnboardingRunsOnlyTheExecutor and TestOnboardingRowWithTwoRoutesRefuses all PASS; `ok factory/tools/free 0.158s`.
- Probe 1, run.go `	if r.onboard {` (readPlan) -> `	if false {`, TestNextOnboardingHandsTheExecutorFirst. Control PASS. Mutant: `next_test.go:373: free: the plan cannot be read after its gate: .light-factory/free/r-faa3c46e/plan.json is missing`. `outcome: killed`.
- Probe 2, run.go `	if row.Page != "" {` -> `	if false {`, TestOnboardingRunsOnlyTheExecutor. Control PASS. Mutant: `run_test.go:1404: the onboarding request is not ended: false <nil>`. `outcome: killed`.
- Probe 3, run.go `if len(row.RunsOn) != 1 {` -> `if len(row.RunsOn) == 0 {`, TestOnboardingRowWithTwoRoutesRefuses. Control PASS. Mutant: `run_test.go:1417: two routes: <nil>`. `outcome: killed`.
- Verification run (DoD): `cd factory && go test ./tools/free/ -count=1` -> `ok factory/tools/free 51.951s`.
