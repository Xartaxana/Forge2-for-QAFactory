# L-489LOQ CI repair re-review (fix round t-10393LOQ), diff 508486f8..762ff7da

- F1: fixed -- launch.go:123-129 `valid` refuses "", "*" and an inner `*`, naming the row. The table row at launch_test.go:223-230 refuses those three and loads `NP_SECRET_*` and `NP_KEPT`. P1 and P2 killed. Neighbour left open: N2.
- F2: fixed -- TestCall stdin `iotest.ErrReader` row (launch_test.go:132-135). TestPageTextNamesAnUnreadableSaidFile (next_test.go:189-203; P3 killed). TestDroppedKnowledge keeps the 4-row table with row 4 (gates_test.go:48-66).
- F4: fixed -- testpkg/must.go `Must`, `Ok`, `Panics`. free must/okv/mustWd/askHeld/askFine/mustAbs, host_adapter must/stubFails/command/readFile and knowledge `chk` are gone. `subagentProfile` reads through `hostadapter.Subagents` (run_test.go:968-981).
- F5: fixed -- `await` and `settled` poll again on `err != nil`. Their Fatalf texts carry the read errors. `launches` treats an absent log as no launch, as at c7d3e09b. state_test `table := shipped(t)` is read before the goroutines.
- F6: fixed -- launch_test.go:120-121 comment finished.
- F7: fixed -- the 762ff7da message names AR-1 (F7 bullet). On F3's squash road the Lead keeps that line in the squash message.
- fix round (t-10393LOQ): blocker -- N1 (go-fmt red) and N2 (env_drop grammar neighbour); 2 blocking findings.
- tests: fit -- three probes, all killed. Rows come from F1/F2. No new file, no subprocess per row, no pins. TestDroppedKnowledge rows 1-3 overlap run_test.go::TestLeftoversAreDebtsAndDroppedRows. They stay, because F2 offered this table as one of its two fixes.
- one road: fit -- `valid` is generic data validation. testpkg is one helper family for every package. No name branch. universality.py `--base 508486f8` exit 0, 0 `new:` lines.
- factory node: fit -- no new node (test infrastructure plus one validation). `project differs:` n/a: host data. `free agent:` n/a: CI repair.
- VARIETY: fit -- an unreadable env_drop row refuses the profile at load as a package defect that names the file and row. That is the secret filter's refusal direction. No silent default.
- DUPLICATION AND CONSISTENCY: fit -- none found in the diff. I grepped `^func \w+(\[[^]]*\])?\([^)]*err error` and `^func (must|ok|check|...)` over factory `*_test.go`. Positive control: the same grep over tools/testpkg finds Must and Ok. The remaining helpers are listed under Siblings. clone: 0 findings.
- CODE QUALITY: blocker -- N1. New functions are under 20 lines and 2 levels. cognitive, crap, dead, errcheck and staticcheck: 0 findings.
- architecture: fit -- the fix diff touches no AR-n. The env_drop producer (profile data) and reader (`drops`, launch.go:214-218) were walked both ways. `valid`'s accepted grammar (exact name, or a trailing-`*` stem) is the grammar `drops` reads. Positive control: the shipped claude-code.yaml rows load (TestShippedAndFixtureProfiles green).
- class completeness: surface = "env_drop row that silently matches nothing". Axes walked: star placement (F1, fixed), empty (fixed), whitespace and `=` (N2, open), letter case on Windows (note, outside the diff). Surface = "must-style helper": every helper in factory tests is listed under Siblings.
- probe: P1 killed, P2 killed, P3 killed (Trail).

## Findings

