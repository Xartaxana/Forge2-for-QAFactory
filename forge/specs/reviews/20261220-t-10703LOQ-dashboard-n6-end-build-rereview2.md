# Re-review t-10706LOQ: fix round 3 of builder t-10703LOQ, dashboard N6 END BUILD (L-430PKP)

Diff: `git -C /home/user/wt/t-10703LOQ diff 0e3295be 134d915d` (5 files, +29 -12). Against: re-review t-10705LOQ (20261220-t-10703LOQ-dashboard-n6-end-build-rereview.md) fixes A, B, C; nothing else in scope.

## Verdict lines

- whole: fit -- 0 blocking, 0 fixes; A, B, C each exactly as prescribed
- A: fit -- end.go `openLog` renamed `OpenLog`, comment text unchanged (claims only the link/irregular-file refusal of the log); free.go::spawn's 9-line inline copy replaced by `dashboard.OpenLog(rec.Dir, "runner.log")` with the prescribed comment "the folder was checked by the Store reads of Open and lookup"; the refusal text stays `runner.log is not a regular file` (`%s` of the name); no import cycle (`go list -deps ./tools/dashboard | grep -c factory/tools/free$` -> 0; build ok)
- B: fit -- TestEndBuildLogLink stubs `executable` to `<TempDir>/absent` with the Cleanup restore, before `startEnd`; `executable()` is read at end.go `startEnd` before `OpenLog`, so a regressed guard fails at `cmd.Start` on the absent path and starts nothing
- C: fit -- page.go `buildError`: `errors.Is(err, local.ErrReadLimit)` returns the fixed line before the generic `err != nil -> ""`; pageEnd's existing `buildError(s) != ""` then clears the file; row TestPageEndOverBound walks 4097 bytes -> `page` shows "is over 4096 bytes" -> good `page --end` -> 0 bytes; probe killed on both assertions
- tests (Q5): fit -- one new row, one behaviour, no duplicate (TestPageEnd covers the in-bound line and clear; the new row covers only over-bound); the probe killed it; B's stub is a guard, not a new row
- DUPLICATION AND CONSISTENCY: fit -- the one copy (A) removed; `OpenLog` callers: end.go `startEnd`, free.go `spawn` (grep `OpenLog\|openLog` over factory/ -> 3 hits: those 2 plus the definition)
- CODE QUALITY: fit -- `buildError` 10 lines, nesting 1; no dead branch (the generic `err != nil` still serves absent and other errors)
- one road: fit -- no language, project or harness name added
- factory node: fit -- no new node; answers of round 1 unchanged
- VARIETY: fit -- the unknown (over-bound) value now shows a fixed line and is cleared by the next good build, no block, no silent default
- architecture: fit -- no AR-n touched
- class completeness: siblings of the brief walked -- `OpenLog` callers (2, both through the one function); `buildError` readers (Build's warnings, pageEnd's clear: both get the new line through the one function). Battery: limit AT and BEYOND -- BEYOND is the new row (4097); AT (inclusive bound) is checked at local/store_test.go::TestReadBounded `exactly the limit`, the bound lives there, so no dashboard row owed; empty/absent -- unchanged path (`""`), covered by every page test; encoding, nesting, redactor -- not applicable (fixed English line, html/template escapes); link -- A/B. No row owed to forge/batteries.json.
- probe: 1 run, killed (below)

## Findings

None.

## Seam and class notes

- The edits are local: a rename of an unexported function now exported, one replaced block in free.go, one added branch, one added test, three added lines in a test. No reorder.
- free.go still uses `errors` and `os` elsewhere (vet and build clean).

## Spot-checks

- Readers of `buildError` and of `executable`: grep over tools/dashboard -> `executable` read only at end.go `startEnd`, stubbed in end_test.go and end_unix_test.go.
- free spawn still works through the exported function: `go test -count=1 -run 'TestStartRunsStages$' ./tools/free/` -> `ok factory/tools/free 0.431s` (positive control for A).

## Trail

Read: brief t-10706LOQ; re-review t-10705LOQ; the diff; end.go `startEnd`, `OpenLog`; free.go `spawn`; cmd.go `pageEnd`; local/store.go `ErrReadLimit`, `ReadBounded`, `readLimited`; end_test.go TestEndBuildLogLink; local/store_test.go TestReadBounded.

Runs (worktree /home/user/wt/t-10703LOQ, status empty before and after):
- DoD: `cd factory && go test -count=1 ./tools/dashboard/ 2>&1 | tail -2` -> `ok  	factory/tools/dashboard	2.450s`
- `go vet` and `GOOS=windows go vet ./tools/dashboard/ ./tools/free/` -> exit 0; `gofmt -l tools/dashboard tools/free` -> empty.

Probe (`python -B forge/tools/mutate_once.py --root /tmp/claude-0/s/381213511738/scratchpad/t-10706LOQ-1/tree --package tools/dashboard`, clone at 134d915d, status empty before and after, control PASS):
1. page.go `if errors.Is(err, local.ErrReadLimit) {` -> `if false && errors.Is(...) {`, TestPageEndOverBound: `cmd_test.go:24: the over-bound file shows no fixed line: <nil>` / `cmd_test.go:30: a good end build left the over-bound file: 4097 bytes` -> outcome: killed.

No child left: `pgrep -af "page --end|free run --task"` printed nothing.
