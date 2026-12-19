# Re-review A: entry command fix round (t-10412LOQ, critic)

Diff: `git -C /home/user/wt/t-10405LOQ diff a87830c9 79fe1015` (5 files, efc8e5ee + 79fe1015). Verdicts: review A, review B (seam note, finding 4 golden part). Non-goals kept: N3, N5, N6.

## Verdict

- verdict: blocker -- 2 blocking findings (F1 golden line ends, F2 copied mark loop); failure_class: capability. All 8 prescribed items are fixed in code.
- A1 (marks in head sources): fixed: `pages_check.go::validateCommand` (name/about loop) and `adapter.go::commandFormProblem` (f.Head); the pages_check half has no test row (F3).
- A2 (every shipped profile rendered): fixed: `cmd/factory/project_test.go::TestRegisterOnInstalledPackage` loops all `data/hosts/*.yaml`.
- A3 (dead branch): fixed: `adapter.go::commandBlock` takes register's `rel`, `path.Join(pkgRel, "bin", ...)`; copied refusal gone. Traced equal to the old Rel result (`paths.rel` returns the target's segments slash-joined, "." for equal roots; path.Join(".", "bin") = "bin").
- A4 (one profile parser): fixed: `adapter.go::registerArgs` calls `checkProfile(rest[:2])`.
- A5 (duplicate row): fixed: `adapter_test.go::TestRegisterName` drops `{"--name", ""}`.
- A6 (backslash row): fixed: `adapter_test.go::TestCommandRowShape` row "backslash" (`a\\p` in JSON -> `a\p`).
- B seam note (command place == entry place): fixed: `commandFormProblem(f, entryPlace)`, called from `profile.check` and `commandBlock`; row "entry place".
- B4 golden part: fixed in Go: `host_adapter/testdata/register-claude-code.golden`, rendered from the installed package, compared in `checkRegisterGolden`, `UPDATE_GOLDEN` rewrites. Defects: F1 (Windows line ends), F4 (comment names a reader that does not exist).
- Tests (Q5): fit_with_fixes -- one row per fix except A1's pages_check half (F3, probe survived).
- new logic beyond the verdicts: none that changes behaviour. `CommandMarks` is exported to share one table; the golden helper normalises the platform segment (needed for a stable golden).
- DUPLICATION AND CONSISTENCY: F2. Grep `range (pagescheck\.)?CommandMarks` over factory/: 3 sites (pages_check.go 233, 246; adapter.go 264), all new or touched here.
- CODE QUALITY: F2. No function over 60 lines or 3 levels in the diff (`checkRegisterGolden` 14 lines).
- one road / VARIETY: unchanged from review A -- fit; no project or host value is read by a new branch.
- class completeness: surface "text inside or beside the printed block". Walked: head literals (checked), name/about (checked), filled head (F5), place equality forms (F5), golden kinds in `.gitattributes` (F1).

## Findings

1. BLOCKS -- `.gitattributes` (no row for `factory/**/testdata/**/*.golden`). `git check-attr eol text` on the golden prints `unspecified`; the md/json/txt testdata rows are `eol=lf` (commit 508486f8, made for this class). Input: a checkout with `core.autocrlf=true` -> the golden holds 21 CRLF (measured, Trail) -> `string(want) != out` -> TestRegisterOnInstalledPackage red in the `go-windows` job (`forge/ci-jobs.json`, `go test ./...` on windows-latest). That runner's autocrlf=true is estimate, not verified. Fix: add `factory/**/testdata/**/*.golden text eol=lf` (outside this builder's diff: the Lead widens the round).
2. BLOCKS (code quality) -- `pages_check.go:233-237`, `pages_check.go:246-250`, `adapter.go:264-268`: the same mark loop is pasted three times. Fix: one exported `pagescheck.HeldMark(s string) string` (returns the mark or "") that all three call. Review A's wording ("run commandMarks over ...") invited the paste.
3. fix, does not block -- `pages_check_test.go::TestRun` has no row for a mark in command_name/command_about. A probe mutant that drops the `fail` survived. Fix: one table row, `CommandAbout = "Runs it (light-factory entry)"`, want `command_about holds the mark`.
4. fix, does not block -- `project_test.go::checkRegisterGolden` comment: "the golden measure/tools/arm.py's test reads". Grep `golden` in `*.py`: 0 hits (control: in `*.go`, 1 hit, project_test.go:191). No reader exists yet. Fix: say "for N5's test_score.py REG to read". Residual: proposed node "N5 REG from golden" (review B finding 4's first half), owner: the N5 builder by the Lead's dispatch.
5. fix, does not block -- both new checks compare raw text. Inputs: place `./E.md` with entry_place `E.md` passes the E10 check; head `(light-factory %(about)s)` with about `entry` prints a mark that neither check sees. No shipped data reaches either. Fix: compare `path.Clean` of both places; run the mark check on the filled head lines in `commandBlock`.

## Seam and class notes

- The `commandFormProblem` signature change has 2 callers, both updated. The block shape that `parse_register` reads (review A seam) is unchanged; the golden now pins it.
- `commandBlock`'s refusal for the default names `command_default` even when the defect is the host's entry place. This is acceptable: both are package data.

## Spot-checks

- Mutant kills traced, then measured: dropping the entry-place check and turning the head-mark return into `continue` both fail TestCommandRowShape (real `--- FAIL`, not a build error).
- The golden content matches the shipped claude-code print: the DoD is green with it.
- `git status --porcelain` printed nothing before the probes and after them.

## Probe

- control: `go test -count=1 ./tools/pages_check/ ./tools/host_adapter/` -> ok 0.170s, ok 0.508s.
- M1 pages_check.go `fail("common %s holds the mark %q", field.name, mark)` -> `_ = mark`, TestRun: outcome: survived (F3).
- M2 adapter.go `if f.Place == entryPlace {` -> `if false && ...`, TestCommandRowShape: outcome: killed.
- M3 adapter.go `return "head lines must hold no block mark"` -> `continue`, TestCommandRowShape: outcome: killed.

## Trail

- Read: review A (whole), review B (verdict lines, finding 4, seam S-notes); the fix diff (whole); adapter.go checkProfile, register (rel), commandBlock; paths.go Rel/rel/segments; pages_check.go validateCommand; adapter_test.go claudeLikeProfile (`entry_place":"E.md"`); project_test.go TestRegisterOnInstalledPackage head; `.gitattributes`; go_checks.py `windows` row; ci-jobs.json `go-windows`.
- Ran: `git status --porcelain` (empty, HEAD 79fe1015); `git check-attr eol text` (golden unspecified, testdata md lf); a scratch clone with `core.autocrlf=true`, checkout of `.gitattributes`, the golden and adapter.go -> CRLF counts 21 and 0; grep for golden readers (`*.py` 0, `*.go` 1); `mutate_once.py --root /home/user/wt/t-10405LOQ` x3 (above); DoD `go test ./tools/pages_check/... ./tools/host_adapter/... ./cmd/factory/...` -> ok, ok, ok.
