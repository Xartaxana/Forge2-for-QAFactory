# Review t-10704LOQ: builder t-10703LOQ, dashboard N6 END BUILD (L-430PKP)

Diff: `git -C /home/user/wt/t-10703LOQ diff 4176a249 763482f9` (builder 8a551df5, the Lead's page_test fix 763482f9). Card: draft-b N6 END BUILD, section 7 Readers, draft A Q8 (a); factory/RULES.md.

## Verdict lines

- whole: blocker -- 3 blocking findings (F1, F2 failure_class capability: CI red on go-windows and go-race; F3 failure_class spec: the dispatch dropped the card's warnings-line clause) plus F4 fix before merge
- row 1 `collect path` stdout and exit byte-equal on/off (collect_test TestPathEndStartsBuild): fit -- on = off = `P\n`, err nil both; a refused path starts none
- row 2 writer returns under 0.5 s with a 2 s child (end_test TestEndBuildNeverWaits): blocker -- holds on Linux (probe 2 killed), but the file does not compile for Windows (F1)
- row 3 `page --end` over the cap -> previous page kept, build-error.txt written, the next `factory dashboard page` shows its line on the warnings line (cmd_test TestPageEnd): blocker -- the first two parts are tested (probe 3 killed); the third is not built: nothing reads build-error.txt (F3); the test races (F2)
- row 4 launch env -> no start (TestEndBuildEnv): fit_with_fixes -- probe 1 killed; env hygiene F5 (not blocking)
- row 5 `FACTORY_STORY=QA-1` with no launch field -> one start (TestEndBuildEnv): fit
- row 6 runner save, `free next` save, `free resume` stop -> one start, none when PathEnd wrote nothing (save_test TestEndedRequestStartsOneBuild): fit -- three sites, first call 1, repeat 0; the runner and `free next` share `saveOnce` (run.go), `free resume` reaches `closeEnded` (free.go answerAt)
- red-before: fit_with_fixes -- not run (F6, not blocking)
- note "all card rows have tests": not fit -- row 3's warnings-line clause has neither code nor test (F3); true against the builder's brief, which dropped the clause
- note "no two-builds test": fit -- the card lists it as an edge, not a test row; both files land by `Store.Write` (temp + rename, local/store.go)
- note "stale build-error.txt after a later success": no false warning today (measured: no reader exists); it becomes one the moment F3's reader lands -- the fix is part of F3
- note "start error swallowed when build-error.txt cannot be written": fit -- the card says EndBuild prints nothing and returns nothing; Q8's direction of error is a stale page with its `built <t>` head, which the page keeps
- note "product +123 nonblank vs estimate 70": fit -- reproduced 123 (107 without comment lines), 1.76x, under 2x
- note "spawn idiom copied": fit -- Q8 (a) names this cost (one helper would edit free.go, shared with road-safety); the copy carries F4's door bypass, which spawn shares (analog named in F4)
- Lead's fix page_test.go TestPageNotBuilt: fit -- the removed check (`page --end` refused) is reversed by the card; flag refusal is still checked at cmd_test.go TestPageEnd (`page --end --end`, `page ""`)
- tests (Q5): fit_with_fixes -- 3 of 3 probes killed; F1 and F2 make rows red on CI; one world per file, no duplicate row, no pins
- one road: fit -- the four PathEnd writers (collect.go finish; save.go closeEnded, closeAnswer, pathLine) call one `EndBuild(s)` after an id; the launch env is read through `local.LaunchField` alone, as `operatorProject` (cmd/factory/project.go) reads it for the child
- factory node: fit -- no harness, language or project name in the diff; the card's `free agent:` answer (0 model tokens, no wait) holds: the start is released (probe 2)
- VARIETY: fit -- a missing or non-positive `end_build_cap_s` writes build-error.txt and exits 1 in a detached child; nothing blocks a stage, no silent default
- architecture: fit -- N6's card names no AR-n and the commit names none; the staleness carrier (`built <t>` head, page.go Build) is untouched
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F4 (a write outside the Store door); `placePage` is shared by `page` and `pageEnd`
- CODE QUALITY: fit -- new functions under 60 lines and 3 nesting levels; `EndBuild`'s final `if writeBuildError(...) != nil { return }` is the errcheck-compatible explicit drop, its result read
- class completeness: every `journal.PathEnd` caller walked (4); `free.go::spawn` walked (F4 analog); `CheckArgs` and its tests walked (page_test, cmd_test); battery rows walked in Seam notes

## Findings

**F1 (blocks merge; capability) -- go-windows CI cannot compile the dashboard tests.** end_test.go:69 calls `syscall.Kill`, undefined on Windows, and the test writes a `/bin/sh` script. `GOOS=windows go test -c ./tools/dashboard/` -> `end_test.go:69:28: undefined: syscall.Kill`. forge/ci-jobs.json row `go-windows` runs `go test ./...` on windows-latest (go_checks.py GO["windows"]), so every dashboard test is lost there. Fix: move `TestEndBuildNeverWaits` into `factory/tools/dashboard/end_unix_test.go` headed `//go:build unix`, as factory/tools/paths/paths_unix_test.go does; keep `counted` and `TestEndBuildEnv` in end_test.go and drop the imports only the moved test used.

**F2 (blocks merge; capability) -- TestPageEnd races; go-race CI goes red.** After the cap fires, `pageEnd` returns while its goroutine is still in `placePage` (cmd.go:68; it read `buildHTML` at cmd.go:86); the test then writes `buildHTML, capUnit = oldB, oldU` (cmd_test.go:37) with no sync. `go test -race -run 'TestPageEnd$' ./tools/dashboard/` -> `WARNING: DATA RACE ... placePage() cmd.go:86 ... --- FAIL: TestPageEnd ... race detected during execution of test`. forge/ci-jobs.json `go-race` runs `go test -race ./...`. The late goroutine also writes `late` into index.html about 1 s later. Fix (cmd_test.go only): the slow build blocks on a channel and returns an error, and the test waits for it before restoring:
`release, gone := make(chan struct{}), make(chan struct{}); buildHTML = func(local.Store, time.Time) ([]byte, error) { defer close(gone); <-release; return nil, errors.New("late") }`; after the over-cap assertions `close(release); <-gone`, then restore. No product change.

**F3 (blocks the node; failure_class spec) -- build-error.txt has writers and no reader; the card's warnings line is unbuilt, and a stale file becomes a false warning once it is.** Card row 3: "the next `factory dashboard page` (no cap) shows its line on the warnings line"; cards m22: "a build error -> build-error.txt, shown by the next build". Grep `build-error` (-i) over factory/: writers cmd.go:65, cmd.go:75, end.go:26, end.go:63, plus tests; 0 hits in page.go (positive control: the same grep finds the four writers). So today a cut end build is shown only by the page's `built <t>` head, and no false warning appears because nothing reads the file. The builder's brief listed the row without the warnings-line clause and made page.go a non-goal: the dispatch's gap, not the builder's. The stale case starts with the reader: cap cut -> file written; a later end build succeeds -> the file stays (Store has no remove) -> every later page shows "end build failed ... previous page is kept" over a fresh page, a false warning to the person. Smallest fix, one round with page.go added to the owns:
1. cmd.go `pageEnd`: after the config check and before `placePage`, blank the file when it holds anything (`if b, _ := s.Read(folder+"/build-error.txt"); len(b) > 0 { if err := s.Write(folder+"/build-error.txt", nil); err != nil { return ... } }`), so a build within the cap carries no old line and a cut writes it again. A manual `page` does not clear it (no cap, so it proves nothing about end builds).
2. page.go `b.warnings`: one line from a non-empty `<folder>/build-error.txt` read through `s.ReadBounded`; an absent or empty file adds nothing.
3. cmd_test.go: over the cap -> the next `page` shows the line on the warnings view; then `page --end` within the cap -> neither that page nor the following `page` shows it.
Alternative to 1: a `Store.Remove` in local/store.go through `access` (a shared seam outside this node; a node for local's owner).

**F4 (fix before merge) -- build.log is opened outside the Store's link-refusing door.** end.go `startEnd`: `os.OpenFile(filepath.Join(s.Work, folder, "build.log"), O_APPEND|O_CREATE|O_WRONLY, ...)`. `place` refuses a linked folder (`folderState`, Lstat), but a link as the last component (`dashboard/build.log -> ~/.profile`) is followed, and the child appends its output outside the work root. Every other dashboard write goes through `Store.Write`/`Create` (`access`: os.Root plus `validate`), and page_test TestPageNotBuilt checks that nothing is written through a link. Battery row "a path with a link in the last component" applies. Fix: `r, err := os.OpenRoot(filepath.Join(s.Work, folder))`; `if fi, err := r.Lstat("build.log"); err == nil && !fi.Mode().IsRegular() { refuse }`; `log, err := r.OpenFile("build.log", ...)`; close `r` too. One test row: a linked `build.log` -> the target is untouched, build-error.txt names the refusal. Analog outside the owns: factory/tools/free/free.go::spawn opens `runner.log` the same way, for the Lead to widen or leave.

**F5 (not blocking) -- TestEndBuildEnv assumes no inherited launch field.** It handles only `FACTORY_AGENT`; with `FACTORY_KIND`/`STAGE`/`GROUP`/`ATTEMPT` inherited, the first check fails. Fix: `t.Setenv(k, "")` then `os.Unsetenv(k)` for the five keys first, as dashboard/rate_add_test.go:85-86 does.

**F6 (not blocking) -- red-before not run.** The card's red-before ("on base no page exists after `collect path`; the `closeEnded` row starts nothing on base") is observable with a base binary, without compiling the new tests. The three kills below stand in for it this round; the hand-back should carry `red-before: not run -- <why>` with that witness.

## Seam and class notes

- Seams: collect.go `finish` and save.go's three sites are touched additively, after the recorded end, order unchanged; `collect path` stdout unchanged (row 1); cmd.go `page` keeps its text and door.
- When the cap fires, the build goroutine runs on until the process exits; a late rename can land a newer page right after build-error.txt was written. Benign (the page is newer); F3's blanking clears it at the next end build.
- Battery: magnitude -- a very large `end_build_cap_s` (above about 9.2e9) overflows `time.Duration(capS) * capUnit` and every build is cut; package data, 60 today: named, not applicable. Empty/absent -- a missing cap is refused (cmd.go:61-63). Link -- F4. Encoding, nesting, redactor: not applicable (no parsed input; `RedactText` on every written line). CLI args: exact `page --end`; `--end --end` and `""` refused. No new battery row owed.

## Spot-checks

- PathEnd callers: grep `PathEnd(` over factory/tools non-test -> journal.go:458 (definition, the positive control), collect.go:255, save.go:377, 394, 542: all four call EndBuild.
- The child is refused by the rule EndBuild guards: project.go `operatorProject` refuses `LaunchField() != ""`; a blank FACTORY_STORY is refused earlier by the parents (`SessionTicket` at collect.go:125, free.go:132).
- Estimate: added nonblank non-test Go lines in 8a551df5: 123.

## Trail

Read: both briefs; draft-b N6, section 7; draft A Q8; cards m22; the diff; local/store.go access/Write; page.go place, folderState, Build; free.go spawn; save.go closeEnded; run.go saveOnce; project.go operatorProject; caller.go; go_checks.py GO; ci-jobs.json.

Runs:
- DoD in the worktree: `go test -count=1 ./tools/dashboard/ ./tools/collect/ ./tools/free/ | tail -3` -> `ok factory/tools/dashboard 2.458s` / `ok factory/tools/collect 0.109s` / `ok factory/tools/free 49.612s`.
- scratch clone `/tmp/claude-0/s/381213511738/scratchpad/t-10704LOQ-1` (git clone of the worktree, HEAD 763482f9, status empty): `GOOS=windows go test -c -o /dev/null ./tools/dashboard/` -> `end_test.go:69:28: undefined: syscall.Kill`.
- same clone: `GORACE=atexit_sleep_ms=0 go test -race -count=1 -run 'TestPageEnd$|TestEndBuildEnv$|TestEndBuildNeverWaits$' ./tools/dashboard/` -> `--- FAIL: TestPageEnd (0.09s) testing.go:1712: race detected during execution of test`.

Probes (`python -B forge/tools/mutate_once.py --root <scratch clone> --package tools/dashboard`; status empty before and after; control green in each run):
1. end.go `if local.LaunchField() != "" {` -> `if false && ...`, TestEndBuildEnv: control PASS; mutant `a launch field, even empty: 2 starts` -> outcome: killed.
2. end.go `return cmd.Process.Release()` -> `return cmd.Wait()`, TestEndBuildNeverWaits: control PASS; mutant `the caller waited 2.002653764s` -> outcome: killed.
3. cmd.go `time.Duration(capS) * capUnit` -> `time.Hour`, TestPageEnd: control PASS; mutant `open .../build-error.txt: no such file or directory` -> outcome: killed.
No child left: `pgrep -a sleep` printed nothing after the probes.
