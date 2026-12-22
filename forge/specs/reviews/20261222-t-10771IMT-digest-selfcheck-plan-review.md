# Plan review t-10777IMT: draft t-10771IMT (node G, node S, the rule) with the Architect's rulings

Base: main checkout at 62b91c42. G and S are judged as they would stand after R1, R2 and N3 (forge/specs/20261222-safety-exit-check-draft.md).

- G: blocker -- a cut or a failed receipt write after the swap leaves the OLD receipt valid, so the store runs the new copy under the old identity and the probe receipt is not asked again (G1). failure_class: capability
- S: blocker -- the DoD Grep can never be 0, a method on a type from another package cannot move into package rows, and six or more mechanism rows still name `rows walk --pilot` (S1-S3). failure_class: capability
- rule: blocker -- the sentence is false on the day it lands: `loadOtherData` checks the package inside `journal tickets`, kept by W-691IMT item 3 and not named as an exception (R1). failure_class: spec
- overall: blocker -- every fix is a small edit to the draft; no fork is reopened.
- tests: fit_with_fixes -- G row 2 lacks five record-file battery rows (G5); S rows 4 and 5 guard the move well.
- one road: fit -- no language, project or harness branch in G, S or the detector.
- factory node: fit -- G and S give their `project differs`, `free agent` and harness answers, and each holds.
- duplication and consistency: fit_with_fixes -- the detector reads START.md and data again, beside TestNamedVerbsAreShipped (R4).
- code quality: fit_with_fixes -- `approvedStore` becomes a misleading name (G7). `FreeForms` and `WalkResult.NotBuilt` would stay in non-test files with only tests to read them (S4).
- variety: fit -- variety: none holds. The only new refusal is for the factory's own install.json, and it names the install command as its door.
- class completeness: walked: the install cut points (5), the receipt states (absent, stale, forged, old form, case), the request-time readers of rows and pages_check, every mechanism and CI row naming the walk, and the detector's sources and prose matches.

## Findings

G1 (blocks). In `lockedInstall` the order is: stage, swap, then `writeWitness`. A cut between the swap and the write leaves `factory` new and `install.json` holding the old valid `{"tree": old}`. So does a failed write, because the deferred RemoveAll clears the lock. `Approved` accepts that receipt. `checkedReceipt` (adapter.go:475, 608) then matches the old digest, so a launch runs the new code without a new probe. Story headers (storage.go:75, 201) get bound to the old digest. Today `verify` refuses while `factory.incoming` exists (state.go:180), and `TestInstallRecovery` checks that (`refused(... "incomplete")`). The draft drops this without naming it. Fix: in `lockedInstall`, remove `install.json` (ignoring not-exist) just before `swap`. Then every failure after that point leaves no receipt, and the store refuses with the install door. Add to row 2: "cut after the swap: no receipt and the lock present -> store refused; `install --after-cut` restores".

G2 (fix before merge). Under L1, rerunning the same release counts as a replacement. So `checkStories` holds when `.light-factory/stories` has entries, and row 2's door ("a rerun install restores the receipt") fails there. The reverse case also exists: after a cut between `factory -> old` and `staged -> factory`, `had` is false, so `--after-cut` installs over the stories with no hold. Fix: run `checkStories` whenever the receipt's tree differs from the digest, whatever `had` says. Then `had` only picks the "new"/"replaced" word. Name both cases in rows 2 and 5.

G3 (fix before merge). L0 calls removing the place check "required by W-691IMT". Item 1 only removes the per-command digest check. The place check (`samePath`, no hashing) is a separate check. Without it, a release copy run inside the project reads its own data but writes the installed copy's identity into records and the probe receipt. Fix: keep `samePath(pkg, work/factory)` in `Approved` (about 6 lines), or move it into the forks with its price. Which one is the Lead's decision.

G4 (fix before merge). `Approved` returns the tree as written. `validDigest` accepts uppercase, while today `openStore` lowercased the value (project.go:98). A hand-edited uppercase tree then fails the string comparisons in storage.go:75 and adapter.go:475. Fix: refuse a tree that is not lowercase hex. Add it to row 2.

G5 (fix before merge, battery). Row 2 covers absent, link, over 4 KiB, unknown key and non-hex. Add as parameters of the same row: an empty file, `{}`, `{"tree":null}`, `{"tree":5}` and a duplicate key. Each is refused through `DecodeJSON`/`validDigest`, and each must name the install door.

