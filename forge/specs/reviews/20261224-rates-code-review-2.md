# Re-review: the fixes of the prices review (t-10949IMT)

Diff: `d8e2ba71..ee41f659`, tree C:/QAFactory/forge2-wt/rates. First verdict: 20261224-rates-code-review.md.

VERDICT: fit_with_fixes -- F1 to F6 are fixed; one new small fix (N1), 0 blocking.

- F1: fixed: forge/tests/test_score.py:229-230. The `-3` row is collected again (9 cases, 8 before); a refusal that exits 0 is now killed
- F2: fixed: testdata/price_cases.json, the two rows of "the day before the first date" are swapped; "first row in the file" is now killed in both readers
- F3: fixed: measure/tools/price.py `at_day` (no day is today); the test is red on the old code (21.0, not 18.0)
- F4: fixed: factory/tools/dashboard/price.go `Price`; the new case is red on the old code (5.4 to 5, not 4.5 to 6) and holds both ends
- F5: fixed: factory/tools/dashboard/page.go `money`; the new test is red on the old code (`$0.01 to $0.01`)
- F6: fixed: forge/specs/20261213-dashboard-cost-capture-spec.md, PRICE per request
- Tests: fit -- each new row fails without its fix; no duplicate row; no new file
- One road: fit -- no model, vendor, harness or project name in the changed code
- Factory node: fit -- the spec's three answers stand; the fixes add no form and no refusal
- VARIETY: fit -- nothing new is refused or dropped; an unknown is still named
- DUPLICATION AND CONSISTENCY: none found: grepped `" to "`, `shownAmount(`, `money(` in the dashboard, `at_day`, `compute(`, `import price` over forge, measure, factory; `money` is the only place that prints a price range
- CODE QUALITY: fit -- `money` 31 lines, `Price` 30; `compute` has complexity 20 by the ratchet's own counter (limit 20), `at_day` 3
- Ratchet raises: none in the diff
- class completeness: walked: both readers, every caller of `compute` (arm.py twice, band.py twice, `run_report` twice), both callers of `at_day`, the one caller of `money`, both orders of the write prices, equal ends, ends that round to one text, tests under three calendar days

## Findings

N1. Fix this round, not blocking. measure/tools/price.py:8, the usage line `price.py --run <folder> [--at D]`. With no `--at` the figure now depends on the day the command is run. The line does not say so.
Reproduction: a folder with 1 000 000 `in` of gemini-3.8-flash prints 0.75 USD today; the same command prints 1.5 USD from 2027-01-01, for the same old run. The tariff date is printed, so the figure is not hidden.
Fix: add "(no --at: today's tariff)" to that line.

## Seam and class notes

- arm.py passes the run's own start day both times, so its rule "never today's" holds.
- band.py passes no day and now gets today's price: gemini-3.8-flash 0.75 (tariff 2026-12-24). Its saved state holds tokens, not prices, so a price change is never stale there.
- `run_report` calls `at_day` only to refuse a bad day; the new return value is not used there. An empty or malformed `--at` is still refused, exit 2.
- With an empty day the two readers now differ: Go `pick` takes the newest row, Python takes today's. No caller sends an empty day to Go: capture.go `priced` says `no date`. No shared case has a future row and no `at`. So no fix is asked.
- Calendar: the price tests give the same result with the clock at 2026-12-24, 2027-02-01 and 2031-01-01.

## Spot-checks

Probes, by the runner, in a scratch clone at c8a92ae7 (control green each time). ee41f659 does not touch the three probed places:

| Probe | Outcome |
|---|---|
| P1 Go `pick`: the first row in the file, not the earliest | killed by TestPriceCases |
| P2 Python `pick`: the same | killed by test_cases_priced_by_compute |
| P3 `main`: a refusal exits 0 | killed by the `-3` row |

Red before (new tests, page.go, price.go and price.py of d8e2ba71): TestPriceCases, TestMoneySmallRange and test_no_day_is_today fail, each on its own assertion.

Requests: the branch has no pull request, so there is no CI run; the ratchets are open.

## Trail

- Read: the first verdict, the spec, the whole diff; price.go `pick` to `Price`; page.go `money`, `shownAmount`; price.py from `read_rows` to `dispatch`; band.py `money`, `report`; arm.py `price_fields`, `session_money`; capture.go `priced`; the price tests.
- At ee41f659, scratch clone: `go test -count=1 ./tools/dashboard`: `ok factory/tools/dashboard 21.490s`
- `pytest forge/tests/test_score.py -k "price or main_runs or no_day"`: `53 passed, 201 deselected`
- The price tests with a moved clock, 2027-02-01 and 2031-01-01: `76 passed` each
- A wider run at c8a92ae7 (with test_band.py): `2 failed, 142 passed` on each of the three days. Both failures are rows of test_launch_unknowns_are_unmeasured_never_zero; see the last line.
- `price.py ship --check`: `rates: factory/data/rates.yaml matches`
- `git status --porcelain` in the reviewed tree is empty after the runs.
- Scratch: C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10949IMT-1 (c, c2: clones; clock.py: the moved clock).
- The two launch failures with price.py and test_score.py of d8e2ba71: the same two fail, so they are not from this diff.
