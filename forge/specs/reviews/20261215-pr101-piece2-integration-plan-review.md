# t-10296PGG -- critic: plan review of the PR 101 piece 2 integration node (t-10294PGG)

Plan: forge/archive/20261215-pr101-piece2-integration-node.md at 1e56a35a. Base tree /home/user/wt/review-p2 at b509064c, which is clean. PR head: origin/w/free-request-pilot = ebb916e1. Forks (a1) to (e1) are ruled, so I judge each ruling only against the rules and invariants.

## Verdict lines

- plan: blocker -- 3 blocking findings (F1, F3, F4), all fixable in the plan text. failure_class: spec.
- I1 local/refusal.go: fit_with_fixes -- F10
- I2 CheckArgs per tool: fit_with_fixes -- F3 (blocks), F9
- I3 cmd calls the checks: fit_with_fixes -- F1 (blocks), F2
- I4 knowledge doors: fit_with_fixes -- F7, F12
- I5 host_adapter doors: fit -- the line numbers and texts match adapter.go at b509064c; the (b1) premise holds (Find and the executable path are both link-free)
- I6 approved copy through paths.Rel: fit
- I7 cmd tests and commit: fit_with_fixes -- F5, F11
- I8 storyFolders: fit -- premise re-run: `go-crap: 0 findings`, storyFolders not listed, so I8 closes with the quote
- I9 re-review leftovers: fit_with_fixes -- F6
- node A 1 (parse before store): fit -- I2, I3
- node A 2 (second parser): fit -- args.go deleted; DoD grep
- node A 3 (two streams): fit_with_fixes -- F1
- node A 4 (probe 1 survived): fit -- I7 row through `run`
- node A 5 (AR naming): fit_with_fixes -- F11
- node A 6 (test-file budget): fit -- I7
- node A 7 (install refuses on a broken knowledge.yaml): fit_with_fixes -- F5 (duplicate row)
- node A 8 (ordinary-file door): fit -- I4
- E2: fit -- I4. E3: fit -- I4. D4: fit -- I5 under (b1)
- re-review F1: fit -- I9. F2: fit -- I9. F3: fit -- I5. F4: fit_with_fixes -- F6
- AR-9 doors: fit_with_fixes -- F7
- g1 F9 (moved here by the Lead): fit -- ruled out by (c1) to the open task L-450PGG, which names its executor; only the name is wrong (F12)
- forks: none breaks a rule. (a1) keeps RULES Contracts, but its mechanism and readers are F1. (b1) keeps AR-4. (c1) avoids a reader with no producer. (d1) cites the wrong invariant (F12). (e1) leaves a known redaction gap with the F8 node, which has an owner and an executor.
- READERS: fit_with_fixes -- F1, F12
- ONE ROAD: fit_with_fixes -- F1 (report writes to two streams across pieces), F2 (a nil check is a second road)
- FACTORY NODE: fit -- the plan carries `project differs:` and `free agent:` with reasons; a free agent does no better here
- VARIETY: fit -- no axis value is newly read; an unshipped host profile stays refused on a free path that has no stage
- TESTS (Q5): fit_with_fixes -- F3, F5, F6, F10
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F5. Grep `filepath\.Rel\(|filepath\.Clean\(` gives 3 lines, as the plan says. The refusal-text builder is new (I1), and there is no second tokenizer.
- CODE QUALITY: fit -- the gate is a plan, with no code
- DECOMPOSITION: fit_with_fixes -- F4 (blocks a two-builder dispatch)
- DoD: fit_with_fixes -- F8
- class completeness: I walked every command of main.go::commands (base, 6 commands) and every report caller and stdout reader on both trees (F1). I walked every refusal in the touched files for an act (F7) and every path comparison in F2 (3 lines, all mapped). Leftovers: F1 seam, F2 seam, F7 rows.
- probe: none -- plan gate

## Findings

F1. Severity: blocks dispatch. The stream contract change leaves its PR-head readers unmeasured, and its mechanism leaves two forms. Section 5 calls the PR-head readers "an estimate", but the dispatch asks for them measured. Measured at ebb916e1:
- `report(out, ...)` callers outside piece 2:
  - exit_cli.go:34 and :41 (piece 3);
  - rows.go:26, 29, 32 and 45 (piece 3);
  - preview_cli.go:29 (piece 5);
  - story.go:18, 26 and 30 (pieces 5 and 6);
  - main.go:51 runDashboard (piece 7).
