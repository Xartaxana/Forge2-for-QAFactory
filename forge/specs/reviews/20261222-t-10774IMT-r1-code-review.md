# Code review of R1 (the hook line leaves), diff 148fb7e8..ae9c9514 (critic t-10779IMT, 22.12.2026)

Judged against card R1 of forge/specs/20261222-safety-exit-check-draft.md with the rulings F9, F10 of forge/specs/20261222-safety-exit-check-rulings.md. Worktree C:/QAFactory/forge2-wt/t-10774IMT, head ae9c9514, `git status --porcelain` empty before and after every probe.

- R1: fit_with_fixes -- all 18 items are done and the launch road (Confirmed, probe, grant, opened rows, masking, resolver) still works; 0 blocking, 9 fixes before merge, none adds logic
- tests: fit_with_fixes -- 2 of 3 probe mutants killed; the F9 row "another selected profile" passes without sameHost (finding 5); `register --write` is checked 4 times; TestHookIsNoCommand repeats an existing row
- one road: fit -- nothing in the diff reads a harness name; the profile reads no `hook` or registration key; an unknown harness takes the agent-led road as before
- factory node: fit -- the card carries `project differs:`, `free agent:` and the harness answer; START.md tells the operator to remove an old `factory hook` line
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- the removed opened.Allows is now copied twice in tests (finding 6)
- CODE QUALITY: fit_with_fixes -- 4 stale comments or texts (findings 1, 2); no new function over 60 lines or 3 nesting levels; `python -B forge/tools/go_checks.py dead` prints 0 findings
- VARIETY: fit -- no new block and no silent default; an unknown harness goes agent-led as before
- class completeness: walked the removed names (hook, Checked, Proven, Status, synthetic, marker, registration, host_unproven, OldCost, outward_write, closed_points, Allows, OpenRequest, HostIDs) over factory/, forge/mechanisms.json, forge/universality-names.json and forge/ci-jobs.json; leftovers are in findings 1, 2 and 8

## Findings

1. Stale comments that name removed code (fix before merge, no logic):
   - factory/tools/host_adapter/adapter.go, the comment on `errBadSessionProfile`: "read by Session and Checked". Checked is gone. Write "returned by envProfile, so Session and Confirmed name it".
   - factory/cmd/factory/project_test.go, the comment on `TestInstalledRequest`: "the unproven host line in it". The test now asserts that no such line appears. Write "no host line in it".
   - factory/tools/paths/paths_test.go::TestResolve* (comment "the hook names the move by the sentinel") and factory/tools/opened/branch.go::Branch ("F5 (a) of the hook draft"). The builder named these as outside its owns. Both files belong to this node's packages. The Lead widens the owns by these two files and fixes them in this round: in paths_test, "a caller names the move by the sentinel"; branch.go may keep its source citation.
   - factory/tools/paths/paths.go::ErrDotDot: the comment says it exists "for a caller that names the move". No non-test caller outside paths uses it (Grep `ErrDotDot` over factory/ hits only paths.go and paths_test.go). Unexport it as `errDotDot`, or drop the clause "for a caller ...".