G6 (fix before merge). The message "swap and recovery failed; the old copy is at .light-factory/factory.incoming/old" names no next step. Also, `--after-cut` (prepare) deletes `old`. Fix: name both doors: "move it back to .light-factory/factory, or reinstall from your release copy with --after-cut (this deletes it)".

G7 (fix before merge, less code). After G nothing is approved per command, so the `approvedStore` wrapper (project.go:68-70, 3 lines) is a misleading name. Inline `openStore(root, false)` in `adapter`. In arm.py::harness_env, the `else: env.pop("FACTORY_MODE", None)` (2 lines) becomes redundant once `ENV_KEEP = ("FACTORY_MODE",)`. That same change makes the free arm's `env_dropped` list `FACTORY_MODE`; state it in row 8.

S1 (blocks). The DoD Grep `func (Walk|Run|DueRuleLines|DueExit)\b|func renderPage` over factory/ non-test files hits 7 other `func Run`: collect.go:66, dashboard/cmd.go:28, free/free.go:91, host_adapter/adapter.go:838, install/install.go:94, journal/commands.go:299, knowledge/cli.go:114. Fix: scope it to factory/tools/pages_check and factory/tools/rows.

S2 (blocks). Package rows cannot carry `GateRule.dueLine` as a method: Go does not allow methods on a type from another package. Fix: write it as `dueLine(r pagescheck.GateRule, required []string)` in walk_check_test.go.

S3 (blocks). Readers left stale. Section 6 says the "mechanisms.json 6" hits are all answered, but S owns only four other rows. Still unanswered:
- `factory/data/free-stages.yaml` and `gate:T1`..`gate:T5` say "the W1 walk runs in CI (rows walk --pilot)".
- `factory/data/launches.yaml`'s skip names "the required w1-pilot job".
- `gate:W1`'s skip names "the pilot job".

Fix: add these rows to S's owns, rewritten as "the W1 walk runs in go-test (TestWalkStory and the real-tree row)".

S4 (fix before merge). Names only tests use would stay in non-test files. `FreeForms` (pages_check/due.go:51) is read only by walk.go:188 and 202. `WalkResult.NotBuilt` is written only by `walkPending`. `deadcode -test ./cmd/factory` reports functions, not vars or fields, so it misses both. Fix: move `FreeForms` into walk_check_test.go. Hold `NotBuilt` in a test type that embeds `WalkResult`.

