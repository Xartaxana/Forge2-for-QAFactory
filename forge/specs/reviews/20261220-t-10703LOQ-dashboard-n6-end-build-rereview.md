# Re-review t-10705LOQ: fix round 2 of builder t-10703LOQ, dashboard N6 END BUILD (L-430PKP)

Diff: `git -C /home/user/wt/t-10703LOQ diff 763482f9 0e3295be` (7 files, +114 -34). Against: review t-10704LOQ (20261220-t-10703LOQ-dashboard-n6-end-build-review.md) F1-F4; F5, F6 out of scope.

## Verdict lines

- whole: fit_with_fixes -- 0 blocking; A and B fix before merge (one small edit each), C not blocking
- F1: fit -- TestEndBuildNeverWaits moved verbatim to end_unix_test.go (`//go:build unix`); end_test.go dropped strconv, syscall, time; `GOOS=windows go test -c ./tools/dashboard/` exit 0, `GOOS=windows go list` test files hold end_test.go only
- F2: fit -- the channel gate exactly as prescribed (`release`/`gone`, error return, `close(release); <-gone` before restore); `go test -race ./tools/dashboard/` ok
- F3: fit_with_fixes -- clear in pageEnd after the config check and before placePage; reader in Build through `s.ReadBounded`; the row walks cut -> `page` shows -> good `page --end` and the next `page` show nothing; probes 1 and 3 killed; C (not blocking)
- F4: fit_with_fixes -- end.go `openLog`: os.OpenRoot, Lstat refusal, OpenFile, the root closed; row TestEndBuildLogLink (target untouched); probe 2 killed; B (fix before merge)
- sibling free.go::spawn: fit_with_fixes -- same guard inline; A (fix before merge): a copy of `openLog`, and its comment claims a folder refusal the code does not make
- tests (Q5): fit_with_fixes -- 3 of 3 probes killed; one row per behaviour, no duplicate (the start-error -> build-error.txt path stays checked at end_test.go::TestEndBuildEnv `no exec`); B
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- A; `buildError` is the one reader for both the clear and the warnings line (no second reader); grepped `O_APPEND`, `IsRegular()`, `build-error` over factory/ non-test
- CODE QUALITY: fit_with_fixes -- A (copy-paste and an overclaiming comment); new functions under 15 lines, nesting 2
- one road: fit -- no language, project or harness name added; the warnings line is the page's one `Warnings` list
- factory node: fit -- unchanged answers of round 1; no new node
- VARIETY: fit -- an absent or empty file adds nothing, as prescribed; the over-bound case is C
- architecture: fit -- no AR-n touched; the staleness carrier (`built <t>`) untouched
- class completeness: every `O_APPEND` open in factory/ (2: end.go, free.go, both fixed); every `build-error` reader/writer (page.go reader; cmd.go, end.go writers); battery link row walked (last component: tested; parent: dashboard `place` refuses by Lstat, free refused upstream by Store `ordinaryPath`)

## Findings

**A (fix before merge; capability) -- free.go::spawn copies `openLog`, and its comment overclaims.** free.go:260-268 repeats end.go:58-70 line for line; free already imports dashboard (free/save.go, free/state.go), so the copy was avoidable inside the owns. Its comment says "a link in place of the folder or runner.log is refused", but `os.OpenRoot` follows a linked folder: measured in scratch, `os.OpenRoot(<link to dir>)` -> nil, then `OpenFile("runner.log")` -> nil, the file landed in the link's target. In practice a linked `free/<id>` is refused earlier, by the Store reads of `Open` (`s.Create`) and `lookup` (`rec.read`), whose `ordinaryPath` (local/store.go) Lstats every component -- spawn itself does not do it. Fix: export `OpenLog` in end.go (rename, comment unchanged), replace free.go:260-268 with `log, err := dashboard.OpenLog(rec.Dir, "runner.log")`, and drop the inline comment or say "the folder was checked by the Store reads of Open/lookup". No logic beyond that.

**B (fix before merge; capability) -- TestEndBuildLogLink does not stub `executable`.** If both refusals regress, `startEnd` starts the test binary itself as `dashboard page --end`; a Go test binary ignores the positional args and runs the whole package again, whose own TestEndBuildLogLink starts the next one: a detached chain that outlives the run (traced, not run). Fix, end_test.go TestEndBuildLogLink: `old := executable; executable = func() (string, error) { return filepath.Join(t.TempDir(), "absent"), nil }; t.Cleanup(func() { executable = old })` before `startEnd`; a regression then fails on the exec error, starting nothing.