2. factory/tools/rows/assignments.go::compileAssignments, refusal text: "a staged lines" is a broken phrase left by the cut. Write "lines on a staged row". No logic.
3. An old or invalid host-probe.json has no door the person sees. I traced it: `free start` -> prepare (Checked is gone) -> Confirmed -> active -> selected -> DecodeJSON refuses `marker` -> why = "invalid probe receipt; run factory host_adapter probe --profile <id>". Then free.go::start drops the why (`_, confirmed, _ :=`), and agentStart writes the fixed why "no confirmed launch". The request runs agent-led. The person and the operator see no door. Only `host_adapter probe` or `register` without `--profile` print it. Before R1, prepare refused every store command with the door, so this is new silence. It also covers a changed package digest after an upgrade. The card's claim of "a stated door" holds only for the unit (TestOldReceiptRefused). failure_class spec: card item 4 promised a door that nothing prints. Fix: pass Confirmed's why into agentStart and write it into the road row's `why` instead of the constant. This is one parameter and no new branch, so it adds no logic. Whether start also prints it is the Lead's call, and printing would add a line. Not blocking: ruling F10 says no release shipped a receipt.
4. factory/START.md "Recover the assignment": "State that the exit check, project knowledge and persistence were unavailable." The exit check is N3 and is not built. Between this merge and N3, START names a check that does not exist. The words are card item 17's (failure_class spec). Fix: R1 writes "State that project knowledge and persistence were unavailable", and N3 adds "the exit check" when it ships. No logic.
5. factory/tools/host_adapter/launch_test.go::TestProbeConfirmsOnlyWithTheGrant/receipt_bindings, the row "another selected profile". The sameHost mutant survived: with FACTORY_HOST_PROFILE=fixture-two the grant, which is bound to fixture-one's hash, refuses first. The row never reaches sameHost. sameHost is still needed in this case: the grant is replaced for fixture-two without a new probe, so the receipt still names fixture-one. Fix: in the row, give fixture-two the grant first (`grant --answer grant --replace` under fixture-two), then assert `!ok` and that why contains "probe profile differs". No logic.
6. Duplication: opened.Allows was removed and its body came back as two test helpers: factory/tools/opened/opened_test.go::opens and factory/tools/free/ask_test.go::opensAt (about 15 lines each, the same loop over Read/Branch/Standing/Match). Matching is opened's own contract, and its tests keep `opens`. Fix: delete `opensAt`. In TestBanOptionOpensARowForItsBranch and TestBanRefusalsAndKeepClosed, assert the stored row (`opened.Read` -> one standing row with Glob `src/**` and Branch `main`) and the status line, which the test already reads. The worktree and branch cases are TestBranch's in opened. No logic.
7. Test rows to cut, weakest first (no logic):
   - factory/tools/host_adapter/adapter_test.go::TestProjectCannotChooseSessionOrPermitGuard: the `register --write --profile` check and its "project granted registration" message. This is now only a usage refusal.
   - adapter_test.go::TestCommands: the `register --write` check. It duplicates TestBadArgumentsAndProfiles's row `{"register","--write"}` and the TestCheckArgs row.
   - factory/cmd/factory/verbs_test.go::TestHookIsNoCommand (12 lines plus the imports bytes and io). It repeats project_test.go's usage table row `{[]string{"nosuch"}, "usage: factory journal"}` (exit 2 for an unknown command), and its "table names no hook" half is true by construction of `commands()`. If card row 3 must be visible, add one row `{[]string{"hook", "--point", "x"}, "usage: factory journal"}` to that table.
8. factory/cmd/factory/verbs_test.go::TestNamedVerbsAreShipped exempts the span `` `factory hook` `` (builder decision 3). Test code now exists to serve one sentence. Fix: START.md says "If your harness settings still hold an old hook line that calls the factory, remove it." with no backticked command, and the `slices.DeleteFunc` line and the `slices` import leave. The operator still learns what to remove. No logic.
9. forge/mechanisms.json, row `factory/tools/opened`: "protects" still says "A write in her product repository opens only through her recorded option". After R1 no code reads the rows to permit or refuse anything. They are written (`free said`) and listed (`free status`), and N3 is their next reader. Fix: "her recorded option is stored for one glob and one branch and listed by `free status`; the exit check (N3) reads it". No logic.

The witness failure the coordinator asked about is not a product defect. Its cause was my probe:
- The two red tests in r1-witness.txt (TestLaunchReceiptHoldsNoCost, TestProbeConfirmsOnlyWithTheGrant: "mkdir ...\001\probe\<id>: The system cannot find the path specified") are the only host_adapter tests that reach probeLaunch.
- Their error text matches my mutant 3 (the builder's MkdirAll replaced by `error(nil)`, run by forge/tools/mutate_once.py in the same worktree), whose own output was the same line.
- The witness's host_adapter run ended before 01:25:19 (the file's mtime). My three mutant runs were made in that same window, before the witness printed "== done", while the runner had the mutant bytes in adapter.go.
- Nothing in the code removes `probe/`: no RemoveAll in host_adapter, every test uses its own t.TempDir, and the package-level variables in the tests are constants (cardArgv).
- The four later green runs (no mutant present) agree.

