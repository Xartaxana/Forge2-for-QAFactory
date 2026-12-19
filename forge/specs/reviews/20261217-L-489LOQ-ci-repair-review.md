# L-489LOQ CI repair review (t-10393LOQ..t-10396LOQ), diff c7d3e09b..508486f8

- t-10393LOQ (free non-test, ask_test, gates_test): fit_with_fixes -- the extractions keep statements, order and texts (traced below). The new error paths are safe-direction and acceptable, but have no rows (F2). ask_test adds a second helper family (F4).
- t-10394LOQ (free tests, stub_test must/okv): fit_with_fixes -- the panic helpers stop the whole package binary. They also turned two poll helpers from retry-on-read-error into a crash (F5), and they duplicate helpers (F4).
- t-10395LOQ (host_adapter, claude-code.yaml, free_launch_test, project.go): fit_with_fixes -- the stem grammar leaves silent neighbours (F1). Call's new input-error path survives a probe (F2). One comment is cut mid-sentence (F6). AR-1 is touched but not named (F7).
- t-10396LOQ (knowledge_test, journal, rows): fit_with_fixes -- the extraction is exact. The `chk` trio is a third helper family for the same job (F4).
- Lead commits 43bd8f0a, 508486f8 (FREE_DATA ToSlash, .gitattributes LF for testdata md/json/txt): fit -- test/checkout only. A png fixture is untouched.
- tests: fit_with_fixes -- P2 killed, P3 survived (F2). Removed TestCheckKnowledge: rows 1-3 are still checked (Spot-checks). Row 4 is not named (F2).
- one road: fit -- env_drop stays one data row with one reader (`Launch.drops`). The test literals now come from data/hosts through the package's own `hostFile`/`collectIDs`. No allow row was added (forge/universality-names.json is untouched).
- factory node: fit -- no new node. env_drop is per-host data, not per project (`project differs:` n/a, host profile). `free agent:` n/a (CI repair).
- VARIETY: fit_with_fixes -- F1: an env_drop row with `*` anywhere but the end is silently a literal name.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F4 (five helper families, and a second profile reader). Checked `printer` (state.go:342): no other first-error writer in factory (grep `type \w+ struct` with print/writer: only test fakes `failedWriter`, `failingWriter`).
- CODE QUALITY: fit_with_fixes -- F5, F6. The new helpers are all under 60 lines and 3 levels (Call is about 40 lines). The cognitive/crap gates are at 0 (run below).
- class completeness: surface = "error dropped with `_`, made explicit". I walked every new error path (feed pageText, runnerWords/logTail, Call stop/Wait, readCapped, freeToolWords, readRequestFile, spawn, craftFiles, freeTable, printer) for direction and for rows (F2). Surface = "new data grammar": I walked the neighbours of a trailing `*` (F1). Surface = "test helper on error": I walked poll loops and goroutines (F5).
- probe: P1 invalid, P2 killed, P3 survived (Trail).

## Findings

F1 (fix before merge; t-10395LOQ) factory/tools/host_adapter/launch.go:204-212 `drops`, launch.go:116 `valid`. Only a trailing `*` makes a stem. `valid` does not check env_drop at all. Inputs:
- `"env_drop": ["AWS_*_KEY"]` drops nothing (exact compare against the literal `AWS_*_KEY`), with no error. The secret reaches the launched host.
- `["*"]` (empty stem) drops every variable, so the host starts with no PATH.

This is a secret filter, so its error direction is refusal. Fix: `valid` refuses an env_drop row whose `*` is anything but one trailing character after a non-empty stem, naming the row. Add one table row in the existing profile-load test.

F2 (fix before merge; tests; t-10395LOQ and t-10393LOQ) The repair's new error paths have no rows:
- P3 survived on launch.go:399-402. Disabling the non-exit Wait branch leaves TestCall green. No test holds "the launch's input could not be written" (grep over factory `*_test.go`, 0 hits; positive control: the same grep finds the "said.md would pass" rows at ask_test.go:235 and run_test.go:783). Fix: one row in TestCall. Stub `info` with stdin `iotest.ErrReader(...)` -> error containing that text (the stub exits 0, so Wait returns the copy error).
- feed.go:57-61: pageText's named error on an unreadable said file has no row. Fix: a row in next_test that plants checks/1.said.md over maxRecord -> the next page refuses, naming the file.
- TestCheckKnowledge's row 4 (index empty -> no leftover; gates.go:313) is not named elsewhere. Fix: name file::row, or keep the 4-row table on `droppedKnowledge`.
- `"; stopping it"` (launch.go:394-396) needs a failing Kill/Close. Equivalent in tests; no row asked.