N1 (blocks merge; failure_class capability) factory/tools/free/stub_test.go:155 is not gofmt-formatted. After the `testpkg.Ok(...)` rewrite the trailing comment of the `task = regexp...` line has the wrong alignment. `python -B forge/tools/go_checks.py fmt` in the clone prints `fmt: 1 findings` and `new: go-fmt::1 factory/tools/free/stub_test.go: run gofmt -w factory/tools/free/stub_test.go`. The CI job go-fmt (forge/ci-jobs.json, `local: false`) goes red on push. The base file was clean (`gofmt -l` on `git show 508486f8:...stub_test.go` prints nothing). Fix: `gofmt -w factory/tools/free/stub_test.go`. The DoD check list (crap cognitive dead errcheck staticcheck clone) omits fmt, which is why the run stayed green.

N2 (fix before merge, blocks; failure_class spec: F1 named only the `*` neighbours) launch.go:126-128. The refusal text says a row "must be a variable name or a name stem ending in one *", but the body checks only where the `*` stands. Trace with `"env_drop": ["NP_SECRET_KEY "]` (a trailing space from a hand edit), or `["NP_SECRET_KEY=x"]`:
- `CutSuffix` finds no `*`, the stem is not empty, and it holds no `*`, so `valid` returns nil.
- In `drops`, `name == row` is false and the row is no stem, so nothing is dropped.

The secret reaches the host with no error. This is the class of F1 input 1, and the sentence claims more than its body checks. Fix (safe direction): `valid` also refuses a row holding whitespace, `=` or a control character. One map row (`"NP_SECRET_KEY "`: true) goes in the loop at launch_test.go:225.

