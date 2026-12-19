# Plan re-review: dashboard free-request cut, revision r2 -- critic t-10568LOQ

Reviewed: `forge/specs/20261219-dashboard-free-cut-draft.md` (A, 29,815 B) and `-draft-b.md` (B, 36,955 B) at d44b086d, against findings F2-F14 of `forge/specs/reviews/20261219-t-10562LOQ-dashboard-free-cut-review.md` and the Lead's r2 rulings (Q8, N4's timing). Gate: plan. Q3 stays with the owner (L-516LOQ, `"state": "open"`). Proposals only; rulings stay the Lead's.

## Verdict lines
- F1 (Q3 premise): fit -- not ruled here by design (Q3 with the owner); what holds either way is applied: N8 `git check-ignore -v` on both money files (B N8), N0's m9/m24/m27/m28 wait (B N0), NM drafted as (b) (B NM).
- F2 (first dashboard file without its rows): fit -- fixed at B section 4 (N3 owns the Q6 rename and the `factory/tools/dashboard` mechanisms row; N2 after N3). Witness rerun: price.go alone -> exit 1; price.go plus the Q6 rename -> exit 0 (Trail).
- F3 (walk_test walkRoot): fit -- fixed at B N4 (owns `rows/walk_test.go`, DoD `./tools/rows/`). Witness rerun: N4's reader edit alone -> FAIL `unknown reader "dashboard"`; with `dashboard` in walkRoot -> `ok` (Trail).
- F4 (end build blocks `done`): fit -- fixed by Q8 (a) at A section 1, B N6, N8, section 5.
- F5 (closeEnded): fit -- fixed at A section 1 bounds, B N6 owns and test row, section 7. All four `journal.PathEnd(` call sites are covered: `collect.go::finish`, `save.go::closeEnded`, `closeAnswer`, `pathLine`.
- F6 (no knowledge key reader): fit -- fixed at B N4 (`knowledge.Value` in `keys.go` on `selectValues`), sections 7 and 8 Q7. r2's correction of F6 holds: road-safety N1 and N6 own `knowledge.go` (that draft's N1 and N6 owns lines), and its N3 edits only `knowledge-keys.yaml`.
- F7 (REACH-FORWARD): fit -- fixed at A section 3 (BOUNDS, named exception, tail sub-line, Direction of error); B N2 test, N4 Delivers, N8.
- F8 (resumed session second sum): fit -- fixed at A section 3 RECONCILIATION; B N2 reconcile row; N8.
- F9 (profile argv): fit -- fixed at B N2b edges and N8; the argv quoted matches `claude-code.yaml` `launch.argv`.
- F10 (codex empty usage): fit -- fixed at B N2b (`unknown: no result usage read (N8)`).
- F11 (file-read Grep): fit -- fixed at A section 1 and B N2 DoD (scoped to `capture*.go`, with a positive control).
- F12 (N7a/N7b): fit -- fixed at B section 4 (estimates, N7b after N3, mechanisms serial N3 -> N7b -> N4, N7b's two answers).
- F13 (compile red): fit -- fixed at B N2b red-before (a raw line skipped on base; `journal.go::reportBroken` prints `request journal: invalid line %d skipped`).
- F14 (second projection): fit -- fixed at B N2 (`Accounting` on `projectRequests`, which `journal.go::current` calls, and `bestCosts`).
- Q8 (a) detached end build (Lead's ruling): fit_with_fixes -- no wait is added to `done` or to `free next`, because the start is released inside `saveOnce`, before the `done` row (`run.go:177-180`). There is one named second start: `free.go::spawn` (free.go:256-272) keeps its idiom. Reuse is not possible: `free` imports `dashboard`, so the reverse import would make a cycle, and `free.go` is shared with road-safety. The copy is three statements (Dir/Stdout, Start, Release), so no convergence node is needed. Fix R2.
- N4's timing (Lead's ruling: N4 lands before her Q3 answer, its money grep limited to the files the dashboard writes): blocker -- the ruling is sound but its carriers were not rewritten. N4's card as written still waits for Q3 or tests a whole folder that is red on today's code (R1).
- N1 (spot-check): fit -- the struct field and the profile row land in one commit, codex holds an `unknown:` string, and the DoD runs the rows walk.
- N1b (spot-check): fit_with_fixes -- R3.
- N3b (spot-check): fit_with_fixes -- its "launch env -> refused" has two readings in code (R2).
- N5 (spot-check, extra): fit_with_fixes -- the same predicate as R2; otherwise 1b verbatim.
- NM: fit_with_fixes -- under the ruling, the whole-folder money grep is NM's own test, not "N4's money grep" (R1).
- Readers (section 7): fit -- the r2 grep reproduces: 15 hits in 7 files (Trail), and each one is answered.
- One road: fit -- every path_end writer on both free roads starts the same `EndBuild`; L-516LOQ is the open node for the money residual (owner's decision).
- Factory node: fit -- `project differs:` and `free agent:` are present on every node, including N7b and NM.
- VARIETY: fit_with_fixes -- R2: a session that names its ticket gets no end build and says nothing about it.
- DUPLICATION AND CONSISTENCY: fit -- the second start is named (Q8 line above). Positive control: `git grep "Process.Release"` over factory finds only `free.go`.
- CODE QUALITY: fit -- none found; plan gate, no code.
- Tests: fit -- one world per file kept. N6's "returns in under 0.5 s" (with a 2 s child) has a 4x margin.
- class completeness: walked -- surface "launch predicate" (N6 EndBuild, the N4 `dashboard` main.go wrapper that the detached child meets, N3b, N5); surface "data row against a strict struct" (N1 `transcript`, N1b hook point, N2b `launch.result.usage`, N4 `dashboard.yaml`); surface "a ruling's carriers" (A section 1 F7 line, B table, N0, N4 test, section 5, NM).
- probe: none -- plan gate, no new behaviour in a tree; the witnesses were run in a scratch copy (Trail).
- failure_class: spec (R1: the ruling postdates the cards); recon (R2, R3: carried over from r1 and missed by the first review).

Blocking findings: R1 (1).

## Findings

R1 (blocks N4 dispatch). The Lead's r2 ruling (part A, rulings) takes Q3 option (ii): N4 lands before her answer, with its money grep limited to what the dashboard writes. The cards still say (i):
- B section 4 table: N4 is `after N0, N2, N3, N7a, N7b; Q3`.
- B N4 test: the currency sign is "absent ... from every file outside `<work_root>/dashboard/`, as Q3 rules".
- A section 1 F7 line: "N4's grep of every file the factory writes outside `<work_root>/dashboard/`, as Q3 rules".
- B section 5: the row "money leaving the work folder".
- B NM test: "N4's money grep over `requests/` and `free/`".

Failure scenario: a builder dispatched on N4 as written either waits on Q3, or writes a test that is red on today's code. `journal.go::event.Cost` writes `cost` into `requests/journal.jsonl` (review F1).

The narrowed test also has no content as worded: every dashboard write (page, `rates.yaml`, `build.log`, `build-error.txt`, `.gitignore`) lands inside the place, so "files the dashboard writes outside the place" is empty by construction.

Fix:
- N4's `after` drops Q3 and reads N0 "less m9, m24, m27, m28".
- N4's money test: on a fixture work root, after `page`, `page --end` and `place`, no file outside `<work_root>/dashboard/` is created or changed, and the key-and-sign grep finds nothing in what changed. The report names L-516LOQ for the two journal files.
- The whole-folder grep becomes NM's own row (under (b)), N0's pair (under (a)), or the ignore node's (under (c)).
- Update A section 1's F7 line and B section 5 to match.

R2 (fix before N4/N6 dispatch, not blocking the plan). B N6 says EndBuild does "nothing" in "a launch env"; N3b and N5 refuse "under a launch env". The code has two readings:
- `local.InLaunch()` (`local/caller.go:14`) is true when FACTORY_STORY is set.
- `operatorProject` (`cmd/factory/project.go:158-161`) treats a nonblank FACTORY_STORY as "a free ticket, not a launch (F-f)".
- `START.md:23`: "FACTORY_STORY may name the free request's ticket for free start, record and collect". `collect` runs under `project(collect.Run, true)` (main.go).

Failure scenario: a session with `FACTORY_STORY=QA-1` runs `factory collect path`. If EndBuild calls `InLaunch()`, it starts nothing: the page never refreshes for that session, and nothing says so. The runner inherits the same environment (`spawn` sets no `Env`), so the launched road skips the build too. The detached `page --end` child also inherits FACTORY_STORY: if N4 wraps `dashboard` the way `adapter`/`installPackage` do (`InLaunch()` refusal), every end build fails into `build-error.txt`.

Fix:
- N6 names its predicate as `local.LaunchField() != ""` (F-f) and adds one test row: `FACTORY_STORY=QA-1` -> one start.
- N4 names the main.go wrapper of `dashboard` as `operatorProject`.
- N3b and N5 say which of the two readings they refuse on.

R3 (fix before N1b dispatch, not blocking). B N1b's row `transcript` carries `fallback: unmeasured`. That is card m15's prose: `HookPoint` (`adapter.go:869-877`) has no such field, and the table is decoded strictly (`local.PackageData` -> `DecodeJSON`). Witness (scratch copy): the row with `"fallback":"unmeasured"` -> `rows walk --pilot` exit 1, `W1 finding: hook-points.yaml (C4-5): invalid hook table`. Control: the same row with `"floor":"unmeasured"`, as the `usage` row writes it -> exit 0. Fix: N1b writes `floor: unmeasured`.

## Seam and class notes
- The Q8 start sits in `save.go` (N6) and `collect.go`. `free.go` is untouched, so the road-safety share holds.
- `keys.go`: the last writer is project-knowledge N2r (`git log` a96fd26d); that spec's dispatch state was not read by the designer (`estimate, not verified`), as r2 says. Not load-bearing.
- Base: HEAD d44b086d; no `factory/` change between d65973bc and d44b086d (`git diff | wc -l` 0); `origin/main` absent in this clone (`git rev-parse` fatal), so `base is origin/main`: not measured.

## Spot-checks (claim -> carrier)
- `free resume` -> `answerAt` -> `closeEnded`: free.go:39 (`"resume"`), free.go:425 inside `resume`, free.go:486 -- yes.
- PathEnd call sites: Grep `PathEnd(` non-test -> 4 sites plus the definition (positive control: 13 test hits) -- all named in N6.
- `saveOnce` then `done`: run.go:177, 180 -- yes.
- `spawn` idiom and `Release`: free.go:256-272 -- yes.
- Import cycle: `go list -deps` of journal, host_adapter, local, knowledge, collect -> none reaches `free` or `dashboard` -- no cycle.
- `factory_code` budget row: ceiling None -- no raise to name.
- walk_test pins no `dashboard` or C4-6 row (Grep `C4-6|marathon|"dashboard` in `*_test.go`: only card headers) -- the Q6 rename breaks no test.
- Part sizes: both under 40,000 B (`wc -c`).

## Trail
- Read: brief c73; review t-10566LOQ whole; both draft parts whole. Code: `local/caller.go`; `cmd/factory/project.go:40-60, 150-185`; `main.go:80-135`; `rows/walk_data.go:37-102`; `rows/walk_test.go:15-40, 150-170`; `free/free.go:256-296`; `free/save.go:180-200`; `journal.go:95-110, 218-232, 351-362`; `adapter.go:865-880`; `claude-code.yaml:12-40`; `hook-points.yaml` head; `size_ratchet.py` (grep, 205-225); `forge/budgets.json` rows; road-safety draft owns (Grep).
- Run (scratch `t-10568LOQ-1/f`, a tar copy of `factory/` without `bin/`, `go run ./cmd/factory rows walk --pilot`):
  - control exit 0;
  - plus `tools/dashboard/price.go` -> `exit status 1`;
  - plus the Q6 rename -> `W1 pilot: shipped checks passed` exit 0, NotBuilt `factory_tab (L-440AMX phase 3)`;
  - plus N4's `doc_language` reader -> `go test ./tools/rows/ -run 'TestWalkStory$'` `Findings:[knowledge-keys.yaml (C3-6): unknown reader "dashboard"]` FAIL;
  - plus walkRoot `dashboard` -> `ok factory/tools/rows 1.030s`, walk exit 0;
  - R3 rows above.
- Readers grep (`git grep -c -E "closeEnded|walkRoot|GO_ROOTS|renderValue|selectValues|end_build_cap"` less specs, archive, logs): 15 in 7 files, as r2 states.