F3 (note, Lead's merge road, not a builder defect; failure_class n/a) The secrets job will stay red on a push of this range. The two CI hits name commit 2537d5a83f63 (factory/data/hosts/claude-code.yaml:36, launch_test.go:66). `git merge-base --is-ancestor 2537d5a8 508486f8` -> yes, and 2537d5a8 is not in origin/main. secret_scan.py `--range` "scans every blob added or changed in the commits of `git rev-list <spec>`". So the tree is clean, but the range is not. The road is the one W-569PGG took for PR 103: re-squash the series with the repair into one commit, or squash-merge. Tree check: `git grep -niE 'aws_secret_access_ke[y]' 508486f8 -- factory` -> 0. Positive control: the repair diff removes 4 such lines.

F4 (fix before merge; duplication; all four tasks) The diff adds five helper families for one job ("fail the test on a returned error"):
- free stub_test.go:48-59 `must`/`okv` (panic)
- free ask_test.go `askHeld`/`askFine` (t.Fatal, curried). It is in the same package as `okv`, and its comment says it was renamed to avoid colliding with "a helper of the same job in a sibling test file".
- free gates_test.go:22 `mustAbs` (panic)
- host_adapter launch_test.go `must(t, err)` and `stubFails` (panic)
- knowledge_test.go:28-42 `chk` with `ok`/`str`/`strs`/`raw` (three typed copies of what one generic does)

A second reader of the profile was also added: free run_test.go:954-963 `subagentProfile` substring-matches `"subagents": "yes"` in the yaml text. The package's reader is `hostadapter.Subagents`, used per id by launch_test.go `shippedFiles`.

My call is fix now: the convergence also removes F5. Fix: factory/tools/testpkg (exists, copy.go) gets `Must(tb testing.TB, err error)` and `Ok[T any](tb testing.TB, v T, err error) T` (Helper + Fatal). The test functions of free, host_adapter and knowledge call them. One no-`t` panic form stays, for child-process stubs only (free harness and storeFromEnv, host_adapter stubFails), in testpkg. `subagentProfile` reads through `hostadapter.Subagents`.

F5 (fix before merge; t-10394LOQ) A panic in a test does not "fail the running test" alone (stub_test.go:48-49 comment). testing re-panics, the package binary exits, and every later test of `free` goes unrun. No goroutine calls must/okv: I checked run_test.go:489, :632 (`say` has none), state_test.go:131-138, :175. So the FAIL line still names the test. The concrete regressions are in two poll helpers:
- run_test.go:46-57 `await`. Before, `rs, _ := readRows` retried on a read error. Now `okv` panics on the first one. Its timeout diagnostic `okv(os.ReadFile(runner.log))` panics on an absent runner.log before the Fatalf that prints the rows.
- run_test.go:520-529 `settled`: the same retry-to-panic change.

On Linux, Store.Append renames atomically, so a mid-write read error is unreachable there. On Windows, a reader racing the rename: estimate, not verified. Fix: the polls use `if rs, err := readRows(...); err == nil && ...` (errcheck -blank accepts a used err). The diagnostics fold their read errors into the Fatalf text. Other sites go through F4's `Ok(t, ...)`.

F6 (fix before merge; t-10395LOQ) launch_test.go:142: the comment stops mid-sentence ("the shipped profile drops a secret so"). Finish it or cut it.

F7 (fix before merge; architecture) adapter.go `load` -> `profile.check` moves the AR-1 default (absent subagents -> `unknown`). The commit 0de8cd69 names no AR-n (`git log -1 --format=%B`, grep `AR-` -> none in all six commits). No reader is starved: `check` has a pointer receiver on the addressable local `p`, so the default reaches the returned profile, and TestShippedAndFixtureProfiles checks `cmp.Or(file.Subagents,"unknown")`. Fix: the merge/squash message names AR-1.

## Seam and class notes
- Deviations judged acceptable (safe direction, error paths only, success texts byte-identical):
  - `printer`: `Fprintln(x)` is the same as `printf("%s\n", x)`, and `Fprint(s)` is the same as `printf("%s", s)` for a string. It skips after the first error and returns `cmp.Or(p.err, m.err)`.
  - pageText: an absent said file is still empty text. record.go:121-127 maps ErrNotExist to found=false with nil error, so only an unreadable or oversized file now errors (before, it fed the checker a silent empty block).
  - runnerWords: a ReadAt/Close error gives the nolog line. Before, a ReadAt error used partial bytes. A Close error after a good read now drops the line, which is unreachable on a read-only handle.
  - Call: `stop` filters ErrProcessDone and ErrClosed. A non-exit Wait error can only be the stdin copy, since os/exec skips EPIPE and the Windows broken-pipe/no-data errors. A cap race after Wait still returns ErrCap.
  - readCapped, freeToolWords, readRequestFile, spawn, craftFiles and freeTable now join their close errors.
  - ask writeQuestion: json.Marshal of a string map cannot fail.
- env_drop stem as the secrets remedy: acceptable. secret_scan.py has no allow row (grep allow/exempt/pragma: none). L-448PGG option (b), a gate change, was the owner's and was not chosen. The shipped profile's sha changes, so a grant of the c7d3e09b profile would need re-granting. c7d3e09b is unreleased (red, not in origin/main).
- Builders' `similar:`/`friction:` lines: not attached (the dispatch gave diffs only). Not judged.
- Analog outside the owns: none found.

## Spot-checks
- Extraction order traced: checkPlan (routeProblems with actions then risks, then Malformed, checks, pages, checker, doubt, executor), gateSave (defect files, knowledge rows, path), gate -> planLeft, stages -> planBefore/stageGroups/saveOnce (the `saved` row skip is the same), FreeStages (error text and `raw[0].RunsOn` allowed list), walkFreeBriefs, bestCosts, safeStageSession, knowledge writeFact (reject-then-continue is the same). `r.led` always returns non-nil (run.go:689-695: errStop or the append error), so `granted` returning `(l,0,0,r.led())` never falls through to a launch.
- Escape bytes, read with the Read tool: ask.go:176 `\n`, state.go:362/368/379 `\n`, run.go:340 `"\n"`, gates_test.go:134/150 `"\x00"`. All are single escapes.
- Removed TestCheckKnowledge: no production caller of checkKnowledge at c7d3e09b. Rows 1-3 are still checked at run_test.go::TestLeftoversAreDebtsAndDroppedRows (KN-999 -> 1 row, "all" -> field, [] -> 0) and next_test.go:192 "dropped". Row 4: F2.
- Universality: `python3.12 -B forge/tools/universality.py --root <clone> --base c7d3e09b` -> exit 0, 0 `new:` lines (default: lines only). python 3.13 printed "not judged here".

## Trail
- Read: the full diff of every non-test file in the repair; the test diffs of stub_test, state_test, ask_test, gates_test, launch_test, knowledge_test, journal_test, rows tests, free_launch_test; record.go:121-127, state.go:78-142, store.go:205-229, launch.go:116-132, run.go:689-720, 950-963, 40-57, 520-529; secret_scan.py docstring; mutate_once.py; CI logs secrets, universality, go-windows, tests.
- Clone: `git clone -q /home/user/wt/ci-int <scratch>/L-489LOQ-r1` (HEAD 508486f8). The dispatch's `git checkout` was refused by the foreign_write hook. It was not needed, because ci-int HEAD is 508486f8.
- DoD run tail: `ok factory/tools/free 28.042s`, `ok factory/tools/host_adapter 0.477s`, `ok factory/tools/journal 2.859s`, `ok factory/tools/knowledge 0.222s`, `ok factory/tools/rows 0.491s`, `ok factory/cmd/factory 0.686s` (no FAIL); `go-crap: 0 findings; coverage 5850/6574 (88.9869181625%)`, `cognitive: 0 findings`, `dead: 0 findings`, `errcheck: 0 findings`, `staticcheck: 0 findings`.
- Probes (`GOTOOLCHAIN=go1.26.12 python -B forge/tools/mutate_once.py --root <clone> --package tools/host_adapter --test TestCall --target factory/tools/host_adapter/launch.go`; porcelain empty before and after each; the runner's control pass precedes each mutant):
  - P1 `return name == row || isStem && ...` -> `return name == row`: `declared and not used: isStem`, outcome: invalid.
  - P2 `isStem && strings.HasPrefix(name, stem)` -> `isStem && name == stem`: `FAIL factory/tools/host_adapter 0.322s`, outcome: killed.
  - P3 `if waited != nil && !errors.As(...)` -> `if false && ...`: `ok factory/tools/host_adapter 0.321s`, outcome: survived.
- CI of 508486f8: `gh run list --commit 508486f8...` -> no run (not pushed). The ratchets (secrets, universality, crap py, windows) are unjudged by CI; see F3.
