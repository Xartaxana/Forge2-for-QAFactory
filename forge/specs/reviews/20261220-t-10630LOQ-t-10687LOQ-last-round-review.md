# Review t-10688LOQ: N3b last round (t-10630LOQ, e9d4a6f0..2e6cd2c4) and go-dead testpkg skip (t-10687LOQ, 50270d58..2841f1a9)

## Verdict lines
### Diff 1 (t-10630LOQ, answers review t-10684LOQ R1-R5)
- rate_add.go: fit -- R2 and R3 are fixed as prescribed. The guard calls the existing folderState (page.go:58) under the lock, so nothing is written. The text is the same as page's (`dashboard is a link or not a folder`).
- rate_add_test.go: fit_with_fixes -- R1, R4 and R5 are fixed. A1-A3 are open (fix before merge, not blocking).
- R1: fixed -- rate_add.go and rate_add_test.go have 0 Cyrillic and 0 universality-names tokens. Positive control: CLAUDE.md hits `python`, `pytest` and `claude`, and forge/BOOT.md has 467 Cyrillic characters. The currency is built from runes (rate_add_test.go:44).
- R2: fixed -- the guard is at rate_add.go:145-147, and the read branch (:149-150) no longer points at a line. Probe G1 killed. A1: the new read text has no row.
- R3: fixed -- `needed` has all seven flags plus the source (:38), and the `no model` row was added. A2: there is no row for currency or tariff-date.
- R4: fixed -- the test uses `cmp.Or` (rate_add_test.go:115), and cmpOr is gone.
- R5: fixed -- (a) the same-row half of `again` is cut and "duplicate in her file" stays. (b) The verb table is down to one junction row (A3). (c) The case body moved to rateRow.
- tests (Q5): fit_with_fixes -- G1 was killed. G2 survived (A1). A2 and A3 are rows that are missing.
- one road: fit -- folderState is the one look at the folder (now 3 callers), `place` is the one writer, and local.Usage builds the one usage refusal.
- factory node (`project differs:` / `free agent:` / harness): fit -- unchanged since t-10684LOQ. The spec line answers both, and rate add reads no host or profile.
- DUPLICATION AND CONSISTENCY: none found -- I grepped `folderState`, `unreadable(` and `cmpOr` in tools/dashboard. The two rates-file refusals are separate doors: read (no line) and parse (names the line).
- CODE QUALITY: fit -- rateRow (rate_add_test.go:77-138) has a 60-line body, which is at the border but not over it, and nesting is 2 or less. TestRateAdd (:30-75) is 46 lines. No product function grew.
- VARIETY: fit -- a file, link or other non-folder where the folder belongs is refused and named, and nothing is written. Nothing defaults.
- architecture: fit -- AR-14 is touched only as a reader: the guard is a third caller of the one look, and the producer `place` is unchanged. No second form.

### Diff 2 (t-10687LOQ, go-dead)
- go_checks.py: fit_with_fixes -- The filter drops only lines that start with `tools/testpkg/`. The testpkgx and testpkg_helper rows still report, and the control runs before the filter and on its own fixture (control() :89-94, filter :139-140). B1 (not blocking): on Windows, deadcode output uses backslashes, so the filter drops nothing.
- test_go_checks.py: fit_with_fixes -- the 4 rows go in the existing table, with no new world or subprocess. P1 killed. B3 (not blocking): the `expected from:` line does not name t-10687LOQ.
- tests (Q5): fit_with_fixes -- P1 killed by the testpkgx row. Dropping the filter is killed by the row at :43 (traced: Profile would be reported, exit 1, not 0). The row at :46 kills an "any testpkg line drops all" mutant (traced). B3.
- one road: fit -- go_checks already binds the factory layout (ANALYZERS: `factory`, `./cmd/factory`). The skip is a fact about that repo's layout, not a language, project or harness branch. A skip column in the ANALYZERS row would be the data-row form (optional, not a finding).
- exclusion that stays: `DEAD_SKIP = "tools/testpkg/"` (go_checks.py:118). What: deadcode findings in factory/tools/testpkg/. Mechanism: the line filter at :139-140. Carrier: commit 2841f1a9, and the forge/mechanisms.json row `factory/tools/testpkg` ("imported by tests only"). Cost: an exported testpkg function that no test reads goes unreported. staticcheck U1000 still sees unexported ones. B2 is the sentence fix.
- factory node: n/a -- this is a forge tool and no factory node.
- DUPLICATION AND CONSISTENCY: none found -- I grepped `startswith|splitlines|for x in lines` in go_checks.py. There is no other path filter. control() matches the check name and format_findings matches gofmt lines.
- CODE QUALITY: fit -- 2 lines of code and a named constant.
- VARIETY: fit -- an output line of unknown form is kept and reported (it fails loud), and nothing defaults.
- architecture: fit -- no AR-n is touched. B2: the ci:go-dead sentence now claims more than the check does.