## Seam and class notes
- Seams: launch.go gains one loop inside `valid`, nothing reordered. testpkg gains a new file. copy.go is untouched, and no production file imports testpkg (grep of non-test importers: 0; copy.go's header says tests only).
- Builder's deviations:
  - `Ok` curried: accepted. The Go spec allows a multi-value call as an argument only when it is the call's sole argument.
  - pageText row through a direct call: accepted, the claim verified. On `next`, next.go:161 `needSaid` -> `saidPages` (feed.go:74) reads the said file first. On the runner, feed.go:23 `writeSaid` reads it first. Neither door reaches pageText's branch, so the row tests an internal boundary that the review itself asked for.
  - `Panics` instead of MustOrPanic/OkOrPanic: accepted. The deadcode claim was not reproduced (estimate, not verified); dead is at 0 now. `panics` embeds a nil TB: any method but Helper/Fatal nil-panics. That still ends the child process, and the comment says so. Callers checked: stub_test.go `storeFromEnv`/`counter`/`harness`/`readBrief`/`logLine` run only under TestMain's non-test branches (stub_test.go:36-46). gates_test.go:20 is the package variable, the same as the old `mustAbs`.
  - Heredoc/sed backslashes: verified, none written. Per file, the multiset of escape sequences in added lines equals that in removed lines (free_launch, ask, next, run, state, stub, knowledge: `\n`, `\"`, `\.`, `\r` counts equal). Added lines hold no inner tab byte, and the diff holds no CR.
- Notes, outside the fix diff (never a blocker):
  - Windows env names are case-insensitive, but launch.go:214-218 `drops` compares case-sensitively. A secret set as `<the AWS secret key variable, lower case>` on Windows is not dropped by the row `AWS_SECRET_ACCESS_*`. Estimate, not verified: no Windows here. Proposed node, for the Lead to open with an id: "env_drop matches names case-folded on Windows". Its owner is the Lead; the executor is a batch fix builder.
  - rows/free_stages_test.go:61 `defer func() { testpkg.Must(t, r.Close()) }()` turns the old t.Error into t.Fatal at function end. The failure is the same, so this is harmless.
- Siblings (must-style helpers left in factory tests):
  - journal_test.go:324 `mustStart` and collect_test.go:261 `mustJSON`: both predate the repair (present at c7d3e09b) and are single-call wrappers that `testpkg.Ok` could replace. They are outside the fix diff and are kept for now. Converging them is the Lead's to propose.
  - `refused` (journal_test.go:109, install_test.go:72) and `unchanged` (record_test.go:109) assert a specific error, so they are not must-style: kept.
  - stub_test.go:49 `exit` maps an error to a child-process exit code: kept.
- Builders' `similar:` and `friction:` lines were not attached, so they are not judged.

## Spot-checks
- F2 TestCall row, by trace (no probe left under the cap): stub `info` reads no stdin. The copy goroutine returns ErrReader's error, the stub exits 0, and Wait returns the copy error. launch.go:409-410 wraps it as "the launch's input could not be written: stdin broke". The old P3 mutant (`if false && ...`) would leave err nil, so this row fails it.
- valid's reach: adapter.go:178 `check` calls `p.Launch.valid()` on every `load`. Shipped env_drop rows (claude-code.yaml:34-39: two exact names, one stem `AWS_SECRET_ACCESS_*`, one more exact name) pass.
- `Subagents` (launch.go:191-197) reads the active profile by FACTORY_HOST_PROFILE, so `subagentProfile`'s `t.Setenv` per id selects through the one reader.
- `launches` at c7d3e09b was `b, _ := os.ReadFile(logFile)`. The new `fs.ErrNotExist` skip keeps that meaning for an absent log and fails on any other error.
- Commit message 762ff7da: 0 Cyrillic characters (python count, positive control: 987 Latin letters).

## Trail
- Read: the review being fixed; the full diff of launch.go, testpkg/must.go, launch_test, stub_test, state_test, gates_test, run_test, ask_test, next_test, knowledge_test, free_launch_test, journal_test, rows tests, prints/record tests; a grep of brief_test/save_test showing they are mechanical only. Also feed.go:15-90, next.go:150-175 and 230-260, gates.go:312-325, adapter.go:168-182, launch.go:191-219 and 400-413, stub_test.go:30-56, go_checks.py fmt wiring, forge/ci-jobs.json.
- Clone: `git clone -q /home/user/wt/t-10393LOQ .../scratchpad/L-489LOQ-r2`; `git rev-parse HEAD` -> 762ff7dabf8719d8ebbf8a4e8095cb68b9a9e5b6; porcelain empty.
- DoD run tail: `ok factory/tools/free 28.452s`, `ok factory/tools/host_adapter 0.452s`, `ok factory/tools/journal 2.277s`, `ok factory/tools/knowledge 0.210s`, `ok factory/tools/rows 0.507s`, `ok factory/cmd/factory 0.735s`, all other packages ok, no FAIL. Then `go-crap: 0 findings; coverage 5855/6585 (88.914198937%)`, `cognitive: 0 findings`, `dead: 0 findings`, `errcheck: 0 findings`, `staticcheck: 0 findings`, `clone: 0 findings`.
- Extra: `go_checks.py fmt` -> `fmt: 1 findings` (N1). `python3.12 -B forge/tools/universality.py --root <clone> --base 508486f8` -> exit 0, 0 `new:`, 4 `default:`.
- Backslash check: /tmp/claude-0/s/381213511738/scratchpad/L-489LOQ-r2-tools/bs.py over `git diff -U0 508486f8 762ff7da`.
- Probes (`GOTOOLCHAIN=go1.26.12 python -B forge/tools/mutate_once.py --root <clone> ...`; porcelain empty before and after each; each mutant follows the runner's control pass, which was PASS):
  - P1 launch.go `stem == "" || strings.Contains(stem, "*")` -> `stem == ""`, TestShippedAndFixtureProfiles: `launch_test.go:228: env_drop "NP_*_KEY": <nil>`, outcome: killed.
  - P2 the same condition -> `strings.Contains(stem, "*")`: `env_drop "": <nil>`, `env_drop "*": <nil>`, outcome: killed.
  - P3 feed.go `return "", named(r.rec, name, err)` -> `return brief + "\n\n" + next, nil`, TestPageTextNamesAnUnreadableSaidFile: `next_test.go:201: unreadable said file: <nil>`, outcome: killed.
- CI of 762ff7da: not read (not pushed). The ratchets are the batch's.