S5 (less code, the Architect's call). Contradiction 3 is wrong: a built row leaves with a plain commit line `retire-job: <id> -- <reason>` (ci.py RETIRE_RE). It needs no owner's word. TestShippedIndex already runs in go-test and go-windows, so keeping the `pages` row runs it a third time, locally on every pre-push. The ruling keeps the row, so I propose this, not decide it: retire `pages` and `ci:pages` (2 JSON lines).

S6 (fix before merge). S touches AR-22 ("W1 walks sections and typed fields -> CI red"; frame spec section 1) and does not name it. Name it, with go-test as its new carrier.

R1 (blocks). The sentence says a check of the factory's own package is "never ... a step of a request; a reader still refuses the bytes it reads". But rows/package.go::loadOtherData, reached by `journal tickets` (rows.go:125), checks the host profiles and the secret table, which a story load does not read. The draft's own "Similar" says so. A builder a year from now either deletes it, against W-691IMT item 3, or reads the rule as unenforced. Fix: name the exception and its carrier in the sentence: "the story flow's route loading stays by W-691IMT item 3 until trial operation".

R2 (fix before merge). The detector misses a verb when prose happens to "name" it. `verbPattern` matches plain prose. Counted over today's sources (START, craft, data, non-test tools Go): "factory package" 6, "tool" 6, "work" 3, "copy" 2, "source" 1, "launch" 1. A future `factory package` verb that checks the digest would therefore pass as "named". Fix: count a match only when its second word is a word of that verb's usage, or the usage is a single word. Reuse the usage map of `unshippedVerbs`.

R3 (fix before merge). The tool claims more than it checks. The sentence covers verbs, flags and steps, and says "an instruction its party reads". The detector checks verbs only, and only that some text names them. Flags and request steps are rightly left to review: their purpose cannot be told from their shape (AR-29). Fix: write "(tool: TestShippedVerbsAreNamed, verbs only; a flag or a request step: review)".

R4 (fix before merge, less code). TestShippedVerbsAreNamed and TestNamedVerbsAreShipped both read START.md and data. Fix: one `sources()` helper feeding both directions, about 12 lines less.

Less code, totals (W-688IMT): approvedStore 3; arm.py pop 2; FreeForms 2 out of the program; detector merge about 12; `pages` and `ci:pages` 2 (Architect). A candidate the Lead could raise: the gate row `W1` (gate-rules.yaml, 13 lines) plus `{"ci","rows_walk"}` in `gatePairs` describe a CI check inside shipped data that no request acts on. They are read only by the walk and by validation.

Battery. record-file: install.json through `Approved`. Absent, unknown key and very large are in row 2. Empty, key absent, null, wrong type and duplicate key go into row 2 per G5. Out of range is the non-hex case plus uppercase (G4). The row "a new key through an existing reader" applies to `tree`, which is now read per command. cli-args: not applicable to every row. G and S add no argument parser and change none; the parsers of the removed verbs leave with them. The remaining door, an unknown verb giving the usage and exit 2, is S row 3. The test flag `-write-how-checked` is the Go flag package's, used only by developers. No row needs adding to forge/batteries.json.

## Seam and class notes
- R2's comment "The name approvedStore stays (it still means the approved package digest)" stops being true after G (see G7).
- G assumes R1 deletes hook/open.go, the second caller of Verify (R1 item 1), and that R2 leaves `ENV_KEEP = ("FACTORY_TRUST_SHA256",)` and the START step 2/4 texts (R2 items 5 and 7). Both cards give this.
- S assumes R1 drops the knowledge-keys row whose prose "factory rows alone" is today the only naming of `rows` (R1 item 13 removes `publish_commands`). The card gives this.

## Spot-checks
- Callers of Verify: project.go:99, hook/open.go:54 (R1 deletes it) and install_test.go only. Positive control: the same Grep hits state.go:142.
- FACTORY_TRUST_SHA256 outside factory/: install_smoke.py:43, test_install_smoke.py:68, test_score.py:474/784/873, arm.py:23/65/813/1082. All are in G's owns. factory_build.py and release.yml:70 run only `install --digest`, so they are unchanged.
- Request-time readers that stay: packageFiles (rows.go:60), readPages (rows.go:68), walkLaunches and loadOtherData (rows.go:118, 125), OutcomeParagraph with headingName and sectionEnd (free/record.go:84), HeldMark (adapter.go:278, 823), RuleFor (exit_check/check.go:39). DueExit, DueRuleLines and dueLine are read only by walk.go.
- The detector on today's verbs (whole-file approximation): every verb is named outside its own package except pages_check (its own stale message only) and exit_check (on the allow row). So there are no false findings after R1 and S. Positive control: START.md yields `free`.
- universality.py scans test files (pages_check_test.go has its own allow row), so the row move in S item 7 is needed.
- go_checks.py dead runs `deadcode -test ./cmd/factory`: only cmd/factory's tests count as roots, so a rows-only test helper left in a non-test file shows up; vars and fields do not.

probe: none -- plan gate, no new behaviour built.

## Trail
Read: the dispatch header h22.txt; the draft and rulings whole; the exit check draft R1, R2 and section 5; owner-words W-688IMT, W-691IMT, D-87IMT, D-88IMT; install/{install,state,swap}.go whole; install_test.go 176-207; project.go whole; main.go, rows.go, verbs_test.go whole; rows/{walk.go 1-95, package.go}; rows.go 95-150; pages_check/pages_check.go 85-154, due.go 14-53 and 145-199; local/json.go, package_data.go 25-57; record/storage.go 22-41; install_smoke.py whole; arm.py 1066-1089 and 1260-1275; gate-rules.yaml 28-47; release.yml 55-80; the mechanisms.json rows 7, 15, 18, 19, 70, 71, 100, 118-123, 130, 134 and 137.
Grep: ApprovedDigest; Verify\(; the install names (readWitness, digestAt, samePath, previous ...); FACTORY_TRUST, env_set and ENV_KEEP over the forge users; the walk and page names over factory non-test files; FreeForms; write-how-checked; `"pages"|ci:pages|w1`; retire-job; deadcode; `func (Walk|Run|...)`; AR- in the frame spec.
Ran: `git merge-base` (4ec3081b is in HEAD); the ci-jobs rows via python; two python scans of `factory <word>` over START, craft, data and tools Go (positive control as above).