Fix: none in the code. In the process, a critic's probe never runs while another run reads the same tree: wait for the witness's end line, or probe in a copy. See the snag line. What to measure, if the Lead wants proof: rerun `go -C factory test -count=1 ./tools/host_adapter/` once under load with the tree clean.

## Builder's decisions

- (1) openRequest -> requestOpenUnder: keep it. The old name read as a verb ("open a request"); the new one says what it returns. The cause was the card's DoD Grep `-i OpenRequest`, which also hits the kept private name (failure_class spec). Renaming code to satisfy a grep is the wrong reason, but reverting now is churn with no gain.
- (2) os.MkdirAll of `probe/`: correct and needed. The synthetic marker's s.Create made the folder in the base (base adapter.go::synthetic). Mutant 3 removed it and was killed. Less code: fold the two refusals into one (`err := os.MkdirAll(parent); if err == nil { err = os.Mkdir(l.Dir) }`, one door). This is optional and adds no logic.
- (3) exemption: remove it, see finding 8.
- (4) row 3 replaced by `register --write` and `factory hook` refusals: the `probe_state` refusal is covered by TestBadArgumentsAndProfiles `{"x"}` (an unknown word). It is acceptable, and finding 7 trims the doubles.
- (5) row 5 with no dedicated test: accepted. TestStrictProfileAndPages's "unknown" row (`"extra":"m"` refused by load) covers any undeclared key, `hook` and `registration_place` included, because both left the struct.
- (6) the knowledge-slot pin: it was recomputed against the new text. TestEmptyStoreKnowledgeSlot passed in the witness (free ok, 182.6 s).

## factory/RULES.md, by heading the diff touches