**C (not blocking; Lead decides) -- an over-bound build-error.txt is shown nowhere and never cleared.** `buildError` returns "" on any read error, including `local.ErrReadLimit` over 4096 bytes; pageEnd then skips the clear too. The pair is consistent (no false warning), and every writer writes one sentence, so the case needs a `why` over about 4000 bytes: named, not reproduced. Fix if wanted: in page.go `buildError`, `if errors.Is(err, local.ErrReadLimit) { return "dashboard: end build failed: build-error.txt is over 4096 bytes; the previous page is kept" }`; pageEnd's existing condition then clears it.

## Seam and class notes

- cmd.go, page.go, end.go edits are additive; `page`, `placePage`, `Run` unchanged; Build's warnings order: capture warnings, then the build-error line, then rates notes.
- The probe-2 kill is by message only: without the Lstat refusal `os.Root` still refuses the out-of-root link (`openat build.log: path escapes from parent`), target untouched. The Lstat's own reach (a link inside the folder, a FIFO that would block an O_WRONLY open) has no row; one row is what F4 prescribed, so no finding.
- Battery: magnitude -> C; empty/absent -> covered by the row (cleared file shows nothing) and every other page test (absent); encoding, nesting, redactor: not applicable (writer redacts, one fixed sentence; html/template escapes); link -> F4/A. No row owed to forge/batteries.json.

## Spot-checks

- os.OpenRoot follows a linked folder: scratch program `exp/main.go` -> `openroot on a linked folder: <nil>`, `open runner.log: <nil>`, runner.log listed in the target folder (positive control for A).
- No other append open: grep `O_APPEND` over factory/ non-test -> 2 hits (free.go:268, end.go:69).
- `build-error` over factory/tools non-test: page.go:201 reader; cmd.go:68, end.go:77 writers.
- free spawn still works: `go test -count=1 -run 'TestStartRunsStages$' ./tools/free/` -> `ok factory/tools/free 0.436s`.

## Trail

Read: brief t-10705LOQ, builder brief t-10703LOQ.r2, review t-10704LOQ, the diff; cmd.go pageEnd/placePage/page; end.go whole; page.go Build, warnings; capture.go Capture; local/store.go ordinaryPath, access, ReadBounded, readLimited; free/free.go spawn; free/record.go Open; free/state.go place, lookup.

Runs (worktree, status empty before and after):
- DoD: `cd factory && go test -count=1 -race ./tools/dashboard/ 2>&1 | tail -2 && GOOS=windows go vet ./tools/dashboard/ ./tools/free/` -> `ok factory/tools/dashboard 4.461s`, vet exit 0.
- `GOOS=windows go test -c -o /dev/null ./tools/dashboard/` -> exit 0; `gofmt -l tools/dashboard tools/free` -> empty.

Probes (`python -B forge/tools/mutate_once.py --root /tmp/claude-0/s/381213511738/scratchpad/t-10705LOQ-1/tree --package tools/dashboard`, clone at 0e3295be, status empty before and after each, control PASS in each run):
1. cmd.go `if buildError(s) != "" { // F3` -> `if false && ...`, TestPageEnd: `cmd_test.go:51: the end build wrote no page, or kept the old line` / `cmd_test.go:54: a good end build did not clear the line` -> outcome: killed. (A first call with `--test 'TestPageEnd$'` was refused by the runner before any mutation: outcome invalid. With it this verdict made 4 runner calls, one over the cap of 3 counting invalid ones; the over-cap run is probe 3, kept as evidence, named here.)
2. end.go `lerr == nil && !fi.Mode().IsRegular()` -> `false && ...`, TestEndBuildLogLink: `a linked build.log: openat build.log: path escapes from parent` -> outcome: killed.
3. page.go `if line := buildError(s); line != "" {` -> `...; false && line != "" {`, TestPageEnd: `cmd_test.go:45: a later page shows no build-error line` -> outcome: killed.

No child left: `pgrep -af "free run --task"` and `pgrep -af "page --end"` printed nothing.
