# Code review: collect skill phase 4, P4A + P4B + snag (t-11156JHC)

critic, 27.12.2026. Diff `78d7205c..76e35e92` (P4A `32623d1d`, P4B and the snag `76e35e92`) against spec r2 `forge/specs/20261227-collect-phase4-spec.md`. Card L-379JGZ.

## Verdict lines

- overall: blocker -- F1: one foreign pack halts the ranking with a traceback (E14 says "report, not halt"); failure_class: spec (item 1 gives the count form with no bound; E14 is broken by following it). 1 finding blocks.
- P4A (counter, section, print, fixture, part A): fit_with_fixes -- F2, F3, F4, F6, F7, F8 (none blocks).
- P4B (reader): blocker -- F1.
- snag (adapter_test.go, the two link sites of test_collect_rank.py): fit_with_fixes -- F5 (class).
- Q1 fit to spec: fit_with_fixes -- items 1-9 and E1-E14 met as written, except E14 under F1. Part A's three places match 2.4 word for word.
- Q2 silent decisions: fit_with_fixes -- the 4300-digit sum (F1), currency through the hider (F2) and the note with no list (F3) do not go the safe way. Route `""` -> `other` and two unknown stage ids -> two `other` entries are safe (spot-checks).
- Q3 seams: fit -- `init` outside `commands()`; T3 appended at the end of project_test.go; transcript.go edits only `printedID`/`validSession`; free_stages.go and journal.go only append. Merging `origin/w/story-flow` (`a78d4e38`) gives the same two conflicts as from `origin/main` (project_test.go, mechanisms.json), so the branch adds none.
- Q4 class completeness: fit_with_fixes -- F2 (Currency, the one field of the row that is neither set aside nor kept), F5 (link-skip siblings).
- Q5 tests: fit_with_fixes -- F7: probe 1 survived. Expected values traced (55 = 1+4+9+16+25 per call, stage seconds 2+2 and 2). Rule 5 holds on the branch.
- Q6 duplication and consistency: fit_with_fixes -- F4 (`rows.FreeStagesIn` vs `free/brief.go:301 freeTable` + `packageTable`:304). none found for word form, decimal form, id form, refusal text, path resolver: see the trail.
- Q7 code quality: fit_with_fixes -- F8 (numbers_test.go:19-121). Production functions are each under 40 lines, nesting at most 3, no dead branch or lying name.
- Q8 hygiene: fit -- every touched file is LF before and after. No Cyrillic in factory/, measure/ or the commit messages (positive control counted 2 in `Да`).
- Q9 ratchets: fit -- no ratchet row added or raised. The CI run was not read: there is no PR and no remote branch, and the dispatch forbids a push.
- Q10 architecture: fit_with_fixes -- F6: AR-27 is touched (spec section 1) but neither commit names it. Producer and reader: pack.go writes `requests`, collect_rank.py reads it, both tied by `testdata/pack.json` (TestPackShape, test_reads_the_shipped_shape). The rate reading is now one (`rateList`), Build's behaviour is unchanged, and no second writer exists.
- VARIETY: fit -- unknown route `other`/`unknown`, unknown stage `other`, unknown gap word `other` (pack) or shown by name (reader), unknown harness `unmeasured`. Nothing blocks or defaults silently.
- Q11 role judgment in code: fit -- the code judges form and presence only.
- Q12 one road: fit -- route and stage words come from `free-stages.yaml` (a data row), currency from `data/rates.yaml`, the harness from the shipped profiles. universality.py `--base 78d7205c` gives exit 0 with no site in the diff's files.
- factory node: fit -- spec section 3 carries `project differs:`, `free agent:` and axis 8 (a harness no file names gives `unmeasured`, route/stages/returns kept, W-662LOQ).
- otherwise: fit_with_fixes -- cases tried: route `""` (`other`), route a number (`unknown`), plan.json not an object on onboarding (onboarding word), two unknown stages (two `other`), a currency equal to the project folder (F2), a negative or exponent amount (dropped + `price_incomplete`), the folder a file with no list (F3), a 4301-digit sum (F1), a symlink error other than 1314 (it stands in the snag, is skipped in pack_test.go: F5).
- class completeness: F1 surface (integers of a foreign pack, by magnitude): `handed`, `seconds`, `open`, `returns` all pass `count`, so one fix covers them. Amounts are Decimal (no 4300 limit, the context is MAX_PREC). A number of 4301 digits or more fails `json.loads`, so the pack is "not JSON" and skipped. Depth is held by the existing RecursionError branch. F2 surface (hider over the row's fields): Request, From, To set aside; Route, Stage, Gaps kept by list; Currency left out. F5 class: the analogs are named with their files.
- probe: 3 runs -- 1 survived, 1 invalid, 1 killed (see the trail).
- replacement texts: F1, F2, F3, F4 re-read; not re-read: none. Inputs traced for F2: folders `work`, `2026`, `usd`, an empty price list. For F3: the folder a file with a list, a broken correction, no list with a sound folder, no list with the folder a file.

## Findings

**F1 (blocks merge; Q1/Q2; measure/tools/collect_rank.py:87-88).** `count` accepts any non-negative int. `route_lines` adds them up and prints them with `%d`, and Python refuses to print an int of more than 4300 digits. Input: two packs whose rows of route `work` carry `returns` (or `handed`) of 4300 nines (still valid JSON). Output: `ValueError: Exceeds the limit (4300 digits)`, a traceback, exit 1, and no ranking at all (trail, run 1). One hostile row plus any one ordinary row of the same route is enough (999...9 + 1 has 4301 digits). The builder reported this edge and left it open. Fix (spec item 1 amended the same way), replacing line 88:
`    return type(value) is int and 0 <= value < 2 ** 63  # type(): true is an int to isinstance; 2 ** 63: the writer's int64, so every sum prints`
Test: add `asked("x", returns=2 ** 63)` to `bad` in test_collect_rank.py::test_requests_ranked and change `rows not read: 10` to `11`. Without the bound the row would count and the line would not match.

**F2 (fix before merge; Q4; factory/tools/collect/pack.go:265-271).** `Currency` goes through the hider. For a project folder `usd` (or `eur`), the name rule (hide.go:151-158, case-insensitive, a whole word of at most 4 characters) turns `USD` into `<project>`. The pack loses the currency. The reader then sums a `usd` project's USD and an `eur` project's EUR under one currency, `<project>`: two currencies added together (against E6 and price.go Total). It is the same class as the `0.2026` amount the spec set aside, and Currency is the neighbour left out. Fix (safe both ways: no leak, never mixed), replacing lines 265-271:
```go
	id, cleaned := r.Request, slices.Clone(money)
	r.Price = cleaned
	g.clean(reflect.ValueOf(r).Elem())
	r.Request, r.Price = id, []Money{}
	for i, m := range money { // the amounts were checked by form; a currency the hider changed is dropped, never summed under a label
		if cleaned[i].Currency == m.Currency {
			r.Price = append(r.Price, m)
		} else if !slices.Contains(r.Gaps, GapPriceIncomplete) {
			r.Gaps = append(r.Gaps, GapPriceIncomplete)
		}
	}
```
T1: add `usd` to the folder list and use `price := []Money{{"USD", "0.2026", "0.2026"}}; if folder == "usd" { price = []Money{} }` in `want`. The other way, keeping a currency of the form `^[A-Z]{3}$` as the amounts are kept, is the Lead's choice.

**F3 (fix before merge; Q2; factory/tools/dashboard/numbers.go:38-41).** With the dashboard folder a file and no rate list, `uncorrected` is true, so the pack prints "Prices use the package's rates alone: ...". No package rates were read and every row has `price: []` with `no_rates`, so the line says what did not happen. The spec (3 item 2) orders this; it is a spec-class fix. Fix: `if uncorrected && loaded.Why == "" { // with no list there is no price the note could speak of`. T2 row: `"folder a file, no rates"` -> `row(plan, stages, 1, "[]", "no_rates")` with no ` noted`.

**F4 (fix before merge or a node; Q6; factory/tools/rows/free_stages.go:160-168 vs factory/tools/free/brief.go:301,304-311).** `FreeStagesIn` is `freeTable` + `packageTable(s, rows.FreeStages)` written a second time. The spec named the analog but did not converge it. Fix: `func freeTable(s local.Store) ([]rows.FreeStage, error) { return rows.FreeStagesIn(s.Package) }`. It is outside the owns, and story-flow edits brief.go elsewhere, so it can be this round or a node with an executor, as the Lead rules.

**F5 (class; Q4; factory/tools/collect/pack_test.go:205-208, 253-256).** The snag skips a link case only on errno/winerror 1314. The two sites in P4A's own file skip on any error, so a real failure there passes as "no link". Fix: the same 1314 test. Two Go copies are then inline, so a helper in `factory/tools/testpkg` (for example `Symlink(t, old, new) bool`) is the one form; testpkg is outside the owns. Analogs outside the owns, for the Lead -- fail on any error: `factory/tools/secret_rows/secret_rows_test.go:118` (rerun red here: "A required privilege is not held by the client"), `paths/paths_test.go:55` and `install/install_test.go:261` (both behind an earlier skip); skip on any error: `collect/collect_test.go:179`, `dashboard/end_test.go:48`, `dashboard/page_test.go:346`, `local/store_test.go:88`, `local/package_data_test.go:29`, `pages_check/pages_check_test.go:251`, `install/install_test.go:255,389`, `paths/paths_test.go:49,190,196`, `opened/opened_test.go:251`, `free/ask_test.go:701` and `host_adapter/transcript_test.go:206`.

**F6 (fix before merge; Q10).** Neither commit names AR-27, which spec section 1 says the section keeps. The fix commit names it.

**F7 (fix before merge; Q5; factory/tools/dashboard/numbers_test.go:20-81).** Probe 1 survived: `From: Amount(money[c][1])` (the low end replaced by the high one). Every T2 row has `from == to`, because `model` splits its cache writes. The range the page shows, W-850CWD's price, is therefore unchecked. Fix: one row with `totalOnly("c3", "10:00:08")` (capture_test.go:37, write split unknown) in place of `calls[3]`, its `from < to` counted by hand from the rates 4 and 5.

**F8 (fix before merge, low; Q7; factory/tools/dashboard/numbers_test.go:19-121).** The test function is 103 lines, and the closure in a closure with an `if` (:34-43) has nesting 3. Most of the length is the table's 25 rows. A cut that keeps one table: move the store editors (:34-52) to file level.

## Seam and class notes

- Phase 3 must keep `collect.Requests` wired in `init` (main.go:29) and the print order Packed / Requests / Left out (pack.go `print`).
- The gap words stand once, in `collect.RequestGaps`. The reader holds no list of them (it shows a word nothing names: test `later_word`).

## Spot-checks

- Money empirics: TestRequestNumbers `whole` matches `title="$0.000165"` in By ticket. `by[sp.Journal.ID]` is the same expression walkTickets uses (page.go:1117 to `request(sp, by[sp.Journal.ID])`). `cutArchived` drops only the units of sessions whose requests are all archived, so a shown request's group is the same.
- Route `""` gives `other`: spec 2.1 says "a string outside it `other`", and `""` is such a string. Both `other` and `unknown` withhold the route, so no unknown passes.
- `ValidRequest` is the same as the removed `printedID` (journal.go:141-151: 10 characters, `r-`, lowercase hex). Go's `$` binds only at the end.
- `table[0]` in `route` is safe: `FreeStages` refuses a table with no `groups_max` row, so it is never empty (free_stages.go:151-153).
- `b.found`/`b.row` with a nil label table read `text.f`, which returns the key (page.go:102-106): no panic.
- Volume: nonblank added lines. Code: P4A 266, P4B 75. Tests: P4A 202 with the fixture, P4B 42 + snag 8. Rule 5 on the branch: 252 test lines ≤ 341 code lines, so it holds. P4A is 36 over its card cap of 166, with no `tests not written` line. The cap was scaled to the 174-line code estimate, and the code ran 92 lines over it. Not a finding under rule 5. Noted for the Lead.
- The mechanical layer came as the dispatch's summary, not verbatim; vet, staticcheck, go_checks not rerun. No builder report was given, so `similar:`/`friction:` were not checked.

## Trail

Read: critic.md; CLAUDE.md; spec r2 whole; TESTING.md; diff 78d7205c..76e35e92 whole. Also: page.go:60-100, 286-345, 455-620, 895-960, 1020-1130; price.go:195-240, 410-445; testing.go:60-125; factory.go:135-225; archive.go:139-175; hide.go:140-260; pack.go:326-342; free_stages.go:95-170; journal.go:141-155; brief.go:301-311; craft-pages.yaml qa-collect; capture_test.go fixtures; the symlink sites listed in F5.

Runs:
- DoD from factory/: `go test ./tools/collect ./tools/dashboard ./tools/journal ./tools/host_adapter ./tools/rows ./cmd/factory` gave all `ok` (collect 9.2s, dashboard 24.0s, journal 6.4s, host_adapter cached, rows 1.4s, cmd/factory 20.9s). `python -B -m pytest forge/tests/test_collect_rank.py -q` gave `23 passed in 1.13s`.
- Run 1 (F1): scratchpad `t-11156JHC-1/mk.py` wrote two packs (projects p0 and p1, route `work`, every count 4300 nines). `collect_rank.py packs` -> `exit 1`, `ValueError: Exceeds the limit (4300 digits) for integer string conversion` at route_lines line 297. `json.loads('1'*4301)` -> ValueError; 4300 digits parse.
- Narrow timings: TestRequestNumbers 1.25s; TestPackRequests 0.68s.
- `go test -run TestLoadNotRegular$ ./tools/secret_rows` -> FAIL, "A required privilege is not held by the client".
- universality.py `--root . --base 78d7205c`: exit 0; only `default:` lines and `listed:`.
- `git merge-tree --write-tree --name-only` of 76e35e92 with origin/w/story-flow, and of origin/main with it: the same two conflicts.
- Greps (each finds its own diff site, which is the positive control): ``MustCompile(`\^\[a-z\]`` -> pack.go:95, local/json.go:13, rows/rows.go:48 (unbounded identifier forms, a different limit). The decimal regex -> pack.go:96 alone. `1314` -> the two snag sites alone. `packageTable(` -> brief.go:301, ceiling.go:93,438.

Probes (tree clean before each, `git status --porcelain` empty after each; the control is the runner's own green run of the same test):
1. numbers.go `From: Amount(money[c][0])` -> `[1]`, TestRequestNumbers: control pass, mutant pass -> `outcome: survived` (F7).
2. pack.go `r.Request = id` -> `r.Request = r.Request`, TestPackRequests: `declared and not used: id`, build failed -> `outcome: invalid`.
3. collect_rank.py `for pack in packs:` -> `packs[::-1]`, test_requests_ranked: AssertionError at test_collect_rank.py:194 (not import) -> `outcome: killed`.