- Minimal code: kept. About 3,070 lines leave and none of the removed code produced a testing result.
- Refusals and doors: finding 3, a refusal whose door reaches no one on `free start`. Every other kept refusal keeps its door (withProbeDoor, unreadableReceipt, receiptProfile).
- Text shown to a person: findings 2 and 4.
- Contracts between code and roles: kept. `register --print` stdout begins with `entry place:` and the golden is updated.
- Writing factory code: subcommand table, kept. `hook` left `commands()` and its mechanisms row left.
- Universality across projects: kept. No harness name is read; the codex profile lost its three `unknown` rows.
- One action, one way: finding 6.
- Continuity between stages: producers and readers were removed together (HostUnproven, outward_write's readers, hook-points binding). The knowledge stores' old `hook_registration` and `closed_points` events are skipped by the existing unknown-key reader (TestUnknownKeyEventIsSkipped).
- Changing the factory: the five commit messages name no invariant (`git log` bodies read: "axes: not a mechanism" only). Fix: the merge message names Refusals and doors, One action one way, Universality and AR-4 as the draft's section 1 lists them. No logic.

## fixes:

- F1 comments in adapter.go, project_test.go, paths_test.go, paths.go (and the owns widening for paths_test.go and branch.go): no logic
- F2 refusal phrase in assignments.go: no logic
- F3 Confirmed's why into the road row: no logic (one parameter); printing it would add a line, the Lead's call
- F4 START.md drops "the exit check" until N3: no logic
- F5 the receipt_bindings row grants fixture-two before asserting: no logic
- F6 delete free/ask_test.go::opensAt, assert the stored row: no logic
- F7 cut 2 `register --write` checks and TestHookIsNoCommand: no logic, about 20 lines fewer
- F8 START.md wording, drop the exemption: no logic, 2 lines and 1 import fewer
- F9 mechanisms.json opened row's protects: no logic
- merge message names the invariants: no logic

Less code in the 260 added lines: F6 (-16), F7 (-20), F8 (-3), the folded MkdirAll (-3). The 18-line `wild` block in factory/tools/knowledge/knowledge_test.go::TestDoorTexts copies the key table to test a `*` field. The shipped `stand` key already holds `variants.*.address`, so one row `{"stand.bogus", "x", "variants.<name>.address"}` in the existing table checks the same `<name>` rendering (cli.go::fieldList) with no table copy (-17; estimate, not verified: the stand refusal text was not run).

## Spot-checks

- Card DoD Grep `-i "hook-points|HookTable|probe_state|host_unproven|Proven\(|OpenRequest|HostIDs|registration_place" factory/`: 0 hits; control `-i CheckProfile`: 18 hits. `tools/hook` in factory/, mechanisms.json, universality-names.json: 0; control `tools/opened` in mechanisms.json: 1.
- `-w hook` over factory/: the hits left are craft "seed hook", RULES friction, secret_rows (forge/hooks/secret_scan.py, not the factory hook), finding 1, and the START line.
- Confirmed's callers: free.go::start, run.go::granted. Grant: free.go, state.go, run.go. Session: project.go. CheckProfile: rows/package.go. All are kept.
- opened non-test callers: Add, Refuse, Branch (ask.go), Read and Standing (free.go status). Match is used only inside opened (the count walk) and by tests until N3.

## Probes (forge/tools/mutate_once.py --root C:/QAFactory/forge2-wt/t-10774IMT, control green each time)

1. adapter.go::checkedReceipt, `|| r.PackageDigest != s.ApprovedDigest` dropped, test TestProbeConfirmsOnlyWithTheGrant/receipt_bindings: outcome killed ("another package digest confirmed").
2. adapter.go::sameHost, `id == profile` -> `id != ""`, the same test: outcome survived (finding 5).
3. adapter.go::probeLaunch, MkdirAll -> `error(nil)`, TestProbeConfirmsOnlyWithTheGrant: outcome killed ("test launch folder unavailable").

## Trail

Read: the dispatch header h23.txt; draft sections 2 and 5; the rulings whole; RULES.md whole; the diff of START.md, main.go, project.go, project_test.go, verbs_test.go, journal.go, opened/*, paths.go, patterns.go, mechanisms.json, free/brief.go, free.go, rows/*, data/*, ask_test, brief_test, stub_test, knowledge_test, launch_test, the golden; adapter.go 138-709 whole; launch.go::Confirmed; free.go 160-235; run.go::granted; knowledge keys.go::matchesField and cli.go::fieldList; adapter_test.go 80-260 and 395-455; launch_test.go 370-434; the base's synthetic/Checked (`git show 148fb7e8:...adapter.go | grep`); r1-witness.txt; the commit bodies.
Ran: `git diff --stat` (41 files, +259 -3073); the greps above; three mutants (outcomes above); `python -B forge/tools/go_checks.py dead` -> "dead: 0 findings" (no positive control run).
probe: 3 runs, recorded above.

## Fix round checked by the Architect (base ae9c9514, head d8453d3d; border 0)

The fix diff `git diff ae9c9514 d8453d3d` (14 files, 40 lines in, 102 out) was read whole outside the tests and by its statistics in the tests. It adds no function, branch, state or write path: free.go::agentStart gains one parameter in place of a constant; adapter.go::probeLaunch folds two refusals into one with the same door; one exported name becomes unexported; the rest is comments, texts and test rows.

By the review's verdict headings:
- tests: the row of another selected profile now reaches adapter.go::sameHost (red on the mutant, green on the code, the builder's two runs); two doubled checks and one repeated test left.
- one road: unchanged, no harness name read.
- factory node: unchanged.
- duplication and consistency: the second copy of the matcher loop (ask_test.go::opensAt) left.
- code quality: the stale comments and the broken refusal phrase are fixed; no new function.
- variety: unchanged.
- class completeness: Grep `opensAt|TestHookIsNoCommand|ErrDotDot|a staged lines` over factory/ gives 0 hits, positive control `errDotDot` hits paths.go.

Per fix: F1 fixed (adapter.go, project_test.go, paths_test.go, branch.go, paths.go::errDotDot); F2 fixed (rows/assignments.go::compileAssignments); F3 fixed (free.go::startLocked passes the reason, agentStart writes it; every refusing return of launch.go::Confirmed carries a non-empty reason, read by the Architect); F4 fixed (START.md); F5 fixed (launch_test.go); F6 fixed (ask_test.go); F7 fixed (adapter_test.go, verbs_test.go, project_test.go); F8 fixed (START.md, verbs_test.go); F9 fixed (forge/mechanisms.json). Less code: the folded probe folder refusals and the one stand row in knowledge_test.go::TestDoorTexts, both done.