- Readers of those refusals: the test helper `invoke` (PR-head project_test.go:13) returns only the `out` buffer. 40 rows in 9 files expect exit 1 or 2. These read the refusal text: dashboard_test.go:20 (piece 7), run_fixture_test.go:22 (piece 6) and story_test.go:59 (pieces 5 and 6). record_cli_test.go:86 and :91 read exit_check's JSON result, which json.Encode writes to `out`, so they are unaffected.
- No hook, role, craft page, forge tool or measure tool reads factory stdout on either tree (Trail). factory_build.py:117 reads `version` stdout, which is unchanged.

"report writes to stderr at installPackage, project and adapter" (I3) reads as three callers passing stderr. The PR-head callers then keep refusals on stdout after main merges back into w/free-request-pilot (split plan, rule of the split): one command family on two streams. RULES Changing the factory also asks that "a producer and its readers change in one commit". Smallest fix, in two parts:
- I3: "report writes every error to the package `stderr`; `out` is only for command output". This puts the rule in report's body, so every caller gets one stream.
- A seam S5: the list above, with its owner, the Lead who merges main back into w/free-request-pilot after piece 2. That Lead changes `invoke` to return both streams, and the three text rows go with it.

F2. Severity: medium, fix before dispatch. g4 finding 12 named exit_check, record, story start, docs_build and context, which land in pieces 3 to 6. The plan gives the `check` field no rule for them. A nil `check` would silently skip the gate. T1 is a hard-coded list, so a later command without a check goes green. Smallest fix, in two parts:
- I3: `check` is required, never nil. Add one T1 row that walks `commands()` with `{name, "--bogus"}` and expects exit 2, empty stdout and `use factory <name>` on stderr. All 6 base commands refuse that shape. Any later command then fails the row until it has a check.
- A seam: "g4-12 for the commands of pieces 3 to 6, owner: the Lead of each piece".

F3. Severity: blocks dispatch. The T2 row contract contradicts itself. "Each row asserts that CheckArgs and Run ... return an identical Error() and that errors.As finds ExitCode 2." That covers "the largest accepted shape", where CheckArgs returns nil and Run with a zero Store fails on state. For example, `knowledge list --all` gives "unsupported work_root" (knowledge.go:59). Also, install.Run takes `(pkg, version, args, out)`, not a Store (install.go:63). Smallest fix: rejected rows assert an identical Error() and ExitCode 2. Accepted rows assert that CheckArgs returns nil and that Run's error, if any, has no ExitCode 2 (AR-2). install's Run gets `pkg ""`.

F4. Severity: blocks a two-builder dispatch. P1 owns I2, including install's T2 table, but not install_test.go, the only install test file. P2's ruling-(2) row asserts the act that P1 writes in I4. So the owns are disjoint, but P1 cannot write its rows, and P2 depends on P1's text. Smallest fix:
- install_test.go moves to P1, with the I9 F1 row and the ruling-(2) row;
- P2 owns store.go, store_test.go, decode.go and secret_rows_test.go (I9 F2 and F4);
- section 4 says which DoD lines each builder runs: the binary run and probes 1 and 2 go to P1, probe 3 goes with the install file.

F5. Severity: low, fix in round (Q5 duplicate). The I7 ruling-(2) row duplicates TestInstallRefusals at install_test.go:226-229, where Run over `knowledge.yaml` "invalid" is refused with "knowledge". Section 5 cites only :352. Smallest fix: extend that row so it asserts the (d1) act and `absent(t, filepath.Join(work, current))` after the "invalid" case. No new row.

F6. Severity: medium, fix before dispatch. The I9 F4 rows sit at no door. secret_rows has no exported decoder, and percentEscape is internal. TestRedact prints the input unchanged unless it masks, so "`Caf%C3%A9s` decoded to `Cafés`" and "`%7Fab%` decoded" cannot be seen: the rows have no killing power. Smallest fix: write each row as Redact input with `percent(token)` placed right after the escape form. The observable is whether the token is masked. For example, `%A9s` followed by the encoded token stays unmasked (the gap), and the same token after `%A9` gets the masked output. Each expected value is derived in `expected from:` from the comment's rule. My trace of `%A9s%74...` is an estimate, not verified: the reference swallows the `%` of the first escape.

F7. Severity: medium, fix in round. The AR-9 class walk stops short in the touched files. These refusals have no act, or an act the party lacks, and the plan neither maps them nor says they stay:
- knowledge.go:84 and :91: CheckWork returns raw Lstat and ReadFile errors;
- journal.go:22: "request journal unwritable";
- tickets.go:143: "ambiguous ticket";
- install.go:88: "install requires the executable's version line", a build defect, so a PackageDefect candidate;
- project.go:63-70: approvedStore's raw Lstat and Abs errors;
- commands.go:60: its door is `factory context --free`, but piece 2's binary does not register `context`, which lands in piece 4. That is a dead door.
Smallest fix: add a row per refusal to I4, I5 or I8, or a `stays: <why>` line for each.