### Both
- class completeness: other output filters of go_checks (none); other callers of folderState (page.go:75 place, page.go:135 Build, rate_add.go:145); all the `needed` flags against the rows (A2); the argv dropped from the verb table (A3); the battery rows below; the rates-file refusal branches (A1).
- probe: G1 killed, G2 survived, P1 killed (Trail). The tree was clean before and after each run, and each had a green control.
- failure_class: none (no blocker).

## Findings
**A1 (fix before merge, not blocking; Q5).** rate_add.go:149-150 has a new read text, but no row reaches it. Probe G2 put back `unreadable(s, err)` (the "fix or remove that line" door from R2) and survived. Input: `dashboard/` is a real folder and `rates.yaml` is a directory or a link. s.Read then refuses with "work path requires ordinary directories and a regular file" (this text is from G1's FAIL line, read through a non-folder parent). That lands at :150 with no row. Fix: one row where rates.yaml is a directory, with err `cannot be read`. The `block` field can name which path is blocked. Battery: this is the generic link row (link in the last component) applied to the file.

**A2 (fix before merge, not blocking; Q5 and R3's class).** rate_add_test.go has `no X` rows for model, in, out, cache-read, cache-write and source, but none for currency or tariff-date. Traced: dropping `"currency"` from `needed` (:38) makes `without("currency")` refused later at price.go:102, with exit 1 and no form, and no row would see the change. Fix: add two rows, `no currency` and `no tariff-date`. My R3 asked only for `no model`, so this is a class miss of mine.

**A3 (fix before merge, not blocking; deleted rows).** R5b cut the argv `{"nope"}`, `{"rate"}` and `{"rate","del"}`. The unknown verb is still covered by page_test.go:345 (`page --end` reaches the default return at cmd.go:25). The guard `len(args) >= 2` (cmd.go:21) now has no row. Mutant `>= 1`: `CheckArgs([]string{"rate"})` reads args[1] and panics with index out of range. Fix: also check `CheckArgs([]string{"rate"}) == nil` on page_test.go:345, or add the argv to the junction row. The cause is my R5b, which offered "keep one junction row" without naming this argv.

**B1 (fix before merge, not blocking; encoding surface).** deadcode v0.54.0 prints the position through `filepath.Rel(cwd, ...)` (deadcode.go toJSONPosition), so on Windows the line is `tools\testpkg\copy.go:...`. `startswith("tools/testpkg/")` is then false, the Profile finding comes back, and the exit is 1. It fails loud, not silent. CI's go-dead runs on ubuntu only: its forge/ci-jobs.json row has no `runner`, the job's runs-on defaults to `ubuntu-latest`, and `local` is false. So only a hand run on Windows hits this. Fix: compare `x.replace("\\", "/")` and add a row with a backslash line.

**B2 (fix before merge, not blocking; a sentence claims more than the body).** In forge/mechanisms.json, row `ci:go-dead` protects "unreachable Go functions in the factory command graph". After 2841f1a9, a function under tools/testpkg/ is not reported. Fix: name the skip and its reason in that row.

**B3 (not blocking; Q5 source).** test_go_checks.py:20 says `expected from: C1-9 K1, K2 and edges`. The rows at :43-46 come from t-10687LOQ (the edges in the brief). Fix: add it to that line.

## Seam and class notes
- The guard runs under `dashboard-rates` before `place`, which calls folderState again. The second look is the writer's own and must stay, because page calls `place` without the lock. The lock seam is as in t-10684LOQ.
- The test's leftover-folder check changed from `Stat == nil` to `Lstat` plus IsDir (rate_add_test.go:118), which the block row needs. A refusal that leaves a directory is still caught.
- The filter applies before the label prefix (:141). If dead ever judges a second folder, the prefix is factory-relative. Today dead judges `factory` only.
- A sub-package `tools/testpkg/<sub>/` would also be skipped. None exists (`ls tools/testpkg`: copy.go, must.go).
- CRLF: there are 0 CR in all four files, as before.
- Battery, diff 2: magnitude (0 lines: the existing "0 findings" rows; one line; mixed: :46), nesting (see the sub-package note), encoding (B1; a CRLF tail is dropped by splitlines), empty and broken input (an unprefixed line is kept: :42), and limits, link and redactor (n/a: the filter reads text, not paths, and redacts nothing). Battery, diff 1: the link row is now present (block). Magnitude, BOM, CRLF, empty and broken were rowed already in round 2.

## Spot-checks
- The premise of diff 2 reproduces. `git grep -l testpkg.Profile w/dash-int -- factory` returns dashboard/capture_test.go and host_adapter/transcript_test.go, both tests. Non-test importers of testpkg at 2841f1a9: 0 (positive control: the same grep for tools/local finds cmd/factory/rows.go and others). deadcode `-test` loads only the tests of cmd/factory, and those read Package, Must and Ok.
- The guard text matches page's: folderState is the only source of `is a link or not a folder`. Page wraps it in `dashboard: not built: ...; free the folder or set work_root` (cmd.go:52). Rate add returns it bare, which still names the folder (the edge holds).
- No CI run exists on either head. `gh run list --branch w/t-10630LOQ` shows only 50637450708 (round 1), and w/t-10687LOQ has none. CI is the Lead's to read.
- The builder hand-backs (similar:, friction:, red-before) are not in my manifest and were not checked.

## Trail
- Read: the brief; the review 20261220-t-10630LOQ-rate-add-rereview.md; both diffs and both commit messages; rate_add.go:1-170; cmd.go:14-60; page.go:56-79 and :128-140; store.go Read (:251-259); go_checks.py whole; test_go_checks.py:1-103; deadcode.go (v0.54.0) :379-384 and :584-594; ci-jobs.json; ci.yml:40-60; mechanisms.json rows ci:go-dead and factory/tools/testpkg.
- `python -B -m pytest -q forge/tests/test_go_checks.py | tail -1` (t-10687LOQ): `70 passed in 0.66s`.
- `go test -count=1 ./tools/dashboard/` (t-10630LOQ): `ok  factory/tools/dashboard 0.318s`.
- `git status --porcelain`: empty in both trees before and after every probe.
- G1: `mutate_once.py --root /home/user/wt/t-10630LOQ --target factory/tools/dashboard/rate_add.go --package tools/dashboard --test TestRateAdd`, `err != nil {` -> `err != nil && false {` in the guard. Result: `FAIL: TestRateAdd/a_file_where_the_folder_belongs_is_refused_naming_the_folder ... err her rates file cannot be read ... want err "dashboard is a link or not a folder"` -> `outcome: killed`.
- G2: same root and test, the :150 Errorf replaced by `return unreadable(s, err)`. Control `ok ... 0.040s`, mutant `ok ... 0.039s` -> `outcome: survived`.
- P1: `--root /home/user/wt/t-10687LOQ --target forge/tools/go_checks.py --test forge/tests/test_go_checks.py::test_checks`, `"tools/testpkg/"` -> `"tools/testpkg"`. Result: `FAILED ...[dead-...tools/testpkgx/a.go...]` `assert (False == 1)`, 1 failed, 42 passed -> `outcome: killed`.