F8. Severity: low, fix before dispatch. The DoD leaves out base-judged jobs: secrets (`{range}`), worklist, rates and carry, and the Python clone and crap ratchets. secrets matters most: the node adds rows to secret_rows_test.go. Smallest fix: `python -B forge/tools/ci.py --base b509064c --head HEAD --only <job>` for those six as well. A `{range}` job needs `--head`, or it exits 3. For test, windows, race and fuzz, name the CI run the Lead reads; Windows is load-bearing for Rel and device names.

F9. Severity: low, fix before dispatch. I2 journal makes `--request` required in the shape but names no problem text for it, a value the spec leaves silent. Today a refile with no request reaches "request not found", exit 1 (commands.go:60). Smallest fix: name the text (for example "name --request <id>") and one T2 row, or keep it a state refusal.

F10. Severity: low. In I1's refusal_test.go, the row "an empty problem" has no expected value. The errors.As-through-%w row repeats what T2 checks through every tool. Smallest fix: drop the new file, or state the expected text.

F11. Severity: low. Section 1 touches AR-15. The (c1) text also reads `absent_means`, which is AR-3. The I7 commit list names neither. Smallest fix: name AR-15 and AR-3 too.

F12. Severity: low. Text consistency:
- the readers pattern searches `local/usage.go`, but the file is local/refusal.go;
- the pattern omits store.go, decode.go and install_test.go, which get prose and no command;
- fork (d) cites AR-14, which is record.py's single writer, not knowledge.yaml;
- fork (c) and S2 say "N-p2-F9", but the open task is L-450PGG.
Smallest fix: correct the names, and give the three files a readers command.

## Seam and class notes

- Analog outside the node: factory/data/craft-pages.yaml:13. The entry line that `register --print` prints tells the agent to run `factory context --free`, which piece 2 does not ship. It belongs to the piece 2 slicing owner, the Lead, as a line in the PR text.
- `dashboard.Usage` already exists on the PR head (main.go:44 there). The name `Usage` (section 7, choice 5) matches it.

## Spot-checks

- Premise F9, base tree. The binary-invocation grep over forge/tools, forge/hooks, forge/tests, measure, .claude, .github and factory finds only fixture names and factory_build.py. The positive control is the same grep on the PR head, which finds the same files plus measure/mybooks/stand/app.mjs, which runs no factory command.
- Readers pattern. I re-ran it without records: 18 hits in 9 files. Leaving out archive, they are args.go, main.go, test_budgets.py, test_factory_build.py and test_rule_cuts.py, which matches section 5.
- DoD base counts. Rel/Clean gives 3 lines, words/flagFirst/usageOf 9, `ExitCode() int` in tools 1 (commands.go:20), the probe door in cmd 1 (project.go:83), and the invalid-receipt literal 2. All match.
- F5 premise: Verify needs `<work>/factory` (state.go:148-158). Find uses EvalSymlinks (paths.go:28), so (b1) refuses nothing that is reachable today.
- `Store.Check` on a zero Store does not panic (store.go:34-41), so F3's accepted rows are safe to run.

## Trail

- Read: the plan (whole); the reviews t-10293PGG (whole), t-10292PGG (verdict lines, D4, E2, E3), t-10295PGG (verdict lines and F1 to F4), g4 finding 12; the split plan (whole); RULES lines 14, 30, 88, 91 and 103-106; frame spec lines for AR-2, 4, 9, 14, 15 and 27; worklist rows L-450PGG and L-451PGG.
- Base files read: cmd main.go, args.go, project.go, version.go, project_test.go, version_test.go:25-86; install.go:25-75, state.go:138-170, install_test.go:204-231 and :340-372; journal commands.go:1-40 and :225-300, journal.go:190-215; knowledge cli.go:1-223, knowledge.go:55-200, keys.go:14-60, :85-100 and :155-175; adapter.go:55-130, :175-300 and :330-450; paths.go:15-140; local store.go:34-115; decode.go:95-145, secret_rows_test.go:60-80; ci-jobs.json; go_checks.py:1-40; ci.py base lines; data/knowledge-keys.yaml.
- PR head (git show and git grep at ebb916e1): the cmd/factory file list; project_test.go:1-40; exit_cli.go:15-45; main.go:44-56; grep for report callers, `invoke(t, x, [12],` per file, `stderr`, SessionForProfile and factory commands in data, craft, START.md and hooks.
- `git status --porcelain` in review-p2: empty.
- `GOTOOLCHAIN=go1.26.12 python -B forge/tools/go_checks.py crap` (review-p2): `go-crap: 0 findings; coverage 1929/2173 (88.7712839393%)`.
- No probe; no write except this file.
